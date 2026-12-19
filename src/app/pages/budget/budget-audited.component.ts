import { ChangeDetectionStrategy, Component, DestroyRef, computed, inject, input, linkedSignal, signal } from '@angular/core';
import type { Subscription } from 'rxjs';
import { RouterLink } from '@angular/router';
import { LucideExternalLink, LucideInfo, provideLucideIcons } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { BudgetTransparencyService } from '../../core/budget/budget-transparency.service';
import { BarListComponent } from '../../shared/charts/bar-list.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent, type SourceLink } from '../../ui/dashboard/source-note.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn, type DataTableSort } from '../../ui/data-table.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { displayCase } from '../../ui/display-text';
import { NoticeComponent } from '../../ui/notice.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import {
  auditedSummary, grantLabelKey, lineLabelKeys, lineRows, pct1, supplementaryShare, topUnspent, trendBars, trendRows,
  type AuditedAccounts, type AuditedGrant, type AuditedLineRow, type AuditedYear,
} from './budget-audited';

/** Under ₹1 lakh provided and spent — a token entry. */
function isToken(l: { provision: number; actual: number }): boolean {
  return Math.abs(l.provision) < 0.01 && Math.abs(l.actual) < 0.01;
}

/** ₹ crore with paise-level detail for small lines (the accounts are in ₹ thousand). */
export function auditedCr(v: number | null | undefined): string {
  if (v == null) return '—';
  const a = Math.abs(v);
  const sign = v < 0 ? '−' : '';
  if (a >= 100000) return `${sign}₹${(a / 100000).toFixed(2)} L cr`;
  if (a >= 100) return `${sign}₹${Math.round(a).toLocaleString('en-IN')} cr`;
  if (a === 0) return '₹0';
  if (a < 0.01) return `${sign}<₹0.01 cr`;
  return `${sign}₹${a.toFixed(2)} cr`;
}

/**
 * "Given vs spent, audited" — CAG's Appropriation Accounts: for each grant,
 * what the Legislature authorised (original + supplementary), what was
 * actually spent, what was left unspent (or spent in excess) and what was
 * surrendered before the year closed. `mode="department"` shows one
 * department's grants with a line-by-line breakdown (department Budget tab);
 * `mode="state"` shows every grant, ranked, with links to the department
 * pages (/budget → Departments).
 *
 * Every edition on file can be picked (year chips); the same grants' totals
 * across those years are shown as a trend. `department` (slug) is needed on
 * a department page so another year loads that department's grants.
 */
@Component({
  selector: 'app-budget-audited',
  standalone: true,
  imports: [
    RouterLink, LucideExternalLink, HlmBadge, BarListComponent, DataTableComponent, DataTableCellDirective, FilterChipsComponent, NoticeComponent,
    PanelComponent, SourceNoteComponent, StatTileComponent,
  ],
  providers: [provideLucideIcons(LucideInfo)],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styles: [`
    :host { display: block; min-width: 0; }
    .ba-body { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }
    .ba-kpis { display: grid; grid-template-columns: repeat(auto-fit, minmax(11rem, 1fr)); gap: var(--ds-space-sm); }
    .ba-kpis > ui-stat-tile { min-width: 0; }
    @media (max-width: 30rem) { .ba-kpis { grid-template-columns: 1fr 1fr; } }
    .ba-subtitle { margin: 0; font-size: var(--ds-text-card-title); font-weight: 700; color: var(--text-primary); }
    .ba-num { font-variant-numeric: tabular-nums; white-space: nowrap; }
    .ba-excess { color: var(--status-critical-fg); }
    .ba-link { display: inline-flex; align-items: center; gap: var(--ds-space-2xs); color: var(--text-brand); font-weight: 600; text-decoration: none; }
    .ba-link:hover { text-decoration: underline; }
    .ba-link svg { width: 0.8rem; height: 0.8rem; flex-shrink: 0; }
    .ba-wrap { display: inline-block; min-width: min(14rem, 55vw); max-width: 28rem; white-space: normal; overflow-wrap: anywhere; }
    .ba-sub { display: block; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); font-weight: 400; }
    .ba-badge { margin-top: var(--ds-space-2xs); }
    .ba-explain { margin: 0; padding-left: 1.1rem; display: grid; gap: var(--ds-space-2xs); font-size: var(--ds-text-meta); line-height: 1.5; color: var(--text-secondary); }
  `],
  template: `
    @if (shown(); as acc) {
      <ui-panel [level]="2" [title]="i18n.t('Given vs spent, audited')"
        [description]="i18n.tf(mode() === 'state'
          ? 'CAG’s audited accounts for {year}: what the Assembly authorised for every grant, what was actually spent and what was left unspent.'
          : 'CAG’s audited accounts for {year}: what the Assembly authorised for this department’s grants, what was actually spent and what was left unspent.', { year: acc.year })">
        <div class="ba-body" [attr.aria-busy]="loading()">
          @if (acc.years.length > 1) {
            <ui-filter-chips controlled [options]="yearOptions()" [value]="acc.year" (picked)="pickYear($event)"
              [ariaLabel]="i18n.t('Accounts year')" />
          }
          @if (failed()) {
            <ui-notice tone="warn" [icon]="'info'">{{ i18n.tf('That year could not be loaded. Showing {year}.', { year: acc.year }) }}</ui-notice>
          }
          @if (acc.transcribed) {
            <ui-notice tone="muted" [icon]="'info'">{{ i18n.tf('CAG published the {year} accounts only as low-resolution scanned pages that OCR could not read reliably. The figures were typed from the page images, and every grant matches CAG’s printed summary and Grand Total. The PDF is the authority.', { year: acc.year }) }}</ui-notice>
          }
          @if (acc.readByOcr) {
            <ui-notice tone="muted" [icon]="'info'">{{ i18n.tf('CAG published the {year} accounts only as scanned pages. They were read by OCR, corrections were checked against the page images, and every grant matches CAG’s printed summary and Grand Total. The PDF is the authority.', { year: acc.year }) }}</ui-notice>
          }
          @if (own().length) {
          <div class="ba-kpis">
            <ui-stat-tile wrap [label]="i18n.t('Given (authorised)')" [value]="cr(sum().provision)"
              [hint]="i18n.t('Original budget plus supplementary grants')" />
            <ui-stat-tile wrap [label]="i18n.t('Actually spent')" [value]="cr(sum().actual)"
              [hint]="i18n.tf('{pct} of what was given', { pct: pct(sum().spentPct) })" />
            @if (sum().saving >= 0) {
              <ui-stat-tile wrap [label]="i18n.t('Left unspent')" [value]="cr(sum().saving)"
                [hint]="i18n.tf('{pct} of what was given', { pct: pct(sum().savingPct) })" />
            } @else {
              <ui-stat-tile wrap tone="critical" [label]="i18n.t('Spent above what was given')" [value]="cr(-sum().saving)"
                [hint]="i18n.t('An excess the Assembly has to regularise')" />
            }
            <ui-stat-tile wrap [label]="i18n.t('Surrendered before the year closed')" [value]="cr(sum().surrendered)"
              [hint]="i18n.t('Given back by March; unspent money lapses')" />
            <ui-stat-tile wrap [label]="i18n.t('Added during the year')" [value]="pct(supplementary())"
              [hint]="i18n.t('Supplementary grants, as a share of the original budget')" />
          </div>
          }
          @if (mode() === 'department' && hasStatewide()) {
            <ui-notice tone="muted" [icon]="'info'">
              {{ i18n.t('Pension, interest and debt repayment are statewide charges this department administers for the whole government. They are listed below but are not in the totals above.') }}
            </ui-notice>
          }

          @if (mode() === 'state' && top().length) {
            <h3 class="ba-subtitle">{{ i18n.t('Largest unspent amounts, ₹ crore') }}</h3>
            <app-bar-list [rows]="top()" colorVar="--brand" />
          }

          @if (mode() === 'state' || acc.grants.length > 1) {
            @if (mode() === 'department') { <h3 class="ba-subtitle">{{ i18n.t('By grant') }}</h3> }
            <ui-data-table [columns]="grantColumns()" [rows]="acc.grants" [rowKey]="byKey" [(sort)]="sort"
              [paginate]="mode() === 'state'" [pageSize]="10" [pageSizes]="[10, 25, 60]" [caption]="i18n.t('Given vs spent, audited')">
              <ng-template uiCell="grant" let-g>
                <span class="ba-wrap">
                  <a class="ba-link" [href]="g.pageUrl" target="_blank" rel="noopener noreferrer">{{ grantTitle(g) }}<svg lucideExternalLink aria-hidden="true"></svg></a>
                  @if (mode() === 'state' && g.departmentSlugs.length) {
                    <span class="ba-sub">@for (s of g.departmentSlugs; track s; let last = $last) {<a class="ba-link" [routerLink]="['/departments', s, 'budget']">{{ i18n.t('Department budget') }} →</a>@if (!last) { · }}</span>
                  }
                  @if (g.netOfRecoveries) { <span class="ba-sub">{{ i18n.t('Net of recoveries') }}</span> }
                  @if (g.statewideCharge) { <span hlmBadge variant="outline" class="ba-badge">{{ i18n.t('Statewide charge') }}</span> }
                </span>
              </ng-template>
              <ng-template uiCell="provision" let-g><span class="ba-num">{{ cr(g.provision) }}</span></ng-template>
              <ng-template uiCell="actual" let-g><span class="ba-num">{{ cr(g.actual) }}</span></ng-template>
              <ng-template uiCell="saving" let-g>
                <span class="ba-num" [class.ba-excess]="g.saving < 0">{{ g.saving < 0 ? cr(-g.saving) + ' ' + i18n.t('excess') : cr(g.saving) }}</span>
              </ng-template>
              <ng-template uiCell="savingPct" let-g><span class="ba-num" [class.ba-excess]="g.saving < 0">{{ pct(g.savingPct) }}</span></ng-template>
              <ng-template uiCell="surrendered" let-g><span class="ba-num">{{ cr(g.surrendered) }}</span></ng-template>
            </ui-data-table>
          }

          @if (mode() === 'department') {
            <h3 class="ba-subtitle">{{ i18n.t('Line by line') }}</h3>
            <ui-data-table [columns]="lineColumns()" [rows]="lines()" [rowKey]="byRowKey" [paginate]="false" [caption]="i18n.t('Line by line')">
              <ng-template uiCell="line" let-r>
                <span class="ba-wrap">
                  <a class="ba-link" [href]="r.grant.pageUrl" target="_blank" rel="noopener noreferrer">{{ lineLabel(r) }}<svg lucideExternalLink aria-hidden="true"></svg></a>
                  @if (acc.grants.length > 1 && r.grant.number) { <span class="ba-sub">{{ title(r.grant.name) }}</span> }
                  @if (r.grant.statewideCharge) { <span hlmBadge variant="outline" class="ba-badge">{{ i18n.t('Statewide charge') }}</span> }
                </span>
              </ng-template>
              <ng-template uiCell="original" let-r><span class="ba-num">{{ cr(r.original) }}</span></ng-template>
              <ng-template uiCell="supplementary" let-r><span class="ba-num">{{ cr(r.supplementary) }}</span></ng-template>
              <ng-template uiCell="provision" let-r><span class="ba-num">{{ cr(r.provision) }}</span></ng-template>
              <ng-template uiCell="actual" let-r><span class="ba-num">{{ cr(r.actual) }}</span></ng-template>
              <ng-template uiCell="saving" let-r>
                <span class="ba-num" [class.ba-excess]="r.saving < 0">{{ r.saving < 0 ? cr(-r.saving) + ' ' + i18n.t('excess') : cr(r.saving) }}</span>
                <span class="ba-sub">{{ pct(r.savingPct) }}</span>
              </ng-template>
              <ng-template uiCell="surrendered" let-r><span class="ba-num">{{ r.surrendered == null ? '—' : cr(r.surrendered) }}</span></ng-template>
            </ui-data-table>
            @if (tokenLines()) {
              <p class="ba-sub">{{ i18n.tf(tokenLines() === 1 ? '{n} token entry under ₹1 lakh is not listed.' : '{n} token entries under ₹1 lakh are not listed.', { n: tokenLines() }) }}</p>
            }
          }

          @if (trend().length > 1) {
            <h3 class="ba-subtitle">{{ i18n.t('Across the years') }}</h3>
            <p class="ba-sub">{{ i18n.t('Unspent, as a share of what was given') }}</p>
            <app-bar-list [rows]="trendBars()" colorVar="--brand" />
            <ui-data-table [columns]="trendColumns()" [rows]="trend()" [rowKey]="byYear" [paginate]="false" [caption]="i18n.t('Across the years')">
              <ng-template uiCell="year" let-y>
                <a class="ba-link" [href]="y.sourceUrl" target="_blank" rel="noopener noreferrer">{{ y.year }}<svg lucideExternalLink aria-hidden="true"></svg></a>
                @if (y.readByOcr) { <span class="ba-sub">{{ i18n.t('Scanned edition, read by OCR') }}</span> }
                @if (y.transcribed) { <span class="ba-sub">{{ i18n.t('Scanned edition, typed from the page images') }}</span> }
              </ng-template>
              <ng-template uiCell="provision" let-y><span class="ba-num">{{ cr(y.provision) }}</span></ng-template>
              <ng-template uiCell="actual" let-y><span class="ba-num">{{ cr(y.actual) }}</span></ng-template>
              <ng-template uiCell="saving" let-y>
                <span class="ba-num" [class.ba-excess]="y.saving < 0">{{ y.saving < 0 ? cr(-y.saving) + ' ' + i18n.t('excess') : cr(y.saving) }}</span>
              </ng-template>
              <ng-template uiCell="savingPct" let-y><span class="ba-num" [class.ba-excess]="y.saving < 0">{{ pct(y.savingPct) }}</span></ng-template>
              <ng-template uiCell="surrendered" let-y><span class="ba-num">{{ cr(y.surrendered) }}</span></ng-template>
            </ui-data-table>
            <p class="ba-sub">{{ i18n.t('Each year is as CAG printed it. Departments were reorganised over these years, so a grant can cover slightly different work from one year to the next. Years not listed are not yet on this site; every edition is on CAG’s site.') }}</p>
          }

          @if (netGrants().length) {
            <ui-notice tone="muted" [icon]="'info'">
              {{ i18n.tf('CAG prints {grants} net of recoveries (suspense heads), so they are not directly comparable with the gross figures of other grants.', { grants: netGrants() }) }}
            </ui-notice>
          }

          <ul class="ba-explain">
            <li>{{ i18n.t('Given: the original budget plus supplementary grants the Assembly passed during the year.') }}</li>
            <li>{{ i18n.t('Voted amounts are approved by the Assembly; charged amounts (such as interest on debt and the pay of judges) are paid without a vote.') }}</li>
            <li>{{ i18n.t('Money not spent by 31 March lapses. Surrendered is the part a department gave back before the year closed.') }}</li>
          </ul>
        </div>
        <ui-source-note foot compact [asOfLabel]="i18n.t('Audited accounts for')" [asOf]="acc.year" [sources]="sources()"
          [coverage]="i18n.t('Audited by the Comptroller and Auditor General of India. Amounts are as printed in ₹ thousand, shown here in ₹ crore; grants are gross of recoveries unless marked. Grant numbers and names are as in that year’s accounts.')" />
      </ui-panel>
    }
  `,
})
export class BudgetAuditedComponent {
  readonly i18n = injectDashboardI18n();
  readonly accounts = input.required<AuditedAccounts | null>();
  readonly mode = input<'state' | 'department'>('department');
  /** Department slug (department mode), so another year loads that department's grants. */
  readonly department = input('');

  private readonly api = inject(BudgetTransparencyService);
  private load?: Subscription;
  /** The edition shown: the input until a reader picks another year. */
  readonly shown = linkedSignal<AuditedAccounts | null>(() => this.accounts());
  readonly loading = signal(false);
  readonly failed = signal(false);

  constructor() {
    inject(DestroyRef).onDestroy(() => this.load?.unsubscribe());
  }

  readonly yearOptions = computed<FilterChipOption[]>(() => (this.shown()?.years ?? []).map((y) => ({ value: y, label: y })));
  readonly trend = computed(() => trendRows(this.shown()));
  readonly trendBars = computed(() => trendBars(this.shown()));

  pickYear(year: string): void {
    const acc = this.shown();
    if (!acc || year === acc.year) return;
    this.load?.unsubscribe();
    this.loading.set(true);
    this.failed.set(false);
    const dept = this.mode() === 'department' ? this.department() || undefined : undefined;
    this.load = this.api.appropriationAccounts(year, dept).subscribe({
      next: (a) => { this.shown.set(a); this.loading.set(false); },
      error: () => { this.loading.set(false); this.failed.set(true); },
    });
  }

  /** Statewide: largest unspent first. A department's few grants stay in grant order. */
  readonly sort = linkedSignal<DataTableSort | null>(() => (this.mode() === 'state' ? { key: 'saving', dir: 'desc' } : null));

  /**
   * Grants the headline tiles add up: every grant statewide (so the totals
   * are CAG's Grand Total), but on a department page only its own — pension,
   * interest and debt repayment stay out, as everywhere on its Budget tab.
   */
  readonly own = computed(() => {
    const grants = this.shown()?.grants ?? [];
    return this.mode() === 'state' ? grants : grants.filter((g) => !g.statewideCharge);
  });
  readonly hasStatewide = computed(() => (this.shown()?.grants ?? []).some((g) => g.statewideCharge));
  readonly sum = computed(() => auditedSummary({ grants: this.own() }));
  readonly supplementary = computed(() => supplementaryShare({ grants: this.own() }));
  private readonly allLines = computed(() => lineRows(this.shown() ?? { grants: [] }));
  /**
   * Token entries (a ₹1,000 provision kept so a head stays open, nothing
   * spent) would read "100% unspent"; lines under ₹1 lakh on both sides are
   * left out and counted instead.
   */
  readonly lines = computed(() => this.allLines().filter((l) => !isToken(l)));
  readonly tokenLines = computed(() => this.allLines().length - this.lines().length);
  readonly top = computed(() => topUnspent(this.shown() ?? { grants: [] }, (g) => this.grantTitle(g)));
  readonly netGrants = computed(() => (this.shown()?.grants ?? []).filter((g) => g.netOfRecoveries).map((g) => this.grantLabel(g)).join(', '));
  readonly sources = computed<SourceLink[]>(() => {
    const acc = this.shown();
    if (!acc) return [];
    return [
      { label: this.i18n.tf('CAG Appropriation Accounts {year}', { year: acc.year }), href: acc.sourceUrl },
      { label: this.i18n.t('All editions'), href: acc.listingUrl },
    ];
  });

  readonly byKey = (g: AuditedGrant) => g.key;
  readonly byYear = (y: AuditedYear) => y.year;
  readonly byRowKey = (r: AuditedLineRow) => r.rowKey;

  cr(v: number | null | undefined): string { return auditedCr(v); }
  pct(v: number | null | undefined): string { return pct1(v); }
  title(t: string): string { return displayCase(t); }
  grantLabel(g: Pick<AuditedGrant, 'key' | 'number'>): string {
    const l = grantLabelKey(g);
    return l.n == null ? this.i18n.t(l.key) : this.i18n.tf(l.key, { n: l.n });
  }
  /** "Grant 22 · Police (…)"; the unnumbered debt appropriations by name only. */
  grantTitle(g: AuditedGrant): string {
    return g.number ? `${this.grantLabel(g)} · ${displayCase(g.name)}` : this.grantLabel(g);
  }
  lineLabel(r: AuditedLineRow): string {
    const k = lineLabelKeys(r);
    return `${this.grantLabel(r.grant)} · ${this.i18n.t(k.section)} · ${this.i18n.t(k.kind)}`;
  }

  readonly grantColumns = computed<DataTableColumn<AuditedGrant>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    const sortable = this.mode() === 'state';
    return [
      { key: 'grant', header: t('Grant'), sortable, value: (g) => g.number ?? 99 },
      { key: 'provision', header: t('Given'), align: 'end', sortable, value: (g) => g.provision },
      { key: 'actual', header: t('Spent'), align: 'end', sortable, value: (g) => g.actual },
      { key: 'saving', header: t('Unspent'), align: 'end', sortable, value: (g) => g.saving },
      { key: 'savingPct', header: t('Unspent %'), align: 'end', sortable, value: (g) => g.savingPct ?? null },
      { key: 'surrendered', header: t('Surrendered'), align: 'end', sortable, value: (g) => g.surrendered },
    ];
  });

  readonly trendColumns = computed<DataTableColumn<AuditedYear>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    return [
      { key: 'year', header: t('Year') },
      { key: 'provision', header: t('Given'), align: 'end' },
      { key: 'actual', header: t('Spent'), align: 'end' },
      { key: 'saving', header: t('Unspent'), align: 'end' },
      { key: 'savingPct', header: t('Unspent %'), align: 'end' },
      { key: 'surrendered', header: t('Surrendered'), align: 'end' },
    ];
  });

  readonly lineColumns = computed<DataTableColumn<AuditedLineRow>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    return [
      { key: 'line', header: t('Line') },
      { key: 'original', header: t('Original'), align: 'end' },
      { key: 'supplementary', header: t('Supplementary'), align: 'end' },
      { key: 'provision', header: t('Given'), align: 'end' },
      { key: 'actual', header: t('Spent'), align: 'end' },
      { key: 'saving', header: t('Unspent'), align: 'end' },
      { key: 'surrendered', header: t('Surrendered'), align: 'end' },
    ];
  });
}
