package app.nammatn.feature.activity

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import app.nammatn.core.di.AppContainer
import app.nammatn.data.model.LeaderboardEntry
import app.nammatn.data.model.Reputation
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

data class ActivityUiState(
    val reputation: Reputation? = null,
    val leaderboard: List<LeaderboardEntry> = emptyList(),
    val loading: Boolean = true,
    val error: String? = null,
    val optInBusy: Boolean = false,
)

class ActivityViewModel(private val container: AppContainer) : ViewModel() {

    private val _ui = MutableStateFlow(ActivityUiState())
    val ui: StateFlow<ActivityUiState> = _ui.asStateFlow()

    init {
        load()
    }

    fun load() {
        viewModelScope.launch {
            _ui.value = _ui.value.copy(loading = true, error = null)
            runCatching {
                container.activityService.reputation()
            }.onSuccess { rep ->
                val board = runCatching { container.activityService.leaderboard() }.getOrDefault(emptyList())
                _ui.value = _ui.value.copy(
                    reputation = rep,
                    leaderboard = board,
                    loading = false,
                    error = null,
                )
            }.onFailure { e ->
                _ui.value = _ui.value.copy(
                    loading = false,
                    error = e.message ?: "Could not load your activity.",
                )
            }
        }
    }

    fun refresh() = load()

    fun setOptIn(optIn: Boolean) {
        val current = _ui.value.reputation ?: return
        if (_ui.value.optInBusy) return
        // Optimistic toggle.
        _ui.value = _ui.value.copy(
            reputation = current.copy(leaderboardOptIn = optIn),
            optInBusy = true,
        )
        viewModelScope.launch {
            runCatching {
                container.activityService.setLeaderboardOptIn(optIn)
            }.onSuccess {
                val board = runCatching { container.activityService.leaderboard() }.getOrDefault(emptyList())
                _ui.value = _ui.value.copy(leaderboard = board, optInBusy = false)
            }.onFailure {
                // Revert the optimistic toggle.
                _ui.value = _ui.value.copy(
                    reputation = _ui.value.reputation?.copy(leaderboardOptIn = !optIn),
                    optInBusy = false,
                )
            }
        }
    }
}
