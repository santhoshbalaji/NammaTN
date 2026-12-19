package app.nammatn.data.service

import app.nammatn.core.network.ApiClient
import app.nammatn.data.model.AuthUser
import app.nammatn.data.model.ResolvedLocation
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put

class ProfileService(private val api: ApiClient) {

    suspend fun resolveLocation(lat: Double, lon: Double): ResolvedLocation =
        api.post("/profile/resolve-location", buildJsonObject {
            put("lat", lat)
            put("lon", lon)
        })

    suspend fun saveLocation(resolved: ResolvedLocation): AuthUser =
        api.put("/profile", buildJsonObject {
            put("districtId", resolved.districtId)
            put("talukId", resolved.talukId)
            put("villageId", resolved.villageId)
            put("assemblyConstituencyId", resolved.acId)
        })

    suspend fun updateLeaderboardOptIn(optIn: Boolean) {
        api.send("POST", "/users/me/leaderboard-opt-in", buildJsonObject { put("optIn", optIn) })
    }
}
