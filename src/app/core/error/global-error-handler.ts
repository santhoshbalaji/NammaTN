import { ErrorHandler, Injectable, Injector, inject } from '@angular/core';
import { environment } from '../../../environments/environment';
import { VisitorsService } from '../visitors/visitors.service';

/**
 * Reports uncaught frontend errors to the backend log (rate-limited there) —
 * otherwise citizen-facing JS errors are invisible to the operator. Privacy:
 * the error text, current path and a clipped stack are sent to our own server
 * only — no third-party error tracker. Our own Umami gets the type of the error,
 * the page and the place in our code, to group the same error together.
 * Capped per session so a render-loop error can't flood anything.
 */
@Injectable()
export class GlobalErrorHandler implements ErrorHandler {
  private readonly injector = inject(Injector);
  private readonly reported = new Set<string>();

  handleError(error: unknown): void {
    console.error(error);
    const err = error as { message?: string; stack?: string } | undefined;
    const message = String(err?.message ?? error ?? 'unknown error').slice(0, 500);
    if (this.reported.size >= 5 || this.reported.has(message)) return;
    this.reported.add(message);
    try {
      void fetch(`${environment.apiUrl}/logs/client`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          message,
          url: location.pathname,
          stack: String(err?.stack ?? '').slice(0, 1500),
        }),
        keepalive: true,
      }).catch(() => {});
      this.injector.get(VisitorsService).error(error);
    } catch { /* reporting must never throw */ }
  }
}
