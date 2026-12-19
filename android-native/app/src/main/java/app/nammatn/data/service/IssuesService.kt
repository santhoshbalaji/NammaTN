package app.nammatn.data.service

import app.nammatn.core.network.ApiClient
import app.nammatn.data.generated.ApiEndpoints
import app.nammatn.data.model.Issue
import app.nammatn.data.model.IssueCategory
import app.nammatn.data.model.IssueDetail
import app.nammatn.data.model.IssueUpdate
import app.nammatn.data.model.IssuesPage
import app.nammatn.data.model.NearPulse
import app.nammatn.data.model.PresignResponse
import app.nammatn.data.model.ServiceState
import app.nammatn.data.generated.MapResponse
import app.nammatn.data.generated.NearPulse as GeneratedNearPulse
import kotlinx.serialization.SerializationException
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.int
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import kotlinx.serialization.json.put

enum class FeedScope(val wire: String, val label: String) {
    All("all", "All"),
    Near("near", "Near me"),
    Following("following", "Following"),
}

/**
 * One page of the feed plus the opaque keyset cursor for the next page (see the
 * shared cursor contract in `IssuesService.feed`). [nextCursor] is null/blank when
 * there is no more data; callers should also check [hasMore] since a page can be a
 * full page yet still be the last one.
 */
data class FeedPage(
    val issues: List<Issue>,
    val nextCursor: String?,
    val hasMore: Boolean,
)

class IssuesService(val api: ApiClient) {

    companion object {
        const val PAGE_SIZE = 30

        /**
         * Prefix [ReportViewModel][app.nammatn.feature.report.ReportViewModel] uses to
         * namespace category-specific attribute values inside the flat `fields` string
         * map handed to [createReport] (and persisted verbatim by the offline outbox).
         * Keeping them in the same map — rather than a separate parameter — means a
         * queued report replays its attributes for free.
         */
        const val ATTRIBUTE_PREFIX = "attr:"
    }

    /**
     * Loads a page of the feed via keyset (cursor) pagination — see the shared
     * "cursor contract" (native Android/iOS + web all target the same `/issues`
     * semantics): the server treats `cursor` as an opaque token and, when present,
     * walks forward with `(created_at, id) < (t, id)` instead of `offset`. Passing
     * `cursor = null` starts from the first page. "Following" has its own endpoint
     * (single non-paged response, so it never has a next cursor); "Near me" filters
     * by the viewer's districtId.
     */
    suspend fun feed(
        scope: FeedScope,
        cursor: String? = null,
        search: String? = null,
        districtId: Int? = null,
    ): FeedPage {
        if (scope == FeedScope.Following) {
            // Dedicated endpoint, returns the full watched list in one shot.
            val text = api.raw("GET", "/issues/following", null, null)
            return FeedPage(issues = decodeIssues(text), nextCursor = null, hasMore = false)
        }
        val q = buildMap {
            put("limit", PAGE_SIZE.toString())
            if (!cursor.isNullOrEmpty()) put("cursor", cursor)
            if (!search.isNullOrEmpty()) put("q", search)
            if (scope == FeedScope.Near && districtId != null) put("districtId", districtId.toString())
        }
        val response = api.rawWithHeaders("GET", "/issues", q)
        val next = response.headers["X-Next-Cursor"]?.takeIf { it.isNotEmpty() }
        val hasMore = response.headers["X-Has-More"]?.toBooleanStrictOrNull() ?: (next != null)
        return FeedPage(issues = decodeIssues(response.body), nextCursor = next, hasMore = hasMore)
    }

    suspend fun myReports(): List<Issue> {
        val text = api.raw("GET", "/issues", mapOf("mine" to "true"), null)
        return decodeIssues(text)
    }

    /** Tolerates the backend returning either a bare array or a page object. */
    private fun decodeIssues(text: String): List<Issue> = try {
        api.json.decodeFromString<IssuesPage>(text).issues
    } catch (e: SerializationException) {
        api.json.decodeFromString(text)
    }

    /**
     * Loads map markers for the visible viewport. The backend decides whether to
     * cluster: far out it returns `clustered=true` with [MapResponse.clusters] (each a
     * lat/lng + count), zoomed in it returns `clustered=false` with individual
     * [MapResponse.points]. [bbox] is "minLng,minLat,maxLng,maxLat"; [zoom] is the
     * integer camera zoom so the server picks a sensible cluster grid. Decodes into the
     * OpenAPI-generated [MapResponse] via the generated endpoint constant.
     */
    suspend fun mapPoints(bbox: String, zoom: Int): MapResponse =
        api.get(
            ApiEndpoints.getIssuesMapPoints.path,
            mapOf("bbox" to bbox, "zoom" to zoom.toString()),
        )

    suspend fun detail(id: Int): IssueDetail = api.get("/issues/$id")

    suspend fun updates(id: Int): List<IssueUpdate> = api.get("/issues/$id/updates")

    /** Right-to-Service state (department status, SLA badge, citizen rating). */
    suspend fun serviceStatus(id: Int): ServiceState =
        api.get(ApiEndpoints.getIssueServiceStatus.path.replace("{id}", id.toString()))

    /** Reporter's 1-5 satisfaction rating, submitted once the issue is resolved. */
    suspend fun serviceFeedback(id: Int, rating: Int): ServiceState =
        api.post(
            ApiEndpoints.postIssueServiceFeedback.path.replace("{id}", id.toString()),
            buildJsonObject { put("rating", rating) },
        )

    suspend fun categories(): List<IssueCategory> = api.get("/issues/categories")

    suspend fun similar(category: String, lat: Double, lng: Double): List<Issue> {
        val q = mapOf("category" to category, "lat" to lat.toString(), "lng" to lng.toString())
        return runCatching {
            val text = api.raw("GET", "/issues/similar", q, null)
            try {
                api.json.decodeFromString<IssuesPage>(text).issues
            } catch (e: SerializationException) {
                api.json.decodeFromString<List<Issue>>(text)
            }
        }.getOrDefault(emptyList())
    }

    /**
     * Near-me pulse for the feed hero. Decodes into the OpenAPI-generated
     * [GeneratedNearPulse] (nullable fields) via the generated endpoint constant —
     * proving the codegen pipeline end-to-end — then maps to the UI's non-null
     * [NearPulse]. Best-effort: an unavailable endpoint yields zero counts.
     */
    suspend fun nearPulse(): NearPulse =
        runCatching {
            val g: GeneratedNearPulse = api.get(ApiEndpoints.getIssuesNearPulse.path)
            NearPulse(
                total = g.total ?: 0,
                nearCount = g.nearCount ?: 0,
                locationLabel = g.locationLabel,
            )
        }.getOrDefault(NearPulse())

    suspend fun vote(id: Int, gate: String, value: String): IssueDetail =
        api.post("/issues/$id/vote", buildJsonObject {
            put("gate", gate)
            put("value", value)
        })

    suspend fun retractVote(id: Int, gate: String): IssueDetail =
        api.delete("/issues/$id/vote", mapOf("gate" to gate))

    suspend fun setFollowing(id: Int, follow: Boolean): IssueDetail =
        if (follow) api.post("/issues/$id/follow") else api.delete("/issues/$id/follow")

    suspend fun setVisibility(id: Int, isPublic: Boolean): IssueDetail =
        api.post("/issues/$id/visibility", buildJsonObject { put("isPublic", isPublic) })

    suspend fun markFixed(id: Int, note: String, photoBytes: ByteArray?): IssueDetail {
        var photoUrl: String? = null
        if (photoBytes != null) {
            val presign: PresignResponse = api.post("/uploads/presign", buildJsonObject {
                put("filename", "fix.jpg")
                put("contentType", "image/jpeg")
                put("size", photoBytes.size)
            })
            api.putToUrl(presign.uploadUrl, photoBytes, "image/jpeg")
            photoUrl = api.localize(presign.publicUrl)
        }
        return api.post("/issues/$id/mark-fixed", buildJsonObject {
            put("note", note)
            photoUrl?.let { put("photoUrl", it) }
        })
    }

    suspend fun postUpdate(id: Int, body: String, photoUrl: String? = null): IssueUpdate =
        api.post("/issues/$id/updates", buildJsonObject {
            put("body", body)
            put("updateType", if (photoUrl != null) "fix_evidence" else "note")
            if (photoUrl != null) put("photoUrl", photoUrl)
        })

    /**
     * Creates a report. The backend expects a JSON body with a pre-uploaded
     * `photoUrl`, so we: (1) presign a storage URL, (2) PUT the photo bytes to it,
     * (3) POST the issue as JSON. Returns the new issue id.
     *
     * [idempotencyKey], when non-blank, is sent as the `Idempotency-Key` request
     * header so a replayed/retried submit of the *same* queued report collapses into
     * one issue on the backend instead of duplicating. The offline outbox assigns a
     * stable key per report (see [app.nammatn.data.outbox.PendingReport]); a direct
     * call may omit it.
     */
    suspend fun createReport(
        fields: Map<String, String>,
        photoBytes: ByteArray,
        idempotencyKey: String? = null,
    ): Int {
        // 1. Ask the backend for a presigned upload URL.
        val presign: PresignResponse = api.post("/uploads/presign", buildJsonObject {
            put("filename", "report.jpg")
            put("contentType", "image/jpeg")
            put("size", photoBytes.size)
        })
        // 2. Upload the bytes directly to object storage (putToUrl handles the
        // emulator host rewrite + signature-preserving Host header internally).
        api.putToUrl(presign.uploadUrl, photoBytes, "image/jpeg")
        // 3. Create the issue (JSON; backend field is `category`, isPublic is a bool).
        val body = createIssueBody(fields, api.localize(presign.publicUrl))
        val headers = idempotencyKey
            ?.takeIf { it.isNotBlank() }
            ?.let { mapOf("Idempotency-Key" to it) }
        val raw = api.raw("POST", "/issues", null, body, headers)
        return api.json.parseToJsonElement(raw).jsonObject["id"]!!.jsonPrimitive.int
    }

    /** Creates a public report without an account. Anonymous uploads intentionally
     * omit photos because the object-storage presign endpoint requires a session. */
    suspend fun createAnonymousReport(fields: Map<String, String>): Int {
        val raw = api.raw("POST", "/issues/anonymous", null, createIssueBody(fields, null))
        return api.json.parseToJsonElement(raw).jsonObject["id"]!!.jsonPrimitive.int
    }

    private fun createIssueBody(fields: Map<String, String>, photoUrl: String?) =
        buildJsonObject {
            put("category", fields["categorySlug"].orEmpty())
            put("title", fields["title"].orEmpty())
            put("description", fields["description"].orEmpty())
            fields["latitude"]?.toDoubleOrNull()?.let { put("latitude", it) }
            fields["longitude"]?.toDoubleOrNull()?.let { put("longitude", it) }
            fields["districtId"]?.toIntOrNull()?.let { put("districtId", it) }
            fields["talukId"]?.toIntOrNull()?.let { put("talukId", it) }
            fields["villageId"]?.toIntOrNull()?.let { put("villageId", it) }
            fields["acId"]?.toIntOrNull()?.let { put("acId", it) }
            fields["locationText"]?.takeIf { it.isNotBlank() }?.let { put("locationText", it) }
            // Facility / asset links (web report-issue parity). A mineral-asset report
            // is always private — the caller sets isPublic=false and the backend's
            // mining policy enforces it too.
            fields["mineralAssetId"]?.toIntOrNull()?.let { put("mineralAssetId", it) }
            fields["hospitalId"]?.toIntOrNull()?.let { put("hospitalId", it) }
            fields["policeStationId"]?.toIntOrNull()?.let { put("policeStationId", it) }
            put("isPublic", fields["isPublic"] == "true")
            photoUrl?.let { put("photoUrl", it) }
            val attributeEntries = fields.filterKeys { it.startsWith(ATTRIBUTE_PREFIX) }
            if (attributeEntries.isNotEmpty()) {
                put(
                    "attributes",
                    buildJsonObject {
                        attributeEntries.forEach { (key, value) ->
                            put(key.removePrefix(ATTRIBUTE_PREFIX), value)
                        }
                    },
                )
            }
        }
}
