package app.nammatn.core.fcm

import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import androidx.core.net.toUri
import app.nammatn.MainActivity
import app.nammatn.NammaTNApplication
import app.nammatn.R
import app.nammatn.core.di.DeepLinks
import com.google.firebase.messaging.FirebaseMessagingService
import com.google.firebase.messaging.RemoteMessage
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.launch

/**
 * Receives FCM token rotations and pushes. Declared in the manifest, but completely
 * INERT unless a `google-services.json` (and thus a default FirebaseApp) is present:
 * FCM never starts this service without one, and [FcmRegistration] guards every
 * Firebase call so the rest of the app runs fine when push isn't configured — the
 * same "no creds → no-op" stance as the backend's push sender.
 */
class NammaFirebaseMessagingService : FirebaseMessagingService() {

    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)

    /** Called when FCM issues/refreshes this device's token. */
    override fun onNewToken(token: String) {
        val app = application as? NammaTNApplication ?: return
        // Only register if the user is signed in (the endpoint requires auth).
        if (!app.container.tokenStore.isLoggedIn) return
        scope.launch {
            runCatching { app.container.devicesService.register(token) }
        }
    }

    /** Called for a data/notification push while the app is in the foreground. */
    override fun onMessageReceived(message: RemoteMessage) {
        val issueId = (message.data["issueId"] ?: message.data["issue_id"])?.toIntOrNull()
        val title = message.notification?.title
            ?: message.data["title"]
            ?: getString(R.string.app_name)
        val body = message.notification?.body
            ?: message.data["body"]
            ?: message.data["message"]
            ?: ""
        // The server already redacts title/body for a sensitive notification, but
        // "sensitive"/category is still consumed here so the client independently
        // enforces lock-screen privacy even if a payload ever slips through un-redacted.
        val sensitive = message.data["sensitive"] == "true" ||
            message.data["category"] == "women-safety"
        val type = message.data["type"]
        showNotification(this, title, body, issueId, sensitive, type)
    }

    companion object {
        const val CHANNEL_ID = "issue_updates"

        /** Notification `type` values that represent a "please confirm this report" push. */
        private fun isConfirmationType(type: String?): Boolean =
            type != null && type.contains("confirm", ignoreCase = true)

        fun ensureChannel(context: Context) {
            val channel = NotificationChannel(
                CHANNEL_ID,
                context.getString(R.string.notif_channel_issue_updates),
                NotificationManager.IMPORTANCE_HIGH,
            ).apply { description = context.getString(R.string.notif_channel_issue_updates_desc) }
            val mgr = context.getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager
            mgr.createNotificationChannel(channel)
        }

        private fun deepLinkIntent(context: Context, issueId: Int?, type: String?): Intent =
            if (issueId != null) {
                // X notifications open the issue at its X section (`#x`).
                val anchor = DeepLinks.sectionForNotificationType(type)?.let { "#$it" }.orEmpty()
                Intent(
                    Intent.ACTION_VIEW,
                    "https://nammatn.in/issues/$issueId$anchor".toUri(),
                    context,
                    MainActivity::class.java,
                )
            } else {
                Intent(context, MainActivity::class.java)
            }.apply { addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TOP) }

        /**
         * Posts a notification that deep-links to `issueId` when tapped (routed via
         * the same App-Link URL the rest of the app already handles, so MainActivity
         * forwards it to AppContainer.pendingDeepLinkIssueId).
         *
         * [sensitive] pushes (women-safety / confidential-category activity) are pinned
         * to [NotificationCompat.VISIBILITY_PRIVATE] with a generic [setPublicVersion],
         * so a locked device only ever renders "New activity on your report" — never
         * the real title/body — regardless of the device's lock-screen notification
         * setting. [type] additionally drives the one-tap "Confirm"/"View" actions for
         * a report-verification push.
         */
        fun showNotification(
            context: Context,
            title: String,
            body: String,
            issueId: Int?,
            sensitive: Boolean = false,
            type: String? = null,
        ) {
            ensureChannel(context)

            val pending = PendingIntent.getActivity(
                context,
                issueId ?: 0,
                deepLinkIntent(context, issueId, type),
                PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
            )

            val builder = NotificationCompat.Builder(context, CHANNEL_ID)
                .setSmallIcon(R.drawable.ic_launcher_monochrome)
                .setContentTitle(title)
                .setContentText(body)
                .setStyle(NotificationCompat.BigTextStyle().bigText(body))
                .setAutoCancel(true)
                .setContentIntent(pending)
                .setPriority(NotificationCompat.PRIORITY_HIGH)

            if (sensitive) {
                // Never let the real content render on a locked device: mark the
                // notification private and supply a generic stand-in that IS allowed
                // to show on the lock screen in its place.
                val publicVersion = NotificationCompat.Builder(context, CHANNEL_ID)
                    .setSmallIcon(R.drawable.ic_launcher_monochrome)
                    .setContentTitle(context.getString(R.string.notif_sensitive_redacted_title))
                    .setContentText(context.getString(R.string.notif_sensitive_redacted_body))
                    .setAutoCancel(true)
                    .setContentIntent(pending)
                    .build()
                builder.setVisibility(NotificationCompat.VISIBILITY_PRIVATE)
                    .setPublicVersion(publicVersion)
            }

            if (issueId != null && isConfirmationType(type)) {
                val confirmPending = PendingIntent.getBroadcast(
                    context,
                    issueId,
                    NotificationActionReceiver.confirmIntent(context, issueId),
                    PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
                )
                builder.addAction(
                    0,
                    context.getString(R.string.notif_action_confirm),
                    confirmPending,
                )
                builder.addAction(0, context.getString(R.string.notif_action_view), pending)
            }

            // Permission may be denied or revoked before delivery on Android 13+.
            try {
                NotificationManagerCompat.from(context).notify(issueId ?: 0, builder.build())
            } catch (_: SecurityException) {
                // Keep message receipt safe when notification permission is unavailable.
            }
        }
    }
}
