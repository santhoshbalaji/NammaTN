import { ChangeDetectionStrategy, Component, OnInit, computed, inject } from '@angular/core';
import { RouterLink } from '@angular/router';
import {
  LucideArrowUpRight, LucideBookOpen, LucideDatabase, LucideLandmark, LucideMail, LucideMessageSquare,
  LucideScale, LucideShieldCheck, LucideUser, LucideUsers, LucideWallet,
} from '@lucide/angular';
import { AppConfigService } from '../../core/config/app-config.service';
import { MetaService } from '../../core/meta/meta.service';
import { HlmCard } from '@spartan-ng/helm/card';
import { injectLayoutI18n } from '../../ui/layout/layout.i18n';
import { ProsePageComponent } from '../../ui/layout/prose-page.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';

/** Public contact for concerns, corrections, privacy and removal requests. */
export const ABOUT_CONTACT_EMAIL = 'contact@santhoshbalaji.cloud';
export const ABOUT_MAINTAINER = 'Santhosh Balaji S';
export const ABOUT_UPDATED = '20 December 2026';
/** Public source repository (AGPL-3.0). */
export const ABOUT_SOURCE_URL = 'https://github.com/santhoshbalaji/NammaTN';

/** Tamil for the open-source section, registered by this lazy page only (keeps the initial bundle flat). */
const ABOUT_SOURCE_TA: Readonly<Record<string, string>> = {
  'Open source project': 'திறந்த மூலத் திட்டம்',
  'NammaTN’s source code is public on GitHub under the GNU Affero General Public Licence v3.0 (AGPL-3.0).':
    'நம்ம TN-இன் மூலக் குறியீடு GNU Affero General Public Licence v3.0 (AGPL-3.0) உரிமத்தின் கீழ் GitHub-இல் பொதுவில் உள்ளது.',
  'View the source code on GitHub': 'GitHub-இல் மூலக் குறியீட்டைப் பார்க்கவும்',
  'Contributions are welcome.': 'பங்களிப்புகள் வரவேற்கப்படுகின்றன.',
  'Anyone can read how it works, report a problem or suggest a change. The maintainer reviews every change before it goes live.':
    'இது எவ்வாறு செயல்படுகிறது என்பதை யார் வேண்டுமானாலும் படிக்கலாம், ஒரு குறையைத் தெரிவிக்கலாம் அல்லது ஒரு மாற்றத்தைப் பரிந்துரைக்கலாம். ஒவ்வொரு மாற்றமும் நேரலைக்கு வரும் முன் பராமரிப்பாளர் அதைச் சரிபார்க்கிறார்.',
  'How to contribute': 'எவ்வாறு பங்களிப்பது',
  'Security problems.': 'பாதுகாப்புக் குறைகள்.',
  'Report them privately through GitHub, not in a public issue.':
    'அவற்றைப் பொது issue-ஆகப் பதிவிடாமல், GitHub வழியாகத் தனிப்பட்ட முறையில் தெரிவிக்கவும்.',
  'Report a vulnerability': 'பாதிப்பைத் தெரிவிக்கவும்',
  'Source code is public under the AGPL-3.0 licence.': 'மூலக் குறியீடு AGPL-3.0 உரிமத்தின் கீழ் பொதுவில் உள்ளது.',
};

/**
 * About NammaTN — who builds it, why, how it is funded and how it stays
 * independent. A transparency platform has to be transparent about itself.
 */
@Component({
  selector: 'app-about',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    RouterLink, ProsePageComponent, PageHeaderComponent, NoticeComponent, PanelComponent, HlmCard, LucideArrowUpRight, LucideBookOpen, LucideDatabase, LucideLandmark, LucideMail, LucideMessageSquare,
    LucideScale, LucideShieldCheck, LucideUser, LucideUsers, LucideWallet,
  ],
  template: `
    <ui-prose-page class="about">
      <ui-page-header class="pp-head"
        [eyebrow]="i18n.t('ABOUT NAMMATN')"
        [title]="i18n.t('An independent civic platform for Tamil Nadu')"
        [description]="i18n.t('NammaTN (“Our Tamil Nadu”) helps people report everyday civic problems, see whether they get fixed, and understand how their government works.')" />

      <div class="pp-body">
        <div class="pp-main">
          <section aria-labelledby="about-why">
            <h2 id="about-why">{{ i18n.t('Why NammaTN exists') }}</h2>
            <ul class="points">
              <li><strong>{{ i18n.t('Make civic problems visible.') }}</strong> {{ i18n.t('Anyone can report a problem with its location and photos, and anyone can see it.') }}</li>
              <li><strong>{{ i18n.t('Let citizens verify.') }}</strong> {{ i18n.t('Neighbours confirm reports and confirm fixes, so the record reflects what is actually on the ground.') }}</li>
              <li><strong>{{ i18n.t('Explain the government.') }}</strong> {{ i18n.t('Departments, officers, budgets, schemes and elected representatives, from official sources, in English and Tamil.') }}</li>
              <li><strong>{{ i18n.t('Long-term vision.') }}</strong> {{ i18n.t('Help citizens, communities, organisations and officials work together to solve the problems people report.') }}</li>
            </ul>
          </section>

          <section aria-labelledby="about-who">
            <h2 id="about-who"><svg lucideUser class="h-5 w-5" aria-hidden="true"></svg> {{ i18n.t('Who builds it') }}</h2>
            <p>
              @let who = builtBy();
              {{ who[0] }}<strong>{{ maintainer }}</strong>{{ who[1] }}
              {{ i18n.t('There is no company, team or organisation behind it. Every feature, data import and decision on this site is made by one person.') }}
            </p>
          </section>

          <section aria-labelledby="about-independence">
            <h2 id="about-independence"><svg lucideLandmark class="h-5 w-5" aria-hidden="true"></svg> {{ i18n.t('Independence') }}</h2>
            <ul class="points">
              <li><strong>{{ i18n.t('Not a government website.') }}</strong> {{ i18n.t('NammaTN is not affiliated with, endorsed by or funded by the Government of Tamil Nadu, the Government of India, or any department, officer or public body.') }}</li>
              <li><strong>{{ i18n.t('Not aligned with any political party.') }}</strong> {{ i18n.t('No party or politician funds, directs or reviews what appears here. Information about representatives of every party comes from public records.') }}</li>
              <li><strong>{{ i18n.t('Design is just design.') }}</strong> {{ i18n.t('The crimson-and-slate colours are a visual design choice and do not signal support for any party.') }}</li>
              <li><strong>{{ i18n.t('Reports are not sent anywhere on your behalf.') }}</strong> {{ i18n.t('Unless a report page says otherwise, no department, Minister or MLA has received or acknowledged it through NammaTN.') }}</li>
            </ul>
          </section>

          <section aria-labelledby="about-funding">
            <h2 id="about-funding"><svg lucideWallet class="h-5 w-5" aria-hidden="true"></svg> {{ i18n.t('How it is funded') }}</h2>
            <p>
              {{ i18n.t('NammaTN is self-funded by its developer. It receives no money from the government, any political party or advertisers, shows no ads, and does not sell data.') }}
              {{ i18n.t('If it ever accepts a grant or donation, the source will be disclosed on this page.') }}
            </p>
          </section>

          <section aria-labelledby="about-trust">
            <h2 id="about-trust"><svg lucideScale class="h-5 w-5" aria-hidden="true"></svg> {{ i18n.t('How it stays trustworthy') }}</h2>
            <ul class="points">
              <li><strong>{{ i18n.t('Official sources first.') }}</strong> {{ i18n.t('Government data comes from official websites. Where sources disagree, the official site is treated as correct.') }}</li>
              <li><strong><svg lucideUsers class="h-4 w-4 inline-icon" aria-hidden="true"></svg> {{ i18n.t('Community verification.') }}</strong> {{ i18n.t('Reports and fixes are confirmed or disputed by other citizens, not by NammaTN.') }}</li>
              <li><strong><svg lucideDatabase class="h-4 w-4 inline-icon" aria-hidden="true"></svg> {{ i18n.t('Open data.') }}</strong> {{ i18n.t('Download the platform’s public data:') }} <a routerLink="/open-data">{{ i18n.t('Open data') }}</a></li>
              <li><strong>{{ i18n.t('Corrections.') }}</strong> {{ i18n.t('Mistakes are corrected when they are pointed out. Write in with the page and what is wrong.') }}</li>
              <li><strong>{{ i18n.t('Privacy.') }}</strong> {{ i18n.t('You can browse without an account and report anonymously.') }} <a routerLink="/privacy">{{ i18n.t('Read the Privacy Policy') }}</a></li>
            </ul>
          </section>

          <section aria-labelledby="about-source">
            <h2 id="about-source"><svg lucideBookOpen class="h-5 w-5" aria-hidden="true"></svg> {{ i18n.t('Open source project') }}</h2>
            <p>
              {{ i18n.t('NammaTN’s source code is public on GitHub under the GNU Affero General Public Licence v3.0 (AGPL-3.0).') }}
              <a [href]="sourceUrl" target="_blank" rel="noopener noreferrer">{{ i18n.t('View the source code on GitHub') }}</a>
            </p>
            <ul class="points">
              <li><strong>{{ i18n.t('Contributions are welcome.') }}</strong> {{ i18n.t('Anyone can read how it works, report a problem or suggest a change. The maintainer reviews every change before it goes live.') }} <a [href]="sourceUrl + '/blob/main/CONTRIBUTING.md'" target="_blank" rel="noopener noreferrer">{{ i18n.t('How to contribute') }}</a></li>
              <li><strong>{{ i18n.t('Security problems.') }}</strong> {{ i18n.t('Report them privately through GitHub, not in a public issue.') }} <a [href]="sourceUrl + '/security/advisories/new'" target="_blank" rel="noopener noreferrer">{{ i18n.t('Report a vulnerability') }}</a></li>
            </ul>
          </section>

          <footer class="updated">
            {{ i18n.t('Last updated') }}: {{ updated }} ·
            <a routerLink="/privacy">{{ i18n.t('Privacy') }}</a> ·
            <a routerLink="/terms">{{ i18n.t('Terms') }}</a> ·
            <a routerLink="/disclaimer">{{ i18n.t('Disclaimer') }}</a>
          </footer>
        </div>

        <aside class="pp-rail">
          <ui-panel [level]="2" [title]="i18n.t('At a glance')">
            <ul class="facts" [attr.aria-label]="i18n.t('NammaTN at a glance')">
              <li hlmCard>
                <svg lucideUser class="h-5 w-5" aria-hidden="true"></svg>
                <strong>{{ i18n.t('Built by one person') }}</strong>
                <span>{{ i18n.t('Designed, built and maintained by an independent developer.') }}</span>
              </li>
              <li hlmCard>
                <svg lucideShieldCheck class="h-5 w-5" aria-hidden="true"></svg>
                <strong>{{ i18n.t('Independent') }}</strong>
                <span>{{ i18n.t('Not a government website. Not aligned with any political party.') }}</span>
              </li>
              <li hlmCard>
                <svg lucideWallet class="h-5 w-5" aria-hidden="true"></svg>
                <strong>{{ i18n.t('Self-funded') }}</strong>
                <span>{{ i18n.t('No government, party or advertising money. No data is sold.') }}</span>
              </li>
              <li hlmCard>
                <svg lucideBookOpen class="h-5 w-5" aria-hidden="true"></svg>
                <strong>{{ i18n.t('Open source project') }}</strong>
                <span>{{ i18n.t('Source code is public under the AGPL-3.0 licence.') }}</span>
              </li>
            </ul>
          </ui-panel>
          <ui-panel id="about-contact" [level]="2" [title]="i18n.t('Contact')">
            <div class="contact-grid">
              <a hlmCard class="contact-card" [href]="'mailto:' + email">
                <svg lucideMail class="h-5 w-5" aria-hidden="true"></svg>
                <span>
                  <strong>{{ email }}</strong>
                  <small>{{ i18n.t('Concerns, corrections, privacy and removal requests') }}</small>
                </span>
              </a>
              @if (feedbackEnabled()) {
                <a hlmCard class="contact-card" routerLink="/feedback" [queryParams]="{ from: '/about' }">
                  <svg lucideMessageSquare class="h-5 w-5" aria-hidden="true"></svg>
                  <span>
                    <strong>{{ i18n.t('Share feedback') }} <svg lucideArrowUpRight class="h-3.5 w-3.5" aria-hidden="true"></svg></strong>
                    <small>{{ i18n.t('Suggestions and ideas to improve NammaTN') }}</small>
                  </span>
                </a>
              }
            </div>
            <ui-notice tone="warn" class="note">{{ i18n.t('NammaTN is not an emergency service. In an emergency, dial 112.') }}</ui-notice>
          </ui-panel>
        </aside>
      </div>
    </ui-prose-page>
  `,
  styles: [`
    :host { display: block; }
    .about { color: var(--text-primary); padding-bottom: var(--ds-space-2xl); }
    /* Rail facts: one column of compact cards. */
    .facts { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--ds-space-xs); }
    /* Unlayered: beats the helm card recipe. */
    .facts li {
      display: grid; gap: var(--ds-space-2xs); align-content: start; padding: var(--ds-space-sm) var(--ds-space-md);
      border-radius: var(--ds-radius-lg); box-shadow: var(--ds-shadow-xs);
    }
    .facts svg { color: var(--text-brand); }
    .facts strong { font-size: var(--ds-text-card-title); font-weight: var(--ds-text-card-title-weight); line-height: var(--ds-text-card-title-leading); }
    .facts span { font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    section { display: flex; flex-direction: column; gap: var(--ds-space-sm); }
    h2 {
      display: flex; align-items: center; gap: var(--ds-space-xs); margin: 0;
      font-size: var(--ds-text-section-title); font-weight: var(--ds-text-section-title-weight); line-height: var(--ds-text-section-title-leading);
    }
    h2 svg { color: var(--text-brand); flex: none; }
    p { margin: 0; font-size: var(--ds-text-body); line-height: 1.7; color: var(--text-secondary); }
    p strong, .points strong { color: var(--text-primary); }
    .points { margin: 0; padding: 0; list-style: none; display: grid; gap: var(--ds-space-xs); }
    .points li { position: relative; padding-left: 1.1rem; font-size: var(--ds-text-body); line-height: 1.65; color: var(--text-secondary); }
    .points li::before { content: ''; position: absolute; left: 0; top: 0.68em; width: 0.4rem; height: 0.4rem; border-radius: var(--ds-radius-pill); background: var(--civic); }
    .inline-icon { display: inline-block; vertical-align: -0.15em; margin-right: 0.15rem; color: var(--text-brand); }
    a { color: var(--text-brand); }
    .contact-grid { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--ds-space-xs); }
    .contact-card {
      flex-direction: row; gap: var(--ds-space-sm); align-items: flex-start; padding: var(--ds-space-md);
      border-radius: var(--ds-radius-lg); box-shadow: var(--ds-shadow-xs); color: var(--text-primary); text-decoration: none;
      transition: border-color 0.12s, background-color 0.12s, box-shadow 0.12s;
    }
    .contact-card:hover { border-color: var(--border-strong); background: var(--surface-hover); box-shadow: var(--ds-shadow-md); }
    .contact-card:focus-visible { outline: none; border-color: var(--brand); box-shadow: var(--focus-ring); }
    .contact-card > svg { flex: none; margin-top: 0.1rem; color: var(--text-brand); }
    .contact-card span { display: grid; gap: var(--ds-space-2xs); min-width: 0; }
    .contact-card strong { display: inline-flex; align-items: center; gap: 0.25rem; font-size: var(--ds-text-body); overflow-wrap: anywhere; }
    .contact-card small { font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .updated { padding-top: var(--ds-space-md); border-top: 1px solid var(--border-default); font-size: var(--ds-text-meta); color: var(--text-muted); }
    /* Phones/tablets: the rail sits under the text — facts side by side when there is room. */
    @media (min-width: 640px) and (max-width: 1023.98px) { .facts, .contact-grid { grid-template-columns: repeat(auto-fit, minmax(min(14rem, 100%), 1fr)); } }
    @media (prefers-reduced-motion: reduce) { .contact-card { transition: none; } }
  `],
})
export class AboutComponent implements OnInit {
  readonly i18n = injectLayoutI18n();

  constructor() {
    this.i18n.extend(ABOUT_SOURCE_TA);
  }
  private readonly meta = inject(MetaService);
  private readonly appConfig = inject(AppConfigService);

  readonly email = ABOUT_CONTACT_EMAIL;
  readonly maintainer = ABOUT_MAINTAINER;
  readonly updated = ABOUT_UPDATED;
  readonly sourceUrl = ABOUT_SOURCE_URL;
  readonly feedbackEnabled = computed(() => {
    this.appConfig.config();
    return this.appConfig.featureFlag('productFeedback', false);
  });

  /** "…solely by {name}, an independent developer." split around the name, so Tamil word order works. */
  readonly builtBy = computed<[string, string]>(() => {
    this.i18n.lang();
    const [before, after = ''] = this.i18n.t('NammaTN is designed, built and maintained solely by {name}, an independent developer.').split('{name}');
    return [before, after];
  });

  ngOnInit(): void {
    this.meta.set({
      title: this.i18n.t('About'),
      description: this.i18n.t(
        'NammaTN is an independent, self-funded civic platform for Tamil Nadu, built and maintained solely by Santhosh Balaji S. Not a government website and not aligned with any political party.',
      ),
      url: '/about',
    });
  }
}
