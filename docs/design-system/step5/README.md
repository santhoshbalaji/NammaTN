# Design system — Step 5 (final): strict lint, last widgets, legacy CSS

Branch `ui/ds-step5-cleanup` (base `main` 40dbb58b). The last step of the
spartan/ui migration: every feature file is on helm / `src/app/ui`, the lint
is strict, and CSS nothing uses is gone.

## 1. ui:lint 33 → 0, strict

| Area | Was | How |
|---|---|---|
| `layout/shell.component.html` | 9 raw buttons | `uiBtn` (below); bell → deferred `app-notification-bell` |
| `shared/onboarding/welcome-chooser` | 4 | `ui-dialog` + `hlmBtn`, deferred from `app.ts` |
| `shared/issues/*` | 13 | duplicate prompt + X tracker → `hlmBtn`; status badge `#000` → `--stone-950` |
| `shared/notifications/notification-panel` | 2 | `hlmBtn` (panel now only loads inside the deferred bell) |
| `shared/location/map-picker` | 2 hex | mask + outline read `--stone-950` / `--brand` at draw time |
| `shared/theme/theme-toggle` | 1 | `uiBtn` outline icon |
| `core/departments`, `core/progress` | 1 + 1 | `style=""` inside comments (false positives) reworded |

`scripts/ui-lint/baseline.json` is deleted. Any violation fails; `--update` /
`--init` refuse. Still in the ci.yml frontend job (step renamed "strict").

### The initial-bundle question, measured

Adding `hlmBtn` to one shell button: initial **266.26 → 287.78 kB** (est.
transfer, +21.5 kB) and the 1.5 MB budget fails — `hlmBtn` resolves classes
through `classes()` → tailwind-merge (+ cva, clsx), none of which was in the
initial bundle. So the claim held.

Cheaper compliant approach: **`uiBtn`** (`src/app/ui/ui-btn.directive.ts`).
The helm variant/size class strings moved to
`helm/button/src/lib/hlm-button.variants.ts` (no imports); helm's `cva`
recipe and `uiBtn` both read them, and a spec asserts the two render identical
classes for all 6 × 8 variant/size pairs. `uiBtn` joins strings — no merge — so
it must not be given utilities that fight the variant (documented). The
existing lint rule already accepts `ui*` directives; no lint exception was
added. Heavier pieces in eager code go behind `@defer`: the bell popover
(`on idle; when bellRequested()` — a click on the `uiBtn` placeholder before
it loads opens it straight away) and the first-run chooser (`on idle`).

## 2. Last hand-rolled widgets

| Widget | Now |
|---|---|
| Notification bell | helm popover (`app-notification-bell`, deferred). **Bug fixed:** the bell and `/notifications` shared `NotificationService.items`; on page 2 the bell showed page 2 and then flipped the page to page 1 (reproduced on main: page list became "Update 1"). The bell now reads `recent` (always the latest 8, `offset=0`); read state is kept in step across both lists. Branch: page 2 shows "Update 21…", bell shows "Update 1…". |
| Scope switcher | helm **popover** (it contains a search input, which a `role="menu"` may not). CDK positioning replaces the fixed-position menu and its scroll/resize/outside-click handlers. |
| Share dialog | `hlm-dialog` with the existing two-pane layout; brain now does focus trap, Escape, backdrop, scroll lock and focus return (≈60 lines of hand code removed). Bottom sheet at ≤760 px kept. |
| Finance editable grids | New `src/app/ui/editable-table.ts`: `tr[uiEditableRow]` (`data-editing` tint, `aria-busy` while saving, Escape cancels), `input[uiCellInput]` (`sm` / `text`), `ui-row-edit-actions` (Edit → Save + spinner / Cancel, row-named labels, error `role=alert`, projected extra actions). Used by departments, quarterly and trends; demo on `/design-system`. |
| Constituency portal landing | clickable `<li tabindex>` cards → `ui-list-card` (real links, one tab stop; your own reports `highlight`). |
| `/tamil-nadu/map` | already helm (toggle-group, toggles, buttons); its layer/legend disclosures are in-map panels — left. |

## 4. Small fixes

- **Combobox ArrowDown + Enter.** With real keystrokes it worked on main (verified in Chrome: focus/typed/after-Escape/keyboard-focus). It failed for keydowns carrying only `key` — what the step-3c harness dispatched, and what some scripted / assistive / virtual-keyboard input sends — because CDK's `ActiveDescendantKeyManager` reads `keyCode`. `ui-combobox` now drives the same key manager by `key` when `keyCode` is absent. Unit test (both forms, empty and typed) fails without the fix.
- **Password show/hide**: translated `aria-label`/`title`, `aria-pressed`, reachable by keyboard (was `tabindex=-1`); strength labels translated.
- `/design-system` rendered three `<h1>`s (two demo page headers) → demos at `[level]="3"`.
- Shell: "Switch to Tamil/English" titles and "Open navigation" were English-only → translated.

## 3. Legacy CSS

| File | Removed |
|---|---|
| `src/styles.css` 588 → 444 lines | `surface-*`, `page-header` (+ eyebrow/h1/p), `stat-tile` family, `card-accent*`, and the legal rules that match nothing (`legal-banner*`, `legal-head`, `legal-eyebrow`, `legal-sub`, `legal-dot`, `legal-callout--*`). The rest of the global legal block **is live** (callout box, section spacing, tab type) — removing it changed `/privacy` etc., so it stays. |
| `design-tokens.css` / `maps-design-tokens.css` | 113 custom properties nothing reads: old `--space-*`, `--weight-*`, `--z-*`, unused `--text-*`/`--tracking-*`/`--radius-*` steps, `--heat-*`, `--overlay-*`, map label/motion/boundary-width/issue-pin tokens. Found against the **production build** (global + component CSS + JS, resolving `var()` chains and dynamic `--heritage-era-${…}` names). `spartan-theme.css`'s `--chart-*` / `--sidebar-*` kept (spartan's theme contract). |
| `mock-*.html` ×7, `mock-shell.css/js`, `build-mocks.sh`, `tokens-preview.html`, `src/app/app.css` (empty) | deleted — nothing loads them; `/design-system` replaces them. |
| `finance-portal-shared.css` | `fp-cell-input*`, `fp-editing`, `fp-saving` (now the ui pattern), `fp-stack/pos/neg/hint/actions` (unused). |
| `shell.component.css` | bespoke button skins (now `uiBtn`), bell popover, `nav-label-desc`. |
| `landing.component.css` **30.32 → ~27.6 kB** (budget 28 kB, unchanged; no warning) | rules restating Tailwind preflight / inherited values; identical blocks merged; dark CTA + footer gradients as custom-property overrides; mobile `--heritage-art` the bg already inherits; `--wmap-h` set once on the wrapper; and four margins `.landing p {margin:0}` had always overridden (dead). |

`public-dashboards/*.css` and `budget-common.css`: every class used by their
consumers — unchanged. Totals vs main: **CSS files −935 / +84 lines**; with the
mocks, **~10,250 lines deleted** in the CSS commit.

### Proof that deleting CSS changed nothing

Computed-style diff (95 properties incl. `::before`/`::after`, every element
of the page content) of the production build vs main on `/welcome`,
`/privacy`, `/terms`, `/disclaimer`, `/about`, `/issues`, `/government`,
`/budget`, `/tamil-nadu`, `/heritage` × 1440/390 × light/dark × EN/தமிழ் (80
states): **0 differences** except the intended ones — the landing nav's theme
toggle (now the helm outline icon button, 36 px) and the issue status badge
shade (`#000` → `--stone-950` in its `color-mix`, ~1/40 lighter; white text
stays AA). Live-data widths (visitor count) and one main capture that had not
finished loading are noise. The landing coverage pass (Chrome CSS rule usage,
11 widths × 2 themes × 2 languages) found no unused non-hover rule except
`.section-accent` (shown ≥1480 px — live).

## Bundle (production build, vs main 40dbb58b)

| | main | branch |
|---|---|---|
| Initial total (est. transfer) | 266.26 kB | **264.25 kB** (−2.0) |
| Initial raw | 1.45 MB | 1.43 MB |
| `styles.css` | 173.80 kB / 23.40 kB | 167.93 kB / 22.44 kB |
| `/welcome` prerender | 111,892 B (18,411 gz) | **104,992 B** (17,645 gz) |
| `landing.component.css` | 30.32 kB (over budget) | ~27.6 kB |

New lazy chunks: the bell 1.4 kB gz (+ shared helm popover chunks, loaded on
idle), the welcome chooser 2.0 kB gz.

## Screenshots & flows

Production build served statically. Public pages: `/api` proxied **read-only**
(GET only) to nammatn.in. Auth-gated surfaces: a separate local PostGIS
container (`db/init` schema + backend boot seeding) and the Go backend on
127.0.0.1; staff password login; seeded 40 notifications, two live portals,
four Kancheepuram reports. Constituency portal via
`kancheepuram.localhost` served like nginx's portal host (`index.csr.html`).
Nothing touched production.

**160 captures** — 20 surfaces × 1440/390 × light/dark × EN/தமிழ் — all with
exactly one `<h1>`, no horizontal overflow, no console errors
([matrix.json](after/matrix.json)). Committed: 1440 light/dark EN, 1440 light
தமிழ், 390 light EN/தமிழ் in `after/`; main for comparison in `before/` (same
5 states: welcome, privacy, budget, shell-guest, welcome-chooser,
share-dialog, bell, finance-departments, scope-switcher, portal-landing).

Surfaces: `shell-guest`, `shell-signed-in`, `bell`, `welcome`,
`welcome-chooser`, `privacy`, `terms`, `budget`, `design-system-editable`,
`design-system-buttons`, `share-dialog`, `x-tracker`, `workforce-combobox`,
`password-toggle`, `portal-landing`, `scope-switcher`, `duplicate-prompt`,
`finance-departments`, `finance-quarterly`, `finance-trends`.

## Checks

`npm run build` (no budget warnings; only the existing leaflet-ESM note),
`npm test` (41 files, 199 tests; new `ui/patterns-step5.spec.ts`: uiBtn ≡
hlmBtn classes, editable table, bell-vs-page lists; combobox key test in
`primitives.spec.ts`), `npm run ui:lint` (0, strict),
`node --test scripts/ui-lint/ui-lint.test.mjs`, `npm run tokens:check`,
`npm run api:check`.

## Follow-ups

- `uiBtn` has no class merging by design; if the shell ever needs per-instance
  overrides, add a variant rather than utilities.
- The global `.legal*` block is live but belongs in `app-legal-layout`; moving
  it needs care (it styles projected content and `ui-notice` hosts).
- `scripts/audit-hex.sh` still reports 13 alpha literals (shadows/scrims in
  canvas + helm overlays) — informational, unchanged.
- The duplicate check on `/report` only runs on a category change or a picked
  location — an `?acId=` deep link with `?category=` does not trigger it
  (pre-existing).
