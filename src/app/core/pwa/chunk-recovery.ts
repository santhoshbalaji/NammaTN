import { PLATFORM_ID, inject } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';
import { NavigationError } from '@angular/router';
import { SwUpdate } from '@angular/service-worker';

/**
 * Deploy-recovery for a fully lazy-loaded app.
 *
 * Every route here is a dynamic `import('./chunk-<hash>.js')`, and each deploy
 * replaces every content-hashed chunk with new hashes (outputHashing: all). A
 * browser tab that outlived a deploy — or a service-worker client pinned to a
 * now-stale version — still references the OLD hashes; the next lazy navigation
 * 404s with "Failed to fetch dynamically imported module". Because navigation
 * itself is what fails, the router silently aborts and the app looks frozen
 * (the shell paints, but clicks that route do nothing).
 *
 * These handlers recover by reloading onto fresh HTML + current chunk hashes,
 * loop-guarded so a genuinely broken deploy can't reload-spin.
 */

// Matches the dynamic-import failure across engines: Chromium ("Failed to fetch
// dynamically imported module"), Firefox ("error loading dynamically imported
// module"), Safari ("Importing a module script failed"), plus the legacy
// webpack/Angular ChunkLoadError name.
const DYNAMIC_IMPORT_FAILURE =
  /Failed to fetch dynamically imported module|error loading dynamically imported module|Importing a module script failed|ChunkLoadError/i;

const RELOAD_GUARD_KEY = 'nammatn:chunk-reload-at';
const RELOAD_GUARD_WINDOW_MS = 30_000;

/**
 * True the first time we hit a dead-chunk failure; false if we already reloaded
 * within the guard window — so if the *new* deploy is itself broken we surface
 * the error instead of spinning in an endless reload loop.
 */
function shouldReload(): boolean {
  try {
    const last = Number(sessionStorage.getItem(RELOAD_GUARD_KEY) ?? 0);
    if (Date.now() - last < RELOAD_GUARD_WINDOW_MS) return false;
    sessionStorage.setItem(RELOAD_GUARD_KEY, String(Date.now()));
  } catch {
    // sessionStorage can throw (private mode / disabled storage). A one-off
    // reload is still better than leaving the app wedged, so fall through.
  }
  return true;
}

/**
 * Router navigation error handler: when a lazy route's chunk is gone, hard-
 * navigate to the intended URL so the browser fetches fresh HTML referencing
 * the current chunk hashes. Covers tabs with no controlling service worker
 * (e.g. the first 30s of a visit, before ngsw registers). Wire into
 * provideRouter(withNavigationErrorHandler(...)).
 */
export function chunkLoadNavigationErrorHandler(navError: NavigationError): void {
  // Runs on the server too during prerender — there is nothing to reload there.
  if (typeof window === 'undefined') return;
  const err = navError.error as { message?: string } | string | undefined;
  const message = typeof err === 'string' ? err : String(err?.message ?? err ?? '');
  if (!DYNAMIC_IMPORT_FAILURE.test(message)) return;
  if (shouldReload()) window.location.assign(navError.url);
}

/**
 * Service-worker recovery. Runs as a browser-only app initializer.
 * - `unrecoverable`: ngsw's cache no longer matches the origin and it cannot
 *   serve the app version — only a reload onto the fresh build recovers.
 * - `VERSION_READY`: a newer build finished downloading. Activating it makes the
 *   SW stop serving this tab's old chunks, so we must reload in the same breath
 *   or the running tab's next import() would 404. To avoid discarding a
 *   half-filled form, we defer that until the tab is backgrounded.
 */
export function initChunkRecovery(): void {
  const platformId = inject(PLATFORM_ID);
  const updates = inject(SwUpdate);
  if (!isPlatformBrowser(platformId) || !updates.isEnabled) return;

  updates.unrecoverable.subscribe(() => {
    if (shouldReload()) document.location.reload();
  });

  updates.versionUpdates.subscribe((evt) => {
    if (evt.type !== 'VERSION_READY') return;
    const applyWhenHidden = () => {
      if (document.visibilityState !== 'hidden') return;
      document.removeEventListener('visibilitychange', applyWhenHidden);
      void updates.activateUpdate().then(() => document.location.reload());
    };
    if (document.visibilityState === 'hidden') applyWhenHidden();
    else document.addEventListener('visibilitychange', applyWhenHidden);
  });
}
