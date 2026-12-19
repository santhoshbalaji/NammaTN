package app.nammatn.feature.map

import androidx.compose.foundation.background
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.sizeIn
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.Layers
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import app.nammatn.R
import app.nammatn.core.di.ReportPrefill
import app.nammatn.data.service.reportPrefill
import app.nammatn.data.service.FacilityKind
import app.nammatn.data.service.FacilityPoint
import app.nammatn.core.theme.Brand
import app.nammatn.core.theme.StatusColors
import app.nammatn.data.generated.IssuePoint
import app.nammatn.data.generated.MapCluster
import app.nammatn.data.model.IssueDisplayStatus
import app.nammatn.ui.StatusPill
import app.nammatn.ui.containerViewModel
import coil3.compose.AsyncImage
import com.google.android.gms.maps.model.BitmapDescriptorFactory
import com.google.android.gms.maps.model.CameraPosition
import com.google.android.gms.maps.model.LatLng
import com.google.maps.android.compose.GoogleMap
import com.google.maps.android.compose.MapProperties
import com.google.maps.android.compose.MapType
import com.google.maps.android.compose.MapUiSettings
import com.google.maps.android.compose.Marker
import com.google.maps.android.compose.MarkerComposable
import com.google.maps.android.compose.MarkerState
import com.google.maps.android.compose.rememberCameraPositionState
import com.google.maps.android.compose.rememberMarkerState
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.distinctUntilChanged

/** Geographic centre of Tamil Nadu, used as the initial camera target. */
private val TamilNaduCenter = LatLng(11.0, 78.4)

/** Maps an issue status to the nearest Google Maps default-marker hue. */
private fun markerHue(status: IssueDisplayStatus): Float = when (status) {
    IssueDisplayStatus.Verified -> BitmapDescriptorFactory.HUE_CYAN      // ~180
    IssueDisplayStatus.FixPending -> BitmapDescriptorFactory.HUE_ORANGE  // 30
    IssueDisplayStatus.Resolved -> BitmapDescriptorFactory.HUE_GREEN     // 120
    IssueDisplayStatus.Disputed,
    IssueDisplayStatus.FixDisputed -> 20f                                // orange-red
    else -> BitmapDescriptorFactory.HUE_AZURE                            // 210, Reported/Unknown
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun IssuesMapScreen(
    onClose: () -> Unit,
    onOpenIssue: (Int) -> Unit,
    onReportAt: (ReportPrefill) -> Unit = {},
) {
    val vm: IssuesMapViewModel = containerViewModel { IssuesMapViewModel(it) }
    val ui by vm.ui.collectAsStateWithLifecycle()

    var selected by remember { mutableStateOf<IssuePoint?>(null) }
    var selectedFacility by remember { mutableStateOf<Pair<FacilityKind, FacilityPoint>?>(null) }

    val cameraPositionState = rememberCameraPositionState {
        position = CameraPosition.fromLatLngZoom(TamilNaduCenter, 6.3f)
    }

    // Set once the map has a projection. Before that the camera has no visible region,
    // so the first "settled" signal cannot produce a bbox — without this flag the map
    // sat on its spinner until the user panned.
    var mapLoaded by remember { mutableStateOf(false) }

    // Re-query map-points for the VISIBLE bounds whenever the camera settles. We watch
    // isMoving (plus mapLoaded) and, on each transition to "settled on a loaded map",
    // read the projected visible region and hand its bbox + zoom to the VM (which
    // debounces). Map load itself triggers the initial fetch.
    LaunchedEffectMapQuery(cameraPositionState, mapLoaded, onBounds = vm::loadForBounds)

    Box(Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background)) {
        GoogleMap(
            modifier = Modifier.fillMaxSize(),
            cameraPositionState = cameraPositionState,
            properties = MapProperties(
                mapType = MapType.NORMAL,
                isMyLocationEnabled = false,
            ),
            uiSettings = MapUiSettings(
                zoomControlsEnabled = false,
                compassEnabled = true,
                myLocationButtonEnabled = false,
                mapToolbarEnabled = false,
            ),
            onMapLoaded = { mapLoaded = true },
            onMapClick = {
                selected = null
                selectedFacility = null
            },
        ) {
            // Government facilities (toggleable layers), drawn under the issue pins.
            ui.facilities.forEach { (kind, points) ->
                points.forEach { f ->
                    val lat = f.latitude
                    val lng = f.longitude
                    if (lat != null && lng != null) {
                        Marker(
                            state = MarkerState(position = LatLng(lat, lng)),
                            icon = BitmapDescriptorFactory.defaultMarker(facilityHue(kind)),
                            alpha = 0.9f,
                            title = f.name,
                            onClick = {
                                selected = null
                                selectedFacility = kind to f
                                false
                            },
                        )
                    }
                }
            }
            if (ui.clustered) {
                // Aggregated bubbles: tapping one zooms the camera in so it breaks apart.
                ui.clusters.forEach { cluster ->
                    val lat = cluster.latitude
                    val lng = cluster.longitude
                    if (lat != null && lng != null) {
                        ClusterMarker(
                            position = LatLng(lat, lng),
                            count = cluster.count ?: 0,
                        )
                    }
                }
            } else {
                ui.points.forEach { point ->
                    val lat = point.latitude
                    val lng = point.longitude
                    if (lat != null && lng != null) {
                        val status = IssueDisplayStatus.fromWire(point.status)
                        Marker(
                            state = MarkerState(position = LatLng(lat, lng)),
                            icon = BitmapDescriptorFactory.defaultMarker(markerHue(status)),
                            title = point.title,
                            snippet = point.districtName,
                            onClick = {
                                selected = point
                                selectedFacility = null
                                false // allow the default info window too
                            },
                        )
                    }
                }
            }
        }

        // Top overlay: back button + title chip.
        Row(
            Modifier
                .fillMaxWidth()
                .statusBarsPadding()
                .padding(horizontal = 12.dp, vertical = 10.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Surface(
                shape = RoundedCornerShape(50),
                color = MaterialTheme.colorScheme.surface.copy(alpha = 0.92f),
                shadowElevation = 3.dp,
            ) {
                IconButton(onClick = onClose) {
                    Icon(
                        Icons.AutoMirrored.Filled.ArrowBack,
                        contentDescription = stringResource(R.string.map_close),
                        tint = Brand.Primary,
                    )
                }
            }
            Spacer(Modifier.width(10.dp))
            Surface(
                shape = RoundedCornerShape(50),
                color = MaterialTheme.colorScheme.surface.copy(alpha = 0.92f),
                shadowElevation = 3.dp,
            ) {
                Text(
                    stringResource(R.string.map_title),
                    style = MaterialTheme.typography.labelLarge,
                    fontWeight = FontWeight.SemiBold,
                    color = MaterialTheme.colorScheme.onSurface,
                    modifier = Modifier.padding(horizontal = 14.dp, vertical = 8.dp),
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            Spacer(Modifier.weight(1f))
            // Small inline spinner while a viewport re-query is in flight (we already
            // have markers on screen, so this is a subtle "refreshing" hint).
            if (ui.loading && (ui.points.isNotEmpty() || ui.clusters.isNotEmpty())) {
                Surface(
                    shape = CircleShape,
                    color = MaterialTheme.colorScheme.surface.copy(alpha = 0.92f),
                    shadowElevation = 3.dp,
                ) {
                    Box(Modifier.size(36.dp), contentAlignment = Alignment.Center) {
                        CircularProgressIndicator(
                            modifier = Modifier.size(18.dp),
                            strokeWidth = 2.dp,
                            color = Brand.Primary,
                        )
                    }
                }
            }
        }

        // Legend overlay: top-end status colour key (only meaningful for individual pins).
        if (!ui.clustered) {
            MapLegend(
                modifier = Modifier
                    .align(Alignment.TopEnd)
                    .statusBarsPadding()
                    .padding(top = 64.dp, end = 12.dp),
            )
        }

        // Loading overlay (only while we have nothing to show yet).
        if (ui.loading && ui.points.isEmpty() && ui.clusters.isEmpty()) {
            Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                Surface(
                    shape = RoundedCornerShape(16.dp),
                    color = MaterialTheme.colorScheme.surface.copy(alpha = 0.92f),
                    shadowElevation = 4.dp,
                ) {
                    Box(Modifier.padding(28.dp), contentAlignment = Alignment.Center) {
                        CircularProgressIndicator(color = Brand.Primary)
                    }
                }
            }
        }

        // Error overlay with retry.
        if (ui.error != null && ui.points.isEmpty() && ui.clusters.isEmpty() && !ui.loading) {
            Surface(
                modifier = Modifier
                    .align(Alignment.Center)
                    .padding(24.dp),
                shape = RoundedCornerShape(16.dp),
                color = MaterialTheme.colorScheme.surface,
                shadowElevation = 4.dp,
            ) {
                Column(
                    Modifier.padding(20.dp),
                    horizontalAlignment = Alignment.CenterHorizontally,
                    verticalArrangement = Arrangement.spacedBy(10.dp),
                ) {
                    Text(
                        stringResource(R.string.map_error_title),
                        style = MaterialTheme.typography.titleSmall,
                        color = MaterialTheme.colorScheme.error,
                    )
                    Text(
                        ui.error!!,
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    Button(
                        onClick = { vm.retry() },
                        colors = ButtonDefaults.buttonColors(containerColor = Brand.Primary),
                    ) { Text(stringResource(R.string.action_retry)) }
                }
            }
        }

        // Facility layer toggles (bottom-start), hidden while a card is open.
        if (selected == null && selectedFacility == null) {
            FacilityLayerBar(
                enabled = ui.facilityLayers,
                needZoom = ui.facilitiesNeedZoom,
                onToggle = vm::toggleFacilityLayer,
                modifier = Modifier
                    .align(Alignment.BottomStart)
                    .navigationBarsPadding()
                    .padding(12.dp),
            )
        }

        // Bottom card for a tapped facility: offer to report an issue there.
        selectedFacility?.let { (kind, facility) ->
            FacilityCard(
                kind = kind,
                facility = facility,
                modifier = Modifier.align(Alignment.BottomCenter),
                onClose = { selectedFacility = null },
                onReport = {
                    selectedFacility = null
                    onReportAt(facility.reportPrefill(kind))
                },
            )
        }

        // Bottom card for the selected issue.
        selected?.let { point ->
            SelectedIssueCard(
                point = point,
                modifier = Modifier.align(Alignment.BottomCenter),
                onClose = { selected = null },
                onOpen = { point.id?.let(onOpenIssue) },
            )
        }
    }
}

/**
 * Watches the camera and, each time it settles, hands the visible bbox + zoom to
 * [onBounds]. Kept as its own composable so the snapshotFlow wiring stays out of the
 * screen body. The visible region is read from the live projection only when settled.
 */
@Composable
private fun LaunchedEffectMapQuery(
    cameraPositionState: com.google.maps.android.compose.CameraPositionState,
    mapLoaded: Boolean,
    onBounds: (bbox: String, zoom: Int) -> Unit,
) {
    androidx.compose.runtime.LaunchedEffect(cameraPositionState, mapLoaded) {
        if (!mapLoaded) return@LaunchedEffect
        snapshotFlow { cameraPositionState.isMoving }
            .distinctUntilChanged()
            .collectLatest { moving ->
                if (!moving) {
                    val region = cameraPositionState.projection?.visibleRegion?.latLngBounds ?: return@collectLatest
                    val sw = region.southwest
                    val ne = region.northeast
                    // bbox = minLng,minLat,maxLng,maxLat
                    val bbox = "${sw.longitude},${sw.latitude},${ne.longitude},${ne.latitude}"
                    val zoom = cameraPositionState.position.zoom.toInt()
                    onBounds(bbox, zoom)
                }
            }
    }
}

/**
 * A cluster bubble showing the aggregated issue count. Tapping it zooms the camera in
 * by a couple of levels so the cluster splits toward individual pins.
 */
@Composable
private fun ClusterMarker(position: LatLng, count: Int) {
    val markerState = rememberMarkerState(position = position)
    MarkerComposable(
        keys = arrayOf(position, count),
        state = markerState,
        title = count.toString(),
        anchor = androidx.compose.ui.geometry.Offset(0.5f, 0.5f),
    ) {
        Box(
            modifier = Modifier
                .sizeIn(minWidth = 38.dp, minHeight = 38.dp)
                .clip(CircleShape)
                .background(Brand.Primary)
                .padding(horizontal = 10.dp, vertical = 8.dp),
            contentAlignment = Alignment.Center,
        ) {
            Text(
                text = if (count > 999) "999+" else count.toString(),
                color = Color.White,
                fontWeight = FontWeight.Bold,
                fontSize = 13.sp,
            )
        }
    }
}

/** Marker hue per facility layer (distinct from the issue-status hues). */
private fun facilityHue(kind: FacilityKind): Float = when (kind) {
    FacilityKind.Hospitals -> BitmapDescriptorFactory.HUE_ROSE
    FacilityKind.Police -> BitmapDescriptorFactory.HUE_BLUE
    FacilityKind.Offices -> BitmapDescriptorFactory.HUE_VIOLET
}

@Composable
private fun facilityLabel(kind: FacilityKind): String = stringResource(
    when (kind) {
        FacilityKind.Hospitals -> R.string.map_layer_hospitals
        FacilityKind.Police -> R.string.map_layer_police
        FacilityKind.Offices -> R.string.map_layer_offices
    },
)

@Composable
private fun FacilityLayerBar(
    enabled: Set<FacilityKind>,
    needZoom: Boolean,
    onToggle: (FacilityKind) -> Unit,
    modifier: Modifier = Modifier,
) {
    Surface(
        modifier = modifier,
        shape = RoundedCornerShape(16.dp),
        color = MaterialTheme.colorScheme.surface.copy(alpha = 0.94f),
        shadowElevation = 3.dp,
    ) {
        Column(Modifier.padding(horizontal = 10.dp, vertical = 8.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Icon(
                    Icons.Filled.Layers,
                    contentDescription = null,
                    tint = Brand.Primary,
                    modifier = Modifier.size(16.dp),
                )
                Spacer(Modifier.width(6.dp))
                Text(
                    stringResource(R.string.map_layer_facilities),
                    style = MaterialTheme.typography.labelMedium,
                    fontWeight = FontWeight.SemiBold,
                )
            }
            Row(
                Modifier.horizontalScroll(rememberScrollState()),
                horizontalArrangement = Arrangement.spacedBy(6.dp),
            ) {
                FacilityKind.entries.forEach { kind ->
                    FilterChip(
                        selected = kind in enabled,
                        onClick = { onToggle(kind) },
                        label = { Text(facilityLabel(kind), fontSize = 12.sp) },
                    )
                }
            }
            if (needZoom) {
                Text(
                    stringResource(R.string.map_layer_zoom_in),
                    style = MaterialTheme.typography.labelSmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
    }
}

@Composable
private fun FacilityCard(
    kind: FacilityKind,
    facility: FacilityPoint,
    modifier: Modifier = Modifier,
    onClose: () -> Unit,
    onReport: () -> Unit,
) {
    Surface(
        modifier = modifier.fillMaxWidth(),
        shape = RoundedCornerShape(topStart = 22.dp, topEnd = 22.dp),
        color = MaterialTheme.colorScheme.surface,
        shadowElevation = 10.dp,
    ) {
        Column(Modifier.padding(16.dp).navigationBarsPadding()) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(
                    facilityLabel(kind),
                    style = MaterialTheme.typography.labelMedium,
                    color = Brand.Primary,
                    fontWeight = FontWeight.SemiBold,
                )
                Spacer(Modifier.weight(1f))
                IconButton(onClick = onClose, modifier = Modifier.size(28.dp)) {
                    Icon(
                        Icons.Filled.Close,
                        contentDescription = stringResource(R.string.action_dismiss),
                        tint = MaterialTheme.colorScheme.outline,
                        modifier = Modifier.size(20.dp),
                    )
                }
            }
            Text(
                facility.name.ifBlank { facilityLabel(kind) },
                style = MaterialTheme.typography.titleMedium,
                fontWeight = FontWeight.SemiBold,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
            Spacer(Modifier.height(14.dp))
            Button(
                onClick = onReport,
                modifier = Modifier.fillMaxWidth(),
                shape = RoundedCornerShape(14.dp),
                colors = ButtonDefaults.buttonColors(containerColor = Brand.Primary),
            ) {
                Text(stringResource(R.string.map_report_here), fontWeight = FontWeight.SemiBold, color = Color.White)
            }
        }
    }
}

@Composable
private fun MapLegend(modifier: Modifier = Modifier) {
    Surface(
        modifier = modifier,
        shape = RoundedCornerShape(12.dp),
        color = MaterialTheme.colorScheme.surface.copy(alpha = 0.92f),
        shadowElevation = 3.dp,
    ) {
        Column(Modifier.padding(horizontal = 10.dp, vertical = 8.dp)) {
            LegendRow(StatusColors.Reported, stringResource(R.string.status_reported))
            Spacer(Modifier.height(4.dp))
            LegendRow(StatusColors.Verified, stringResource(R.string.status_verified))
            Spacer(Modifier.height(4.dp))
            LegendRow(StatusColors.Pending, stringResource(R.string.status_fix_pending))
            Spacer(Modifier.height(4.dp))
            LegendRow(StatusColors.Resolved, stringResource(R.string.status_resolved))
            Spacer(Modifier.height(4.dp))
            LegendRow(StatusColors.Disputed, stringResource(R.string.status_disputed))
        }
    }
}

@Composable
private fun LegendRow(color: Color, label: String) {
    Row(verticalAlignment = Alignment.CenterVertically) {
        Box(
            Modifier
                .size(10.dp)
                .clip(RoundedCornerShape(50))
                .background(color),
        )
        Spacer(Modifier.width(6.dp))
        Text(
            label,
            fontSize = 11.sp,
            color = MaterialTheme.colorScheme.onSurface,
        )
    }
}

@Composable
private fun SelectedIssueCard(
    point: IssuePoint,
    modifier: Modifier = Modifier,
    onClose: () -> Unit,
    onOpen: () -> Unit,
) {
    val status = IssueDisplayStatus.fromWire(point.status)
    Surface(
        modifier = modifier.fillMaxWidth(),
        shape = RoundedCornerShape(topStart = 22.dp, topEnd = 22.dp),
        color = MaterialTheme.colorScheme.surface,
        shadowElevation = 10.dp,
    ) {
        Column(Modifier.padding(16.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                StatusPill(status, small = true)
                Spacer(Modifier.weight(1f))
                IconButton(onClick = onClose, modifier = Modifier.size(28.dp)) {
                    Icon(
                        Icons.Filled.Close,
                        contentDescription = stringResource(R.string.action_dismiss),
                        tint = MaterialTheme.colorScheme.outline,
                        modifier = Modifier.size(20.dp),
                    )
                }
            }

            Spacer(Modifier.height(10.dp))
            Row {
                val photo = point.photoUrl?.takeIf { it.isNotEmpty() }
                if (photo != null) {
                    AsyncImage(
                        model = photo,
                        contentDescription = null,
                        contentScale = ContentScale.Crop,
                        modifier = Modifier
                            .size(72.dp)
                            .clip(RoundedCornerShape(12.dp))
                            .background(MaterialTheme.colorScheme.surfaceVariant),
                    )
                    Spacer(Modifier.width(12.dp))
                }
                Column(Modifier.weight(1f)) {
                    Text(
                        point.title ?: stringResource(R.string.map_untitled_issue),
                        style = MaterialTheme.typography.titleMedium,
                        fontWeight = FontWeight.SemiBold,
                        maxLines = 2,
                        overflow = TextOverflow.Ellipsis,
                    )
                    val place = point.districtName ?: point.acName
                    if (!place.isNullOrBlank()) {
                        Spacer(Modifier.height(6.dp))
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Icon(
                                Icons.Filled.LocationOn,
                                contentDescription = null,
                                tint = MaterialTheme.colorScheme.outline,
                                modifier = Modifier.size(15.dp),
                            )
                            Spacer(Modifier.width(3.dp))
                            Text(
                                place + if (point.approximate == true) stringResource(R.string.map_approx_suffix) else "",
                                style = MaterialTheme.typography.labelMedium,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                maxLines = 1,
                                overflow = TextOverflow.Ellipsis,
                            )
                        }
                    }
                }
            }

            Spacer(Modifier.height(14.dp))
            Button(
                onClick = onOpen,
                modifier = Modifier.fillMaxWidth(),
                shape = RoundedCornerShape(14.dp),
                colors = ButtonDefaults.buttonColors(containerColor = Brand.Primary),
            ) {
                Text(stringResource(R.string.map_view_details), fontWeight = FontWeight.SemiBold, color = Color.White)
            }
        }
    }
}
