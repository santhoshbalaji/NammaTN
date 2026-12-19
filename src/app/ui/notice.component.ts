import { ChangeDetectionStrategy, Component, input, booleanAttribute } from '@angular/core';
import { LucideDynamicIcon, type LucideIconInput } from '@lucide/angular';
import { HlmAlert, HlmAlertDescription, HlmAlertTitle } from '@spartan-ng/helm/alert';

export type NoticeTone = 'civic' | 'muted' | 'warn' | 'critical' | 'brand' | 'resolved';

/**
 * `ui-notice` — an informational banner on helm alert, in the /issues look:
 * `civic` (default) is the slate 3px left-bar note on a slate wash; `muted` is
 * the soft hairline box (/issues "No account needed"); `warn` / `critical` use
 * the status-pending / status-critical left bar. Project the (translated) copy.
 *
 *   <ui-notice>{{ i18n.t('NammaTN is an independent civic platform…') }}</ui-notice>
 *   <ui-notice tone="warn" [title]="i18n.t('Data is provisional')">…</ui-notice>
 *
 * `boxed` swaps the left bar for a full hairline box (radius ds-md) in the
 * tone's border colour, with tone-coloured text — the /report banners
 * ("You're not signed in…", the hospital/station context, the resolved
 * constituency). Pages tune spacing without reaching into the pattern via
 * custom properties on the host: `--nt-pad`, `--nt-gap`, `--nt-size`, `--nt-lh`, `--nt-bg`, `--nt-border`.
 *
 *   <ui-notice tone="warn" boxed [icon]="'user-x'">…</ui-notice>
 *
 * Static notes are `role="note"` (helm's `role="alert"` would interrupt
 * screen readers); set `live` for a polite `role="status"` region when the
 * notice appears in response to an action. For errors with retry, use
 * `ui-async` / `ui-alert`.
 *
 * A call to action goes in the `[actions]` slot — rendered beside the copy
 * (wrapping under it on narrow notes), outside helm's alert description, which
 * underlines and recolours every link inside it:
 *
 *   <ui-notice tone="brand" [title]="i18n.t('Set your area')">
 *     {{ i18n.t('See the issues near you.') }}
 *     <a actions hlmBtn size="sm" routerLink="/profile">{{ i18n.t('Set area') }}</a>
 *   </ui-notice>
 */
@Component({
  selector: 'ui-notice',
  imports: [HlmAlert, HlmAlertTitle, HlmAlertDescription, LucideDynamicIcon],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <div hlmAlert class="ui-nt" [attr.data-tone]="tone()" [attr.data-boxed]="boxed() || null" [attr.role]="live() ? 'status' : 'note'">
      @if (icon()) { <svg [lucideIcon]="icon()!" class="ui-nt-icon" aria-hidden="true"></svg> }
      <div class="ui-nt-body">
        @if (title()) { <div hlmAlertTitle class="ui-nt-title">{{ title() }}</div> }
        <div hlmAlertDescription class="ui-nt-text"><ng-content /></div>
      </div>
      <div class="ui-nt-actions"><ng-content select="[actions]" /></div>
    </div>
  `,
  styles: [`
    :host { display: block; }
    /* Unlayered: beats the helm alert grid/radius/border utilities. */
    .ui-nt {
      display: flex; align-items: flex-start; gap: var(--nt-gap, var(--ds-space-xs)); width: 100%;
      padding: var(--nt-pad, 0.62rem 0.75rem); border: 0; border-left: 3px solid var(--civic); border-radius: 0;
      background: var(--nt-bg, var(--civic-soft)); color: var(--text-secondary);
      font-size: var(--nt-size, var(--ds-text-meta)); line-height: var(--nt-lh, 1.45);
    }
    .ui-nt[data-tone='muted'] {
      border: 1px solid var(--border-default); border-radius: var(--ds-radius-md);
      background: var(--nt-bg, var(--surface-muted)); font-size: var(--nt-size, var(--ds-text-label)); font-weight: 400; line-height: var(--nt-lh, var(--ds-text-label-leading)); padding: var(--nt-pad, 0.5rem 0.85rem);
    }
    .ui-nt[data-tone='warn']     { border-left-color: var(--status-pending-fg);  background: var(--nt-bg, var(--status-pending-bg)); }
    .ui-nt[data-tone='critical'] { border-left-color: var(--status-critical-fg); background: var(--nt-bg, var(--status-critical-bg)); }
    .ui-nt[data-tone='brand']    { border-left-color: var(--brand);              background: var(--nt-bg, var(--brand-soft)); }
    .ui-nt[data-tone='resolved'] { border-left-color: var(--status-resolved-fg); background: var(--nt-bg, var(--status-resolved-bg)); }
    /* Boxed: full hairline in the tone's border colour; tone-coloured text + icon. */
    .ui-nt[data-boxed] { border: 1px solid var(--nt-border, var(--civic-tint)); border-radius: var(--ds-radius-md); }
    .ui-nt[data-boxed][data-tone='muted']    { border-color: var(--nt-border, var(--border-default)); color: var(--text-primary); }
    .ui-nt[data-boxed][data-tone='warn']     { border-color: var(--nt-border, var(--status-pending-border));  color: var(--status-pending-fg); }
    .ui-nt[data-boxed][data-tone='critical'] { border-color: var(--nt-border, var(--status-critical-border)); color: var(--status-critical-fg); }
    .ui-nt[data-boxed][data-tone='brand']    { border-color: var(--nt-border, var(--border-brand));           color: var(--brand); }
    .ui-nt[data-boxed][data-tone='resolved'] { border-color: var(--nt-border, var(--status-resolved-border)); color: var(--status-resolved-fg); }
    .ui-nt[data-boxed]:not([data-tone='civic']):not([data-tone='muted']) .ui-nt-icon { color: inherit; }
    .ui-nt[data-boxed][data-tone='muted'] .ui-nt-icon { color: var(--brand); }
    .ui-nt-icon { width: 1rem; height: 1rem; flex-shrink: 0; margin-top: 0.05rem; color: var(--text-civic); }
    .ui-nt[data-tone='warn'] .ui-nt-icon     { color: var(--status-pending-fg); }
    .ui-nt[data-tone='critical'] .ui-nt-icon { color: var(--status-critical-fg); }
    .ui-nt-body { min-width: 0; flex: 1; }
    .ui-nt-title { font-weight: 700; color: var(--text-primary); margin-bottom: 0.1rem; line-clamp: none; min-height: 0; }
    .ui-nt-text { color: inherit; font-size: inherit; line-height: inherit; display: block; text-wrap: wrap; }
    .ui-nt-text ::ng-deep a { color: var(--text-brand); font-weight: 600; text-decoration: none; }
    .ui-nt-text ::ng-deep a:hover { text-decoration: underline; }
    /* [actions]: a CTA beside the copy; wraps under it when the note is narrow. */
    .ui-nt-actions { display: flex; align-items: center; gap: var(--ds-space-xs); flex-wrap: wrap; flex-shrink: 0; max-width: 100%; align-self: center; }
    .ui-nt-actions:empty { display: none; }
    .ui-nt:has(.ui-nt-actions:not(:empty)) { flex-wrap: wrap; }
    .ui-nt:has(.ui-nt-actions:not(:empty)) .ui-nt-body { flex: 1 1 16rem; }
  `],
})
export class NoticeComponent {
  readonly tone = input<NoticeTone>('civic');
  readonly title = input('');
  readonly icon = input<LucideIconInput | null>(null);
  /** Announce politely (role="status") — for notices that appear after an action. */
  readonly live = input(false, { transform: booleanAttribute });
  /** Full hairline box (tone border colour) instead of the left bar. */
  readonly boxed = input(false, { transform: booleanAttribute });
}
