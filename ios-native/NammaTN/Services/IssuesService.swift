import Foundation

struct IssuesPage: Decodable, Sendable {
    let issues: [Issue]
    let total: Int?
    let page: Int?
    let pages: Int?
}

/// Cursor-paginated feed page. `nextCursor` is an opaque token echoed straight
/// back on the next call's `cursor` param; `hasMore` is read off the
/// `X-Has-More` response header rather than inferred from a full page (which
/// breaks once the page size is a coincidental match).
struct FeedPage: Sendable {
    let issues: [Issue]
    let nextCursor: String?
    let hasMore: Bool
}

struct IssuesService: Sendable {
    let api: APIClient

    init(api: APIClient) { self.api = api }

    func feed(scope: FeedScope, page: Int = 1, search: String? = nil, limit: Int = 20) async throws -> IssuesPage {
        // The "Following" tab has its own endpoint (the list route ignores a
        // `scope` param). It is not paginated.
        if scope == .following {
            let arr: [Issue] = try await api.get("/issues/following")
            return IssuesPage(issues: arr, total: arr.count, page: 1, pages: 1)
        }
        // The list route paginates with limit/offset (NOT `page`) and returns a
        // plain array. Sending `page`/`scope` was silently ignored — so every
        // page returned the same rows (duplicate ids → wrong-row taps).
        let offset = max(0, (page - 1) * limit)
        var q: [String: String] = ["limit": "\(limit)", "offset": "\(offset)"]
        if let s = search, !s.isEmpty { q["q"] = s }
        let arr: [Issue] = try await api.get("/issues", query: q)
        return IssuesPage(issues: arr, total: nil, page: page, pages: nil)
    }

    /// Cursor-paginated feed fetch (shared cursor contract with web/Android): the
    /// server accepts an opaque `cursor` query param and echoes back
    /// `X-Next-Cursor` / `X-Has-More` response headers. The response BODY stays the
    /// bare JSON array — unchanged from `feed(scope:page:search:limit:)` above.
    /// Pass `cursor: nil` for the first page; no offset math is sent when a cursor
    /// is used.
    func feedPage(scope: FeedScope, cursor: String?, search: String? = nil, limit: Int = 30) async throws -> FeedPage {
        // The "Following" tab has its own endpoint (the list route ignores a
        // `scope` param). It is not paginated, same as the legacy `feed` above.
        if scope == .following {
            let arr: [Issue] = try await api.get("/issues/following")
            return FeedPage(issues: arr, nextCursor: nil, hasMore: false)
        }
        var q: [String: String] = ["limit": "\(limit)"]
        if let cursor, !cursor.isEmpty { q["cursor"] = cursor }
        if let s = search, !s.isEmpty { q["q"] = s }
        let (arr, headers): ([Issue], HTTPHeaders) = try await api.getWithHeaders("/issues", query: q)
        let next = headers["X-Next-Cursor"]
        let hasMore = headers["X-Has-More"] == "true"
        return FeedPage(issues: arr, nextCursor: (next?.isEmpty ?? true) ? nil : next, hasMore: hasMore)
    }

    func detail(id: Int) async throws -> IssueDetail {
        try await api.get("/issues/\(id)")
    }

    func updates(id: Int) async throws -> [IssueUpdate] {
        try await api.get("/issues/\(id)/updates")
    }

    func categories() async throws -> [IssueCategory] {
        try await api.get("/issues/categories")
    }

    func similar(category: String, lat: Double, lng: Double) async throws -> [Issue] {
        let q: [String: String] = ["category": category, "lat": "\(lat)", "lng": "\(lng)"]
        if let page: IssuesPage = try? await api.get("/issues/similar", query: q) { return page.issues }
        return (try? await api.get("/issues/similar", query: q)) ?? []
    }

    func myReports() async throws -> [Issue] {
        // The backend selects the viewer's own reports with `mine=true`
        // (a `scope=mine` param is ignored — it returned everyone's issues).
        let q: [String: String] = ["mine": "true"]
        return (try? await api.get("/issues", query: q)) ?? []
    }

    /// Map markers for a visible bounding box. The backend decides whether to
    /// cluster (low zoom / dense area → `clustered = true`, count badges) or return
    /// individual points (`clustered = false`). bbox is "minLng,minLat,maxLng,maxLat".
    func mapPoints(minLng: Double, minLat: Double, maxLng: Double, maxLat: Double,
                   zoom: Int) async throws -> API.MapResponse {
        let bbox = "\(minLng),\(minLat),\(maxLng),\(maxLat)"
        return try await api.get(
            APIEndpoints.getIssuesMapPoints.path,
            query: ["bbox": bbox, "zoom": "\(zoom)"])
    }

    func nearPulse() async throws -> NearPulse {
        // Decodes into the OpenAPI-generated `API.NearPulse` (proving the generated
        // model pipeline is wired end-to-end), then maps onto the view-facing
        // `NearPulse` whose fields are non-optional for the UI. Behaviour — a soft
        // fallback to an empty pulse on any error — is unchanged.
        guard let dto: API.NearPulse = try? await api.get(APIEndpoints.getIssuesNearPulse.path) else {
            return NearPulse()
        }
        return NearPulse(dto)
    }

    func vote(id: Int, gate: String, value: String) async throws -> IssueDetail {
        try await api.post("/issues/\(id)/vote", body: ["gate": gate, "value": value])
    }

    func retractVote(id: Int, gate: String) async throws -> IssueDetail {
        try await api.delete("/issues/\(id)/vote?gate=\(gate)")
    }

    func setFollowing(id: Int, follow: Bool) async throws -> IssueDetail {
        if follow {
            return try await api.post("/issues/\(id)/follow", body: EmptyBody())
        } else {
            return try await api.delete("/issues/\(id)/follow")
        }
    }

    func setVisibility(id: Int, isPublic: Bool) async throws -> IssueDetail {
        try await api.post("/issues/\(id)/visibility", body: ["isPublic": isPublic])
    }

    func markFixed(id: Int, note: String, photoData: Data?) async throws -> IssueDetail {
        if let photo = photoData {
            let photoUrl = try await api.uploadPhoto(photo)
            return try await api.post("/issues/\(id)/mark-fixed",
                                      body: ["note": note, "photoUrl": photoUrl])
        } else {
            return try await api.post("/issues/\(id)/mark-fixed", body: ["note": note])
        }
    }

    func postUpdate(id: Int, body: String, photoUrl: String? = nil) async throws -> IssueUpdate {
        var fields: [String: String] = ["body": body, "updateType": photoUrl != nil ? "fix_evidence" : "note"]
        if let url = photoUrl { fields["photoUrl"] = url }
        return try await api.post("/issues/\(id)/updates", body: fields)
    }

    /// Right-to-Service state — department SLA status, timestamps, and any
    /// citizen rating already submitted. (GET /issues/{id}/service-status)
    func serviceStatus(id: Int) async throws -> ServiceStatus {
        try await api.get("/issues/\(id)/service-status")
    }

    /// Reporter's 1-5 satisfaction rating once the service is resolved.
    /// (POST /issues/{id}/service-feedback)
    func serviceFeedback(id: Int, rating: Int) async throws -> ServiceStatus {
        try await api.post("/issues/\(id)/service-feedback", body: ["rating": rating])
    }

    /// Public quarry / lease record (GET /mineral-assets/{id}) — only the name and
    /// point are needed to label a `/report?mineralAssetId=` pre-fill.
    func mineralAsset(id: Int) async throws -> MineralAssetBrief {
        try await api.get("/mineral-assets/\(id)")
    }

    private struct EmptyBody: Encodable {}
}

/// The subset of `API.MineralAssetDetail` the report form needs (lenient decode).
struct MineralAssetBrief: Decodable, Sendable {
    let id: Int
    let name: String
    let nameLocal: String?
    let latitude: Double?
    let longitude: Double?
}

struct NearPulse: Decodable, Sendable {
    let total: Int
    let nearCount: Int
    let locationLabel: String?

    init() { total = 0; nearCount = 0; locationLabel = nil }

    /// Map from the OpenAPI-generated DTO (whose counts are optional) into the
    /// view-facing model (counts default to 0).
    init(_ dto: API.NearPulse) {
        total = dto.total ?? 0
        nearCount = dto.nearCount ?? 0
        locationLabel = dto.locationLabel
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        total = try c.decodeIfPresent(Int.self, forKey: .total) ?? 0
        nearCount = try c.decodeIfPresent(Int.self, forKey: .nearCount) ?? 0
        locationLabel = try c.decodeIfPresent(String.self, forKey: .locationLabel)
    }
    enum CodingKeys: String, CodingKey { case total, nearCount, locationLabel }
}

enum FeedScope: String, CaseIterable, Sendable {
    case all       = "all"
    case near      = "near"
    case following = "following"

    var label: String {
        switch self {
        case .all:       return "All".loc
        case .near:      return "Near me".loc
        case .following: return "Following".loc
        }
    }
}
