package app.nammatn.data.outbox

import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.io.File

/**
 * Unit tests for the offline report outbox. Uses the internal File-dir constructor
 * so no Android Context (and thus no Robolectric) is needed — these run on the plain
 * JVM under `testDebugUnitTest`.
 */
class ReportOutboxRepositoryTest {

    @get:Rule
    val tmp = TemporaryFolder()

    private lateinit var dir: File

    @Before
    fun setUp() {
        dir = tmp.newFolder("outbox")
    }

    private fun repo() = ReportOutboxRepository(dir)

    @Test
    fun enqueue_persistsPayloadPhotoAndBumpsCount() = runTest {
        val r = repo()
        assertEquals(0, r.count.value)

        val payload = mapOf("categorySlug" to "roads-potholes", "title" to "Pothole")
        val photo = byteArrayOf(1, 2, 3, 4, 5)
        val id = r.enqueue(payload, photo)

        // Count + metadata reflect the new item.
        assertEquals(1, r.count.value)
        val items = r.all()
        assertEquals(1, items.size)
        assertEquals(id, items[0].id)
        assertEquals(payload, items[0].payload)

        // Photo bytes round-trip from disk.
        assertTrue(File(items[0].photoFile).exists())
        assertArrayEquals(photo, r.photoBytes(items[0]))
    }

    @Test
    fun remove_dequeuesOnSuccessAndDeletesPhoto() = runTest {
        val r = repo()
        val id = r.enqueue(mapOf("title" to "A"), byteArrayOf(9))
        assertNotNull(id)
        val photoFile = File(r.all()[0].photoFile)
        assertTrue(photoFile.exists())

        // Simulate a successful send: the item is removed.
        r.remove(id!!)

        assertEquals(0, r.count.value)
        assertTrue(r.all().isEmpty())
        assertFalse("photo file should be cleaned up", photoFile.exists())
    }

    @Test
    fun queue_survivesProcessRestart() = runTest {
        // First "process": enqueue two reports.
        val first = repo()
        first.enqueue(mapOf("title" to "one"), byteArrayOf(1))
        val keepId = first.enqueue(mapOf("title" to "two"), byteArrayOf(2, 2))
        assertEquals(2, first.count.value)

        // Second "process": a brand-new instance reads the persisted queue from disk.
        val reborn = repo()
        assertEquals(2, reborn.count.value)
        assertEquals(2, reborn.all().size)

        // Photo bytes are still recoverable after the "restart".
        val kept = reborn.all().first { it.id == keepId }
        assertNotNull(reborn.photoBytes(kept))
        assertArrayEquals(byteArrayOf(2, 2), reborn.photoBytes(kept))
    }

    @Test
    fun remove_isIdempotentForUnknownId() = runTest {
        val r = repo()
        r.enqueue(mapOf("title" to "A"), byteArrayOf(1))
        // Removing an id that isn't queued must not throw or corrupt the queue.
        r.remove("does-not-exist")
        assertEquals(1, r.count.value)
    }

    @Test
    fun enqueue_assignsNonBlankIdempotencyKey() = runTest {
        val r = repo()
        r.enqueue(mapOf("title" to "A"), byteArrayOf(1))
        val key = r.all()[0].idempotencyKey
        assertTrue("idempotency key must be assigned at enqueue", key.isNotBlank())
    }

    @Test
    fun idempotencyKey_isStableAcrossReplaysAndRestart() = runTest {
        // The C7 guarantee: the SAME queued report always replays with the SAME
        // Idempotency-Key, so a retried POST /issues can never create a duplicate.
        val first = repo()
        val id = first.enqueue(mapOf("title" to "Pothole"), byteArrayOf(7))
        val originalKey = first.all().first { it.id == id }.idempotencyKey

        // Reading the queue again in the same process yields the identical key
        // (mirrors the worker re-reading `all()` before each replay attempt).
        assertEquals(originalKey, first.all().first { it.id == id }.idempotencyKey)

        // And it survives process death: a fresh instance reading the persisted
        // queue replays with the very same key.
        val reborn = repo()
        assertEquals(originalKey, reborn.all().first { it.id == id }.idempotencyKey)
    }

    @Test
    fun idempotencyKey_isUniquePerReport() = runTest {
        val r = repo()
        val a = r.enqueue(mapOf("title" to "A"), byteArrayOf(1))
        val b = r.enqueue(mapOf("title" to "B"), byteArrayOf(2))
        val keyA = r.all().first { it.id == a }.idempotencyKey
        val keyB = r.all().first { it.id == b }.idempotencyKey
        // Two distinct reports must NOT share a key (that would collapse them into one).
        assertNotEquals(keyA, keyB)
    }

    @Test
    fun legacyQueueWithoutKey_isBackfilledStably() = runTest {
        // A queue serialized by a pre-idempotency build has no `idempotencyKey`.
        // Decoding must backfill a non-blank, stable key (derived from the item id).
        val index = File(dir, "index.json")
        index.writeText(
            """[{"id":"legacy-1","payload":{"title":"Old"},"photoFile":"/tmp/x.jpg","queuedAt":1}]""",
        )
        val r = repo()
        val item = r.all().single()
        assertTrue("legacy item must get a key", item.idempotencyKey.isNotBlank())
        // Stable: the same on a subsequent read.
        assertEquals(item.idempotencyKey, r.all().single().idempotencyKey)
    }

    @Test
    fun enqueue_skipsDiskWriteForAllConfidentialCategories() = runTest {
        val r = repo()
        for (slug in listOf("women-safety", "crime-reporting", "corruption-bribery", "mining-quarrying")) {
            val payload = mapOf("categorySlug" to slug, "title" to "Confidential")
            assertEquals(null, r.enqueue(payload, byteArrayOf(1, 2, 3)))
            assertTrue(app.nammatn.feature.report.ReportUiState(categorySlug = slug).isSensitive)
        }
        val id = r.enqueue(mapOf("category" to "crime-reporting"), byteArrayOf(1))

        // A sensitive report is never persisted in plaintext: no id, no queued item.
        assertEquals(null, id)
        assertEquals(0, r.count.value)
        assertTrue(r.all().isEmpty())
    }
}
