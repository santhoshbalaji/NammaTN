package app.nammatn.feature.wardalert

import android.content.Context

/**
 * Persisted state for the opt-in ward-alert feature (default OFF). Holds whether the
 * user has enabled alerts and a high-water mark of the newest issue id we've already
 * notified about, so a background check only surfaces *new* nearby issues.
 *
 * Plain SharedPreferences (not the encrypted token store) — none of this is sensitive,
 * and the [WardAlertWorker] needs cheap synchronous access from a background thread.
 */
class WardAlertPreferences(context: Context) {

    private val prefs = context.applicationContext
        .getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)

    /** Master opt-in. Defaults to false — the feature is strictly opt-in. */
    var enabled: Boolean
        get() = prefs.getBoolean(KEY_ENABLED, false)
        set(value) = prefs.edit().putBoolean(KEY_ENABLED, value).apply()

    /**
     * The highest issue id we've already alerted on. Issues with a larger id are
     * "new" and trigger a notification. 0 means "not yet seeded".
     */
    var lastNotifiedIssueId: Int
        get() = prefs.getInt(KEY_LAST_ID, 0)
        set(value) = prefs.edit().putInt(KEY_LAST_ID, value).apply()

    /** True before the first background sweep has seeded the high-water mark. */
    val needsSeeding: Boolean get() = lastNotifiedIssueId == 0

    private companion object {
        const val PREFS_NAME = "ward_alerts"
        const val KEY_ENABLED = "enabled"
        const val KEY_LAST_ID = "last_notified_issue_id"
    }
}
