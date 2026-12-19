package app.nammatn.core.di

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class DeepLinksTest {

    private fun report(url: String): ReportPrefill =
        (DeepLinks.parse(url) as DeepLinkTarget.Report).prefill

    @Test
    fun issuePageLinkOpensIssue() {
        assertEquals(DeepLinkTarget.Issue(42), DeepLinks.parse("https://nammatn.in/issues/42"))
        assertEquals(DeepLinkTarget.Issue(42), DeepLinks.parse("https://nammatn.in/issues/42/"))
        assertEquals(DeepLinkTarget.Issue(7), DeepLinks.parse("https://www.nammatn.in/issues/7?utm_source=x"))
    }

    @Test
    fun xShareCardLinkOpensIssueAndIgnoresStage() {
        assertEquals(DeepLinkTarget.Issue(1234), DeepLinks.parse("https://nammatn.in/i/1234"))
        assertEquals(DeepLinkTarget.Issue(1234), DeepLinks.parse("https://nammatn.in/i/1234?s=day7"))
    }

    @Test
    fun nonIssueLinksAreIgnored() {
        assertNull(DeepLinks.parse("https://nammatn.in/issues"))
        assertNull(DeepLinks.parse("https://nammatn.in/issues/abc"))
        assertNull(DeepLinks.parse("https://nammatn.in/issues/-3"))
        assertNull(DeepLinks.parse("https://nammatn.in/i/"))
        assertNull(DeepLinks.parse("https://nammatn.in/heritage"))
        assertNull(DeepLinks.parse("https://evil.example/issues/42"))
        assertNull(DeepLinks.parse("https://nammatn.in.evil.example/issues/42"))
        assertNull(DeepLinks.parse("javascript:alert(1)"))
        assertNull(DeepLinks.parse(""))
        assertNull(DeepLinks.parse(null))
    }

    @Test
    fun reportLinkCarriesCategoryAndMineralAsset() {
        val p = report("https://nammatn.in/report?category=mining-quarrying&mineralAssetId=77")
        assertEquals("mining-quarrying", p.category)
        assertEquals(77, p.mineralAssetId)
        assertNull(p.latitude)
    }

    @Test
    fun bareReportLinkOpensAnEmptyReport() {
        assertTrue(report("https://nammatn.in/report").isEmpty)
        assertNull(DeepLinks.parse("https://nammatn.in/report/extra"))
    }

    @Test
    fun reportLinkFacilityPrefill() {
        val p = report(
            "https://nammatn.in/report?category=public-health&hospitalId=12" +
                "&facility=Govt%20Hospital%2C%20Tambaram&lat=12.92&lng=80.12",
        )
        assertEquals(12, p.hospitalId)
        assertEquals("Govt Hospital, Tambaram", p.locationText)
        assertEquals(12.92, p.latitude!!, 1e-9)
        assertEquals(80.12, p.longitude!!, 1e-9)
    }

    @Test
    fun reportLinkRejectsBadValues() {
        val p = report("https://nammatn.in/report?category=Bad%20Slug!&mineralAssetId=x&lat=12.9&hospitalId=0")
        assertNull(p.category)
        assertNull(p.mineralAssetId)
        assertNull(p.hospitalId)
        // A lone latitude is not a location.
        assertNull(p.latitude)
        assertNull(p.longitude)
    }

    @Test
    fun backgroundPushTapReadsIssueIdFromExtras() {
        val extras = mapOf<String, Any?>("issueId" to "55", "type" to "report_verified")
        assertEquals(55, DeepLinks.issueIdFromExtras { extras[it] })
        assertEquals(9, DeepLinks.issueIdFromExtras { if (it == "issue_id") 9 else null })
        assertNull(DeepLinks.issueIdFromExtras { if (it == "issueId") "nope" else null })
        assertNull(DeepLinks.issueIdFromExtras { null })
    }

    @Test
    fun resolvePrefersTheLinkThenFallsBackToExtras() {
        assertEquals(
            DeepLinkTarget.Issue(1),
            DeepLinks.resolve("https://nammatn.in/issues/1") { "2" },
        )
        assertEquals(DeepLinkTarget.Issue(2), DeepLinks.resolve(null) { if (it == "issueId") "2" else null })
        assertNull(DeepLinks.resolve(null) { null })
    }
}
