import { Component, computed, inject, ChangeDetectionStrategy } from '@angular/core';
import type { EChartsOption } from 'echarts';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmProgress, HlmProgressIndicator } from '@spartan-ng/helm/progress';
import { BudgetStateStore } from '../../core/budget/budget-state.store';
import { EchartComponent } from '../../shared/charts/echart.component';
import { ThemeService } from '../../core/theme/theme.service';
import { clearTokenColorCache, tokenColor } from '../../core/theme/token-color';
import { AsyncComponent } from '../../ui/async.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { PanelComponent } from '../../ui/panel.component';
import { budgetAsyncState } from './budget-format';
import { StateComparisonComponent, type RepoLiability } from './state-comparison.component';

/** Indicator status → helm badge tone. */
const RULE_BADGE: Record<string, BadgeVariants['variant']> = {
  reference: 'verified',
  gap: 'pending',
  reported: 'reported',
};

/**
 * /budget/fiscal-health — published fiscal indicators (helm progress bars,
 * status badges), the fiscal-deficit trajectory (ECharts, token colours,
 * rebuilt on theme change), the 2025-26 BE→RE callout and dated liability
 * context. Every colour is a design token.
 */
@Component({
  selector: 'app-budget-fiscal-health',
  standalone: true,
  imports: [HlmBadge, HlmProgress, HlmProgressIndicator, AsyncComponent, PanelComponent, SourceNoteComponent, EchartComponent, StateComparisonComponent],
  templateUrl: './budget-fiscal-health.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrls: ['./budget-common.css', './budget-fiscal-health.component.css'],
})
export class BudgetFiscalHealthComponent {
  readonly store = inject(BudgetStateStore);
  private readonly theme = inject(ThemeService);
  readonly i18n = injectDashboardI18n();
  readonly whitePaperUrl = 'https://financedept.tn.gov.in/en/my-documents/2020/07/TN_White_Paper_English-2026.pdf';
  readonly state = computed(() => budgetAsyncState(this.store));

  /** The 2023-24 liability the trajectory panel uses, for the RBI comparison's definition note. */
  readonly repoLiability = computed<RepoLiability | null>(() => {
    const t = this.store.analysis()?.fiscalTrend?.find((p) => p.fiscalYear === '2023-24');
    return t && t.outstandingDebt > 0 ? { year: t.fiscalYear, amount: t.outstandingDebt, pct: t.debtPct } : null;
  });

  ruleBadge(status: string): BadgeVariants['variant'] {
    return RULE_BADGE[status] ?? 'secondary';
  }

  /** Published fiscal indicators. We deliberately avoid declaring legal
   * compliance because the permitted borrowing path can vary by fiscal year. */
  readonly frbmRules = computed(() => {
    const s = this.store.overview()?.state;
    const ov = this.store.overview();
    if (!s || !ov || s.gsdp <= 0) return [];
    const fiscalDeficitPct = (ov.fiscalDeficit / s.gsdp) * 100;
    const revenueDeficitPct = (ov.revenueDeficit / s.gsdp) * 100;
    const outstandingDebtPct = (s.outstandingDebt / s.gsdp) * 100;
    const stage = this.store.estimateStageShort();

    return [
      {
        label: this.i18n.t('Fiscal deficit'),
        actualPct: fiscalDeficitPct,
        ceilingPct: 0,
        ceilingLabel: this.i18n.tf('{pct}% published in {stage}', { pct: fiscalDeficitPct.toFixed(2), stage }),
        caption: this.i18n.tf('The selected {stage} reports this fiscal-deficit ratio. This dashboard does not independently determine statutory compliance.', { stage }),
        status: 'reported',
      },
      {
        label: this.i18n.t('Revenue deficit'),
        actualPct: revenueDeficitPct,
        ceilingPct: 0,
        ceilingLabel: this.i18n.t('Published revenue gap'),
        caption: this.i18n.t('Revenue expenditure exceeds revenue receipts by the published amount; this is a fiscal pressure indicator, not an audit finding.'),
        status: 'gap',
      },
      {
        label: this.i18n.t('Outstanding debt'),
        actualPct: outstandingDebtPct,
        ceilingPct: 0,
        ceilingLabel: this.i18n.tf('{pct}% reported in {stage}', { pct: outstandingDebtPct.toFixed(2), stage }),
        caption: this.i18n.tf('This is the selected year-end liability estimate stated in the {stage}, shown without an unsupported pass/fail threshold.', { stage }),
        status: 'reported',
      },
    ];
  });

  /** Bar fill (0–100) for an indicator: actual vs a display reference (1.5× the
   *  ceiling, or 5% of GSDP when there is no ceiling). */
  frbmBarValue(actualPct: number, ceilingPct: number): number {
    const ref = ceilingPct > 0 ? ceilingPct * 1.5 : 5;
    return Math.round(Math.max(2, Math.min(100, (actualPct / ref) * 100)) * 10) / 10;
  }

  /** Marker position for the FRBM ceiling line within the bar track. */
  frbmMarkerPos(ceilingPct: number): string {
    const ref = ceilingPct > 0 ? ceilingPct * 1.5 : 5;
    return ((ceilingPct / ref) * 100).toFixed(1) + '%';
  }

  /** Per-fiscal-year deficit points, used by the compact debt sidebar row below the chart. */
  readonly trajectoryDots = computed(() => {
    const trend = this.store.analysis()?.fiscalTrend;
    if (!trend || trend.length < 2) return [];
    return trend.map((t) => ({
      pct: t.fiscalDeficitPct,
      fiscalYear: t.fiscalYear,
      stage: t.stage,
      isActual: t.stage.startsWith('Actuals'),
    }));
  });

  /** Theme-reactive line-chart option for the fiscal-deficit-% trajectory,
   *  with a dashed mark-line at the 3% RBE reference. */
  readonly trajectoryOption = computed<EChartsOption | null>(() => {
    this.theme.resolved(); // establish a reactive dependency on theme changes
    clearTokenColorCache();

    const trend = this.store.analysis()?.fiscalTrend;
    if (!trend || trend.length < 2) return null;

    const lineColor = tokenColor('--brand');
    const ceilingColor = tokenColor('--status-pending-fg');
    const textMuted = tokenColor('--text-muted');
    const borderDefault = tokenColor('--border-default');

    const maxPct = Math.max(...trend.map((t) => t.fiscalDeficitPct), 5.0);
    const yMax = Math.ceil(maxPct * 1.1);

    return {
      grid: { left: 8, right: 16, top: 16, bottom: 8, containLabel: true },
      tooltip: {
        trigger: 'axis',
        formatter: (params: any) => {
          const p = Array.isArray(params) ? params[0] : params;
          const t = trend[p.dataIndex];
          if (!t) return '';
          return `${t.fiscalYear} (${t.stage})<br/>${this.i18n.t('Fiscal deficit:')} <b>${t.fiscalDeficitPct.toFixed(2)}%</b> ${this.i18n.t('of GSDP')}`;
        }
      },
      xAxis: {
        type: 'category',
        data: trend.map((t) => t.fiscalYear.replace('20', '').replace('-', '–')),
        boundaryGap: false,
        axisLine: { lineStyle: { color: borderDefault } },
        axisTick: { show: false },
        axisLabel: { color: textMuted, fontSize: 11 }
      },
      yAxis: {
        type: 'value',
        min: 0,
        max: yMax,
        axisLabel: { color: textMuted, fontSize: 11, formatter: '{value}%' },
        splitLine: { lineStyle: { color: borderDefault, type: 'dashed' } }
      },
      series: [
        {
          type: 'line',
          data: trend.map((t) => t.fiscalDeficitPct),
          smooth: false,
          symbol: 'circle',
          symbolSize: 8,
          showSymbol: true,
          lineStyle: { color: lineColor, width: 2.5 },
          itemStyle: { color: lineColor },
          areaStyle: { color: lineColor, opacity: 0.07 },
          markLine: {
            symbol: 'none',
            silent: true,
            label: { formatter: this.i18n.t('3% reference'), position: 'insideEndTop', color: ceilingColor, fontSize: 10, fontWeight: 700 },
            lineStyle: { color: ceilingColor, type: 'dashed', width: 1.5 },
            data: [{ yAxis: 3.0 }]
          }
        }
      ]
    };
  });

  /**
   * Keeps two source periods and liability definitions separate. The White
   * Paper context cannot be subtracted from the RBE closing estimate.
   */
  readonly debtExposure = computed(() => {
    const s = this.store.overview()?.state;
    if (!s || s.outstandingDebt <= 0 || s.whitePaperDirectLiability <= 0 || s.majorPsuDebt <= 0) return null;

    return {
      rbeClosingLiability: s.outstandingDebt,
      rbeClosingPct: s.gsdp > 0 ? (s.outstandingDebt / s.gsdp) * 100 : 0,
      whitePaperDirectLiability: s.whitePaperDirectLiability,
      majorPsuDebt: s.majorPsuDebt,
      aggregateExposure: s.broaderDebtExposure,
      powerPsuDebt: s.powerPsuDebt,
      transportPsuDebt: s.transportPsuDebt,
      civilSuppliesPsuDebt: s.civilSuppliesPsuDebt,
    };
  });
}
