import Foundation

struct ActivityService: Sendable {
    private let api: APIClient

    init(api: APIClient) { self.api = api }

    func reputation() async throws -> Reputation {
        try await api.get("/users/me/reputation")
    }

    func leaderboard() async throws -> [LeaderboardEntry] {
        try await api.get("/users/leaderboard")
    }

    func setLeaderboardOptIn(optIn: Bool) async throws {
        struct OptInBody: Encodable { let optIn: Bool }
        struct Empty: Decodable {}
        let _: Empty = try await api.post("/users/me/leaderboard-opt-in", body: OptInBody(optIn: optIn))
    }
}
