import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideMapPin, LucideRoute } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import type { TripSummary } from '../../core/heritage/heritage.models';
import { TRIP_PHOTOS } from './trip-photos';
import { injectVisitI18n } from './visit.i18n';

/** A trip with its photo. The whole card opens the trip; "Show route" draws it on the map beside the list. */
@Component({
  selector: 'app-trip-card',
  imports: [RouterLink, HlmBadge, HlmButton, HlmCard, LucideMapPin, LucideRoute],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @let t = trip();
    <article hlmCard class="card" [class.on]="active()">
      <div class="photo">
        @if (photo(); as p) { <img [src]="'/visit-photos/' + t.slug + '.webp'" [alt]="i18n.pick(p.alt.en, p.alt.ta)" width="640" height="336" loading="lazy" decoding="async" /> }
        <span hlmBadge variant="secondary" class="days">{{ t.days === 1 ? i18n.t('1 day') : i18n.tf('{n} days', { n: t.days }) }}</span>
      </div>
      <div class="body">
        <h3><a [routerLink]="['/visit', t.slug]">{{ i18n.pick(t.title.en, t.title.ta) }}</a></h3>
        <p class="sum">{{ i18n.pick(t.summary.en, t.summary.ta) }}</p>
        <div class="foot">
          <span><svg lucideRoute aria-hidden="true"></svg>{{ t.stops > 1 ? i18n.tf('{n} stops', { n: t.stops }) : i18n.t('1 stop') }}</span>
          @if (km() !== null) { <span><svg lucideMapPin aria-hidden="true"></svg>{{ i18n.tf('{km} km away', { km: km()! }) }}</span> }
          <button hlmBtn variant="outline" size="xs" type="button" class="show" [attr.aria-pressed]="active()" (click)="show.emit()">{{ i18n.t('Show route') }}</button>
        </div>
      </div>
    </article>
  `,
  styles: [`
    :host { display: flex; min-width: 0; }
    /* Unlayered: beats the helm card recipe. */
    .card {
      position: relative; flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 0; padding: 0; overflow: hidden;
      border: 1px solid var(--border-default); border-radius: var(--ds-radius-lg); box-shadow: var(--ds-shadow-xs);
      transition: border-color 0.12s, box-shadow 0.12s;
    }
    .card:hover { border-color: var(--border-strong); box-shadow: var(--ds-shadow-md); }
    .card.on { border-color: var(--border-brand); }
    .card:has(h3 a:focus-visible) { border-color: var(--brand); box-shadow: var(--focus-ring); }
    .photo { position: relative; aspect-ratio: 40 / 21; background: var(--surface-muted); overflow: hidden; }
    .photo img { width: 100%; height: 100%; object-fit: cover; transition: transform 0.3s; }
    @media (prefers-reduced-motion: no-preference) { .card:hover .photo img { transform: scale(1.03); } }
    .days { position: absolute; left: var(--ds-space-xs); bottom: var(--ds-space-xs); background: var(--surface-card); color: var(--text-primary); }
    .body { flex: 1; display: flex; flex-direction: column; gap: var(--ds-space-2xs); padding: var(--ds-space-sm) var(--ds-space-md) var(--ds-space-md); }
    h3 { margin: 0; font-size: var(--ds-text-card-title); font-weight: var(--ds-text-card-title-weight); line-height: var(--ds-text-card-title-leading); color: var(--text-primary); }
    h3 a { color: inherit; text-decoration: none; outline: none; }
    h3 a::after { content: ''; position: absolute; inset: 0; z-index: 1; }
    .sum {
      margin: 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary);
      display: -webkit-box; -webkit-line-clamp: 3; -webkit-box-orient: vertical; overflow: hidden;
    }
    .foot { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-2xs) var(--ds-space-sm); margin-top: auto; padding-top: var(--ds-space-2xs); font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .foot span { display: inline-flex; align-items: center; gap: 0.3rem; }
    .foot svg { width: 0.875rem; height: 0.875rem; color: var(--text-muted); }
    .show { position: relative; z-index: 2; margin-left: auto; }
    /* Phones swipe through the cards, which moves the map. */
    @media (max-width: 699.98px) { .show { display: none; } }
  `],
})
export class TripCardComponent {
  protected readonly i18n = injectVisitI18n();
  readonly trip = input.required<TripSummary>();
  /** Its route is on the map. */
  readonly active = input(false);
  /** Kilometres from the reader's starting place. */
  readonly km = input<number | null>(null);
  readonly show = output<void>();
  protected readonly photo = computed(() => TRIP_PHOTOS[this.trip().slug]);
}
