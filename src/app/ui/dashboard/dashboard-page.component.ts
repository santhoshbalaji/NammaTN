import { ChangeDetectionStrategy, Component, ViewEncapsulation, booleanAttribute, input } from '@angular/core';

/**
 * `ui-dashboard-page` — the /issues header and spacing for dashboard pages
 * (/budget and its tabs, /announcements, /energy, /roads, /industries,
 * /workforce, /explore, /open-data). Slot classes, in page order:
 *
 *   <ui-dashboard-page>
 *     <ui-page-header class="db-head" [title]=… [subtitle]=… [description]=…>   1 header — NO eyebrow
 *       <ui-source-note meta … />                                           2 source note (as-of · sources · coverage)
 *       <label actions class="db-context">FY <select hlmSelect>…</select></label>   actions, in this order:
 *       <a actions hlmBtn variant="outline" size="sm" class="db-link">…</a>         context selects → secondary
 *       <a actions hlmBtn size="sm" class="db-primary">Report …</a>                 links → one primary button
 *     </ui-page-header>
 *     <ui-tab-nav class="db-tabs" … />                                       3 link tabs (optional)
 *     <ui-notice class="db-notice" … />                                      4 warnings (optional)
 *     <div class="db-kpis">…ui-stat-tile wrap…</div>                         5 KPI strip
 *     <div class="db-grid">…ui-panel…</div>                                  6 panels (2-up) or
 *     <ui-panel [level]="2">…</ui-panel>                                       a full-width panel
 *     <nav class="db-related">…</nav>                                        7 related pages (optional)
 *   </ui-dashboard-page>
 *
 * Tab pages rendered in a hub's outlet wrap their content in `.db-body`; a
 * tab never has a header of its own — an optional `<p class="db-lead">`
 * (bold lead-in + one sentence) introduces it, then panels at level 2.
 *
 * Rules (also on /design-system and docs/design-system/dashboard-pages):
 * - Header: no eyebrow on any dashboard page — what an eyebrow used to say
 *   ("official estimates · source-linked") is the source note's job. Title,
 *   the Tamil tagline (hidden in Tamil), one description paragraph. The
 *   hairline under the header is dropped when tabs follow (the tab bar's
 *   hairline replaces it).
 * - Header actions, in this order (enforced by `order`): `.db-context`
 *   labelled selects (financial year, district) · `.db-link` secondary
 *   outline buttons (at most two) · one `.db-primary` "Report …" button.
 *   Anything else ("Leadership & officers", "Budget & allocations") is a
 *   related page and goes in `.db-related` at the end of the page.
 * - Source / as-of / coverage: one `ui-source-note` in the header's `[meta]`
 *   slot for the page; a panel's own sources go in that panel's `[foot]`.
 *   No legend chips, grey boxes or inline "as of" lines elsewhere.
 * - Tabs: `ui-tab-nav` — link tabs, one scrolling row, no icons; a count only
 *   when the tabs split one register (announcements), never on section tabs.
 * - KPI strip: `ui-stat-tile wrap`, no icons, `tone` only for a semantic
 *   status value; "Not reported" / "—" values set `unavailable` (muted text,
 *   not a big coloured number).
 * - Panels: `ui-panel [level]="2"` (the page owns the `<h1>`), no heading
 *   icons, actions/badges in `[actions]`, sources in `[foot]`; tables are
 *   `ui-data-table` inside a panel (the panel drops the table's own frame).
 * - Charts: one legend — `ui-chart-legend` (built into `app-svg-donut`).
 */
@Component({
  selector: 'ui-dashboard-page',
  encapsulation: ViewEncapsulation.None,
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { class: 'ui-dashboard-page', '[class.db-in-hub]': 'inHub()' },
  template: `<ng-content />`,
  styles: [`
    ui-dashboard-page { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; width: 100%; }
    ui-dashboard-page .db-body { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }
    /* A tab's one-paragraph lead (tabs have no header of their own). */
    ui-dashboard-page .db-lead { margin: 0; max-width: 72ch; font-size: var(--ds-text-body); line-height: var(--ds-text-body-leading); color: var(--text-secondary); }
    ui-dashboard-page .db-lead strong { color: var(--text-primary); font-weight: 650; }

    /* 1 · header — the /issues head (no side gutter: the shell pads the page). */
    ui-dashboard-page .db-head { padding: 0 0 0.85rem; gap: 0.75rem; align-items: flex-start; }
    ui-dashboard-page:has(> .db-tabs) > .db-head { border-bottom: 0; padding-bottom: 0.25rem; }
    ui-dashboard-page .db-head .ui-ph-text { flex: 1 1 28rem; }
    ui-dashboard-page .db-head .ui-ph-actions { max-width: 100%; min-width: 0; }
    ui-dashboard-page .db-head .ui-ph-actions > [hlmBtn] { max-width: 100%; height: auto; min-height: 2.25rem; white-space: normal; text-align: left; }
    ui-dashboard-page .db-head .ui-ph-actions > .db-context { order: 1; }
    ui-dashboard-page .db-head .ui-ph-actions > .db-link { order: 2; }
    ui-dashboard-page .db-head .ui-ph-actions > .db-primary { order: 3; }
    ui-dashboard-page .db-head ui-source-note { margin-top: var(--ds-space-xs); }
    /* A labelled context select (financial year, district). */
    ui-dashboard-page .db-context {
      display: inline-flex; align-items: center; gap: var(--ds-space-xs);
      font-size: var(--ds-text-label); font-weight: var(--ds-text-label-weight); color: var(--text-secondary); white-space: nowrap;
    }
    ui-dashboard-page .db-context > select[hlmSelect] { width: auto; min-width: 7.5rem; }

    /* 3 · tabs, 4 · notices */
    ui-dashboard-page .db-tabs { display: block; }
    ui-dashboard-page .db-notice { display: block; }

    /* 5 · KPI strip — a grid of wrap tiles; two per row on phones. */
    ui-dashboard-page .db-kpis {
      display: grid; gap: var(--ds-space-xs); grid-template-columns: repeat(auto-fit, minmax(min(9rem, 100%), 1fr));
    }
    ui-dashboard-page .db-kpis > ui-stat-tile { min-width: 0; }
    @media (max-width: 30rem) { ui-dashboard-page .db-kpis { grid-template-columns: 1fr 1fr; } }

    /* 6 · panels — 2-up grid (one column under ~46rem). */
    ui-dashboard-page .db-grid {
      display: grid; gap: var(--ds-space-md); align-items: stretch;
      grid-template-columns: repeat(auto-fit, minmax(min(22rem, 100%), 1fr));
    }
    ui-dashboard-page .db-grid > * { min-width: 0; }

    /* 7 · related pages */
    ui-dashboard-page .db-related {
      display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-2xs) var(--ds-space-md);
      padding-top: var(--ds-space-sm); border-top: 1px solid var(--border-soft);
      font-size: var(--ds-text-meta); color: var(--text-secondary);
    }
    ui-dashboard-page .db-related > [hlmBtn] { padding-inline: 0; height: auto; }
  `],
})
export class DashboardPageComponent {
  /** The page is a tab inside a hub (its header is level 2). */
  readonly inHub = input(false, { transform: booleanAttribute });
}
