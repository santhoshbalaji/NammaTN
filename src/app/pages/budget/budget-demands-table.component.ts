import { ChangeDetectionStrategy, Component, DestroyRef, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { RouterLink } from '@angular/router';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { BudgetStateStore } from '../../core/budget/budget-state.store';
import { BudgetTransparencyService } from '../../core/budget/budget-transparency.service';
import type { BudgetDemand } from '../../core/budget/budget-transparency.models';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent, type SourceLink } from '../../ui/dashboard/source-note.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn, type DataTableSort } from '../../ui/data-table.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';

/** Demand titles are printed in capitals in the books; show them in title case. */
export function demandTitle(title: string): string {
  // Many titles append the parent department in brackets; the administering
  // department is shown separately, so keep only the demand's own name.
  const paren = title.indexOf(' (');
  if (paren > 0) title = title.slice(0, paren);
  const small = new Set(['and', 'of', 'on', 'for', 'the', 'to', 'in', 'or', 'by']);
  return title
    .toLowerCase()
    .split(/\s+/)
    .map((w, i) => (i > 0 && small.has(w.replace(/[(),.]/g, '')) ? w : w.replace(/[a-z]/, (c) => c.toUpperCase())))
    .join(' ');
}

/**
 * All demands for grants of the Revised Budget 2026-27, straight from the
 * official demand books: gross revenue / capital / loans per demand, the net
 * change against the Revised Estimate 2025-26, and a link to each demand's
 * head-of-department and major-head drill-down.
 */
@Component({
  selector: 'app-budget-demands-table',
  standalone: true,
  imports: [RouterLink, HlmBadge, DataTableComponent, DataTableCellDirective, PanelComponent, SourceNoteComponent, StatTileComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrls: ['./budget-common.css'],
  styles: [`
    .bdt-title { display: flex; flex-direction: column; gap: 0.15rem; min-width: 9rem; max-width: 30rem; white-space: normal; }
    .bdt-title__name { color: var(--text-brand); font-weight: 600; text-decoration: none; overflow-wrap: anywhere; }
    .bdt-title__name:hover { text-decoration: underline; }
    .bdt-title__dept { font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .bdt-change[data-dir='up'] { color: var(--status-resolved-fg); }
    .bdt-change[data-dir='down'] { color: var(--status-critical-fg); }
  `],
  template: `
    @if (demands().length) {
      <ui-panel [level]="2" [title]="i18n.t('Demands for grants 2026-27')" [count]="demands().length">
        <div class="db-kpis">
          <ui-stat-tile wrap [label]="i18n.t('All demands (net)')" [value]="store.formatCr(totals().all)" />
          <ui-stat-tile wrap [label]="i18n.t('Department programmes')" [value]="store.formatCr(totals().programmes)" />
          <ui-stat-tile wrap [label]="i18n.t('Pension, interest and debt repayment')" [value]="store.formatCr(totals().charges)"
            [hint]="i18n.t('Statewide charges administered by the Finance Department')" />
        </div>
        <ui-data-table [columns]="columns()" [rows]="demands()" [rowKey]="key" [paginate]="false"
          [caption]="i18n.t('Demands for grants 2026-27')" [sort]="sort()" (sortChange)="sort.set($event)">
          <ng-template uiCell="title" let-d>
            <span class="bdt-title">
              <a class="bdt-title__name" [routerLink]="['/budget/demands', d.demandNo]">{{ title(d) }}</a>
              <span class="bdt-title__dept">
                @if (d.statewideCharge) {
                  <span hlmBadge variant="secondary">{{ i18n.t('Statewide charge') }}</span>
                } @else {
                  {{ d.departmentName }}
                }
              </span>
            </span>
          </ng-template>
          <ng-template uiCell="revenue" let-d><span class="num">{{ store.formatCr(d.bookRevenue) }}</span></ng-template>
          <ng-template uiCell="capital" let-d><span class="num">{{ store.formatCr(d.bookCapital) }}</span></ng-template>
          <ng-template uiCell="total" let-d><strong class="num">{{ store.formatCr(d.bookTotal) }}</strong></ng-template>
          <ng-template uiCell="change" let-d>
            <span class="num bdt-change" [attr.data-dir]="dir(d)">{{ change(d) }}</span>
          </ng-template>
        </ui-data-table>
        <ui-source-note foot compact asOf="RBE 2026-27" [sources]="sources"
          [coverage]="i18n.t('Revenue and capital are the gross amounts in each demand book (the total also includes loans); the change compares the books\\' net figures with the Revised Estimate 2025-26. Department programmes exclude pension, interest and debt repayment, which are shown as their own demands.')" />
      </ui-panel>
    }
  `,
})
export class BudgetDemandsTableComponent {
  readonly store = inject(BudgetStateStore);
  readonly i18n = injectDashboardI18n();
  private readonly service = inject(BudgetTransparencyService);
  readonly demands = signal<BudgetDemand[]>([]);
  readonly sort = signal<DataTableSort | null>(null);
  readonly key = (d: BudgetDemand) => String(d.demandNo);
  readonly title = (d: BudgetDemand) => demandTitle(d.demandTitle);
  readonly sources: SourceLink[] = [
    { label: 'Finance Department — budget publications', href: 'https://financedept.tn.gov.in/en/budget-publications/' },
  ];

  constructor() {
    this.service.demands('2026-27', 'RBE').pipe(takeUntilDestroyed(inject(DestroyRef))).subscribe({
      next: (rows) => this.demands.set(rows.filter((d) => d.bookTotal != null)),
      error: () => this.demands.set([]),
    });
  }

  readonly totals = computed(() => {
    let all = 0, charges = 0;
    for (const d of this.demands()) {
      all += d.netRbe2026_27 ?? 0;
      if (d.statewideCharge) charges += d.netRbe2026_27 ?? 0;
    }
    return { all, charges, programmes: all - charges };
  });

  readonly columns = computed<DataTableColumn<BudgetDemand>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    const cr = (f: (d: BudgetDemand) => number | undefined) => (d: BudgetDemand) => f(d) ?? null;
    return [
      { key: 'no', header: t('No.'), sortable: true, align: 'end', value: (d) => d.demandNo },
      { key: 'title', header: t('Demand'), sortable: true, value: (d) => this.title(d) },
      { key: 'revenue', header: t('Revenue'), sortable: true, align: 'end', value: cr((d) => d.bookRevenue) },
      { key: 'capital', header: t('Capital'), sortable: true, align: 'end', value: cr((d) => d.bookCapital) },
      { key: 'total', header: t('Total'), sortable: true, align: 'end', value: cr((d) => d.bookTotal) },
      { key: 'change', header: t('vs RE 2025-26'), sortable: true, align: 'end', value: (d) => this.changePct(d) },
    ];
  });

  changePct(d: BudgetDemand): number | null {
    const prev = d.netRe2025_26 ?? 0;
    if (prev <= 0 || d.netRbe2026_27 == null) return null;
    return ((d.netRbe2026_27 - prev) * 100) / prev;
  }

  change(d: BudgetDemand): string {
    const p = this.changePct(d);
    if (p === null) return '—';
    return `${p > 0 ? '+' : ''}${p.toFixed(1)}%`;
  }

  dir(d: BudgetDemand): string {
    const p = this.changePct(d);
    return p === null || Math.abs(p) < 0.05 ? 'flat' : p > 0 ? 'up' : 'down';
  }
}
