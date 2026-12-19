package app.nammatn.data.model

import kotlinx.serialization.Serializable

@Serializable
data class NotificationItem(
    val id: Int,
    val type: String = "",
    val title: String = "",
    val body: String = "",
    // Tamil copy (optional, from c4fe649); shown when the UI language is Tamil.
    val titleTa: String? = null,
    val bodyTa: String? = null,
    val issueId: Int? = null,
    val actorName: String? = null,
    val read: Boolean = false,
    val createdAt: String? = null,
)

/** Title in the UI language: Tamil copy when [tamil] and present, else English. */
fun NotificationItem.localizedTitle(tamil: Boolean): String =
    titleTa?.takeIf { tamil && it.isNotBlank() } ?: title

/** Body in the UI language: Tamil copy when [tamil] and present, else English. */
fun NotificationItem.localizedBody(tamil: Boolean): String =
    bodyTa?.takeIf { tamil && it.isNotBlank() } ?: body

@Serializable
data class UnreadCount(val count: Int = 0)
