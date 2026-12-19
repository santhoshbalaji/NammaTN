import { Component, inject, ChangeDetectionStrategy } from '@angular/core';
import { I18nService } from '../../core/i18n/i18n.service';

/**
 * Prominent emergency-helpline banner for the sensitive "Women & Child Safety"
 * category. NammaTN records and tracks civic issues — it is NOT an emergency
 * dispatch service — so this banner pushes people to the real 24×7 helplines with
 * one-tap calling. Shown on the report form and the issue detail for women-safety.
 */
@Component({
  selector: 'app-safety-helpline-banner',
  standalone: true,
  template: `
    <div class="safety-banner" role="note" aria-label="Emergency helplines">
      <div class="safety-head">
        <span class="safety-ico" aria-hidden="true">🛟</span>
        <strong>{{ i18n.t('In immediate danger?') }} <a href="tel:112">{{ i18n.t('Call 112 now.') }}</a></strong>
      </div>
      <p class="safety-sub">
        {{ i18n.t('This app records and tracks an issue — it does not dispatch emergency help.') }}
        {{ i18n.t('These 24×7 helplines are free and confidential:') }}
      </p>
      <div class="safety-lines">
        <a href="tel:112" class="hl"><b>112</b><span>{{ i18n.t('Emergency') }}</span></a>
        <a href="tel:100" class="hl"><b>100</b><span>{{ i18n.t('Police') }}</span></a>
        <a href="tel:181" class="hl"><b>181</b><span>{{ i18n.t('Women Helpline') }}</span></a>
        <a href="tel:1091" class="hl"><b>1091</b><span>{{ i18n.t('Women (national)') }}</span></a>
        <a href="tel:1098" class="hl"><b>1098</b><span>{{ i18n.t('Childline') }}</span></a>
      </div>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .safety-banner { border: 1px solid var(--status-critical-border); background: var(--status-critical-bg); border-radius: 0.7rem; padding: 0.85rem 1rem; margin: 0.25rem 0 0.5rem; }
      .safety-head { display: flex; align-items: center; gap: 0.5rem; color: var(--status-critical-fg); font-size: 0.98rem; }
      .safety-head a { color: var(--status-critical-fg); text-decoration: underline; }
      .safety-ico { font-size: 1.1rem; }
      .safety-sub { margin: 0.35rem 0 0.6rem; color: var(--status-critical-fg); font-size: 0.82rem; line-height: 1.35; }
      .safety-lines { display: flex; flex-wrap: wrap; gap: 0.5rem; }
      .hl { display: flex; flex-direction: column; align-items: center; min-width: 4.6rem; padding: 0.4rem 0.6rem; background: var(--surface-card); border: 1px solid var(--status-critical-border); border-radius: 0.5rem; text-decoration: none; }
      .hl b { color: var(--status-critical-fg); font-size: 1.05rem; line-height: 1; }
      .hl span { color: var(--text-muted); font-size: 0.68rem; margin-top: 0.15rem; }
      .hl:hover { border-color: var(--status-critical-fg); background: var(--surface-hover); }
    `
  ]
})
export class SafetyHelplineBannerComponent {
  readonly i18n = inject(I18nService);
}
