import { ChangeDetectionStrategy, Component, computed, inject, input } from '@angular/core';
import { LucideExternalLink, LucideInfo, LucideMail, LucidePhone } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmPopoverImports } from '@spartan-ng/helm/popover';
import { LiveContactSet } from '../../core/live-contacts/live-contacts.service';
import { SkeletonComponent } from '../../ui/skeleton.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { injectDetailI18n } from '../../ui/detail/detail.i18n';

function hostOf(url: string): string {
  try {
    return new URL(url).host;
  } catch {
    return url;
  }
}

/** Tamil for the ⓘ source popover, kept with the (lazy) component, out of the initial bundle. */
const LIVE_CONTACT_TA: Readonly<Record<string, string>> = {
  'Source of this contact': 'இந்தத் தொடர்பு விவரத்தின் ஆதாரம்',
  'Taken from the official page below. Numbers can change; the official page wins.':
    'கீழே உள்ள அதிகாரப்பூர்வப் பக்கத்திலிருந்து எடுக்கப்பட்டது. எண்கள் மாறக்கூடும்; அதிகாரப்பூர்வப் பக்கமே இறுதியானது.',
};

function formatFetched(at: string | null | undefined, lang: string): string {
  if (!at) return '';
  const d = new Date(at);
  if (isNaN(d.getTime())) return '';
  return new Intl.DateTimeFormat(lang === 'ta' ? 'ta-IN' : 'en-IN', {
    day: 'numeric',
    month: 'short',
    hour: 'numeric',
    minute: '2-digit',
  }).format(d);
}

/**
 * One official's live phone / email (fetched from the government source),
 * looked up by name + designation in a LiveContactSet, with a small ⓘ button
 * whose popover names the official page the details were taken from (and
 * when). Renders nothing when the source lists no contact for them.
 */
@Component({
  selector: 'app-live-contact',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [LucidePhone, LucideMail, LucideInfo, LucideExternalLink, HlmButton, HlmPopoverImports],
  host: { class: 'lc' },
  template: `
    <!-- data-nosnippet: keep officials' numbers out of search-result snippets. -->
    <span class="lc-ns" data-nosnippet>
    @if (contact(); as c) {
      @if (c.phone) {
        <a class="lc-link" [href]="'tel:' + telHref(c.phone)" [attr.aria-label]="i18n.t('Call') + ' ' + c.name">
          <svg lucidePhone class="h-3.5 w-3.5"></svg> {{ c.phone }}
        </a>
      }
      @if (c.email && !phoneOnly()) {
        <a class="lc-link" [href]="'mailto:' + c.email" [attr.aria-label]="i18n.t('Email') + ' ' + c.name">
          <svg lucideMail class="h-3.5 w-3.5"></svg> {{ c.email }}
        </a>
      }
      @if (sourceUrl()) {
        <hlm-popover align="start" sideOffset="6">
          <button hlmBtn variant="ghost" size="icon-xs" hlmPopoverTrigger class="lc-info"
            [attr.aria-label]="i18n.t('Source of this contact')">
            <svg lucideInfo class="h-3.5 w-3.5" aria-hidden="true"></svg>
          </button>
          <hlm-popover-content *hlmPopoverPortal="let ctx" class="lc-pop">
            <p class="lc-pop-title">{{ i18n.t('Source of this contact') }}</p>
            <p class="lc-pop-note">{{ i18n.t('Taken from the official page below. Numbers can change; the official page wins.') }}</p>
            <a class="lc-src" [href]="sourceUrl()" target="_blank" rel="noopener">
              {{ sourceLabel() }} <svg lucideExternalLink class="h-3 w-3" aria-hidden="true"></svg>
            </a>
            @if (fetched()) {
              <p class="lc-pop-note">{{ i18n.t('Fetched') }} {{ fetched() }}</p>
            }
          </hlm-popover-content>
        </hlm-popover>
      }
    }
    </span>
  `,
  styles: [
    `
      :host { display: inline-flex; flex-wrap: wrap; align-items: center; gap: 0.25rem 0.75rem; }
      .lc-ns { display: contents; }
      .lc-link { display: inline-flex; align-items: center; gap: 0.3rem; color: var(--brand); text-decoration: none; font-size: 0.85rem; overflow-wrap: anywhere; }
      .lc-link:hover { text-decoration: underline; }
      .lc-info { color: var(--text-muted); margin-inline-start: -0.4rem; }
      /* Component CSS (not utilities) so the global stylesheet doesn't grow. */
      .lc-pop { width: 16rem; gap: var(--ds-space-2xs); padding: var(--ds-space-sm); }
      .lc-pop-title { font-size: var(--ds-text-label); font-weight: var(--ds-text-label-weight); line-height: var(--ds-text-label-leading); }
      .lc-pop-note { font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-muted); }
      .lc-src { display: inline-flex; align-items: center; gap: 0.3rem; color: var(--brand); font-size: 0.85rem; overflow-wrap: anywhere; }
    `,
  ],
})
export class LiveContactComponent {
  readonly i18n = injectDetailI18n();
  constructor() {
    this.i18n.extend(LIVE_CONTACT_TA);
  }
  readonly set = input<LiveContactSet | null | undefined>(null);
  readonly name = input<string | null | undefined>('');
  readonly designation = input<string | null | undefined>('');
  /** Show only the phone (compact rows). */
  readonly phoneOnly = input(false);
  readonly contact = computed(() => this.set()?.find(this.name(), this.designation()));
  /** The page this contact came from: its own, else the set's. */
  readonly sourceUrl = computed(() => this.contact()?.sourceUrl || this.set()?.sourceUrl() || '');
  readonly sourceLabel = computed(() => {
    const u = this.sourceUrl();
    try {
      const url = new URL(u);
      const path = url.pathname.replace(/\/+$/, '');
      return url.host + (path && path !== '/' ? path : '');
    } catch {
      return u;
    }
  });
  readonly fetched = computed(() => formatFetched(this.set()?.result()?.fetchedAt, this.i18n.lang()));

  telHref(phone: string): string {
    return phone.replace(/[^0-9+]/g, '');
  }
}

/**
 * Provenance for live contacts, as a compact `ui-source-note` — "Fetched
 * 15 Nov, 10:42 · Source: www.tn.gov.in ↗" — or, when the source returned
 * nothing (or this is a link-only surface), "Source: Contact details on the
 * official site ↗". Put it in a `ui-panel`'s `[foot]`.
 */
@Component({
  selector: 'app-live-source',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [SkeletonComponent, SourceNoteComponent],
  host: { class: 'ls' },
  template: `
    @if (mode() === 'loading') {
      <ui-skeleton height="0.75rem" width="12rem" [attr.aria-label]="i18n.t('Loading official contacts…')" />
    } @else if (mode() === 'live') {
      <ui-source-note compact [asOfLabel]="i18n.t('Fetched')" [asOf]="fetched()" [sources]="[{ label: host(), href: url() }]"
        [coverage]="stale() ? i18n.t('last copy — the official site did not respond') : ''" />
    } @else if (url()) {
      <ui-source-note compact [sources]="[{ label: i18n.t('Contact details on the official site'), href: url() }]" />
    }
  `,
  styles: [
    `
      :host { display: block; min-width: 0; }
    `,
  ],
})
export class LiveSourceComponent {
  readonly i18n = injectDetailI18n();
  /** The live set to describe. Omit for a link-only surface. */
  readonly set = input<LiveContactSet | null | undefined>(null);
  /** Official contact page to link to (overrides the set's fallback). */
  readonly href = input<string | null | undefined>(null);

  readonly mode = computed<'loading' | 'live' | 'link'>(() => {
    const s = this.set();
    if (!s) return 'link';
    if (s.status() === 'loading') return 'loading';
    const r = s.result();
    return r && r.fetchedAt && r.contacts.length > 0 ? 'live' : 'link';
  });
  readonly url = computed(() => {
    if (this.mode() === 'live') return this.set()?.sourceUrl() ?? '';
    return this.href() || this.set()?.sourceUrl() || '';
  });
  readonly host = computed(() => hostOf(this.url()));
  readonly stale = computed(() => !!this.set()?.result()?.stale);
  readonly fetched = computed(() => formatFetched(this.set()?.result()?.fetchedAt, this.i18n.lang()));
}
