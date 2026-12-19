import { Component, computed, inject, ChangeDetectionStrategy } from '@angular/core';
import { PoliceService } from '../../core/police/police.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { IssueQueueComponent, IssueQueueLabels } from '../../shared/issue-queue/issue-queue.component';

/** Police officer's scoped triage queue — issues routed to their station/unit/wing. */
@Component({
  selector: 'app-police-queue',
  imports: [IssueQueueComponent],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <app-issue-queue [heading]="i18n.t('Issue queue')" [description]="i18n.t('Issues routed to your station, unit or wing.')" [fetch]="fetch" [labels]="labels()" [showPoliceStation]="true" detailBase="/police-portal/issues" />
  `
})
export class PoliceQueueComponent {
  private readonly policeService = inject(PoliceService);
  readonly i18n = inject(I18nService);

  readonly fetch = this.policeService.queue.bind(this.policeService);

  readonly labels = computed<IssueQueueLabels>(() => ({
    allStatuses: this.i18n.t('All statuses'),
    unverified: this.i18n.t('Unverified'),
    verified: this.i18n.t('Verified'),
    fixReported: this.i18n.t('Fix reported'),
    resolved: this.i18n.t('Resolved'),
    disputed: this.i18n.t('Disputed'),
    allCategories: this.i18n.t('All categories'),
    loadingQueue: this.i18n.t('Loading your queue…'),
    empty: this.i18n.t('No issues are currently routed to your station or unit.'),
    confidential: this.i18n.t('Confidential'),
    loading: this.i18n.t('Loading…'),
    loadMore: this.i18n.t('Load more')
  }));
}
