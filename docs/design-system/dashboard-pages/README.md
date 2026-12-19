# Consistent dashboard pages: every dashboard on the /issues header and spacing

Branch `ui/consistent-dashboard-pages` (base `main` a91534eb, after round 1
[map pages](../map-pages/README.md) and round 2
[directory pages](../directory-pages/README.md)). The owner asked to *make the
pages consistent one group at a time, with /issues as the reference.* This
round covers the **dashboard pages**: /budget (all 7 tabs), /announcements
(4 registers), /energy, /roads, /industries (5 tabs), /workforce, /explore and
/open-data. They all now use one layout, one header rule, one source note, one
tab style, one KPI rule, one panel anatomy and one chart legend.

Screenshots are **not** in the repo (owner rule). Before/after captures and the
side-by-side comparisons are kept outside git; the PR gives their location.

## Shared pieces added (all shown on `/design-system`)

| Piece | Where | What it is |
|---|---|---|
| `ui-dashboard-page` | `src/app/ui/dashboard/dashboard-page.component.ts` | The /issues header and spacing as a layout. It provides slot classes: `db-head` (header), `db-tabs`, `db-notice`, `db-kpis` (a KPI grid, two per row on phones), `db-grid` (panels two-up), `db-body` (a tab page in a hub outlet), `db-lead` (a tab's one-paragraph lead) and `db-related` (links to related pages). Header actions are ordered by CSS `order`: `.db-context` (labelled selects) → `.db-link` (secondary outline buttons) → `.db-primary` (one "Report …" button), whatever their source order. When tabs follow, the header's hairline is dropped because the tab bar draws one. |
| `ui-source-note` | `src/app/ui/dashboard/source-note.component.ts` | The one place a page says where its numbers come from: *As of 12 Nov 2026 · Sources: Citizen Budget ↗, Final RBE speech ↗*, then a muted coverage caveat (or projected copy). `asOf` takes an ISO date (formatted in the UI language) or a ready label ("RBE 2026-27"). External sources open in a new tab with a screen-reader note; internal ones are router links; a source without a URL is plain text. Page level: in the header's `[meta]` slot. Panel level: `compact` in the panel's `[foot]`. It replaces the legend chips, the inline "as of" lines and the grey boxes. |
| `ui-tab-nav` | `src/app/ui/dashboard/tab-nav.component.ts` | The one tab style: helm link tabs (real links, so they are crawlable and work with Back/Forward), one scrolling row, a crimson bar on the hairline, `aria-current="page"`. **No icons.** Route tabs (`link`) let the router decide which is current. Query-param tabs (`active` + `queryParams`) match on the key. |
| `ui-chart-legend` | `src/app/ui/chart-legend.component.ts` | The one legend style: a square token swatch · label · bold tabular value · muted share, with an optional note line. `layout="inline"` is a wrapping key. |
| `app-svg-donut` (shared fix) | `src/app/shared/charts/svg-donut.component.ts` | It now renders `ui-chart-legend` and takes a `format` input (e.g. `formatCr`, MW/GW), which the tooltip and aria label also use. Pages no longer draw their own second legend. |
| `ui-stat-tile` `unavailable` | `src/app/ui/stat-tile.component.ts` | "Not reported" / "Not published" / "—" show in muted body-size text on the number's line box, and `tone` is ignored. A value of `—` implies it. |
| `ui-panel` `[foot]` + tables | `src/app/ui/panel.component.ts` | A `[foot]` slot under a hairline for the panel's source note. A `ui-data-table` inside a panel drops its own frame, so each table has one frame. |
| `dashboard.i18n.ts` | `src/app/ui/dashboard/dashboard.i18n.ts` | The new Tamil strings, registered lazily via `injectDashboardI18n()`, so the eager dictionary and the initial bundle do not grow. |

### Composition rules

* **Eyebrow: nowhere.** No dashboard page has an eyebrow. What an eyebrow used to
  say ("Official estimates · source-linked", "Tamil Nadu industrial atlas") is now
  the source note's coverage line. Tab pages have no header of their own either:
  a tab opens with an optional `db-lead` paragraph (a bold lead-in and one
  sentence), then its panels.
* **Header:** title, the Tamil tagline (hidden in Tamil), one description, the source note in `[meta]`.
  Actions in this order: context selects (financial year, department) →
  secondary links (at most two, outline) → one primary "Report …" button.
  Other related pages ("Leadership & officers", "Budget & allocations",
  "Explore districts") go in `db-related` at the end of the page.
* **Source / as-of / coverage:** one `ui-source-note` per page in the header.
  A panel's own sources and caveats go in its `[foot]`. There are no legend-chip rows,
  grey note boxes or inline "as of" lines. Warnings (`ui-notice tone="warn"`)
  stay notices.
* **Tabs:** `ui-tab-nav`, no icons. Counts show **only when the tabs split one
  register** (the /announcements Linked view · Commitments · Budget
  announcements · Schemes). Section tabs (/budget, /industries) have none. All
  tabs are links: /industries moved from in-page `hlm-tabs` to link tabs on `?view=`.
* **KPI strip:** `ui-stat-tile wrap` in `.db-kpis`, with no icons. `tone` is only for a
  status value (open = pending; achieved = resolved; stalled = critical).
  Brand-red "first tile" numbers are gone. Unpublished values are `unavailable`.
* **Panels:** `ui-panel [level]="2"` everywhere (the page owns the `<h1>`), with
  card-title type and no heading icons. A kicker becomes the panel description. Badges,
  selects and links go in `[actions]`. Sources go in `[foot]`. Lists of cards use
  `plain` panels so every section has the same heading.
* **Tables:** always `ui-data-table` inside a `ui-panel`.
* **Charts:** one legend. Donuts get it built in. Split bars and keys use
  `ui-chart-legend`. Bar lists stay single-series and need no legend.

## Per page: before → after

| Page | Before | After |
|---|---|---|
| `/budget` hub | Eyebrow; a legend-chip row; a red "Track …" link line with a sub-line; the FY select at the far right; tabs with icons. | No eyebrow. Source note: *As of RBE 2026-27 · Sources: Citizen Budget ↗, Final RBE speech ↗*, with the figure-type key as an inline `ui-chart-legend`. Actions: the **Financial year** select, then the *Track budget announcements and delivery* outline link. Tabs without icons. |
| `/budget/overview` | "Not reported" shown as big red / black numbers; brand-red KPIs; source links in the panel heading; each donut drawn with **two legends** (the donut's own one plus the page's). | Neutral KPI strip, "Not reported" muted. *Official state fiscal position* is a panel with its note in the foot (its sources moved to the hub's note). Each donut has one shared legend with ₹ crore values and shares. The glossary sits on a panel. |
| `/budget/spending` | Cards with an eyebrow; pending-orange KPI; a bespoke 3-card dot legend for the outlay mix. | Panels (level 2). The rounded-shares caveat is in the foot. The outlay mix uses `ui-chart-legend` (value · share · what it is). |
| `/budget/fiscal-health` | Card meta lines and an eyebrow; a grey White Paper box. | Panels. *CAG Actuals · TN Revised Budget* and the White Paper ↗ caveat are in the panel feet. |
| `/budget/departments` | A bare table under an icon heading; the note below it; rankings as cards. | The table is in a panel with a count and its caveat in the foot. *Analysis & insights* is a panel. Rankings are panels in `db-grid`. |
| `/budget/revisions` | A level-2 tab header with an eyebrow; bare sections with links in their headings. | A `db-lead` paragraph. Panels for the fiscal comparison (*Official speech ↗* in the foot), demand cards and source inventory (the registry note in the foot). The muted "Not available" tile. |
| `/budget/works` | A tab header with an eyebrow and GeoJSON; a grey delivery-chain box. | One panel *Budget works & delivery* with GeoJSON in its actions and the delivery chain plus the record count in the foot. |
| `/budget/local` | A tab header with an eyebrow; a civic "Evidence rule" box; flush cards with footer links; a grey "How to read this" box. | A lead paragraph. The evidence rule as a source note (*Open district delivery map*). Selected-district, announcements and shared panels with their links in `[actions]`. The coverage table in a panel with *How to read this* in the foot. *Explore districts* is under Related. |
| `/announcements` | Eyebrow; tabs with icons and badge counts; "linkbook" cards with icon marks and kickers; an accordion "How this view works"; section heads with kickers. | No eyebrow. Source note: *Financial year 2026-27 · One register · source-linked · no double counting*. Actions: FY select → *District map*. `ui-tab-nav` **with counts** (one register split four ways), no icons. Lead + KPI strip per register. *How this view works* and the registry quality note are source notes. Register sections are plain level-2 panels. KPI colour only on achieved / in progress / stalled. |
| `/energy` | Icons on KPIs, a green "renewable" number, an "as of" line under the KPIs, icon headings, a separate mix list beside the donut, links at the bottom. | Source note *Grid figures as of 11 Jul 2026 · Source: TN SLDC …* in the header, *Report a power problem* as the primary action. Neutral KPI strip. Panels without icons. The donut legend in MW/GW. The transmission/distribution split uses `ui-chart-legend`. The power-stations table is in a panel. The strain caveat is in the foot. Related links at the end. |
| `/roads` | No KPI strip; a "District scorecard" heading outside any panel; brand-red bars. | Source note (*Citizen reports on NammaTN* + the coverage line). A **new KPI strip** from the same scorecard (reports · open · districts with reports · divisions). The road-class bars are in a panel, coloured pending to match "open", with a legend key. The district scorecard table is in a panel with a count. Divisions & ports have no caps / icon sub-headings. |
| `/industries` | Eyebrow; a "Latest source snapshot" line; ghost external link; in-page `hlm-tabs`; tab sub-headers with eyebrows; kicker cards; the **district inspector overlaid on the map** (it hid Chennai); a duplicate "UDYAM registrations" row; a brand-red first rail tile. | No eyebrow. Source note *Latest source snapshot 23 Aug 2026 · Tamil Nadu industrial atlas · 38 districts*. Actions: *View sources* · *Industries Department public record*. Link tabs on `?view=` (crawlable, Back/Forward). A lead per tab. Panels for the conversion rail, atlas, employment base, rankings, districts table, GIS map, gaps and layers. The inspector sits under the map, with unique rows. *Sources, definitions and freshness* is a plain panel with the disclaimer in the foot. |
| `/workforce` | No eyebrow (good), only the first KPI red, a grey note box, a "Pick a department" card plus a big empty state. | The department picker is the header's context control. The AIS caveat is the source note. A neutral KPI strip. A compact *Pick a department* panel. Department panels without icons (the shared `app-department-workforce` is now two `ui-panel`s). Financials have the payroll caveat and *Source ↗* in the foot. |
| `/explore` | Eyebrow; micro-caps group labels. | No eyebrow. The area link is the secondary action. One plain level-2 panel per group, with a count. |
| `/open-data` | Eyebrow, a narrow column, a civic note box with two paragraphs, a grey "Using this data" card with an icon heading. | No eyebrow. The source note *Reference data review 13 Oct 2026* plus the download-time caveat. A *Reference data review* panel (coverage caveat in the foot). *Dataset downloads* is a plain panel (count 7, two-up cards). *Using this data* is a panel. Browse links are under Related. |
| `/design-system` | n/a | New demo: `ui-dashboard-page` with a header (actions deliberately out of source order, still shown context → link → primary), source note, query-param tabs with counts, a KPI strip with a muted *Not reported* and a "—", a donut panel with a foot note, a table panel with an inline key, and a snippet. The donut is `@defer`red so ECharts stays out of the page's first load. |

## Bugs fixed

* **/industries: duplicate "UDYAM registrations" row** in the district inspector
  (owner backlog). The map-metric row and the fixed facts both listed it.
  `inspectorRows()` now drops the fact that the metric row already shows.
* **/industries: the map highlight did not match the selected district** (owner backlog).
  The inspector card was absolutely positioned over the map's top-right corner,
  exactly where Chennai (the default selection) is drawn, so the visible
  "highlight" looked like the darkest-filled district (Coimbatore). Also, the
  2.4 px selection stroke was painted under later neighbours. Now the
  inspector sits under the map, and `app-district-choropleth` brings the selected
  polygon to the front on every restyle. Verified: the selected outline is the top
  path and nothing covers it; a map click shows the clicked district in the
  inspector.
* **/budget/overview: every donut had two legends** (the donut's built-in
  list with raw numbers plus the page's own list). Now there is one shared legend with
  ₹ crore values.
* **/industries tabs were not links.** The in-page `hlm-tabs` buttons are now `?view=`
  links (middle-click, crawlable). Deep links and Back/Forward work as before.
  GIS data loads whenever `?view=gis` is reached.
* **Found during verification: `routerLinkActive` stripped `aria-current`
  from query-param tabs** on a cold load (it removes the attribute from links it
  considers inactive). `ui-tab-nav` doesn't use it for key-matched tabs. A unit
  test covers both kinds.
* **Brand-red / green KPI numbers that implied status** (budget, energy,
  workforce, industries, announcements) were removed. Colour stays only on real
  statuses.

## Noted, not changed

* **/industries GIS tab opens on "Chennai · 0 parks".** The selected district
  defaults to the first district (Chennai, no SIPCOT parks), so the park list is
  empty until *Show all* or a map click. main behaves the same. A follow-up could
  default the GIS list to all districts.
* `/announcements` "Find a record" keeps its own toolbar (search · department ·
  district). Moving it to `ui-directory-toolbar` is round-2 territory and would
  change its debounce / URL behaviour, so it was left as is.
* `/workforce`: the long Tamil hint *Search for a department above…* still says
  "above" while the picker is now top-right of the header. The copy is unchanged to keep
  the existing translation.
* The shared `app-department-workforce` change (two `ui-panel`s, no heading
  icons) also applies on `/departments/:slug`, which is intentional (one panel style).

## Bundle

| | main (a91534eb) | this branch |
|---|---|---|
| Initial total (raw / transfer) | 1.43 MB / 264.21 kB | 1.43 MB / 264.03 kB. `main-*.js` 336.52 → 334.02 kB raw. Styles identical (167.93 kB). |
| Budget warnings | none | none |

Route JS on a client-side navigation (gzip, the lazy chunks the route loads
beyond the app shell, measured in Chrome):

| Route | main | branch |
|---|---|---|
| /budget/overview | 238.4 kB | 244.4 kB |
| /budget/spending | 234.5 kB | 240.7 kB |
| /budget/fiscal-health | 230.5 kB | 237.8 kB |
| /budget/departments | 44.4 kB | 51.6 kB |
| /budget/revisions | 57.4 kB | 64.7 kB |
| /budget/works | 103.3 kB | 110.7 kB |
| /budget/local | 46.0 kB | 52.4 kB |
| /announcements | 60.3 kB | 66.7 kB |
| /energy | 241.1 kB | 246.9 kB |
| /roads | 33.7 kB | 43.5 kB |
| /industries | 115.8 kB | 122.4 kB |
| /workforce | 56.4 kB | 60.3 kB |
| /explore | 4.2 kB | 7.8 kB |
| /open-data | 7.5 kB | 12.9 kB |
| /design-system | 151.4 kB | 160.5 kB |

The +4–10 kB per route is the shared dashboard chunks (`ui-dashboard-page`,
`ui-source-note`, `ui-tab-nav`, `ui-panel`, `ui-chart-legend`) and the lazy Tamil
dictionary. They are downloaded once and cached across every dashboard page.
/roads also gains the stat tiles for its new KPI strip.

## Verification

* The production build (`ng build`, no budget warnings) was served locally with `/api`
  proxied **GET-only** to https://nammatn.in (non-GET → 405), falling back to
  `index.csr.html`. `main` was built and served the same way for the "before" set.
  Headless Chrome over CDP, with 390 px via `Emulation.setDeviceMetricsOverride`.
* **Captures:** 21 pages/tabs × {1440, 390} × {EN, தமிழ்} × {light, dark},
  before and after (168 each), plus `/design-system`. **One `<h1>` on every
  page, 0 px horizontal overflow at 390, 0 console errors**, on main and on the branch.
  One side-by-side composite per page/tab (21).
* **Checks:** `npm run ui:lint` 0 · `tokens:check` ok · `api:check` ok ·
  **224 unit tests** (11 new in `src/app/ui/patterns-dashboard.spec.ts`: header
  action order and hairline, source note (date, external/internal/plain
  sources, caveat, compact), query-param tabs (aria-current, counts, no icons),
  route tabs via the router, the unavailable tile, the panel foot, the chart legend
  and the donut legend model, and the lazy Tamil dictionary).

| Flow (42 checks, all pass) | Result |
|---|---|
| /budget tabs | Overview → *Fiscal health* (`/budget/fiscal-health`), Back, Forward; no tab icons |
| FY switch | 2026-27 → 2025-26: the source note reads *As of BE 2025-26 · Source: Budget highlights ↗*; the year persists on *Receipts & spending* |
| Source links | *Citizen Budget ↗*, *Final RBE speech ↗* → financedept.tn.gov.in PDFs, `target=_blank` |
| Donut legends | 2 legends on 2 donuts (was 4) |
| Unavailable | 2 muted "Not reported" tiles on overview |
| Table sort | /budget/departments *Allocated* sort (table inside a panel); /industries districts *UDYAM* sort; /energy stations pager → 21–30 of 37 |
| /budget/revisions | demand search → `?q=police` |
| /announcements | 4 tabs with counts (21 · 24 · 126 · 35), no icons; *Commitments* → `?type=commitment`, *Budget announcements* → `?type=budget`, Back; FY → `&year=2025-26`; *District map* → `/announcements/map?year=…` |
| /industries | Inspector rows unique (also after switching the metric to *Manufacturing GVA*); the selected outline is on top and uncovered; a map click → the inspector shows the clicked district (Nagapattinam); *Districts* tab → `?view=districts`, Back → overview; `?view=gis` deep link marks *GIS & gaps* current and loads parks |
| /energy | *Report a power problem* → `/report?category=electricity`; as-of in the source note; neutral KPIs; donut legend in GW/MW; *Leadership & officers* → `/departments/energy` |
| /roads | *Report a road issue* → `/report?category=roads-potholes`; class chip → `?class=State%20highway`, Back clears it; the table is in a panel |
| /workforce | `?dept=revenue-disaster-management` renders the level-2 panels (no icons); *Clear* → the compact prompt |
| /explore, /open-data | no eyebrow; group panels; 7 downloads |
| All pages | no eyebrow on any dashboard page; no console errors |

## Not changed

* SEO: `meta.service.ts`, `page-meta.ts`, `src/index.html`, `nginx/`,
  `app.routes.server.ts` and the SEO backend are untouched; every `meta.set`
  call is unchanged. Party labels are untouched.
* URL state: budget year (store), `?type=&year=&department=&district=&q=&facet=&page=`
  on /announcements, `?view=&stage=&sector=&district=&q=&page=` on /industries,
  `?class=` on /roads and `?dept=&page=` on /workforce all behave as before.
