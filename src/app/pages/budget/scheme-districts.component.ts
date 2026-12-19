import { ChangeDetectionStrategy, Component, computed, inject, input, signal } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { LucideInfo, provideLucideIcons } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmToggleGroup, HlmToggleGroupItem } from '@spartan-ng/helm/toggle-group';
import { catchError, of } from 'rxjs';
import { environment } from '../../../environments/environment';
import type { CagAuditReport, JJMDistrict, JJMDistricts, SchemeDistricts, WDCDistrict, WDCDistricts, WDCOutput } from '../../core/api/generated/models';
import { DistrictsService } from '../../core/districts/districts.service';
import { BarListComponent } from '../../shared/charts/bar-list.component';
import { DistrictChoroplethComponent } from '../../shared/portal-geo/district-choropleth.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent, type SourceLink } from '../../ui/dashboard/source-note.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn, type DataTableSort } from '../../ui/data-table.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PanelComponent } from '../../ui/panel.component';
import { SelectDirective } from '../../ui/select.directive';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { formatCrore } from './budget-format';
import {
  type JjmMetric, type JjmRow, type WdcRow, indian, jjmMapMetrics, jjmRows, jjmYearBars, lakhs, pctOf, pctText, rsToCr, wdcRows, wdcYearBars,
} from './scheme-districts';

/** Rupees crore with two places, Indian grouping: ₹270.99 cr. */
function n2(v: number): string {
  return v.toLocaleString('en-IN', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

function cr2(v: number): string {
  return `₹${n2(v)} cr`;
}

/**
 * "District by district" — where a Union scheme's money and work went, as the
 * scheme's own public portal reports it. One panel for both snapshots
 * (`data.jjm` = Jal Jeevan Mission, `data.wdc` = WDC-PMKSY 2.0 watersheds):
 * a KPI strip, a district table, a district map, a year-by-year strip and
 * the caveats. The figures are entered by the State on the Union portal, are
 * not audited, and are a dated snapshot ("As read on …").
 *
 * Usage: `<app-scheme-districts [data]="page.schemeDistricts[0]" [auditReports]="page.documents.auditReports" />`
 */
@Component({
  selector: 'app-scheme-districts',
  standalone: true,
  imports: [
    HlmBadge, HlmButton, HlmToggleGroup, HlmToggleGroupItem, BarListComponent, DistrictChoroplethComponent, DataTableComponent,
    DataTableCellDirective, NoticeComponent, PanelComponent, SelectDirective, SourceNoteComponent, StatTileComponent,
  ],
  providers: [provideLucideIcons(LucideInfo)],
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { '[attr.id]': 'data().scheme' },
  styles: [`
    :host { display: block; min-width: 0; scroll-margin-top: var(--ds-space-lg); }
    .sd-body { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }
    .sd-kpis { display: grid; grid-template-columns: repeat(auto-fit, minmax(11rem, 1fr)); gap: var(--ds-space-sm); }
    .sd-kpis > ui-stat-tile { min-width: 0; }
    @media (max-width: 30rem) { .sd-kpis { grid-template-columns: 1fr 1fr; } }
    .sd-sub { margin: 0; font-size: var(--ds-text-card-title); font-weight: 700; color: var(--text-primary); }
    .sd-hint { margin: 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .sd-list { margin: 0; padding-inline-start: 1.1rem; display: flex; flex-direction: column; gap: var(--ds-space-2xs); }
    .sd-link { color: var(--text-brand); font-weight: 600; text-decoration: none; }
    .sd-link:hover { text-decoration: underline; }
    .sd-bar { display: flex; flex-wrap: wrap; gap: var(--ds-space-sm); align-items: center; justify-content: space-between; }
    .sd-field { display: inline-flex; align-items: center; gap: var(--ds-space-xs); font-size: var(--ds-text-label); color: var(--text-secondary); }
    .sd-select { min-width: 10rem; max-width: 100%; }
    .sd-map { height: 26rem; min-height: 18rem; border: 1px solid var(--border-default); border-radius: var(--ds-radius-md); overflow: hidden; background: var(--surface-muted); }
    .sd-map-ph { width: 100%; height: 100%; }
    @media (max-width: 40rem) { .sd-map { height: 21rem; } }
    .sd-pick { margin: 0; font-size: var(--ds-text-body); color: var(--text-primary); min-height: 1.5em; }
    .sd-num { font-variant-numeric: tabular-nums; white-space: nowrap; }
    .sd-charts { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--ds-space-lg); }
    @media (max-width: 48rem) { .sd-charts { grid-template-columns: minmax(0, 1fr); } }
    .sd-chart { display: flex; flex-direction: column; gap: var(--ds-space-xs); min-width: 0; }
    .sd-wrap { display: inline-block; min-width: min(16rem, 60vw); max-width: 30rem; white-space: normal; overflow-wrap: anywhere; }
  `],
  template: `
    @if (jjm(); as j) {
      <ui-panel [level]="2" [title]="i18n.t('Jal Jeevan Mission: tap water in rural homes')"
        [description]="i18n.t('Rural households with a tap connection, district by district, and the mission’s money each year, as reported on the Union Jal Shakti Ministry’s portal.')">
        <a actions hlmBtn variant="outline" size="sm" [href]="csvHref()" rel="noopener">{{ i18n.t('Download CSV') }}</a>
        <div class="sd-body">
          <ui-notice tone="muted" [icon]="'info'" [title]="i18n.t('How to read these figures')">
            <ul class="sd-list">
              <li>{{ i18n.t('Reported by the State on the Union Jal Shakti portal; not audited. A connection is counted when it is reported, which is not the same as water arriving every day.') }}</li>
              <li>{{ i18n.t('Rural households only. Chennai and town areas are outside the mission.') }}</li>
              <li>{{ i18n.t('District spending is where a scheme is recorded. Schemes that serve several districts are booked to one, so do not read it as spending per household.') }}</li>
              <li>{{ i18n.tf('The State revises its household count ({a} crore on 1 April 2019, {b} crore on 1 April 2020, {c} crore now), so a percentage can move without a new connection.', householdBase()) }}</li>
              @if (audit(); as r) {
                <li><a class="sd-link" [href]="r.url" target="_blank" rel="noopener noreferrer">{{ i18n.tf('CAG’s performance audit of the mission, Report {n}', { n: r.reportNumber }) }}</a></li>
              }
            </ul>
          </ui-notice>

          <div class="sd-kpis">
            <ui-stat-tile wrap [label]="i18n.t('Rural homes with a tap')" [value]="pctText(j.state.withTap, j.state.households)"
              [hint]="i18n.tf('{a} of {b} homes', { a: indian(j.state.withTap), b: indian(j.state.households) })" />
            <ui-stat-tile wrap [label]="i18n.t('Before the mission')" [value]="pctText(j.state.withTapAtStart, j.state.households, 1)"
              [hint]="i18n.tf('{n} homes had a tap on 1 April 2019, as a share of today’s household count', { n: indian(j.state.withTapAtStart) })" />
            <ui-stat-tile wrap [label]="i18n.t('Districts fully covered')" [value]="i18n.tf('{a} of {b}', { a: j.state.districtsFull, b: j.districts.length })"
              [hint]="i18n.tf('{n} certified', { n: j.state.districtsCertified })" />
            <ui-stat-tile wrap [label]="i18n.t('Spent since 2019-20')" [value]="crore(j.cumulative.expTotalCr)"
              [hint]="i18n.tf('Union and State together, to {year}', { year: lastYear() })" />
            <ui-stat-tile wrap [label]="i18n.t('Released by the Union')" [value]="crore(j.cumulative.centralReleaseCr)"
              [hint]="i18n.tf('Union share, 2019-20 to {year}', { year: lastYear() })" />
          </div>

          <h3 class="sd-sub">{{ i18n.t('Coverage by district') }}</h3>
          <div hlmToggleGroup variant="segment" [spacing]="0" type="single" [nullable]="false" [value]="metric()"
            (valueChange)="setMetric($event)" [attr.aria-label]="i18n.t('Choose what the map shows')">
            <button hlmToggleGroupItem type="button" value="coverage">{{ i18n.t('Homes with a tap (%)') }}</button>
            <button hlmToggleGroupItem type="button" value="without">{{ i18n.t('Homes without a tap') }}</button>
            <button hlmToggleGroupItem type="button" value="spent">{{ i18n.t('Spent since 2019-20 (₹ crore)') }}</button>
          </div>
          <div class="sd-map">
            @defer (on viewport) {
              <app-district-choropleth [metrics]="jjmMap()" [metricLabel]="metricLabel()" [metricMin]="metric() === 'coverage' ? 40 : 0"
                [valueSuffix]="metric() === 'coverage' ? '%' : ''" [emptyLabel]="i18n.t('Urban: outside the mission')"
                [selectedLgdCode]="pickLgd() ? '' + pickLgd() : ''" [ariaLabel]="i18n.t('Map of Tamil Nadu districts shaded by the selected measure')"
                (selectDistrict)="pickLgd.set(+$event.lgdCode)" />
            } @placeholder {
              <div class="sd-map-ph"></div>
            }
          </div>
          <p class="sd-pick" aria-live="polite">{{ jjmPick() }}</p>

          <div class="sd-bar">
            <h3 class="sd-sub">{{ i18n.t('Every district') }}</h3>
            <label class="sd-field">{{ i18n.t('Spending year') }}
              <select hlmSelect class="sd-select" (change)="fy.set($any($event.target).value)">
                <option value="all" [selected]="fy() === 'all'">{{ i18n.tf('Since {year}', { year: firstYear() }) }}</option>
                @for (y of yearsDesc(); track y) { <option [value]="y" [selected]="fy() === y">{{ y }}</option> }
              </select>
            </label>
          </div>
          <ui-data-table [columns]="jjmColumns()" [rows]="jjmTable()" [rowKey]="byLgd" [(sort)]="jjmSort"
            [pageSize]="10" [pageSizes]="[10, 25, 50]" [caption]="i18n.t('Jal Jeevan Mission by district')">
            <ng-template uiCell="households" let-r><span class="sd-num">{{ indian(r.households) }}</span></ng-template>
            <ng-template uiCell="withTap" let-r><span class="sd-num">{{ indian(r.withTap) }}</span></ng-template>
            <ng-template uiCell="pct" let-r><span class="sd-num">{{ r.pct.toFixed(2) }}%</span></ng-template>
            <ng-template uiCell="without" let-r><span class="sd-num">{{ indian(r.without) }}</span></ng-template>
            <ng-template uiCell="schemes" let-r><span class="sd-num">{{ indian(r.schemes) }}</span></ng-template>
            <ng-template uiCell="spendCr" let-r><span class="sd-num">{{ n2(r.spendCr) }}</span></ng-template>
            <ng-template uiCell="certified" let-r>
              @if (r.certified) { <span hlmBadge variant="resolved">{{ i18n.t('Certified') }}</span> } @else { <span aria-label="—">—</span> }
            </ng-template>
          </ui-data-table>

          <h3 class="sd-sub">{{ i18n.t('Money by year') }}</h3>
          <div class="sd-charts">
            <div class="sd-chart">
              <p class="sd-hint">{{ i18n.t('Union release each year, ₹ crore') }}</p>
              <app-bar-list [rows]="jjmBars().release" colorVar="--brand" />
            </div>
            <div class="sd-chart">
              <p class="sd-hint">{{ i18n.t('Spent each year, Union and State together, ₹ crore') }}</p>
              <app-bar-list [rows]="jjmBars().spent" colorVar="--civic-mid" />
            </div>
          </div>

          <ui-source-note foot compact [asOf]="data().asOf" [asOfLabel]="i18n.t('As read on')" [sources]="jjmSources()"
            [coverage]="i18n.t('The Union release for 2023-24 and 2024-25 matches CAG’s Finance Accounts, Appendix VI, within ₹1 crore.')" />
        </div>
      </ui-panel>
    } @else if (wdc(); as w) {
      <ui-panel [level]="2" [title]="i18n.t('Watershed development: WDC-PMKSY 2.0')"
        [description]="i18n.t('Watershed projects sanctioned under the Union Department of Land Resources’ scheme, with spending, work done and people reached, as reported on the scheme portal.')">
        <a actions hlmBtn variant="outline" size="sm" [href]="csvHref()" rel="noopener">{{ i18n.t('Download CSV') }}</a>
        <div class="sd-body">
          <ui-notice tone="muted" [icon]="'info'" [title]="i18n.t('How to read these figures')">
            <ul class="sd-list">
              <li>{{ i18n.t('Figures are entered by the State agency (TAWDEVA) on the Union portal and are not audited.') }}</li>
              <li>{{ i18n.t('These are the portal’s own measures, not CAG’s audited Union releases. The two differ; CAG’s audited accounts are on the Budget page and are the figure for the audited year.') }}</li>
              <li>{{ i18n.tf('Spending is payments made through PFMS, counted in the district of the paying office. ₹{n} crore was paid at State level and is in no district.', { n: stateLevelCr() }) }}</li>
              <li>{{ i18n.t('Covers WDC-PMKSY 2.0 only, from 2021-22. Earlier watershed projects are not included.') }}</li>
            </ul>
          </ui-notice>

          <div class="sd-kpis">
            <ui-stat-tile wrap [label]="i18n.t('Projects sanctioned')" [value]="w.state.projects" [hint]="i18n.tf('in {n} districts', { n: w.districts.length })" />
            <ui-stat-tile wrap [label]="i18n.t('Area under projects')" [value]="i18n.tf('{n} lakh ha', { n: lakhs(w.state.areaHa) })"
              [hint]="i18n.tf('{n} hectares', { n: indian(w.state.areaHa) })" />
            <ui-stat-tile wrap [label]="i18n.t('Sanctioned cost')" [value]="cr2(w.state.costLakh / 100)"
              [hint]="i18n.tf('Union {c}, State {s}', { c: cr2(w.state.centralLakh / 100), s: cr2(w.state.stateLakh / 100) })" />
            <ui-stat-tile wrap [label]="i18n.t('Spent so far')" [value]="cr2(rsToCr(w.state.expenditureRs))"
              [hint]="i18n.tf('{p}% of the sanctioned cost', { p: pctOf(w.state.expenditureRs, w.state.costLakh * 100000, 1) })" />
            <ui-stat-tile wrap [label]="i18n.t('Person-days of work')" [value]="i18n.tf('{n} lakh', { n: lakhs(w.state.personDays) })" />
            <ui-stat-tile wrap [label]="i18n.t('Farmers benefitted')" [value]="i18n.tf('{n} lakh', { n: lakhs(w.state.farmers) })"
              [hint]="i18n.tf('{n} of them women', { n: indian(w.state.farmersWomen) })" />
          </div>

          <div class="sd-bar">
            <h3 class="sd-sub">{{ i18n.t('Districts with projects') }}</h3>
            <div hlmToggleGroup variant="segment" [spacing]="0" type="single" [nullable]="false" [value]="view()"
              (valueChange)="setView($event)" [attr.aria-label]="i18n.t('Choose a view')">
              <button hlmToggleGroupItem type="button" value="table">{{ i18n.t('Table') }}</button>
              <button hlmToggleGroupItem type="button" value="map">{{ i18n.t('Map') }}</button>
            </div>
          </div>
          <p class="sd-hint">{{ i18n.tf('Only {n} of 38 districts have a sanctioned project.', { n: w.districts.length }) }}</p>
          @if (view() === 'map') {
            <div class="sd-map">
              @defer (on viewport) {
                <app-district-choropleth [metrics]="wdcMap()" [metricLabel]="i18n.t('Spent so far, ₹ crore')" [emptyLabel]="i18n.t('No project')"
                  [ariaLabel]="i18n.t('Map of Tamil Nadu districts shaded by the selected measure')"
                  (selectDistrict)="pickWdc($event.lgdCode)" />
              } @placeholder {
                <div class="sd-map-ph"></div>
              }
            </div>
          } @else {
            <ui-data-table [columns]="wdcColumns()" [rows]="wdcTable()" [rowKey]="byLgd" [(sort)]="wdcSort"
              [paginate]="false" [caption]="i18n.t('Watershed projects by district')">
              <ng-template uiCell="projects" let-r><span class="sd-num">{{ r.projects }}</span></ng-template>
              <ng-template uiCell="areaHa" let-r><span class="sd-num">{{ indian(r.areaHa) }}</span></ng-template>
              <ng-template uiCell="costCr" let-r><span class="sd-num">{{ n2(r.costCr) }}</span></ng-template>
              <ng-template uiCell="spentCr" let-r><span class="sd-num">{{ n2(r.spentCr) }}</span></ng-template>
              <ng-template uiCell="spentPct" let-r><span class="sd-num">{{ r.spentPct.toFixed(1) }}%</span></ng-template>
              <ng-template uiCell="personDays" let-r><span class="sd-num">{{ indian(r.personDays) }}</span></ng-template>
              <ng-template uiCell="farmers" let-r><span class="sd-num">{{ indian(r.farmers) }}</span></ng-template>
            </ui-data-table>
          }

          <div class="sd-bar">
            <h3 class="sd-sub">{{ i18n.t('District detail') }}</h3>
            <label class="sd-field">{{ i18n.t('Choose a district') }}
              <select hlmSelect class="sd-select" (change)="pickWdc($any($event.target).value)">
                @for (d of w.districts; track d.lgdCode) {
                  <option [value]="d.lgdCode" [selected]="d.lgdCode === wdcSel()?.lgdCode">{{ nameOf(d) }}</option>
                }
              </select>
            </label>
          </div>
          @if (wdcSel(); as d) {
            <p class="sd-hint">{{ i18n.tf('Projects in {district}', { district: nameOf(d) }) }}</p>
            <ui-data-table [columns]="projectColumns()" [rows]="d.projectList" [rowKey]="byName" [paginate]="false" [caption]="i18n.tf('Projects in {district}', { district: nameOf(d) })">
              <ng-template uiCell="name" let-p><span class="sd-wrap">{{ p.name }}</span></ng-template>
              <ng-template uiCell="areaHa" let-p><span class="sd-num">{{ indian(p.areaHa) }}</span></ng-template>
              <ng-template uiCell="costLakh" let-p><span class="sd-num">{{ n2(p.costLakh / 100) }}</span></ng-template>
            </ui-data-table>
            <p class="sd-hint">{{ i18n.tf('Work done in {district}', { district: nameOf(d) }) }}</p>
            <ui-data-table [columns]="outputColumns()" [rows]="d.outputs" [rowKey]="byCode" [paginate]="false" [caption]="i18n.tf('Work done in {district}', { district: nameOf(d) })">
              <ng-template uiCell="label" let-o><span class="sd-wrap">{{ i18n.t(o.label) }}</span></ng-template>
              <ng-template uiCell="unit" let-o>{{ i18n.t(o.unit === 'ha' ? 'hectares' : 'numbers') }}</ng-template>
              <ng-template uiCell="target" let-o><span class="sd-num">{{ amount(o.target) }}</span></ng-template>
              <ng-template uiCell="achieved" let-o><span class="sd-num">{{ amount(o.achieved) }}</span></ng-template>
              <ng-template uiCell="pct" let-o><span class="sd-num">{{ outputPct(o) }}</span></ng-template>
            </ui-data-table>
          }

          <h3 class="sd-sub">{{ i18n.t('Money and spending by year') }}</h3>
          <div class="sd-charts">
            <div class="sd-chart">
              <p class="sd-hint">{{ i18n.t('Union release orders listed on the scheme portal, ₹ crore') }}</p>
              <app-bar-list [rows]="wdcBars().releases" colorVar="--brand" />
            </div>
            <div class="sd-chart">
              <p class="sd-hint">{{ i18n.t('Spent, by year, ₹ crore') }}</p>
              <app-bar-list [rows]="wdcBars().spent" colorVar="--civic-mid" />
              <p class="sd-hint">{{ i18n.t('The portal reports spending by year from 2022-23.') }}</p>
            </div>
          </div>

          <ui-source-note foot compact [asOf]="data().asOf" [asOfLabel]="i18n.t('As read on')" [sources]="wdcSources()" />
        </div>
      </ui-panel>
    }
  `,
})
export class SchemeDistrictsComponent {
  readonly i18n = injectDashboardI18n();
  private readonly districtsApi = inject(DistrictsService);

  readonly data = input.required<SchemeDistricts>();
  /** The department's CAG audit reports, to link the mission's performance audit. */
  readonly auditReports = input<readonly CagAuditReport[]>([]);

  readonly jjm = computed<JJMDistricts | null>(() => this.data().jjm ?? null);
  readonly wdc = computed<WDCDistricts | null>(() => this.data().wdc ?? null);

  /** lgd code → district names as the app already has them (English and Tamil). */
  private readonly districtNames = toSignal(
    this.districtsApi.list().pipe(catchError(() => of([]))),
    { initialValue: [] },
  );
  private readonly nameByLgd = computed(() => new Map(this.districtNames().map((d) => [d.lgdCode, d])));

  readonly indian = indian;
  readonly lakhs = lakhs;
  readonly pctText = pctText;
  readonly pctOf = pctOf;
  readonly rsToCr = rsToCr;
  readonly cr2 = cr2;
  readonly n2 = n2;
  readonly byLgd = (r: { lgdCode: number }) => r.lgdCode;
  readonly byName = (p: { name: string }) => p.name;
  readonly byCode = (o: WDCOutput) => o.code;

  readonly csvHref = computed(() => `${environment.apiUrl}/budget/downloads/${this.data().scheme === 'jjm' ? 'jjm' : 'wdc-pmksy'}-districts.csv`);

  nameOf(d: Pick<JJMDistrict | WDCDistrict, 'lgdCode' | 'name'>): string {
    const known = this.nameByLgd().get(d.lgdCode);
    if (!known) return d.name;
    return this.i18n.lang() === 'ta' && known.nameLocal ? known.nameLocal : known.name;
  }

  crore(v: number): string { return formatCrore(v); }

  // ---- Jal Jeevan Mission ----
  readonly metric = signal<JjmMetric>('coverage');
  readonly fy = signal('all');
  readonly pickLgd = signal(0);
  readonly jjmSort = signal<DataTableSort | null>({ key: 'pct', dir: 'asc' });

  setMetric(v: unknown): void {
    if (v === 'coverage' || v === 'without' || v === 'spent') this.metric.set(v);
  }

  readonly yearsDesc = computed(() => [...(this.jjm()?.years ?? [])].map((y) => y.fy).reverse());
  readonly lastYear = computed(() => this.jjm()?.years.at(-1)?.fy ?? '');
  readonly firstYear = computed(() => this.jjm()?.years[0]?.fy ?? ''); 
  readonly householdBase = computed(() => {
    const s = this.jjm()?.state;
    const c = (n: number | undefined) => ((n ?? 0) / 1e7).toFixed(2);
    return { a: c(s?.householdsApr2019), b: c(s?.householdsApr2020), c: c(s?.households) };
  });
  readonly audit = computed(() => this.auditReports().find((r) => /jal jeevan/i.test(r.title)) ?? null);
  readonly jjmMap = computed(() => (this.jjm() ? jjmMapMetrics(this.jjm()!, this.metric()) : []));
  readonly metricLabel = computed(() => this.i18n.t(
    this.metric() === 'coverage' ? 'Homes with a tap (%)' : this.metric() === 'without' ? 'Homes without a tap' : 'Spent since 2019-20 (₹ crore)'));
  readonly jjmBars = computed(() => jjmYearBars(this.jjm()?.years ?? []));
  readonly jjmTable = computed<JjmRow[]>(() => (this.jjm() ? jjmRows(this.jjm()!, this.fy(), (d) => this.nameOf(d)) : []));

  readonly jjmPick = computed(() => {
    const lgd = this.pickLgd();
    if (!lgd) return this.i18n.t('Select a district on the map to see its figures.');
    const d = this.jjm()?.districts.find((x) => x.lgdCode === lgd);
    if (!d) {
      const known = this.nameByLgd().get(lgd);
      return this.i18n.tf('{name} is urban and outside the mission.', { name: known ? this.nameOf({ lgdCode: lgd, name: known.name }) : '' });
    }
    return this.i18n.tf('{name}: {pct} of homes have a tap ({a} of {b}); {c} of {d} villages are at 100%.', {
      name: this.nameOf(d), pct: pctText(d.withTap, d.households), a: indian(d.withTap), b: indian(d.households),
      c: indian(d.villagesFull), d: indian(d.villages),
    });
  });

  readonly jjmColumns = computed<DataTableColumn<JjmRow>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    return [
      { key: 'name', header: t('District'), sortable: true, value: (r) => r.name },
      { key: 'households', header: t('Homes'), align: 'end', sortable: true, value: (r) => r.households },
      { key: 'withTap', header: t('With a tap'), align: 'end', sortable: true, value: (r) => r.withTap },
      { key: 'pct', header: t('Coverage'), align: 'end', sortable: true, value: (r) => r.pct },
      { key: 'without', header: t('Without a tap'), align: 'end', sortable: true, value: (r) => r.without },
      { key: 'schemes', header: t('Schemes'), align: 'end', sortable: true, value: (r) => r.schemes },
      { key: 'spendCr', header: t('Spent, ₹ crore'), align: 'end', sortable: true, value: (r) => r.spendCr },
      { key: 'certified', header: t('Certified'), sortable: true, value: (r) => (r.certified ? 1 : 0) },
    ];
  });

  readonly jjmSources = computed<SourceLink[]>(() => {
    const s = this.jjm()?.source;
    if (!s) return [];
    return [
      { label: this.i18n.t('Jal Shakti Ministry: coverage dashboard'), href: s.coverage },
      { label: this.i18n.t('Jal Shakti Ministry: spending by district'), href: s.districtSpend },
      { label: this.i18n.t('Jal Shakti Ministry: State accounts of the mission'), href: s.stateFinance },
    ];
  });

  // ---- WDC-PMKSY 2.0 ----
  readonly view = signal<'table' | 'map'>('table');
  readonly wdcSort = signal<DataTableSort | null>({ key: 'spentCr', dir: 'desc' });
  private readonly wdcPicked = signal(0);

  setView(v: unknown): void {
    if (v === 'table' || v === 'map') this.view.set(v);
  }

  pickWdc(lgd: string | number): void {
    this.wdcPicked.set(Number(lgd));
  }

  readonly wdcSel = computed<WDCDistrict | null>(() => {
    const ds = this.wdc()?.districts ?? [];
    return ds.find((d) => d.lgdCode === this.wdcPicked()) ?? ds[0] ?? null;
  });
  readonly stateLevelCr = computed(() => ((this.wdc()?.state.stateLevelExpenditureRs ?? 0) / 1e7).toFixed(2));
  readonly wdcTable = computed<WdcRow[]>(() => (this.wdc() ? wdcRows(this.wdc()!, (d) => this.nameOf(d)) : []));
  readonly wdcMap = computed(() => this.wdcTable().map((r) => ({ lgdCode: String(r.lgdCode), value: Math.round(r.spentCr * 100) / 100 })));
  readonly wdcBars = computed(() => wdcYearBars(this.wdc()?.years ?? []));

  readonly wdcColumns = computed<DataTableColumn<WdcRow>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    return [
      { key: 'name', header: t('District'), sortable: true, value: (r) => r.name },
      { key: 'projects', header: t('Projects'), align: 'end', sortable: true, value: (r) => r.projects },
      { key: 'areaHa', header: t('Area, ha'), align: 'end', sortable: true, value: (r) => r.areaHa },
      { key: 'costCr', header: t('Sanctioned, ₹ crore'), align: 'end', sortable: true, value: (r) => r.costCr },
      { key: 'spentCr', header: t('Spent, ₹ crore'), align: 'end', sortable: true, value: (r) => r.spentCr },
      { key: 'spentPct', header: t('Spent, % of sanctioned'), align: 'end', sortable: true, value: (r) => r.spentPct },
      { key: 'personDays', header: t('Person-days'), align: 'end', sortable: true, value: (r) => r.personDays },
      { key: 'farmers', header: t('Farmers'), align: 'end', sortable: true, value: (r) => r.farmers },
    ];
  });

  readonly projectColumns = computed<DataTableColumn<WDCDistrict['projectList'][number]>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    return [
      { key: 'name', header: t('Project, as the portal names it'), value: (p) => p.name },
      { key: 'fy', header: t('Year sanctioned'), value: (p) => p.fy },
      { key: 'sanctioned', header: t('Sanctioned on'), value: (p) => p.sanctioned },
      { key: 'areaHa', header: t('Area, ha'), align: 'end', value: (p) => p.areaHa },
      { key: 'costLakh', header: t('Cost, ₹ crore'), align: 'end', value: (p) => p.costLakh },
    ];
  });

  readonly outputColumns = computed<DataTableColumn<WDCOutput>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    return [
      { key: 'label', header: t('Work'), value: (o) => this.i18n.t(o.label) },
      { key: 'unit', header: t('Unit'), value: (o) => o.unit },
      { key: 'target', header: t('Target'), align: 'end', value: (o) => o.target },
      { key: 'achieved', header: t('Done'), align: 'end', value: (o) => o.achieved },
      { key: 'pct', header: t('Done, % of target'), align: 'end', value: (o) => o.achieved },
    ];
  });

  readonly wdcSources = computed<SourceLink[]>(() => {
    const s = this.wdc()?.source;
    if (!s) return [];
    const report = (id: string, label: string): SourceLink[] => {
      const r = s.reports.find((x) => x.id === id);
      return r ? [{ label: this.i18n.t(label), href: r.url }] : [];
    };
    return [
      { label: this.i18n.t('WDC-PMKSY 2.0 scheme portal'), href: s.portal },
      ...report('P1', 'Projects sanctioned'), ...report('PF3', 'PFMS expenditure by district'), ...report('PF1', 'Union release orders'),
    ];
  });

  amount(v: number): string {
    return v.toLocaleString('en-IN', { maximumFractionDigits: 2 });
  }

  outputPct(o: WDCOutput): string {
    return o.target > 0 ? `${Math.round((o.achieved * 100) / o.target)}%` : '—';
  }
}
