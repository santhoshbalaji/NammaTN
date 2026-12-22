import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { FilterChipsComponent } from '../../ui/filter-chips.component';
import { INTERESTS, LENGTHS } from './trip-finder';
import { injectVisitI18n } from './visit.i18n';

/** The two questions both lists start with: what you like, and how long you have. */
@Component({
  selector: 'app-trip-filters',
  imports: [FilterChipsComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <p class="ask" aria-hidden="true">{{ i18n.t('What do you like?') }}</p>
    <ui-filter-chips controlled [options]="interests()" [value]="interest() || 'all'" [ariaLabel]="i18n.t('What do you like?')"
      (picked)="interestChange.emit($event === 'all' || $event === interest() ? '' : $event)" />
    <p class="ask" aria-hidden="true">{{ i18n.t('How long do you have?') }}</p>
    <ui-filter-chips controlled [options]="lengths()" [value]="length() || 'all'" [ariaLabel]="i18n.t('How long do you have?')"
      (picked)="lengthChange.emit($event === 'all' || $event === length() ? '' : $event)" />
  `,
  styles: [`
    :host { display: grid; gap: var(--ds-space-2xs); min-width: 0; }
    .ask { margin: 0; font-size: var(--ds-text-label); font-weight: var(--ds-text-label-weight); color: var(--text-secondary); }
    .ask ~ .ask { margin-top: var(--ds-space-2xs); }
  `],
})
export class TripFiltersComponent {
  protected readonly i18n = injectVisitI18n();
  readonly interest = input('');
  readonly length = input('');
  readonly interestChange = output<string>();
  readonly lengthChange = output<string>();

  protected readonly interests = computed(() => [
    { value: 'all', label: this.i18n.t('Anything') },
    ...INTERESTS.map((o) => ({ ...o, label: this.i18n.t(o.label) })),
  ]);
  protected readonly lengths = computed(() => [
    { value: 'all', label: this.i18n.t('Any length') },
    ...LENGTHS.map((o) => ({ value: o.value, label: this.i18n.t(o.label) })),
  ]);
}
