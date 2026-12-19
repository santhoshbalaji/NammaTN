import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { ActivatedRoute } from '@angular/router';
import { LucideLandmark, LucideHouse, LucideInbox, LucideUsers, LucideChartBar, LucideMap, LucideDroplets, LucideCloudRain, LucidePickaxe, LucideShieldAlert, LucideNetwork, LucideBriefcase, LucideAward, LucideWallet, LucideBuilding2 } from '@lucide/angular';
import { AuthService } from '../../core/auth/auth.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { OfficialService } from '../../core/official/official.service';
import { OfficialAssignment } from '../../core/official/official.models';
import { ActingDepartmentService } from '../../core/portal/acting-department.service';
import {
  PortalShellComponent,
  PortalBrand,
  PortalChip,
  PortalNavItem,
} from '../../shared/portal-shell/portal-shell.component';

/**
 * Standalone shell for the Department Portal (/department-portal) — the generic
 * triage workspace for the ~40 departments that aren't Police/Health/Finance.
 *
 * A thin wrapper over the shared <app-portal-shell>: it supplies the brand, the
 * per-assignment scope chips, and the Home/Issues/People nav (People admin-only);
 * all header/nav chrome lives in the shared shell.
 */
@Component({
  selector: 'app-department-portal-shell',
  imports: [PortalShellComponent],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <app-portal-shell
      [brand]="brand"
      [chips]="chips()"
      [navItems]="navItems()"
      navLabel="Department portal navigation"
    />
  `,
})
export class DepartmentPortalShellComponent implements OnInit {
  private readonly officialApi = inject(OfficialService);
  private readonly auth = inject(AuthService);
  private readonly i18n = inject(I18nService);
  private readonly route = inject(ActivatedRoute);
  private readonly acting = inject(ActingDepartmentService);

  readonly assignments = signal<OfficialAssignment[]>([]);
  /** True when the current assignment(s) were synthesized for an admin
   *  "acting as" a department (see `ActingDepartmentService` + backend
   *  `OfficialHandler.Me`) rather than a real, persisted assignment. */
  readonly isSyntheticActing = computed(() => this.assignments().some((a) => a.synthetic));
  readonly isAdmin = computed(() => this.auth.hasRole('admin'));
  /** A state-level department lead (no district, role_level='lead') can provision
   *  their own district staff — so they also get the People tab. */
  readonly isStateLead = computed(() =>
    this.assignments().some((a) => a.roleLevel === 'lead' && !a.districtId)
  );
  /** PWD officials get the water-assets + monsoon-readiness extension tabs.
   *  (Highways officials get their extras inside the existing Map/Insights tabs.) */
  readonly isPublicWorks = computed(() =>
    this.assignments().some((a) => a.departmentSlug === 'public-works')
  );
  /** Natural Resources officials get the mineral-assets registry + enforcement
   *  (mining-quarrying issue queue) extension tabs (N2). */
  readonly isNaturalResources = computed(() =>
    this.assignments().some((a) => a.departmentSlug === 'natural-resources')
  );
  /** HR Management officials get the consolidated cross-department Workforce
   *  tab (H1) — the only extension tab that reads OTHER departments' data,
   *  gated in-handler on the same hr-management assignment. */
  readonly isHRManagement = computed(() =>
    this.assignments().some((a) => a.departmentSlug === 'hr-management')
  );

  readonly brand: PortalBrand = {
    title: 'Department Portal',
    subtitle: 'Tamil Nadu',
    icon: LucideLandmark,
  };

  readonly chips = computed<PortalChip[]>(() => {
    const synthetic = this.isSyntheticActing();
    const items: PortalChip[] = this.assignments().map((a) => ({
      // The synthesized assignment's displayLabel is "<Department> (acting)" —
      // the department name alone reads cleaner as a chip; the "acting as
      // admin" framing is carried by the slate scope chip below instead.
      label: a.synthetic ? a.departmentName || a.displayLabel || 'Department' : a.displayLabel || a.departmentName || 'Department',
    }));
    if (synthetic) {
      items.push({ label: this.i18n.t('Admin · statewide · lead'), tone: 'civic' });
      items.push({ label: this.i18n.t('Change department'), tone: 'civic', link: '/portal' });
    }
    return items;
  });

  readonly navItems = computed<PortalNavItem[]>(() => [
    { label: 'Home', link: '/department-portal/home', icon: LucideHouse },
    { label: 'Insights', link: '/department-portal/insights', icon: LucideChartBar },
    { label: 'Map', link: '/department-portal/map', icon: LucideMap },
    // Common editable subpage — org structure (postings + officers). Visible to
    // department leads, HR Management (spans all departments) and admins.
    { label: this.i18n.t('Organisation'), link: '/department-portal/organisation', icon: LucideBuilding2, visible: this.isAdmin() || this.isStateLead() || this.isHRManagement() },
    // Common editable subpage — the department's own financials (actuals +
    // quarterly ledger). Visible to a department's leads and admins.
    { label: this.i18n.t('Financials'), link: '/department-portal/financials-report', icon: LucideWallet, visible: this.isAdmin() || this.isStateLead() },
    // Common editable subpage — the department's own workforce (cadre/service
    // strength + postings). Visible to leads, HR Management and admins.
    { label: this.i18n.t('Workforce'), link: '/department-portal/workforce-strength', icon: LucideNetwork, visible: this.isAdmin() || this.isStateLead() || this.isHRManagement() },
    { label: this.i18n.t('Water assets'), link: '/department-portal/water-assets', icon: LucideDroplets, visible: this.isPublicWorks() },
    { label: this.i18n.t('Monsoon readiness'), link: '/department-portal/monsoon', icon: LucideCloudRain, visible: this.isPublicWorks() },
    { label: this.i18n.t('Mineral assets'), link: '/department-portal/mineral-assets', icon: LucidePickaxe, visible: this.isNaturalResources() },
    { label: this.i18n.t('Enforcement'), link: '/department-portal/enforcement', icon: LucideShieldAlert, visible: this.isNaturalResources() },
    { label: this.i18n.t('Workforce roll-up'), link: '/department-portal/workforce', icon: LucideUsers, visible: this.isHRManagement() },
    { label: this.i18n.t('Cadre (AIS)'), link: '/department-portal/cadre', icon: LucideBriefcase, visible: this.isHRManagement() },
    { label: this.i18n.t('Eligibility'), link: '/department-portal/eligibility', icon: LucideAward, visible: this.isHRManagement() },
    { label: this.i18n.t('Financial roll-up'), link: '/department-portal/financials', icon: LucideWallet, visible: this.isHRManagement() },
    { label: 'Issues', link: '/department-portal/issues', icon: LucideInbox },
    { label: 'People', link: '/department-portal/people', icon: LucideUsers, visible: this.isAdmin() || this.isStateLead() },
  ]);

  constructor() {
    // Read `?department=<slug>` (set by /portal's directory when an admin
    // picks a generic department) into the shared ActingDepartmentService
    // *before* ngOnInit fires myAssignments(), so that first call already
    // carries `department=` for the backend's admin-scoping. Subscribes for
    // the lifetime of this shell so switching `?department=` (e.g. via the
    // "Change department" chip → back to /portal → a different pick) is
    // picked up without a full reload.
    this.route.queryParamMap.pipe(takeUntilDestroyed()).subscribe((params) => {
      this.acting.set(params.get('department'));
    });
  }

  ngOnInit(): void {
    this.officialApi.myAssignments().subscribe({
      next: (r) => this.assignments.set(r.assignments ?? []),
      error: () => {},
    });
  }
}
