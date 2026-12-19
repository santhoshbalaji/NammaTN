import { Injectable, PLATFORM_ID, computed, effect, inject, signal } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';
import { clearTokenColorCache, tokenColor } from './token-color';

/**
 * The user's theme preference.
 *  • `system` — follow the OS `prefers-color-scheme`.
 *  • `light` / `dark` — an explicit choice that overrides the OS setting.
 *
 * The default when nothing is stored is `light` (applied regardless of the OS).
 */
export type ThemePref = 'system' | 'light' | 'dark';

/** The effective, resolved scheme actually painted on screen. */
export type ResolvedTheme = 'light' | 'dark';

const STORAGE_KEY = 'nammatn-theme';

/**
 * Theme controller — light / dark / follow-system, persisted and SSR-safe.
 *
 * The *resolved* scheme is applied via a `data-theme` attribute on `<html>`; the
 * matching `:root[data-theme="dark"]` / `[data-theme="light"]` blocks in
 * src/styles/theme-overrides.css paint it. This includes `system`, which
 * resolves to light|dark from the OS query and is reflected the same way — we do
 * NOT rely on the bare `prefers-color-scheme` media block for it, because a
 * later plain `:root` rule in design-tokens.css overrides that block (media
 * queries add no specificity). Reflecting an explicit attribute sidesteps the
 * cascade entirely so `system` actually follows the OS.
 *
 * Mirrors I18nService: a signal source of truth, an effect that persists +
 * reflects the choice to the DOM, and a `window`/`localStorage` guard so it is
 * inert under SSR/prerender (no theme flash there — the prerendered HTML carries
 * no attribute and falls back to the media query until the client hydrates).
 */
@Injectable({ providedIn: 'root' })
export class ThemeService {
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  private readonly _pref = signal<ThemePref>(this.stored());

  /** Live OS preference, tracked so `system` resolves reactively. */
  private readonly _systemDark = signal<boolean>(this.systemPrefersDark());

  /** The user's stored preference (system | light | dark). */
  readonly pref = this._pref.asReadonly();

  /** The scheme actually rendered right now (light | dark). */
  readonly resolved = computed<ResolvedTheme>(() => {
    const p = this._pref();
    if (p === 'system') return this._systemDark() ? 'dark' : 'light';
    return p;
  });

  /** Convenience flag for templates. */
  readonly isDark = computed(() => this.resolved() === 'dark');

  constructor() {
    // React to OS theme changes while the preference is `system`.
    if (this.isBrowser && typeof window.matchMedia === 'function') {
      const mq = window.matchMedia('(prefers-color-scheme: dark)');
      const onChange = (e: MediaQueryListEvent) => this._systemDark.set(e.matches);
      // addEventListener is the modern API; older Safari only has addListener.
      if (typeof mq.addEventListener === 'function') mq.addEventListener('change', onChange);
      else if (typeof mq.addListener === 'function') mq.addListener(onChange);
    }

    // Persist the preference and reflect the resolved scheme to the DOM.
    effect(() => {
      const pref = this._pref();
      const resolved = this.resolved();
      if (!this.isBrowser) return; // no localStorage / document under SSR
      try {
        localStorage.setItem(STORAGE_KEY, pref);
      } catch {
        /* private mode / quota — non-fatal */
      }
      const root = document.documentElement;
      // Always reflect the resolved scheme (light|dark) as an explicit attribute,
      // including for `system` (resolved from the OS query above). The proven
      // [data-theme] token blocks then paint every case; we can't lean on the
      // prefers-color-scheme media query because a later plain :root rule in
      // design-tokens.css overrides it. Reactive: when the OS flips while on
      // `system`, `resolved` recomputes and this effect re-applies the attribute.
      root.setAttribute('data-theme', resolved);
      // Map/canvas colours are read once from CSS vars and cached — drop the
      // cache so the next read (and syncThemeColor below) picks up the new
      // theme's token values now that the attribute is applied.
      clearTokenColorCache();
      // Keep the browser UI (address bar, etc.) in step with the surface.
      this.syncThemeColor(resolved);
    });
  }

  /** Set an explicit preference (system | light | dark). */
  set(pref: ThemePref): void {
    this._pref.set(pref);
  }

  /**
   * Cycle the toggle: light → dark → system → light. A single control that
   * walks all three states, used in the sidebar footer and landing nav.
   */
  cycle(): void {
    this._pref.update((p) => (p === 'light' ? 'dark' : p === 'dark' ? 'system' : 'light'));
  }

  private stored(): ThemePref {
    // Default to light regardless of the OS — `system` is an explicit opt-in.
    if (!this.isBrowser) return 'light';
    try {
      const v = localStorage.getItem(STORAGE_KEY);
      return v === 'light' || v === 'dark' || v === 'system' ? v : 'light';
    } catch {
      return 'light';
    }
  }

  private systemPrefersDark(): boolean {
    if (!this.isBrowser || typeof window.matchMedia !== 'function') return false;
    return window.matchMedia('(prefers-color-scheme: dark)').matches;
  }

  /** Point the <meta name="theme-color"> at the active page surface. */
  private syncThemeColor(resolved: ResolvedTheme): void {
    if (!this.isBrowser) return;
    const meta = document.querySelector<HTMLMetaElement>('meta[name="theme-color"]');
    if (!meta) return;
    // Resolve from the design tokens (the single source of truth) so the colour
    // tracks any future palette change. Light keeps the crimson brand chrome
    // (--brand), dark uses the page surface (--surface-page). If a token can't
    // be read (no computed styles), the static theme-color in index.html
    // (--brand) is left in place rather than mirroring tokens as hex here.
    const color = resolved === 'dark' ? tokenColor('--surface-page') : tokenColor('--brand');
    if (color) meta.setAttribute('content', color);
  }
}
