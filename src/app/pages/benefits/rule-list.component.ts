import { ChangeDetectionStrategy, Component, booleanAttribute, input } from '@angular/core';
import { LucideCheck, LucideCircleHelp, LucideX } from '@lucide/angular';
import type { LocalText } from '../../core/areas/area.models';
import type { Fit } from '../../core/benefits/benefit-match';
import { localText } from '../../shared/area/dam-text';
import { injectBenefitsI18n } from './benefits.i18n';

/** A rule, and whether the answers meet it; null when it was not compared. */
export interface Rule {
  text: LocalText;
  fit: Fit | null;
}

/** Rules with a tick, a question mark or a cross each, said in words for screen readers. */
@Component({
  selector: 'app-rule-list',
  imports: [LucideCheck, LucideCircleHelp, LucideX],
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { '[class.compact]': 'compact()' },
  template: `
    <ul>
      @for (r of rules(); track $index) {
        <li [attr.data-fit]="r.fit">
          @switch (r.fit) {
            @case ('yes') { <svg lucideCheck aria-hidden="true"></svg> }
            @case ('no') { <svg lucideX aria-hidden="true"></svg> }
            @case ('unsure') { <svg lucideCircleHelp aria-hidden="true"></svg> }
            @default { <span class="dot" aria-hidden="true"></span> }
          }
          <span>@if (r.fit; as f) { <span class="sr-only">{{ said(f) }}: </span> }{{ text(r.text) }}</span>
        </li>
      }
    </ul>
  `,
  styles: [`
    :host { display: block; }
    ul { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--ds-space-xs); }
    li { display: flex; align-items: flex-start; gap: var(--ds-space-xs); overflow-wrap: anywhere; }
    li > svg, .dot { flex: none; width: 1.1rem; height: 1.1rem; margin-top: 0.15rem; color: var(--text-muted); }
    [data-fit='yes'] > svg { color: var(--status-resolved-fg); }
    [data-fit='no'] > svg { color: var(--status-critical-fg); }
    [data-fit='unsure'] > svg { color: var(--status-pending-fg); }
    .dot { display: grid; place-items: center; }
    .dot::before { content: ''; width: 0.35rem; height: 0.35rem; border-radius: var(--ds-radius-pill); background: currentColor; }
    :host(.compact) ul { gap: 0.2rem; margin-top: var(--ds-space-xs); font-size: var(--ds-text-meta); color: var(--text-secondary); }
    :host(.compact) li { gap: 0.35rem; }
    :host(.compact) li > svg { width: 0.95rem; height: 0.95rem; }
  `],
})
export class RuleListComponent {
  private readonly i18n = injectBenefitsI18n();
  readonly text = (t: LocalText) => localText(t, this.i18n);
  readonly rules = input.required<readonly Rule[]>();
  /** Small text, on a card. */
  readonly compact = input(false, { transform: booleanAttribute });

  said(f: Fit): string {
    return this.i18n.t(f === 'yes' ? 'Fits' : f === 'no' ? 'Does not fit' : 'To check');
  }
}
