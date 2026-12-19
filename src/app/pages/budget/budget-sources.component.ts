import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { LucideExternalLink, LucideSearch } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import type { BudgetSourceIndex, SourceDocument } from '../../core/api/generated/models';
import { BudgetTransparencyService } from '../../core/budget/budget-transparency.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { InputDirective } from '../../ui/input.directive';
import { urlListState } from '../../ui/list-query';
import { PanelComponent } from '../../ui/panel.component';
import { BudgetDownloadsComponent } from './budget-downloads.component';
import { DOCUMENT_GROUPS, PUBLISHER_LABEL, USE_LABEL, documentTitle, filterDocuments, groupCounts } from './budget-sources';

/**
 * /budget/sources — every official document behind the Budget & Spending
 * figures, and a CSV download of each dataset (GET /budget/source-index).
 */
@Component({
  selector: 'app-budget-sources',
  standalone: true,
  imports: [
    AsyncComponent, BudgetDownloadsComponent, DataTableCellDirective, DataTableComponent, FilterChipsComponent,
    HlmBadge, InputDirective, LucideExternalLink, LucideSearch, PanelComponent, SourceNoteComponent,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrls: ['./budget-common.css'],
  styles: [`
    .bs-doc { display: inline-flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: min(14rem, 55vw); max-width: 34rem;
      white-space: normal; overflow-wrap: anywhere; }
    .bs-doc a { display: inline-flex; align-items: center; gap: var(--ds-space-2xs); color: var(--text-brand); font-weight: 600; text-decoration: none; }
    .bs-doc a:hover { text-decoration: underline; }
    .bs-doc svg { width: 0.8rem; height: 0.8rem; flex-shrink: 0; }
    .bs-use { white-space: nowrap; }
  `],
  template: `
    <div class="db-body">
      <p class="db-lead">
        <strong>{{ i18n.t('Where every figure comes from') }}</strong> —
        {{ i18n.t('Every figure on Budget & Spending is read from an official document. Download the data as CSV, or open the document it came from.') }}
      </p>

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="3"
        [errorText]="i18n.t('Could not load the budget sources.')" (retry)="load()">
        @if (index(); as ix) {
          <ui-panel [level]="2" [title]="i18n.t('Download the data')" [count]="ix.datasets.length"
            [description]="i18n.t('CSV files, one row per line of the source. Every row links the official page it was read from.')">
            <app-budget-downloads [datasets]="ix.datasets" />
          </ui-panel>

          <ui-panel [level]="2" [title]="i18n.t('Official documents behind these figures')" [count]="ix.documents.length"
            [description]="i18n.t('Finance Department budget publications, CAG accounts and audit reports, and department Policy Notes. Documents marked “Linked for reference” are listed but no figures are taken from them yet.')">
            <ui-filter-chips controlled [options]="chips()" [value]="list.get('group') || 'all'"
              [ariaLabel]="i18n.t('Document type')" (picked)="setGroup($event)" />
            <div class="bt-toolbar">
              <div class="bt-search">
                <svg lucideSearch class="bt-search__icon" aria-hidden="true"></svg>
                <input hlmInput type="search" class="bt-search__input" [value]="list.get('q')" (input)="list.setFilters({ q: $any($event.target).value }, { replace: true })"
                  [placeholder]="i18n.t('Search documents…')" [attr.aria-label]="i18n.t('Search official documents')" />
              </div>
            </div>
            <ui-data-table [columns]="columns()" [rows]="documents()" [rowKey]="byKey" [pageSize]="25" [pageSizes]="[25, 50, 100]"
              [caption]="i18n.t('Official documents behind these figures')" [emptyText]="i18n.t('No documents match.')">
              <ng-template uiCell="title" let-d>
                <span class="bs-doc">
                  <a [href]="d.url" target="_blank" rel="noopener noreferrer">{{ title(d) }}<svg lucideExternalLink aria-hidden="true"></svg></a>
                </span>
              </ng-template>
              <ng-template uiCell="use" let-d>
                <span hlmBadge class="bs-use" [variant]="d.figures ? 'civic' : 'outline'">{{ i18n.t(use(d)) }}</span>
              </ng-template>
            </ui-data-table>
          </ui-panel>

          <ui-source-note compact
            [coverage]="i18n.t('NammaTN is independent and not affiliated with the Government of Tamil Nadu. Figures are reproduced from the linked official documents; check important decisions against the source.')" />
        }
      </ui-async>
    </div>
  `,
})
export class BudgetSourcesComponent {
  readonly i18n = injectDashboardI18n();
  private readonly service = inject(BudgetTransparencyService);

  readonly index = signal<BudgetSourceIndex | null>(null);
  readonly state = signal<AsyncState>('loading');
  readonly list = urlListState({ group: '', q: '' });

  readonly documents = computed(() => filterDocuments(this.index()?.documents ?? [], this.list.get('group'), this.list.get('q')));

  readonly chips = computed<FilterChipOption[]>(() => {
    const docs = this.index()?.documents ?? [];
    const counts = groupCounts(docs);
    return [
      { value: 'all', label: this.i18n.t('All'), count: docs.length },
      ...DOCUMENT_GROUPS.map((g) => ({ value: g.value, label: this.i18n.t(g.label), count: counts[g.value] })),
    ];
  });

  readonly columns = computed<DataTableColumn<SourceDocument>[]>(() => [
    { key: 'title', header: this.i18n.t('Document'), sortable: true, value: (d) => this.title(d) },
    { key: 'year', header: this.i18n.t('Year'), sortable: true },
    { key: 'publisher', header: this.i18n.t('Published by'), sortable: true, value: (d) => this.i18n.t(PUBLISHER_LABEL[d.publisher] ?? d.publisher) },
    { key: 'use', header: this.i18n.t('Used on NammaTN for'), sortable: true, value: (d) => this.i18n.t(this.use(d)) },
  ]);

  readonly byKey = (d: SourceDocument) => d.key;

  constructor() { this.load(); }

  load(): void {
    this.state.set('loading');
    this.service.sourceIndex().subscribe({
      next: (ix) => { this.index.set(ix); this.state.set(ix.documents.length || ix.datasets.length ? 'ready' : 'empty'); },
      error: () => this.state.set('error'),
    });
  }

  setGroup(g: string): void { this.list.setFilters({ group: g === 'all' ? '' : g }); }
  title(d: SourceDocument): string { return documentTitle(d.title); }
  use(d: SourceDocument): string { return USE_LABEL[d.use] ?? d.use; }
}
