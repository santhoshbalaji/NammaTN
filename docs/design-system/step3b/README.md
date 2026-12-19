# Design system — Step 3b: budget, industries, announcements, landing/home, heritage and TN map onto spartan/ui

Branch `ui/ds-step3b-public` (base `main` afe2102b = step 3a, PR #200). Like
3a, these pages **intentionally change** to the /issues look (the owner chose
spartan/ui as the one design system). Content, data, links and behaviour are
kept. The only page that keeps a larger hero is the public landing `/welcome`;
its widgets, cards, chips and buttons moved onto spartan too.

**ui-lint:** every file in scope is at **0** and leaves the baseline
(1,375 → 1,116 counts since main, −259). Three unrouted components were
deleted (they were dead since the delivery consolidation, 954f1373):
`budget-workspace`, `sectors-overview`, `announcements-department`.

## Owner decisions applied

- **Editorial heroes → `ui-page-header`** (one `<h1>` per page; tab pages
  inside a hub use `level="2"` under the hub's `<h1>`). Exception: `/welcome`.
- **Industries:** full restyle — no monospace eyebrows, no 3.35rem hero, no
  0-radius panels, no raw `<select>`.
- **Long lists are paged with URL query params** (`urlListState` + `ui-pager`;
  filters run over the whole dataset; defaults are left out of the URL; page
  and search are not canonical params).

## Bug: /budget/revisions and /budget/works "did not render" (fixed)

Every /budget tab opened `EventSource('/api/v1/budget/stream')` in the same
tick as its first requests and never closed it. Tools that wait for network
idle (headless Chrome `--virtual-time-budget`, idle-waiting capture scripts)
never settled on any budget tab — 45 s+ hangs, where /about renders in 1 s.
The store is a root singleton, so the stream also leaked for the rest of the
session after one visit to /budget. Ruled out: page height (a 25,156 px
full-page capture renders), deep-link timing, slow/failing APIs, the years
API failing, year switches, Tamil. **Fix:** the stream opens 5 s after
`init()` (browser only) and the hub closes it on destroy (5 unit tests).
Budget captures went from ~25 s to ~4 s each. (The audit's own capture script
was not kept, so why it got some budget tabs and not others can't be replayed.)

## Pattern / helm / token changes (all on `/design-system`)

| Where | Change |
|---|---|
| helm button / card / badge | The base recipe is one component class (`.hlm-btn`, `.hlm-card`, `.hlm-badge`, `@layer components` in `src/styles.css`) instead of 400–570 characters of utilities on every host. Variant/size/page classes stay utilities, so they override the base exactly as tailwind-merge allowed before. **0.000 % pixel diff** on /design-system, /issues, /welcome, /government/departments, /hospitals, /announcements, /industries, /heritage (1440, light + dark). Cuts prerendered HTML on every page. |
| `ui-pager` | The button list wraps. In Tamil at 390 px the row (« ‹ முந்தையது · பக்கம் n / m · அடுத்தது › ») was ~430 px and widened the whole page: /heritage 429 px, /hospitals 442 px, /police/stations 435 px (3a). |
| `ui-stat-tile` | `link` + `queryParams` (router-link tile: home snapshot, industries conversion rail); a projected `[value]` slot (count-up on /welcome); `wrap` now also wraps a long text value (Tamil "Not reported"). |
| `ui-notice` | `[actions]` slot for a call-to-action button (helm alert-description recolours links, so a button in the text read crimson-on-crimson). |
| `ui-filter-chips` | `option.swatch` — a decorative colour dot (heritage eras). |
| `ui-list-card` | `asideCompact` — a small icon action stays at the right edge at every width. |
| helm breadcrumb | `hlmBreadcrumbButton` — a button step for in-page drill state with no URL (TN map). |
| `urlListState` | optional `pageKey` / `sizeKey` — two independently paged lists on one page (/budget/revisions demands + sources). |
| tokens | `heritage` block → `--heritage-era-*` and `--heritage-unesco` (the era data palette and UNESCO navy, values unchanged). `eraMeta().color` is now `var(--heritage-era-<id>)`. |

## Per page

| Page | What changed |
|---|---|
| **Budget hub** `/budget/*` | 1.45rem head + rounded-top tabs + **unstyled native FY `<select>`** → `ui-page-header` (the hub `<h1>`, Tamil tagline, lead), legend → outline badges, FY → `hlmSelect` with a tied label in the header actions, tabs → `hlmTabsNav` link tabs (one scrolling row at 390 px, `aria-current`). Redirects kept. |
| **Overview** | Coloured KPI cards → `ui-stat-tile` (`wrap`, `hint`); panels → helm card; error → `ui-async` with Retry; glossary → helm accordion (terms now follow the language toggle). |
| **Receipts & spending** | Amber/green left-bar panels → neutral cards; committed spend → tile + helm progress; capital note → `ui-notice`; empty-year note where the tab was blank. |
| **Fiscal health** | 41 hex (blue/green/amber/red/purple) → `--status-*`; badges, helm progress (the "reported"/"gap" bars had no fill and rendered empty); ECharts colours via `tokenColor()` (no hex fallbacks), rebuilt on theme change; purple debt panel → neutral rows + notice. |
| **Departments** | Div-grid table → sortable `ui-data-table` with evidence badges (43 rows, unpaged); quarterly table → `ui-data-table`; insight boxes → notices; KPIs → tiles. |
| **Revisions** | Level-2 header, tiles, comparison + 70-row sources tables → `ui-data-table`; 55 demand cards → `ui-list-card`, **paged** 20/40/80 with search + scope chips (`?q=&scope=&page=&size=`; sources on `?spage=&ssize=`). 390 px height ~25,000 → ~9,300 px. |
| **Works** | GeoJSON → `hlmBtn`; publication chips; search; **paged** (`?pub=&q=&page=&size=`); cards → `ui-list-card`; map markers were raw buttons with no action → plain markers. |
| **My district** | Notices; district picker → `hlmSelect`; brand-soft focus panel (a crimson surface) → neutral card + tiles; 38-row table → sortable `ui-data-table`. |
| **Industries** `/industries` | Full restyle: header (`[meta]` = data date; sources + department record as actions); `io-tabs` → helm tabs (still `?view=`); helm cards on ds radii; notices; KPI ledger → tiles; conversion rail → router-link tiles (`?view=agreements&stage=…`); stage chips with counts; 4 `hlmSelect`s with tied labels; districts table → sortable `ui-data-table`; MoUs + parks → paged list cards (`view/stage/sector/district/q/page/size`). **Fixed:** the map drew no districts (projected through `ui-async`, Leaflet measured 0×0), map shells stuck at 320 px, the inspector covered the zoom control, the "All districts" park heading showed the first district's name. |
| **Commitments & delivery** `/announcements` | Clamp h1 → header (FY `hlmSelect` + District map actions); 5 tab cards → 4 helm link tabs with count badges (crawlable `?type=`); crimson-top register card → neutral card + tiles; chips; search; selects; "How this view works", registry note, linkbook → helm accordion; targets → collapsible; records → `ui-list-card`, **paged** (replaces "Show N more"); all state in the URL (`type, department, district, q, facet, link, year, page, size`) so Back/Forward works; every old entry point (`/sectors`, `/progress`, `/budget/announcements`, `/schemes`, `/announcements/:slug`) still lands right. |
| **District delivery map** `/announcements/map` | Breadcrumb + header (FY `hlmSelect`); method note → notice; 4 layer buttons → selectable tiles; helm cards; "Choose district" `hlmSelect`; ranking rows → ghost buttons (neutral selected + crimson bar); legend swatch tokenised; Retry on errors. |
| **Landing** `/welcome` | Hero kept (larger, page-local, token-only). Every button-like element → `hlmBtn` (category chips still go to `/report?category=…`); map layer switch → helm toggle-group (`segment`, deferred with the map); counts → `ui-stat-tile` (count-up kept); dashboard cards → helm card + badges; category bars → helm progress; disclaimer → `ui-notice`; module grid → one card of links. 15 `style=` + 24 hex removed; ECharts colours via `tokenColor()`. Two pillars, section order, SEO, prerender, lazy ECharts unchanged. **Fixed:** the ribbon's schemes link went to `/announcements%3Ftype%3Dscheme`; Tamil "Join free" ran off-screen at 390 px. |
| **Home** `/` (signed in) | Greeting → `ui-page-header` (the `<h1>`); snapshot → router-link `ui-stat-tile`s; staff strip + set-area prompt → `ui-notice` with a button; onboarding, "Needs you today", verify, hospital/police, explore, corruption reports → `ui-list-card`s; bento → helm cards, `ui-async`, helm avatar, helm progress. Priority order kept. **Fixed:** a bare "points" card when reputation had no points. |
| **Heritage** `/heritage` | Inline Tamil gloss → header tagline + timeline action; summary → tiles; era tiles → chips with colour swatches and live counts; type chips; search → `hlmInput`; UNESCO → helm toggle; filter tags + Clear all; rows → dense list cards with badges and "Show on map"; **paged** 12/24/48 (existing `era/category/protection/q/district` + new `page/size`); the map always shows every match; markers use `data-era` (no inline style); Tamil tooltips in Tamil mode. |
| **Timeline** `/heritage/timeline` | Breadcrumb + header; era band was white text on era colours inside `aria-hidden` links → real links (colour bar + readable label); chapters → cards with a timeline dot + range badges; era ranges translated. |
| **Site detail** `/heritage/:slug` | Breadcrumb Heritage › district › site; header with badges; source/review → muted notice; related → dense list cards; unknown slug → empty state with "Browse all sites". |
| **Tamil Nadu map** `/tamil-nadu/map` | New level-2 header; bordered "Tamil Nadu" pill → helm breadcrumb (button steps) + Reset; panels, office cards, badges → helm; tile strip → `ui-stat-tile`; Areas \| Offices → segment toggle; search → `hlmInput`; drill rows → ghost buttons (neutral selected + crimson bar, `aria-current`); "Loading…" → skeletons; Layers/basemap/overlay/legend → helm on map-control tokens (map internals untouched); errors translated. |

Translations: 506 new Tamil entries (most budget copy had none, and many
literals in revisions/works/local were hard-coded English). Data that comes
from the API (demand titles, work names) stays as published.

Shared components: `core/budget/budget-state.store.ts` (the stream fix; the
finance portal's `init()` keeps live updates, opened 5 s later) and
`core/heritage/heritage.models.ts` (era colour → token reference; its other
readers — landing, welcome-map, district detail — use it in CSS, verified).
Not touched: `shared/charts/*`, `shared/live-contacts/*`,
`app-district-choropleth` (styled from outside only), `app-officer-picker`,
`app-report-cta`, `app-issue-status-badge`, `app-mining-watch-card`,
the onboarding chooser.

## /welcome prerender size

| | main (afe2102b) | this branch |
|---|---|---|
| `welcome/index.html` raw | 103,991 B | 111,892 B (+7.6 %) |
| gzip -9 | 17,162 B | 18,411 B (**+1.2 KB, +7.3 %**) |

Of the +1.2 KB: ~0.55 KB helm class names, ~0.4 KB two more inlined component
styles (stat tile, notice), ~0.3 KB markup. Before the helm base-class change
it was +18 % raw / +11 % gzip.

## Screenshots

Production build served statically (prerendered HTML, else
`index.csr.html`), `/api` replayed from one recorded cache, headless Chrome,
`prefers-reduced-motion`, clock frozen at 2026-11-15T14:00Z. Full page,
1440 capped at 3,200 px, 390 at 5,000 px (390 via CDP
`Emulation.setDeviceMetricsOverride`). Home is captured signed in with a
harness-only `/auth/me` stub (a citizen with no area set). **Before** = `main`
afe2102b, **after** = this branch. No pixel-diff gate — these pages change on
purpose.

| Page | 1440 light EN | 1440 dark EN | 1440 light தமிழ் | 390 EN | 390 தமிழ் |
|---|---|---|---|---|---|
| `/budget/overview` | before · after | before · after | before · after | before · after | before · after |
| `/budget/spending` | before · after | before · after | before · after | before · after | before · after |
| `/budget/fiscal-health` | before · after | before · after | before · after | before · after | before · after |
| `/budget/departments` | before · after | before · after | before · after | before · after | before · after |
| `/budget/revisions` | before · after | before · after | before · after | before · after | before · after |
| `/budget/works` | before · after | before · after | before · after | before · after | before · after |
| `/budget/local` | before · after | before · after | before · after | before · after | before · after |
| `/industries` | before · after | before · after | before · after | before · after | before · after |
| `/announcements` | before · after | before · after | before · after | before · after | before · after |
| `/announcements/map` | before · after | before · after | before · after | before · after | before · after |
| `/welcome` | before · after | before · after | before · after | before · after | before · after |
| `/ (signed in)` | before · after | before · after | before · after | before · after | before · after |
| `/heritage` | before · after | before · after | before · after | before · after | before · after |
| `/heritage/timeline` | before · after | before · after | before · after | before · after | before · after |
| `/heritage/brihadisvara-temple-thanjavur` | before · after | before · after | before · after | before · after | before · after |
| `/tamil-nadu/map` | before · after | before · after | before · after | before · after | before · after |

`/design-system` after: 1440 light EN · 1440 light தமிழ் · 1440 dark EN · 1440 dark தமிழ் · 390 EN · 390 தமிழ்.

## Interactive flows (headless Chrome, production build of this branch)

**147/147 pass** on this branch's build (each worker's script re-run after
the merge): [budget](flows/flows-budget.json) 48 ·
[industries + announcements](flows/flows-industries-announcements.json) 40 ·
[welcome + home](flows/flows-welcome-home.json) 24 ·
[heritage + TN map](flows/flows-heritage-tnmap.json) 35.

- **Budget:** deep link to each of the 7 tabs (one `<h1>`, active tab, content);
  tab-bar navigation; the 3 hub redirects; **year picker** 2025-26 carries to
  every tab and back; works publication chip + search + empty state +
  Back/Back/Forward + deep link; revisions Next/» paging, Back/Forward, scope
  chip resets the page, search, Clear all, sources table on `?spage=`;
  district picker + search; glossary accordion; 390 EN/தமிழ் on all 7 tabs (no
  overflow, one-row tab bar); the live stream opens after load and closes on
  leaving /budget. year 2025-26 ·
  revisions scope · works publication
- **Industries:** tabs (`?view=`), map metric select, clicking a district on
  the map, conversion-rail link, stage chip, sector/district selects, clear +
  Back, district search + sort, GIS paging Back/Forward, Back across tabs,
  deep link, 390. agreements · map click
- **Announcements:** accordion; type tabs; link-filter paging + Back; chips;
  department open/close; budget facet/district/search; paging Back/Forward;
  collapsible; FY switch; `?type=commitment|budget|scheme`, `/sectors`,
  `/progress`, `/budget/announcements`, `/schemes`, `/announcements/:slug`;
  district map FY select, Choose district, district click, layer toggle,
  ranking row, breadcrumb keeps the year, 390.
  budget register · linked view · district map
- **Welcome intents:** one `<h1>` + SEO tags; each category chip → `/report?category=…`;
  hero CTAs; nav + sign-in/join; ribbon + module grid; funnel tiles; top
  categories → `/issues?category=`; map layer toggle → heritage + legend; map
  bubble → `/issues?acId=…`; language + theme toggles; `?lang=ta`; 390 தமிழ் no
  overflow. **Home** (signed-in stub): one `<h1>` greeting, onboarding, set
  area, feed, snapshot tiles → filtered /issues, staff strip → portal, needs-you
  cards, rail links, impact progress. heritage layer · home
- **Heritage:** era chip filters the whole catalog (16 Chola sites/markers) and
  toggles back; type chip + UNESCO toggle + Clear all; search in the URL;
  Next/last page/Back/Forward; page size resets to page 1; "Show on map";
  card and real marker click → site page and Back keeps the list; old deep
  links; timeline era links; site breadcrumbs; not-found state.
  era · type + UNESCO · not found
- **TN map:** real click on a district polygon drills in; division → taluk →
  villages; layer toggles (villages, labels, offices); basemap persists;
  breadcrumb back; Offices view; reset to Tamil Nadu; `?district=Madurai`; 390.
  taluk · layers

Every page in scope was also checked at 390 px in EN and தமிழ் for horizontal
overflow (32 checks, none). Console: no errors on any page in scope; the only
logged error is from the shared `app-reputation-badge` on `/profile` (reached
by the set-area flow), which reads `badges` from the harness stub's
reputation reply — not in scope and not changed.

## Checks

`npm test` (174), `npm run build` (same 8 prerendered routes),
`npm run tokens:check`, `npm run api:check`, `npm run ui:lint`,
`npm audit --omit=dev` (0 vulnerabilities) — all pass. SEO: titles,
descriptions, canonical/hreflang and `?lang=ta` match main; canonical drops
`page`/`q`/`size` and keeps filters — e.g. `/heritage?era=chola&page=2&lang=ta`
→ canonical `…/heritage?lang=ta&era=chola` with en/ta/x-default alternates;
`/announcements?type=budget&page=2&q=road` → `…/announcements?type=budget`.

## Known leftovers (not caused by this step)

- TN map and the district choropleth keep a light canvas in dark mode (map
  internals / tiles, as on main).
- `shared/charts/svg-donut`'s built-in legend overlaps the ring at 390 px
  (shared with portals — step 4).
- Budget store: `error` is not cleared on a successful reload, and a failed
  year switch keeps the previous year's overview (pre-existing).
- Works-map edge labels clip (as before); TN map drill-down is in-page state
  (only `?district=` deep links), as before.
- `/budget/schemes` was never a route (404 on main too); `/schemes` redirects.
