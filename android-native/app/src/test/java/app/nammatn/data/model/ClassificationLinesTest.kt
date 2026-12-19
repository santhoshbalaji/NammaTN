package app.nammatn.data.model

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class ClassificationLinesTest {

    private fun lines(routed: RoutedTo?, tamil: Boolean = false, wardBody: String? = "Madurai Corporation") =
        ClassificationLines.from(
            routed = routed,
            categoryName = "Water Supply",
            wardName = "Ward 52",
            wardNameLocal = "வார்டு 52",
            wardZone = "Central Zone-III",
            wardBodyName = wardBody,
            wardBodyNameLocal = null,
            tamil = tamil,
        )

    @Test
    fun fullRouting() {
        val l = lines(
            RoutedTo(
                departmentName = "Municipal Administration",
                localBodyName = "Madurai Corporation",
                localBodyKind = "corporation",
                deliveryAgencyName = "Tamil Nadu Water Supply and Drainage Board",
                deliveryAgencyAbbr = "TWAD",
                deliveryAgencyHelpline = "1800 425 0001",
                responsibleName = "R. Kumar",
                responsibleLabel = "Assistant Engineer",
                responsibleScope = "ward",
            ),
        )
        assertEquals("Municipal Administration", l.department)
        assertEquals("Madurai Corporation", l.localAuthority)
        assertEquals("corporation", l.localAuthorityKind)
        assertEquals("TWAD", l.agency)
        assertEquals("Tamil Nadu Water Supply and Drainage Board", l.agencyFullName)
        assertEquals("1800 425 0001", l.agencyHelpline)
        assertEquals("Ward 52", l.ward)
        assertEquals("Central Zone-III", l.wardZone)
        // Same ULB as the local authority → not repeated on the ward line.
        assertNull(l.wardBody)
        assertEquals("R. Kumar · Assistant Engineer", l.responsible)
    }

    @Test
    fun fallbacks() {
        val l = lines(
            RoutedTo(
                deliveryAgencyName = "TANGEDCO",
                deliveryAgencyHelpline = "n/a",
                responsibleLabel = "Ward officer",
            ),
            tamil = true,
            wardBody = "Other Municipality",
        )
        assertEquals("Water Supply", l.department) // category name when no department
        assertEquals("TANGEDCO", l.agency)
        assertNull(l.agencyFullName)
        assertNull(l.agencyHelpline) // no digits → not dial-able
        assertEquals("வார்டு 52", l.ward)
        assertEquals("Other Municipality", l.wardBody)
        assertEquals("Ward officer", l.responsible)
        assertNull(l.localAuthorityKind)
    }

    @Test
    fun noRoutingIsEmptyApartFromWard() {
        val l = ClassificationLines.from(null, "Roads", null, null, null, null, null, tamil = false)
        assertTrue(l.isEmpty)
        assertNull(l.department)
    }
}
