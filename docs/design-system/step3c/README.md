# Design system — Step 3c: the remaining public pages onto spartan/ui

Branch `ui/ds-step3c-public` (base `main` 8b650fb7 = step 3b, PR #201). Like
3a/3b these pages **intentionally change** to the /issues look. Content, data,
links and behaviour are kept; every page now uses `ui-page` + `ui-page-header`
(one `<h1>`) and the helm / ui primitives.

**ui-lint:** every file in scope is at **0** (1,116 → 1,070 counts, −46).
One unrouted component was deleted: `pages/accountability` (`/accountability`
→ `/government/accountability` → `/assemblies`; nothing imported it — it was
also the last place that printed a party label next to MLAs).

## Pattern changes (on `/design-system`)

| Where | Change |
|---|---|
| `ui-list-card` | `highlight` — selected surface + brand hairline for an item that needs attention (unread notifications; paired with a "New" badge). |
| `ui-empty-state` | `titleLevel` — `1` renders the title as the page `<h1>` (not-found, feedback-closed). |

## Per page

| Page | What changed |
|---|---|
| **Explore** `/explore` | Header (eyebrow, Tamil tagline, lead, "Set your area" as an outline button); module tiles → helm card links on ds radii/type, "In your area" → brand badge; groups are labelled `<section>`s with lists. |
| **Roads** `/roads` | Header + report action; road-class chips → `ui-filter-chips` with open counts, in the URL (`?class=`); 38-row `<table>` → sortable, **paged** `ui-data-table` ("Your district" badge, token-coloured rates); divisions/ports → outline badges; note → `ui-notice` with action; error → `ui-async` Retry. |
| **Water bodies** `/water-resources` | Header with a labelled district `hlmSelect` + report action; type chips → `ui-filter-chips` (Tanks disabled until a district), open-issues / rivers → helm toggles; list → dense `ui-list-card`s with storage/issue badges, **paged** 20/50/100; type, district, open, page in the URL (saved district stays the default). |
| **Waterbody** `/water-resources/:id` | Breadcrumb; header with department badges + report action; tiles; storage gauge on tokens (`data-band`); issues → list cards with status badge; Retry. |
| **Workforce** `/workforce` | Header; AIS roll-up → `ui-stat-tile`s (labels were untranslated literals); picked department in the URL (`?dept=`, deep-linkable, Back works); financials → tiles; schemes → list cards, **paged**; notices; helm skeletons. |
| **Energy** `/energy` | Header + report action; KPIs/network → tiles; cards on helm; substations → rows with kV / open-issue badges; power stations `<table>` → sortable, **paged** `ui-data-table`; strain bars on tokens; complaints CTA → brand `ui-notice` with actions; Retry. |
| **Substation** `/energy/substations/:id` | Breadcrumb; header with voltage/role badges + report action; role → notice; tiles; load gauge; facts `<dl>`. |
| **Open data** `/open-data` | Header; reference review → `ui-notice` + outline download buttons; datasets → list cards (format badge, Download button, full description); usage notes → muted card. |
| **About** `/about` | `ui-page width="prose"` + header; facts and contact cards → helm cards; emergency note → warn notice. **Text unchanged** — sole-developer identity, independence and funding statements kept verbatim; no company link. |
| **Legal** `/privacy` `/terms` `/disclaimer` | Shared layout rebuilt: ghost back button, header (Legal eyebrow, effective/updated meta), helm link tabs (`aria-current`), independence banner → warn notice, callouts → `ui-notice` (civic / warn / critical), document typography on ds scales. English-only, as before. |
| **Login** `/login` | Brand mark over one helm card; header is the page `<h1>` (there was none); errors → critical notice; Apple button → `hlmBtn` (lint), spinner while signing in; staff link → link button. Admin login keeps `shared/auth-form.css` (step 4). |
| **Feedback** `/feedback` | Header + trust notice; rating and category → helm radio groups in choice cards (were `aria-pressed` buttons); textarea `hlmInput`; contact → helm checkbox; validation → critical notice; submit → `hlmBtn` + spinner; aside cards; history → list cards with status badges, full message, **paged** 10/page; "opening soon" → empty state with an `<h1>`. |
| **Makkal Arangam** `/makkal-arangam` | Header (was an `<h2>` — the page had no `<h1>`); submit form with labelled `hlmInput`/`hlmSelect`; ideas (upvote in the media rail, status/department badges, full text) and consultations → list cards, **both paged** (`?page=` / `?cpage=`); sign-in → notice with action; vote/response failures → toasts (were silent). |
| **Profile** `/profile`, `/contributions` | Header; section switch → helm tabs (`role="tab"`); identity → helm avatar + badge; cards; location `hlmSelect`s with labels; contact `hlmInput`; detect/save → `hlmBtn` + spinner; notices for detect results; "Saved" → toast. Contributions: level card + helm progress, stat tiles, badge cards, list cards, followed issues **paged**, opt-in → helm checkbox (failure → toast), leaderboard → `ui-data-table`. |
| **Notifications** `/notifications` | Narrow page + header ("Mark all read" action); push opt-in → notice with a button; rows → dense list cards (`highlight` + "New" badge for unread); **server-paged** (`?page=&size=`, offset/limit, `hasMore` = a full page); empty / error → `ui-async`. |
| **Not found** | Empty state with a real `<h1>` and two button actions. |
| **Embed** `/embed/*` | Attribution → helm outline badge; token spacing/shadow. |

Translations: 40 new Tamil entries (incl. open-data copy that had none on main
and two civic-module blurbs that showed English in Tamil mode).

Shared components touched: `ui/list-card` (`highlight`), `ui/empty-state`
(`titleLevel`), `water-map` (translated aria-label, tooltip on ds tokens).
Not touched: `app-org-tree`, `app-department-workforce`, `app-svg-donut`,
`app-reputation-badge`, `app-privacy-controls`, `app-blocked-accounts`,
`app-issue-status-badge`, `ui-combobox`, admin login (`shared/auth-form.css`).

## Bugs fixed

- **Legal pages had no styles at all** on main: their CSS lived in
  `styles.css` (a5613cbf) and was later dropped; nothing replaced it, so
  `/privacy`, `/terms`, `/disclaimer` rendered as unstyled HTML.
- **Makkal Arangam dropped the chosen department** — the picker was bound but
  never sent with `createProposal` (the API takes `departmentSlug`).
- `/energy` "Leadership & officers" linked to `/government/departments/energy`
  (404) → `/departments/energy`.
- `/energy` substation capacity (MVA) was labelled "GW" → "GVA"; the grid
  "as of" date printed a raw ISO timestamp.
- Missing / doubled `<h1>`: `/login` and `/makkal-arangam` had none, not-found
  had none, `/contributions` had two (profile + embedded contributions).
- `/feedback` nested a `<main>` inside the shell's `<main>`.
- `/notifications` at 390 px in Tamil overflowed by 114 px.
- `/workforce` stat labels and several login error messages were untranslated.

## Bundle size (production build, vs main 8b650fb7)

| | main | branch | |
|---|---|---|---|
| Initial JS+CSS (est. transfer) | 268.54 kB | 270.00 kB | **+1.46 kB** — all `translations.ts` (the Tamil dictionary is in the initial chunk; +9.6 kB raw of new entries). No component code moved into the initial bundle. |
| `styles.css` | 174,276 B | 174,038 B | −238 B |
| `/welcome` prerender (gzip -9) | 18,410 B | 18,406 B | unchanged (raw identical) |
| `/about` prerender (gzip -9) | 11,002 B | 12,433 B | +1.4 kB (helm classes + inlined notice/card styles) |
| `/privacy` · `/terms` · `/disclaimer` (gzip -9) | 15.7 · 13.1 · 12.2 kB | 18.3 · 15.7 · 14.8 kB | +2.6 kB each — these had **no** styles before |
| `/open-data` prerender (gzip -9) | 10,957 B | 13,523 B | +2.5 kB |

Lazy page chunks (gzip -9): explore +0.0, roads +0.2, water +0.4, waterbody
+0.1, workforce +0.6, energy −0.2, substation −0.1, open-data −0.0, about
+0.0, legal +0.1 each, login +0.2, feedback −0.2, Makkal Arangam +1.3 (paging,
toasts, two lists), profile +1.2 (helm tabs/avatar, contributions data table),
notifications +0.2, not-found +0.2, embed −0.1 kB.

## Screenshots

Production build served statically (prerendered HTML, else
`index.csr.html`), `/api` GETs proxied to nammatn.in and replayed from one
disk cache for before and after; **every non-GET answered locally** (nothing
written to production). Signed-in pages use a harness-only `/auth/me` stub (a
citizen with stub reputation, notifications, feedback history). Headless
Chrome over CDP, `prefers-reduced-motion`, clock frozen at
2026-11-15T14:00Z, 390 via `Emulation.setDeviceMetricsOverride`. Full page,
1440 capped at 3,200 px, 390 at 5,000 px. Committed: 1440 light EN, 1440 dark
EN, 1440 light தமிழ், 390 light EN, 390 light தமிழ் (`before/` = main,
`after/` = this branch) — e.g. `after/privacy-1440-light-en.webp`.

Pages: `explore`, `roads`, `water`, `water-detail` (`/water-resources/19`),
`workforce`, `workforce-dept` (`?dept=revenue-disaster-management`),
`energy`, `substation` (`/energy/substations/572`), `open-data`, `about`,
`privacy`, `terms`, `disclaimer`, `login`, `feedback` (flag on, signed in),
`makkal-arangam`, `profile`, `contributions`, `notifications`, `not-found`,
`embed` (`/embed/accountability`).

The full matrix — **176 captures** (22 page states × 1440/390 × EN/தமிழ் ×
light/dark) — was checked: **no horizontal overflow at any width and exactly
one `<h1>` on every page**, no console errors. On main the same pass finds
overflow on `/notifications` (390 தமிழ், 114 px) and 0 or 2 `<h1>`s on
login, Makkal Arangam, contributions and not-found.

## Interactive flows

**67/67 pass** ([flows.json](flows/flows.json)) on the production build:

- **Explore:** one `<h1>`, tiles render, tile navigates.
- **Roads:** class chip → `?class=`, clicking it again → All; sort by
  district; scorecard paged.
- **Water:** district select → `?district=`; Tanks chip → `?type=tank`; pager
  Next → `?page=2`, Back → page 1; open-issues toggle → `?open=1`.
  water
- **Workforce:** combobox pick → `?dept=`; department sections render; Clear;
  deep link. department
- **Energy:** fixed leadership link; stations table paged + sorted; GVA.
- **Legal:** styled document; tab → `/terms` with `aria-current`; callouts are
  notices.
- **Feedback:** rating and category radios; empty-message validation; submit
  answered by the harness (not prod) → receipt; history paged 10 + 3.
  receipt
- **Makkal Arangam:** post an idea with a department (answered locally) →
  appears on top + success toast. posted
- **Profile:** one `<h1>`; Contributions tab (6 tiles, still one `<h1>`);
  opt-in write fails → error toast; back to Profile.
  contributions
- **Notifications:** 20 rows, 3 highlighted unread; Next → `?page=2` (7 rows);
  Back; Mark all read clears highlights.
- **Login / not-found / open data / about (தமிழ்):** `<h1>`, staff link,
  noindex, 9 download links, canonical, sole-developer name kept, no company affiliation.

## Checks

`npm test` (37 files, 178 tests; +4 in `ui/patterns-step3c.spec.ts`),
`npm run build`, `npm run ui:lint` (baseline lowered),
`npm run tokens:check`, `npm run api:check`, `node --test
scripts/ui-lint/ui-lint.test.mjs` — all pass. SEO: titles, descriptions,
canonicals and the prerendered pages unchanged in kind (MetaService /
`page-meta.ts` untouched).

## Known leftovers (not caused by this step)

- Makkal Arangam has no ideas or consultations on prod, so its list states
  were exercised with the harness (post flow) only.
- In the headless flow, ArrowDown + Enter in the `/workforce` department
  combobox did not pick an option (clicking one does); not investigated —
  `ui-combobox` is shared and unchanged here.
- Water map + river overlay colours are read once (no re-tint on theme
  switch); the TN boundary canvas stays light in dark mode (as on main).
- `/profile` "Contributions" tab is in-page state (only `/contributions` deep
  links to it), as before.
- The notification bell's dropdown and `/notifications` share one `items`
  signal, so opening the bell on page 2 shows that page (pre-existing).
- The Tamil dictionary ships in the initial bundle; lazy-loading it would
  cut ~100 kB raw from first load for English readers (follow-up).
