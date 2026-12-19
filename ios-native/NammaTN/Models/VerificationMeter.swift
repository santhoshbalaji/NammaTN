import Foundation

/// Community-verification summary for an issue card / detail — the native port of
/// the web board's `verifyPanel` (src/app/pages/issues/issues-list.component.ts,
/// PR #129). Reads the report gate in report-phase statuses and the fix gate in
/// fix-phase ones, so the meter always shows the confirmations that matter now.
struct VerificationMeterState: Equatable, Sendable {
    /// Confirmations needed to verify a report (or a fix) — the backend's gate.
    static let threshold = 3

    enum Tone: Equatable, Sendable { case pending, good, bad, fix }

    /// Which vote gate a "Help verify" / "Confirm fix" action should cast on.
    let gate: String          // "report" | "fix"
    let tone: Tone
    /// English key for the state label ("Needs verification", "Fix reported", …).
    let labelKey: String
    /// English key for the call to action ("Help verify", "Confirm fix", …).
    let ctaKey: String
    /// Settled states (verified / disputed / resolved) hide the N/3 meter.
    let settled: Bool
    let confirms: Int
    let disputes: Int

    var total: Int { Self.threshold }
    /// Filled meter segments, capped at the threshold.
    var current: Int { min(max(confirms, 0), Self.threshold) }
    /// True when the card should offer the vote action (an open gate).
    var canHelpVerify: Bool { !settled }

    init(displayStatus: IssueDisplayStatus, reportConfirms: Int, reportDisputes: Int,
         fixConfirms: Int, fixDisputes: Int) {
        let fixPhase = displayStatus == .fixPending || displayStatus == .fixDisputed || displayStatus == .resolved
        gate = fixPhase ? "fix" : "report"
        confirms = fixPhase ? fixConfirms : reportConfirms
        disputes = fixPhase ? fixDisputes : reportDisputes
        switch displayStatus {
        case .unverified, .unknown:
            tone = .pending; labelKey = "Needs verification"; ctaKey = "Help verify"; settled = false
        case .verified:
            tone = .good; labelKey = "Community verified"; ctaKey = "View report"; settled = true
        case .disputed:
            tone = .bad; labelKey = "Disputed"; ctaKey = "Review"; settled = true
        case .fixPending:
            tone = .fix; labelKey = "Fix reported"; ctaKey = "Confirm fix"; settled = false
        case .fixDisputed:
            tone = .bad; labelKey = "Fix disputed"; ctaKey = "Review"; settled = true
        case .resolved:
            tone = .good; labelKey = "Resolved"; ctaKey = "View report"; settled = true
        }
    }
}
