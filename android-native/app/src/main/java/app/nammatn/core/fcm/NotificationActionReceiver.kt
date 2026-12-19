package app.nammatn.core.fcm

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import androidx.core.app.NotificationManagerCompat
import app.nammatn.NammaTNApplication
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch

/**
 * Handles the one-tap "Confirm" action on a report-verification push, without
 * opening the app. Fired from the [PendingIntent] built in
 * [NammaFirebaseMessagingService.showNotification]; registered `exported=false`
 * in the manifest since it only ever receives our own PendingIntents.
 *
 * Uses `goAsync()` + a background coroutine because [onReceive] must return
 * quickly, but the confirm call is a network request — `goAsync()` extends the
 * receiver's lifetime just long enough for that call to finish before the
 * system is allowed to recycle it.
 */
class NotificationActionReceiver : BroadcastReceiver() {

    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action != ACTION_CONFIRM) return
        val issueId = intent.getIntExtra(EXTRA_ISSUE_ID, -1)
        if (issueId <= 0) return

        val app = context.applicationContext as? NammaTNApplication ?: return
        if (!app.container.tokenStore.isLoggedIn) return

        // Dismiss the notification immediately for snappy feedback; the vote call
        // itself continues in the background via goAsync().
        runCatching { NotificationManagerCompat.from(context).cancel(issueId) }

        val pendingResult = goAsync()
        CoroutineScope(Dispatchers.IO).launch {
            runCatching { app.container.issuesService.vote(issueId, "report", "confirm") }
            pendingResult.finish()
        }
    }

    companion object {
        const val ACTION_CONFIRM = "app.nammatn.action.CONFIRM_REPORT"
        const val EXTRA_ISSUE_ID = "issueId"

        /** Builds the "Confirm" action's broadcast intent for [issueId]. */
        fun confirmIntent(context: Context, issueId: Int): Intent =
            Intent(context, NotificationActionReceiver::class.java).apply {
                action = ACTION_CONFIRM
                putExtra(EXTRA_ISSUE_ID, issueId)
            }
    }
}
