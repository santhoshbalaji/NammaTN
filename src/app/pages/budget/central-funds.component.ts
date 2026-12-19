import { ChangeDetectionStrategy, Component, computed, input, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideExternalLink, LucideInfo, provideLucideIcons } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import type { CentralFunds, CentralScheme, DepartmentCentralFunds } from '../../core/api/generated/models';
import { BarListComponent } from '../../shared/charts/bar-list.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent, type SourceLink } from '../../ui/dashboard/source-note.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn, type DataTableSort } from '../../ui/data-table.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { auditedCr } from './budget-audited.component';
import { groupLabelKey, releaseChange, sharePct, topReleases } from './central-funds';
import { districtViewFor } from './scheme-districts';

/**
 * "Money from the Union government" — CAG's audited Finance Accounts for the
 * last closed year. `mode="state"` (/budget → Overview): the State's share of
 * Union taxes, the grant groups booked from the Union, the largest scheme
 * releases and every scheme with a link to its department. `mode="department"`
 * (department Budget tab): the Government of India schemes the department
 * runs and what the Union released for each. Releases are the Union share
 * only, as CAG prints them from PFMS (Vol II, Appendix V(A)); the department
 * panel renders nothing when the department runs none.
 *
 * Usage: `<app-central-funds mode="state" [state]="funds" [departmentNames]="names" />`
 *        `<app-central-funds mode="department" [department]="page.centralFunds" />`
 */
@Component({
  selector: 'app-central-funds',
  standalone: true,
  imports: [
    RouterLink, LucideExternalLink, HlmBadge, BarListComponent, DataTableComponent, DataTableCellDirective, NoticeComponent,
    PanelComponent, SourceNoteComponent, StatTileComponent,
  ],
  providers: [provideLucideIcons(LucideInfo)],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styles: [`
    :host { display: block; min-width: 0; }
    .cf-body { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }
    .cf-kpis { display: grid; grid-template-columns: repeat(auto-fit, minmax(11rem, 1fr)); gap: var(--ds-space-sm); }
    .cf-kpis > ui-stat-tile { min-width: 0; }
    @media (max-width: 30rem) { .cf-kpis { grid-template-columns: 1fr 1fr; } }
    .cf-subtitle { margin: 0; font-size: var(--ds-text-card-title); font-weight: 700; color: var(--text-primary); }
    .cf-num { font-variant-numeric: tabular-nums; white-space: nowrap; }
    .cf-down { color: var(--status-critical-fg); }
    .cf-link { display: inline-flex; align-items: center; gap: var(--ds-space-2xs); color: var(--text-brand); font-weight: 600; text-decoration: none; }
    .cf-link:hover { text-decoration: underline; }
    .cf-link svg { width: 0.8rem; height: 0.8rem; flex-shrink: 0; }
    .cf-wrap { display: inline-block; min-width: min(14rem, 55vw); max-width: 28rem; white-space: normal; overflow-wrap: anywhere; }
    .cf-sub { display: flex; flex-wrap: wrap; gap: var(--ds-space-2xs) var(--ds-space-xs); align-items: center; margin-top: var(--ds-space-2xs);
      font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
  `],
  template: `
    @if (mode() === 'state') {
      @if (state(); as cf) {
        <ui-panel [level]="2" [title]="i18n.t('Money from the Union government')"
          [description]="i18n.tf('CAG’s audited accounts for {year}: Tamil Nadu’s share of Union taxes, the grants it booked from the Union, and what the Union released for each scheme.', { year: cf.year })">
          <div class="cf-body">
            <div class="cf-kpis">
              <ui-stat-tile wrap [label]="i18n.t('Share of Union taxes')" [value]="cr(cf.receipts.taxShare.year)" [hint]="prev(cf.prevYear, cf.receipts.taxShare.prev)" />
              <ui-stat-tile wrap [label]="i18n.t('Grants from the Union')" [value]="cr(cf.receipts.grants.year)" [hint]="prev(cf.prevYear, cf.receipts.grants.prev)" />
              <ui-stat-tile wrap [label]="i18n.t('Centrally sponsored schemes')" [value]="cr(cf.receipts.css.year)" [hint]="prev(cf.prevYear, cf.receipts.css.prev)" />
              <ui-stat-tile wrap [label]="i18n.t('Finance Commission grants')" [value]="cr(cf.receipts.financeCommission.year)" [hint]="prev(cf.prevYear, cf.receipts.financeCommission.prev)" />
              <ui-stat-tile wrap [label]="i18n.t('Other transfers')" [value]="cr(cf.receipts.otherTransfers.year)"
                [hint]="cf.receipts.gstCompensation.prev
                  ? i18n.tf('{year}: {amount}, of which GST compensation {gst}', { year: cf.prevYear, amount: cr(cf.receipts.otherTransfers.prev), gst: cr(cf.receipts.gstCompensation.prev) })
                  : prev(cf.prevYear, cf.receipts.otherTransfers.prev)" />
            </div>
            <ui-notice tone="muted" [icon]="'info'">
              {{ i18n.tf('Two measures, not to be added together: the grants booked in the State’s accounts ({booked}) and the Union’s releases for each scheme as recorded in PFMS ({released}). CAG notes ₹486.45 crore of urban local body grants and ₹1.08 crore for externally aided projects that were booked but are not in PFMS. Money the Union spends directly — its own schemes and transfers straight to agencies or people, such as MGNREGS wages — is in neither.', { booked: cr(cf.receipts.grants.year), released: cr(cf.releaseTotal) }) }}
            </ui-notice>

            <h3 class="cf-subtitle">{{ i18n.tf('Largest releases in {year}, ₹ crore', { year: cf.year }) }}</h3>
            <app-bar-list [rows]="top()" colorVar="--brand" />

            <h3 class="cf-subtitle">{{ i18n.tf('Every scheme ({n})', { n: cf.schemes.length }) }}</h3>
            <ui-data-table [columns]="columns()" [rows]="cf.schemes" [rowKey]="byName" [(sort)]="sort"
              [pageSize]="10" [pageSizes]="[10, 25, 75]" [caption]="i18n.t('Union releases by scheme')">
              <ng-template uiCell="scheme" let-s>
                <span class="cf-wrap">
                  <a class="cf-link" [href]="s.pageUrl" target="_blank" rel="noopener noreferrer">{{ s.name }}<svg lucideExternalLink aria-hidden="true"></svg></a>
                  <span class="cf-sub">
                    <span hlmBadge variant="outline">{{ i18n.t(group(s)) }}</span>
                    @if (s.departmentSlug) {
                      <a class="cf-link" [routerLink]="['/departments', s.departmentSlug, 'budget']">{{ departmentNames()[s.departmentSlug] || i18n.t('Department budget') }} →</a>
                    } @else {
                      <span>{{ i18n.t('Several departments') }}</span>
                    }
                    @if (s.notInPfms) { <span>{{ i18n.t('Not in PFMS, per CAG') }}</span> }
                    @if (districtView(s.name); as v) {
                      <a class="cf-link" [routerLink]="['/departments', v.slug, 'budget']" [fragment]="v.fragment">{{ i18n.t('District by district') }} →</a>
                    }
                  </span>
                </span>
              </ng-template>
              <ng-template uiCell="release" let-s><span class="cf-num">{{ cr(s.release) }}</span></ng-template>
              <ng-template uiCell="releasePrev" let-s><span class="cf-num">{{ s.releasePrev ? cr(s.releasePrev) : '—' }}</span></ng-template>
              <ng-template uiCell="change" let-s><span class="cf-num" [class.cf-down]="(change(s) ?? 0) < 0">{{ signed(change(s)) }}</span></ng-template>
            </ui-data-table>

            <ui-source-note foot compact [sources]="stateSources()"
              [coverage]="i18n.t('Audited figures for the last closed year. Releases are the Union share only; the State adds its own share to most schemes. Scheme names are as CAG lists them; each is linked to the department that runs the state schemes under it.')" />
          </div>
        </ui-panel>
      }
    } @else if (department(); as d) {
      @if (d.schemes.length) {
        <ui-panel [level]="2" [title]="i18n.t('Money from the Union government')" [count]="d.schemes.length"
          [description]="i18n.tf('Government of India schemes this department runs, and what the Union released for each in {year} (Union share only), from CAG’s audited Finance Accounts.', { year: d.year })">
          <div class="cf-body">
            <div class="cf-kpis">
              <ui-stat-tile wrap [label]="i18n.tf('Released by the Union, {year}', { year: d.year })" [value]="cr(d.release)" [hint]="prev(d.prevYear, d.releasePrev)" />
              <ui-stat-tile wrap [label]="i18n.t('Share of all scheme releases')" [value]="share(d.release, d.stateRelease)"
                [hint]="i18n.tf('of {amount} released to the State', { amount: cr(d.stateRelease) })" />
              <ui-stat-tile wrap [label]="i18n.t('Schemes')" [value]="d.schemes.length" />
            </div>
            <ui-data-table [columns]="columns()" [rows]="d.schemes" [rowKey]="byName" [(sort)]="sort"
              [paginate]="d.schemes.length > 10" [pageSize]="10" [pageSizes]="[10, 25]" [caption]="i18n.t('Union releases by scheme')">
              <ng-template uiCell="scheme" let-s>
                <span class="cf-wrap">
                  <a class="cf-link" [href]="s.pageUrl" target="_blank" rel="noopener noreferrer">{{ s.name }}<svg lucideExternalLink aria-hidden="true"></svg></a>
                  <span class="cf-sub">
                    <span hlmBadge variant="outline">{{ i18n.t(group(s)) }}</span>
                    @if (s.notInPfms) { <span>{{ i18n.t('Not in PFMS, per CAG') }}</span> }
                  </span>
                </span>
              </ng-template>
              <ng-template uiCell="release" let-s><span class="cf-num">{{ cr(s.release) }}</span></ng-template>
              <ng-template uiCell="releasePrev" let-s><span class="cf-num">{{ s.releasePrev ? cr(s.releasePrev) : '—' }}</span></ng-template>
              <ng-template uiCell="change" let-s><span class="cf-num" [class.cf-down]="(change(s) ?? 0) < 0">{{ signed(change(s)) }}</span></ng-template>
            </ui-data-table>
            <ui-source-note foot compact [sources]="departmentSources()"
              [coverage]="i18n.t('Audited figures for the last closed year. Releases are the Union share only; the State adds its own share to most schemes. The department is the one that runs the state schemes CAG lists under each Government of India scheme. Money the Union pays straight to people or agencies, such as MGNREGS wages, is not included.')" />
          </div>
        </ui-panel>
      }
    }
  `,
})
export class CentralFundsComponent {
  readonly districtView = districtViewFor;
  readonly i18n = injectDashboardI18n();
  readonly mode = input<'state' | 'department'>('department');
  readonly state = input<CentralFunds | null>(null);
  readonly department = input<DepartmentCentralFunds | null>(null);
  /** slug → department name, for the statewide table's links. */
  readonly departmentNames = input<Record<string, string>>({});
  readonly sort = signal<DataTableSort | null>({ key: 'release', dir: 'desc' });

  readonly top = computed(() => topReleases(this.state()?.schemes ?? [], 10));

  readonly columns = computed<DataTableColumn<CentralScheme>[]>(() => {
    const year = this.state()?.year ?? this.department()?.year ?? '';
    const prevYear = this.state()?.prevYear ?? this.department()?.prevYear ?? '';
    const sortable = true;
    return [
      { key: 'scheme', header: this.i18n.t('Scheme'), sortable, value: (s) => s.name },
      { key: 'release', header: this.i18n.tf('Released {year}', { year }), align: 'end', sortable, value: (s) => s.release },
      { key: 'releasePrev', header: this.i18n.tf('Released {year}', { year: prevYear }), align: 'end', sortable, value: (s) => s.releasePrev },
      { key: 'change', header: this.i18n.t('Change'), align: 'end', sortable, value: (s) => releaseChange(s) },
    ];
  });

  readonly stateSources = computed<SourceLink[]>(() => {
    const cf = this.state();
    if (!cf) return [];
    return [
      { label: this.i18n.tf('CAG Finance Accounts {year}, Vol I, Statement 2', { year: cf.year }), href: cf.receiptsUrl },
      { label: this.i18n.tf('CAG Finance Accounts {year}, Vol I, Statement 3', { year: cf.year }), href: cf.grantsUrl },
      { label: this.i18n.tf('CAG Finance Accounts {year}, Vol II, Appendix V(A)', { year: cf.year }), href: cf.releasesUrl },
    ];
  });

  readonly departmentSources = computed<SourceLink[]>(() => {
    const d = this.department();
    return d ? [{ label: this.i18n.tf('CAG Finance Accounts {year}, Vol II, Appendix V(A)', { year: d.year }), href: d.releasesUrl }] : [];
  });

  readonly byName = (s: CentralScheme) => s.group + s.name;

  cr(v: number): string { return auditedCr(v); }
  share(part: number, whole: number): string { return sharePct(part, whole); }
  group(s: CentralScheme): string { return groupLabelKey(s.group); }
  change(s: CentralScheme): number | null { return releaseChange(s); }

  signed(v: number | null): string {
    if (v == null) return '—';
    return v > 0 ? `+${auditedCr(v)}` : auditedCr(v);
  }

  prev(year: string, v: number): string {
    return `${year}: ${auditedCr(v)}`;
  }
}
