package app.nammatn.feature.auth

import android.content.Context
import androidx.glance.appwidget.updateAll
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import app.nammatn.core.di.AppContainer
import app.nammatn.core.fcm.FcmRegistration
import app.nammatn.data.model.AuthUser
import app.nammatn.feature.widget.HomeWidgetRepository
import app.nammatn.feature.widget.NammaWidget
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

sealed interface SessionState {
    data object Loading : SessionState
    data class Authed(val user: AuthUser) : SessionState
    data object Guest : SessionState
    data object Unauthed : SessionState
}

/** A stale signed-in session returns to auth; a guest has no session to expire. */
internal fun SessionState.afterSessionExpiry(): SessionState =
    if (this is SessionState.Guest) SessionState.Guest else SessionState.Unauthed

class SessionViewModel(private val container: AppContainer) : ViewModel() {

    private val _state = MutableStateFlow<SessionState>(SessionState.Loading)
    val state: StateFlow<SessionState> = _state.asStateFlow()

    private val _busy = MutableStateFlow(false)
    val busy: StateFlow<Boolean> = _busy.asStateFlow()

    private val _error = MutableStateFlow<String?>(null)
    val error: StateFlow<String?> = _error.asStateFlow()

    val currentUser: AuthUser? get() = (_state.value as? SessionState.Authed)?.user

    init {
        container.api.onSessionExpired = {
            _state.value = _state.value.afterSessionExpiry()
        }
        bootstrap()
    }

    private fun bootstrap() {
        viewModelScope.launch {
            if (!container.tokenStore.isLoggedIn) {
                _state.value = SessionState.Unauthed
                return@launch
            }
            runCatching { container.authService.currentUser() }
                .onSuccess { _state.value = SessionState.Authed(it) }
                .onFailure {
                    container.tokenStore.clear()
                    _state.value = SessionState.Unauthed
                }
        }
    }

    fun login(email: String, password: String) {
        viewModelScope.launch {
            _busy.value = true
            _error.value = null
            runCatching { container.authService.login(email.trim(), password) }
                .onSuccess { _state.value = SessionState.Authed(it) }
                .onFailure { _error.value = it.message ?: "Sign-in failed." }
            _busy.value = false
        }
    }

    fun signInWithGoogle(activityContext: Context) {
        viewModelScope.launch {
            _busy.value = true
            _error.value = null
            runCatching {
                val idToken = container.googleSignIn.signIn(activityContext)
                container.authService.googleSignIn(idToken)
            }
                .onSuccess { _state.value = SessionState.Authed(it) }
                .onFailure { e ->
                    if (e !is GoogleAuthCancelled) {
                        _error.value = e.message ?: "Google sign-in failed."
                    }
                }
            _busy.value = false
        }
    }

    fun refreshUser() {
        viewModelScope.launch {
            runCatching { container.authService.currentUser() }
                .onSuccess { _state.value = SessionState.Authed(it) }
        }
    }

    /** Enters the public, read-only shell without creating an account. */
    fun continueAsGuest() {
        _error.value = null
        _state.value = SessionState.Guest
    }

    /** Leaves guest mode so an account-only action can be completed. */
    fun requireSignIn() {
        _state.value = SessionState.Unauthed
    }

    /** Registers the current FCM token with the backend. Safe to call repeatedly;
     *  no-ops when push isn't configured (no google-services.json). */
    fun registerPushToken() {
        viewModelScope.launch {
            FcmRegistration.registerCurrentToken(container.devicesService)
        }
    }

    fun logout() {
        viewModelScope.launch {
            // Best-effort unregister BEFORE clearing tokens (the endpoint needs auth).
            runCatching { FcmRegistration.unregisterCurrentToken(container.devicesService) }
            container.authService.logout()
            resetHomeWidget()
            _state.value = SessionState.Unauthed
        }
    }

    /**
     * Clears the local session WITHOUT calling the logout endpoint. Used after the
     * account has already been erased server-side (DELETE /me) — there's nothing left
     * to log out — so we just wipe the stored tokens and drop to the login screen.
     */
    fun clearSessionAfterAccountDeletion() {
        container.tokenStore.clear()
        viewModelScope.launch { resetHomeWidget() }
        _state.value = SessionState.Unauthed
    }

    /** Drops the home-screen widget back to its signed-out state on sign-out. */
    private suspend fun resetHomeWidget() {
        runCatching {
            val ctx = container.appContext
            HomeWidgetRepository(ctx).clear()
            NammaWidget().updateAll(ctx)
        }
    }

    fun clearError() { _error.value = null }
}
