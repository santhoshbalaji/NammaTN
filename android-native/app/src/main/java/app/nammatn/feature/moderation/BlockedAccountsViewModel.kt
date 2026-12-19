package app.nammatn.feature.moderation

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import app.nammatn.core.di.AppContainer
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

data class BlockedAccountsUiState(
    val blockedUserIds: List<String> = emptyList(),
    val loading: Boolean = true,
    val error: String? = null,
    /** Ids currently being unblocked, so their row can show a spinner + disable. */
    val unblocking: Set<String> = emptySet(),
)

/**
 * Backs the Settings → Blocked accounts screen. Loads the caller's block list
 * (GET /me/blocks) and lets them reverse a block (DELETE /users/{id}/block). Because
 * most content is anonymous, this screen is the primary place the block feature is
 * surfaced + reviewable.
 */
class BlockedAccountsViewModel(private val container: AppContainer) : ViewModel() {

    private val _ui = MutableStateFlow(BlockedAccountsUiState())
    val ui: StateFlow<BlockedAccountsUiState> = _ui.asStateFlow()

    init {
        load()
    }

    fun load() {
        viewModelScope.launch {
            _ui.value = _ui.value.copy(loading = true, error = null)
            runCatching { container.moderationService.blockedUserIds() }
                .onSuccess { ids ->
                    _ui.value = _ui.value.copy(blockedUserIds = ids, loading = false, error = null)
                }
                .onFailure { e ->
                    _ui.value = _ui.value.copy(
                        loading = false,
                        error = e.message ?: "Could not load your blocked accounts.",
                    )
                }
        }
    }

    fun unblock(userId: String) {
        if (userId in _ui.value.unblocking) return
        viewModelScope.launch {
            _ui.value = _ui.value.copy(unblocking = _ui.value.unblocking + userId)
            runCatching { container.moderationService.unblockUser(userId) }
                .onSuccess {
                    _ui.value = _ui.value.copy(
                        blockedUserIds = _ui.value.blockedUserIds - userId,
                        unblocking = _ui.value.unblocking - userId,
                    )
                }
                .onFailure { e ->
                    _ui.value = _ui.value.copy(
                        unblocking = _ui.value.unblocking - userId,
                        error = e.message ?: "Could not unblock this account. Try again.",
                    )
                }
        }
    }

    fun dismissError() {
        if (_ui.value.error != null) _ui.value = _ui.value.copy(error = null)
    }
}
