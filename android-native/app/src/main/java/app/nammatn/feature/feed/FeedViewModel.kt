package app.nammatn.feature.feed

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.glance.appwidget.GlanceAppWidgetManager
import androidx.glance.appwidget.updateAll
import app.nammatn.core.di.AppContainer
import app.nammatn.data.model.HomeResponse
import app.nammatn.data.model.Issue
import app.nammatn.data.model.NearPulse
import app.nammatn.data.service.FeedScope
import app.nammatn.feature.widget.HomeWidgetRepository
import app.nammatn.feature.widget.NammaWidget
import kotlinx.coroutines.FlowPreview
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.debounce
import kotlinx.coroutines.flow.drop
import kotlinx.coroutines.launch

data class FeedUiState(
    val issues: List<Issue> = emptyList(),
    val scope: FeedScope = FeedScope.All,
    val query: String = "",
    val loading: Boolean = true,
    val loadingMore: Boolean = false,
    val refreshing: Boolean = false,
    val canLoadMore: Boolean = false,
    val error: String? = null,
    val nearPulse: NearPulse = NearPulse(),
    /**
     * Set when a first-page network load fails but a cached snapshot is being shown
     * instead of a blocking error. A soft banner, not [error] — the feed is still
     * usable, just possibly stale.
     */
    val offline: Boolean = false,
    /**
     * The web-parity Home surface (`GET /home`), rendered as header content above
     * the feed. Null until first loaded (or if it never loads) — the feed itself
     * never waits on this; sections simply skip rendering while null/empty.
     */
    val home: HomeResponse? = null,
)

/** Scopes whose first page is worth snapshotting to disk (default landing tabs). */
private val CACHEABLE_SCOPES = setOf(FeedScope.All, FeedScope.Near)

/**
 * Account-only feed requests must never run in guest mode. The public `/home`,
 * `/issues`, and `/issues/categories` surfaces already provide everything a guest
 * needs; viewer district and near-pulse require an authenticated profile.
 */
internal data class FeedRequestPolicy(
    val loadViewerDistrict: Boolean,
    val loadNearPulse: Boolean,
) {
    companion object {
        fun forSession(hasAccessToken: Boolean) = FeedRequestPolicy(
            loadViewerDistrict = hasAccessToken,
            loadNearPulse = hasAccessToken,
        )
    }
}

@OptIn(FlowPreview::class)
class FeedViewModel(private val container: AppContainer) : ViewModel() {

    private val _ui = MutableStateFlow(FeedUiState())
    val ui: StateFlow<FeedUiState> = _ui.asStateFlow()

    private val queryFlow = MutableStateFlow("")
    // Cursor for the *next* page, keyed by scope so switching tabs and switching
    // back doesn't lose the other scope's position. Null means "start from the top".
    private val nextCursors = mutableMapOf<FeedScope, String?>()
    private var loadJob: Job? = null

    // The viewer's district, fetched once and used to scope the "Near me" tab.
    private var cachedDistrictId: Int? = null
    private var districtFetched = false
    private val requestPolicy = FeedRequestPolicy.forSession(container.tokenStore.isLoggedIn)

    private suspend fun districtId(): Int? {
        if (!requestPolicy.loadViewerDistrict) return null
        if (!districtFetched) {
            cachedDistrictId = runCatching { container.authService.currentUser().districtId }.getOrNull()
            districtFetched = true
        }
        return cachedDistrictId
    }

    init {
        load(reset = true)
        if (requestPolicy.loadNearPulse) {
            viewModelScope.launch {
                val p = container.issuesService.nearPulse()
                _ui.value = _ui.value.copy(nearPulse = p)
                pushNearPulseToWidget(p)
            }
        }
        viewModelScope.launch {
            queryFlow.drop(1).debounce(350).collect { q ->
                _ui.value = _ui.value.copy(query = q)
                load(reset = true)
            }
        }
        loadHome()
    }

    /**
     * Loads the shared `/home` surface. Best-effort and independent of the paged
     * feed load above — a failure here just leaves the header sections empty,
     * never blocks or errors the feed itself.
     */
    private fun loadHome() {
        viewModelScope.launch {
            val dist = districtId()
            runCatching { container.homeService.fetch(districtId = dist) }
                .onSuccess { home -> _ui.value = _ui.value.copy(home = home) }
        }
    }

    fun setScope(scope: FeedScope) {
        if (scope == _ui.value.scope) return
        _ui.value = _ui.value.copy(scope = scope)
        load(reset = true)
    }

    fun onQueryChange(q: String) {
        _ui.value = _ui.value.copy(query = q)
        queryFlow.value = q
    }

    fun refresh() {
        load(reset = true, refreshing = true)
        loadHome()
    }

    fun load(reset: Boolean, refreshing: Boolean = false) {
        loadJob?.cancel()
        val scope = _ui.value.scope
        if (reset) nextCursors[scope] = null
        val cursor = nextCursors[scope]
        // Only the unfiltered first page of a cacheable scope is ever snapshotted —
        // search results and appended (non-reset) pages are left alone.
        val isSearching = _ui.value.query.isNotBlank()
        val cacheable = reset && cursor == null && !isSearching && scope in CACHEABLE_SCOPES
        loadJob = viewModelScope.launch {
            _ui.value = _ui.value.copy(
                loading = reset && !refreshing,
                refreshing = refreshing,
                error = if (reset) null else _ui.value.error,
                offline = if (reset) false else _ui.value.offline,
            )
            // Seed instantly from the on-disk snapshot so a cold start (or a reopen
            // before the network responds) shows content right away instead of a
            // blank spinner. Skipped on pull-to-refresh / load-more, and overwritten
            // the moment the network call below completes either way.
            if (cacheable && !refreshing) {
                val cached = container.feedCache.load(scope)
                if (cached.isNotEmpty() && _ui.value.scope == scope) {
                    _ui.value = _ui.value.copy(issues = cached, loading = false)
                }
            }
            val dist = if (scope == FeedScope.Near) districtId() else null
            runCatching {
                container.issuesService.feed(
                    scope = scope,
                    cursor = cursor,
                    search = _ui.value.query.takeIf { it.isNotBlank() },
                    districtId = dist,
                )
            }.onSuccess { pageResult ->
                val merged = (if (reset) pageResult.issues else _ui.value.issues + pageResult.issues)
                    .distinctBy { it.id }
                nextCursors[scope] = pageResult.nextCursor
                _ui.value = _ui.value.copy(
                    issues = merged,
                    loading = false,
                    refreshing = false,
                    loadingMore = false,
                    canLoadMore = pageResult.hasMore,
                    error = null,
                    offline = false,
                )
                if (cacheable) container.feedCache.save(scope, pageResult.issues)
            }.onFailure { e ->
                // Offline (or the request otherwise failed) but we already painted a
                // cached first page above: keep showing it and surface a soft
                // indicator instead of replacing the list with a blocking error.
                val keepCache = cacheable && _ui.value.issues.isNotEmpty()
                _ui.value = _ui.value.copy(
                    loading = false,
                    refreshing = false,
                    loadingMore = false,
                    error = if (keepCache) null else e.message ?: "Could not load the feed.",
                    offline = keepCache,
                )
            }
        }
    }

    fun loadMore() {
        val s = _ui.value
        if (s.loadingMore || s.loading || !s.canLoadMore) return
        _ui.value = s.copy(loadingMore = true)
        load(reset = false)
    }

    /**
     * Pushes the freshly-loaded near-pulse into the home-screen widget so it stays
     * current between the 15-minute background refreshes. No-op when no widget is
     * placed (avoids needless work). Best-effort — a failure never affects the feed.
     */
    private suspend fun pushNearPulseToWidget(pulse: NearPulse) {
        runCatching {
            val ctx = container.appContext
            val hasWidget = GlanceAppWidgetManager(ctx)
                .getGlanceIds(NammaWidget::class.java)
                .isNotEmpty()
            if (!hasWidget) return
            HomeWidgetRepository(ctx).updateNearPulse(
                signedIn = container.tokenStore.isLoggedIn,
                nearCount = pulse.nearCount,
                locationLabel = pulse.locationLabel,
            )
            NammaWidget().updateAll(ctx)
        }
    }
}
