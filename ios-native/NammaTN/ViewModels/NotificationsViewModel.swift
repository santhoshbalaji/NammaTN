import Foundation

@Observable
@MainActor
final class NotificationsViewModel {
    var notifications: [NotificationItem] = []
    var isLoading = false
    var errorMessage: String?

    private let service: NotificationsService

    init(deps: AppDependencies) { self.service = deps.notificationsService }

    func load() async {
        isLoading = true
        errorMessage = nil
        do { notifications = try await service.list() } catch {
            errorMessage = (error as? APIError)?.message ?? error.localizedDescription
        }
        isLoading = false
    }

    func markRead(_ item: NotificationItem) async {
        guard !item.read else { return }
        try? await service.markRead(id: item.id)
        if let idx = notifications.firstIndex(where: { $0.id == item.id }) {
            // Replace with read = true copy — NotificationItem is a struct
            let old = notifications[idx]
            notifications[idx] = old.markedRead()
        }
    }

    func markAllRead() async {
        try? await service.markAllRead()
        notifications = notifications.map { $0.markedRead() }
    }
}

// Manual init for NotificationItem (struct) — workaround for memberwise init with Decodable
extension NotificationItem {
    init(id: Int, type: String, title: String, body: String, titleTa: String? = nil, bodyTa: String? = nil,
         issueId: Int?, actorName: String?, read: Bool, createdAt: Date?) {
        self.id        = id
        self.type      = type
        self.title     = title
        self.body      = body
        self.titleTa   = titleTa
        self.bodyTa    = bodyTa
        self.issueId   = issueId
        self.actorName = actorName
        self.read      = read
        self.createdAt = createdAt
    }
}

extension NotificationItem {
    /// A read copy, preserving both language variants.
    func markedRead() -> NotificationItem {
        NotificationItem(id: id, type: type, title: title, body: body, titleTa: titleTa, bodyTa: bodyTa,
                         issueId: issueId, actorName: actorName, read: true, createdAt: createdAt)
    }
}
