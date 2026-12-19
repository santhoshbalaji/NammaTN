import { ChangeDetectionStrategy, Component, ViewEncapsulation } from '@angular/core';

/**
 * `ui-form-page` — the layout of a full-width citizen form (/report,
 * /feedback): the /issues header, the form in
 * the main column and a right rail of context panels. Slot classes, in page
 * order:
 *
 *   <ui-form-page>
 *     <ui-page-header class="fp-head" [title]=… [description]=… />          1 header (one h1, no eyebrow)
 *     <ui-notice class="fp-notice" … />                                       2 notice (optional)
 *     <div class="fp-body">                                                   3 body
 *       <div class="fp-main">                                                   main column
 *         <form hlmCard class="fp-card">                                          the form card
 *           <div class="fp-field">…label + control…</div>                       one field (max ~46rem)
 *           <div class="fp-wide">…tiles, suggestions…</div>                     full card width
 *         </form>
 *       </div>
 *       <aside class="fp-rail">…ui-panel [level]="2"…</aside>                   right rail
 *     </div>
 *     <section class="fp-after">…</section>                                  4 after the form (history)
 *   </ui-form-page>
 *
 * Rules (also on /design-system and docs/design-system/full-width):
 * - The page fills the shell's content column — no centred cap. The form
 *   card fills the main column; text fields inside it keep a comfortable
 *   measure (`.fp-field`, `--fp-field-max`, ~46rem) while choice grids and
 *   suggestions (`.fp-wide`) use the card's full width.
 * - Rail: context only — where the submission goes, how it is used, privacy.
 *   Every rail section is a `ui-panel [level]="2"` (or a `ui-notice`).
 * - Under 1024px the rail drops below the form (form first). Anything a
 *   phone user needs next to a field (duplicate suggestions) is rendered in
 *   the form too, with `.fp-only-narrow` / `.fp-only-wide` picking the copy.
 * - Primary actions are at least 44px tall on phones (`.fp-submit`).
 */
@Component({
  selector: 'ui-form-page',
  encapsulation: ViewEncapsulation.None,
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { class: 'ui-form-page' },
  template: `<ng-content />`,
  styles: [`
    ui-form-page {
      display: flex; flex-direction: column; gap: var(--ds-space-md); width: 100%; min-width: 0;
      --fp-field-max: 46rem;
    }
    /* 1 · header — the /issues head (no side gutter: the shell pads the page). */
    ui-form-page .fp-head { padding: 0 0 0.85rem; gap: 0.75rem; align-items: flex-start; }
    ui-form-page .fp-head .ui-ph-text { flex: 1 1 28rem; }
    ui-form-page .fp-head .ui-ph-actions { max-width: 100%; min-width: 0; }
    ui-form-page .fp-head .ui-ph-actions > [hlmBtn] { max-width: 100%; height: auto; min-height: 2.25rem; white-space: normal; text-align: left; }
    ui-form-page .fp-notice { display: block; }

    /* 3 · body — main column + right rail (rail drops below under 1024px). */
    ui-form-page .fp-body {
      display: grid; gap: var(--ds-space-md); align-items: start;
      grid-template-columns: minmax(0, 1fr) minmax(18rem, 22rem);
    }
    @media (min-width: 1600px) { ui-form-page .fp-body { grid-template-columns: minmax(0, 1fr) minmax(20rem, 25rem); } }
    @media (max-width: 1023.98px) { ui-form-page .fp-body { grid-template-columns: minmax(0, 1fr); } }
    ui-form-page .fp-main, ui-form-page .fp-rail { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }
    ui-form-page .fp-rail > * { min-width: 0; }

    /* The form card and its fields. Unlayered: beats the helm card recipe. */
    ui-form-page .fp-card {
      gap: var(--ds-space-lg); padding: var(--ds-space-lg); border-radius: var(--ds-radius-lg);
      box-shadow: var(--ds-shadow-xs); min-width: 0;
    }
    @media (max-width: 560px) { ui-form-page .fp-card { padding: var(--ds-space-md); gap: var(--ds-space-md); } }
    ui-form-page .fp-field { width: 100%; max-width: var(--fp-field-max); min-width: 0; }
    ui-form-page .fp-wide { width: 100%; min-width: 0; }

    /* Copies of a block shown next to the field on phones and in the rail on desktop. */
    @media (min-width: 1024px) { ui-form-page .fp-only-narrow { display: none !important; } }
    @media (max-width: 1023.98px) { ui-form-page .fp-only-wide { display: none !important; } }

    /* Primary action: a comfortable tap target on phones. */
    @media (max-width: 767.98px) { ui-form-page .fp-submit { min-height: 2.75rem; } }

    ui-form-page .fp-after { display: flex; flex-direction: column; gap: var(--ds-space-sm); min-width: 0; }
  `],
})
export class FormPageComponent {}
