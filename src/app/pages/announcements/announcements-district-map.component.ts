import { ChangeDetectionStrategy, Component, OnInit, computed, effect, inject, signal } from '@angular/core';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import {
  LucideArrowUpRight,
  LucideBookOpen,
  LucideClipboardList,
  LucideInfo,
  LucideLayers3,
  LucideMap,
  LucideTriangleAlert,
  LucideWalletCards,
} from '@lucide/angular';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmBreadcrumbImports } from '@spartan-ng/helm/breadcrumb';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { catchError, forkJoin, map, of, switchMap } from 'rxjs';
import { AnnouncementsService } from '../../core/announcements/announcements.service';
import { Commitment, DepartmentAnnouncements, GovernmentScorecard } from '../../core/announcements/announcements.models';
import { stageDef } from '../../core/announcements/delivery-stages';
import { BudgetAnnouncement, BudgetTransparency } from '../../core/budget/budget-transparency.models';
import { BudgetTransparencyService } from '../../core/budget/budget-transparency.service';
import { DistrictCard } from '../../core/districts/district.models';
import { DistrictsService } from '../../core/districts/districts.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { Scheme } from '../../core/schemes/scheme.models';
import { SchemeService } from '../../core/schemes/scheme.service';
import { DistrictChoroplethComponent } from '../../shared/portal-geo/district-choropleth.component';
import { AsyncComponent } from '../../ui/async.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PageComponent } from '../../ui/page.component';
import { SelectDirective } from '../../ui/select.directive';
import { StatTileComponent } from '../../ui/stat-tile.component';

type DistrictLayer = 'all' | 'commitment' | 'budget' | 'scheme';
type DistrictRecordType = Exclude<DistrictLayer, 'all'>;

interface DistrictMapRecord {
  key: string;
  type: DistrictRecordType;
  title: string;
  departmentName: string;
  status: string;
  sourceUrl?: string;
  districtSlugs: string[];
  mappingBasis: string;
  amount?: number;
  amountLabel?: string;
}

interface DistrictLedgerRow {
  district: DistrictCard;
  total: number;
  commitments: number;
  budget: number;
  schemes: number;
}

@Component({
  selector: 'app-announcements-district-map',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    RouterLink,
    DistrictChoroplethComponent,
    HlmBadge,
    HlmBreadcrumbImports,
    HlmButton,
    HlmCard,
    AsyncComponent,
    ListCardComponent,
    NoticeComponent,
    PageComponent,
    PageHeaderComponent,
    SelectDirective,
    StatTileComponent,
    LucideArrowUpRight,
    LucideMap,
  ],
  templateUrl: './announcements-district-map.component.html',
  styleUrl: './announcements-district-map.component.css',
})
export class AnnouncementsDistrictMapComponent implements OnInit {
  readonly i18n = inject(I18nService);
  /** Icon classes passed to patterns (`ui-stat-tile` / `ui-notice` `[icon]`). */
  readonly icons = {
    all: LucideLayers3, commitment: LucideClipboardList, budget: LucideWalletCards, scheme: LucideBookOpen,
    info: LucideInfo, alert: LucideTriangleAlert,
  };
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly announcementsService = inject(AnnouncementsService);
  private readonly budgetService = inject(BudgetTransparencyService);
  private readonly districtService = inject(DistrictsService);
  private readonly schemeService = inject(SchemeService);

  readonly loading = signal(true);
  readonly loadError = signal('');
  readonly warnings = signal<string[]>([]);
  readonly years = signal<string[]>([]);
  readonly selectedYear = signal('');
  readonly layer = signal<DistrictLayer>('all');
  readonly districts = signal<DistrictCard[]>([]);
  readonly scorecard = signal<GovernmentScorecard | null>(null);
  readonly departmentDetails = signal<DepartmentAnnouncements[]>([]);
  readonly transparency = signal<BudgetTransparency | null>(null);
  readonly schemes = signal<Scheme[]>([]);
  readonly selectedDistrictSlug = signal('');
  readonly showAllDistrictRecords = signal(false);

  readonly commitmentSourceCount = computed(() => this.departmentDetails()
    .reduce((total, department) => total + department.commitments.length, 0));
  readonly budgetSourceCount = computed(() => this.transparency()?.announcements.length ?? 0);
  readonly schemeSourceCount = computed(() => this.schemes().length);

  readonly commitmentRecords = computed<DistrictMapRecord[]>(() => {
    const districtsByID = new Map(this.districts().map((district) => [district.id, district]));
    return this.departmentDetails().flatMap((department) => department.commitments.flatMap((commitment) => {
      if (commitment.districtId == null) return [];
      const district = districtsByID.get(commitment.districtId);
      if (!district) return [];
      return [this.commitmentMapRecord(commitment, department.name, district.slug)];
    }));
  });

  readonly budgetRecords = computed<DistrictMapRecord[]>(() => (this.transparency()?.announcements ?? []).flatMap((item) => {
    const slugs = item.districtSlugs ?? (item.districtSlug ? [item.districtSlug] : []);
    if (!slugs.length) return [];
    const exactDistrictAmount = item.districtAllocation != null;
    const amount = exactDistrictAmount
      ? item.districtAllocation
      : (item.currentYearProvision ?? item.rbeAmount ?? item.totalProjectCost);
    return [{
      key: `budget:${item.registryId}`,
      type: 'budget' as const,
      title: item.title,
      departmentName: item.departmentName,
      status: this.budgetStatus(item),
      sourceUrl: item.sourceUrl,
      districtSlugs: slugs,
      mappingBasis: this.budgetMappingBasisLabel(item, slugs.length),
      amount,
      amountLabel: this.i18n.t(exactDistrictAmount ? 'Published district allocation' : 'Record value - no district split'),
    }];
  }));

  readonly schemeRecords = computed<DistrictMapRecord[]>(() => this.schemes().flatMap((scheme) => {
    const slugs = scheme.districtSlugs ?? [];
    if (!slugs.length) return [];
    return [{
      key: `scheme:${scheme.slug}`,
      type: 'scheme' as const,
      title: scheme.name,
      departmentName: scheme.departmentName,
      status: this.i18n.t('Major ongoing scheme'),
      sourceUrl: scheme.sourceUrl,
      districtSlugs: slugs,
      mappingBasis: this.i18n.t('Published scheme district metadata'),
      amount: scheme.allocation,
      amountLabel: this.schemeAmountLabel(scheme),
    }];
  }));

  readonly allMappedRecords = computed(() => [
    ...this.commitmentRecords(),
    ...this.budgetRecords(),
    ...this.schemeRecords(),
  ]);

  readonly activeRecords = computed(() => {
    const layer = this.layer();
    return layer === 'all' ? this.allMappedRecords() : this.allMappedRecords().filter((record) => record.type === layer);
  });

  readonly districtRows = computed<DistrictLedgerRow[]>(() => this.districts().map((district) => {
    const records = this.activeRecords().filter((record) => record.districtSlugs.includes(district.slug));
    return {
      district,
      total: records.length,
      commitments: records.filter((record) => record.type === 'commitment').length,
      budget: records.filter((record) => record.type === 'budget').length,
      schemes: records.filter((record) => record.type === 'scheme').length,
    };
  }));

  readonly rankedDistricts = computed(() => [...this.districtRows()]
    .sort((a, b) => b.total - a.total || a.district.name.localeCompare(b.district.name)));
  readonly mapMetrics = computed(() => this.districtRows().map((row) => ({
    lgdCode: String(row.district.lgdCode),
    value: row.total,
  })));
  readonly mappedDistrictCount = computed(() => this.districtRows().filter((row) => row.total > 0).length);
  readonly selectedDistrict = computed(() => this.districts()
    .find((district) => district.slug === this.selectedDistrictSlug()) ?? null);
  readonly selectedDistrictRow = computed(() => this.districtRows()
    .find((row) => row.district.slug === this.selectedDistrictSlug()) ?? null);
  readonly selectedDistrictRecords = computed(() => this.activeRecords()
    .filter((record) => record.districtSlugs.includes(this.selectedDistrictSlug()))
    .sort((a, b) => this.typeOrder(a.type) - this.typeOrder(b.type) || a.title.localeCompare(b.title)));
  readonly visibleDistrictRecords = computed(() => this.showAllDistrictRecords()
    ? this.selectedDistrictRecords()
    : this.selectedDistrictRecords().slice(0, 8));
  readonly hiddenDistrictRecordCount = computed(() => Math.max(0,
    this.selectedDistrictRecords().length - this.visibleDistrictRecords().length));
  readonly selectedLgdCode = computed(() => this.selectedDistrict()?.lgdCode ? String(this.selectedDistrict()!.lgdCode) : '');

  readonly mappedRecordCount = computed(() => this.activeRecords().length);
  readonly sourceRecordCount = computed(() => {
    if (this.layer() === 'commitment') return this.commitmentSourceCount();
    if (this.layer() === 'budget') return this.budgetSourceCount();
    if (this.layer() === 'scheme') return this.schemeSourceCount();
    return this.commitmentSourceCount() + this.budgetSourceCount() + this.schemeSourceCount();
  });
  readonly notDistrictMappedCount = computed(() => Math.max(0, this.sourceRecordCount() - this.mappedRecordCount()));
  readonly notDistrictMappedDetail = computed(() => {
    const parts: string[] = [];
    const layer = this.layer();
    const add = (label: string, source: number, mapped: number) => {
      const count = Math.max(0, source - mapped);
      if (count) parts.push(`${count} ${this.i18n.t(label)}`);
    };
    if (layer === 'all' || layer === 'commitment') add('commitments', this.commitmentSourceCount(), this.commitmentRecords().length);
    if (layer === 'all' || layer === 'budget') add('budget', this.budgetSourceCount(), this.budgetRecords().length);
    if (layer === 'all' || layer === 'scheme') add('schemes', this.schemeSourceCount(), this.schemeRecords().length);
    return parts.join(' · ') || this.i18n.t('none');
  });
  readonly allDistrictScopeRecordCount = computed(() => this.activeRecords()
    .filter((record) => record.districtSlugs.length === this.districts().length).length);

  readonly layerTitle = computed(() => {
    if (this.layer() === 'commitment') return 'District-assigned commitments';
    if (this.layer() === 'budget') return 'District-named budget announcements';
    if (this.layer() === 'scheme') return 'Scheme district metadata';
    return 'Combined district record coverage';
  });
  readonly layerDescription = computed(() => {
    if (this.layer() === 'commitment') return 'Only commitments with an authored district assignment are placed on the map.';
    if (this.layer() === 'budget') return 'Single- and multi-district source mappings are counted; pooled values are never divided between districts.';
    if (this.layer() === 'scheme') return 'The reviewed Citizen Budget table publishes no administrative district footprint, so its 35 schemes remain off the map instead of being inferred from their names.';
    return 'Each register keeps its own evidence and financial meaning. Combined counts are record references, never a combined rupee total.';
  });

  constructor() {
    effect(() => {
      const districts = this.districts();
      const current = this.selectedDistrictSlug();
      if (!districts.length || !current || districts.some((district) => district.slug === current)) return;
      this.selectedDistrictSlug.set('');
    });
  }

  ngOnInit(): void {
    const requestedLayer = this.route.snapshot.queryParamMap.get('layer');
    if (requestedLayer === 'commitment' || requestedLayer === 'budget' || requestedLayer === 'scheme' || requestedLayer === 'all') {
      this.layer.set(requestedLayer);
    }
    this.selectedDistrictSlug.set(this.route.snapshot.queryParamMap.get('district') ?? '');

    forkJoin({
      years: this.schemeService.years().pipe(catchError(() => of([] as string[]))),
      districts: this.districtService.list(),
    }).pipe(
      switchMap(({ years, districts }) => {
        this.districts.set(districts);
        const availableYears = years.length ? years : [this.currentFiscalYear()];
        this.years.set(availableYears);
        const requestedYear = this.route.snapshot.queryParamMap.get('year');
        const year = requestedYear && availableYears.includes(requestedYear)
          ? requestedYear
          : (availableYears.includes(this.currentFiscalYear()) ? this.currentFiscalYear() : availableYears[0]);
        this.selectedYear.set(year);
        return this.loadYear(year);
      }),
    ).subscribe({
      next: () => {
        if (!this.selectedDistrictSlug()) {
          this.selectedDistrictSlug.set(this.rankedDistricts()[0]?.district.slug ?? this.districts()[0]?.slug ?? '');
        }
        this.loading.set(false);
      },
      error: () => {
        this.loadError.set(this.i18n.t('District delivery data could not be loaded. Please try again.'));
        this.loading.set(false);
      },
    });
  }

  setLayer(layer: DistrictLayer): void {
    this.layer.set(layer);
    this.showAllDistrictRecords.set(false);
    const current = this.districtRows().find((row) => row.district.slug === this.selectedDistrictSlug());
    const best = this.rankedDistricts()[0];
    if ((!current || current.total === 0) && best?.total) this.selectedDistrictSlug.set(best.district.slug);
    this.router.navigate([], {
      relativeTo: this.route,
      queryParams: { layer: layer === 'all' ? null : layer, district: this.selectedDistrictSlug() || null },
      queryParamsHandling: 'merge',
      replaceUrl: true,
    });
  }

  onYearChange(year: string): void {
    this.selectedYear.set(year);
    this.loading.set(true);
    this.loadError.set('');
    this.router.navigate([], {
      relativeTo: this.route,
      queryParams: { year },
      queryParamsHandling: 'merge',
      replaceUrl: true,
    });
    this.loadYear(year).subscribe({
      next: () => this.loading.set(false),
      error: () => {
        this.loadError.set(this.i18n.t('District delivery data could not be loaded for this financial year.'));
        this.loading.set(false);
      },
    });
  }

  selectDistrict(slug: string): void {
    this.selectedDistrictSlug.set(slug);
    this.showAllDistrictRecords.set(false);
    this.router.navigate([], {
      relativeTo: this.route,
      queryParams: { district: slug || null },
      queryParamsHandling: 'merge',
      replaceUrl: true,
    });
  }

  onMapDistrict(event: { lgdCode: string }): void {
    const district = this.districts().find((item) => String(item.lgdCode) === event.lgdCode);
    if (district) this.selectDistrict(district.slug);
  }

  reload(): void {
    this.onYearChange(this.selectedYear());
  }

  recordBadge(type: DistrictRecordType): BadgeVariants['variant'] {
    if (type === 'budget') return 'reported';
    return type === 'commitment' ? 'brand' : 'civic';
  }

  toggleAllDistrictRecords(): void {
    this.showAllDistrictRecords.update((value) => !value);
  }

  recordTypeLabel(type: DistrictRecordType): string {
    if (type === 'budget') return 'Budget announcement';
    return type === 'commitment' ? 'Commitment' : 'Scheme';
  }

  formatCr(value: number | undefined): string {
    if (value == null) return this.i18n.t('Not stated');
    return `₹${Math.round(value).toLocaleString('en-IN')} cr`;
  }

  private loadYear(year: string) {
    this.warnings.set([]);
    return forkJoin({
      scorecard: this.announcementsService.scorecard().pipe(catchError(() => {
        this.warnings.update((items) => [...items, this.i18n.t('Commitments are temporarily unavailable.')]);
        return of(null);
      })),
      transparency: this.budgetService.transparency(year).pipe(catchError(() => {
        this.warnings.update((items) => [...items, this.i18n.t('Budget announcements are temporarily unavailable.')]);
        return of(null);
      })),
      schemes: this.schemeService.list(year).pipe(catchError(() => {
        this.warnings.update((items) => [...items, this.i18n.t('Schemes are temporarily unavailable.')]);
        return of([] as Scheme[]);
      })),
    }).pipe(
      switchMap(({ scorecard, transparency, schemes }) => {
        this.scorecard.set(scorecard);
        this.transparency.set(transparency);
        this.schemes.set(schemes);
        const departments = scorecard?.departments ?? [];
        if (!departments.length) return of([] as DepartmentAnnouncements[]);
        return forkJoin(departments.map((department) => this.announcementsService.department(department.slug).pipe(
          catchError(() => {
            this.warnings.update((items) => [...items, this.i18n.tf('{department} commitments could not be mapped.', { department: department.name })]);
            return of(null);
          }),
        ))).pipe(map((details) => details.filter((detail): detail is DepartmentAnnouncements => detail != null)));
      }),
      map((details) => {
        this.departmentDetails.set(details);
        return undefined;
      }),
    );
  }

  private commitmentMapRecord(commitment: Commitment, departmentName: string, districtSlug: string): DistrictMapRecord {
    return {
      key: `commitment:${commitment.id}`,
      type: 'commitment',
      title: commitment.title,
      departmentName,
      status: this.commitmentStatus(commitment.status),
      sourceUrl: commitment.sourceUrl,
      districtSlugs: [districtSlug],
      mappingBasis: this.i18n.t('Authored district assignment in commitment register'),
    };
  }

  private commitmentStatus(status: string): string {
    if (status === 'achieved') return this.i18n.t('Evidence-backed achieved');
    if (status === 'in_progress') return this.i18n.t('In progress');
    if (status === 'stalled') return this.i18n.t('Stalled');
    if (status === 'dropped') return this.i18n.t('Dropped');
    return this.i18n.t('Commitment');
  }

  /** Delivery stage (announced → funded from the speech; further only with an official document). */
  private budgetStatus(item: BudgetAnnouncement): string {
    const s = stageDef(item.stage ?? (item.currentYearProvision != null ? 'funded' : 'announced'));
    return this.i18n.lang() === 'ta' ? s.labelTa : s.label;
  }

  private schemeAmountLabel(scheme: Scheme): string {
    if (scheme.amountType === 'estimated_cost') return scheme.amountNote || this.i18n.t('Estimated cost');
    if (scheme.amountType === 'total_cost') return scheme.amountNote || this.i18n.t('Total cost');
    return this.i18n.tf('{year} allocation', { year: scheme.fiscalYear });
  }

  private budgetMappingBasisLabel(item: BudgetAnnouncement, districtCount: number): string {
    const t = (k: string) => this.i18n.t(k);
    const labels: Record<string, string> = {
      explicit_all_districts: t('Source explicitly covers all 38 district institutions'),
      explicit_districts: this.i18n.tf('{n} districts explicitly named in the source', { n: districtCount }),
      named_route_endpoints: t('Transmission-route endpoints named in the source'),
      named_city: t('City named in the source; mapped for discovery'),
      named_place: t('Project place named in the source; mapped for discovery'),
      named_places: t('Project places named in the source; mapped for discovery'),
      resolved_named_place: t('Named place resolved to its district for discovery'),
      resolved_named_places: t('Named places resolved to districts for discovery'),
    };
    return labels[item.districtMappingBasis] ?? item.districtMappingNote ?? t('Reviewed geographic reference');
  }

  private typeOrder(type: DistrictRecordType): number {
    return type === 'commitment' ? 0 : type === 'budget' ? 1 : 2;
  }

  private currentFiscalYear(): string {
    const now = new Date();
    const start = now.getMonth() >= 3 ? now.getFullYear() : now.getFullYear() - 1;
    return `${start}-${String(start + 1).slice(-2)}`;
  }
}
