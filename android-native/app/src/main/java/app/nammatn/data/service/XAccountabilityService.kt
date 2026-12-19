package app.nammatn.data.service

import app.nammatn.core.network.ApiClient
import app.nammatn.data.generated.ApiEndpoints
import app.nammatn.data.generated.XHandleSuggestion
import app.nammatn.data.generated.XLinkRequest
import app.nammatn.data.generated.XPost
import app.nammatn.data.generated.XTagEditRequest
import app.nammatn.data.generated.XTracker
import app.nammatn.data.model.PresignResponse
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.encodeToJsonElement
import kotlinx.serialization.json.put

/**
 * X accountability endpoints (citizen-posted, official-tagged threads; see
 * `docs/x-accountability.md`). NammaTN never posts to X: these only read the
 * tracker and record what the citizen posted from their own account. Mirrors the
 * web `SocialService`, decoding into the OpenAPI-generated models.
 */
class XAccountabilityService(private val api: ApiClient) {

    private fun path(template: String, issueId: Int, extra: Map<String, Any> = emptyMap()) =
        ApiEndpoints.path(template, mapOf<String, Any>("id" to issueId) + extra)

    /** Public, but personalised (isReporter / draft / canRemove) when a bearer is sent. */
    suspend fun tracker(issueId: Int, lang: String): XTracker =
        api.get(path(ApiEndpoints.getIssueXTracker.path, issueId), mapOf("lang" to if (lang == "ta") "ta" else "en"))

    suspend fun recordPost(issueId: Int, url: String, stage: String): XPost =
        api.post(
            path(ApiEndpoints.recordIssueXPost.path, issueId),
            api.json.encodeToJsonElement(XLinkRequest(url = url, stage = stage)),
        )

    suspend fun recordResponse(issueId: Int, url: String): XPost =
        api.post(
            path(ApiEndpoints.recordIssueXResponse.path, issueId),
            api.json.encodeToJsonElement(XLinkRequest(url = url)),
        )

    /** [kind] is "posts" or "responses". */
    suspend fun remove(issueId: Int, kind: String, itemId: Int) {
        api.send("DELETE", path(ApiEndpoints.removeIssueXItem.path, issueId, mapOf("kind" to kind, "itemId" to itemId)))
    }

    /** Fire-and-forget record of which tags the citizen kept/added when pressing Post. */
    suspend fun tagEdit(issueId: Int, stage: String?, used: List<String>) {
        api.send(
            "POST",
            path(ApiEndpoints.recordIssueXTagEdit.path, issueId),
            api.json.encodeToJsonElement(XTagEditRequest(stage = stage, used = used)),
        )
    }

    suspend fun suggestHandle(issueId: Int, body: XHandleSuggestion) {
        api.send(
            "POST",
            path(ApiEndpoints.suggestIssueXHandle.path, issueId),
            api.json.encodeToJsonElement(body),
        )
    }

    /** Registers the reporter's uploaded link-preview card for [stage]. */
    suspend fun setCard(issueId: Int, url: String, stage: String) {
        api.send("POST", path(ApiEndpoints.setIssueXCard.path, issueId), buildJsonObject {
            put("url", url)
            put("stage", stage)
        })
    }

    /**
     * Uploads a PNG through the same presign → PUT path as report photos
     * ([IssuesService.markFixed]) and returns its public URL as the server issued
     * it (not emulator-localised), since the server checks the card is its own upload.
     */
    suspend fun uploadPng(bytes: ByteArray, fileName: String): String {
        val presign: PresignResponse = api.post("/uploads/presign", buildJsonObject {
            put("filename", fileName)
            put("contentType", "image/png")
            put("size", bytes.size)
        })
        api.putToUrl(presign.uploadUrl, bytes, "image/png")
        return presign.publicUrl
    }
}
