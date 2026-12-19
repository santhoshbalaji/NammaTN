import { ChangeDetectionStrategy, Component, Directive, inject, input, output } from '@angular/core';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmSpinner } from '@spartan-ng/helm/spinner';
import { I18nService } from '../core/i18n/i18n.service';

/**
 * Editable table — the inline row-editing pattern on a helm table
 * (`hlmTable` / `hlmTr` / `hlmTd`), used by the Finance Portal editors and
 * shown on /design-system:
 *
 *   <tr hlmTr uiEditableRow [editing]="row.editing" [saving]="row.saving">
 *     <td hlmTd>
 *       @if (row.editing) { <input hlmInput uiCellInput type="number" [attr.aria-label]="…" /> }
 *       @else { {{ row.value }} }
 *     </td>
 *     <td hlmTd uiActionsCell>
 *       <ui-row-edit-actions [editing]="row.editing" [saving]="row.saving" [error]="row.error"
 *         [rowLabel]="row.name" (edit)="edit(row)" (save)="save(row)" (cancel)="cancel(row)">
 *         <button hlmBtn variant="ghost" size="xs">Delete</button>   ← extra read-mode actions
 *       </ui-row-edit-actions>
 *     </td>
 *   </tr>
 *
 * Mark the actions column's `<th>` and every `<td>` with `uiActionsCell`: it
 * is pinned to the table's right edge (sticky), so Save / Cancel stay on
 * screen when a wide grid scrolls sideways inside `hlmTableContainer` (the
 * Finance departments grid at laptop width).
 *
 * One row edits at a time is the caller's choice; the pattern only renders
 * state. Escape inside a row that is editing cancels it.
 */

/** Marks a table row's edit state: brand-soft tint while editing, dimmed + `aria-busy` while saving. */
@Directive({
  selector: 'tr[uiEditableRow]',
  host: {
    class: 'data-editing:*:bg-(--brand-soft) data-saving:opacity-70',
    '[attr.data-editing]': 'editing() || null',
    '[attr.data-saving]': 'saving() || null',
    '[attr.aria-busy]': 'saving() || null',
    '(keydown.escape)': 'editing() && !saving() && cancel.emit()',
  },
})
export class UiEditableRow {
  readonly editing = input(false);
  readonly saving = input(false);
  /** Escape pressed inside the row while editing. */
  readonly cancel = output<void>();
}

/**
 * The actions column, pinned right: sticky with the card surface behind it
 * (the editing tint inside an editing row) and a hairline on its left edge.
 */
@Directive({
  selector: 'td[uiActionsCell], th[uiActionsCell]',
  host: {
    class:
      'sticky right-0 z-[1] bg-(--surface-card) text-right shadow-[inset_1px_0_0_var(--border-soft)] in-data-editing:bg-(--brand-soft)',
    'data-actions-cell': '',
  },
})
export class UiActionsCell {}

/**
 * An input inside a table cell: compact, right-aligned numbers.
 * `uiCellInput` (number, 7.5rem) · `uiCellInput="sm"` (4.5rem) · `uiCellInput="text"` (fills the cell).
 */
@Directive({
  selector: 'input[uiCellInput]',
  host: {
    class:
      'ms-auto w-30 py-1 text-right tabular-nums data-[size=sm]:w-18 data-[size=text]:w-full data-[size=text]:min-w-36 data-[size=text]:text-left',
    '[attr.data-size]': 'uiCellInput() || null',
  },
})
export class UiCellInput {
  readonly uiCellInput = input<'' | 'sm' | 'text'>('');
}

/** The row's actions: Edit — or Save (spinner while saving) + Cancel — and the row's error. */
@Component({
  selector: 'ui-row-edit-actions',
  imports: [HlmButton, HlmSpinner],
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { class: 'inline-flex flex-col items-end gap-1' },
  template: `
    <div class="inline-flex flex-wrap justify-end gap-1">
      @if (!editing()) {
        <button hlmBtn variant="ghost" size="sm" type="button" (click)="edit.emit()"
          [attr.aria-label]="rowLabel() ? i18n.t('Edit') + ': ' + rowLabel() : null">{{ i18n.t('Edit') }}</button>
        <ng-content />
      } @else {
        <button hlmBtn size="sm" type="button" [disabled]="saving()" (click)="save.emit()"
          [attr.aria-label]="rowLabel() ? i18n.t('Save') + ': ' + rowLabel() : null">
          @if (saving()) {
            <hlm-spinner class="h-3.5 w-3.5" aria-hidden="true" />
            {{ i18n.t('Saving…') }}
          } @else {
            {{ i18n.t('Save') }}
          }
        </button>
        <button hlmBtn variant="ghost" size="sm" type="button" [disabled]="saving()" (click)="cancel.emit()">{{ i18n.t('Cancel') }}</button>
      }
    </div>
    @if (error()) {
      <p class="m-0 max-w-64 text-right text-ds-meta whitespace-normal text-(--status-critical-fg)" role="alert">{{ error() }}</p>
    }
  `,
})
export class RowEditActionsComponent {
  protected readonly i18n = inject(I18nService);
  readonly editing = input(false);
  readonly saving = input(false);
  readonly error = input<string | null | undefined>(null);
  /** Names the row in the buttons' accessible names ("Edit: 2024-25"). */
  readonly rowLabel = input('');
  readonly edit = output<void>();
  readonly save = output<void>();
  readonly cancel = output<void>();
}

export const UiEditableTableImports = [UiEditableRow, UiCellInput, UiActionsCell, RowEditActionsComponent] as const;
