import { ChangeDetectionStrategy, Component, ViewEncapsulation, input } from '@angular/core';

/**
 * `ui-detail-page` — the layout of a public single-record page (a hospital, a
 * police station or office, an Assembly seat, a Minister, a district, a
 * department, a waterbody, a substation, a quarry, a heritage site). The
 * issue detail (`/issues/:id`) is the reference: main content plus a right
 * rail. Slot classes, in page order:
 *
 *   <ui-detail-page [fallbackTitle]="state() === 'ready' ? '' : i18n.t('Hospital')">
 *     <ui-breadcrumb [items]="[{ label: hub, link: '/hospitals' }, { label: name }]" />   1 breadcrumb — always
 *     <ui-async class="dt-content" [state]=…>                                 (not-found / loading)
 *       <ui-page-header class="dt-head" [title]="name | displayCase" [subtitle]="nameLocal">   2 header
 *         <p meta class="dt-meta"><span><svg lucideMapPin …/>District</span>…</p>          meta line with icons
 *         <div meta class="dt-badges"><span hlmBadge …>…</span></div>                     badge row
 *         <ui-source-note meta … />                                                      as-of · sources (optional)
 *         <a actions hlmBtn variant="outline" size="sm" class="dt-link">…</a>             secondary links (≤ 2)
 *         <a actions hlmBtn size="sm" class="dt-primary" routerLink="/report" …>Report an issue here</a>
 *       </ui-page-header>
 *       <ui-tab-nav class="dt-tabs" … />                                      3 tabs (optional, link tabs)
 *       <ui-notice class="dt-notice" … />                                     4 notice (optional)
 *       <div class="dt-kpis">…ui-stat-tile wrap…</div>                         5 KPI strip
 *       <div class="dt-body">                                                 6 body
 *         <div class="dt-main">…ui-panel [level]="2"…</div>                      main column panels
 *         <aside class="dt-rail">…ui-panel [level]="2"…</aside>                  right rail (optional)
 *       </div>
 *       <nav class="dt-related">…</nav>                                       7 related pages (optional)
 *     </ui-async>
 *   </ui-detail-page>
 *
 * Rules (also on /design-system and docs/design-system/detail-pages):
 * - Breadcrumb, always — hub › (section ›) record. No "← All …" links. A
 *   record under a hub (a Minister under /government) is a standalone page
 *   whose breadcrumb leads back to the hub section; it never renders inside
 *   the hub's header and tabs.
 * - Header: the record's name through `displayCase` (ALL-CAPS source data is
 *   title-cased), the Tamil name as the tagline when there is one (hidden in
 *   Tamil when it repeats the title), no eyebrow. Under it one meta line
 *   (`.dt-meta`, icon + text items: place, HQ, updated) and one badge row
 *   (`.dt-badges`: type, status, party). A record image or mark (an MLA photo,
 *   an AC number) goes in the rail, not the header.
 * - Header actions, in this order (enforced by `order`): `.dt-link`
 *   secondary outline buttons (at most two) · one `.dt-primary` red
 *   "Report an issue here" that pre-fills /report with this record (first in
 *   the row with `.dt-primary--first`: the police pages). Pages
 *   that are not a reportable place (a Minister, the timeline) have no
 *   primary. Staff-only actions (manage) are `.dt-link`s.
 * - Source / as-of: `ui-source-note` — in the header `[meta]` for the record,
 *   or `compact` in a panel's `[foot]` for one section (live contacts:
 *   `app-live-source` renders a compact source note).
 * - KPI strip: `ui-stat-tile wrap`, no icons, `tone` only for a status
 *   (open → pending, resolved → resolved); "—" / "No" / "Not reported"
 *   values are `unavailable` (muted, never a big coloured figure).
 * - Sections: every section is a `ui-panel [level]="2"` — no bare `<h2>`s,
 *   no heading icons; a section's "View all" link sits in `[actions]`.
 * - Related records (issues, officers, stations, seats): `ui-list-card`
 *   (dense, chevron) in a list, with the panel's own empty text (`ui-async`
 *   empty state) — never a hand-rolled row list.
 * - Right rail: when the record has a location, a responsible authority /
 *   contact, or elected representatives. Location = `ui-detail-map` (the
 *   round-1 map frame, compact, pin on the record) + the address + "Open in
 *   maps". Under 1024px the rail drops below the main column. Records with
 *   none of these (the department pages, whose leadership tree / charts are
 *   the content) are one column.
 * - Not found: the `ui-async` empty / error state stays as it is (and the page
 *   sets noindex); `fallbackTitle` keeps one `<h1>` on the page meanwhile.
 */
@Component({
  selector: 'ui-detail-page',
  encapsulation: ViewEncapsulation.None,
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { class: 'ui-detail-page' },
  template: `
    @if (fallbackTitle()) { <h1 class="sr-only">{{ fallbackTitle() }}</h1> }
    <ng-content />
  `,
  styles: [`
    ui-detail-page {
      display: flex; flex-direction: column; gap: var(--ds-space-md);
      /* Full shell content width, like /issues/:id (no centred cap). */
      width: 100%; min-width: 0;
    }
    ui-detail-page > .dt-content { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }

    /* 2 · header — the /issues head (no side gutter: the shell pads the page). */
    ui-detail-page .dt-head { padding: 0 0 0.85rem; gap: 0.75rem; align-items: flex-start; }
    ui-detail-page .dt-content:has(> .dt-tabs) > .dt-head { border-bottom: 0; padding-bottom: 0.25rem; }
    ui-detail-page .dt-head .ui-ph-text { flex: 1 1 28rem; }
    ui-detail-page .dt-head .ui-ph-title { overflow-wrap: anywhere; }
    ui-detail-page .dt-head .ui-ph-actions { max-width: 100%; min-width: 0; }
    ui-detail-page .dt-head .ui-ph-actions > [hlmBtn] { max-width: 100%; height: auto; min-height: 2.25rem; white-space: normal; text-align: left; }
    /* Phones: header actions are ≥ 44px tap targets. */
    @media (max-width: 767.98px) { ui-detail-page .dt-head .ui-ph-actions > [hlmBtn] { min-height: 2.75rem; } }
    ui-detail-page .dt-head .ui-ph-actions > .dt-link { order: 2; }
    ui-detail-page .dt-head .ui-ph-actions > .dt-primary { order: 3; }
    /* Police pages: reporting first, so it is seen on a phone. */
    ui-detail-page .dt-head .ui-ph-actions > .dt-primary--first { order: 1; }
    ui-detail-page .dt-head ui-source-note { margin-top: var(--ds-space-xs); }
    /* Meta line: icon + text items, wrapping. */
    ui-detail-page .dt-meta {
      display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-2xs) var(--ds-space-md);
      margin: var(--ds-space-xs) 0 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary);
    }
    ui-detail-page .dt-meta > * { display: inline-flex; align-items: center; gap: 0.3rem; min-width: 0; }
    ui-detail-page .dt-meta svg { width: 0.875rem; height: 0.875rem; flex-shrink: 0; color: var(--text-muted); }
    ui-detail-page .dt-meta a { color: var(--text-brand); font-weight: 600; text-decoration: none; }
    ui-detail-page .dt-meta a:hover { text-decoration: underline; }
    ui-detail-page .dt-meta a svg { color: inherit; }
    /* Badge row. */
    ui-detail-page .dt-badges { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-2xs); margin-top: var(--ds-space-xs); }
    ui-detail-page .dt-badges [hlmBadge] { height: auto; white-space: normal; }

    /* 3 · tabs, 4 · notices */
    ui-detail-page .dt-tabs, ui-detail-page .dt-notice { display: block; }

    /* 5 · KPI strip — a grid of wrap tiles; two per row on phones. */
    ui-detail-page .dt-kpis {
      display: grid; gap: var(--ds-space-xs); grid-template-columns: repeat(auto-fit, minmax(min(9rem, 100%), 1fr));
    }
    ui-detail-page .dt-kpis > * { min-width: 0; }
    @media (max-width: 30rem) { ui-detail-page .dt-kpis { grid-template-columns: 1fr 1fr; } }

    /* 6 · body — main column + optional right rail (rail drops below under 1024px). */
    /* The rail, when present, opens an implicit second column (no :has()). */
    ui-detail-page .dt-body {
      display: grid; gap: var(--ds-space-md); align-items: start;
      grid-template-columns: minmax(0, 1fr); grid-auto-flow: column; grid-auto-columns: minmax(17.5rem, 21rem);
    }
    /* Wide screens: the rail grows a little; the main column takes the rest. */
    @media (min-width: 1600px) { ui-detail-page .dt-body { grid-auto-columns: minmax(20rem, 24rem); } }
    @media (max-width: 1023.98px) { ui-detail-page .dt-body { grid-auto-flow: row; } }
    ui-detail-page .dt-main, ui-detail-page .dt-rail { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }
    /* Two panels side by side inside the main column (one column on phones). */
    ui-detail-page .dt-grid {
      display: grid; gap: var(--ds-space-md); align-items: stretch;
      grid-template-columns: repeat(auto-fit, minmax(min(20rem, 100%), 1fr));
    }
    ui-detail-page .dt-grid > * { min-width: 0; }
    /* Related-record lists inside a panel. */
    ui-detail-page .dt-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    ui-detail-page .dt-list > li { min-width: 0; }
    /* Key–value facts (rail: contact, authority). */
    ui-detail-page .dt-facts { margin: 0; display: flex; flex-direction: column; }
    ui-detail-page .dt-facts > div {
      display: flex; justify-content: space-between; gap: var(--ds-space-md); padding: var(--ds-space-xs) 0;
      border-bottom: 1px solid var(--border-soft); font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading);
    }
    ui-detail-page .dt-facts > div:last-child { border-bottom: 0; }
    ui-detail-page .dt-facts dt { font-weight: 600; color: var(--text-primary); }
    ui-detail-page .dt-facts dd { margin: 0; text-align: right; color: var(--text-secondary); overflow-wrap: anywhere; min-width: 0; }
    /* Muted body text inside a panel. */
    ui-detail-page .dt-muted { margin: 0; font-size: var(--ds-text-body); line-height: var(--ds-text-body-leading); color: var(--text-secondary); }

    /* 7 · related pages */
    ui-detail-page .dt-related {
      display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-2xs) var(--ds-space-md);
      padding-top: var(--ds-space-sm); border-top: 1px solid var(--border-soft);
      font-size: var(--ds-text-meta); color: var(--text-secondary);
    }
    ui-detail-page .dt-related > [hlmBtn] { padding-inline: 0; height: auto; }
  `],
})
export class DetailPageComponent {
  /**
   * While the record is loading or not found the page has no header, so its
   * one `<h1>` is this (visually hidden) — e.g. `state() !== 'ready' ? i18n.t('Hospital') : ''`.
   */
  readonly fallbackTitle = input('');
}
