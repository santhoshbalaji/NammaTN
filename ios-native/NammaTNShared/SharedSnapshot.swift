import Foundation

// Code shared between the main app and the widget extension. Both targets compile
// this file, so the snapshot the app writes is read back by the widget with the
// exact same type — no string keys duplicated across the boundary.

public enum AppGroup {
    /// App Group identifier shared by the app and the widget (declared in BOTH
    /// targets' entitlements). The app writes a small snapshot here after its feed
    /// loads; the widget reads it on its timeline refresh.
    public static let id = "group.in.nammatn.app.shared"

    /// Shared defaults suite, or `.standard` as an inert fallback if the App Group
    /// is unavailable (e.g. entitlement not provisioned) so nothing ever crashes.
    public static var defaults: UserDefaults {
        UserDefaults(suiteName: id) ?? .standard
    }
}

// MARK: - Widget snapshot

/// The minimal data the home-screen widget renders: how many issues the citizen
/// has reported, plus the near/total pulse the feed hero shows. Written by the app
/// after `FeedViewModel`/`ActivityViewModel` load; read by the widget timeline.
public struct ReportSnapshot: Codable, Sendable, Equatable {
    public var myReports: Int
    public var nearCount: Int
    public var total: Int
    public var locationLabel: String?
    public var updatedAt: Date

    public init(myReports: Int = 0, nearCount: Int = 0, total: Int = 0,
                locationLabel: String? = nil, updatedAt: Date = .now) {
        self.myReports = myReports
        self.nearCount = nearCount
        self.total = total
        self.locationLabel = locationLabel
        self.updatedAt = updatedAt
    }

    public static let placeholder = ReportSnapshot(
        myReports: 3, nearCount: 5, total: 1280, locationLabel: "Tamil Nadu"
    )
}

/// Reads/writes `ReportSnapshot` to the shared App Group defaults. Used by the app
/// (writer) and the widget (reader).
public enum SharedStore {
    private static let key = "report_snapshot"

    public static func write(_ snapshot: ReportSnapshot) {
        guard let data = try? JSONEncoder().encode(snapshot) else { return }
        AppGroup.defaults.set(data, forKey: key)
    }

    public static func read() -> ReportSnapshot? {
        guard let data = AppGroup.defaults.data(forKey: key) else { return nil }
        return try? JSONDecoder().decode(ReportSnapshot.self, from: data)
    }

    /// Update only the pulse fields, preserving the my-reports count last written by
    /// the Activity tab (the two writers own different fields).
    public static func updatePulse(near: Int, total: Int, locationLabel: String?) {
        var snap = read() ?? ReportSnapshot()
        snap.nearCount = near
        snap.total = total
        snap.locationLabel = locationLabel
        snap.updatedAt = .now
        write(snap)
    }

    /// Update only the my-reports count, preserving the pulse fields.
    public static func updateMyReports(_ count: Int) {
        var snap = read() ?? ReportSnapshot()
        snap.myReports = count
        snap.updatedAt = .now
        write(snap)
    }

    // MARK: - Pending intent action

    private static let actionKey = "pending_intent_action"

    /// Written by an App Intent (which runs out-of-process) to ask the app to
    /// navigate when it next comes to the foreground. Values: "report", "track".
    public static func setPendingAction(_ action: String) {
        AppGroup.defaults.set(action, forKey: actionKey)
    }

    /// Read and clear the pending action. Called by the app on launch/foreground.
    public static func consumePendingAction() -> String? {
        let action = AppGroup.defaults.string(forKey: actionKey)
        AppGroup.defaults.removeObject(forKey: actionKey)
        return action
    }
}
