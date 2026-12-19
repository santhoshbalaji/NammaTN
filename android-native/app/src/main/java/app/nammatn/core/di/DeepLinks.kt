package app.nammatn.core.di

import java.net.URI
import java.net.URLDecoder

/** Where an incoming link or notification tap should take the user. */
sealed interface DeepLinkTarget {
    /**
     * Open one issue (`/issues/{id}`, the X share card `/i/{id}`, or a push tap).
     * [section] names an anchor to scroll to once loaded (e.g. [DeepLinks.SECTION_X]).
     */
    data class Issue(val id: Int, val section: String? = null) : DeepLinkTarget

    /** Open the report flow, optionally pre-filled (`/report?category=…`). */
    data class Report(val prefill: ReportPrefill) : DeepLinkTarget
}

/**
 * Pure (JVM-testable) parsing of the App Links and notification extras the app
 * accepts. Deliberately avoids `android.net.Uri` so it runs in plain unit tests;
 * [app.nammatn.MainActivity] just hands it strings.
 */
object DeepLinks {

    private val hosts = setOf("nammatn.in", "www.nammatn.in")

    /** Anchor of the "Hold officials accountable on X" section on issue detail. */
    const val SECTION_X = "x"

    /** Notification types that open the issue at the X section. */
    private val xNotificationTypes = setOf("x_escalation_due", "x_official_response")

    /** The issue section a notification of [type] should open at, if any. */
    fun sectionForNotificationType(type: String?): String? =
        if (type != null && type in xNotificationTypes) SECTION_X else null

    private val sections = setOf(SECTION_X)

    /**
     * Parses an `https://nammatn.in/...` link:
     *  - `/issues/{id}`            → [DeepLinkTarget.Issue] (`#x` → [SECTION_X])
     *  - `/i/{id}` (X share card)   → [DeepLinkTarget.Issue] (the `?s=` stage hint is ignored)
     *  - `/report?category=&mineralAssetId=&hospitalId=&policeStationId=&lat=&lng=&locationText=`
     *                               → [DeepLinkTarget.Report]
     * Returns null for anything else (other hosts, list pages, malformed ids).
     */
    fun parse(url: String?): DeepLinkTarget? {
        if (url.isNullOrBlank()) return null
        val uri = runCatching { URI(url.trim()) }.getOrNull() ?: return null
        val scheme = uri.scheme?.lowercase()
        if (scheme != "https" && scheme != "http") return null
        if (uri.host?.lowercase() !in hosts) return null

        val segments = (uri.rawPath ?: "").split('/').filter { it.isNotEmpty() }
        if (segments.isEmpty()) return null
        return when (segments[0]) {
            "issues", "i" -> segments.getOrNull(1)?.let(::positiveInt)?.let {
                DeepLinkTarget.Issue(it, uri.rawFragment?.lowercase()?.takeIf { f -> f in sections })
            }
            "report" -> if (segments.size == 1) DeepLinkTarget.Report(reportPrefill(query(uri.rawQuery))) else null
            else -> null
        }
    }

    /**
     * Issue id carried in a notification's extras. When the app is in the background,
     * the system tray shows an FCM `notification` push itself and a tap starts the
     * launcher activity with the push `data` map copied into the intent extras
     * (`issueId`, `type`, …) — no `intent.data`. [get] reads one extra by key; values
     * arrive as strings but an Int is tolerated too.
     */
    fun issueIdFromExtras(get: (String) -> Any?): Int? {
        for (key in listOf("issueId", "issue_id")) {
            val id = when (val v = get(key)) {
                is Int -> v.takeIf { it > 0 }
                is Long -> v.toInt().takeIf { it > 0 }
                is String -> positiveInt(v.trim())
                else -> null
            }
            if (id != null) return id
        }
        return null
    }

    /**
     * Resolves the target of an incoming intent: the App Link URL first, then (for a
     * background push tap) the notification extras, whose `type` picks the section
     * (X notifications open at the X section).
     */
    fun resolve(dataUrl: String?, extra: (String) -> Any?): DeepLinkTarget? =
        parse(dataUrl) ?: issueIdFromExtras(extra)?.let {
            DeepLinkTarget.Issue(it, sectionForNotificationType(extra("type") as? String))
        }

    internal fun reportPrefill(q: Map<String, String>): ReportPrefill {
        val lat = q["lat"]?.toDoubleOrNull()?.takeIf { it.isFinite() && it != 0.0 && it in -90.0..90.0 }
        val lng = q["lng"]?.toDoubleOrNull()?.takeIf { it.isFinite() && it != 0.0 && it in -180.0..180.0 }
        val bothCoords = lat != null && lng != null
        return ReportPrefill(
            category = q["category"]?.trim()?.takeIf { it.matches(SLUG) },
            mineralAssetId = q["mineralAssetId"]?.let(::positiveInt),
            hospitalId = q["hospitalId"]?.let(::positiveInt),
            policeStationId = q["policeStationId"]?.let(::positiveInt),
            locationText = (q["locationText"] ?: q["facility"] ?: q["station"])
                ?.trim()?.takeIf { it.isNotEmpty() }?.take(200),
            latitude = if (bothCoords) lat else null,
            longitude = if (bothCoords) lng else null,
        )
    }

    private val SLUG = Regex("^[a-z0-9][a-z0-9-]{0,63}$")

    private fun positiveInt(s: String): Int? = s.toIntOrNull()?.takeIf { it > 0 }

    private fun query(raw: String?): Map<String, String> {
        if (raw.isNullOrEmpty()) return emptyMap()
        val out = linkedMapOf<String, String>()
        raw.split('&').forEach { pair ->
            if (pair.isEmpty()) return@forEach
            val k = pair.substringBefore('=')
            val v = if ('=' in pair) pair.substringAfter('=') else ""
            val key = runCatching { URLDecoder.decode(k, "UTF-8") }.getOrNull() ?: return@forEach
            val value = runCatching { URLDecoder.decode(v, "UTF-8") }.getOrNull() ?: return@forEach
            if (key !in out) out[key] = value
        }
        return out
    }
}
