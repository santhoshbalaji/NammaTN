import { TestBed } from '@angular/core/testing';
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';

import { ThemeService } from './theme.service';

/**
 * ThemeService under test: the source-of-truth preference signal, how it
 * resolves `system` against the OS query, how it reflects a manual choice onto
 * `<html data-theme>`, and that it persists to localStorage. We stub
 * `matchMedia` (jsdom doesn't implement it) so the OS-dark branch is testable.
 */
describe('ThemeService', () => {
  let systemDark: boolean;
  let store: Record<string, string>;

  function makeService(): ThemeService {
    TestBed.configureTestingModule({ providers: [ThemeService] });
    return TestBed.inject(ThemeService);
  }

  beforeEach(() => {
    systemDark = false;
    store = {};

    // localStorage shim backed by an in-memory map.
    vi.stubGlobal('localStorage', {
      getItem: (k: string) => (k in store ? store[k] : null),
      setItem: (k: string, v: string) => {
        store[k] = String(v);
      },
      removeItem: (k: string) => {
        delete store[k];
      },
      clear: () => {
        store = {};
      },
    });

    // matchMedia shim — only the dark-scheme query is consulted.
    vi.stubGlobal('matchMedia', (query: string) => ({
      matches: query.includes('dark') ? systemDark : false,
      media: query,
      addEventListener: () => {},
      removeEventListener: () => {},
      addListener: () => {},
      removeListener: () => {},
    }));

    document.documentElement.removeAttribute('data-theme');
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    document.documentElement.removeAttribute('data-theme');
  });

  it('defaults to "light" with no stored preference, regardless of OS', () => {
    systemDark = true; // even on a dark OS, the default is light.
    const theme = makeService();
    expect(theme.pref()).toBe('light');
    TestBed.flushEffects();
    expect(document.documentElement.getAttribute('data-theme')).toBe('light');
    expect(theme.resolved()).toBe('light');
  });

  it('resolves "system" to dark and reflects data-theme="dark" when the OS prefers dark', () => {
    systemDark = true;
    const theme = makeService();
    theme.set('system');
    expect(theme.resolved()).toBe('dark');
    expect(theme.isDark()).toBe(true);
    // The resolved scheme is reflected explicitly so the [data-theme] blocks win
    // (the bare prefers-color-scheme media query is overridden downstream).
    TestBed.flushEffects();
    expect(document.documentElement.getAttribute('data-theme')).toBe('dark');
  });

  it('writes data-theme="dark" and persists when set to dark explicitly', () => {
    const theme = makeService();
    theme.set('dark');
    TestBed.flushEffects();
    expect(theme.resolved()).toBe('dark');
    expect(document.documentElement.getAttribute('data-theme')).toBe('dark');
    expect(store['nammatn-theme']).toBe('dark');
  });

  it('forces light over a dark OS when set to light explicitly', () => {
    systemDark = true;
    const theme = makeService();
    theme.set('light');
    TestBed.flushEffects();
    expect(theme.resolved()).toBe('light');
    expect(document.documentElement.getAttribute('data-theme')).toBe('light');
  });

  it('reflects the resolved scheme when set back to system, and persists "system"', () => {
    const theme = makeService(); // systemDark = false (OS light)
    theme.set('dark');
    TestBed.flushEffects();
    expect(document.documentElement.getAttribute('data-theme')).toBe('dark');
    theme.set('system');
    TestBed.flushEffects();
    // OS is light, so system resolves to light and is reflected as such.
    expect(document.documentElement.getAttribute('data-theme')).toBe('light');
    expect(store['nammatn-theme']).toBe('system');
  });

  it('cycles light -> dark -> system -> light', () => {
    store['nammatn-theme'] = 'light';
    const theme = makeService();
    expect(theme.pref()).toBe('light');
    theme.cycle();
    expect(theme.pref()).toBe('dark');
    theme.cycle();
    expect(theme.pref()).toBe('system');
    theme.cycle();
    expect(theme.pref()).toBe('light');
  });

  it('hydrates from a stored preference', () => {
    store['nammatn-theme'] = 'dark';
    const theme = makeService();
    expect(theme.pref()).toBe('dark');
    expect(theme.resolved()).toBe('dark');
  });
});
