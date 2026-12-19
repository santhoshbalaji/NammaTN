import { ChangeDetectionStrategy, Component, computed, input, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideExternalLink, LucideInfo, provideLucideIcons } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import type { CentralFunds, DirectTransfer, EstimateScheme } from '../../core/api/generated/models';
import { BarListComponent } from '../../shared/charts/bar-list.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent, type SourceLink } from '../../ui/dashboard/source-note.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn, type DataTableSort } from '../../ui/data-table.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { auditedCr } from './budget-audited.component';
import {
  type EstimateLine, estimateLines, groupLabelKey, sectionLabelKey, topDirect, topEstimates, totalExpected,
} from './central-funds';
import { districtViewFor } from './scheme-districts';

/**
 * Two more views of Union money on /budget → Overview, after the audited
 * "Money from the Union government" panel:
 *
 * - What the current budget expects from the Union — the Finance
 *   Department's Publication No. 60 (tax share and every grant under 1601),
 *   next to the audited outcome for the accounts year. Estimates.
 * - Union money that does not pass through the State budget — CAG's Finance
 *   Accounts Vol II, Appendix VI: releases straight to agencies in the State.
 *   CAG heads it "(funds routed outside State Budget) (Unaudited Figures)";
 *   the heading is shown verbatim.
 *
 * Usage: `<app-central-transfers [funds]="centralFunds()" />` (renders
 * nothing until the funds load).
 */
@Component({
  selector: 'app-central-transfers',
  standalone: true,
  imports: [
    RouterLink, LucideExternalLink, HlmBadge, BarListComponent, DataTableComponent, DataTableCellDirective, NoticeComponent,
    PanelComponent, SourceNoteComponent, StatTileComponent,
  ],
  providers: [provideLucideIcons(LucideInfo)],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styles: [`
    :host { display: flex; flex-direction: column; gap: var(--ds-space-lg); min-width: 0; }
    .ct-body { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }
    .ct-kpis { display: grid; grid-template-columns: repeat(auto-fit, minmax(11rem, 1fr)); gap: var(--ds-space-sm); }
    .ct-kpis > ui-stat-tile { min-width: 0; }
    @media (max-width: 30rem) { .ct-kpis { grid-template-columns: 1fr 1fr; } }
    .ct-subtitle { margin: 0; font-size: var(--ds-text-card-title); font-weight: 700; color: var(--text-primary); }
    .ct-num { font-variant-numeric: tabular-nums; white-space: nowrap; }
    .ct-part { padding-left: var(--ds-space-md); color: var(--text-secondary); }
    .ct-link { display: inline-flex; align-items: center; gap: var(--ds-space-2xs); color: var(--text-brand); font-weight: 600; text-decoration: none; }
    .ct-link:hover { text-decoration: underline; }
    .ct-link svg { width: 0.8rem; height: 0.8rem; flex-shrink: 0; }
    .ct-wrap { display: inline-block; min-width: min(14rem, 55vw); max-width: 28rem; white-space: normal; overflow-wrap: anywhere; }
    .ct-sub { display: flex; flex-wrap: wrap; gap: var(--ds-space-2xs) var(--ds-space-xs); align-items: center; margin-top: var(--ds-space-2xs);
      font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .ct-quote { font-style: italic; }
  `],
  template: `
    @if (funds(); as cf) {
      @let e = cf.estimates;
      <ui-panel [level]="2" [title]="i18n.tf('What the {year} budget expects from the Union', { year: e.budgetYear })"
        [description]="i18n.tf('The Finance Department’s revised budget for {year}: the share of Union taxes and the grants it expects, next to what came in {accounts}. These are estimates, not audited figures.', { year: e.budgetYear, accounts: e.accountsYear })">
        <div class="ct-body">
          <div class="ct-kpis">
            <ui-stat-tile wrap [label]="i18n.t('Expected from the Union')" [value]="cr(expected(e, 'budget'))"
              [hint]="i18n.tf('{year} accounts: {amount}', { year: e.accountsYear, amount: cr(expected(e, 'accounts')) })" />
            <ui-stat-tile wrap [label]="i18n.t('Share of Union taxes')" [value]="cr(e.taxShare.budget)"
              [hint]="i18n.tf('{year} accounts: {amount}', { year: e.accountsYear, amount: cr(e.taxShare.accounts) })" />
            <ui-stat-tile wrap [label]="i18n.t('Grants from the Union')" [value]="cr(e.grants.budget)"
              [hint]="i18n.tf('{year} accounts: {amount}', { year: e.accountsYear, amount: cr(e.grants.accounts) })" />
          </div>

          <ui-data-table [columns]="lineColumns()" [rows]="lines()" [rowKey]="byLine" [paginate]="false"
            [caption]="i18n.t('Union transfers: accounts, revised estimate and budget')">
            <ng-template uiCell="label" let-l><span [class.ct-part]="l.part">{{ i18n.t(l.label) }}</span></ng-template>
            <ng-template uiCell="accounts" let-l><span class="ct-num">{{ cr(l.values.accounts) }}</span></ng-template>
            <ng-template uiCell="revised" let-l><span class="ct-num">{{ cr(l.values.revised) }}</span></ng-template>
            <ng-template uiCell="interim" let-l><span class="ct-num">{{ cr(l.values.interim) }}</span></ng-template>
            <ng-template uiCell="budget" let-l><span class="ct-num">{{ cr(l.values.budget) }}</span></ng-template>
          </ui-data-table>

          <h3 class="ct-subtitle">{{ i18n.tf('Largest grants expected in {year}, ₹ crore', { year: e.budgetYear }) }}</h3>
          <app-bar-list [rows]="topExpected()" colorVar="--brand" />

          <h3 class="ct-subtitle">{{ i18n.tf('Every grant ({n})', { n: e.schemes.length }) }}</h3>
          <ui-data-table [columns]="grantColumns()" [rows]="e.schemes" [rowKey]="byCode" [(sort)]="grantSort"
            [pageSize]="10" [pageSizes]="[10, 25, 125]" [caption]="i18n.t('Grants from the Union in the budget')">
            <ng-template uiCell="name" let-s>
              <span class="ct-wrap">
                <a class="ct-link" [href]="s.pageUrl" target="_blank" rel="noopener noreferrer">{{ s.name }}<svg lucideExternalLink aria-hidden="true"></svg></a>
                <span class="ct-sub">
                  <span hlmBadge variant="outline">{{ i18n.t(group(s)) }}</span>
                  <span>{{ s.code }}</span>
                </span>
              </span>
            </ng-template>
            <ng-template uiCell="accounts" let-s><span class="ct-num">{{ cr(s.values.accounts) }}</span></ng-template>
            <ng-template uiCell="revised" let-s><span class="ct-num">{{ cr(s.values.revised) }}</span></ng-template>
            <ng-template uiCell="budget" let-s><span class="ct-num">{{ cr(s.values.budget) }}</span></ng-template>
          </ui-data-table>

          <ui-source-note foot compact [sources]="estimateSources()"
            [coverage]="i18n.tf('Budget estimates, as printed. The {year} column is the audited outcome and matches CAG’s Finance Accounts above. A grant can be large in the budget and small in the accounts: the Union decides what it releases.', { year: e.accountsYear })" />
        </div>
      </ui-panel>

      @let d = cf.direct;
      <ui-panel [level]="2" [title]="i18n.t('Union money that bypasses the State budget')" [count]="d.schemes.length"
        [description]="i18n.tf('What the Union paid in {year} straight to agencies, companies and societies in Tamil Nadu, without going through the State’s budget or treasury.', { year: d.year })">
        <div class="ct-body">
          <ui-notice tone="warn" [icon]="'info'">
            {{ i18n.t('CAG lists these releases under the heading') }} <span class="ct-quote">“{{ d.heading }}”</span>.
            {{ i18n.t('They are not in the State’s accounts, so do not add them to the figures above.') }}
          </ui-notice>
          <div class="ct-kpis">
            <ui-stat-tile wrap [label]="i18n.tf('Paid directly, {year}', { year: d.year })" [value]="cr(d.total.year)" [hint]="prev(d.prevYear, d.total.prev)" />
            <ui-stat-tile wrap [label]="i18n.t('Central sector schemes')" [value]="cr(d.centralSector.year)" [hint]="prev(d.prevYear, d.centralSector.prev)" />
            <ui-stat-tile wrap [label]="i18n.t('Centrally sponsored schemes')" [value]="cr(d.centrallySponsored.year)" [hint]="prev(d.prevYear, d.centrallySponsored.prev)" />
          </div>

          <h3 class="ct-subtitle">{{ i18n.tf('Largest direct payments in {year}, ₹ crore', { year: d.year }) }}</h3>
          <app-bar-list [rows]="topPaid()" colorVar="--brand" />

          <h3 class="ct-subtitle">{{ i18n.tf('Every scheme ({n})', { n: d.schemes.length }) }}</h3>
          <ui-data-table [columns]="directColumns()" [rows]="d.schemes" [rowKey]="byDirect" [(sort)]="directSort"
            [pageSize]="10" [pageSizes]="[10, 25, 130]" [caption]="i18n.t('Union payments outside the State budget')">
            <ng-template uiCell="scheme" let-s>
              <span class="ct-wrap">
                <a class="ct-link" [href]="s.pageUrl" target="_blank" rel="noopener noreferrer">{{ s.scheme }}<svg lucideExternalLink aria-hidden="true"></svg></a>
                <span class="ct-sub">
                  <span hlmBadge variant="outline">{{ i18n.t(section(s)) }}</span>
                  <span>{{ i18n.tf('Paid to: {agency}', { agency: s.agency }) }}</span>
                  @if (districtView(s.scheme); as v) {
                    <a class="ct-link" [routerLink]="['/departments', v.slug, 'budget']" [fragment]="v.fragment">{{ i18n.t('District by district') }} →</a>
                  }
                </span>
              </span>
            </ng-template>
            <ng-template uiCell="amount" let-s><span class="ct-num">{{ cr(s.amount) }}</span></ng-template>
            <ng-template uiCell="amountPrev" let-s><span class="ct-num">{{ cr(s.amountPrev) }}</span></ng-template>
          </ui-data-table>

          <ui-source-note foot compact [sources]="directSources()"
            [coverage]="i18n.t('Releases as CAG reports them from the Controller General of Accounts, Government of India; CAG has not audited them. Scheme and agency names are as printed. “—” means CAG printed no amount for that year.')" />
        </div>
      </ui-panel>
    }
  `,
})
export class CentralTransfersComponent {
  readonly districtView = districtViewFor;
  readonly i18n = injectDashboardI18n();
  readonly funds = input<CentralFunds | null>(null);
  readonly grantSort = signal<DataTableSort | null>({ key: 'budget', dir: 'desc' });
  readonly directSort = signal<DataTableSort | null>(null);

  readonly lines = computed(() => {
    const f = this.funds();
    return f ? estimateLines(f.estimates) : [];
  });
  readonly topExpected = computed(() => topEstimates(this.funds()?.estimates.schemes ?? [], 10));
  readonly topPaid = computed(() => topDirect(this.funds()?.direct.schemes ?? [], 10));

  readonly lineColumns = computed<DataTableColumn<EstimateLine>[]>(() => {
    const e = this.funds()?.estimates;
    if (!e) return [];
    return [
      { key: 'label', header: this.i18n.t('₹ crore') },
      { key: 'accounts', header: this.i18n.tf('{year} accounts', { year: e.accountsYear }), align: 'end' },
      { key: 'revised', header: this.i18n.tf('{year} revised estimate', { year: e.revisedYear }), align: 'end' },
      { key: 'interim', header: this.i18n.tf('{year} interim budget', { year: e.budgetYear }), align: 'end' },
      { key: 'budget', header: this.i18n.tf('{year} budget', { year: e.budgetYear }), align: 'end' },
    ];
  });

  readonly grantColumns = computed<DataTableColumn<EstimateScheme>[]>(() => {
    const e = this.funds()?.estimates;
    if (!e) return [];
    const sortable = true;
    return [
      { key: 'name', header: this.i18n.t('Grant'), sortable, value: (s) => s.name },
      { key: 'accounts', header: this.i18n.tf('{year} accounts', { year: e.accountsYear }), align: 'end', sortable, value: (s) => s.values.accounts },
      { key: 'revised', header: this.i18n.tf('{year} revised estimate', { year: e.revisedYear }), align: 'end', sortable, value: (s) => s.values.revised },
      { key: 'budget', header: this.i18n.tf('{year} budget', { year: e.budgetYear }), align: 'end', sortable, value: (s) => s.values.budget },
    ];
  });

  readonly directColumns = computed<DataTableColumn<DirectTransfer>[]>(() => {
    const d = this.funds()?.direct;
    if (!d) return [];
    const sortable = true;
    return [
      { key: 'scheme', header: this.i18n.t('Scheme'), sortable, value: (s) => s.scheme },
      { key: 'amount', header: this.i18n.tf('Paid {year}', { year: d.year }), align: 'end', sortable, value: (s) => s.amount },
      { key: 'amountPrev', header: this.i18n.tf('Paid {year}', { year: d.prevYear }), align: 'end', sortable, value: (s) => s.amountPrev },
    ];
  });

  readonly estimateSources = computed<SourceLink[]>(() => {
    const e = this.funds()?.estimates;
    if (!e) return [];
    return [
      { label: this.i18n.tf('Finance Department, Publication No. 60 ({edition}): abstract', { edition: e.edition }), href: e.url },
      { label: this.i18n.tf('Finance Department, Publication No. 60 ({edition}): grants from the Union', { edition: e.edition }), href: e.grantsUrl },
    ];
  });

  readonly directSources = computed<SourceLink[]>(() => {
    const d = this.funds()?.direct;
    if (!d) return [];
    return [{ label: this.i18n.tf('CAG Finance Accounts {year}, Vol II, Appendix VI', { year: d.year }), href: d.url }];
  });

  readonly byLine = (l: EstimateLine) => l.key;
  readonly byCode = (s: EstimateScheme) => s.code;
  readonly byDirect = (s: DirectTransfer) => `${s.section}-${s.sl}`;

  cr(v: number | null | undefined): string { return auditedCr(v); }
  expected(e: CentralFunds['estimates'], col: 'accounts' | 'budget'): number | null { return totalExpected(e, col); }
  group(s: EstimateScheme): string { return groupLabelKey(s.group); }
  section(s: DirectTransfer): string { return sectionLabelKey(s.section); }
  prev(year: string, v: number): string { return `${year}: ${auditedCr(v)}`; }
}
