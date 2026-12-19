package app.nammatn.core.config

import app.nammatn.BuildConfig

object AppConfig {
    /** Base URL for the Go backend, e.g. http://10.0.2.2:8080/api/v1 in debug. */
    val apiBaseUrl: String = BuildConfig.API_BASE_URL.trimEnd('/')

    /**
     * The Google **web** client ID used as the server-client-id when requesting
     * an ID token via Credential Manager. The resulting token's audience equals
     * this web client ID, which the backend must accept.
     */
    val googleWebClientId: String = BuildConfig.GOOGLE_WEB_CLIENT_ID
}
