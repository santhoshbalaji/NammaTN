# NammaTN UI-consistency audit: staff portals, admin, shared, shell, ui wrappers

Source: clean `main` checkout `.`, code review only (paths relative to `src/app`). Metrics come from `uiaudit.json`, which merges each component's `.ts`, `.html` and `.css`. Counts are approximate. Call sites, `<table>`, checkbox, tab and overlay lists were re-grepped.

## 0. Headline findings

1. **The helm layer is generated but barely consumed.** Outside `ui/` only these helm modules are imported (via the `ui-*` wrappers): button, card, alert, alert-dialog, dialog, empty, input, native-select, skeleton, autocomplete. Never imported by any feature or wrapper: **badge, checkbox, combobox (helm), dropdown-menu, field, input-group, label, pagination, popover, radio-group, select, separator, sheet, sonner, spinner, switch (helm; `ui-switch` uses brain directly), table, tabs, textarea, tooltip.**
2. **No page uses the spartan primitives for structure.** There is no raw-to-helm migration for tabs, tables, badges, toasts, menus, checkboxes or sheets. Every portal re-implements these with its own prefixed CSS (`hph__`, `hpp__`, `hpi__`, `fp*-`, `enp__`, `fn-`, `wa-`, `ma-`, `wf-`, `mr-`, `cd-`, `pi-`, `perf-`, `.tbl`, ...).
3. **/issues itself is not on helm either.** `pages/issues/issues-list.component.ts` hand-rolls `.kpi`, `.cat-chip`, `.afc`, `.badge`, `.card` and `.page-head` in component CSS (about lines 416-700). So "match /issues" means extracting those patterns into shared components first. Otherwise there are two parallel design systems (helm and the /issues CSS).
4. **Ten or more independent KPI-tile implementations** exist (see section 4). Only `shared/stats/stat-tile.component.ts` is shared, and it is used by 8 pages. Its look differs from the /issues `.kpi`: radius .75rem vs .7rem, padding .6/1.1rem vs .5/.7rem, 1.4rem vs 1.3rem number, and it is not a button or filter.
5. **Page-title scale is inconsistent.** /issues h1 is 1.25rem/700. Portals use 1.3 (portal-directory), 1.4 (energy generation and substations, mineral detail), 1.45 (MLA), 1.5 (health home, energy home, rep shell, MLA/rep), 1.6 (health hospitals and people, weight 700), `var(--text-xl)`/extrabold (department-portal sub-pages) and `.hub__title` in hub-shell.
6. **11 native confirm()/alert()/prompt() calls remain in scope plus 3 outside scope** (full list in section 2). A helm `alert-dialog` wrapper (`ui-confirm-dialog`) and a sonner toaster exist but the toaster is **never mounted** (`app.ts` hosts only router-outlet and welcome-chooser, and no `toast()` call exists). Two portals built their own toast and confirm UIs instead (`health-portal-people.component.ts:35-60`, `health-portal-hospitals.component.ts:96`).
7. **Finance portal is the furthest from the design system.** It has 91 hex literals (mostly `var(--x, #fallback)` plus a few raw `#b91c1c`/`#15803d` in `finance-portal-quarterly.component.css`), 0 `ui-`/`hlm` usages, 12 hand-made spinners, 4 raw tables, and its own `fp*-head` header per page.
8. **Admin console is inline-style heavy.** `admin.component.html` has about 245 `style="..."` attributes and 87 hard-coded radii. Its tab bar (`admin.component.html:13-45`) mixes `<a>` and `<button role="tab">` inside `role="tablist"`, all styled inline. Its selects and inputs are raw (0 `hlmInput` in `admin.component.html` and `admin-industries.component.html`).
9. **Accessibility wrinkles:** `report-content-button` uses `role="dialog" aria-modal="false"` with a hand-rolled panel. `share-button`, `welcome-chooser` and `health-portal-people` each hand-roll a fixed-position modal with their own focus handling, where `ui-dialog` and `ui-confirm-dialog` already provide focus trap, scroll lock and Escape.

---

## 1. Summary table

Effort: S under ~2h, M about half a day to a day, L 1+ days. Counts in "Raw" are `<button>/<select>/<input>/<textarea>/<table>` from the metrics. "ui/hlm" is the count of wrapper or helm usages.

### 1a. App shell and layout

| Area | Screen / component | Raw widgets to helm | Visual deviations | Effort |
|---|---|---|---|---|
| layout | `layout/shell.component.{ts,html,css}` (sidebar, mobile top bar) | 9 raw `<button>`: bell (`bell-button`), `logout-button`, `lang-toggle`, `menu-button` to `ui-button` (ghost or icon variant). `bell-pop` panel to helm `popover`. Sidebar nav to helm `sheet` on mobile (replaces `sidebar-backdrop` + `.is-open`). `user-avatar` initials to a new avatar primitive. Theme toggle is a bespoke button. | 13 hard-coded radii and 3 shadows in `shell.component.css` (658 lines). Own `nav-link`, `cta-button`, `user-card` and `bell-badge` styles. Emoji flags (`🇮🇳`, `🔤`) in `lang-toggle`. 🔔 emoji in `notification-panel`. | M |
| shared | `shared/portal-shell/portal-shell.component.ts` (frame for Dept, Health, Finance, Police, Energy) | 3 raw `<button>` (lang switch, bell, sign-out). Secondary nav is `routerLinkActive` `<a>` tabs, which should become `hlmTabs` (link-style) or a shared `ui-tab-nav`. `ps__chip` to `hlmBadge`. Bell popover to `popover`. | 9 radii, 2 shadows. Chip tones duplicated (`brand/caution/good/muted/civic`) instead of badge variants. A good consolidation point: every portal inherits whatever is fixed here. | M |
| shared | `shared/hub-shell/hub-shell.component.ts` | Tab bar (`hub-tab`, group separators) to `hlmTabs` with link triggers. | Re-aliases tokens locally (`--border`, `--panel-bg`, `--text`, `--muted`, `--accent`), a mini design system. Own title/eyebrow type. | S |
| shared | `shared/notifications/notification-panel.component.ts` | 2 raw `<button>` (read-all, enable) to `ui-button`. Panel to popover content. | Emoji 🔔. | S |
| shared | `shared/scope-switcher/scope-switcher.component.ts` | Hand-rolled menu (`position:fixed`, `role=menu`, computed `pos()` top/left, scroll/resize close). Replace with `hlmDropdownMenu` / `popover`, which removes the manual positioning. 4 raw buttons plus 1 raw input. | 3 radii, 1 shadow. | M |
| shared | `shared/theme/theme-toggle.component.ts` | 1 raw button to `ui-button`/`hlmBtn` icon variant. Could be a `dropdown-menu` (light/dark/system). | 2 radii. | S |
| shared | `shared/onboarding/welcome-chooser.component.ts` (mounted in `app.ts`) | Hand-rolled fixed modal (`wc-backdrop`, `role=dialog`, `aria-modal`) to `ui-dialog`. 4 raw buttons. | 2 shadows, 4 radii. Tamil text hard-coded ("வணக்கம்"). | M |

### 1b. Staff portals

| Area | Screen / component | Raw widgets to helm | Visual deviations | Effort |
|---|---|---|---|---|
| department-portal | `home` | 4 raw buttons, 1 raw `<table>` (`:73`), 1 select to `hlmTable`, `ui-button`, `hlmSelect`. | `.tile-link`, `.stat` ad hoc tiles beside `app-stat-tile`. 5 ad-hoc card classes. 3 radii. | M |
| department-portal | `financials` + `my-financials` | `fn-tbl` (`:134`) and `grid` (`:139`) raw tables to `hlmTable`. 7 raw buttons. 7 inputs (`my-financials`). `fn-stat-tile`, `fn-fin-stat`, `fn-badge-state` ad hoc. | `.fn-heading` (`--text-xl`/extrabold) differs from /issues h1. 9 ad-hoc cards in `my-financials`. | M |
| department-portal | `water-assets` | 2 raw tables (`wa-tbl` `:117`, `:183`), 8 raw buttons, 16 inputs (13 `hlm` uses, so partial). 5 chip-adhoc. | `.wa-heading` own style. Per-page chip styles. | M |
| department-portal | `mineral-assets` | 1 raw table (`ma-tbl` `:165`), 11 raw buttons, 14 inputs (13 `hlm`). 17 chip-adhoc (`status-chip`, `status-active`, `status-expired`, `status-suspended`). 4 date inputs (`:113-117`, `:251-255`). | Status chips should be `hlmBadge` variants. Date inputs need the date-picker or calendar. | M |
| department-portal | `workforce`, `my-workforce`, `cadre`, `eligibility`, `monsoon`, `insights`, `organisation`, `people` | Tables: `wf-tbl`, `grid`, `el-tbl`, `mr-tbl`, plain `<table>` (`people:110`) to `hlmTable`. `my-workforce` 4 raw buttons, 1 `hlmSelect`. `people` 2 buttons, 3 selects. `tile`/`mr-kpi`/`stat` KPI variants. 1 `confirm()` each in `my-workforce`, `organisation`, `people` plus an `alert()` in `people`. | Each file defines its own `*-heading` and KPI. 1 `<h1>` without a class (`organisation:67`, `my-workforce:63`, `people:30`, `my-financials:56`). | M |
| health-portal | `home` | 5 raw buttons. Ring or ECharts plus `tokenColor(...)` fallback hex. 19 ad-hoc cards, 11 badge or chip variants (`hph__cockpit-chip`, `hph__stat-pill`). `hph__monitor-table` is a div-grid table. | 13 radii and 3 shadows. h1 1.5rem/800. Cockpit KPI cards (`hph__cockpit-big`) are bespoke. 9 hex (chart fallbacks). | L |
| health-portal | `hospitals` | 10 raw buttons, 4 selects, 16 inputs (19 `hlm`). 4 raw checkboxes (`:143`, `:205`, `:206`) to `hlmCheckbox`. Success toast is `<p class="hph__alert--success">` (`:96`) to sonner. Edit panel (`hph__panel`) to `sheet` or `dialog`. 1 `ui-confirm-dialog` (already). | h1 1.6rem/700. 16 radii, 3 shadows. `.hph__field` re-skins inputs. | M |
| health-portal | `people` | Hand-rolled confirm modal (`hpp-confirm-backdrop`, `hpp-confirm-modal`, `:53-60`) to `ui-confirm-dialog`. Hand-rolled toast stack (`hpp-toasts`, `:35-50`) to sonner. 2 raw tables (`hpp__table` `:309`, `:368`), `hpp-spinner` (`:256`) to `hlmSpinner`. 7 buttons, 5 inputs. | h1 1.6rem/700 (same as hospitals but unlike home). 17 radii, 3 shadows. 5 ad-hoc cards. | M |
| health-portal | `issues` | 16 raw buttons, 3 selects, 1 textarea, 2 checkboxes (`:215`, `:219`) to `hlmCheckbox` and `hlmTextarea`. 17 chip-adhoc, 3 badge-adhoc, `hpi__*` KPI. Pager (hand-rolled) to `hlmPagination`. | 25 radii, 1 shadow. 2099 lines, the biggest single file in the portal group. Parallel to `shared/issue-queue` (duplicate list UI). | L |
| finance-portal | `home`, `departments`, `quarterly`, `schemes`, `state-position`, `trends` | 4 raw tables (`fpd-table`, `fpq-table`, `fps-table`, `fpt-tbl`) to `hlmTable`. 27 raw buttons, 8 selects, 53 inputs (**0 hlm, 0 ui**), 2 textareas. 12 hand-made spinners (`fp*-spinner`, `fp*-row-spinner`, `fpsp-save-btn__spinner`) to `hlmSpinner`. 3 modal-adhoc. Status badges (`fps-status-badge`). | **91 hex** (`#b91c1c`/`#15803d` for pos/neg in `quarterly.css`, `#fca5a5` via color-mix, `#86efac` as fallback). Per-page headers (`fph-head`, `fpd-head`, `fpq-head`, `fps-head`, `fpsp-head`, `fpt-head`) with eyebrow, h1 and sub. 53 radii. Shell injects a raw `<select id="fp-fy">` for the financial year (`finance-portal-shell.component.ts:50`). | L |
| police-portal | `home` | 2 raw tables (`perf-tbl` `:176`, `:210`), 15 ad-hoc cards, `app-stat-tile`. | h1 is the greeting (`greetingHeading()`). | S |
| police-portal | `people` | 2 raw buttons, 5 selects, 3 inputs (0 hlm). `confirm()` `:697` and `alert()` `:705`. Inline `<svg class="spin" style="width:1.4rem;...">` spinners (`:182`, `:203`, `:241`). 4 inline styles. | h1 `.title` own class. | M |
| police-desk | `police-queue.component.ts` | Thin wrapper (35 lines) over `shared/issue-queue`. Nothing to fix locally. | n/a | S |
| energy-portal | `home`, `generation`, `substations` | 12 raw buttons, 21 inputs (21 hlm, mostly OK). KPI row (`enp__kpi-row`, `enp__kpi-card`, amber/green) and tier badge (`enp__tier-badge`) bespoke. Div-grid tables (`eng__row`, `ess__row`) to `hlmTable`. Date input `home:143`. | h1 1.4 or 1.5rem/800. 8 ad-hoc cards in home. 5, 6 and 4 radii. | M |
| natural-resources | `natural-resources`, `mineral-asset-detail`, `mineral-map` | 10 raw buttons, 11 chip variants, 7 ad-hoc cards, 6 badge-adhoc (`ma-*`). Status chips to `hlmBadge`. | 23 radii in `natural-resources`, h1 contains an icon in-line (`:44`). `.ma-title` 1.4rem. | M |
| mla-command | `shell`, `overview`, `inbox`, `analytics`, `map` | `shell`: raw `<nav class="tabs">` of `<a class="tab">` (`:47-59`) to `hlmTabs` link variant. `map`: `.seg` segmented control (`:34`) to `toggle-group` (missing). 3 raw tables (`.tbl` in overview `:84`, inbox `:70`, analytics `:22`) to `hlmTable`. `inbox` 4 selects (4 hlm uses). | Local `.office-badge`, `.eyebrow`, `.cc-head h1` 1.45rem. KPI is `app-stat-tile`. Loading text `<p class="muted">` instead of skeleton. | M |
| representative | `rep-shell`, `rep-overview`, `rep-queue` | `rep-shell` raw nav tabs (`:44-47`) to `hlmTabs`. 3 raw selects in `rep-queue` (0 hlm). `seat-chip` to `hlmBadge`. `app-stat-tile` OK. | h1 1.5rem/800, `.citizen-link`, `.cc-banner` bespoke. | S |
| constituency-portal | `portal-landing`, `portal-coming-soon`, `portal-not-found` | No form widgets. Own hero and KPI (`pl__kpi`, `.kpi`, `.kpi__n`). Not-found and coming-soon use bespoke centred cards, should use `ui-empty-state`. | 9 radii, `pl__title`. Public-facing, so it should be checked against /issues, not the staff style. | S |
| portal-directory | `portal-directory.component.{ts,html,css}` | 12 ad-hoc cards, 1 input (`hlmInput`). | `.title` 1.3rem/800, 5 radii, 2 shadows. | S |
| department | `department-hub.component.ts` | 6 raw buttons, 4 selects, 4 inputs, 1 textarea (0 ui or hlm). 4 hex (`#9FE1CB`, `#FAEEDA`, `#854F0B` etc. on `.dh-status--*`, `:192-193`). | 15 radii. Status chips should be badge variants with tokens. | M |
| dashboard | `dashboard.component.{ts,html,css}`, `jurisdiction-map` | 18 raw buttons. `view-tab` pair (`dashboard.component.html:158-161`) to `hlmTabs` or `toggle-group`. 35 chip-adhoc (`stat-chip`, `stat-strip`, `chip-value`), 20 ad-hoc cards (`panel-card`). `jurisdiction-map`: 6 buttons, 10 shadows, 13 radii. | 32 radii, 13 shadows. 3 `ui` and 0 `hlm` usages. | L |

### 1c. Admin

| Area | Screen / component | Raw widgets to helm | Visual deviations | Effort |
|---|---|---|---|---|
| admin | `admin.component.{ts,html}` (1766 lines; "Admin console") | 27 raw buttons, 16 selects, 13 inputs, 1 textarea, 1 raw table (`html:126`, with inline `style=` for layout). Tab bar `html:13-45` to `hlmTabs` (nav and in-page content). 3 raw checkboxes (`:761`, `:766`, `:812`) to `hlmCheckbox`. 16 `confirm()` and ~9 `alert()` (see section 2) to `ui-confirm-dialog` and sonner. 6 spinner SVGs (`html:78,206,221,240,260,278,335`) to `hlmSpinner`. `<hr>`-style dividers to `hlmSeparator`. | ~245 inline `style` attrs, 87 radii, 15 hex (Google "G" logo fills `#EA4335`... at `:162` are legitimate brand marks, but `#b4232b/#fbe7e7`, `#0f6b3c/#e6f5ec` at `:350-355` are not). Dozens of ad-hoc pills. | L |
| admin | `admin-industries` (2168 lines) | 14 raw buttons, 14 selects, 22 inputs, 6 textareas (0 ui, 0 hlm). 12 ad-hoc cards, `.spin` SVGs (`html:43,149,176,241,308,412,432,438,486`) to `hlmSpinner` and `ui-button [loading]`. 4 date inputs (`:111,:284,:385,:467`) to date-picker. 2 checkboxes (`:145`, `:408`). English-only strings (not through `i18n.t`: `<h1>Industries Data Desk</h1>`). | Own form CSS (`*.css`). 5 shadows, 1 radius in .ts but more in .css. | L |
| admin | `admin-social-directory` | 11 raw buttons, 16 selects, 15 inputs (16 hlmInput hits, 0 hlmSelect), 6 textareas, `<table>` (`html:25`, inside `.table-scroll`), `<details>` accordion, 4 checkboxes (`:48`, `:52`, `:74`, `:92-94`). | English-only literals. `.check` label custom. | M |
| admin | `admin-social-officials` | 1 button, 4 selects, 6 inputs, 3 textareas, `<table>` (`:63`), 1 checkbox (`:106`). | `.table-scroll` and `.check` duplicated from social-directory. | M |
| admin | `admin-social-feedback` | 3 raw tables (`:47`, `:87`, `:107`), 1 select. | Same. | S |
| admin | `admin-feedback` | 5 buttons, 6 selects, 1 input, 2 textareas (partly `hlm`: 9). | 3 shadows, 6 radii. | M |
| admin | `admin-user-provision` | 8 buttons, 6 selects, 8 inputs (0 ui/hlm), 2 modal-adhoc, `.segmented` (`:62`) to `toggle-group`. 1 `confirm()` (`:565`). | 11 radii. 3 hex. | M |
| admin | `admin-constituency-portals`, `official-contact-links`, `admin-login` | `admin-constituency-portals`: 2 buttons, 1 input (1 ui, 1 hlm). `admin-login`: uses `ui-` (4) and `hlm` but a custom card with radius+shadow. | Minor. | S |

### 1d. Shared components

| Component | Raw widgets to helm | Visual deviations | Effort |
|---|---|---|---|
| `shared/issue-queue/issue-queue.component.ts` (616 lines; used by Police, MLA, Official desks) | 9 raw buttons, 5 selects, 3 inputs. Header and row checkboxes (`:170`, `:180`) to `hlmCheckbox`. Hand-rolled pager. `window.prompt()` at `:560` ("Name this view") to `ui-dialog` with an input. Chips to `hlmBadge`. | 10 radii, 2 shadows. Parallel to `/issues` list but unrelated styling. | L |
| `shared/issues/issue-x-tracker.component.ts` (733 lines) | 8 raw buttons, 1 select (`hlmSelect`), 7 inputs, 1 textarea, 1 raw `<table>`. Already uses `ui-dialog` (good). | 13 radii. Many ad-hoc chip classes. | M |
| `shared/issues/duplicate-suggestions.component.ts` | `window.confirm()` at `:99` to `ui-confirm-dialog`. | n/a | S |
| `shared/issues/duplicate-prompt.component.ts` | 3 raw buttons to `ui-button`. | 4 radii. | S |
| `shared/issues/issue-status-badge`, `sla-chip`, `x-handle-chips`, `report-cta` | Status badge and SLA chip are bespoke badge components; should become thin wrappers over `hlmBadge` variants. `issue-status-badge` has 2 hex. | 1 radius each. | S |
| `shared/engagement/share-button.component.ts` | Hand-rolled modal (`sd-backdrop`, `role=dialog`, own keydown handler `:23-35`) to `ui-dialog`. 5 raw buttons, own `animate-spin`. Own clipboard feedback. | 7 radii, 3 shadows. | M |
| `shared/engagement/follow-button`, `mining-safety-banner`, `safety-helpline-banner` | 1 raw button to `ui-button`. Banners to `ui-alert`. | 1-2 radii. | S |
| `shared/moderation/report-content-button.component.ts` | Panel `role="dialog" aria-modal="false"` (`:54`) to `ui-dialog` or `popover`. Radio (`:66`) to `hlmRadioGroup`. 4 buttons, 1 textarea (to `hlmTextarea`), 1 hex. | 5 radii, 1 shadow. | M |
| `shared/moderation/blocked-accounts.component.ts` | 1 button. Ad-hoc cards. | 3 radii. | S |
| `shared/privacy/privacy-controls.component.ts` | 4 raw buttons. Own `animate-spin` (`:53`, `:98`). Header comment says "no native confirm()" and implements a custom inline confirm step. Use `ui-confirm-dialog`. | 3 radii, 1 shadow. | S |
| `shared/officer-picker/officer-picker.component.{ts,html}` | 5 raw buttons, 1 input. `op-tab` pair to `hlmTabs`. `op-avatar` to avatar primitive. | 8 radii. | M |
| `shared/filter-toolbar/filter-toolbar.component.ts` | `filter-tab` buttons (`:20-24`) to `hlmTabs`/toggle-group. 1 input. | 3 radii. | S |
| `shared/portal-insights/portal-insights.component.ts` | 6 raw buttons, 2 raw tables (`pi-tbl` `:86`, `:125`), 2 inline-style attrs, own `pi-kpi`, `pi-stat-tile`. | 7 ad-hoc cards. | M |
| `shared/portal-geo/portal-geo.component.ts` | 1 raw table (`pg-tbl` `:92`), 1 select, `pg-chip` variants. | | S |
| `shared/portal-geo/district-choropleth`, `shared/charts/*` | `bar-list`, `month-trend` and `svg-donut` use `tokenColor(token, '#fallback')`, so the hex are fallbacks only (acceptable but 3-4 each). | `district-choropleth` 3 radii, 3 shadows. | S |
| `shared/org-tree/org-tree.component.ts` | 6 raw buttons. `member-avatar` to avatar primitive. Expand/collapse to `accordion`/`collapsible` (missing). | 8 radii. | M |
| `shared/department-workforce` | 5 ad-hoc cards, 4 chip variants. | 4 radii. | S |
| `shared/mining-watch/mining-watch-card`, `shared/badges/reputation-badge`, `shared/stats/stat-tile`, `shared/location/map-picker`, `shared/live-contacts` | `stat-tile` scoped CSS with own radius. `reputation-badge` own chip. `map-picker` 2 hex. | | S |
| `shared/scope-switcher`, `shared/portal-shell`, `shared/hub-shell`, `shared/notifications`, `shared/onboarding` | See 1a. | | see 1a |

### 1e. `ui/*` wrappers (status)

| Wrapper | Built on brain/helm? | Notes |
|---|---|---|
| `ui-button` (`ui/button.component.ts`) | Yes, `HlmButton` with variant map. | Only 12 consumer files. 0 in health, finance, police, energy, natural-resources, MLA, dashboard, department. 267+ raw `<button>` remain in scope. Missing `size` input (sm, icon). |
| `ui-card` (`ui/card.component.ts`) | Yes, `HlmCard`/`HlmCardContent`. | Only 4 consumers. Static classes override helm recipe (block layout, no ring) so it is helm "in name". Everything else uses ad-hoc `.card`/`.panel`. |
| `ui-alert` | Yes, `HlmAlert`/`HlmAlertDescription`. | 12 consumers. Status token tones override the helm grid, fine. Not used by the health/finance success or error banners (`hph__alert`, `fp*-alert`). |
| `ui-dialog` | Yes, `HlmDialog*` + `BrnDialogContent`. | Only 3 feature consumers (health-portal-hospitals, energy-generation, issue-x-tracker). 3 other hand-rolled modals remain. |
| `ui-confirm-dialog` | Yes, `HlmAlertDialog*` + `BrnAlertDialog`. | 2 consumers. Hand-rolled in health-people. 14+ `confirm()` calls not migrated. |
| `ui-combobox` | Yes, `BrnAutocomplete` + `HlmAutocomplete*`. | 8 consumers. |
| `ui-empty-state` | Yes, `HlmEmpty*`. | 16 consumers. Overrides helm with unlayered CSS (`.ues*`), i.e. helm in structure only. |
| `ui-skeleton` | Yes, `HlmSkeleton` hostDirective, `bg-(--stone-200)`. | 31 consumers. Used in portals, but "Loading…" plain-text `<p>`s still dominate (about 35 files). |
| `ui-switch` | Brain only (`BrnSwitch`), custom track and thumb classes. | Helm switch is generated but unused. 2 consumers. |
| `hlmInput` (`ui/input.directive.ts`) | Re-export of `HlmInput`. | 25 files. |
| `hlmSelect` (`ui/select.directive.ts`) | **Hand-rolled directive** that copies helm native-select classes onto `<select>`; not the `HlmNativeSelect` component. | 12 files. 95+ raw `<select>` in scope without it (finance, admin, department hub, rep-queue, issue-queue). Not a Brn/Hlm `select` (custom listbox). |
| `ui-password-input` | **Hand-rolled**: raw `<input>` with inline Tailwind classes (`ui/password-input.component.ts:38-ish`), raw show/hide `<button>`. | Should compose `hlmInput` + `hlmInputGroup` + `ui-button`. 1 consumer. |
| `ui/dialog.component.spec.ts`, `primitives.spec.ts` | n/a | Specs exist for dialog and primitives only. |

**Missing wrappers (helm exists, no `ui-*` or directive):** badge, checkbox, radio-group, textarea, label, field, tabs, table, tooltip, popover, dropdown-menu, sheet, pagination, separator, spinner, sonner (toaster not mounted), switch (helm), select (helm), input-group, combobox (helm, superseded by autocomplete).

---

## 2. Every `confirm()` / `alert()` / `prompt()` call site

Native browser dialogs. (`ui/confirm-dialog.component.ts:8,46,82`, `health-portal-hospitals.component.ts:1156` and `privacy-controls.component.ts:23` only mention or implement a method called `confirm`; they are not native calls.)

**In scope (src/app):**

| # | File:line | Call | Replace with |
|---|---|---|---|
| 1 | `shared/issue-queue/issue-queue.component.ts:560` | `window.prompt('Name this view')` | `ui-dialog` with `hlmInput` (+ `hlmField`) |
| 2 | `shared/issues/duplicate-suggestions.component.ts:99` | `window.confirm('Close this report as a duplicate...')` | `ui-confirm-dialog` (destructive-ish) |
| 3 | `pages/department-portal/department-portal-organisation.component.ts:447` | `confirm(warning + designation)` | `ui-confirm-dialog` |
| 4 | `pages/department-portal/department-portal-my-workforce.component.ts:417` | `confirm('Delete this cadre-strength line?')` | `ui-confirm-dialog` tone=danger |
| 5 | `pages/department-portal/department-portal-people.component.ts:271` | `confirm('Revoke ...')` | `ui-confirm-dialog` tone=danger |
| 6 | `pages/department-portal/department-portal-people.component.ts:277` | `alert(error)` | sonner error toast |
| 7 | `pages/admin/admin.component.ts:381` | `confirm(msg)` | `ui-confirm-dialog` |
| 8 | `pages/admin/admin.component.ts:500` | `confirm('Revoke ... police assignment?')` | `ui-confirm-dialog` |
| 9 | `pages/admin/admin.component.ts:503` | `alert('Could not revoke.')` | sonner |
| 10 | `pages/admin/admin.component.ts:553` | `confirm('Revoke ... assignment to ...')` | `ui-confirm-dialog` |
| 11 | `pages/admin/admin.component.ts:556` | `alert('Could not revoke.')` | sonner |
| 12 | `pages/admin/admin.component.ts:561` | `confirm('Grant admin role ...')` | `ui-confirm-dialog` |
| 13 | `pages/admin/admin.component.ts:569` | `alert('Could not grant admin role.')` | sonner |
| 14 | `pages/admin/admin.component.ts:576` | `confirm('Revoke admin role ...')` | `ui-confirm-dialog` tone=danger |
| 15 | `pages/admin/admin.component.ts:584` | `alert('Could not revoke admin role.')` | sonner |
| 16 | `pages/admin/admin.component.ts:594` | `confirm('Grant/Revoke Crime & Safety Insights ...')` | `ui-confirm-dialog` |
| 17 | `pages/admin/admin.component.ts:604` | `alert('Could not update Crime Insights access.')` | sonner |
| 18 | `pages/admin/admin.component.ts:614` | `confirm('Grant/Revoke CM Dashboard access ...')` | `ui-confirm-dialog` |
| 19 | `pages/admin/admin.component.ts:624` | `alert('Could not update CM Dashboard access.')` | sonner |
| 20 | `pages/admin/admin.component.ts:631` | `confirm('Delete user ... cannot be undone')` | `ui-confirm-dialog` tone=danger |
| 21 | `pages/admin/admin.component.ts:641` | `alert('Could not delete user.')` | sonner |
| 22 | `pages/admin/admin.component.ts:733` | `alert('Could not update category.')` | sonner |
| 23 | `pages/admin/admin-user-provision.component.ts:565` | `confirm('Set a new password for ...')` | `ui-confirm-dialog` |
| 24 | `pages/police-portal/police-portal-people.component.ts:697` | `confirm('Revoke ... police portal assignment?')` | `ui-confirm-dialog` tone=danger |
| 25 | `pages/police-portal/police-portal-people.component.ts:705` | `alert('Could not revoke assignment.')` | sonner |

Totals: 14 `confirm()`, 10 `alert()`, 1 `prompt()` in the in-scope tree. The admin console alone holds 10 confirms and 9 alerts, all with hard-coded English (not `i18n.t`).

**Outside the requested scope but same pattern:**
`pages/departments/department-detail.component.ts:863` (`confirm`), `:1086` (`confirm('Delete promise ...')`), `:1091` (`confirm('Delete achievement ...')`).

**Hand-rolled equivalents (not native, but should be shared primitives):**
- Confirm modal: `pages/health-portal/health-portal-people.component.ts:53-60` (`hpp-confirm-*`).
- Toasts: `pages/health-portal/health-portal-people.component.ts:35-50` (`hpp-toasts`), `pages/health-portal/health-portal-hospitals.component.ts:96-100` (`hph__alert--success` banner).
- Inline confirm step: `shared/privacy/privacy-controls.component.ts`.

---

## 3. Wrapper status and unused helm

- **Wrappers built on brain/helm:** `ui-button`, `ui-card`, `ui-alert`, `ui-dialog`, `ui-confirm-dialog`, `ui-combobox`, `ui-empty-state`, `ui-skeleton`, `hlmInput`, `hlmSelect` (helm classes only; not the helm native-select component), `ui-switch` (brain only).
- **Hand-rolled:** `ui-password-input` (raw input and button with copy-pasted classes), `hlmSelect` directive (classes copied from helm native-select), `ui-empty-state`/`ui-card` (helm structure with overrides of the recipe, so the look is the project's, not helm's).
- **Generated helm components with no importer outside `ui/helm`:** badge, checkbox, combobox, dropdown-menu, field, input-group (2 hits only in `ui/` internals), label, pagination, popover, radio-group, select, separator, sheet, sonner, spinner, switch, table, tabs, textarea, tooltip. Some are used inside other helm components (e.g. `popover` by `combobox`/`autocomplete`, `label`, `separator`), but no feature consumes them directly.
- **Sonner toaster is not mounted:** nothing in `app.ts` or the shell renders `hlm-toaster`, and there is no `toast(...)` call anywhere.
- **Wrapper adoption gaps:** `ui-button` 12 files vs about 270 raw `<button>`; `ui-card` 4 files vs about 90 ad-hoc card classes; `hlmSelect` 12 files vs about 100 raw `<select>`.

---

## 4. Cross-cutting patterns that should become one shared component

1. **`ui-page-header`** (eyebrow, h1, Tamil subtitle, actions slot, optional back link). Replaces `fph-head`, `fpd-head`, `fpq-head`, `fps-head`, `fpsp-head`, `fpt-head`, `hph__head/title`, `hpp__head`, `hpi__head`, `enp__head`, `eng__title`, `ess__title`, `fn-heading`, `wa-heading`, `ma-heading`, `wf-heading`, `mr-heading`, `cd-heading`, `el-heading`, `.cc-head`, `.rep-head`, `.pi-heading`, `.hub__head`, and the /issues `.page-head`. Fixes the 1.25 to 1.6rem h1 drift in one place. Effort M, high payoff.
2. **`ui-stat-tile` / KPI strip** (value, label, tone, optional active/filter state, skeleton state). Replaces `app-stat-tile`, `.kpi` (/issues, constituency landing), `enp__kpi-card`, `hph__cockpit-*`, `fn-stat-tile`, `fn-fin-stat`, `mr-kpi`, `.tile` (my-workforce), `pi-kpi`/`pi-stat-tile`, `dashboard .stat-chip/.stat-strip`, `fpq-context__stat`, `.stat` (home, workforce). Extract the /issues `.kpi` as the canonical.
3. **`ui-data-table`** on top of `hlmTable` (sticky header, sort, empty/loading rows, row actions, `table-scroll` wrapper, optional pager via `hlmPagination`). Replaces about 35 raw `<table>` and 3 div-grid tables across department-portal (10), health (3), finance (4), police (2), MLA (3), admin (6), shared (4+).
4. **`ui-filter-bar`** (search + `hlmSelect`s + clear-all + active-filter chips, the /issues `.afc`/`.cat-chip` pattern). Replaces `shared/filter-toolbar`, `hph__filters`, `hpi__*`, issue-queue filters, admin filter rows.
5. **`ui-status-badge`** over `hlmBadge` with semantic variants (pending, reported, resolved, critical, civic, neutral) mapped to the `--status-*` tokens. Replaces `fn-badge-state`, `fps-status-badge`, `status-chip` (mineral), `dh-status--*` (with hex), `hph__stat-pill`, `hph__row-status`, `enp__tier-badge`, `seat-chip`, `office-badge`, `ps__chip`, `sla-chip`, `reputation-badge`, `issue-status-badge`, plus about 100 chip classes. Removes the `#9FE1CB/#FAEEDA/#854F0B` pairs in `department-hub`.
6. **`ui-tab-nav`** (router-link tabs on `hlmTabs`, with icon, count badge, optional group separators). Replaces `ps__nav`, `hub-tabs`, MLA `.tabs`, rep `.tabs`, admin inline tabs, dashboard `view-tab`, `op-tab`, `filter-tab`.
7. **Toast service** (mount `hlm-toaster` once in `app.ts`, wrap in `ToastService.success/error`). Replaces 10 `alert()` calls and the 2 hand-made toast UIs, and gives all save/error feedback one look.
8. **`ConfirmService`** (promise-based wrapper around `ui-confirm-dialog`, so `if (!await confirm.ask(...)) return;` is a one-line swap for the 14 native `confirm()` calls). Without this, every call site needs a template and a signal.
9. **Loading/empty/error trio** (`ui-skeleton`, `ui-empty-state`, `ui-alert`) as a single `ui-async-state` wrapper. About 35 files use plain "Loading…" text and 12 hand-made spinners.
10. **Form row** (`hlmField` + `hlmLabel` + `hlmInput/Select/Textarea` + error text) to replace `hph__field`, `.fpsp-field`, admin `.field`, `.check` labels, and per-file label CSS.
11. **Pager** on `hlmPagination` (issue-queue, health-issues, admin lists, portal-geo).
12. **Chart theming:** `tokenColor(token, '#fallback')` is repeated in `bar-list`, `month-trend`, `svg-donut`, `health-portal-home`. Centralise into a theme helper so hex literals exist once.
13. **`ui-avatar`** (initials) for the shell user card, org tree, officer picker.

---

## 5. Spartan components missing from `ui/helm` that these screens need

| Need | Where used today | Spartan item |
|---|---|---|
| Segmented control / toggle group | MLA map layer `.seg`, `.segmented` (user provision), dashboard `view-toggle`, `mview-toggle` | toggle-group / toggle |
| Accordion / collapsible | org-tree expand, `<details>` in admin-social-directory, collapsible panels | accordion / collapsible |
| Breadcrumb | none present, but deep portals (`/mla`, department sub-pages, mineral detail) lack one | breadcrumb |
| Avatar | shell user card, org-tree member, officer picker | avatar |
| Progress | finance progress bars (`fpd`, `fps`, `fpsp`), health occupancy bars, police perf bars, `bar-list` rows | progress |
| Calendar / date-picker | 9+ native `type="date"` inputs (mineral-assets, energy-home, admin-industries) | calendar + date-picker |
| Command palette | no current user, but the admin console has long selects (users, departments) that fit `command` | command (partly covered by `autocomplete`) |
| Data table (TanStack) | sort and paging on all list tables | data-table recipe over `table` |
| Scroll area | sidebar nav, `table-scroll`, notification list | scroll-area |
| Hover card / tooltip usage | about 49 `title=` attributes act as tooltips | tooltip exists in helm, unused |
| Skeleton table | n/a | covered by `skeleton` |
| Stepper / wizard | admin provisioning, report flows | not in spartan; candidate to build in `ui/` |
| Kbd / Badge group | minor | optional |

Already generated, so no new generation is needed: tabs, table, badge, checkbox, radio-group, textarea, label, field, dropdown-menu, popover, sheet, pagination, tooltip, spinner, sonner, separator.

---

## 6. Suggested sequence

1. Add the missing `ui-*` wrappers around already-generated helm pieces (badge, checkbox, radio-group, textarea, field/label, tabs, table, tooltip, spinner, pagination, dropdown-menu/popover, sheet) and mount the toaster. Add `ToastService` and `ConfirmService`. (M)
2. Extract `ui-page-header`, `ui-stat-tile`, `ui-status-badge` and `ui-data-table` from the /issues CSS. Switch `portal-shell` and `hub-shell` first, since they carry chrome for every portal. (M-L)
3. Remove all native dialogs (section 2). Admin first (19 sites). (M)
4. Per-portal passes: finance (L), admin (L), health (L), dashboard (L), department-portal (M), energy, police, MLA, natural-resources (M each).
5. Finally migrate `/issues` and `shared/issue-queue` onto the shared components so it is no longer the odd one out, and add a lint rule or grep CI gate for raw `<table>`, `<select>`, `confirm(`, `alert(` and hex colours.
