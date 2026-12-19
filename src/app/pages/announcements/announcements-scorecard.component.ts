import { Component, DestroyRef, ElementRef, OnInit, computed, inject, signal, viewChild, ChangeDetectionStrategy } from '@angular/core';
import { takeUntilDestroyed, toObservable } from '@angular/core/rxjs-interop';
import { NgTemplateOutlet } from '@angular/common';
import { RouterLink } from '@angular/router';
import {
  LucideArrowUpRight,
  LucideCircleCheck,
  LucideLink2,
  LucideMap,
  LucideSearch,
  LucideTriangleAlert,
} from '@lucide/angular';
import { HlmAccordionImports } from '@spartan-ng/helm/accordion';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmCollapsibleImports } from '@spartan-ng/helm/collapsible';
import { catchError, distinctUntilChanged, filter, forkJoin, map, of, switchMap, tap } from 'rxjs';
import { AnnouncementsService } from '../../core/announcements/announcements.service';
import {
  Commitment,
  DeliveryRecordRelationship,
  DeliveryRecordType,
  GovernmentScorecard,
} from '../../core/announcements/announcements.models';
import { BudgetAnnouncement, BudgetTransparency } from '../../core/budget/budget-transparency.models';
import { BudgetTransparencyService } from '../../core/budget/budget-transparency.service';
import { Scheme } from '../../core/schemes/scheme.models';
import { SchemeService } from '../../core/schemes/scheme.service';
import { AsyncComponent } from '../../ui/async.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { InputDirective } from '../../ui/input.directive';
import { ListCardComponent } from '../../ui/list-card.component';
import { pageSlice, urlListState, type PageSlice } from '../../ui/list-query';
import { NoticeComponent } from '../../ui/notice.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { TabNavComponent, type UiTab } from '../../ui/dashboard/tab-nav.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { PagerComponent } from '../../ui/pager.component';
import { SelectDirective } from '../../ui/select.directive';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { CommitmentsOverviewComponent, CommitmentsPledgesComponent } from './commitments-sections.component';
import { COMMITMENTS_TA } from './commitments.i18n';
import { DELIVERY_STAGES, stageDef } from '../../core/announcements/delivery-stages';
import { CommitmentReviewService, type CommitmentWatchSource } from '../../core/announcements/commitment-review.service';

type TrackerType = 'overview' | 'commitment' | 'budget' | 'scheme' | 'sources';
type RelationshipFilter = 'all' | 'funding' | 'high' | 'overlap';

interface DepartmentOption {
  slug: string;
  name: string;
}

const TYPES: readonly TrackerType[] = ['overview', 'commitment', 'budget', 'scheme', 'sources'];
const PAGE_SIZES = [12, 24, 48] as const;

/**
 * Commitments & delivery (`/announcements`): what was pledged and each official
 * step since (delivery stages backed by dated government documents, never a
 * grade), plus the budget-announcement and scheme registers.
 *
 * Tabs (`type`): Overview (default) · Pledges (`commitment`) · Budget ·
 * Schemes · How we track (`sources`). The whole view lives in the query string
 * (`urlListState`): `type`, `stage`, `department`, `district`, `q`, `facet`,
 * `link`, `year` and `page`/`size`. Old links keep working: `/sectors`,
 * `/progress` and `/government/promises` land on `?type=commitment`,
 * `/budget/announcements` on `?type=budget`, `/schemes` on `?type=scheme`,
 * `/announcements/:slug` on `?department=:slug` (the Pledges tab), and the
 * retired `?type=all` (linked view) on the Overview.
 */
@Component({
  selector: 'app-announcements',
  imports: [
    NgTemplateOutlet,
    RouterLink,
    HlmAccordionImports,
    HlmBadge,
    HlmButton,
    HlmCard,
    HlmCollapsibleImports,
    AsyncComponent,
    DashboardPageComponent,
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
    TabNavComponent,
    CommitmentsOverviewComponent,
    CommitmentsPledgesComponent,
    LucideArrowUpRight,
    LucideCircleCheck,
    LucideLink2,
    LucideMap,
    LucideSearch,
  ],
  templateUrl: './announcements-scorecard.component.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrl: './announcements-scorecard.component.css',
})
export class AnnouncementsScorecardComponent implements OnInit {
  readonly i18n = injectDashboardI18n();
  private readonly announcementsService = inject(AnnouncementsService);
  private readonly budgetService = inject(BudgetTransparencyService);
  private readonly schemeService = inject(SchemeService);
  private readonly review = inject(CommitmentReviewService);
  private readonly destroyRef = inject(DestroyRef);

  readonly icons = { alert: LucideTriangleAlert };
  readonly stageDefs = DELIVERY_STAGES;

  /** URL state: ?type=&stage=&department=&district=&q=&facet=&link=&year=&page=&size= (defaults omitted). */
  readonly list = urlListState(
    { type: 'overview', stage: '', department: '', district: '', q: '', facet: 'all', link: 'all', year: '' },
    { pageSize: PAGE_SIZES[0], pageSizes: PAGE_SIZES },
  );
  readonly pageSizes = PAGE_SIZES;

  private readonly listTop = viewChild<ElementRef<HTMLElement>>('listTop');
  private searchTimer: ReturnType<typeof setTimeout> | null = null;

  readonly loading = signal(true);
  readonly warnings = signal<string[]>([]);
  readonly scorecard = signal<GovernmentScorecard | null>(null);
  readonly commitments = signal<Commitment[]>([]);
  readonly watchSources = signal<CommitmentWatchSource[]>([]);
  readonly transparency = signal<BudgetTransparency | null>(null);
  readonly schemes = signal<Scheme[]>([]);
  readonly relationships = signal<DeliveryRecordRelationship[]>([]);
  readonly years = signal<string[]>([]);

  /** The tab: `?type=`; a bare `?department=` (old /announcements/:slug links) opens Pledges. */
  readonly typeFilter = computed<TrackerType>(() => {
    const t = this.list.get('type') as TrackerType;
    if (TYPES.includes(t) && !(t === 'overview' && this.list.get('department'))) return t;
    return this.list.get('department') ? 'commitment' : 'overview';
  });
  readonly stageFilter = computed(() => this.list.get('stage'));
  readonly departmentFilter = computed(() => this.list.get('department'));
  readonly districtFilter = computed(() => this.list.get('district'));
  readonly query = computed(() => this.list.get('q'));
  readonly recordFacet = computed(() => this.list.get('facet'));
  readonly relationshipFilter = computed(() => this.list.get('link') as RelationshipFilter);

  /** The requested `?year=` when it is a published year, else the current FY (or the first available). */
  readonly selectedYear = computed(() => {
    const available = this.years();
    if (!available.length) return '';
    const requested = this.list.get('year');
    if (requested && available.includes(requested)) return requested;
    const current = this.currentFiscalYear();
    return available.includes(current) ? current : available[0];
  });

  readonly typeTabs = computed(() => [
    { key: 'overview' as const, label: this.i18n.t('Overview'), count: null, hint: this.i18n.t('Where every pledge stands') },
    { key: 'commitment' as const, label: this.i18n.t('Pledges'), count: this.commitments().length, hint: this.i18n.t('Each pledge and its official steps') },
    { key: 'budget' as const, label: this.i18n.tf('Budget {year}', { year: this.selectedYear() }), count: this.budgetAnnouncements().length, hint: this.i18n.t('Announcements in the budget speech') },
    { key: 'scheme' as const, label: this.i18n.t('Schemes'), count: this.schemes().length, hint: this.i18n.t('Major ongoing schemes') },
    { key: 'sources' as const, label: this.i18n.t('How we track'), count: null, hint: this.i18n.t('Sources, method and links') },
  ]);

  /** The tabs for `ui-tab-nav`, with counts (hidden while loading). */
  readonly tabNav = computed<UiTab[]>(() => this.typeTabs().map((t) => ({
    key: t.key, label: t.label, hint: t.hint, queryParams: this.typeParams(t.key), count: this.loading() || t.count === null ? null : t.count,
  })));

  readonly budgetAnnouncements = computed(() => this.transparency()?.announcements ?? []);
  readonly audit = computed(() => this.transparency()?.summary ?? null);

  readonly departmentOptions = computed((): DepartmentOption[] => {
    const names = new Map<string, string>();
    for (const department of this.scorecard()?.departments ?? []) names.set(department.slug, department.name);
    for (const item of this.budgetAnnouncements()) names.set(item.departmentSlug, item.departmentName);
    for (const scheme of this.schemes()) names.set(scheme.departmentSlug, scheme.departmentName);
    return [...names].map(([slug, name]) => ({ slug, name })).sort((a, b) => a.name.localeCompare(b.name));
  });

  readonly activeDepartmentOptions = computed((): DepartmentOption[] => {
    const type = this.typeFilter();
    const slugs = new Set<string>();
    if (type === 'budget') {
      for (const item of this.budgetAnnouncements()) slugs.add(item.departmentSlug);
    } else if (type === 'scheme') {
      for (const item of this.schemes()) slugs.add(item.departmentSlug);
    } else {
      return this.departmentOptions();
    }
    return this.departmentOptions().filter((item) => slugs.has(item.slug));
  });

  readonly districts = computed(() => [
    ...new Set(this.budgetAnnouncements().flatMap((item) => item.districtSlugs ?? (item.districtSlug ? [item.districtSlug] : []))),
  ].sort());

  readonly baseFilteredBudget = computed(() => {
    const q = this.query().trim().toLowerCase();
    const department = this.departmentFilter();
    const district = this.districtFilter();
    return this.budgetAnnouncements().filter((item) => {
      const districtSlugs = item.districtSlugs ?? (item.districtSlug ? [item.districtSlug] : []);
      const haystack = `${item.registryId} ${item.title} ${item.departmentName} ${item.targetScope} ${item.geography} ${item.trackingFields}`.toLowerCase();
      return (!department || item.departmentSlug === department)
        && (!district || districtSlugs.includes(district))
        && (!q || haystack.includes(q));
    });
  });

  readonly filteredBudget = computed(() => {
    const records = this.baseFilteredBudget();
    const facet = this.recordFacet();
    if (facet === 'provision') return records.filter((item) => item.currentYearProvision != null);
    if (facet === 'district') return records.filter((item) => (item.districtSlugs?.length ?? 0) > 0 || !!item.districtSlug);
    if (facet === 'linked') return records.filter((item) => this.relationshipCount('budget_announcement', item.registryId) > 0);
    if (facet === 'steps') return records.filter((item) => (item.evidence?.length ?? 0) > 0);
    return records;
  });

  readonly baseFilteredSchemes = computed(() => {
    if (this.districtFilter()) return [];
    const q = this.query().trim().toLowerCase();
    const department = this.departmentFilter();
    return this.schemes().filter((item) => {
      const haystack = `${item.name} ${item.departmentName} ${item.sector} ${item.category} ${item.description}`.toLowerCase();
      return (!department || item.departmentSlug === department) && (!q || haystack.includes(q));
    });
  });

  readonly filteredSchemes = computed(() => {
    const records = this.baseFilteredSchemes();
    const facet = this.recordFacet();
    if (facet === 'annual') return records.filter((item) => !item.amountType || item.amountType === 'annual_allocation');
    if (facet === 'qualified') return records.filter((item) => item.amountType === 'estimated_cost' || item.amountType === 'total_cost');
    if (facet === 'district') return records.filter((item) => (item.districtSlugs?.length ?? 0) > 0);
    if (facet === 'linked') return records.filter((item) => this.relationshipCount('scheme', item.slug) > 0);
    return records;
  });

  readonly schemeAllocation = computed(() => this.filteredSchemes()
    .filter((item) => !item.amountType || item.amountType === 'annual_allocation')
    .reduce((total, item) => total + item.allocation, 0));
  readonly nonAnnualSchemeAmountCount = computed(() => this.filteredSchemes()
    .filter((item) => item.amountType === 'estimated_cost' || item.amountType === 'total_cost').length);
  readonly currentYearProvisionCount = computed(() => this.filteredBudget().filter((item) => item.currentYearProvision != null).length);
  readonly districtBudgetCount = computed(() => this.filteredBudget().filter((item) =>
    (item.districtSlugs?.length ?? 0) > 0 || !!item.districtSlug,
  ).length);

  /** Quick-view chips (counts over the search/department/district-filtered register). */
  readonly facetChips = computed<FilterChipOption[]>(() => {
    if (this.typeFilter() === 'budget') {
      const base = this.baseFilteredBudget();
      return [
        { value: 'all', label: this.i18n.t('All'), count: base.length },
        { value: 'provision', label: this.i18n.t('Money this year'), count: base.filter((i) => i.currentYearProvision != null).length },
        { value: 'district', label: this.i18n.t('Names a district'), count: base.filter((i) => (i.districtSlugs?.length ?? 0) > 0 || !!i.districtSlug).length },
        { value: 'steps', label: this.i18n.t('Official step after the speech'), count: base.filter((i) => (i.evidence?.length ?? 0) > 0).length },
        { value: 'linked', label: this.i18n.t('Linked to a pledge or scheme'), count: base.filter((i) => this.relationshipCount('budget_announcement', i.registryId) > 0).length },
      ];
    }
    const base = this.baseFilteredSchemes();
    return [
      { value: 'all', label: this.i18n.t('All'), count: base.length },
      { value: 'annual', label: this.i18n.t('Annual allocations'), count: base.filter((i) => !i.amountType || i.amountType === 'annual_allocation').length },
      { value: 'qualified', label: this.i18n.t('Estimated / total cost'), count: base.filter((i) => i.amountType === 'estimated_cost' || i.amountType === 'total_cost').length },
      { value: 'district', label: this.i18n.t('District-referenced'), count: base.filter((i) => (i.districtSlugs?.length ?? 0) > 0).length },
      { value: 'linked', label: this.i18n.t('Linked to a pledge or budget item'), count: base.filter((i) => this.relationshipCount('scheme', i.slug) > 0).length },
    ];
  });

  readonly fundingRelationshipCount = computed(() => this.relationships().filter((item) => item.relationshipType === 'funds').length);
  readonly highConfidenceRelationshipCount = computed(() => this.relationships().filter((item) => item.confidence === 'high').length);
  readonly overlapRelationshipCount = computed(() => this.relationships().filter((item) => item.relationshipType !== 'funds').length);
  readonly relationshipChips = computed<FilterChipOption[]>(() => [
    { value: 'all', label: this.i18n.t('All links'), count: this.relationships().length },
    { value: 'funding', label: this.i18n.t('Funding matches'), count: this.fundingRelationshipCount() },
    { value: 'high', label: this.i18n.t('High confidence'), count: this.highConfidenceRelationshipCount() },
    { value: 'overlap', label: this.i18n.t('Policy overlap'), count: this.overlapRelationshipCount() },
  ]);
  readonly filteredRelationships = computed(() => {
    const f = this.relationshipFilter();
    if (f === 'funding') return this.relationships().filter((item) => item.relationshipType === 'funds');
    if (f === 'high') return this.relationships().filter((item) => item.confidence === 'high');
    if (f === 'overlap') return this.relationships().filter((item) => item.relationshipType !== 'funds');
    return this.relationships();
  });
  // ── Paging: one `page` param, applied to the list the active register shows ──
  readonly relView = computed(() => pageSlice(this.filteredRelationships(), this.list.page(), this.list.pageSize()));
  readonly budgetView = computed(() => pageSlice(this.filteredBudget(), this.list.page(), this.list.pageSize()));
  readonly schemeView = computed(() => pageSlice(this.filteredSchemes(), this.list.page(), this.list.pageSize()));

  readonly showBudget = computed(() => this.typeFilter() === 'budget');
  readonly showSchemes = computed(() => this.typeFilter() === 'scheme');
  readonly hasFilters = computed(() => !!(this.query() || this.departmentFilter() || this.districtFilter()));
  readonly hasVisibleRecords = computed(() =>
    (this.showBudget() && this.filteredBudget().length > 0)
    || (this.showSchemes() && this.filteredSchemes().length > 0),
  );

  readonly countText = computed(() => {
    const type = this.typeFilter();
    if (type === 'budget') return this.i18n.tf('{n} announcements in view', { n: this.filteredBudget().length });
    return this.i18n.tf('{n} schemes in view', { n: this.filteredSchemes().length });
  });

  constructor() {
    this.i18n.extend(COMMITMENTS_TA);
    this.destroyRef.onDestroy(() => { if (this.searchTimer) clearTimeout(this.searchTimer); });

    // Load the four registers whenever the resolved financial year changes
    // (first load, the FY select, Back/Forward across ?year=).
    toObservable(this.selectedYear).pipe(
      filter(Boolean),
      distinctUntilChanged(),
      tap(() => this.loading.set(true)),
      switchMap((year) => this.loadSources(year)),
      takeUntilDestroyed(),
    ).subscribe(() => this.loading.set(false));

  }

  ngOnInit(): void {
    this.review.watchSources().pipe(catchError(() => of([] as CommitmentWatchSource[]))).subscribe((s) => this.watchSources.set(s));
    this.schemeService.years().pipe(catchError(() => of([] as string[]))).subscribe((years) => {
      this.years.set(years.length ? years : [this.currentFiscalYear()]);
    });
  }

  /** Query params of a register tab (a link: crawlable, Back/Forward-friendly). */
  typeParams(type: TrackerType): Record<string, string | null> {
    return {
      type: type === 'overview' ? null : type,
      stage: type === 'commitment' ? this.stageFilter() || null : null,
      department: type === 'overview' || type === 'sources' ? null : this.departmentFilter() || null,
      q: null,
      facet: null,
      link: null,
      page: null,
      district: type === 'budget' ? this.districtFilter() || null : null,
    };
  }

  onYearChange(year: string): void {
    this.list.setFilters({ year, facet: 'all', link: 'all' });
  }

  setRelationshipFilter(value: string): void {
    this.list.setFilters({ link: value === this.relationshipFilter() && value !== 'all' ? 'all' : value });
  }

  setRecordFacet(value: string): void {
    this.list.setFilters({ facet: value === this.recordFacet() && value !== 'all' ? 'all' : value });
  }

  /** Debounced search → URL (the first keystroke pushes a history entry, later ones replace it). */
  onSearch(value: string): void {
    if (this.searchTimer) clearTimeout(this.searchTimer);
    this.searchTimer = setTimeout(() => this.list.setFilters({ q: value.trim() }, { replace: !!this.query() }), 250);
  }

  setDepartmentFilter(slug: string): void {
    this.list.setFilters({ department: slug });
  }

  /** Overview → Pledges, optionally filtered to one stage. */
  openStage(stage: string): void {
    this.list.setFilters({ type: 'commitment', stage, department: '', q: '' });
  }

  openTab(type: string): void {
    this.list.setFilters({ type, stage: '', q: '', facet: 'all' });
  }

  setStage(stage: string): void {
    this.list.setFilters({ stage });
  }

  setDistrictFilter(slug: string): void {
    this.list.setFilters({ district: slug });
  }

  clearFilters(): void {
    if (this.searchTimer) clearTimeout(this.searchTimer);
    this.list.setFilters({ q: '', department: '', district: '', facet: 'all' });
  }

  selectDepartment(slug: string): void {
    this.list.setFilters({ department: slug, q: '' });
  }

  go(page: number): void {
    this.list.go(page);
    this.listTop()?.nativeElement.scrollIntoView?.({ block: 'start' });
  }

  hasPager(view: PageSlice<unknown>): boolean {
    return view.pageCount > 1 || this.list.pageSize() !== PAGE_SIZES[0];
  }

  searchPlaceholder(): string {
    if (this.typeFilter() === 'budget') return 'Search titles, targets or places…';
    return 'Search schemes or sectors…';
  }

  formatCr(value: number | null | undefined): string {
    if (value == null) return this.i18n.t('Not stated');
    if (Math.abs(value) >= 100000) return `₹${(value / 100000).toFixed(2)} L cr`;
    return `₹${Math.round(value).toLocaleString('en-IN')} cr`;
  }

  reportedAmount(item: BudgetAnnouncement): number | undefined {
    return item.rbeAmount ?? item.totalProjectCost;
  }

  geographyLabel(item: BudgetAnnouncement): string {
    const t = this.i18n;
    const districts = item.districtSlugs ?? (item.districtSlug ? [item.districtSlug] : []);
    const n = districts.length;
    if (item.districtAllocation != null) return t.tf('{district} · published district allocation', { district: this.districtLabel(districts[0] ?? item.districtSlug ?? '') });
    if (item.districtMappingBasis === 'explicit_all_districts') return t.t('38 district institutions · one pooled statewide amount');
    if (item.districtMappingBasis === 'explicit_districts') return t.tf('{n} districts explicitly named · pooled amount', { n });
    if (item.districtMappingBasis === 'named_route_endpoints') return t.tf('{n} route endpoints · whole-project value', { n });
    if (item.districtMappingBasis === 'resolved_named_places' || item.districtMappingBasis === 'resolved_named_place') {
      return t.tf(n === 1 ? '{n} place resolved to district · pooled value' : '{n} places resolved to district · pooled value', { n });
    }
    if (item.districtMappingBasis === 'named_city' || item.districtMappingBasis === 'named_place' || item.districtMappingBasis === 'named_places') {
      return t.tf('{places} · named-place reference', { places: districts.map((slug) => this.districtLabel(slug)).join(', ') });
    }
    if (item.geographyScope === 'statewide') return t.t('Statewide · no district split');
    return t.tf('{geography} · no district split', { geography: item.geography || t.t('Shared / multi-district') });
  }

  districtLabel(slug: string): string {
    return slug.split('-').map((part) => part.charAt(0).toUpperCase() + part.slice(1)).join(' ');
  }

  schemeStatusLabel(status: string): string {
    return status === 'new' ? 'New programme' : 'Major ongoing scheme';
  }

  schemeAmountLabel(scheme: Scheme): string {
    if (scheme.amountType === 'estimated_cost') return scheme.amountNote || this.i18n.t('Estimated cost');
    if (scheme.amountType === 'total_cost') return scheme.amountNote || this.i18n.t('Total cost');
    return this.i18n.t('2026-27 allocation');
  }

  recordTypeLabel(type: DeliveryRecordType): string {
    if (type === 'budget_announcement') return 'Budget announcement';
    return type === 'commitment' ? 'Commitment' : 'Scheme';
  }

  recordTypeBadge(type: DeliveryRecordType): BadgeVariants['variant'] {
    if (type === 'budget_announcement') return 'reported';
    return type === 'commitment' ? 'brand' : 'civic';
  }

  relationshipTypeLabel(type: DeliveryRecordRelationship['relationshipType']): string {
    const labels: Record<DeliveryRecordRelationship['relationshipType'], string> = {
      funds: 'funds',
      implements: 'implements',
      continues: 'continues',
      supersedes: 'supersedes',
      related: 'is related to',
    };
    return labels[type];
  }

  relationshipRecordLabel(relationship: DeliveryRecordRelationship, endpoint: 'source' | 'target'): string {
    const type = endpoint === 'source' ? relationship.sourceType : relationship.targetType;
    const id = endpoint === 'source' ? relationship.sourceId : relationship.targetId;
    const apiLabel = endpoint === 'source' ? relationship.sourceLabel : relationship.targetLabel;
    if (apiLabel) return apiLabel;
    if (type === 'budget_announcement') {
      const item = this.budgetAnnouncements().find((record) => record.registryId === id);
      return item ? `${item.registryId} · ${item.title}` : id;
    }
    if (type === 'scheme') {
      return this.schemes().find((record) => record.slug === id)?.name ?? id;
    }
    return this.i18n.tf('Commitment #{id}', { id });
  }

  relationshipCount(type: DeliveryRecordType, id: string | number): number {
    const recordID = String(id);
    return this.relationships().filter((relationship) =>
      (relationship.sourceType === type && relationship.sourceId === recordID)
      || (relationship.targetType === type && relationship.targetId === recordID),
    ).length;
  }

  linkCountLabel(n: number): string {
    return this.i18n.tf(n === 1 ? '{n} reviewed link' : '{n} reviewed links', { n });
  }

  /** The records linked to one record (the other end of each reviewed link). */
  links(type: DeliveryRecordType, id: string | number): { type: DeliveryRecordType; label: string }[] {
    const recordID = String(id);
    return this.relationships().flatMap((r) => {
      if (r.sourceType === type && r.sourceId === recordID) return [{ type: r.targetType, label: this.relationshipRecordLabel(r, 'target') }];
      if (r.targetType === type && r.targetId === recordID) return [{ type: r.sourceType, label: this.relationshipRecordLabel(r, 'source') }];
      return [];
    });
  }

  linkPrefix(type: DeliveryRecordType): string {
    if (type === 'commitment') return this.i18n.t('Pledge');
    return type === 'scheme' ? this.i18n.t('Scheme') : this.i18n.t('Budget');
  }

  /** One plain amount per budget record: this year's money if stated, else the reported total. */
  budgetAmount(item: BudgetAnnouncement): { value: string; label: string } {
    if (item.currentYearProvision != null) return { value: this.formatCr(item.currentYearProvision), label: this.i18n.t("in this year's budget") };
    const reported = this.reportedAmount(item);
    if (reported != null) return { value: this.formatCr(reported), label: this.amountTypeLabel(item.amountType) };
    return { value: this.i18n.t('Not stated'), label: this.i18n.t('no amount in the speech') };
  }

  /** Plain words for the budget register's amount types. */
  amountTypeLabel(type: string): string {
    const t = this.i18n;
    if (type.includes('estimated') || type.includes('project_cost') || type.includes('five_year')) return t.t('estimated total cost');
    if (type.includes('programme') || type.includes('parent_total') || type.includes('package') || type.includes('envelope')) return t.t('total for the programme');
    if (type.includes('union') || type.includes('funding_sought')) return t.t('central funding sought');
    if (type.includes('csr')) return t.t('target from company (CSR) funds');
    if (type.includes('equity') || type.includes('initial')) return t.t('initial amount');
    if (type.includes('waiver')) return t.t('amount waived');
    if (type.includes('subsidy') || type.includes('credit')) return t.t('subsidy limit and credit target');
    if (type.includes('cross_cutting')) return t.t('across several departments');
    if (type.includes('phased')) return t.t('total over several years');
    if (type.startsWith('current_year')) return t.t("in this year's budget");
    return t.t('amount stated in the speech');
  }

  /** A budget record's delivery stage (server-derived; older payloads fall back to the speech). */
  budgetStage(item: BudgetAnnouncement): { key: string; label: string; color: string } {
    const key = item.stage ?? (item.currentYearProvision != null ? 'funded' : 'announced');
    const s = stageDef(key);
    return { key, label: this.i18n.lang() === 'ta' ? s.labelTa : s.label, color: s.color };
  }

  stageLabel(key: string): string {
    const s = stageDef(key);
    return this.i18n.lang() === 'ta' ? s.labelTa : s.label;
  }

  fmtDay(iso: string): string {
    return new Intl.DateTimeFormat(this.i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' }).format(new Date(`${iso}T00:00:00Z`));
  }

  /** All budget announcements with an official step after the speech (Overview). */
  readonly budgetStepTotal = computed(() => this.budgetAnnouncements().filter((i) => (i.evidence?.length ?? 0) > 0).length);

  /** Budget announcements past the speech (an official order, launch or delivery figures). */
  readonly budgetWithOfficialStep = computed(() => this.filteredBudget().filter((i) => (i.evidence?.length ?? 0) > 0).length);

  private loadSources(year: string) {
    this.warnings.set([]);
    return forkJoin({
      scorecard: this.announcementsService.scorecard().pipe(catchError(() => of(null))),
      commitments: this.announcementsService.commitments().pipe(catchError(() => {
        this.warnings.update((items) => [...items, 'Pledges are temporarily unavailable.']);
        return of([] as Commitment[]);
      })),
      transparency: this.budgetService.transparency(year).pipe(catchError(() => {
        this.warnings.update((items) => [...items, 'Budget announcement registry is temporarily unavailable.']);
        return of(null);
      })),
      schemes: this.schemeService.list(year).pipe(catchError(() => {
        this.warnings.update((items) => [...items, 'Scheme register is temporarily unavailable.']);
        return of([] as Scheme[]);
      })),
      relationships: this.announcementsService.relationships(year).pipe(catchError(() => {
        this.warnings.update((items) => [...items, 'Cross-register relationships are temporarily unavailable.']);
        return of([] as DeliveryRecordRelationship[]);
      })),
    }).pipe(map(({ scorecard, commitments, transparency, schemes, relationships }) => {
      this.scorecard.set(scorecard);
      this.commitments.set(commitments);
      this.transparency.set(transparency);
      this.schemes.set(schemes);
      this.relationships.set(relationships);
    }));
  }

  checkedWhen(iso?: string): string {
    if (!iso) return this.i18n.t('not checked yet');
    return new Intl.DateTimeFormat(this.i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN', { day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit', timeZone: 'Asia/Kolkata' }).format(new Date(iso));
  }

  private currentFiscalYear(): string {
    const now = new Date();
    const start = now.getMonth() >= 3 ? now.getFullYear() : now.getFullYear() - 1;
    return `${start}-${String(start + 1).slice(-2)}`;
  }
}
