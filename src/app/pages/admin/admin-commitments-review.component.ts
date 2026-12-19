import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { LucideArrowUpRight, LucideRefreshCw } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmLabel } from '@spartan-ng/helm/label';
import { catchError, of } from 'rxjs';
import type { Commitment } from '../../core/announcements/announcements.models';
import { AnnouncementsService } from '../../core/announcements/announcements.service';
import {
  CommitmentReviewService, type ApproveCandidateRequest, type CommitmentCandidate, type CommitmentWatchSource,
} from '../../core/announcements/commitment-review.service';
import { DELIVERY_STAGES } from '../../core/announcements/delivery-stages';
import type { BudgetAnnouncement } from '../../core/budget/budget-transparency.models';
import { BudgetTransparencyService } from '../../core/budget/budget-transparency.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { DialogComponent } from '../../ui/dialog.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { InputDirective } from '../../ui/input.directive';
import { ListCardComponent } from '../../ui/list-card.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PromptService } from '../../ui/prompt.service';
import { SelectDirective } from '../../ui/select.directive';
import { ToastService } from '../../ui/toast.service';
import { AdminNavComponent } from './admin-nav.component';
import { injectAdminI18n } from './admin.i18n';

type Status = CommitmentCandidate['status'];

/** Default publisher for a watched listing (staff can edit it). */
const PUBLISHER: Record<string, string> = {
  'tn-press-releases': 'Directorate of Information and Public Relations (DIPR)',
  'tn-gazette-extraordinary': 'Tamil Nadu Government Gazette',
};

/**
 * Commitment evidence review (`/admin/commitments`): official documents the
 * daily watcher matched to a manifesto pledge. Nothing is public until a
 * staff member publishes it here with the pledge, stage, date, a plain
 * summary of what the document says and whether it covers all of the pledge.
 */
@Component({
  selector: 'app-admin-commitments-review',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    FormsModule, DashboardPageComponent, PageHeaderComponent, AdminNavComponent, AsyncComponent, DialogComponent, FilterChipsComponent,
    InputDirective, ListCardComponent, SelectDirective, HlmBadge, HlmButton, HlmLabel, LucideArrowUpRight, LucideRefreshCw,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [bordered]="false" [title]="i18n.t('Commitment evidence review')"
        [description]="i18n.t('Official documents the daily check matched to a manifesto pledge. Open each one and publish it only if it really is a step on that pledge. News reports are never used.')">
        <button actions hlmBtn variant="outline" size="sm" type="button" (click)="runNow()" [disabled]="running()">
          <svg lucideRefreshCw class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Check now') }}
        </button>
      </ui-page-header>
      <app-admin-nav active="commitments" />

      @if (sources().length) {
        <ul class="cr-sources" [attr.aria-label]="i18n.t('Watched listings')">
          @for (s of sources(); track s.key) {
            <li>
              <a class="cr-link" [href]="s.url" target="_blank" rel="noopener">{{ s.name }}</a>
              <span class="cr-muted">
                @if (s.lastSuccessAt) { {{ i18n.tf('Checked {when} · {n} documents read · {m} matched', { when: when(s.lastSuccessAt), n: s.lastItems, m: s.lastMatches }) }} }
                @else { {{ i18n.t('Not checked yet') }} }
              </span>
              @if (s.lastError) { <span hlmBadge variant="critical">{{ i18n.t('Last check failed') }}: {{ s.lastError }}</span> }
            </li>
          }
        </ul>
      }

      <ui-filter-chips controlled [options]="chips()" [value]="status()" [ariaLabel]="i18n.t('Status')" (picked)="setStatus($event)" />

      <ui-async [state]="state()" [skeletonRows]="4" [errorText]="i18n.t('Could not load the review queue.')" (retry)="load()"
        [emptyText]="i18n.t('Nothing here. New matches appear after the daily check.')">
        <ul class="cr-list">
          @for (c of items(); track c.id) {
            <li>
              <ui-list-card [level]="3" [title]="c.title">
                <ng-container badges>
                  <span hlmBadge variant="outline">{{ c.sourceName }}</span>
                  @for (m of c.matched; track m) { <span hlmBadge variant="civic">{{ m }}</span> }
                </ng-container>
                @if (c.pledges.length) { <p class="cr-muted">{{ i18n.t('Possible pledge') }}: {{ c.pledges.join(' · ') }}</p> }
                @if (c.announcements.length) { <p class="cr-muted">{{ i18n.t('Possible budget announcement') }}: {{ c.announcements.join(' · ') }}</p> }
                @if (c.reviewNote) { <p class="cr-muted">{{ i18n.t('Note') }}: {{ c.reviewNote }}</p> }
                <ng-container meta>
                  <span>{{ c.publishedOn }}</span>
                  <a class="cr-link" [href]="c.url" target="_blank" rel="noopener">{{ i18n.t('Open the document') }} <svg lucideArrowUpRight class="h-3 w-3" aria-hidden="true"></svg></a>
                </ng-container>
                @if (c.status === 'pending') {
                  <div class="cr-actions">
                    <button hlmBtn size="sm" type="button" (click)="openApprove(c)">{{ i18n.t('Publish as evidence') }}</button>
                    <button hlmBtn variant="ghost" size="sm" type="button" (click)="reject(c)" [disabled]="busy()">{{ i18n.t('Not relevant') }}</button>
                  </div>
                }
              </ui-list-card>
            </li>
          }
        </ul>
      </ui-async>

      <ui-dialog [(open)]="dialogOpen" [title]="i18n.t('Publish as evidence')" size="lg"
        [description]="i18n.t('This becomes public on the pledge, with a link to the document. Write what the document says, not what it means.')">
        @if (editing(); as c) {
          <form class="cr-form" (ngSubmit)="approve(c)">
            <p class="cr-muted"><a class="cr-link" [href]="c.url" target="_blank" rel="noopener">{{ c.title }}</a></p>
            <label class="cr-field"><span hlmLabel>{{ i18n.t('This document supports') }}</span>
              <select hlmSelect name="target" [(ngModel)]="form.target">
                <option value="commitment">{{ i18n.t('A manifesto pledge') }}</option>
                <option value="announcement">{{ i18n.t('A budget announcement') }}</option>
              </select>
            </label>
            @if (form.target === 'commitment') {
              <label class="cr-field"><span hlmLabel>{{ i18n.t('Pledge') }}</span>
                <select hlmSelect name="pledge" [(ngModel)]="form.commitmentId" required>
                  @for (p of pledgeOptions(c); track p.id) { <option [ngValue]="p.id">{{ p.title }}</option> }
                </select>
              </label>
            } @else {
              <label class="cr-field"><span hlmLabel>{{ i18n.t('Budget announcement') }}</span>
                <select hlmSelect name="announcement" [(ngModel)]="form.registryId" required>
                  @for (a of announcementOptions(c); track a.id) { <option [ngValue]="a.id">{{ a.label }}</option> }
                </select>
              </label>
            }
            <div class="cr-row">
              <label class="cr-field"><span hlmLabel>{{ i18n.t('Stage') }}</span>
                <select hlmSelect name="stage" [(ngModel)]="form.stage" required>
                  @for (s of stages; track s.key) { <option [ngValue]="s.key">{{ i18n.lang() === 'ta' ? s.labelTa : s.label }}</option> }
                </select>
              </label>
              <label class="cr-field"><span hlmLabel>{{ i18n.t('Date of the document') }}</span>
                <input hlmInput type="date" name="date" [(ngModel)]="form.date" required />
              </label>
              <label class="cr-field"><span hlmLabel>{{ i18n.t('Covers') }}</span>
                <select hlmSelect name="coverage" [(ngModel)]="form.coverage">
                  <option value="full">{{ i18n.t('The whole pledge') }}</option>
                  <option value="partial">{{ i18n.t('Part of the pledge') }}</option>
                </select>
              </label>
            </div>
            <label class="cr-field"><span hlmLabel>{{ i18n.t('Publisher') }}</span>
              <input hlmInput name="publisher" [(ngModel)]="form.publisher" required maxlength="200" />
            </label>
            <label class="cr-field"><span hlmLabel>{{ i18n.t('What the document says (20–600 characters)') }}</span>
              <textarea hlmInput name="summary" rows="4" [(ngModel)]="form.summary" required minlength="20" maxlength="600"
                [placeholder]="i18n.t('e.g. G.O. (Ms) No. 44 orders the waiver of eligible co-operative crop loans and approves ₹5,932.23 crore for 14,43,504 farmers.')"></textarea>
            </label>
            <label class="cr-field"><span hlmLabel>{{ i18n.t('Review note (optional, not public)') }}</span>
              <input hlmInput name="note" [(ngModel)]="form.note" maxlength="500" />
            </label>
            @if (formError()) { <p class="cr-error" role="alert">{{ formError() }}</p> }
            <div class="cr-actions">
              <button hlmBtn type="submit" [disabled]="busy()">{{ i18n.t('Publish') }}</button>
              <button hlmBtn variant="ghost" type="button" (click)="dialogOpen.set(false)">{{ i18n.t('Cancel') }}</button>
            </div>
          </form>
        }
      </ui-dialog>
    </ui-dashboard-page>
  `,
  styles: [`
    .cr-sources { list-style: none; margin: 0 0 var(--ds-space-sm); padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-2xs); }
    .cr-sources li { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-2xs) var(--ds-space-sm); font-size: var(--ds-text-meta); }
    .cr-list { list-style: none; margin: var(--ds-space-sm) 0 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-sm); }
    .cr-muted { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .cr-link { display: inline-flex; align-items: center; gap: 0.25rem; color: var(--text-brand); font-weight: 600; overflow-wrap: anywhere; }
    .cr-actions { display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); margin-top: var(--ds-space-xs); }
    .cr-form { display: flex; flex-direction: column; gap: var(--ds-space-sm); }
    .cr-row { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: var(--ds-space-sm); }
    .cr-field { display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: 0; }
    .cr-error { margin: 0; font-size: var(--ds-text-meta); color: var(--status-critical-fg); }
    @media (max-width: 40rem) { .cr-row { grid-template-columns: minmax(0, 1fr); } }
  `],
})
export class AdminCommitmentsReviewComponent {
  readonly i18n = injectAdminI18n();
  private readonly api = inject(CommitmentReviewService);
  private readonly announcements = inject(AnnouncementsService);
  private readonly toast = inject(ToastService);
  private readonly prompt = inject(PromptService);
  private readonly budgetApi = inject(BudgetTransparencyService);

  readonly stages = DELIVERY_STAGES.filter((s) => s.key !== 'pledged');
  readonly status = signal<Status>('pending');
  readonly items = signal<CommitmentCandidate[]>([]);
  readonly sources = signal<CommitmentWatchSource[]>([]);
  readonly pledges = signal<Commitment[]>([]);
  readonly budgetItems = signal<BudgetAnnouncement[]>([]);
  readonly loading = signal(true);
  readonly failed = signal(false);
  readonly busy = signal(false);
  readonly running = signal(false);
  readonly dialogOpen = signal(false);
  readonly editing = signal<CommitmentCandidate | null>(null);
  readonly formError = signal('');
  form: ApproveCandidateRequest = this.blank();

  readonly state = computed<AsyncState>(() =>
    this.loading() ? 'loading' : this.failed() ? 'error' : this.items().length ? 'ready' : 'empty');
  readonly chips = computed<FilterChipOption[]>(() => [
    { value: 'pending', label: this.i18n.t('To review') },
    { value: 'approved', label: this.i18n.t('Published') },
    { value: 'rejected', label: this.i18n.t('Not relevant') },
  ]);

  constructor() {
    this.load();
    this.announcements.commitments().pipe(catchError(() => of([] as Commitment[]))).subscribe((p) => this.pledges.set(p));
    this.budgetApi.announcements().pipe(catchError(() => of([] as BudgetAnnouncement[]))).subscribe((b) => this.budgetItems.set(b));
  }

  private blank(): ApproveCandidateRequest {
    return { target: 'commitment', registryId: '', commitmentId: 0, stage: 'announced', date: '', summary: '', publisher: '', coverage: 'full', note: '' };
  }

  when(iso: string): string {
    return new Intl.DateTimeFormat(this.i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' }).format(new Date(iso));
  }

  /** Suggested pledges first, then every other pledge. */
  pledgeOptions(c: CommitmentCandidate): { id: number; title: string }[] {
    const suggested = c.commitmentIds.map((id, i) => ({ id, title: c.pledges[i] ?? `#${id}` }));
    const rest = this.pledges().filter((p) => !c.commitmentIds.includes(p.id)).map((p) => ({ id: p.id, title: p.title }));
    return [...suggested, ...rest];
  }

  /** Matched budget announcements first, then every other one in the register. */
  announcementOptions(c: CommitmentCandidate): { id: string; label: string }[] {
    const suggested = c.registryIds.map((id, i) => ({ id, label: c.announcements[i] ?? id }));
    const rest = this.budgetItems().filter((a) => !c.registryIds.includes(a.registryId)).map((a) => ({ id: a.registryId, label: `${a.registryId} · ${a.title}` }));
    return [...suggested, ...rest];
  }

  setStatus(v: string): void {
    if (v !== 'pending' && v !== 'approved' && v !== 'rejected') return;
    this.status.set(v);
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.failed.set(false);
    this.api.candidates(this.status()).subscribe({
      next: (r) => { this.items.set(r.items); this.sources.set(r.sources); this.loading.set(false); },
      error: () => { this.failed.set(true); this.loading.set(false); },
    });
  }

  openApprove(c: CommitmentCandidate): void {
    const onPledge = c.commitmentIds.length > 0 || c.registryIds.length === 0;
    this.form = {
      ...this.blank(), target: onPledge ? 'commitment' : 'announcement', commitmentId: c.commitmentIds[0] ?? 0,
      registryId: c.registryIds[0] ?? '', date: c.publishedOn, publisher: PUBLISHER[c.sourceKey] ?? '',
    };
    this.formError.set('');
    this.editing.set(c);
    this.dialogOpen.set(true);
  }

  approve(c: CommitmentCandidate): void {
    if (this.busy()) return;
    const summary = this.form.summary.trim();
    if (summary.length < 20) {
      this.formError.set(this.i18n.t('Write at least 20 characters on what the document says.'));
      return;
    }
    this.busy.set(true);
    this.api.approve(c.id, { ...this.form, summary }).subscribe({
      next: () => {
        this.busy.set(false);
        this.dialogOpen.set(false);
        this.toast.success(this.i18n.t('Published on the pledge.'));
        this.load();
      },
      error: (e) => {
        this.busy.set(false);
        this.formError.set(e?.error?.error ?? this.i18n.t('Could not publish. Please try again.'));
      },
    });
  }

  async reject(c: CommitmentCandidate): Promise<void> {
    const note = await this.prompt.ask({
      title: this.i18n.t('Mark as not relevant'),
      message: c.title,
      label: this.i18n.t('Why (kept for the record, not public)'),
      confirmLabel: this.i18n.t('Mark not relevant'),
    });
    if (note === null) return;
    this.busy.set(true);
    this.api.reject(c.id, note).subscribe({
      next: () => { this.busy.set(false); this.toast.success(this.i18n.t('Marked as not relevant.')); this.load(); },
      error: () => { this.busy.set(false); this.toast.error(this.i18n.t('Could not update. Please try again.')); },
    });
  }

  runNow(): void {
    this.running.set(true);
    this.api.runNow().subscribe({
      next: () => {
        this.toast.info(this.i18n.t('Checking the listings now. New matches appear here in a minute or two.'));
        setTimeout(() => { this.running.set(false); this.load(); }, 60_000);
      },
      error: () => { this.running.set(false); this.toast.error(this.i18n.t('A check is already running, or it could not start.')); },
    });
  }
}
