import { RenderMode, ServerRoute } from '@angular/ssr';

/**
 * Server render strategy per route.
 *
 * Production serves the built `browser/` folder as a *static* site behind nginx
 * (no Node server at runtime — see Dockerfile.frontend / nginx.conf), so the only
 * viable server modes here are:
 *   - Prerender → emits a static `<route>/index.html` at build time, with the
 *     page's content + Open Graph/Twitter meta baked in (the SEO win of item 7).
 *   - Client    → ships the SPA shell `index.html` and hydrates on the client,
 *     exactly like the app behaved before SSR was added.
 *
 * We prerender the public, static-content routes a crawler/link-unfurler is most
 * likely to hit. Dynamic detail routes (`/issues/:id`, `/districts/:slug`,
 * `/departments/:slug`) and everything auth-gated render on the client: their
 * data is per-record and not known at build time, and they still set their meta
 * client-side via MetaService. nginx's `try_files $uri $uri/ /index.html` serves
 * the prerendered files where present and the SPA shell everywhere else.
 */
export const serverRoutes: ServerRoute[] = [
  // Root: anonymous visitors are redirected to /welcome by landingGuard, so this
  // prerenders to the landing content and yields the `index.html` the static
  // host serves as the SPA shell for every client-rendered route.
  { path: '', renderMode: RenderMode.Prerender },
  // Public landing — the anonymous front door, highest-value page to prerender.
  { path: 'welcome', renderMode: RenderMode.Prerender },
  // Issues board (list shell) + the open-data hub + legal pages — static content.
  { path: 'issues', renderMode: RenderMode.Prerender },
  { path: 'open-data', renderMode: RenderMode.Prerender },
  { path: 'about', renderMode: RenderMode.Prerender },
  { path: 'privacy', renderMode: RenderMode.Prerender },
  { path: 'terms', renderMode: RenderMode.Prerender },
  { path: 'disclaimer', renderMode: RenderMode.Prerender },

  // Everything else renders on the client (SPA shell), including dynamic detail
  // pages and all authed/role-gated routes.
  { path: '**', renderMode: RenderMode.Client },
];
