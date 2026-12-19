package app.nammatn.data.outbox

import kotlinx.serialization.Serializable

/**
 * A report queued for (re)submission by [ReportOutboxRepository]. The photo bytes
 * live in a sibling `.jpg` file (path = [photoFile]); this record only carries the
 * text payload + bookkeeping so the metadata JSON stays small. Mirrors the iOS
 * `PendingReport`.
 */
@Serializable
data class PendingReport(
    val id: String,
    /** The string field map handed to `IssuesService.createReport`. */
    val payload: Map<String, String>,
    /** Absolute path to the persisted photo bytes for this report. */
    val photoFile: String,
    val queuedAt: Long,
    /**
     * Stable de-dup token sent as the `Idempotency-Key` header on every `POST /issues`
     * replay of this report. Assigned ONCE at enqueue time and persisted, so a submit
     * retried after a flaky network (or replayed by [ReportOutboxWorker]) is collapsed
     * by the backend into a single issue instead of creating duplicates. Defaulted so
     * any queue serialized by an older build still decodes; [ReportOutboxRepository]
     * backfills a missing key on read.
     */
    val idempotencyKey: String = "",
)
