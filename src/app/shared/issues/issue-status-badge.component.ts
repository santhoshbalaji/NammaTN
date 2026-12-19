import { Component, computed, inject, input, ChangeDetectionStrategy } from '@angular/core';
import { I18nService } from '../../core/i18n/i18n.service';
import { displayStatusMeta } from '../../core/issues/issue.models';

/**
 * THE status chip for an issue's display status — one label + color treatment
 * everywhere a citizen tracks a report.
 *
 * Before this component the same status rendered solid on the board/queues but
 * pale-tinted on home and district pages, weakening status-color recognition
 * in an app whose core loop is "check my report's status". Solid is the
 * default; `appearance="tint"` keeps a quieter look available for dense rows.
 */
@Component({
  selector: 'app-issue-status-badge',
  template: `
    <span
      class="isb"
      [class.isb--tint]="appearance() === 'tint'"
      [style.background]="appearance() === 'tint' ? 'color-mix(in srgb, ' + meta().color + ' 12%, var(--surface-card))' : 'color-mix(in srgb, ' + meta().color + ', var(--stone-950) 22%)'"
      [style.color]="appearance() === 'tint' ? 'color-mix(in srgb, ' + meta().color + ', var(--stone-950) 30%)' : 'var(--text-inverse)'"
      [style.border-color]="appearance() === 'tint' ? 'color-mix(in srgb, ' + meta().color + ' 30%, transparent)' : meta().color"
      >
      <span class="isb-dot" [style.background]="appearance() === 'tint' ? meta().color : 'var(--text-inverse)'"></span>
      {{ i18n.t(meta().label) }}</span>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .isb {
      display: inline-flex;
      align-items: center;
      gap: 5px;
      font-size: 0.7rem;
      font-weight: 700;
      padding: 0.18rem 0.55rem;
      border-radius: 999px;
      border: 1px solid transparent;
      white-space: nowrap;
    }
    .isb-dot {
      width: 6px;
      height: 6px;
      border-radius: 50%;
      flex-shrink: 0;
    }
  `]
})
export class IssueStatusBadgeComponent {
  readonly i18n = inject(I18nService);
  /** The issue's displayStatus (peer-verification model). */
  readonly status = input.required<string>();
  readonly appearance = input<'solid' | 'tint'>('solid');
  readonly meta = computed(() => displayStatusMeta(this.status()));
}
