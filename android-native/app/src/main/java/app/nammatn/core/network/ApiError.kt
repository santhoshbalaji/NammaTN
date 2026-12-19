package app.nammatn.core.network

/** Mirrors the iOS `APIError` — a user-presentable failure with an optional HTTP status. */
class ApiError(
    val statusCode: Int? = null,
    override val message: String,
    /** Stable machine-readable code from the server error envelope (see the backend
     * httputil.Code* taxonomy). Branch on this rather than the message — e.g. to
     * localize, or to special-case invalid_credentials / voting_disabled. */
    val code: String? = null,
) : Exception(message) {

    val isSessionExpired: Boolean get() = statusCode == 401

    companion object {
        val network = ApiError(null, "Network error. Check your connection and try again.")
        val sessionExpired = ApiError(401, "Your session has expired. Please sign in again.")

        fun from(statusCode: Int, serverMessage: String?, code: String? = null): ApiError {
            val msg = serverMessage?.takeIf { it.isNotBlank() } ?: when (statusCode) {
                in 500..599 -> "Something went wrong on our end. Please try again."
                401 -> "Your session has expired. Please sign in again."
                403 -> "You don't have permission to do that."
                404 -> "Not found."
                else -> "Request failed ($statusCode)."
            }
            return ApiError(statusCode, msg, code)
        }
    }
}
