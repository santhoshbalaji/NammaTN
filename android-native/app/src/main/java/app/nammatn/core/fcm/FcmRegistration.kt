package app.nammatn.core.fcm

import app.nammatn.data.service.DevicesService
import com.google.firebase.messaging.FirebaseMessaging
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlin.coroutines.resume

/**
 * Thin, crash-proof wrapper around FCM token management.
 *
 * Every entry point is guarded so that when there is no `google-services.json`
 * (hence no default FirebaseApp) — which is our shipping state — these calls quietly
 * no-op instead of throwing `IllegalStateException`. This mirrors how the backend's
 * push sender is inert without service-account credentials: the code is correct and
 * compiles, real delivery just needs the config dropped in later.
 */
object FcmRegistration {

    /**
     * Fetches the current FCM token (suspending) and registers it with the backend.
     * Called after login + notification-permission. No-ops if Firebase is unconfigured.
     */
    suspend fun registerCurrentToken(devices: DevicesService) {
        val token = currentToken() ?: return
        runCatching { devices.register(token) }
    }

    /** Unregisters the current token on logout. No-ops if Firebase is unconfigured. */
    suspend fun unregisterCurrentToken(devices: DevicesService) {
        val token = currentToken() ?: return
        runCatching { devices.unregister(token) }
    }

    /**
     * Returns the FCM registration token, or null if Firebase isn't configured or the
     * fetch fails. The whole body is wrapped so a missing default app never crashes.
     */
    private suspend fun currentToken(): String? = runCatching {
        suspendCancellableCoroutine { cont ->
            FirebaseMessaging.getInstance().token
                .addOnSuccessListener { token -> cont.resume(token) }
                .addOnFailureListener { cont.resume(null) }
        }
    }.getOrNull()
}
