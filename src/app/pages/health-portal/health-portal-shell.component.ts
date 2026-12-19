import { Component, OnDestroy, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import {
  LucideHeartPulse, LucideBed, LucideUserPlus, LucideInbox, LucideHouse, LucideChartBar, LucideMap,
  LucideBuilding2, LucideWallet, LucideNetwork,
} from '@lucide/angular';
import { AuthService } from '../../core/auth/auth.service';
import { OfficialService } from '../../core/official/official.service';
import { OfficialAssignment } from '../../core/official/official.models';
import { ActingDepartmentService } from '../../core/portal/acting-department.service';
import { HealthPortalService } from './health-portal.service';
import { PortalContext } from './health-portal.models';
import {
  PortalShellComponent,
  PortalBrand,
  PortalChip,
  PortalNavItem,
} from '../../shared/portal-shell/portal-shell.component';

/**
 * Standalone shell for the Health Operations Portal (/health-portal).
 *
 * A thin wrapper over the shared <app-portal-shell>: it resolves the caller's
 * tier (ministry/district/hospital) into a single tone-coded scope chip and
 * supplies the Home/Hospitals/People/Issues nav (People hidden for the hospital
 * tier). Health pages centre themselves, so the shell content is flush.
 */
@Component({
  selector: 'app-health-portal-shell',
  imports: [PortalShellComponent],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <app-portal-shell
      [brand]="brand"
      [chips]="chips()"
      [navItems]="navItems()"
      navLabel="Health portal navigation"
    />
  `,
})
export class HealthPortalShellComponent implements OnInit, OnDestroy {
  private readonly portalService = inject(HealthPortalService);
  private readonly official = inject(OfficialService);
  private readonly acting = inject(ActingDepartmentService);
  readonly auth = inject(AuthService);

  readonly context = signal<PortalContext | null>(null);
  readonly assignments = signal<OfficialAssignment[]>([]);
  readonly loading = signal(true);

  readonly isAdmin = computed(() => this.auth.hasRole('admin'));
  /** A state-level Health lead (no district, role_level='lead') — or an admin —
   *  may edit the department's common subpages (Organisation / Financials /
   *  Workforce), exactly as on the generic Department Portal shell. */
  readonly isHealthLead = computed(() =>
    this.assignments().some((a) => a.roleLevel === 'lead' && !a.districtId && a.departmentSlug === 'health')
  );
  readonly canEditDept = computed(() => this.isAdmin() || this.isHealthLead());

  readonly brand: PortalBrand = {
    title: 'TN Health',
    subtitle: 'Hospital Operations',
    icon: LucideHeartPulse,
  };

  readonly chips = computed<PortalChip[]>(() => {
    const ctx = this.context();
    if (ctx) {
      const label = ctx.scopeLabel
        ? `${this.tierLabel(ctx.tier)} · ${ctx.scopeLabel}`
        : this.tierLabel(ctx.tier);
      return [{ label, tone: this.tierTone(ctx.tier) }];
    }
    if (this.loading()) return [{ label: 'Loading…', tone: 'muted' }];
    return [];
  });

  readonly navItems = computed<PortalNavItem[]>(() => [
    { label: 'Home', link: '/health-portal/home', icon: LucideHouse },
    { label: 'Hospitals', link: '/health-portal/hospitals', icon: LucideBed },
    {
      label: 'People',
      link: '/health-portal/people',
      icon: LucideUserPlus,
      visible: this.context()?.tier !== 'hospital',
    },
    { label: 'Issues', link: '/health-portal/issues', icon: LucideInbox },
    { label: 'Insights', link: '/health-portal/insights', icon: LucideChartBar },
    { label: 'Map', link: '/health-portal/map', icon: LucideMap },
    // Common editable subpages — reuse the generic Department Portal editors,
    // locked to the Health department; nav-gated to the Health state-lead / admin.
    // They tally into the Finance + HR Management roll-ups.
    { label: 'Organisation', link: '/health-portal/organisation', icon: LucideBuilding2, visible: this.canEditDept() },
    { label: 'Financials', link: '/health-portal/financials-report', icon: LucideWallet, visible: this.canEditDept() },
    { label: 'Workforce', link: '/health-portal/workforce-strength', icon: LucideNetwork, visible: this.canEditDept() },
  ]);

  ngOnInit(): void {
    // Lock the reused Organisation/Financials/Workforce editors onto Health, so
    // an admin edits Health (not the first department in the catalog). A real
    // Health lead already resolves Health from their own assignment; this never
    // appends a ?department param for non-admins, so the Health-tier feeds
    // (HealthPortalService) are untouched.
    this.acting.set('health');
    this.portalService.me().subscribe({
      next: (ctx) => {
        this.context.set(ctx);
        this.loading.set(false);
      },
      error: () => this.loading.set(false),
    });
    this.official.myAssignments().subscribe({
      next: (r) => this.assignments.set(r.assignments ?? []),
      error: () => {},
    });
  }

  ngOnDestroy(): void {
    this.acting.clear();
  }

  private tierLabel(tier: 'ministry' | 'district' | 'hospital'): string {
    switch (tier) {
      case 'ministry': return 'Ministry';
      case 'district': return 'District';
      case 'hospital': return 'Hospital';
    }
  }

  private tierTone(tier: 'ministry' | 'district' | 'hospital'): PortalChip['tone'] {
    switch (tier) {
      case 'ministry': return 'brand';
      case 'district': return 'caution';
      case 'hospital': return 'good';
    }
  }
}
