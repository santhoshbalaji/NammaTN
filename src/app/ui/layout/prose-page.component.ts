import { ChangeDetectionStrategy, Component, ViewEncapsulation } from '@angular/core';

/**
 * `ui-prose-page` — the layout of a long-read page (/about, /privacy,
 * /terms, /disclaimer): the /issues header aligned left on the full content
 * column, a readable prose column (~72ch) aligned LEFT, and a right rail with
 * context panels and a sticky "On this page" list. Slot classes, in order:
 *
 *   <ui-prose-page>
 *     <ui-page-header class="pp-head" [title]=… [description]=… />       1 header (one h1)
 *     <div class="pp-body">                                               2 body
 *       <div class="pp-main">                                               prose column (max ~72ch, left)
 *         <ui-toc class="pp-toc-narrow" collapsible [items]="toc" />          phones: collapsed TOC at the top
 *         <section id="…">…</section>                                         the sections (ids for the TOC)
 *       </div>
 *       <aside class="pp-rail">                                             right rail
 *         <ui-panel [level]="2" …>…</ui-panel>                                context panels
 *         <ui-toc class="pp-toc" [items]="toc" />                             desktop TOC (last; sticky)
 *       </aside>
 *     </div>
 *   </ui-prose-page>
 *
 * Rules (also on /design-system and docs/design-system/full-width):
 * - No centred column: the page fills the shell's content column; only the
 *   prose keeps a line length (`--pp-measure`, 52rem ≈ 72ch), aligned left. Wide
 *   blocks in the prose (fact cards, contact cards) may use `.pp-wide`.
 * - Rail: context panels (related documents, contact, facts), then the TOC
 *   LAST — on desktop the TOC sticks under the page top while the prose
 *   scrolls (and scrolls itself when taller than the viewport). A short page
 *   (About) may skip the TOC and keep only panels.
 * - Under 1024px the rail drops below the prose and its TOC is hidden; the
 *   `collapsible` TOC at the top of `.pp-main` takes its place
 *   (`.pp-toc-narrow` is hidden on desktop).
 * - Prerendered pages: the TOC takes a static `items` list — never scrape
 *   the DOM for headings.
 */
@Component({
  selector: 'ui-prose-page',
  encapsulation: ViewEncapsulation.None,
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { class: 'ui-prose-page' },
  template: `<ng-content />`,
  styles: [`
    ui-prose-page {
      display: flex; flex-direction: column; gap: var(--ds-space-md); width: 100%; min-width: 0;
      /* ~72 characters of body text (a rem measure, so headings, notes and meta lines align with it). */
      --pp-measure: 52rem; --pp-sticky-top: var(--ds-space-lg);
    }
    /* 1 · header — the /issues head, left-aligned (no side gutter: the shell pads the page). */
    ui-prose-page .pp-head { padding: 0 0 0.85rem; gap: 0.75rem; align-items: flex-start; }
    ui-prose-page .pp-head .ui-ph-text { flex: 1 1 28rem; max-width: var(--pp-measure); }
    ui-prose-page .pp-head .ui-ph-actions { max-width: 100%; min-width: 0; }

    /* 2 · body — prose column + right rail. The rail sits at the right edge of
       the content column; the space between belongs to the prose's measure. */
    ui-prose-page .pp-body {
      display: grid; gap: var(--ds-space-xl); align-items: start;
      grid-template-columns: minmax(0, 1fr) minmax(16rem, 20rem);
    }
    @media (min-width: 1600px) { ui-prose-page .pp-body { grid-template-columns: minmax(0, 1fr) minmax(18rem, 22rem); } }
    @media (max-width: 1023.98px) { ui-prose-page .pp-body { grid-template-columns: minmax(0, 1fr); gap: var(--ds-space-lg); } }
    ui-prose-page .pp-main { display: flex; flex-direction: column; gap: var(--ds-space-lg); min-width: 0; }
    ui-prose-page .pp-main > :not(.pp-wide):not(.pp-toc-narrow) { max-width: var(--pp-measure); }
    ui-prose-page .pp-rail { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }
    @media (min-width: 1024px) {
      /* The rail spans the body's height so its TOC (last in the rail) can stick. */
      ui-prose-page .pp-rail { align-self: stretch; }
      ui-prose-page .pp-toc {
        position: sticky; top: var(--pp-sticky-top);
        max-height: calc(100vh - 2 * var(--pp-sticky-top)); overflow-y: auto; overscroll-behavior: contain; scrollbar-width: thin;
      }
      ui-prose-page .pp-toc-narrow { display: none; }
    }
    @media (max-width: 1023.98px) { ui-prose-page .pp-toc { display: none; } }
    /* Sections jump under the sticky mobile top bar. */
    ui-prose-page .pp-main [id] { scroll-margin-top: var(--ds-space-lg); }
    @media (max-width: 1023.98px) { ui-prose-page .pp-main [id] { scroll-margin-top: 4.5rem; } }
  `],
})
export class ProsePageComponent {}
