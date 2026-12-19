import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { numericColumns } from './policy-note-table';

interface Row {
  key: number;
  cells: readonly string[];
}

/**
 * `app-policy-note-table` — one table from a department Policy Note, cells
 * exactly as printed (strings, never recomputed). Number-only columns are
 * right-aligned; long tables page. Used by the staff review queue and, once
 * approved, the department Budget tab.
 */
@Component({
  selector: 'app-policy-note-table',
  imports: [DataTableComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styles: [`:host { display: block; min-width: 0; }`],
  template: `
    <ui-data-table [columns]="cols()" [rows]="rows()" [rowKey]="byKey" [caption]="caption()"
      [paginate]="rows().length > 15" [pageSize]="15" [pageSizes]="[15, 50, 100]" />
  `,
})
export class PolicyNoteTableComponent {
  readonly columns = input.required<readonly string[]>();
  readonly cells = input.required<readonly (readonly string[])[]>();
  readonly caption = input('');

  readonly rows = computed<Row[]>(() => this.cells().map((cells, key) => ({ key, cells })));
  readonly cols = computed<DataTableColumn<Row>[]>(() => {
    const numeric = numericColumns(this.cells(), this.columns().length);
    return this.columns().map((header, i) => ({
      key: `c${i}`, header, align: numeric[i] ? 'end' : 'start', value: (r: Row) => r.cells[i] ?? '',
    }));
  });
  readonly byKey = (r: Row) => r.key;
}
