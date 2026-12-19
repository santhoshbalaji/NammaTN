package app.nammatn.feature.widget

import android.content.Context

/**
 * The small snapshot the home-screen Glance widget renders. Written by the app
 * (FeedViewModel when the near-pulse loads) and by [HomeWidgetWorker] (periodic
 * background refresh), read by [NammaWidget] when Glance composes.
 *
 * Backed by plain [android.content.SharedPreferences] rather than Glance's own
 * state so the *app* process can update it cheaply from anywhere; after writing,
 * callers trigger a recomposition via [HomeWidgetUpdater.refresh].
 */
data class HomeWidgetSnapshot(
    val signedIn: Boolean = false,
    val myReports: Int = 0,
    val nearCount: Int = 0,
    val locationLabel: String? = null,
    val hasData: Boolean = false,
)

class HomeWidgetRepository(context: Context) {

    private val prefs = context.applicationContext
        .getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)

    fun read(): HomeWidgetSnapshot = HomeWidgetSnapshot(
        signedIn = prefs.getBoolean(KEY_SIGNED_IN, false),
        myReports = prefs.getInt(KEY_MY_REPORTS, 0),
        nearCount = prefs.getInt(KEY_NEAR_COUNT, 0),
        locationLabel = prefs.getString(KEY_LOCATION, null),
        hasData = prefs.getBoolean(KEY_HAS_DATA, false),
    )

    fun write(snapshot: HomeWidgetSnapshot) {
        prefs.edit()
            .putBoolean(KEY_SIGNED_IN, snapshot.signedIn)
            .putInt(KEY_MY_REPORTS, snapshot.myReports)
            .putInt(KEY_NEAR_COUNT, snapshot.nearCount)
            .putString(KEY_LOCATION, snapshot.locationLabel)
            .putBoolean(KEY_HAS_DATA, true)
            .apply()
    }

    /**
     * Merges fresh near-me data into the existing snapshot without touching the
     * "My reports" count — used when the feed loads its near-pulse and we want the
     * widget to reflect it immediately, without a second network round-trip.
     */
    fun updateNearPulse(signedIn: Boolean, nearCount: Int, locationLabel: String?) {
        val prev = read()
        write(
            prev.copy(
                signedIn = signedIn,
                nearCount = nearCount,
                locationLabel = locationLabel ?: prev.locationLabel,
            ),
        )
    }

    /** Clears the snapshot on sign-out so the widget falls back to its empty state. */
    fun clear() {
        prefs.edit().clear().apply()
    }

    private companion object {
        const val PREFS_NAME = "home_widget"
        const val KEY_SIGNED_IN = "signed_in"
        const val KEY_MY_REPORTS = "my_reports"
        const val KEY_NEAR_COUNT = "near_count"
        const val KEY_LOCATION = "location_label"
        const val KEY_HAS_DATA = "has_data"
    }
}
