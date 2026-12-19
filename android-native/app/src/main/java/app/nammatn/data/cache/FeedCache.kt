package app.nammatn.data.cache

import android.content.Context
import app.nammatn.data.model.Issue
import app.nammatn.data.service.FeedScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.Json
import java.io.File

/**
 * Disk snapshot of the *first page* of the feed, one file per [FeedScope]. This is
 * deliberately not a real cache layer (no Room/Paging) — just enough persistence so
 * [app.nammatn.feature.feed.FeedViewModel] can paint something on a cold start before
 * the network responds, and can fall back to a "last known good" list when offline.
 *
 * Persistence layout: filesDir/feed_cache/feed_<scope>.json — a plain JSON array of
 * [Issue], capped to [MAX_ITEMS] entries. Never throws: a missing or corrupt file is
 * treated as an empty cache.
 */
class FeedCache internal constructor(baseDir: File) {

    /** Production entry point: cache lives under filesDir/feed_cache/. */
    constructor(context: Context) : this(File(context.filesDir, "feed_cache"))

    private val dir = baseDir.apply { mkdirs() }
    private val json = Json { ignoreUnknownKeys = true }

    private fun fileFor(scope: FeedScope) = File(dir, "feed_${scope.wire}.json")

    /** Reads the cached first page for [scope], or an empty list if none/corrupt. */
    suspend fun load(scope: FeedScope): List<Issue> = withContext(Dispatchers.IO) {
        runCatching {
            val file = fileFor(scope)
            if (!file.exists()) emptyList()
            else json.decodeFromString<List<Issue>>(file.readText())
        }.getOrDefault(emptyList())
    }

    /** Persists the first [MAX_ITEMS] of [items] as the snapshot for [scope]. */
    suspend fun save(scope: FeedScope, items: List<Issue>) = withContext(Dispatchers.IO) {
        runCatching {
            fileFor(scope).writeText(json.encodeToString(items.take(MAX_ITEMS)))
        }
    }

    companion object {
        private const val MAX_ITEMS = 40
    }
}
