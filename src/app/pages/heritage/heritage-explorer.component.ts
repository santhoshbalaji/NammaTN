import { Component, DestroyRef, ElementRef, OnInit, computed, inject, signal, viewChild, ChangeDetectionStrategy } from '@angular/core';
import { DecimalPipe } from '@angular/common';
import { Router, RouterLink } from '@angular/router';
import {
  LucideDynamicIcon,
  LucideCastle,
  LucideChurch,
  LucideCrown,
  LucideFilter,
  LucideCompass,
  LucideHistory,
  LucideLandmark,
  LucideMapPin,
  LucideMoonStar,
  LucideMountain,
  LucideSearch,
  LucideTrainFront,
  LucideTrees,
  LucideWaves,
  provideLucideIcons,
  type LucideIcon,
} from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HeritageService } from '../../core/heritage/heritage.service';
import { HERITAGE_ERAS, HeritagePoint, HeritageSite, HeritageSummary, eraMeta } from '../../core/heritage/heritage.models';
import { MetaService } from '../../core/meta/meta.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { FilterTagComponent } from '../../ui/filter-tag.component';
import { InputDirective } from '../../ui/input.directive';
import { ListCardComponent } from '../../ui/list-card.component';
import { matchesQuery, pageSlice, urlListState } from '../../ui/list-query';
import { MapPageComponent } from '../../ui/map-page.component';
import { RankPanelComponent, type RankRow } from '../../ui/rank-panel.component';
import { SelectDirective } from '../../ui/select.directive';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PagerComponent } from '../../ui/pager.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { HeritageMapComponent } from './heritage-map.component';
import { injectMapI18n } from '../../ui/map/map.i18n';

/** Icon per site category (safe fallback: map pin). */
const CATEGORY_ICONS: Record<string, LucideIcon> = {
  temple: LucideLandmark,
  monument: LucideLandmark,
  memorial: LucideLandmark,
  fort: LucideCastle,
  palace: LucideCrown,
  museum: LucideHistory,
  library: LucideHistory,
  archaeology: LucideHistory,
  natural: LucideTrees,
  beach: LucideWaves,
  dam: LucideWaves,
  bridge: LucideWaves,
  railway: LucideTrainFront,
  church: LucideChurch,
  mosque: LucideMoonStar,
  jain: LucideLandmark,
  town: LucideMapPin,
  observatory: LucideMountain,
};

/** Chip label per category (English i18n keys). */
const CATEGORY_LABELS: Record<string, string> = {
  temple: 'Temples', fort: 'Forts', palace: 'Palaces', museum: 'Museums',
  memorial: 'Memorials', monument: 'Monuments', archaeology: 'Archaeology',
  natural: 'Natural', railway: 'Railways', church: 'Churches', mosque: 'Mosques & dargahs', jain: 'Jain sites',
  dam: 'Dams', beach: 'Beaches', library: 'Libraries', town: 'Heritage towns',
  observatory: 'Observatories', bridge: 'Bridges',
};

const PAGE_SIZES = [12, 24, 48] as const;

/** The list filters, as kept in the query string (defaults are omitted). */
type HeritageFilters = { era: string; category: string; protection: string; q: string; district: string };

/** One site against every filter except the ones named in `skip` (chip counts). */
export function matchesHeritage(s: HeritageSite, f: HeritageFilters, skip: (keyof HeritageFilters)[] = []): boolean {
  const on = (k: keyof HeritageFilters) => !skip.includes(k) && !!f[k];
  if (on('era') && s.era !== f.era) return false;
  if (on('category') && s.category !== f.category) return false;
  if (on('protection') && s.protection !== f.protection) return false;
  if (on('district') && String(s.districtId ?? '') !== f.district) return false;
  if (on('q') && !matchesQuery(f.q, s.name, s.nameLocal, s.location, s.district)) return false;
  return true;
}

/**
 * /heritage — the Namma Marabu explorer: era / type / UNESCO filters, a
 * search, the era-coloured state map and a paged list of sites. Every filter
 * runs over the whole catalog (one bounded call, ~100 sites); the map shows
 * every match, the list pages them. Filters, search and page live in the
 * query string (`?era=chola&category=temple&protection=UNESCO&q=&district=&page=`),
 * the same parameter names the timeline, site pages and district profiles link with.
 */
@Component({
  selector: 'app-heritage-explorer',
  standalone: true,
  imports: [
    RouterLink, DecimalPipe, LucideDynamicIcon, HeritageMapComponent,
    MapPageComponent, RankPanelComponent, PageHeaderComponent, StatTileComponent, FilterChipsComponent, FilterTagComponent,
    ListCardComponent, PagerComponent, AsyncComponent, InputDirective, SelectDirective,
    HlmBadge, HlmButton,
    LucideSearch, LucideMapPin, LucideHistory, LucideFilter, LucideCompass,
  ],
  providers: [
    provideLucideIcons(
      LucideCastle, LucideChurch, LucideCrown, LucideHistory, LucideLandmark, LucideMapPin,
      LucideMoonStar, LucideMountain, LucideTrainFront, LucideTrees, LucideWaves
    ),
  ],
  templateUrl: './heritage-explorer.component.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrl: './heritage-explorer.component.css',
})
export class HeritageExplorerComponent implements OnInit {
  private readonly service = inject(HeritageService);
  private readonly router = inject(Router);
  private readonly meta = inject(MetaService);
  readonly i18n = injectMapI18n();

  readonly eras = HERITAGE_ERAS;
  readonly eraMeta = eraMeta;
  readonly pageSizes = PAGE_SIZES;

  readonly icons = { landmark: LucideLandmark };
  // Template-ref query (the class only as a type): the map (Leaflet + frame)
  // stays in its own @defer chunk instead of being linked into the route.
  private readonly mapRef = viewChild<HeritageMapComponent>('hmap');
  private readonly page = viewChild(MapPageComponent);
  private readonly listTop = viewChild<ElementRef<HTMLElement>>('listTop');
  private searchTimer: ReturnType<typeof setTimeout> | null = null;

  readonly loading = signal(true);
  readonly error = signal(false);
  readonly sites = signal<HeritageSite[]>([]);
  readonly summary = signal<HeritageSummary | null>(null);

  /** URL-backed state (deep-linkable; defaults omitted). */
  readonly list = urlListState<HeritageFilters>(
    { era: '', category: '', protection: '', q: '', district: '' },
    { pageSize: PAGE_SIZES[0], pageSizes: PAGE_SIZES },
  );

  constructor() {
    inject(DestroyRef).onDestroy(() => { if (this.searchTimer) clearTimeout(this.searchTimer); });
  }

  /** Sites after every active filter — the WHOLE catalog, before paging. */
  readonly filtered = computed(() => {
    const f = this.list.filters();
    return this.sites().filter((s) => matchesHeritage(s, f));
  });

  /** The map plots every match (not just the current page). */
  readonly filteredPoints = computed<HeritagePoint[]>(() => this.filtered());

  /** The current page of the list (clamped). */
  readonly view = computed(() => pageSlice(this.filtered(), this.list.page(), this.list.pageSize()));

  /** District select: every district in the catalog, A–Z (value = districtId). */
  readonly districtOptions = computed(() => {
    const seen = new Map<string, string>();
    for (const s of this.sites()) if (s.districtId != null && s.district) seen.set(String(s.districtId), s.district);
    return [...seen.entries()].map(([id, name]) => ({ id, name })).sort((a, b) => a.name.localeCompare(b.name));
  });

  /** Rail ranking: matching sites per district (every filter except district). */
  readonly districtRanks = computed<RankRow[]>(() => {
    const f = this.list.filters();
    const counts = new Map<string, { label: string; value: number }>();
    for (const s of this.sites()) {
      if (s.districtId == null || !s.district || !matchesHeritage(s, f, ['district'])) continue;
      const k = String(s.districtId);
      const row = counts.get(k) ?? { label: s.district, value: 0 };
      row.value++;
      counts.set(k, row);
    }
    return [...counts.entries()].map(([key, r]) => ({ key, ...r })).sort((a, b) => b.value - a.value || a.label.localeCompare(b.label));
  });

  /** Era chips: counts honour every other filter. */
  readonly eraChips = computed<FilterChipOption[]>(() => {
    const f = this.list.filters();
    const counts = new Map<string, number>();
    let all = 0;
    for (const s of this.sites()) {
      if (!matchesHeritage(s, f, ['era'])) continue;
      all++;
      counts.set(s.era, (counts.get(s.era) ?? 0) + 1);
    }
    return [
      { value: 'all', label: this.i18n.t('All eras'), count: this.sites().length ? all : null },
      ...this.eras.map((e) => ({
        value: e.id,
        label: this.i18n.lang() === 'ta' ? e.labelTa : e.label,
        swatch: e.color,
        // Selected chip: era-tinted border + ink (mixed toward the text colour so
        // light hues such as Natural stay legible in both themes).
        accent: `color-mix(in srgb, ${e.color} 72%, var(--text-primary))`,
        accentBg: `color-mix(in srgb, ${e.color} 12%, var(--surface-card))`,
        count: this.sites().length ? counts.get(e.id) ?? 0 : null,
      })),
    ];
  });

  /** Type chips: categories present in the catalog, most sites first. */
  readonly categoryChips = computed<FilterChipOption[]>(() => {
    const f = this.list.filters();
    const total = new Map<string, number>();
    const counts = new Map<string, number>();
    let all = 0;
    for (const s of this.sites()) {
      total.set(s.category, (total.get(s.category) ?? 0) + 1);
      if (!matchesHeritage(s, f, ['category'])) continue;
      all++;
      counts.set(s.category, (counts.get(s.category) ?? 0) + 1);
    }
    return [
      { value: 'all', label: this.i18n.t('All types'), count: all },
      ...[...total.entries()]
        .sort((a, b) => b[1] - a[1])
        .map(([id]) => ({ value: id, label: this.categoryLabel(id), icon: this.categoryIcon(id), count: counts.get(id) ?? 0 })),
    ];
  });

  /** Era counts across the whole catalog (legend entries). */
  readonly eraCounts = computed(() => {
    const counts = new Map<string, number>();
    for (const s of this.sites()) counts.set(s.era, (counts.get(s.era) ?? 0) + 1);
    return counts;
  });

  /** Display name of the active district filter (from the loaded catalog). */
  readonly districtName = computed(() => {
    const id = this.list.get('district');
    if (!id) return '';
    return this.sites().find((s) => String(s.districtId ?? '') === id)?.district ?? '';
  });

  readonly hasFilters = computed(() => Object.values(this.list.filters()).some(Boolean));

  readonly state = computed<AsyncState>(() => {
    if (this.loading()) return 'loading';
    if (this.error()) return 'error';
    return this.filtered().length ? 'ready' : 'empty';
  });

  ngOnInit(): void {
    this.meta.set({
      title: this.i18n.t('Heritage of Tamil Nadu'),
      description: this.i18n.t(
        'Explore Tamil Nadu’s monuments, temples, forts, archaeological sites and natural landmarks on a live map — filtered by historical era, from the Sangam age to today.',
      ),
    });
    this.load();
    this.service.summary().subscribe({ next: (s) => this.summary.set(s), error: () => {} });
  }

  load(): void {
    this.loading.set(true);
    this.error.set(false);
    // One bounded payload (~100 curated sites) — all filtering is client-side.
    this.service.list().subscribe({
      next: (sites) => {
        this.sites.set(sites);
        this.loading.set(false);
      },
      error: () => {
        this.error.set(true);
        this.loading.set(false);
      },
    });
  }

  /** Chip click: 'all' clears; clicking the active era falls back to All. */
  setEra(era: string): void {
    const v = era === 'all' ? '' : era;
    this.list.setFilters({ era: this.list.get('era') === v ? '' : v });
  }

  setCategory(cat: string): void {
    const v = cat === 'all' ? '' : cat;
    this.list.setFilters({ category: this.list.get('category') === v ? '' : v });
  }

  /** Protection filter (KPI tiles + select); pressing the active tile clears it. */
  setProtection(p: string): void {
    this.list.setFilters({ protection: this.list.get('protection') === p ? '' : p });
  }

  /** Rail row: filter to a district (pressing the active one clears it). */
  toggleDistrict(id: string): void {
    this.list.setFilters({ district: this.list.get('district') === id ? '' : id });
  }

  /** Debounced search → URL (first keystroke pushes a history entry, later ones replace it). */
  onSearch(value: string): void {
    if (this.searchTimer) clearTimeout(this.searchTimer);
    this.searchTimer = setTimeout(() => {
      this.list.setFilters({ q: value.trim() }, { replace: !!this.list.get('q') });
    }, 250);
  }

  clearFilters(): void {
    if (this.searchTimer) clearTimeout(this.searchTimer);
    this.list.clear();
  }

  go(page: number): void {
    this.list.go(page);
    this.listTop()?.nativeElement.scrollIntoView?.({ block: 'nearest' });
  }

  openSite(p: HeritagePoint): void {
    void this.router.navigate(['/heritage', p.slug]);
  }

  focusOnMap(site: HeritageSite): void {
    this.page()?.showMap();
    this.mapRef()?.focusSite(site);
  }

  siteName(s: HeritageSite): string {
    return this.i18n.lang() === 'ta' && s.nameLocal ? s.nameLocal : s.name;
  }

  eraLabel(id: string): string {
    const e = eraMeta(id);
    return this.i18n.lang() === 'ta' ? e.labelTa : e.label;
  }

  categoryIcon(cat: string): LucideIcon {
    return CATEGORY_ICONS[cat] ?? LucideMapPin;
  }

  /** Display label for a category chip (English key run through i18n). */
  categoryLabel(cat: string): string {
    return this.i18n.t(CATEGORY_LABELS[cat] ?? cat);
  }
}
