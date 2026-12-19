import { Component, inject, input, output, signal, ChangeDetectionStrategy } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideEye, LucideEyeOff } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { IssueService } from '../../core/issues/issue.service';
import { IssueDetail } from '../../core/issues/issue.models';
import { AuthService } from '../../core/auth/auth.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { ToastService } from '../../ui/toast.service';

/** Follow / watch toggle for an issue. Anonymous users get a sign-in prompt. */
@Component({
  selector: 'app-follow-button',
  imports: [RouterLink, HlmButton, LucideEye, LucideEyeOff],
  template: `
    @if (auth.isAuthenticated()) {
      <button hlmBtn variant="outline" type="button" class="eng-btn" [class.active]="active()" [attr.aria-pressed]="active()" [disabled]="busy()" (click)="toggle()">
        @if (active()) { <svg lucideEye class="h-4 w-4" aria-hidden="true"></svg> } @else { <svg lucideEyeOff class="h-4 w-4" aria-hidden="true"></svg> }
        <span>{{ active() ? i18n.t('Following') : i18n.t('Follow') }}</span>
      </button>
    } @else {
      <a hlmBtn variant="outline" class="eng-btn" [routerLink]="['/login']" [queryParams]="{ returnUrl: '/issues/' + issueId() }">
        <svg lucideEyeOff class="h-4 w-4" aria-hidden="true"></svg>
        <span>{{ i18n.t('Follow') }}</span>
      </a>
    }
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      /* helm outline button at the issue engagement-bar geometry (matches the
         share / report / visibility buttons beside it). Unlayered: beats the
         helm size utilities. */
      .eng-btn {
        height: auto; gap: var(--ds-space-xs); padding: var(--ds-space-xs) var(--ds-space-md);
        border: 1px solid var(--border-strong); border-radius: var(--ds-radius-md); background: var(--surface-card);
        color: var(--text-secondary); font-size: var(--ds-text-label); font-weight: 600; text-decoration: none;
      }
      .eng-btn:hover { background: var(--surface-hover); color: var(--text-primary); }
      .eng-btn.active { background: var(--control-selected); border-color: var(--brand); color: var(--brand); }
    `
  ]
})
export class FollowButtonComponent {
  private readonly issues = inject(IssueService);
  readonly auth = inject(AuthService);
  readonly i18n = inject(I18nService);
  private readonly toast = inject(ToastService);

  readonly issueId = input.required<number>();
  readonly active = input<boolean>(false);
  readonly changed = output<IssueDetail>();

  readonly busy = signal(false);

  toggle(): void {
    if (this.busy()) return;
    this.busy.set(true);
    const req$ = this.active() ? this.issues.unfollow(this.issueId()) : this.issues.follow(this.issueId());
    req$.subscribe({
      next: (detail) => {
        this.changed.emit(detail);
        this.busy.set(false);
      },
      error: () => {
        this.busy.set(false);
        // Was silent: the button just reverted with no explanation.
        this.toast.error(this.i18n.t('Could not update follow status. Please try again.'));
      }
    });
  }
}
