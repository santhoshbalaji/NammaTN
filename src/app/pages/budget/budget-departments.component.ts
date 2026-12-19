import { Component, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { catchError, of } from 'rxjs';
import { RouterLink } from '@angular/router';
import { LucideInfo, provideLucideIcons } from '@lucide/angular';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmProgress, HlmProgressIndicator } from '@spartan-ng/helm/progress';
import { BudgetStateStore } from '../../core/budget/budget-state.store';
import { BudgetTransparencyService } from '../../core/budget/budget-transparency.service';
import { BudgetAnalysis, DepartmentBudget, QuarterTrend, DeptStat } from '../../core/budget/budget.models';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { PanelComponent } from '../../ui/panel.component';
import { AsyncComponent } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn, type DataTableSort } from '../../ui/data-table.component';
import { NoticeComponent, type NoticeTone } from '../../ui/notice.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { budgetAsyncState } from './budget-format';
import { BudgetAuditedComponent } from './budget-audited.component';
import { BudgetDemandsTableComponent } from './budget-demands-table.component';

const EVIDENCE: Record<string, { label: string; badge: BadgeVariants['variant'] }> = {
  source_linked: { label: 'Source-linked', badge: 'resolved' },
  mixed: { label: 'Partly linked', badge: 'pending' },
  evidence_missing: { label: 'Evidence missing', badge: 'critical' },
};

const INSIGHT_TONE: Record<string, NoticeTone> = { good: 'resolved', watch: 'warn', alert: 'critical', info: 'civic' };

export interface BudgetRanking {
  title: string;
  empty: string;
  tone: 'brand' | 'good' | 'warn';
  rows: DeptStat[];
}

/** True when a department's actuals may be shown (source-linked or partly linked). */
export function hasLinkedActuals(d: Pick<DepartmentBudget, 'actualsEvidenceStatus'>): boolean {
  return d.actualsEvidenceStatus === 'source_linked' || d.actualsEvidenceStatus === 'mixed';
}

/**
 * /budget/departments — mapped department allocations with source-linked
 * actuals (sortable `ui-data-table`, evidence badges), CAG's audited
 * given-vs-spent for every grant, analysis notices, KPI
 * tiles, the quarterly trend table and three rankings (helm progress bars).
 */
@Component({
  selector: 'app-budget-departments',
  standalone: true,
  imports: [
    RouterLink, HlmBadge, HlmProgress, HlmProgressIndicator, AsyncComponent, DataTableComponent, DataTableCellDirective,
    NoticeComponent, PanelComponent, SourceNoteComponent, StatTileComponent, BudgetAuditedComponent, BudgetDemandsTableComponent,
  ],
  providers: [provideLucideIcons(LucideInfo)],
  templateUrl: './budget-departments.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrls: ['./budget-common.css', './budget-departments.component.css'],
})
export class BudgetDepartmentsComponent {
  readonly store = inject(BudgetStateStore);
  readonly i18n = injectDashboardI18n();
  /** CAG's audited given-vs-spent per grant — the last closed year on file, whatever year is selected. */
  readonly audited = toSignal(inject(BudgetTransparencyService).appropriationAccounts().pipe(catchError(() => of(null))), { initialValue: null });
  readonly state = computed(() => budgetAsyncState(this.store));
  readonly sort = signal<DataTableSort | null>(null);
  readonly deptKey = (d: DepartmentBudget) => d.departmentSlug;
  readonly linked = hasLinkedActuals;

  readonly deptColumns = computed<DataTableColumn<DepartmentBudget>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    const actual = (f: (d: DepartmentBudget) => number) => (d: DepartmentBudget) => (hasLinkedActuals(d) ? f(d) : null);
    return [
      { key: 'department', header: t('Department'), sortable: true, value: (d) => d.departmentName },
      { key: 'allocated', header: t('Allocated'), sortable: true, align: 'end', value: (d) => (d.allocationStatus === 'published' ? d.allocated : null) },
      { key: 'income', header: t('Income'), sortable: true, align: 'end', value: actual((d) => d.sourceLinkedIncome) },
      { key: 'expenditure', header: t('Expenditure'), sortable: true, align: 'end', value: actual((d) => d.sourceLinkedSpentToDate) },
      { key: 'net', header: t('Net borrowing'), sortable: true, align: 'end', value: actual((d) => d.sourceLinkedBorrowed - d.sourceLinkedRepaid) },
      { key: 'evidence', header: t('Evidence'), value: (d) => d.actualsEvidenceStatus },
    ];
  });

  readonly quarterColumns = computed<DataTableColumn<QuarterTrend>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    const cr = (f: (q: QuarterTrend) => number) => (q: QuarterTrend) => this.store.formatCr(f(q));
    return [
      { key: 'quarter', header: t('Quarter'), value: (q) => `Q${q.quarter}` },
      { key: 'income', header: t('Income'), align: 'end', value: cr((q) => q.income) },
      { key: 'expenditure', header: t('Expenditure'), align: 'end', value: cr((q) => q.expenditure) },
      { key: 'borrowed', header: t('Borrowed'), align: 'end', value: cr((q) => q.debtRaised) },
      { key: 'repaid', header: t('Repaid'), align: 'end', value: cr((q) => q.debtRepaid) },
      { key: 'outstanding', header: t('Outstanding debt'), align: 'end', value: cr((q) => q.outstandingDebt) },
    ];
  });

  rankings(an: BudgetAnalysis): BudgetRanking[] {
    return [
      { title: 'Top spenders', empty: 'No spending yet.', tone: 'brand', rows: an.topSpenders },
      { title: 'Biggest debt reduction', empty: 'No repayments recorded.', tone: 'good', rows: an.biggestDebtReduction },
      { title: 'Biggest debt increase', empty: 'No new borrowing.', tone: 'warn', rows: an.biggestDebtIncrease },
    ];
  }

  /** Bar fill (4–100) relative to the largest value in the ranking. */
  rankValue(value: number, list: { value: number }[]): number {
    return parseFloat(this.store.rankWidth(value, list));
  }

  evidenceLabel(status: string): string {
    return EVIDENCE[status]?.label ?? 'Not reported';
  }

  evidenceBadge(status: string): BadgeVariants['variant'] {
    return EVIDENCE[status]?.badge ?? 'secondary';
  }

  insightTone(kind: string): NoticeTone {
    return INSIGHT_TONE[kind] ?? 'civic';
  }
}
