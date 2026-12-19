import { Directive } from '@angular/core';
import { classes } from '@spartan-ng/helm/utils';

/**
 * Token-styled native `<select>` — the directive form of spartan's helm
 * native-select (`@spartan-ng/helm/native-select` wraps the `<select>` in a
 * component; feature code binds ngModel / (change) straight onto native
 * `<select hlmSelect>` elements, so this keeps that shape). Styling goes
 * through helm's `classes()` merge with the same token recipe as `hlmInput`,
 * .
 * Keeps the accessible, mobile-native `<select>` behaviour; a custom listbox
 * lives behind `ui-combobox` when type-to-filter / free text is needed.
 */
@Directive({
  selector: '[hlmSelect]',
  host: {
    'data-slot': 'native-select',
    // A caret drawn from the border-strong token, so the appearance-none select
    // still shows an affordance in both themes without an asset request.
    style:
      "background-image: url(\"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 20 20' fill='none' stroke='%23808080' stroke-width='1.6' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='M6 8l4 4 4-4'/%3E%3C/svg%3E\"); background-size: 1.1rem;",
  },
})
export class SelectDirective {
  constructor() {
    classes(
      () =>
        'block w-full appearance-none rounded-lg border border-input bg-card px-3 py-2 pr-8 text-sm text-foreground shadow-xs focus:border-ring focus:outline-hidden focus:ring-0 focus:shadow-(--focus-ring) disabled:cursor-not-allowed disabled:bg-muted disabled:text-muted-foreground bg-position-[right_0.5rem_center] bg-no-repeat',
    );
  }
}
