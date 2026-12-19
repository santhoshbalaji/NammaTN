import { Component, inject, input, ChangeDetectionStrategy } from '@angular/core';
import { LucideAward } from '@lucide/angular';
import { I18nService } from '../../core/i18n/i18n.service';
import { Reputation } from '../../core/reputation/reputation.models';

/** Renders a citizen's reputation level, points and earned badge chips. */
@Component({
  selector: 'app-reputation-badge',
  imports: [LucideAward],
  template: `
    @if (reputation(); as rep) {
      <div class="rep" [class.compact]="compact()">
        <div class="rep-head">
          <svg lucideAward class="h-5 w-5" aria-hidden="true"></svg>
          <span class="rep-level">{{ rep.level }}</span>
          <span class="rep-points">{{ rep.points }} {{ i18n.t('pts') }}</span>
        </div>
        @if (rep.badges.length > 0) {
          <ul class="rep-badges">
            @for (b of rep.badges; track b.slug) {
              <li class="rep-chip" [title]="i18n.t(b.label)">{{ i18n.t(b.label) }}</li>
            }
          </ul>
        } @else if (!compact()) {
          <p class="rep-empty">{{ i18n.t('Report and verify issues to earn your first badge.') }}</p>
        }
      </div>
    }
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .rep { display: flex; flex-direction: column; gap: 0.6rem; }
      .rep-head { display: flex; align-items: center; gap: 0.5rem; color: var(--brand); }
      .rep-level { font-weight: 800; font-size: 1rem; color: var(--text-primary); }
      .rep-points { margin-left: auto; font-size: 0.8rem; font-weight: 700; color: var(--text-secondary); }
      .rep-badges { list-style: none; margin: 0; padding: 0; display: flex; flex-wrap: wrap; gap: 0.4rem; }
      .rep-chip {
        padding: 0.25rem 0.6rem; border-radius: 999px; background: var(--brand-soft); border: 1px solid var(--border-brand);
        color: var(--brand); font-size: 0.72rem; font-weight: 700;
      }
      .rep-empty { font-size: 0.8rem; color: var(--text-muted); margin: 0; }
      .compact .rep-level { font-size: 0.9rem; }
    `
  ]
})
export class ReputationBadgeComponent {
  readonly i18n = inject(I18nService);
  readonly reputation = input<Reputation | null>(null);
  readonly compact = input<boolean>(false);
}
