package app.nammatn.data.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/**
 * NammaTN's public classification of an issue — the relevant department, office and
 * (where resolved) local authority, service agency and responsible official. This is
 * for public reference only: the report is NOT sent to or acknowledged by any of
 * them. Field names mirror backend `store.RoutedTo` JSON tags.
 */
@Serializable
data class RoutedTo(
    val departmentSlug: String? = null,
    val departmentName: String? = null,
    val officeName: String? = null,
    val officeAddress: String? = null,
    val officePhone: String? = null,
    val officeEmail: String? = null,
    // Executing local authority (corporation | municipality | town_panchayat).
    val localBodyName: String? = null,
    val localBodyKind: String? = null,
    // Statewide board / undertaking that delivers the service (TANGEDCO, TWAD …).
    val deliveryAgencyName: String? = null,
    val deliveryAgencyAbbr: String? = null,
    val deliveryAgencyHelpline: String? = null,
    // Most specific responsible official on record (ward > local_body > district).
    val responsibleName: String? = null,
    val responsibleLabel: String? = null,
    val responsibleScope: String? = null,
) {
    val hasPhone: Boolean get() = !officePhone.isNullOrBlank()
}

/**
 * The display lines of the classification card, selected from [RoutedTo] and the
 * issue's ward fields with the same fall-backs the web uses
 * (`issue-detail.component.ts` route-card). Pure so it is unit-testable.
 */
data class ClassificationLines(
    val department: String?,
    val localAuthority: String?,
    /** Raw kind (corporation | municipality | town_panchayat); the UI localises it. */
    val localAuthorityKind: String?,
    /** Agency abbreviation if known, else its full name. */
    val agency: String?,
    /** Full agency name, shown under the abbreviation when they differ. */
    val agencyFullName: String?,
    /** Dial-able helpline digits (spaces/dashes kept for display), or null. */
    val agencyHelpline: String?,
    /** "Ward 52", localised when Tamil and available. */
    val ward: String?,
    val wardZone: String?,
    /** The ward's parent ULB, only when it differs from [localAuthority]. */
    val wardBody: String?,
    /** "Name · Label", or whichever of the two is known. */
    val responsible: String?,
) {
    val isEmpty: Boolean
        get() = listOf(department, localAuthority, agency, ward, responsible).all { it == null }

    companion object {
        fun from(
            routed: RoutedTo?,
            categoryName: String?,
            wardName: String?,
            wardNameLocal: String?,
            wardZone: String?,
            wardBodyName: String?,
            wardBodyNameLocal: String?,
            tamil: Boolean,
        ): ClassificationLines {
            fun String?.clean() = this?.trim()?.takeIf { it.isNotEmpty() }
            val localAuthority = routed?.localBodyName.clean()
            val abbr = routed?.deliveryAgencyAbbr.clean()
            val agencyName = routed?.deliveryAgencyName.clean()
            val ward = pickLocal(wardName, wardNameLocal, tamil)
            val wardBody = if (ward != null) pickLocal(wardBodyName, wardBodyNameLocal, tamil) else null
            val respName = routed?.responsibleName.clean()
            val respLabel = routed?.responsibleLabel.clean()
            return ClassificationLines(
                department = routed?.departmentName.clean() ?: if (routed != null) categoryName.clean() else null,
                localAuthority = localAuthority,
                localAuthorityKind = if (localAuthority != null) routed?.localBodyKind.clean() else null,
                agency = abbr ?: agencyName,
                agencyFullName = agencyName?.takeIf { abbr != null && !it.equals(abbr, ignoreCase = true) },
                agencyHelpline = if (abbr != null || agencyName != null) {
                    routed?.deliveryAgencyHelpline.clean()?.takeIf { h -> h.any(Char::isDigit) }
                } else {
                    null
                },
                ward = ward,
                wardZone = if (ward != null) wardZone.clean() else null,
                wardBody = wardBody?.takeIf { wb ->
                    localAuthority == null || !wb.equals(localAuthority, ignoreCase = true)
                },
                responsible = when {
                    respName != null && respLabel != null && !respName.equals(respLabel, true) -> "$respName · $respLabel"
                    else -> respName ?: respLabel
                },
            )
        }
    }
}

@Serializable
data class IssueDetail(
    val id: Int,
    val title: String = "",
    val description: String = "",
    @SerialName("displayStatus") val displayStatusRaw: String? = null,
    val categorySlug: String? = null,
    val categoryName: String? = null,
    val departmentSlug: String? = null,
    val departmentName: String? = null,
    val districtName: String? = null,
    val talukName: String? = null,
    val villageName: String? = null,
    val acId: Int? = null,
    val acName: String? = null,
    val wardName: String? = null,
    val wardNameLocal: String? = null,
    val wardZone: String? = null,
    val wardBodyName: String? = null,
    val wardBodyNameLocal: String? = null,
    val wardBodyKind: String? = null,
    // The facility this issue is about, when linked (names joined for display).
    val hospitalName: String? = null,
    val policeStationName: String? = null,
    val waterAssetName: String? = null,
    val locationText: String? = null,
    val latitude: Double? = null,
    val longitude: Double? = null,
    val photoUrl: String? = null,
    val reporterName: String? = null,
    val severity: String? = null,
    val reportStatus: String = "pending",
    val reportConfirms: Int = 0,
    val reportDisputes: Int = 0,
    val fixStatus: String = "none",
    val fixConfirms: Int = 0,
    val fixDisputes: Int = 0,
    val fixedNote: String? = null,
    val fixedPhotoUrl: String? = null,
    val isPublic: Boolean = true,
    val isReporter: Boolean = false,
    val myReportVote: String = "",
    val myFixVote: String = "",
    val isFollowing: Boolean = false,
    val followerCount: Int = 0,
    val routedTo: RoutedTo? = null,
    val mlaName: String? = null,
    val mlaParty: String? = null,
    val createdAt: String? = null,
    // Right-to-Service track (canonical government status; see generated IssueDetail).
    val serviceStatus: String? = null,
    val serviceStatusAt: String? = null,
    val slaDueAt: String? = null,
    val escalatedAt: String? = null,
    val slaState: String? = null,
    val daysLeft: Int? = null,
    val citizenRating: Int? = null,
    // Police extension of the canonical service track (read-only for citizens).
    val policeStatus: String? = null,
    val policeStatusAt: String? = null,
    val policeFirRef: String? = null,
) {
    val status: IssueDisplayStatus get() = IssueDisplayStatus.fromWire(displayStatusRaw)
    val sensitive: Boolean get() = (categorySlug ?: "").lowercase().contains("women")

    val reportVerified: Boolean
        get() = reportStatus == "verified" ||
            status == IssueDisplayStatus.Verified ||
            status == IssueDisplayStatus.FixPending ||
            status == IssueDisplayStatus.Resolved

    val fixClaimed: Boolean get() = fixStatus in setOf("pending", "verified", "disputed")
    val resolved: Boolean get() = fixStatus == "verified" || status == IssueDisplayStatus.Resolved

    val photo: String? get() = photoUrl?.takeIf { it.isNotEmpty() }
    val fixedPhoto: String? get() = fixedPhotoUrl?.takeIf { it.isNotEmpty() }

    val verifyMeter: VerifyMeter
        get() = VerifyMeter.of(status, reportConfirms, reportDisputes, fixConfirms, fixDisputes)

    /** Same de-duplicated "where" label as [Issue.placeLabel]. */
    fun placeLabel(tamil: Boolean = false, fallback: String = "Tamil Nadu"): String =
        composePlaceLabel(
            listOf(
                locationText,
                pickLocal(wardName, wardNameLocal, tamil) ?: villageName,
                talukName,
                districtName,
            ),
        ) ?: fallback

    /** The department slug the public accountability links are keyed on (web parity). */
    val accountabilityDepartmentSlug: String?
        get() = (routedTo?.departmentSlug ?: departmentSlug)?.trim()?.takeIf { it.isNotEmpty() }

    fun classification(tamil: Boolean): ClassificationLines = ClassificationLines.from(
        routed = routedTo,
        categoryName = categoryName,
        wardName = wardName,
        wardNameLocal = wardNameLocal,
        wardZone = wardZone,
        wardBodyName = wardBodyName,
        wardBodyNameLocal = wardBodyNameLocal,
        tamil = tamil,
    )
}

/**
 * Right-to-Service state for an issue (GET/POST /issues/{id}/service-status).
 * Mirrors the backend's `store.ServiceState` (backend/internal/store/service.go)
 * — field names match its JSON tags exactly.
 */
@Serializable
data class ServiceState(
    val issueId: Int? = null,
    val serviceStatus: String? = null,
    val serviceNote: String? = null,
    val acknowledgedAt: String? = null,
    val slaDays: Int? = null,
    val slaDueAt: String? = null,
    val resolvedAt: String? = null,
    val escalatedAt: String? = null,
    val serviceUpdatedBy: String? = null,
    val citizenRating: Int? = null,
    val slaState: String? = null,
    val daysLeft: Int? = null,
)

@Serializable
data class IssueUpdate(
    val id: Int,
    val body: String = "",
    val authorName: String = "Citizen",
    val photoUrl: String? = null,
    val createdAt: String? = null,
)
