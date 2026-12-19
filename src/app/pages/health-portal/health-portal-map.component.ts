import { ChangeDetectionStrategy, Component, OnInit, computed, inject, signal } from '@angular/core';
import { PortalGeoComponent } from '../../shared/portal-geo/portal-geo.component';
import { MapOverlay } from '../../shared/portal-geo/portal-geo.models';
import { PortalService } from '../../core/portal/portal.service';
import { HospitalService } from '../../core/hospitals/hospital.service';
import { OfficeService } from '../../core/offices/office.service';

/**
 * Thin wrapper — mounts the shared `<app-portal-geo>` against the generic
 * `/portal/*` GIS endpoints (scoped server-side to the caller's Health Portal
 * tier), plus the Hospitals and Government offices facility overlays. Each
 * overlay loads independently, so one slow/failing facility source never
 * blocks the others or the core issue map.
 */
@Component({
  selector: 'app-health-portal-map',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [PortalGeoComponent],
  template: `<app-portal-geo [pointsFetch]="pointsFetch" [hotspotsFetch]="hotspotsFetch" [geoFetch]="geoFetch" [overlaysFetch]="overlays()" queueLink="/health-portal/issues" />`
})
export class HealthPortalMapComponent implements OnInit {
  private readonly portal = inject(PortalService);
  private readonly hospitalApi = inject(HospitalService);
  private readonly officeApi = inject(OfficeService);

  readonly pointsFetch = this.portal.points.bind(this.portal);
  readonly hotspotsFetch = this.portal.hotspots.bind(this.portal);
  readonly geoFetch = this.portal.geoStats.bind(this.portal);

  private readonly hospitalsOverlay = signal<MapOverlay | null>(null);
  private readonly officesOverlay = signal<MapOverlay | null>(null);

  /** Only the overlays that have actually loaded — a still-pending or failed
   *  fetch simply omits that overlay rather than blocking the others. */
  readonly overlays = computed<MapOverlay[] | null>(() => {
    const list = [this.hospitalsOverlay(), this.officesOverlay()].filter((o): o is MapOverlay => o != null);
    return list.length ? list : null;
  });

  ngOnInit(): void {
    this.hospitalApi.points().subscribe({
      next: (pts) => this.hospitalsOverlay.set({
        key: 'hospitals', label: 'Hospitals', colorVar: '--map-marker-hospital',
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
  }
}
