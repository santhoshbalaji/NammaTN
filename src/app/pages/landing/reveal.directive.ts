import { Directive, ElementRef, Input, OnDestroy, OnInit, PLATFORM_ID, inject } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';

/**
 * [appReveal] — a fail-safe scroll-reveal. It only ever HIDES content from
 * JS, and only on the browser: it adds a "pre-reveal" class on init (opacity
 * 0 + a small translateY, see landing.component.css) and swaps in
 * "is-revealed" the first time the element scrolls into view.
 *
 * On the server (prerender), with JS disabled, or when the visitor prefers
 * reduced motion / the browser lacks IntersectionObserver, this directive
 * does nothing at all — content stays at its normal, fully-visible CSS
 * state. This guarantees prerendered/no-JS output is never stuck hidden.
 */
@Directive({
  selector: '[appReveal]',
  standalone: true,
})
export class RevealDirective implements OnInit, OnDestroy {
  /** Optional stagger, in milliseconds, applied as a transition-delay. */
  @Input('appRevealDelay') delay: number | null = null;

  private readonly el = inject(ElementRef<HTMLElement>);
  private readonly platformId = inject(PLATFORM_ID);
  private readonly isBrowser = isPlatformBrowser(this.platformId);
  private observer: IntersectionObserver | null = null;

  ngOnInit(): void {
    if (!this.isBrowser) return; // server: leave content exactly as authored (fully visible)

    const reducedMotion = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches;
    if (reducedMotion || typeof IntersectionObserver === 'undefined') return;

    const host = this.el.nativeElement;
    if (this.delay != null) {
      host.style.transitionDelay = `${this.delay}ms`;
    }
    host.classList.add('reveal-pre');

    this.observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            host.classList.add('is-revealed');
            this.observer?.disconnect();
            this.observer = null;
          }
        }
      },
      { threshold: 0.15 }
    );
    this.observer.observe(host);
  }

  ngOnDestroy(): void {
    this.observer?.disconnect();
  }
}
