package app.nammatn.feature.detail

import app.nammatn.data.generated.XRecipient
import java.util.Locale

/**
 * Officials' verified X accounts grouped by where they sit on the issue's
 * "Public classification" card (web PR #173, `issue-detail.component.ts`
 * `xInstitutions` / `xRole` / `xLeaders`).
 */
data class XAuthorityGroups(
    /** Institution accounts matching the issue's local body — shown under "Local authority". */
    val local: List<XRecipient>,
    /** Every other institution account — shown under the department. */
    val dept: List<XRecipient>,
    /** District administration / Collector accounts. */
    val district: List<XRecipient>,
    /** The constituency MLA's account. */
    val mla: List<XRecipient>,
    /** Ministers, then the CM's Office — each shown as its own line. */
    val leaders: List<XRecipient>,
) {
    val isEmpty: Boolean
        get() = local.isEmpty() && dept.isEmpty() && district.isEmpty() && mla.isEmpty() && leaders.isEmpty()
}

/** Pure (JVM-testable) placement rules for verified X handles on the issue page. */
object XAuthorityLogic {

    const val ROLE_INSTITUTION = "institution"
    const val ROLE_DISTRICT = "district"
    const val ROLE_MLA = "mla"
    const val ROLE_MINISTER = "minister"
    const val ROLE_CM_OFFICE = "cm_office"

    /** JS `\b(...)\b` uses ASCII word chars; mirror that exactly. */
    private val GENERIC_WORDS = Regex(
        "(?<![A-Za-z0-9_])(greater|city|municipal|corporation|municipality|town|panchayat|council|the|of)(?![A-Za-z0-9_])",
    )
    private val NON_ALNUM = Regex("[^a-z0-9]")

    /** Local-body name without generic words, so "Chennai" matches "Greater Chennai Corporation". */
    fun localBodyKey(name: String): String =
        name.lowercase(Locale.ROOT).replace(GENERIC_WORDS, "").replace(NON_ALNUM, "")

    /** True when an institution account [label] is the issue's own local body ([localBodyName]). */
    fun isLocalBody(label: String, localBodyName: String?): Boolean {
        val lb = localBodyKey(localBodyName.orEmpty())
        val k = localBodyKey(label)
        return lb.isNotEmpty() && k.isNotEmpty() &&
            (k == lb || (lb.length >= 4 && k.contains(lb)) || (k.length >= 4 && lb.contains(k)))
    }

    /** Groups [authorities] (accounts without a handle are dropped) for the classification card. */
    fun group(authorities: List<XRecipient>, localBodyName: String?): XAuthorityGroups {
        val withHandle = authorities.filter { !it.handle.isNullOrBlank() }
        fun role(r: String) = withHandle.filter { it.role == r }
        val (local, dept) = role(ROLE_INSTITUTION).partition { isLocalBody(it.label, localBodyName) }
        return XAuthorityGroups(
            local = local,
            dept = dept,
            district = role(ROLE_DISTRICT),
            mla = role(ROLE_MLA),
            leaders = role(ROLE_MINISTER) + role(ROLE_CM_OFFICE),
        )
    }

    /**
     * District handles sit next to the routed office when it is the Collectorate;
     * otherwise they get their own "District administration" row (web shows them
     * under the District Collector line, which only exists for collectorates).
     */
    fun isCollectorate(officeName: String?): Boolean =
        officeName?.lowercase(Locale.ROOT)?.contains("collectorate") == true

    fun profileUrl(handle: String): String = "https://x.com/$handle"
}
