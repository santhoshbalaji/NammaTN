import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, RouterLink } from '@angular/router';

import { I18nService } from '../../core/i18n/i18n.service';
import { IssueService } from '../../core/issues/issue.service';
import { Issue, IssueCategory, IssueSort } from '../../core/issues/issue.models';
import { RepWardRow } from '../../core/representative/representative.models';
import { RepresentativeService } from '../../core/representative/representative.service';
import { SelectDirective } from '../../ui/select.directive';
import { SwitchComponent } from '../../ui/switch.component';
import { IssueStatusBadgeComponent } from '../../shared/issues/issue-status-badge.component';
import { TimeAgoPipe } from '../../shared/format/time-ago.pipe';
import { SeverityBadgeComponent } from '../../shared/issues/severity-badge.component';
import { HlmButton } from '@spartan-ng/helm/button';
import { AsyncComponent } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';

/**
 * Command-centre Inbox — the seat's triage desk. Filter by the verification
 * pipeline, category and "needs reply"; urgency sort floats the most-confirmed
 * verified reports to the top. Replying happens on the issue page (the existing
 * badged MLA reply composer) — one click away.
 */
@Component({
  selector: 'app-mla-inbox',
  imports: [
    FormsModule, RouterLink, SelectDirective, SwitchComponent, IssueStatusBadgeComponent, SeverityBadgeComponent, TimeAgoPipe, HlmButton,
    AsyncComponent, DataTableComponent, DataTableCellDirective,
  ],
  template: `
    <div class="inbox">
      <div class="filters">
        <select hlmSelect [(ngModel)]="status" (ngModelChange)="reload()" [attr.aria-label]="i18n.t('Filter by status')">
          <option value="">{{ i18n.t('All statuses') }}</option>
          <option value="unverified">{{ i18n.t('Unverified') }}</option>
          <option value="verified">{{ i18n.t('Verified') }}</option>
          <option value="fix_pending">{{ i18n.t('Fix reported') }}</option>
          <option value="resolved">{{ i18n.t('Resolved') }}</option>
          <option value="disputed">{{ i18n.t('Disputed') }}</option>
        </select>
        <select hlmSelect [(ngModel)]="category" (ngModelChange)="reload()" [attr.aria-label]="i18n.t('Filter by category')">
          <option value="">{{ i18n.t('All categories') }}</option>
          @for (c of categories(); track c.slug) {
            <option [value]="c.slug">{{ c.name }}</option>
          }
        </select>
        @if (wardOptions().length) {
          <select hlmSelect [(ngModel)]="wardId" (ngModelChange)="reload()" [attr.aria-label]="i18n.t('Filter by ward')">
            <option [ngValue]="0">{{ i18n.t('All wards') }}</option>
            @for (wd of wardOptions(); track wd.wardId) {
              <option [ngValue]="wd.wardId">{{ wd.label }} ({{ wd.open }})</option>
            }
          </select>
        }
        <select hlmSelect [(ngModel)]="sort" (ngModelChange)="reload()" [attr.aria-label]="i18n.t('Sort')">
          <option value="urgency">{{ i18n.t('Urgency') }}</option>
          <option value="recent">{{ i18n.t('Newest') }}</option>
          <option value="oldest">{{ i18n.t('Oldest') }}</option>
          <option value="severity">{{ i18n.t('Severity') }}</option>
        </select>
        <label class="toggle">
          <ui-switch [checked]="needsReply()" (checkedChange)="needsReply.set($event); reload()" [ariaLabel]="i18n.t('Needs reply')" />
          {{ i18n.t('Needs reply') }}
        </label>
      </div>

      <ui-async [state]="loading() ? 'loading' : issues().length ? 'ready' : 'empty'" [skeletonRows]="6"
        [emptyText]="i18n.t('Nothing needs a reply in this view — well done.')">
        <ui-data-table [columns]="columns()" [rows]="issues()" [rowKey]="issueKey" [pageSize]="25" [pageSizes]="[25, 50, 100]"
          [caption]="i18n.t('Inbox')">
          <ng-template uiCell="issue" let-i>
            <a [routerLink]="['/issues', i.id]" class="t-title">{{ i.title }}</a>
            <span class="t-sub">
              @if (i.categoryName) { {{ i.categoryName }} }
              @if (i.wardName) { · {{ i.wardName }} } @else if (i.villageName) { · {{ i.villageName }} }
            </span>
          </ng-template>
          <ng-template uiCell="status" let-i><app-issue-status-badge [status]="i.displayStatus" appearance="tint" /></ng-template>
          <ng-template uiCell="severity" let-i><app-severity-badge [severity]="i.severity" /></ng-template>
          <ng-template uiCell="confirms" let-i><strong class="confirms">{{ i.reportConfirms }}</strong></ng-template>
          <ng-template uiCell="age" let-i><span class="age">{{ i.createdAt | timeAgo }}</span></ng-template>
          <ng-template uiCell="act" let-i>
            <a hlmBtn variant="outline" size="xs" [routerLink]="['/issues', i.id]" [attr.aria-label]="i18n.t('Reply') + ': ' + i.title">{{ i18n.t('Reply') }} →</a>
          </ng-template>
        </ui-data-table>
      </ui-async>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .inbox { display: flex; flex-direction: column; gap: var(--ds-space-md); padding-top: var(--ds-space-md); }
      .filters { display: flex; gap: var(--ds-space-xs); flex-wrap: wrap; align-items: center; }
      .filters select { width: auto; min-width: 10rem; }
      .toggle { display: inline-flex; align-items: center; gap: var(--ds-space-xs); font-size: var(--ds-text-label); font-weight: 600; color: var(--text-secondary); }
      .t-title { display: block; font-weight: 700; color: var(--text-primary); text-decoration: none; white-space: normal; min-width: 14rem; }
      .t-title:hover { color: var(--text-brand); text-decoration: underline; }
      .t-sub { display: block; font-size: var(--ds-text-meta); color: var(--text-muted); white-space: normal; }
      .confirms { color: var(--text-brand); }
      .age { color: var(--text-secondary); white-space: nowrap; }
    `,
  ],
})
export class MlaInboxComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly rep = inject(RepresentativeService);
  private readonly issuesApi = inject(IssueService);
  private readonly route = inject(ActivatedRoute);

  readonly issues = signal<Issue[]>([]);
  readonly categories = signal<IssueCategory[]>([]);
  readonly loading = signal(true);
  readonly needsReply = signal(true);

  status = '';
  category = '';
  wardId = 0;
  sort: IssueSort | 'urgency' = 'urgency';

  readonly issueKey = (i: Issue) => i.id;
  readonly columns = computed<DataTableColumn<Issue>[]>(() => [
    { key: 'issue', header: this.i18n.t('Issue') },
    { key: 'status', header: this.i18n.t('Status') },
    { key: 'severity', header: this.i18n.t('Severity') },
    { key: 'confirms', header: '▲ ' + this.i18n.t('Confirms'), align: 'end' },
    { key: 'disputes', header: '▼ ' + this.i18n.t('Disputes'), align: 'end', value: (i) => i.reportDisputes },
    { key: 'age', header: this.i18n.t('Age') },
    { key: 'act', header: '', align: 'end' },
  ]);

  /** ULB-ward rows only — village/Unattributed rollups can't filter the queue. */
  readonly wardOptions = signal<RepWardRow[]>([]);

  ngOnInit(): void {
    // Deep link from the ward map: /mla/inbox?ward=<id> opens pre-filtered.
    // A ward filter narrows to everything in the ward, not just unanswered.
    const wardParam = Number(this.route.snapshot.queryParamMap.get('ward') ?? 0);
    if (wardParam > 0) {
      this.wardId = wardParam;
      this.needsReply.set(false);
    }
    this.issuesApi.categories().subscribe({ next: (c) => this.categories.set(c), error: () => {} });
    this.rep.insightsWards().subscribe({
      next: (r) => this.wardOptions.set((r.wards ?? []).filter((wd) => wd.wardId > 0)),
      error: () => {},
    });
    this.reload();
  }

  reload(): void {
    this.loading.set(true);
    this.rep
      .queue({
        status: this.status || undefined,
        category: this.category || undefined,
        wardId: this.wardId || undefined,
        sort: this.sort,
        unanswered: this.needsReply() || undefined,
        limit: 100,
      })
      .subscribe({
        next: (items) => {
          this.issues.set(items);
          this.loading.set(false);
        },
        error: () => {
          this.issues.set([]);
          this.loading.set(false);
        },
      });
  }
}
