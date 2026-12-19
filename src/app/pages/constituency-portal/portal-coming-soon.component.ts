import { Component, computed, inject, ChangeDetectionStrategy } from '@angular/core';
import { LucideClock } from '@lucide/angular';

import { I18nService } from '../../core/i18n/i18n.service';
import { TenantService } from '../../core/tenant/tenant.service';

/**
 * Shown on a real constituency subdomain whose portal an admin hasn't enabled yet
 * — a branded "coming soon" (the seat's name + MLA) rather than a dead 404, so a
 * link shared before launch still lands somewhere on-message.
 */
@Component({
  selector: 'app-portal-coming-soon',
  standalone: true,
  imports: [LucideClock],
  template: `
    <div class="cs">
      @if (mlaPhoto(); as photo) {
        <img class="cs__mla" [src]="photo" alt="" aria-hidden="true" width="72" height="72" />
      } @else {
        <svg lucideClock class="cs__icon" aria-hidden="true"></svg>
      }
      <span class="cs__eyebrow">{{ i18n.t('Coming soon') }}</span>
      <h1>{{ name() }}</h1>
      @if (mlaLine(); as line) { <p class="cs__mla-line">{{ line }}</p> }
      <p class="cs__msg">
        {{ i18n.t('This constituency portal is being prepared and will be live shortly.') }}
      </p>
      <a href="https://nammatn.in" class="cs__cta">{{ i18n.t('Explore NammaTN statewide') }}</a>
      <span class="cs__powered">{{ i18n.t('Powered by NammaTN') }}</span>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .cs {
        min-height: 100dvh;
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        gap: 0.4rem;
        text-align: center;
        padding: 2rem 1.25rem;
        background: var(--surface-page);
        color: var(--text-primary);
      }
      .cs__mla {
        border-radius: 999px;
        object-fit: cover;
        border: 2px solid var(--brand);
        margin-bottom: 0.4rem;
      }
      .cs__icon {
        width: 2.5rem;
        height: 2.5rem;
        color: var(--brand);
        margin-bottom: 0.4rem;
      }
      .cs__eyebrow {
        font-size: 0.72rem;
        font-weight: 800;
        text-transform: uppercase;
        letter-spacing: 0.08em;
        color: var(--brand);
      }
      .cs h1 {
        margin: 0.1rem 0 0;
        font-size: 1.6rem;
        font-weight: 800;
      }
      .cs__mla-line {
        margin: 0.1rem 0 0;
        font-size: 0.9rem;
        color: var(--text-secondary);
      }
      .cs__msg {
        margin: 0.5rem 0 0;
        color: var(--text-secondary);
        max-width: 28rem;
      }
      .cs__cta {
        margin-top: 0.8rem;
        display: inline-flex;
        padding: 0.6rem 1.2rem;
        border-radius: 0.7rem;
        background: var(--brand);
        color: var(--text-inverse);
        font-weight: 600;
        text-decoration: none;
      }
      .cs__cta:hover {
        filter: brightness(0.96);
      }
      .cs__powered {
        margin-top: 1.5rem;
        font-size: 0.72rem;
        font-weight: 600;
        color: var(--text-muted);
      }
    `,
  ],
})
export class PortalComingSoonComponent {
  readonly i18n = inject(I18nService);
  private readonly tenant = inject(TenantService);

  private readonly ac = this.tenant.constituency;
  readonly name = computed(() => this.ac()?.name ?? 'NammaTN');
  readonly mlaPhoto = computed(() => this.ac()?.mla?.photoUrl || null);
  readonly mlaLine = computed(() => {
    const mla = this.ac()?.mla;
    if (!mla?.name) return null;
    return mla.party ? `${mla.name} · ${mla.party}` : mla.name;
  });
}
