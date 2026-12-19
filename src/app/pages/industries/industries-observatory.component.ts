import { Component, DestroyRef, ElementRef, OnInit, computed, effect, inject, signal, untracked, viewChild, ChangeDetectionStrategy } from '@angular/core';
import { RouterLink } from '@angular/router';
import {
  LucideArrowUpRight,
  LucideCircleHelp,
  LucideMapPin,
  LucideSearch,
} from '@lucide/angular';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmCollapsibleImports } from '@spartan-ng/helm/collapsible';
import { HlmProgressImports } from '@spartan-ng/helm/progress';
import { Subscription, forkJoin } from 'rxjs';
import {
  DistrictIndustry,
  IndustrialSite,
  IndustriesOverview,
  IndustryConstraint,
  IndustryMapMetric,
  IndustryOfficialAggregate,
  IndustryParkRegisterEntry,
  IndustryStateMetric,
  IndustryTab,
  InvestmentMou,
} from '../../core/industries/industries.models';
import { IndustriesService } from '../../core/industries/industries.service';
import { DistrictChoroplethComponent } from '../../shared/portal-geo/district-choropleth.component';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn, type DataTableSort } from '../../ui/data-table.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { InputDirective } from '../../ui/input.directive';
import { ListCardComponent } from '../../ui/list-card.component';
import { matchesQuery, pageSlice, urlListState } from '../../ui/list-query';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { TabNavComponent, type UiTab } from '../../ui/dashboard/tab-nav.component';
import { PanelComponent } from '../../ui/panel.component';
import { PagerComponent } from '../../ui/pager.component';
import { SelectDirective } from '../../ui/select.directive';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { SwitchComponent } from '../../ui/switch.component';
import { IndustriesCompareComponent } from './industries-compare.component';
import { IndustriesDistrictProfileComponent } from './industries-district-profile.component';
import { DISTRICT_EXPORTS_SOURCE, INDUSTRIES_DISTRICT_TA } from './industries-district.data';
import { COMPARE_MEASURES, INDUSTRIES_COMPARE_TA, type CompareSource } from './industries-compare.data';
import { IndustriesOverviewComponent } from './industries-overview.component';
import { IndustriesStructureComponent } from './industries-structure.component';

type MetricOption = { key: IndustryMapMetric; label: string; unit: string };

const TABS: readonly IndustryTab[] = ['overview', 'compare', 'investment', 'districts', 'gis', 'structure', 'sources'];
/** Old `?view=` keys shared links may still carry: MoUs & Events became Investment. */
const TAB_ALIASES: Readonly<Record<string, IndustryTab>> = { agreements: 'investment', events: 'investment' };
const PAGE_SIZES = [12, 24, 48] as const;

/**
 * Industries & Investment Observatory (`/industries`) — the /issues look:
 * `ui-page-header`, helm line tabs, stat tiles, cards, chips, hlmSelect,
 * `ui-data-table`, paged `ui-list-card`s.
 *
 * One URL-backed list state drives the whole page: `view` (the tab — kept
 * from the old `?view=` links), the MoU filters (`stage`, `sector`,
 * `district` = LGD code), the district search `q`, and `page`/`size` for the
 * list the active tab shows (MoUs on "MoUs & projects", industrial parks on
 * "GIS & gaps"). Switching tabs resets the page; defaults stay out of the URL.
 */
@Component({
  selector: 'app-industries-observatory',
  standalone: true,
  imports: [
    RouterLink,
    DistrictChoroplethComponent,
    HlmBadge,
    HlmButton,
    HlmCard,
    HlmCollapsibleImports,
    HlmProgressImports,
    IndustriesCompareComponent,
    IndustriesDistrictProfileComponent,
    IndustriesOverviewComponent,
    IndustriesStructureComponent,
    AsyncComponent,
    DashboardPageComponent,
    DataTableComponent,
    DataTableCellDirective,
    FilterChipsComponent,
    InputDirective,
    ListCardComponent,
    NoticeComponent,
    PageHeaderComponent,
    PagerComponent,
    PanelComponent,
    SelectDirective,
    SourceNoteComponent,
    StatTileComponent,
    SwitchComponent,
    TabNavComponent,
    LucideArrowUpRight,
    LucideCircleHelp,
    LucideMapPin,
    LucideSearch,
  ],
  templateUrl: './industries-observatory.component.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrl: './industries-observatory.component.css',
})
export class IndustriesObservatoryComponent implements OnInit {
  readonly i18n = injectDashboardI18n();
  private readonly industries = inject(IndustriesService);
  private readonly subscriptions = new Subscription();

  readonly overview = signal<IndustriesOverview | null>(null);
  readonly sites = signal<IndustrialSite[]>([]);
  readonly constraints = signal<IndustryConstraint[]>([]);
  readonly loading = signal(true);
  readonly gisLoading = signal(false);
  readonly error = signal('');
  readonly mapMetric = signal<IndustryMapMetric>('udyamTotal');
  readonly selectedDistrictLgd = signal(0);
  /** True once the user picks a district (map, ranking or card). Until then the
   *  GIS tab lists every park instead of the auto-selected first district. */
  private readonly districtChosen = signal(false);
  readonly gisDistrictLgd = computed(() => (this.districtChosen() ? this.selectedDistrictLgd() : 0));
  readonly districtSort = signal<DataTableSort | null>(null);

  /** URL state: ?view=&measure=&stage=&sector=&district=&q=&page=&size= (defaults omitted). */
  readonly list = urlListState(
    { view: 'overview', measure: '', stage: '', sector: '', district: '', q: '' },
    { pageSize: PAGE_SIZES[0], pageSizes: PAGE_SIZES },
  );
  readonly pageSizes = PAGE_SIZES;

  private readonly listTop = viewChild<ElementRef<HTMLElement>>('listTop');
  private searchTimer: ReturnType<typeof setTimeout> | null = null;

  readonly activeTab = computed<IndustryTab>(() => {
    const raw = this.list.get('view');
    const v = (TAB_ALIASES[raw] ?? raw) as IndustryTab;
    return TABS.includes(v) ? v : 'overview';
  });

  readonly tabs: { key: IndustryTab; label: string; labelTa: string }[] = [
    { key: 'overview', label: 'State overview', labelTa: 'மாநில கண்ணோட்டம்' },
    { key: 'compare', label: 'Compare states', labelTa: 'மாநில ஒப்பீடு' },
    { key: 'investment', label: 'Investment', labelTa: 'முதலீடு' },
    { key: 'districts', label: 'Districts', labelTa: 'மாவட்டங்கள்' },
    { key: 'gis', label: 'Industrial land', labelTa: 'தொழில் நிலம்' },
    { key: 'structure', label: 'Who does what', labelTa: 'யார் என்ன செய்கிறார்கள்' },
    { key: 'sources', label: 'Sources', labelTa: 'ஆதாரங்கள்' },
  ];

  /** Section tabs as links (`?view=`; no icons, no counts). Switching resets the page. */
  readonly tabNav = computed<UiTab[]>(() => this.tabs.map((t) => ({
    key: t.key,
    label: this.i18n.lang() === 'ta' ? t.labelTa : t.label,
    // `measure` only means something on Compare states.
    queryParams: { view: t.key === 'overview' ? null : t.key, measure: t.key === 'compare' ? this.list.get('measure') || null : null, page: null },
  })));

  // Only measures every district has: agreement amounts (a handful of
  // districts) and internal evidence scores are not mapped.
  readonly metricOptions: MetricOption[] = [
    { key: 'udyamTotal', label: 'Registered businesses (Udyam)', unit: 'registrations' },
    { key: 'manufacturingGvaCrore', label: 'Manufacturing output (GVA)', unit: '₹ crore' },
    { key: 'industrialAvailableAcres', label: 'Industrial land on offer', unit: 'acres' },
  ];

  readonly projectStages = [
    'status_not_published',
    'awaiting_details',
    'site_identification',
    'approvals',
    'land_allotted',
    'construction',
    'operations',
    'stalled',
  ];

  readonly state = computed<AsyncState>(() => {
    if (this.loading()) return 'loading';
    if (this.error()) return 'error';
    return this.overview() ? 'ready' : 'empty';
  });

  readonly selectedDistrict = computed<DistrictIndustry | null>(() => {
    const rows = this.overview()?.districts ?? [];
    const lgd = this.selectedDistrictLgd();
    return rows.find((d) => d.lgdCode === lgd) ?? rows[0] ?? null;
  });

  readonly mapMetrics = computed(() => {
    const metric = this.mapMetric();
    return (this.overview()?.districts ?? []).map((d) => ({
      lgdCode: String(d.lgdCode),
      value: Number(d[metric]) || 0,
    }));
  });

  readonly selectedMetricLabel = computed(() =>
    this.i18n.t(this.metricOptions.find((m) => m.key === this.mapMetric())?.label ?? 'Industrial activity')
  );

  // ── Districts tab ──
  readonly filteredDistricts = computed(() => {
    const q = this.list.get('q');
    return (this.overview()?.districts ?? []).filter((d) =>
      matchesQuery(q, d.name, d.nameLocal, ...d.majorIndustries, ...d.leadingSectors)
    );
  });

  readonly districtColumns = computed<DataTableColumn<DistrictIndustry>[]>(() => [
    { key: 'name', header: this.i18n.t('District'), sortable: true, value: (d) => this.i18n.pick(d.name, d.nameLocal) },
    { key: 'udyamTotal', header: this.i18n.t('Registered businesses'), sortable: true, align: 'end', value: (d) => d.udyamTotal },
    { key: 'manufacturingGvaCrore', header: this.i18n.t('Manufacturing output (GVA)'), sortable: true, align: 'end', value: (d) => d.manufacturingGvaCrore },
    { key: 'industrialAvailableAcres', header: this.i18n.t('Industrial land on offer'), sortable: true, align: 'end', value: (d) => d.industrialAvailableAcres },
  ]);

  readonly districtKey = (d: DistrictIndustry) => d.lgdCode;

  // ── MoUs tab ──
  readonly sectors = computed(() =>
    [...new Set((this.overview()?.mous ?? []).map((m) => m.sector).filter(Boolean) as string[])].sort()
  );

  /** Sector + district applied (not stage) — the base for the stage-chip counts. */
  private readonly mousBase = computed(() => {
    const sector = this.list.get('sector');
    const district = Number(this.list.get('district')) || 0;
    return (this.overview()?.mous ?? []).filter((m) =>
      (!sector || m.sector === sector) &&
      (!district || m.districts.some((d) => d.lgdCode === district))
    );
  });

  readonly filteredMous = computed(() => {
    const stage = this.list.get('stage');
    return stage ? this.mousBase().filter((m) => m.projectStage === stage) : this.mousBase();
  });

  readonly mouView = computed(() => pageSlice(this.filteredMous(), this.list.page(), this.list.pageSize()));

  readonly stageChips = computed<FilterChipOption[]>(() => {
    const counts = new Map<string, number>();
    for (const m of this.mousBase()) counts.set(m.projectStage, (counts.get(m.projectStage) ?? 0) + 1);
    return [
      { value: 'all', label: this.i18n.t('All stages'), count: this.mousBase().length },
      // Only stages that have agreements: a row of zero chips says nothing.
      ...this.projectStages
        .filter((s) => counts.has(s) || this.list.get('stage') === s)
        .map((s) => ({ value: s, label: this.i18n.t(this.stageLabel(s)), count: counts.get(s) ?? 0 })),
    ];
  });

  readonly hasMouFilters = computed(() => !!(this.list.get('stage') || this.list.get('sector') || this.list.get('district')));

  // ── Official aggregates (Policy Notes) — never added to the verified ledger ──
  readonly headlineAggregate = computed<IndustryOfficialAggregate | null>(() =>
    (this.overview()?.officialAggregates ?? []).find((a) => a.headline) ?? null
  );

  /** Latest value per statewide metric key (the API sorts newest first). */
  private readonly latestMetrics = computed(() => {
    const out = new Map<string, IndustryStateMetric>();
    for (const m of this.overview()?.stateMetrics ?? []) if (!out.has(m.key)) out.set(m.key, m);
    return out;
  });

  metric(key: string): IndustryStateMetric | null {
    return this.latestMetrics().get(key) ?? null;
  }

  /** "as of 25 Nov 2026" for the data.gov.in Udyam snapshot. */
  udyamAsOf(): string {
    const m = this.metric('udyam_total');
    return m?.observedOn ? `${this.i18n.t('as of')} ${this.date(m.observedOn)}` : (m?.periodLabel ?? '');
  }

  // ── Official SIPCOT park register (GIS tab) ──
  readonly registerParks = computed<IndustryParkRegisterEntry[]>(() => {
    const parks = this.overview()?.parkRegister?.parks ?? [];
    const lgd = this.gisDistrictLgd();
    return lgd ? parks.filter((p) => p.districtLgd === lgd) : parks;
  });

  readonly registerAcres = computed(() =>
    Math.round(this.registerParks().reduce((sum, p) => sum + p.totalExtentAcres, 0) * 100) / 100
  );

  readonly parkColumns = computed<DataTableColumn<IndustryParkRegisterEntry>[]>(() => [
    { key: 'slNo', header: this.i18n.t('No.'), sortable: true, align: 'end', value: (p) => p.slNo },
    { key: 'name', header: this.i18n.t('Industrial park'), sortable: true, value: (p) => p.name },
    { key: 'district', header: this.i18n.t('District'), sortable: true, value: (p) => this.i18n.pick(p.districtName || p.sourceDistrict, p.districtNameLocal) },
    { key: 'totalExtentAcres', header: this.i18n.t('Total extent (acres)'), sortable: true, align: 'end', value: (p) => p.totalExtentAcres },
    { key: 'sezAcres', header: this.i18n.t('SEZ inside (acres)'), sortable: true, align: 'end', value: (p) => p.sezAcres ?? -1 },
  ]);

  readonly parkSort = signal<DataTableSort | null>(null);
  readonly parkKey = (p: IndustryParkRegisterEntry) => p.slNo;

  /** "PDF p.26" / "PDF pp.26-28" for a page reference. */
  pages(page?: string | null): string {
    if (!page) return '';
    return /[-,–]/.test(page) ? `${this.i18n.t('PDF pp.')} ${page}` : `${this.i18n.t('PDF p.')} ${page}`;
  }

  /** The event has a sector or district split worth a breakdown block. */
  hasEventSplits(event: { breakdowns: { scope: string; dimension: string }[] }): boolean {
    return event.breakdowns.some((b) => (b.scope === 'first_100_days' && b.dimension === 'sector') || (b.scope === 'event' && b.dimension === 'district'));
  }

  // ── GIS tab ──
  /** Sources tab: the national tables behind Compare states and the district profiles (static snapshots, not synced). */
  readonly referenceSources: readonly (CompareSource & { usedFor: string })[] = (() => {
    const seen = new Map<string, CompareSource & { usedFor: string }>();
    for (const m of COMPARE_MEASURES) for (const s of m.sources) if (!seen.has(s.href)) seen.set(s.href, { ...s, usedFor: 'Compare states' });
    seen.set(DISTRICT_EXPORTS_SOURCE.href, { label: DISTRICT_EXPORTS_SOURCE.label, href: DISTRICT_EXPORTS_SOURCE.href, usedFor: 'District profiles' });
    return [...seen.values()];
  })();

  /** How often a source is refreshed, in plain words (Sources tab). */
  cadenceLabel(cadence?: string): string {
    // Udyam's cadence reads "daily (publisher)".
    switch (cadence?.split(' ')[0]) {
      case 'daily': return 'Refreshed daily';
      case 'annual': return 'Published once a year';
      case 'event-driven': return 'Updated when the Government publishes';
      default: return '';
    }
  }

  /** Land finder district choices, alphabetical in the UI language. */
  readonly districtOptions = computed(() =>
    (this.overview()?.districts ?? [])
      .map((d) => ({ lgdCode: d.lgdCode, label: this.i18n.pick(d.name, d.nameLocal) }))
      .sort((a, b) => a.label.localeCompare(b.label, this.i18n.lang() === 'ta' ? 'ta' : 'en')),
  );

  /** Land finder: hide parks with no industrial land listed. */
  readonly onlyWithLand = signal(false);

  readonly selectedDistrictSites = computed(() => {
    const selected = this.gisDistrictLgd();
    const onlyLand = this.onlyWithLand();
    const rows = this.sites().filter((site) =>
      (!selected || site.districtLgd === selected) && (!onlyLand || (site.industrialAvailableAcres ?? 0) > 0));
    // Parks with land on offer first (most acres first); unlisted ones after.
    return [...rows].sort((a, b) =>
      (b.industrialAvailableAcres ?? -1) - (a.industrialAvailableAcres ?? -1) || a.name.localeCompare(b.name)
    );
  });

  readonly siteView = computed(() => pageSlice(this.selectedDistrictSites(), this.list.page(), this.list.pageSize()));

  constructor() {
    // Compare/headline Tamil, before the first render (the Overview ASI note uses it too).
    this.i18n.extend(INDUSTRIES_COMPARE_TA);
    this.i18n.extend(INDUSTRIES_DISTRICT_TA);
    // Tabs are links now: load the GIS layers whenever ?view=gis is reached
    // (deep link, tab click, Back/Forward).
    effect(() => {
      if (this.activeTab() === 'gis') untracked(() => this.ensureGISLoaded());
    });
    inject(DestroyRef).onDestroy(() => {
      this.subscriptions.unsubscribe();
      if (this.searchTimer) clearTimeout(this.searchTimer);
    });
  }

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.error.set('');
    this.subscriptions.add(
      this.industries.overview().subscribe({
        next: (overview) => {
          this.overview.set(overview);
          if (!this.selectedDistrictLgd() && overview.districts.length) {
            this.selectedDistrictLgd.set(overview.districts[0].lgdCode);
          }
          this.loading.set(false);
        },
        error: (error) => {
          this.error.set(error?.error?.error ?? this.i18n.t('The Industries Observatory could not be loaded.'));
          this.loading.set(false);
        },
      })
    );
  }

  setTab(tab: string): void {
    if (!TABS.includes(tab as IndustryTab)) return;
    if (tab === 'gis') this.ensureGISLoaded();
    this.list.setFilters({ view: tab });
  }

  selectDistrict(input: { lgdCode: string }): void {
    const lgd = Number(input.lgdCode);
    if (Number.isFinite(lgd)) this.setSiteDistrict(lgd);
  }

  /** Sites list follows the selected district; a new selection starts at page 1. */
  setSiteDistrict(lgd: number): void {
    this.districtChosen.set(lgd !== 0);
    if (lgd === this.selectedDistrictLgd()) return;
    this.selectedDistrictLgd.set(lgd);
    if (this.activeTab() === 'gis' && this.list.page() > 1) this.list.go(1);
  }

  /** Land finder filter; a new filter starts at page 1. */
  setOnlyWithLand(on: boolean): void {
    this.onlyWithLand.set(on);
    if (this.list.page() > 1) this.list.go(1);
  }

  /** District profile (Districts tab): pick a district and bring the card into view. */
  profileDistrict(lgd: number): void {
    this.selectedDistrictLgd.set(lgd);
    this.districtChosen.set(true);
    if (typeof document !== 'undefined') document.getElementById('io-district-profile')?.scrollIntoView({ block: 'start', behavior: 'smooth' });
  }

  /** Overview → that district's profile on the Districts tab. */
  openProfile(lgd: number): void {
    this.selectedDistrictLgd.set(lgd);
    this.districtChosen.set(true);
    this.setTab('districts');
  }

  /** From a district profile to its land list or its MoUs. */
  openDistrictLand(lgd: number): void {
    this.setSiteDistrict(lgd);
    this.setTab('gis');
  }

  openDistrictMous(lgd: number): void {
    this.list.setFilters({ view: 'investment', district: String(lgd), stage: '', sector: '' });
  }

  /** Compare states: the picked measure goes in the URL (shareable). */
  setMeasure(key: string): void {
    this.list.setFilters({ measure: key });
  }

  ensureGISLoaded(): void {
    if (this.gisLoading() || this.sites().length || this.constraints().length) return;
    this.gisLoading.set(true);
    this.subscriptions.add(
      forkJoin({ sites: this.industries.sites(), constraints: this.industries.constraints() }).subscribe({
        next: ({ sites, constraints }) => {
          this.sites.set(sites);
          this.constraints.set(constraints);
          this.gisLoading.set(false);
        },
        error: () => this.gisLoading.set(false),
      })
    );
  }

  /** Stage chip: 'all' clears; clicking the active stage falls back to All. */
  setStage(stage: string): void {
    const s = stage === 'all' ? '' : stage;
    this.list.setFilters({ stage: this.list.get('stage') === s ? '' : s });
  }

  clearMouFilters(): void {
    this.list.setFilters({ stage: '', sector: '', district: '' });
  }

  /** Debounced district search → URL (first keystroke pushes, later ones replace). */
  onSearch(value: string): void {
    if (this.searchTimer) clearTimeout(this.searchTimer);
    this.searchTimer = setTimeout(() => this.list.setFilters({ q: value.trim() }, { replace: !!this.list.get('q') }), 250);
  }

  go(page: number): void {
    this.list.go(page);
    this.listTop()?.nativeElement.scrollIntoView?.({ block: 'start' });
  }

  stageLabel(stage: string): string {
    const labels: Record<string, string> = {
      status_not_published: 'Status not published',
      awaiting_details: 'Awaiting project details',
      site_identification: 'Site identification',
      approvals: 'Approvals',
      land_allotted: 'Land allotted',
      construction: 'Construction',
      operations: 'Operations',
      stalled: 'Stalled / blocked',
      withdrawn: 'Withdrawn',
    };
    return labels[stage] ?? stage.replaceAll('_', ' ');
  }

  stageBadge(stage: string): BadgeVariants['variant'] {
    if (stage === 'operations') return 'resolved';
    if (stage === 'stalled' || stage === 'withdrawn') return 'critical';
    if (stage === 'status_not_published' || stage === 'awaiting_details') return 'pending';
    return 'reported';
  }

  primaryParty(mou: InvestmentMou): string {
    return mou.parties.find((party) => party.isPrimary)?.name ?? mou.parties[0]?.name ?? this.i18n.t('Party not published');
  }

  districtNames(mou: InvestmentMou): string {
    return mou.districts.length
      ? mou.districts.map((d) => this.i18n.pick(d.name, d.nameLocal)).join(', ')
      : this.i18n.t('Statewide / not district-tagged');
  }

  number(value: number | null | undefined, digits = 0): string {
    if (value == null || !Number.isFinite(value)) return '—';
    return value.toLocaleString('en-IN', { maximumFractionDigits: digits });
  }

  compact(value: number | null | undefined): string {
    if (value == null || !Number.isFinite(value)) return '—';
    return new Intl.NumberFormat('en-IN', { notation: 'compact', maximumFractionDigits: 1 }).format(value);
  }

  crore(value: number | null | undefined): string {
    if (value == null || !Number.isFinite(value)) return this.i18n.t('Not published');
    if (value >= 100_000) return `₹${(value / 100_000).toFixed(2)}L Cr`;
    return `₹${this.number(value, value < 100 ? 1 : 0)} Cr`;
  }

  date(value?: string): string {
    if (!value) return this.i18n.t('Not published');
    return new Intl.DateTimeFormat('en-IN', { dateStyle: 'medium', timeZone: 'Asia/Kolkata' }).format(new Date(value));
  }
}
