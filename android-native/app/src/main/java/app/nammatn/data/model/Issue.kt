package app.nammatn.data.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonObject

enum class IssueDisplayStatus(val wire: String, val label: String) {
    Unverified("unverified", "Reported"),
    Verified("verified", "Verified"),
    Disputed("disputed", "Disputed"),
    FixPending("fix_pending", "Fix pending"),
    Resolved("resolved", "Resolved"),
    FixDisputed("fix_disputed", "Fix disputed"),
    Unknown("", "Reported");

    companion object {
        fun fromWire(value: String?): IssueDisplayStatus =
            entries.firstOrNull { it.wire == value } ?: Unknown
    }
}

@Serializable
data class Issue(
    val id: Int,
    val title: String = "",
    val description: String = "",
    @SerialName("displayStatus") val displayStatusRaw: String? = null,
    val categorySlug: String? = null,
    val categoryName: String? = null,
    val categoryIcon: String? = null,
    val departmentSlug: String? = null,
    val departmentName: String? = null,
    val districtName: String? = null,
    val talukName: String? = null,
    val villageName: String? = null,
    val acId: Int? = null,
    val acName: String? = null,
    // Urban ward (ULB `local_bodies kind='ward'`) the issue falls in, plus its parent
    // ULB — see backend store.Issue. Empty for rural issues (village is finest there).
    val wardName: String? = null,
    val wardNameLocal: String? = null,
    val wardZone: String? = null,
    val wardBodyName: String? = null,
    val wardBodyNameLocal: String? = null,
    val wardBodyKind: String? = null,
    val locationText: String? = null,
    val latitude: Double? = null,
    val longitude: Double? = null,
    val mapLatitude: Double? = null,
    val mapLongitude: Double? = null,
    val approximate: Boolean = false,
    val photoUrl: String? = null,
    val reporterName: String? = null,
    val severity: String? = null,
    val reportConfirms: Int = 0,
    val reportDisputes: Int = 0,
    val fixStatus: String = "none",
    val fixConfirms: Int = 0,
    val fixDisputes: Int = 0,
    val isPublic: Boolean = true,
    val createdAt: String? = null,
    val attributes: JsonObject? = null,
) {
    val status: IssueDisplayStatus get() = IssueDisplayStatus.fromWire(displayStatusRaw)

    val confirmCount: Int get() = if (status == IssueDisplayStatus.FixPending) fixConfirms else reportConfirms

    /** Community-verification meter for the card (N/3 confirmations of the gate that matters now). */
    val verifyMeter: VerifyMeter
        get() = VerifyMeter.of(status, reportConfirms, reportDisputes, fixConfirms, fixDisputes)

    /**
     * Short "where" label for cards: the free-text place, the ward (urban) or village
     * (rural), then taluk and district — with repeated names collapsed ("Chengalpattu,
     * Chengalpattu" → "Chengalpattu"). Returns [fallback] when nothing is known.
     */
    fun placeLabel(tamil: Boolean = false, fallback: String = "Tamil Nadu"): String =
        composePlaceLabel(
            listOf(
                locationText,
                pickLocal(wardName, wardNameLocal, tamil) ?: villageName,
                talukName,
                districtName,
            ),
        ) ?: fallback

    val mapLat: Double? get() = latitude ?: mapLatitude
    val mapLng: Double? get() = longitude ?: mapLongitude
    val hasMapPoint: Boolean get() = mapLat != null && mapLng != null
    val isApproximate: Boolean get() = approximate || (latitude == null && mapLatitude != null)
    val photo: String? get() = photoUrl?.takeIf { it.isNotEmpty() }
}

/** Picks the Tamil variant of a name when the UI is Tamil and one exists. */
fun pickLocal(name: String?, nameLocal: String?, tamil: Boolean): String? {
    val local = nameLocal?.trim()?.takeIf { it.isNotEmpty() }
    val base = name?.trim()?.takeIf { it.isNotEmpty() }
    return if (tamil && local != null) local else base ?: local
}

/**
 * Joins the first [max] non-blank place parts with ", ", skipping any part that
 * repeats an earlier one (case-insensitive, trimmed) — the taluk is often named after
 * its district. Returns null when every part is blank.
 */
fun composePlaceLabel(parts: List<String?>, max: Int = 2): String? {
    val seen = HashSet<String>()
    val out = ArrayList<String>()
    for (raw in parts) {
        val v = raw?.trim().orEmpty()
        if (v.isEmpty()) continue
        if (!seen.add(v.lowercase(java.util.Locale.ROOT))) continue
        out += v
    }
    return out.take(max).joinToString(", ").ifEmpty { null }
}

@Serializable
data class IssuesPage(
    val issues: List<Issue> = emptyList(),
    val total: Int? = null,
    val page: Int? = null,
    val pages: Int? = null,
)

/**
 * One category-specific report parameter (mirrors the backend's
 * `store.CategoryField` and the web's `CategoryField`). Submitted values land in
 * `issues.attributes` (JSONB) keyed by [key].
 */
@Serializable
data class CategoryField(
    val key: String = "",
    val label: String = "",
    val labelLocal: String? = null,
    val type: String = "text", // text | textarea | number | select | tel | date | checkbox
    val options: List<String>? = null,
    val required: Boolean = false,
    val placeholder: String? = null,
    val help: String? = null,
    val prefix: String? = null,
)

/** Built-in confidential categories, matching the backend SensitiveCategory contract. */
fun isConfidentialIssueCategory(slug: String?): Boolean = slug in setOf(
    "women-safety", "crime-reporting", "corruption-bribery", "mining-quarrying",
)

@Serializable
data class IssueCategory(
    val slug: String = "",
    val name: String = "",
    val icon: String? = null,
    @SerialName("categorySlug") val categorySlugAlt: String? = null,
    @SerialName("categoryName") val categoryNameAlt: String? = null,
    val fields: List<CategoryField> = emptyList(),
) {
    val resolvedSlug: String get() = slug.ifEmpty { categorySlugAlt.orEmpty() }
    val resolvedName: String get() = name.ifEmpty { categoryNameAlt.orEmpty() }
}

val FallbackCategories: List<IssueCategory> = listOf(
    IssueCategory(slug = "roads-potholes", name = "Roads & Potholes", icon = "🛣️"),
    IssueCategory(slug = "streetlights", name = "Street Lights", icon = "💡"),
    IssueCategory(slug = "water-supply", name = "Water Supply", icon = "🚰"),
    IssueCategory(slug = "electricity", name = "Electricity / Power", icon = "⚡"),
    IssueCategory(slug = "drainage-sewage", name = "Drainage & Sewage", icon = "🌊"),
    IssueCategory(slug = "garbage-sanitation", name = "Garbage & Sanitation", icon = "🗑️"),
    IssueCategory(slug = "public-health", name = "Public Health", icon = "🏥"),
    IssueCategory(slug = "public-transport", name = "Public Transport", icon = "🚌"),
    IssueCategory(slug = "ration-pds", name = "Ration / PDS", icon = "🍚"),
    IssueCategory(slug = "education", name = "Schools & Education", icon = "🏫"),
    IssueCategory(slug = "land-revenue", name = "Land & Revenue Records", icon = "📜"),
    IssueCategory(slug = "environment", name = "Pollution & Environment", icon = "🌳"),
    IssueCategory(slug = "corruption-bribery", name = "Corruption / Bribery", icon = "⚖️"),
    IssueCategory(slug = "women-safety", name = "Women & Child Safety", icon = "🛡️"),
    IssueCategory(slug = "stray-animals", name = "Stray Animals & Menace", icon = "🐕"),
    IssueCategory(slug = "encroachment", name = "Encroachment & Illegal Construction", icon = "🚧"),
    IssueCategory(slug = "public-safety-hazards", name = "Public Safety & Hazards", icon = "⚠️"),
    IssueCategory(slug = "other", name = "Other", icon = "📌"),
)
