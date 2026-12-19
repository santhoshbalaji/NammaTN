package app.nammatn.data.service

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class PublicRecordsAndFacilitiesTest {

    @Test
    fun assemblyJoinIsByExactId() {
        val rows = listOf(PublicAssemblyRow(id = 10, acNumber = 13, slug = "perambur", name = "Perambur"))
        assertEquals("perambur", PublicRecordsService.findAssembly(rows, 10)?.slug)
        assertNull(PublicRecordsService.findAssembly(rows, 13)) // acNumber is not the id
        assertNull(PublicRecordsService.findAssembly(rows, null))
    }

    @Test
    fun everyPortfolioMinisterIsReturned() {
        val rows = listOf(
            PublicMinisterRow(slug = "a", name = "A", departments = listOf(PublicMinisterDepartment(slug = "energy"))),
            PublicMinisterRow(slug = "b", name = "B", departments = listOf(PublicMinisterDepartment(slug = " Energy "))),
            PublicMinisterRow(slug = "c", name = "C", departments = listOf(PublicMinisterDepartment(slug = "health"))),
        )
        assertEquals(listOf("a", "b"), PublicRecordsService.findPortfolioMinisters(rows, "energy").map { it.slug })
        assertEquals(emptyList<PublicMinisterRow>(), PublicRecordsService.findPortfolioMinisters(rows, " "))
    }

    @Test
    fun facilitiesAreFilteredToTheViewportAndCapped() {
        val pts = (1..10).map { FacilityPoint(id = it, name = "F$it", latitude = 13.0 + it * 0.01, longitude = 80.2) } +
            FacilityPoint(id = 99, name = "Far", latitude = 9.0, longitude = 78.0) +
            FacilityPoint(id = 100, name = "No coords")
        val inView = FacilitiesService.inBounds(pts, 12.9, 80.0, 13.2, 80.5, cap = 4)
        assertEquals(listOf(1, 2, 3, 4), inView.map { it.id })
        assertEquals(10, FacilitiesService.inBounds(pts, 12.9, 80.0, 13.2, 80.5, cap = 50).size)
    }

    @Test
    fun facilityReportPrefillLinksHospitalsAndStations() {
        val h = FacilityPoint(id = 5, name = " GH Tambaram ", latitude = 12.9, longitude = 80.1).reportPrefill(FacilityKind.Hospitals)
        assertEquals("public-health", h.category)
        assertEquals(5, h.hospitalId)
        assertNull(h.policeStationId)
        assertEquals("GH Tambaram", h.locationText)
        assertEquals(12.9, h.latitude!!, 1e-9)

        val p = FacilityPoint(id = 8, name = "B1 PS", latitude = 13.0, longitude = 80.2).reportPrefill(FacilityKind.Police)
        assertEquals("crime-reporting", p.category)
        assertEquals(8, p.policeStationId)
        assertNull(p.hospitalId)

        val o = FacilityPoint(id = 3, name = "Taluk office", latitude = 0.0, longitude = 0.0).reportPrefill(FacilityKind.Offices)
        assertEquals("govt-buildings", o.category)
        assertNull(o.hospitalId)
        assertNull(o.latitude) // 0,0 is "no location"
    }
}
