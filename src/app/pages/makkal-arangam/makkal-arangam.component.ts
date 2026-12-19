import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed, toObservable, toSignal } from '@angular/core/rxjs-interop';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { LucideFilter } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmLabel } from '@spartan-ng/helm/label';
import { HlmSheetImports } from '@spartan-ng/helm/sheet';
import { catchError, of, switchMap } from 'rxjs';
import { AuthService } from '../../core/auth/auth.service';
import { DepartmentService } from '../../core/departments/department.service';
import { JurisdictionService } from '../../core/jurisdiction/jurisdiction.service';
import {
  PETITION_STAGES, PetitionPage, PetitionQuery, PetitionService, PetitionSort, PetitionStage,
} from '../../core/petitions/petition.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent } from '../../ui/directory-page.component';
import { FilterChipOption, FilterChipsComponent } from '../../ui/filter-chips.component';
import { FilterTagComponent } from '../../ui/filter-tag.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { urlListState } from '../../ui/list-query';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PagerComponent } from '../../ui/pager.component';
import { SelectDirective } from '../../ui/select.directive';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { ConsultationsSectionComponent } from './consultations-section.component';
import { PetitionIndependenceComponent } from './petition-independence.component';
import { PetitionPatch, PetitionSignComponent } from './petition-sign.component';
import { authorLabel, communityGoal, dateLabel, districtCountLabel, placeLabel, statusPill } from './petition-view';
import { injectPetitionsI18n } from './petitions.i18n';

const PAGE_SIZES = [12, 24, 48] as const;
const STATUS_FILTERS = ['gathering', 'response_requested', 'replied', 'accepted', 'implemented', 'declined'];

/** English i18n keys of the stage select. */
const STAGE_LABELS: Record<PetitionStage, string> = {
  below_goal: 'Below the first community goal',
  community: 'Reached a community goal',
  official_10k: '10,000 or more (G.O. number)',
  official_5l: '5,00,000 or more (G.O. number)',
};

/** The selects that move into the filter sheet on a phone. */
type ExtraFilter = 'district' | 'department' | 'topic' | 'stage';
const EXTRA_FILTERS: readonly ExtraFilter[] = ['district', 'department', 'topic', 'stage'];

interface Option {
  value: string;
  label: string;
}

interface AppliedFilter {
  key: 'q' | ExtraFilter;
  label: string;
}

/**
 * /makkal-arangam — the public petitions as a dashboard on `ui-directory-page`:
 * the numbers, status chips, the applied filters, search and selects (place,
 * department, topic, stage, sort), then one server page of petition cards
 * (`?q=&status=&district=&department=&topic=&stage=&sort=&page=&size=`).
 * `district` is a district id or "statewide" (a district also lists the
 * petitions across several districts that name it); `status=mine` lists the
 * viewer's own. On a phone the four selects move into a bottom sheet with
 * Apply and Reset; search and sort stay in the bar. Open policy consultations
 * follow when there are any.
 *
 * The numbers are counts of people and petitions only — never money.
 */
@Component({
  selector: 'app-makkal-arangam',
  imports: [
    RouterLink, LucideFilter, HlmBadge, HlmButton, HlmLabel, HlmSheetImports, AsyncComponent,
    DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent, FilterChipsComponent, FilterTagComponent,
    ListCardComponent, PageHeaderComponent, PagerComponent, SelectDirective, StatTileComponent,
    ConsultationsSectionComponent, PetitionIndependenceComponent, PetitionSignComponent,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-directory-page>
      <ui-page-header class="dp-head"
        [title]="i18n.t('NammaTN Makkal Arangam')"
        [subtitle]="i18n.lang() === 'ta' ? '' : 'நம்ம TN மக்கள் அரங்கம்'"
        [description]="i18n.t('Start a public petition, sign others, and see replies recorded from departments.')">
        <a actions hlmBtn size="sm" routerLink="/makkal-arangam/new">{{ i18n.t('Start a petition') }}</a>
      </ui-page-header>

      <app-petition-independence class="dp-notice" />

      <div class="dp-kpis" role="group" [attr.aria-label]="i18n.t('Summary')">
        <ui-stat-tile [loading]="!data() && !failed()" [value]="fmt(data()?.summary?.petitions)" [label]="i18n.t('Petitions')"
          [hint]="districtsHint()" />
        <ui-stat-tile [loading]="!data() && !failed()" [value]="fmt(data()?.summary?.signatures)" [label]="i18n.t('Signatures')" />
        <ui-stat-tile [loading]="!data() && !failed()" [value]="fmt(data()?.summary?.reachedGoal)"
          [label]="i18n.t('Reached a community goal')" tone="pending" />
        <ui-stat-tile [loading]="!data() && !failed()" [value]="fmt(data()?.summary?.answered)" [label]="i18n.t('Answered')"
          tone="resolved" />
      </div>

      <ui-filter-chips class="dp-chips" controlled [options]="chips()" [value]="chip()" (picked)="setStatus($event)"
        [ariaLabel]="i18n.t('Status')" />

      @if (applied().length) {
        <div class="dp-applied" role="group" [attr.aria-label]="i18n.t('Applied filters')">
          @for (a of applied(); track a.key) {
            <ui-filter-tag [removeLabel]="i18n.tf('Remove filter: {name}', { name: a.label })" (remove)="unset(a.key)">{{ a.label }}</ui-filter-tag>
          }
          <button hlmBtn variant="ghost" size="sm" type="button" (click)="clearFilters()">{{ i18n.t('Clear filters') }}</button>
        </div>
      }

      <ui-directory-toolbar class="dp-toolbar" [query]="list.get('q')" (queryChange)="list.setFilters({ q: $event }, { replace: true })"
        [placeholder]="i18n.t('Search petitions…')">
        <select hlmSelect class="ma-wide" [attr.aria-label]="i18n.t('Place')" (change)="list.setFilters({ district: $any($event.target).value })">
          @for (o of placeOptions(); track o.value) { <option [value]="o.value" [selected]="list.get('district') === o.value">{{ o.label }}</option> }
        </select>
        <select hlmSelect class="ma-wide" [attr.aria-label]="i18n.t('Department')" (change)="list.setFilters({ department: $any($event.target).value })">
          @for (o of departmentOptions(); track o.value) { <option [value]="o.value" [selected]="list.get('department') === o.value">{{ o.label }}</option> }
        </select>
        <select hlmSelect class="ma-wide" [attr.aria-label]="i18n.t('Topic')" (change)="list.setFilters({ topic: $any($event.target).value })">
          @for (o of topicOptions(); track o.value) { <option [value]="o.value" [selected]="list.get('topic') === o.value">{{ o.label }}</option> }
        </select>
        <select hlmSelect class="ma-wide" [attr.aria-label]="i18n.t('Stage')" (change)="list.setFilters({ stage: $any($event.target).value })">
          @for (o of stageOptions(); track o.value) { <option [value]="o.value" [selected]="stage() === o.value">{{ o.label }}</option> }
        </select>

        <hlm-sheet side="bottom" class="ma-narrow">
          <button hlmSheetTrigger hlmBtn variant="outline" type="button" class="ma-filters-btn" (click)="openFilters()"
            [attr.aria-label]="extraCount() ? i18n.tf('Filters ({n} applied)', { n: extraCount() }) : null">
            <svg lucideFilter class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Filters') }}
            @if (extraCount()) { <span hlmBadge variant="brand" aria-hidden="true">{{ extraCount() }}</span> }
          </button>
          <hlm-sheet-content *hlmSheetPortal="let ctx" class="ma-sheet" [closeLabel]="i18n.t('Close')">
            <hlm-sheet-header>
              <h2 hlmSheetTitle>{{ i18n.t('Filters') }}</h2>
            </hlm-sheet-header>
            <div class="ma-sheet-fields">
              <label hlmLabel class="ma-field">{{ i18n.t('Place') }}
                <select hlmSelect (change)="setDraft('district', $any($event.target).value)">
                  @for (o of placeOptions(); track o.value) { <option [value]="o.value" [selected]="draft().district === o.value">{{ o.label }}</option> }
                </select>
              </label>
              <label hlmLabel class="ma-field">{{ i18n.t('Department') }}
                <select hlmSelect (change)="setDraft('department', $any($event.target).value)">
                  @for (o of departmentOptions(); track o.value) { <option [value]="o.value" [selected]="draft().department === o.value">{{ o.label }}</option> }
                </select>
              </label>
              <label hlmLabel class="ma-field">{{ i18n.t('Topic') }}
                <select hlmSelect (change)="setDraft('topic', $any($event.target).value)">
                  @for (o of topicOptions(); track o.value) { <option [value]="o.value" [selected]="draft().topic === o.value">{{ o.label }}</option> }
                </select>
              </label>
              <label hlmLabel class="ma-field">{{ i18n.t('Stage') }}
                <select hlmSelect (change)="setDraft('stage', $any($event.target).value)">
                  @for (o of stageOptions(); track o.value) { <option [value]="o.value" [selected]="draft().stage === o.value">{{ o.label }}</option> }
                </select>
              </label>
            </div>
            <hlm-sheet-footer class="ma-sheet-foot">
              <button hlmBtn hlmSheetClose type="button" (click)="applyDraft()">{{ i18n.t('Apply') }}</button>
              <button hlmBtn hlmSheetClose variant="outline" type="button" (click)="resetExtras()">{{ i18n.t('Reset') }}</button>
            </hlm-sheet-footer>
          </hlm-sheet-content>
        </hlm-sheet>

        <select hlmSelect [attr.aria-label]="i18n.t('Sort')" (change)="list.setFilters({ sort: $any($event.target).value })">
          <option value="" [selected]="!list.get('sort')">{{ i18n.t('Most signatures') }}</option>
          <option value="new" [selected]="list.get('sort') === 'new'">{{ i18n.t('Newest') }}</option>
          <option value="near" [selected]="list.get('sort') === 'near'">{{ i18n.t('Close to a community goal') }}</option>
        </select>
      </ui-directory-toolbar>

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="4"
        [emptyText]="filtered() ? i18n.t('No petitions match these filters.') : i18n.t('No petitions yet — be the first.')"
        [errorText]="i18n.t('Could not load petitions.')" (retry)="reload()">
        @if (data(); as d) {
          <ui-result-count class="dp-count" [start]="(d.page - 1) * d.pageSize + 1" [end]="(d.page - 1) * d.pageSize + d.items.length"
            [total]="d.total" [noun]="i18n.t('petitions')" />
          <ul class="dp-grid" data-grid="people">
            @for (p of d.items; track p.id) {
              <li>
                <ui-list-card [title]="p.title" [description]="p.body" [link]="['/makkal-arangam', p.id]" [level]="2">
                  <ng-container badges>
                    <span hlmBadge [variant]="pill(p.displayStatus).variant">{{ i18n.t(pill(p.displayStatus).label) }}</span>
                    @if (p.departmentName) {
                      <span hlmBadge variant="outline" class="ma-dept" [attr.title]="i18n.pick(p.departmentName, p.departmentNameLocal)">{{ i18n.pick(p.departmentName, p.departmentNameLocal) }}</span>
                    }
                    @if (place(p, i18n); as where) { <span hlmBadge variant="outline">{{ where }}</span> }
                    @if (p.topic && p.topicName) { <span hlmBadge variant="secondary">{{ i18n.pick(p.topicName, p.topicNameLocal) }}</span> }
                  </ng-container>
                  <ng-container meta>
                    <span>{{ author(p, i18n) }}</span>
                    <span>{{ date(p.createdAt, i18n) }}</span>
                  </ng-container>
                  @if (p.displayStatus !== 'hidden') {
                    <app-petition-sign class="ma-sign" [petition]="p" (changed)="apply($event)" (stale)="reload()" />
                  }
                </ui-list-card>
              </li>
            }
          </ul>
          @if (pageCount() > 1 || list.pageSize() !== pageSizes[0]) {
            <ui-pager class="dp-pager" [page]="d.page" [hasMore]="d.page < pageCount()" [lastPage]="pageCount()" [busy]="loading()"
              [pageSize]="list.pageSize()" [pageSizes]="pageSizes" [sizeLabel]="i18n.t('Petitions per page')"
              (first)="list.go(1)" (prev)="list.go(d.page - 1)" (next)="list.go(d.page + 1)" (last)="list.go(pageCount())"
              (pageSizeChange)="list.setPageSize($event)" />
          }
        }
        @if (filtered()) {
          <button emptyActions hlmBtn variant="outline" size="sm" type="button" (click)="clearFilters()">{{ i18n.t('Clear filters') }}</button>
        }
      </ui-async>

      <app-consultations-section />
    </ui-directory-page>
  `,
  styles: [`
    /* Cards: a long title stops at two lines, like the text under it. */
    :host ::ng-deep .ui-lc-title {
      display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; overflow-wrap: anywhere;
    }
    /* The signature block sits at the foot of the card, level across a row. */
    :host ::ng-deep .ui-lc-body { align-self: stretch; }
    .ma-sign { margin-top: var(--ds-space-sm); }
    /* A long department name stops at the badge's width. */
    .ma-dept { display: inline-block; max-width: 100%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }

    /* Phones: the four selects live in the filter sheet; search and sort stay. */
    .ma-filters-btn { gap: var(--ds-space-2xs); }
    @media (max-width: 767.98px) {
      .ma-wide { display: none; }
      .ma-narrow { display: inline-flex; flex: 0 0 auto; }
    }
    @media (min-width: 768px) { .ma-narrow { display: none; } }

    /* The sheet renders in the overlay container: styled by class. */
    .ma-sheet { max-height: 85vh; overflow-y: auto; border-radius: var(--ds-radius-lg) var(--ds-radius-lg) 0 0; }
    .ma-sheet-fields { display: flex; flex-direction: column; gap: var(--ds-space-md); padding: 0 var(--ds-space-md); }
    .ma-field { display: flex; flex-direction: column; align-items: stretch; gap: var(--ds-space-2xs); }
    .ma-sheet-foot { flex-direction: row; }
    .ma-sheet-foot > [hlmBtn] { flex: 1 1 0; min-height: 2.75rem; }
  `],
})
export class MakkalArangamComponent {
  protected readonly auth = inject(AuthService);
  protected readonly i18n = injectPetitionsI18n();
  private readonly api = inject(PetitionService);
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);

  protected readonly pageSizes = PAGE_SIZES;
  protected readonly pill = statusPill;
  protected readonly place = placeLabel;
  protected readonly author = authorLabel;
  protected readonly date = dateLabel;

  readonly list = urlListState(
    { q: '', status: '', district: '', department: '', topic: '', stage: '', sort: '' },
    { pageSize: PAGE_SIZES[0], pageSizes: PAGE_SIZES },
  );

  readonly data = signal<PetitionPage | null>(null);
  readonly loading = signal(true);
  readonly failed = signal(false);
  private readonly version = signal(0);

  readonly districts = toSignal(inject(JurisdictionService).districts().pipe(catchError(() => of([]))), { initialValue: [] });
  readonly departments = toSignal(inject(DepartmentService).catalog().pipe(catchError(() => of([]))), { initialValue: [] });
  readonly topics = toSignal(this.api.topics().pipe(catchError(() => of([]))), { initialValue: [] });

  /** "My petitions" means nothing to a guest, so the URL value is ignored for one. */
  private readonly mine = computed(() => this.list.get('status') === 'mine' && this.auth.isAuthenticated());

  /** The stage in the URL, if it is one. */
  readonly stage = computed<PetitionStage | ''>(() => {
    const s = this.list.get('stage') as PetitionStage;
    return PETITION_STAGES.includes(s) ? s : '';
  });

  readonly chip = computed(() => {
    const status = this.list.get('status');
    if (this.mine()) return 'mine';
    return STATUS_FILTERS.includes(status) ? status : 'all';
  });

  readonly chips = computed<FilterChipOption[]>(() => {
    const out: FilterChipOption[] = [
      { value: 'all', label: this.i18n.t('All') },
      { value: 'gathering', label: this.i18n.t('Collecting signatures') },
      { value: 'response_requested', label: this.i18n.t('Community goal reached') },
      { value: 'replied', label: this.i18n.t('Reply recorded') },
      { value: 'accepted', label: this.i18n.t('Accepted') },
      { value: 'implemented', label: this.i18n.t('Implemented') },
      { value: 'declined', label: this.i18n.t('Declined') },
    ];
    if (this.auth.isAuthenticated()) out.push({ value: 'mine', label: this.i18n.t('My petitions') });
    return out;
  });

  readonly placeOptions = computed<Option[]>(() => [
    { value: '', label: this.i18n.t('All Tamil Nadu') },
    { value: 'statewide', label: this.i18n.t('Statewide petitions') },
    ...this.districts().map((d) => ({ value: '' + d.id, label: this.i18n.pick(d.name, d.nameLocal) })),
  ]);

  readonly departmentOptions = computed<Option[]>(() => [
    { value: '', label: this.i18n.t('All departments') },
    ...this.departments().map((d) => ({ value: d.id, label: this.i18n.pick(d.name, d.nameLocal) })),
  ]);

  readonly topicOptions = computed<Option[]>(() => [
    { value: '', label: this.i18n.t('All topics') },
    ...this.topics().map((t) => ({ value: t.slug, label: this.i18n.pick(t.name, t.nameLocal) })),
  ]);

  readonly stageOptions = computed<Option[]>(() => [
    { value: '', label: this.i18n.t('Any stage') },
    ...PETITION_STAGES.map((s) => ({ value: s, label: this.i18n.t(STAGE_LABELS[s]) })),
  ]);

  /** The search and the four selects, as removable tags (the status has its chips). */
  readonly applied = computed<AppliedFilter[]>(() => {
    const f = this.list.filters();
    const out: AppliedFilter[] = [];
    if (f.q.trim()) out.push({ key: 'q', label: `“${f.q.trim()}”` });
    const named = (options: Option[], value: string) => options.find((o) => o.value === value)?.label ?? value;
    if (f.district) out.push({ key: 'district', label: named(this.placeOptions(), f.district) });
    if (f.department) out.push({ key: 'department', label: named(this.departmentOptions(), f.department) });
    if (f.topic) out.push({ key: 'topic', label: named(this.topicOptions(), f.topic) });
    if (this.stage()) out.push({ key: 'stage', label: named(this.stageOptions(), this.stage()) });
    return out;
  });

  /** How many of the sheet's filters are set (the badge on the phone's Filters button). */
  readonly extraCount = computed(() => this.applied().filter((a) => a.key !== 'q').length);

  readonly filtered = computed(() => {
    const f = this.list.filters();
    return !!(f.q || f.status || f.district || f.department || f.topic || this.stage());
  });

  /** "12 districts" under the petitions total. */
  readonly districtsHint = computed(() => {
    const n = this.data()?.summary?.districts;
    return n ? districtCountLabel(n, this.i18n) : '';
  });

  /** The filter sheet's choices until Apply. */
  readonly draft = signal<Record<ExtraFilter, string>>({ district: '', department: '', topic: '', stage: '' });

  private readonly query = computed<PetitionQuery>(() => {
    const f = this.list.filters();
    const chip = this.chip();
    const sort: PetitionSort = f.sort === 'new' || f.sort === 'near' ? f.sort : 'top';
    return {
      q: f.q, district: f.district, department: f.department, topic: f.topic, stage: this.stage(), sort,
      status: chip === 'all' || chip === 'mine' ? '' : chip,
      mine: chip === 'mine',
      page: this.list.page(), pageSize: this.list.pageSize(),
    };
  });

  readonly pageCount = computed(() => {
    const d = this.data();
    return d ? Math.max(1, Math.ceil(d.total / d.pageSize)) : 1;
  });

  readonly state = computed<AsyncState>(() => {
    if (this.failed()) return 'error';
    const d = this.data();
    if (!d) return 'loading';
    return d.items.length ? 'ready' : 'empty';
  });

  constructor() {
    const request = computed(() => ({ query: this.query(), version: this.version() }));
    toObservable(request).pipe(
      switchMap(({ query }) => {
        this.loading.set(true);
        this.failed.set(false);
        return this.api.list(query).pipe(catchError(() => of(null)));
      }),
      takeUntilDestroyed(),
    ).subscribe((page) => this.show(page));
  }

  private show(page: PetitionPage | null): void {
    this.loading.set(false);
    if (!page) {
      this.data.set(null);
      this.failed.set(true);
      return;
    }
    // A page past the end (an old link, or the last card just withdrawn).
    const last = Math.max(1, Math.ceil(page.total / page.pageSize));
    if (!page.items.length && page.total > 0 && page.page > last) {
      void this.router.navigate([], {
        relativeTo: this.route, queryParams: { page: last > 1 ? last : null }, queryParamsHandling: 'merge', replaceUrl: true,
      });
      return;
    }
    this.data.set(page);
  }

  protected fmt(n: number | undefined): string {
    return n === undefined ? '—' : n.toLocaleString('en-IN');
  }

  setStatus(value: string): void {
    this.list.setFilters({ status: value === 'all' ? '' : value });
  }

  unset(key: AppliedFilter['key']): void {
    this.list.setFilters({ [key]: '' } as Partial<Record<AppliedFilter['key'], string>>);
  }

  /** Every filter and the search go; the sort stays. */
  clearFilters(): void {
    this.list.setFilters({ q: '', status: '', district: '', department: '', topic: '', stage: '' });
  }

  openFilters(): void {
    const f = this.list.filters();
    this.draft.set({ district: f.district, department: f.department, topic: f.topic, stage: this.stage() });
  }

  setDraft(key: ExtraFilter, value: string): void {
    this.draft.update((d) => ({ ...d, [key]: value }));
  }

  /** One URL change for all four, so the list loads once and starts at page 1. */
  applyDraft(): void {
    this.list.setFilters({ ...this.draft() });
  }

  resetExtras(): void {
    this.list.setFilters(Object.fromEntries(EXTRA_FILTERS.map((k) => [k, ''])) as Record<ExtraFilter, string>);
  }

  reload(): void {
    this.version.update((v) => v + 1);
  }

  /** Put a signature change into the card and the signatures total. */
  apply(patch: PetitionPatch): void {
    this.data.update((d) => {
      const old = d?.items.find((p) => p.id === patch.id);
      if (!d || !old) return d;
      const delta = (patch.signatureCount ?? old.signatureCount) - old.signatureCount;
      return {
        ...d,
        summary: { ...d.summary, signatures: d.summary.signatures + delta },
        items: d.items.map((p) => {
          if (p.id !== patch.id) return p;
          const next = { ...p, ...patch };
          return { ...next, goal: communityGoal(next) };
        }),
      };
    });
  }
}
