/**
 * Runtime bridge from CSS design tokens to literal color strings.
 *
 * Leaflet (`setStyle({ fillColor })`), canvas and d3 need concrete color
 * strings — they cannot consume `var(--token)`. So map + data-viz code resolves
 * tokens through this helper instead of hardcoding hex. The single source of
 * truth stays `src/styles/design-tokens.css`; change a color there and the map
 * follows on next read.
 *
 * Values are read via `getComputedStyle(:root)` and cached. If a theme switch is
 * ever added (dark mode is deferred), call `clearTokenColorCache()` after it.
 */

const cache = new Map<string, string>();

/** Normalize `brand` / `--brand` / `  --brand ` to `--brand`. */
function normalize(name: string): string {
  const trimmed = name.trim();
  return trimmed.startsWith('--') ? trimmed : `--${trimmed}`;
}

/**
 * Resolve a single design token to its computed color string.
 * Returns `fallback` (default `''`) when unavailable; warns in dev on a miss
 * with no fallback so token typos surface instead of rendering transparent.
 */
export function tokenColor(name: string, fallback = ''): string {
  const key = normalize(name);
  const hit = cache.get(key);
  if (hit !== undefined) return hit || fallback;

  if (typeof document === 'undefined' || typeof getComputedStyle === 'undefined') {
    return fallback; // non-browser (SSR / tests)
  }

  const value = getComputedStyle(document.documentElement).getPropertyValue(key).trim();
  cache.set(key, value);

  if (!value && !fallback && typeof ngDevMode !== 'undefined' && ngDevMode) {
    // eslint-disable-next-line no-console
    console.warn(`[token-color] token "${key}" resolved to empty — check design-tokens.css`);
  }
  return value || fallback;
}

/** Resolve many tokens at once (e.g. a choropleth ramp). */
export function tokenColors(names: string[], fallback = ''): string[] {
  return names.map((n) => tokenColor(n, fallback));
}

/** Drop cached values — call after a runtime theme change. */
export function clearTokenColorCache(): void {
  cache.clear();
}

declare const ngDevMode: boolean | undefined;
