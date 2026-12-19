import { Component, OnInit, PLATFORM_ID, computed, inject, input, signal, ChangeDetectionStrategy } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, Router } from '@angular/router';
import { Observable } from 'rxjs';
import { LucideBuilding2, LucideMapPin, LucideLock, LucideDownload, LucidePlus, LucideX } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCheckbox } from '@spartan-ng/helm/checkbox';
import { HlmLabel } from '@spartan-ng/helm/label';
import { IssueService } from '../../core/issues/issue.service';
import { OfficialService } from '../../core/official/official.service';
import {
  Issue,
  IssueCategory,
  IssueListFilter,
  IssuePoint,
  IssueSort,
  SlaState,
  SORT_META
} from '../../core/issues/issue.models';
import { IssuesMapComponent } from '../../pages/issues/issues-map.component';
import { IssueStatusBadgeComponent } from '../issues/issue-status-badge.component';
import { SlaChipComponent } from '../issues/sla-chip.component';
import { TimeAgoPipe } from '../format/time-ago.pipe';
import { SeverityBadgeComponent } from '../issues/severity-badge.component';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { InputDirective } from '../../ui/input.directive';
import { ListCardComponent } from '../../ui/list-card.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PagerComponent } from '../../ui/pager.component';
import { MapPageComponent } from '../../ui/map-page.component';
import { injectStaffI18n } from '../../ui/staff/staff.i18n';
import { PromptService } from '../../ui/prompt.service';
import { SelectDirective } from '../../ui/select.directive';
import { ToastService } from '../../ui/toast.service';

/** A district the caller may filter the queue by — the app's existing
 *  jurisdiction district shape, trimmed to what the filter select needs. */
export interface QueueDistrictOption {
  id: number;
  name: string;
}

/** The subset of IssueListFilter a saved view captures — existing filters only
 *  (status/category/sort/district). SLA-state presets arrive in a later phase. */
interface SavedViewFilter {
  status: string;
  category: string;
  sort: IssueSort;
  districtId?: number;
}

interface SavedView {
  name: string;
  builtin?: boolean;
  filter: SavedViewFilter;
}

const BUILTIN_VIEWS: SavedView[] = [
  { name: 'All', builtin: true, filter: { status: '', category: '', sort: 'recent' } },
  { name: 'Unverified', builtin: true, filter: { status: 'unverified', category: '', sort: 'recent' } },
  { name: 'Resolved', builtin: true, filter: { status: 'resolved', category: '', sort: 'recent' } }
];

/** Copy strings the queue renders — override to translate (e.g. Police portal via i18n.t). */
export interface IssueQueueLabels {
  allStatuses: string;
  unverified: string;
  verified: string;
  fixReported: string;
  resolved: string;
  disputed: string;
  allCategories: string;
  loadingQueue: string;
  empty: string;
  confidential: string;
  loading: string;
  loadMore: string;
}

const DEFAULT_LABELS: IssueQueueLabels = {
  allStatuses: 'All statuses',
  unverified: 'Unverified',
  verified: 'Verified',
  fixReported: 'Fix reported',
  resolved: 'Resolved',
  disputed: 'Disputed',
  allCategories: 'All categories',
  loadingQueue: 'Loading your queue…',
  empty: 'No issues are currently routed to your office.',
  confidential: 'Confidential',
  loading: 'Loading…',
  loadMore: 'Load more'
};

/**
 * Shared triage queue for scoped-portal issue lists (Department Portal, Police Portal, …).
 * Renders status/category/sort filters, a map + /issues list-card layout, and
 * offset/limit paging on `ui-pager` (Next is enabled while a page comes back full).
 * Portals supply the fetch source, the detail-route base, and (optionally) translated labels.
 */
@Component({
  selector: 'app-issue-queue',
  imports: [
    FormsModule, IssuesMapComponent, IssueStatusBadgeComponent, SlaChipComponent, SeverityBadgeComponent, TimeAgoPipe,
    HlmBadge, HlmButton, HlmCheckbox, HlmLabel, AsyncComponent, FilterChipsComponent, InputDirective, ListCardComponent,
    PageHeaderComponent, PagerComponent, SelectDirective, MapPageComponent,
    LucideBuilding2, LucideMapPin, LucideLock, LucideDownload, LucidePlus, LucideX,
  ],
  template: `
    <!-- The /issues board layout (ui-map-page): the list column on the left —
         header · saved views · filter bar · count · cards · pager — and the
         map rail on the right. Contained: page scroll inside the portal. -->
    <ui-map-page #board contained [listLabel]="i18n.t('Issues')" [mapLabel]="i18n.t('Map')">
      @if (heading()) {
        <ui-page-header class="mp-head" [level]="2" [title]="heading()" [description]="description()">
          @if (showExport()) {
            <button actions hlmBtn variant="outline" size="sm" type="button" class="export-btn" (click)="exportCsv()" [disabled]="exporting()">
              <svg lucideDownload class="h-3.5 w-3.5" aria-hidden="true"></svg>
              {{ exporting() ? i18n.t(labels().loading) : i18n.t('Export CSV') }}
            </button>
          }
        </ui-page-header>
      }

      @if (enableSavedViews()) {
        <div class="mp-chips views">
          <ui-filter-chips [options]="viewOptions()" [value]="activeViewName() ?? ''" controlled (picked)="applyViewByName($event)"
            [ariaLabel]="i18n.t('Saved views')" />
          <button hlmBtn variant="outline" size="sm" type="button" class="save-view" (click)="saveCurrentView()">
            <svg lucidePlus class="h-3.5 w-3.5" aria-hidden="true"></svg>{{ i18n.t('Save current view') }}
          </button>
        </div>
      }

      <div class="mp-filters" role="group" [attr.aria-label]="i18n.t('Filters')">
        <select hlmSelect [(ngModel)]="status" (ngModelChange)="onFilterChange()" [attr.aria-label]="i18n.t('Status')">
          <option value="">{{ i18n.t(labels().allStatuses) }}</option>
          <option value="unverified">{{ i18n.t(labels().unverified) }}</option>
          <option value="verified">{{ i18n.t(labels().verified) }}</option>
          <option value="fix_pending">{{ i18n.t(labels().fixReported) }}</option>
          <option value="resolved">{{ i18n.t(labels().resolved) }}</option>
          <option value="disputed">{{ i18n.t(labels().disputed) }}</option>
        </select>
        @if (!presetCategory()) {
          <select hlmSelect [(ngModel)]="category" (ngModelChange)="onFilterChange()" [attr.aria-label]="i18n.t('Category')">
            <option value="">{{ i18n.t(labels().allCategories) }}</option>
            @for (c of categories(); track c.slug) {
              <option [value]="c.slug">{{ c.name }}</option>
            }
          </select>
        }
        @if (districts(); as ds) {
          <select hlmSelect [(ngModel)]="districtId" (ngModelChange)="onFilterChange()" [attr.aria-label]="i18n.t('District')">
            <option [ngValue]="undefined">{{ i18n.t('All districts') }}</option>
            @for (d of ds; track d.id) {
              <option [ngValue]="d.id">{{ d.name }}</option>
            }
          </select>
        }
        @if (showSlaFilter()) {
          <select hlmSelect [(ngModel)]="slaState" (ngModelChange)="onFilterChange()" [attr.aria-label]="i18n.t('Deadline')">
            <option value="">{{ i18n.t('All deadlines') }}</option>
            <option value="breached">{{ i18n.t('Breached') }}</option>
            <option value="due_soon">{{ i18n.t('Due soon') }}</option>
            <option value="unacknowledged">{{ i18n.t('Unacknowledged') }}</option>
          </select>
        }
        <!-- Sort last (the toolbar rule). -->
        <select hlmSelect [(ngModel)]="sort" (ngModelChange)="onFilterChange()" [attr.aria-label]="i18n.t('Sort')">
          @for (s of sortOptions; track s.key) {
            <option [value]="s.key">{{ i18n.t(s.label) }}</option>
          }
        </select>
        @if (showExport() && !heading()) {
          <button hlmBtn variant="outline" size="sm" type="button" class="export-btn" (click)="exportCsv()" [disabled]="exporting()">
            <svg lucideDownload class="h-3.5 w-3.5" aria-hidden="true"></svg>
            {{ exporting() ? i18n.t(labels().loading) : i18n.t('Export CSV') }}
          </button>
        }
      </div>

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="4" [emptyText]="i18n.t(labels().empty)"
        [errorText]="i18n.t('Could not load the queue.')" (retry)="reload()">
        <div class="mp-count">
          <span aria-live="polite"><strong>{{ rangeLabel() }}</strong> {{ i18n.t('issues') }}</span>
          @if (selectable()) {
            <span class="select-all">
              <hlm-checkbox inputId="iq-select-all" [checked]="allOnPageSelected()" (checkedChange)="toggleSelectAll()" />
              <label hlmLabel for="iq-select-all" class="select-all-label">
                {{ selected().size > 0 ? selected().size + ' ' + i18n.t('selected') : i18n.t('Select all on page') }}
              </label>
            </span>
          }
        </div>
        <ul class="mp-cards">
          @for (i of issues(); track i.id) {
            <li>
              <ui-list-card [title]="i.title" [description]="i.description || ''" [link]="[detailBase(), i.id]"
                [trailing]="i.createdAt | timeAgo" [highlight]="selected().has(i.id)" [asideCompact]="selectable()">
                <ng-container badges>
                  <app-issue-status-badge [status]="i.displayStatus" />
                  <app-severity-badge [severity]="i.severity" />
                  <app-sla-chip [serviceStatus]="i.serviceStatus" [slaDueAt]="i.slaDueAt" />
                  @if (i.isPublic === false) {
                    <span hlmBadge variant="brand" [title]="i18n.t('Confidential report — handle sensitively. Not shown on the public board; the reporter\\'s identity is hidden.')">
                      <svg lucideLock class="h-3 w-3" aria-hidden="true"></svg> {{ i18n.t(labels().confidential) }}
                    </span>
                  }
                </ng-container>
                <ng-container meta>
                  @if (i.categoryName) { <span><svg lucideBuilding2 aria-hidden="true"></svg>{{ i.categoryName }}</span> }
                  @if (i.districtName) { <span><svg lucideMapPin aria-hidden="true"></svg>{{ i.districtName }}@if (i.talukName) {, {{ i.talukName }}}</span> }
                  @if (showPoliceStation() && i.policeStationName) { <span><svg lucideMapPin aria-hidden="true"></svg>{{ i.policeStationName }}</span> }
                </ng-container>
                @if (selectable()) {
                  <div aside>
                    <hlm-checkbox [checked]="selected().has(i.id)" (checkedChange)="toggleSelected(i.id)"
                      [aria-label]="i18n.t('Select') + ': ' + i.title" />
                  </div>
                }
              </ui-list-card>
            </li>
          }
        </ul>
        <ui-pager class="mp-pager" [page]="page()" [hasMore]="hasMore()" [busy]="loading()"
          (first)="goPage(1)" (prev)="goPage(page() - 1)" (next)="goPage(page() + 1)" />
      </ui-async>

      @if (selectable() && selected().size > 0) {
        <div class="bulk-bar" role="region" [attr.aria-label]="i18n.t('Bulk actions')">
          <span class="bulk-count">{{ selected().size }} {{ i18n.t('selected') }}</span>
          <input hlmInput type="text" class="bulk-note"
            [placeholder]="i18n.t('Note (applies to all selected)')"
            [attr.aria-label]="i18n.t('Note (applies to all selected)')"
            [(ngModel)]="bulkNote"
            [disabled]="bulkBusy()" />
          <div class="bulk-actions">
            <button hlmBtn variant="outline" size="sm" type="button" (click)="bulkApply('acknowledged')" [disabled]="bulkBusy()">{{ i18n.t('Acknowledge') }}</button>
            <button hlmBtn variant="outline" size="sm" type="button" (click)="bulkApply('in_progress')" [disabled]="bulkBusy()">{{ i18n.t('Start progress') }}</button>
            <button hlmBtn variant="outline" size="sm" type="button" class="bulk-resolve" (click)="bulkApply('resolved')" [disabled]="bulkBusy()">{{ i18n.t('Resolve') }}</button>
            <button hlmBtn variant="outline" size="sm" type="button" class="bulk-reject" (click)="bulkApply('rejected')" [disabled]="bulkBusy()">{{ i18n.t('Reject') }}</button>
          </div>
          <button hlmBtn variant="ghost" size="sm" type="button" (click)="clearSelection()" [disabled]="bulkBusy()">
            <svg lucideX class="h-3.5 w-3.5" aria-hidden="true"></svg>{{ i18n.t('Clear') }}
          </button>
        </div>
      }

      <ng-container mpMap>
        <app-issues-map [points]="mapPoints()" [fluid]="true" (selectPoint)="open($event)" />
      </ng-container>
    </ui-map-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .views { display: flex; gap: var(--ds-space-xs); align-items: center; min-width: 0; }
      .views ui-filter-chips { flex: 1 1 auto; min-width: 0; }
      .save-view { flex-shrink: 0; border-style: dashed; color: var(--text-brand); }
      .export-btn { white-space: nowrap; }
      .select-all { display: inline-flex; align-items: center; gap: var(--ds-space-xs); }
      .select-all-label { font-size: var(--ds-text-label); font-weight: 600; color: var(--text-secondary); cursor: pointer; }
      .bulk-bar {
        position: sticky; bottom: 0; z-index: var(--z-sticky); margin-top: var(--ds-space-md);
        display: flex; align-items: center; gap: var(--ds-space-sm); flex-wrap: wrap;
        padding: var(--ds-space-sm) var(--ds-space-md);
        background: var(--surface-card); border: 1px solid var(--border-strong);
        border-radius: var(--ds-radius-lg); box-shadow: var(--ds-shadow-md);
      }
      .bulk-count { font-size: var(--ds-text-label); font-weight: 700; color: var(--text-primary); white-space: nowrap; }
      .bulk-note { flex: 1 1 10rem; min-width: 0; }
      .bulk-actions { display: flex; gap: var(--ds-space-2xs); flex-wrap: wrap; }
      .bulk-resolve { border-color: var(--status-resolved-border); color: var(--status-resolved-fg); }
      .bulk-reject { border-color: var(--status-critical-border); color: var(--status-critical-fg); }
    `
  ]
})
export class IssueQueueComponent implements OnInit {
  private readonly issuesApi = inject(IssueService);
  private readonly officialApi = inject(OfficialService);
  private readonly router = inject(Router);
  private readonly route = inject(ActivatedRoute);
  private readonly prompt = inject(PromptService);
  private readonly toast = inject(ToastService);
  readonly i18n = injectStaffI18n();
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));

  /** Queue data source — bind the owning portal's scoped `queue()` service method. */
  readonly fetch = input.required<(filter: IssueListFilter) => Observable<Issue[]>>();
  /** Route base for click-through, e.g. `/department-portal/issues` or `/police-portal/issues`. */
  readonly detailBase = input.required<string>();
  /** Copy overrides — pass translated strings (e.g. via i18n.t) to localize the queue. */
  readonly labels = input<IssueQueueLabels>(DEFAULT_LABELS);
  /** Whether to render the police-station meta line on each card. */
  readonly showPoliceStation = input(false);
  /** District options for the filter row's district select. Omit (default) to hide it —
   *  the mounting portal fetches its own list (e.g. via JurisdictionService) and passes it in. */
  readonly districts = input<QueueDistrictOption[] | null>(null);
  /** Shows the built-in + saved-view chips row above the filters. Off by default so
   *  other portal mounts are unaffected. Views persist to localStorage under this
   *  component's `detailBase` (e.g. `queue-views:/department-portal/issues`). */
  readonly enableSavedViews = input(false);
  /** Shows the "Export CSV" button in the filter row. Off by default. */
  readonly showExport = input(false);
  /** Shows the SLA-state select (All / Breached / Due soon / Unacknowledged) in
   *  the filter row. Off by default — only portals with the official service
   *  track (department/police/health) opt in. */
  readonly showSlaFilter = input(false);
  /** Enables per-card checkboxes, a "select all on page" control and the sticky
   *  bulk-action bar (Acknowledge / Start progress / Resolve / Reject). Off by
   *  default so other portal mounts are unaffected. */
  readonly selectable = input(false);
  /** Locks the queue to one category slug (e.g. 'mining-quarrying' for a
   *  department's enforcement tab) — hides the category select (there is
   *  nothing else to switch to) and seeds the filter on init. Empty (default)
   *  leaves the full category picker in place, unaffected. */
  readonly presetCategory = input('');
  /** Optional page heading (translated) — rendered as the view's level-2 `ui-page-header`. */
  readonly heading = input('');
  /** Optional one-line lead under the heading (translated). */
  readonly description = input('');

  readonly issues = signal<Issue[]>([]);
  readonly categories = signal<IssueCategory[]>([]);
  readonly loading = signal(true);
  readonly failed = signal(false);
  readonly hasMore = signal(false);
  /** 1-based page of the offset/limit queue. */
  readonly page = signal(1);
  readonly exporting = signal(false);
  readonly state = computed<AsyncState>(() =>
    this.loading() ? 'loading' : this.failed() ? 'error' : this.issues().length === 0 && this.page() === 1 ? 'empty' : 'ready'
  );

  status = '';
  category = '';
  sort: IssueSort = 'recent';
  districtId: number | undefined = undefined;
  slaState: SlaState | '' = '';
  readonly sortOptions = (Object.entries(SORT_META) as [IssueSort, string][]).map(([key, label]) => ({ key, label }));

  // ── Bulk selection (selectable=true) ─────────────────────────────────────
  readonly selected = signal<Set<number>>(new Set());
  readonly bulkBusy = signal(false);
  bulkNote = '';

  /** True when every issue on the current page is selected (drives the
   *  "select all" checkbox's checked state; empty page reads as false). */
  readonly allOnPageSelected = computed(() => {
    const page = this.issues();
    if (page.length === 0) return false;
    const sel = this.selected();
    return page.every((i) => sel.has(i.id));
  });

  /** Saved views: built-ins + any the user has persisted for this queue. */
  readonly customViews = signal<SavedView[]>([]);
  readonly allViews = computed<SavedView[]>(() => [...BUILTIN_VIEWS, ...this.customViews()]);
  readonly viewOptions = computed<FilterChipOption[]>(() =>
    this.allViews().map((v) => ({ value: v.name, label: v.builtin ? this.i18n.t(v.name) : v.name }))
  );
  /** Name of the view whose filter combo currently matches the active filters (if any). */
  readonly activeViewName = computed(() => {
    const cur = this.currentViewFilter();
    const match = this.allViews().find((v) => this.sameFilter(v.filter, cur));
    return match?.name ?? null;
  });

  private readonly pageSize = 25;

  /** "1–25" — the range on screen (the queue API pages by offset; no total). */
  readonly rangeLabel = computed(() => {
    const n = this.issues().length;
    const start = (this.page() - 1) * this.pageSize;
    return n ? `${start + 1}–${start + n}` : '0';
  });

  readonly mapPoints = computed<IssuePoint[]>(() =>
    this.issues()
      .filter((i) => i.mapLatitude && i.mapLongitude)
      .map((i) => ({
        id: i.id,
        title: i.title,
        categorySlug: i.categorySlug,
        categoryName: i.categoryName,
        categoryIcon: i.categoryIcon,
        status: i.displayStatus,
        severity: i.severity,
        districtName: i.districtName,
        photoUrl: i.photoUrl,
        latitude: i.mapLatitude as number,
        longitude: i.mapLongitude as number,
        acId: i.acId,
        acName: i.acName,
        approximate: i.approximate
      }))
  );

  ngOnInit(): void {
    this.issuesApi.categories().subscribe({ next: (c) => this.categories.set(c), error: () => {} });
    if (this.presetCategory()) this.category = this.presetCategory();
    // Deep links into the queue (the insights "Open queue" action passes
    // ?districtId=…): seed the filters from the URL once.
    const qp = this.route.snapshot.queryParamMap;
    const did = Number(qp.get('districtId'));
    if (Number.isInteger(did) && did > 0) this.districtId = did;
    const st = qp.get('status');
    if (st && ['unverified', 'verified', 'fix_pending', 'resolved', 'disputed'].includes(st)) this.status = st;
    const sla = qp.get('sla');
    if (sla === 'breached' || sla === 'due_soon' || sla === 'unacknowledged') this.slaState = sla;
    if (this.enableSavedViews()) this.customViews.set(this.loadCustomViews());
    this.reload();
  }

  private filter(offset: number): IssueListFilter {
    return {
      status: this.status || undefined,
      category: this.category || undefined,
      sort: this.sort,
      districtId: this.districtId,
      slaState: this.slaState || undefined,
      limit: this.pageSize,
      offset
    };
  }

  /** Handler for every filter control (status/category/sort/district/slaState) —
   *  same as reload() but named for template clarity now there's more than one filter. */
  onFilterChange(): void {
    this.reload();
  }

  /** Filters changed: back to page 1 and drop the selection. */
  reload(): void {
    this.selected.set(new Set());
    this.bulkNote = '';
    this.fetchPage(1);
  }

  goPage(page: number): void {
    if (page < 1 || this.loading()) return;
    this.fetchPage(page);
  }

  private fetchPage(page: number): void {
    this.loading.set(true);
    this.failed.set(false);
    this.fetch()(this.filter((page - 1) * this.pageSize)).subscribe({
      next: (items) => {
        this.page.set(page);
        this.issues.set(items);
        this.hasMore.set(items.length === this.pageSize);
        this.loading.set(false);
      },
      error: () => {
        this.issues.set([]);
        this.hasMore.set(false);
        this.failed.set(true);
        this.loading.set(false);
      }
    });
  }

  open(id: number): void {
    void this.router.navigate([this.detailBase(), id]);
  }

  // ── Bulk selection ─────────────────────────────────────────────────────────

  toggleSelected(id: number): void {
    this.selected.update((cur) => {
      const next = new Set(cur);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  toggleSelectAll(): void {
    const page = this.issues();
    this.selected.update((cur) => {
      if (page.every((i) => cur.has(i.id))) {
        // Everything on the page is selected — clear just this page's ids.
        const next = new Set(cur);
        for (const i of page) next.delete(i.id);
        return next;
      }
      const next = new Set(cur);
      for (const i of page) next.add(i.id);
      return next;
    });
  }

  clearSelection(): void {
    this.selected.set(new Set());
    this.bulkNote = '';
  }

  bulkApply(status: string): void {
    const ids = Array.from(this.selected());
    if (ids.length === 0 || this.bulkBusy()) return;
    this.bulkBusy.set(true);
    this.officialApi.bulkStatus(ids, status, this.bulkNote.trim()).subscribe({
      next: (r) => {
        const updated = r.updated?.length ?? 0;
        const skipped = r.skipped?.length ?? 0;
        this.toast.success(
          skipped > 0
            ? `${updated} ${this.i18n.t('updated')}, ${skipped} ${this.i18n.t('skipped.')}`
            : `${updated} ${this.i18n.t('updated.')}`
        );
        this.bulkBusy.set(false);
        this.reload();
      },
      error: () => {
        this.bulkBusy.set(false);
        this.toast.error(this.i18n.t('Could not update the selected issues. Please try again.'));
      }
    });
  }

  // ── Saved views ────────────────────────────────────────────────────────────

  private currentViewFilter(): SavedViewFilter {
    return { status: this.status, category: this.category, sort: this.sort, districtId: this.districtId };
  }

  private sameFilter(a: SavedViewFilter, b: SavedViewFilter): boolean {
    return a.status === b.status && a.category === b.category && a.sort === b.sort && a.districtId === b.districtId;
  }

  /** Apply a chip's filter combo and reload the queue. */
  applyView(v: SavedView): void {
    this.status = v.filter.status;
    this.category = v.filter.category;
    this.sort = v.filter.sort;
    this.districtId = v.filter.districtId;
    this.reload();
  }

  applyViewByName(name: string): void {
    const v = this.allViews().find((x) => x.name === name);
    if (v) this.applyView(v);
  }

  /** Name + persist the active filter combo as a custom view for this queue. */
  async saveCurrentView(): Promise<void> {
    if (!this.isBrowser) return;
    const name = await this.prompt.ask({
      title: this.i18n.t('Save current view'),
      message: this.i18n.t('Saves the current filters as a chip above the queue, on this device.'),
      label: this.i18n.t('Name this view'),
      confirmLabel: this.i18n.t('Save'),
      maxLength: 40,
    });
    if (!name) return;
    const view: SavedView = { name, filter: this.currentViewFilter() };
    const next = [...this.customViews().filter((v) => v.name !== name), view];
    this.customViews.set(next);
    this.persistCustomViews(next);
    this.toast.success(this.i18n.t('View saved'));
  }

  private storageKey(): string {
    return `queue-views:${this.detailBase()}`;
  }

  private loadCustomViews(): SavedView[] {
    if (!this.isBrowser) return [];
    try {
      const raw = window.localStorage.getItem(this.storageKey());
      return raw ? (JSON.parse(raw) as SavedView[]) : [];
    } catch {
      return [];
    }
  }

  private persistCustomViews(views: SavedView[]): void {
    if (!this.isBrowser) return;
    try {
      window.localStorage.setItem(this.storageKey(), JSON.stringify(views));
    } catch {
      // localStorage unavailable (private mode / quota) — the view still applies this session.
    }
  }

  // ── CSV export ─────────────────────────────────────────────────────────────

  exportCsv(): void {
    if (this.exporting() || !this.isBrowser) return;
    this.exporting.set(true);
    // Export the full filtered set — no pagination limit/offset (those are for the on-screen list).
    const filter: IssueListFilter = {
      status: this.status || undefined,
      category: this.category || undefined,
      sort: this.sort,
      districtId: this.districtId
    };
    this.officialApi.exportCsv(filter).subscribe({
      next: (blob) => {
        const url = window.URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = 'department-queue.csv';
        a.click();
        window.URL.revokeObjectURL(url);
        this.exporting.set(false);
      },
      error: () => {
        this.exporting.set(false);
        this.toast.error(this.i18n.t('Could not export the queue. Please try again.'));
      }
    });
  }
}
