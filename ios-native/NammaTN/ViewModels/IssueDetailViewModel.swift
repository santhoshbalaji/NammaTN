import Foundation

@Observable
@MainActor
final class IssueDetailViewModel {
    var detail: IssueDetail?
    var updates: [IssueUpdate] = []
    var serviceStatus: ServiceStatus?
    /// "Related public records" — the issue's Assembly, department dashboard and
    /// portfolio Minister(s) on the web (opened in the in-app browser).
    var accountabilityLinks: [AccountabilityLink] = []
    var isLoading = false
    var isBusy = false
    var errorMessage: String?
    /// The X accountability section (loads independently; hidden on failure).
    let x: IssueXTrackerViewModel

    private let issueId: Int
    private let service: IssuesService
    private let publicRecords: PublicRecordsService

    init(issueId: Int, deps: AppDependencies) {
        self.issueId = issueId
        self.service = deps.issuesService
        self.publicRecords = deps.publicRecordsService
        self.x = IssueXTrackerViewModel(issueId: issueId, social: deps.socialService)
    }

    func load() async {
        isLoading = true
        errorMessage = nil
        do {
            async let d = service.detail(id: issueId)
            async let u = service.updates(id: issueId)
            let (detail, upd) = try await (d, u)
            self.detail  = detail
            self.updates = upd
            // Reporter opened their own report — start / refresh its Live Activity
            // so the 5-stage progress lives on the Lock Screen + Dynamic Island.
            LiveActivityManager.sync(with: detail)
        } catch {
            errorMessage = (error as? APIError)?.message ?? error.localizedDescription
        }
        isLoading = false
        // Best-effort: an issue not yet routed to a department has no service
        // state (404), which should not surface as a page-level error.
        serviceStatus = try? await service.serviceStatus(id: issueId)
        await loadAccountabilityLinks()
    }

    /// Joins the issue's exact `acId` and canonical department slug to the public
    /// Assembly / Minister directories. Best-effort: failures just omit links.
    private func loadAccountabilityLinks() async {
        guard let d = detail else { return }
        let slug = d.routedTo?.departmentSlug ?? d.departmentSlug
        guard d.acId != nil || slug != nil else { accountabilityLinks = []; return }
        let name = d.routedTo?.departmentName ?? d.departmentName ?? d.categoryName ?? "Responsible department".loc
        accountabilityLinks = await publicRecords.links(acId: d.acId, departmentSlug: slug, departmentName: name)
    }

    func refresh() async {
        detail = nil
        updates = []
        serviceStatus = nil
        accountabilityLinks = []
        await load()
    }

    /// Reporter's 1-5 satisfaction rating, shown once the service is resolved.
    func submitServiceRating(_ rating: Int) async {
        guard !isBusy else { return }
        isBusy = true
        do {
            serviceStatus = try await service.serviceFeedback(id: issueId, rating: rating)
        } catch {
            errorMessage = (error as? APIError)?.message ?? error.localizedDescription
        }
        isBusy = false
    }

    func vote(gate: String, value: String) async {
        guard !isBusy else { return }
        isBusy = true
        do {
            let current = gate == "report" ? (detail?.myReportVote ?? "") : (detail?.myFixVote ?? "")
            if current == value {
                detail = try await service.retractVote(id: issueId, gate: gate)
            } else {
                detail = try await service.vote(id: issueId, gate: gate, value: value)
            }
        } catch {
            errorMessage = (error as? APIError)?.message ?? error.localizedDescription
        }
        isBusy = false
    }

    func toggleFollow() async {
        guard let d = detail, !isBusy else { return }
        isBusy = true
        do {
            detail = try await service.setFollowing(id: issueId, follow: !d.isFollowing)
        } catch {
            errorMessage = (error as? APIError)?.message ?? error.localizedDescription
        }
        isBusy = false
    }

    func toggleVisibility() async {
        guard let d = detail, !isBusy else { return }
        isBusy = true
        do {
            detail = try await service.setVisibility(id: issueId, isPublic: !d.isPublic)
        } catch {
            errorMessage = (error as? APIError)?.message ?? error.localizedDescription
        }
        isBusy = false
    }

    func markFixed(note: String, photoData: Data?) async {
        guard !isBusy else { return }
        isBusy = true
        do {
            let updated = try await service.markFixed(id: issueId, note: note, photoData: photoData)
            detail = updated
            // Marking fixed advances the lifecycle — push it to the Live Activity.
            LiveActivityManager.sync(with: updated)
        } catch {
            errorMessage = (error as? APIError)?.message ?? error.localizedDescription
        }
        isBusy = false
    }

    func postUpdate(body: String, photoData: Data? = nil) async {
        do {
            var photoUrl: String? = nil
            if let data = photoData {
                photoUrl = try await uploadPhoto(data)
            }
            let u = try await service.postUpdate(id: issueId, body: body, photoUrl: photoUrl)
            updates.insert(u, at: 0)
        } catch {
            errorMessage = (error as? APIError)?.message ?? error.localizedDescription
        }
    }

    private func uploadPhoto(_ data: Data) async throws -> String {
        struct PresignReq: Encodable { let filename: String; let contentType: String; let size: Int }
        struct PresignResp: Decodable { let uploadUrl: String; let publicUrl: String }
        let presign: PresignResp = try await service.api.post(
            "/uploads/presign",
            body: PresignReq(filename: "update.jpg", contentType: "image/jpeg", size: data.count)
        )
        var req = URLRequest(url: URL(string: presign.uploadUrl)!)
        req.httpMethod = "PUT"
        req.httpBody = data
        req.setValue("image/jpeg", forHTTPHeaderField: "Content-Type")
        req.setValue("\(data.count)", forHTTPHeaderField: "Content-Length")
        let (_, urlResp) = try await URLSession.shared.data(for: req)
        guard (urlResp as? HTTPURLResponse)?.statusCode == 200 else {
            throw APIError(statusCode: nil, message: "Photo upload failed. Please try again.".loc)
        }
        return presign.publicUrl
    }
}
