import { ChangeDetectionStrategy, Component, computed, input, model, output, viewChild, booleanAttribute } from '@angular/core';
import { LucideDynamicIcon, type LucideIconInput } from '@lucide/angular';
import { BrnToggleGroup } from '@spartan-ng/brain/toggle-group';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmToggleGroup, HlmToggleGroupItem } from '@spartan-ng/helm/toggle-group';

export interface FilterChipOption {
  value: string;
  /** Translated label. */
  label: string;
  /** Lucide icon (class, data or registered kebab-case name). */
  icon?: LucideIconInput | null;
  /** Count badge; `null`/undefined hides it. */
  count?: number | null;
  /**
   * Accent colour as a token reference, e.g. `var(--earth-ochre)` — tints the
   * icon and, when selected, the border/text (the /issues category chip).
   * Defaults to the brand crimson.
   */
  accent?: string;
  /** Selected-state fill as a token reference, e.g. `var(--amber-50)`. */
  accentBg?: string;
  /**
   * Colour dot before the label, as a token reference (e.g.
   * `var(--heritage-era-chola)`) — for options that ARE a data colour
   * (map legend classes, heritage eras). Decorative; the label names it.
   */
  swatch?: string;
  disabled?: boolean;
}

/**
 * `ui-filter-chips` — the /issues category-chip row on helm toggle-group:
 * pill chips (icon + label + count badge), neutral hover, crimson (or
 * per-option accent) selected state, one horizontally scrolling row.
 * `role="group"` + `aria-pressed` per chip come from spartan brain.
 *
 *   <ui-filter-chips [options]="cats()" [(value)]="cat" [ariaLabel]="i18n.t('Category')" />
 *   <ui-filter-chips multiple [options]="types" [(value)]="selectedTypes" />
 *
 * `swatch` on an option draws a colour dot before its label (data-colour
 * classes such as heritage eras); `accent` / `accentBg` tint the selected chip.
 *
 * Single mode: `value` is a string (or null when `nullable` lets the user
 * clear it). Multiple mode: `value` is a string[]. Set `wrap` to wrap onto
 * several lines instead of scrolling.
 *
 * Controlled mode (the /issues category rail: clicking the active chip falls
 * back to "All"): add `controlled`, bind `[value]` one-way and handle
 * `(picked)` — the chips never change selection themselves.
 *
 *   <ui-filter-chips controlled [options]="cats()" [value]="category || 'all'"
 *                    (picked)="setCategory($event === 'all' ? '' : $event)" />
 */
@Component({
  selector: 'ui-filter-chips',
  imports: [HlmToggleGroup, HlmToggleGroupItem, HlmBadge, LucideDynamicIcon],
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { '[class.ui-fc--wrap]': 'wrap()' },
  template: `
    <div hlmToggleGroup class="ui-fc-group" [spacing]="2" variant="chip" size="chip"
      [type]="multiple() ? 'multiple' : 'single'" [nullable]="nullable()"
      [value]="value()" (valueChange)="onChange($event)"
      [attr.aria-label]="ariaLabel() || null">
      @for (o of options(); track o.value) {
        <button hlmToggleGroupItem type="button" class="ui-fc-chip"
          [value]="o.value" [disabled]="!!o.disabled" (click)="picked.emit(o.value)"
          [style.--fc-accent]="o.accent || null" [style.--fc-accent-bg]="o.accentBg || null">
          @if (o.swatch) { <span class="ui-fc-swatch" [style.background]="o.swatch" aria-hidden="true"></span> }
          @if (o.icon) { <svg [lucideIcon]="o.icon" class="ui-fc-icon" aria-hidden="true"></svg> }
          <span>{{ o.label }}</span>
          @if (o.count !== null && o.count !== undefined) {
            <span hlmBadge variant="secondary" class="ui-fc-count">{{ o.count }}</span>
          }
        </button>
      }
    </div>
  `,
  styles: [`
    :host {
      display: block; min-width: 0; overflow-x: auto; padding-bottom: 2px;
      scrollbar-width: thin; scrollbar-color: var(--stone-300) transparent;
    }
    :host(.ui-fc--wrap) { overflow-x: visible; }
    .ui-fc-group { flex-wrap: nowrap; width: max-content; }
    :host(.ui-fc--wrap) .ui-fc-group { flex-wrap: wrap; width: auto; }
    .ui-fc-chip {
      --fc-accent: var(--brand); --fc-accent-bg: var(--control-selected);
      gap: 0.4rem; padding: 0.4rem 0.7rem 0.4rem 0.65rem; white-space: nowrap;
    }
    .ui-fc-icon { width: 1rem; height: 1rem; flex-shrink: 0; color: var(--fc-accent); }
    .ui-fc-swatch {
      width: 0.65rem; height: 0.65rem; flex-shrink: 0; border-radius: var(--ds-radius-pill);
      box-shadow: 0 0 0 1.5px var(--surface-card), 0 0 0 2.5px var(--border-default);
    }
    /* Selected: per-option accent (unlayered CSS beats the toggle's crimson utilities). */
    .ui-fc-chip[data-state='on'] { background: var(--fc-accent-bg); border-color: var(--fc-accent); color: var(--fc-accent); }
    .ui-fc-count { min-width: 1.2rem; padding: 0.05rem 0.45rem; height: auto; border-width: 0; font-weight: 700; color: var(--text-secondary); }
    .ui-fc-chip[data-state='on'] .ui-fc-count { background: var(--surface-card); color: var(--fc-accent); }
  `],
})
export class FilterChipsComponent {
  readonly options = input.required<readonly FilterChipOption[]>();
  readonly multiple = input(false, { transform: booleanAttribute });
  /** Single mode: allow deselecting the active chip (value → null). */
  readonly nullable = input(false, { transform: booleanAttribute });
  readonly wrap = input(false, { transform: booleanAttribute });
  readonly ariaLabel = input('');
  readonly value = model<string | string[] | null>(null);
  /** Controlled mode: selection is driven only by `value`; clicks emit `picked`. */
  readonly controlled = input(false, { transform: booleanAttribute });
  /** The clicked chip's value (every click, both modes). */
  readonly picked = output<string>();

  private readonly group = viewChild(BrnToggleGroup);

  protected onChange(v: unknown): void {
    if (this.controlled()) {
      // Undo brain's own selection change; the host re-binds `value`.
      this.group()?.value.set(this.value() as never);
      return;
    }
    if (this.multiple()) this.value.set(Array.isArray(v) ? [...(v as string[])] : []);
    else this.value.set((v as string | null | undefined) ?? null);
  }

  /** Number of options currently selected — handy for "Clear (n)" affordances. */
  readonly selectedCount = computed(() => {
    const v = this.value();
    return Array.isArray(v) ? v.length : v ? 1 : 0;
  });
}
