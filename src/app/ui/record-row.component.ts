import { ChangeDetectionStrategy, Component, input } from '@angular/core';

/**
 * `ui-record-row` — one office or person in a list: a 2.5rem mark (photo or
 * icon tile), a small role line, the name, then everything known about them
 * (sub lines, links). Several links per row are fine, which is why this is
 * not a `ui-list-card` (one link per card). Rows are hairline-separated; put
 * them in a `<ul>`.
 *
 *   <ul>
 *     <li ui-record-row [kind]="i18n.t('MLA')">
 *       <img mark src="…" alt="" />            or  <svg mark lucideLandmark></svg>
 *       <ng-container name>G. Kapil</ng-container>
 *       <p>Assembly constituency: <strong>AC 39 Sholinghur</strong></p>
 *       <ng-container links><a …>Open record</a></ng-container>
 *     </li>
 *   </ul>
 */
@Component({
  selector: 'li[ui-record-row]',
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <span class="ui-rr-mark"><ng-content select="[mark]" /></span>
    <div class="ui-rr-text">
      <p class="ui-rr-role">{{ kind() }}</p>
      <p class="ui-rr-name"><ng-content select="[name]" /></p>
      <div class="ui-rr-sub"><ng-content /></div>
      <div class="ui-rr-links"><ng-content select="[links]" /></div>
    </div>
  `,
  styles: [`
    :host { display: grid; grid-template-columns: 2.5rem minmax(0, 1fr); gap: 0 var(--ds-space-md); padding: var(--ds-space-md) 0; border-top: 1px solid var(--border-soft); }
    :host(:first-child) { border-top: 0; }
    .ui-rr-mark { display: grid; place-items: center; width: 2.5rem; height: 2.5rem; overflow: hidden; border-radius: var(--ds-radius-sm); background: var(--civic-soft); color: var(--text-civic); }
    .ui-rr-mark ::ng-deep img { width: 100%; height: 100%; object-fit: cover; object-position: top center; }
    .ui-rr-mark ::ng-deep svg { width: 1.1rem; height: 1.1rem; }
    .ui-rr-text { min-width: 0; }
    .ui-rr-role, .ui-rr-name { margin: 0; }
    .ui-rr-role { font-size: var(--ds-text-micro); font-weight: 600; line-height: 1.4; color: var(--text-secondary); }
    .ui-rr-name { font-size: var(--ds-text-body); font-weight: 650; line-height: 1.35; color: var(--text-primary); overflow-wrap: anywhere; }
    .ui-rr-name ::ng-deep small { font-size: inherit; font-weight: 500; color: var(--text-secondary); }
    .ui-rr-name ::ng-deep a { color: var(--text-brand); text-decoration: none; }
    .ui-rr-name ::ng-deep a:hover { text-decoration: underline; }
    .ui-rr-sub { font-size: var(--ds-text-label); line-height: 1.45; color: var(--text-secondary); }
    .ui-rr-sub:empty, .ui-rr-links:not(:has(a)) { display: none; }
    .ui-rr-sub ::ng-deep p { margin: 0.15rem 0 0; overflow-wrap: anywhere; }
    .ui-rr-sub ::ng-deep strong { font-weight: 600; color: var(--text-primary); }
    .ui-rr-links { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-2xs) var(--ds-space-sm); margin-top: var(--ds-space-xs); }
  `],
})
export class RecordRowComponent {
  /** What this office or person is, already translated ("MLA", "Department"). */
  readonly kind = input('');
}
