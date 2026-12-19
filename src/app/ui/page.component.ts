import { ChangeDetectionStrategy, Component, input } from '@angular/core';

export type PageWidth = 'full' | 'default' | 'narrow' | 'prose';

/**
 * `ui-page` — the shared content-width container (audit: pages used 730–1120px
 * bespoke columns). Stacks its children with the scale's section gap.
 *
 *   <ui-page width="narrow">
 *     <ui-page-header [title]="i18n.t('Roads & highways')" subtitle="சாலைகள்" />
 *     …
 *   </ui-page>
 *
 * Widths: `full` (no cap — boards like /issues), `default` 72rem, `narrow`
 * 60rem (service pages), `prose` 46rem. Long-read pages (about, legal) use
 * `ui-prose-page`; forms use `ui-form-page` (both full width).
 */
@Component({
  selector: 'ui-page',
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { '[attr.data-width]': 'width()' },
  template: `<ng-content />`,
  styles: [`
    :host {
      display: flex; flex-direction: column; gap: var(--ds-space-lg);
      width: 100%; margin-inline: auto; min-width: 0;
    }
    :host([data-width='default']) { max-width: 72rem; }
    :host([data-width='narrow'])  { max-width: 60rem; }
    :host([data-width='prose'])   { max-width: 46rem; }
  `],
})
export class PageComponent {
  readonly width = input<PageWidth>('default');
}
