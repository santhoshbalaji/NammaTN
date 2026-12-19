import SwiftUI
import MapKit

// Issues map backed by the server-side clustering endpoint.
//
// Instead of plotting only the first feed page, we query `GET /issues/map-points`
// for the *visible* bounding box on every camera move (debounced). The backend
// decides whether to cluster (low zoom / dense → count badges) or hand back
// individual pins, so the map stays responsive whether you're viewing all of Tamil
// Nadu or a single street.
struct IssuesMapView: View {
    @Environment(AppDependencies.self) private var deps
    /// "Report an issue here" on a government facility marker. Nil hides the
    /// action (the facility card is then informational only).
    var onReportAtFacility: ((ReportPrefill) -> Void)? = nil

    @State private var points: [API.IssuePoint] = []
    @State private var clusters: [API.MapCluster] = []
    @State private var clustered = false
    @State private var isLoading = true
    @State private var selectedPoint: API.IssuePoint?

    // Drives the debounce: the latest visible region awaiting a fetch.
    @State private var pendingRegion: MKCoordinateRegion?
    @State private var loadTask: Task<Void, Never>?

    // Government facility layers (hospitals / police stations / offices) —
    // toggleable, fetched once per session and clipped to the visible region.
    @State private var activeFacilityKinds: Set<FacilityKind> = []
    @State private var facilityData: [FacilityKind: [FacilityPoint]] = [:]
    @State private var visibleFacilities: [VisibleFacility] = []
    @State private var selectedFacility: VisibleFacility?
    @State private var currentRegion: MKCoordinateRegion = Self.initialRegion

    /// Facilities render only once zoomed to roughly district level, capped per
    /// layer, so a statewide view never draws ~2k annotations.
    private static let facilityMaxSpan: CLLocationDegrees = 1.2
    private static let facilityCapPerLayer = 150

    private static let tnCenter = CLLocationCoordinate2D(latitude: 11.1271, longitude: 78.6569)
    private static let initialRegion = MKCoordinateRegion(
        center: tnCenter, span: MKCoordinateSpan(latitudeDelta: 4, longitudeDelta: 4))

    var body: some View {
        Map(initialPosition: .region(Self.initialRegion)) {
            if clustered {
                ForEach(Array(clusters.enumerated()), id: \.offset) { _, cluster in
                    if let coord = cluster.coordinate {
                        Annotation("", coordinate: coord) {
                            ClusterBadge(count: cluster.count ?? 0)
                        }
                    }
                }
            } else {
                ForEach(points, id: \.id) { point in
                    if let coord = point.coordinate {
                        Annotation(point.title ?? "", coordinate: coord) {
                            MapPin(point: point, isSelected: selectedPoint?.id == point.id)
                                .onTapGesture {
                                    selectedFacility = nil
                                    selectedPoint = point
                                }
                        }
                    }
                }
            }
            ForEach(visibleFacilities) { facility in
                Annotation(facility.point.name, coordinate: facility.coordinate, anchor: .center) {
                    FacilityMarker(kind: facility.kind, isSelected: selectedFacility?.id == facility.id)
                        .onTapGesture {
                            selectedPoint = nil
                            selectedFacility = facility
                        }
                }
                .annotationTitles(.hidden)
            }
        }
        .mapStyle(.standard(emphasis: .muted))
        // Re-query whenever the camera settles on a new region (debounced).
        .onMapCameraChange(frequency: .onEnd) { context in
            currentRegion = context.region
            refreshVisibleFacilities()
            scheduleLoad(for: context.region)
        }
        .overlay(alignment: .top) {
            VStack(spacing: 6) {
                if isLoading {
                    ProgressView("Loading issues…".loc)
                        .padding(10)
                        .glassControl(in: RoundedRectangle(cornerRadius: 12))
                }
                if !activeFacilityKinds.isEmpty && currentRegion.span.latitudeDelta > Self.facilityMaxSpan {
                    Text("Zoom in to see facilities".loc)
                        .font(.caption)
                        .foregroundStyle(AppColors.ink2)
                        .padding(.horizontal, 10).padding(.vertical, 6)
                        .glassControl(in: Capsule())
                }
            }
            .padding(.top, 8)
        }
        .safeAreaInset(edge: .bottom) {
            if let point = selectedPoint {
                MapBottomCard(point: point) { selectedPoint = nil }
            } else if let facility = selectedFacility {
                FacilityBottomCard(
                    facility: facility,
                    onReport: onReportAtFacility.map { report in
                        { report(facility.kind.reportPrefill(for: facility.point)) }
                    },
                    onDismiss: { selectedFacility = nil }
                )
            }
        }
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Menu {
                    ForEach(FacilityKind.allCases) { kind in
                        Toggle(isOn: Binding(
                            get: { activeFacilityKinds.contains(kind) },
                            set: { on in Task { await setFacilityLayer(kind, on: on) } }
                        )) {
                            Label(kind.labelKey.loc, systemImage: kind.systemImage)
                        }
                    }
                } label: {
                    Image(systemName: activeFacilityKinds.isEmpty ? "square.3.layers.3d" : "square.3.layers.3d.top.filled")
                }
                .accessibilityLabel("Facilities".loc)
            }
        }
        .navigationTitle("Issues Map".loc)
        .navigationBarTitleDisplayMode(.inline)
        // Initial load uses the starting region so the map isn't empty on open.
        .task {
            if points.isEmpty && clusters.isEmpty {
                await load(region: Self.initialRegion)
            }
        }
        .onDisappear { loadTask?.cancel() }
    }

    // MARK: - Facility layers

    private func setFacilityLayer(_ kind: FacilityKind, on: Bool) async {
        if on {
            activeFacilityKinds.insert(kind)
            if facilityData[kind] == nil {
                facilityData[kind] = (try? await deps.facilitiesService.points(kind)) ?? []
            }
        } else {
            activeFacilityKinds.remove(kind)
            if selectedFacility?.kind == kind { selectedFacility = nil }
        }
        refreshVisibleFacilities()
    }

    /// Re-clip the active layers to the current region (bbox + per-layer cap).
    private func refreshVisibleFacilities() {
        guard !activeFacilityKinds.isEmpty,
              currentRegion.span.latitudeDelta <= Self.facilityMaxSpan else {
            visibleFacilities = []
            return
        }
        let bbox = currentRegion.boundingBox
        var out: [VisibleFacility] = []
        for kind in FacilityKind.allCases where activeFacilityKinds.contains(kind) {
            let pts = FacilityPoint.visible(facilityData[kind] ?? [],
                                            minLat: bbox.minLat, maxLat: bbox.maxLat,
                                            minLng: bbox.minLng, maxLng: bbox.maxLng,
                                            cap: Self.facilityCapPerLayer)
            out.append(contentsOf: pts.map { VisibleFacility(kind: kind, point: $0) })
        }
        visibleFacilities = out
        if let sel = selectedFacility, !out.contains(where: { $0.id == sel.id }) {
            selectedFacility = nil
        }
    }

    // MARK: - Loading

    /// Debounce camera changes: cancel any in-flight load and start a fresh one
    /// ~400ms later, so dragging the map doesn't fire a request per frame.
    private func scheduleLoad(for region: MKCoordinateRegion) {
        pendingRegion = region
        loadTask?.cancel()
        loadTask = Task {
            try? await Task.sleep(nanoseconds: 400_000_000)
            guard !Task.isCancelled, let region = pendingRegion else { return }
            await load(region: region)
        }
    }

    private func load(region: MKCoordinateRegion) async {
        isLoading = true
        let bbox = region.boundingBox
        let zoom = region.approximateZoom
        if let resp = try? await deps.issuesService.mapPoints(
            minLng: bbox.minLng, minLat: bbox.minLat,
            maxLng: bbox.maxLng, maxLat: bbox.maxLat, zoom: zoom) {
            // Apply only if we weren't superseded by a newer camera move.
            if !Task.isCancelled {
                clustered = resp.clustered ?? false
                points = resp.points ?? []
                clusters = resp.clusters ?? []
                // A selection that fell out of the new viewport / dataset is dropped.
                if let sel = selectedPoint, !points.contains(where: { $0.id == sel.id }) {
                    selectedPoint = nil
                }
            }
        }
        isLoading = false
    }
}

// MARK: - Region helpers

private extension MKCoordinateRegion {
    /// Visible bounding box as min/max lng/lat, clamped to valid ranges.
    var boundingBox: (minLng: Double, minLat: Double, maxLng: Double, maxLat: Double) {
        let minLat = max(-90, center.latitude - span.latitudeDelta / 2)
        let maxLat = min(90, center.latitude + span.latitudeDelta / 2)
        let minLng = max(-180, center.longitude - span.longitudeDelta / 2)
        let maxLng = min(180, center.longitude + span.longitudeDelta / 2)
        return (minLng, minLat, maxLng, maxLat)
    }

    /// Rough web-mercator-style zoom level (0–20) derived from the longitude span,
    /// matching what a tile map would report so the backend's zoom thresholds apply.
    var approximateZoom: Int {
        let lngDelta = max(span.longitudeDelta, 0.0001)
        let z = log2(360.0 / lngDelta)
        return Int(max(0, min(20, z.rounded())))
    }
}

private extension API.IssuePoint {
    var coordinate: CLLocationCoordinate2D? {
        guard let lat = latitude, let lng = longitude else { return nil }
        return CLLocationCoordinate2D(latitude: lat, longitude: lng)
    }
    var displayStatus: IssueDisplayStatus { IssueDisplayStatus(wire: status) }
    var placeLabel: String { PlaceLabel.compose([districtName]) }
}

private extension API.MapCluster {
    var coordinate: CLLocationCoordinate2D? {
        guard let lat = latitude, let lng = longitude else { return nil }
        return CLLocationCoordinate2D(latitude: lat, longitude: lng)
    }
}

// MARK: - Annotations

/// A clustered group of issues, sized by how many it represents.
struct ClusterBadge: View {
    let count: Int

    private var diameter: CGFloat {
        switch count {
        case 0..<10:    return 34
        case 10..<50:   return 42
        case 50..<200:  return 50
        default:        return 58
        }
    }

    var body: some View {
        ZStack {
            Circle().fill(AppColors.brand.opacity(0.25)).frame(width: diameter + 8, height: diameter + 8)
            Circle().fill(AppColors.brand).frame(width: diameter, height: diameter)
                .shadow(radius: 2)
            Text(countLabel)
                .font(.system(size: count >= 200 ? 13 : 14, weight: .bold))
                .foregroundStyle(.white)
        }
    }

    private var countLabel: String {
        count >= 1000 ? "\(count / 1000)k+" : "\(count)"
    }
}

struct MapPin: View {
    let point: API.IssuePoint
    let isSelected: Bool

    var body: some View {
        ZStack {
            Circle()
                .fill(isSelected ? AppColors.brandFill : statusColor)
                .frame(width: isSelected ? 20 : 14, height: isSelected ? 20 : 14)
                .shadow(radius: isSelected ? 4 : 2)
            if isSelected {
                Circle().stroke(.white, lineWidth: 2).frame(width: 20, height: 20)
            }
        }
    }

    private var statusColor: Color {
        switch point.displayStatus {
        case .verified:   return AppColors.statusVerified
        case .resolved:   return AppColors.statusResolved
        case .disputed:   return AppColors.statusDisputed
        case .fixPending: return AppColors.statusPending
        default:          return AppColors.statusReported
        }
    }
}

struct MapBottomCard: View {
    let point: API.IssuePoint
    let onDismiss: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack {
                VStack(alignment: .leading, spacing: 4) {
                    Text(point.title ?? "")
                        .font(.system(.subheadline, weight: .semibold))
                        .foregroundStyle(AppColors.ink)
                        .lineLimit(2)
                    Text(point.placeLabel)
                        .font(.caption)
                        .foregroundStyle(AppColors.ink2)
                }
                Spacer()
                Button(action: onDismiss) {
                    Image(systemName: "xmark.circle.fill")
                        .foregroundStyle(AppColors.ink3)
                        .font(.title3)
                }
            }
            HStack {
                StatusPill(status: point.displayStatus)
                Spacer()
                if let id = point.id {
                    NavigationLink("View details".loc, value: id)
                        .font(.system(.subheadline, weight: .medium))
                        .foregroundStyle(AppColors.brand)
                }
            }
        }
        .padding(16)
        .glassControl(in: RoundedRectangle(cornerRadius: 20))
        .padding(.horizontal, 12)
        .padding(.bottom, 8)
    }
}

// MARK: - Facility layer views

/// One government facility on the map (layer kind + point).
struct VisibleFacility: Identifiable, Hashable {
    let kind: FacilityKind
    let point: FacilityPoint
    var id: String { "\(kind.rawValue)-\(point.id)" }
    var coordinate: CLLocationCoordinate2D {
        CLLocationCoordinate2D(latitude: point.latitude, longitude: point.longitude)
    }
}

/// Square glyph marker so facilities read differently from the round issue pins.
struct FacilityMarker: View {
    let kind: FacilityKind
    let isSelected: Bool

    var body: some View {
        Image(systemName: kind.systemImage)
            .font(.system(size: isSelected ? 13 : 10, weight: .bold))
            .foregroundStyle(.white)
            .frame(width: isSelected ? 28 : 22, height: isSelected ? 28 : 22)
            .background(isSelected ? AppColors.brandFill : AppColors.navy, in: RoundedRectangle(cornerRadius: 6))
            .overlay(RoundedRectangle(cornerRadius: 6).stroke(AppColors.card, lineWidth: 1.5))
            .shadow(radius: 2)
            .accessibilityLabel(kind.labelKey.loc)
    }
}

struct FacilityBottomCard: View {
    let facility: VisibleFacility
    let onReport: (() -> Void)?
    let onDismiss: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(alignment: .top) {
                VStack(alignment: .leading, spacing: 4) {
                    Label(facility.kind.labelKey.loc, systemImage: facility.kind.systemImage)
                        .font(.caption)
                        .foregroundStyle(AppColors.ink3)
                    Text(facility.point.name)
                        .font(.system(.subheadline, weight: .semibold))
                        .foregroundStyle(AppColors.ink)
                        .lineLimit(2)
                }
                Spacer()
                Button(action: onDismiss) {
                    Image(systemName: "xmark.circle.fill")
                        .foregroundStyle(AppColors.ink3)
                        .font(.title3)
                }
                .accessibilityLabel("Close".loc)
            }
            if let onReport {
                Button(action: onReport) {
                    Label("Report an issue here".loc, systemImage: "exclamationmark.bubble.fill")
                        .font(.system(.subheadline, weight: .semibold))
                        .frame(maxWidth: .infinity)
                        .padding(.vertical, 8)
                }
                .buttonStyle(.borderedProminent)
                .tint(AppColors.brandFill)
            }
        }
        .padding(16)
        .glassControl(in: RoundedRectangle(cornerRadius: 20))
        .padding(.horizontal, 12)
        .padding(.bottom, 8)
    }
}
