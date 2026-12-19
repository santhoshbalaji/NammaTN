import { ChangeDetectionStrategy, Component, booleanAttribute, input } from '@angular/core';

/**
 * `ui-page-header` — the /issues page head: title 1.25rem/700, an optional
 * crimson Tamil tagline under it, an optional uppercase eyebrow above it, and
 * right-aligned actions; a hairline underneath. Pass translated strings.
 *
 *   <ui-page-header
 *     [eyebrow]="i18n.t('Government')"
 *     [title]="i18n.t('Citizen issues')"
 *     subtitle="குரல் கொடுங்கள் · ஊரை மாற்றுங்கள்">
 *     <ui-button actions>{{ i18n.t('Report an issue') }}</ui-button>
 *   </ui-page-header>
 *
 * `subtitleLang` (default `ta`) sets `lang` on the tagline so screen readers
 * and the Tamil font stack treat it as Tamil; pass `null` for an English
 * secondary line. `level` picks the heading element (`<h1>` by default — the page title).
 * `description` adds a short lead paragraph (replaces the old editorial hero
 * sub-copy); a `[meta]` slot under it takes a badge row (e.g. party · seat).
 */
@Component({
  selector: 'ui-page-header',
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { '[class.ui-ph--flush]': '!bordered()' },
  template: `
    <div class="ui-ph-text">
      @if (eyebrow()) { <p class="ui-ph-eyebrow">{{ eyebrow() }}</p> }
      @switch (level()) {
        @case (2) { <h2 class="ui-ph-title">{{ title() }}</h2> }
        @case (3) { <h3 class="ui-ph-title">{{ title() }}</h3> }
        @default { <h1 class="ui-ph-title">{{ title() }}</h1> }
      }
      @if (subtitle()) {
        <p class="ui-ph-sub" [attr.lang]="subtitleLang()" [class.ui-ph-sub--ta]="subtitleLang() === 'ta'">{{ subtitle() }}</p>
      }
      @if (description()) { <p class="ui-ph-desc">{{ description() }}</p> }
      <ng-content select="[meta]" />
    </div>
    <div class="ui-ph-actions"><ng-content select="[actions]" /></div>
  `,
  styles: [`
    :host {
      display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap;
      gap: var(--ds-space-md); padding: var(--ds-space-md) var(--ds-space-lg);
      border-bottom: 1px solid var(--border-default);
    }
    :host(.ui-ph--flush) { border-bottom: 0; }
    .ui-ph-text { min-width: 0; }
    .ui-ph-eyebrow {
      margin: 0 0 var(--ds-space-2xs); font-size: var(--ds-text-micro); font-weight: 700;
      letter-spacing: 0.08em; text-transform: uppercase; color: var(--text-brand);
    }
    .ui-ph-title {
      margin: 0; font-size: var(--ds-text-page-title); font-weight: var(--ds-text-page-title-weight);
      line-height: var(--ds-text-page-title-leading); color: var(--text-primary);
    }
    .ui-ph-sub {
      margin: 0.15rem 0 0; font-size: var(--ds-text-tagline); font-weight: var(--ds-text-tagline-weight);
      line-height: var(--ds-text-tagline-leading); color: var(--text-secondary);
    }
    .ui-ph-desc {
      margin: var(--ds-space-2xs) 0 0; max-width: 68ch; font-size: var(--ds-text-body);
      line-height: var(--ds-text-body-leading); color: var(--text-secondary);
    }
    .ui-ph-sub--ta { font-family: var(--font-tamil); color: var(--text-brand); letter-spacing: 0.02em; }
    .ui-ph-actions { display: flex; align-items: center; gap: var(--ds-space-xs); flex-wrap: wrap; }
    .ui-ph-actions:empty { display: none; }
  `],
})
export class PageHeaderComponent {
  readonly title = input.required<string>();
  readonly subtitle = input('');
  readonly subtitleLang = input<string | null>('ta');
  readonly eyebrow = input('');
  /** Optional one-paragraph lead under the title/tagline (body size, secondary ink). */
  readonly description = input('');
  readonly level = input<1 | 2 | 3>(1);
  /** Hairline under the header (the /issues look). */
  readonly bordered = input(true, { transform: booleanAttribute });
}
