import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmLabel } from '@spartan-ng/helm/label';
import { injectAdminI18n } from './admin.i18n';
import { SocialService, XFeedback, XFeedbackReport, XFeedbackTag } from '../../core/social/social.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { InputDirective } from '../../ui/input.directive';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { ToastService } from '../../ui/toast.service';
import { AdminNavComponent } from './admin-nav.component';

const ROLE_LABELS: Record<string, string> = {
  institution: 'Responsible office', district: 'District administration', mla: 'MLA', minister: 'Minister',
  chief_minister: 'Chief Minister', cm_office: "CM's Office", other: 'Someone else',
};

type ReviewStatus = 'new' | 'accepted' | 'rejected';

/**
 * Citizen feedback on X tags, for admins to study before updating the
 * directories: explicit reports (missing / wrong handles), handles citizens
 * add to their posts, and suggested tags they drop.
 */
@Component({
  selector: 'app-admin-social-feedback',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    FormsModule, RouterLink, DatePipe, DashboardPageComponent, PageHeaderComponent, AdminNavComponent, AsyncComponent, DataTableComponent,
    DataTableCellDirective, FilterChipsComponent, InputDirective, HlmBadge, HlmButton, HlmLabel,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [bordered]="false" [title]="i18n.t('Citizen feedback on X tags')"
        [description]="i18n.t('What citizens tell us about the X accounts we suggest. Check each against an official source before updating the directories; accepting a missing MLA, minister or CM’s Office handle can fill that office as a candidate, which is never tagged until verified.')" />
      <app-admin-nav active="x-feedback" />

      <ui-async [state]="state()" [skeletonRows]="6" [errorText]="i18n.t('Could not load citizen feedback.')" (retry)="load()">
        <section class="xf-section" aria-labelledby="fb-reports">
          <h2 id="fb-reports" class="xf-h2">{{ i18n.t('Reports from citizens') }}</h2>
          <ui-filter-chips controlled [options]="statusChips()" [value]="status()" [ariaLabel]="i18n.t('Status')"
            (picked)="setStatus($event)" />
          <ui-data-table [columns]="reportColumns()" [rows]="data()?.reports ?? []" [rowKey]="reportKey" [pageSizes]="[10, 25, 50]"
            [caption]="i18n.t('Reports from citizens')" [emptyText]="i18n.t('No reports here.')">
            <ng-template uiCell="kind" let-r>
              <span hlmBadge [variant]="r.kind === 'wrong' ? 'critical' : 'pending'">{{ r.kind === 'wrong' ? i18n.t('Wrong tag') : i18n.t('Missing handle') }}</span>
              @if (r.currentHandle) { <div class="xf-muted">{{ i18n.t('We suggested') }} {{ '@' + r.currentHandle }}</div> }
            </ng-template>
            <ng-template uiCell="officeLabel" let-r>
              {{ r.officeLabel }}<div class="xf-muted">{{ i18n.t(roleLabel(r.officeRole)) }}</div>
            </ng-template>
            <ng-template uiCell="handle" let-r>
              @if (r.handle) { <a class="xf-link" [href]="'https://x.com/' + r.handle" target="_blank" rel="noopener noreferrer">{{ '@' + r.handle }}</a> }
              @else { <span class="xf-muted">—</span> }
              @if (r.knownAs) { <div class="xf-muted">{{ i18n.t('Already in directory:') }} {{ r.knownAs }}</div> }
            </ng-template>
            <ng-template uiCell="users" let-r>
              <strong>{{ r.users }}</strong> <span class="xf-muted">({{ r.reports }} {{ i18n.t('reports') }}, {{ r.lastAt | date: 'd MMM' }})</span>
              <div class="xf-issues">@for (i of r.issues; track i) { <a class="xf-link" [routerLink]="['/issues', i]">#{{ i }}</a> }</div>
            </ng-template>
            <ng-template uiCell="evidence" let-r>
              @for (u of r.sourceUrls; track u) { <a class="xf-link xf-src" [href]="u" target="_blank" rel="noopener noreferrer">{{ host(u) }}</a> }
              @for (n of r.notes; track n) { <div class="xf-note">“{{ n }}”</div> }
            </ng-template>
            <ng-template uiCell="action" let-r>
              <div class="xf-act">
                @if (status() !== 'accepted') {
                  @if (r.kind === 'missing' && canApply(r)) {
                    <button hlmBtn size="sm" type="button" (click)="review(r, 'accepted', true)" [disabled]="busy()">{{ i18n.t('Accept as candidate') }}</button>
                  }
                  <button hlmBtn variant="outline" size="sm" type="button" (click)="review(r, 'accepted', false)" [disabled]="busy()">{{ i18n.t('Mark accepted') }}</button>
                }
                @if (status() !== 'rejected') { <button hlmBtn variant="ghost" size="sm" type="button" (click)="review(r, 'rejected', false)" [disabled]="busy()">{{ i18n.t('Reject') }}</button> }
                @if (status() !== 'new') { <button hlmBtn variant="ghost" size="sm" type="button" (click)="review(r, 'new', false)" [disabled]="busy()">{{ i18n.t('Reopen') }}</button> }
              </div>
            </ng-template>
          </ui-data-table>
          <div class="xf-field">
            <label hlmLabel for="xf-note">{{ i18n.t('Review note (saved with your decision)') }}</label>
            <input hlmInput id="xf-note" [(ngModel)]="reviewNote" maxlength="500" />
          </div>
        </section>

        <section class="xf-section" aria-labelledby="fb-added">
          <h2 id="fb-added" class="xf-h2">{{ i18n.t('Handles citizens added to their posts') }}</h2>
          <p class="xf-help">{{ i18n.t('Accounts tagged that we did not suggest. A handle added by many citizens in the same area is a strong lead for a missing directory entry.') }}</p>
          <ui-data-table [columns]="addedColumns()" [rows]="data()?.added ?? []" [rowKey]="tagKey" [pageSizes]="[10, 25, 50]"
            [caption]="i18n.t('Handles citizens added to their posts')" [emptyText]="i18n.t('Nothing yet.')">
            <ng-template uiCell="handle" let-a>
              <a class="xf-link" [href]="'https://x.com/' + a.handle" target="_blank" rel="noopener noreferrer">{{ '@' + a.handle }}</a>
              <div class="xf-issues">@for (i of a.issues; track i) { <a class="xf-link" [routerLink]="['/issues', i]">#{{ i }}</a> }</div>
            </ng-template>
          </ui-data-table>
        </section>

        <section class="xf-section" aria-labelledby="fb-removed">
          <h2 id="fb-removed" class="xf-h2">{{ i18n.t('Suggested tags citizens removed') }}</h2>
          <p class="xf-help">{{ i18n.t('A high removal rate suggests the account is wrong, inactive, or routed to the wrong kind of issue.') }}</p>
          <ui-data-table [columns]="removedColumns()" [rows]="data()?.removed ?? []" [rowKey]="tagKey" [pageSizes]="[10, 25, 50]"
            [caption]="i18n.t('Suggested tags citizens removed')" [emptyText]="i18n.t('Nothing yet.')">
            <ng-template uiCell="handle" let-a>
              <a class="xf-link" [href]="'https://x.com/' + a.handle" target="_blank" rel="noopener noreferrer">{{ '@' + a.handle }}</a>
              <div class="xf-issues">@for (i of a.issues; track i) { <a class="xf-link" [routerLink]="['/issues', i]">#{{ i }}</a> }</div>
            </ng-template>
            <ng-template uiCell="times" let-a>
              <strong>{{ a.times }}</strong> / {{ a.suggested }} <span class="xf-muted">({{ pct(a.times, a.suggested ?? 0) }}%)</span>
            </ng-template>
          </ui-data-table>
        </section>
      </ui-async>
    </ui-dashboard-page>
  `,
  styles: [`
    .page-head { padding: 0; }
    .xf-section { display: flex; flex-direction: column; gap: var(--ds-space-xs); min-width: 0; margin-bottom: var(--ds-space-lg); }
    .xf-h2 {
      margin: 0; font-size: var(--ds-text-section-title); font-weight: var(--ds-text-section-title-weight);
      line-height: var(--ds-text-section-title-leading); color: var(--text-primary);
    }
    .xf-help { margin: 0; max-width: 75ch; font-size: var(--ds-text-body); line-height: var(--ds-text-body-leading); color: var(--text-secondary); }
    .xf-muted { color: var(--text-muted); font-size: var(--ds-text-meta); }
    .xf-link { color: var(--text-brand); text-underline-offset: 3px; overflow-wrap: anywhere; }
    .xf-issues { display: flex; flex-wrap: wrap; gap: var(--ds-space-2xs) var(--ds-space-xs); margin-top: var(--ds-space-2xs); font-size: var(--ds-text-meta); }
    .xf-src { display: block; font-size: var(--ds-text-meta); }
    .xf-note { margin-top: var(--ds-space-2xs); font-size: var(--ds-text-meta); color: var(--text-secondary); white-space: normal; }
    .xf-act { display: flex; flex-direction: column; align-items: flex-start; gap: var(--ds-space-2xs); min-width: 10rem; }
    .xf-field { display: flex; flex-direction: column; gap: var(--ds-space-2xs); max-width: 36rem; }
  `],
})
export class AdminSocialFeedbackComponent {
  readonly i18n = injectAdminI18n();
  private readonly api = inject(SocialService);
  private readonly toast = inject(ToastService);
  readonly data = signal<XFeedback | null>(null);
  readonly status = signal<ReviewStatus>('new');
  readonly loading = signal(true);
  readonly failed = signal(false);
  readonly busy = signal(false);
  reviewNote = '';

  readonly reportKey = (r: XFeedbackReport) => r.ids[0];
  readonly tagKey = (t: XFeedbackTag) => t.handle;
  readonly state = computed<AsyncState>(() => (this.loading() && !this.data() ? 'loading' : this.failed() ? 'error' : 'ready'));

  readonly statusChips = computed<FilterChipOption[]>(() => [
    { value: 'new', label: this.i18n.t('New') },
    { value: 'accepted', label: this.i18n.t('Accepted') },
    { value: 'rejected', label: this.i18n.t('Rejected') },
  ]);
  readonly reportColumns = computed<DataTableColumn<XFeedbackReport>[]>(() => [
    { key: 'kind', header: this.i18n.t('Report') },
    { key: 'officeLabel', header: this.i18n.t('Office'), sortable: true },
    { key: 'handle', header: this.i18n.t('Suggested handle') },
    { key: 'users', header: this.i18n.t('Citizens'), sortable: true },
    { key: 'evidence', header: this.i18n.t('Evidence') },
    { key: 'action', header: this.i18n.t('Action') },
  ]);
  private readonly tagColumns = (countHeader: string): DataTableColumn<XFeedbackTag>[] => [
    { key: 'handle', header: this.i18n.t('Handle'), sortable: true },
    { key: 'times', header: countHeader, sortable: true, align: 'end' },
    { key: 'users', header: this.i18n.t('Citizens'), sortable: true, align: 'end' },
    { key: 'areas', header: this.i18n.t('Areas'), value: (t) => t.areas.join(', ') },
    { key: 'knownAs', header: this.i18n.t('Known as'), value: (t) => t.knownAs || '—' },
  ];
  readonly addedColumns = computed(() => this.tagColumns(this.i18n.t('Posts')));
  readonly removedColumns = computed(() => this.tagColumns(this.i18n.t('Removed')));

  constructor() { this.load(); }

  roleLabel(role: string): string { return ROLE_LABELS[role] ?? role; }
  canApply(r: XFeedbackReport): boolean { return ['mla', 'minister', 'cm_office'].includes(r.officeRole) && !!r.handle; }
  pct(n: number, d: number): number { return d ? Math.round((n / d) * 100) : 0; }
  host(u: string): string { try { return new URL(u).hostname; } catch { return u; } }

  setStatus(s: string): void {
    if (s !== 'new' && s !== 'accepted' && s !== 'rejected') return;
    this.status.set(s);
    this.data.set(null); // skeleton, not the previous status's rows (their actions would not match)
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.failed.set(false);
    this.api.feedbackSummary(this.status()).subscribe({
      next: (d) => { this.data.set(d); this.loading.set(false); },
      error: () => { this.loading.set(false); this.failed.set(true); },
    });
  }

  review(r: XFeedbackReport, status: ReviewStatus, applyAsCandidate: boolean): void {
    if (this.busy()) return;
    this.busy.set(true);
    this.api.reviewFeedback({ ids: r.ids, status, note: this.reviewNote, applyAsCandidate }).subscribe({
      next: (res) => {
        this.busy.set(false);
        this.toast.success(res.appliedAsCandidate
          ? this.i18n.t('Saved. The office now has this handle as a candidate; verify it in Office-holder X handles before it is tagged.')
          : this.i18n.t('Saved.'));
        this.load();
      },
      error: (e: { error?: { error?: string } }) => { this.busy.set(false); this.toast.error(e.error?.error || this.i18n.t('Could not save this review.')); },
    });
  }
}
