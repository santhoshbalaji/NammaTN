package app.nammatn.data.service

import app.nammatn.core.network.ApiClient
import app.nammatn.data.generated.ApiEndpoints
import app.nammatn.data.generated.AppConfig

/**
 * Fetches the platform gate config from `GET /app-config`. The backend keys off the
 * `X-Client-Type: android` + `X-Client-Version` headers (already set by [ApiClient])
 * and returns whether this build must/should upgrade plus a feature-flag map.
 * Mirrors the iOS app-config check.
 */
class AppConfigService(private val api: ApiClient) {

    suspend fun fetch(): AppConfig =
        api.get(ApiEndpoints.getAppConfig.path)
}
