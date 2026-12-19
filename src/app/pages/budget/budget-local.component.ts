import { Component, computed, effect, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { RouterLink } from '@angular/router';
import { forkJoin } from 'rxjs';
import { LucideSearch } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { BudgetTransparencyService } from '../../core/budget/budget-transparency.service';
import { BudgetAnnouncement, BudgetDistrictSummary } from '../../core/budget/budget-transparency.models';
import { BudgetStateStore } from '../../core/budget/budget-state.store';
import { stageDef } from '../../core/announcements/delivery-stages';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { InputDirective } from '../../ui/input.directive';
import { matchesQuery } from '../../ui/list-query';
import { NoticeComponent } from '../../ui/notice.component';
import { PanelComponent } from '../../ui/panel.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SelectDirective } from '../../ui/select.directive';
import { StatTileComponent } from '../../ui/stat-tile.component';

/** English label key for an announcement's delivery status (translate with i18n.t). */
export function announcementStatusLabel(v: string): string {
  return v === 'initial_allocation' ? 'Initial allocation' : v === 'budgeted' ? 'Budgeted' : 'Announced';
}

/** "Chennai, Madurai +2" style district scope from slugs (title-cased). */
export function districtScopeNames(slugs: readonly string[], more: (n: number) => string): string {
  const names = slugs.slice(0, 3).map((slug) => slug.split('-').map((p) => p.charAt(0).toUpperCase() + p.slice(1)).join(' '));
  return names.join(', ') + (slugs.length > 3 ? ` ${more(slugs.length - 3)}` : '');
}

/**
 * /budget/local — "My district": the evidence rule, a district picker
 * (`hlmSelect`) + search, the selected district's KPI tiles and mapped /
 * shared announcements, and the 38-district coverage table (`ui-data-table`).
 * A complete district budget is never inferred from a statewide total.
 */
@Component({
  selector: 'app-budget-local',
  standalone: true,
  imports: [
    RouterLink, LucideSearch, HlmButton, AsyncComponent, DataTableComponent, DataTableCellDirective, InputDirective,
    NoticeComponent, PanelComponent, SelectDirective, SourceNoteComponent, StatTileComponent,
  ],
  template: `
    <div class="db-body">
      <p class="db-lead">
        <strong>{{ i18n.t('My district budget') }}</strong> —
        {{ i18n.t('See the announcements whose speech wording names your district, including multi-district programmes, exact named-item amounts and verified works. A complete district budget is never inferred from a statewide total.') }}
      </p>

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="3"
        [errorText]="i18n.t('Could not load district budget coverage.')" (retry)="reload()">
        <div class="db-body">
          <ui-source-note [sources]="[{ label: i18n.t('Open district delivery map'), link: '/announcements/map', queryParams: { layer: 'budget', year: store.selectedYear() } }]">
            <p class="bt-note"><strong>{{ i18n.t('Evidence rule') }}:</strong>
            {{ i18n.t('District-level allocations are not published as a complete split. Named single- and multi-district announcements are mapped from the selected year’s source; shared current-year context remains pooled and non-additive, and exact district amounts are shown only where the source states them.') }}</p>
          </ui-source-note>

          @if (!hasMappedEvidence()) {
            <ui-notice tone="warn" [title]="i18n.tf('No district-mapped budget evidence is published for {year}.', { year: store.selectedYear() })">
              {{ i18n.t('The 38 district records remain available as navigation shells, but amounts and announcements from another year are not carried into this selection.') }}
            </ui-notice>
          }

          <div class="bt-toolbar">
            <label for="bl-district" class="bl-label">{{ i18n.t('Choose a district') }}</label>
            <select hlmSelect id="bl-district" class="bl-select" (change)="selectedSlug.set($any($event.target).value)">
              <option value="" [selected]="!selectedSlug()">{{ i18n.t('All districts') }}</option>
              @for (d of districts(); track d.districtSlug) {
                <option [value]="d.districtSlug" [selected]="d.districtSlug === selectedSlug()">{{ d.districtName }}</option>
              }
            </select>
            <div class="bt-search">
              <svg lucideSearch class="bt-search__icon" aria-hidden="true"></svg>
              <input hlmInput type="search" class="bt-search__input" [value]="query()" (input)="query.set($any($event.target).value)"
                [placeholder]="i18n.t('Search district…')" [attr.aria-label]="i18n.t('Search districts')" />
            </div>
          </div>

          @if (selected(); as d) {
            <ui-panel [level]="2" [title]="d.districtName" [description]="i18n.t('Selected district')">
              <a actions hlmBtn variant="outline" size="sm" [routerLink]="['/districts', d.districtSlug]">{{ i18n.t('District profile') }}</a>
              <a actions hlmBtn variant="outline" size="sm" routerLink="/announcements/map"
                [queryParams]="{ layer: 'budget', district: d.districtSlug, year: store.selectedYear() }">{{ i18n.t('Open delivery map') }}</a>
              @if (d.note) { <p class="bt-note">{{ d.note }}</p> }
              <div class="db-kpis">
                <ui-stat-tile wrap [unavailable]="d.districtAllocation == null" [label]="i18n.t('Published district allocation')" [value]="districtAllocationLabel(d)"
                  [hint]="i18n.t('Complete district split is not stated')" />
                <ui-stat-tile wrap [label]="i18n.t('Shared current-year context')" [value]="formatCr(d.sharedCurrentYearProvision)"
                  [hint]="d.sharedAnnouncementCount + ' ' + i18n.t('announcements · not additive by district')" />
                <ui-stat-tile wrap [label]="i18n.t('Mapped announcements')" [value]="d.districtAnnouncementCount"
                  [hint]="d.districtPooledAnnouncementCount + ' ' + i18n.t('pooled') + ' · ' + formatCr(d.districtRbeAmount) + ' ' + i18n.t('exact named-item allocation')" />
                <ui-stat-tile wrap [label]="i18n.t('Verified local works')" [value]="d.districtWorks"
                  [hint]="formatCr(d.districtWorkRbeAmount) + ' ' + i18n.t('source-linked allocation')" />
              </div>
            </ui-panel>

            <div class="db-grid">
              <ui-panel [level]="2" [title]="i18n.tf('{district} announcements', { district: d.districtName })"
                [description]="d.districtAnnouncementCount + ' ' + i18n.t('mapped')">
                <a actions hlmBtn variant="outline" size="sm" routerLink="/announcements" [queryParams]="{ type: 'budget', district: d.districtSlug, year: store.selectedYear() }">{{ i18n.t('Open in commitments & delivery') }}</a>
                @if (selectedAnnouncements().length) {
                  <ul class="bl-rows">
                    @for (a of selectedAnnouncements(); track a.registryId) {
                      <li class="bl-row">
                        <span class="bl-row__text">
                          <strong>{{ a.title }}</strong>
                          <small>{{ a.departmentName }} · {{ districtAnnouncementLabel(a) }} · {{ stageLabel(a) }}</small>
                        </span>
                        <span class="bl-row__amount num">{{ formatCr(a.currentYearProvision ?? a.districtAllocation ?? a.rbeAmount) }}</span>
                      </li>
                    }
                  </ul>
                } @else {
                  <p class="bt-note">{{ i18n.tf('No announcement in the reviewed registry names {district} or a named multi-district scope containing it.', { district: d.districtName }) }}</p>
                }
              </ui-panel>

              <ui-panel [level]="2" [title]="i18n.t('Shared announcements')"
                [description]="d.sharedAnnouncementCount + ' ' + i18n.t('not named to one district')">
                <a actions hlmBtn variant="outline" size="sm" routerLink="/announcements" [queryParams]="{ type: 'budget', year: store.selectedYear() }">{{ i18n.t('View all shared items') }}</a>
                <ul class="bl-rows">
                  @for (a of sharedAnnouncementPreview(); track a.registryId) {
                    <li class="bl-row">
                      <span class="bl-row__text">
                        <strong>{{ a.title }}</strong>
                        <small>{{ a.geography }} · {{ stageLabel(a) }}</small>
                      </span>
                      <span class="bl-row__amount num">{{ formatCr(a.currentYearProvision) }}</span>
                    </li>
                  }
                </ul>
              </ui-panel>
            </div>
          }

          <ui-panel [level]="2" [title]="i18n.tf('{n}-district announcement and allocation coverage', { n: districts().length })"
            [description]="filtered().length + ' ' + i18n.t('shown')">
            <ui-data-table [columns]="columns()" [rows]="filtered()" [rowKey]="districtKey" [paginate]="false"
              [caption]="i18n.tf('{n}-district announcement and allocation coverage', { n: districts().length })"
              [emptyText]="i18n.t('No district matches this search.')">
              <ng-template uiCell="district" let-d>
                <span class="bl-cell">
                  <button hlmBtn variant="link" size="sm" type="button" class="bl-pick" [attr.aria-pressed]="d.districtSlug === selectedSlug()"
                    (click)="selectedSlug.set(d.districtSlug)">{{ d.districtName }}</button>
                  <small>{{ d.statewideInitiatives }} {{ i18n.t('statewide-tagged') }}</small>
                </span>
              </ng-template>
              <ng-template uiCell="allocation" let-d>
                <span class="bl-cell bl-cell--end"><strong>{{ districtAllocationLabel(d) }}</strong><small>{{ i18n.t('complete split not stated') }}</small></span>
              </ng-template>
              <ng-template uiCell="shared" let-d>
                <span class="bl-cell bl-cell--end">{{ formatCr(d.sharedCurrentYearProvision) }}<small>{{ d.sharedAnnouncementCount }} {{ i18n.t('shared · not additive') }}</small></span>
              </ng-template>
              <ng-template uiCell="mapped" let-d>
                <span class="bl-cell bl-cell--end">{{ d.districtAnnouncementCount }}<small>{{ d.districtPooledAnnouncementCount }} {{ i18n.t('pooled') }} · {{ formatCr(d.districtRbeAmount) }} {{ i18n.t('exact') }}</small></span>
              </ng-template>
              <ng-template uiCell="works" let-d>
                <span class="bl-cell bl-cell--end">{{ d.districtWorks }}<small>{{ formatCr(d.districtWorkRbeAmount) }}</small></span>
              </ng-template>
            </ui-data-table>
            <ui-source-note foot compact>
              <p class="bt-note"><strong>{{ i18n.t('How to read this:') }}</strong>
              {{ i18n.t('“Published allocation” is deliberately not a per-district number until Finance publishes one. “Mapped announcements” includes every speech item that explicitly names this district or a named multi-district scope containing it. Shared and pooled programme totals are context only and are never divided between districts; exact named-item allocations appear only where the speech states them.') }}</p>
            </ui-source-note>
          </ui-panel>
          <nav class="db-related" [attr.aria-label]="i18n.t('Related')">
            <a hlmBtn variant="link" size="sm" routerLink="/tamil-nadu/districts">{{ i18n.t('Explore districts') }}</a>
          </nav>
        </div>
      </ui-async>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrls: ['./budget-common.css'],
  styles: [`
    .bl-label { font-size: var(--ds-text-label); font-weight: var(--ds-text-label-weight); color: var(--text-secondary); white-space: nowrap; }
    .bl-select { flex: 0 1 15rem; width: auto; min-width: 11rem; }
    .bl-rows { display: flex; flex-direction: column; margin: 0; padding: 0; list-style: none; }
    .bl-row {
      display: flex; align-items: flex-start; justify-content: space-between; gap: var(--ds-space-sm);
      padding: var(--ds-space-sm) 0; border-bottom: 1px solid var(--border-soft);
    }
    .bl-row:last-child { border-bottom: 0; }
    .bl-row__text { display: flex; flex-direction: column; gap: 0.15rem; min-width: 0; }
    .bl-row__text strong { font-size: var(--ds-text-meta); font-weight: 600; line-height: 1.35; color: var(--text-primary); }
    .bl-row__text small { font-size: var(--ds-text-micro); font-weight: 400; line-height: 1.35; color: var(--text-muted); }
    .bl-row__amount { font-size: var(--ds-text-meta); font-weight: 700; color: var(--text-primary); white-space: nowrap; }
    .bl-cell { display: flex; flex-direction: column; gap: 0.1rem; }
    .bl-cell--end { align-items: flex-end; }
    .bl-cell small { font-size: var(--ds-text-micro); color: var(--text-muted); }
    .bl-pick { height: auto; padding: 0; font-weight: 700; justify-content: flex-start; }
    .bl-pick[aria-pressed='true'] { text-decoration: underline; }
  `],
})
export class BudgetLocalComponent {
  readonly i18n = injectDashboardI18n();
  readonly store = inject(BudgetStateStore);
  private readonly service = inject(BudgetTransparencyService);
  readonly loading = signal(true);
  readonly error = signal(false);
  readonly districts = signal<BudgetDistrictSummary[]>([]);
  readonly announcements = signal<BudgetAnnouncement[]>([]);
  readonly selectedSlug = signal('');
  readonly query = signal('');
  private readonly reloadTick = signal(0);

  readonly state = computed<AsyncState>(() => this.loading() ? 'loading' : this.error() ? 'error' : 'ready');
  readonly selected = computed(() => this.districts().find((d) => d.districtSlug === this.selectedSlug()) ?? null);
  readonly filtered = computed(() => this.districts().filter((d) => matchesQuery(this.query(), d.districtName)));
  readonly selectedAnnouncements = computed(() => this.announcements().filter((a) => (a.districtSlugs ?? (a.districtSlug ? [a.districtSlug] : [])).includes(this.selectedSlug())));
  readonly sharedAnnouncementPreview = computed(() => this.announcements().filter((a) => (a.districtSlugs?.length ?? (a.districtSlug ? 1 : 0)) === 0).slice(0, 6));
  readonly hasMappedEvidence = computed(() => this.announcements().length > 0 || this.districts().some((district) =>
    district.districtAllocation != null || district.districtAnnouncementCount > 0 || district.districtWorks > 0
  ));

  readonly districtKey = (d: BudgetDistrictSummary) => d.districtSlug;
  readonly columns = computed<DataTableColumn<BudgetDistrictSummary>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    return [
      { key: 'district', header: t('District'), sortable: true, value: (d) => d.districtName },
      { key: 'allocation', header: t('Published allocation'), align: 'end', value: (d) => d.districtAllocation },
      { key: 'shared', header: t('Shared current-year context'), sortable: true, align: 'end', value: (d) => d.sharedCurrentYearProvision },
      { key: 'mapped', header: t('Mapped announcements'), sortable: true, align: 'end', value: (d) => d.districtAnnouncementCount },
      { key: 'works', header: t('Works'), sortable: true, align: 'end', value: (d) => d.districtWorks },
      { key: 'issues', header: t('Open issues'), sortable: true, align: 'end', value: (d) => d.openIssueCount },
    ];
  });

  constructor() {
    effect((onCleanup) => {
      const year = this.store.selectedYear();
      this.reloadTick();
      if (!year) return;
      this.loading.set(true);
      this.error.set(false);
      const request = forkJoin({ districts: this.service.districts(year), announcements: this.service.announcements(year) }).subscribe({
        next: ({ districts, announcements }) => {
          this.districts.set(districts);
          this.announcements.set(announcements);
          if (this.selectedSlug() && !districts.some((district) => district.districtSlug === this.selectedSlug())) this.selectedSlug.set('');
          this.loading.set(false);
        },
        error: () => { this.districts.set([]); this.announcements.set([]); this.error.set(true); this.loading.set(false); },
      });
      onCleanup(() => request.unsubscribe());
    });
  }

  reload(): void { this.reloadTick.update((n) => n + 1); }

  districtAllocationLabel(d: BudgetDistrictSummary): string { return d.districtAllocation == null ? this.i18n.t('Not published') : this.formatCr(d.districtAllocation); }
  formatCr(v: number | null | undefined): string { return v == null ? this.i18n.t('Not stated') : `₹${Math.round(v).toLocaleString('en-IN')} cr`; }
  /** Delivery stage (announced → funded from the speech; further only with an official document). */
  stageLabel(a: BudgetAnnouncement): string {
    const s = stageDef(a.stage ?? (a.currentYearProvision != null ? 'funded' : 'announced'));
    return this.i18n.lang() === 'ta' ? s.labelTa : s.label;
  }
  districtAnnouncementLabel(a: BudgetAnnouncement): string {
    const slugs = a.districtSlugs ?? (a.districtSlug ? [a.districtSlug] : []);
    const scope = districtScopeNames(slugs, (n) => this.i18n.tf('+{n} more', { n }));
    const amount = a.districtAllocation ?? a.currentYearProvision;
    if (a.districtAllocation != null) return `${scope} · ${this.i18n.t('exact')} ${this.formatCr(a.districtAllocation)}`;
    if (amount != null) return `${scope} · ${this.i18n.t('current-year')} ${this.formatCr(amount)} · ${this.i18n.t('pooled')}`;
    return `${scope} · ${this.i18n.t('pooled / split not stated')}`;
  }
}
