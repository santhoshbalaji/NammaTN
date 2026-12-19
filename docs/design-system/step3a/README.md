# Design system — Step 3a: Government hub, police, districts and hospitals onto spartan/ui

Branch `ui/ds-step3a-public` (base `main` 071c39df = step 2, PR #199). Unlike
step 2 (pixel parity), these pages **intentionally change** to the /issues
look: the owner chose spartan/ui as the one design system and the /issues
board as the target. Content, information, links and behaviour are kept.

**ui-lint:** every file in scope is at **0** and leaves the baseline
(−93 counts across 15 files, incl. the removed dead component). The only leftovers under these folders are
`hospitals/hospital-manage.*` — a staff page (step 4).

## Owner decisions applied

- **Editorial heroes → `ui-page-header`** (title 1.25rem/700, Tamil tagline,
  optional lead, actions right). It now renders a real `<h1>` (was
  `role="heading"`); pages inside a hub use `level=2` under the hub's `<h1>`.
- **Long lists are paged like /issues** with page / size / search / filters in
  the URL (`urlListState`), and **filtering always runs over the whole
  dataset** before the slice: hospitals (3,436), police stations (1,602),
  IAS·IPS·IFS officers (343), assembly constituencies (234). No backend or
  OpenAPI change was needed — every list is one existing public call.

## Pattern / helm changes (all on `/design-system`)

| Where | Change |
|---|---|
| `ui/list-query.ts` (new) | `urlListState()` — page, page size, filters in the query string; defaults dropped from the URL (clean, canonical — `page`/`q`/`size` are not canonical params); filter changes reset to page 1; page/filter changes push history, search typing replaces it after the first keystroke. `pageSlice()` (clamped slice + 1-based range), `matchesQuery()`. 13 unit tests incl. Back/Forward. |
| helm tabs | `hlmTabsNav` + `hlmTabsLink`: router-link tabs on the trigger recipe (brain triggers are `<button role=tab>` for in-page panels; hub tabs stay crawlable links with `aria-current="page"`). |
| `ui-page-header` | real `<h1>/<h2>/<h3>`; `description` lead; `[meta]` slot. |
| `ui-stat-tile` | `wrap` (labels wrap in fixed grids, content top-aligned), `hint` (caption under the label), `href` + `ariaLabel` (linked helpline tiles). |
| `ui-list-card` | fills its host height (grid rows line up); `dense`. |
| Hub shell (Government · Tamil Nadu) | `ui-page-header` + `hlmTabsNav`; one scrolling tab row at 390px. |

## Per page

| Page | What changed |
|---|---|
| **Hub shell** `/government/*`, `/tamil-nadu/*` | 1.7rem editorial head + rounded-top bespoke tabs → standard header (eyebrow, title, Tamil tagline, lead) + helm line tabs (crimson text + bar). |
| **Departments** `/government/departments` | KPI tiles → `ui-stat-tile` (icon); search → `hlmInput`; category buttons → `ui-filter-chips` with counts (selected = light-red control state, not a solid fill); `?q=&category=` in the URL; rows on helm card + helm avatar + `hlmBadge`; `ui-async`. |
| **Department detail** `/departments/:slug` | Helm breadcrumb; head card → `ui-page-header` (+ category/HQ/website/dashboard meta row, Report action); sections on helm card; notices → `ui-notice`; commitment status → badge tones + helm progress; admin editors → `hlmInput`/`hlmSelect`/`hlmTextarea` with tied labels; **3 native `confirm()` → `ConfirmService.ask({ destructive, confirmLabel: 'Delete' })`**; avatar initials skip "Tmt."/post-nominals. |
| **Ministers** `/government/ministers` + **minister record** | Editorial hero → header + `ui-notice` + stat-tile row; All / With reports / Mapping pending → `ui-filter-chips`; `?q=&filter=` in the URL; directory → `ui-list-card` grid (photo or initials); record → avatar, card panels, a shared six-KPI `public-record-metrics` row. |
| **Assemblies** `/assemblies` + **assembly record**, **department record** `/departments/:slug/dashboard` | Same family as the minister pages (they share the hero/tile/card CSS) — migrated together. Assemblies **paged** (24/page, URL). MLA card moved into the assembly header. |
| **IAS · IPS · IFS officers** `/government/officers` | **Paged** (24/page) with service chip + search in the URL; cards → `ui-list-card`; add/edit modal → `ui-dialog` + helm inputs; delete → `ConfirmService` (destructive); messages → `ToastService`; 5 static `style=` removed. |
| **Police** `/government/police` | Pink brand-soft "Find your police station" panel (big crimson surface) → neutral card; **state-leadership phones**: every number is its own nowrap `tel:` link (was "949818 / 1015" breaking mid-number); offices → dense `ui-list-card` grid; wings → cards + badges. |
| **Police stations** `/police/stations` | Breadcrumb + header ("Near me" action); type chips with counts; new district select; filter tags + Clear all; **paged** with `q`/`districtId`/`type`/`page`/`size` in the URL (existing `?districtId`/`?q` deep links still work). Now loads the **full 1,602 stations** (`limit=2000`, the API max) — before, the list asked for 300 and the API default is 500, so search missed stations. |
| **Station / office detail** | Narrow `ui-page` + breadcrumb + header; full-width crimson Report block → header `hlmBtn`; grey box → `ui-notice` (warn for Zero-FIR); helplines → linked stat tiles; office KPIs → stat tiles; Retry on errors. |
| **Districts** `/tamil-nadu/districts` | Pink-gradient hero removed (its text becomes a short intro under the hub header); the two stat-tile styles → one `ui-stat-tile`; sector chips → `ui-filter-chips`; `?q=&sector=` in the URL; cards on helm card (whole card clickable, one tab stop). |
| **District detail** `/districts/:slug` | Gradient hero → breadcrumb + `ui-page-header` (Tamil `nameLocal` as the tagline, unchanged rule: only when it is Tamil script); demographic/issue/office tiles → `ui-stat-tile wrap`; MLAs/MPs → helm avatar; notes → `ui-notice`; reports → `ui-list-card`; 3 hex + 3 `style=` removed. Live-contacts and the mini-map untouched (map sits in a token frame). |
| **Hospitals** `/hospitals` | `<h2>` title → **`<h1>`** via `ui-page-header`; **header overlap fixed** (the source note is a `ui-notice` in normal flow, then the stat row); stat tiles; type chips with live counts; new district select; filter tags; **paged** 24/48/96 (was all 3,436 cards at once) with `type`/`district`/`q`/`page`/`size` in the URL; cards → `ui-list-card` grid (3 / 1 columns — each card is short, so one column wasted the width). 4 hex removed. |
| **Hospital detail** `/hospitals/:id` | Breadcrumb + header (fixes the 0.95rem title leak); Overview / Facilities / Staff → helm tabs; stats → tiles; error/empty → `ui-async` (was a bare red box); nowrap phones. |

Also in this branch (own commits):

- **/issues "Clear all" also clears the search text** (and cancels a pending debounced search).
- **/issues » last-page button no longer disappears** after a filter is toggled off: `authoritativeTotal` returned before reading any signal once a filter was set, so the computed lost its dependencies; a `filterRev` signal now drives it, `lastPage` and `stats`.
- Removed the unrouted `pages/government/government.component.*` (dead since #162).

Shared components: only the hub shell (`shared/hub-shell`, used by the two
public hubs) was changed. `shared/live-contacts` is untouched (pages restyle
its links from outside, e.g. nowrap phones). `shared/org-tree`,
`shared/filter-toolbar` and `shared/issues/*` are untouched (step 4); the
pages that used `FilterToolbarComponent` now compose the patterns instead.

## Screenshots

Production build served statically, `/api` replayed from one recorded cache,
headless Chrome, `prefers-reduced-motion`, clock frozen. **Before** = `main`
071c39df, **after** = this branch. Full-page captures (1440 capped at 3,200px,
390 at 5,000px; 390 via CDP `Emulation.setDeviceMetricsOverride`). These pages
change on purpose, so there is no pixel-diff gate.

| Page | 1440 light EN | 1440 light தமிழ் | 1440 dark EN | 390 EN | 390 தமிழ் |
|---|---|---|---|---|---|
| `/government/departments` | before · after | before · after | before · after | before · after | before · after |
| `/departments/finance` | before · after | before · after | before · after | before · after | before · after |
| `/government/ministers` | before · after | before · after | before · after | before · after | before · after |
| `/government/ministers/c-joseph-vijay` | before · after | before · after | before · after | before · after | before · after |
| `/assemblies` | before · after | before · after | before · after | before · after | before · after |
| `/assemblies/alandur` | before · after | before · after | before · after | before · after | before · after |
| `/departments/finance/dashboard` | before · after | before · after | before · after | before · after | before · after |
| `/government/officers` | before · after | before · after | before · after | before · after | before · after |
| `/government/police` | before · after | before · after | before · after | before · after | before · after |
| `/police/stations` | before · after | before · after | before · after | before · after | before · after |
| `/police/stations/1` | before · after | before · after | before · after | before · after | before · after |
| `/police/offices/7` | before · after | before · after | before · after | before · after | before · after |
| `/tamil-nadu/districts` | before · after | before · after | before · after | before · after | before · after |
| `/districts/ariyalur` | before · after | before · after | before · after | before · after | before · after |
| `/hospitals` | before · after | before · after | before · after | before · after | before · after |
| `/hospitals/174` | before · after | before · after | before · after | before · after | before · after |

`/design-system` after: 1440 light EN · 1440 light தமிழ் · 1440 dark EN · 1440 dark தமிழ் · 390 EN · 390 தமிழ்.

## Interactive flows (headless Chrome, production build)

[flows/flows.json](flows/flows.json) — **25/25 pass**:
/issues Clear all empties the search; /issues » returns after a category is
toggled off; /hospitals one `<h1>`, `1–24 of 3,436`, Next → `?page=2`, » → 144,
‹ Prev, Back/Back/Forward, type chip (whole dataset, page reset), search in the
URL, open a hospital and Back keeps the filters; /police/stations full 1,602,
Next/»/Back, search + type chip, open a station; officers Next/»/Back/Forward,
service chip + search; assemblies `?page=4` deep link, search → open → Back;
departments search + category → open; districts search → Back/Forward → open
Madurai (Tamil name present); every `tel:` link on /government/police on one
line at 1440 and 390; **department detail confirm dialogs (delete promise,
achievement, post) → Cancel: dialog closes and no write request is sent**
(admin controls rendered with a harness-only `/auth/me` stub; the Network log
shows only the visit-counter POST). Step screenshots in [flows/](flows/), e.g.
confirm dialog,
/police phones at 390,
/hospitals filtered.

## Checks

`npm test` (146), `npm run build`, `npm run tokens:check`, `npm run api:check`,
`npm run ui:lint`, `npm audit --omit=dev` (0 vulnerabilities) — all pass.
SEO: titles/descriptions still come from MetaService; canonical drops
`page`/`q`/`size` and keeps `type`/`district`/`lang`; `?lang=ta` and hreflang
unchanged — checked on `/hospitals?type=PHC&page=3&q=salem&lang=ta`
(canonical `…/hospitals?lang=ta&type=PHC`, en/ta/x-default alternates) and
`/government/officers?page=2` (canonical `…/government/officers`).
