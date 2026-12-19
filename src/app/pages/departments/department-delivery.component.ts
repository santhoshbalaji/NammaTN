import { ChangeDetectionStrategy, Component, computed, effect, inject, input, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { catchError, forkJoin, of } from 'rxjs';
import { HlmBadge } from '@spartan-ng/helm/badge';
import type { Commitment, DepartmentAnnouncements } from '../../core/announcements/announcements.models';
import { AnnouncementsService } from '../../core/announcements/announcements.service';
import { DELIVERY_STAGES, stageDef } from '../../core/announcements/delivery-stages';
import type { BudgetAnnouncement } from '../../core/budget/budget-transparency.models';
import { BudgetTransparencyService } from '../../core/budget/budget-transparency.service';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';

/**
 * `app-department-delivery` — a department's pledges with their delivery
 * stage, and its budget announcements counted by stage. Stages come from
 * dated official documents (no grade); the full record is on /announcements.
 */
@Component({
  selector: 'app-department-delivery',
  imports: [RouterLink, HlmBadge],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @if (pledges().length || budget().length) {
      <div class="dd">
        @if (pledges().length) {
          <div class="dd-block">
            <h3 class="dd-h">{{ i18n.tf('Pledges for this department ({n})', { n: pledges().length }) }}</h3>
            <ul class="dd-list">
              @for (c of pledges(); track c.id) {
                <li>
                  <span hlmBadge variant="outline" class="dd-stage"><i [style.background]="color(c.stage)" aria-hidden="true"></i>{{ label(c.stage) }}</span>
                  <a [routerLink]="['/announcements']" [queryParams]="{ type: 'commitment', department: slug() }">{{ c.title }}</a>
                </li>
              }
            </ul>
          </div>
        }
        @if (budget().length) {
          <div class="dd-block">
            <h3 class="dd-h">{{ i18n.tf('Budget {year} announcements ({n})', { year: year(), n: budget().length }) }}</h3>
            <ul class="dd-chips">
              @for (s of budgetStages(); track s.key) {
                <li><i [style.background]="s.color" aria-hidden="true"></i>{{ s.name }} <b>{{ s.n }}</b></li>
              }
            </ul>
            <a class="dd-link" [routerLink]="['/announcements']" [queryParams]="{ type: 'budget', department: slug() }">{{ i18n.t('See each announcement and its official steps') }} →</a>
          </div>
        }
        <p class="dd-note">{{ i18n.t('A stage is the latest step shown by a dated government document. It is not a score.') }}</p>
      </div>
    }
  `,
  styles: [`
    :host { display: block; }
    .dd { display: flex; flex-direction: column; gap: var(--ds-space-sm); }
    .dd-block { display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    .dd-h { margin: 0; font-size: var(--ds-text-label); font-weight: 700; color: var(--text-primary); }
    .dd-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-2xs); }
    .dd-list li { display: flex; align-items: center; gap: var(--ds-space-xs); flex-wrap: wrap; font-size: var(--ds-text-body); }
    .dd-list a, .dd-link { color: var(--text-brand); text-decoration: none; }
    .dd-list a:hover, .dd-link:hover { text-decoration: underline; }
    .dd-stage { gap: 0.35rem; flex-shrink: 0; }
    .dd-stage i, .dd-chips i { display: inline-block; width: 0.55rem; height: 0.55rem; border-radius: 2px; }
    .dd-chips { list-style: none; margin: 0; padding: 0; display: flex; flex-wrap: wrap; gap: var(--ds-space-2xs) var(--ds-space-md); font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .dd-chips li { display: inline-flex; align-items: center; gap: 0.35rem; }
    .dd-chips b { color: var(--text-primary); }
    .dd-link { font-size: var(--ds-text-meta); font-weight: 600; }
    .dd-note { margin: 0; font-size: var(--ds-text-meta); color: var(--text-muted); }
  `],
})
export class DepartmentDeliveryComponent {
  readonly i18n = injectDashboardI18n();
  private readonly announcements = inject(AnnouncementsService);
  private readonly budgetApi = inject(BudgetTransparencyService);

  /** Department slug. */
  readonly slug = input.required<string>();
  readonly year = input('2026-27');

  readonly pledges = signal<Commitment[]>([]);
  readonly budget = signal<BudgetAnnouncement[]>([]);

  readonly budgetStages = computed(() => {
    const counts = new Map<string, number>();
    for (const a of this.budget()) {
      const k = a.stage ?? (a.currentYearProvision != null ? 'funded' : 'announced');
      counts.set(k, (counts.get(k) ?? 0) + 1);
    }
    return DELIVERY_STAGES.filter((s) => counts.get(s.key)).map((s) => ({
      key: s.key, color: s.color, n: counts.get(s.key) ?? 0, name: this.i18n.lang() === 'ta' ? s.labelTa : s.label,
    }));
  });

  constructor() {
    effect((onCleanup) => {
      const slug = this.slug();
      const sub = forkJoin({
        dept: this.announcements.department(slug).pipe(catchError(() => of(null as DepartmentAnnouncements | null))),
        budget: this.budgetApi.announcements(this.year(), slug).pipe(catchError(() => of([] as BudgetAnnouncement[]))),
      }).subscribe(({ dept, budget }) => {
        this.pledges.set(dept?.commitments ?? []);
        this.budget.set(budget);
      });
      onCleanup(() => sub.unsubscribe());
    });
  }

  label = (k?: string) => (this.i18n.lang() === 'ta' ? stageDef(k).labelTa : stageDef(k).label);
  color = (k?: string) => stageDef(k).color;
}
