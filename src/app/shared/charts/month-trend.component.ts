import { ChangeDetectionStrategy, Component, computed, inject, input } from '@angular/core';
import type { EChartsOption } from 'echarts';
import { EchartComponent } from './echart.component';
import { ThemeService } from '../../core/theme/theme.service';
import { clearTokenColorCache, tokenColor } from '../../core/theme/token-color';

export interface MonthTrendPoint {
  month: string;
  count: number;
}

export interface MonthTrendSeries {
  label: string;
  /** CSS custom-property name (without var()) used for this series' line + legend swatch. */
  colorVar: string;
  points: MonthTrendPoint[];
}

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/** "2025-08" → "Aug"; January also carries the year ("Jan '26") for context. */
function shortMonth(ym: string): string {
  const m = /^(\d{4})-(\d{2})$/.exec(ym);
  if (!m) return ym;
  const idx = parseInt(m[2], 10) - 1;
  const name = MONTHS[idx] ?? ym;
  return idx === 0 ? `${name} '${m[1].slice(2)}` : name;
}

/**
 * Shared monthly trend line chart. Public API (`series`, 1–2 series) and
 * selector (`app-month-trend`) are unchanged; rendering moved from hand-rolled
 * SVG to ECharts (smooth line + soft area + per-point markers).
 */
@Component({
  selector: 'app-month-trend',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [EchartComponent],
  template: `<app-echart [option]="option()" height="14rem" [ariaLabel]="ariaLabel()" />`,
  styles: [`:host { display: block; }`]
})
export class MonthTrendComponent {
  private readonly theme = inject(ThemeService);

  /** 1–2 series to render; each with its own color and month points. */
  readonly series = input.required<MonthTrendSeries[]>();
  /** Optional value formatter for the tooltip and y-axis (e.g. ₹ crore); counts by default. */
  readonly format = input<((v: number) => string) | null>(null);

  /** Names the chart for screen readers; points may also be days or weeks. */
  readonly label = input('Monthly trend');

  readonly ariaLabel = computed(() => `${this.label()}: ` + this.series().map((s) => s.label).join(' vs '));

  readonly option = computed<EChartsOption>(() => {
    this.theme.resolved(); // establish a reactive dependency on theme changes
    clearTokenColorCache();

    const series = this.series();
    const fmt = this.format();
    const textMuted = tokenColor('--text-muted');
    const borderDefault = tokenColor('--border-default');

    // Longest series supplies the shared category axis (mirrors the old
    // hand-rolled chart, which drove x-ticks off the longest series).
    const longest = [...series].sort((a, b) => b.points.length - a.points.length)[0];
    const months = longest?.points.map((p) => p.month) ?? [];

    return {
      tooltip: fmt
        ? { trigger: 'axis', valueFormatter: (v) => (typeof v === 'number' ? fmt(v) : '—') }
        : { trigger: 'axis' },
      legend: series.length > 1 ? { top: 0, right: 0, textStyle: { color: textMuted, fontSize: 12 }, itemWidth: 10, itemHeight: 10 } : undefined,
      grid: {
        left: 8,
        right: 12,
        top: series.length > 1 ? 28 : 12,
        bottom: 8,
        outerBoundsMode: 'same',
        outerBoundsContain: 'axisLabel'
      },
      xAxis: {
        type: 'category',
        data: months,
        boundaryGap: false,
        axisLine: { lineStyle: { color: borderDefault } },
        axisTick: { show: false },
        axisLabel: {
          color: textMuted,
          fontSize: 11,
          formatter: (value: string) => shortMonth(value),
          hideOverlap: true
        }
      },
      yAxis: {
        type: 'value',
        min: 0,
        splitLine: { lineStyle: { color: borderDefault, type: 'dashed' } },
        axisLabel: fmt ? { color: textMuted, fontSize: 11, formatter: (v: number) => fmt(v) } : { color: textMuted, fontSize: 11 }
      },
      series: series.map((s) => {
        const color = tokenColor(s.colorVar);
        // Align each series to the shared `months` category axis by month key
        // (not raw array index) so series of differing length/order still plot
        // against the correct tick.
        const byMonth = new Map(s.points.map((p) => [p.month, p.count]));
        return {
          type: 'line' as const,
          name: s.label,
          data: months.map((m) => byMonth.get(m) ?? null),
          connectNulls: false,
          smooth: true,
          symbol: 'circle',
          symbolSize: 6,
          showSymbol: true,
          lineStyle: { color, width: 2.5 },
          itemStyle: { color },
          areaStyle: { color, opacity: 0.1 }
        };
      })
    };
  });
}
