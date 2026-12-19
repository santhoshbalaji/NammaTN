import Foundation

struct UnreadCount: Decodable, Sendable {
    let count: Int
}

struct NotificationsService: Sendable {
    private let api: APIClient

    init(api: APIClient) { self.api = api }

    func list() async throws -> [NotificationItem] {
        try await api.get("/notifications")
    }

    func unreadCount() async throws -> Int {
        let res: UnreadCount = try await api.get("/notifications/unread-count")
        return res.count
    }

    func markRead(id: Int) async throws {
        let _: MarkReadResponse = try await api.post("/notifications/\(id)/read", body: EmptyBody())
    }

    func markAllRead() async throws {
        let _: MarkReadResponse = try await api.post("/notifications/read-all", body: EmptyBody())
    }

    private struct EmptyBody: Encodable {}
    private struct MarkReadResponse: Decodable {}
}
