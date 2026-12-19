import { Component, ElementRef, computed, effect, inject, signal, untracked, viewChild, ChangeDetectionStrategy } from '@angular/core';
import { DecimalPipe } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { LucideLocateFixed, LucideMapPin, LucideShield } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { MetaService } from '../../core/meta/meta.service';
import { PoliceService } from '../../core/police/police.service';
import { PoliceStationRecord, POLICE_STATION_TYPE_LABELS } from '../../core/police/police.models';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { FilterTagComponent } from '../../ui/filter-tag.component';
import { matchesQuery, pageSlice, urlListState } from '../../ui/list-query';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent } from '../../ui/directory-page.component';
import { injectDirectoryI18n } from '../../ui/directory/directory.i18n';
import { distinctParts, sameText, displayCase } from '../../ui/display-text';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PagerComponent } from '../../ui/pager.component';
import { SelectDirective } from '../../ui/select.directive';

/** The API's own ceiling for ?limit (store.ListStations caps at 2000). The
 *  whole directory (≈1,600 stations) fits, so search + filters run client-side
 *  over the complete set and only the rendered slice is paged. */
const ALL_STATIONS = 2000;

/** Curated type chips (the order citizens look for them). */
const TYPE_CHIPS: { key: string; label: string }[] = [
  { key: 'law_and_order', label: 'Law & Order' },
  { key: 'all_women', label: 'All-Women' },
  { key: 'traffic', label: 'Traffic' },
  { key: 'cyber', label: 'Cyber Crime' },
  { key: 'railway', label: 'Railway' },
];

/**
 * /police/stations — the statewide station directory on the directory
 * pattern (ui-directory-page): header, KPI strip, type chips, search +
 * district + Near me toolbar, count, place grid, pager. Search, district, type and page live in the URL (?q, ?districtId,
 * ?type, ?page, ?size), so deep links (/police/stations?districtId=3 from a
 * district or office page) and back/forward restore the same view. "Near me"
 * is a one-off geolocation query (not in the URL).
 */
@Component({
  selector: 'app-police-stations-list',
  imports: [
    FormsModule, RouterLink, DecimalPipe, LucideMapPin, LucideShield, LucideLocateFixed,
    HlmBadge, HlmButton, SelectDirective, StatTileComponent,
    DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent, PageHeaderComponent,
    FilterChipsComponent, FilterTagComponent, ListCardComponent, PagerComponent, AsyncComponent, NoticeComponent,
  ],
  template: `
    <!-- The directory pattern (ui-directory-page): header · KPI strip · type
         chips · search + district + Near me toolbar · count · place grid · pager. -->
    <ui-directory-page>
      <ui-page-header class="dp-head" [title]="i18n.t('Police stations')" [subtitle]="i18n.lang() === 'ta' ? '' : 'காவல் நிலையங்கள்'"
        [description]="i18n.t('Find a station by name or area, or the ones nearest to you. Report an issue about a station, or see what others have reported.')">
        <a actions hlmBtn variant="outline" routerLink="/government/police">{{ i18n.t('Police directory') }}</a>
      </ui-page-header>

      <div class="dp-kpis" role="list" [attr.aria-label]="i18n.t('Police stations')">
        <ui-stat-tile role="listitem" [loading]="status() === 'loading'" [value]="all().length | number" [label]="i18n.t('Stations')" />
        <ui-stat-tile role="listitem" [loading]="status() === 'loading'" [value]="districts().length" [label]="i18n.t('Districts')" />
        <ui-stat-tile role="listitem" [loading]="status() === 'loading'" [value]="womenCount()" [label]="i18n.t('All-Women Police')" />
        <ui-stat-tile role="listitem" [loading]="status() === 'loading'" [value]="withIssues()" tone="pending" [label]="i18n.t('With open issues')" />
      </div>

      <ui-filter-chips class="dp-chips" controlled [options]="typeOptions()" [value]="list.get('type') || 'all'"
        (picked)="setType($event)" [ariaLabel]="i18n.t('Station type')" />

      @if (anyFilter() || near()) {
        <div class="dp-applied">
          @if (near()) {
            <ui-filter-tag [icon]="icons.locate" (remove)="exitNear()">{{ i18n.t('Near me') }}</ui-filter-tag>
          }
          @if (list.get('q')) {
            <ui-filter-tag (remove)="clearSearch()">"{{ list.get('q') }}"</ui-filter-tag>
          }
          @if (districtName(); as dn) {
            <ui-filter-tag [icon]="icons.pin" (remove)="list.setFilters({ districtId: '' })">{{ dn }}</ui-filter-tag>
          }
          @if (list.get('type')) {
            <ui-filter-tag (remove)="list.setFilters({ type: '' })">{{ i18n.t(typeLabel(list.get('type'))) }}</ui-filter-tag>
          }
          <button hlmBtn variant="link" size="xs" type="button" (click)="clearAll()">{{ i18n.t('Clear all') }}</button>
        </div>
      }

      <ui-directory-toolbar class="dp-toolbar" [query]="list.get('q')" (queryChange)="onSearch($event)"
        [placeholder]="i18n.t('Search by station or area…')" [searchLabel]="i18n.t('Search police stations')">
        <select hlmSelect [ngModel]="list.get('districtId')" (ngModelChange)="setDistrict($event)"
          [attr.aria-label]="i18n.t('Filter by district')">
          <option value="">{{ i18n.t('All districts') }}</option>
          @for (d of districts(); track d.id) { <option [value]="'' + d.id">{{ d.name }}</option> }
        </select>
        <button hlmBtn variant="outline" type="button" (click)="useLocation()" [disabled]="locating()" [attr.aria-pressed]="near()">
          <svg lucideLocateFixed class="h-4 w-4" aria-hidden="true"></svg>
          {{ locating() ? i18n.t('Locating…') : i18n.t('Near me') }}
        </button>
      </ui-directory-toolbar>

      @if (locationError()) { <ui-notice class="dp-notice" tone="critical" live>{{ locationError() }}</ui-notice> }

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="6" (retry)="load()"
        [emptyText]="i18n.t('No stations found. Try a different search or clear the filter.')"
        [errorText]="i18n.t('Could not load police stations.')">
        @if (anyFilter() || near()) {
          <button emptyActions hlmBtn variant="outline" size="sm" type="button" (click)="clearAll()">{{ i18n.t('Clear filters') }}</button>
        }
        @if (near()) {
          <ui-result-count #listTop class="dp-count" nearest [total]="visible().length" [noun]="i18n.t('nearest stations')" />
        } @else {
          <ui-result-count #listTop class="dp-count" [start]="view().start" [end]="view().end" [total]="view().total" [noun]="i18n.t('stations')" />
        }
        <ul class="dp-grid" data-grid="places">
          @for (s of visible(); track s.id) {
            <li>
              <ui-list-card [title]="i18n.pick(s.name, s.nameLocal)" [link]="['/police/stations', s.id]" [level]="2" chevron>
                <ng-container badges>
                  <span hlmBadge [variant]="s.stationType === 'all_women' ? 'critical' : 'secondary'">{{ i18n.t(typeLabel(s.stationType)) }}</span>
                  @if (s.openIssues > 0) { <span hlmBadge variant="pending">{{ s.openIssues }} {{ i18n.t('open issues') }}</span> }
                </ng-container>
                <ng-container meta>
                  <span><svg lucideMapPin aria-hidden="true"></svg>{{ place(s) || i18n.t('Tamil Nadu') }}</span>
                  @if (unit(s); as u) { <span><svg lucideShield aria-hidden="true"></svg>{{ u }}</span> }
                </ng-container>
                @if (s.distanceKm != null) {
                  <ng-container stats><span><strong>{{ s.distanceKm | number: '1.0-1' }} km</strong> {{ i18n.t('away') }}</span></ng-container>
                }
              </ui-list-card>
            </li>
          }
        </ul>

        @if (!near() && view().total > list.pageSizes[0]) {
          <ui-pager class="dp-pager" [page]="view().page" [lastPage]="view().pageCount" [hasMore]="view().page < view().pageCount"
            [pageSize]="list.pageSize()" [pageSizes]="list.pageSizes" [sizeLabel]="i18n.t('Stations per page')"
            (first)="goPage(1)" (prev)="goPage(view().page - 1)" (next)="goPage(view().page + 1)" (last)="goPage(view().pageCount)"
            (pageSizeChange)="list.setPageSize($event)" />
        }
      </ui-async>
    </ui-directory-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`:host { display: block; }`],
})
export class PoliceStationsListComponent {
  private readonly police = inject(PoliceService);
  readonly i18n = injectDirectoryI18n();
  private readonly meta = inject(MetaService);

  /** ?q · ?districtId · ?type · ?page · ?size — the URL is the source of truth. */
  readonly icons = { locate: LucideLocateFixed, pin: LucideMapPin };
  readonly list = urlListState({ q: '', districtId: '', type: '' }, { pageSize: 24, pageSizes: [24, 48, 96] });

  readonly all = signal<PoliceStationRecord[]>([]);
  readonly status = signal<'loading' | 'error' | 'ready'>('loading');
  /** Nearest stations to the citizen (null = not in "near me" mode). */
  private readonly nearest = signal<PoliceStationRecord[] | null>(null);
  readonly near = computed(() => this.nearest() !== null);
  readonly locating = signal(false);
  readonly locationError = signal('');
  private nearPoint: { lat: number; lng: number } | null = null;
  private readonly listTop = viewChild('listTop', { read: ElementRef<HTMLElement> });

  /** KPI strip: all-women stations and stations with open citizen issues (statewide). */
  readonly womenCount = computed(() => this.all().filter((s) => s.stationType === 'all_women').length);
  readonly withIssues = computed(() => this.all().filter((s) => s.openIssues > 0).length);

  readonly districts = computed(() => {
    const m = new Map<number, string>();
    for (const s of this.all()) if (s.districtId && s.districtName) m.set(s.districtId, s.districtName);
    return [...m].map(([id, name]) => ({ id, name })).sort((a, b) => a.name.localeCompare(b.name));
  });
  readonly districtName = computed(() => {
    const id = Number(this.list.get('districtId'));
    return id ? this.districts().find((d) => d.id === id)?.name ?? '' : '';
  });

  /** Stations matching search + district (the facet base for the type counts). */
  private readonly scoped = computed(() => {
    const { q, districtId } = this.list.filters();
    const did = Number(districtId) || 0;
    return this.all().filter((s) =>
      (!did || s.districtId === did) &&
      matchesQuery(q, s.name, s.nameLocal, s.address, s.talukName, s.districtName, s.unitName));
  });
  /** Every match across the WHOLE directory — only the slice below is paged. */
  private readonly filtered = computed(() => {
    const type = this.list.get('type');
    return type ? this.scoped().filter((s) => s.stationType === type) : this.scoped();
  });
  readonly view = computed(() => pageSlice(this.filtered(), this.list.page(), this.list.pageSize()));
  readonly visible = computed(() => this.nearest() ?? this.view().items);
  readonly state = computed<AsyncState>(() => {
    if (this.near()) return this.nearest()!.length ? 'ready' : 'empty';
    const st = this.status();
    if (st !== 'ready') return st;
    return this.view().total ? 'ready' : 'empty';
  });
  readonly anyFilter = computed(() => {
    const f = this.list.filters();
    return !!(f.q || f.districtId || f.type);
  });

  readonly typeOptions = computed<FilterChipOption[]>(() => {
    const base = this.scoped();
    const count = (k: string) => base.filter((s) => s.stationType === k).length;
    return [
      { value: 'all', label: this.i18n.t('All'), count: base.length },
      ...TYPE_CHIPS.map((t) => {
        // Zero-count types stay enabled (the /issues chips): choosing one shows the empty state.
        return { value: t.key, label: this.i18n.t(t.label), count: count(t.key) };
      }),
    ];
  });

  constructor() {
    this.load();
    // District-scoped deep links get their own title (a distinct search result).
    effect(() => {
      const district = this.districtName();
      untracked(() => this.setMeta(district));
    });
  }

  typeLabel(t: string): string {
    return POLICE_STATION_TYPE_LABELS[t] ?? t.replace(/_/g, ' ');
  }

  load(): void {
    this.status.set('loading');
    this.police.stations({ limit: ALL_STATIONS }).subscribe({
      next: (s) => { this.all.set(s); this.status.set('ready'); },
      error: () => { this.all.set([]); this.status.set('error'); },
    });
  }

  private setMeta(district: string): void {
    this.meta.set(
      district
        ? {
            title: this.i18n.tf('Police stations in {district} district — list, addresses & officers', { district }),
            description: this.i18n.tf(
              'All police stations in {district} district, Tamil Nadu — law & order, all-women, traffic and cyber crime stations with addresses and officers in charge. On NammaTN.',
              { district },
            ),
          }
        : {
            title: this.i18n.t('Police stations in Tamil Nadu — find your nearest station'),
            description: this.i18n.t(
              'Find any police station in Tamil Nadu by name, district or your location — addresses, jurisdiction and officers in charge. Independent public directory on NammaTN.',
            ),
          },
    );
  }

  /** The toolbar debounces; one history entry per search, not per keystroke. */
  onSearch(v: string): void {
    this.exitNear();
    this.list.setFilters({ q: v }, { replace: true });
  }

  setDistrict(id: string): void {
    this.exitNear();
    this.list.setFilters({ districtId: id });
  }

  clearSearch(): void {
    this.list.setFilters({ q: '' });
  }

  clearAll(): void {
    this.exitNear();
    this.list.clear();
  }

  /** "Taluk · District" without repeats (184 stations have taluk = district). */
  place(s: PoliceStationRecord): string {
    return distinctParts([s.talukName, s.districtName]).join(' · ');
  }

  /** The police unit, Title Case — hidden when it only repeats the district ("Chennai · CHENNAI"). */
  unit(s: PoliceStationRecord): string {
    const u = s.unitName;
    if (!u || sameText(u, s.districtName) || sameText(u, s.talukName)) return '';
    return displayCase(u);
  }

  setType(v: string): void {
    const t = v === 'all' || v === this.list.get('type') ? '' : v;
    this.list.setFilters({ type: t });
    if (this.near()) this.loadNear();
  }

  goPage(p: number): void {
    this.list.go(p);
    this.listTop()?.nativeElement.scrollIntoView?.({ block: 'start' });
  }

  exitNear(): void {
    this.nearest.set(null);
    this.nearPoint = null;
  }

  useLocation(): void {
    if (typeof navigator === 'undefined' || !navigator.geolocation) {
      this.locationError.set(this.i18n.t('Location is not available on this device.'));
      return;
    }
    this.locating.set(true);
    this.locationError.set('');
    navigator.geolocation.getCurrentPosition(
      (pos) => {
        this.nearPoint = { lat: pos.coords.latitude, lng: pos.coords.longitude };
        this.locating.set(false);
        this.loadNear();
      },
      () => {
        this.locating.set(false);
        this.locationError.set(this.i18n.t('Could not get your location. Search by area instead.'));
      },
      { enableHighAccuracy: false, timeout: 8000, maximumAge: 60000 },
    );
  }

  private loadNear(): void {
    const p = this.nearPoint;
    if (!p) return;
    this.police.nearestStations(p.lat, p.lng, { type: this.list.get('type') || undefined, limit: 40 }).subscribe({
      next: (s) => this.nearest.set(s),
      error: () => this.nearest.set([]),
    });
  }
}
