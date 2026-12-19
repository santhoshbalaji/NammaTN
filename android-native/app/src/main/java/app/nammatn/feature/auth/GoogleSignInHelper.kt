package app.nammatn.feature.auth

import android.content.Context
import androidx.credentials.CredentialManager
import androidx.credentials.CustomCredential
import androidx.credentials.GetCredentialRequest
import androidx.credentials.exceptions.GetCredentialCancellationException
import androidx.credentials.exceptions.GetCredentialException
import androidx.credentials.exceptions.NoCredentialException
import app.nammatn.core.config.AppConfig
import com.google.android.libraries.identity.googleid.GetGoogleIdOption
import com.google.android.libraries.identity.googleid.GoogleIdTokenCredential
import com.google.android.libraries.identity.googleid.GoogleIdTokenParsingException

class GoogleAuthCancelled : Exception("Sign-in cancelled")
class GoogleAuthError(message: String) : Exception(message)

/**
 * Wraps the Jetpack Credential Manager "Sign in with Google" flow — the current
 * Android-recommended replacement for the deprecated GoogleSignInClient. Returns
 * the Google ID token, which is posted to the backend `/auth/google`.
 */
class GoogleSignInHelper(appContext: Context) {

    private val credentialManager = CredentialManager.create(appContext)

    /** Presents the Google account chooser and returns the ID token string. */
    suspend fun signIn(activityContext: Context): String {
        if (AppConfig.googleWebClientId.isBlank()) {
            throw GoogleAuthError("Google sign-in is not configured (missing web client ID).")
        }

        // Try authorized accounts first for a one-tap feel, then fall back to the
        // full account picker if none are already authorized for this app.
        // A null from BOTH means Credential Manager returned NoCredentialException —
        // usually a config issue (this build's signing SHA-1 + package must be
        // registered as an Android OAuth client in the same project as the web
        // client ID), not literally an empty device.
        return runSignIn(activityContext, filterByAuthorized = true)
            ?: runSignIn(activityContext, filterByAuthorized = false)
            ?: throw GoogleAuthError(
                "Couldn't start Google sign-in. Make sure you're signed in to a " +
                    "Google account, then try again.",
            )
    }

    private suspend fun runSignIn(context: Context, filterByAuthorized: Boolean): String? {
        val option = GetGoogleIdOption.Builder()
            .setFilterByAuthorizedAccounts(filterByAuthorized)
            .setServerClientId(AppConfig.googleWebClientId)
            .setAutoSelectEnabled(false)
            .build()
        val request = GetCredentialRequest.Builder().addCredentialOption(option).build()

        return try {
            val result = credentialManager.getCredential(context, request)
            val credential = result.credential
            if (credential is CustomCredential &&
                credential.type == GoogleIdTokenCredential.TYPE_GOOGLE_ID_TOKEN_CREDENTIAL
            ) {
                try {
                    GoogleIdTokenCredential.createFrom(credential.data).idToken
                } catch (e: GoogleIdTokenParsingException) {
                    throw GoogleAuthError("Google did not return a valid token.")
                }
            } else {
                throw GoogleAuthError("Unexpected credential type from Google.")
            }
        } catch (e: NoCredentialException) {
            null // Let the caller fall back to the non-filtered request.
        } catch (e: GetCredentialCancellationException) {
            throw GoogleAuthCancelled()
        } catch (e: GetCredentialException) {
            throw GoogleAuthError(e.message ?: "Google sign-in failed.")
        }
    }
}
