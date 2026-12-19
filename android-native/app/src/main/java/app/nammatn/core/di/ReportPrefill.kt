package app.nammatn.core.di

/**
 * Pre-fill for the report flow, coming from outside the form: a
 * `https://nammatn.in/report?…` App Link (P0-4) or a "Report an issue here" tap on a
 * government facility on the map (F-10). Mirrors the query parameters the web
 * report form (`report-issue.component.ts`) accepts, so the same link behaves the
 * same in the browser and in the app.
 *
 * Consumed once by the report screen (see [AppContainer.pendingReportPrefill]).
 */
data class ReportPrefill(
    /** Category slug to pre-select (e.g. `public-health`, `mining-quarrying`). */
    val category: String? = null,
    /** Quarry / lease id from a mines page — always reported privately. */
    val mineralAssetId: Int? = null,
    /** Hospital the report is about (links the issue to that hospital's page). */
    val hospitalId: Int? = null,
    /** Police station the report is about. */
    val policeStationId: Int? = null,
    /** Display name of the facility / place, used as the location text. */
    val locationText: String? = null,
    val latitude: Double? = null,
    val longitude: Double? = null,
) {
    val hasLocation: Boolean get() = latitude != null && longitude != null

    val isEmpty: Boolean
        get() = category == null && mineralAssetId == null && hospitalId == null &&
            policeStationId == null && locationText == null && !hasLocation
}
