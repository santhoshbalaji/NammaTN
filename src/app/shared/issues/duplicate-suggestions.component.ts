import { Component, OnInit, inject, input, signal, ChangeDetectionStrategy } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideCopy, LucideMapPin } from '@lucide/angular';
import { IssueStatusBadgeComponent } from './issue-status-badge.component';
import { SlaChipComponent } from './sla-chip.component';
import { Issue } from '../../core/issues/issue.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { OfficialService } from '../../core/official/official.service';
import { ServiceStatusService } from '../../core/service/service.service';
import { HlmButton } from '@spartan-ng/helm/button';
import { ConfirmService } from '../../ui/confirm.service';
import { NoticeComponent } from '../../ui/notice.component';

/**
 * Possible-duplicates panel for the portal issue-detail view: up to 5 nearby,
 * same-category open issues in the official's scope, each with a one-click
 * "Close as duplicate" that rejects THIS issue via the existing service-status
 * flow and links back to the anchor report.
 *
 * Portal-only — mount it behind the caller's `portalBase` check so it never
 * renders on the public citizen detail page. Renders nothing while loading,
 * on error, or when there are no nearby issues.
 */
@Component({
  selector: 'app-duplicate-suggestions',
  imports: [RouterLink, IssueStatusBadgeComponent, SlaChipComponent, HlmButton, NoticeComponent, LucideCopy, LucideMapPin],
  template: `
    @if (nearby().length > 0) {
      <section class="dupes">
        <div class="dupes-head">
          <svg lucideCopy class="h-4 w-4" aria-hidden="true"></svg>
          <strong>{{ nearby().length }} {{ i18n.t('possible') }} {{ nearby().length === 1 ? i18n.t('duplicate') : i18n.t('duplicates') }} {{ i18n.t('nearby') }}</strong>
        </div>
        <ul class="dupes-list">
          @for (i of nearby(); track i.id) {
            <li class="dupes-item">
              <a class="dupes-open" [routerLink]="[portalIssuesBase(), i.id]">
                <span class="dupes-title">{{ i.title }}</span>
                <span class="dupes-meta">
                  <app-issue-status-badge [status]="i.displayStatus" />
                  <app-sla-chip [serviceStatus]="i.serviceStatus" [slaDueAt]="i.slaDueAt" />
                  @if (i.categoryName) { <span>{{ i.categoryName }}</span> }
                  @if (i.districtName) { <span><svg lucideMapPin class="h-3 w-3"></svg> {{ i.districtName }}</span> }
                </span>
              </a>
              <button hlmBtn variant="outline" size="sm" type="button" class="dupes-close" [disabled]="closingId() === i.id" (click)="closeAsDuplicate(i.id)">
                {{ closingId() === i.id ? '…' : i18n.t('Close as duplicate') }}
              </button>
            </li>
          }
        </ul>
        @if (closeError()) { <ui-notice tone="critical" live>{{ closeError() }}</ui-notice> }
        @if (closed()) { <ui-notice tone="resolved" live>{{ i18n.t('Marked as a duplicate.') }}</ui-notice> }
      </section>
    }
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .dupes {
        display: flex; flex-direction: column; gap: var(--ds-space-xs); margin: 0 0 var(--ds-space-md); padding: var(--ds-space-md);
        background: var(--surface-card); border: 1px solid var(--border-default); border-radius: var(--ds-radius-lg); box-shadow: var(--ds-shadow-xs);
      }
      .dupes-head { display: flex; align-items: center; gap: var(--ds-space-xs); color: var(--text-primary); font-size: var(--ds-text-body); }
      .dupes-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-xs); }
      .dupes-item { display: flex; gap: var(--ds-space-xs); align-items: stretch; flex-wrap: wrap; }
      .dupes-open {
        flex: 1 1 16rem; min-width: 0; display: flex; flex-direction: column; gap: var(--ds-space-2xs);
        padding: var(--ds-space-xs) var(--ds-space-sm); text-decoration: none;
        background: var(--surface-page); border: 1px solid var(--border-default); border-radius: var(--ds-radius-md); transition: background 0.12s;
      }
      .dupes-open:hover { background: var(--surface-hover); }
      .dupes-title { font-weight: 600; color: var(--text-primary); font-size: var(--ds-text-label); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
      .dupes-meta { display: flex; gap: var(--ds-space-xs); align-items: center; flex-wrap: wrap; font-size: var(--ds-text-meta); color: var(--text-muted); }
      .dupes-close { align-self: center; }
    `
  ]
})
export class DuplicateSuggestionsComponent implements OnInit {
  private readonly officialApi = inject(OfficialService);
  private readonly serviceStatusApi = inject(ServiceStatusService);
  readonly i18n = inject(I18nService);
  private readonly confirm = inject(ConfirmService);

  /** The anchor issue whose neighbourhood/category we're checking. */
  readonly issueId = input.required<number>();
  /** Portal route base for the "open" link, e.g. `/department-portal/issues`. */
  readonly portalIssuesBase = input.required<string>();

  readonly nearby = signal<Issue[]>([]);
  readonly closingId = signal<number | null>(null);
  readonly closeError = signal('');
  readonly closed = signal(false);

  ngOnInit(): void {
    this.officialApi.nearby(this.issueId()).subscribe({
      next: (rows) => this.nearby.set(rows ?? []),
      error: () => this.nearby.set([])
    });
  }

  /** Reject THIS issue (the one being viewed) as a duplicate of the nearby
   *  anchor `anchorId`, via the existing Right-to-Service status endpoint. */
  async closeAsDuplicate(anchorId: number): Promise<void> {
    if (this.closingId() !== null) return;
    const ok = await this.confirm.ask({
      title: this.i18n.t('Close this report as a duplicate of the linked issue?'),
      message: `#${anchorId}`,
      confirmLabel: this.i18n.t('Close as duplicate'),
      destructive: true,
    });
    if (!ok) return;
    this.closingId.set(anchorId);
    this.closeError.set('');
    this.serviceStatusApi.setStatus(this.issueId(), 'rejected', `Duplicate of #${anchorId}`).subscribe({
      next: () => {
        this.closingId.set(null);
        this.closed.set(true);
      },
      error: (err) => {
        this.closingId.set(null);
        this.closeError.set(err?.error?.error ?? this.i18n.t('Could not close as duplicate.'));
      }
    });
  }
}
