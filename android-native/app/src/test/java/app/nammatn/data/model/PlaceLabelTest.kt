package app.nammatn.data.model

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class PlaceLabelTest {

    @Test
    fun repeatedTalukAndDistrictCollapse() {
        val issue = Issue(id = 1, talukName = "Chengalpattu", districtName = "Chengalpattu")
        assertEquals("Chengalpattu", issue.placeLabel())
    }

    @Test
    fun dedupeIsCaseInsensitiveAndTrimmed() {
        assertEquals(
            "Anna Nagar, Chennai",
            composePlaceLabel(listOf("Anna Nagar", " anna nagar ", "Chennai", "CHENNAI")),
        )
    }

    @Test
    fun keepsTheFirstTwoDistinctParts() {
        val issue = Issue(id = 1, locationText = "Bus stand", talukName = "Tambaram", districtName = "Chengalpattu")
        assertEquals("Bus stand, Tambaram", issue.placeLabel())
    }

    @Test
    fun wardLeadsAndPicksTamilWhenAvailable() {
        val issue = Issue(id = 1, wardName = "Ward 52", wardNameLocal = "வார்டு 52", districtName = "Madurai")
        assertEquals("Ward 52, Madurai", issue.placeLabel(tamil = false))
        assertEquals("வார்டு 52, Madurai", issue.placeLabel(tamil = true))
    }

    @Test
    fun fallsBackWhenNothingKnown() {
        assertEquals("Tamil Nadu", Issue(id = 1).placeLabel())
        assertEquals("தமிழ்நாடு", Issue(id = 1, districtName = " ").placeLabel(fallback = "தமிழ்நாடு"))
        assertNull(composePlaceLabel(listOf(null, "", "  ")))
    }

    @Test
    fun resolvedLocationSummaryDedupes() {
        val r = ResolvedLocation(villageName = null, talukName = "Chengalpattu", districtName = "chengalpattu")
        assertEquals("Chengalpattu", r.summary)
        assertEquals("Ward 5 · Zone 2", ResolvedLocation(wardName = "Ward 5", wardZone = "Zone 2").wardLine)
        assertNull(ResolvedLocation().wardLine)
    }
}
