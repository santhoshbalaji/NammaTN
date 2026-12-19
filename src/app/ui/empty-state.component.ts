import { Component, inject, input, ChangeDetectionStrategy } from '@angular/core';
import { RouterLink } from '@angular/router';
import { HlmEmpty, HlmEmptyDescription, HlmEmptyMedia, HlmEmptyTitle } from '@spartan-ng/helm/empty';
import { I18nService } from '../core/i18n/i18n.service';

/**
 * Shared empty-state block — icon, title, copy, optional CTA.
 *
 * Replaces per-page `.empty-state` copies whose icon-sizing rule targeted
 * `<i>` while the markup used `<svg>` (icons rendered tiny), and routes the
 * copy through i18n so empty screens stop being untranslated dead ends.
 * Project the icon (`<svg lucideX />`) and any extra buttons via `[actions]`.
 *
 * Built on spartan's helm empty slots (`hlmEmpty`, `hlmEmptyMedia`,
 * `hlmEmptyTitle`, `hlmEmptyDescription`). The component CSS below is
 * unlayered, so it beats the helm utilities (which live in Tailwind's
 * utilities layer) and keeps the established look; the few helm properties
 * the old CSS never set are pinned back explicitly.
 */
@Component({
  selector: 'ui-empty-state',
  imports: [RouterLink, HlmEmpty, HlmEmptyMedia, HlmEmptyTitle, HlmEmptyDescription],
  template: `
    <div hlmEmpty class="ues" [class.ues--inline]="variant() === 'inline'">
      <span hlmEmptyMedia class="ues-icon"><ng-content select="svg" /></span>
      @if (title()) {
        @if (titleLevel() === 1) { <h1 hlmEmptyTitle class="ues-title">{{ i18n.t(title()) }}</h1> }
        @else { <p hlmEmptyTitle class="ues-title">{{ i18n.t(title()) }}</p> }
      }
      <p hlmEmptyDescription class="ues-copy">{{ i18n.t(message()) }}</p>
      @if (ctaLabel() && ctaLink()) {
        <a class="ues-cta" [routerLink]="ctaLink()">{{ i18n.t(ctaLabel()) }}</a>
      }
      <ng-content select="[actions]" />
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .ues {
      display: flex; flex-direction: column; align-items: center; justify-content: center;
      gap: 0.5rem; padding: 4rem 1.5rem; color: var(--text-muted-warm); text-align: center;
      /* pinned against the helm empty recipe */
      flex: 0 1 auto; min-width: auto; border-radius: 0; text-wrap: wrap;
    }
    .ues--inline { padding: 1.5rem 1rem; }
    /* The icon is projected from the parent, so emulated encapsulation won't
       scope a plain descendant rule onto it — pierce with ::ng-deep. */
    .ues-icon { display: block; margin: 0; }
    .ues-icon ::ng-deep svg { width: 2.5rem; height: 2.5rem; color: var(--text-muted); }
    .ues-title { margin: 0.25rem 0 0; color: var(--text-primary); font-size: 1.05rem; font-weight: 700; letter-spacing: normal; line-height: inherit; }
    .ues-copy { margin: 0; font-size: 0.9rem; max-width: 38ch; color: inherit; line-height: inherit; }
    .ues-cta {
      margin-top: 0.5rem; font-size: 0.88rem; font-weight: 600; color: var(--text-brand);
      text-decoration: none;
    }
    .ues-cta:hover { text-decoration: underline; }
  `]
})
export class EmptyStateComponent {
  readonly i18n = inject(I18nService);
  /** Optional bold headline (translated). */
  readonly title = input('');
  /** Main copy (translated). */
  readonly message = input.required<string>();
  readonly ctaLabel = input('');
  readonly ctaLink = input<string | unknown[] | null>(null);
  readonly variant = input<'card' | 'inline'>('card');
  /** `1` renders the title as the page's <h1> (a whole-page empty state, e.g. not found). */
  readonly titleLevel = input<1 | null>(null);
}
