import { Component, inject, ChangeDetectionStrategy } from '@angular/core';
import { LucideTriangleAlert } from '@lucide/angular';

import { I18nService } from '../../core/i18n/i18n.service';

/**
 * Shown on a portal subdomain that doesn't resolve to a constituency (unknown
 * slug). Keeps the white-label frame minimal and points visitors back to the
 * main NammaTN site.
 */
@Component({
  selector: 'app-portal-not-found',
  standalone: true,
  imports: [LucideTriangleAlert],
  template: `
    <div class="nf">
      <svg lucideTriangleAlert class="nf__icon" aria-hidden="true"></svg>
      <h1>{{ i18n.t('Constituency portal not available') }}</h1>
      <p>{{ i18n.t('This constituency portal isn’t available yet.') }}</p>
      <a href="https://nammatn.in" class="nf__cta">{{ i18n.t('Go to NammaTN') }}</a>
      <span class="nf__powered">{{ i18n.t('Powered by NammaTN') }}</span>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .nf {
        min-height: 100dvh;
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        gap: 0.6rem;
        text-align: center;
        padding: 2rem 1.25rem;
        background: var(--surface-page);
        color: var(--text-primary);
      }
      .nf__icon {
        width: 2.5rem;
        height: 2.5rem;
        color: var(--text-muted);
      }
      .nf h1 {
        margin: 0.25rem 0 0;
        font-size: 1.35rem;
        font-weight: 800;
      }
      .nf p {
        margin: 0;
        color: var(--text-secondary);
        max-width: 26rem;
      }
      .nf__cta {
        margin-top: 0.6rem;
        display: inline-flex;
        padding: 0.6rem 1.2rem;
        border-radius: 0.7rem;
        background: var(--brand);
        color: var(--text-inverse);
        font-weight: 600;
        text-decoration: none;
      }
      .nf__cta:hover {
        filter: brightness(0.96);
      }
      .nf__powered {
        margin-top: 1.5rem;
        font-size: 0.72rem;
        font-weight: 600;
        color: var(--text-muted);
      }
    `,
  ],
})
export class PortalNotFoundComponent {
  readonly i18n = inject(I18nService);
}
