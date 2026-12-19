import { ChangeDetectionStrategy, Component, booleanAttribute, input } from '@angular/core';
import { HlmCard } from '@spartan-ng/helm/card';

let nextId = 0;

/**
 * `ui-panel` — a titled section of a dashboard view, in the /issues look: a
 * helm card (hairline, radius ds-lg, shadow ds-xs, md/lg padding) with a
 * heading row (card-title type, optional muted count, right-aligned actions),
 * an optional one-line description, then the projected content. The section
 * is labelled by its heading.
 *
 *   <ui-panel [title]="i18n.t('By category')" [count]="rows().length">
 *     <button actions hlmBtn variant="outline" size="sm">…</button>
 *     <app-bar-list [rows]="rows()" />
 *   </ui-panel>
 *
 * `[foot]` takes the panel's `ui-source-note compact` (sources / as-of /
 * caveat) under a hairline at the bottom. A `ui-data-table` projected into a
 * panel loses its own frame — dashboard tables always sit inside a panel.
 *
 * `plain` drops the card chrome (no border/background/padding) — for a section
 * whose content brings its own frame, e.g. a `ui-data-table` or a list of
 * `ui-list-card`s. `level` is the heading element (default 3: inside a staff
 * portal the shell owns the `<h1>` and the view's `ui-page-header` is an
 * `<h2>`).
 */
@Component({
  selector: 'ui-panel',
  imports: [HlmCard],
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { '[class.ui-pn--plain]': 'plain()' },
  template: `
    <section hlmCard class="ui-pn" [attr.aria-labelledby]="title() ? headId : null">
      @if (title()) {
        <div class="ui-pn-head">
          <div class="ui-pn-titles">
            @switch (level()) {
              @case (2) { <h2 class="ui-pn-title" [id]="headId">{{ title() }}@if (count() !== null) { <span class="ui-pn-count">({{ count() }})</span> }</h2> }
              @case (4) { <h4 class="ui-pn-title" [id]="headId">{{ title() }}@if (count() !== null) { <span class="ui-pn-count">({{ count() }})</span> }</h4> }
              @default { <h3 class="ui-pn-title" [id]="headId">{{ title() }}@if (count() !== null) { <span class="ui-pn-count">({{ count() }})</span> }</h3> }
            }
            @if (description()) { <p class="ui-pn-desc">{{ description() }}</p> }
          </div>
          <div class="ui-pn-actions"><ng-content select="[actions]" /></div>
        </div>
      }
      <ng-content />
      <div class="ui-pn-foot"><ng-content select="[foot]" /></div>
    </section>
  `,
  styles: [`
    :host { display: block; min-width: 0; }
    /* Unlayered: beats the helm card recipe. */
    .ui-pn {
      display: flex; flex-direction: column; gap: var(--ds-space-sm); min-width: 0; height: 100%;
      padding: var(--ds-space-md) var(--ds-space-lg); border-radius: var(--ds-radius-lg);
      box-shadow: var(--ds-shadow-xs); overflow: visible;
    }
    @media (max-width: 560px) { .ui-pn { padding: var(--ds-space-md); } }
    :host(.ui-pn--plain) .ui-pn { padding: 0; border: 0; background: none; box-shadow: none; border-radius: 0; }
    .ui-pn-head { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: var(--ds-space-xs) var(--ds-space-sm); }
    .ui-pn-titles { min-width: 0; }
    .ui-pn-title {
      margin: 0; font-size: var(--ds-text-card-title); font-weight: var(--ds-text-card-title-weight);
      line-height: var(--ds-text-card-title-leading); color: var(--text-primary);
    }
    .ui-pn-count { margin-left: 0.3em; color: var(--text-muted); font-weight: 500; }
    .ui-pn-desc { margin: 0.15rem 0 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .ui-pn-actions { display: flex; align-items: center; gap: var(--ds-space-xs); flex-wrap: wrap; }
    .ui-pn-actions:empty { display: none; }
    /* [foot]: the panel's ui-source-note (as-of · sources · caveat). */
    .ui-pn-foot { margin-top: auto; padding-top: var(--ds-space-xs); border-top: 1px solid var(--border-soft); }
    .ui-pn-foot:empty { display: none; }
    /* A ui-data-table inside a panel drops its own frame (one frame per table). */
    .ui-pn > ::ng-deep ui-data-table .ui-dt-wrap { border: 0; border-radius: 0; box-shadow: none; background: none; }
  `],
})
export class PanelComponent {
  readonly title = input('');
  readonly description = input('');
  readonly count = input<number | string | null>(null);
  readonly level = input<2 | 3 | 4>(3);
  readonly plain = input(false, { transform: booleanAttribute });
  protected readonly headId = `ui-pn-${nextId++}`;
}
