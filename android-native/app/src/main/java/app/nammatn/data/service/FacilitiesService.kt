package app.nammatn.data.service

import app.nammatn.core.di.ReportPrefill
import app.nammatn.core.network.ApiClient
import app.nammatn.data.generated.ApiEndpoints
import kotlinx.serialization.Serializable

/** A lean map marker for a government facility (hospital / police station / office). */
@Serializable
data class FacilityPoint(
    val id: Int = 0,
    val name: String = "",
    val latitude: Double? = null,
    val longitude: Double? = null,
)

/** The facility layers the native map can show — the same three the web seat map uses (PR #152). */
enum class FacilityKind {
    Hospitals,
    Police,
    Offices,
    ;

    /**
     * Category the "Report an issue here" flow pre-selects for this kind (web
     * `portal-landing.component.ts#reportAtFacility`).
     */
    val reportCategory: String
        get() = when (this) {
            Hospitals -> "public-health"
            Police -> "crime-reporting"
            Offices -> "govt-buildings"
        }
}

/**
 * The report pre-fill for "Report an issue here" on a facility (web
 * `portal-landing.component.ts#reportAtFacility`): the facility's spot and name, a
 * sensible category, and the hospital / police-station link where one exists.
 */
fun FacilityPoint.reportPrefill(kind: FacilityKind): ReportPrefill {
    val lat = latitude
    val lng = longitude
    val located = lat != null && lng != null && !(lat == 0.0 && lng == 0.0)
    return ReportPrefill(
        category = kind.reportCategory,
        hospitalId = id.takeIf { kind == FacilityKind.Hospitals && it > 0 },
        policeStationId = id.takeIf { kind == FacilityKind.Police && it > 0 },
        locationText = name.trim().takeIf { it.isNotEmpty() },
        latitude = if (located) lat else null,
        longitude = if (located) lng else null,
    )
}

/**
 * Statewide facility point sets (`/hospitals/points`, `/police/stations/points`,
 * `/offices/points`). Each is a few hundred rows; the map fetches a kind once when its
 * layer is first switched on and filters to the viewport client-side.
 */
class FacilitiesService(private val api: ApiClient) {

    suspend fun points(kind: FacilityKind): List<FacilityPoint> = api.get(
        when (kind) {
            FacilityKind.Hospitals -> ApiEndpoints.getHospitalsPoints.path
            FacilityKind.Police -> ApiEndpoints.getPoliceStationsPoints.path
            FacilityKind.Offices -> ApiEndpoints.getOfficesPoints.path
        },
    )

    companion object {
        /**
         * Points inside the visible bounds, capped at [cap] so a zoomed-out view never
         * adds hundreds of markers. Bounds are min/max lat/lng (no antimeridian case
         * in Tamil Nadu).
         */
        fun inBounds(
            points: List<FacilityPoint>,
            minLat: Double,
            minLng: Double,
            maxLat: Double,
            maxLng: Double,
            cap: Int,
        ): List<FacilityPoint> {
            val out = ArrayList<FacilityPoint>()
            for (p in points) {
                val lat = p.latitude ?: continue
                val lng = p.longitude ?: continue
                if (lat == 0.0 && lng == 0.0) continue
                if (lat in minLat..maxLat && lng in minLng..maxLng) {
                    out += p
                    if (out.size >= cap) break
                }
            }
            return out
        }
    }
}
