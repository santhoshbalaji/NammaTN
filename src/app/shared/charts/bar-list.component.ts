import { ChangeDetectionStrategy, Component, computed, inject, input } from '@angular/core';
import type { EChartsOption } from 'echarts';
import { EchartComponent } from './echart.component';
import { ThemeService } from '../../core/theme/theme.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { clearTokenColorCache, tokenColor } from '../../core/theme/token-color';

export interface BarListRow {
  label: string;
  count: number;
}

const ROW_HEIGHT_PX = 30;
const MIN_HEIGHT_PX = 120;
const CHART_PADDING_PX = 24;

/**
 * Shared horizontal bar list — label + count as an ECharts horizontal bar
 * chart. Public API (rows/colorVar/max) is unchanged from the original
 * hand-rolled version; only the rendering internals moved to ECharts.
 * Colors are always resolved from design tokens, never hardcoded hex.
 */
@Component({
  selector: 'app-bar-list',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [EchartComponent],
  template: `
    @if (rows().length > 0) {
      <app-echart [option]="option()" [height]="chartHeight()" [ariaLabel]="ariaLabel()" />
    } @else {
      <p class="bar-list-empty">{{ i18n.t('No data yet.') }}</p>
    }
  `,
  styles: [
    `
      :host { display: block; }
      .bar-list-empty { color: var(--text-secondary); font-size: var(--ds-text-body); margin: 0; }
    `
  ]
})
export class BarListComponent {
  private readonly theme = inject(ThemeService);
  readonly i18n = inject(I18nService);

  /** Rows to render, in the given order (caller sorts if needed). */
  readonly rows = input.required<BarListRow[]>();
  /** CSS custom-property name (without var()) used for the bar fill. */
  readonly colorVar = input('--brand');
  /** Denominator for the axis max; defaults to the largest count in rows(). */
  readonly max = input<number | undefined>(undefined);

  private readonly derivedMax = computed(() => this.rows().reduce((m, r) => Math.max(m, r.count), 0));

  readonly ariaLabel = computed(() => `Bar chart: ${this.rows().map((r) => `${r.label} ${r.count}`).join(', ')}`);

  readonly chartHeight = computed(() => `${Math.max(this.rows().length * ROW_HEIGHT_PX + CHART_PADDING_PX, MIN_HEIGHT_PX)}px`);

  readonly option = computed<EChartsOption>(() => {
    this.theme.resolved(); // establish a reactive dependency on theme changes
    clearTokenColorCache();

    const rows = this.rows();
    const barColor = tokenColor(this.colorVar());
    const textSecondary = tokenColor('--text-secondary');
    const textMuted = tokenColor('--text-muted');
    const axisMax = this.max();

    // ECharts category axes render top-to-bottom by default; reverse the data
    // (rather than relying on `inverse`, which also flips the axis line side)
    // so the first row in `rows()` appears on top, matching the old markup order.
    const labels = rows.map((r) => r.label).reverse();
    const counts = rows.map((r) => r.count).reverse();

    return {
      grid: {
        left: 8,
        right: 36,
        top: 4,
        bottom: 4,
        outerBoundsMode: 'same',
        outerBoundsContain: 'axisLabel'
      },
      tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' } },
      xAxis: {
        type: 'value',
        max: axisMax,
        show: false,
        splitLine: { show: false }
      },
      yAxis: {
        type: 'category',
        data: labels,
        axisLine: { show: false },
        axisTick: { show: false },
        axisLabel: { color: textSecondary, fontSize: 12, width: 160, overflow: 'truncate' }
      },
      series: [
        {
          type: 'bar',
          data: counts,
          barMaxWidth: 16,
          itemStyle: { color: barColor, borderRadius: [0, 4, 4, 0] },
          label: {
            show: true,
            position: 'right',
            color: textMuted,
            fontWeight: 700,
            fontSize: 12
          }
        }
      ]
    };
  });
}
