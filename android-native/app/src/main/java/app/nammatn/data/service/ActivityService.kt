package app.nammatn.data.service

import app.nammatn.core.network.ApiClient
import app.nammatn.data.model.LeaderboardEntry
import app.nammatn.data.model.Reputation
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put

class ActivityService(private val api: ApiClient) {

    suspend fun reputation(): Reputation = api.get("/users/me/reputation")

    suspend fun leaderboard(): List<LeaderboardEntry> = api.get("/users/leaderboard")

    suspend fun setLeaderboardOptIn(optIn: Boolean) {
        api.send("POST", "/users/me/leaderboard-opt-in", buildJsonObject { put("optIn", optIn) })
    }
}
