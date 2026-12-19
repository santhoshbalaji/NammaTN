package app.nammatn.data.service

import app.nammatn.core.network.ApiClient
import app.nammatn.data.model.NotificationItem
import app.nammatn.data.model.UnreadCount

class NotificationsService(private val api: ApiClient) {

    suspend fun list(): List<NotificationItem> = api.get("/notifications")

    suspend fun unreadCount(): Int =
        runCatching { api.get<UnreadCount>("/notifications/unread-count").count }.getOrDefault(0)

    suspend fun markRead(id: Int) {
        api.send("POST", "/notifications/$id/read")
    }

    suspend fun markAllRead() {
        api.send("POST", "/notifications/read-all")
    }
}
