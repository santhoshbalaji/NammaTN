import { Component, ElementRef, OnInit, PLATFORM_ID, computed, effect, inject, signal, untracked, viewChild, ChangeDetectionStrategy } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';
import { Router, RouterLink } from '@angular/router';
import { LucideDroplets, LucideFilter, LucideMapPin, LucideSearch, LucideTriangleAlert } from '@lucide/angular';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { FilterTagComponent } from '../../ui/filter-tag.component';
import { InputDirective } from '../../ui/input.directive';
import { ListCardComponent } from '../../ui/list-card.component';
import { matchesQuery, pageSlice, urlListState } from '../../ui/list-query';
import { MapPageComponent } from '../../ui/map-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { RankPanelComponent, type RankRow } from '../../ui/rank-panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { PagerComponent } from '../../ui/pager.component';
import { SelectDirective } from '../../ui/select.directive';
import { AuthService } from '../../core/auth/auth.service';
import { JurisdictionService } from '../../core/jurisdiction/jurisdiction.service';
import { District } from '../../core/jurisdiction/jurisdiction.models';
import { WaterAssetService } from '../../core/water-assets/water-asset.service';
import { WaterAssetPoint, WaterAssetType } from '../../core/water-assets/water-asset.models';
import { WaterMapComponent } from './water-map.component';
import { injectMapI18n } from '../../ui/map/map.i18n';

type TypeFilter = 'all' | WaterAssetType;

const PAGE_SIZES = [20, 50, 100] as const;

/**
 * /water-resources — reservoirs statewide and, once a district is chosen, its
 * tanks/erys and rivers, on a Leaflet map beside a paged list. Type, district,
 * the open-issues toggle and the page live in the URL
 * (`/water-resources?district=15&type=tank&open=1&page=2`); a signed-in
 * citizen's saved district is the default when the URL names none.
 */
@Component({
  selector: 'app-water-resources',
  imports: [
    RouterLink, WaterMapComponent, MapPageComponent, RankPanelComponent, PageHeaderComponent, FilterChipsComponent, FilterTagComponent,
    ListCardComponent, AsyncComponent, PagerComponent, SelectDirective, InputDirective, StatTileComponent, HlmButton, HlmBadge,
    LucideDroplets, LucideTriangleAlert, LucideSearch, LucideMapPin, LucideFilter,
  ],
  template: `
    <ui-map-page [listLabel]="i18n.t('Waterbodies')" [mapLabel]="i18n.t('Map')">
      <ui-page-header class="mp-head"
        [title]="i18n.t('Water bodies & dams')"
        [subtitle]="i18n.lang() === 'ta' ? '' : 'நீர்நிலைகள் & அணைகள்'"
        [description]="i18n.t('reservoirs statewide, tanks & erys by district')">
        <a actions hlmBtn size="sm" routerLink="/report" [queryParams]="{ category: 'water-bodies' }">
          <svg lucideTriangleAlert class="h-4 w-4" aria-hidden="true"></svg> {{ i18n.t('Report a waterbody issue') }}
        </a>
      </ui-page-header>

      <!-- KPI tiles — "With open issues" doubles as a filter (the /issues status row). -->
      <div class="mp-kpis" role="group" [attr.aria-label]="i18n.t('Waterbodies')">
        @if (!loading()) {
          <ui-stat-tile selectable controlled [selected]="!onlyOpenIssues()" (press)="setOpen(false)"
            [value]="kpis().total" [label]="i18n.t('Waterbodies')" />
          <ui-stat-tile selectable controlled [selected]="onlyOpenIssues()" (press)="setOpen(!onlyOpenIssues())"
            [value]="kpis().withIssues" [label]="i18n.t('With open issues')" tone="critical" />
          <ui-stat-tile [value]="kpis().openIssues" [label]="i18n.t('Open issues')" tone="pending" />
          <ui-stat-tile [value]="kpis().avgStorage === null ? '—' : kpis().avgStorage + '%'" [label]="i18n.t('Avg. reservoir storage')" tone="reported" />
        } @else {
          @for (i of [0, 1, 2, 3]; track i) { <ui-stat-tile loading aria-hidden="true" /> }
        }
      </div>

      <ui-filter-chips class="mp-chips" controlled [options]="typeChips()" [value]="typeFilter()" [ariaLabel]="i18n.t('Filter waterbodies')"
        (picked)="setType($event)" />

      @if (hasFilters()) {
        <div class="mp-applied">
          <svg lucideFilter class="mp-applied-ico" aria-hidden="true"></svg>
          @if (districtName(); as dn) {
            <ui-filter-tag [icon]="'map-pin'" (remove)="setDistrict('')">{{ dn }}</ui-filter-tag>
          }
          @if (typeFilter() !== 'all') {
            <ui-filter-tag (remove)="setType('all')">{{ typeFilter() === 'reservoir' ? i18n.t('Reservoirs') : i18n.t('Tanks & erys') }}</ui-filter-tag>
          }
          @if (onlyOpenIssues()) {
            <ui-filter-tag (remove)="setOpen(false)">{{ i18n.t('With open issues') }}</ui-filter-tag>
          }
          @if (list.get('q'); as q) {
            <ui-filter-tag (remove)="list.setFilters({ q: '' })">"{{ q }}"</ui-filter-tag>
          }
        </div>
      }

      <div class="mp-filters">
        <div class="mp-search">
          <svg lucideSearch class="mp-search-ico" aria-hidden="true"></svg>
          <input hlmInput type="search" [value]="list.get('q')" (input)="onSearch($any($event.target).value)"
            [placeholder]="i18n.t('Search waterbodies…')" [attr.aria-label]="i18n.t('Search waterbodies…')" />
        </div>
        <select hlmSelect (change)="setDistrict($any($event.target).value)" [attr.aria-label]="i18n.t('Filter by district')">
          <option value="" [selected]="!districtId()">{{ i18n.t('All of Tamil Nadu (reservoirs)') }}</option>
          @for (d of districts(); track d.id) {
            <option [value]="d.id" [selected]="d.id === districtId()">{{ i18n.pick(d.name, d.nameLocal) }}</option>
          }
        </select>
      </div>

      <div #listTop class="wr-list-top"></div>
      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="6" [errorText]="error()" (retry)="load()"
        [emptyText]="emptyText()">
        <p class="mp-count">
          <span><strong>{{ view().start }}–{{ view().end }}</strong> {{ i18n.t('of') }} <strong>{{ view().total }}</strong> {{ i18n.t('waterbodies') }}</span>
        </p>
        <ul class="mp-cards">
          @for (p of view().items; track p.id) {
            <li>
              <ui-list-card asideCompact [title]="i18n.pick(p.name, p.nameLocal)" [link]="['/water-resources', p.id]" [level]="2">
                <span media class="wr-icon" [class.is-hot]="p.openIssues > 0"><svg lucideDroplets aria-hidden="true"></svg></span>
                <ng-container badges>
                  <span hlmBadge variant="secondary">{{ p.type === 'reservoir' ? i18n.t('Reservoir') : i18n.t('Tank') }}</span>
                  @if (p.storagePercent != null) {
                    <span hlmBadge [variant]="pctBadge(p.storagePercent)">{{ round(p.storagePercent) }}% {{ i18n.t('full') }}</span>
                  }
                  @if (p.openIssues > 0) {
                    <span hlmBadge variant="critical">{{ p.openIssues }} {{ i18n.t('open') }}</span>
                  }
                </ng-container>
                <button aside hlmBtn variant="ghost" size="icon-sm" type="button"
                  [attr.aria-label]="i18n.t('Show on map') + ': ' + i18n.pick(p.name, p.nameLocal)" [title]="i18n.t('Show on map')"
                  (click)="focusOnMap(p)">
                  <svg lucideMapPin aria-hidden="true"></svg>
                </button>
              </ui-list-card>
            </li>
          }
        </ul>
        @if (view().pageCount > 1 || list.pageSize() !== pageSizes[0]) {
          <ui-pager class="mp-pager" [page]="view().page" [hasMore]="view().page < view().pageCount" [lastPage]="view().pageCount"
            [pageSize]="list.pageSize()" [pageSizes]="pageSizes" [sizeLabel]="i18n.t('Waterbodies per page')"
            (first)="go(1)" (prev)="go(view().page - 1)" (next)="go(view().page + 1)" (last)="go(view().pageCount)"
            (pageSizeChange)="list.setPageSize($event)" />
        }
      </ui-async>

      <ng-container mpMap>
        <!-- Leaflet is not SSR-safe — the map only loads on the client. -->
        @defer (when isBrowser) {
          <app-water-map #wmap flush [points]="filteredPoints()" [rivers]="rivers()" [(showRivers)]="showRivers" [hasDistrict]="!!districtId()"
            [fitTo]="districtId() ? tanks() : null" (assetClick)="open($event.id)" />
        } @placeholder {
          <div class="mp-map-defer" aria-hidden="true"></div>
        }
      </ng-container>
      <ui-rank-panel mpRail [title]="i18n.t('Most open issues')" [subtitle]="i18n.t('Waterbodies with the most open citizen reports')"
        [icon]="icons.alert" [rows]="issueRanks()" [selected]="focusedId()" [loading]="loading()"
        [emptyText]="i18n.t('No open issues on these waterbodies.')" (picked)="focusById($event)" />
    </ui-map-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .wr-list-top { scroll-margin-top: var(--ds-space-lg); }
    .wr-icon { position: absolute; inset: 0; display: grid; place-items: center; color: var(--earth-teal); }
    .wr-icon.is-hot { color: var(--text-brand); background: var(--brand-soft); }
    .wr-icon svg { width: 1rem; height: 1rem; }
    :host ::ng-deep .ui-lc-media:has(.wr-icon) { width: 2.5rem; min-height: 2.5rem; align-self: center; }
  `],
})
export class WaterResourcesComponent implements OnInit {
  private readonly service = inject(WaterAssetService);
  private readonly jurisdiction = inject(JurisdictionService);
  private readonly auth = inject(AuthService);
  private readonly router = inject(Router);
  readonly i18n = injectMapI18n();
  readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));

  readonly icons = { alert: LucideTriangleAlert };
  // Template-ref query (the class only as a type) keeps the map in its @defer chunk.
  private readonly mapRef = viewChild<WaterMapComponent>('wmap');
  private readonly page = viewChild(MapPageComponent);
  private searchTimer: ReturnType<typeof setTimeout> | null = null;
  /** The waterbody last flown to from the list / rail (pressed rail row). */
  readonly focusedId = signal<string | null>(null);
  private readonly listTop = viewChild<ElementRef<HTMLElement>>('listTop');

  readonly loading = signal(true);
  readonly error = signal('');
  readonly districts = signal<District[]>([]);
  readonly reservoirs = signal<WaterAssetPoint[]>([]);
  readonly tanks = signal<WaterAssetPoint[]>([]);
  readonly rivers = signal<GeoJSON.FeatureCollection | null>(null);
  readonly showRivers = signal(true);

  readonly pageSizes = PAGE_SIZES;
  readonly list = urlListState({ type: 'all', open: '', district: '', q: '' }, { pageSize: PAGE_SIZES[0], pageSizes: PAGE_SIZES });

  /** Place-aware default: the signed-in citizen's saved district, unless the URL names one. */
  private readonly savedDistrict = this.auth.user()?.districtId ?? null;
  readonly districtId = computed<number | null>(() => {
    const d = this.list.get('district');
    if (d === 'all') return null;
    return d ? Number(d) || null : this.savedDistrict;
  });
  readonly typeFilter = computed<TypeFilter>(() => {
    const t = this.list.get('type');
    return t === 'reservoir' || t === 'tank' ? t : 'all';
  });
  readonly onlyOpenIssues = computed(() => this.list.get('open') === '1');

  /** Type chips — always enabled, always counted (0 when empty, as /issues
   *  does). Tanks & erys are loaded per district, so statewide they read 0 and
   *  the empty state asks for a district. Counts honour the other filters. */
  readonly typeChips = computed<FilterChipOption[]>(() => {
    const base = this.matching(false);
    const n = (t: WaterAssetType) => base.filter((p) => p.type === t).length;
    return [
      { value: 'all', label: this.i18n.t('All'), count: base.length },
      { value: 'reservoir', label: this.i18n.t('Reservoirs'), count: n('reservoir') },
      { value: 'tank', label: this.i18n.t('Tanks & erys'), count: n('tank') },
    ];
  });

  /** Reservoirs statewide + the chosen district's tanks, filtered by the chips.
   *  Open-issue assets sort first (points carry no area, so name breaks ties). */
  readonly filteredPoints = computed(() => this.matching(true));

  /** Every filter except (optionally) the type chip. */
  private matching(withType: boolean): WaterAssetPoint[] {
    const type = this.typeFilter();
    const onlyOpen = this.onlyOpenIssues();
    const q = this.list.get('q');
    return [...this.reservoirs(), ...this.tanks()]
      .filter((p) => (!withType || type === 'all' || p.type === type) && (!onlyOpen || p.openIssues > 0) && (!q || matchesQuery(q, p.name, p.nameLocal)))
      .sort((a, b) => b.openIssues - a.openIssues || a.name.localeCompare(b.name));
  }

  /** KPI tiles over the loaded set (type + search, not the open-issues filter itself). */
  readonly kpis = computed(() => {
    const type = this.typeFilter();
    const q = this.list.get('q');
    const base = [...this.reservoirs(), ...this.tanks()].filter((p) => (type === 'all' || p.type === type) && (!q || matchesQuery(q, p.name, p.nameLocal)));
    const withIssues = base.filter((p) => p.openIssues > 0);
    const levels = this.reservoirs().map((p) => p.storagePercent).filter((v): v is number => v != null);
    return {
      total: base.length,
      withIssues: withIssues.length,
      openIssues: withIssues.reduce((a, p) => a + p.openIssues, 0),
      avgStorage: levels.length ? Math.round(levels.reduce((a, v) => a + v, 0) / levels.length) : null,
    };
  });

  /** Rail ranking: waterbodies with the most open issues (current filters). */
  readonly issueRanks = computed<RankRow[]>(() =>
    this.filteredPoints().filter((p) => p.openIssues > 0).slice(0, 6)
      .map((p) => ({ key: String(p.id), label: this.i18n.pick(p.name, p.nameLocal), value: p.openIssues })));

  readonly districtName = computed(() => {
    const id = this.districtId();
    const d = id ? this.districts().find((x) => x.id === id) : null;
    return d ? this.i18n.pick(d.name, d.nameLocal) : '';
  });

  readonly hasFilters = computed(() => !!this.districtId() || this.typeFilter() !== 'all' || this.onlyOpenIssues() || !!this.list.get('q'));

  readonly emptyText = computed(() =>
    this.typeFilter() === 'tank' && !this.districtId()
      ? this.i18n.t('Tanks & erys are listed per district — choose a district to see them.')
      : this.i18n.t('No waterbodies match these filters.'));

  readonly view = computed(() => pageSlice(this.filteredPoints(), this.list.page(), this.list.pageSize()));

  readonly state = computed<AsyncState>(() => {
    if (this.loading()) return 'loading';
    if (this.error()) return 'error';
    return this.filteredPoints().length ? 'ready' : 'empty';
  });

  constructor() {
    // Tanks + rivers follow the effective district (URL, else the saved one).
    effect(() => {
      const id = this.districtId();
      untracked(() => this.loadDistrict(id));
    });
  }

  ngOnInit(): void {
    this.jurisdiction.districts().subscribe({ next: (d) => this.districts.set(d), error: () => {} });
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.error.set('');
    this.service.waterPoints({ type: 'reservoir' }).subscribe({
      next: (pts) => {
        this.reservoirs.set(pts);
        this.loading.set(false);
      },
      error: () => {
        this.error.set(this.i18n.t('Could not load waterbodies.'));
        this.loading.set(false);
      },
    });
  }

  /** '' in the select = all of Tamil Nadu (kept as `all` so a saved district doesn't re-apply). */
  setDistrict(value: string): void {
    this.list.setFilters({ district: value || (this.savedDistrict ? 'all' : '') });
  }

  setType(type: string): void {
    this.list.setFilters({ type: type === this.typeFilter() ? 'all' : type });
  }

  setOpen(on: boolean): void {
    this.list.setFilters({ open: on ? '1' : '' });
  }

  /** Debounced search → URL (first keystroke pushes a history entry, later ones replace it). */
  onSearch(value: string): void {
    if (this.searchTimer) clearTimeout(this.searchTimer);
    this.searchTimer = setTimeout(() => this.list.setFilters({ q: value.trim() }, { replace: !!this.list.get('q') }), 250);
  }

  focusOnMap(p: WaterAssetPoint): void {
    this.focusedId.set(String(p.id));
    this.page()?.showMap();
    this.mapRef()?.focus(p);
  }

  focusById(id: string): void {
    const p = this.filteredPoints().find((x) => String(x.id) === id);
    if (p) this.focusOnMap(p);
  }

  go(page: number): void {
    this.list.go(page);
    this.listTop()?.nativeElement.scrollIntoView?.({ block: 'start' });
  }

  private loadDistrict(id: number | null): void {
    this.tanks.set([]);
    this.rivers.set(null);
    if (!id) return;
    this.service.waterPoints({ type: 'tank', districtId: id }).subscribe({
      next: (pts) => {
        if (this.districtId() !== id) return;
        this.tanks.set(pts);
      },
      error: () => {},
    });
    this.service.rivers(id).subscribe({
      next: (fc) => {
        if (this.districtId() === id) this.rivers.set(fc);
      },
      error: () => {},
    });
  }

  /** Badge tone for a storage % — mirrors the detail-page gauge. */
  pctBadge(p: number): BadgeVariants['variant'] {
    if (p >= 80) return 'verified';
    if (p >= 40) return 'outline';
    if (p >= 20) return 'pending';
    return 'critical';
  }

  round(n: number): number { return Math.round(n); }

  open(id: number): void {
    void this.router.navigate(['/water-resources', id]);
  }
}
