import { Component, computed, input, model, output } from '@angular/core';
import { BrnAlertDialogContent } from '@spartan-ng/brain/alert-dialog';
import { HlmAlertDialog, HlmAlertDialogContent } from '@spartan-ng/helm/alert-dialog';
import { ButtonComponent } from './button.component';

/**
 * Token-styled confirmation dialog — the platform's replacement for the native
 * `confirm()` and for hand-rolled per-feature modal panels. Built on spartan's
 * helm alert-dialog (brain `BrnAlertDialog` over the CDK dialog:
 * `role="alertdialog"` + `aria-modal`, focus trap, focus restore, scroll
 * block). Escape and a backdrop click cancel; the confirm button takes focus.
 *
 * Two-way `open` model drives visibility; `confirmed`/`cancelled` report the
 * outcome. Keep the caller's "what am I confirming" state (e.g. the row being
 * deleted) in the feature component and act on it in the `confirmed` handler.
 *
 *   <ui-confirm-dialog
 *     [(open)]="confirmOpen"
 *     [title]="i18n.t('Delete hospital')"
 *     [message]="..."
 *     tone="danger"
 *     (confirmed)="doDelete()" />
 */
@Component({
  selector: 'ui-confirm-dialog',
  imports: [ButtonComponent, HlmAlertDialog, HlmAlertDialogContent, BrnAlertDialogContent],
  template: `
    <hlm-alert-dialog
      [state]="open() ? 'open' : 'closed'"
      [aria-label]="title()"
      [closeOnOutsidePointerEvents]="true"
      autoFocus="ui-button[data-ui-confirm] > button"
      (closed)="onClosed()"
    >
      <hlm-alert-dialog-content *brnAlertDialogContent="let ctx" class="ui-cfm shadow-xl ring-0">
        <h2 class="text-base font-semibold text-(--text-primary)">{{ title() }}</h2>
        @if (message()) {
          <p class="mt-2 text-sm text-(--text-secondary)">{{ message() }}</p>
        }
        <div class="mt-5 flex justify-end gap-2">
          <ui-button variant="secondary" (click)="cancel()">{{ cancelLabel() }}</ui-button>
          <ui-button
            data-ui-confirm
            [variant]="tone() === 'danger' ? 'destructive' : 'primary'"
            [loading]="loading()"
            (click)="confirm()"
          >{{ confirmLabel() }}</ui-button>
        </div>
      </hlm-alert-dialog-content>
    </hlm-alert-dialog>
  `,
  styles: [`
    :host { display: contents; }
    /* The panel. Unlayered component CSS beats the helm content utilities. */
    .ui-cfm {
      position: relative; display: block; gap: 0; margin: 0; padding: 1.25rem;
      width: min(24rem, calc(100vw - 2rem)); max-width: none;
      border: 1px solid var(--border-default); border-radius: 0.75rem; background: var(--surface-card);
      line-height: 1.5; outline: none; animation: none;
    }
  `],
})
export class ConfirmDialogComponent {
  /** Two-way visibility. */
  readonly open = model(false);

  readonly title = input('Are you sure?');
  readonly message = input('');
  readonly confirmLabel = input('Confirm');
  readonly cancelLabel = input('Cancel');
  /** 'danger' renders the confirm button in the destructive tone. */
  readonly tone = input<'default' | 'danger'>('default');
  /** When true, keeps the dialog open with a spinner (caller closes on success). */
  readonly loading = input(false);

  readonly confirmed = output<void>();
  readonly cancelled = output<void>();

  /** True while a danger action is in flight — reserved for future styling. */
  readonly isDanger = computed(() => this.tone() === 'danger');

  confirm(): void {
    this.confirmed.emit();
    if (!this.loading()) this.open.set(false);
  }

  cancel(): void {
    this.open.set(false);
    this.cancelled.emit();
  }

  /** Escape / backdrop close the dialog in brain — report those as a cancel. */
  protected onClosed(): void {
    if (this.open()) this.cancel();
  }
}
