import { Component, OnDestroy, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  LucideLayoutDashboard,
  LucideChartArea,
  LucideBuilding,
  LucideCalendarRange,
  LucideBarChart2,
  LucideTrendingUp,
  LucideBuilding2,
  LucideWallet,
  LucideNetwork,
} from '@lucide/angular';
import { BudgetStateStore } from '../../core/budget/budget-state.store';
import { AuthService } from '../../core/auth/auth.service';
import { OfficialService } from '../../core/official/official.service';
import { OfficialAssignment } from '../../core/official/official.models';
import { ActingDepartmentService } from '../../core/portal/acting-department.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { HlmSkeleton } from '@spartan-ng/helm/skeleton';
import { SelectDirective } from '../../ui/select.directive';
import {
  PortalShellComponent,
  PortalBrand,
  PortalNavItem,
} from '../../shared/portal-shell/portal-shell.component';

/**
 * Standalone shell for the Finance Portal (/finance-portal).
 *
 * A thin wrapper over the shared <app-portal-shell>. Finance has no scope chips;
 * instead it projects a global financial-year selector into the [portalExtras]
 * header slot (persisted in BudgetStateStore across all sub-pages). The Citizen
 * view link is admin-only.
 */
@Component({
  selector: 'app-finance-portal-shell',
  imports: [FormsModule, PortalShellComponent, SelectDirective, HlmSkeleton],
  template: `
    <app-portal-shell
      [brand]="brand"
      [navItems]="navItems()"
      citizenLink="admin"
      [navLabel]="i18n.t('Finance portal sections')"
    >
      <div portalExtras class="fp-fy">
        <label for="fp-fy" class="fp-fy__label">{{ i18n.t('Financial year') }}</label>
        @if (years().length) {
          <select hlmSelect id="fp-fy" class="fp-fy__select"
            [ngModel]="selectedYear()" (ngModelChange)="onYearChange($event)">
            @for (y of years(); track y) {
              <option [value]="y">{{ store.draftYears().has(y) ? y + ' · ' + i18n.t('draft') : y }}</option>
            }
          </select>
        } @else {
          <span hlmSkeleton class="fp-fy__skel" [attr.aria-label]="i18n.t('Loading…')"></span>
        }
      </div>
    </app-portal-shell>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .fp-fy { display: inline-flex; align-items: center; gap: var(--ds-space-xs); }
    .fp-fy__label {
      font-size: var(--ds-text-label); font-weight: 600; color: var(--text-secondary); white-space: nowrap;
    }
    .fp-fy__select { width: auto; padding-block: 0.3rem; font-weight: 600; }
    .fp-fy__skel { display: block; width: 5.5rem; height: 1.9rem; border-radius: var(--ds-radius-md); background: var(--surface-muted); }
    @media (max-width: 640px) { .fp-fy__label { display: none; } }
  `],
})
export class FinancePortalShellComponent implements OnInit, OnDestroy {
  readonly store = inject(BudgetStateStore);
  readonly i18n = inject(I18nService);
  private readonly auth = inject(AuthService);
  private readonly official = inject(OfficialService);
  private readonly acting = inject(ActingDepartmentService);

  readonly assignments = signal<OfficialAssignment[]>([]);
  readonly isAdmin = computed(() => this.auth.hasRole('admin'));
  /** A state-level Finance lead (no district, role_level='lead') — or an admin —
   *  may edit the Finance department's own Organisation / Financials / Workforce.
   *  Finance portal users today hold only the 'finance' role (no lead assignment),
   *  so in practice these tabs are admin-only until a Finance lead is provisioned. */
  readonly isFinanceLead = computed(() =>
    this.assignments().some((a) => a.roleLevel === 'lead' && !a.districtId && a.departmentSlug === 'finance')
  );
  readonly canEditDept = computed(() => this.isAdmin() || this.isFinanceLead());

  readonly brand: PortalBrand = {
    title: this.i18n.t('Finance Portal'),
    subtitle: this.i18n.t('Tamil Nadu'),
    logoSrc: 'assets/logo/logo-mark.svg?v=cs1',
  };

  readonly navItems = computed<PortalNavItem[]>(() => [
    { label: this.i18n.t('Home'), link: '/finance-portal', icon: LucideLayoutDashboard, exact: true },
    { label: this.i18n.t('State position'), link: '/finance-portal/state-position', icon: LucideChartArea, exact: true },
    { label: this.i18n.t('Departments'), link: '/finance-portal/departments', icon: LucideBuilding, exact: true },
    { label: this.i18n.t('Quarterly'), link: '/finance-portal/quarterly', icon: LucideCalendarRange, exact: true },
    { label: this.i18n.t('Schemes'), link: '/finance-portal/schemes', icon: LucideBarChart2, exact: true },
    { label: this.i18n.t('Trends'), link: '/finance-portal/trends', icon: LucideTrendingUp, exact: true },
    // Common editable subpages — reuse the generic Department Portal editors,
    // locked to the Finance department; nav-gated to the Finance lead / admin.
    { label: this.i18n.t('Organisation'), link: '/finance-portal/organisation', icon: LucideBuilding2, exact: true, visible: this.canEditDept() },
    { label: this.i18n.t('Financials'), link: '/finance-portal/financials-report', icon: LucideWallet, exact: true, visible: this.canEditDept() },
    { label: this.i18n.t('Workforce'), link: '/finance-portal/workforce-strength', icon: LucideNetwork, exact: true, visible: this.canEditDept() },
  ]);

  readonly selectedYear = computed(() => this.store.selectedYear());
  readonly years = computed(() => this.store.years());

  ngOnInit(): void {
    // The portal edits the full figures and works on years cloned forward
    // before they are published; runs before the child pages call store.init().
    this.store.setStaffMode(true);
    // Lock the reused editors onto the Finance department (an admin otherwise
    // edits the first department in the catalog). Never appends ?department for
    // non-admins, so the Finance portal's own budget surfaces are untouched.
    this.acting.set('finance');
    this.official.myAssignments().subscribe({
      next: (r) => this.assignments.set(r.assignments ?? []),
      error: () => {},
    });
  }

  ngOnDestroy(): void {
    this.acting.clear();
  }

  onYearChange(year: string): void {
    this.store.setYear(year);
  }
}
