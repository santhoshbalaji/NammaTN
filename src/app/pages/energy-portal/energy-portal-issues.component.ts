import { Component, OnInit, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { I18nService } from '../../core/i18n/i18n.service';
import { OfficialService } from '../../core/official/official.service';
import { JurisdictionService } from '../../core/jurisdiction/jurisdiction.service';
import { IssueQueueComponent, QueueDistrictOption } from '../../shared/issue-queue/issue-queue.component';

/** Energy officials' scoped triage queue — electricity / streetlight grievances
 *  routed to their circle. A thin mount of the shared issue queue against the
 *  official's own scoped `queue()` (energy officials scope through it directly). */
@Component({
  selector: 'app-energy-portal-issues',
  imports: [IssueQueueComponent],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <app-issue-queue
      [heading]="i18n.t('Issue queue')"
      [description]="i18n.t('Electricity and streetlight grievances routed to your circle.')"
      [fetch]="fetch"
      detailBase="/energy-portal/issues"
      [districts]="districts()"
      [enableSavedViews]="true"
      [showExport]="true"
      [showSlaFilter]="true"
      [selectable]="true" />
  `,
})
export class EnergyPortalIssuesComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly official = inject(OfficialService);
  private readonly jurisdiction = inject(JurisdictionService);

  readonly fetch = this.official.queue.bind(this.official);
  readonly districts = signal<QueueDistrictOption[] | null>(null);

  ngOnInit(): void {
    this.jurisdiction.districts().subscribe({
      next: (ds) => this.districts.set(ds.map((d) => ({ id: d.id, name: d.name }))),
      error: () => {},
    });
  }
}
