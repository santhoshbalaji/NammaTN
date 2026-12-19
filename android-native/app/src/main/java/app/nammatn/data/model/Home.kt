package app.nammatn.data.model

import kotlinx.serialization.Serializable

/**
 * Response models for the shared `GET /home` contract — the SAME JSON shape the
 * web client and iOS consume. All fields are present on the wire (empties
 * allowed) but every field here is still optional with a safe default: the
 * server composes each field best-effort (a failing sub-query yields the
 * field's zero/empty value rather than failing the whole request), so clients
 * must decode defensively too.
 */

@Serializable
data class HomeNearPulse(
    val statewideTotal: Int = 0,
    val nearTotal: Int = 0,
    val nearOpen: Int = 0,
    val locationLabel: String? = null,
)

@Serializable
data class HomeMyOpenIssues(
    val count: Int = 0,
    val items: List<Issue> = emptyList(),
)

@Serializable
data class HomeLeaderboardEntry(
    val rank: Int = 0,
    val name: String = "",
    val points: Int = 0,
)

@Serializable
data class HomeTopIssueType(
    val categorySlug: String = "",
    val name: String = "",
    val count: Int = 0,
)

@Serializable
data class HomeRepresentative(
    val role: String = "",
    val name: String = "",
    val party: String? = null,
    val constituency: String? = null,
)

@Serializable
data class HomeModule(
    val key: String = "",
    val title: String = "",
    val titleLocal: String? = null,
    val icon: String? = null,
    val route: String = "",
    val enabled: Boolean = true,
)

@Serializable
data class HomeResponse(
    val nearPulse: HomeNearPulse = HomeNearPulse(),
    val recentIssues: List<Issue> = emptyList(),
    val myOpenIssues: HomeMyOpenIssues = HomeMyOpenIssues(),
    val leaderboard: List<HomeLeaderboardEntry> = emptyList(),
    val topIssueTypes: List<HomeTopIssueType> = emptyList(),
    val representatives: List<HomeRepresentative> = emptyList(),
    val modules: List<HomeModule> = emptyList(),
)
