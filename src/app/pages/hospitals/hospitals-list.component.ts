import { DecimalPipe } from '@angular/common';
import { Component, ElementRef, OnInit, computed, inject, signal, viewChild, ChangeDetectionStrategy } from '@angular/core';
import { LucideInfo, LucideMapPin, provideLucideIcons } from '@lucide/angular';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { Hospital, HospitalStats, HospitalType } from '../../core/hospitals/hospital.models';
import { HospitalService } from '../../core/hospitals/hospital.service';
import { MetaService } from '../../core/meta/meta.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { FilterTagComponent } from '../../ui/filter-tag.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { matchesQuery, pageSlice, urlListState } from '../../ui/list-query';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent } from '../../ui/directory-page.component';
import { injectDirectoryI18n } from '../../ui/directory/directory.i18n';
import { distinctParts } from '../../ui/display-text';
import { PagerComponent } from '../../ui/pager.component';
import { SelectDirective } from '../../ui/select.directive';
import { StatTileComponent } from '../../ui/stat-tile.component';

const TYPES: HospitalType[] = ['Medical College', 'District', 'Taluk', 'CHC', 'PHC', 'ESI', 'AYUSH', 'Government Hospital'];

/** Badge tone per facility type (the old per-type pill colours, on helm badge variants). */
const TYPE_BADGE: Partial<Record<HospitalType, BadgeVariants['variant']>> = {
  'Medical College': 'brand',
  PHC: 'resolved',
  ESI: 'pending',
  AYUSH: 'civic',
};

/** Shown per page; 24 divides evenly into the 1-, 2- and 3-column grid. */
const PAGE_SIZES = [24, 48, 96] as const;

/**
 * /hospitals — the public directory of ~3,400 government hospitals, in the
 * directory pattern (ui-directory-page): header, source notice, KPI strip, type
 * chips with counts, search + district toolbar, count, a paged place grid. Search and
 * filters run over the whole dataset (it is one public list call); only the
 * rendered slice is paged. Page, size, type, district and search live in the
 * query string (`/hospitals?type=PHC&district=15&page=2`).
 */
@Component({
  selector: 'app-hospitals',
  imports: [
    DecimalPipe, DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent, PageHeaderComponent, NoticeComponent,
    StatTileComponent, FilterChipsComponent, FilterTagComponent, ListCardComponent, PagerComponent, AsyncComponent, SelectDirective,
    HlmBadge, HlmButton, LucideMapPin,
  ],
  // Kebab-case icons passed by name to ui-notice / ui-filter-tag.
  providers: [provideLucideIcons(LucideInfo, LucideMapPin)],
  templateUrl: './hospitals-list.component.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrl: './hospitals-list.component.css',
})
export class HospitalsListComponent implements OnInit {
  private readonly service = inject(HospitalService);
  readonly i18n = injectDirectoryI18n();
  private readonly meta = inject(MetaService);

  readonly loading = signal(true);
  readonly error = signal(false);
  readonly hospitals = signal<Hospital[]>([]);
  readonly stats = signal<HospitalStats | null>(null);

  /** URL-backed state: ?q=&type=&district=&page=&size= (defaults omitted). */
  readonly list = urlListState({ q: '', type: '', district: '' }, { pageSize: PAGE_SIZES[0], pageSizes: PAGE_SIZES });
  readonly pageSizes = PAGE_SIZES;

  private readonly listTop = viewChild('listTop', { read: ElementRef<HTMLElement> });

  /** Districts present in the data, for the district filter. */
  readonly districts = computed(() => {
    const seen = new Map<number, string>();
    for (const h of this.hospitals()) if (h.districtId && h.districtName) seen.set(h.districtId, h.districtName);
    return [...seen.entries()].map(([id, name]) => ({ id: String(id), name })).sort((a, b) => a.name.localeCompare(b.name));
  });

  readonly districtName = computed(() => this.districts().find((d) => d.id === this.list.get('district'))?.name ?? '');

  /** Search + district applied (not type) — the base for the type-chip counts. */
  private readonly searched = computed(() => {
    const q = this.list.get('q');
    const district = this.list.get('district');
    return this.hospitals().filter((h) =>
      (!district || String(h.districtId ?? '') === district) &&
      matchesQuery(q, h.name, h.nameLocal, h.districtName, h.talukName, ...h.specialties),
    );
  });

  /** Every filter applied, over the WHOLE dataset. */
  readonly filtered = computed(() => {
    const type = this.list.get('type');
    return type ? this.searched().filter((h) => h.hospitalType === type) : this.searched();
  });

  /** The current page of the filtered list (page clamped into range). */
  readonly view = computed(() => pageSlice(this.filtered(), this.list.page(), this.list.pageSize()));

  readonly typeChips = computed<FilterChipOption[]>(() => {
    const counts = new Map<string, number>();
    for (const h of this.searched()) counts.set(h.hospitalType, (counts.get(h.hospitalType) ?? 0) + 1);
    return [
      { value: 'all', label: this.i18n.t('All types'), count: this.searched().length },
      ...TYPES.map((t) => ({ value: t, label: this.i18n.t(t), count: counts.get(t) ?? 0 })),
    ];
  });

  readonly hasFilters = computed(() => !!(this.list.get('q') || this.list.get('type') || this.list.get('district')));

  readonly state = computed<AsyncState>(() => {
    if (this.loading()) return 'loading';
    if (this.error()) return 'error';
    return this.filtered().length ? 'ready' : 'empty';
  });

  readonly emptyText = computed(() => this.hospitals().length
    ? this.i18n.t('No hospitals match these filters.')
    : `${this.i18n.t('No hospital data yet.')} ${this.i18n.t('Hospital records will appear once the database is seeded.')}`);

  ngOnInit(): void {
    this.meta.set({
      title: this.i18n.t('Government hospitals in Tamil Nadu — directory, beds & departments'),
      description: this.i18n.t(
        'Find government hospitals across Tamil Nadu — medical colleges, district and taluk hospitals, CHCs and PHCs — with departments, beds and facilities. Independent directory on NammaTN.',
      ),
    });
    this.service.stats().subscribe({
      next: (s) => this.stats.set(s),
      error: () => { /* stats are non-critical */ },
    });
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.error.set(false);
    this.service.list().subscribe({
      next: (data) => { this.hospitals.set(data); this.loading.set(false); },
      error: () => { this.error.set(true); this.loading.set(false); },
    });
  }

  /** Search → URL (the toolbar debounces). The first character pushes a
   *  history entry (so Back returns to the unfiltered list); later keystrokes replace it. */
  onSearch(value: string): void {
    this.list.setFilters({ q: value }, { replace: true });
  }

  /** "District · Taluk", without repeats. */
  place(h: Hospital): string {
    return distinctParts([h.districtName, h.talukName]).join(' · ');
  }

  /** Chip click: 'all' clears; clicking the active type falls back to All (the /issues rail). */
  setType(type: string): void {
    const t = type === 'all' ? '' : type;
    this.list.setFilters({ type: this.list.get('type') === t ? '' : t });
  }

  setDistrict(id: string): void {
    this.list.setFilters({ district: id });
  }

  clearAll(): void {
    this.list.clear();
  }

  go(page: number): void {
    this.list.go(page);
    this.listTop()?.nativeElement.scrollIntoView?.({ block: 'start' });
  }

  typeBadge(type: string): BadgeVariants['variant'] {
    return TYPE_BADGE[type as HospitalType] ?? 'secondary';
  }
}
