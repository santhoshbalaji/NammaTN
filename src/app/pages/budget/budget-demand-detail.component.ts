import { ChangeDetectionStrategy, Component, DestroyRef, computed, effect, inject, signal } from '@angular/core';
import { takeUntilDestroyed, toSignal } from '@angular/core/rxjs-interop';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { map } from 'rxjs';
import { BudgetStateStore } from '../../core/budget/budget-state.store';
import { BudgetTransparencyService } from '../../core/budget/budget-transparency.service';
import type { BudgetDemandDetail, BudgetDemandHead, BudgetDemandUnit } from '../../core/budget/budget-transparency.models';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent, type SourceLink } from '../../ui/dashboard/source-note.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { demandTitle } from './budget-demands-table.component';

/**
 * /budget/demands/:demandNo — one demand for grants from its official book:
 * gross revenue / capital / loans, heads of department (who spends it) and the
 * net expenditure by major head across four years (Accounts 2024-25, RE
 * 2025-26, Interim BE 2026-27, Revised BE 2026-27).
 */
@Component({
  selector: 'app-budget-demand-detail',
  standalone: true,
  imports: [RouterLink, AsyncComponent, DataTableComponent, DataTableCellDirective, PanelComponent, SourceNoteComponent, StatTileComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrls: ['./budget-common.css'],
  styles: [`
    .bdd-head { display: flex; flex-direction: column; gap: var(--ds-space-xs); min-width: 0; }
    .bdd-back { color: var(--text-brand); font-weight: 600; text-decoration: none; font-size: var(--ds-text-meta); }
    .bdd-back:hover { text-decoration: underline; }
    .bdd-title { margin: 0; font-size: var(--ds-text-h3, 1.25rem); color: var(--text-primary); overflow-wrap: anywhere; }
    .bdd-meta { margin: 0; color: var(--text-secondary); font-size: var(--ds-text-meta); }
    .bdd-meta a { color: var(--text-brand); }
  `],
  template: `
    <ui-async [state]="state()" skeleton="cards" [skeletonRows]="3"
      [errorText]="i18n.t('Could not load this demand.')" [emptyText]="i18n.t('No such demand in the RBE 2026-27 books.')" (retry)="load()">
      @if (demand(); as d) {
        <div class="db-body">
          <div class="bdd-head">
            <a class="bdd-back" routerLink="/budget/departments">← {{ i18n.t('All demands') }}</a>
            <h2 class="bdd-title">{{ i18n.t('Demand') }} {{ d.demandNo }} · {{ title(d.demandTitle) }}</h2>
            <p class="bdd-meta">
              @if (d.statewideCharge) {
                {{ i18n.t('Statewide charge administered by the Finance Department') }}
              } @else {
                {{ i18n.t('Administered by') }}
                <a [routerLink]="['/departments', d.departmentSlug, 'dashboard']">{{ d.departmentName }}</a>
              }
            </p>
          </div>

          <div class="db-kpis">
            <ui-stat-tile wrap [label]="i18n.t('Total (RBE 2026-27)')" [value]="store.formatCr(d.bookTotal)" />
            <ui-stat-tile wrap [label]="i18n.t('Revenue')" [value]="store.formatCr(d.bookRevenue)" />
            <ui-stat-tile wrap [label]="i18n.t('Capital')" [value]="store.formatCr(d.bookCapital)" />
            <ui-stat-tile wrap [label]="i18n.t('Loans')" [value]="store.formatCr(d.bookLoan)" />
            <ui-stat-tile wrap [label]="i18n.t('Charged (not voted)')" [value]="store.formatCr(d.bookCharged)"
              [hint]="i18n.t('Spent without an Assembly vote, e.g. debt and constitutional posts')" />
          </div>

          <ui-panel [level]="2" [title]="i18n.t('Four-year trend (net expenditure)')">
            <div class="db-kpis">
              <ui-stat-tile wrap [label]="i18n.t('Accounts 2024-25')" [value]="store.formatCr(d.netAccounts2024_25)" />
              <ui-stat-tile wrap [label]="i18n.t('Revised Estimate 2025-26')" [value]="store.formatCr(d.netRe2025_26)" />
              <ui-stat-tile wrap [label]="i18n.t('Interim Budget 2026-27')" [value]="store.formatCr(d.netIbe2026_27)" />
              <ui-stat-tile wrap [label]="i18n.t('Revised Budget 2026-27')" [value]="store.formatCr(d.netRbe2026_27)" />
            </div>
          </ui-panel>

          @if (d.units.length) {
            <ui-panel [level]="2" [title]="i18n.t('Heads of department')" [count]="d.units.length">
              <ui-data-table [columns]="unitColumns()" [rows]="d.units" [paginate]="false" [caption]="i18n.t('Heads of department')">
                <ng-template uiCell="revenue" let-u><span class="num">{{ store.formatCr(u.votedRevenue) }}</span></ng-template>
                <ng-template uiCell="capital" let-u><span class="num">{{ store.formatCr(u.votedCapital) }}</span></ng-template>
                <ng-template uiCell="total" let-u><strong class="num">{{ store.formatCr(u.total) }}</strong></ng-template>
              </ui-data-table>
            </ui-panel>
          }

          @if (d.majorHeads.length) {
            <ui-panel [level]="2" [title]="i18n.t('By major head (net)')" [count]="d.majorHeads.length">
              <ui-data-table [columns]="headColumns()" [rows]="d.majorHeads" [paginate]="false" [caption]="i18n.t('By major head (net)')" />
            </ui-panel>
          }

          <ui-source-note foot compact asOf="RBE 2026-27" [sources]="sources(d)"
            [coverage]="i18n.t('Gross amounts from the demand book\\'s estimate box; the four-year trend is the book\\'s net expenditure (after recoveries). Head-of-department rows add up to the demand total.')" />
        </div>
      }
    </ui-async>
  `,
})
export class BudgetDemandDetailComponent {
  readonly store = inject(BudgetStateStore);
  readonly i18n = injectDashboardI18n();
  private readonly service = inject(BudgetTransparencyService);
  private readonly destroyRef = inject(DestroyRef);

  readonly demandNo = toSignal(inject(ActivatedRoute).paramMap.pipe(map((p) => p.get('demandNo') ?? '')), { initialValue: '' });
  readonly demand = signal<BudgetDemandDetail | null>(null);
  private readonly status = signal<AsyncState>('loading');
  readonly state = computed<AsyncState>(() => this.status());
  readonly title = demandTitle;

  constructor() {
    effect(() => {
      if (this.demandNo()) this.load();
    });
  }

  load(): void {
    const no = Number(this.demandNo());
    if (!Number.isInteger(no) || no < 1) {
      this.status.set('empty');
      return;
    }
    this.status.set('loading');
    this.service.demand(no, '2026-27').pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: (d) => { this.demand.set(d); this.status.set('ready'); },
      error: (e) => { this.demand.set(null); this.status.set(e?.status === 404 ? 'empty' : 'error'); },
    });
  }

  readonly unitColumns = computed<DataTableColumn<BudgetDemandUnit>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    return [
      { key: 'name', header: t('Head of department'), value: (u) => u.name },
      { key: 'revenue', header: t('Revenue'), align: 'end', value: (u) => u.votedRevenue },
      { key: 'capital', header: t('Capital'), align: 'end', value: (u) => u.votedCapital },
      { key: 'total', header: t('Total (incl. loans and charged)'), align: 'end', value: (u) => u.total },
      { key: 'pages', header: t('Book pages'), align: 'end', value: (u) => u.sourcePages },
    ];
  });

  readonly headColumns = computed<DataTableColumn<BudgetDemandHead>[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    const cr = (f: (h: BudgetDemandHead) => number) => (h: BudgetDemandHead) => this.store.formatCr(f(h));
    return [
      { key: 'head', header: t('Major head'), value: (h) => `${h.majorHead} · ${h.name}` },
      { key: 'acc', header: t('Accounts 2024-25'), align: 'end', value: cr((h) => h.accounts2024_25) },
      { key: 're', header: t('RE 2025-26'), align: 'end', value: cr((h) => h.re2025_26) },
      { key: 'ibe', header: t('IBE 2026-27'), align: 'end', value: cr((h) => h.ibe2026_27) },
      { key: 'rbe', header: t('RBE 2026-27'), align: 'end', value: cr((h) => h.rbe2026_27) },
    ];
  });

  sources(d: BudgetDemandDetail): SourceLink[] {
    return [{ label: `${this.i18n.t('Demand book')} ${d.demandNo}`, href: d.sourceUrl }];
  }
}
