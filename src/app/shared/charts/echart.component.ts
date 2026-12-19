import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  ElementRef,
  afterNextRender,
  effect,
  inject,
  input,
  viewChild
} from '@angular/core';
import type { EChartsOption } from 'echarts';
import type { ECharts } from 'echarts/core';

/**
 * Thin, "dumb" ECharts host: lifecycle (browser-only init) + resize + dispose
 * only. All styling/colors are decided by the option the caller builds — this
 * wrapper never hardcodes a color.
 *
 * SSR-safety: ECharts touches `document`/canvas at init time, so it must never
 * run during SSR/prerender. `afterNextRender` (registered in the constructor,
 * injection context available) runs exactly once, only in the browser, after
 * the first render — this is the guard. Inside it we `await import('./echarts-core')`
 * so the ECharts runtime + registered charts/components are fetched as a lazy
 * chunk, never bundled into the main or server bundle.
 */
@Component({
  selector: 'app-echart',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `<div #host class="echart-host" [style.height]="height()" role="img" [attr.aria-label]="ariaLabel()"></div>`,
  styles: [
    `
      :host { display: block; }
      .echart-host { width: 100%; }
    `
  ]
})
export class EchartComponent {
  /** ECharts option object. Typed via a type-only import (erased at build time, SSR-safe). */
  readonly option = input.required<EChartsOption>();
  /** CSS height of the chart host (any valid CSS length). */
  readonly height = input('16rem');
  /** Accessible label for the chart's role="img" host. */
  readonly ariaLabel = input('chart');

  private readonly hostRef = viewChild.required<ElementRef<HTMLDivElement>>('host');
  private readonly destroyRef = inject(DestroyRef);

  private chart: ECharts | undefined;
  private resizeObserver: ResizeObserver | undefined;
  private resizeFrame: number | undefined;
  private lastSize = { width: 0, height: 0 };

  constructor() {
    afterNextRender(() => {
      void this.init();
    });

    // Re-apply the option whenever it changes. Before the chart exists (SSR,
    // or the brief window before afterNextRender fires) this is a no-op —
    // `init()` performs the first setOption once the chart is ready.
    effect(() => {
      const opt = this.option();
      this.chart?.setOption(opt, true);
    });

    this.destroyRef.onDestroy(() => {
      this.resizeObserver?.disconnect();
      if (this.resizeFrame != null) cancelAnimationFrame(this.resizeFrame);
      this.chart?.dispose();
      this.chart = undefined;
    });
  }

  private async init(): Promise<void> {
    const { echarts } = await import('./echarts-core');
    const hostEl = this.hostRef().nativeElement;
    this.chart = echarts.init(hostEl, undefined, { renderer: 'canvas' });
    this.chart.setOption(this.option());

    this.resizeObserver = new ResizeObserver((entries) => {
      const size = entries[0]?.contentRect;
      if (!size || (size.width === this.lastSize.width && size.height === this.lastSize.height)) return;
      this.lastSize = { width: size.width, height: size.height };
      if (this.resizeFrame != null) return;
      // Coalesce observer notifications into the next paint. Resizing ECharts
      // synchronously inside ResizeObserver can trigger a second layout pass
      // and the browser's "undelivered notifications" warning.
      this.resizeFrame = requestAnimationFrame(() => {
        this.resizeFrame = undefined;
        this.chart?.resize();
      });
    });
    this.resizeObserver.observe(hostEl);
  }
}
