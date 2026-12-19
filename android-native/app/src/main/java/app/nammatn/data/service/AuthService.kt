package app.nammatn.data.service

import app.nammatn.core.auth.TokenStore
import app.nammatn.core.network.ApiClient
import app.nammatn.data.model.AuthResponse
import app.nammatn.data.model.AuthUser
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put

class AuthService(
    private val api: ApiClient,
    private val tokenStore: TokenStore,
) {
    suspend fun login(email: String, password: String): AuthUser {
        val res: AuthResponse = api.post("/auth/login", buildJsonObject {
            put("email", email)
            put("password", password)
        })
        tokenStore.save(res.accessToken, res.refreshToken)
        return res.user
    }

    suspend fun googleSignIn(idToken: String): AuthUser {
        val res: AuthResponse = api.post("/auth/google", buildJsonObject {
            put("idToken", idToken)
        })
        tokenStore.save(res.accessToken, res.refreshToken)
        return res.user
    }

    suspend fun currentUser(): AuthUser = api.get("/auth/me")

    suspend fun logout() {
        runCatching { api.send("POST", "/auth/logout") }
        tokenStore.clear()
    }
}
