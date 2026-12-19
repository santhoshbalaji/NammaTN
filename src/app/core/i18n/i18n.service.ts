import { Injectable, PLATFORM_ID, effect, inject, isDevMode, signal } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';

export type Lang = 'en' | 'ta';

const STORAGE_KEY = 'nammatn-lang';

type Dict = Readonly<Record<string, string>>;

/**
 * The main Tamil dictionary is its own lazy chunk: English readers never
 * download it. It loads before the first render when Tamil is active on boot
 * (see `provideAppInitializer` in app.config.ts) and on the EN→TA toggle.
 */
const loadMainDictionary = (): Promise<Dict> => import('./translations').then((m) => m.TA);

@Injectable({ providedIn: 'root' })
export class I18nService {
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  private readonly _lang = signal<Lang>(this.stored());
  readonly lang = this._lang.asReadonly();

  constructor() {
    effect(() => {
      const l = this._lang();
      if (!this.isBrowser) return; // no localStorage / document under SSR
      try { localStorage.setItem(STORAGE_KEY, l); } catch {}
      document.documentElement.lang = l === 'ta' ? 'ta' : 'en';
    });
  }

  /** The main Tamil dictionary, once loaded (null until then). */
  private readonly main = signal<Dict | null>(null);
  private mainLoad: Promise<void> | null = null;
  /** True while the EN→TA toggle waits for the dictionary chunk. */
  readonly loading = signal(false);

  /**
   * Switch language. EN→TA first loads the Tamil dictionary (once), so the UI
   * flips to Tamil in one step instead of showing English under `lang="ta"`;
   * {@link loading} is true meanwhile. If the chunk fails to load the UI stays
   * English. TA→EN is immediate.
   */
  toggle(): void {
    if (this._lang() === 'ta') {
      this._lang.set('en');
      return;
    }
    if (this.main()) {
      this._lang.set('ta');
      return;
    }
    if (this.loading()) return;
    this.loading.set(true);
    this.loadTamil()
      .then(() => this._lang.set('ta'), () => {})
      .finally(() => this.loading.set(false));
  }

  /** Load the main Tamil dictionary (idempotent; a failed load can be retried). */
  loadTamil(): Promise<void> {
    if (this.main()) return Promise.resolve();
    this.mainLoad ??= loadMainDictionary().then(
      (d) => this.main.set(d),
      (err) => {
        this.mainLoad = null;
        throw err;
      },
    );
    return this.mainLoad;
  }

  /**
   * Resolves once the active language can render: immediately for English,
   * after the dictionary chunk for Tamil. Awaited by an app initializer so a
   * Tamil reader's first paint is already Tamil. Never rejects — on a failed
   * load the text falls back to English keys, as for any missing entry.
   */
  ready(): Promise<void> {
    return this._lang() === 'ta' ? this.loadTamil().catch(() => {}) : Promise.resolve();
  }

  /**
   * Feature dictionaries registered at runtime by lazy routes (e.g. the admin
   * console's strings, `pages/admin/admin.i18n.ts`), so staff-only Tamil text
   * stays out of the initial bundle. The main `TA` dictionary wins on overlap.
   */
  private readonly extra = new Map<string, string>();

  /**
   * Register a lazily-loaded feature dictionary. Call it before the feature's
   * first render (a field initialiser of the routed component): lookups are not
   * reactive to registration, only to the language signal.
   */
  extend(dict: Readonly<Record<string, string>>): void {
    for (const k in dict) if (!this.extra.has(k)) this.extra.set(k, dict[k]);
  }

  /** Keys already warned about — one console line per missing key, not per render. */
  private readonly warned = new Set<string>();

  /** Translate a string. English text is the key; falls back to the key itself. */
  t(key: string): string {
    if (this._lang() === 'en') return key;
    const main = this.main();
    const ta = main?.[key] ?? this.extra.get(key);
    if (ta === undefined && main && isDevMode() && !this.warned.has(key)) {
      this.warned.add(key);
      console.warn(`[i18n] no Tamil entry for: ${JSON.stringify(key)}`);
    }
    return ta ?? key;
  }

  /**
   * {@link t} with named placeholders: `tf('{name} police station', { name })`.
   * The key (and its Tamil entry) keep the `{placeholder}` tokens, so word order
   * can differ per language.
   */
  tf(key: string, params: Record<string, string | number>): string {
    return this.t(key).replace(/\{(\w+)\}/g, (m, k: string) => (k in params ? String(params[k]) : m));
  }

  /**
   * Picks the API-shipped Tamil value (nameLocal/labelLocal — categories, field
   * labels, place names) when the UI is in Tamil, else the English value. The
   * backend already sends both; this is how they finally reach the screen.
   */
  pick(en: string, local?: string | null): string {
    return this._lang() === 'ta' && local ? local : en;
  }

  private stored(): Lang {
    if (!this.isBrowser) return 'en';
    try {
      // An explicit ?lang=en|ta wins (so the sitemap's hreflang alternates and
      // shared bilingual links land in the right language), then the saved choice.
      const param = new URLSearchParams(location.search).get('lang');
      if (param === 'ta' || param === 'en') return param;
      return localStorage.getItem(STORAGE_KEY) === 'ta' ? 'ta' : 'en';
    } catch {
      return 'en';
    }
  }
}
