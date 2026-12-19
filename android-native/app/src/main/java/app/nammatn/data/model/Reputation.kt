package app.nammatn.data.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class ReputationStats(
    val reportsFiled: Int = 0,
    val reportsVerified: Int = 0,
    val reportsResolved: Int = 0,
    val votesCast: Int = 0,
    val updatesPosted: Int = 0,
    val currentStreak: Int = 0,
    val longestStreak: Int = 0,
)

@Serializable
data class BadgeStatus(
    val slug: String = "",
    val label: String = "",
    val criteria: String = "",
    val earned: Boolean = false,
    val awardedAt: String? = null,
)

@Serializable
data class Reputation(
    val points: Int = 0,
    val level: String = "Citizen",
    val nextLevel: String? = null,
    val nextLevelPoints: Int? = null,
    val stats: ReputationStats = ReputationStats(),
    val allBadges: List<BadgeStatus> = emptyList(),
    val leaderboardOptIn: Boolean = false,
) {
    val levelProgress: Float
        get() {
            val target = nextLevelPoints ?: return 1f
            if (target <= 0) return 1f
            return (points.toFloat() / target).coerceIn(0f, 1f)
        }
}

@Serializable
data class LeaderboardEntry(
    val displayName: String = "",
    @SerialName("name") val nameAlt: String? = null,
    val points: Int = 0,
    val level: String = "",
    val rank: Int? = null,
) {
    val resolvedName: String get() = displayName.ifEmpty { nameAlt.orEmpty() }
}
