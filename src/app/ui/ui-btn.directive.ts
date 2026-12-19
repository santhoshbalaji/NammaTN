import { Directive, computed, input } from '@angular/core';
import {
  BUTTON_BASE,
  BUTTON_SIZES,
  BUTTON_VARIANTS,
  type ButtonSize,
  type ButtonVariant,
} from './helm/button/src/lib/hlm-button.variants';

/**
 * `uiBtn` — the helm button LOOK for code in the INITIAL bundle (app shell,
 * theme toggle, the sidebar bell placeholder).
 *
 * `hlmBtn` resolves its classes through tailwind-merge at runtime; importing it
 * from an eagerly-loaded component adds ~21.5 kB gzip to every first load
 * (measured: initial 266.26 → 287.78 kB, over the 1.5 MB budget). `uiBtn`
 * applies the SAME class strings (`hlm-button.variants.ts`, shared with the
 * helm recipe) with a plain string join — a few hundred bytes.
 *
 *   <button uiBtn variant="outline" size="icon" type="button">…</button>
 *
 * Rules:
 *  - Use `hlmBtn` everywhere else (lazy routes, dialogs, deferred blocks).
 *  - There is no class merging: don't add utilities that fight the variant
 *    (e.g. a second `px-*` or `bg-*`); add a layout class (width, flex, margin)
 *    instead, or pick another size/variant.
 *  - Disabled: native `[disabled]` on a <button>. On an <a> use `aria-disabled`
 *    and don't bind a click (no BrnButton anchor guard here).
 */
@Directive({
  selector: 'button[uiBtn], a[uiBtn]',
  host: { 'data-slot': 'button', '[class]': 'classes()' },
})
export class UiBtn {
  readonly variant = input<ButtonVariant>('default');
  readonly size = input<ButtonSize>('default');

  protected readonly classes = computed(
    () => `${BUTTON_BASE} ${BUTTON_VARIANTS[this.variant()]} ${BUTTON_SIZES[this.size()]}`,
  );
}
