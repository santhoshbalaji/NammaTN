import { Component, DestroyRef, OnDestroy, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { NavigationEnd, Router } from '@angular/router';
import { filter } from 'rxjs/operators';
import {
  LucideShield, LucideLayoutDashboard, LucideInbox, LucideUsers, LucideChartBar, LucideMap,
  LucideBuilding2, LucideWallet, LucideNetwork,
} from '@lucide/angular';
import { PoliceService } from '../../core/police/police.service';
import { AuthService } from '../../core/auth/auth.service';
import { OfficialService } from '../../core/official/official.service';
import { OfficialAssignment } from '../../core/official/official.models';
import { PoliceAssignment } from '../../core/police/police.models';
import { ActingDepartmentService } from '../../core/portal/acting-department.service';
import { I18nService } from '../../core/i18n/i18n.service';
import {
  PortalShellComponent,
  PortalBrand,
  PortalChip,
  PortalNavItem,
} from '../../shared/portal-shell/portal-shell.component';

/**
 * Standalone shell for the Police Operations Portal (/police-portal).
 *
 * A thin wrapper over the shared <app-portal-shell> on the crimson `brand`
 * accent. It projects the shared theme toggle into [portalExtras] (which also
 * boots ThemeService so the standalone route themes correctly), renders custom
 * per-assignment scope chips, gates the nav by officer/state-admin, and keeps
 * the non-officer landing redirect.
 *
 * Home / Routed Issues show only to officers/admins (isPolice); People only to
 * state-command officers (isStateAdmin); Crime Insights shows to everyone the
 * route guard admits.
 */
@Component({
  selector: 'app-police-portal-shell',
  imports: [PortalShellComponent],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <app-portal-shell
      accent="brand"
      [brand]="brand()"
      [chips]="chips()"
      [navItems]="navItems()"
      [navLabel]="i18n.t('Police portal navigation')"
    />
  `,
})
export class PolicePortalShellComponent implements OnInit, OnDestroy {
  private readonly policeService = inject(PoliceService);
  private readonly auth = inject(AuthService);
  private readonly official = inject(OfficialService);
  private readonly router = inject(Router);
  private readonly acting = inject(ActingDepartmentService);
  private readonly destroyRef = inject(DestroyRef);
  readonly i18n = inject(I18nService);

  readonly isAdmin = computed(() => this.auth.hasRole('admin'));
  /** Official (non-police) assignments — used to detect a provisioned 'home'
   *  department lead who may edit the Home dept's common subpages. */
  readonly officialAssignments = signal<OfficialAssignment[]>([]);
  /** A state-level lead of the Home department (the Police portal's dept) — or an
   *  admin — may edit its Organisation / Financials / Workforce. Provision via
   *  POST /admin/officials {departmentSlug:'home', roleLevel:'lead'} (that also
   *  grants the 'police' role so they land here). */
  readonly isHomeLead = computed(() =>
    this.officialAssignments().some((a) => a.roleLevel === 'lead' && !a.districtId && a.departmentSlug === 'home')
  );
  readonly canEditDept = computed(() => this.isAdmin() || this.isHomeLead());

  readonly assignments = signal<PoliceAssignment[]>([]);
  /** Flips true once the assignments fetch has settled, so the non-officer
   *  landing redirect fires only after we actually know. */
  private readonly assignmentsLoaded = signal(false);

  /** At least one active state-scope assignment. */
  readonly isStateAdmin = computed(() =>
    this.assignments().some((a) => a.active && a.scope === 'state')
  );

  /** An actual officer or a platform admin — active assignment, `police`, or
   *  `admin`. Gates Home / Routed Issues (both degrade to empty for callers
   *  with no assignment). */
  readonly isPolice = computed(
    () =>
      this.assignments().some((a) => a.active) ||
      this.auth.hasRole('police') ||
      this.auth.hasRole('admin')
  );

  readonly brand = computed<PortalBrand>(() => ({
    title: this.i18n.t('NammaTN Police'),
    subtitle: this.i18n.t('Operations Portal'),
    icon: LucideShield,
  }));

  readonly chips = computed<PortalChip[]>(() =>
    this.assignments().map((a) => ({ label: this.scopeLabel(a) }))
  );

  readonly navItems = computed<PortalNavItem[]>(() => [
    { label: this.i18n.t('Home'), link: '/police-portal/home', icon: LucideLayoutDashboard, visible: this.isPolice() },
    { label: this.i18n.t('Routed Issues'), link: '/police-portal/issues', icon: LucideInbox, visible: this.isPolice() },
    { label: this.i18n.t('Crime Insights'), link: '/police-portal/crime-insights', icon: LucideChartBar },
    { label: this.i18n.t('Insights'), link: '/police-portal/insights', icon: LucideChartBar, visible: this.isPolice() },
    { label: this.i18n.t('Map'), link: '/police-portal/map', icon: LucideMap, visible: this.isPolice() },
    { label: this.i18n.t('People'), link: '/police-portal/people', icon: LucideUsers, visible: this.isStateAdmin() },
    // Common editable subpages — the Home (Prohibition & Excise) department's own
    // Organisation / Financials / Workforce. Police officers live in
    // police_assignments (not official_assignments), so none is a 'home'
    // department lead — these are admin-only (an admin edits the Home department),
    // locked to 'home' by the shell. Backend re-checks every write.
    { label: this.i18n.t('Organisation'), link: '/police-portal/organisation', icon: LucideBuilding2, visible: this.canEditDept() },
    { label: this.i18n.t('Financials'), link: '/police-portal/financials-report', icon: LucideWallet, visible: this.canEditDept() },
    { label: this.i18n.t('Workforce'), link: '/police-portal/workforce-strength', icon: LucideNetwork, visible: this.canEditDept() },
  ]);

  ngOnInit(): void {
    // Lock the reused editors onto the Home department (police's parent dept) —
    // but ONLY while viewing a subpage, so an admin edits Home there without the
    // acting-department bleeding into the operational Insights/Map tabs (which
    // read the shared PortalService and DO honour the acting department for
    // admins). Set on nav and on first load.
    this.syncActingDept();
    this.router.events
      .pipe(filter((e) => e instanceof NavigationEnd), takeUntilDestroyed(this.destroyRef))
      .subscribe(() => this.syncActingDept());
    this.policeService.policeAssignments().subscribe({
      next: (r) => {
        this.assignments.set(r.assignments ?? []);
        this.settleLanding();
      },
      error: () => this.settleLanding(),
    });
    // A provisioned 'home' department lead (official assignment) may edit the
    // Home dept's Organisation/Financials/Workforce here. Returns [] for a plain
    // police officer (no 'official' role), so the tabs stay admin-only for them.
    this.official.myAssignments().subscribe({
      next: (r) => this.officialAssignments.set(r.assignments ?? []),
      error: () => {},
    });
  }

  private static readonly SUBPAGE_RE = /\/police-portal\/(organisation|financials-report|workforce-strength)/;

  private syncActingDept(): void {
    this.acting.set(PolicePortalShellComponent.SUBPAGE_RE.test(this.router.url) ? 'home' : null);
  }

  ngOnDestroy(): void {
    this.acting.clear();
  }

  /** Non-officer portal users (crime_insights / admin with no police
   *  assignment) land on Crime Insights instead of the empty officer Home. */
  private settleLanding(): void {
    if (this.assignmentsLoaded()) return;
    this.assignmentsLoaded.set(true);
    if (this.isPolice()) return;
    if (this.router.url === '/police-portal' || this.router.url.startsWith('/police-portal/home')) {
      this.router.navigate(['/police-portal/crime-insights']);
    }
  }

  /** Human-readable label for a single assignment. */
  private scopeLabel(a: PoliceAssignment): string {
    if (a.displayLabel) return a.displayLabel;
    switch (a.scope) {
      case 'state':
        return this.i18n.t('State command');
      case 'station':
        return a.stationName ? `${this.i18n.t('Station')} — ${a.stationName}` : this.i18n.t('Station');
      case 'unit':
        return a.unitName ? `${this.i18n.t('Unit')} — ${a.unitName}` : this.i18n.t('Unit');
      case 'wing':
        return a.wingSlug ? `${this.i18n.t('Wing')} — ${a.wingSlug.toUpperCase()}` : this.i18n.t('Wing');
      default:
        return a.scope;
    }
  }
}
