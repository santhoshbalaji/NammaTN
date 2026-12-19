import { ChangeDetectionStrategy, Component, computed, DestroyRef, inject, input, signal } from '@angular/core';
import { LucideInfo, provideLucideIcons } from '@lucide/angular';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import type { EChartsOption } from 'echarts';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmToggleGroup, HlmToggleGroupItem } from '@spartan-ng/helm/toggle-group';
import { environment } from '../../../environments/environment';
import { BudgetTransparencyService } from '../../core/budget/budget-transparency.service';
import type { StateFinances } from '../../core/api/generated/models';
import { ThemeService } from '../../core/theme/theme.service';
import { clearTokenColorCache, tokenColor } from '../../core/theme/token-color';
import { EchartComponent } from '../../shared/charts/echart.component';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent, type SourceLink } from '../../ui/dashboard/source-note.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn, type DataTableSort } from '../../ui/data-table.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PanelComponent } from '../../ui/panel.component';
import {
  INDICATOR_KEYS, INDICATOR_TEXT, STAGE_LABEL, axisBounds, dots, formatPct, summarise, tableRows, wrapLabel,
  type IndicatorKey, type TableRow,
} from './state-comparison';

/** What the page already shows for Tamil Nadu's liabilities, to set beside RBI's wider definition. */
export interface RepoLiability {
  year: string;
  /** ₹ crore. */
  amount: number;
  /** Per cent of GSDP. */
  pct: number;
}

/**
 * "Tamil Nadu next to other states" — the bottom panel of /budget/fiscal-health.
 * Five indicators for the 28 states from the Reserve Bank of India's study of
 * state budgets (embedded snapshot, `GET /budget/state-comparison`): a dot
 * strip per indicator with Tamil Nadu highlighted and RBI's all-states line,
 * and a sortable table of all 28 states and 3 UTs. Neutral by design: no
 * ranks, no best/worst. Independent of the page's year selector.
 *
 * Usage: `<app-state-comparison [repoLiability]="liability()" />`
 */
@Component({
  selector: 'app-state-comparison',
  standalone: true,
  imports: [
    HlmBadge, HlmToggleGroup, HlmToggleGroupItem, EchartComponent, AsyncComponent, SourceNoteComponent, DataTableComponent,
    DataTableCellDirective, FilterChipsComponent, NoticeComponent, PanelComponent,
  ],
  providers: [provideLucideIcons(LucideInfo)],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styles: [`
    :host { display: block; min-width: 0; }
    .sc-body { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }
    .sc-notes { margin: 0; padding-left: 1.1rem; display: flex; flex-direction: column; gap: var(--ds-space-2xs); }
    .sc-controls { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-sm) var(--ds-space-md); min-width: 0; }
    .sc-year { display: flex; width: 100%; max-width: 100%; }
    .sc-year button { flex: 1 1 0; min-width: 0; padding-inline: var(--ds-space-xs); }
    .sc-head [hlmBadge] { white-space: normal; height: auto; text-align: start; }
    .sc-year button { white-space: normal; text-align: center; }
    .sc-head { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-xs) var(--ds-space-sm); }
    .sc-title { margin: 0; font-size: var(--ds-text-card-title); font-weight: 700; color: var(--text-primary); }
    .sc-caption { margin: 0; font-size: var(--ds-text-body); line-height: 1.5; color: var(--text-primary); }
    .sc-note { margin: 0; font-size: var(--ds-text-meta); line-height: 1.5; color: var(--text-secondary); }
    .sc-num { font-variant-numeric: tabular-nums; white-space: nowrap; }
    .sc-tn { font-weight: 700; color: var(--text-brand); }
    .sc-ut { margin-inline-start: var(--ds-space-2xs); }
  `],
  template: `
    <ui-panel [level]="2" [title]="i18n.t('Tamil Nadu next to other states')"
      [description]="i18n.tf('Deficits and debt for the 28 states, from the Reserve Bank of India’s study of state budgets, {edition} edition.', { edition: edition() })">
      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="3"
        [errorText]="i18n.t('Could not load the state comparison.')" [emptyText]="i18n.t('The state comparison is not available yet.')" (retry)="load()">
        @if (data(); as f) {
          <div class="sc-body">
            <ui-notice tone="warn" [icon]="'info'" [title]="i18n.t('RBI’s liabilities are a wider measure')">
              {{ liabilityNote() }}
            </ui-notice>
            <ui-notice tone="muted" [icon]="'info'" [title]="i18n.t('How to read these figures')">
              <ul class="sc-notes">
                <li>{{ i18n.t('RBI compiles these figures from state budget documents, supplemented by the CAG’s Finance Accounts, so they can differ from how a state presents its own budget.') }}</li>
                <li>{{ i18n.tf('{revised} is a revised estimate and {budget} a budget estimate. Only {accounts} is actual accounts.', { accounts: f.years[0].key, revised: f.years[1].key, budget: f.years[2].key }) }}</li>
                <li>{{ i18n.t('GSDP is revised from time to time. Where the National Statistics Office has no figure, RBI uses the state’s own budget estimate or its own projection.') }}</li>
                <li>{{ i18n.t('The two deficit ratios are computed from RBI’s figures: the deficit in rupees divided by the GSDP implied by RBI’s own liabilities tables. A value marked ≈ could round either way at one decimal.') }}</li>
                <li>{{ i18n.t('Guarantees and borrowing by state-owned companies are outside the deficit and liability figures.') }}</li>
                <li>{{ i18n.t('The all-states line is RBI’s total for all states and union territories with a legislature, as a share of India’s GDP. It is not an average of the states.') }}</li>
              </ul>
            </ui-notice>

            <div class="sc-controls">
              <div hlmToggleGroup class="sc-year" variant="segment" size="sm" [spacing]="0.5" type="single" [nullable]="false"
                [value]="'' + yearIx()" (valueChange)="setYear($event)" [attr.aria-label]="i18n.t('Year')">
                @for (y of f.years; track y.key; let i = $index) {
                  <button hlmToggleGroupItem type="button" [value]="'' + i">{{ y.key }} · {{ i18n.t(stageLabel(y.stage)) }}</button>
                }
              </div>
            </div>
            <ui-filter-chips controlled [options]="chips()" [value]="indicator()" wrap
              [ariaLabel]="i18n.t('Indicator')" (picked)="setIndicator($event)" />

            <div class="sc-head">
              <h3 class="sc-title">{{ i18n.t(text().title) }}</h3>
              <span hlmBadge variant="outline">{{ f.years[yearIx()].key }} · {{ i18n.t(stageLabel(f.years[yearIx()].stage)) }}</span>
              <span hlmBadge variant="secondary">{{ derived() ? i18n.t('Computed from RBI’s figures') : i18n.t('As printed by RBI') }}</span>
            </div>
            <app-echart [option]="chartOption()" height="210px" [ariaLabel]="chartLabel()" />
            <p class="sc-caption">{{ caption() }}</p>

            <h3 class="sc-title">{{ i18n.tf('All states and union territories, {year}', { year: f.years[yearIx()].key }) }}</h3>
            <ui-data-table [columns]="columns()" [rows]="rows()" [rowKey]="byCode" [(sort)]="sort" [pageSize]="25" [pageSizes]="[10, 25, 50]"
              [caption]="i18n.t('Deficits and debt by state')">
              <ng-template uiCell="name" let-r>
                <span [class.sc-tn]="r.code === 'TN'">{{ i18n.t(r.name) }}</span>
                @if (r.kind === 'ut') { <span hlmBadge variant="outline" class="sc-ut">{{ i18n.t('UT') }}</span> }
              </ng-template>
              @for (k of keys; track k) {
                <ng-template [uiCell]="k" let-r><span class="sc-num" [class.sc-tn]="r.code === 'TN'">{{ cell(r, k) }}</span></ng-template>
              }
            </ui-data-table>

            <ui-source-note foot compact [sources]="sources()"
              [coverage]="i18n.t('The three union territories with a legislature (Jammu and Kashmir, NCT Delhi, Puducherry) are in the table only. A negative revenue deficit is a surplus.')" />
          </div>
        }
      </ui-async>
    </ui-panel>
  `,
})
export class StateComparisonComponent {
  readonly i18n = injectDashboardI18n();
  private readonly theme = inject(ThemeService);
  private readonly api = inject(BudgetTransparencyService);
  private readonly destroyRef = inject(DestroyRef);

  /** The liability figure the page shows elsewhere, to compare definitions (omit when not loaded). */
  readonly repoLiability = input<RepoLiability | null>(null);

  readonly data = signal<StateFinances | null>(null);
  private readonly status = signal<'loading' | 'ready' | 'error'>('loading');
  readonly state = computed<AsyncState>(() => this.status() === 'ready' ? 'ready' : this.status());
  readonly yearIx = signal(0);
  readonly indicator = signal<IndicatorKey>('gfdGsdp');
  readonly sort = signal<DataTableSort | null>({ key: 'name', dir: 'asc' });
  readonly keys = INDICATOR_KEYS;

  readonly edition = computed(() => this.data()?.edition ?? '');
  readonly text = computed(() => INDICATOR_TEXT[this.indicator()]);
  readonly derived = computed(() => this.data()?.indicators.find((i) => i.key === this.indicator())?.derived ?? false);
  readonly rows = computed(() => { const f = this.data(); return f ? tableRows(f, this.yearIx()) : []; });
  readonly byCode = (r: TableRow): string => r.code;
  stageLabel(stage: string): string { return STAGE_LABEL[stage] ?? stage; }

  readonly chips = computed<FilterChipOption[]>(() =>
    INDICATOR_KEYS.map((k) => ({ value: k, label: this.i18n.t(INDICATOR_TEXT[k].chip) })));

  readonly columns = computed<DataTableColumn<TableRow>[]>(() => [
    { key: 'name', header: this.i18n.t('State or UT'), sortable: true, value: (r) => r.name },
    ...INDICATOR_KEYS.map((k) => ({
      key: k, header: this.i18n.t(INDICATOR_TEXT[k].header), sortable: true, align: 'end' as const, value: (r: TableRow) => r.values[k],
    })),
  ]);

  readonly liabilityNote = computed(() => {
    const f = this.data();
    const tn = f?.states.find((s) => s.code === 'TN');
    if (!f || !tn) return '';
    const rbi = `₹${Math.round(tn.raw.outstandingLiabilities[0]).toLocaleString('en-IN')} cr`;
    const repo = this.repoLiability();
    const base = this.i18n.tf('RBI counts reserve funds, deposits and advances and contingency funds as liabilities. For Tamil Nadu at the end of March {year} RBI shows {rbi} ({pct}% of GSDP).',
      { year: String(Number(f.years[0].key.slice(0, 4)) + 1), rbi, pct: tn.values.liabGsdp[0].toFixed(1) });
    if (!repo) return base + ' ' + this.i18n.t('The liability figure elsewhere on this page uses a narrower definition, so the two are not comparable.');
    return base + ' ' + this.i18n.tf('The liability panels above use {amount} ({pct}% of GSDP) for {year}. Both are correct for their own definition; do not set one against the other.',
      { amount: `₹${Math.round(repo.amount).toLocaleString('en-IN')} cr`, pct: repo.pct.toFixed(1), year: repo.year });
  });

  readonly summary = computed(() => {
    const f = this.data();
    return f ? summarise(f, this.indicator(), this.yearIx()) : null;
  });

  readonly caption = computed(() => {
    const s = this.summary();
    const f = this.data();
    if (!s || !f) return '';
    const unit = f.indicators.find((i) => i.key === this.indicator())?.unit;
    const args = {
      tn: formatPct(s.tn, s.tnApprox), all: formatPct(s.all), min: formatPct(s.min), max: formatPct(s.max),
    };
    return unit === 'pct_gsdp'
      ? this.i18n.tf('Tamil Nadu: {tn}. All states and UTs: {all} of GDP. The 28 states range from {min} to {max}.', args)
      : this.i18n.tf('Tamil Nadu: {tn}. All states and UTs: {all}. The 28 states range from {min} to {max}.', args);
  });

  readonly chartLabel = computed(() => {
    const f = this.data();
    return f ? this.i18n.t(this.text().title) + ', ' + f.years[this.yearIx()].key + '. ' + this.caption() : '';
  });

  readonly sources = computed<SourceLink[]>(() => {
    const f = this.data();
    if (!f) return [];
    const ind = f.indicators.find((i) => i.key === this.indicator());
    const stmts: SourceLink[] = (ind?.sources ?? []).map((s) => ({
      label: this.i18n.tf('RBI Statement {n}', { n: s.statement }), href: s.url,
    }));
    return [
      ...stmts,
      { label: this.i18n.tf('RBI: {title}', { title: f.title }), href: f.indexUrl },
      { label: this.i18n.t('Download all figures (CSV)'), href: `${environment.apiUrl}/budget/downloads/state-comparison.csv` },
    ];
  });

  readonly chartOption = computed<EChartsOption>(() => {
    this.theme.resolved(); // reactive dependency on theme changes
    clearTokenColorCache();
    const f = this.data();
    const s = this.summary();
    if (!f || !s) return {};
    const key = this.indicator();
    const ix = this.yearIx();
    const all = dots(f, key, ix);
    const others = all.filter((d) => d.code !== 'TN');
    const tn = all.find((d) => d.code === 'TN');
    const brand = tokenColor('--brand');
    const muted = tokenColor('--text-muted');
    const secondary = tokenColor('--text-secondary');
    const border = tokenColor('--border-default');
    const card = tokenColor('--surface-card');
    const bounds = axisBounds([s.min, s.max, s.all], key === 'gfdGsdp' || key === 'rdGsdp');
    const name = (n: string): string => this.i18n.t(n);
    const point = (d: { value: number; y: number; name: string; approx: boolean }) => ({ value: [d.value, d.y], name: d.name, approx: d.approx });
    return {
      animation: false,
      grid: { left: 12, right: 28, top: 52, bottom: 28, containLabel: true },
      tooltip: {
        trigger: 'item',
        formatter: (p: any) => `${name(p.data.name)}: <b>${formatPct(p.data.value[0], p.data.approx)}</b>`,
      },
      xAxis: {
        type: 'value', min: bounds.min, max: bounds.max,
        axisLabel: { color: muted, fontSize: 11, formatter: '{value}%' },
        axisLine: { lineStyle: { color: border } },
        splitLine: { lineStyle: { color: border, type: 'dashed' } },
      },
      yAxis: { type: 'value', min: 0, max: 1, show: false },
      series: [
        {
          type: 'scatter', name: this.i18n.t('Other states'), data: others.map(point), symbolSize: 13,
          itemStyle: { color: muted, opacity: 0.75, borderColor: card, borderWidth: 1 },
          emphasis: { itemStyle: { opacity: 1, borderColor: secondary, borderWidth: 2 } },
          markLine: {
            symbol: 'none', silent: true,
            label: {
              position: 'end', offset: [0, -14], color: secondary, fontSize: 11, fontWeight: 600,
              formatter: wrapLabel(`${this.i18n.t('All states and UTs')} ${formatPct(s.all)}`),
              align: 'center', lineHeight: 15,
            },
            lineStyle: { color: secondary, type: 'dashed', width: 1.5 },
            data: [{ xAxis: s.all }],
          },
        },
        ...(tn ? [{
          type: 'scatter' as const, name: name('Tamil Nadu'), data: [point(tn)], symbolSize: 20, z: 5,
          itemStyle: { color: brand, borderColor: card, borderWidth: 2 },
          label: {
            show: true, position: 'top' as const, distance: 8, color: brand, fontSize: 12, fontWeight: 700, backgroundColor: card, padding: [2, 5], borderRadius: 4,
            formatter: () => `${name('Tamil Nadu')} ${formatPct(tn.value, tn.approx)}`,
          },
        }] : []),
      ],
    };
  });

  constructor() {
    this.load();
  }

  load(): void {
    this.status.set('loading');
    this.api.stateComparison().pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: (f) => { this.data.set(f); this.status.set('ready'); },
      error: () => this.status.set('error'),
    });
  }

  setYear(v: unknown): void {
    const n = Number(v);
    if (Number.isInteger(n) && n >= 0 && n < (this.data()?.years.length ?? 0)) this.yearIx.set(n);
  }

  setIndicator(v: string): void {
    if ((INDICATOR_KEYS as readonly string[]).includes(v)) this.indicator.set(v as IndicatorKey);
  }

  cell(r: TableRow, k: IndicatorKey): string {
    return formatPct(r.values[k], r.approx[k]);
  }
}
