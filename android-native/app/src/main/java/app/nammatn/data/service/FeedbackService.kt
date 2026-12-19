package app.nammatn.data.service

import app.nammatn.core.network.ApiClient
import app.nammatn.data.generated.ApiEndpoints
import app.nammatn.data.generated.ProductFeedbackCreateRequest
import app.nammatn.data.generated.ProductFeedbackReceipt
import kotlinx.serialization.json.encodeToJsonElement

/**
 * Private product feedback to the NammaTN team (`POST /feedback`, PR #167). This is
 * not a government grievance and is never routed to a department, Minister or MLA.
 * Works signed in or anonymously; `allowContact` is honoured only when signed in.
 */
class FeedbackService(private val api: ApiClient) {

    suspend fun submit(request: ProductFeedbackCreateRequest): ProductFeedbackReceipt =
        api.post(ApiEndpoints.createProductFeedback.path, api.json.encodeToJsonElement(request))
}
