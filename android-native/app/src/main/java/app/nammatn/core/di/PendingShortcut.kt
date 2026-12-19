package app.nammatn.core.di

/**
 * A deferred navigation request coming from outside the normal in-app flow — a
 * launcher App Shortcut or a share intent — captured by MainActivity and applied by
 * MainScaffold once the session is ready.
 *
 * Lives in `core.di` (next to [AppContainer], which holds the pending-shortcut flow)
 * rather than `navigation` to avoid a package import cycle: `navigation` already
 * depends on `core.di` for [LocalAppContainer].
 */
sealed interface PendingShortcut {
    /** Open the report flow (optionally pre-filled with a shared photo). */
    data object Report : PendingShortcut

    /** Open the report flow with the women-safety (sensitive) category pre-selected. */
    data object ReportSensitive : PendingShortcut

    /** Jump to the user's own reports (the Profile tab hosts "My reports"). */
    data object MyReports : PendingShortcut
}

/** Intent action constants for the static App Shortcuts, matched in MainActivity. */
object ShortcutActions {
    const val REPORT = "app.nammatn.action.REPORT"
    const val REPORT_SENSITIVE = "app.nammatn.action.REPORT_SENSITIVE"
    const val MY_REPORTS = "app.nammatn.action.MY_REPORTS"
}
