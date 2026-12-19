import Foundation
import ActivityKit

// Starts / updates / ends the open-report Live Activity. The app calls
// `sync(with:)` whenever an issue's detail is loaded or its state changes; the
// manager creates the Activity the first time and updates it thereafter. Inert
// (no-op) when the user has Live Activities disabled.
@MainActor
enum LiveActivityManager {

    /// Map an `IssueDetail` to the 0…4 lifecycle stage the Live Activity shows.
    private static func progress(for detail: IssueDetail) -> ReportActivityAttributes.ProgressState {
        let stage: Int
        if detail.resolved {
            stage = 4
        } else if detail.fixClaimed {
            stage = 3
        } else if detail.reportVerified {
            stage = 2
        } else if detail.reportConfirms > 0 {
            stage = 1
        } else {
            stage = 0
        }
        return .init(stage: stage,
                     confirms: detail.reportConfirms,
                     statusLabel: detail.displayStatus.label)
    }

    /// Create the Activity if needed, otherwise update the existing one. Only
    /// tracks issues the signed-in user reported, and never while resolved-on-open
    /// (nothing left to follow).
    static func sync(with detail: IssueDetail) {
        guard ActivityAuthorizationInfo().areActivitiesEnabled else { return }
        guard detail.isReporter else { return }

        // Pass only Sendable values across the boundary; the non-Sendable `Activity`
        // is fetched and used entirely inside the nonisolated worker (Swift 6 safe).
        let state = progress(for: detail)
        let issueId = detail.id
        let title = detail.title

        Task.detached {
            await applySync(issueId: issueId, title: title, state: state)
        }
    }

    /// All ActivityKit access happens here, off the main actor, so the non-Sendable
    /// `Activity` instances never cross an isolation boundary.
    private nonisolated static func applySync(
        issueId: Int,
        title: String,
        state: ReportActivityAttributes.ProgressState
    ) async {
        let content = ActivityKit.ActivityContent(state: state, staleDate: nil)

        if let existing = Activity<ReportActivityAttributes>.activities.first(where: {
            $0.attributes.issueId == issueId
        }) {
            await existing.update(content)
            // Finished — let it linger briefly on the Lock Screen, then dismiss.
            if state.stage >= 4 {
                await existing.end(content, dismissalPolicy: .after(.now + 60))
            }
            return
        }

        // Don't start a fresh Activity for an already-resolved report.
        guard state.stage < 4 else { return }

        let attributes = ReportActivityAttributes(issueId: issueId, title: title)
        do {
            _ = try Activity.request(attributes: attributes, content: content, pushType: nil)
        } catch {
            // Throttled / disabled — non-fatal.
            print("[NammaTN] Live Activity start failed: \(error.localizedDescription)")
        }
    }

    /// End every tracked Activity (e.g. on sign-out).
    static func endAll() {
        Task.detached {
            for activity in Activity<ReportActivityAttributes>.activities {
                await activity.end(nil, dismissalPolicy: .immediate)
            }
        }
    }
}
