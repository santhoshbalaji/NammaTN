import { Component, inject, input, output, signal, ChangeDetectionStrategy } from '@angular/core';
import { Router } from '@angular/router';
import { LucideTriangleAlert, LucideMapPin } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { IssueStatusBadgeComponent } from './issue-status-badge.component';
import { Issue } from '../../core/issues/issue.models';
import { IssueService } from '../../core/issues/issue.service';
import { AuthService } from '../../core/auth/auth.service';
import { I18nService } from '../../core/i18n/i18n.service';

/**
 * Duplicate detection at report time: shows nearby/similar open issues so the
 * citizen can confirm/follow an existing one instead of filing a duplicate.
 */
@Component({
  selector: 'app-duplicate-prompt',
  imports: [HlmButton, LucideTriangleAlert, LucideMapPin, IssueStatusBadgeComponent],
  template: `
    <div class="dup">
      <div class="dup-head">
        <svg lucideTriangleAlert class="h-4 w-4" aria-hidden="true"></svg>
        <strong>{{ issues().length }} {{ issues().length === 1 ? i18n.t('similar issue') : i18n.t('similar issues') }} {{ i18n.t('nearby') }}</strong>
      </div>
      <p class="dup-sub">{{ i18n.t('Is your problem one of these? Open it to confirm or follow it instead of filing a duplicate.') }}</p>
      <ul class="dup-list">
        @for (i of issues(); track i.id) {
          <li class="dup-item">
            <button hlmBtn variant="secondary" type="button" class="dup-open" (click)="goto(i.id)">
              <span class="dup-title">{{ i.title }}</span>
              <span class="dup-meta">
                <app-issue-status-badge [status]="i.displayStatus" />
                @if (i.districtName) { <span><svg lucideMapPin class="h-3 w-3"></svg> {{ i.districtName }}</span> }
              </span>
            </button>
            <button hlmBtn variant="outline" size="sm" type="button" class="dup-follow" [disabled]="busyId() === i.id" (click)="follow(i.id)">
              {{ busyId() === i.id ? '…' : (auth.isAuthenticated() ? i18n.t('Follow') : i18n.t('Sign in')) }}
            </button>
          </li>
        }
      </ul>
      <button hlmBtn variant="link" size="xs" type="button" class="dup-new" (click)="dismiss.emit()">{{ i18n.t('Report a new issue anyway') }} →</button>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .dup { background: var(--status-pending-bg); border: 1px solid var(--status-pending-border); border-radius: 0.75rem; padding: 1rem; display: flex; flex-direction: column; gap: 0.6rem; }
      .dup-head { display: flex; align-items: center; gap: 0.5rem; color: var(--status-pending-fg); font-size: 0.9rem; }
      .dup-sub { font-size: 0.82rem; color: var(--text-muted-warm); margin: 0; }
      .dup-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 0.5rem; }
      .dup-item { display: flex; gap: 0.5rem; align-items: stretch; }
      /* hlmBtn secondary, re-shaped into a two-line row (unlayered CSS wins). */
      .dup-open { flex: 1; min-width: 0; height: auto; flex-direction: column; align-items: flex-start; gap: 0.3rem; padding: 0.55rem 0.7rem; border-color: var(--status-pending-border); white-space: normal; text-align: left; font-weight: 400; }
      .dup-title { font-weight: 600; color: var(--text-primary); font-size: 0.86rem; }
      .dup-meta { display: flex; gap: 0.6rem; align-items: center; font-size: 0.74rem; color: var(--text-muted); }
      .dup-follow { height: auto; color: var(--text-brand); }
      .dup-new { align-self: flex-start; padding: 0; color: var(--status-pending-fg); font-size: 0.82rem; }
    `
  ]
})
export class DuplicatePromptComponent {
  private readonly issuesApi = inject(IssueService);
  private readonly router = inject(Router);
  readonly auth = inject(AuthService);
  readonly i18n = inject(I18nService);

  readonly issues = input.required<Issue[]>();
  readonly dismiss = output<void>();

  readonly busyId = signal<number | null>(null);

  goto(id: number): void {
    void this.router.navigate(['/issues', id]);
  }

  follow(id: number): void {
    if (!this.auth.isAuthenticated()) {
      void this.router.navigate(['/login'], { queryParams: { returnUrl: '/issues/' + id } });
      return;
    }
    this.busyId.set(id);
    this.issuesApi.follow(id).subscribe({
      next: () => {
        this.busyId.set(null);
        this.goto(id);
      },
      error: () => this.busyId.set(null)
    });
  }
}
