package app.nammatn.data.service

import app.nammatn.core.network.ApiClient
import app.nammatn.data.generated.ApiEndpoints
import kotlinx.serialization.Serializable

/** One row of `GET /public/assemblies` (only the fields the app links on). */
@Serializable
data class PublicAssemblyRow(
    val id: Int = 0,
    val acNumber: Int = 0,
    val slug: String = "",
    val name: String = "",
    val nameLocal: String? = null,
)

@Serializable
data class PublicMinisterDepartment(
    val slug: String = "",
    val name: String = "",
)

/** One row of `GET /public/ministers` (only the fields the app links on). */
@Serializable
data class PublicMinisterRow(
    val id: Int = 0,
    val slug: String = "",
    val name: String = "",
    val nameLocal: String? = null,
    val position: String = "",
    val departments: List<PublicMinisterDepartment> = emptyList(),
)

/**
 * The public accountability directories (web PR #163) the issue detail joins to,
 * so it can link an issue to its Assembly constituency and the Minister(s) whose
 * portfolio covers its department. Both lists are small and change rarely, so they
 * are cached for the process lifetime after the first successful fetch.
 */
class PublicRecordsService(private val api: ApiClient) {

    @Volatile private var assemblies: List<PublicAssemblyRow>? = null
    @Volatile private var ministers: List<PublicMinisterRow>? = null

    suspend fun assemblies(): List<PublicAssemblyRow> =
        assemblies ?: api.get<List<PublicAssemblyRow>>(ApiEndpoints.listPublicAssemblyDashboards.path)
            .also { assemblies = it }

    suspend fun ministers(): List<PublicMinisterRow> =
        ministers ?: api.get<List<PublicMinisterRow>>(ApiEndpoints.listPublicMinisterDashboards.path)
            .also { ministers = it }

    companion object {
        /** Exact id join (web `findIssueAssembly`): never guess a slug from a name. */
        fun findAssembly(rows: List<PublicAssemblyRow>, acId: Int?): PublicAssemblyRow? =
            if (acId == null || acId <= 0) null
            else rows.firstOrNull { it.id == acId && it.slug.isNotBlank() }

        /**
         * Every Minister whose portfolio lists [departmentSlug] (web
         * `findIssuePortfolioMinisters`) — a department can sit under more than one.
         */
        fun findPortfolioMinisters(rows: List<PublicMinisterRow>, departmentSlug: String?): List<PublicMinisterRow> {
            val slug = departmentSlug?.trim()?.lowercase()?.takeIf { it.isNotEmpty() } ?: return emptyList()
            return rows.filter { m ->
                m.slug.isNotBlank() && m.departments.any { it.slug.trim().lowercase() == slug }
            }
        }
    }
}
