/**
 * Tree-shaken ECharts entry point.
 *
 * Only the chart types + components actually used by the shared kit (Phase 1:
 * bar-list, svg-donut, month-trend) are registered, plus gauge/mark-line ahead
 * of Phase 2 so this module doesn't need touching again for those charts.
 *
 * This file is imported ONLY via a dynamic `import('./echarts-core')` from
 * inside a browser-only guard (see echart.component.ts). Never import it
 * statically at module top-level — `echarts/core` touches `document`/`window`
 * at module-eval time in some code paths, which would break SSR/prerender.
 * Because it's dynamic, esbuild/Vite splits it into its own lazy chunk instead
 * of inlining it into the main or server bundle.
 */
import * as echarts from 'echarts/core';
import { LineChart, BarChart, PieChart, GaugeChart, ScatterChart } from 'echarts/charts';
import { GridComponent, TooltipComponent, LegendComponent, MarkLineComponent } from 'echarts/components';
import { CanvasRenderer } from 'echarts/renderers';

echarts.use([
  LineChart,
  BarChart,
  PieChart,
  GaugeChart,
  ScatterChart,
  GridComponent,
  TooltipComponent,
  LegendComponent,
  MarkLineComponent,
  CanvasRenderer
]);

export { echarts };
