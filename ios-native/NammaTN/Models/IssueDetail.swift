import Foundation

/// The public classification of an issue (backend `store.RoutedTo`): the
/// department / office / local body / agency / official associated with the
/// issue's category and location. This is a NammaTN classification for public
/// reference only — the report is NOT sent to or acknowledged by any of them.
struct RoutedTo: Decodable, Sendable {
    let departmentSlug: String?
    let departmentName: String?
    let officeName: String?
    let officeAddress: String?
    let officePhone: String?
    let officeEmail: String?
    // Executing local authority (City Corporation / Municipality / Town Panchayat).
    let localBodyName: String?
    let localBodyKind: String?
    // Statewide board / undertaking that delivers the service (TANGEDCO, TWAD …).
    let deliveryAgencyName: String?
    let deliveryAgencyAbbr: String?
    let deliveryAgencyHelpline: String?
    // Most specific responsible official on record (ward > local body > district).
    let responsibleName: String?
    let responsibleLabel: String?
    let responsibleScope: String?

    var hasPhone: Bool { !(officePhone?.trimmingCharacters(in: .whitespaces).isEmpty ?? true) }

    enum CodingKeys: String, CodingKey {
        case departmentSlug, departmentName, officeName, officeAddress, officePhone, officeEmail
        case localBodyName, localBodyKind
        case deliveryAgencyName, deliveryAgencyAbbr, deliveryAgencyHelpline
        case responsibleName, responsibleLabel, responsibleScope
    }

    init(departmentSlug: String? = nil, departmentName: String? = nil, officeName: String? = nil,
         officeAddress: String? = nil, officePhone: String? = nil, officeEmail: String? = nil,
         localBodyName: String? = nil, localBodyKind: String? = nil,
         deliveryAgencyName: String? = nil, deliveryAgencyAbbr: String? = nil,
         deliveryAgencyHelpline: String? = nil, responsibleName: String? = nil,
         responsibleLabel: String? = nil, responsibleScope: String? = nil) {
        self.departmentSlug = departmentSlug
        self.departmentName = departmentName
        self.officeName = officeName
        self.officeAddress = officeAddress
        self.officePhone = officePhone
        self.officeEmail = officeEmail
        self.localBodyName = localBodyName
        self.localBodyKind = localBodyKind
        self.deliveryAgencyName = deliveryAgencyName
        self.deliveryAgencyAbbr = deliveryAgencyAbbr
        self.deliveryAgencyHelpline = deliveryAgencyHelpline
        self.responsibleName = responsibleName
        self.responsibleLabel = responsibleLabel
        self.responsibleScope = responsibleScope
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        func str(_ k: CodingKeys) throws -> String? {
            try c.decodeIfPresent(String.self, forKey: k).flatMap {
                let t = $0.trimmingCharacters(in: .whitespacesAndNewlines)
                return t.isEmpty ? nil : t
            }
        }
        departmentSlug = try str(.departmentSlug)
        departmentName = try str(.departmentName)
        officeName = try str(.officeName)
        officeAddress = try str(.officeAddress)
        officePhone = try str(.officePhone)
        officeEmail = try str(.officeEmail)
        localBodyName = try str(.localBodyName)
        localBodyKind = try str(.localBodyKind)
        deliveryAgencyName = try str(.deliveryAgencyName)
        deliveryAgencyAbbr = try str(.deliveryAgencyAbbr)
        deliveryAgencyHelpline = try str(.deliveryAgencyHelpline)
        responsibleName = try str(.responsibleName)
        responsibleLabel = try str(.responsibleLabel)
        responsibleScope = try str(.responsibleScope)
    }
}

struct IssueDetail: Identifiable, Decodable, Sendable {
    let id: Int
    let title: String
    let description: String
    let displayStatus: IssueDisplayStatus
    let categorySlug: String?
    let categoryName: String?
    let districtName: String?
    let talukName: String?
    let villageName: String?
    let acId: Int?
    let acName: String?
    let departmentSlug: String?
    let departmentName: String?
    // ULB ward (urban issues) — see backend store.Issue ward* fields.
    let wardName: String?
    let wardNameLocal: String?
    let wardZone: String?
    let wardBodyName: String?
    let wardBodyNameLocal: String?
    let wardBodyKind: String?
    // Facility / asset the issue is about (joined names, display only).
    let hospitalName: String?
    let policeStationName: String?
    let waterAssetName: String?
    let roadAssetName: String?
    // Right-to-Service deadline + breach marker, inlined on the issue row.
    let slaDueAt: Date?
    let escalatedAt: Date?
    let locationText: String?
    let latitude: Double?
    let longitude: Double?
    let photoUrl: String?
    let reporterName: String?
    let severity: String?

    let reportStatus: String    // pending | verified | disputed
    let reportConfirms: Int
    let reportDisputes: Int
    let fixStatus: String       // none | pending | verified | disputed
    let fixConfirms: Int
    let fixDisputes: Int
    let fixedNote: String?
    let fixedPhotoUrl: String?

    let isPublic: Bool
    let isReporter: Bool
    let myReportVote: String    // "" | "confirm" | "dispute"
    let myFixVote: String
    let isFollowing: Bool
    let followerCount: Int
    let routedTo: RoutedTo?
    let mlaName: String?
    let mlaParty: String?
    let createdAt: Date?
    let sensitive: Bool

    // Right-to-Service (department SLA track) — populated only once the issue is
    // routed to a department; the dedicated GET /issues/{id}/service-status call
    // (see ServiceStatus below) is the primary source, but the backend also
    // inlines a snapshot on the detail payload for some listings.
    let serviceStatus: String?
    let policeStatus: String?
    let policeStatusAt: Date?
    let policeFirRef: String?

    var reportVerified: Bool {
        reportStatus == "verified" ||
        displayStatus == .verified ||
        displayStatus == .fixPending ||
        displayStatus == .resolved
    }
    var fixClaimed: Bool { fixStatus == "pending" || fixStatus == "verified" || fixStatus == "disputed" }
    var resolved: Bool   { fixStatus == "verified" || displayStatus == .resolved }

    var placeLabel: String {
        PlaceLabel.compose(PlaceLabel.candidates(
            locationText: locationText, wardName: wardName, wardNameLocal: wardNameLocal,
            wardBodyName: wardBodyName, wardBodyNameLocal: wardBodyNameLocal,
            villageName: villageName, talukName: talukName, districtName: districtName))
    }

    /// Community-verification meter state (N/3 confirmations).
    var verification: VerificationMeterState {
        VerificationMeterState(displayStatus: displayStatus,
                               reportConfirms: reportConfirms, reportDisputes: reportDisputes,
                               fixConfirms: fixConfirms, fixDisputes: fixDisputes)
    }

    /// Canonical web link for this issue (shared via the share sheet).
    var webURL: URL { URL(string: "https://nammatn.in/issues/\(id)")! }

    enum CodingKeys: String, CodingKey {
        case id, title, description, displayStatus, categorySlug, categoryName
        case districtName, talukName, villageName, acId, acName, departmentSlug, departmentName
        case wardName, wardNameLocal, wardZone, wardBodyName, wardBodyNameLocal, wardBodyKind
        case hospitalName, policeStationName, waterAssetName, roadAssetName, slaDueAt, escalatedAt
        case locationText, latitude, longitude
        case photoUrl, reporterName, severity
        case reportStatus, reportConfirms, reportDisputes
        case fixStatus, fixConfirms, fixDisputes, fixedNote, fixedPhotoUrl
        case isPublic, isReporter, myReportVote, myFixVote, isFollowing, followerCount
        case routedTo, mlaName, mlaParty, createdAt
        case serviceStatus, policeStatus, policeStatusAt, policeFirRef
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id           = try c.decode(Int.self, forKey: .id)
        title        = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        description  = try c.decodeIfPresent(String.self, forKey: .description) ?? ""
        displayStatus = IssueDisplayStatus(wire: try c.decodeIfPresent(String.self, forKey: .displayStatus))
        let slug = try c.decodeIfPresent(String.self, forKey: .categorySlug)
        categorySlug = slug
        categoryName = try c.decodeIfPresent(String.self, forKey: .categoryName)
        districtName = try c.decodeIfPresent(String.self, forKey: .districtName)
        talukName    = try c.decodeIfPresent(String.self, forKey: .talukName)
        villageName  = try c.decodeIfPresent(String.self, forKey: .villageName).flatMap { $0.isEmpty ? nil : $0 }
        acId         = try c.decodeIfPresent(Int.self, forKey: .acId).flatMap { $0 > 0 ? $0 : nil }
        acName       = try c.decodeIfPresent(String.self, forKey: .acName)
        departmentSlug = try c.decodeIfPresent(String.self, forKey: .departmentSlug).flatMap { $0.isEmpty ? nil : $0 }
        departmentName = try c.decodeIfPresent(String.self, forKey: .departmentName).flatMap { $0.isEmpty ? nil : $0 }
        wardName     = try c.decodeIfPresent(String.self, forKey: .wardName).flatMap { $0.isEmpty ? nil : $0 }
        wardNameLocal = try c.decodeIfPresent(String.self, forKey: .wardNameLocal)
        wardZone     = try c.decodeIfPresent(String.self, forKey: .wardZone).flatMap { $0.isEmpty ? nil : $0 }
        wardBodyName = try c.decodeIfPresent(String.self, forKey: .wardBodyName).flatMap { $0.isEmpty ? nil : $0 }
        wardBodyNameLocal = try c.decodeIfPresent(String.self, forKey: .wardBodyNameLocal)
        wardBodyKind = try c.decodeIfPresent(String.self, forKey: .wardBodyKind).flatMap { $0.isEmpty ? nil : $0 }
        hospitalName = try c.decodeIfPresent(String.self, forKey: .hospitalName).flatMap { $0.isEmpty ? nil : $0 }
        policeStationName = try c.decodeIfPresent(String.self, forKey: .policeStationName).flatMap { $0.isEmpty ? nil : $0 }
        waterAssetName = try c.decodeIfPresent(String.self, forKey: .waterAssetName).flatMap { $0.isEmpty ? nil : $0 }
        roadAssetName = try c.decodeIfPresent(String.self, forKey: .roadAssetName).flatMap { $0.isEmpty ? nil : $0 }
        slaDueAt     = IssueDetail.date(try c.decodeIfPresent(String.self, forKey: .slaDueAt))
        escalatedAt  = IssueDetail.date(try c.decodeIfPresent(String.self, forKey: .escalatedAt))
        locationText = try c.decodeIfPresent(String.self, forKey: .locationText)
        latitude     = try c.decodeIfPresent(Double.self, forKey: .latitude)
        longitude    = try c.decodeIfPresent(Double.self, forKey: .longitude)
        photoUrl     = try c.decodeIfPresent(String.self, forKey: .photoUrl).flatMap { $0.isEmpty ? nil : $0 }
        reporterName = try c.decodeIfPresent(String.self, forKey: .reporterName)
        severity     = try c.decodeIfPresent(String.self, forKey: .severity)
        reportStatus = try c.decodeIfPresent(String.self, forKey: .reportStatus) ?? "pending"
        reportConfirms = try c.decodeIfPresent(Int.self, forKey: .reportConfirms) ?? 0
        reportDisputes = try c.decodeIfPresent(Int.self, forKey: .reportDisputes) ?? 0
        fixStatus    = try c.decodeIfPresent(String.self, forKey: .fixStatus) ?? "none"
        fixConfirms  = try c.decodeIfPresent(Int.self, forKey: .fixConfirms) ?? 0
        fixDisputes  = try c.decodeIfPresent(Int.self, forKey: .fixDisputes) ?? 0
        fixedNote    = try c.decodeIfPresent(String.self, forKey: .fixedNote).flatMap { $0.isEmpty ? nil : $0 }
        fixedPhotoUrl = try c.decodeIfPresent(String.self, forKey: .fixedPhotoUrl).flatMap { $0.isEmpty ? nil : $0 }
        isPublic     = try c.decodeIfPresent(Bool.self, forKey: .isPublic) ?? true
        isReporter   = try c.decodeIfPresent(Bool.self, forKey: .isReporter) ?? false
        myReportVote = try c.decodeIfPresent(String.self, forKey: .myReportVote) ?? ""
        myFixVote    = try c.decodeIfPresent(String.self, forKey: .myFixVote) ?? ""
        isFollowing  = try c.decodeIfPresent(Bool.self, forKey: .isFollowing) ?? false
        followerCount = try c.decodeIfPresent(Int.self, forKey: .followerCount) ?? 0
        routedTo     = try c.decodeIfPresent(RoutedTo.self, forKey: .routedTo)
        mlaName      = try c.decodeIfPresent(String.self, forKey: .mlaName)
        mlaParty     = try c.decodeIfPresent(String.self, forKey: .mlaParty)
        if let raw = try c.decodeIfPresent(String.self, forKey: .createdAt) {
            createdAt = ISO8601DateFormatter().date(from: raw)
        } else { createdAt = nil }
        sensitive = (slug ?? "").lowercased().contains("women")
        serviceStatus = try c.decodeIfPresent(String.self, forKey: .serviceStatus)
        policeStatus  = try c.decodeIfPresent(String.self, forKey: .policeStatus)
        policeFirRef  = try c.decodeIfPresent(String.self, forKey: .policeFirRef).flatMap { $0.isEmpty ? nil : $0 }
        if let raw = try c.decodeIfPresent(String.self, forKey: .policeStatusAt) {
            policeStatusAt = ISO8601DateFormatter().date(from: raw)
        } else { policeStatusAt = nil }
    }

    /// Go's time.Time JSON may carry fractional seconds; accept both forms.
    static func date(_ raw: String?) -> Date? {
        guard let raw, !raw.isEmpty else { return nil }
        if let d = ISO8601DateFormatter().date(from: raw) { return d }
        let f = ISO8601DateFormatter()
        f.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
        return f.date(from: raw)
    }
}

/// Right-to-Service state for an issue — GET /issues/{id}/service-status,
/// mirrors the backend's `store.ServiceState` (see backend/internal/store/service.go).
struct ServiceStatus: Decodable, Sendable {
    let issueId: Int?
    let serviceStatus: String     // received | acknowledged | in_progress | resolved | rejected
    let serviceNote: String?
    let acknowledgedAt: Date?
    let slaDays: Int?
    let slaDueAt: Date?
    let resolvedAt: Date?
    let escalatedAt: Date?
    let serviceUpdatedBy: String?
    let citizenRating: Int?
    let slaState: String          // open | on_time | due_soon | breached | resolved | rejected
    let daysLeft: Int?

    enum CodingKeys: String, CodingKey {
        case issueId, serviceStatus, serviceNote, acknowledgedAt, slaDays, slaDueAt
        case resolvedAt, escalatedAt, serviceUpdatedBy, citizenRating, slaState, daysLeft
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        issueId = try c.decodeIfPresent(Int.self, forKey: .issueId)
        serviceStatus = try c.decodeIfPresent(String.self, forKey: .serviceStatus) ?? "received"
        serviceNote = try c.decodeIfPresent(String.self, forKey: .serviceNote).flatMap { $0.isEmpty ? nil : $0 }
        acknowledgedAt = ServiceStatus.date(try c.decodeIfPresent(String.self, forKey: .acknowledgedAt))
        slaDays = try c.decodeIfPresent(Int.self, forKey: .slaDays)
        slaDueAt = ServiceStatus.date(try c.decodeIfPresent(String.self, forKey: .slaDueAt))
        resolvedAt = ServiceStatus.date(try c.decodeIfPresent(String.self, forKey: .resolvedAt))
        escalatedAt = ServiceStatus.date(try c.decodeIfPresent(String.self, forKey: .escalatedAt))
        serviceUpdatedBy = try c.decodeIfPresent(String.self, forKey: .serviceUpdatedBy).flatMap { $0.isEmpty ? nil : $0 }
        citizenRating = try c.decodeIfPresent(Int.self, forKey: .citizenRating)
        slaState = try c.decodeIfPresent(String.self, forKey: .slaState) ?? "open"
        daysLeft = try c.decodeIfPresent(Int.self, forKey: .daysLeft)
    }

    private static func date(_ raw: String?) -> Date? {
        raw.flatMap { ISO8601DateFormatter().date(from: $0) }
    }
}

struct IssueUpdate: Identifiable, Decodable, Sendable {
    let id: Int
    let body: String
    let authorName: String
    let photoUrl: String?
    let createdAt: Date?

    enum CodingKeys: String, CodingKey { case id, body, authorName, photoUrl, createdAt }
    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id         = try c.decode(Int.self, forKey: .id)
        body       = try c.decodeIfPresent(String.self, forKey: .body) ?? ""
        authorName = try c.decodeIfPresent(String.self, forKey: .authorName) ?? "Citizen"
        photoUrl   = try c.decodeIfPresent(String.self, forKey: .photoUrl).flatMap { $0.isEmpty ? nil : $0 }
        if let raw = try c.decodeIfPresent(String.self, forKey: .createdAt) {
            createdAt = ISO8601DateFormatter().date(from: raw)
        } else { createdAt = nil }
    }
}
