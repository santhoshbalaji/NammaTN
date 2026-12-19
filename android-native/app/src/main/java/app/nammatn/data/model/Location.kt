package app.nammatn.data.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class ResolvedLocation(
    val districtId: Int? = null,
    val districtName: String? = null,
    val talukId: Int? = null,
    val talukName: String? = null,
    val villageId: Int? = null,
    val villageName: String? = null,
    // The backend names the assembly-constituency fields in full.
    @SerialName("assemblyConstituencyId") val acId: Int? = null,
    @SerialName("assemblyConstituencyName") val acName: String? = null,
    // Urban local-body hierarchy (backend store.LocationResult): the ULB containing
    // the point and, where TNGIS maps it, the ward within it. Null for rural points.
    val wardId: Int? = null,
    val wardName: String? = null,
    val wardZone: String? = null,
    val localBodyId: Int? = null,
    val localBodyName: String? = null,
    val localBodyKind: String? = null,
) {
    val hasAC: Boolean get() = (acId ?: 0) > 0

    /**
     * "Ward 52 · Central Zone-III" for the resolved urban ward, or null for rural
     * points / unmapped wards. The local body is shown on its own line by the UI.
     */
    val wardLine: String?
        get() {
            val parts = listOfNotNull(
                wardName?.trim()?.takeIf { it.isNotEmpty() },
                wardZone?.trim()?.takeIf { it.isNotEmpty() },
            )
            return if (parts.isEmpty()) null else parts.joinToString(" · ")
        }

    val summary: String?
        get() = composePlaceLabel(listOf(villageName, talukName, districtName))
}

@Serializable
data class NearPulse(
    val total: Int = 0,
    val nearCount: Int = 0,
    val locationLabel: String? = null,
)
