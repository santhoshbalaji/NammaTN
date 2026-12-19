import { Component, OnInit, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { OfficialService } from '../../core/official/official.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { EmptyStateComponent } from '../../ui/empty-state.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { AisOfficersComponent } from '../ais-officers/ais-officers.component';

/**
 * HR Management "Cadre (AIS)" portal tab (H2 extension, docs/nrd-hrm-
 * departmental-portals.md §5, §6.2, G10) — the AIS roster + officer↔post
 * mapping maintenance UI, relocated here so hr-management officials can
 * maintain the cadre from their own portal rather than the standalone
 * /government/officers admin page. Reuses AisOfficersComponent as-is: it
 * already has its own admin-OR-hr-management write gate wired to the same
 * backend guard (AISOfficerHandler.canManage), so this wrapper only adds the
 * portal-tab framing + the "wrong portal" empty state every other extension
 * tab uses (mirrors DepartmentPortalEnforcementComponent).
 */
@Component({
  selector: 'app-department-portal-cadre',
  imports: [EmptyStateComponent, AisOfficersComponent, DashboardPageComponent, PageHeaderComponent],
  template: `
    <ui-dashboard-page>
      @if (!scoped() && !loading()) {
        <ui-page-header class="db-head" [level]="2" [title]="i18n.t('Cadre (AIS)')" />
        <ui-empty-state
          title="Not an HR Management assignment"
          message="Cadre maintenance is for HR Management officials. Nothing to show here for your account.">
        </ui-empty-state>
      } @else {
        <!-- The roster brings its own level-2 header (it is shared with /government). -->
        <app-ais-officers />
      }
    </ui-dashboard-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`.page-head { padding: 0 0 var(--ds-space-md); }`],
})
export class DepartmentPortalCadreComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly official = inject(OfficialService);

  readonly loading = signal(true);
  /** Whether the signed-in official holds an hr-management assignment (or
   *  admin) — the nav already hides this tab otherwise, but a direct link
   *  degrades to an explanatory empty state rather than a blank page. */
  readonly scoped = signal(false);

  ngOnInit(): void {
    this.official.myAssignments().subscribe({
      next: (r) => {
        const assignments = r.assignments ?? [];
        this.scoped.set(assignments.some((a) => a.departmentSlug === 'hr-management'));
        this.loading.set(false);
      },
      error: () => this.loading.set(false),
    });
  }
}
