package app.nammatn.data.service

import app.nammatn.core.i18n.LocaleManager
import app.nammatn.core.network.ApiClient
import app.nammatn.data.generated.ApiEndpoints
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put

/**
 * Registers / unregisters this device's FCM token with the backend so it can send
 * push for issues the user follows. Body matches the generated [DeviceRegistration]
 * model: `{ platform: "android", token, locale }`. Both calls require auth.
 */
class DevicesService(private val api: ApiClient) {

    /**
     * Registers (upserts) the token. [locale] is the app UI language ("en" | "ta"),
     * which the backend uses to pick the push copy; re-registering with a new locale
     * after a language switch updates it.
     */
    suspend fun register(token: String, locale: String = LocaleManager.currentTag()) {
        api.send("POST", ApiEndpoints.postDevices.path, buildJsonObject {
            put("platform", "android")
            put("token", token)
            put("locale", if (locale == LocaleManager.TAMIL) LocaleManager.TAMIL else LocaleManager.ENGLISH)
        })
    }

    suspend fun unregister(token: String) {
        api.send("DELETE", ApiEndpoints.deleteDevices.path, buildJsonObject {
            put("token", token)
        })
    }
}
