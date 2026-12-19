import Foundation

/// GET /api/v1/home — optional auth (viewer bearer token if signed in), optional
/// `acId` / `districtId` query params. See `HomeResponse` for the shared
/// web/Android/iOS contract. Best-effort on the server; the client mirrors that
/// by treating any failure here as "no home data yet" rather than an error the
/// citizen has to dismiss — the feed below is never blocked on this call.
struct HomeService: Sendable {
    let api: APIClient

    init(api: APIClient) { self.api = api }

    func home(acId: Int? = nil, districtId: Int? = nil) async throws -> HomeResponse {
        var q: [String: String] = [:]
        if let acId { q["acId"] = "\(acId)" }
        if let districtId { q["districtId"] = "\(districtId)" }
        return try await api.get("/home", query: q.isEmpty ? nil : q)
    }
}
