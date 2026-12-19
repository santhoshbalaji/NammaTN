package app.nammatn.data.model

import kotlinx.serialization.Serializable

@Serializable
data class AuthUser(
    @Serializable(with = FlexibleStringSerializer::class)
    val id: String = "",
    val email: String = "",
    val displayName: String = "",
    val avatarUrl: String? = null,
    val roles: List<String> = emptyList(),
    val districtId: Int? = null,
    val talukId: Int? = null,
    val villageId: Int? = null,
    val assemblyConstituencyId: Int? = null,
    val districtName: String? = null,
    val talukName: String? = null,
    val villageName: String? = null,
    val assemblyConstituencyName: String? = null,
) {
    val isAdmin: Boolean get() = roles.contains("admin")

    val initials: String
        get() {
            val name = displayName.trim()
            if (name.isEmpty()) return email.firstOrNull()?.uppercase() ?: "?"
            val parts = name.split(Regex("\\s+")).filter { it.isNotEmpty() }
            if (parts.isEmpty()) return "?"
            if (parts.size == 1) return parts[0].take(1).uppercase()
            return (parts.first().take(1) + parts.last().take(1)).uppercase()
        }

    val locationLabel: String?
        get() {
            val parts = listOfNotNull(
                villageName?.takeIf { it.isNotEmpty() },
                talukName?.takeIf { it.isNotEmpty() },
                districtName?.takeIf { it.isNotEmpty() },
            )
            return if (parts.isEmpty()) null else parts.take(2).joinToString(", ")
        }
}

@Serializable
data class AuthResponse(
    val accessToken: String,
    val refreshToken: String,
    val user: AuthUser,
)
