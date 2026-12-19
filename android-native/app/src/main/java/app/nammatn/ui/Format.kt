package app.nammatn.ui

import java.time.Duration
import java.time.Instant
import java.time.OffsetDateTime
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.util.Locale

/** Parses the backend's ISO-8601 timestamps, tolerating a few shapes. */
fun parseInstant(raw: String?): Instant? {
    if (raw.isNullOrBlank()) return null
    return runCatching { Instant.parse(raw) }
        .recoverCatching { OffsetDateTime.parse(raw).toInstant() }
        .getOrNull()
}

/**
 * "just now", "5m", "3h", "2d", or an absolute date — mirrors the iOS relative label.
 * `justNowLabel` is the only human-readable token, so callers in a Compose scope pass
 * the localized `R.string.time_just_now`; the English default keeps non-UI callers safe.
 */
fun relativeTime(raw: String?, justNowLabel: String = "just now"): String {
    val instant = parseInstant(raw) ?: return ""
    val now = Instant.now()
    val d = Duration.between(instant, now)
    val secs = d.seconds
    return when {
        secs < 60 -> justNowLabel
        secs < 3600 -> "${secs / 60}m"
        secs < 86_400 -> "${secs / 3600}h"
        secs < 604_800 -> "${secs / 86_400}d"
        else -> {
            val fmt = DateTimeFormatter.ofPattern("d MMM", Locale.getDefault()).withZone(ZoneId.systemDefault())
            fmt.format(instant)
        }
    }
}

fun absoluteDate(raw: String?): String {
    val instant = parseInstant(raw) ?: return ""
    val fmt = DateTimeFormatter.ofPattern("d MMM yyyy", Locale.getDefault()).withZone(ZoneId.systemDefault())
    return fmt.format(instant)
}
