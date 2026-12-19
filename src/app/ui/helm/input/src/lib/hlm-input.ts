import { Directive } from '@angular/core';
import { BrnFieldControlDescribedBy } from '@spartan-ng/brain/field';
import { BrnInput } from '@spartan-ng/brain/input';
import { classes } from '@spartan-ng/helm/utils';

@Directive({
  selector: '[hlmInput]',
  exportAs: 'hlmInput',
  hostDirectives: [
    { directive: BrnInput, inputs: ['id', 'forceInvalid'] },
    // NammaTN: expose aria-describedby so a page's own value is merged with
    // the field's ids instead of being overwritten by the host binding.
    { directive: BrnFieldControlDescribedBy, inputs: ['aria-describedby'] },
  ],
  host: { 'data-slot': 'input' },
})
export class HlmInput {
  constructor() {
    // NammaTN re-skin: the token recipe hlmInput has always had (surface-card
    // fill, border-strong, brand focus border + --focus-ring halo).
    classes(
      () =>
        'block w-full rounded-lg border border-input bg-card px-3 py-2 text-sm text-foreground shadow-xs placeholder:text-muted-foreground focus:border-ring focus:outline-hidden focus:ring-0 focus:shadow-(--focus-ring) disabled:cursor-not-allowed disabled:bg-muted disabled:text-muted-foreground data-[matches-spartan-invalid=true]:border-destructive',
    );
  }
}
