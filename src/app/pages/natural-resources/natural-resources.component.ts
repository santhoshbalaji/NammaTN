import { Component, DestroyRef, ElementRef, OnInit, PLATFORM_ID, computed, inject, signal, viewChild, ChangeDetectionStrategy } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';
import { Router, RouterLink } from '@angular/router';
import { LucideFilter, LucideLocateFixed, LucideMapPin, LucideSearch, LucideShieldAlert, LucideTriangleAlert } from '@lucide/angular';
import { AuthService } from '../../core/auth/auth.service';
import { PortalAssetsService, MineralAssetPoint } from '../../core/portal/portal-assets.service';
import { MineralAssetKind, MineralAssetStatus, MineralType } from '../../core/mineral-assets/mineral-asset.models';
import { MineralMapComponent } from './mineral-map.component';
import { DepartmentService } from '../../core/departments/department.service';
import { Department, DepartmentAsset } from '../../core/departments/department.models';
import { AISOfficerService } from '../../core/ais-officers/ais-officer.service';
import { OfficerAssignment } from '../../core/ais-officers/officer-assignment.models';
import { OrgTreeComponent } from '../../shared/org-tree/org-tree.component';
import { BudgetService } from '../../core/budget/budget.service';
import { DepartmentBudget } from '../../core/budget/budget.models';
import { SchemeService } from '../../core/schemes/scheme.service';
import { Scheme } from '../../core/schemes/scheme.models';
import { IssueService } from '../../core/issues/issue.service';
import { DistrictIssueCount, Issue, displayStatusMeta } from '../../core/issues/issue.models';
import { SkeletonComponent } from '../../ui/skeleton.component';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmToggle } from '@spartan-ng/helm/toggle';
import { IssueStatusBadgeComponent } from '../../shared/issues/issue-status-badge.component';
import { AsyncComponent } from '../../ui/async.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { FilterTagComponent } from '../../ui/filter-tag.component';
import { InputDirective } from '../../ui/input.directive';
import { matchesQuery, pageSlice, urlListState } from '../../ui/list-query';
import { MapPageComponent } from '../../ui/map-page.component';
import { RankPanelComponent, type RankRow } from '../../ui/rank-panel.component';
import { SelectDirective } from '../../ui/select.directive';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PagerComponent } from '../../ui/pager.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { injectMapI18n } from '../../ui/map/map.i18n';

/** Canonical owning department for this page (X1 interlink + N2 registry). */
const DEPT_SLUG = 'natural-resources';

type KindFilter = 'all' | MineralAssetKind;
type StatusFilter = 'all' | 'active' | 'expired' | 'suspended';

/**
 * Public /natural-resources transparency page (N3) — modelled exactly on
 * /water-resources (docs/nrd-hrm-departmental-portals.md §4.1). Composes six
 * already-shipped public reads into one civic page: the curated mineral-asset
 * registry (N2) + the X1 interlink (regulated water bodies), department
 * financials, schemes, the org tree, and the public grievance feed. No new
 * backend — every call below hits an endpoint that already exists.
 */
@Component({
  selector: 'app-natural-resources',
  imports: [
    RouterLink, OrgTreeComponent, MineralMapComponent, HlmBadge, HlmButton, HlmToggle, IssueStatusBadgeComponent,
    AsyncComponent, FilterChipsComponent, FilterTagComponent, ListCardComponent, NoticeComponent, MapPageComponent, RankPanelComponent,
    PageHeaderComponent, PagerComponent, PanelComponent, StatTileComponent, InputDirective, SelectDirective,
    LucideTriangleAlert, LucideLocateFixed, LucideFilter, LucideSearch, LucideMapPin,
  ],
  template: `
    <ui-map-page [listLabel]="i18n.t('Quarries, leases & mineral assets')" [mapLabel]="i18n.t('Map')">
      <ui-page-header class="mp-head" [title]="i18n.t('Mines, minerals & natural assets of Tamil Nadu')"
        [subtitle]="i18n.lang() === 'ta' ? '' : 'சுரங்கங்கள் & கனிமங்கள்'"
        [description]="i18n.t('quarries, leases & mining oversight across Tamil Nadu')">
        <a actions hlmBtn size="sm" routerLink="/report" [queryParams]="reportQueryParams()">
          <svg lucideTriangleAlert class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Report illegal mining') }}
        </a>
      </ui-page-header>

      <ui-notice class="mp-notice" tone="critical" [icon]="icons.shield" [title]="i18n.t('Your report is kept confidential')">
        {{ i18n.t('it is not opened for public community voting.') }}
      </ui-notice>

      @if (registerEmpty()) {
        <!-- Nothing listed yet: zeros and filters would read as "no quarries exist". -->
        <ui-notice class="mp-notice" [title]="i18n.t('No quarries or leases are listed here yet')">
          {{ i18n.t('We list a quarry or lease only when its details come from the official record. This does not mean there is no mining. The Department of Geology and Mining publishes district survey reports.') }}
          <a actions hlmBtn variant="outline" size="sm" [href]="surveyReportsUrl" target="_blank" rel="noopener noreferrer">{{ i18n.t('Official survey reports') }} ↗</a>
        </ui-notice>
      } @else {
      <!-- Accountability at a glance — tap a number to filter the map + list. -->
      <div class="mp-kpis" role="group" [attr.aria-label]="i18n.t('Filter by status')">
        @if (!assetsLoading()) {
          <ui-stat-tile selectable controlled [selected]="statusFilter() === 'all' && !onlyComplaints()" (press)="showAll()"
            [value]="summary().total" [label]="i18n.t('Mapped')" />
          <ui-stat-tile selectable controlled tone="verified" [selected]="statusFilter() === 'active'" (press)="setStatusTile('active')"
            [value]="summary().active" [label]="i18n.t('Active')" />
          <ui-stat-tile selectable controlled tone="pending" [selected]="statusFilter() === 'expired'" (press)="setStatusTile('expired')"
            [value]="summary().expiredLease" [label]="i18n.t('Expired lease')" />
          <ui-stat-tile selectable controlled tone="critical" [selected]="statusFilter() === 'suspended'" (press)="setStatusTile('suspended')"
            [value]="summary().suspended" [label]="i18n.t('Suspended')" />
          <ui-stat-tile selectable controlled tone="brand" [selected]="onlyComplaints()" (press)="toggleComplaints()"
            [value]="summary().withComplaints" [label]="i18n.t('With complaints')" />
        } @else {
          @for (i of [0, 1, 2, 3, 4]; track i) { <ui-stat-tile loading aria-hidden="true" /> }
        }
      </div>

      <ui-filter-chips class="mp-chips" [options]="kindOptions()" [value]="kindFilter()" controlled (picked)="setKind($event)"
        [ariaLabel]="i18n.t('Filter by kind')" />

      @if (hasFilters()) {
        <div class="mp-applied">
          <svg lucideFilter class="mp-applied-ico" aria-hidden="true"></svg>
          @if (kindFilter() !== 'all') { <ui-filter-tag (remove)="setKind('all')">{{ kindLabel($any(kindFilter())) }}</ui-filter-tag> }
          @if (statusFilter() !== 'all') { <ui-filter-tag (remove)="setStatusTile(statusFilter())">{{ statusFilterLabel() }}</ui-filter-tag> }
          @if (onlyComplaints()) { <ui-filter-tag (remove)="toggleComplaints()">{{ i18n.t('With complaints') }}</ui-filter-tag> }
          @if (list.get('q'); as q) { <ui-filter-tag (remove)="list.setFilters({ q: '' })">"{{ q }}"</ui-filter-tag> }
          <button hlmBtn variant="link" size="xs" type="button" class="nr-clear" (click)="list.clear()">{{ i18n.t('Clear all') }}</button>
        </div>
      }

      <div class="mp-filters">
        <div class="mp-search">
          <svg lucideSearch class="mp-search-ico" aria-hidden="true"></svg>
          <input hlmInput type="search" [value]="list.get('q')" (input)="onSearch($any($event.target).value)"
            [placeholder]="i18n.t('Search quarries & leases…')" [attr.aria-label]="i18n.t('Search quarries & leases…')" />
        </div>
        <select hlmSelect (change)="list.setFilters({ mineral: $any($event.target).value })" [attr.aria-label]="i18n.t('Mineral')">
          <option value="" [selected]="!list.get('mineral')">{{ i18n.t('All minerals') }}</option>
          @for (m of mineralOptions; track m) {
            <option [value]="m" [selected]="list.get('mineral') === m">{{ mineralLabel(m) }}</option>
          }
        </select>
        <button hlmToggle variant="outline" size="sm" type="button" class="nr-near" [state]="userLoc() ? 'on' : 'off'" (stateChange)="toggleNearMe()">
          <svg lucideLocateFixed class="h-3.5 w-3.5" aria-hidden="true"></svg>{{ userLoc() ? i18n.t('Nearest first') : i18n.t('Near me') }}
        </button>
      </div>
      @if (nearMeError()) { <ui-notice class="mp-notice" tone="warn" live>{{ nearMeError() }}</ui-notice> }

      <div #listTop class="nr-list-top"></div>
      <ui-async [state]="assetsLoading() ? 'loading' : assetsError() ? 'error' : filteredAssets().length ? 'ready' : 'empty'" skeleton="cards" [skeletonRows]="4"
        [errorText]="assetsError()" (retry)="loadAssets()" [emptyText]="i18n.t('No mineral assets match these filters.')">
        <p class="mp-count" role="status">
          <span><strong>{{ assetPage().start }}–{{ assetPage().end }}</strong> {{ i18n.t('of') }} <strong>{{ assetPage().total }}</strong> {{ i18n.t('quarries & leases') }}@if (userLoc()) { · {{ i18n.t('nearest to you first') }} }</span>
        </p>
        <ul class="mp-cards">
          @for (a of assetPage().items; track a.id) {
            <li>
              <ui-list-card asideCompact [title]="i18n.pick(a.name, a.nameLocal)" [link]="['/natural-resources/assets', a.id]" [level]="2">
                <ng-container badges>
                  <span hlmBadge [variant]="statusVariant(a.status)">{{ statusLabel(a.status) }}</span>
                  @if (a.leaseExpired) { <span hlmBadge variant="pending">{{ i18n.t('Lease expired') }}</span> }
                  @if (a.openIssues > 0) { <span hlmBadge variant="critical">{{ a.openIssues }} {{ i18n.t('open issues') }}</span> }
                </ng-container>
                <ng-container meta>
                  <span>{{ kindLabel(a.kind) }}@if (a.mineral) { · {{ mineralLabel(a.mineral) }} }</span>
                </ng-container>
                <button aside hlmBtn variant="ghost" size="icon-sm" type="button"
                  [attr.aria-label]="i18n.t('Show on map') + ': ' + i18n.pick(a.name, a.nameLocal)" [title]="i18n.t('Show on map')"
                  (click)="focusOnMap(a)">
                  <svg lucideMapPin aria-hidden="true"></svg>
                </button>
              </ui-list-card>
            </li>
          }
        </ul>
        @if (assetPage().pageCount > 1 || list.pageSize() !== pageSizes[0]) {
          <ui-pager class="mp-pager" [page]="assetPage().page" [lastPage]="assetPage().pageCount" [hasMore]="assetPage().page < assetPage().pageCount"
            [pageSize]="list.pageSize()" [pageSizes]="pageSizes" [sizeLabel]="i18n.t('Assets per page')"
            (first)="go(1)" (prev)="go(assetPage().page - 1)" (next)="go(assetPage().page + 1)"
            (last)="go(assetPage().pageCount)" (pageSizeChange)="list.setPageSize($event)" />
        }
      </ui-async>
      <p class="nr-muted nr-foot">{{ i18n.t('Tap a number to filter. An expired-but-active lease is a signal to verify — not, on its own, proof of illegal mining.') }}</p>
      }

      <!-- X1 interlink: water bodies / river reaches Natural Resources regulates (owned by Water Resources). -->
      @if (linkedAssets().length > 0) {
        <ui-panel class="mp-section" [title]="i18n.t('Regulated water bodies (sand mining)')" [level]="2">
          <ul class="nr-linked-list">
            @for (a of linkedAssets(); track a.assetType + '-' + a.id) {
              <li>
                @if (a.assetType === 'water_asset') {
                  <a class="nr-link" [routerLink]="['/water-resources', a.id]">{{ a.name }}</a>
                } @else {
                  <span class="nr-strong">{{ a.name }}</span>
                }
                <span hlmBadge variant="civic">{{ relationLabel(a.relation) }}</span>
                <span class="nr-muted">{{ i18n.t('Owned by') }} {{ ownerName(a.ownerDepartmentSlug) }}</span>
              </li>
            }
          </ul>
        </ui-panel>
      }

      <!-- ===== Department financials ===== -->
      <ui-panel class="mp-section" [title]="i18n.t('Department financials')" [level]="2">
        @if (budget(); as b) { <span actions hlmBadge variant="outline">{{ b.fiscalYear }}</span> }
        <ui-async [state]="budgetLoading() ? 'loading' : budget() ? 'ready' : 'empty'" [emptyText]="i18n.t('Financials for this department are not available yet.')">
          @if (budget(); as b) {
            <div class="nr-fin-tiles" role="list" [attr.aria-label]="i18n.t('Department financials')">
              <ui-stat-tile role="listitem" wrap [value]="formatCr(b.allocatedRevenue)" [label]="i18n.t('Allocated (revenue)')" />
              <ui-stat-tile role="listitem" wrap [value]="formatCr(b.allocatedCapital)" [label]="i18n.t('Allocated (capital)')" />
              <ui-stat-tile role="listitem" wrap tone="brand" [value]="formatCr(b.allocated)" [label]="i18n.t('Total allocated')" />
              <ui-stat-tile role="listitem" wrap [value]="formatCr(b.spentToDate)" [label]="i18n.t('Spent to date')" />
            </div>
            <div class="nr-util">
              <span class="nr-track nr-track--wide" aria-hidden="true"><span class="nr-fill" [style.width.%]="clampPct(b.utilisation)"></span></span>
              <span class="nr-strong">{{ round(b.utilisation) }}% {{ i18n.t('utilised') }}</span>
            </div>
            @if (b.sourceUrl) {
              <a hlmBtn variant="link" size="xs" class="nr-source" [href]="b.sourceUrl" target="_blank" rel="noopener noreferrer">{{ i18n.t('Source') }} ↗</a>
            }
          }
        </ui-async>
      </ui-panel>

      <!-- ===== Schemes ===== -->
      <ui-panel class="mp-section" [title]="i18n.t('Schemes')" [level]="2">
        <ui-async [state]="schemesLoading() ? 'loading' : schemes().length ? 'ready' : 'empty'" [emptyText]="i18n.t('No schemes recorded for this department yet.')">
          <ul class="mp-cards">
            @for (s of schemes(); track s.id) {
              <li>
                <ui-list-card dense [title]="s.name" [description]="s.description || ''" [trailing]="formatCr(s.allocation)">
                  <ng-container badges>
                    <span hlmBadge [variant]="s.status === 'new' ? 'resolved' : 'outline'">{{ s.status === 'new' ? i18n.t('New') : i18n.t('On-going') }}</span>
                  </ng-container>
                  <ng-container meta>
                    <span>{{ s.sector }}</span>
                    @if (s.sourceUrl) { <a class="nr-link" [href]="s.sourceUrl" target="_blank" rel="noopener noreferrer">{{ i18n.t('Source') }} ↗</a> }
                  </ng-container>
                </ui-list-card>
              </li>
            }
          </ul>
        </ui-async>
      </ui-panel>

      <!-- ===== Leadership & officers ===== -->
      <ui-panel class="mp-section" [title]="i18n.t('Leadership & officers')" [level]="2">
        <ui-async [state]="deptLoading() ? 'loading' : department() ? 'ready' : 'empty'" [emptyText]="i18n.t('Department information is not available right now.')">
          @if (department(); as d) {
            @if (d.head) {
              <div class="nr-hod">
                <span class="nr-label">{{ i18n.t('Head of Department') }}</span>
                <span class="nr-strong">{{ d.head.name }}</span>
                @if (d.head.designation) { <span class="nr-muted">{{ d.head.designation }}</span> }
              </div>
            }
            @if (d.org?.length) {
              <app-org-tree [org]="d.org!" [assignments]="assignments()" />
            } @else {
              <p class="nr-muted">{{ i18n.t("The organisation structure for this department hasn't been added yet.") }}</p>
            }
          }
        </ui-async>
      </ui-panel>

      <!-- ===== Public grievance feed ===== -->
      <ui-panel class="mp-section" [title]="i18n.t('Public grievance feed')" [level]="2">
        @if (issues().length > 0) {
          <a actions hlmBtn variant="link" size="sm" routerLink="/issues" [queryParams]="{ department: deptSlug }">{{ i18n.t('View all') }} →</a>
        }
        <ui-async [state]="issuesLoading() ? 'loading' : issues().length ? 'ready' : 'empty'" [emptyText]="i18n.t('No issues reported here yet.')">
          <ul class="mp-cards">
            @for (iss of issues(); track iss.id) {
              <li>
                <ui-list-card dense [title]="iss.title" [link]="['/issues', iss.id]">
                  <ng-container badges><app-issue-status-badge [status]="iss.displayStatus" /></ng-container>
                  <ng-container meta>@if (iss.districtName) { <span>{{ iss.districtName }}</span> }</ng-container>
                </ui-list-card>
              </li>
            }
          </ul>
        </ui-async>
      </ui-panel>

      <!-- Rail: the GIS map, then where mining is being reported (the Hotspots pattern). -->
      <ng-container mpMap>
        @defer (when isBrowser) {
          <app-mineral-map #mmap flush [points]="filteredAssets()" [registerEmpty]="registerEmpty()" [near]="nearPoint()" (assetClick)="openAsset($event)" />
        } @placeholder {
          <div class="mp-map-defer" aria-hidden="true"></div>
        }
      </ng-container>
      <ui-rank-panel mpRail [title]="i18n.t('Where mining is being reported')" [subtitle]="i18n.t('Districts with the most open public complaints')"
        [icon]="icons.alert" [rows]="districtRanks()" [loading]="districtCountsLoading()"
        [emptyText]="i18n.t('No public mining complaints have been filed yet.')" (picked)="openDistrictIssues($event)" />
    </ui-map-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .nr-list-top { scroll-margin-top: var(--ds-space-lg); }
      .nr-clear { height: auto; padding: 0.2rem 0.4rem; font-size: var(--ds-text-meta); font-weight: 700; color: var(--text-brand); }
      .nr-near { gap: var(--ds-space-2xs); }
      .nr-near[data-state='on'] { background: var(--control-selected); border-color: var(--brand); color: var(--text-brand); }
      .nr-muted { margin: 0; color: var(--text-secondary); font-size: var(--ds-text-meta); }
      .nr-foot { margin-top: var(--ds-space-sm); }
      .nr-linked-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-xs); }
      .nr-linked-list li { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-xs); font-size: var(--ds-text-label); }
      .nr-link { color: var(--text-brand); font-weight: 600; text-decoration: none; }
      .nr-link:hover { text-decoration: underline; }
      .nr-strong { color: var(--text-primary); font-weight: 600; }
      .nr-track { display: inline-block; position: relative; height: 0.45rem; background: var(--border-soft); border-radius: var(--ds-radius-pill); overflow: hidden; }
      .nr-track--wide { flex: 1; }
      .nr-fill { position: absolute; inset: 0 auto 0 0; background: var(--brand-fill); border-radius: var(--ds-radius-pill); }
      .nr-fin-tiles { display: grid; gap: var(--ds-space-xs); grid-template-columns: repeat(auto-fit, minmax(min(9rem, 100%), 1fr)); }
      .nr-util { display: flex; align-items: center; gap: var(--ds-space-sm); margin-top: var(--ds-space-sm); font-size: var(--ds-text-label); }
      .nr-source { padding-inline: 0; }
      .nr-hod { display: flex; flex-direction: column; gap: var(--ds-space-2xs); padding: var(--ds-space-sm); background: var(--surface-muted); border-radius: var(--ds-radius-md); margin-bottom: var(--ds-space-sm); }
      .nr-label { font-size: var(--ds-text-micro); font-weight: 700; text-transform: uppercase; letter-spacing: 0.05em; color: var(--text-muted); }
    `
  ]
})
export class NaturalResourcesComponent implements OnInit {
  private readonly portalAssets = inject(PortalAssetsService);
  private readonly deptService = inject(DepartmentService);
  private readonly ais = inject(AISOfficerService);
  private readonly budgetService = inject(BudgetService);
  private readonly schemeService = inject(SchemeService);
  private readonly issueService = inject(IssueService);
  private readonly auth = inject(AuthService);
  private readonly router = inject(Router);
  readonly i18n = injectMapI18n();
  readonly icons = { shield: LucideShieldAlert, alert: LucideTriangleAlert };
  readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  // Template-ref query (the class only as a type) keeps the map in its @defer chunk.
  private readonly mapRef = viewChild<MineralMapComponent>('mmap');
  private readonly page = viewChild(MapPageComponent);
  private readonly listTop = viewChild<ElementRef<HTMLElement>>('listTop');
  private searchTimer: ReturnType<typeof setTimeout> | null = null;

  readonly pageSizes = [20, 50, 100] as const;
  /** Kind / status / complaints / mineral / search + page live in the URL
   *  (`/natural-resources?kind=quarry&status=expired&complaints=1&page=2`). */
  readonly list = urlListState(
    { kind: '', status: '', complaints: '', mineral: '', q: '' },
    { pageSize: this.pageSizes[0], pageSizes: this.pageSizes },
  );
  readonly mineralOptions: MineralType[] = ['river_sand', 'rough_stone', 'gravel', 'limestone', 'granite', 'other'];

  readonly deptSlug = DEPT_SLUG;
  readonly issueStatusMeta = displayStatusMeta;

  // ---- Mineral & natural assets (N2 registry + X1 interlink) ----
  readonly assetsLoading = signal(true);
  readonly assetsError = signal('');
  readonly mineralAssets = signal<MineralAssetPoint[]>([]);
  readonly linkedAssets = signal<DepartmentAsset[]>([]);
  /** Loaded fine and the register holds nothing (not: the filters match nothing, or the load failed). */
  readonly registerEmpty = computed(() => !this.assetsLoading() && !this.assetsError() && this.mineralAssets().length === 0);
  readonly surveyReportsUrl = 'https://tnmines.tn.gov.in/district-survey-reports.php';
  readonly kindFilter = computed<KindFilter>(() => {
    const k = this.list.get('kind');
    return k === 'quarry' || k === 'lease' || k === 'dmf_work' ? k : 'all';
  });
  readonly statusFilter = computed<StatusFilter>(() => {
    const st = this.list.get('status');
    return st === 'active' || st === 'expired' || st === 'suspended' ? st : 'all';
  });
  /** When on, the map + list show only assets with open citizen complaints. */
  readonly onlyComplaints = computed(() => this.list.get('complaints') === '1');
  /** Citizen's location (Near me) — when set, the list sorts nearest-first. */
  readonly userLoc = signal<{ lat: number; lng: number } | null>(null);
  readonly nearMeError = signal('');

  /** Accountability roll-up over the mapped assets, respecting only the kind
   *  filter (the status/complaint tiles read off these totals, so they must not
   *  count their own filtering). */
  readonly summary = computed(() => {
    const base = this.baseAssets(true);
    let active = 0;
    let expiredLease = 0;
    let suspended = 0;
    let withComplaints = 0;
    let openComplaints = 0;
    for (const a of base) {
      if (a.status === 'suspended') suspended++;
      else if (a.status === 'expired' || a.leaseExpired) expiredLease++;
      else active++;
      if (a.openIssues > 0) {
        withComplaints++;
        openComplaints += a.openIssues;
      }
    }
    return { total: base.length, active, expiredLease, suspended, withComplaints, openComplaints };
  });

  /** Assets after the kind (optional), mineral and search filters. */
  private baseAssets(withKind: boolean): MineralAssetPoint[] {
    const kind = this.kindFilter();
    const mineral = this.list.get('mineral');
    const q = this.list.get('q');
    return this.mineralAssets().filter((a) =>
      (!withKind || kind === 'all' || a.kind === kind) && (!mineral || a.mineral === mineral) && (!q || matchesQuery(q, a.name, a.nameLocal)));
  }

  readonly filteredAssets = computed(() => {
    const status = this.statusFilter();
    const complaintsOnly = this.onlyComplaints();
    const loc = this.userLoc();
    const list = this.baseAssets(true)
      .filter((a) => this.matchesStatus(a, status))
      .filter((a) => !complaintsOnly || a.openIssues > 0);
    if (loc) {
      return [...list].sort((a, b) => this.distSq(a, loc) - this.distSq(b, loc));
    }
    return [...list].sort((a, b) => b.openIssues - a.openIssues || a.name.localeCompare(b.name));
  });

  /** Reset the map to every mapped asset. */
  showAll(): void {
    this.list.setFilters({ status: '', complaints: '' });
  }

  /** Toggle a status tile (clicking the active one clears it). Status and the
   *  complaints filter compose, so this leaves the complaints toggle alone. */
  setStatusTile(s: StatusFilter): void {
    this.list.setFilters({ status: this.statusFilter() === s || s === 'all' ? '' : s });
  }

  toggleComplaints(): void {
    this.list.setFilters({ complaints: this.onlyComplaints() ? '' : '1' });
  }

  setKind(k: string): void {
    this.list.setFilters({ kind: k === 'all' || k === this.kindFilter() ? '' : k });
  }

  /** Debounced search → URL (first keystroke pushes a history entry, later ones replace it). */
  onSearch(value: string): void {
    if (this.searchTimer) clearTimeout(this.searchTimer);
    this.searchTimer = setTimeout(() => this.list.setFilters({ q: value.trim() }, { replace: !!this.list.get('q') }), 250);
  }

  go(page: number): void {
    this.list.go(page);
    this.listTop()?.nativeElement.scrollIntoView?.({ block: 'nearest' });
  }

  focusOnMap(a: MineralAssetPoint): void {
    this.page()?.showMap();
    this.mapRef()?.focus(a);
  }

  readonly hasFilters = computed(() => Object.values(this.list.filters()).some(Boolean));

  readonly statusFilterLabel = computed(() => {
    const st = this.statusFilter();
    return this.i18n.t(st === 'active' ? 'Active' : st === 'expired' ? 'Expired lease' : 'Suspended');
  });

  /** Near me → the map frames the citizen's surroundings. */
  readonly nearPoint = computed(() => {
    const l = this.userLoc();
    return l ? { latitude: l.lat, longitude: l.lng } : null;
  });

  /** Status chips fold the computed "expired lease" (active row past its
   *  validity) into the Expired bucket, matching the map's colouring. */
  private matchesStatus(a: MineralAssetPoint, f: StatusFilter): boolean {
    if (f === 'all') return true;
    if (f === 'expired') return a.status === 'expired' || !!a.leaseExpired;
    if (f === 'active') return a.status === 'active' && !a.leaseExpired;
    return a.status === 'suspended';
  }

  private distSq(a: MineralAssetPoint, loc: { lat: number; lng: number }): number {
    const dLat = a.latitude - loc.lat;
    // Longitude degrees shrink with latitude; Tamil Nadu sits near 11°N.
    const dLng = (a.longitude - loc.lng) * Math.cos((loc.lat * Math.PI) / 180);
    return dLat * dLat + dLng * dLng;
  }

  /** Navigate to a quarry's detail page (from a map marker click). */
  openAsset(a: MineralAssetPoint): void {
    void this.router.navigate(['/natural-resources/assets', a.id]);
  }

  /** Toggle nearest-first: request the citizen's location, or clear it. */
  toggleNearMe(): void {
    if (this.userLoc()) {
      this.userLoc.set(null);
      this.nearMeError.set('');
      return;
    }
    if (!this.isBrowser || typeof navigator === 'undefined' || !navigator.geolocation) {
      this.nearMeError.set(this.i18n.t('Location is not available on this device.'));
      return;
    }
    navigator.geolocation.getCurrentPosition(
      (pos) => {
        const { latitude, longitude } = pos.coords;
        this.userLoc.set({ lat: latitude, lng: longitude });
        this.nearMeError.set('');
      },
      () => this.nearMeError.set(this.i18n.t('Could not get your location — check location permission and try again.')),
      { enableHighAccuracy: false, timeout: 8000, maximumAge: 60000 },
    );
  }

  // ---- Department financials ----
  readonly budgetLoading = signal(true);
  readonly budget = signal<DepartmentBudget | null>(null);

  // ---- Schemes ----
  readonly schemesLoading = signal(true);
  readonly schemes = signal<Scheme[]>([]);

  // ---- Leadership & officers ----
  readonly deptLoading = signal(true);
  readonly allDepartments = signal<Department[]>([]);
  readonly assignments = signal<OfficerAssignment[]>([]);
  readonly department = computed(() => this.allDepartments().find((d) => d.id === DEPT_SLUG) ?? null);
  /** Slug → display name, built off the same department list — used to name
   *  the owner of a linked (non-owned) asset without a second network call. */
  readonly deptNameBySlug = computed(() => new Map(this.allDepartments().map((d) => [d.id, d.name])));

  // ---- Public grievance feed ----
  readonly issuesLoading = signal(true);
  readonly issues = signal<Issue[]>([]);

  // ---- Where mining is being reported (public complaints by district) ----
  readonly districtCountsLoading = signal(true);
  readonly districtCounts = signal<DistrictIssueCount[]>([]);
  /** Top districts by open mining complaints (bounded for a readable panel). */
  /** Rail ranking: districts by open public mining complaints. */
  readonly districtRanks = computed<RankRow[]>(() =>
    this.districtCounts().filter((d) => d.open > 0)
      .map((d) => ({ key: String(d.districtId), label: d.districtName, value: d.open })));

  /** Kind chips — counted (0 when empty) over the other filters, as /issues does. */
  readonly kindOptions = computed<FilterChipOption[]>(() => {
    const base = this.baseAssets(false);
    const n = (k: MineralAssetKind) => base.filter((a) => a.kind === k).length;
    const loaded = !this.assetsLoading();
    return [
      { value: 'all', label: this.i18n.t('All'), count: loaded ? base.length : null },
      { value: 'quarry', label: this.i18n.t('Quarry'), count: loaded ? n('quarry') : null },
      { value: 'lease', label: this.i18n.t('Lease'), count: loaded ? n('lease') : null },
      { value: 'dmf_work', label: this.i18n.t('DMF work'), count: loaded ? n('dmf_work') : null },
    ];
  });
  /** Current page of the list (URL `page` / `size`, clamped). */
  readonly assetPage = computed(() => pageSlice(this.filteredAssets(), this.list.page(), this.list.pageSize()));

  /** Place-aware deep link: prefill the signed-in citizen's saved district. */
  readonly reportQueryParams = computed(() => {
    const districtId = this.auth.user()?.districtId;
    return districtId ? { category: 'mining-quarrying', districtId } : { category: 'mining-quarrying' };
  });

  constructor() {
    inject(DestroyRef).onDestroy(() => { if (this.searchTimer) clearTimeout(this.searchTimer); });
  }

  ngOnInit(): void {
    this.loadAssets();

    // X1 interlink: owned mineral assets + water bodies/river reaches this
    // department regulates. We already have the richer mineral fields above,
    // so keep only the non-owned (linked) rows here.
    this.deptService.assets(DEPT_SLUG).subscribe({
      next: (rows) => this.linkedAssets.set(rows.filter((r) => r.assetType !== 'mineral_asset')),
      error: () => {},
    });

    this.deptService.departments().subscribe({
      next: (list) => {
        this.allDepartments.set(list);
        this.deptLoading.set(false);
      },
      error: () => {
        this.deptService.catalogItem(DEPT_SLUG).subscribe({
          next: (d) => {
            this.allDepartments.set([d]);
            this.deptLoading.set(false);
          },
          error: () => this.deptLoading.set(false),
        });
      },
    });
    this.ais.assignments().subscribe({ next: (a) => this.assignments.set(a), error: () => {} });

    this.budgetService.department(DEPT_SLUG).subscribe({
      next: (b) => {
        this.budget.set(b);
        this.budgetLoading.set(false);
      },
      error: () => this.budgetLoading.set(false),
    });

    this.schemeService.list(undefined, DEPT_SLUG).subscribe({
      next: (s) => {
        this.schemes.set(s);
        this.schemesLoading.set(false);
      },
      error: () => this.schemesLoading.set(false),
    });

    this.issueService.list({ department: DEPT_SLUG, limit: 8 }).subscribe({
      next: (i) => {
        this.issues.set(i);
        this.issuesLoading.set(false);
      },
      error: () => this.issuesLoading.set(false),
    });

    this.issueService.districtCounts('mining-quarrying').subscribe({
      next: (c) => {
        this.districtCounts.set(c);
        this.districtCountsLoading.set(false);
      },
      error: () => this.districtCountsLoading.set(false),
    });
  }

  loadAssets(): void {
    this.assetsLoading.set(true);
    this.assetsError.set('');
    this.portalAssets.mineralAssetPoints().subscribe({
      next: (pts) => {
        this.mineralAssets.set(pts);
        this.assetsLoading.set(false);
      },
      error: () => {
        this.assetsError.set(this.i18n.t('Could not load mineral assets.'));
        this.assetsLoading.set(false);
      },
    });
  }

  /** Rail row → the public complaints for that district on /issues. */
  openDistrictIssues(districtId: string): void {
    void this.router.navigate(['/issues'], { queryParams: { department: this.deptSlug, districtId } });
  }

  kindLabel(k: MineralAssetKind): string {
    return this.i18n.t(k === 'quarry' ? 'Quarry' : k === 'lease' ? 'Lease' : 'DMF work');
  }

  mineralLabel(m: MineralType): string {
    const labels: Record<MineralType, string> = {
      river_sand: 'River sand',
      rough_stone: 'Rough stone',
      gravel: 'Gravel',
      limestone: 'Limestone',
      granite: 'Granite',
      other: 'Other',
    };
    return this.i18n.t(labels[m]);
  }

  statusLabel(s: MineralAssetStatus): string {
    return this.i18n.t(s === 'active' ? 'Active' : s === 'expired' ? 'Expired' : 'Suspended');
  }

  statusVariant(s: MineralAssetStatus): BadgeVariants['variant'] {
    return s === 'active' ? 'verified' : s === 'suspended' ? 'critical' : 'pending';
  }

  /** Chip prefix for a non-owner department relation — mirrors the water-asset
   *  detail page so the same wording appears on both sides of the interlink. */
  relationLabel(relation: string): string {
    if (relation === 'regulator') return this.i18n.t('Regulated by');
    if (relation === 'stakeholder') return `${this.i18n.t('Stakeholder')}:`;
    return relation;
  }

  ownerName(slug: string): string {
    return this.deptNameBySlug().get(slug) ?? slug;
  }

  formatCr(v: number | null | undefined): string {
    if (v == null) return '—';
    if (Math.abs(v) >= 100000) return '₹' + (v / 100000).toFixed(2) + ' L cr';
    return '₹' + Math.round(v).toLocaleString('en-IN') + ' cr';
  }

  round(n: number | null | undefined): number {
    return Math.round(n ?? 0);
  }

  clampPct(v: number | null | undefined): number {
    if (v == null) return 0;
    return Math.max(0, Math.min(100, v));
  }
}
