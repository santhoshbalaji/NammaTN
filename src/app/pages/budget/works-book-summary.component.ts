import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideExternalLink } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import type { BudgetWorkLine, DepartmentWorks } from '../../core/api/generated/models';
import { SourceNoteComponent, type SourceLink } from '../../ui/dashboard/source-note.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { ListCardComponent } from '../../ui/list-card.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { districtName, isTokenProvision, worksAmount } from './budget-works';

/**
 * A department's works book on its Budget & spending tab (Public Works,
 * Highways, Water Resources): the book's totals, its largest works by the
 * revised budget 2026-27, and a link to every line on /budget/works.
 *
 * Usage: `<app-works-book-summary [works]="page.works" />` (renders nothing for null).
 */
@Component({
  selector: 'app-works-book-summary',
  standalone: true,
  imports: [RouterLink, LucideExternalLink, HlmBadge, HlmButton, ListCardComponent, PanelComponent, SourceNoteComponent, StatTileComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styles: [`
    :host { display: block; min-width: 0; }
    .wb-body { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }
    .wb-kpis { display: grid; grid-template-columns: repeat(auto-fit, minmax(11rem, 1fr)); gap: var(--ds-space-sm); }
    .wb-kpis > ui-stat-tile { min-width: 0; }
    @media (max-width: 30rem) { .wb-kpis { grid-template-columns: 1fr 1fr; } }
    .wb-sub { margin: 0; font-size: var(--ds-text-card-title); font-weight: 700; color: var(--text-primary); }
    .wb-cards { display: flex; flex-direction: column; gap: var(--ds-space-xs); margin: 0; padding: 0; list-style: none; }
    .wb-amounts { margin: var(--ds-space-2xs) 0 0; font-size: var(--ds-text-meta); color: var(--text-secondary); font-variant-numeric: tabular-nums; }
    .wb-amounts strong { color: var(--text-brand); }
    .wb-link { display: inline-flex; align-items: center; gap: var(--ds-space-2xs); color: var(--text-brand); font-weight: 600; text-decoration: none; }
    .wb-link:hover { text-decoration: underline; }
    .wb-link svg { width: 0.8rem; height: 0.8rem; flex-shrink: 0; }
  `],
  template: `
    @if (works(); as w) {
      <ui-panel [level]="2" [title]="i18n.t('Works in the budget')" [count]="w.book.works"
        [description]="i18n.tf('Every work this department lists in its {year} works book (Publication {pub}), with what was spent so far and what this year’s budget gives it.', { year: '2026-27', pub: w.book.publication })">
        <a actions hlmBtn variant="outline" size="sm" routerLink="/budget/works" [queryParams]="{ pub: w.book.publication }">{{ i18n.t('All works') }}</a>
        <div class="wb-body">
          <div class="wb-kpis">
            <ui-stat-tile wrap [label]="i18n.t('Works listed')" [value]="w.book.works.toLocaleString('en-IN')"
              [hint]="i18n.tf('In {n} districts', { n: w.districts })" />
            <ui-stat-tile wrap [label]="i18n.t('Revised budget 2026-27')" [value]="amount(w.book.rbe2026)"
              [hint]="i18n.t('For these works, in the revised budget')" />
            <ui-stat-tile wrap [label]="i18n.t('Spent to 31 Mar 2025')" [value]="amount(w.book.spentTo2025)"
              [hint]="i18n.tf('Of {amount} estimated for these works', { amount: amount(w.book.estimate) })" />
            <ui-stat-tile wrap [label]="i18n.t('Account heads that add up')" [value]="w.book.headsReconciled + ' / ' + w.book.heads"
              [hint]="i18n.t('Works under a head match its printed total')" />
          </div>
          <h3 class="wb-sub">{{ i18n.t('Largest works this year') }}</h3>
          <ul class="wb-cards">
            @for (x of w.top; track x.id) {
              <li>
                <ui-list-card dense [title]="x.title" [level]="4">
                  <ng-container badges>
                    @if (token(x.rbe2026)) { <span hlmBadge variant="pending">{{ i18n.t('Token provision') }}</span> }
                  </ng-container>
                  <ng-container meta>
                    @if (x.division) { <span>{{ x.division }}</span> }
                    @if (x.districts.length) { <span>{{ districts(x) }}</span> }
                    <a class="wb-link" [href]="x.pageUrl" target="_blank" rel="noopener">{{ i18n.tf('PDF page {n}', { n: x.page }) }}
                      <svg lucideExternalLink aria-hidden="true"></svg></a>
                  </ng-container>
                  <p class="wb-amounts">
                    {{ i18n.t('Revised budget 2026-27') }} <strong>{{ amount(x.rbe2026) }}</strong>
                    · {{ i18n.t('Estimate') }} {{ amount(x.estimate) }} · {{ i18n.t('Spent to 31 Mar 2025') }} {{ amount(x.spentTo2025) }}
                  </p>
                </ui-list-card>
              </li>
            }
          </ul>
        </div>
        <ui-source-note foot compact [sources]="sources()"
          [coverage]="i18n.t('Read line by line from the Finance Department’s works books (₹ thousand as printed, shown in ₹). Every account head was checked against its printed total; the budget columns add up in all of them.')" />
      </ui-panel>
    }
  `,
})
export class WorksBookSummaryComponent {
  readonly i18n = injectDashboardI18n();
  readonly works = input<DepartmentWorks | null | undefined>(null);
  readonly sources = computed<SourceLink[]>(() => {
    const b = this.works()?.book;
    return b ? [{ label: `${this.i18n.t('Works book')} — ${this.i18n.t('Publication')} ${b.publication}`, href: b.sourceUrl }] : [];
  });

  amount(v: number | null | undefined): string { return worksAmount(v); }
  token(v: number | null | undefined): boolean { return isTokenProvision(v); }
  districts(w: BudgetWorkLine): string { return w.districts.map(districtName).join(', '); }
}
