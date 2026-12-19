# Design system — Step 4a: the staff portals onto spartan/ui

Branch `ui/ds-step4a-portals` (base `main` 8c40d130 = step 3c, PR #203). The
staff side — apart from admin (step 4b) — now uses the helm components and the
`src/app/ui` patterns, in the /issues look. Role gating, fail-closed scope
logic, API calls and payloads are unchanged.

**ui-lint:** every file in scope is at **0** (in-scope counts 551 → 0;
whole-app baseline **1,070 → 519**). All 11 native `confirm()` / `alert()` /
`prompt()` calls in scope are gone.

## New / changed patterns (on `/design-system`)

| Where | What |
|---|---|
| `PromptService` + `ui-prompt-dialog` (new) | The in-app `window.prompt()`: a helm dialog with one labelled `hlmInput`, Enter submits, Escape/✕/backdrop cancel, Save disabled while empty. `await prompt.ask({ title, label })` → trimmed text or `null`. Rendered once by `ui-feedback-outlet` (deferred, so not in the initial bundle). |
| `ui-panel` (new) | A titled dashboard section on helm card: card-title heading (level 2/3/4, labels the section), optional count, description and right-aligned `[actions]`; `plain` drops the card chrome for a section that holds a `ui-data-table` or list cards. Replaces ~40 per-page `.xx-card h2` blocks. |
| `app-portal-shell` | Scope chips → helm badges; header controls → `hlmBtn` (outline / icon); secondary nav → helm link-tabs (`hlmTabsNav`, `aria-current`); the brand title is the portal's one `<h1>` (`brandHeading`, off for the public constituency portal, whose pages own their `<h1>`). Token radii/type; crimson (Police/Energy) header keeps its overlay tokens. |
| `app-severity-badge` (new, shared/issues) | The /issues severity badge (outline + severity token) for every staff queue/table instead of per-table `.sev-*` CSS. |
| `app-svg-donut` | Legend is HTML beside the ring and **stacks under it in narrow containers** (container query) — the canvas legend overlapped the ring at 390 px. Hex fallbacks removed from all three charts. |

## Per portal

| Area | What changed |
|---|---|
| **Portal shell** (all 5 portals) | See above. Health/Energy dropped `contentFlush`; every portal page now sits in the shell's padded column on `ui-page`. |
| **Department Portal** | Every tab: `ui-page-header` (`<h2>`), `ui-stat-tile` KPIs, `ui-panel` sections. Triage table, cadre matrix, eligibility registry, financial roll-up, water/mineral registries, monsoon assets and staff list → sortable **paged** `ui-data-table`s; status filter → `ui-filter-chips`. Organisation editor, water/mineral add-edit-storage-status forms → helm **dialogs** (were inline table rows). My workforce / my financials editable grids → helm table. Revoke / delete post / delete cadre line → `ConfirmService`; "Saved" flashes → toasts. |
| **Shared issue queue** (Department, Energy, Police, enforcement) | Page header; saved views → filter chips + **"Save current view" via `PromptService`** (was `window.prompt`); labelled `hlmSelect` filters; `ui-list-card` rows with helm checkboxes; load-more → **`ui-pager`** (offset/limit); bulk bar on `hlmInput`/`hlmBtn`; bulk/export results → toasts. |
| **Insights / Map** (shared `portal-insights`, `portal-geo`) | KPI tiles, panels, both insight tables → paged data tables; map layers → helm toggle + badges; district metric → filter chips; hotspots → data table; Retry. |
| **Health portal** | Home (3 tiers) on tiles/panels/badges, monitor table → data table; Hospitals list (2,621 rows rendered at once) → **URL-paged** list cards (`?q=&type=&district=&sort=&attention=&page=`), edit panel → dialog, delete → `ConfirmService`; People: hand-rolled toast stack + confirm modal → `ToastService`/`ConfirmService`, tabs → helm tabs, managers list → paged table; Issues (2,099 → 749 lines): master–detail on list rows, filter chips, filter tags, `ui-pager`, helm checkbox/textarea, reply → toast. |
| **Police portal** | Home on tiles/panels, wing/district tables → data tables; People: form on helm fields, list → paged table, `confirm()`/`alert()` → `ConfirmService`/toasts; Crime insights: helm tabs, tiles, panels, notices, responsiveness → data table. |
| **Energy portal** | Home, Generation, Substations on tiles/panels/data tables; add/edit → dialogs; delete → `ConfirmService`. |
| **Finance portal** | FY picker → `hlmSelect`; home on tiles + list cards; the five editors share `finance-portal-shared.css` (token layout only) over `hlmTable`/`hlmInput`/`hlmBtn`; departments grid **paged**; schemes → paged data table, overlay form → dialog, inline delete → `ConfirmService`; trends add-year modal → dialog, inline delete → `ConfirmService`; 12 hand-made spinners → `hlm-spinner`; **91 hex literals → 0**. |
| **Natural Resources** `/natural-resources`, asset detail | Public pages, `<h1>`: /water-resources pattern — kind chips, **selectable stat tiles** for status, paged list cards, panels; detail on badges/notices/tiles. |
| **MLA command centre / Representative** | Link-tabs, tiles, panels; inbox → paged data table; map layer → filter chips; rep queue → list cards + pager. |
| **CM dashboard** `/insights/cm` | Had no `<h1>` → header, tiles, list cards, token badges (3 hex pairs removed). |
| **Hospital workspace** (`/hospitals/:id/manage`, health portal) | Helm tabs, panels, checkboxes, inputs; manager revoke → `ConfirmService` (was instant); `<h2>` inside the portal, `<h1>` standalone. |
| **Portal directory** `/portal` | Header + list-card grid. |
| **Shared** | org tree (helm buttons/badges, token sizes), officer picker (hand-rolled modal → dialog, paged list), privacy controls (inline confirm → `ConfirmService`), duplicate suggestions (`window.confirm` → `ConfirmService`), scope switcher (helm buttons, tokens). |

## Bugs fixed

- **Department portal pages had two `<h1>`s or none** inside the shell; every portal page now has exactly one (the shell's).
- **Health hospitals rendered all 2,621 rows at once** (no paging); Department/Finance/Police tables were unpaged too.
- **Donut legend overlapped the ring at 390 px.**
- **Initial bundle carried the whole portal shell**: the police portal route was the only eagerly imported portal shell — now lazy like the others.
- Health issue detail printed the category's icon *name* ("heart-pulse") as text.
- `hospital-manage` used undefined tokens (`--border`, `--surface`, `--status-red-fg`) with hex fallbacks — borders/backgrounds silently fell back.
- Hospital manager revoke had no confirmation.
- Portal shell chips used `track c.label` → NG0955 duplicate-key warnings when two assignments share a label.
- `meta.service.spec` was order-dependent (a `<title>` left in the shared jsdom head by another spec) — now starts from a clean head.
- 82 untranslated strings in these pages got Tamil entries (incl. pre-existing gaps in Finance state-position / quarterly).

## Dead code removed (verified unreferenced)

`pages/department/department-hub.component.ts` (no route, no selector use),
`shared/filter-toolbar`, `shared/stats/stat-tile` (all users moved to
`ui-stat-tile`), and the orphan `hospital-manage.component.html` / `.css` (the
component has an inline template).

## Bundle (production build, vs main 8c40d130)

| | main | branch | |
|---|---|---|---|
| Initial (raw / est. transfer) | 1.46 MB / 269.99 kB | 1.44 MB / 265.75 kB | **−4.2 kB transfer** (police shell now lazy; +~10 kB of Tamil strings) |
| All JS (raw / gzip -9) | 5,874,437 / 1,504,012 B | 5,760,828 / 1,483,104 B | −113 kB raw / −21 kB gzip |
| CSS (all) | 174,038 B | 173,838 B | −200 B |

## Verification

Local stack: PostGIS 16 in Docker + the Go API (`ADDR=:18080`) seeded by
`cmd/seed`, `ng serve` proxied to it; the local admin was given the staff roles
plus police-state / HR-management / Natural-Resources / Public-Works / MLA
assignments, and 42 synthetic issues were inserted — **local DB only, nothing
touched production**. Headless Chrome over CDP, 390 via
`Emulation.setDeviceMetricsOverride`; the shell scrolls internally, so captures
grow the viewport to the content height.

- **Matrix:** 21 views × 1440/390 × EN/தமிழ் × light/dark = 168 captures — every
  capture has exactly one `<h1>`, **no horizontal overflow**, no console errors.
  First pass over all 43 portal views at 1440: same result. The pass caught
  two 390 px issues, both fixed and re-captured: Health People overflowed by
  88 px in Tamil (tab list now scrolls) and the shell header clipped Sign out
  (brand text is screen-reader-only under 440 px). Committed: `after/*.webp` —
  14 key views × (1440 light EN, 1440 dark EN, 1440 light தமிழ், 390 light EN,
  390 light தமிழ்) = 70 captures, all one `<h1>`, no overflow.
- **Flows** (`flows/`): save-view prompt → toast + new chip; revoke confirm
  (alert-dialog); add-water-asset dialog; delete-trend-year confirm; hospital
  edit dialog; health People tabs; finance departments pager; status filter
  chip; donut at 390.
- `npm run build` (prod), `npm test` (39 files, 185 tests; +6 in
  `ui/patterns-step4a.spec.ts`, 8/8 stable runs), `npm run ui:lint` (baseline
  lowered), `npm run tokens:check`, `npm run api:check`, ui-lint self-test.

## Follow-ups

- Scope switcher still positions its own menu; swap for a helm popover/dropdown.
- Portal bell popover is still a positioned panel (shared with the citizen shell).
- Finance editable grids use helm table directives directly; a shared editable-grid pattern could replace the per-page row markup.
- MLA command centre needs a constituency-portal host; it was checked by build/lint/unit only, not screenshotted.
- `/tamil-nadu/map` (dashboard + jurisdiction map) and the constituency-portal pages are public and were left for a later step.
