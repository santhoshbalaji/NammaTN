# Round 4 — consistent detail pages

The public single-record pages now share one layout, `ui-detail-page`, with the
issue detail (`/issues/:id`) as the reference: a breadcrumb, a header, an
optional notice or source note, a KPI strip, main-column panels and a right
rail. This round changes presentation and consistency only. Every page keeps
its content and data, URL state, SEO meta (record titles still come from
`page-meta.ts`), party labels and not-found + noindex behaviour.

Screenshots are not stored in the repo (owner rule). The before/after captures
(1440 and 390, EN and தமிழ், light and dark), the flow results and one
side-by-side comparison per page are kept outside git, under the session
scratchpad: `…/scratchpad/round4/{before,after,compare,flows}/`.

## The pattern (`src/app/ui/detail/`)

| Piece | What it is |
|---|---|
| `ui-detail-page` | The layout, using slot classes in the style of `ui-dashboard-page`. Slots: `dt-content` (`ui-async`), `dt-head`, `dt-meta`, `dt-badges`, `dt-link` / `dt-primary` actions, `dt-tabs`, `dt-notice`, `dt-kpis`, `dt-body` → `dt-main` + `dt-rail`, `dt-grid`, `dt-list`, `dt-facts`, `dt-related`. Its `fallbackTitle` input keeps one `<h1>` while a record is loading or not found. |
| `ui-breadcrumb` | Built on helm breadcrumb. Labels go through `displayCase`, only the last crumb is `aria-current="page"`, empty crumbs are dropped (the record name before it loads), and a crumb without a link renders as text. |
| `ui-detail-map` | The location block for the rail: a compact `ui-map-frame` mini map (the round-1 frame with the bare TN outline, the record's district framed and one crimson pin), deferred until it scrolls into view. Below the map are the address and "Open in maps". With no coordinates it shows only the address or an empty text. |
| `department-tabs.ts` | Overview · Public record route tabs shared by `/departments/:slug` and `/departments/:slug/dashboard`. |
| `detail.i18n.ts` | Lazy Tamil dictionary (`injectDetailI18n()`). It also registers the dashboard dictionary used by `ui-source-note`. |
| `app-live-source` | Now renders a compact `ui-source-note`: "Fetched 16 Nov, 8:13 pm · Source: www.police.tn.gov.in ↗". |
| `nameInitials()` | Shared person-card initials (in `display-text.ts`). |

### Rules

- **Breadcrumb, always.** The trail is hub › (section ›) record. There are no "← All …" links.
- **Detail pages under a hub are standalone.** A record never renders inside a hub's header and tabs. The Minister detail moved out of the government hub's outlet: it is now a top-level route with the same URL, registered before the hub, with the breadcrumb Government › Ministers › name.
- **Header.**
  - The title is the record's name through `displayCase`. The Tamil name is the tagline and is hidden in Tamil when it repeats the title. There is no eyebrow.
  - Below the title come one meta line with icons (place, HQ, position) and one badge row.
  - Actions come in this order, which CSS `order` enforces: up to two `dt-link` outline buttons, then one red `dt-primary` "Report an issue here" that pre-fills /report with the record.
  - Pages that are not a reportable place have no primary button: a Minister, the timeline, and a special police unit with no district.
- **Source / as-of.** Use `ui-source-note`, either in the header `[meta]` or `compact` in a panel `[foot]`.
- **KPI strip.**
  - Use `ui-stat-tile wrap` with no icons.
  - Use `tone` only for a status: open → pending, resolved → resolved, and the public-record report states.
  - "—", "No" and "Not reported" values are `unavailable`.
- **Sections.** Every section is a `ui-panel [level]="2"`. There are no bare `<h2>`s and no heading icons. "View all" links go in `[actions]`.
- **Related records** (issues, officers, stations, departments, sites) are `ui-list-card dense` in a `dt-list`:
  - linked records get a `chevron`
  - people get the `initials` media tile
  - every list has a `ui-async` empty state
- **Right rail.**
  - The rail holds location (`ui-detail-map`), the responsible authority, contact and representatives.
  - Under 1024px it drops below the main column.
  - The rail opens an implicit grid column, so a page without a rail is one column without needing `:has()`.
  - Records without rail content are one column: the two department pages, whose leadership tree and charts are the content, and the timeline.

## Per page

| Page | Before (live) | After |
|---|---|---|
| `/hospitals/:id` | Small header with badges; helm (non-link) tabs; KPIs with icons, "—" beds shown as a value, green "Yes"; a secondary report button in the body; one column. | Header with place meta line, type / 24h / emergency badges, Manage as `dt-link` (staff only), and the red primary that pre-fills facility, district and pin. **Link tabs `?tab=facilities\|staff`**, so Back and Forward work. KPIs have no icons, and "—" / "No" are unavailable. Reported issues are list cards. The rail has the location map with address, and contact. |
| `/police/stations/:id` | Bare h2 sections; officer rows hand-rolled; no KPIs; "Open in maps" text link; place line "Theni · THENI". | Zero-FIR notice, a KPI strip (linked issues, officers, escalation contacts), and panels: issues, officers and district command as person cards with live numbers and the source note in the foot, plus e-services. The rail has the location map and helplines. A "Police office" cross-link was added. The place line is de-duplicated. |
| `/police/offices/:id` | Title in ALL CAPS ("CBCID SOUTH"); h2 sections. | The title reads "CBCID South" (displayCase now keeps TN Police unit acronyms). The officer roster is person cards, with command officers flagged when "Show all" is on. The rail has the head of office and its stations. District offices get "Police stations" and the red primary pre-filled with the district. |
| `/assemblies/:slug` | AC-number tile, an eyebrow, the MLA card in the header actions, the report button at the page bottom, and horizontal overflow at 390 in Tamil. | Standard header (district meta, AC and reservation badges, source note with the dashboard's as-of and the representative source) with "View public reports" and the red primary (`acId`). Panels have no eyebrows, and categories and departments sit 2-up. The MLA (photo, party, source) moved to the rail. **No overflow at 390.** |
| `/government/ministers/:slug` | Rendered **inside the government hub**: the hub's h1 ("Who governs…") and tabs sat above it and the Minister's name was an h2. | **Standalone.** One h1 (the Minister), breadcrumb Government › Ministers › name, position and constituency meta, and party badges. The rail has the Minister card (photo, constituency, sources), the published portfolio, and the portfolio departments as list cards with report counts. |
| `/districts/:slug` | Region as an eyebrow; sections with icon h2s; the report button inside the issues section; cross-link cards; the source in a muted notice. | Region, HQ and since-year meta line; known-for badges; source note (Census 2011 + source link); "Revenue jurisdiction & map" link plus the red primary (`districtId`). Demographics are the KPI strip. Main column: citizen issues, economy, geography, places, heritage. Rail: district administration, police leadership (display-cased names) and elected representatives. |
| `/departments/:slug` | A **grey `app-report-cta` that looked disabled**; a "Public dashboard" text link; icon h2 sections. | The same header as the dashboard page: HQ meta, category badge, "Official website", and the **red primary**. **Overview · Public record tabs** join it to the dashboard. Sections are panels, and the issues are dense list cards. |
| `/departments/:slug/dashboard` | A different-looking header (building mark, eyebrow, "Department record" tagline); buttons at the page bottom; a "← Government departments" link. | The same header and tabs as the reference page, with the breadcrumb Government › Departments › Department › Public record and a source note (as-of + department source). Panels follow the pattern. |
| `/water-resources/:id` | Rating KPI with a star icon; bare h2 issues section; one column. | Place and type meta lines, department badges, the red primary (waterbody, district, pin) and KPIs with no icons. Storage and issues are panels. The rail has the location map. |
| `/energy/substations/:id` | Title **PERUNGULAM** in ALL CAPS; the report button **did not pre-fill the substation** (only `category=electricity`); no map. | "Perungulam". The primary pre-fills category, district, pin and the substation name as the location. Peak load and incoming lines are panels, with explicit "not published" text. The rail has the location map and the responsible authority (owner, utility, circle). |
| `/natural-resources/assets/:id` | A "← Back to Mines & minerals" link; the report button at the page bottom; no map. | Breadcrumb; place meta; status, kind and mineral badges; the red primary in the header (confidential category kept). KPIs add "Valid until". The rail has the location map and the accountable department. |
| `/heritage/:slug` | Sources in a muted notice in the body; the report button inside the rail; the era map in the main column. | The source note in the header (official reference, checked date, coverage). Primary + "Tamil Nadu through time" link. About, timeline, related sites and civic status are panels. The rail has the mini map, plan-your-visit (source note in the foot) and GI products. "More heritage in …" moved to related. |
| `/heritage/timeline` | Narrow page with a breadcrumb. | On `ui-detail-page` (header actions follow the order rule, consistent width). |
| `/issues/:id` | A "← All issues" back link; no h1 on not-found. | Layout kept (it is the reference). The public page uses `ui-breadcrumb` (Citizen issues › title); staff portals keep "Back to queue". Not-found now has its one h1 (visually hidden). |
| `/issues/:id` (2026-12-31) | Five panels said the same office and people several times; the four-step status tracker filled a third of a phone screen though no department works through it. | Header beside the location; a slim **verification strip** (`app-issue-verification`: is it real, is it fixed; the stages sit behind "How this works"); **one row per office and person** (`app-issue-authority` on `ui-record-row`) with X accounts and public records on the same row, representatives folded on phones; then updates. Safety and bribery reports show contacts right after verification. |

There are no announcement, scheme or commitment detail routes: `/announcements/:slug` redirects to the register (`?department=`) and `/schemes` redirects to `/announcements?type=scheme`.

## Bugs fixed

1. **Grey report button on `/departments/:slug`.** `app-report-cta` used the retired civic accent (now slate), so it looked disabled. It is replaced by the red primary.
2. **ALL-CAPS titles.** "PERUNGULAM" (substation) and "CBCID SOUTH" (police office) are fixed. `displayCase` turned "CBCID" into "Cbcid", so the TN Police unit acronyms (CBCID, SBCID, CSCID, CSGCID, EOW, IPREC, OCIU, PEW) are now kept.
3. **Hospital "—" beds shown as a value**, with an icon, and green "Yes" tiles. These are now unavailable / plain values.
4. **Substation report did not pre-fill the record.** It now carries district, pin and name.
5. **Minister page had the hub's h1.** The Minister's name was an h2 under "Who governs — and how they're doing". The page is now standalone.
6. **Assembly page overflowed horizontally at 390 in Tamil.**
7. **Not-found states had no h1** (hospital, Assembly, district, issue, …). They now have one visually hidden h1. The not-found state and noindex are unchanged.
8. **Duplicated place lines** ("Theni · THENI"). They now use `distinctParts`.
9. Helpline tiles could overflow a narrow rail. They are now flex-shrinkable.

## Verification

- `npm run build` (production) passes with no budget warnings. The only warning is leaflet "not ESM", which is unchanged from main.
- Unit tests: 45 files, **236 tests**, all pass. This includes the new `src/app/ui/patterns-detail.spec.ts`, which covers action order, main + rail layout, the h1 fallback, unavailable KPIs, the breadcrumb, the mini map, the helpers, and the dictionary not overlapping eager TA.
- `npm run ui:lint` reports 0 violations (strict). `npm run tokens:check` and `npm run api:check` are OK.
- Captures: 18 URLs (14 records + 4 not-found ids) × 1440/390 × EN/தமிழ் × light/dark gives **144 after** captures. Each page has one h1, there is **no horizontal overflow at 390**, and no app console errors. The only console errors are harness artefacts, the same on main: the read-only proxy turns the visit-beacon POST into a 405, and Wikimedia rate-limits a sample photo with 429.
- Flows: **85/85 pass**.
  - breadcrumbs, with Back and Forward, on every page
  - hospital `?tab=` tabs, with Back and Forward
  - department ↔ public-record tabs
  - every red primary lands on /report with the right prefill (not submitted)
  - pages with no primary
  - the map rail on 6 pages (Leaflet + pin + maps link)
  - related-record links, with Back
  - the Minister is standalone
  - not-found pages set noindex and have one h1

## Bundle

| | main | this branch |
|---|---|---|
| Initial (transfer) | 264.03 kB | 263.74 kB |
| `main-*.js` (raw) | 334.02 kB | 332.27 kB |
| All JS, gzip | 1635.9 kB | 1638.4 kB (+2.5 kB across lazy chunks: the detail pattern + `DETAIL_TA`) |
