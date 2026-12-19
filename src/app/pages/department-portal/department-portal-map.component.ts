import { ChangeDetectionStrategy, Component, OnInit, computed, inject, signal } from '@angular/core';
import { PortalGeoComponent } from '../../shared/portal-geo/portal-geo.component';
import { MapLineLayer, MapOverlay } from '../../shared/portal-geo/portal-geo.models';
import { OfficialService } from '../../core/official/official.service';
import { HospitalService } from '../../core/hospitals/hospital.service';
import { PoliceService } from '../../core/police/police.service';
import { OfficeService } from '../../core/offices/office.service';
import { PortalAssetsService } from '../../core/portal/portal-assets.service';

/**
 * Thin wrapper — mounts the shared `<app-portal-geo>` against the department
 * official's own scoped points/hotspots/geo endpoints, plus the three
 * state-wide facility overlays (hospitals, police stations, government
 * offices) a department official may want for context. Each overlay loads
 * independently, so one slow/failing facility source never blocks the others
 * or the core issue map.
 *
 * Department-specific asset layers (Phase 3):
 * - public-works → Reservoirs (statewide), Tanks (official's district, when
 *   district-scoped) and river lines for that district.
 * - highways → Divisions (45) and Minor ports (6).
 */
@Component({
  selector: 'app-department-portal-map',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [PortalGeoComponent],
  template: `<app-portal-geo [pointsFetch]="pointsFetch" [hotspotsFetch]="hotspotsFetch" [geoFetch]="geoFetch" [overlaysFetch]="overlays()" [lineLayers]="lineLayers()" queueLink="/department-portal/issues" />`
})
export class DepartmentPortalMapComponent implements OnInit {
  private readonly official = inject(OfficialService);
  private readonly hospitalApi = inject(HospitalService);
  private readonly policeApi = inject(PoliceService);
  private readonly officeApi = inject(OfficeService);
  private readonly assetsApi = inject(PortalAssetsService);

  readonly pointsFetch = this.official.points.bind(this.official);
  readonly hotspotsFetch = this.official.hotspots.bind(this.official);
  readonly geoFetch = this.official.geoStats.bind(this.official);

  private readonly hospitalsOverlay = signal<MapOverlay | null>(null);
  private readonly policeOverlay = signal<MapOverlay | null>(null);
  private readonly officesOverlay = signal<MapOverlay | null>(null);
  /** Department-specific asset overlays (PWD water assets / Highways road assets). */
  private readonly assetOverlays = signal<MapOverlay[]>([]);
  private readonly riverLayer = signal<MapLineLayer | null>(null);

  /** Only the overlays that have actually loaded — a still-pending or failed
   *  fetch simply omits that overlay rather than blocking the others. */
  readonly overlays = computed<MapOverlay[] | null>(() => {
    const list = [
      ...this.assetOverlays(),
      this.hospitalsOverlay(), this.policeOverlay(), this.officesOverlay()
    ].filter((o): o is MapOverlay => o != null);
    return list.length ? list : null;
  });

  readonly lineLayers = computed<MapLineLayer[] | null>(() => {
    const r = this.riverLayer();
    return r ? [r] : null;
  });

  ngOnInit(): void {
    this.hospitalApi.points().subscribe({
      next: (pts) => this.hospitalsOverlay.set({
        key: 'hospitals', label: 'Hospitals', colorVar: '--map-marker-hospital',
        points: pts.map((p) => ({ id: p.id, name: p.name, latitude: p.latitude, longitude: p.longitude }))
      }),
      error: () => {}
    });
    this.policeApi.stationsPoints().subscribe({
      next: (pts) => this.policeOverlay.set({
        key: 'police', label: 'Police stations', colorVar: '--map-marker-police',
        points: pts.map((p) => ({ id: p.id, name: p.name, latitude: p.latitude, longitude: p.longitude }))
      }),
      error: () => {}
    });
    this.officeApi.points().subscribe({
      next: (pts) => this.officesOverlay.set({
        key: 'offices', label: 'Govt. offices', colorVar: '--map-marker-department',
        points: pts.filter((p) => p.latitude && p.longitude).map((p) => ({ id: p.id, name: p.name, latitude: p.latitude!, longitude: p.longitude! }))
      }),
      error: () => {}
    });

    // Department-specific asset layers, gated on the official's own department.
    this.official.myAssignments().subscribe({
      next: (r) => {
        const assignments = r.assignments ?? [];
        const slugs = new Set(assignments.map((a) => a.departmentSlug).filter(Boolean));
        const districtId = assignments.find((a) => a.districtId)?.districtId;
        if (slugs.has('public-works')) this.loadWaterLayers(districtId);
        if (slugs.has('highways')) this.loadRoadLayers();
      },
      error: () => {}
    });
  }

  /** PWD: reservoirs statewide, tanks + rivers for the official's district (when
   *  district-scoped — tanks number ~20k statewide so they stay district-gated). */
  private loadWaterLayers(districtId?: number): void {
    this.assetsApi.waterAssetPoints({ type: 'reservoir' }).subscribe({
      next: (pts) => this.addAssetOverlay({
        key: 'reservoirs', label: 'Reservoirs', colorVar: '--map-marker-department',
        points: pts.filter((p) => p.latitude && p.longitude).map((p) => ({ id: p.id, name: p.name, latitude: p.latitude, longitude: p.longitude }))
      }),
      error: () => {}
    });
    if (districtId) {
      this.assetsApi.waterAssetPoints({ type: 'tank', districtId }).subscribe({
        next: (pts) => this.addAssetOverlay({
          key: 'tanks', label: 'Tanks', colorVar: '--map-marker-collectorate',
          points: pts.filter((p) => p.latitude && p.longitude).map((p) => ({ id: p.id, name: p.name, latitude: p.latitude, longitude: p.longitude }))
        }),
        error: () => {}
      });
      this.assetsApi.rivers(districtId).subscribe({
        next: (fc) => {
          if (fc?.features?.length) this.riverLayer.set({ key: 'rivers', label: 'Rivers', colorVar: '--map-marker-department', geojson: fc });
        },
        error: () => {}
      });
    }
  }

  /** Highways: division HQs (45) + minor ports (6) — small, always statewide. */
  private loadRoadLayers(): void {
    this.assetsApi.roadAssetPoints('division').subscribe({
      next: (pts) => this.addAssetOverlay({
        key: 'divisions', label: 'Divisions', colorVar: '--map-marker-department',
        points: pts.filter((p) => p.latitude && p.longitude).map((p) => ({ id: p.id, name: p.name, latitude: p.latitude, longitude: p.longitude }))
      }),
      error: () => {}
    });
    this.assetsApi.roadAssetPoints('minor_port').subscribe({
      next: (pts) => this.addAssetOverlay({
        key: 'minor-ports', label: 'Minor ports', colorVar: '--map-marker-police',
        points: pts.filter((p) => p.latitude && p.longitude).map((p) => ({ id: p.id, name: p.name, latitude: p.latitude, longitude: p.longitude }))
      }),
      error: () => {}
    });
  }

  private addAssetOverlay(overlay: MapOverlay): void {
    if (!overlay.points.length) return;
    this.assetOverlays.update((list) => [...list.filter((o) => o.key !== overlay.key), overlay]);
  }
}
