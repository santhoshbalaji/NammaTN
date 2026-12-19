package app.nammatn.feature.map

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import app.nammatn.core.di.AppContainer
import app.nammatn.data.generated.IssuePoint
import app.nammatn.data.generated.MapCluster
import app.nammatn.data.service.FacilitiesService
import app.nammatn.data.service.FacilityKind
import app.nammatn.data.service.FacilityPoint
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

data class MapUiState(
    /** True when the backend returned aggregated clusters (zoomed out). */
    val clustered: Boolean = false,
    /** Cluster bubbles (each a lat/lng + issue count); set when [clustered]. */
    val clusters: List<MapCluster> = emptyList(),
    /** Individual issue pins; set when not [clustered]. */
    val points: List<IssuePoint> = emptyList(),
    val loading: Boolean = true,
    val error: String? = null,
    /** Government-facility layers the user switched on (all off by default). */
    val facilityLayers: Set<FacilityKind> = emptySet(),
    /** Facilities to draw for the current viewport, per enabled layer (capped). */
    val facilities: Map<FacilityKind, List<FacilityPoint>> = emptyMap(),
    /** True when a layer is on but the camera is too far out to draw facilities. */
    val facilitiesNeedZoom: Boolean = false,
)

/**
 * Drives the issues map. Instead of paging the whole feed, it queries
 * `GET /issues/map-points` for the *visible* camera bounds and lets the backend
 * cluster: the screen re-asks on every camera-idle (debounced here so a fling that
 * settles through many intermediate bounds fires a single request).
 */
class IssuesMapViewModel(private val container: AppContainer) : ViewModel() {

    private val _ui = MutableStateFlow(MapUiState())
    val ui: StateFlow<MapUiState> = _ui.asStateFlow()

    private var loadJob: Job? = null
    private var lastBbox: String? = null
    private var lastZoom: Int? = null

    /**
     * Loads markers for the given viewport. Debounced + deduped: a repeated call with
     * the same bbox+zoom is ignored, and a newer call cancels an in-flight one.
     *
     * @param bbox "minLng,minLat,maxLng,maxLat"
     * @param zoom integer camera zoom
     */
    fun loadForBounds(bbox: String, zoom: Int) {
        if (bbox == lastBbox && zoom == lastZoom && _ui.value.error == null) return
        lastBbox = bbox
        lastZoom = zoom
        refreshFacilities()
        loadJob?.cancel()
        loadJob = viewModelScope.launch {
            // Coalesce rapid camera-idle bursts into one request.
            delay(DEBOUNCE_MS)
            _ui.value = _ui.value.copy(loading = true, error = null)
            runCatching { container.issuesService.mapPoints(bbox, zoom) }
                .onSuccess { res ->
                    _ui.value = _ui.value.copy(
                        clustered = res.clustered == true,
                        clusters = res.clusters.orEmpty(),
                        points = res.points.orEmpty(),
                        loading = false,
                        error = null,
                    )
                }
                .onFailure { e ->
                    _ui.value = _ui.value.copy(
                        loading = false,
                        error = e.message ?: "Could not load the map.",
                    )
                }
        }
    }

    /** Re-runs the last viewport query (used by the error-retry button). */
    fun retry() {
        val bbox = lastBbox ?: return
        val zoom = lastZoom ?: return
        // Force a reload even though bbox/zoom are unchanged.
        lastBbox = null
        loadForBounds(bbox, zoom)
    }

    // ── Government facilities layer (F-10) ──────────────────────────────────────

    /** Statewide point sets, fetched once per kind on first enable. */
    private val facilityCache = mutableMapOf<FacilityKind, List<FacilityPoint>>()
    private val facilityLoads = mutableMapOf<FacilityKind, Job>()

    fun toggleFacilityLayer(kind: FacilityKind) {
        val on = _ui.value.facilityLayers
        val next = if (kind in on) on - kind else on + kind
        _ui.value = _ui.value.copy(facilityLayers = next)
        if (kind in next && kind !in facilityCache && facilityLoads[kind]?.isActive != true) {
            facilityLoads[kind] = viewModelScope.launch {
                runCatching { container.facilitiesService.points(kind) }
                    .onSuccess { facilityCache[kind] = it }
                refreshFacilities()
            }
        }
        refreshFacilities()
    }

    /**
     * Re-filters the cached facility sets to the current viewport. Facilities only
     * draw from [FACILITY_MIN_ZOOM] in, and at most [FACILITY_CAP] per layer, so the
     * map never carries hundreds of extra markers.
     */
    private fun refreshFacilities() {
        val layers = _ui.value.facilityLayers
        val bounds = lastBbox?.split(',')?.mapNotNull { it.toDoubleOrNull() }?.takeIf { it.size == 4 }
        val zoom = lastZoom ?: 0
        if (layers.isEmpty() || bounds == null) {
            _ui.value = _ui.value.copy(facilities = emptyMap(), facilitiesNeedZoom = false)
            return
        }
        if (zoom < FACILITY_MIN_ZOOM) {
            _ui.value = _ui.value.copy(facilities = emptyMap(), facilitiesNeedZoom = true)
            return
        }
        val (minLng, minLat, maxLng, maxLat) = bounds
        val visible = layers.associateWith { kind ->
            FacilitiesService.inBounds(
                facilityCache[kind].orEmpty(), minLat, minLng, maxLat, maxLng, FACILITY_CAP,
            )
        }
        _ui.value = _ui.value.copy(facilities = visible, facilitiesNeedZoom = false)
    }

    private companion object {
        const val DEBOUNCE_MS = 350L
        const val FACILITY_MIN_ZOOM = 10
        const val FACILITY_CAP = 150
    }
}
