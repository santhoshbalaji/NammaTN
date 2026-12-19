import { ChangeDetectionStrategy, Component, computed, inject, input } from '@angular/core';
import type { EChartsOption } from 'echarts';
import { EchartComponent } from './echart.component';
import { ThemeService } from '../../core/theme/theme.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { clearTokenColorCache, tokenColor } from '../../core/theme/token-color';
import { ChartLegendComponent, type ChartLegendItem } from '../../ui/chart-legend.component';

export interface DonutSegment {
  label: string;
  value: number;
  /** CSS custom-property name (without var()) used for this segment's slice + legend swatch. */
  colorVar: string;
}

/**
 * Shared doughnut chart. Public API (`segments`, `showLegend`) and selector
 * (`app-svg-donut`, kept for consumer compatibility even though rendering
 * moved off raw SVG) are unchanged. Colors are always resolved from design
 * tokens.
 *
 * The legend is the shared `ui-chart-legend` (the one legend style for every
 * chart) beside the ring; `format` formats its values (e.g. `formatCr`), and
 * the tooltip uses the same text. The legend is HTML beside the ring (not ECharts' canvas legend, which sat on
 * top of the ring in narrow cards — e.g. at 390px): a container query stacks it
 * under the ring when the card is narrow, and long / Tamil labels wrap.
 */
@Component({
  selector: 'app-svg-donut',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [EchartComponent, ChartLegendComponent],
  template: `
    @if (total() > 0) {
      <div class="dn" [class.dn--legend]="showLegend()">
        <div class="dn-ring"><app-echart [option]="option()" height="12rem" [ariaLabel]="ariaLabel()" /></div>
        @if (showLegend()) {
          <ui-chart-legend class="dn-legend" [items]="legend()" />
        }
      </div>
    } @else {
      <p class="donut-empty">{{ i18n.t('No data yet.') }}</p>
    }
  `,
  styles: [
    `
      :host { display: block; container-type: inline-size; }
      .donut-empty { margin: 0; color: var(--text-secondary); font-size: var(--ds-text-body); }
      .dn { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--ds-space-sm); align-items: center; }
      .dn--legend { grid-template-columns: minmax(9rem, 12rem) minmax(0, 1fr); }
      @container (max-width: 24rem) {
        .dn--legend { grid-template-columns: minmax(0, 1fr); }
        .dn-ring { max-width: 12rem; width: 100%; margin-inline: auto; }
      }
      .dn-ring { min-width: 0; }
      .dn-legend { min-width: 0; }
    `
  ]
})
export class SvgDonutComponent {
  private readonly theme = inject(ThemeService);
  readonly i18n = inject(I18nService);

  readonly segments = input.required<DonutSegment[]>();
  /** Show the built-in vertical legend. Turn off when the consumer renders its
   *  own labelled breakdown; the ring then centres in the available width. */
  readonly showLegend = input(true);
  /** Formats a segment value for the legend + tooltip (default: en-IN number). */
  readonly format = input<(value: number) => string>((v) => new Intl.NumberFormat('en-IN').format(v));

  readonly total = computed(() => this.segments().reduce((s, x) => s + x.value, 0));
  /** Segments with a value (the ones the ring draws), for the HTML legend. */
  readonly visible = computed(() => this.segments().filter((s) => s.value > 0));

  pct(value: number): number {
    const t = this.total();
    return t > 0 ? Math.round((value / t) * 100) : 0;
  }

  /** Legend rows: formatted value + rounded share. */
  readonly legend = computed<ChartLegendItem[]>(() =>
    this.visible().map((s) => ({ label: s.label, colorVar: s.colorVar, value: this.format()(s.value), share: this.pct(s.value) })),
  );

  readonly ariaLabel = computed(
    () => `Donut chart: ${this.visible().map((s) => `${s.label} ${this.format()(s.value)} (${this.pct(s.value)}%)`).join(', ')}`
  );

  readonly option = computed<EChartsOption>(() => {
    this.theme.resolved(); // establish a reactive dependency on theme changes
    clearTokenColorCache();

    const segments = this.visible();
    const fmt = this.format();
    const textPrimary = tokenColor('--text-primary');
    const surfaceCard = tokenColor('--surface-card');

    return {
      tooltip: {
        trigger: 'item',
        formatter: (p: unknown) => {
          const it = p as { name: string; value: number; percent: number };
          return `${it.name}: ${fmt(it.value)} (${Math.round(it.percent)}%)`;
        },
      },
      legend: { show: false },
      series: [
        {
          type: 'pie',
          radius: ['58%', '86%'],
          center: ['50%', '50%'],
          avoidLabelOverlap: true,
          label: { show: false },
          labelLine: { show: false },
          itemStyle: { borderColor: surfaceCard, borderWidth: 2 },
          emphasis: {
            label: {
              show: true,
              fontSize: 16,
              fontWeight: 700,
              color: textPrimary
            }
          },
          data: segments.map((s) => ({
            name: s.label,
            value: s.value,
            itemStyle: { color: tokenColor(s.colorVar) }
          }))
        }
      ]
    };
  });
}
