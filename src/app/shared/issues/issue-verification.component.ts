import { ChangeDetectionStrategy, Component, inject, input, output, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { LucideCamera, LucideCheck, LucideCircleCheck, LucideFlag, LucideInfo } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmSpinner } from '@spartan-ng/helm/spinner';
import { HlmTextarea } from '@spartan-ng/helm/textarea';
import { Observable } from 'rxjs';
import { AuthService } from '../../core/auth/auth.service';
import { FixStatus, GateStatus, IssueDetail, VERIFY_THRESHOLD, VoteGate, VoteValue } from '../../core/issues/issue.models';
import { IssueService } from '../../core/issues/issue.service';
import { UploadService } from '../../core/upload/upload.service';
import { InputDirective } from '../../ui/input.directive';
import { injectIssueI18n } from './issue-report.i18n';

let nextId = 0;

/** Wording and tone of each answer. */
const REPORT_STATE: Record<GateStatus, { label: string; tone: string }> = {
  pending: { label: 'Pending', tone: 'pending' },
  verified: { label: 'Verified', tone: 'verified' },
  disputed: { label: 'Disputed', tone: 'disputed' },
};
const FIX_STATE: Record<FixStatus, { label: string; tone: string }> = {
  none: { label: 'Not yet', tone: 'none' },
  pending: { label: 'Verifying', tone: 'pending' },
  verified: { label: 'Verified fixed', tone: 'resolved' },
  disputed: { label: 'Fix disputed', tone: 'disputed' },
};

/**
 * Community verification of a report, as one slim row: the only two things
 * that change here are "Is this issue real?" and "Has it been fixed?", and
 * citizens change both. No department takes or fixes a report on NammaTN, so
 * this never draws a journey with steps; the life of a report and the vote
 * rules are behind "How this works". A fix note, a fix photo and the
 * reporter's "mark as fixed" form open under the row.
 *
 *   <app-issue-verification [issue]="i" (changed)="issue.set($event)" />
 *
 * Not for confidential (women-safety) reports, which take no votes.
 */
@Component({
  selector: 'app-issue-verification',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [FormsModule, RouterLink, LucideCamera, LucideCheck, LucideCircleCheck, LucideFlag, LucideInfo, HlmButton, HlmCard, HlmSpinner, HlmTextarea, InputDirective],
  template: `
    @let i = issue();
    @let real = REPORT_STATE[i.reportStatus];
    @let fix = FIX_STATE[i.fixStatus];
    <section hlmCard class="iv" [attr.aria-labelledby]="uid + '-h'">
      <div class="iv-row" [class.iv-row--fix]="i.reportStatus === 'verified' || i.fixStatus !== 'none'">
        <div class="iv-head">
          @if (level() === 3) { <h3 class="iv-title" [id]="uid + '-h'">{{ i18n.t('Community verification') }}</h3> }
          @else { <h2 class="iv-title" [id]="uid + '-h'">{{ i18n.t('Community verification') }}</h2> }
          <button hlmBtn variant="link" type="button" class="iv-how" [attr.aria-expanded]="howOpen()" [attr.aria-controls]="uid + '-how'" (click)="howOpen.set(!howOpen())">
            <svg lucideInfo aria-hidden="true"></svg>{{ i18n.t('How this works') }}
          </button>
        </div>

        <!-- Is it real? -->
        <div class="iv-cell">
          <div class="iv-text">
            <p class="iv-ask"><strong>{{ i18n.t('Is this issue real?') }}</strong>
              <span class="iv-state" [attr.data-tone]="real.tone">@if (real.tone === 'verified') { <svg lucideCircleCheck aria-hidden="true"></svg> }{{ i18n.t(real.label) }}</span></p>
            <p class="iv-tally">
              @if (i.reportStatus === 'verified') {
                <span>{{ i18n.t('Verified by') }} {{ i.reportConfirms }} {{ i18n.t('citizens') }}</span>
              } @else {
                <span class="iv-slots" aria-hidden="true">@for (n of slots; track n) { <i [class.on]="n <= i.reportConfirms"></i> }</span>
                <span><strong>{{ i.reportConfirms }} {{ i18n.t('confirmed') }}</strong></span>
              }
              @if (i.reportDisputes) { <span class="iv-no">{{ i.reportDisputes }} {{ i18n.t('disputed') }}</span> }
              @if (i.reportStatus !== 'verified') { <span>{{ threshold }} {{ i18n.t('needed') }}</span> }
            </p>
            @if (i.isReporter && i.reportStatus !== 'verified') { <p class="iv-hint">{{ i18n.t('You reported this — other citizens confirm it.') }}</p> }
          </div>
          @if (!i.isReporter && auth.isAuthenticated()) {
            <div class="iv-act">
              <button hlmBtn [variant]="i.myReportVote === 'confirm' ? 'default' : 'outline'" type="button" [attr.aria-pressed]="i.myReportVote === 'confirm'" (click)="toggle('report', 'confirm')" [disabled]="busy()"><svg lucideCheck aria-hidden="true"></svg>{{ i18n.t('Confirm') }}</button>
              <button hlmBtn [variant]="i.myReportVote === 'dispute' ? 'destructive' : 'outline'" type="button" [attr.aria-pressed]="i.myReportVote === 'dispute'" (click)="toggle('report', 'dispute')" [disabled]="busy()"><svg lucideFlag aria-hidden="true"></svg>{{ i18n.t('Dispute') }}</button>
            </div>
          } @else if (!i.isReporter && i.reportStatus !== 'verified') {
            <div class="iv-act"><a hlmBtn routerLink="/login" [queryParams]="{ returnUrl: '/issues/' + i.id }">{{ i18n.t('Sign in to confirm') }}</a></div>
          }
        </div>

        <!-- Has it been fixed? -->
        <div class="iv-cell">
          <div class="iv-text">
            <p class="iv-ask"><strong>{{ i18n.t('Has it been fixed?') }}</strong>
              <span class="iv-state" [attr.data-tone]="fix.tone">@if (fix.tone === 'resolved') { <svg lucideCircleCheck aria-hidden="true"></svg> }{{ i18n.t(fix.label) }}</span></p>
            @if (i.fixStatus === 'none') {
              <p class="iv-hint">{{ i.isReporter ? i18n.t('Resolved it? Mark it fixed and the community will verify.') : i18n.t("The reporter hasn't marked this fixed yet.") }}</p>
            } @else {
              <p class="iv-tally">
                @if (i.fixStatus === 'verified') {
                  <span>{{ i18n.t('Verified by') }} {{ i.fixConfirms }} {{ i18n.t('citizens') }}</span>
                } @else {
                  <span class="iv-slots iv-slots--fix" aria-hidden="true">@for (n of slots; track n) { <i [class.on]="n <= i.fixConfirms"></i> }</span>
                  <span><strong>{{ i.fixConfirms }} {{ i18n.t('confirmed') }}</strong></span>
                }
                @if (i.fixDisputes) { <span class="iv-no">{{ i.fixDisputes }} {{ i18n.t('disputed') }}</span> }
                @if (i.fixStatus !== 'verified') { <span>{{ threshold }} {{ i18n.t('needed') }}</span> }
              </p>
              @if (i.isReporter && i.fixStatus !== 'verified') { <p class="iv-hint">{{ i18n.t('You marked this fixed — other citizens verify it.') }}</p> }
            }
          </div>
          @if (i.isReporter) {
            @if (i.fixStatus === 'none' && !formOpen()) {
              <div class="iv-act"><button hlmBtn type="button" [attr.aria-expanded]="false" (click)="formOpen.set(true)">{{ i18n.t('Mark as fixed') }}</button></div>
            } @else if (i.fixStatus === 'disputed') {
              <div class="iv-act"><button hlmBtn type="button" (click)="markFixed()" [disabled]="busy()">{{ i18n.t('Re-mark as fixed') }}</button></div>
            }
          } @else if (i.fixStatus !== 'none') {
            @if (auth.isAuthenticated()) {
              <div class="iv-act">
                <button hlmBtn [variant]="i.myFixVote === 'confirm' ? 'default' : 'outline'" type="button" [attr.aria-pressed]="i.myFixVote === 'confirm'" (click)="toggle('fix', 'confirm')" [disabled]="busy()"><svg lucideCheck aria-hidden="true"></svg>{{ i18n.t('Confirm fix') }}</button>
                <button hlmBtn [variant]="i.myFixVote === 'dispute' ? 'destructive' : 'outline'" type="button" [attr.aria-pressed]="i.myFixVote === 'dispute'" (click)="toggle('fix', 'dispute')" [disabled]="busy()"><svg lucideFlag aria-hidden="true"></svg>{{ i18n.t('Dispute fix') }}</button>
              </div>
            } @else if (i.fixStatus !== 'verified') {
              <div class="iv-act"><a hlmBtn routerLink="/login" [queryParams]="{ returnUrl: '/issues/' + i.id }">{{ i18n.t('Sign in to verify') }}</a></div>
            }
          }
        </div>
      </div>

      @if (error()) { <p class="iv-more iv-err" role="alert">{{ error() }}</p> }
      @if (i.myReportVote && i.isFollowing) {
        <p class="iv-more iv-hint" role="status">{{ i18n.t("Thanks — you're now following this issue and will hear when it's verified or fixed.") }}</p>
      }
      @if (i.fixStatus !== 'none' && (i.fixedNote || i.fixedPhotoUrl)) {
        <div class="iv-more iv-proof">
          @if (i.fixedPhotoUrl) { <img [src]="i.fixedPhotoUrl" [alt]="i18n.t('Photo of the reported fix')" referrerpolicy="no-referrer" /> }
          @if (i.fixedNote) { <p>“{{ i.fixedNote }}”</p> }
        </div>
      }
      @if (i.isReporter && i.fixStatus === 'none' && formOpen()) {
        <div class="iv-more iv-form">
          <textarea hlmTextarea [(ngModel)]="fixNote" name="fixNote" rows="2" maxlength="2000" [placeholder]="i18n.t('What was done? (optional)')" [attr.aria-label]="i18n.t('What was done? (optional)')"></textarea>
          @if (fixPhoto()) {
            <div class="iv-photo"><img [src]="fixPhoto()" alt="" /><button hlmBtn variant="link" size="xs" type="button" (click)="fixPhoto.set('')">{{ i18n.t('Remove') }}</button></div>
          }
          @if (photoError()) { <p class="iv-err" role="alert">{{ photoError() }}</p> }
          <div class="iv-act">
            <button hlmBtn type="button" (click)="markFixed()" [disabled]="busy() || uploading()">{{ i18n.t('Mark as fixed') }}</button>
            @if (!fixPhoto()) {
              <button hlmBtn variant="outline" type="button" (click)="picker.click()" [disabled]="uploading()">
                @if (uploading()) { <hlm-spinner /> {{ i18n.t('Uploading photo…') }} } @else { <svg lucideCamera aria-hidden="true"></svg>{{ i18n.t('Add a photo of the fix') }} }
              </button>
            }
            <button hlmBtn variant="ghost" type="button" (click)="formOpen.set(false)">{{ i18n.t('Cancel') }}</button>
          </div>
          <input hlmInput #picker type="file" accept="image/jpeg,image/png,image/webp,image/gif" class="iv-file" (change)="onPhotoPicked($event)" />
        </div>
      }
      <div class="iv-more iv-howbody" [id]="uid + '-how'" [hidden]="!howOpen()">
        <ol>@for (s of LIFE; track s) { <li>{{ i18n.t(s) }}</li> }</ol>
        <p>{{ i18n.t('3 confirmations verify it · 3 disputes contest it · tap your vote again to undo.') }} {{ i18n.t('Citizens update this status, not a department.') }}</p>
      </div>
    </section>
  `,
  styles: [`
    :host { display: block; min-width: 0; container-type: inline-size; }
    p, ol { margin: 0; padding: 0; }
    /* Unlayered: beats the helm card recipe. */
    .iv { display: block; padding: var(--ds-space-md); border-radius: var(--ds-radius-lg); box-shadow: var(--ds-shadow-xs); overflow: visible; font-size: var(--ds-text-meta); line-height: 1.45; color: var(--text-secondary); }
    .iv-row { display: grid; gap: var(--ds-space-sm); }
    .iv-head { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 0 var(--ds-space-sm); }
    .iv-title { margin: 0; font-size: var(--ds-text-card-title); font-weight: var(--ds-text-card-title-weight); line-height: var(--ds-text-card-title-leading); color: var(--text-primary); }
    .iv-how { height: auto; min-height: 1.5rem; gap: 0.3rem; padding: 0; font-size: var(--ds-text-meta); font-weight: 600; color: var(--text-secondary); }
    .iv-how svg { width: 0.875rem; height: 0.875rem; }
    .iv-cell { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--ds-space-xs) var(--ds-space-md); min-width: 0; }
    .iv-cell + .iv-cell { padding-top: var(--ds-space-sm); border-top: 1px solid var(--border-soft); }
    .iv-text { flex: 1 1 10rem; min-width: 0; }
    .iv-ask { display: flex; flex-wrap: wrap; align-items: baseline; gap: 0 var(--ds-space-xs); font-size: var(--ds-text-body); }
    .iv-ask strong { font-weight: 650; color: var(--text-primary); }
    .iv-state { font-size: var(--ds-text-meta); font-weight: 700; }
    .iv-state svg { display: inline; width: 0.875rem; height: 0.875rem; margin-right: 0.25rem; vertical-align: -0.125em; }
    .iv-state[data-tone='pending'] { color: var(--status-pending-fg); }
    .iv-state[data-tone='disputed'], .iv-no { color: var(--status-critical-fg); font-weight: 600; }
    .iv-state[data-tone='verified'], .iv-state[data-tone='resolved'] { color: var(--text-primary); }
    .iv-state[data-tone='verified'] svg { color: var(--status-reported-fg); }
    .iv-state[data-tone='resolved'] svg { color: var(--status-resolved-fg); }
    .iv-tally { display: flex; flex-wrap: wrap; align-items: center; gap: 0.15rem var(--ds-space-xs); margin-top: 0.15rem; }
    .iv-tally strong { font-weight: 600; color: var(--text-primary); }
    .iv-slots { display: inline-flex; gap: 3px; }
    .iv-slots i { width: 1.1rem; height: 0.4rem; border-radius: var(--ds-radius-pill); background: var(--border-strong); }
    .iv-slots i.on { background: var(--status-reported-fg); }
    .iv-slots--fix i.on { background: var(--status-resolved-fg); }
    .iv-act { display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); }
    .iv-act > * { min-height: 2.75rem; }
    .iv-act svg { width: 1rem; height: 1rem; }
    .iv-err { color: var(--status-critical-fg); font-weight: 600; }
    .iv-more { margin-top: var(--ds-space-sm); padding-top: var(--ds-space-sm); border-top: 1px solid var(--border-soft); }
    .iv-more[hidden] { display: none; }
    .iv-proof { display: flex; flex-wrap: wrap; align-items: flex-start; gap: var(--ds-space-sm); }
    .iv-proof img { width: 11rem; max-width: 100%; border-radius: var(--ds-radius-md); border: 1px solid var(--border-default); }
    .iv-proof p { flex: 1 1 12rem; font-size: var(--ds-text-body); overflow-wrap: anywhere; }
    .iv-form { display: grid; gap: var(--ds-space-xs); }
    .iv-photo { display: flex; align-items: center; gap: var(--ds-space-xs); }
    .iv-photo img { width: 4rem; height: 4rem; object-fit: cover; border-radius: var(--ds-radius-sm); border: 1px solid var(--border-default); }
    .iv-file { display: none; }
    .iv-howbody { display: grid; gap: var(--ds-space-2xs); }
    .iv-howbody[hidden] { display: none; }
    .iv-howbody ol { display: flex; flex-wrap: wrap; list-style: none; }
    .iv-howbody li { font-weight: 600; color: var(--text-primary); }
    .iv-howbody li:not(:last-child)::after { content: '›'; margin: 0 0.5rem; color: var(--text-secondary); }

    /* One row, once there is room for it. The question that is open gets the width. */
    @container (min-width: 52rem) {
      .iv { padding: var(--ds-space-md) var(--ds-space-lg); }
      .iv-row { grid-template-columns: auto minmax(0, 1.35fr) minmax(0, 1fr); align-items: center; gap: 0 var(--ds-space-lg); }
      .iv-row--fix { grid-template-columns: auto minmax(0, 1fr) minmax(0, 1.35fr); }
      .iv-head { display: grid; justify-items: start; }
      .iv-cell, .iv-cell + .iv-cell { align-self: stretch; padding: 0 0 0 var(--ds-space-lg); border-top: 0; border-left: 1px solid var(--border-default); }
      .iv-act > * { min-height: 2.25rem; }
    }
  `],
})
export class IssueVerificationComponent {
  private readonly api = inject(IssueService);
  private readonly uploads = inject(UploadService);
  protected readonly auth = inject(AuthService);
  protected readonly i18n = injectIssueI18n();

  readonly issue = input.required<IssueDetail>();
  /** Heading element: 2 on the public page, 3 inside a staff portal. */
  readonly level = input<2 | 3>(2);
  /** The refreshed report after a vote or a "mark as fixed". */
  readonly changed = output<IssueDetail>();

  protected readonly uid = `iv-${nextId++}`;
  protected readonly REPORT_STATE = REPORT_STATE;
  protected readonly FIX_STATE = FIX_STATE;
  /** The life of a report — same wording as the post-submit panel. */
  protected readonly LIFE = ['Reported', 'Community verification', 'Reporter marks it fixed', 'Resolved (community-verified)'];
  protected readonly threshold = VERIFY_THRESHOLD;
  protected readonly slots = Array.from({ length: VERIFY_THRESHOLD }, (_, n) => n + 1);

  readonly howOpen = signal(false);
  readonly formOpen = signal(false);
  readonly busy = signal(false);
  readonly error = signal('');
  readonly uploading = signal(false);
  readonly photoError = signal('');
  readonly fixPhoto = signal('');
  fixNote = '';

  /** Confirm/dispute toggle: clicking your current vote withdraws it. */
  toggle(gate: VoteGate, value: VoteValue): void {
    if (this.busy()) return;
    const i = this.issue();
    const current = gate === 'report' ? i.myReportVote : i.myFixVote;
    this.run(current === value ? this.api.retractVote(i.id, gate) : this.api.vote(i.id, gate, value));
  }

  markFixed(): void {
    if (this.busy()) return;
    this.run(this.api.markFixed(this.issue().id, { note: this.fixNote.trim() || undefined, photoUrl: this.fixPhoto().trim() || undefined }));
  }

  /** Upload through the presign + EXIF-strip pipeline and attach the public URL. */
  onPhotoPicked(event: Event): void {
    const el = event.target as HTMLInputElement;
    const file = el.files?.[0];
    el.value = '';
    if (!file) return;
    const invalid = this.uploads.validate(file);
    this.photoError.set(invalid || '');
    if (invalid) return;
    this.uploading.set(true);
    this.uploads.uploadPhoto(file).then(
      (url) => { this.fixPhoto.set(url); this.uploading.set(false); },
      () => { this.uploading.set(false); this.photoError.set(this.i18n.t('Photo upload failed. Please try again.')); },
    );
  }

  private run(req: Observable<IssueDetail>): void {
    this.busy.set(true);
    this.error.set('');
    req.subscribe({
      next: (d) => {
        this.fixNote = '';
        this.fixPhoto.set('');
        this.formOpen.set(false);
        this.busy.set(false);
        this.changed.emit(d);
      },
      error: (e) => {
        this.error.set(e?.error?.error ?? this.i18n.t('Could not record your action. Please try again.'));
        this.busy.set(false);
      },
    });
  }
}
