import { ChangeDetectionStrategy, Component, OnInit, computed, inject, signal } from '@angular/core';
import { PortalGeoComponent } from '../../shared/portal-geo/portal-geo.component';
import { MapOverlay } from '../../shared/portal-geo/portal-geo.models';
import { PortalService } from '../../core/portal/portal.service';
import { PoliceService } from '../../core/police/police.service';
import { OfficeService } from '../../core/offices/office.service';

/**
 * Thin wrapper — mounts the shared `<app-portal-geo>` against the generic
 * `/portal/*` GIS endpoints (scoped server-side to the caller's Police Portal
 * assignment), plus the Police stations and Government offices facility
 * overlays. Each overlay loads independently, so one slow/failing facility
 * source never blocks the others or the core issue map.
 */
@Component({
  selector: 'app-police-portal-map',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [PortalGeoComponent],
  template: `<app-portal-geo [pointsFetch]="pointsFetch" [hotspotsFetch]="hotspotsFetch" [geoFetch]="geoFetch" [overlaysFetch]="overlays()" queueLink="/police-portal/issues" />`
})
export class PolicePortalMapComponent implements OnInit {
  private readonly portal = inject(PortalService);
  private readonly policeApi = inject(PoliceService);
  private readonly officeApi = inject(OfficeService);

  readonly pointsFetch = this.portal.points.bind(this.portal);
  readonly hotspotsFetch = this.portal.hotspots.bind(this.portal);
  readonly geoFetch = this.portal.geoStats.bind(this.portal);

  private readonly policeOverlay = signal<MapOverlay | null>(null);
  private readonly officesOverlay = signal<MapOverlay | null>(null);

  /** Only the overlays that have actually loaded — a still-pending or failed
   *  fetch simply omits that overlay rather than blocking the others. */
  readonly overlays = computed<MapOverlay[] | null>(() => {
    const list = [this.policeOverlay(), this.officesOverlay()].filter((o): o is MapOverlay => o != null);
    return list.length ? list : null;
  });

  ngOnInit(): void {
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
  }
}
