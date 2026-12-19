import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { OfficialService } from '../../core/official/official.service';
import { JurisdictionService } from '../../core/jurisdiction/jurisdiction.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { IssueQueueComponent, QueueDistrictOption } from '../../shared/issue-queue/issue-queue.component';
import { EmptyStateComponent } from '../../ui/empty-state.component';
import { PageHeaderComponent } from '../../ui/page-header.component';

/** Natural Resources "Enforcement" tab (N2 extension, docs/nrd-hrm-departmental-
 *  portals.md §5) — the same shared triage queue every department portal uses
 *  (see DepartmentPortalIssuesComponent), locked to the `mining-quarrying`
 *  category via the queue's `presetCategory` input so illegal-mining reports
 *  (sensitive/confidential, SLA 7 days — N1) get their own focused workspace
 *  instead of being buried in the department's general Issues tab. */
@Component({
  selector: 'app-department-portal-enforcement',
  imports: [IssueQueueComponent, EmptyStateComponent, PageHeaderComponent],
  styles: [`.page-head { padding: 0 0 var(--ds-space-md); }`],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    @if (!scoped() && !loading()) {
      <ui-page-header class="page-head" [level]="2" [title]="i18n.t('Enforcement')" />
      <ui-empty-state
        title="Not a Natural Resources assignment"
        message="Enforcement is for Natural Resources officials. Nothing to show here for your account.">
      </ui-empty-state>
    } @else {
      <app-issue-queue
        [heading]="i18n.t('Enforcement')"
        [description]="i18n.t('Illegal mining and quarrying reports — sensitive, 7-day SLA.')"
        [fetch]="fetch"
        detailBase="/department-portal/issues"
        presetCategory="mining-quarrying"
        [districts]="districts()"
        [showSlaFilter]="true"
        [selectable]="true" />
    }
  `
})
export class DepartmentPortalEnforcementComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly official = inject(OfficialService);
  private readonly jurisdiction = inject(JurisdictionService);

  readonly fetch = this.official.queue.bind(this.official);
  readonly districts = signal<QueueDistrictOption[] | null>(null);
  readonly loading = signal(true);
  readonly scoped = signal(false);

  ngOnInit(): void {
    this.jurisdiction.districts().subscribe({
      next: (ds) => this.districts.set(ds.map((d) => ({ id: d.id, name: d.name }))),
      error: () => {}
    });
    this.official.myAssignments().subscribe({
      next: (r) => {
        this.scoped.set((r.assignments ?? []).some((a) => a.departmentSlug === 'natural-resources'));
        this.loading.set(false);
      },
      error: () => this.loading.set(false)
    });
  }
}
