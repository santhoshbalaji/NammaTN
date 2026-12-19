import { Directive } from '@angular/core';
import { BrnProgress } from '@spartan-ng/brain/progress';
import { classes } from '@spartan-ng/helm/utils';

@Directive({
  selector: 'hlm-progress,[hlmProgress]',
  exportAs: 'hlmProgress',
  hostDirectives: [{ directive: BrnProgress, inputs: ['value', 'max', 'getValueLabel'] }],
  host: { 'data-slot': 'progress' },
})
export class HlmProgress {
  constructor() {
    // NammaTN re-skin: the /issues hotspot bar (6px pill, --brand on --surface-muted).
    classes(() => 'bg-(--surface-muted) h-1.5 rounded-ds-pill relative inline-flex w-full overflow-hidden');
  }
}
