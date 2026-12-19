import { Component, inject, ChangeDetectionStrategy } from '@angular/core';
import {
  LucideShieldCheck,
  LucideLandmark,
  LucideEyeOff,
  LucideSearch,
  LucideTriangleAlert,
} from '@lucide/angular';
import { I18nService } from '../../core/i18n/i18n.service';

/**
 * Safe-reporting notice for the mining-quarrying category (Plan Phase 5).
 *
 * In Tamil Nadu mining, "reporting is lethal" is a hard product constraint, not
 * a footnote: a VAO was hacked to death 12 days after filing a sand-mining
 * complaint, and the same local officer has been variously the victim, the
 * facilitator and the filmed bribe-taker. So this banner tells a would-be
 * reporter three honest, platform-controlled facts before they type anything:
 *
 *  1. NammaTN classifies the report under the state Natural Resources
 *     authority for reference; it is not sent to a government office;
 *  2. they can report without signing in, their name is never shown publicly,
 *     and mining reports are never opened for community voting (which would out
 *     who opposes a quarry);
 *  3. a report records the observed site on NammaTN; it does not trigger an
 *     official inspection or publish an accusation.
 *
 * Every claim is something NammaTN itself controls, so nothing here launders an
 * unaudited departmental claim. Reused on the report form and the quarry detail
 * page; mirrors SafetyHelplineBannerComponent.
 */
@Component({
  selector: 'app-mining-safety-banner',
  standalone: true,
  imports: [LucideShieldCheck, LucideLandmark, LucideEyeOff, LucideSearch, LucideTriangleAlert],
  template: `
    <div class="msafe" role="note" [attr.aria-label]="i18n.t('How your mining report is handled')">
      <div class="msafe-head">
        <svg lucideShieldCheck class="msafe-ico" aria-hidden="true"></svg>
        <strong>{{ i18n.t('Reporting a quarry is confidential — and safe by design') }}</strong>
      </div>
      <ul class="msafe-points">
        <li>
          <svg lucideLandmark class="msafe-pt-ico" aria-hidden="true"></svg>
          <span>{{ i18n.t('Classified under the state Natural Resources authority for reference; NammaTN does not send it to any government office.') }}</span>
        </li>
        <li>
          <svg lucideEyeOff class="msafe-pt-ico" aria-hidden="true"></svg>
          <span>{{ i18n.t('You can report without signing in. Your name is never shown publicly, and mining reports are never opened for community voting.') }}</span>
        </li>
        <li>
          <svg lucideSearch class="msafe-pt-ico" aria-hidden="true"></svg>
          <span>{{ i18n.t('The report records what you observed for review on NammaTN; it does not trigger an official inspection or publish an accusation.') }}</span>
        </li>
      </ul>
      <p class="msafe-danger">
        <svg lucideTriangleAlert class="msafe-pt-ico" aria-hidden="true"></svg>
        {{ i18n.t('In immediate danger, call') }} <a href="tel:112">112</a>.
      </p>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .msafe { border: 1px solid var(--border-strong); background: var(--surface-card); border-radius: 0.7rem; padding: 0.85rem 1rem; margin: 0.25rem 0 0.5rem; }
      .msafe-head { display: flex; align-items: center; gap: 0.5rem; color: var(--text-primary); font-size: 0.95rem; }
      .msafe-ico { width: 1.15rem; height: 1.15rem; color: var(--status-verified-fg); flex-shrink: 0; }
      .msafe-points { list-style: none; margin: 0.55rem 0 0; padding: 0; display: flex; flex-direction: column; gap: 0.5rem; }
      .msafe-points li { display: flex; align-items: flex-start; gap: 0.5rem; color: var(--text-secondary); font-size: 0.83rem; line-height: 1.4; }
      .msafe-pt-ico { width: 0.95rem; height: 0.95rem; margin-top: 0.12rem; color: var(--text-muted); flex-shrink: 0; }
      .msafe-danger { display: flex; align-items: center; gap: 0.5rem; margin: 0.65rem 0 0; padding-top: 0.6rem; border-top: 1px solid var(--border-default); color: var(--status-critical-fg); font-size: 0.83rem; font-weight: 600; }
      .msafe-danger .msafe-pt-ico { color: var(--status-critical-fg); margin-top: 0; }
      .msafe-danger a { color: var(--status-critical-fg); font-weight: 700; text-decoration: underline; }
    `,
  ],
})
export class MiningSafetyBannerComponent {
  readonly i18n = inject(I18nService);
}
