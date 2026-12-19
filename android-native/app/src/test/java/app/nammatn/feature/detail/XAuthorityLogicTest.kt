package app.nammatn.feature.detail

import app.nammatn.data.generated.XRecipient
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class XAuthorityLogicTest {

    private fun r(role: String, label: String, handle: String? = label.filter { it.isLetter() }.take(15)) =
        XRecipient(role = role, label = label, handle = handle)

    @Test
    fun localBodyKey_stripsGenericWordsAndPunctuation() {
        assertEquals("chennai", XAuthorityLogic.localBodyKey("Greater Chennai Corporation"))
        assertEquals("coimbatore", XAuthorityLogic.localBodyKey("Coimbatore City Municipal Corporation"))
        assertEquals("tiruppur", XAuthorityLogic.localBodyKey("The Municipality of Tiruppur"))
        assertEquals("kancheepuram", XAuthorityLogic.localBodyKey("Kancheepuram Town Panchayat Council"))
        assertEquals("madurai2corp", XAuthorityLogic.localBodyKey("Madurai-2 (Corp.)"))
        assertEquals("", XAuthorityLogic.localBodyKey(""))
    }

    @Test
    fun localBodyKey_onlyStripsWholeWords() {
        // "Theni" starts with "the", "Ofcity" contains "of"/"city" — not whole words.
        assertEquals("theni", XAuthorityLogic.localBodyKey("Theni Municipality"))
        assertEquals("cityville", XAuthorityLogic.localBodyKey("Cityville"))
        // Word boundary is ASCII-only, as in JS: an underscore is a word char.
        assertEquals("cityx", XAuthorityLogic.localBodyKey("city_x"))
    }

    @Test
    fun isLocalBody_matchesEqualOrContainedKeys() {
        assertTrue(XAuthorityLogic.isLocalBody("Greater Chennai Corporation", "Chennai"))
        assertTrue(XAuthorityLogic.isLocalBody("Chennai", "Greater Chennai Corporation"))
        assertTrue(XAuthorityLogic.isLocalBody("Madurai Corporation", "Madurai City Municipal Corporation"))
        assertTrue(XAuthorityLogic.isLocalBody("Salem Corporation Official", "Salem"))
        assertFalse(XAuthorityLogic.isLocalBody("Tamil Nadu Police", "Greater Chennai Corporation"))
    }

    @Test
    fun isLocalBody_requiresFourCharsForContainment() {
        // "ooty" (4) contained in "ootyhills" → local; "ab" (2) contained in "abcd" → not.
        assertTrue(XAuthorityLogic.isLocalBody("Ooty Hills Municipality", "Ooty"))
        assertFalse(XAuthorityLogic.isLocalBody("AB", "ABCD"))
        assertFalse(XAuthorityLogic.isLocalBody("ABCD", "AB"))
        assertTrue(XAuthorityLogic.isLocalBody("AB", "AB Municipality"))
    }

    @Test
    fun isLocalBody_falseWhenEitherKeyEmpty() {
        assertFalse(XAuthorityLogic.isLocalBody("Greater Chennai Corporation", null))
        assertFalse(XAuthorityLogic.isLocalBody("Greater Chennai Corporation", ""))
        assertFalse(XAuthorityLogic.isLocalBody("The Corporation", "City Corporation"))
    }

    @Test
    fun group_splitsInstitutionsAndFiltersRoles() {
        val gcc = r("institution", "Greater Chennai Corporation", "chennaicorp")
        val tneb = r("institution", "TANGEDCO", "tneb_official")
        val district = r("district", "Chennai District Collector", "chennaicollector")
        val mla = r("mla", "Perambur MLA", "perambur_mla")
        val minister = r("minister", "Minister for Energy", "energy_min")
        val cmo = r("cm_office", "CM Office", "cmotamilnadu")
        val cm = r("chief_minister", "Chief Minister", "cm_tn")
        val noHandle = r("institution", "Chennai Metrowater", null)
        val g = XAuthorityLogic.group(listOf(cmo, gcc, tneb, district, mla, cm, minister, noHandle), "Chennai")

        assertEquals(listOf(gcc), g.local)
        assertEquals(listOf(tneb), g.dept)
        assertEquals(listOf(district), g.district)
        assertEquals(listOf(mla), g.mla)
        // Ministers first, then the CMO; chief_minister is not shown (web xLeaders).
        assertEquals(listOf(minister, cmo), g.leaders)
        assertFalse(g.isEmpty)
    }

    @Test
    fun group_withoutLocalBodyPutsAllInstitutionsUnderDepartment() {
        val gcc = r("institution", "Greater Chennai Corporation", "chennaicorp")
        val g = XAuthorityLogic.group(listOf(gcc), null)
        assertTrue(g.local.isEmpty())
        assertEquals(listOf(gcc), g.dept)
    }

    @Test
    fun group_emptyWhenNoHandles() {
        assertTrue(XAuthorityLogic.group(emptyList(), "Chennai").isEmpty)
        assertTrue(XAuthorityLogic.group(listOf(r("mla", "MLA", null), r("district", "D", " ")), "Chennai").isEmpty)
        assertTrue(XAuthorityLogic.group(listOf(r("chief_minister", "CM", "cm")), null).isEmpty)
    }

    @Test
    fun collectorateAndProfileUrl() {
        assertTrue(XAuthorityLogic.isCollectorate("District Collectorate, Chennai"))
        assertFalse(XAuthorityLogic.isCollectorate("Zonal Office 6"))
        assertFalse(XAuthorityLogic.isCollectorate(null))
        assertEquals("https://x.com/chennaicorp", XAuthorityLogic.profileUrl("chennaicorp"))
    }
}
