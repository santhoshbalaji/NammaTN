import { ChangeDetectionStrategy, Component, booleanAttribute, computed, input } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideArrowUpRight, LucideDatabase } from '@lucide/angular';
import { injectDashboardI18n } from './dashboard.i18n';

export interface SourceLink {
  /** Translated link text, e.g. "Citizen Budget". */
  label: string;
  /** External URL (opens in a new tab). */
  href?: string | null;
  /** In-app router link instead of `href`. */
  link?: string | readonly unknown[] | null;
  queryParams?: Record<string, unknown> | null;
}

/**
 * `ui-source-note` — the one place a dashboard says *where its numbers come
 * from*: "As of 12 Nov 2026 · Sources: Citizen Budget ↗, Final RBE speech ↗",
 * then a coverage caveat (`coverage` or projected copy) on the next line.
 * Replaces the legend chips, "as of" lines and grey note boxes pages used to
 * hand-roll.
 *
 *   <ui-source-note meta [asOf]="d.kpis.asOf" [sources]="[{ label: 'CEA', href: url }]"
 *     [coverage]="i18n.t('Covers stations above 25 MW.')" />
 *
 * - Page level: in the `ui-page-header` `[meta]` slot (under the description).
 * - Panel level: `compact` in the panel's `[foot]` slot (no icon).
 * `asOf` takes a Date / ISO date (formatted "12 Nov 2026" in the UI
 * language) or a ready label ("RBE 2026-27"). Sources with no URL show as
 * plain text. Project extra copy (e.g. a `ui-chart-legend` of figure types)
 * after the caveat.
 */
@Component({
  selector: 'ui-source-note',
  imports: [RouterLink, LucideDatabase, LucideArrowUpRight],
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { role: 'note', '[class.ui-sn--compact]': 'compact()' },
  template: `
    @if (!compact()) { <svg lucideDatabase class="ui-sn-icon" aria-hidden="true"></svg> }
    <div class="ui-sn-body">
      @if (asOfText() || sources().length) {
        <p class="ui-sn-line">
          @if (asOfText()) { <span class="ui-sn-part">{{ asOfLabel() || i18n.t('As of') }} <strong>{{ asOfText() }}</strong></span> }
          @if (sources().length) {
            <span class="ui-sn-part">{{ sources().length > 1 ? i18n.t('Sources') : i18n.t('Source') }}:
              @for (s of sources(); track s.label; let last = $last) {
                @if (s.href) {
                  <a class="ui-sn-link" [href]="s.href" target="_blank" rel="noopener">{{ s.label }}<svg lucideArrowUpRight class="ui-sn-ext" aria-hidden="true"></svg><span class="sr-only"> ({{ i18n.t('opens in a new tab') }})</span></a>
                } @else if (s.link) {
                  <a class="ui-sn-link" [routerLink]="s.link" [queryParams]="s.queryParams ?? null">{{ s.label }}</a>
                } @else {
                  <span>{{ s.label }}</span>
                }@if (!last) {<span aria-hidden="true">, </span>}
              }
            </span>
          }
        </p>
      }
      @if (coverage()) { <p class="ui-sn-caveat">{{ coverage() }}</p> }
      <ng-content />
    </div>
  `,
  styles: [`
    :host {
      display: flex; align-items: flex-start; gap: var(--ds-space-xs); min-width: 0; max-width: 72ch;
      font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary);
    }
    :host(.ui-sn--compact) { max-width: none; }
    .ui-sn-icon { width: 0.95rem; height: 0.95rem; flex-shrink: 0; margin-top: 0.12rem; color: var(--text-muted); }
    .ui-sn-body { display: flex; flex-direction: column; gap: 0.15rem; min-width: 0; }
    /* Inline text (not flex): a wrapped line never starts with the separator. */
    .ui-sn-line { margin: 0; }
    .ui-sn-part + .ui-sn-part::before { content: ' · '; color: var(--text-muted); }
    .ui-sn-line strong { color: var(--text-primary); font-weight: 600; }
    .ui-sn-link { color: var(--text-brand); font-weight: 600; text-decoration: none; overflow-wrap: anywhere; }
    .ui-sn-link:hover { text-decoration: underline; }
    .ui-sn-link:focus-visible { outline: none; border-radius: var(--ds-radius-sm); box-shadow: var(--focus-ring); }
    .ui-sn-ext { display: inline; width: 0.75rem; height: 0.75rem; margin-left: 0.1rem; vertical-align: -0.05rem; }
    .ui-sn-caveat { margin: 0; color: var(--text-muted); }
  `],
})
export class SourceNoteComponent {
  protected readonly i18n = injectDashboardI18n();

  /** Date / ISO date string, or a ready label ("RBE 2026-27"). */
  readonly asOf = input<string | Date | null | undefined>(null);
  /** Overrides the "As of" prefix (translated), e.g. "Grid figures as of". */
  readonly asOfLabel = input('');
  readonly sources = input<readonly SourceLink[]>([]);
  /** One-line coverage caveat (translated). */
  readonly coverage = input('');
  /** Panel-foot variant: no icon, full width. */
  readonly compact = input(false, { transform: booleanAttribute });

  protected readonly asOfText = computed(() => formatAsOf(this.asOf(), this.i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN'));
}

/** "2026-11-12" / Date → "12 Nov 2026"; any other string passes through. */
export function formatAsOf(v: string | Date | null | undefined, locale = 'en-IN'): string {
  if (!v) return '';
  const iso = typeof v === 'string' && /^\d{4}-\d{2}-\d{2}(T|$)/.test(v);
  if (!(v instanceof Date) && !iso) return String(v);
  const d = v instanceof Date ? v : new Date(v);
  if (Number.isNaN(d.getTime())) return String(v);
  return new Intl.DateTimeFormat(locale, { day: 'numeric', month: 'short', year: 'numeric' }).format(d);
}
