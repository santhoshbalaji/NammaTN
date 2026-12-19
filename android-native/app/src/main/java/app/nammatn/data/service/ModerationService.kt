package app.nammatn.data.service

import app.nammatn.core.network.ApiClient
import app.nammatn.data.generated.ApiEndpoints
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.jsonArray
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import kotlinx.serialization.json.put

/**
 * UGC-moderation endpoints required by Apple Guideline 1.2 / Google Play UGC policy:
 * flag objectionable content, block a user, and manage the caller's block list. All
 * require auth. Uses the OpenAPI-generated endpoint constants so the paths stay in
 * lockstep with the backend contract.
 *
 * Reports (issues) are anonymous by design — no author id is exposed on their
 * payloads — so [flagContent] only ever needs a target type + id, never an author.
 * Blocking is only wired where a surface actually exposes an author id; the
 * blocked-accounts screen (see [blockedUserIds] / [unblockUser]) makes the feature
 * reviewable regardless.
 */
class ModerationService(private val api: ApiClient) {

    /**
     * POST /flags — flags a piece of content for review. [targetType] is one of
     * "issue" | "proposal" | "consultation_response"; [reason] is one of the six
     * canonical reasons ("spam", "harassment", "hate_or_abuse", "misinformation",
     * "personal_info", "other"). [note] is optional free text (used with "other").
     * Fire-and-forget: the server replies `{ "ok": true }`.
     */
    suspend fun flagContent(
        targetType: String,
        targetId: String,
        reason: String,
        note: String? = null,
    ) {
        api.send("POST", ApiEndpoints.flagContent.path, buildJsonObject {
            put("targetType", targetType)
            put("targetId", targetId)
            put("reason", reason)
            note?.trim()?.takeIf { it.isNotEmpty() }?.let { put("note", it) }
        })
    }

    /**
     * GET /me/blocks → `{ "blockedUserIds": ["<uuid>", ...] }`. Decoded off the raw
     * body so we don't need a generated model just for one array. Returns an empty
     * list if the field is missing.
     */
    suspend fun blockedUserIds(): List<String> {
        val text = api.raw("GET", ApiEndpoints.listMyBlocks.path, null, null)
        val arr = api.json.parseToJsonElement(text)
            .jsonObject["blockedUserIds"]
            ?.jsonArray
            ?: return emptyList()
        return arr.map { it.jsonPrimitive.content }
    }

    /** POST /users/{id}/block — hides a user's content from the caller. */
    suspend fun blockUser(userId: String) {
        api.send("POST", ApiEndpoints.path(ApiEndpoints.blockUser.path, mapOf("id" to userId)))
    }

    /** DELETE /users/{id}/block — reverses a block. */
    suspend fun unblockUser(userId: String) {
        api.send("DELETE", ApiEndpoints.path(ApiEndpoints.unblockUser.path, mapOf("id" to userId)))
    }
}
