import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  computed,
  inject,
  input,
  output,
  signal,
  viewChild,
} from '@angular/core';
import {
  BrnAutocomplete,
  BrnAutocompleteAnchor,
  BrnAutocompleteInput,
  BrnAutocompleteItem,
} from '@spartan-ng/brain/autocomplete';
import {
  HlmAutocomplete,
  HlmAutocompleteContent,
  HlmAutocompleteList,
  HlmAutocompletePortal,
} from '@spartan-ng/helm/autocomplete';
import { HlmInput } from '@spartan-ng/helm/input';

/** One suggestion in the combobox panel. */
export interface ComboboxOption {
  /** The value written into the input when picked. */
  value: string;
  /** Optional muted sublabel (e.g. a district name). */
  hint?: string;
}

/**
 * ui-combobox — the platform's select-with-suggestions widget, built on
 * spartan's autocomplete (brain `BrnAutocomplete` + helm popover/list): free
 * text is always a valid value, the suggestion panel renders in the CDK
 * overlay anchored to the input, keyboard handling comes from brain's
 * ActiveDescendantKeyManager.
 *
 * Behaviour (WAI-ARIA combobox):
 *  - type to filter the suggestion panel; free text is always a valid value
 *  - ↑/↓ move the active option, Enter picks it, Escape closes the panel
 *  - clicking an option picks it; `picked` fires ONLY for list selections
 *    (callers can hang side-effects — e.g. dropping a map pin — off a pick
 *    without firing them for hand-typed values)
 *
 * Per the UI guidelines (CLAUDE.md): any new select/autocomplete surface uses
 * this primitive (or a sibling in src/app/ui) instead of native widgets.
 */
@Component({
  selector: 'ui-combobox',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    HlmAutocomplete,
    HlmAutocompletePortal,
    HlmAutocompleteContent,
    HlmAutocompleteList,
    HlmInput,
    BrnAutocompleteInput,
    BrnAutocompleteAnchor,
    BrnAutocompleteItem,
  ],
  host: { class: 'block relative' },
  template: `
    <hlm-autocomplete
      [search]="value()"
      (searchChange)="onSearch($event)"
      (valueChange)="onSelect($event)"
      [itemToString]="toLabel"
      [autoHighlight]="false"
      [sideOffset]="4"
    >
      <input
        brnAutocompleteInput
        brnAutocompleteAnchor
        hlmInput
        [id]="inputId()"
        [attr.name]="name() || null"
        [placeholder]="placeholder()"
        [required]="required()"
        (focus)="openPanel()"
      />
      <ng-template hlmAutocompletePortal>
        @if (filtered().length) {
          <div
            hlmAutocompleteContent
            class="max-h-64 min-w-0 overflow-hidden rounded-lg border border-(--border-default) bg-(--surface-card) shadow-(--shadow-md,0_8px_24px_rgba(0,0,0,0.12)) ring-0"
          >
            <div
              hlmAutocompleteList
              [id]="inputId() + '-listbox'"
              class="max-h-64 overflow-y-auto p-0 py-1"
            >
              @for (o of filtered(); track o.value; let i = $index) {
                <div
                  brnAutocompleteItem
                  [value]="o"
                  [id]="inputId() + '-opt-' + i"
                  class="flex cursor-pointer items-baseline justify-between gap-3 px-3 py-1.5 text-sm data-highlighted:bg-(--surface-muted)"
                >
                  <span class="min-w-0 truncate text-(--text-primary)">{{ o.value }}</span>
                  @if (o.hint) { <span class="shrink-0 text-xs text-(--text-muted)">{{ o.hint }}</span> }
                </div>
              }
            </div>
          </div>
        }
      </ng-template>
    </hlm-autocomplete>
  `,
})
export class ComboboxComponent {
  /** Full option catalog; the component filters it as the user types. */
  readonly options = input<ComboboxOption[]>([]);
  readonly value = input('');
  readonly placeholder = input('');
  readonly required = input(false);
  readonly name = input('');
  readonly inputId = input('ui-combobox');
  /** Cap on suggestions shown at once — keeps large catalogs (e.g. ~920
   *  hospitals) from rendering every option on focus. Typing narrows the set;
   *  <= 0 disables the cap. */
  readonly maxResults = input(50);

  /** Every change to the text value (typed or picked). */
  readonly valueChange = output<string>();
  /** Fires only when an option is picked from the list. */
  readonly picked = output<ComboboxOption>();

  private readonly autocomplete = viewChild.required(BrnAutocomplete);
  private readonly query = signal<string | null>(null);

  protected readonly toLabel = (o: ComboboxOption | null): string => o?.value ?? '';

  /** Options matching the typed query (all of them until the user types). */
  readonly filtered = computed(() => {
    const q = (this.query() ?? '').trim().toLowerCase();
    const all = this.options();
    const matched = !q
      ? all
      : all.filter((o) => o.value.toLowerCase().includes(q) || o.hint?.toLowerCase().includes(q));
    const max = this.maxResults();
    return max > 0 && matched.length > max ? matched.slice(0, max) : matched;
  });

  constructor() {
    // Brain clears the field on Escape while the panel is closed; this widget's
    // contract is "Escape closes the panel" only, so swallow that case before
    // it reaches the input (capture phase on the host).
    const host = inject(ElementRef<HTMLElement>).nativeElement as HTMLElement;
    host.addEventListener?.(
      'keydown',
      (ev: KeyboardEvent) => {
        if (ev.key === 'Escape' && !this.autocomplete().isExpanded()) ev.stopPropagation();
        else if (!ev.keyCode && this.byKey(ev)) ev.stopPropagation();
      },
      { capture: true },
    );
  }

  /**
   * CDK's ActiveDescendantKeyManager (used by brain) reads the deprecated
   * `KeyboardEvent.keyCode`. Keydowns that carry only `key` — scripted /
   * automation input, some assistive and virtual keyboards — were ignored, so
   * ArrowDown + Enter never picked an option. For those, drive the same key
   * manager by `key` here. Real keystrokes (with a keyCode) still go through
   * brain unchanged. Returns true when handled.
   */
  private byKey(ev: KeyboardEvent): boolean {
    const ac = this.autocomplete();
    const km = ac.keyManager;
    switch (ev.key) {
      case 'ArrowDown':
      case 'ArrowUp':
        ev.preventDefault();
        if (!ac.isExpanded()) ac.open();
        if (ev.key === 'ArrowDown') km.setNextItemActive();
        else km.setPreviousItemActive();
        return true;
      case 'Home':
      case 'End':
        if (!ac.isExpanded()) return false;
        ev.preventDefault();
        if (ev.key === 'Home') km.setFirstItemActive();
        else km.setLastItemActive();
        return true;
      case 'Enter':
        ev.preventDefault(); // as brain does: never submit the surrounding form
        ac.selectActiveItem();
        return true;
      default:
        return false;
    }
  }

  protected onSearch(text: string): void {
    this.query.set(text);
    this.valueChange.emit(text);
  }

  protected onSelect(option: ComboboxOption | null | undefined): void {
    if (!option) return;
    this.query.set(option.value);
    this.valueChange.emit(option.value);
    this.picked.emit(option);
  }

  openPanel(): void {
    this.autocomplete().open();
  }
}
