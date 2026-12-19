package app.nammatn.data.outbox

import android.content.Context
import app.nammatn.data.model.isConfidentialIssueCategory
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.serialization.json.Json
import java.io.File
import java.util.UUID

/**
 * Disk-backed queue for civic reports filed while offline / on a weak signal.
 *
 * Persistence layout (survives process death and app restarts):
 *   filesDir/outbox/index.json     — serialized List<PendingReport> metadata
 *   filesDir/outbox/<id>.jpg       — the raw photo bytes for each queued report
 *
 * A submit is never lost: the bytes are flushed to disk *before* the immediate
 * network attempt, and only removed once the backend confirms creation. The
 * [ReportOutboxWorker] replays the queue on the next CONNECTED window.
 *
 * Mirrors the semantics of the iOS `ReportOutbox` actor (enqueue / flush / count),
 * trading its in-memory `imageData` for on-disk files so large photos don't bloat
 * the metadata blob.
 */
class ReportOutboxRepository internal constructor(baseDir: File) {

    /** Production entry point: queue lives under filesDir/outbox/. */
    constructor(context: Context) : this(File(context.filesDir, "outbox"))

    private val dir = baseDir.apply { mkdirs() }
    private val indexFile = File(dir, "index.json")
    private val json = Json { ignoreUnknownKeys = true; encodeDefaults = true }
    private val mutex = Mutex()

    private val _count = MutableStateFlow(diskItems().size)
    /** Number of reports currently waiting to be sent. Observed on app launch. */
    val count: StateFlow<Int> = _count.asStateFlow()

    /**
     * Persists a report (payload + photo bytes) to disk and returns its id. Safe to
     * call from any thread. The returned id is the metadata/file key.
     *
     * Returns `null` (and writes nothing) when [payload] is a confidential-category
     * report: those contents must never sit in plaintext on disk, since the outbox
     * has no encryption-at-rest of its own. The caller (ReportViewModel) already
     * treats a null id as "not queued" — an offline sensitive report simply isn't
     * retried, rather than being persisted unprotected.
     */
    suspend fun enqueue(payload: Map<String, String>, photoBytes: ByteArray): String? {
        if (isSensitive(payload)) return null
        return mutex.withLock {
            val id = UUID.randomUUID().toString()
            val photoFile = File(dir, "$id.jpg")
            photoFile.writeBytes(photoBytes)
            val items = diskItems() + PendingReport(
                id = id,
                payload = payload,
                photoFile = photoFile.absolutePath,
                queuedAt = System.currentTimeMillis(),
                // Stable de-dup token: assigned once here, persisted, and resent verbatim
                // on every replay so a retried submit never creates a duplicate issue.
                idempotencyKey = UUID.randomUUID().toString(),
            )
            writeIndex(items)
            _count.value = items.size
            id
        }
    }

    /** All queued reports, oldest first. */
    suspend fun all(): List<PendingReport> = mutex.withLock { diskItems() }

    /** Reads the photo bytes for a queued report (null if the file vanished). */
    fun photoBytes(item: PendingReport): ByteArray? =
        File(item.photoFile).takeIf { it.exists() }?.readBytes()

    /** Removes a successfully sent report and its photo file. */
    suspend fun remove(id: String) = mutex.withLock {
        val items = diskItems()
        items.firstOrNull { it.id == id }?.let { runCatching { File(it.photoFile).delete() } }
        val remaining = items.filterNot { it.id == id }
        writeIndex(remaining)
        _count.value = remaining.size
    }

    // ---- Persistence ----

    /** Mirrors ReportViewModel's `isSensitive` check on the same field key. */
    private fun isSensitive(payload: Map<String, String>): Boolean =
        isConfidentialIssueCategory(payload["categorySlug"] ?: payload["category"])

    private fun diskItems(): List<PendingReport> =
        runCatching {
            if (!indexFile.exists()) emptyList()
            else json.decodeFromString<List<PendingReport>>(indexFile.readText())
                // Backfill a de-dup token for any item queued by a pre-idempotency
                // build (empty key). Derived from the stable item id so it's the same
                // on every read — i.e. still a *stable* key for that report.
                .map { if (it.idempotencyKey.isBlank()) it.copy(idempotencyKey = it.id) else it }
        }.getOrDefault(emptyList())

    private fun writeIndex(items: List<PendingReport>) {
        runCatching { indexFile.writeText(json.encodeToString(items)) }
    }
}
