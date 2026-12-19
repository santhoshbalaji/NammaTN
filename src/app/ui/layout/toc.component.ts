import {
  ChangeDetectionStrategy, Component, DestroyRef, Injector, afterNextRender, booleanAttribute, inject, input, signal,
} from '@angular/core';
import { DOCUMENT, NgTemplateOutlet } from '@angular/common';
import { Router } from '@angular/router';
import { LucideChevronDown } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCollapsibleImports } from '@spartan-ng/helm/collapsible';
import { injectLayoutI18n } from './layout.i18n';

let nextId = 0;

export interface TocItem {
  /** The `id` of the section element on the page. */
  id: string;
  /** Translated (or, on the English-only legal pages, English) label. */
  label: string;
}

/**
 * `ui-toc` — "On this page": a list of in-page links built from the page's
 * section headings. Static input (no DOM scraping), so it prerenders.
 *
 *   <ui-toc class="pp-toc" [items]="toc" />                 rail list (sticky in ui-prose-page)
 *   <ui-toc class="pp-toc-narrow" collapsible [items]="toc" />   phones: a collapsed block at the top
 *
 * Each link is a real `href` (path + `#id`, so it works without JS and when
 * opened in a new tab); a click scrolls the section into view and focuses it.
 * The section in view is marked `aria-current="location"` (client only).
 */
@Component({
  selector: 'ui-toc',
  imports: [NgTemplateOutlet, HlmButton, HlmCollapsibleImports, LucideChevronDown],
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { class: 'ui-toc', '[attr.data-mode]': "collapsible() ? 'collapsible' : 'list'" },
  template: `
    <ng-template #links>
      <ol class="ui-toc-list">
        @for (it of items(); track it.id) {
          <li>
            <a class="ui-toc-link" [href]="base() + '#' + it.id" [attr.aria-current]="active() === it.id ? 'location' : null"
              (click)="go($event, it.id)">{{ it.label }}</a>
          </li>
        }
      </ol>
    </ng-template>

    @if (collapsible()) {
      <hlm-collapsible class="ui-toc-box" [expanded]="open()" (expandedChange)="open.set($event)">
        <button hlmCollapsibleTrigger hlmBtn variant="ghost" type="button" class="ui-toc-trigger">
          <span>{{ title() || i18n.t('On this page') }}</span>
          <svg lucideChevronDown class="ui-toc-chev" [class.is-open]="open()" aria-hidden="true"></svg>
        </button>
        <hlm-collapsible-content>
          <nav [attr.aria-label]="title() || i18n.t('On this page')"><ng-container [ngTemplateOutlet]="links" /></nav>
        </hlm-collapsible-content>
      </hlm-collapsible>
    } @else {
      <nav class="ui-toc-box" [attr.aria-labelledby]="headId">
        <p class="ui-toc-title" [id]="headId">{{ title() || i18n.t('On this page') }}</p>
        <ng-container [ngTemplateOutlet]="links" />
      </nav>
    }
  `,
  styles: [`
    :host { display: block; min-width: 0; }
    .ui-toc-box {
      display: flex; flex-direction: column; gap: var(--ds-space-xs); min-width: 0;
      padding: var(--ds-space-md); border: 1px solid var(--border-default); border-radius: var(--ds-radius-lg);
      background: var(--surface-card); box-shadow: var(--ds-shadow-xs);
    }
    :host([data-mode='collapsible']) .ui-toc-box { padding: var(--ds-space-2xs); gap: 0; }
    .ui-toc-title {
      margin: 0; font-size: var(--ds-text-label); font-weight: 700; line-height: var(--ds-text-label-leading); color: var(--text-primary);
    }
    .ui-toc-trigger {
      width: 100%; justify-content: space-between; min-height: 2.75rem; height: auto; padding-inline: var(--ds-space-sm);
      font-size: var(--ds-text-label); font-weight: 700; color: var(--text-primary);
    }
    .ui-toc-chev { width: 1rem; height: 1rem; flex: none; color: var(--text-muted); transition: transform var(--duration-fast) var(--ease-out); }
    .ui-toc-chev.is-open { transform: rotate(180deg); }
    :host([data-mode='collapsible']) nav { padding: 0 var(--ds-space-sm) var(--ds-space-sm); }
    .ui-toc-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 1px; }
    .ui-toc-link {
      display: block; padding: 0.35rem var(--ds-space-xs); border-left: 2px solid transparent; border-radius: 0 var(--ds-radius-sm) var(--ds-radius-sm) 0;
      font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); text-decoration: none;
      transition: var(--transition-colors);
    }
    :host([data-mode='collapsible']) .ui-toc-link { padding-block: 0.6rem; font-size: var(--ds-text-label); }
    .ui-toc-link:hover { color: var(--text-primary); background: var(--surface-hover); }
    .ui-toc-link:focus-visible { outline: none; box-shadow: var(--focus-ring); }
    .ui-toc-link[aria-current] { border-left-color: var(--brand); color: var(--text-brand); font-weight: 600; background: var(--brand-soft); }
    @media (prefers-reduced-motion: reduce) { .ui-toc-chev { transition: none; } }
  `],
})
export class TocComponent {
  protected readonly i18n = injectLayoutI18n();
  private readonly router = inject(Router);
  private readonly doc = inject(DOCUMENT);
  private readonly injector = inject(Injector);

  readonly items = input.required<readonly TocItem[]>();
  /** Heading override (default "On this page"). */
  readonly title = input('');
  /** Render as a collapsed disclosure (phones) instead of a list. */
  readonly collapsible = input(false, { transform: booleanAttribute });

  protected readonly open = signal(false);
  protected readonly active = signal<string | null>(null);
  protected readonly headId = `ui-toc-${nextId++}`;
  /** Current URL without its fragment, so each link is a real URL. */
  protected base(): string { return this.router.url.split('#')[0]; }

  constructor() {
    const destroyRef = inject(DestroyRef);
    afterNextRender(() => {
      const win = this.doc.defaultView;
      if (!win || typeof win.IntersectionObserver !== 'function') return;
      const seen = new Map<string, boolean>();
      const io = new win.IntersectionObserver((entries) => {
        for (const e of entries) seen.set(e.target.id, e.isIntersecting);
        const first = this.items().find((it) => seen.get(it.id));
        if (first) this.active.set(first.id);
      }, { rootMargin: '0px 0px -65% 0px' });
      for (const it of this.items()) {
        const el = this.doc.getElementById(it.id);
        if (el) io.observe(el);
      }
      destroyRef.onDestroy(() => io.disconnect());
    });
  }

  protected go(ev: MouseEvent, id: string): void {
    if (ev.button !== 0 || ev.metaKey || ev.ctrlKey || ev.shiftKey || ev.altKey) return; // new tab etc.
    const el = this.doc.getElementById(id);
    if (!el) return;
    ev.preventDefault();
    this.doc.defaultView?.history.replaceState(this.doc.defaultView.history.state, '', `${this.base()}#${id}`);
    this.active.set(id);
    if (this.open()) {
      // Collapse first, then scroll: closing the list moves everything under it.
      this.open.set(false);
      afterNextRender({ write: () => this.scrollTo(el) }, { injector: this.injector });
    } else {
      this.scrollTo(el);
    }
  }

  private scrollTo(el: HTMLElement): void {
    const reduce = this.doc.defaultView?.matchMedia?.('(prefers-reduced-motion: reduce)').matches;
    el.scrollIntoView({ behavior: reduce ? 'auto' : 'smooth', block: 'start' });
    if (!el.hasAttribute('tabindex')) el.setAttribute('tabindex', '-1');
    el.focus({ preventScroll: true });
  }
}

