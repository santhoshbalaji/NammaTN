package app.nammatn.data.service

import app.nammatn.core.network.ApiClient
import app.nammatn.data.model.HomeResponse

/**
 * Loads the shared `/home` surface (see the JSON contract shared with the web
 * and iOS clients). Optional auth: the server includes `myOpenIssues` only when
 * a viewer bearer token is attached (see [ApiClient.raw]); `acId`/`districtId`
 * scope the `representatives` field when known.
 */
class HomeService(private val api: ApiClient) {

    suspend fun fetch(acId: Int? = null, districtId: Int? = null): HomeResponse {
        val query = buildMap {
            acId?.let { put("acId", it.toString()) }
            districtId?.let { put("districtId", it.toString()) }
        }
        return api.get("/home", query.ifEmpty { null })
    }
}
