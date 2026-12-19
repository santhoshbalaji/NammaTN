import { ChangeDetectionStrategy, Component, computed, input, signal } from '@angular/core';
import { LucideExternalLink, LucideInfo, provideLucideIcons } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import type { DepartmentCentralFunds, DirectTransfer, EstimateScheme } from '../../core/api/generated/models';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent, type SourceLink } from '../../ui/dashboard/source-note.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn, type DataTableSort } from '../../ui/data-table.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { auditedCr } from './budget-audited.component';
import { groupLabelKey, matchLabelKey, sectionLabelKey } from './central-funds';

/**
 * A department's other two views of Union money, on its Budget tab, after the
 * audited "Money from the Union government" panel. Three different measures;
 * they are never added together:
 *
 * - In the budget (estimate): the grants the 2026-27 revised budget expects
 *   for the department's schemes — Finance Department, Publication No. 60.
 *   A grant sub-head is placed in the department that owns the demand number
 *   printed in its bracketed code; a few scheme grants coded to Finance are
 *   placed by hand with the department that runs them, and marked.
 * - Paid directly to agencies (unaudited, outside the State budget): CAG's
 *   Finance Accounts Vol II, Appendix VI, for the schemes whose agency or name
 *   identifies the department. CAG's own heading is shown verbatim.
 *
 * Each panel renders nothing when the department has no rows.
 *
 * Usage: `<app-department-union-money [department]="page.centralFunds" />`
 */
@Component({
  selector: 'app-department-union-money',
  standalone: true,
  imports: [
    LucideExternalLink, HlmBadge, DataTableComponent, DataTableCellDirective, NoticeComponent,
    PanelComponent, SourceNoteComponent, StatTileComponent,
  ],
  providers: [provideLucideIcons(LucideInfo)],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styles: [`
    :host { display: contents; }
    .um-body { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }
    .um-kpis { display: grid; grid-template-columns: repeat(auto-fit, minmax(11rem, 1fr)); gap: var(--ds-space-sm); }
    .um-kpis > ui-stat-tile { min-width: 0; }
    @media (max-width: 30rem) { .um-kpis { grid-template-columns: 1fr 1fr; } }
    .um-num { font-variant-numeric: tabular-nums; white-space: nowrap; }
    .um-link { display: inline-flex; align-items: center; gap: var(--ds-space-2xs); color: var(--text-brand); font-weight: 600; text-decoration: none; }
    .um-link:hover { text-decoration: underline; }
    .um-link svg { width: 0.8rem; height: 0.8rem; flex-shrink: 0; }
    .um-wrap { display: inline-block; min-width: min(14rem, 55vw); max-width: 28rem; white-space: normal; overflow-wrap: anywhere; }
    @media (max-width: 30rem) { .um-wrap { min-width: 0; max-width: 10.5rem; } }
    .um-sub { display: flex; flex-wrap: wrap; gap: var(--ds-space-2xs) var(--ds-space-xs); align-items: center; margin-top: var(--ds-space-2xs);
      font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .um-quote { font-style: italic; }
  `],
  template: `
    @if (department(); as d) {
      @if (d.estimates.schemes.length) {
        @let e = d.estimates;
        <ui-panel [level]="2" [title]="i18n.tf('In the {year} budget (estimate)', { year: e.budgetYear })" [count]="e.schemes.length"
          [description]="i18n.t('What the budget expects from the Union for this department’s schemes (Finance Department, Publication No. 60). These are estimates, not audited figures, and a different measure from the audited releases above: do not add them together.')">
          <div class="um-body">
            <div class="um-kpis">
              <ui-stat-tile wrap [label]="i18n.tf('Expected in {year}', { year: e.budgetYear })" [value]="cr(e.total.budget)"
                [hint]="i18n.tf('{year} revised estimate: {amount}', { year: e.revisedYear, amount: cr(e.total.revised) })" />
              <ui-stat-tile wrap [label]="i18n.t('Grants')" [value]="e.schemes.length" />
            </div>
            <ui-data-table [columns]="estimateColumns()" [rows]="e.schemes" [rowKey]="byCode" [(sort)]="estimateSort"
              [paginate]="e.schemes.length > 10" [pageSize]="10" [pageSizes]="[10, 25]" [caption]="i18n.t('Grants from the Union expected for this department')">
              <ng-template uiCell="name" let-s>
                <span class="um-wrap">
                  <a class="um-link" [href]="s.pageUrl" target="_blank" rel="noopener noreferrer">{{ s.name }}<svg lucideExternalLink aria-hidden="true"></svg></a>
                  <span class="um-sub">
                    <span hlmBadge variant="outline">{{ i18n.t(group(s)) }}</span>
                    <span>{{ i18n.tf('Demand {n}', { n: s.demandNo }) }}</span>
                    @if (s.mappedBy === 'schemeName') { <span>{{ i18n.t('Matched by scheme name') }}</span> }
                  </span>
                </span>
              </ng-template>
              <ng-template uiCell="revised" let-s><span class="um-num">{{ cr(s.values.revised) }}</span></ng-template>
              <ng-template uiCell="budget" let-s><span class="um-num">{{ cr(s.values.budget) }}</span></ng-template>
            </ui-data-table>
            <ui-source-note foot compact [sources]="estimateSources()"
              [coverage]="i18n.t('Budget estimates, as printed, in ₹ crore. Each grant is placed in the department that owns the demand number printed in the bracketed code after its name, except grants marked “Matched by scheme name”, which are coded to the Finance Department but placed with the department that runs the scheme. The Union decides what it actually releases, so a grant can be large in the budget and small in the accounts.')" />
          </div>
        </ui-panel>
      }

      @if (d.direct.schemes.length) {
        @let x = d.direct;
        <ui-panel [level]="2" [title]="i18n.tf('Paid directly to agencies, {year} (unaudited, outside the State budget)', { year: x.year })" [count]="x.schemes.length"
          [description]="i18n.tf('Union money paid in {year} straight to agencies, companies and societies in this department’s field, without going through the State’s budget or treasury.', { year: x.year })">
          <div class="um-body">
            <ui-notice tone="warn" [icon]="'info'">
              {{ i18n.t('CAG lists these releases under the heading') }} <span class="um-quote">“{{ x.heading }}”</span>.
              {{ i18n.t('They are not in the State’s accounts, so do not add them to the figures above.') }}
            </ui-notice>
            <div class="um-kpis">
              <ui-stat-tile wrap [label]="i18n.tf('Paid directly, {year}', { year: x.year })" [value]="cr(x.total.year)"
                [hint]="x.prevYear + ': ' + cr(x.total.prev)" />
              <ui-stat-tile wrap [label]="i18n.t('Schemes')" [value]="x.schemes.length" />
            </div>
            <ui-data-table [columns]="directColumns()" [rows]="x.schemes" [rowKey]="byDirect" [(sort)]="directSort"
              [paginate]="x.schemes.length > 10" [pageSize]="10" [pageSizes]="[10, 25]" [caption]="i18n.t('Union payments to agencies in this department’s field')">
              <ng-template uiCell="scheme" let-s>
                <span class="um-wrap">
                  <a class="um-link" [href]="s.pageUrl" target="_blank" rel="noopener noreferrer">{{ s.scheme }}<svg lucideExternalLink aria-hidden="true"></svg></a>
                  <span class="um-sub">
                    <span hlmBadge variant="outline">{{ i18n.t(section(s)) }}</span>
                    <span>{{ i18n.tf('Paid to: {agency}', { agency: s.agency }) }}</span>
                    <span>{{ i18n.t(match(s)) }}</span>
                  </span>
                </span>
              </ng-template>
              <ng-template uiCell="amount" let-s><span class="um-num">{{ cr(s.amount) }}</span></ng-template>
              <ng-template uiCell="amountPrev" let-s><span class="um-num">{{ cr(s.amountPrev) }}</span></ng-template>
            </ui-data-table>
            <ui-source-note foot compact [sources]="directSources()"
              [coverage]="i18n.t('Releases as CAG reports them from the Controller General of Accounts, Government of India; CAG has not audited them. Scheme and agency names are as printed. “—” means CAG printed no amount for that year. A scheme is shown here only when the agency named, or the scheme itself, identifies this department; the others are in the statewide list on the Budget page.')" />
          </div>
        </ui-panel>
      }
    }
  `,
})
export class DepartmentUnionMoneyComponent {
  readonly i18n = injectDashboardI18n();
  readonly department = input<DepartmentCentralFunds | null>(null);
  readonly estimateSort = signal<DataTableSort | null>({ key: 'budget', dir: 'desc' });
  readonly directSort = signal<DataTableSort | null>({ key: 'amount', dir: 'desc' });

  readonly estimateColumns = computed<DataTableColumn<EstimateScheme>[]>(() => {
    const e = this.department()?.estimates;
    if (!e) return [];
    const sortable = true;
    return [
      { key: 'name', header: this.i18n.t('Grant'), sortable, value: (s) => s.name },
      { key: 'revised', header: this.i18n.tf('{year} revised estimate', { year: e.revisedYear }), align: 'end', sortable, value: (s) => s.values.revised },
      { key: 'budget', header: this.i18n.tf('{year} budget', { year: e.budgetYear }), align: 'end', sortable, value: (s) => s.values.budget },
    ];
  });

  readonly directColumns = computed<DataTableColumn<DirectTransfer>[]>(() => {
    const x = this.department()?.direct;
    if (!x) return [];
    const sortable = true;
    return [
      { key: 'scheme', header: this.i18n.t('Scheme'), sortable, value: (s) => s.scheme },
      { key: 'amount', header: this.i18n.tf('Paid {year}', { year: x.year }), align: 'end', sortable, value: (s) => s.amount },
      { key: 'amountPrev', header: this.i18n.tf('Paid {year}', { year: x.prevYear }), align: 'end', sortable, value: (s) => s.amountPrev },
    ];
  });

  readonly estimateSources = computed<SourceLink[]>(() => {
    const e = this.department()?.estimates;
    if (!e) return [];
    return [
      { label: this.i18n.tf('Finance Department, Publication No. 60 ({edition}): abstract', { edition: e.edition }), href: e.url },
      { label: this.i18n.tf('Finance Department, Publication No. 60 ({edition}): grants from the Union', { edition: e.edition }), href: e.grantsUrl },
    ];
  });

  readonly directSources = computed<SourceLink[]>(() => {
    const x = this.department()?.direct;
    return x ? [{ label: this.i18n.tf('CAG Finance Accounts {year}, Vol II, Appendix VI', { year: x.year }), href: x.url }] : [];
  });

  readonly byCode = (s: EstimateScheme) => s.code;
  readonly byDirect = (s: DirectTransfer) => `${s.section}-${s.sl}`;

  cr(v: number | null | undefined): string { return auditedCr(v); }
  group(s: EstimateScheme): string { return groupLabelKey(s.group); }
  section(s: DirectTransfer): string { return sectionLabelKey(s.section); }
  match(s: DirectTransfer): string { return matchLabelKey(s.mappedBy); }
}
