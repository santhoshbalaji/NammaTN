package app.nammatn.data.model

/** Community confirmations needed to settle a gate (mirrors web `VERIFY_THRESHOLD`). */
const val VERIFY_THRESHOLD = 3

/**
 * Community-verification summary for an issue card / detail (web PR #129,
 * `issues-list.component.ts#verifyPanel`). Reads the report gate while the report
 * itself is being verified and the fix gate once a fix has been claimed, so the meter
 * always shows the confirmations that matter right now.
 */
data class VerifyMeter(
    val phase: Phase,
    val confirms: Int,
    val disputes: Int,
    val total: Int = VERIFY_THRESHOLD,
) {
    enum class Phase {
        /** Report not yet verified — "Needs verification · Help verify". */
        NeedsVerification,

        /** A fix was claimed and awaits confirmation — "Fix reported · Confirm fix". */
        FixReported,

        /** Verified, disputed or resolved: no meter, just the tallies. */
        Settled,
    }

    /** Filled segments of the N/[total] bar (capped at [total]). */
    val current: Int get() = confirms.coerceIn(0, total)

    /** Whether the N/3 meter and the "help verify"/"confirm fix" call to action show. */
    val showsMeter: Boolean get() = phase != Phase.Settled

    companion object {
        fun of(
            status: IssueDisplayStatus,
            reportConfirms: Int,
            reportDisputes: Int,
            fixConfirms: Int,
            fixDisputes: Int,
        ): VerifyMeter {
            val fixPhase = status == IssueDisplayStatus.FixPending ||
                status == IssueDisplayStatus.FixDisputed ||
                status == IssueDisplayStatus.Resolved
            val phase = when (status) {
                IssueDisplayStatus.Unverified, IssueDisplayStatus.Unknown -> Phase.NeedsVerification
                IssueDisplayStatus.FixPending -> Phase.FixReported
                else -> Phase.Settled
            }
            return VerifyMeter(
                phase = phase,
                confirms = (if (fixPhase) fixConfirms else reportConfirms).coerceAtLeast(0),
                disputes = (if (fixPhase) fixDisputes else reportDisputes).coerceAtLeast(0),
            )
        }
    }
}
