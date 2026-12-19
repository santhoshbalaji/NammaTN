package app.nammatn.data.model

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class VerifyMeterTest {

    @Test
    fun unverifiedReadsTheReportGate() {
        val m = VerifyMeter.of(IssueDisplayStatus.Unverified, reportConfirms = 2, reportDisputes = 1, fixConfirms = 9, fixDisputes = 9)
        assertEquals(VerifyMeter.Phase.NeedsVerification, m.phase)
        assertEquals(2, m.confirms)
        assertEquals(1, m.disputes)
        assertEquals(2, m.current)
        assertEquals(3, m.total)
        assertTrue(m.showsMeter)
    }

    @Test
    fun fixPendingReadsTheFixGate() {
        val m = VerifyMeter.of(IssueDisplayStatus.FixPending, 5, 0, fixConfirms = 1, fixDisputes = 2)
        assertEquals(VerifyMeter.Phase.FixReported, m.phase)
        assertEquals(1, m.confirms)
        assertEquals(2, m.disputes)
    }

    @Test
    fun settledStatusesHideTheMeterAndCapTheBar() {
        val verified = VerifyMeter.of(IssueDisplayStatus.Verified, 7, 0, 0, 0)
        assertFalse(verified.showsMeter)
        assertEquals(3, verified.current)
        val resolved = VerifyMeter.of(IssueDisplayStatus.Resolved, 3, 0, fixConfirms = 4, fixDisputes = 0)
        assertEquals(4, resolved.confirms)
        assertFalse(resolved.showsMeter)
    }
}
