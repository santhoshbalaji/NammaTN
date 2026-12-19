import { Component, input, output, viewChild } from '@angular/core';
import { BrnSwitch, BrnSwitchThumb } from '@spartan-ng/brain/switch';

/**
 * `ui-switch` — the platform's on/off toggle, built on spartan's brain switch
 * (`BrnSwitch`: WAI-ARIA `role="switch"` button, focus-visible tracking, CVA)
 * with the token styling below. Controlled API: bind `[checked]` and handle
 * `(checkedChange)` (emits the requested new value — the parent flips
 * `checked` when its write succeeds).
 *
 *   <ui-switch [checked]="row.enabled" (checkedChange)="setEnabled(row, $event)" />
 */
@Component({
  selector: 'ui-switch',
  imports: [BrnSwitch, BrnSwitchThumb],
  host: { class: 'inline-flex' },
  template: `
    <brn-switch
      [class]="trackClass"
      [checked]="checked()"
      [disabled]="disabled()"
      [aria-label]="ariaLabel() || null"
      (checkedChange)="onToggle($event)"
    >
      <brn-switch-thumb [class]="thumbClass" />
    </brn-switch>
  `,
})
export class SwitchComponent {
  /** Current state (controlled by the parent). */
  readonly checked = input(false);
  readonly disabled = input(false);
  readonly ariaLabel = input('');
  /** Emits the REQUESTED new value on activation; the parent applies it. */
  readonly checkedChange = output<boolean>();

  private readonly brn = viewChild.required(BrnSwitch);

  // Track: 2.4rem × 1.35rem pill, border-strong off / brand on (tokens).
  protected readonly trackClass =
    'group/switch relative inline-flex h-[1.35rem] w-[2.4rem] shrink-0 cursor-pointer items-center rounded-full border-0 p-0 transition-colors duration-150 bg-(--border-strong) data-[state=checked]:bg-(--brand) hover:not-disabled:brightness-[.97] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-(--brand) disabled:cursor-default disabled:opacity-50';
  protected readonly thumbClass =
    'pointer-events-none absolute top-1/2 left-[0.18rem] block size-4 -translate-y-1/2 rounded-full bg-(--surface-card) shadow-[0_1px_3px_rgba(0,0,0,0.28)] transition-transform duration-150 data-[state=checked]:translate-x-[1.04rem]';

  onToggle(requested: boolean): void {
    this.checkedChange.emit(requested);
    // Stay controlled: brain flipped its own state; snap back to the bound
    // value until the parent applies the change through [checked].
    this.brn().checked.set(this.checked());
  }
}
