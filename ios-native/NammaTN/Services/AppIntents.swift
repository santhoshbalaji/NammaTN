import AppIntents
import SwiftUI

// App Intents + Shortcuts so "Report an issue" and "Track my reports" surface in
// Spotlight, the Shortcuts app and Siri, and deep-link into the existing flows.
//
// The intents run out-of-process, so they hand the app a navigation target by
// writing a pending action to the shared App Group; the app consumes it when it
// reaches the foreground (see NammaTNApp.consumePendingIntentAction). Setting
// `openAppWhenRun` brings the app forward.

struct ReportIssueIntent: AppIntent {
    static let title: LocalizedStringResource = "Report an issue"
    static let description = IntentDescription(
        "Open NammaTN and start reporting a civic issue."
    )
    static let openAppWhenRun = true

    @MainActor
    func perform() async throws -> some IntentResult {
        SharedStore.setPendingAction("report")
        return .result()
    }
}

struct TrackReportsIntent: AppIntent {
    static let title: LocalizedStringResource = "Track my reports"
    static let description = IntentDescription(
        "Open NammaTN and see the status of the issues you've reported."
    )
    static let openAppWhenRun = true

    @MainActor
    func perform() async throws -> some IntentResult {
        SharedStore.setPendingAction("track")
        return .result()
    }
}

// Surfaces the intents as ready-made App Shortcuts (no user setup needed).
struct NammaTNShortcuts: AppShortcutsProvider {
    static var appShortcuts: [AppShortcut] {
        AppShortcut(
            intent: ReportIssueIntent(),
            phrases: [
                "Report an issue with \(.applicationName)",
                "File a report in \(.applicationName)",
                "Report a problem with \(.applicationName)"
            ],
            shortTitle: "Report an issue",
            systemImageName: "exclamationmark.bubble.fill"
        )
        AppShortcut(
            intent: TrackReportsIntent(),
            phrases: [
                "Track my reports in \(.applicationName)",
                "Show my reports in \(.applicationName)",
                "Check my \(.applicationName) reports"
            ],
            shortTitle: "Track my reports",
            systemImageName: "checklist"
        )
    }
}
