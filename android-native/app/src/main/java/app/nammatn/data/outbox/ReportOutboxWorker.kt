package app.nammatn.data.outbox

import android.content.Context
import androidx.work.BackoffPolicy
import androidx.work.Constraints
import androidx.work.CoroutineWorker
import androidx.work.ExistingWorkPolicy
import androidx.work.NetworkType
import androidx.work.OneTimeWorkRequestBuilder
import androidx.work.WorkManager
import androidx.work.WorkerParameters
import app.nammatn.NammaTNApplication
import app.nammatn.core.network.ApiError
import java.util.concurrent.TimeUnit

/**
 * Replays queued reports through the existing presign → PUT → POST /issues flow
 * ([app.nammatn.data.service.IssuesService.createReport]). Scheduled with a
 * CONNECTED constraint + exponential backoff so a report filed offline is delivered
 * the moment the network returns, and never dropped.
 *
 * Each item is removed from the outbox only after the backend confirms creation.
 * Permanent (4xx) failures are dropped so they don't wedge the queue forever;
 * transient/network failures keep the item and ask WorkManager to [Result.retry].
 */
class ReportOutboxWorker(
    appContext: Context,
    params: WorkerParameters,
) : CoroutineWorker(appContext, params) {

    override suspend fun doWork(): Result {
        val app = applicationContext as? NammaTNApplication ?: return Result.success()
        val outbox = app.container.reportOutbox
        val issues = app.container.issuesService

        val pending = outbox.all()
        if (pending.isEmpty()) return Result.success()

        var retryNeeded = false
        for (item in pending) {
            val bytes = outbox.photoBytes(item)
            if (bytes == null) {
                // Photo file is gone — the report can never be sent; drop it.
                outbox.remove(item.id)
                continue
            }
            try {
                // Replay with the item's STABLE idempotency key so a report sent on a
                // previous (timed-out) attempt isn't duplicated by this retry.
                issues.createReport(item.payload, bytes, item.idempotencyKey)
                outbox.remove(item.id)
            } catch (e: ApiError) {
                if (e.statusCode == null) {
                    // Network/offline — keep it and let WorkManager retry.
                    retryNeeded = true
                } else if (e.statusCode in 400..499) {
                    // Rejected by the server (bad payload, etc.) — won't succeed on
                    // retry, so drop it rather than loop forever.
                    outbox.remove(item.id)
                } else {
                    // 5xx / other server hiccup — retry later.
                    retryNeeded = true
                }
            } catch (e: Exception) {
                retryNeeded = true
            }
        }
        return if (retryNeeded) Result.retry() else Result.success()
    }

    companion object {
        private const val UNIQUE_NAME = "report-outbox"

        /**
         * Enqueues a single CONNECTED-gated run, coalescing with any already-pending
         * one (APPEND_OR_REPLACE keeps a fresh attempt without piling up duplicates).
         */
        fun schedule(context: Context) {
            val request = OneTimeWorkRequestBuilder<ReportOutboxWorker>()
                .setConstraints(
                    Constraints.Builder()
                        .setRequiredNetworkType(NetworkType.CONNECTED)
                        .build(),
                )
                .setBackoffCriteria(BackoffPolicy.EXPONENTIAL, 30, TimeUnit.SECONDS)
                .build()
            WorkManager.getInstance(context)
                .enqueueUniqueWork(UNIQUE_NAME, ExistingWorkPolicy.APPEND_OR_REPLACE, request)
        }
    }
}
