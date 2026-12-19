import Foundation
import CoreLocation

enum ReportResult { case success(Int), queued, error(String) }

@Observable
@MainActor
final class ReportViewModel {
    var title = ""
    var description = ""
    var categorySlug: String?
    var isPublic = true
    var photoData: Data?
    var locationResult: LocationResult?
    var resolvedLocation: ResolvedLocation?
    var similarIssues: [Issue] = []
    var categories: [IssueCategory] = kFallbackCategories
    /// Category-specific parameters (see `CategoryField`), keyed by field key.
    /// Reset whenever the selected category changes.
    var attributes: [String: String] = [:]

    /// The facility / asset this report is explicitly about (from a `/report?…`
    /// link or a map facility tap). Sent as `mineralAssetId` / `hospitalId` /
    /// `policeStationId` so that facility's page can list the issue.
    var linkedTarget: LinkedReportTarget?

    var isCapturing = false
    var isLocating = false
    var isResolving = false
    var isSubmitting = false
    var locationError: String?
    var similarDismissed = false
    var submitError: String?

    private let issuesService: IssuesService
    private let profileService: ProfileService
    private let locationService: LocationService
    private let outbox: ReportOutbox
    let isAnonymous: Bool
    private(set) var outboxCount = 0

    init(deps: AppDependencies, isAnonymous: Bool = false) {
        self.issuesService = deps.issuesService
        self.profileService = deps.profileService
        self.locationService = deps.locationService
        self.outbox = deps.reportOutbox
        self.isAnonymous = isAnonymous
        Task { self.outboxCount = await deps.reportOutbox.count }
        Task { await loadCategories() }
    }

    /// Confidential categories — and any report about a quarry / lease, which is
    /// mining by definition (mirrors the web's `isMining`) — stay private.
    var isSensitive: Bool {
        ReportPrivacy.isConfidential(categorySlug) || linkedTarget?.kind == .mineralAsset
    }

    /// Apply a deep-link / facility pre-fill: category, the explicit facility or
    /// quarry link, and the pinned location. A quarry link without a category
    /// lands on the mining category (it is always a mining report).
    func apply(_ prefill: ReportPrefill) async {
        if let id = prefill.mineralAssetId {
            linkedTarget = LinkedReportTarget(kind: .mineralAsset, id: id, name: prefill.placeName)
        } else if let id = prefill.hospitalId {
            linkedTarget = LinkedReportTarget(kind: .hospital, id: id, name: prefill.placeName)
        } else if let id = prefill.policeStationId {
            linkedTarget = LinkedReportTarget(kind: .policeStation, id: id, name: prefill.placeName)
        } else if let name = prefill.placeName {
            linkedTarget = LinkedReportTarget(kind: .place, id: nil, name: name)
        }
        if let slug = prefill.categorySlug {
            setCategory(slug)
        } else if prefill.mineralAssetId != nil {
            setCategory(ReportPrivacy.miningCategorySlug)
        }
        if prefill.hasCoordinate, let lat = prefill.latitude, let lng = prefill.longitude {
            await setManualLocation(lat: lat, lon: lng)
        }
        // The quarry link carries only the id — fetch its name for the chip and
        // pin the map on it when no location was given.
        if let id = prefill.mineralAssetId {
            await loadMineralAsset(id: id, pinLocation: !prefill.hasCoordinate)
        }
    }

    /// Drop the facility / quarry link (the citizen tapped ✕ on the chip). The
    /// category and location they already have stay as they are.
    func clearLinkedTarget() {
        linkedTarget = nil
    }

    private func loadMineralAsset(id: Int, pinLocation: Bool) async {
        guard let asset = try? await issuesService.mineralAsset(id: id),
              linkedTarget?.kind == .mineralAsset, linkedTarget?.id == id else { return }
        linkedTarget?.name = Loc.pick(asset.name, asset.nameLocal)
        if pinLocation, locationResult == nil,
           let lat = asset.latitude, let lng = asset.longitude, lat != 0, lng != 0 {
            await setManualLocation(lat: lat, lon: lng)
        }
    }

    /// The category-specific parameters declared by the backend for the selected category.
    var selectedCategoryFields: [CategoryField] {
        categories.first(where: { $0.slug == categorySlug })?.fields ?? []
    }

    /// True once every required category field has a non-empty value.
    private var requiredAttributesFilled: Bool {
        selectedCategoryFields.allSatisfy { field in
            guard field.required else { return true }
            return !(attributes[field.key]?.trimmingCharacters(in: .whitespaces).isEmpty ?? true)
        }
    }

    var canSubmit: Bool {
        (isAnonymous || photoData != nil) &&
        categorySlug != nil &&
        !title.trimmingCharacters(in: .whitespaces).isEmpty &&
        locationResult != nil &&
        resolvedLocation?.acId != nil &&
        requiredAttributesFilled &&
        !isSubmitting
    }

    private func loadCategories() async {
        if let fetched = try? await issuesService.categories(), !fetched.isEmpty {
            categories = fetched
        }
    }

    func setPhoto(_ data: Data) {
        photoData = data
        if locationResult == nil { Task { await fetchLocation() } }
    }

    func fetchLocation() async {
        isLocating = true
        locationError = nil
        resolvedLocation = nil
        do {
            let loc = try await locationService.current()
            locationResult = loc
            await resolveArea(lat: loc.latitude, lon: loc.longitude)
            await checkSimilar()
        } catch {
            locationError = (error as? LocationError)?.errorDescription ?? error.localizedDescription
        }
        isLocating = false
    }

    func setManualLocation(lat: Double, lon: Double) async {
        locationResult = LocationResult(latitude: lat, longitude: lon, accuracy: 0)
        locationError = nil
        resolvedLocation = nil
        similarDismissed = false
        await resolveArea(lat: lat, lon: lon)
        await checkSimilar()
    }

    func setCategory(_ slug: String) {
        categorySlug = slug
        attributes = [:]
        if isSensitive { isPublic = false }
        similarDismissed = false
        similarIssues = []
        if locationResult != nil { Task { await checkSimilar() } }
    }

    func flushOutbox() async -> Int {
        let sent = await outbox.flush()
        outboxCount = await outbox.count
        return sent
    }

    func submit() async -> ReportResult {
        guard let category = categorySlug,
              let loc = locationResult else { return .error("Missing required fields.".loc) }
        isSubmitting = true
        submitError = nil
        defer { isSubmitting = false }

        let fields: [String: String] = buildFields(category: category, loc: loc)
        if isAnonymous {
            do {
                return .success(try await issuesService.api.submitAnonymousIssueReport(fields: fields))
            } catch {
                let msg = (error as? APIError)?.message ?? error.localizedDescription
                submitError = msg
                return .error(msg)
            }
        }

        guard let photo = photoData else { return .error("A photo is required.".loc) }
        // One stable key for this submission. If the direct POST is received by the
        // server but its response is lost (offline mid-flight), the outbox retries
        // under the SAME key so the report is de-duplicated, never filed twice.
        let idempotencyKey = UUID()
        do {
            let raw = try await issuesService.api_uploadReport(
                fields: fields, imageData: photo, idempotencyKey: idempotencyKey)
            outboxCount = await outbox.count
            return .success(raw)
        } catch let err as APIError where err.statusCode == nil {
            // Offline. Ordinary reports queue to the on-disk outbox and retry
            // later. A confidential report never touches disk in
            // plaintext — it must reach the server online or not be filed at
            // all, so the citizen isn't left with an unencrypted sensitive
            // report sitting in Application Support.
            guard !isSensitive else {
                let msg = "This report contains sensitive details and needs a connection to submit — please try again once you're back online.".loc
                submitError = msg
                return .error(msg)
            }
            // Offline — queue it under the same key it was attempted with.
            await outbox.enqueue(payload: fields, imageData: photo, id: idempotencyKey)
            outboxCount = await outbox.count
            return .queued
        } catch {
            let msg = (error as? APIError)?.message ?? error.localizedDescription
            submitError = msg
            return .error(msg)
        }
    }

    private func buildFields(category: String, loc: LocationResult) -> [String: String] {
        var f: [String: String] = [
            "categorySlug": category,
            "title":        title.trimmingCharacters(in: .whitespaces),
            "description":  description.trimmingCharacters(in: .whitespaces),
            "latitude":     "\(loc.latitude)",
            "longitude":    "\(loc.longitude)",
            "isPublic":     isSensitive ? "false" : (isPublic ? "true" : "false")
        ]
        if let r = resolvedLocation {
            if let id = r.districtId { f["districtId"] = "\(id)" }
            if let id = r.talukId    { f["talukId"]    = "\(id)" }
            if let id = r.villageId  { f["villageId"]  = "\(id)" }
            if let id = r.acId       { f["acId"]       = "\(id)" }
        }
        if let target = linkedTarget, let id = target.id {
            switch target.kind {
            case .mineralAsset:  f["mineralAssetId"]  = "\(id)"
            case .hospital:      f["hospitalId"]      = "\(id)"
            case .policeStation: f["policeStationId"] = "\(id)"
            case .place:         break
            }
        }
        // Category-specific parameters are carried through the flat fields map as a
        // JSON-encoded blob; CreateIssueBody decodes it back into the request's
        // nested `attributes` object expected by the backend.
        let nonEmptyAttributes = attributes.filter { !$0.value.trimmingCharacters(in: .whitespaces).isEmpty }
        if !nonEmptyAttributes.isEmpty,
           let data = try? JSONEncoder().encode(nonEmptyAttributes),
           let json = String(data: data, encoding: .utf8) {
            f["attributes"] = json
        }
        return f
    }

    private func resolveArea(lat: Double, lon: Double) async {
        isResolving = true
        resolvedLocation = try? await profileService.resolveLocation(lat: lat, lon: lon)
        isResolving = false
    }

    private func checkSimilar() async {
        guard !isSensitive, let cat = categorySlug, let loc = locationResult else { return }
        similarIssues = (try? await issuesService.similar(category: cat, lat: loc.latitude, lng: loc.longitude)) ?? []
    }
}

/// The facility / asset a report is explicitly about (see `ReportPrefill`).
struct LinkedReportTarget: Equatable, Sendable {
    enum Kind: Sendable { case mineralAsset, hospital, policeStation, place }
    let kind: Kind
    let id: Int?
    var name: String?

    /// Chip label, mirroring the web report form's "Reporting about this …" banners.
    var label: String {
        switch kind {
        case .mineralAsset:  return "Reporting about this quarry / lease".loc
        case .hospital:      return "Reporting about this hospital".loc
        case .policeStation: return "Reporting about this police station".loc
        case .place:         return "Reporting about this place".loc
        }
    }

    var systemImage: String {
        switch kind {
        case .mineralAsset:  return "hammer.fill"
        case .hospital:      return "cross.case.fill"
        case .policeStation: return "shield.fill"
        case .place:         return "mappin.circle.fill"
        }
    }
}

// Extension to expose the raw upload used by the report flow
extension IssuesService {
    func api_uploadReport(fields: [String: String], imageData: Data,
                          idempotencyKey: UUID? = nil) async throws -> Int {
        try await api.submitIssueReport(
            fields: fields, imageData: imageData, idempotencyKey: idempotencyKey ?? UUID())
    }
}
