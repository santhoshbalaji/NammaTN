package app.nammatn.feature.wardalert

import android.content.Context
import androidx.work.Constraints
import androidx.work.CoroutineWorker
import androidx.work.ExistingPeriodicWorkPolicy
import androidx.work.NetworkType
import androidx.work.PeriodicWorkRequestBuilder
import androidx.work.WorkManager
import androidx.work.WorkerParameters
import app.nammatn.NammaTNApplication
import app.nammatn.R
import app.nammatn.core.fcm.NammaFirebaseMessagingService
import app.nammatn.data.service.FeedScope
import java.util.concurrent.TimeUnit

/**
 * Opt-in "ward alerts": a periodic background check (the WorkManager variant — no Play
 * Services geofencing, so no extra deps or background-location service) that notifies
 * the citizen when *new* civic issues appear in their saved district/ward.
 *
 * It reuses the same pieces the rest of the app already has:
 *  - the viewer's saved district (`/auth/me` → districtId),
 *  - the district-filtered feed (`/issues?districtId=…`, the "Near me" scope),
 *  - the existing "Issue updates" notification channel ([NammaFirebaseMessagingService]).
 *
 * Strictly opt-in (gated on [WardAlertPreferences.enabled], default OFF) and entirely
 * best-effort: signed out, offline, no saved district, or a server hiccup → it simply
 * does nothing and tries again next period. The first sweep only *seeds* the high-water
 * mark so the user isn't flooded with every pre-existing issue.
 */
class WardAlertWorker(
    appContext: Context,
    params: WorkerParameters,
) : CoroutineWorker(appContext, params) {

    override suspend fun doWork(): Result {
        val app = applicationContext as? NammaTNApplication ?: return Result.success()
        val prefs = WardAlertPreferences(applicationContext)

        // Respect the opt-in and require a session.
        if (!prefs.enabled) return Result.success()
        if (!app.container.tokenStore.isLoggedIn) return Result.success()

        val districtId = runCatching { app.container.authService.currentUser().districtId }
            .getOrNull()
            ?: return Result.success() // No saved ward yet — nothing to scope alerts to.

        val issues = runCatching {
            app.container.issuesService
                .feed(scope = FeedScope.Near, districtId = districtId)
                .issues
        }.getOrElse { return Result.retry() } // Network/server blip — try again later.

        if (issues.isEmpty()) return Result.success()

        val maxId = issues.maxOf { it.id }
        val previousHighWater = prefs.lastNotifiedIssueId

        if (prefs.needsSeeding) {
            // First run after opt-in: record where we are, don't notify retroactively.
            prefs.lastNotifiedIssueId = maxId
            return Result.success()
        }

        // Notify for issues newer than the last one we surfaced (cap the burst so a
        // long-dormant device doesn't post a wall of notifications at once).
        val fresh = issues
            .filter { it.id > previousHighWater }
            .sortedByDescending { it.id }
            .take(MAX_NOTIFICATIONS_PER_RUN)

        for (issue in fresh) {
            val title = applicationContext.getString(R.string.ward_alert_notif_title)
            val body = issue.title.ifBlank {
                applicationContext.getString(R.string.ward_alert_notif_body_fallback)
            }
            NammaFirebaseMessagingService.showNotification(
                context = applicationContext,
                title = title,
                body = body,
                issueId = issue.id,
            )
        }

        prefs.lastNotifiedIssueId = maxId
        return Result.success()
    }

    companion object {
        private const val UNIQUE_NAME = "ward-alerts"
        private const val MAX_NOTIFICATIONS_PER_RUN = 3

        /**
         * Enqueues the periodic ward-alert sweep. WorkManager's floor is 15 minutes;
         * we ask for a relaxed period since "new nearby issue" isn't time-critical.
         * REPLACE so a re-enable picks up a fresh schedule.
         */
        fun enable(context: Context) {
            WardAlertPreferences(context).enabled = true
            val request = PeriodicWorkRequestBuilder<WardAlertWorker>(3, TimeUnit.HOURS)
                .setConstraints(
                    Constraints.Builder()
                        .setRequiredNetworkType(NetworkType.CONNECTED)
                        .build(),
                )
                .build()
            WorkManager.getInstance(context)
                .enqueueUniquePeriodicWork(UNIQUE_NAME, ExistingPeriodicWorkPolicy.UPDATE, request)
        }

        /** Turns the feature off and cancels the periodic work. */
        fun disable(context: Context) {
            val prefs = WardAlertPreferences(context)
            prefs.enabled = false
            // Reset the high-water mark so a future re-enable re-seeds cleanly.
            prefs.lastNotifiedIssueId = 0
            WorkManager.getInstance(context).cancelUniqueWork(UNIQUE_NAME)
        }

        /** Re-arms the periodic work on app start if the user previously opted in. */
        fun rescheduleIfEnabled(context: Context) {
            if (WardAlertPreferences(context).enabled) enable(context)
        }
    }
}
