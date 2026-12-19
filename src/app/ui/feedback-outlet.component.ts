import { ChangeDetectionStrategy, Component, computed, inject } from '@angular/core';
import { HlmToaster } from '@spartan-ng/helm/sonner';
import { I18nService } from '../core/i18n/i18n.service';
import { ThemeService } from '../core/theme/theme.service';
import { ConfirmDialogComponent } from './confirm-dialog.component';
import { ConfirmService } from './confirm.service';
import { PromptDialogComponent } from './prompt-dialog.component';
import { PromptService } from './prompt.service';

/**
 * `ui-feedback-outlet` — the ONE place the app's global feedback renders:
 * spartan's sonner `hlm-toaster` (driven by `ToastService`), the queued
 * `ConfirmService` alert-dialog and the queued `PromptService` input dialog. Mounted once in the root component inside an
 * `@defer` block, so it never renders during SSR/prerender (no hydration
 * mismatch) and its code stays out of the initial bundle.
 */
@Component({
  selector: 'ui-feedback-outlet',
  imports: [HlmToaster, ConfirmDialogComponent, PromptDialogComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <hlm-toaster
      [theme]="theme.resolved()"
      position="bottom-right"
      [closeButton]="true"
      [toastOptions]="{ classes: { toast: 'font-sans' } }"
    />
    <!-- @for keyed by id: each queued request mounts a fresh dialog, so two
         back-to-back asks both open (a plain [open] binding would stay "true"). -->
    @for (req of active(); track req.id) {
      <ui-confirm-dialog
        [open]="true"
        [title]="req.title"
        [message]="req.message ?? ''"
        [confirmLabel]="req.confirmLabel ?? i18n.t('OK')"
        [cancelLabel]="req.cancelLabel ?? i18n.t('Cancel')"
        [tone]="req.destructive ? 'danger' : 'default'"
        (confirmed)="confirm.settle(req.id, true)"
        (cancelled)="confirm.settle(req.id, false)"
      />
    }
    @for (req of activePrompt(); track req.id) {
      <ui-prompt-dialog
        [open]="true"
        [title]="req.title"
        [message]="req.message ?? ''"
        [label]="req.label"
        [placeholder]="req.placeholder ?? ''"
        [initial]="req.initial ?? ''"
        [maxLength]="req.maxLength"
        [allowEmpty]="!!req.allowEmpty"
        [confirmLabel]="req.confirmLabel ?? i18n.t('Save')"
        [cancelLabel]="req.cancelLabel ?? i18n.t('Cancel')"
        (submitted)="prompt.settle(req.id, $event)"
        (cancelled)="prompt.settle(req.id, null)"
      />
    }
  `,
  styles: [`:host { display: contents; }`],
})
export class FeedbackOutletComponent {
  protected readonly confirm = inject(ConfirmService);
  protected readonly theme = inject(ThemeService);
  protected readonly i18n = inject(I18nService);
  protected readonly prompt = inject(PromptService);
  protected readonly activePrompt = computed(() => {
    const p = this.prompt.current();
    return p ? [p] : [];
  });
  protected readonly active = computed(() => {
    const c = this.confirm.current();
    return c ? [c] : [];
  });
}
