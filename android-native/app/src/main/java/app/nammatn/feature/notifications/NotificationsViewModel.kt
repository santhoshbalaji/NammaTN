package app.nammatn.feature.notifications

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import app.nammatn.core.di.AppContainer
import app.nammatn.data.model.NotificationItem
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

data class NotificationsUiState(
    val items: List<NotificationItem> = emptyList(),
    val loading: Boolean = true,
    val refreshing: Boolean = false,
    val error: String? = null,
) {
    val unreadCount: Int get() = items.count { !it.read }
}

class NotificationsViewModel(private val container: AppContainer) : ViewModel() {

    private val _ui = MutableStateFlow(NotificationsUiState())
    val ui: StateFlow<NotificationsUiState> = _ui.asStateFlow()

    init {
        load()
    }

    fun refresh() = load(refreshing = true)

    fun load(refreshing: Boolean = false) {
        viewModelScope.launch {
            _ui.value = _ui.value.copy(
                loading = !refreshing && _ui.value.items.isEmpty(),
                refreshing = refreshing,
                error = null,
            )
            runCatching {
                container.notificationsService.list()
            }.onSuccess { items ->
                _ui.value = _ui.value.copy(
                    items = items,
                    loading = false,
                    refreshing = false,
                    error = null,
                )
            }.onFailure { e ->
                _ui.value = _ui.value.copy(
                    loading = false,
                    refreshing = false,
                    error = e.message ?: "Could not load your notifications.",
                )
            }
        }
    }

    fun markRead(id: Int) {
        val current = _ui.value.items
        if (current.none { it.id == id && !it.read }) return
        // Optimistically mark the row read, then tell the server.
        _ui.value = _ui.value.copy(
            items = current.map { if (it.id == id) it.copy(read = true) else it },
        )
        viewModelScope.launch {
            runCatching { container.notificationsService.markRead(id) }
        }
    }

    fun markAllRead() {
        if (_ui.value.unreadCount == 0) return
        _ui.value = _ui.value.copy(
            items = _ui.value.items.map { if (it.read) it else it.copy(read = true) },
        )
        viewModelScope.launch {
            runCatching { container.notificationsService.markAllRead() }
        }
    }
}
