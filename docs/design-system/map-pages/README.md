# Consistent map pages — every public map on the /issues frame and layout

Branch `ui/consistent-map-pages` (base `main` 760555d9, design-system migration
complete). Owner's ask: *"make the UI/UX consistent one by one, starting with the
map-based pages, like the issues page."* /issues is the reference; everything in
scope now uses the **same map frame** and the map pages use the **same page
layout component** as /issues (which was moved onto it too, pixel-identical).

## Shared pieces added (all on `/design-system`)

| Piece | Where | What it is |
|---|---|---|
| `ui-map-frame` | `src/app/ui/map/map-frame.component.ts` | The map chrome extracted from the /issues map: count pill (or title pill / note) top-left · **Layers** menu top-right (basemap switch + the page's `[uiMapLayers]` toggles) · collapsible **Legend** chip bottom-left with a typed legend API (`MapLegendGroup` → rows with `dot · swatch · line · ring · dashed` marks, `rampLegend()` for choropleth buckets) · home + zoom bottom-right · attribution. Sizes `fill` / `section` / `compact`, `flush` for rails. Token colours only. No Leaflet import (safe anywhere). |
| Leaflet helpers | `src/app/ui/map/tn-map.ts` | `createTnMap()` (standard controls, TN pan clamp), `MapFit` (remembers the intended framing and re-applies it once the container is sized / after big resizes — fixes the natural-resources bug class), `observeMapSize()`, `basemapLayer()` / `swapBasemap()`, `tnOutlineStyle()` (the bare crimson TN outline). |
| `ui-map-page` | `src/app/ui/map-page.component.ts` | The /issues board layout: list column + full-height map rail (`[mpMap]` + `[mpRail]` slots), `mp-*` slot classes for header · notice · KPI strip · chips · applied tags · sticky search/select bar · count · cards · pager. Desktop: `viewport` (one screen tall, only the list scrolls — /issues) or page-scroll with a sticky rail (inside a hub). <1024px: the List | Map toggle, map at 70vh; `showMap()` for "show on map" actions. |
| `ui-rank-panel` | `src/app/ui/rank-panel.component.ts` | The /issues "Hotspots" card as a primitive: ranked helm-toggle rows with relative bars; pressed row = active filter. |
| `ui-list-card` `pressable` | `src/app/ui/list-card.component.ts` | Stretched **button** title + `(press)` / `[pressed]` for cards that select in place (revenue-map drill rows). |
| `app-tn-point-map` | `src/app/shared/maps/tn-point-map.component.ts` | The public point map on the frame (bare district outline, circle markers from token names, optional polyline layer, `fitTo`, `focusFirst` locator, "you are here"). Replaces three near-identical Leaflet components (heritage / water / mineral maps are now thin wrappers) and the budget-works CSS schematic. |
| `map.i18n.ts` | `src/app/ui/map/map.i18n.ts` | The 46 new Tamil strings, registered lazily via `injectMapI18n()` (the `I18nService.extend` pattern the admin console uses) so the eager TA dictionary — and the initial bundle — do not grow. |

### Rules the frame enforces

* **Basemap:** `outline` (no tiles — only Tamil Nadu's own polygons, so no
  Bengaluru / Tirupati) is the default everywhere. Street tiles are an opt-in
  Layers basemap where they help (revenue-map drill-down, the /issues board).
  Location-precision maps keep streets as their default: the /report pin
  picker (CARTO, OSM fallback), issue detail, the district card and the
  constituency seat map. Statewide choropleths offer no basemap at all.
* **Dark mode:** the terrain canvas, boundary greys, tooltip/label ink and the
  choropleth hairline now have dark values (all `var()`s onto existing dark
  tokens, declared with the frame so they ship in the lazy map chunk). The
  attribution box no longer stays white (Leaflet's own rule out-ranked ours).
* **Heights:** rails `fill` the rail (70vh on phones), section maps
  `clamp(22rem, 58vh, 34rem)`, previews 340px.

## Per page — before → after

Side-by-side composites (1440 light EN, 1440 dark தமிழ், 390 light + dark,
and the 390 map view where the page has one) are in [`compare/`](compare/);
every capture is in [`before/`](before/) and [`after/`](after/) as
`<page>-<width>-<theme>-<lang>.webp`.

| Page | Before | After | Compare |
|---|---|---|---|
| `/issues` (reference) | List + rail board, own CSS | Same look, now built from `ui-map-page` + `ui-rank-panel` + `ui-map-frame` (visually identical) | compare |
| `/tamil-nadu/map` | Map left, 25rem panel right, CARTO street tiles (neighbouring states), legend a hidden gradient bar, internal-scroll lists | List column (header · area KPIs · officials in charge · search + Areas/Offices · count · pressable cards · pager) + sticky map rail; bare outline default with Streets/Satellite/Terrain in Layers; bucketed **"Villages per district"** legend; drilled view keeps the rest of TN drawn (tap to switch district); rail ranks the current level by villages (press = drill in); `?district=` now follows back/forward | compare |
| `/heritage` | Map left, list right, zoom top-left, legend strip under the map | /issues layout: KPI tiles (UNESCO / ASI double as filters), era + type chips, search + district + protection selects, list with "show on map", pager; rail map with era legend + **Sites by district** rank panel (press = district filter). URL state unchanged (`era/category/protection/q/district/page/size`) | compare |
| `/water-resources` | Map left (large empty band under it), district select in the header, Tanks / Rivers chips disabled-looking | /issues layout: KPIs (With open issues filters), type chips **always enabled with counts** (Tanks & erys reads 0 statewide; choosing it explains that tanks are per district), search (new `?q=`) + district select in the filter bar, rail map fills the rail, **Rivers** moved to the Layers menu (always available, hint when no district), **Most open issues** rank panel | compare |
| `/natural-resources` | Full-width page, map zoomed into an **empty corner**, legend below the map, zoom top-left | /issues layout: confidential notice, status KPIs, kind chips with counts, search + mineral select + Near me, paged list, then the department sections (regulated waterbodies, financials, schemes, leadership, grievance feed) in the list column; rail map frames the whole state (MapFit) with a legal-status legend; **Where mining is being reported** rank panel. Filters + page now in the URL (`kind/status/complaints/mineral/q/page/size`) | compare |
| `/industries` (district atlas) | CARTO street-tile choropleth, inline legend | Same page structure; the shared `district-choropleth` is now on the frame: bare outline, bucketed legend chip (open by default for choropleths), home + zoom, dark canvas | compare |
| `/announcements/map` | Same as industries | Same as industries | compare |
| Issue detail map | issues-map chrome | Frame chrome (count pill, legend chip, home + zoom) — streets kept by default | compare |
| `/report` map picker | OSM tiles, Leaflet zoom top-left, no home | Frame: home ("back to the pin" / the seat) + zoom bottom-right, Streets/Satellite in Layers (CARTO when configured, OSM fallback, dark-inverted only for OSM), legend (pin + seat boundary) | compare |
| `/budget/works` | CSS schematic (clip-path outline, % positioned dots) | The real TN point map on the frame (deferred), sticky beside the list | compare |
| `/embed/map` | Street-tile issues map, credit badge over the zoom control | The /issues bare TN heatmap (outline + open-issue shading); credit moved top-centre | compare |
| Constituency landing | issues-map chrome on the seat map | Frame chrome; seat map keeps streets + the dashed seat outline | compare |
| `/design-system` | — | New demos: `ui-map-frame` via `app-tn-point-map`, `ui-map-page` + `ui-rank-panel`, with snippets | after |

### Companion-panel placement (the choice per page)

| Page | Under the map (rail, Hotspots pattern) | In the list column |
|---|---|---|
| /issues | Hotspots (districts by open issues) | — |
| /heritage | Sites by district (press = filter) | — |
| /water-resources | Most open issues (press = fly to it) | — |
| /natural-resources | Where mining is being reported (press = /issues for that district) | Regulated waterbodies, financials, schemes, leadership, grievance feed — long, wide content that would starve the map |
| /tamil-nadu/map | The current level ranked by villages (press = drill) | **Officials in charge** — rich cards with addresses, live contacts and admin actions read best at list width; it sits above the area list once a district is open |

## Bugs fixed

* **/natural-resources opened on an empty corner.** The map fitted Tamil
  Nadu while its box was still collapsed (inside the loading list) and never
  re-fitted. `MapFit` now applies the framing only once the container has a
  size and re-applies it after large resizes; every frame map uses it.
* **/water-resources empty band under the map** — the map is the rail, it
  fills it.
* **Disabled-looking Tanks / Rivers chips** — Tanks & erys is a normal chip
  with a count (0 statewide, like /issues); Rivers is a Layers toggle with a
  "choose a district" hint.
* **Light maps in dark mode** — dark canvas / lines / ink tokens; white
  Leaflet attribution box.
* **/tamil-nadu/map had no usable choropleth legend** — bucketed legend.
* `?district=` on /tamil-nadu/map was read once; it now follows back/forward
  and is written on select / reset.

## Bundle

| | main | this branch |
|---|---|---|
| Initial total (raw / transfer) | 1.43 MB / 264.20 kB | 1.43 MB / 264.23 kB — `main-*.js` byte-identical (337,283 B), styles identical; the 0.03 kB is chunk-hash text |
| Budget warnings | none | none |

Initial stays flat because the new Tamil strings are a lazy dictionary, the
dark map tokens ship with the frame, and the frame's basemap icon is one main
already carries (`land-plot`). Route chunks (gzip, static closure + deferred
map chunk) are in the PR description.

## Verification

Production build (`ng build`, no budget warnings) served locally with `/api`
proxied **GET-only** to https://nammatn.in (non-GET → 405), falling back to
`index.csr.html`; `main` built the same way for the "before" set. Headless
Chrome over CDP, 390px via `Emulation.setDeviceMetricsOverride`, **real
coordinate clicks** for Leaflet controls and map features.

* **Captures:** 12 pages × {1440, 390} × {EN, தமிழ்} × {light, dark} before
  and after (+ `/design-system` after, + the 390 map view of each map page) —
  **0 page errors** in all 109 "after" loads.
* **Checks:** `npm run ui:lint` 0 · `tokens:check` ok · `api:check` ok ·
  205 unit tests (6 new in `src/app/ui/patterns-maps.spec.ts`: frame pill /
  note, legend chip, Layers visibility, map-page slots + mobile toggle, rank
  panel bars + press, pressable list card).

| Flow | Result |
|---|---|
| /heritage era chip | URL `?era=chola`, pill 93 → 16 sites on the map |
| Legend chip / Layers menu | opens to the page's groups; Layers lists Outline · Streets (+ page toggles) — shot |
| Zoom in / zoom out / home (real clicks) | outline width 111 → 222 → 111 px; home after 2× zoom → 111 px |
| Paging + back | Next → `?page=2`; `history.back()` → page 1 |
| List → map ("show on map") | map flies to the site (outline 111 → 478 px) — shot |
| Map click → select (real click on a marker) | navigates to `/heritage/hogenakkal-falls` |
| /tamil-nadu/map drill-down | list row → `?district=Ariyalur` (pill "Taluks & divisions"), rank row → division, list row → taluk "Andimadam · 30 villages" — shot |
| Map click on a district polygon | `?district=Thanjavur` |
| Back / forward | back → statewide, forward → `?district=Ariyalur` |
| Streets basemap on the village drill-down | 9 CARTO tiles loaded, Streets pressed; legend shows divisions + villages — shot |
| /water-resources Tanks chip, no district | `?type=tank`, empty state explains tanks are per district — shot |
| District select | chips All 569 · Reservoirs 90 · Tanks & erys 479; pill 479 on the map; Layers shows Rivers — shot |
| /natural-resources KPI tile | `?status=active`, map pill follows; back clears — shot |
| /issues Hotspots row | applies the Chennai district filter tag |
| /issues at 390, Map toggle | rail shown (flex), map 591 px tall |


## Not in scope (unchanged)

The /welcome hero map and the staff-portal map pages (department, health,
MLA maps, `portal-geo`). They share `app-issues-map` / `district-choropleth`,
so they pick up the frame chrome, but their page layouts are untouched; the
health queue keeps its fluid height (fluid still wins over compact).
