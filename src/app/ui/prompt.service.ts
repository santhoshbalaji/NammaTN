import { Injectable, PLATFORM_ID, computed, inject, signal } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';

/** What to ask. Every string is passed in already translated (`i18n.t(...)`). */
export interface PromptOptions {
  title: string;
  /** Optional line under the title. */
  message?: string;
  /** Visible label of the text field. */
  label: string;
  placeholder?: string;
  /** Pre-filled value. */
  initial?: string;
  /** Confirm button text — defaults to the translated "Save". */
  confirmLabel?: string;
  /** Cancel button text — defaults to the translated "Cancel". */
  cancelLabel?: string;
  /** Upper bound on the answer's length (the input's `maxlength`). */
  maxLength?: number;
  /** Allow submitting an empty answer (default false: Save stays disabled). */
  allowEmpty?: boolean;
}

/** A queued request, read by `ui-feedback-outlet`. */
export interface PromptRequest extends PromptOptions {
  readonly id: number;
  readonly resolve: (value: string | null) => void;
}

/**
 * `PromptService` — the promise-based replacement for the native `prompt()`.
 * Renders a helm dialog with one labelled `hlmInput` (`ui-prompt-dialog`:
 * `role="dialog"`, focus moves to the field, Enter submits, Escape/backdrop/✕
 * cancel) from the single `ui-feedback-outlet` mounted in the app shell.
 *
 *   private readonly prompt = inject(PromptService);
 *   const name = await this.prompt.ask({
 *     title: this.i18n.t('Save this view'),
 *     label: this.i18n.t('View name'),
 *   });
 *   if (name) { … }
 *
 * Resolves the trimmed answer, or `null` on cancel. Requests queue like
 * `ConfirmService`; under SSR/prerender it resolves `null` immediately.
 */
@Injectable({ providedIn: 'root' })
export class PromptService {
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  private nextId = 1;
  private readonly queue = signal<readonly PromptRequest[]>([]);

  /** The request on screen (head of the queue), or null. */
  readonly current = computed<PromptRequest | null>(() => this.queue()[0] ?? null);

  ask(opts: PromptOptions): Promise<string | null> {
    if (!this.isBrowser) return Promise.resolve(null);
    return new Promise<string | null>((resolve) => {
      const req: PromptRequest = { ...opts, id: this.nextId++, resolve };
      this.queue.update((q) => [...q, req]);
    });
  }

  /** Called by the outlet when the on-screen request is answered (`null` = cancelled). */
  settle(id: number, value: string | null): void {
    const req = this.queue().find((r) => r.id === id);
    if (!req) return;
    this.queue.update((q) => q.filter((r) => r.id !== id));
    req.resolve(value === null ? null : value.trim());
  }
}
