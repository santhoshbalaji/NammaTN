import { Component, OnDestroy, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import {
  LucideZap, LucideHouse, LucideRadioTower, LucideFactory, LucideInbox,
  LucideChartBar, LucideMap, LucideUserPlus, LucideBuilding2, LucideWallet, LucideNetwork, LucideDatabase,
} from '@lucide/angular';
import { AuthService } from '../../core/auth/auth.service';
import { OfficialService } from '../../core/official/official.service';
import { OfficialAssignment } from '../../core/official/official.models';
import { ActingDepartmentService } from '../../core/portal/acting-department.service';
import { EnergyPortalService } from './energy-portal.service';
import { EnergyPortalContext, EnergyTier } from './energy-portal.models';
import {
  PortalShellComponent,
  PortalBrand,
  PortalChip,
  PortalNavItem,
} from '../../shared/portal-shell/portal-shell.component';

/**
 * Standalone shell for the Energy Operations Portal (/energy-portal).
 *
 * A thin wrapper over the shared <app-portal-shell>: it resolves the caller's
 * tier (ministry / circle / substation) into a single tone-coded scope chip and
 * supplies the Home/Substations/Generation/Issues/Insights/Map/People nav.
 * Energy officials hold the generic 'official' role scoped to the 'energy'
 * department, so Issues/Insights/Map reuse the shared scoped surfaces.
 */
@Component({
  selector: 'app-energy-portal-shell',
  imports: [PortalShellComponent],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <app-portal-shell
      [brand]="brand"
      accent="brand"
      [chips]="chips()"
      [navItems]="navItems()"
      navLabel="Energy portal navigation"
    />
  `,
})
export class EnergyPortalShellComponent implements OnInit, OnDestroy {
  private readonly portalService = inject(EnergyPortalService);
  private readonly official = inject(OfficialService);
  private readonly acting = inject(ActingDepartmentService);
  readonly auth = inject(AuthService);

  readonly context = signal<EnergyPortalContext | null>(null);
  readonly assignments = signal<OfficialAssignment[]>([]);
  readonly loading = signal(true);

  readonly isAdmin = computed(() => this.auth.hasRole('admin'));
  /** A state-level energy lead (no district, role_level='lead') — or an admin —
   *  may edit the department's common subpages (Organisation / Financials /
   *  Workforce), exactly as on the generic Department Portal shell. */
  readonly isStateLead = computed(() =>
    this.assignments().some((a) => a.roleLevel === 'lead' && !a.districtId)
  );
  readonly canEditDept = computed(() => this.isAdmin() || this.isStateLead());

  readonly brand: PortalBrand = {
    title: 'TN Energy',
    subtitle: 'Power Utility Operations',
    icon: LucideZap,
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
    { label: 'Home', link: '/energy-portal/home', icon: LucideHouse },
    { label: 'Substations', link: '/energy-portal/substations', icon: LucideRadioTower },
    { label: 'Generation', link: '/energy-portal/generation', icon: LucideFactory },
    { label: 'Issues', link: '/energy-portal/issues', icon: LucideInbox },
    { label: 'Insights', link: '/energy-portal/insights', icon: LucideChartBar },
    { label: 'Map', link: '/energy-portal/map', icon: LucideMap },
    { label: 'Data sources', link: '/energy-portal/sources', icon: LucideDatabase },
    { label: 'People', link: '/energy-portal/people', icon: LucideUserPlus, visible: this.canEditDept() },
    // Common editable subpages — leads / admin only (like the generic portal).
    // They tally into the Finance + HR Management roll-ups.
    { label: 'Organisation', link: '/energy-portal/organisation', icon: LucideBuilding2, visible: this.canEditDept() },
    { label: 'Financials', link: '/energy-portal/financials-report', icon: LucideWallet, visible: this.canEditDept() },
    { label: 'Workforce', link: '/energy-portal/workforce-strength', icon: LucideNetwork, visible: this.canEditDept() },
  ]);

  ngOnInit(): void {
    // Lock the common editable subpages (Organisation / Financials / Workforce,
    // reused verbatim from the generic portal) onto THIS department: they
    // resolve `ActingDepartmentService.slug()` first, so an admin — who otherwise
    // falls through to the first department in the catalog — edits Energy, not a
    // random department. For a real energy lead this is a no-op (they already
    // resolve energy from their own assignment), and it never appends a
    // ?department param for non-admins, so the scoped Issues/Insights/Map feeds
    // are unaffected.
    this.acting.set('energy');
    this.portalService.me().subscribe({
      next: (ctx) => {
        this.context.set(ctx);
        this.loading.set(false);
      },
      error: () => this.loading.set(false),
    });
    // Resolve the caller's own assignments to gate the editable subpages the
    // same way the generic Department Portal shell does (state-lead / admin).
    this.official.myAssignments().subscribe({
      next: (r) => this.assignments.set(r.assignments ?? []),
      error: () => {},
    });
  }

  ngOnDestroy(): void {
    // Don't leak the acting department to other surfaces once we leave the portal.
    this.acting.clear();
  }

  private tierLabel(tier: EnergyTier): string {
    switch (tier) {
      case 'ministry': return 'Ministry';
      case 'circle': return 'Circle';
      case 'substation': return 'Substation';
    }
  }

  private tierTone(tier: EnergyTier): PortalChip['tone'] {
    switch (tier) {
      case 'ministry': return 'brand';
      case 'circle': return 'caution';
      case 'substation': return 'good';
    }
  }
}
