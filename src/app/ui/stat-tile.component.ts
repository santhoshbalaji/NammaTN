import { ChangeDetectionStrategy, Component, computed, input, model, output, viewChild, booleanAttribute } from '@angular/core';
import { NgTemplateOutlet } from '@angular/common';
import { RouterLink } from '@angular/router';
import { LucideDynamicIcon, LucideMinus, LucideTrendingDown, LucideTrendingUp, type LucideIconInput } from '@lucide/angular';
import { BrnToggle } from '@spartan-ng/brain/toggle';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmSkeleton } from '@spartan-ng/helm/skeleton';
import { HlmToggle } from '@spartan-ng/helm/toggle';

export type StatTone = 'default' | 'brand' | 'reported' | 'verified' | 'pending' | 'resolved' | 'disputed' | 'critical' | 'fix';

/** Optional trend line: `up` reads good (resolved green), `down` bad, unless `invert`. */
export interface StatTrend {
  direction: 'up' | 'down' | 'flat';
  /** Translated, e.g. "+12% this week". */
  text: string;
  /** Flip the colour meaning (e.g. pending going *down* is good). */
  invert?: boolean;
}

/**
 * `ui-stat-tile` — the /issues KPI tile: number over label, number coloured by
 * a status tone, hairline card at radius ds-md. With `selectable` it becomes a
 * pressed-state filter button (helm toggle: `aria-pressed`, neutral hover,
 * crimson control-selected when on) — the /issues status-filter row.
 *
 *   <ui-stat-tile [value]="94" [label]="i18n.t('Unverified')" tone="pending"
 *                 selectable [(selected)]="onlyUnverified" />
 *
 * Controlled filters (the /issues row: clicking the active tile may keep it
 * on, e.g. "Total"): add `controlled`, bind `[selected]` one-way and handle
 * `(press)` — the tile never flips itself; it shows whatever `selected` says.
 *
 *   <ui-stat-tile [value]="s.total" [label]="i18n.t('Total')" selectable controlled
 *                 [selected]="status === ''" (press)="setStatus('')" />
 *
 * `icon` puts a small icon before the number (tinted with the tone).
 * `href` makes the tile a link (helpline tiles: `href="tel:100"`).
 * `link` (+ `queryParams`) makes it an in-app router link (the signed-in home
 * snapshot: "Reported by you" → `/issues?mine=true`).
 * A projected `[value]` element replaces the number text (leave `value`
 * unset) — e.g. an animated count-up: `<b value [appCountUp]="n">—</b>`.
 * `unavailable` (or a value of "—") marks a figure that is not published:
 * "Not reported" / "—" render in muted body-size text instead of a big
 * coloured number, and `tone` is ignored (dashboard KPI rule).
 * `hint` adds a muted one-line explanation under the label (public-record KPIs).
 * `loading` swaps the content for a skeleton of the same height (no CLS).
 * `wrap` lets the label wrap — for tiles in a fixed grid (district profiles,
 * public-record KPIs) where a long or Tamil label would otherwise overflow the
 * tile; the content then top-aligns so numbers line up across the row. A long
 * text value (e.g. "Not reported" in Tamil) wraps too instead of clipping.
 * Lay tiles out in a flex row (`flex gap-ds-xs overflow-x-auto`); each tile
 * grows (`flex: 1 0 auto`).
 */
@Component({
  selector: 'ui-stat-tile',
  imports: [NgTemplateOutlet, RouterLink, HlmCard, HlmToggle, HlmSkeleton, LucideDynamicIcon, LucideTrendingUp, LucideTrendingDown, LucideMinus],
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { '[class.ui-st--wrap]': 'wrap()' },
  template: `
    <ng-template #body>
      @if (loading()) {
        <span hlmSkeleton class="ui-st-skel"></span>
        <span hlmSkeleton class="ui-st-skel ui-st-skel--sm"></span>
      } @else {
        <span class="ui-st-num" [attr.data-tone]="isUnavailable() ? null : tone()" [attr.data-unavailable]="isUnavailable() || null">@if (icon()) { <svg [lucideIcon]="icon()!" class="ui-st-icon" aria-hidden="true"></svg> }{{ value() }}<ng-content select="[value]" /></span>
        <span class="ui-st-lbl">{{ label() }}</span>
        @if (hint()) { <span class="ui-st-hint">{{ hint() }}</span> }
        @if (trend(); as t) {
          <span class="ui-st-trend" [attr.data-good]="trendGood()">
            @switch (t.direction) {
              @case ('up') { <svg lucideTrendingUp class="h-3 w-3" aria-hidden="true"></svg> }
              @case ('down') { <svg lucideTrendingDown class="h-3 w-3" aria-hidden="true"></svg> }
              @default { <svg lucideMinus class="h-3 w-3" aria-hidden="true"></svg> }
            }
            {{ t.text }}
          </span>
        }
      }
    </ng-template>
    @if (selectable()) {
      <button hlmToggle type="button" class="ui-st ui-st--btn"
        [state]="selected() ? 'on' : 'off'" (stateChange)="onState($event)"
        [disabled]="loading()">
        <ng-container [ngTemplateOutlet]="body" />
      </button>
    } @else if (link()) {
      <a hlmCard class="ui-st ui-st--btn ui-st--link" [routerLink]="link()" [queryParams]="queryParams()" [attr.aria-label]="ariaLabel() || null">
        <ng-container [ngTemplateOutlet]="body" />
      </a>
    } @else if (href()) {
      <a hlmCard class="ui-st ui-st--btn ui-st--link" [href]="href()" [attr.aria-label]="ariaLabel() || null">
        <ng-container [ngTemplateOutlet]="body" />
      </a>
    } @else {
      <div hlmCard class="ui-st"><ng-container [ngTemplateOutlet]="body" /></div>
    }
  `,
  styles: [`
    :host { display: flex; flex: 1 0 auto; min-width: 4.6rem; }
    /* Component CSS is unlayered, so it beats the helm card/toggle utilities. */
    .ui-st {
      display: flex; flex-direction: column; align-items: flex-start; justify-content: center;
      gap: 0.1rem; width: 100%; min-height: 3.1rem; height: auto; margin: 0;
      padding: 0.5rem 0.7rem; text-align: left; font: inherit; white-space: normal;
      background: var(--surface-card); border: 1px solid var(--border-default);
      border-radius: var(--ds-radius-md); box-shadow: none;
    }
    .ui-st--btn { cursor: pointer; transition: border-color 0.12s, box-shadow 0.12s, background 0.12s; }
    .ui-st--btn:hover { border-color: var(--border-strong); background: var(--surface-hover); box-shadow: var(--ds-shadow-xs); }
    .ui-st--btn[data-state='on'] { border-color: var(--brand); background: var(--control-selected); box-shadow: var(--ds-shadow-xs); }
    .ui-st--link { text-decoration: none; color: inherit; }
    .ui-st--btn:focus-visible { outline: none; border-color: var(--brand); box-shadow: var(--focus-ring); }
    .ui-st-num {
      font-size: var(--ds-text-stat); font-weight: var(--ds-text-stat-weight); line-height: var(--ds-text-stat-leading);
      color: var(--text-primary); display: inline-flex; align-items: center; gap: var(--ds-space-2xs);
    }
    .ui-st-icon { width: 1rem; height: 1rem; flex-shrink: 0; }
    /* unavailable ("Not reported", "—"): muted label-size text on the number's
       line box, so it never reads as a big coloured figure and rows still align. */
    .ui-st-num[data-unavailable] {
      font-size: var(--ds-text-body); font-weight: 600; color: var(--text-muted);
      min-height: calc(var(--ds-text-stat) * var(--ds-text-stat-leading)); line-height: 1.2;
    }
    .ui-st-num[data-tone='brand']    { color: var(--brand); }
    .ui-st-num[data-tone='reported'] { color: var(--status-reported-fg); }
    .ui-st-num[data-tone='verified'] { color: var(--status-verified-fg); }
    .ui-st-num[data-tone='pending']  { color: var(--status-pending-fg); }
    .ui-st-num[data-tone='resolved'] { color: var(--status-resolved-fg); }
    .ui-st-num[data-tone='disputed'] { color: var(--status-disputed-fg); }
    .ui-st-num[data-tone='critical'] { color: var(--status-critical-fg); }
    .ui-st-num[data-tone='fix']      { color: var(--earth-plum); }
    .ui-st-lbl { font-size: var(--ds-text-micro); font-weight: 400; color: var(--text-secondary); white-space: nowrap; }
    /* wrap: long (e.g. Tamil) labels in a fixed grid wrap instead of overflowing. */
    :host(.ui-st--wrap) { min-width: 0; }
    :host(.ui-st--wrap) .ui-st-lbl { white-space: normal; overflow-wrap: anywhere; }
    /* …and a long text value ("Not reported" in Tamil) wraps instead of clipping. */
    :host(.ui-st--wrap) .ui-st-num { max-width: 100%; flex-wrap: wrap; overflow-wrap: anywhere; }
    /* …and in a grid of mixed-length labels/hints every number stays on the top line. */
    :host(.ui-st--wrap) .ui-st { justify-content: flex-start; }
    /* Nudged toward the primary ink on the selected (control-selected) wash so
       the label keeps AA there — darker in light mode, lighter in dark. */
    .ui-st--btn[data-state='on'] .ui-st-lbl { color: color-mix(in srgb, var(--text-secondary), var(--text-primary) 35%); }
    .ui-st-hint { font-size: var(--ds-text-micro); font-weight: 400; line-height: 1.3; color: var(--text-muted); white-space: normal; overflow-wrap: anywhere; }
    .ui-st-trend { display: inline-flex; align-items: center; gap: 0.2rem; font-size: var(--ds-text-micro); font-weight: 600; color: var(--text-muted); }
    .ui-st-trend[data-good='true']  { color: var(--status-resolved-fg); }
    .ui-st-trend[data-good='false'] { color: var(--status-critical-fg); }
    .ui-st-skel { display: block; width: 2.4rem; height: 1.2rem; border-radius: var(--ds-radius-sm); background: var(--surface-muted); }
    .ui-st-skel--sm { width: 3.6rem; height: 0.7rem; }
  `],
})
export class StatTileComponent {
  readonly value = input<string | number | null>(null);
  readonly label = input('');
  readonly tone = input<StatTone>('default');
  /** The figure is not published ("Not reported"): muted text, no tone. A value of "—" implies it. */
  readonly unavailable = input(false, { transform: booleanAttribute });
  protected readonly isUnavailable = computed(() => {
    const v = this.value();
    return this.unavailable() || v === '—' || v === '–';
  });
  /** Optional muted explanation under the label, e.g. "published on NammaTN" (translated). */
  readonly hint = input('');
  readonly trend = input<StatTrend | null>(null);
  /** Render as a pressed-state filter button. */
  readonly selectable = input(false, { transform: booleanAttribute });
  /** Two-way pressed state (selectable tiles only). */
  readonly selected = model(false);
  readonly loading = input(false, { transform: booleanAttribute });
  /** Let the label wrap (tiles laid out in a fixed grid — long / Tamil labels). */
  readonly wrap = input(false, { transform: booleanAttribute });
  /** Render the tile as a link (e.g. `tel:100` on a helpline tile) — neutral hover, focus ring. */
  readonly href = input<string | null>(null);
  /** In-app router link (array or string) — the tile becomes an `<a routerLink>`. */
  readonly link = input<string | readonly unknown[] | null>(null);
  /** Query params for `link`. */
  readonly queryParams = input<Record<string, unknown> | null>(null);
  /** Accessible name for a linked tile (defaults to its text). */
  readonly ariaLabel = input('');
  /** Small icon before the number. */
  readonly icon = input<LucideIconInput | null>(null);
  /** Controlled mode: never flip on click — emit `press` and let `selected` decide. */
  readonly controlled = input(false, { transform: booleanAttribute });
  /** Emits on every click of a selectable tile (both modes). */
  readonly press = output<void>();

  private readonly toggle = viewChild(BrnToggle);

  private reverting = false;

  protected onState(state: 'on' | 'off'): void {
    if (this.reverting) return;
    if (this.controlled()) {
      // Undo brain's self-flip (model.set re-emits stateChange — hence the
      // guard); the host re-binds `selected` if its state really changes.
      this.reverting = true;
      this.toggle()?.state.set(this.selected() ? 'on' : 'off');
      this.reverting = false;
    } else {
      this.selected.set(state === 'on');
    }
    this.press.emit();
  }

  /** null = neutral (flat), true = good, false = bad. */
  protected readonly trendGood = computed(() => {
    const t = this.trend();
    if (!t || t.direction === 'flat') return null;
    const up = t.direction === 'up';
    return t.invert ? !up : up;
  });
}
