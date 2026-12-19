import { Component, OnInit, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { I18nService } from '../../core/i18n/i18n.service';
import { OfficialService } from '../../core/official/official.service';
import { JurisdictionService } from '../../core/jurisdiction/jurisdiction.service';
import { IssueQueueComponent, QueueDistrictOption } from '../../shared/issue-queue/issue-queue.component';

/** An official's scoped triage queue — issues routed to their department/area.
 *  Opts in to the district filter, saved views and CSV export the shared
 *  queue offers behind flags (other portal mounts keep the plain filter row). */
@Component({
  selector: 'app-department-portal-issues',
  imports: [IssueQueueComponent],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <app-issue-queue
      [heading]="i18n.t('Issue queue')"
      [description]="i18n.t('Issues routed to your department and area.')"
      [fetch]="fetch"
      detailBase="/department-portal/issues"
      [districts]="districts()"
      [enableSavedViews]="true"
      [showExport]="true"
      [showSlaFilter]="true"
      [selectable]="true" />
  `
})
export class DepartmentPortalIssuesComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly official = inject(OfficialService);
  private readonly jurisdiction = inject(JurisdictionService);

  readonly fetch = this.official.queue.bind(this.official);
  readonly districts = signal<QueueDistrictOption[] | null>(null);

  ngOnInit(): void {
    this.jurisdiction.districts().subscribe({
      next: (ds) => this.districts.set(ds.map((d) => ({ id: d.id, name: d.name }))),
      error: () => {}
    });
  }
}
