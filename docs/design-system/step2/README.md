# Design system — Step 2: /issues, issue detail and report onto spartan/ui

Branch `ui/ds-step2-issues` (base `main` fe9910ed, step 1 = PR #198). Step 1
encoded the /issues look into tokens + helm recipes; this step migrates the
reference pages themselves to prove spartan reproduces that look.

**Scope:** `src/app/pages/issues/*` — `issues-list`, `issues-map`,
`issue-detail`, `report-issue`, `service-status`. **ui-lint for all five: 157 → 0**
(raw buttons/selects/inputs/textareas, hex, inline `style=`); the baseline
entries are removed.

## What the pages use now

| Was (hand-rolled) | Now |
|---|---|
| `.page-head` + Tamil tagline | `ui-page-header` |
| `.platform-note`, `.anon-note`, routing disclosures, /report banners | `ui-notice` (civic / muted / warn / brand / resolved / critical; `boxed`) |
| KPI `<button class="kpi">` tiles + skeleton tiles | `ui-stat-tile selectable controlled` (+ `loading`) |
| category `<button class="cat-chip">` rail | `ui-filter-chips controlled` (helm toggle-group) |
| applied-filter `.afc` chips + × buttons | `ui-filter-tag` (new) |
| issue `<a class="card">` rows | `ui-list-card` (+ `asideWide` for the verify panel) |
| `.pager` « ‹ Page n / m › » + per-page | `ui-pager` (new, helm pagination) |
| "Loading issues…" text / dashed empty box | `ui-async` (skeleton cards / empty) |
| List \| Map switch, map basemap/boundary/shade switches | helm toggle-group, new `segment` variant |
| map on/off layer buttons, hotspot rows | helm toggle (`aria-pressed`) |
| Layers / Legend / vote / photo / reassign / link buttons | `hlmBtn` (variants default/secondary/outline/ghost/link) |
| raw `<input>` / `<select>` / `<textarea>` / checkbox | `hlmInput` / `hlmSelect` / `hlmTextarea` / `hlm-checkbox` |
| status / severity / tag spans | `hlmBadge` (incl. status-tone variants) |
| muted panels (verify, route, updates, escalation, success…) | `hlmCard` |
| `svg.animate-spin` loaders | `hlm-spinner` |
| inline "Permanently delete #id?" confirm (admin) | `ConfirmService.ask({ destructive: true })` |
| Leaflet popup/marker HTML strings with `style=""` + raw `<button>` | DOM builders (CSSOM colours) + helm `buttonVariants` |
| party colours as 16 hex literals | `--party-*` tokens in `maps-design-tokens.css` (external data colours) |

Shared components: none of the portal-shared ones were touched
(`shared/issue-queue`, `duplicate-suggestions`, `issue-status-badge`,
`follow/share/report-content` buttons, `issue-x-tracker` — step 4).

## Pattern / token changes (and the /design-system demo)

- **`ui-stat-tile`**: `controlled` + `(press)` (the tile never flips itself —
  clicking the active "Total" keeps it on, clicking an active filter clears it),
  `fix` tone (`--earth-plum`), `icon`; padding .5rem (was .45 — the real /issues
  value); selected-label colour mixed toward `--text-primary` for AA on the wash.
- **`ui-filter-chips`**: `controlled` + `(picked)`; count badge without border.
- **`ui-list-card`**: `asideWide`; badges and the trailing note share one wrapping
  row; an informational aside clicks through to the card link; inherited
  line-height 1.5 (as on /issues).
- **`ui-notice`**: `boxed`, tones `brand` / `resolved`, `--nt-pad|gap|size|lh|bg|border`
  hooks; links not underlined (the /issues look); no `text-balance` reflow.
- **New** `ui-filter-tag`, `ui-pager`; helm toggle variant **`segment`**.
- **Tokens** (`tokens.json` `scale.type`): new `headline` (1.5rem/700) for detail/form
  titles; leadings corrected to what /issues actually renders (page-title,
  label, meta, tagline, micro → 1.5; body → 1.4). Step 1 had tighter leadings,
  which shifted the board by 1–3px per row.
- **Fix:** helm pagination's own `aria-label` input overrode `[attr.aria-label]`
  (it read "pagination"); `ui-data-table` and `ui-pager` now bind `[aria-label]`.
- `/design-system` demos updated (controlled tiles/chips, boxed notices,
  `asideWide`, filter tags, segment toggle, pager) — [screenshots](design-system/).

## Screenshots + pixel diff

Same harness as step 1: production build served statically (prerendered HTML,
else `index.csr.html`), `/api` replayed from one recorded cache, headless
Chrome, `prefers-reduced-motion`, clock frozen at 2026-11-15T14:00Z so "9h ago"
can't tick. **Before** = `main` fe9910ed, **after** = this branch.
pixelmatch (threshold 0.1) on PNG, over the overlapping area when heights
differ; committed files are WebP. Numbers: [pixel-diff.json](pixel-diff.json).

| Screen | px | light EN | light தமிழ் | dark EN | dark தமிழ் | |
|---|---|---|---|---|---|---|
| /issues | 1440 | 1.39% | 0.89% | 0.68% | 1.05% | before |
| /issues | 390 | 4.52% (h +4px) | 5.12% (h -16px) | 6.58% (h +4px) | 7.25% (h -16px) | before |
| /issues map (Layers + legend open; 390 = Map view) | 1440 | 0.85% | 1.37% | 0.96% | 1.53% | before |
| /issues map (Layers + legend open; 390 = Map view) | 390 | 1.25% | 2.82% | 1.32% | 2.83% | before |
| /issues/135 | 1440 | 1.50% (h -1px) | 2.92% (h -1px) | 1.85% (h -1px) | 3.32% (h -1px) | before |
| /issues/135 | 390 | 3.10% (h +1px) | 10.14% (h -17px) | 3.44% (h +1px) | 11.88% (h -17px) | before |
| /report | 1440 | 2.32% (h -6px) | 3.48% (h -9px) | 3.96% (h -6px) | 4.90% (h -9px) | before |
| /report | 390 | 5.81% (h -32px) | 8.11% (h -40px) | 9.28% (h -32px) | 10.95% (h -40px) | before |

How to read them: desktop /issues and the map are ≤1.5% (glyph anti-aliasing,
the selected-tile label colour, sub-pixel row heights). The 390px and Tamil
numbers are larger because a 0.3–1px change early in a long full-page
capture shifts everything below it, and because font snaps re-wrap Tamil
lines — see the crops.

## Normalisation differences (snapping to the token scale)

| Where | Change | Crop (before \| after) |
|---|---|---|
| /issues header, tiles, chips | none visible; the hairline/notice/tile rows land within 0.5px | header-kpis-chips |
| /issues card | category pill 0.74→0.75rem; "1–25 of 112" 0.80→0.78rem; severity label mixes toward `--stone-950` instead of `#000` | card-badges-meta |
| issue detail head | title 1.5rem now `text-ds-headline` (same size); radii 0.6/0.65/0.85/1rem → ds-md/ds-lg | detail-head |
| issue detail gates | gate titles 0.92→0.86rem, location 0.9→0.86rem — re-wraps long Tamil labels (detail-390-ta −17px) | gate-title-tamil |
| /report head + banners | h1 1.6→1.5rem; banners are `ui-notice boxed` (same colours/padding) | report-head-banners |
| /report category tiles | label 0.80→0.78rem — some two-line labels fit on one line at 390px (−32px page) | report-tiles-actions |
| /report selects | native OS caret → the helm `hlmSelect` caret (same box) | report-select-submit |
| map legend | group label 0.64→0.72rem, rows 0.74→0.75rem, swatch radius 5px→0.6×ds-sm | map-legend |
| map Layers panel | segment buttons 0.74→0.75rem; pills unchanged | map-layers |

Not visible in the captures (state-dependent): loading is a skeleton instead of
"Loading issues…"; the empty list uses the `ui-async` box (adds an inbox icon);
the hlm checkbox replaces native checkboxes ("My reports", report visibility /
yes-no fields); the admin delete confirm is the alert-dialog.

## Interactive flows (headless Chrome, production build)

[flows.json](flows/flows.json) — **20/20 pass**: category chip filter + click-again
→ All; KPI tile filter + click-again → Total; district select; hotspot toggle;
debounced search → Clear all → remove the search tag; pager next/prev/last
(`aria-label` "Pagination") and per-page 50; map Layers panel (boundary layer,
labels toggle); open an issue from its card; detail mini-map + verification +
sign-in prompts; mobile List|Map toggle; /report category → attribute fields →
title → extra details → district→taluk → map picker → constituency (submit
enabled, **not submitted**) → photo button + anonymous banner → women-safety
helpline banner. Step screenshots in [flows/](flows/).

Unchanged pre-existing behaviour noted while testing: "Clear all" keeps the
search text (as on main), and after a filter is toggled off the » jump hides
until reload (`authoritativeTotal` is a `computed` over plain fields) —
identical on main.

## Cost

Global stylesheet 170.3 → 171.6 kB raw (22.9 → 23.2 kB transfer). Lazy chunks:
issue-detail 136.3 → 138.4 kB, report-issue 77.5 → 80.2 kB; the /design-system
chunk shrank (patterns now shared). Main bundle unchanged. All component styles
are under the 28 kB warning budget.
