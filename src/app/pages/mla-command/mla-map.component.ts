import { DecimalPipe } from '@angular/common';
import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { Router } from '@angular/router';

import { Issue, IssuePoint } from '../../core/issues/issue.models';
import { RepresentativeService } from '../../core/representative/representative.service';
import { TenantService } from '../../core/tenant/tenant.service';
import { HotspotCell, WardGeoFeature } from '../../shared/portal-geo/portal-geo.models';
import { IssuesMapComponent } from '../issues/issues-map.component';
import { MapPageComponent } from '../../ui/map-page.component';
import { RankPanelComponent, type RankRow } from '../../ui/rank-panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { PanelComponent } from '../../ui/panel.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { injectStaffI18n } from '../../ui/staff/staff.i18n';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';

type MapLayerChoice = 'points' | 'hotspots' | 'wards';

/** Command-centre Map — the seat's street-level ground truth. Layer control per
 *  the design: report points, the hotspot density grid, and the ULB ward
 *  choropleth (open issues per ward). Clicking a ward opens it in the inbox. */
@Component({
  selector: 'app-mla-map',
  imports: [DecimalPipe, IssuesMapComponent, FilterChipsComponent, MapPageComponent, RankPanelComponent, StatTileComponent, PanelComponent, ListCardComponent, NoticeComponent, SourceNoteComponent],
  template: `
    <!-- The /issues map layout (ui-map-page, contained): list column = KPI
         strip · layer chips · densest clusters; rail = the seat map + the
         wards ranked by open issues (press = that ward in the inbox). -->
    <ui-map-page contained [listLabel]="i18n.t('Map layer')" [mapLabel]="i18n.t('Map')">
      <div class="mp-kpis" role="list" [attr.aria-label]="i18n.t('Map')">
        <ui-stat-tile role="listitem" [value]="mapPoints().length" [label]="i18n.t('On the map')" />
        <ui-stat-tile role="listitem" [value]="openCount()" [label]="i18n.t('Open')" tone="pending" />
        <ui-stat-tile role="listitem" [value]="cells().length" [label]="i18n.t('Hotspots')" />
        <ui-stat-tile role="listitem" [value]="wardGeo().length" [label]="i18n.t('Wards')" />
      </div>

      <ui-filter-chips class="mp-chips" [options]="layerOptions()" [value]="layer()" controlled (picked)="layer.set($any($event))"
        [ariaLabel]="i18n.t('Map layer')" />

      @if (layer() === 'wards' && wardGeo().length === 0) {
        <ui-notice class="mp-notice" tone="muted">{{ i18n.t('No ULB wards in this seat — rural localities are listed under Analytics.') }}</ui-notice>
      }

      <ui-panel [title]="i18n.t('Densest clusters')" [count]="cells().length">
        @if (cells().length === 0) {
          <p class="muted">{{ i18n.t('No geotagged clusters yet.') }}</p>
        } @else {
          <ul class="mp-cards">
            @for (c of cells().slice(0, 6); track $index) {
              <li>
                <ui-list-card dense [title]="c.topCategory || i18n.t('Mixed')"
                  [description]="i18n.t('Avg open age') + ' ' + (c.avgOpenAgeDays | number: '1.0-0') + ' ' + i18n.t('days')">
                  <ng-container stats><span><strong>{{ c.open }}</strong> {{ i18n.t('open') }}</span><span><strong>{{ c.total }}</strong> {{ i18n.t('total') }}</span></ng-container>
                </ui-list-card>
              </li>
            }
          </ul>
        }
        <ui-source-note foot compact [coverage]="i18n.t('Approximate-location reports are excluded from the hotspot layer.')" />
      </ui-panel>

      <ng-container mpMap>
        <app-issues-map
          [points]="mapPoints()"
          [focusAcNumber]="acNumber()"
          [hotspots]="layer() === 'hotspots' ? cells() : null"
          [wardChoropleth]="layer() === 'wards' ? wardGeo() : null"
          [autoLayers]="true"
          [fluid]="true"
          (wardClick)="openWardInInbox($event)"
        />
      </ng-container>
      @if (wardGeo().length) {
        <ui-rank-panel mpRail [title]="i18n.t('Wards by open issues')" [subtitle]="i18n.t('Open in inbox')"
          [rows]="wardRank()" (picked)="openWardInInbox(+$event)" />
      }
    </ui-map-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .muted { margin: 0; color: var(--text-secondary); font-size: var(--ds-text-meta); }
    `,
  ],
})
export class MlaMapComponent implements OnInit {
  readonly i18n = injectStaffI18n();
  readonly layerOptions = computed<FilterChipOption[]>(() => [
    { value: 'points', label: this.i18n.t('Points') },
    { value: 'hotspots', label: this.i18n.t('Hotspots') },
    { value: 'wards', label: this.i18n.t('Wards'), count: this.wardGeo().length },
  ]);
  private readonly rep = inject(RepresentativeService);
  private readonly tenant = inject(TenantService);
  private readonly router = inject(Router);

  readonly issues = signal<Issue[]>([]);
  readonly cells = signal<HotspotCell[]>([]);
  readonly wardGeo = signal<WardGeoFeature[]>([]);
  readonly layer = signal<MapLayerChoice>('points');

  readonly acNumber = computed(() => this.tenant.constituency()?.acNumber ?? null);

  readonly wardRank = computed<RankRow[]>(() =>
    [...this.wardGeo()].sort((a, b) => b.open - a.open || b.total - a.total)
      .map((w) => ({ key: String(w.wardId), label: w.labelLocal && this.i18n.lang() === 'ta' ? w.labelLocal : w.label, value: w.open }))
  );
  readonly openCount = computed(() => this.issues().filter((i) => i.displayStatus !== 'resolved').length);

  readonly mapPoints = computed<IssuePoint[]>(() =>
    this.issues()
      .filter((i) => i.mapLatitude && i.mapLongitude)
      .map((i) => ({
        id: i.id, title: i.title, categorySlug: i.categorySlug, categoryName: i.categoryName, categoryIcon: i.categoryIcon,
        status: i.displayStatus, severity: i.severity, districtName: i.districtName, photoUrl: i.photoUrl,
        latitude: i.mapLatitude as number, longitude: i.mapLongitude as number, acId: i.acId, acName: i.acName, approximate: i.approximate,
      }))
  );

  ngOnInit(): void {
    this.rep.queue({ limit: 200 }).subscribe({ next: (items) => this.issues.set(items), error: () => {} });
    this.rep.insightsHotspots().subscribe({ next: (r) => this.cells.set(r.cells ?? []), error: () => {} });
    this.rep.insightsWardsGeo().subscribe({
      next: (r) => {
        this.wardGeo.set(r.wards ?? []);
        // Urban seats open on the ward view — the "which ward is burning" read.
        if ((r.wards ?? []).length > 0) this.layer.set('wards');
      },
      error: () => {},
    });
  }

  openWardInInbox(wardId: number): void {
    if (!wardId) return;
    void this.router.navigate(['/mla', 'inbox'], { queryParams: { ward: wardId } });
  }
}
