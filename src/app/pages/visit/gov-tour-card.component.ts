import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { LucideCalendarDays, LucideExternalLink, LucideMapPin } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import type { GovTour } from '../../core/heritage/heritage.models';
import { ListCardComponent } from '../../ui/list-card.component';
import { injectVisitI18n } from './visit.i18n';

/** One tour of a government operator, with today's fare and the way to the operator's own page. */
@Component({
  selector: 'app-gov-tour-card',
  imports: [HlmBadge, HlmButton, ListCardComponent, LucideCalendarDays, LucideExternalLink, LucideMapPin],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @let t = tour();
    <ui-list-card fullDescription [dense]="dense()" [title]="i18n.pick(t.title.en, t.title.ta)" [description]="i18n.pick(t.route.en, t.route.ta)" [level]="3">
      <ng-container badges>
        <span hlmBadge variant="civic">{{ t.operator.toUpperCase() }}</span>
        <span hlmBadge variant="outline">{{ t.days === 1 ? i18n.t('1 day') : i18n.tf('{n} days', { n: t.days }) }}</span>
      </ng-container>
      <ng-container meta>
        @if (from()) { <span><svg lucideMapPin aria-hidden="true"></svg>{{ i18n.t('Starting from') }}: {{ from() }}</span> }
        <span><svg lucideCalendarDays aria-hidden="true"></svg>{{ i18n.pick(t.when.en, t.when.ta) }}</span>
      </ng-container>
      <div class="foot">
        @if (fare(); as f) {
          <p class="fare"><strong>₹{{ rupees(f) }}</strong> {{ i18n.t('per person, lowest fare') }}</p>
        } @else if (fare() === null) {
          <p class="fare">{{ i18n.t('Fare on the official page') }}</p>
        }
        <a hlmBtn variant="outline" size="sm" class="book" [href]="t.url" target="_blank" rel="noopener noreferrer"
          [attr.aria-label]="i18n.t('See and book') + ': ' + i18n.pick(t.title.en, t.title.ta) + ' (' + i18n.t('opens in a new tab') + ')'">
          {{ i18n.t('See and book') }}<svg lucideExternalLink class="h-4 w-4" aria-hidden="true"></svg>
        </a>
      </div>
    </ui-list-card>
  `,
  styles: [`
    :host { display: flex; min-width: 0; }
    ui-list-card { flex: 1; min-width: 0; }
    .foot { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-xs) var(--ds-space-md); margin-top: var(--ds-space-xs); }
    .fare { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .fare strong { font-size: var(--ds-text-section-title); color: var(--text-primary); }
    .book { margin-left: auto; }
  `],
})
export class GovTourCardComponent {
  protected readonly i18n = injectVisitI18n();
  readonly tour = input.required<GovTour>();
  /** Lowest fare in rupees; `null` when the operator's site gave none, `undefined` while it is being read. */
  readonly fare = input<number | null | undefined>(undefined);
  readonly dense = input(false);
  protected readonly from = computed(() => this.tour().from.map((c) => this.i18n.pick(c.en, c.ta)).join(', '));
  protected rupees(n: number): string { return n.toLocaleString('en-IN', { maximumFractionDigits: 0 }); }
}
