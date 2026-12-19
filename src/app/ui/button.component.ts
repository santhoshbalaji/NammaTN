import { Component, computed, input } from '@angular/core';
import { LucideLoaderCircle } from '@lucide/angular';
import { HlmButton, type ButtonVariants } from '@spartan-ng/helm/button';

type ButtonVariant = 'primary' | 'secondary' | 'destructive' | 'ghost' | 'outline';

/** Our variant names → spartan's (helm buttonVariants is re-skinned to the tokens). */
const HELM_VARIANT: Record<ButtonVariant, ButtonVariants['variant']> = {
  primary: 'default',
  secondary: 'secondary',
  destructive: 'destructive',
  ghost: 'ghost',
  outline: 'outline',
};

/**
 * `ui-button` — wraps spartan's helm button (`hlmBtn`, brain `BrnButton`) so
 * existing pages keep their `variant` / `loading` API. Styling lives in the
 * helm recipe (src/app/ui/helm/button), per src/styles/rules.md §3.
 */
@Component({
  selector: 'ui-button',
  imports: [HlmButton, LucideLoaderCircle],
  template: `
    <button hlmBtn [type]="type()" [variant]="helmVariant()" [disabled]="loading() || disabled()">
      @if (loading()) {
        <svg lucideLoaderCircle class="h-3.5 w-3.5 animate-spin"></svg>
      }
      <ng-content />
    </button>
  `,
})
export class ButtonComponent {
  type     = input<'button' | 'submit' | 'reset'>('button');
  variant  = input<ButtonVariant>('primary');
  loading  = input(false);
  disabled = input(false);

  protected readonly helmVariant = computed(() => HELM_VARIANT[this.variant()]);
}
