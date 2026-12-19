package app.nammatn.core.network

import app.nammatn.BuildConfig
import app.nammatn.core.auth.TokenStore
import app.nammatn.core.config.AppConfig
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import okhttp3.Headers
import okhttp3.HttpUrl.Companion.toHttpUrl
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.MultipartBody
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody
import okhttp3.RequestBody.Companion.toRequestBody
import java.io.IOException
import java.util.concurrent.TimeUnit

/** Response body paired with its headers, for callers that need pagination headers etc. */
data class RawResponse(val body: String, val headers: Headers)

/**
 * A 401 only represents an expired mobile session when the request actually
 * carried a bearer token. Public/guest requests can legitimately receive a 401
 * from an account-only endpoint; attempting refresh in that case used to invoke
 * the global session-expired callback and eject a guest back to the login screen.
 */
internal fun shouldAttemptSessionRefresh(
    statusCode: Int,
    isAuthPath: Boolean,
    hasBearerToken: Boolean,
): Boolean = statusCode == 401 && !isAuthPath && hasBearerToken

/**
 * Thread-safe HTTP client with bearer auth and transparent refresh on 401.
 * Backend contract: POST /auth/login|google -> { accessToken, refreshToken, user }
 *                   POST /auth/refresh { refreshToken } -> { accessToken, refreshToken }
 * Every request carries `X-Client-Type: android` (a mobile client, so the server
 * returns tokens in the body) plus `X-Client-Version` for /app-config gating.
 * Mirrors the iOS `APIClient`.
 */
class ApiClient(private val tokenStore: TokenStore) {

    val json = Json {
        ignoreUnknownKeys = true
        explicitNulls = false
        coerceInputValues = true
        isLenient = true
    }

    var onSessionExpired: suspend () -> Unit = {}

    private val refreshMutex = Mutex()
    private val baseUrl = AppConfig.apiBaseUrl

    private val http = OkHttpClient.Builder()
        .connectTimeout(15, TimeUnit.SECONDS)
        .readTimeout(30, TimeUnit.SECONDS)
        .build()

    private val jsonMedia = "application/json; charset=utf-8".toMediaType()

    // ---- Typed convenience wrappers (reified decode) ----

    suspend inline fun <reified T> get(path: String, query: Map<String, String>? = null): T =
        json.decodeFromString(raw("GET", path, query, null))

    suspend inline fun <reified T> post(path: String, body: JsonElement? = null): T =
        json.decodeFromString(raw("POST", path, null, body))

    suspend inline fun <reified T> put(path: String, body: JsonElement? = null): T =
        json.decodeFromString(raw("PUT", path, null, body))

    suspend inline fun <reified T> patch(path: String, body: JsonElement? = null): T =
        json.decodeFromString(raw("PATCH", path, null, body))

    suspend inline fun <reified T> delete(path: String, query: Map<String, String>? = null): T =
        json.decodeFromString(raw("DELETE", path, query, null))

    /** Fire-and-forget for void endpoints (logout, mark-read, opt-in). */
    suspend fun send(method: String, path: String, body: JsonElement? = null) {
        raw(method, path, null, body)
    }

    // ---- Core request execution (public so reified inline wrappers can call it) ----

    suspend fun raw(
        method: String,
        path: String,
        query: Map<String, String>?,
        body: JsonElement?,
        headers: Map<String, String>? = null,
    ): String {
        val requestBody: RequestBody? = body?.let { it.toString().toRequestBody(jsonMedia) }
        val request = buildRequest(method, path, query, requestBody, headers)
        return execute(request, isAuthPath = path.contains("/auth/")).body
    }

    /**
     * Like [raw] but also returns the response headers — used by cursor-paginated GETs
     * that read `X-Next-Cursor` / `X-Has-More` off the response (see [IssuesService.feed]).
     * GET-only for now; extend if a mutation ever needs response headers too.
     */
    suspend fun rawWithHeaders(
        method: String,
        path: String,
        query: Map<String, String>?,
    ): RawResponse {
        val request = buildRequest(method, path, query, null, null)
        return execute(request, isAuthPath = path.contains("/auth/"))
    }

    /**
     * Uploads raw bytes to a presigned S3/R2 PUT URL. No auth/client headers are
     * added so the request matches the signature. In the emulator debug build the
     * URL host is rewritten to the loopback alias, but the ORIGINAL Host header is
     * preserved so the presigned signature (which signs `host`) still validates.
     */
    suspend fun putToUrl(url: String, bytes: ByteArray, contentType: String) =
        withContext(Dispatchers.IO) {
            val connectUrl = localize(url)
            val builder = Request.Builder()
                .url(connectUrl)
                .put(bytes.toRequestBody(contentType.toMediaType()))
            if (connectUrl != url) {
                val original = url.toHttpUrl()
                builder.header("Host", "${original.host}:${original.port}")
            }
            val response = try {
                http.newCall(builder.build()).execute()
            } catch (e: IOException) {
                throw ApiError.network
            }
            response.use {
                if (it.code >= 400) {
                    throw ApiError.from(it.code, "Photo upload failed (${it.code}).")
                }
            }
        }

    /**
     * In the emulator debug build the backend signs storage URLs against
     * `localhost` (the host's MinIO), which the emulator can't reach — rewrite to
     * the host loopback alias. A no-op for production (R2) URLs.
     */
    fun localize(url: String): String =
        if (baseUrl.contains("10.0.2.2")) {
            url.replace("localhost", "10.0.2.2").replace("127.0.0.1", "10.0.2.2")
        } else {
            url
        }

    /** Multipart upload for report photos. Returns the raw response body. */
    suspend fun uploadMultipart(
        path: String,
        fields: Map<String, String>,
        imageBytes: ByteArray,
        imageFieldName: String = "photo",
        fileName: String = "photo.jpg",
    ): String {
        val builder = MultipartBody.Builder().setType(MultipartBody.FORM)
        fields.forEach { (k, v) -> builder.addFormDataPart(k, v) }
        builder.addFormDataPart(
            imageFieldName,
            fileName,
            imageBytes.toRequestBody("image/jpeg".toMediaType()),
        )
        val request = buildRequest("POST", path, null, builder.build())
        return execute(request, isAuthPath = false).body
    }

    // ---- Internals ----

    private fun buildRequest(
        method: String,
        path: String,
        query: Map<String, String>?,
        body: RequestBody?,
        headers: Map<String, String>? = null,
    ): Request {
        val urlBuilder = (baseUrl + path).toHttpUrl().newBuilder()
        query?.forEach { (k, v) -> urlBuilder.addQueryParameter(k, v) }

        val builder = Request.Builder()
            .url(urlBuilder.build())
            .header("X-Client-Type", "android")
            .header("X-Client-Version", BuildConfig.VERSION_NAME)
            .header("Accept", "application/json")
        tokenStore.accessToken?.let { builder.header("Authorization", "Bearer $it") }
        // Caller-supplied headers (e.g. Idempotency-Key on POST /issues). A 401-refresh
        // retry rebuilds from this request via newBuilder(), so these survive the retry.
        headers?.forEach { (k, v) -> builder.header(k, v) }

        return when (method) {
            "GET" -> builder.get()
            "DELETE" -> if (body != null) builder.delete(body) else builder.delete()
            else -> builder.method(method, body ?: ByteArray(0).toRequestBody(null))
        }.build()
    }

    private suspend fun execute(request: Request, isAuthPath: Boolean): RawResponse =
        withContext(Dispatchers.IO) {
            val response = try {
                http.newCall(request).execute()
            } catch (e: IOException) {
                throw ApiError.network
            }

            response.use { resp ->
                if (shouldAttemptSessionRefresh(
                        statusCode = resp.code,
                        isAuthPath = isAuthPath,
                        hasBearerToken = request.header("Authorization")?.startsWith("Bearer ") == true,
                    )
                ) {
                    val refreshed = tryRefresh()
                    if (refreshed) {
                        return@withContext retry(request)
                    } else {
                        tokenStore.clear()
                        onSessionExpired()
                        throw ApiError.sessionExpired
                    }
                }
                val text = resp.body?.string().orEmpty()
                if (resp.code >= 400) {
                    throw ApiError.from(resp.code, extractServerMessage(text), extractServerCode(text))
                }
                RawResponse(text, resp.headers)
            }
        }

    private suspend fun retry(original: Request): RawResponse = withContext(Dispatchers.IO) {
        val retried = original.newBuilder().apply {
            tokenStore.accessToken?.let { header("Authorization", "Bearer $it") }
        }.build()
        val resp = try {
            http.newCall(retried).execute()
        } catch (e: IOException) {
            throw ApiError.network
        }
        resp.use {
            val text = it.body?.string().orEmpty()
            if (it.code >= 400) throw ApiError.from(it.code, extractServerMessage(text), extractServerCode(text))
            RawResponse(text, it.headers)
        }
    }

    private suspend fun tryRefresh(): Boolean = refreshMutex.withLock {
        val refresh = tokenStore.refreshToken ?: return false
        val body = """{"refreshToken":"$refresh"}""".toRequestBody(jsonMedia)
        val request = Request.Builder()
            .url((baseUrl + "/auth/refresh").toHttpUrl())
            .header("X-Client-Type", "android")
            .header("X-Client-Version", BuildConfig.VERSION_NAME)
            .post(body)
            .build()
        try {
            http.newCall(request).execute().use { resp ->
                if (resp.code >= 400) return false
                val obj = json.parseToJsonElement(resp.body?.string().orEmpty()).jsonObject
                val access = obj["accessToken"]?.jsonPrimitive?.content ?: return false
                val newRefresh = obj["refreshToken"]?.jsonPrimitive?.content ?: refresh
                tokenStore.save(access, newRefresh)
                true
            }
        } catch (e: Exception) {
            false
        }
    }

    private fun extractServerMessage(body: String): String? = try {
        val el = json.parseToJsonElement(body)
        (el as? JsonObject)?.let { obj ->
            (obj["message"] ?: obj["error"])?.jsonPrimitive?.content
        }
    } catch (e: Exception) {
        null
    }

    // Stable machine-readable error code from the server envelope ({"error","code"}).
    private fun extractServerCode(body: String): String? = try {
        (json.parseToJsonElement(body) as? JsonObject)?.get("code")?.jsonPrimitive?.content
    } catch (e: Exception) {
        null
    }
}
