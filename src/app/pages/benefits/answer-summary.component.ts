import { ChangeDetectionStrategy, Component, computed, inject, input, output } from '@angular/core';
import { HlmButton } from '@spartan-ng/helm/button';
import { asked } from '../../core/benefits/benefit-match';
import type { BenefitQuestion } from '../../core/benefits/benefits.models';
import { BenefitsService } from '../../core/benefits/benefits.service';
import { localText } from '../../shared/area/dam-text';
import { PanelComponent } from '../../ui/panel.component';
import { injectBenefitsI18n } from './benefits.i18n';

/** These answers mean nothing without their question. */
const WITH_QUESTION = ['disability', 'income', 'school', 'passed', 'ug', 'pg', 'phd', 'years'];

/** "Your answers": each opens its question again; the skipped ones are listed too. */
@Component({
  selector: 'app-answer-summary',
  imports: [HlmButton, PanelComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-panel [level]="2" [title]="i18n.t('Your answers')">
      <button actions hlmBtn variant="outline" size="sm" type="button" (click)="restart.emit()">{{ i18n.t('Start again') }}</button>
      <ul>
        @for (a of given(); track a.key) {
          <li><button hlmBtn variant="outline" size="sm" type="button" class="h-auto min-h-8 whitespace-normal py-1 text-left" [attr.aria-label]="i18n.tf('Change this answer: {answer}', { answer: a.text })" (click)="change.emit(a.key)">{{ a.text }}</button></li>
        }
      </ul>
      @if (skipped().length) {
        <p>{{ i18n.t('Skipped') }}:</p>
        <ul>
          @for (q of skipped(); track q.key) { <li><button hlmBtn variant="link" size="sm" type="button" class="h-auto whitespace-normal p-0 text-left" (click)="change.emit(q.key)">{{ text(q.label) }}</button></li> }
        </ul>
      }
    </ui-panel>
  `,
  styles: [`
    :host { display: block; }
    ul { list-style: none; margin: 0; padding: 0; display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); }
    p { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
  `],
})
export class AnswerSummaryComponent {
  private readonly benefits = inject(BenefitsService);
  readonly i18n = injectBenefitsI18n();
  readonly text = (t: { en: string; ta: string }) => localText(t, this.i18n);

  readonly questions = input.required<readonly BenefitQuestion[]>();
  /** The key of a question to answer again. */
  readonly change = output<string>();
  readonly restart = output<void>();

  private readonly shown = computed(() => this.questions().filter((q) => asked(q, this.benefits.answers())));
  readonly given = computed(() => this.shown().flatMap((q) => {
    const vals = this.benefits.answers()[q.key];
    return vals?.length ? [{ key: q.key, text: this.answerText(q, vals) }] : [];
  }));
  readonly skipped = computed(() => this.shown().filter((q) => !this.benefits.answers()[q.key]?.length));

  private answerText(q: BenefitQuestion, vals: readonly string[]): string {
    if (q.type === 'number') return this.i18n.tf('Age {n}', { n: vals[0] });
    const names = vals.flatMap((v) => q.options?.find((o) => o.value === v) ?? []).map((o) => this.text(o.label)).join('; ');
    return vals[0] === 'none' || WITH_QUESTION.includes(q.key) ? `${this.text(q.label)} ${names}` : names;
  }
}
