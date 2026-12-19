import { Directive, ElementRef, Input, OnChanges, OnDestroy, OnInit, PLATFORM_ID, SimpleChanges, inject } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';

export type CountUpFormat = 'int' | 'inr';

const EM_DASH = '—';

/**
 * [appCountUp] — tweens a number from 0 to its final value the first time the
 * host element scrolls into view, then writes the formatted result as text.
 *
 * Fail-safe by design: on the server (prerender) or when the value is
 * null/undefined, it writes the final/placeholder text immediately with no
 * animation — so SSR output and no-JS visitors always see a correct, final
 * number, never a stuck "0".
 */
@Directive({
  selector: '[appCountUp]',
  standalone: true,
})
export class CountUpDirective implements OnInit, OnChanges, OnDestroy {
  @Input('appCountUp') value: number | null | undefined = null;
  @Input('appCountUpFormat') format: CountUpFormat = 'int';

  private readonly el = inject(ElementRef<HTMLElement>);
  private readonly platformId = inject(PLATFORM_ID);
  private readonly isBrowser = isPlatformBrowser(this.platformId);

  private observer: IntersectionObserver | null = null;
  private rafId: number | null = null;
  private hasAnimated = false;
  private isInView = false;
  private initDone = false;

  ngOnInit(): void {
    this.initDone = true;
    if (!this.isBrowser) {
      // Server / no-JS: render the final text straight away.
      this.renderFinal();
      return;
    }

    this.renderFinal(); // safe initial paint (handles null → em-dash) before any animation runs

    const reducedMotion = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches;
    if (reducedMotion || typeof IntersectionObserver === 'undefined') {
      return; // final value already rendered; no animation
    }

    this.observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            this.isInView = true;
            this.observer?.disconnect();
            this.observer = null;
            this.maybeAnimate();
          }
        }
      },
      { threshold: 0.2 }
    );
    this.observer.observe(this.el.nativeElement);
  }

  ngOnChanges(changes: SimpleChanges): void {
    if (!this.initDone) return; // ngOnInit will handle the first paint
    if (!changes['value']) return;

    if (!this.isBrowser) {
      this.renderFinal();
      return;
    }

    if (this.hasAnimated) {
      // Already animated once — just keep the number in sync without re-tweening.
      this.renderFinal();
      return;
    }

    if (this.value == null) {
      this.renderFinal(); // still nothing to show
      return;
    }

    // Value just arrived (e.g. async fetch resolved after first paint).
    if (this.isInView) {
      this.maybeAnimate();
    } else {
      this.renderFinal();
    }
  }

  ngOnDestroy(): void {
    this.observer?.disconnect();
    if (this.rafId != null) cancelAnimationFrame(this.rafId);
  }

  private maybeAnimate(): void {
    if (this.hasAnimated || this.value == null) return;
    const reducedMotion = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches;
    if (reducedMotion) {
      this.renderFinal();
      return;
    }
    this.hasAnimated = true;
    this.animate(this.value);
  }

  private animate(target: number): void {
    const duration = 900;
    const start = performance.now();
    const from = 0;

    const tick = (now: number) => {
      const elapsed = now - start;
      const t = Math.min(1, elapsed / duration);
      const eased = 1 - Math.pow(1 - t, 3); // ease-out cubic
      const current = from + (target - from) * eased;
      this.write(current);
      if (t < 1) {
        this.rafId = requestAnimationFrame(tick);
      } else {
        this.write(target);
        this.rafId = null;
      }
    };
    this.rafId = requestAnimationFrame(tick);
  }

  private renderFinal(): void {
    if (this.value == null) {
      this.el.nativeElement.textContent = EM_DASH;
      return;
    }
    this.write(this.value);
  }

  private write(n: number): void {
    this.el.nativeElement.textContent = this.formatValue(n);
  }

  private formatValue(n: number): string {
    if (this.format === 'inr') {
      return '₹' + Math.round(n).toLocaleString('en-IN');
    }
    return Math.round(n).toLocaleString('en-IN');
  }
}
