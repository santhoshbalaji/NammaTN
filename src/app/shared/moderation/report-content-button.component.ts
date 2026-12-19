import { ChangeDetectionStrategy, Component, inject, input, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { LucideDynamicIcon, LucideFlag } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmLabel } from '@spartan-ng/helm/label';
import { HlmRadio, HlmRadioGroup, HlmRadioIndicator } from '@spartan-ng/helm/radio-group';
import { HlmSpinner } from '@spartan-ng/helm/spinner';
import { AuthService } from '../../core/auth/auth.service';
import { I18nService } from '../../core/i18n/i18n.service';
import {
  FlagReason,
  FlagTargetType,
  ModerationService,
} from '../../core/moderation/moderation.service';
import { DialogComponent } from '../../ui/dialog.component';
import { InputDirective } from '../../ui/input.directive';
import { NoticeComponent } from '../../ui/notice.component';

let uidSeq = 0;

interface ReasonOption {
  value: FlagReason;
  label: string;
}

/**
 * "Report content" control (Apple Guideline 1.2 / Google Play UGC policy).
 *
 * Renders a small outline button; clicking it opens a `ui-dialog` (helm
 * dialog: focus trap + restore, Escape / backdrop close) with the six report
 * reasons as a helm radio group and an optional note that becomes required
 * only for "Other". On submit it POSTs `flagContent` with the given target
 * type + id — no author id is ever needed, so this works on anonymous reports
 * too. A failure is announced in a live critical notice inside the dialog;
 * success replaces the button with a "Thanks" status.
 *
 * Anonymous (signed-out) visitors get a sign-in link instead of the dialog, so
 * the flag is always attributable server-side.
 */
@Component({
  selector: 'app-report-content-button',
  imports: [
    FormsModule, RouterLink, LucideDynamicIcon, HlmButton, HlmLabel, HlmRadio, HlmRadioGroup, HlmRadioIndicator,
    HlmSpinner, DialogComponent, InputDirective, NoticeComponent,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @if (!auth.isAuthenticated()) {
      <a hlmBtn variant="outline" class="rc-btn" [routerLink]="['/login']" [queryParams]="{ returnUrl: returnUrl() }">
        <svg [lucideIcon]="icons.flag" aria-hidden="true"></svg>
        <span>{{ i18n.t('Report content') }}</span>
      </a>
    } @else if (submitted()) {
      <span class="rc-done" role="status">{{ i18n.t('Thanks — our team will review this') }}</span>
    } @else {
      <button hlmBtn variant="outline" type="button" class="rc-btn" aria-haspopup="dialog"
        (click)="open.set(true)">
        <svg [lucideIcon]="icons.flag" aria-hidden="true"></svg>
        <span>{{ i18n.t('Report content') }}</span>
      </button>

      <ui-dialog [open]="open()" (openChange)="$event ? open.set(true) : close()" size="sm"
        [title]="i18n.t('Report this content')" [description]="i18n.t('Why are you reporting this?')"
        [closeLabel]="i18n.t('Close')">
        <hlm-radio-group class="rc-reasons" [value]="reason()" (valueChange)="reason.set($any($event))"
          [attr.aria-label]="i18n.t('Why are you reporting this?')">
          @for (r of reasons; track r.value) {
            <label class="rc-reason">
              <hlm-radio [value]="r.value"><hlm-radio-indicator indicator /></hlm-radio>
              <span>{{ i18n.t(r.label) }}</span>
            </label>
          }
        </hlm-radio-group>

        @if (reason() === 'other') {
          <div class="rc-note">
            <label hlmLabel for="rc-note-{{ uid }}">{{ i18n.t('Please tell us more') }}</label>
            <textarea hlmInput id="rc-note-{{ uid }}" rows="3" required [ngModel]="note()" (ngModelChange)="note.set($event)"
              [attr.placeholder]="i18n.t('Add a short note (required for “Other”)')"></textarea>
          </div>
        }

        @if (status()) {
          <ui-notice class="rc-status" tone="critical" boxed live>{{ status() }}</ui-notice>
        }

        <div uiDialogFooter>
          <button hlmBtn variant="outline" size="sm" type="button" (click)="close()" [disabled]="busy()">
            {{ i18n.t('Cancel') }}
          </button>
          <button hlmBtn size="sm" type="button" (click)="submit()" [disabled]="busy() || !canSubmit()">
            @if (busy()) {
              <hlm-spinner class="rc-spin" aria-hidden="true" />
              {{ i18n.t('Submitting…') }}
            } @else {
              {{ i18n.t('Submit report') }}
            }
          </button>
        </div>
      </ui-dialog>
    }
  `,
  styles: [
    `
      :host { display: inline-flex; }
      /* helm outline button at the issue engagement-bar geometry (same as the
         follow / share buttons beside it). Unlayered: beats helm's sizes. */
      .rc-btn {
        height: auto; gap: var(--ds-space-xs); padding: var(--ds-space-xs) var(--ds-space-md);
        border: 1px solid var(--border-strong); border-radius: var(--ds-radius-md); background: var(--surface-card);
        color: var(--text-secondary); font-size: var(--ds-text-label); font-weight: 600; text-decoration: none;
      }
      .rc-btn:hover { background: var(--surface-hover); color: var(--text-primary); }
      .rc-btn svg { width: 1rem; height: 1rem; }
      .rc-done {
        display: inline-flex; align-items: center;
        font-size: var(--ds-text-meta); font-weight: 600; color: var(--status-resolved-fg);
      }
      .rc-reasons { display: flex; flex-direction: column; gap: var(--ds-space-xs); }
      .rc-reason {
        display: flex; align-items: center; gap: var(--ds-space-sm); cursor: pointer;
        font-size: var(--ds-text-body); line-height: var(--ds-text-body-leading); color: var(--text-primary);
      }
      .rc-note { display: flex; flex-direction: column; gap: var(--ds-space-xs); margin-top: var(--ds-space-md); }
      .rc-note textarea { resize: vertical; }
      .rc-status { margin-top: var(--ds-space-md); }
      .rc-spin { width: 1rem; height: 1rem; }
    `,
  ],
})
export class ReportContentButtonComponent {
  private readonly moderation = inject(ModerationService);
  readonly auth = inject(AuthService);
  readonly i18n = inject(I18nService);

  /** What kind of content this is (drives the flag's targetType). */
  readonly targetType = input.required<FlagTargetType>();
  /** The id of the content being reported (stringified before sending). */
  readonly targetId = input.required<string | number>();
  /** Where to return after signing in (defaults to the current path). */
  readonly returnUrl = input<string>('/');

  readonly open = signal(false);
  readonly busy = signal(false);
  readonly submitted = signal(false);
  readonly reason = signal<FlagReason | null>(null);
  readonly note = signal('');
  readonly status = signal('');

  readonly icons = { flag: LucideFlag };
  /** Unique per instance — several report buttons can share a page. */
  protected readonly uid = ++uidSeq;

  readonly reasons: ReasonOption[] = [
    { value: 'spam', label: 'Spam or scam' },
    { value: 'harassment', label: 'Harassment or bullying' },
    { value: 'hate_or_abuse', label: 'Hate speech or abuse' },
    { value: 'misinformation', label: 'False or misleading information' },
    { value: 'personal_info', label: 'Shares private personal information' },
    { value: 'other', label: 'Something else' },
  ];

  canSubmit(): boolean {
    const r = this.reason();
    if (!r) return false;
    if (r === 'other') return this.note().trim().length > 0;
    return true;
  }

  close(): void {
    this.open.set(false);
    this.status.set('');
  }

  submit(): void {
    const r = this.reason();
    if (!r || this.busy() || !this.canSubmit()) return;
    this.busy.set(true);
    this.status.set('');
    const note = this.note().trim();
    this.moderation
      .flagContent({
        targetType: this.targetType(),
        targetId: String(this.targetId()),
        reason: r,
        note: note || undefined,
      })
      .subscribe({
        next: () => {
          this.busy.set(false);
          this.open.set(false);
          this.submitted.set(true);
        },
        error: () => {
          this.busy.set(false);
          this.status.set(this.i18n.t('Could not submit your report. Please try again.'));
        },
      });
  }
}
