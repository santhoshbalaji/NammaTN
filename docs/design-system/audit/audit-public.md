# NammaTN public pages — UI consistency audit (spartan/ui + /issues look)

Repo: . (clean main). Live: https://nammatn.in.
Method: headless-Chrome screenshots at 1440x1000 (48 shots in `.../scratchpad/audit-shots/`), code skim of
`src/app/pages/**` (ts+html+css combined), metrics from `uiaudit.json`. Auth-only pages were reviewed by
code/metrics only (they bounce to login). Metrics are per component (ts+html+css); "radii"/"font sizes" are
counts of DISTINCT hard-coded values in that component.

## 0. Headline findings

1. **No page imports spartan helm directly.** `grep @spartan-ng/(helm|brain)` outside `src/app/ui/` hits only the
   wrappers: `ui/button`, `card`, `alert`, `confirm-dialog` (alert-dialog), `dialog`, `combobox` (autocomplete+input),
   `empty-state` (empty), `skeleton`, `switch`, `input.directive` (input), `select.directive` (native-select).
2. **19 of the 30 generated helm packages have zero consumers**: badge, checkbox, combobox, dropdown-menu, field,
   input-group, label, pagination, popover, radio-group, select, separator, sheet, sonner, spinner, table, tabs,
   textarea, tooltip. (Native-select is used only as the `[hlmSelect]` directive on a raw `<select>`.)
3. Adoption of the wrappers in public pages is thin: `ui-skeleton` 30 uses, `hlmInput` 25, `ui-empty-state` 16,
   `hlmSelect` 12, `ui-button` 12, `ui-alert` 12, `ui-combobox` 8, `ui-card` 3 (login + 2), `ui-switch` 2, dialogs 3.
   `/issues` itself uses ONLY `hlmInput` + `hlmSelect`; every button, chip, KPI tile, card, pager, badge is raw.
4. **Every page re-implements its own header** (>=10 variants), **stat tile** (>=9), **filter-chip row** (>=8),
   **tab bar** (7), **card** and **pager**. There is no shared page-header / stat-tile (one exists: `shared/stats/stat-tile`,
   used only by portals) / chip component.
5. Visual bugs seen live: `/hospitals` header paragraph overlaps the stats strip (text collision, `<h2>` used as page title);
   `/budget/*` year picker is an un-styled native `<select>` (no hlmSelect); `/hospitals/1`, `/departments/<slug>` showed
   error/not-found states (my guessed ids; check empty/error treatment, which is a bare red box / dashed box not `ui-alert`/`ui-empty-state`).
6. Hex colours remain in: landing (20), budget-fiscal-health (41 — whole purple/blue/green/red mini palette),
   heritage-explorer (13) + heritage-site-detail (14) (`#1b3a5c` UNESCO navy), announcements-department (13), hospitals-list (4,
   fallbacks only), makkal-arangam (6), district-detail (3), budget-spending/-departments (3-4). CLAUDE.md forbids these.
7. Pages have **no common content width**: /issues, /explore, /government, /districts, /hospitals, /heritage, /budget are full width
   (~1120px); /roads, /water-resources, /workforce, /natural-resources, /energy are centred 870-950px columns with an emoji-less
   icon+title header; /police/stations 790px; /police/stations/:id 730px; /about 770px; /open-data 860px.

## 1. Derived "/issues look" spec (target)

Source: `src/app/pages/issues/issues-list.component.ts` (styles block) + screenshot `audit-shots/issues.png`.

**Page header** `.page-head`: flex row, `align-items:center; justify-content:space-between`, padding .85rem 1rem,
`border-bottom:1px solid --border-default`. `h1` 1.25rem / 700 / `--text-primary`. Under it a Tamil tagline
(`.issues-ta-phrase`): 0.75rem / 600 / `--text-brand` ("Noto Sans Tamil"), letter-spacing .02em. Primary action
(`app-report-cta`, slate/civic fill button) right-aligned. No eyebrow, no icon beside the title.

**Notice banner** `.platform-note`: `border-left:3px solid --civic; background:--civic-soft`; 0.78rem; no radius, no
other border. A second soft notice `.anon-note`: `--surface-muted` bg, 1px `--border-default`, radius .6rem, 0.82rem.

**KPI tiles** `.kpi` (buttons, double as filters): flex row of equal tiles, gap .45rem; `--surface-card`, 1px
`--border-default`, radius **.7rem**, padding .5rem .7rem, min-height 3.1rem; number 1.3rem/700 coloured by status token
(`--status-*-fg`), label 0.72rem muted; hover `--surface-hover` + `--border-strong` + `--shadow-xs`; active
`--control-selected` bg + 1px `--brand` border. Skeleton tiles reserve height.

**Category chips** `.cat-chip`: pill (999px), padding .4rem .7rem, 0.82rem/600, 1px `--border-default`, `--surface-card`;
icon (Lucide 16px) tinted with category colour; trailing count pill (0.72rem/700, `--surface-muted`). Active: category
tint bg + coloured border/text (All = `--control-selected` + `--brand`). Horizontal scroll, thin scrollbar.
Applied-filter chips `.afc`: pill, 1px `--border-strong`, 0.78rem/600, round x button (18px, `--surface-muted`).

**Filter bar** `.filters`: sticky, `--surface-page` bg, flex gap .55rem, padding .6rem 1rem .7rem, bottom hairline
`--border-soft`. Search = `hlmInput` with leading Lucide icon (padding-left 2rem). Selects = `hlmSelect`
(radius-lg 8-12px, `border-input`, `bg-card`, `shadow-xs`, focus `--focus-ring`). Checkbox toggle is a raw label+input.

**List cards** `.card`: flex row, gap .85rem, padding .8rem, `--surface-card`, 1px `--border-default`,
radius **.9rem**, `--shadow-xs` -> hover `--shadow-md` + `--border-strong` + translateY(-1px). Optional 4.75rem photo thumb
(radius .7rem). Top row: status badge (pill, solid tinted) + severity badge (pill, outline in severity colour, text darkened 25%)
+ right-aligned "ago" 0.75rem muted. Title h2 1rem/650. Description 0.86rem secondary, 2-line clamp. Meta row 0.78rem
secondary with 14px Lucide icons (muted) + category pill (`--cc` tinted bg, 0.74rem/600). Right "verify panel" (>=640px
container): left hairline, uppercase 0.7rem/700 label in tone colour, 3-seg 4px progress, vote counts, brand CTA 0.78rem/700.

**Right rail**: `border-left:1px --border-default; bg --surface-page`; map on top; "Hotspots" card: `--surface-card`, top
hairline, title 0.85rem/700 with brand icon, rows = rank / name / 6px brand bar / count, row radius .5rem, active `--control-selected`+`--brand`.

**Pagination** `.pager`: top hairline, buttons `.pg-btn` 1px `--border-strong`, radius .55rem, 0.85rem/650, min-height 2.2rem;
"Page **n** / m" label; "Per page" `hlmSelect`.

**Empty / loading**: empty = dashed 1px `--border-strong` box, radius .8rem, padding 2rem, centred secondary text.
Loading = plain muted text "Loading issues…" for the list (skeleton only for KPI tiles + hotspots) — i.e. NOT a spinner.

**Scale it implies** (what /issues actually uses; tokens to codify):
- Radius: pills 999px (chips/badges), .5-.55rem (rows, pager), .6-.7rem (notes, tiles, thumbs), .8-.9rem (cards/empty) —
  10 distinct values. Token map: `--radius-md` 8px (controls), `--radius-lg` 12px (tiles/cards), `--radius-pill`. i.e. collapse
  .5/.55/.6/.7 -> 8px, .8/.9 -> 12px.
- Type: h1 1.25rem/700; card title 1rem/650; body 0.86rem; meta 0.78rem; tile label 0.72rem; badge 0.72-0.74rem; eyebrow/uppercase 0.7rem/700 (13 distinct sizes).
  Token map: 20 / 16 / 14 / 12.5 / 12.
- Borders: always 1px hairline `--border-default` (soft = `--border-soft`, strong = `--border-strong` only for interactive); no coloured left
  borders except the notice (3px `--civic`).
- Shadow: cards `--shadow-xs`, hover `--shadow-md`; tiles none until hover.
- Spacing: page gutters 1rem; vertical rhythm .4-.85rem; card gap .75rem.
- Colour: only tokens (2 stray hex are `#000` in `color-mix`). Status via `--status-*-fg/soft`; brand crimson for selected/CTA.
- Icons: `@lucide/angular`, 16px (`h-4 w-4`) in chips/filters, 14px (`h-3.5`) in meta rows, 12px in remove buttons.
- Page is a two-column board (list 1.55fr / rail 1fr) — only the list scrolls on >=1024px (this layout is /issues-specific;
  other pages should adopt the header/tiles/chips/cards, not the split layout).

## 2. Per-page report

Effort: S = <0.5 day (swap tags/classes), M = 0.5-1.5 days, L = 2+ days / structural. Raw counts are from uiaudit.json
(button/select/input/textarea/table). "H" = helm package that should replace the widget. Page-header variants referenced as
HDR-A (eyebrow + h1 1.5-1.7rem + sub, hub style), HDR-B (icon + h1 1.5rem + Tamil sub + right CTA, "services" style),
HDR-C (giant clamp h1 2.6-5rem editorial hero), HDR-D (h1 1.25rem + hairline + Tamil tagline = /issues).

| Page | Route | Raw / ad-hoc widgets -> helm replacement | Visual deviations from /issues look | Effort |
|---|---|---|---|---|
| Welcome / landing | `/welcome` (guests also get it at `/`) | 3 raw buttons, hero chips = ad-hoc pill buttons -> `hlm toggle-group`/`badge`; onboarding "What brings you here?" is a hand-rolled modal (`shared/onboarding/welcome-chooser`) -> `hlm dialog`; 15 inline styles; 20 hex literals | Marketing hero (clamp 2rem-3.15rem h1, photo background, 14 radii, 26 font sizes, 20 hex). Intentionally different but hex/inline/modal should be tokenised | L |
| Home (signed-in) | `/` | 12 radii, 22 font sizes, 13 ad-hoc cards, 7 chips; no `ui-*`/hlm at all | Bento cards with own radii (.6/.7/.9rem); no shared header/tile | M |
| Explore hub | `/explore` | 6 ad-hoc card links (module tiles) -> `ui-card` (hlm card, interactive variant); 0 hlm | Eyebrow + 2rem h1 (HDR-A); tiles radius .9rem + no shadow (cards in /issues have shadow-xs); sections as uppercase labels | S |
| Government hub (shell) | `/government/*` | `shared/hub-shell` tab bar = `<a routerLink class=hub-tab>` -> `hlm tabs` (link variant); 3 ad-hoc tabs | HDR-A (1.7rem h1), tab bar with rounded-top underline style unique to hub pages; group dividers | M (shared with Tamil Nadu hub; fix once) |
| Departments | `/government/departments` | 1 raw input, 10 ad-hoc cards (dept rows), chips row = raw buttons -> `hlm toggle-group`/`badge`; stat tiles (4) own style with tinted icon square; uses `ui-alert`/`ui-skeleton` | Search input is a full-width pill/rounded box (NOT hlmInput); chips radius pill ok; tiles have tinted-icon squares (differs from /issues text-only tiles); dept cards `.9rem` | M |
| Ministers directory | `/government/ministers` | 4 raw buttons (All/With reports/Mapping pending segmented) -> `hlm tabs`/toggle-group; 10 radii, 14 font sizes; hero uses giant clamp h1 (HDR-C); stat boxes (3) custom; uses `hlmInput`,`ui-skeleton` | Editorial hero card + "Public accountability" notice (left-border blue) vs /issues civic notice; directory cards with coloured left border; mixed `.55/.65/.8/.85/.9rem` radii | M |
| Minister / Department / Assembly dashboards | `/government/ministers/:slug`, `/departments/:slug/dashboard`, `/assemblies/:slug` | 0 ui-/hlm; 12 / 10 / 9 ad-hoc cards; 13-15 font sizes; stat grids custom | Same editorial hero (HDR-C clamp 1.75-2.8rem); each dashboard defines its own tile + card CSS | M |
| Assembly records directory | `/assemblies` (`/accountability` redirects here) | 3 raw buttons (segmented All/With reports) -> `hlm tabs`/toggle-group; search = `hlmInput`; `ui-skeleton`; 8 radii, AC badge custom | Hero stat boxes + notice again HDR-C; 234 cards w/ own 3-stat footer; no pagination component (virtualised?) | M |
| IAS/IPS/IFS officers | `/government/officers` | 9 raw buttons (filter chips, pagination?), 3 raw `<select>` -> `hlmSelect`/`hlm select`, 11 raw inputs (check which are not hlmInput) -> `hlmInput`/`input-group`; 10 ad-hoc cards, 9 badges -> `hlm badge`; uses ui-alert/empty/skeleton | Cards have 3px crimson TOP border (unique), avatar initials box (needs `hlm avatar`), 19 font sizes; long source-review paragraph unstyled (no notice banner) | M |
| Police | `/government/police` | 2 raw buttons, 2 raw inputs -> `hlmInput`; dist. cards = ad-hoc; no ui-/hlm | Pink "Find your police station" panel (brand-soft bg) breaks "crimson is punctuation" rule; plain-weight h1 1.5rem/400-style; no tile/pager style match | M |
| Police stations list | `/police/stations` | 3 raw buttons (type chips) -> toggle-group; 1 raw input -> `hlmInput`; list rows ad-hoc cards; no pagination -> `hlm pagination` (300 rows in one scroll) | Narrow 790px column, 1.5rem light-weight h1, rows radius .55-.6rem + chevron | S/M |
| Police station / office detail | `/police/stations/:id`, `/police/offices/:id` | helpline chips = ad-hoc cards -> `hlm badge`/card; 1 raw button (primary CTA is a full-width crimson block) -> `ui-button` | 730px column, h1 1.5rem; notice uses grey box (not civic left-border); section headers plain h2 | S |
| Districts list | `/tamil-nadu/districts` | 0 raw widgets but ad-hoc sector chips (7) -> toggle-group, search input (raw-styled, not hlmInput); stat tiles (8, two styles: icon-left and number-above) -> shared stat tile; uses ui-alert/empty/skeleton | Pink gradient hero (brand-soft gradient + icon square) = big coloured surface; 2 different tile styles; cards radius .9rem with region pill | M |
| District detail | `/districts/:slug` | 11 ad-hoc chips, 20 ad-hoc cards, 3 hex, 13 radii, 27 font sizes -> `hlm badge`, `ui-card`, shared tile | Gradient hero card; 8 demographic tiles use uppercase-label-under-number variant (differs from /issues number-over-label) | M |
| Tamil Nadu hub / Local map | `/tamil-nadu/map` | `hub-shell` tabs (see Government); dashboard.component has 12 raw buttons, 35 ad-hoc chips, 20 ad-hoc cards, "Tamil Nadu" breadcrumb = bordered input-like pill -> `hlm breadcrumb` (missing); panel header strips | Map + side panel with own tile strip (4 tiles centred, 2 sizes) | L |
| Hospitals list | `/hospitals` | 1 raw button, 1 raw input -> `hlmInput`; 9 type chips -> toggle-group; 3 ad-hoc cards; **no pagination** (3,436 cards); stats strip = bare numbers | **Header text collides with stats strip (visible bug)**, `<h2>` as page title; h1 1.45rem; cards radius .6rem w/o shadow, 3-col grid vs /issues single-column cards; no empty/error `ui-*` | M |
| Hospital detail | `/hospitals/:id` | 1 raw button, 9 ad-hoc badges -> `hlm badge`; error = ad-hoc red box -> `ui-alert` | h1 0.95rem css leaks; card style own | S |
| Heritage explorer | `/heritage` | 7 raw buttons (era tiles + type chips + UNESCO chip) -> `hlm toggle-group`/`badge`; 13 hex (`#1b3a5c`, era palette) -> era tokens; leaflet markers inline; list rows = ad-hoc | Title with Tamil gloss inline (differs from tagline pattern); era tiles have coloured top border; 8 radii; search input custom width 230px not hlmInput | M |
| Heritage timeline / site detail | `/heritage/timeline`, `/heritage/:slug` | 14 hex in site-detail -> tokens; 3 ad-hoc cards; chips -> `hlm badge`; timeline bar = custom | Coloured-left-border cards, per-era colour system (OK, but must be tokens); h1 1.35-1.4rem | M |
| Budget hub (shell) | `/budget/*` | Tab bar = `<a class=bh-tab>` (7 tabs) -> `hlm tabs`; **native `<select>` for financial year** (no hlmSelect) -> `hlmSelect`; legend pills (3) -> `hlm badge` | HDR-A h1 1.45rem; legend chips; tab bar differs from /government hub (icon + underline vs rounded top); "Track budget announcements" link strip | M |
| Budget overview / spending / departments / fiscal-health / revisions / works / local | `/budget/overview` ... | `budget-revisions`, `-local`: raw `<table>` (3) -> `hlm table`; works/local: raw inputs/buttons/select -> hlmInput/ui-button/hlmSelect; **budget-fiscal-health 41 hex** (blue/green/amber/red/purple mini-palette) -> `--status-*`; 6-9 radii each; KPI tiles = coloured left/top border variants | Cards with 3px coloured left/top borders (crimson, green, orange, purple) — /issues uses neutral hairline; big KPI numbers 1.6rem w/ different label sizes; donut/bar legends ad-hoc | L (7 sub-pages; mostly CSS, fiscal-health is the heavy one) |
| Commitments & delivery (announcements) | `/announcements` (`/sectors`, `/progress` redirect here) | 25 raw buttons (4 tab cards, view toggles, filter pills with count chips) -> `hlm tabs` + `toggle-group` + `badge`; 3 raw `<select>` -> `hlmSelect`; 1 raw input -> `hlmInput`; expandable "How this view works" = custom disclosure -> `accordion`/`collapsible` (missing); 15 radii | Editorial h1 (clamp up to 2.35rem, light weight) + big "register" card with crimson TOP border; yellow notice with left border; tab cards unique 5-up style; FY select styled differently from hlmSelect | L |
| District delivery map / dept scorecard | `/announcements/map`, `/announcements/:slug` | 6 raw buttons, 2 raw selects (FY + district "Choose district") -> `hlmSelect`; dept page 13 hex, 7 chips | Same editorial hero; source-ledger cards with blue left border; legend swatches inline | M |
| Power & energy | `/energy` | 1 raw `<table>` -> `hlm table`; tile row = 4 icon+number tiles (different from /issues tiles); donut legend table-like list; 0 raw buttons (CTA is link) | HDR-B but uppercase mono-ish micro labels (0.7rem tracking) on tiles; 12px radius cards (4x), 8px etc.; centred 950px column | M |
| Roads & highways | `/roads` | 1 raw `<table>` (district scorecard) -> `hlm table` (sortable?); chips (road class) -> toggle-group; bar rows custom -> `hlm progress` (missing) | HDR-B centred 870px column, `h1` 1.5rem light weight, Tamil sub inline; card radius .8rem | S/M |
| Water bodies & dams | `/water-resources` | 5 raw buttons (chips + list rows) -> toggle-group; 1 raw `<select>` (scope) not hlmSelect -> `hlmSelect`; list rows = ad-hoc cards; lists not paginated | HDR-B but map is bare leaflet panel with fixed height and unbalanced empty space; disabled "Tanks" chip look | S/M |
| Mines & minerals | `/natural-resources` | 10 raw buttons (KPI tiles used as filters = same pattern as /issues `.kpi`; filter chips) -> shared stat-tile + toggle-group; 11 pills; list rows ad-hoc; asset detail 12 cards | Closest to /issues look (tile-filters) but radius .6rem vs .7rem, own sizes; legend swatches | S |
| Government workforce | `/workforce` | 1 raw button; dept picker is `hlmInput` text w/ combobox missing -> `ui-combobox`; 7 inline-style bits; 7 ad-hoc cards | HDR-B; stat boxes (5) rounded .6rem w/ number-over-label (matches), but empty-state = icon + text (uses own markup, not `ui-empty-state`) | S |
| Industries & Investment Observatory | `/industries` | 11 raw buttons, 5 raw `<select>`, 2 raw `<table>` -> `hlm tabs` (`role=tab` bar `io-tabs` is custom), `hlmSelect`, `hlm table`; mono-font labels | Entire page uses different DNA: giant clamp h1 (3.35rem, tight tracking), monospace uppercase eyebrow, square 0-radius panels, yellow notice. Most off-brand page | L |
| Open data | `/open-data` | 0 raw widgets; download buttons are link-styled primary buttons -> `ui-button` (as-link variant); format pill `CSV` -> `hlm badge` | Only page already on `--radius-*`/`--text-3xl` tokens (good); but h1 2rem+ editorial, "Back to NammaTN" link | S |
| About | `/about` | 0 raw widgets; 3 feature cards -> `ui-card`; bullets raw | Editorial 2.5rem h1 + 770px prose column; fine as content page but needs `hlm separator` and card unify | S |
| Legal (privacy/terms/disclaimer) | `/privacy`, `/terms`, `/disclaimer` | `legal-layout` tab pills (3 `<a>` styled as segmented) -> `hlm tabs`; yellow notice | Prose pages; tab pills filled crimson (selected) differ from hub tabs; "LEGAL" eyebrow + icon | S |
| Makkal Arangam | `/makkal-arangam` | 4 raw buttons, 1 raw `<select>`, 1 raw `<input>`, 1 raw `<textarea>` -> `hlmSelect`/`hlmInput`/`hlm textarea`+`field`; 6 hex -> tokens; vote buttons -> `ui-button`; empty text -> `ui-empty-state` | Bare page: h1 + plain cards, no tiles, no header tagline; empty states are bare paragraphs | M |
| Issues list (reference) | `/issues` | 26 raw buttons -> chips=`hlm toggle-group`/`badge`, KPI tiles=shared stat-tile, pager=`hlm pagination`, status/severity badges=`hlm badge`, mobile List/Map toggle=`hlm tabs`; `.mine-toggle` raw checkbox -> `hlm checkbox`; "Loading…" text -> `hlm skeleton`/`spinner`; empty=`ui-empty-state` | Defines the target; but 10 radii/13 sizes/6 shadows to be normalised | L (it is the template, so build the shared components here) |
| Issue detail | `/issues/:id` | 21 raw buttons (Follow/Share/Post on X/Report content) -> `ui-button`+`hlm dropdown-menu` (Report content); 4 raw `<textarea>` -> `hlm textarea`; stepper (Reported > Verified...) -> `hlm tabs`? no — need `stepper`/progress (missing); badges -> `hlm badge`; X-handle chips -> `hlm badge`; 14 radii, 19 sizes, 8 ad-hoc cards; "Loading…" text; lightbox/photo -> `hlm dialog` | h1 1.5rem; big white card wrapping everything (vs list cards); right panel "Relevant public authority" with civic notice; buttons outline-secondary w/ icons (close to ui-button secondary) | L |
| Report an issue | `/report` | 15 raw buttons (24 category tiles, step/CTA), 8 raw selects, 8 raw inputs, 2 raw textareas -> `hlm toggle-group`/`radio-group` card variant (category grid), `hlmSelect`, `hlmInput`/`field`, `hlm textarea`, `ui-combobox` already used once; notices (grey + yellow) -> `ui-alert`; photo upload -> `hlm field`; map picker | 720px column; category tiles radius .6rem with icon-top (differs from /issues chip row); anonymous-banner yellow w/ border; h1 1.6rem | L |
| Feedback | `/feedback` | 2 raw buttons (rating 1-5 = raw buttons) -> `hlm toggle-group`; radio cards (5) -> `hlm radio-group`; 1 raw textarea -> `hlm textarea`; 2 raw inputs; `ui-alert`/`ui-button`/`hlmInput` partly used | Editorial 5rem h1, crimson left-rail form card, two column; 13 sizes | M |
| Login | `/login` | 1 raw button (Google) -> `ui-button` outline; uses `ui-card`, `ui-alert` | Clean; only `Google` button not helm | S |
| Not found | `/**` | uses `ui-empty-state` | Matches (only page fully on wrapper) — but no shell chrome / "back" button via `ui-button` | S |
| Embed | `/embed/:kind` | iframe-style map, 0 widgets, 6px radius, inline style | No chrome; fine | S |
| Notifications | `/notifications` (auth) | 2 raw buttons -> `ui-button`; list rows ad-hoc; empty text -> `ui-empty-state`; read-all -> `hlm dropdown-menu` | 740px column, h1 1.5rem | S |
| Profile / Contributions | `/profile`, `/contributions` (auth) | 5 raw buttons, 4 raw `<select>`, 1 raw input, 1 textarea; 2-tab bar `profile-tab` raw buttons -> `hlm tabs`; avatar -> `hlm avatar` (missing); privacy toggles -> `ui-switch` partially | 720px column, h1 1.6rem, sections as bordered cards | M |
| Constituency portal landing (extra) | `*.nammatn.in/` | 4 ad-hoc cards, 6 radii; scope switcher raw buttons (4) | White-label home; shares nothing with `/welcome` | M |

## 3. Cross-cutting patterns -> shared components to build

1. **`ui-page-header`** (title, optional Tamil tagline, optional eyebrow, actions slot, optional notice slot). Replaces >=10
   header variants (hub eyebrow, HDR-B icon+title, HDR-C clamp hero, hospitals `__header`, police `Police directory`, etc.).
   Spec = /issues `.page-head` + `.issues-ta-phrase`. Also fix `<h2>` titles (hospitals) for a11y.
2. **`ui-stat-tile` / `ui-stat-strip`** — extend the existing `shared/stats/stat-tile` to the /issues `.kpi` spec (number
   over label, tone colour, optional `active` button mode, skeleton). At least 9 hand-rolled variants today:
   hospitals `.stat`, district `.dd-stat`, energy KPI, workforce stat, minister/assembly hero stats, mines KPI buttons,
   districts icon tiles, budget KPI cards, police helplines.
3. **`ui-filter-chips`** (single/multi select pill row with optional icon, colour tint and count badge, horizontal
   scroll) built on helm `toggle-group` + `badge`. Replaces chips in departments, officers, districts, hospitals, heritage,
   police stations, announcements, roads, water, mines, assembly/minister segmented controls (>=11 pages).
4. **`ui-tabs`** over helm `tabs` supporting router-link tabs and grouped dividers. Replaces 7 bespoke tab bars:
   `hub-shell` (.hub-tab), `budget-hub` (.bh-tab), `industries` (.io-tabs), `legal-layout`, `profile` (.profile-tab),
   announcements tab cards, issues `.mview-toggle`, accountability `.seg`.
5. **`ui-list-card`** (surface-card, hairline, radius-lg, shadow-xs, hover lift, optional thumb, header/badges/meta/aside slots)
   — /issues card spec; reuse for hospitals, stations, water assets, ministers, assemblies, officers, heritage rows.
6. **`ui-notice`** (`ui-alert` variant `info/civic/warn` with 3px left bar) — banners are re-implemented as yellow box,
   blue left-border box, grey box, pink panel across ~12 pages (issues, report, police, hospitals review note, officers
   source note, ministers, assemblies, announcements, industries, privacy, mines, heritage).
7. **`ui-pagination`** wrapper over `hlm pagination` (+ page-size `hlmSelect`). /issues is the only paginated page;
   hospitals (3,436), police stations (300+), officers (343), assemblies (234), water (90+) render unpaged lists.
8. **Data table**: use `hlm table` wrapper with sortable headers for roads, energy, budget-revisions/-local, industries,
   district scorecards (5 raw `<table>`s with different CSS).
9. **`ui-section`/card header** with icon + h2 + optional right action — each page rebuilds `Heading 0.95rem + eyebrow`.
10. **Form controls**: replace remaining raw `<select>` (~28 across public pages: report 8, profile 4, announcements 3,
    industries 5, officers 3, dept-detail 3, water 1, budget-hub 1, accountability 1, makkal 1) with `hlmSelect`; raw
    `<textarea>` (7) with a new `hlmTextarea`; raw checkbox/radio (feedback radios, mine-toggle) with `hlm checkbox`/`radio-group`.
11. **Loading/empty/error**: only `ui-skeleton` (30 files) is common. Replace "Loading…" paragraphs (issues, issue-detail,
    hospitals, heritage) with skeleton/`hlm spinner`; replace ad-hoc empty boxes and red error boxes with `ui-empty-state`/`ui-alert`.
12. **Tokens**: add semantic tokens for the per-domain palettes now hard-coded — era colours (heritage), fiscal-rule colours
    (budget-fiscal-health), UNESCO navy; remove hex literals from landing/heritage/budget/announcements/makkal.
    Define the radius/type scale from section 1 and lint (stylelint) against bare `border-radius`/`font-size` values.
13. **Page width**: introduce `ui-page` container (max-width 72rem full, 60rem narrow) so /roads, /water-resources,
    /workforce, /energy, /about, /open-data, /police/stations stop using 700-950px bespoke columns.
14. Standing rule violation: hospitals + roads + water etc. use bare native `<select>` appearances outside `hlmSelect`
    (budget FY, water scope, announcements FY, industries) — CLAUDE.md says no native form widgets in feature code.

## 4. Missing spartan components to add (src/app/ui, helm + brain)

Already generated but UNUSED (use first): badge, tabs, table, pagination, sheet, popover, tooltip, dropdown-menu, sonner
(toast), spinner, separator, label, field, input-group, textarea, checkbox, radio-group, select (custom listbox).
Not yet generated but needed by public pages:
- **toggle / toggle-group** — filter chips, segmented controls (11+ pages).
- **accordion / collapsible** — announcements "How this view works", legal sections, heritage era cards, FAQ.
- **breadcrumb** — district / hospital / police / heritage detail "← All districts" links, Tamil Nadu hub breadcrumb pill.
- **avatar** — ministers, MLAs, officers initials, profile photo (3 hand-rolled implementations).
- **progress** — verify panel segments, FRBM bars, roads/hotspot bars, capital-vs-revenue bar.
- **hover-card** (or reuse tooltip/popover) — MLA / minister preview on issue detail, map legends.
- **scroll-area** — category chip rail, long lists inside the issues column.
- **carousel** — landing/heritage photo strips (optional).
- **command** — global search / dept picker (alternative to `ui-combobox`).
- **navigation-menu / menubar** — top bar on landing (`Report | Track | Government | Tamil Nadu`).
- **slider / calendar / date-picker** — not currently on public pages (portal dashboards may need).
- **aspect-ratio**, **kbd** — low priority.
- Stepper (not in spartan) — issue lifecycle strip on `/issues/:id`; build on top of `progress` + `badge`.

## 5. Suggested order

1. Add spec tokens + `ui-page-header`, `ui-stat-tile`, `ui-filter-chips`, `ui-tabs`, `ui-list-card`, `ui-notice`, `ui-pagination` (built in the /issues page first, which is the template).
2. Sweep S pages (Explore, Roads, Water, Workforce, Mines, Police list/detail, Open data, About, Legal, Login, Not found, Embed).
3. M pages (Departments, Ministers/Assemblies, Officers, Districts, Heritage, Hospitals, Budget shell, Makkal Arangam, Feedback, Profile).
4. L pages (Report, Issue detail, Announcements, Industries, Budget sub-pages, Landing/Home, Tamil Nadu map).
