import { Injectable, PLATFORM_ID, inject } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';
import { toast } from '@spartan-ng/brain/sonner';

/** Extra toast options. Text is passed in already translated (`i18n.t(...)`). */
export interface ToastOptions {
  /** Second line under the title (translated). */
  description?: string;
  /** Milliseconds before auto-dismiss (default 4000; errors 6000). */
  duration?: number;
}

/**
 * `ToastService` — non-blocking feedback on spartan's sonner (`hlm-toaster`,
 * mounted once in the app shell by `ui-feedback-outlet`). Use it instead of
 * `alert()` for "saved", "copied", "failed to load" style messages.
 *
 *   private readonly toast = inject(ToastService);
 *   this.toast.success(this.i18n.t('Saved'));
 *   this.toast.error(this.i18n.t('Could not save'), { description: err.message });
 *
 * The service never translates: callers pass `i18n.t('…')` text. It is a no-op
 * under SSR/prerender (there is nobody to see a toast there). Returns the toast
 * id (or `null` on the server) so a caller can `dismiss(id)`.
 */
@Injectable({ providedIn: 'root' })
export class ToastService {
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));

  success(message: string, opts: ToastOptions = {}): string | number | null {
    return this.isBrowser ? toast.success(message, opts) : null;
  }

  error(message: string, opts: ToastOptions = {}): string | number | null {
    return this.isBrowser ? toast.error(message, { duration: 6000, ...opts }) : null;
  }

  info(message: string, opts: ToastOptions = {}): string | number | null {
    return this.isBrowser ? toast.info(message, opts) : null;
  }

  /** Dismiss one toast by id, or every toast when called without an id. */
  dismiss(id?: string | number): void {
    if (this.isBrowser) toast.dismiss(id);
  }
}
