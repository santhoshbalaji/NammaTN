import { Injectable, PLATFORM_ID, computed, inject, signal } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';

/** What to ask. Every string is passed in already translated (`i18n.t(...)`). */
export interface ConfirmOptions {
  title: string;
  message?: string;
  /** Confirm button text — defaults to the translated "OK" (or "Delete" when destructive). */
  confirmLabel?: string;
  /** Cancel button text — defaults to the translated "Cancel". */
  cancelLabel?: string;
  /** Renders the confirm button in the destructive (status-critical) tone. */
  destructive?: boolean;
}

/** A queued request, read by `ui-feedback-outlet`. */
export interface ConfirmRequest extends ConfirmOptions {
  readonly id: number;
  readonly resolve: (ok: boolean) => void;
}

/**
 * `ConfirmService` — the promise-based replacement for the native `confirm()`.
 * Renders spartan's helm alert-dialog (via `ui-confirm-dialog`:
 * `role="alertdialog"`, focus trap + restore, Escape/backdrop = cancel) from the
 * single `ui-feedback-outlet` mounted in the app shell.
 *
 *   private readonly confirm = inject(ConfirmService);
 *   if (await this.confirm.ask({
 *     title: this.i18n.t('Delete hospital'),
 *     message: this.i18n.t('This cannot be undone.'),
 *     destructive: true,
 *   })) { this.delete(); }
 *
 * Requests queue: a second `ask()` while one is open shows after the first is
 * answered. Under SSR/prerender it resolves `false` immediately (nothing can
 * be confirmed on the server).
 */
@Injectable({ providedIn: 'root' })
export class ConfirmService {
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  private nextId = 1;
  private readonly queue = signal<readonly ConfirmRequest[]>([]);

  /** The request on screen (head of the queue), or null. */
  readonly current = computed<ConfirmRequest | null>(() => this.queue()[0] ?? null);

  /** Ask the user; resolves `true` on confirm, `false` on cancel/Escape/backdrop. */
  ask(opts: ConfirmOptions): Promise<boolean> {
    if (!this.isBrowser) return Promise.resolve(false);
    return new Promise<boolean>((resolve) => {
      const req: ConfirmRequest = { ...opts, id: this.nextId++, resolve };
      this.queue.update((q) => [...q, req]);
    });
  }

  /** Called by the outlet when the on-screen request is answered. */
  settle(id: number, ok: boolean): void {
    const req = this.queue().find((r) => r.id === id);
    if (!req) return;
    this.queue.update((q) => q.filter((r) => r.id !== id));
    req.resolve(ok);
  }
}
