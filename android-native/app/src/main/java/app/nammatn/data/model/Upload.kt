package app.nammatn.data.model

import kotlinx.serialization.Serializable

/** Response from POST /uploads/presign — a short-lived PUT URL + the permanent public URL. */
@Serializable
data class PresignResponse(
    val uploadUrl: String = "",
    val key: String = "",
    val publicUrl: String = "",
)
