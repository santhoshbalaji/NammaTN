package app.nammatn.feature.widget

import android.content.Context
import androidx.glance.appwidget.updateAll
import androidx.work.Constraints
import androidx.work.CoroutineWorker
import androidx.work.ExistingPeriodicWorkPolicy
import androidx.work.NetworkType
import androidx.work.PeriodicWorkRequestBuilder
import androidx.work.WorkManager
import androidx.work.WorkerParameters
import app.nammatn.NammaTNApplication
import java.util.concurrent.TimeUnit

/**
 * Periodic background refresh for the home-screen [NammaWidget]. Fetches the citizen's
 * report count and the near-me pulse, writes them to [HomeWidgetRepository], and asks
 * Glance to recompose every widget instance.
 *
 * Scheduled when the first widget is added ([NammaWidgetReceiver.onEnabled]) and on app
 * start if a widget exists; cancelled when the last widget is removed. WorkManager's
 * minimum period is 15 minutes — fine for an ambient count. A best-effort job: any
 * failure (offline, signed out, server hiccup) leaves the last snapshot in place and
 * simply retries on the next period.
 */
class HomeWidgetWorker(
    appContext: Context,
    params: WorkerParameters,
) : CoroutineWorker(appContext, params) {

    override suspend fun doWork(): Result {
        val app = applicationContext as? NammaTNApplication ?: return Result.success()
        refresh(applicationContext, app)
        return Result.success()
    }

    companion object {
        private const val UNIQUE_NAME = "home-widget-refresh"

        /**
         * Pulls the latest counts and pushes them to the widget. Shared by the periodic
         * worker and the app (so the feed flow can refresh the widget immediately).
         * Swallows failures: the widget keeps its previous snapshot.
         */
        suspend fun refresh(context: Context, app: NammaTNApplication) {
            val repo = HomeWidgetRepository(context)
            val signedIn = app.container.tokenStore.isLoggedIn
            if (!signedIn) {
                repo.write(HomeWidgetSnapshot(signedIn = false))
            } else {
                val myReports = runCatching { app.container.issuesService.myReports().size }.getOrNull()
                val pulse = runCatching { app.container.issuesService.nearPulse() }.getOrNull()
                // Only overwrite if at least one call succeeded; otherwise keep the old snapshot.
                if (myReports != null || pulse != null) {
                    val prev = repo.read()
                    repo.write(
                        HomeWidgetSnapshot(
                            signedIn = true,
                            myReports = myReports ?: prev.myReports,
                            nearCount = pulse?.nearCount ?: prev.nearCount,
                            locationLabel = pulse?.locationLabel ?: prev.locationLabel,
                        ),
                    )
                }
            }
            runCatching { NammaWidget().updateAll(context) }
        }

        /** Enqueues the 15-minute periodic refresh (idempotent — KEEP avoids resets). */
        fun schedule(context: Context) {
            val request = PeriodicWorkRequestBuilder<HomeWidgetWorker>(15, TimeUnit.MINUTES)
                .setConstraints(
                    Constraints.Builder()
                        .setRequiredNetworkType(NetworkType.CONNECTED)
                        .build(),
                )
                .build()
            WorkManager.getInstance(context)
                .enqueueUniquePeriodicWork(UNIQUE_NAME, ExistingPeriodicWorkPolicy.KEEP, request)
        }

        fun cancel(context: Context) {
            WorkManager.getInstance(context).cancelUniqueWork(UNIQUE_NAME)
        }
    }
}
