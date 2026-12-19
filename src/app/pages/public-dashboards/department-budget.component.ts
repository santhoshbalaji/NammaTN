import { ChangeDetectionStrategy, Component, DestroyRef, computed, effect, inject, signal } from '@angular/core';
import { takeUntilDestroyed, toSignal } from '@angular/core/rxjs-interop';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { map } from 'rxjs';
import { LucideExternalLink, LucideInfo, LucideMapPin, provideLucideIcons } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { stageDef } from '../../core/announcements/delivery-stages';
import type { BudgetAnnouncement } from '../../core/budget/budget-transparency.models';
import type { CagAuditReport, DepartmentBudgetPage } from '../../core/budget/department-budget.models';
import { DepartmentBudgetService } from '../../core/budget/department-budget.service';
import { MetaService } from '../../core/meta/meta.service';
import { departmentBudgetMeta } from '../../core/meta/page-meta';
import type { Scheme } from '../../core/schemes/scheme.models';
import { BarListComponent, type BarListRow } from '../../shared/charts/bar-list.component';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { SourceNoteComponent, type SourceLink } from '../../ui/dashboard/source-note.component';
import { TabNavComponent } from '../../ui/dashboard/tab-nav.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { BreadcrumbComponent } from '../../ui/detail/breadcrumb.component';
import { departmentTabs } from '../../ui/detail/department-tabs';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { injectDetailI18n } from '../../ui/detail/detail.i18n';
import { displayCase } from '../../ui/display-text';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { BudgetAuditedComponent } from '../budget/budget-audited.component';
import { WorksBookSummaryComponent } from '../budget/works-book-summary.component';
import { AuditFindingsComponent } from '../budget/audit-findings.component';
import { CentralFundsComponent } from '../budget/central-funds.component';
import { SchemeDistrictsComponent } from '../budget/scheme-districts.component';
import { DepartmentUnionMoneyComponent } from '../budget/department-union-money.component';
import { BudgetDownloadsComponent } from '../budget/budget-downloads.component';
import { BudgetTransparencyService } from '../../core/budget/budget-transparency.service';
import type { DownloadDataset } from '../../core/api/generated/models';
import { PolicyNoteTableComponent } from '../budget/policy-note-table.component';
import { pdfPages, pdfPageUrl } from '../budget/policy-note-table';
import { formatCrore, signedCrore } from '../budget/budget-format';
import {
  announcementAmount, departmentKpis, fundingStatusLabel, headRows, ownDemands, pageRange, signedPct, stageRows, unitRows,
  type HeadRow, type StageRow, type UnitRow,
} from './department-budget.helpers';

/** Demand data exists for the Revised Budget 2026-27 only. */
const FISCAL_YEAR = '2026-27';

/**
 * `/departments/:slug/budget` — "Budget & spending", the third tab of a
 * department (with Overview and Public record): its 2026-27 money from the
 * RBE demand books (four budget stages per demand, offices and major heads),
 * its budget announcements and schemes, and the official documents that cover
 * it (Policy Note, demand books, CAG Appropriation Accounts, CAG audit
 * reports — linked, never summarised), plus CAG's audited given-vs-spent for
 * its grants (read from the Appropriation Accounts, cross-checked to CAG's
 * totals). The statewide picture stays on
 * /budget. Citizen reports are deliberately not shown here.
 */
@Component({
  selector: 'app-department-budget',
  imports: [
    BudgetDownloadsComponent,
    RouterLink, LucideExternalLink, LucideMapPin, HlmBadge, HlmButton,
    AsyncComponent, BarListComponent, BreadcrumbComponent, BudgetAuditedComponent, WorksBookSummaryComponent, AuditFindingsComponent, CentralFundsComponent, SchemeDistrictsComponent, DepartmentUnionMoneyComponent, PolicyNoteTableComponent, DataTableComponent, DataTableCellDirective, DetailPageComponent,
    NoticeComponent, PageHeaderComponent, PanelComponent, SourceNoteComponent, StatTileComponent, TabNavComponent,
  ],
  providers: [provideLucideIcons(LucideInfo)],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrl: './department-budget.component.css',
  template: `
    <ui-detail-page [fallbackTitle]="state() === 'ready' ? '' : i18n.t('Department budget')">
      <ui-breadcrumb [items]="[
        { label: i18n.t('Government'), link: '/government' },
        { label: i18n.t('Departments'), link: '/government/departments' },
        { label: page()?.department?.name ?? '', link: page() ? ['/departments', page()!.department.slug] : null },
        { label: page() ? i18n.t('Budget & spending') : '' }]" />
      <ui-async class="dt-content" [state]="state()" skeleton="cards" [skeletonRows]="3"
        [emptyText]="i18n.t('This department record is not available.')" [errorText]="i18n.t('Could not load this department budget.')" (retry)="load()">
        <a emptyActions hlmBtn variant="outline" size="sm" routerLink="/government/departments">{{ i18n.t('Return to departments') }}</a>
        @if (page(); as d) {
          <!-- Same header as /departments/:slug and its public record — one family (tabs below). -->
          <ui-page-header class="dt-head" [title]="d.department.name" [description]="d.department.description || ''">
            @if (d.department.headquarters) {
              <p meta class="dt-meta"><span><svg lucideMapPin aria-hidden="true"></svg>{{ d.department.headquarters }}</span></p>
            }
            <div meta class="dt-badges">
              <span hlmBadge variant="secondary">{{ i18n.t(d.department.category || 'Government department') }}</span>
            </div>
            @if (d.department.website) {
              <a actions hlmBtn variant="outline" size="sm" class="dt-link" [href]="d.department.website" target="_blank" rel="noopener noreferrer">{{ i18n.t('Official website') }} <svg lucideExternalLink class="h-3.5 w-3.5" aria-hidden="true"></svg></a>
            }
            <a actions hlmBtn variant="outline" size="sm" class="dt-link" routerLink="/budget/departments">{{ i18n.t('All department budgets') }}</a>
          </ui-page-header>

          <ui-tab-nav class="dt-tabs" [tabs]="tabs()" active="budget" [ariaLabel]="i18n.t('Department sections')" />

          @if (!own().length) {
            <ui-notice class="dt-notice" [icon]="'info'" [title]="i18n.t('No demand for grants of its own')">
              {{ i18n.t(d.demandMappingNote || 'This department has no demand for grants of its own in the 2026-27 budget. Its spending is recorded under another department’s demand.') }}
            </ui-notice>
          }
          @if (hasStatewide()) {
            <ui-notice class="dt-notice" [icon]="'info'">
              {{ i18n.t('Pension, interest and debt repayment are statewide charges this department administers for the whole government. They are listed in the four-stage table but are not part of its budget or of the figures here.') }}
            </ui-notice>
          }

          <!-- No demand of its own: the notice above says where its money is; four "Not published" tiles would mislead. -->
          @if (own().length) {
          <div class="dt-kpis">
            <ui-stat-tile wrap [label]="i18n.t('Budget 2026-27')" [unavailable]="kpis().rbe == null"
              [value]="kpis().rbe == null ? i18n.t('Not published') : cr(kpis().rbe)" [hint]="i18n.t('Revised Budget Estimates, net')" />
            <ui-stat-tile wrap [label]="i18n.t('Change vs RE 2025-26')" [unavailable]="kpis().change == null"
              [value]="kpis().change == null ? i18n.t('Not published') : signed(kpis().change!)"
              [hint]="kpis().changePct == null ? i18n.t('Revised Estimates 2025-26') : pct(kpis().changePct!)" />
            <ui-stat-tile wrap [label]="i18n.t('Share of the state’s departmental budget')" [unavailable]="kpis().share == null"
              [value]="kpis().share == null ? i18n.t('Not published') : share(kpis().share!)"
              [hint]="i18n.tf('of {total} across all departments', { total: cr(d.stateDepartmentalTotal) })" />
            <ui-stat-tile wrap [label]="i18n.t('Capital share')" [unavailable]="kpis().capitalShare == null"
              [value]="kpis().capitalShare == null ? i18n.t('Not published') : share(kpis().capitalShare!)"
              [hint]="i18n.t('of the gross amount in the demand books')" />
          </div>
          }

          <div class="dt-body">
            <div class="dt-main">
              @if (stages().length) {
                <ui-panel [level]="2" [title]="i18n.t('Budget across four stages')" [count]="d.demands.length"
                  [description]="i18n.t('Net expenditure (after recoveries) per demand, ₹ crore. These are four budget stages — accounts, revised estimate, interim and revised budget — not four years of spending.')">
                  <ui-data-table [columns]="stageColumns()" [rows]="stages()" [rowKey]="byKey" [paginate]="false" [caption]="i18n.t('Budget across four stages')">
                    <ng-template uiCell="demand" let-r>
                      @if (r.total) {
                        <strong>{{ i18n.t('Department total') }}</strong>
                      } @else {
                        <a class="db-link db-wrap" [routerLink]="['/budget/demands', r.demandNo]">{{ i18n.t('Demand') }} {{ r.demandNo }} · {{ title(r.title) }}</a>
                        @if (r.statewide) { <span hlmBadge variant="outline" class="db-badge">{{ i18n.t('Statewide charge') }}</span> }
                      }
                    </ng-template>
                    <ng-template uiCell="accounts" let-r><span class="db-num" [class.db-strong]="r.total">{{ cr(r.accounts) }}</span></ng-template>
                    <ng-template uiCell="re" let-r><span class="db-num" [class.db-strong]="r.total">{{ cr(r.re) }}</span></ng-template>
                    <ng-template uiCell="ibe" let-r><span class="db-num" [class.db-strong]="r.total">{{ cr(r.ibe) }}</span></ng-template>
                    <ng-template uiCell="rbe" let-r><span class="db-num" [class.db-strong]="r.total">{{ cr(r.rbe) }}</span></ng-template>
                  </ui-data-table>
                </ui-panel>
              }

              @if (units().length) {
                <ui-panel [level]="2" [title]="i18n.t('Where the money goes')" [count]="units().length"
                  [description]="i18n.t('Offices (heads of department) by their gross RBE 2026-27 amount, ₹ crore. Top ten shown; the full list is below.')">
                  <app-bar-list [rows]="topUnits()" colorVar="--brand" />
                  <ui-data-table class="db-table" [columns]="unitColumns()" [rows]="units()" [rowKey]="byKey" [pageSize]="10" [pageSizes]="[10, 25, 50]"
                    [caption]="i18n.t('Offices (heads of department)')">
                    <ng-template uiCell="name" let-u><span class="db-wrap">{{ title(u.name) }}</span></ng-template>
                    <ng-template uiCell="revenue" let-u><span class="db-num">{{ cr(u.revenue) }}</span></ng-template>
                    <ng-template uiCell="capital" let-u><span class="db-num">{{ cr(u.capital) }}</span></ng-template>
                    <ng-template uiCell="total" let-u><strong class="db-num">{{ cr(u.total) }}</strong></ng-template>
                    <ng-template uiCell="source" let-u>
                      <a class="db-link" [href]="u.bookUrl" target="_blank" rel="noopener noreferrer">{{ i18n.t('Demand') }} {{ u.demandNo }}@if (u.pages) { <span>· {{ i18n.t('pp.') }} {{ pages(u.pages) }}</span> }</a>
                    </ng-template>
                  </ui-data-table>
                </ui-panel>
              }

              @if (heads().length) {
                <ui-panel [level]="2" [title]="i18n.t('By major head (net)')" [count]="heads().length"
                  [description]="i18n.t('The demand books’ net expenditure by major head of account, ₹ crore.')">
                  <ui-data-table [columns]="headColumns()" [rows]="heads()" [rowKey]="byKey" [pageSize]="10" [pageSizes]="[10, 25, 50]"
                    [caption]="i18n.t('By major head (net)')">
                    <ng-template uiCell="head" let-h><span class="db-wrap">{{ h.majorHead }} · {{ title(h.name) }}</span></ng-template>
                    <ng-template uiCell="source" let-h>
                      <a class="db-link" [href]="h.bookUrl" target="_blank" rel="noopener noreferrer">{{ i18n.t('Demand book') }} {{ h.demandNo }}</a>
                    </ng-template>
                  </ui-data-table>
                </ui-panel>
              }

              <!-- CAG's audited outcome for the department's grants (latest year on file; earlier years on pick). -->
              <app-budget-audited [accounts]="d.audited" mode="department" [department]="d.department.slug" />

              <!-- CAG Finance Accounts: Union releases for the schemes it runs -->
              <app-central-funds mode="department" [department]="d.centralFunds" />

              <!-- The same department's Union money in the budget (estimate) and paid directly to agencies (unaudited): different measures, never summed. -->
              <app-department-union-money [department]="d.centralFunds" />
              <!-- District by district: the Union schemes this department runs, as their ministries' portals report them (deferred: it carries the map). -->
              @for (sd of d.schemeDistricts; track sd.scheme) {
                @defer (on viewport) {
                  <app-scheme-districts [data]="sd" [auditReports]="d.documents.auditReports" />
                } @placeholder {
                  <div class="db-defer" aria-hidden="true"></div>
                }
              }

              <!-- The department's works book (PWD, Highways, Water Resources): every work, checked against the printed totals. -->
              <app-works-book-summary [works]="d.works" />

              <!-- Policy Note tables a staff member checked against the PDF page and approved. -->
              @if (d.policyNoteTables.length) {
                <ui-panel [level]="2" [title]="i18n.t('From the Policy Note')" [count]="d.policyNoteTables.length"
                  [description]="i18n.t('Tables from the department’s own Policy Note, copied exactly as printed. Each one was checked against the PDF page by NammaTN staff before it was shown here.')">
                  <div class="db-pn">
                    @for (t of d.policyNoteTables; track t.id) {
                      <section class="db-pn-item">
                        <h3 class="db-doc-title">{{ t.title }}</h3>
                        <p class="db-sub">
                          @if (t.scope) { {{ t.scope }} · }
                          @if (t.unit) { {{ i18n.t('Unit') }}: {{ t.unit }} · }
                          @if (t.period) { {{ t.period }} · }
                          <a class="db-link" [href]="pnUrl(t.noteUrl, t.pdfPage)" target="_blank" rel="noopener noreferrer">{{ i18n.t('Policy Note') }} {{ t.noteYear }}, {{ pnPages(t.pdfPage, t.pdfPageEnd) }}<svg lucideExternalLink aria-hidden="true"></svg></a>
                        </p>
                        <app-policy-note-table [columns]="t.columns" [cells]="t.rows" [caption]="t.title" />
                        @if (t.notes) { <p class="db-sub">{{ t.notes }}</p> }
                        <p class="db-sub">{{ i18n.tf('Checked against the PDF on {date}', { date: day(t.reviewedAt.slice(0, 10)) }) }}</p>
                      </section>
                    }
                  </div>
                </ui-panel>
              }

              <ui-panel [level]="2" [title]="i18n.t('Budget announcements')" [count]="d.announcements.length"
                [description]="i18n.t('Announced in the 2026-27 budget speech, with how each is funded and how far it has got.')">
                <a actions hlmBtn variant="link" size="sm" class="db-more" routerLink="/announcements" [queryParams]="{ type: 'budget', department: d.department.slug }">{{ i18n.t('Track these announcements') }}</a>
                @if (d.announcements.length) {
                  <ui-data-table [columns]="announcementColumns()" [rows]="d.announcements" [rowKey]="byRegistryId" [pageSize]="10" [pageSizes]="[10, 25, 50]"
                    [caption]="i18n.t('Budget announcements')">
                    <ng-template uiCell="title" let-a>
                      <a class="db-link db-wrap" [href]="a.sourceUrl" target="_blank" rel="noopener noreferrer">{{ a.title }}</a>
                    </ng-template>
                    <ng-template uiCell="amount" let-a>
                      @if (amount(a).value != null) {
                        <span class="db-num">{{ cr(amount(a).value) }}</span>
                        <span class="db-sub">{{ i18n.t(amount(a).thisYear ? 'this year' : 'as stated') }}</span>
                      } @else {
                        <span class="db-muted">{{ i18n.t('Not stated') }}</span>
                      }
                    </ng-template>
                    <ng-template uiCell="funding" let-a><span class="db-wrap db-wrap--narrow">{{ i18n.t(funding(a.fundingStatus)) }}</span></ng-template>
                    <ng-template uiCell="stage" let-a><span hlmBadge variant="outline">{{ stage(a) }}</span></ng-template>
                  </ui-data-table>
                } @else {
                  <p class="db-empty">{{ i18n.t('No budget announcements are recorded for this department.') }}</p>
                }
              </ui-panel>

              <ui-panel [level]="2" [title]="i18n.t('Schemes')" [count]="d.schemes.length"
                [description]="i18n.t('Major schemes with their 2026-27 allocation, ₹ crore.')">
                @if (d.schemes.length) {
                  <ui-data-table [columns]="schemeColumns()" [rows]="d.schemes" [rowKey]="bySlug" [pageSize]="10" [pageSizes]="[10, 25, 50]"
                    [caption]="i18n.t('Schemes')">
                    <ng-template uiCell="name" let-s>
                      @if (s.sourceUrl) { <a class="db-link db-wrap" [href]="s.sourceUrl" target="_blank" rel="noopener noreferrer">{{ s.name }}</a> } @else { <span class="db-wrap">{{ s.name }}</span> }
                    </ng-template>
                    <ng-template uiCell="allocation" let-s><span class="db-num">{{ s.allocation > 0 ? cr(s.allocation) : i18n.t('Not stated') }}</span></ng-template>
                    <ng-template uiCell="status" let-s><span hlmBadge variant="outline">{{ i18n.t(s.status === 'new' ? 'New' : 'Ongoing') }}</span></ng-template>
                  </ui-data-table>
                } @else {
                  <p class="db-empty">{{ i18n.t('No schemes are recorded for this department.') }}</p>
                }
              </ui-panel>

              <ui-panel [level]="2" [title]="i18n.t('Official documents')"
                [description]="i18n.t('Each document opens on the official site in a new tab. NammaTN links them; it does not summarise them.')">
                <div class="db-docs">
                  <section class="db-doc">
                    <h3 class="db-doc-title">{{ i18n.t('Policy Note') }}</h3>
                    @if (d.documents.policyNotes.length) {
                      <ul class="db-doc-list">
                        @for (p of d.documents.policyNotes; track p.url) {
                          <li><a class="db-link" [href]="p.url" target="_blank" rel="noopener noreferrer">{{ i18n.t('Policy Note') }} {{ p.year }}<svg lucideExternalLink aria-hidden="true"></svg></a>
                            <span class="db-sub">{{ i18n.tf('{n} pages', { n: p.pageCount }) }}</span></li>
                        }
                      </ul>
                    } @else { <p class="db-muted">{{ i18n.t('No Policy Note is listed for this department.') }}</p> }
                  </section>
                  <section class="db-doc">
                    <h3 class="db-doc-title">{{ i18n.t('Demand books (RBE 2026-27)') }}</h3>
                    @if (d.documents.demandBooks.length) {
                      <ul class="db-doc-list">
                        @for (b of d.documents.demandBooks; track b.number) {
                          <li><a class="db-link" [href]="b.url" target="_blank" rel="noopener noreferrer">{{ i18n.t('Demand') }} {{ b.number }} · {{ title(b.name) }}<svg lucideExternalLink aria-hidden="true"></svg></a></li>
                        }
                      </ul>
                    } @else { <p class="db-muted">{{ i18n.t('No demand book of its own.') }}</p> }
                  </section>
                  <section class="db-doc">
                    <h3 class="db-doc-title">{{ i18n.t('CAG Appropriation Accounts') }}</h3>
                    @if (d.documents.cagGrantNumbers.length) {
                      <p class="db-text">{{ i18n.tf(d.documents.cagGrantNumbers.length === 1 ? 'Grant No. {n} in the CAG Appropriation Accounts' : 'Grant Nos. {n} in the CAG Appropriation Accounts', { n: d.documents.cagGrantNumbers.join(', ') }) }}</p>
                    } @else {
                      <p class="db-muted">{{ i18n.t('No grant of its own in the CAG Appropriation Accounts.') }}</p>
                    }
                    <ul class="db-doc-inline">
                      @for (e of d.documents.appropriationAccounts.editions; track e.year) {
                        <li><a class="db-link" [href]="e.url" target="_blank" rel="noopener noreferrer">{{ e.year }}<svg lucideExternalLink aria-hidden="true"></svg></a></li>
                      }
                      <li><a class="db-link" [href]="d.documents.appropriationAccounts.archiveUrl" target="_blank" rel="noopener noreferrer">{{ i18n.t('Earlier years') }}<svg lucideExternalLink aria-hidden="true"></svg></a></li>
                    </ul>
                    <p class="db-sub">{{ i18n.t('Grant-by-grant actual spending, audited by the CAG. Grant numbers as in 2024-25.') }}</p>
                  </section>
                </div>
              </ui-panel>

              <app-audit-findings [findings]="d.auditFindings" />

              <ui-panel [level]="2" [title]="i18n.t('CAG audit reports covering this department')" [count]="d.documents.auditReports.length"
                [description]="i18n.t('Reports of the Comptroller and Auditor General tabled in the Assembly since 2020, newest first.')">
                @if (d.documents.auditReports.length) {
                  <ui-data-table [columns]="auditColumns()" [rows]="d.documents.auditReports" [rowKey]="byId" [pageSize]="10" [pageSizes]="[10, 25, 50]"
                    [caption]="i18n.t('CAG audit reports covering this department')">
                    <ng-template uiCell="title" let-r><span class="db-wrap">{{ r.title }}<span class="db-sub">{{ r.type }}</span></span></ng-template>
                    <ng-template uiCell="tabled" let-r>{{ day(r.tabledDate) }}</ng-template>
                    <ng-template uiCell="link" let-r>
                      <span class="db-links">
                      @if (r.url) { <a class="db-link" [href]="r.url" target="_blank" rel="noopener noreferrer">{{ i18n.t('Report page') }}<svg lucideExternalLink aria-hidden="true"></svg></a> }
                      @if (r.pdfUrl) { <a class="db-link" [href]="r.pdfUrl" target="_blank" rel="noopener noreferrer">PDF<svg lucideExternalLink aria-hidden="true"></svg></a> }
                      </span>
                    </ng-template>
                  </ui-data-table>
                } @else {
                  <p class="db-empty">{{ i18n.t('No CAG audit report tabled since 2020 is mapped to this department.') }}</p>
                }
              </ui-panel>

              @if (downloads().length) {
                <ui-panel [level]="2" [title]="i18n.t('Download this department’s data')" [count]="downloads().length"
                  [description]="i18n.t('The rows behind this page as CSV files. Every row links the official page it was read from.')">
                  <app-budget-downloads [datasets]="downloads()" />
                </ui-panel>
              }

              <ui-source-note [asOfLabel]="i18n.t('Documents checked')" [asOf]="d.asOf" [sources]="sources()"
                [coverage]="i18n.t('Figures are from the Revised Budget Estimates 2026-27 demand books. Policy Notes and CAG reports are linked, not summarised.')" />
            </div>
          </div>
        }
      </ui-async>
    </ui-detail-page>
  `,
})
export class DepartmentBudgetComponent {
  private readonly api = inject(DepartmentBudgetService);
  private readonly meta = inject(MetaService);
  private readonly destroyRef = inject(DestroyRef);
  readonly i18n = injectDetailI18n();

  readonly slug = toSignal(inject(ActivatedRoute).paramMap.pipe(map((p) => p.get('slug') ?? '')), { initialValue: '' });
  readonly page = signal<DepartmentBudgetPage | null>(null);
  private readonly transparency = inject(BudgetTransparencyService);
  /** This department's CSV downloads (only datasets with rows for it). */
  readonly downloads = signal<DownloadDataset[]>([]);
  private readonly status = signal<AsyncState>('loading');
  readonly state = computed<AsyncState>(() => this.status());

  /** Overview · Public record · Budget & spending — the tabs shared by the three department pages. */
  readonly tabs = computed(() => departmentTabs(this.page()?.department.slug ?? this.slug(), this.i18n));

  readonly own = computed(() => ownDemands(this.page()?.demands ?? []));
  readonly hasStatewide = computed(() => (this.page()?.demands ?? []).some((d) => d.statewideCharge));
  readonly kpis = computed(() => {
    const p = this.page();
    return p ? departmentKpis(p) : departmentKpis({ demands: [], allocation: null, stateDepartmentalTotal: 0 });
  });
  readonly stages = computed(() => stageRows(this.page()?.demands ?? []));
  readonly units = computed(() => unitRows(this.page()?.demands ?? []));
  readonly topUnits = computed<BarListRow[]>(() => this.units().slice(0, 10).map((u) => ({ label: displayCase(u.name), count: Math.round(u.total) })));
  readonly heads = computed(() => headRows(this.page()?.demands ?? []));
  readonly sources = computed<SourceLink[]>(() => {
    const books = this.page()?.documents.demandBooks ?? [];
    return [{ label: this.i18n.t('Revised Budget Estimates 2026-27 demand books, Finance Department'), href: books[0]?.url ?? null }];
  });

  constructor() {
    effect(() => {
      if (this.slug()) this.load();
    });
  }

  load(): void {
    const slug = this.slug();
    this.status.set('loading');
    this.downloads.set([]);
    this.transparency.sourceIndex(slug).pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: (ix) => this.downloads.set(ix.datasets.filter((d) => d.key !== 'sources')),
      error: () => this.downloads.set([]),
    });
    this.api.department(slug, FISCAL_YEAR).pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: (d) => {
        this.page.set(d);
        this.status.set('ready');
        this.meta.set(departmentBudgetMeta(d.department, this.i18n));
      },
      error: (e: { status?: number }) => {
        this.page.set(null);
        // Unknown slug → "not available" state + noindex; transient errors keep Retry.
        if (e?.status === 404) {
          this.status.set('empty');
          this.meta.noindex();
        } else {
          this.status.set('error');
        }
      },
    });
  }

  readonly byKey = (r: { key: string }) => r.key;
  readonly byRegistryId = (a: BudgetAnnouncement) => a.registryId;
  readonly bySlug = (s: Scheme) => s.slug;
  readonly byId = (r: CagAuditReport) => r.id;

  cr(v: number | null | undefined): string { return formatCrore(v, this.i18n.t('Not published')); }
  /** "+₹1,250 cr" / "−₹122 cr" (sign before the rupee symbol). */
  signed(v: number): string { return v < 0 ? `−${formatCrore(-v)}` : signedCrore(v); }
  pct(v: number): string { return this.i18n.tf('{pct} vs Revised Estimates 2025-26', { pct: signedPct(v) }); }
  share(v: number): string { return `${v.toFixed(1)}%`; }
  pages(p: string): string { return pageRange(p); }
  pnPages(from: number, to: number): string { return pdfPages(from, to); }
  pnUrl(url: string, page: number): string { return pdfPageUrl(url, page); }
  title(t: string): string { return displayCase(t); }
  amount(a: BudgetAnnouncement) { return announcementAmount(a); }
  funding(s: string): string { return fundingStatusLabel(s); }
  stage(a: BudgetAnnouncement): string {
    const s = stageDef(a.stage ?? (a.currentYearProvision != null ? 'funded' : 'announced'));
    return this.i18n.lang() === 'ta' ? s.labelTa : s.label;
  }
  day(iso: string): string {
    if (!iso) return '';
    return new Intl.DateTimeFormat(this.i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' })
      .format(new Date(`${iso}T00:00:00Z`));
  }

  readonly stageColumns = computed<DataTableColumn<StageRow>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    return [
      { key: 'demand', header: t('Demand') },
      { key: 'accounts', header: t('Accounts 2024-25'), align: 'end' },
      { key: 're', header: t('RE 2025-26'), align: 'end' },
      { key: 'ibe', header: t('Interim BE 2026-27'), align: 'end' },
      { key: 'rbe', header: t('RBE 2026-27'), align: 'end' },
    ];
  });

  readonly unitColumns = computed<DataTableColumn<UnitRow>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    return [
      { key: 'name', header: t('Office'), sortable: true, value: (u) => u.name },
      { key: 'revenue', header: t('Revenue'), align: 'end', sortable: true, value: (u) => u.revenue },
      { key: 'capital', header: t('Capital'), align: 'end', sortable: true, value: (u) => u.capital },
      { key: 'total', header: t('Total (incl. loans and charged)'), align: 'end', sortable: true, value: (u) => u.total },
      { key: 'source', header: t('Source') },
    ];
  });

  readonly headColumns = computed<DataTableColumn<HeadRow>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    const cr = (f: (h: HeadRow) => number) => (h: HeadRow) => this.cr(f(h));
    return [
      { key: 'head', header: t('Major head'), value: (h) => `${h.majorHead} ${h.name}` },
      { key: 'acc', header: t('Accounts 2024-25'), align: 'end', value: cr((h) => h.accounts) },
      { key: 're', header: t('RE 2025-26'), align: 'end', value: cr((h) => h.re) },
      { key: 'ibe', header: t('Interim BE 2026-27'), align: 'end', value: cr((h) => h.ibe) },
      { key: 'rbe', header: t('RBE 2026-27'), align: 'end', value: cr((h) => h.rbe) },
      { key: 'source', header: t('Source') },
    ];
  });

  readonly announcementColumns = computed<DataTableColumn<BudgetAnnouncement>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    return [
      { key: 'title', header: t('Announcement') },
      { key: 'amount', header: t('Amount'), align: 'end' },
      { key: 'funding', header: t('Funding') },
      { key: 'stage', header: t('Stage') },
    ];
  });

  readonly schemeColumns = computed<DataTableColumn<Scheme>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    return [
      { key: 'name', header: t('Scheme') },
      { key: 'allocation', header: t('Allocation'), align: 'end' },
      { key: 'status', header: t('Status') },
    ];
  });

  readonly auditColumns = computed<DataTableColumn<CagAuditReport>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    return [
      { key: 'reportNumber', header: t('Report no.'), value: (r) => r.reportNumber },
      { key: 'title', header: t('Title') },
      { key: 'tabled', header: t('Tabled') },
      { key: 'link', header: t('Link') },
    ];
  });
}
