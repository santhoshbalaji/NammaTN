import { ChangeDetectionStrategy, Component, inject } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideExternalLink, LucideMegaphone, LucidePhone } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { CM_HELPLINE_PORTAL } from '../../core/departments/cm-helpline';
import { I18nService } from '../../core/i18n/i18n.service';
import { NoticeComponent } from '../../ui/notice.component';
import { PanelComponent } from '../../ui/panel.component';

/**
 * `app-cm-helpline-guide` — how to petition Mudhalvarin Mugavari, the Chief
 * Minister's grievance cell: file on the official CM Helpline portal, call
 * 1100, track with the grievance ID, and keep a civic problem in public view
 * on NammaTN. "mudhalvarin mugavari" is the largest search NammaTN appears
 * for (Search Console, Sep–Nov 2026), and searchers want exactly this.
 * Facts from cmhelpline.tnega.org, checked 3 December 2026. NammaTN is
 * independent: the guide sends people to the official portal, never implies
 * it files petitions itself.
 *
 * Usage: `@if (d.id === CM_HELPLINE_DEPARTMENT) { <app-cm-helpline-guide /> }`
 */
@Component({
  selector: 'app-cm-helpline-guide',
  imports: [RouterLink, HlmButton, NoticeComponent, PanelComponent, LucideExternalLink, LucideMegaphone, LucidePhone],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-panel [title]="i18n.t('How to petition Mudhalvarin Mugavari')" [level]="2">
      <p class="cg-intro">{{ i18n.t('Mudhalvarin Mugavari (Chief Minister’s Address) is the Chief Minister’s grievance cell. Petitions go to the Government of Tamil Nadu through its official CM Helpline; there is no fee.') }}</p>
      <ol class="cg-steps">
        <li>
          <h3 class="cg-h">{{ i18n.t('File online') }}</h3>
          <p>{{ i18n.t('On the official CM Helpline portal, sign in with your mobile number and the OTP sent to it, choose “File a Grievance”, describe the problem and submit. Note down the grievance ID you are given.') }}</p>
          <a hlmBtn variant="outline" size="sm" [href]="portal" target="_blank" rel="noopener noreferrer">
            {{ i18n.t('Open the CM Helpline portal') }} <svg lucideExternalLink class="h-3.5 w-3.5" aria-hidden="true"></svg>
          </a>
        </li>
        <li>
          <h3 class="cg-h">{{ i18n.t('Call 1100') }}</h3>
          <p>{{ i18n.t('The CM Helpline number is 1100 (toll-free). Give your grievance ID when you call about a petition you have already filed.') }}</p>
          <a hlmBtn variant="outline" size="sm" href="tel:1100">
            <svg lucidePhone class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Call 1100') }}
          </a>
        </li>
        <li>
          <h3 class="cg-h">{{ i18n.t('Track the status') }}</h3>
          <p>{{ i18n.t('Sign in to the same portal with your mobile number to see where your petition stands. Quote the grievance ID in every follow-up.') }}</p>
        </li>
        <li>
          <h3 class="cg-h">{{ i18n.t('Keep it in public view') }}</h3>
          <p>{{ i18n.t('For a civic problem — a road, water supply, streetlight or garbage — also report it on NammaTN with a photo and location, so neighbours can confirm it and everyone can see when it is fixed.') }}</p>
          <a hlmBtn size="sm" routerLink="/report">
            <svg lucideMegaphone class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Report an issue') }}
          </a>
        </li>
      </ol>
      <ui-notice tone="muted">
        {{ i18n.t('NammaTN is independent of the Government and cannot file, track or speed up a CM Helpline petition. Steps from cmhelpline.tnega.org, checked on 3 December 2026.') }}
      </ui-notice>
    </ui-panel>
  `,
  styles: [`
    :host { display: block; }
    .cg-intro { margin: 0 0 var(--ds-space-sm); font-size: var(--ds-text-body); color: var(--text-secondary); }
    .cg-steps { list-style: none; counter-reset: cg; margin: 0 0 var(--ds-space-sm); padding: 0; display: grid; gap: var(--ds-space-sm); grid-template-columns: repeat(2, minmax(0, 1fr)); }
    @media (max-width: 40rem) { .cg-steps { grid-template-columns: 1fr; } }
    .cg-steps li { counter-increment: cg; display: flex; flex-direction: column; align-items: flex-start; gap: var(--ds-space-2xs); padding: var(--ds-space-sm); border: 1px solid var(--border-default); border-radius: var(--ds-radius-md); }
    .cg-h { margin: 0; font-size: var(--ds-text-label); font-weight: 700; color: var(--text-primary); }
    .cg-h::before { content: counter(cg) '. '; color: var(--text-brand); }
    .cg-steps p { margin: 0; flex: 1; font-size: var(--ds-text-body); color: var(--text-secondary); }
  `],
})
export class CmHelplineGuideComponent {
  readonly i18n = inject(I18nService);
  readonly portal = CM_HELPLINE_PORTAL;
}
