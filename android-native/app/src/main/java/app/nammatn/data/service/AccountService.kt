package app.nammatn.data.service

import app.nammatn.core.network.ApiClient
import app.nammatn.data.generated.ApiEndpoints

/**
 * Self-service data-rights endpoints (DPDP-style): export everything we hold about
 * the signed-in user, and erase the account. Both require auth and act on the caller
 * only (no id parameter). Uses the OpenAPI-generated endpoint constants so the paths
 * stay in lockstep with the backend contract.
 */
class AccountService(private val api: ApiClient) {

    /**
     * GET /me/data-export → the user's full data bundle as raw JSON text, returned
     * verbatim for the caller to persist to Downloads / share. We hand back the body
     * string (not a decoded model) so the saved file is exactly the server's payload.
     */
    suspend fun exportData(): String =
        api.raw("GET", ApiEndpoints.getMeDataExport.path, null, null)

    /**
     * DELETE /me → permanently erases the signed-in user's account. On success the
     * caller must clear the local session (tokens) and return to login.
     */
    suspend fun deleteAccount() {
        api.send("DELETE", ApiEndpoints.deleteMe.path)
    }
}
