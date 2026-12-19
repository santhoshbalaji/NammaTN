import { Directive } from '@angular/core';
import { classes } from '@spartan-ng/helm/utils';

/**
 * NammaTN addition: a breadcrumb step that is a `<button>` instead of a
 * router link — for in-page drill-down state that has no URL of its own (the
 * /tamil-nadu/map District › Division › Taluk path). Same look as
 * `hlmBreadcrumbLink` (muted, neutral hover to the foreground ink, focus ring).
 *
 *   <li hlmBreadcrumbItem><button hlmBreadcrumbButton type="button" (click)="reset()">Tamil Nadu</button></li>
 */
@Directive({
  selector: 'button[hlmBreadcrumbButton]',
  exportAs: 'hlmBreadcrumbButton',
  host: {
    'data-slot': 'breadcrumb-link',
    type: 'button',
  },
})
export class HlmBreadcrumbButton {
  constructor() {
    classes(
      () =>
        'hover:text-foreground transition-colors cursor-pointer rounded-ds-sm bg-transparent p-0 font-[inherit] text-[length:inherit] text-inherit outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50',
    );
  }
}
