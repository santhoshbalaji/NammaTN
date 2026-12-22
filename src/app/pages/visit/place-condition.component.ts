import { ChangeDetectionStrategy, Component, computed, inject, input, linkedSignal, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideThumbsDown, LucideThumbsUp } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import type { ConditionItem, HeritageSite, PlaceVisit } from '../../core/heritage/heritage.models';
import { HeritageService } from '../../core/heritage/heritage.service';
import { PanelComponent } from '../../ui/panel.component';
import { injectVisitI18n } from './visit.i18n';

/** Label of each facility, and the report category that fits a complaint about it. */
export const CONDITION_ITEMS: Record<ConditionItem, { label: string; category: string }> = {
  toilets: { label: 'Toilets', category: 'garbage-sanitation' },
  water: { label: 'Drinking water', category: 'water-supply' },
  clean: { label: 'Cleanliness', category: 'garbage-sanitation' },
  access: { label: 'Access for elders and wheelchairs', category: 'heritage-monuments' },
  lights: { label: 'Lights at night', category: 'streetlights' },
};

type Answer = 'sending' | 'counted' | 'repeat' | 'failed';

/**
 * What visitors say about the toilets, water, cleanliness, access and lights
 * of a place, with one tap to answer. A "poor" answer offers the full report
 * form with the pin and category filled in.
 */
@Component({
  selector: 'app-place-condition',
  imports: [RouterLink, HlmButton, PanelComponent, LucideThumbsUp, LucideThumbsDown],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-panel [title]="i18n.t('How is it there now?')" [description]="i18n.t('Been here lately? One tap helps the next visitor. No login needed.')" [level]="2">
      <ul class="rows">
        @for (r of rows(); track r.item) {
          <li>
            <div class="what">
              <strong>{{ i18n.t(r.label) }}</strong>
              <span>{{ r.good + r.poor
                ? i18n.tf('{good} good, {poor} poor in the last {days} days', { good: r.good, poor: r.poor, days: visit().conditionDays })
                : i18n.tf('No answers in the last {days} days', { days: visit().conditionDays }) }}</span>
            </div>
            <div class="ask" role="group" [attr.aria-label]="i18n.t(r.label)">
              <button hlmBtn variant="outline" size="sm" type="button" [disabled]="r.done" (click)="answer(r.item, true)">
                <svg lucideThumbsUp class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Good') }}
              </button>
              <button hlmBtn variant="outline" size="sm" type="button" [disabled]="r.done" (click)="answer(r.item, false)">
                <svg lucideThumbsDown class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Poor') }}
              </button>
            </div>
            <p class="said" role="status">
              @switch (r.answer) {
                @case ('counted') { {{ i18n.t('Thank you. Your answer is counted.') }} }
                @case ('repeat') { {{ i18n.t('You have already answered this today.') }} }
                @case ('failed') { {{ i18n.t('Your answer was not saved. Please try again.') }} }
              }
              @if (r.poorSaid) {
                <a hlmBtn variant="link" size="sm" class="report" routerLink="/report" [queryParams]="reportParams(r.category)">{{ i18n.t('Report it with a photo') }}</a>
              }
            </p>
          </li>
        }
      </ul>
      <p class="reports">{{ i18n.tf('Citizen reports within 1 km: {open} open, {fixed} confirmed fixed.', { open: visit().openReports, fixed: visit().fixedReports }) }}</p>
    </ui-panel>
  `,
  styles: [`
    :host { display: block; }
    .rows { list-style: none; margin: 0; padding: 0; }
    .rows > li { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--ds-space-2xs) var(--ds-space-md); padding: var(--ds-space-xs) 0; border-bottom: 1px solid var(--border-soft); }
    .what { display: flex; flex-direction: column; flex: 1 1 13rem; min-width: 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .what strong { font-size: var(--ds-text-body); font-weight: 600; color: var(--text-primary); }
    .ask { display: flex; gap: var(--ds-space-xs); }
    .said { flex: 1 0 100%; margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .said:empty { display: none; }
    .report { padding-inline: 0 var(--ds-space-2xs); height: auto; font-weight: 600; }
    .reports { margin: var(--ds-space-sm) 0 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    @media (max-width: 767.98px) { .ask [hlmBtn] { min-height: 2.75rem; } }
  `],
})
export class PlaceConditionComponent {
  private readonly service = inject(HeritageService);
  readonly i18n = injectVisitI18n();

  readonly site = input.required<HeritageSite>();
  readonly visit = input.required<PlaceVisit>();

  private readonly condition = linkedSignal(() => this.visit().condition);
  private readonly answers = signal<Partial<Record<ConditionItem, { answer: Answer; good: boolean }>>>({});

  readonly rows = computed(() => this.condition().map((c) => {
    const said = this.answers()[c.item];
    return {
      ...c, ...CONDITION_ITEMS[c.item],
      answer: said?.answer,
      done: !!said && said.answer !== 'failed',
      poorSaid: !!said && !said.good && said.answer !== 'sending',
    };
  }));

  answer(item: ConditionItem, good: boolean): void {
    const set = (answer: Answer) => this.answers.update((a) => ({ ...a, [item]: { answer, good } }));
    set('sending');
    this.service.recordCondition(this.site().slug, item, good).subscribe({
      next: (r) => { this.condition.set(r.condition); set(r.counted ? 'counted' : 'repeat'); },
      error: () => set('failed'),
    });
  }

  reportParams(category: string): Record<string, string | number> {
    const s = this.site();
    return { lat: s.latitude, lng: s.longitude, locationText: `${this.i18n.t('Near')} ${s.name}`, category, site: s.name };
  }
}
