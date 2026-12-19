import { Directive } from '@angular/core';
import { classes } from '@spartan-ng/helm/utils';

@Directive({
  selector: '[hlmBreadcrumbList]',
  exportAs: 'hlmBreadcrumbList',
  host: {
    'data-slot': 'breadcrumb-list',
  },
})
export class HlmBreadcrumbList {
  constructor() {
    classes(
      () =>
        // NammaTN re-skin: /issues meta size.
        'text-muted-foreground gap-1.5 text-ds-meta sm:gap-2 flex flex-wrap items-center wrap-break-word',
    );
  }
}
