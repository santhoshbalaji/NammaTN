# Consistent directory pages — every list page on the /issues list column

Branch `ui/consistent-directory-pages` (base `main` de39a381, after round 1 —
[map pages](../map-pages/README.md)). Owner's ask: *make the pages consistent
one group at a time, with /issues as the reference.* This round covers the
**directory and list pages**. All 8 now share one layout component, one toolbar,
one results line and one card anatomy, in the /issues list-column order:

1. page header
2. notice (optional)
3. KPI strip
4. filter chips (+ applied-filter tags)
5. toolbar: search on the left, selects on the right, Near me or sort last
6. results count on the left: `1–24 of 234 constituencies`
7. card grid
8. `ui-pager`

## Shared pieces added (all on `/design-system`)

| Piece | Where | What it is |
|---|---|---|
| `ui-directory-page` | `src/app/ui/directory-page.component.ts` | The /issues list column as a page. `dp-*` slot classes (`dp-head · dp-notice · dp-kpis · dp-chips · dp-applied · dp-toolbar · dp-count · dp-grid · dp-pager · dp-section`) give every page the same spacing, type scale and sticky toolbar as `ui-map-page`'s list column. `inHub` marks a Government / Tamil Nadu hub tab. Header actions wrap on phones. |
| `ui-directory-toolbar` | same file | Search box on the left (grows, with a search icon and debounced `queryChange`; Enter flushes it); projected selects / buttons on the right in source order. On phones the search takes its own line. |
| `ui-result-count` | same file | `1–24 of 3,436 hospitals`: range and total bold, left-aligned, `aria-live="polite"`. Tamil reads `மொத்தம் 3,436 மருத்துவமனைகள் · 1–24` (word order is in the translation, not the template). `nearest` mode gives `40 nearest stations`. |
| Directory-card anatomy on `ui-list-card` | `src/app/ui/list-card.component.ts` | New `photo` / `photoAlt` / `initials` inputs (photo over a brand-tint initials tile, so a missing or broken photo keeps the card's shape), a `[stats]` slot (`12 Reports · 3 Open`, numbers bold, dot-joined) and a `chevron` input (trailing ›). Order: media → badges → title → meta line with icons → stats line → trailing action or chevron. |
| `displayCase` / `distinctParts` / `\| displayCase` | `src/app/ui/display-text.ts` | Display-only Title Case for ALL-CAPS source data. It keeps initials (`A P Mahabharathi`), codes (`N4 PS`, `TNPDCL`), acronyms (`APC`, `GOI`, `IPS`), Roman numerals (`Secretary-III`) and lower-case joining words (`Superintendent of Police`). `distinctParts` drops case-insensitive repeats (`Chennai · CHENNAI` becomes `Chennai`). The data itself is never changed. |
| `directory.i18n.ts` | `src/app/ui/directory/directory.i18n.ts` | The 22 new Tamil strings, registered lazily via `injectDirectoryI18n()` (the `I18nService.extend` pattern from round 1), so the eager TA dictionary and the initial bundle don't grow. |

### Composition rules (also in the component doc and on /design-system)

* **Header:** a top-level page is an `<h1>` plus the Tamil tagline, which is hidden in Tamil.
  A tab inside the Government or Tamil Nadu hub is `[level]="2"` and
  `[bordered]="false"`, titled with the tab's name, with **no eyebrow or
  tagline**, because the hub header above already has them. No sub-heading row sits
  between the header and the list.
* **Notices:** `tone="civic"` (the slate bar) for *independent / not official*
  disclaimers (Assemblies, Ministers). `tone="muted"` for source-date and
  coverage notes (Hospitals, Officers).
* **KPI strip:** plain `ui-stat-tile`s in one scrolling row. **No icons anywhere**,
  following the /issues numbers-first strip. Colour (`tone`) is **only for a
  semantic status value**, e.g. stations *With open issues* (pending). Brand,
  green and blue are never used as decoration.
* **Chips:** zero-count chips stay **enabled** and show `0`, as on /issues;
  choosing one shows the empty state with *Clear filters*.
* **Grids:** `data-grid="places"` for compact place records: 3 columns at
  desktop (hospitals, stations, police offices, districts, leadership, wings).
  `data-grid="people"` for person or record cards with a photo or a rich body:
  2 columns (constituencies, Ministers, officers, departments).
* **Paging:** every list longer than one page uses `ui-pager`, 24 / 48 / 96 a
  page (24 divides into 1, 2 and 3 columns). Ministers, departments, offices and
  districts are now paged too.
* **URL state:** every filter, search, sort and page is in the query string
  (`urlListState`): defaults are omitted, the first keystroke pushes a history
  entry and later ones replace it, and filter and page changes push.

## Per page: before → after

Side-by-side composites (1440 light EN, 1440 dark தமிழ், 390 light EN and
390 dark தமிழ்) are in [`compare/`](compare/). Every capture is in
[`before/`](before/) and [`after/`](after/) as `<page>-<width>-<theme>-<lang>.webp`.

| Page | Before | After | Compare |
|---|---|---|---|
| `/hospitals` | Eyebrow + h1. Brand / green tinted KPI numbers. Civic-bar source notice. Chips, then a separate search + district row. Specialty badges. | h1 (no eyebrow). Muted source notice. Neutral KPI strip. Chips, then the toolbar (search · district). Count. 3-column place cards with chevron. Stats line `N beds · N specialties`. "District · Taluk" without repeats. | compare |
| `/police/stations` | Breadcrumb + h1. Near me in the header. Search + district above the chips. "Cyber Crime 0" looked disabled. Single-column sparse cards. `Chennai · CHENNAI`. | h1 with a *Police directory* action (replaces the breadcrumb). **New KPI strip** (Stations · Districts · All-Women Police · With open issues, pending tone). Chips (zero counts enabled). Toolbar: search · district · **Near me** last. Count (`40 nearest stations` in Near-me mode). 3-column place grid. Distance as a stats line. Taluk/district deduplicated, unit shown Title Case only when it differs. Page size 25 → 24. | compare |
| `/government/police` | Nested h2 with its own eyebrow + Tamil tagline. A "Find your police station" card with its own Search button and nearest-3 chips. ALL-CAPS state-leadership and office cards, grouped under zone and wing sub-headings, unpaged (94 offices). | Level-2 *Police* header, no eyebrow. Primary action **Find your police station → /police/stations** (plus *Police stations in {your district}* when known). KPI strip (Offices · Officers · IPS officers · Stations). Section chips (District police · City commissionerates · Special units & wings). Toolbar: search · zone select. Count. Paged office grid with kind / zone badges, Title-Case names and `N officers · N stations`. Then *State leadership* (initials person cards with live phone) and *Specialised wings & directorates* as `dp-section`s. | compare |
| `/assemblies` | Eyebrow + editorial h1. Tinted KPI. Notice *after* the tiles. A separate "Assembly directory / Find a constituency" sub-heading with a right-aligned search. Count right-aligned. MLA names ALL CAPS. | h1 *Assembly constituencies* (the editorial line stays as the description). Civic independence notice, then the KPI strip. Chips. Toolbar: search · **district select (new)** · **sort (new: Name / AC number / Most reports)**. Count on the left. 2-column person cards (MLA photo, `AC n` initials fallback). MLA names Title Case. Stats line `Reports · Open · Confirmed fixed`. Party badge kept. | compare |
| `/government/ministers` | Eyebrow + editorial h2, "Minister directory" sub-heading, count "35 shown", **no pager**, overflow of 72px at 390 in Tamil. | Level-2 *Ministers*. Civic portfolio notice. KPI strip. Chips. Toolbar. `1–24 of 35 ministers`. 2-column person cards (photo / initials), stats `N departments · Reports · Open · Confirmed fixed`, *Mapping pending* badge. **Paged** (`?page=2` shows 11). Party badge kept. | compare |
| `/government/departments` | KPI tiles with icons. Full-width search **above** two wrapping chip rows. Large one-column expanded cards. "43 of 43" count. | Level-2 *Departments* with a lead line. KPI strip without icons. One scrolling chip row. Toolbar. `1–24 of 43 departments`. 2-column record cards on `ui-list-card`: the /issues category pill, title, description, the richer Minister + lead-officer block, stats `N officers · N personnel mapped`, *Public dashboard* as the trailing action. Paged. | compare |
| `/government/officers` | Level-2 header. Icon + multi-colour KPI tiles. Search and chips on the **same row**. Names and designations partly ALL CAPS. | Level-2 header. Muted source notice. Neutral KPI strip. Chips, then the toolbar. Count. 2-column person cards with an initials tile (photo when present). Names, designations and postings Title Case (e.g. `APC and Principal Secretary to Government`). Admin add / edit / delete unchanged. | compare |
| `/tamil-nadu/districts` | Own h2 + Tamil line. **Two KPI rows** (a "highlights" row + a counts row, with icons). Search + chips. Unpaged 3-column bespoke cards. | Level-2 *Districts*. One KPI strip (Districts · Revenue Divisions · Taluks · Revenue Villages). Sector chips. Toolbar: search · **sort** (Name / Most populous / Highest literacy / Largest by area / Most taluks): the old highlights became a sort, so "most populous" is one click and shows the whole ranking. Count. 3-column place cards with stats `people · literacy · taluks · villages`. Paged. | compare |
| `/design-system` | n/a | New demo: `ui-directory-page` with a KPI strip, chips (including a 0 chip), toolbar, count, a places grid and a people grid (one ALL-CAPS name shown via `displayCase`), pager, plus snippets for the layout and the card | after |

### Why `/government/police` links to `/police/stations` instead of embedding a station toolbar

The pattern allows **one toolbar per list**, and the police tab's list is the
94 *offices*. A second search box for stations would mean two toolbars and two
counts on one page, the inconsistency the owner flagged. `/police/stations`
already *is* the station directory, with the same toolbar (search · district ·
Near me), URL state and pager. So the tab's header carries the primary action
**Find your police station**, plus a district-scoped link when the visitor's
area is known. Search and Near me are one tap away with identical behaviour.
This also drops the 1,600-station fetch the police tab used to make just to
compute the three nearest stations on the client. Old `/government/police?name=…`
deep links (from district pages) are rewritten to `?q=…`, so they still open
pre-filtered.

## Bugs fixed

* **Duplicate district names on stations** (`Chennai · CHENNAI`, and 184
  stations whose taluk equals the district): place is now `distinctParts([taluk,
  district])`. The police unit shows only when it differs, in Title Case.
* **ALL-CAPS data** (police units, officers and designations, 229/234 MLA names, 78 AIS
  names, 33 designations, 12 postings): shown Title Case via `displayCase`,
  display only.
* **Disabled-looking zero chips** on stations: zero-count types are now enabled with `0`.
* **/government/ministers overflowed by 72px at 390 in Tamil** (the count was
  `nowrap` beside the chips). Now 0.
* **No pager on long lists** (ministers 35, departments 43, offices 94,
  districts 38). All are paged now.
* KPI colours that implied status where there was none (brand / green / blue
  numbers on hospitals, officers and assemblies) were removed.

## Bundle

| | main (de39a381) | this branch |
|---|---|---|
| Initial total (raw / transfer) | 1.43 MB / 264.26 kB | 1.43 MB / 264.21 kB. `main-*.js` 337.28 → 336.52 kB raw. Styles identical. |
| Budget warnings | none | none |

Route JS on a client-side navigation (gzip, every lazy chunk the route
loads beyond the app shell, measured in Chrome):

| Route | main | branch | Why |
|---|---|---|---|
| /hospitals | 39.7 kB | 43.9 kB | + directory layout / toolbar chunk (shared by all 8) |
| /police/stations | 38.4 kB | 44.4 kB | + stat tiles, directory chunk |
| /government/police | 30.3 kB | 58.6 kB | now uses the standard chips, select, pager, list cards and filter tags (it hand-rolled them before). No longer fetches all 1,602 stations on load (that was a JSON request, not counted here). |
| /assemblies | 36.6 kB | 43.0 kB | + select, filter tags, directory chunk |
| /government/ministers | 29.6 kB | 50.1 kB | + pager (new), filter tags, directory chunk |
| /government/departments | 31.5 kB | 55.9 kB | + list card, pager, filter tags (bespoke cards before) |
| /government/officers | 50.7 kB | 57.3 kB | + filter tags, directory chunk |
| /tamil-nadu/districts | 27.5 kB | 50.1 kB | + list card, pager, select (sort), filter tags (bespoke cards before) |
| /design-system | 144.5 kB | 151.4 kB | + the directory demo |

The growth is the shared primitives (`ui-pager`, `hlmSelect`, `ui-list-card`,
`ui-filter-tag`, `ui-directory-page`) that these pages did not use before. They
are shared lazy chunks, so they are downloaded once and cached across every
directory page and /issues. The new Tamil strings are a lazy dictionary, so the
initial bundle stays flat.

## Verification

Production build (`ng build`, no budget warnings) served locally with `/api`
proxied **GET-only** to https://nammatn.in (non-GET → 405), falling back to
`index.csr.html`. `main` was built the same way for the "before" set. Headless
Chrome over CDP, 390px via `Emulation.setDeviceMetricsOverride`.

* **Captures:** 8 pages × {1440, 390} × {EN, தமிழ்} × {light, dark}, before
  and after, plus `/design-system` after. **One `<h1>` on every page, 0px
  horizontal overflow at 390 everywhere (main had 72px on ministers in Tamil),
  0 console errors** across all 70 "after" loads.
* **Checks:** `npm run ui:lint` 0 · `tokens:check` ok · `api:check` ok ·
  **213 unit tests** (8 new in `src/app/ui/patterns-directory.spec.ts`: displayCase rules, untouched mixed-case,
  Tamil and codes, `distinctParts`, slot order + `inHub`, toolbar debounce and
  Enter flush, the result count in EN / TA / nearest, the directory card's photo →
  initials fallback, stats line and chevron).

| Flow (33 checks, all pass; [flows.json](flows/flows.json)) | Result |
|---|---|
| /hospitals PHC chip | `?type=PHC`, 1–24 of 2,237 |
| Search (debounced → URL), Back | `?q=madurai` (103), Back clears the search *and* the box |
| District select | `?district=4`, 96 hospitals |
| Pager next / back / forward | `?page=2` (25–48) → page 1 → page 2, same first card |
| Card link | `/hospitals/3842` |
| /police/stations "Cyber Crime 0" chip | enabled; `?type=cyber` → empty state with Clear filters (shot) |
| Near me (geolocation mocked to Adyar) | `40 nearest stations`, first *Adyar J2*, `1 km away` (shot) |
| Typing after Near me | leaves Near me, `?q=adyar` (2 stations) |
| Meta lines | no `Chennai · CHENNAI` |
| `?districtId=3` deep link | select pre-set, 178 stations |
| /government/police section chip / zone select | `?section=city` (9) / `?zone=South` (13) |
| Old `?district=28&name=Tiruppur` link | rewritten to `?q=Tiruppur` |
| *Find your police station* | → `/police/stations` |
| /assemblies sort / district / back / card | `?sort=ac` (first AC 1) · `&district=Madurai` · Back · `/assemblies/gummidipoondi` |
| /government/ministers pager | `?page=2` shows 25–35 (11 cards); Back → page 1; *With reports* chip |
| /government/departments | `?category=Health`; search `?q=police` |
| /government/officers | `?service=IPS` (27); no ALL-CAPS names |
| /tamil-nadu/districts sort | *Most populous* → Chennai first; pager; Back × 2 → unsorted page 1 |

## Not changed

* SEO: `meta.service.ts`, `page-meta.ts`, `src/index.html`, `nginx/`,
  `app.routes.server.ts` and the SEO backend are untouched. Every `meta.set`
  call in these pages is unchanged.
* Party labels on Minister and MLA cards stay (owner decision).
* Detail pages (`/hospitals/:id`, `/police/stations/:id`, `/assemblies/:slug` …)
  are out of scope for this round.
