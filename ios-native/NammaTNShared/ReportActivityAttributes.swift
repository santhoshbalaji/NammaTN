import Foundation
import ActivityKit

// ActivityKit attributes for an open report's Live Activity, shared by the app
// (which starts/updates the Activity) and the widget extension (which renders it
// on the Lock Screen and in the Dynamic Island). One file, one type — no drift.

public struct ReportActivityAttributes: ActivityAttributes {
    public typealias ContentState = ProgressState

    /// Fixed for the life of the Activity.
    public let issueId: Int
    public let title: String

    public init(issueId: Int, title: String) {
        self.issueId = issueId
        self.title = title
    }

    /// The mutable part — the report's position in the 5-stage civic lifecycle.
    /// `stage` is 0…4 (Reported → Resolved); `confirms` drives the verification
    /// sub-label. Mirrors `IssueProgressTimeline` in the app.
    public struct ProgressState: Codable, Hashable, Sendable {
        public var stage: Int
        public var confirms: Int
        public var statusLabel: String

        public init(stage: Int, confirms: Int, statusLabel: String) {
            self.stage = max(0, min(stage, 4))
            self.confirms = confirms
            self.statusLabel = statusLabel
        }

        public static let stageCount = 5

        public var stageTitle: String {
            switch stage {
            case 0:  return "Reported"
            case 1:  return "Community verification"
            case 2:  return "Department response"
            case 3:  return "Reporter marks it fixed"
            default: return "Resolved"
            }
        }

        /// 0.0…1.0 fraction for progress bars.
        public var fraction: Double {
            Double(stage) / Double(Self.stageCount - 1)
        }
    }
}
