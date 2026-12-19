import { ChangeDetectionStrategy, Component, inject, signal } from '@angular/core';
import { Router } from '@angular/router';
import { LucideDownload, LucideLoaderCircle, LucideTrash2, LucideDynamicIcon } from '@lucide/angular';
import { DataRightsService } from '../../core/privacy/data-rights.service';
import { AuthService } from '../../core/auth/auth.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { HlmButton } from '@spartan-ng/helm/button';
import { ConfirmService } from '../../ui/confirm.service';
import { PanelComponent } from '../../ui/panel.component';
import { ToastService } from '../../ui/toast.service';

/**
 * DPDP data-rights controls (item D1): "Download my data" and "Delete my
 * account". Self-contained panel embedded in the Profile page and linked from
 * the /privacy legal page.
 *
 * The destructive delete asks through ConfirmService (the helm alert-dialog:
 * focus-trapped, keyboard-operable, themed). Progress and results are reported
 * with ToastService (sonner's polite live region) and mirrored in a visible
 * status line for the item C5 WCAG status-region requirement.
 */
@Component({
  selector: 'app-privacy-controls',
  imports: [LucideDynamicIcon, HlmButton, PanelComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-panel [title]="i18n.t('Privacy & your data')" [level]="2"
      [description]="i18n.t('Under the Digital Personal Data Protection Act you can download a copy of everything we hold about you, or permanently delete your account.')">
      <!-- Download -->
      <div class="pc-row">
        <div class="pc-text">
          <p class="pc-title">{{ i18n.t('Download my data') }}</p>
          <p class="pc-desc">{{ i18n.t('Get a machine-readable JSON copy of your profile, reports, votes and activity.') }}</p>
        </div>
        <button hlmBtn variant="outline" size="sm" type="button" (click)="download()" [disabled]="downloading()">
          @if (downloading()) {
            <svg [lucideIcon]="icons.spinner" class="h-4 w-4 animate-spin" aria-hidden="true"></svg>{{ i18n.t('Preparing your data…') }}
          } @else {
            <svg [lucideIcon]="icons.download" class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Download my data') }}
          }
        </button>
      </div>

      <!-- Delete -->
      <div class="pc-row pc-row--danger">
        <div class="pc-text">
          <p class="pc-title">{{ i18n.t('Delete my account') }}</p>
          <p class="pc-desc">{{ i18n.t('Permanently erase your account and personal data. This cannot be undone.') }}</p>
        </div>
        <button hlmBtn variant="destructive" size="sm" type="button" (click)="confirmDelete()" [disabled]="deleting()">
          @if (deleting()) {
            <svg [lucideIcon]="icons.spinner" class="h-4 w-4 animate-spin" aria-hidden="true"></svg>{{ i18n.t('Deleting…') }}
          } @else {
            <svg [lucideIcon]="icons.trash" class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Delete my account') }}
          }
        </button>
      </div>

      <!-- Live status region: SR users hear progress / success / errors. -->
      <p class="pc-status" [class.pc-status--error]="isError()" role="status" aria-live="polite">{{ status() }}</p>
    </ui-panel>
  `,
  styles: [
    `
      .pc-row { display: flex; align-items: center; justify-content: space-between; gap: var(--ds-space-sm); flex-wrap: wrap; padding: var(--ds-space-sm) 0; border-top: 1px solid var(--border-soft); }
      .pc-text { flex: 1 1 16rem; min-width: 0; }
      .pc-title { margin: 0; font-size: var(--ds-text-body); font-weight: 600; color: var(--text-primary); }
      .pc-row--danger .pc-title { color: var(--status-critical-fg); }
      .pc-desc { margin: 0.15rem 0 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
      .pc-status { margin: 0; min-height: 1.2em; font-size: var(--ds-text-meta); color: var(--status-resolved-fg); }
      .pc-status:empty { display: none; }
      .pc-status--error { color: var(--status-critical-fg); }
    `,
  ],
})
export class PrivacyControlsComponent {
  private readonly dataRights = inject(DataRightsService);
  private readonly auth = inject(AuthService);
  private readonly router = inject(Router);
  readonly i18n = inject(I18nService);
  private readonly confirm = inject(ConfirmService);
  private readonly toast = inject(ToastService);

  readonly downloading = signal(false);
  readonly deleting = signal(false);
  readonly status = signal('');
  readonly isError = signal(false);

  readonly icons = { download: LucideDownload, spinner: LucideLoaderCircle, trash: LucideTrash2 };

  async download(): Promise<void> {
    this.downloading.set(true);
    this.setStatus('', false);
    try {
      await this.dataRights.downloadMyData();
      this.setStatus(this.i18n.t('Your data has been downloaded.'), false);
      this.toast.success(this.i18n.t('Your data has been downloaded.'));
    } catch {
      this.setStatus(this.i18n.t('Could not prepare your data. Please try again.'), true);
      this.toast.error(this.i18n.t('Could not prepare your data. Please try again.'));
    } finally {
      this.downloading.set(false);
    }
  }

  async confirmDelete(): Promise<void> {
    const ok = await this.confirm.ask({
      title: this.i18n.t('Delete your account permanently?'),
      message: this.i18n.t('Your profile, reports and activity will be removed. You will be signed out immediately. This action is irreversible.'),
      confirmLabel: this.i18n.t('Yes, delete my account'),
      destructive: true,
    });
    if (ok) this.deleteAccount();
  }

  deleteAccount(): void {
    this.deleting.set(true);
    this.setStatus('', false);
    this.dataRights.deleteMyAccount().subscribe({
      next: () => {
        // Account gone server-side — drop the local session and leave the app.
        this.auth.clearLocalSession();
        void this.router.navigate(['/welcome']);
      },
      error: () => {
        this.deleting.set(false);
        this.setStatus(this.i18n.t('Could not delete your account. Please try again.'), true);
        this.toast.error(this.i18n.t('Could not delete your account. Please try again.'));
      },
    });
  }

  private setStatus(msg: string, error: boolean): void {
    this.isError.set(error);
    this.status.set(msg);
  }
}
