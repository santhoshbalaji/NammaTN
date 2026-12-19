import { DOCUMENT, isPlatformBrowser } from '@angular/common';
import { Inject, Injectable, PLATFORM_ID, inject } from '@angular/core';
import { Meta, Title } from '@angular/platform-browser';
import { ActivatedRouteSnapshot, ResolveEnd, Router } from '@angular/router';

import { I18nService } from '../i18n/i18n.service';
import { TenantService } from '../tenant/tenant.service';

/** Per-page social-share metadata. Everything except `title` is optional. */
export interface PageMeta {
  title: string;
  description?: string;
  /** Path or absolute URL of the share image. Defaults to the brand logo. */
  image?: string;
  /** Canonical path (e.g. `/issues/42`) or absolute URL. Defaults to the current location. */
  url?: string;
  /** Open Graph type — `website` (default) or `article` for detail pages. */
  type?: 'website' | 'article';
  /** twitter:card style — defaults to `summary_large_image`. */
  card?: 'summary' | 'summary_large_image';
}

const SITE_NAME = 'NammaTN';
const DEFAULT_DESCRIPTION =
  'NammaTN — report civic issues and track government progress across Tamil Nadu.';
const DEFAULT_IMAGE = '/assets/logo/icon-512.png';

/**
 * Query parameters that select genuinely different, indexable content and so
 * stay in the canonical URL. Everything else (`context`, `name`, `returnUrl`,
 * `utm_*`, …) is presentation/tracking noise and is dropped, so Google folds
 * those variants into one URL instead of indexing each.
 */
export const CANONICAL_PARAMS = ['lang', 'district', 'districtId', 'acId', 'category', 'type', 'era'] as const;

/**
 * Canonical form of a path + query: no trailing slash (except the root), only
 * {@link CANONICAL_PARAMS} kept (in a stable order), no fragment.
 */
export function canonicalPath(url: string): string {
  const [beforeHash] = url.split('#');
  const [rawPath, rawQuery = ''] = beforeHash.split('?');
  let path = rawPath || '/';
  if (path.length > 1) path = path.replace(/\/+$/, '') || '/';
  const params = new URLSearchParams(rawQuery);
  const kept = new URLSearchParams();
  for (const key of CANONICAL_PARAMS) {
    const v = params.get(key);
    // English is the default language: /x?lang=en is the same page as /x.
    if (v && !(key === 'lang' && v !== 'ta')) kept.set(key, v);
  }
  const q = kept.toString();
  return q ? `${path}?${q}` : path;
}

/**
 * Sets the document title + Open Graph / Twitter meta tags for the current page.
 *
 * Works under SSR/prerender (uses Angular's DOM-platform `Meta`/`Title`), so the
 * tags are baked into the prerendered HTML that crawlers and link unfurlers read
 * — the whole point of item 7. On the client it updates the same tags on
 * navigation. Absolute URLs are resolved against the document origin when one is
 * available (browser, or the SSR request when configured); otherwise the
 * production origin is used so prerendered tags carry a real URL.
 */
@Injectable({ providedIn: 'root' })
export class MetaService {
  private readonly meta = inject(Meta);
  private readonly titleSvc = inject(Title);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  private readonly router = inject(Router);
  private readonly tenant = inject(TenantService);
  private readonly i18n = inject(I18nService);

  // Production origin baked into prerendered output. At prerender time each
  // worker runs on a throwaway localhost port, so we must NOT use that origin
  // for og:url/canonical — keep this in sync with the deployed domain.
  private readonly prodOrigin = 'https://nammatn.in';
  /** Set by noindex(), cleared on each navigation: keeps set() from re-adding hreflang. */
  private noindexed = false;
  /** False until the first navigation, the one the server rendered the head for. */
  private navigated = false;

  constructor(@Inject(DOCUMENT) private readonly doc: Document) {
    // Reset the per-page tags before every route activates, so a page that
    // sets no metadata never inherits the previous page's description,
    // canonical or noindex — and still gets a correct self-canonical. Runs at
    // ResolveEnd (before components init), so pages that call set()/noindex()
    // in ngOnInit or after loading data always win.
    this.router.events.subscribe((e) => {
      if (e instanceof ResolveEnd) this.resetFor(e.urlAfterRedirects, e.state.root);
    });
  }

  /** Defaults for a freshly activated route (see constructor). */
  private resetFor(url: string, root?: ActivatedRouteSnapshot): void {
    this.noindexed = false;
    // Structured data the server wrote stays for the page that was loaded, and
    // never follows the reader to another one.
    if (this.navigated) this.setJsonLd(null);
    this.navigated = true;
    const canonical = this.canonicalOrigin() + canonicalPath(url);
    let leaf = root;
    while (leaf?.firstChild) leaf = leaf.firstChild;
    // Hub routes whose component sets no meta declare their snippet as
    // `data: { description }` (an English i18n key). The server head fragment
    // (backend seo_meta.go seoHubs) renders the same text into the raw HTML.
    const routeDescription = leaf?.data?.['description'];
    const description = typeof routeDescription === 'string' ? this.i18n.t(routeDescription) : DEFAULT_DESCRIPTION;
    this.upsert('name', 'description', description);
    this.upsert('property', 'og:description', description);
    this.upsert('property', 'og:url', canonical);
    this.setCanonical(canonical);
    this.setAlternates(canonical);
    // Routes that must never be indexed declare `data: { robots: 'noindex' }`;
    // reading it here (not in the component) survives component reuse when
    // navigating between two such URLs.
    if (leaf?.data?.['robots'] === 'noindex') this.noindex();
    else this.removeRobots();
  }

  /**
   * Mark the current page as not-for-index (not-found records, unknown routes,
   * sign-in, unavailable portals). Cleared automatically on the next navigation.
   */
  noindex(): void {
    this.noindexed = true;
    this.upsert('name', 'robots', 'noindex, follow');
    this.setAlternates('');
    this.setJsonLd(null);
  }

  /**
   * The page's structured data, in the one `script#seo-ld` the server head
   * fragment (seo_meta.go) may already have written; `null` removes it.
   */
  setJsonLd(data: object | null): void {
    const head = this.doc.head;
    if (!head) return;
    let script = head.querySelector('script#seo-ld');
    if (!data) {
      script?.remove();
      return;
    }
    if (!script) {
      script = this.doc.createElement('script');
      script.setAttribute('type', 'application/ld+json');
      script.id = 'seo-ld';
      head.appendChild(script);
    }
    // Citizen-written text: "<" stays escaped even if the page is serialised.
    script.textContent = JSON.stringify(data).replace(/</g, '\\u003c');
  }

  private removeRobots(): void {
    this.meta.removeTag("name='robots'");
  }

  /**
   * Origin for canonical URLs: the live constituency-portal subdomain when this
   * host is an admin-enabled portal (its pages are its own); otherwise always the
   * production apex — so www., unknown subdomains and preview hosts never
   * compete with nammatn.in in the index.
   */
  canonicalOrigin(): string {
    if (this.isBrowser && this.tenant.liveConstituency() && typeof location !== 'undefined') {
      return location.origin;
    }
    return this.prodOrigin;
  }

  /** Apply a page's metadata. Call from a component's init with resolved data. */
  set(m: PageMeta): void {
    const fullTitle = m.title ? `${m.title} · ${SITE_NAME}` : SITE_NAME;
    const description = m.description?.trim() || DEFAULT_DESCRIPTION;
    const url = this.canonicalUrl(m.url);
    const image = this.absolute(m.image ?? DEFAULT_IMAGE);
    const type = m.type ?? 'website';
    const card = m.card ?? 'summary_large_image';

    // Note: TitleStrategy already appends "· NammaTN" for routes with a static
    // `title`. Detail pages have no static title, so we own the document title
    // here and add the suffix ourselves.
    this.titleSvc.setTitle(fullTitle);

    this.upsert('property', 'og:site_name', SITE_NAME);
    this.upsert('property', 'og:title', fullTitle);
    this.upsert('property', 'og:description', description);
    this.upsert('property', 'og:type', type);
    this.upsert('property', 'og:image', image);
    if (url) this.upsert('property', 'og:url', url);

    this.upsert('name', 'twitter:card', card);
    this.upsert('name', 'twitter:title', fullTitle);
    this.upsert('name', 'twitter:description', description);
    this.upsert('name', 'twitter:image', image);

    // Keep the plain description tag aligned with the social ones.
    this.upsert('name', 'description', description);

    this.setCanonical(url);
    // A page already marked noindex must not advertise language alternates.
    if (!this.noindexed) this.setAlternates(url);
  }

  /**
   * Canonical absolute URL for a page: the given path (or the current route when
   * omitted) on the canonical origin, normalised by {@link canonicalPath}.
   */
  private canonicalUrl(pathOrUrl?: string): string {
    if (pathOrUrl && /^https?:\/\//i.test(pathOrUrl)) return pathOrUrl;
    let path = pathOrUrl ?? this.router.url ?? '/';
    if (!path.startsWith('/')) path = '/' + path;
    // A page that names its own canonical path still keeps the language
    // variant it was opened in (?lang=ta), so the Tamil URL stays self-canonical.
    const lang = new URLSearchParams((this.router.url ?? '').split('?')[1] ?? '').get('lang');
    if (pathOrUrl && lang && !/[?&]lang=/.test(path)) {
      path += (path.includes('?') ? '&' : '?') + 'lang=' + encodeURIComponent(lang);
    }
    return this.canonicalOrigin() + canonicalPath(path);
  }

  /** Resolve a path or absolute URL to an absolute URL. Returns '' if nothing usable. */
  private absolute(pathOrUrl?: string): string {
    if (!pathOrUrl) return '';
    if (/^https?:\/\//i.test(pathOrUrl)) return pathOrUrl;
    // Browser: use the live origin. Server/prerender: always the production
    // origin (never the localhost prerender port).
    const origin = this.isBrowser
      ? (typeof location !== 'undefined' && location.origin) || this.prodOrigin
      : this.prodOrigin;
    return origin.replace(/\/$/, '') + (pathOrUrl.startsWith('/') ? pathOrUrl : '/' + pathOrUrl);
  }

  /** Insert-or-update a meta tag keyed by name/property. */
  private upsert(attr: 'name' | 'property', key: string, content: string): void {
    if (!content) return;
    const selector = `${attr}='${key}'`;
    if (this.meta.getTag(selector)) {
      this.meta.updateTag({ [attr]: key, content }, selector);
    } else {
      this.meta.addTag({ [attr]: key, content });
    }
  }

  /**
   * en / ta / x-default hreflang alternates for the page (English is the bare
   * URL, Tamil adds ?lang=ta). Each language URL is its own canonical, so Google
   * can index and serve the Tamil version to Tamil searchers. '' removes them.
   */
  private setAlternates(canonical: string): void {
    const head = this.doc.head;
    if (!head) return;
    head.querySelectorAll("link[rel='alternate'][hreflang]").forEach((l) => l.remove());
    if (!canonical) return;
    let en: URL;
    try {
      en = new URL(canonical);
    } catch {
      return;
    }
    en.searchParams.delete('lang');
    // Through canonicalPath so the ta href is byte-identical to the canonical
    // the ta page itself emits (lang in CANONICAL_PARAMS order) — hreflang
    // pairs must be reciprocal.
    const ta = en.origin + canonicalPath(en.pathname + (en.search ? en.search + '&' : '?') + 'lang=ta');
    for (const [lang, href] of [['en', en.toString()], ['ta', ta], ['x-default', en.toString()]]) {
      const link = this.doc.createElement('link');
      link.setAttribute('rel', 'alternate');
      link.setAttribute('hreflang', lang);
      link.setAttribute('href', href);
      head.appendChild(link);
    }
  }

  /** Maintain a single <link rel="canonical"> in the head. */
  private setCanonical(url: string): void {
    if (!url) return;
    const head = this.doc.head;
    if (!head) return;
    let link = head.querySelector<HTMLLinkElement>("link[rel='canonical']");
    if (!link) {
      link = this.doc.createElement('link');
      link.setAttribute('rel', 'canonical');
      head.appendChild(link);
    }
    link.setAttribute('href', url);
  }
}
