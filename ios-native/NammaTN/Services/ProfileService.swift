import Foundation

struct ProfileService: Sendable {
    private let api: APIClient

    init(api: APIClient) { self.api = api }

    func resolveLocation(lat: Double, lon: Double) async throws -> ResolvedLocation {
        struct Req: Encodable { let lat: Double; let lon: Double }
        return try await api.post("/profile/resolve-location", body: Req(lat: lat, lon: lon))
    }

    func saveLocation(resolved: ResolvedLocation) async throws -> AuthUser {
        struct Req: Encodable {
            let districtId: Int?
            let talukId: Int?
            let villageId: Int?
            let assemblyConstituencyId: Int?
        }
        let req = Req(
            districtId: resolved.districtId,
            talukId: resolved.talukId,
            villageId: resolved.villageId,
            assemblyConstituencyId: resolved.acId
        )
        return try await api.put("/profile", body: req)
    }

    func updateLeaderboardOptIn(optIn: Bool) async throws {
        struct Req: Encodable { let optIn: Bool }
        let _: EmptyResponse = try await api.post("/users/me/leaderboard-opt-in", body: Req(optIn: optIn))
    }

    // MARK: - Data rights (DPDP)

    /// Download a JSON export of everything the app holds for the signed-in user
    /// (`GET /me/data-export`). Returns the raw JSON bytes for a share sheet / save.
    func exportMyData() async throws -> Data {
        try await api.getRawData(APIEndpoints.getMeDataExport.path)
    }

    /// Permanently erase the signed-in user's account (`DELETE /me`). The caller is
    /// responsible for clearing the local session afterwards.
    func deleteMyAccount() async throws {
        let _: EmptyResponse = try await api.delete(APIEndpoints.deleteMe.path)
    }

    private struct EmptyResponse: Decodable {}
}
