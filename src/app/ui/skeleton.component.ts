import { Component, input } from '@angular/core';
import { HlmSkeleton } from '@spartan-ng/helm/skeleton';

/**
 * `ui-skeleton` — spartan's helm skeleton with the platform's stone-200 fill
 * and rounded-lg corners (host classes win over the helm recipe in helm's
 * class merge) plus the optional size inputs pages already pass.
 */
@Component({
  selector: 'ui-skeleton',
  hostDirectives: [HlmSkeleton],
  host: {
    '[style.height]': 'height()',
    '[style.width]': 'width()',
    '[style.border-radius]': 'borderRadius()',
    class: 'block animate-pulse rounded-lg bg-(--stone-200)',
  },
  template: ``,
})
export class SkeletonComponent {
  height = input<string | undefined>(undefined);
  width = input<string | undefined>(undefined);
  borderRadius = input<string | undefined>(undefined);
  styleClass = input('');
}
