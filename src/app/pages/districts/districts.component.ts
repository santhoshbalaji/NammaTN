import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { LucideMapPin } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent } from '../../ui/directory-page.component';
import { injectDirectoryI18n } from '../../ui/directory/directory.i18n';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { FilterTagComponent } from '../../ui/filter-tag.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { matchesQuery, pageSlice, urlListState } from '../../ui/list-query';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PagerComponent } from '../../ui/pager.component';
import { SelectDirective } from '../../ui/select.directive';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { DistrictCard } from '../../core/districts/district.models';
import { DistrictsService } from '../../core/districts/districts.service';

/** Sort choices (?sort=; '' = by name) — the superlatives the old highlights row showed. */
const SORTS: { key: string; label: string; by?: (d: DistrictCard) => number }[] = [
  { key: '', label: 'Name (A–Z)' },
  { key: 'population', label: 'Most populous', by: (d) => d.population ?? 0 },
  { key: 'literacy', label: 'Highest literacy', by: (d) => d.literacyRate ?? 0 },
  { key: 'area', label: 'Largest by area', by: (d) => d.areaSqKm ?? 0 },
  { key: 'taluks', label: 'Most taluks', by: (d) => d.taluks ?? 0 },
];

/**
 * /tamil-nadu/districts — the 38 district profiles, inside the Tamil Nadu hub
 * shell (which owns the page <h1> + tabs), on the directory pattern. Search,
 * the leading-sector filter, the sort and the page live in the URL
 * (`?q=…&sector=…&sort=population&page=2`) so links and back/forward restore
 * the view.
 */
@Component({
  selector: 'app-districts',
  imports: [HlmBadge, HlmButton, SelectDirective, AsyncComponent, DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent,
    FilterChipsComponent, FilterTagComponent, ListCardComponent, PageHeaderComponent, PagerComponent, StatTileComponent, LucideMapPin],
  templateUrl: './districts.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './districts.component.css'
})
export class DistrictsComponent implements OnInit {
  private readonly service = inject(DistrictsService);
  readonly i18n = injectDirectoryI18n();

  /** `?q=` search · `?sector=` leading sector · `?sort=` · `?page=` / `?size=`. */
  readonly list = urlListState({ q: '', sector: '', sort: '' }, { pageSize: 24, pageSizes: [24, 48, 96] });
  readonly sorts = SORTS;

  loading = signal(true);
  error = signal(false);
  districts = signal<DistrictCard[]>([]);

  totalDistricts = computed(() => this.districts().length);
  totalDivisions = computed(() => this.sum(d => d.revenueDivisions));
  totalTaluks = computed(() => this.sum(d => d.taluks));
  totalVillages = computed(() => this.sum(d => d.villages));

  /** Leading-sector chips (with counts), derived from the data. */
  readonly sectorOptions = computed<FilterChipOption[]>(() => {
    const counts = new Map<string, number>();
    for (const d of this.districts()) {
      if (d.leadingSector) counts.set(d.leadingSector, (counts.get(d.leadingSector) ?? 0) + 1);
    }
    return [
      { value: 'all', label: this.i18n.t('All sectors'), count: this.districts().length },
      ...[...counts.keys()].sort().map((s) => ({ value: s, label: this.i18n.t(s), count: counts.get(s) })),
    ];
  });

  /** Search + sector, always over all 38 districts. */
  filtered = computed(() => {
    const { q, sector, sort } = this.list.filters();
    const rows = this.districts().filter(d =>
      (!sector || d.leadingSector === sector) &&
      matchesQuery(q, d.name, d.nameLocal, d.headquarters, d.region, d.leadingSector, d.topRevenueDepartment, ...(d.knownFor ?? [])));
    const by = SORTS.find((o) => o.key === sort)?.by;
    return by ? [...rows].sort((a, b) => by(b) - by(a) || a.name.localeCompare(b.name)) : rows;
  });

  /** The current page of the filtered list. */
  readonly view = computed(() => pageSlice(this.filtered(), this.list.page(), this.list.pageSize()));

  go(page: number): void {
    this.list.go(page);
    if (typeof document !== 'undefined') document.getElementById('districts-list-head')?.scrollIntoView?.({ block: 'start' });
  }

  readonly state = computed<AsyncState>(() =>
    this.loading() ? 'loading' : this.error() ? 'error' : this.filtered().length ? 'ready' : 'empty');

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.error.set(false);
    this.service.list().subscribe({
      next: (d) => {
        this.districts.set(d);
        this.loading.set(false);
      },
      error: () => {
        this.error.set(true);
        this.loading.set(false);
      }
    });
  }

  setQuery(value: string): void {
    this.list.setFilters({ q: value }, { replace: true });
  }

  /** Chip click: "All sectors", or the active chip again, clears the filter. */
  pickSector(value: string): void {
    const cur = this.list.get('sector');
    this.list.setFilters({ sector: value === 'all' || value === cur ? '' : value });
  }

  /** Show the local-language name only when it adds information (not just an uppercase echo). */
  showLocal(d: DistrictCard): boolean {
    return !!d.nameLocal && d.nameLocal.toLowerCase() !== d.name.toLowerCase();
  }

  /** `lang` for a local name: Tamil only when it really is Tamil script. */
  localLang(name?: string): string | null {
    return /[஀-௿]/.test(name ?? '') ? 'ta' : null;
  }

  fmt(n?: number): string {
    if (!n) return '—';
    return new Intl.NumberFormat('en-IN').format(Math.round(n));
  }

  private sum(sel: (d: DistrictCard) => number): number {
    return this.districts().reduce((acc, d) => acc + (sel(d) || 0), 0);
  }
}
