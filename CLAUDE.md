# NammaTN — engineering guidelines for AI-assisted development

## UI widgets — spartan/ui IS the design system

**Rule: feature code is built ONLY from the spartan/ui layer — helm components
(`@spartan-ng/helm/*`, generated into `src/app/ui/helm/`) on spartan brain
(`@spartan-ng/brain`), plus the page patterns and services in `src/app/ui/`.
Never ship native or hand-rolled widgets (raw `<button>`/`<select>`/`<input>`/
`<textarea>`/`<table>`, datalist, one-off chips/tiles/modals/dropdown panels,
`confirm()`/`alert()`/`prompt()`) and never copy a page's CSS to "match" it.
The look lives in the tokens + helm recipes, so every component already looks
like /issues.** Live reference of everything below: **`/design-system`**
(public, noindex, not in the sitemap or the sidebar) —
`src/app/pages/design-system/`.

- **Stack:** [spartan/ui](https://spartan.ng) 1.9 on Angular 22 + Tailwind 4.
  Brain is the npm dependency `@spartan-ng/brain` — behaviour (ARIA, focus,
  keyboard, CDK overlays, CVA). Helm is **generated source** in
  `src/app/ui/helm/<name>/`, imported as `@spartan-ng/helm/<name>` (tsconfig
  `paths`) — the styling, ours to edit (that is the spartan model). The
  spartan CLI is NOT in package.json (see *Adding a helm component*). Toggle has a `segment` variant (solid
  brand-fill selected: List|Map, map layer switches). Generated: accordion, alert, alert-dialog,
  autocomplete, avatar, badge, breadcrumb, button, calendar, card, checkbox,
  collapsible, combobox, command, date-picker, dialog, dropdown-menu, empty,
  field, hover-card, input, input-group, label, native-select, pagination,
  popover, progress, radio-group, scroll-area, select, separator, sheet,
  skeleton, sonner, spinner, switch, table, tabs, textarea, toggle,
  toggle-group, tooltip. Use them directly in feature code
  (`<button hlmBtn>`, `<input hlmInput>`, `<span hlmBadge variant="pending">`,
  `<div hlmToggleGroup>`, `<hlm-tabs>` …).
- **Page patterns (`src/app/ui/`, composed only from helm + tokens; signal
  inputs, OnPush, WAI-ARIA, JSDoc header with usage):**
  `ui-page` (content width: full / default 72rem / narrow 60rem / prose),
  `ui-page-header` (eyebrow, title, Tamil tagline, description, `[meta]` /
  `[actions]` slots; `level` 1|2|3 — see *Headings*), `ui-panel` (titled
  section card with count + `[actions]`),
  `ui-stat-tile` (value + label, status tone incl. `fix`, icon, trend;
  `selectable` = pressed filter button, `controlled` + `(press)` when the
  host decides — the /issues row), `ui-filter-chips` (toggle-group chip row:
  single/multiple, icon + count, scrolls; `controlled` + `(picked)`),
  `ui-filter-tag` (applied-filter chip: removable / locked / link),
  `ui-notice` (civic left-bar note on helm alert; muted/warn/critical/brand/
  resolved; `boxed` = full hairline box; `--nt-*` spacing hooks),
  `ui-list-card` (badges, title link, 2-line description, meta row,
  `[media]` / `[aside]` slots, `asideWide`), `ui-pager` (keyset
  first/prev/next/last + per-page on helm pagination), `ui-data-table` (helm
  table + sort + helm pagination, client or server paged, `uiCell`
  templates), `ui-record-row` (`li`: one office or person — `[mark]`, `kind`,
  `[name]`, sub lines, `[links]`; several links per row are fine),
  `ui-async` (loading skeleton / empty / error with retry),
  the editable table (`src/app/ui/editable-table.ts`: `tr[uiEditableRow]`
  edit/saving state + Escape-cancels, `input[uiCellInput]` in-cell inputs,
  `ui-row-edit-actions` Edit → Save/Cancel + row error — the Finance Portal
  editors).
  Directory / list pages (a searchable, filterable list of records — the
  /issues list column without the map) → `ui-directory-page` +
  `ui-directory-toolbar` + `ui-result-count`
  (`src/app/ui/directory-page.component.ts`): header · notice · KPI strip
  (no icons; tone only for a status) · chips · toolbar (search left, selects
  right, Near me / sort last) · count · `dp-grid` (`places` 3 cols /
  `people` 2 cols of `ui-list-card`: `photo`/`initials`, `[stats]`,
  `chevron`) · `ui-pager`. Hub tabs use a level-2 header with no eyebrow.
  ALL-CAPS source data is shown via `displayCase` (`src/app/ui/display-text.ts`).
  Older wrappers keep their APIs: `hlmInput`, `hlmSelect` (native select
  directive), `ui-button`, `ui-dialog`, `ui-confirm-dialog`, `ui-combobox`
  (select-with-suggestions / autocomplete), `ui-switch`, `ui-skeleton`,
  `ui-card`, `ui-alert`, `ui-empty-state`, `ui-password-input`.
- **Feedback = services, never native dialogs.** `ToastService`
  (success/error/info, sonner), `ConfirmService.ask({ title, message?,
  confirmLabel?, cancelLabel?, destructive? }): Promise<boolean>` (helm
  alert-dialog, translated OK/Cancel defaults; destructive for revoke /
  remove / delete, and the message says who and what) and
  `PromptService.ask({ title, label, … }): Promise<string | null>` (helm
  dialog + one labelled input — the in-app `prompt()`). All render from the
  single `ui-feedback-outlet` mounted (deferred, SSR-safe) in `app.ts` — don't
  mount another toaster. Callers pass already-translated text (`i18n.t(...)`).
  Page-owned modals use `ui-dialog` (or `hlm-dialog` for a custom layout, as
  the share dialog does); menus/panels use helm `dropdown-menu` (actions
  only) or `popover` (anything with a field in it).
- **Headings.** Exactly one `<h1>` per page: `ui-page-header` renders it
  (`level` 1, the default). Under a shell that already owns the `<h1>` — the
  department/finance/health/police portals (`app-portal-shell` brand
  heading) — page headers use `[level]="2"`; sections below are `<h2>`/`<h3>`
  in order. `ui-list-card` titles are `role="heading"` at `level` 3.
- **Pagination.** Server lists that page by offset/limit without a total →
  `ui-pager` (keyset first/prev/next/last + per-page). Client-side lists →
  `urlListState()` + `pageSlice()` (`src/app/ui/list-query.ts`: page, size,
  search and filters in the URL; filter the WHOLE dataset, render the slice)
  with `ui-pager`. Tables → `ui-data-table` (numbered helm pagination). Any
  list that can exceed one screen is paged — never render unbounded lists.
- **Initial bundle.** `hlmBtn` (and every helm piece built on `classes()`)
  pulls tailwind-merge — measured +21.5 kB gzip on first load. Code that is
  eagerly loaded (the shell, `app.ts`, theme toggle) uses **`uiBtn`**
  (`src/app/ui/ui-btn.directive.ts`: the same variant classes from
  `helm/button/src/lib/hlm-button.variants.ts`, no merge — don't add utilities
  that fight the variant). Anything heavier there goes behind `@defer`
  (`on idle`, plus `when …` if a click must open it): the notification bell
  popover and the first-run chooser do this, with a `uiBtn` placeholder.
  Report the initial-bundle and /welcome-prerender delta in every UI PR.
- **Tokens & scales.** Colours: `design-tokens/tokens.json` →
  `_tokens-generated.css` + `design-tokens.css`; `spartan-theme.css` aliases
  spartan's variables onto them (`--primary: var(--brand-fill)`, `--accent:
  var(--surface-hover)` — hover is neutral, rules.md §2). The /issues look is
  locked as scales in tokens.json `scale` → `--ds-*` vars → Tailwind
  utilities: radius `rounded-ds-sm|md|lg|pill` (0.5 / 0.7 / 0.9rem / pill),
  type `text-ds-headline|page-title|section-title|card-title|stat|body|
  label|meta|tagline|micro` (size + weight + line-height), `shadow-ds-xs|md`, spacing
  `p-/gap-ds-2xs…2xl`; spartan `--radius` = `--ds-radius-sm`. helm's class
  merge knows these names (`helm/utils/src/lib/hlm.ts`). Never put a colour
  literal in theme files — add a token. Dark mode is free; the `dark:` variant
  is bound to `[data-theme='dark']` (ThemeService), not `.dark`.
- **Guardrail: `npm run ui:lint` (CI, STRICT).** Scans every feature file
  (src/app minus `src/app/ui/**` and specs; .ts/.html/.css) for raw
  button/select/input/textarea/table (a tag with no `hlm*`/`brn*`/`ui*`
  directive attribute), hex colours, `confirm(`/`alert(`/`prompt(`, inline
  `style="` (comments count — don't write `style=""` in a comment). **Any
  violation fails** — there is no baseline and no exception list (it reached
  0 in design-system step 5; `--update`/`--init` refuse). Fix the code.
- **Adding a helm component:** install the generator temporarily —
  `npm i -D --no-save @spartan-ng/cli@1.9 && npx ng g @spartan-ng/cli:ui <name>`
  (never commit it to package.json: its Nx/ts-morph tree fails `npm audit`;
  `components.json` points it at `src/app/ui/helm`). The generator rewrites
  tsconfig.json / tsconfig.app.json — keep only the new `paths` entry. Then
  re-skin per rules.md (tokens only, neutral hover, crimson selected, ds
  radius/type utilities) and mark edits `// NammaTN re-skin`; add a demo to
  `/design-system`. If feature code needs a stable API, wrap it in
  `src/app/ui/` first. New user-facing strings in a wrapper go through
  `i18n.t()` (helm's built-in English labels, e.g. sr-only "Close", must be
  passed translated).
- **Overriding helm styles:** classes written on the element win helm's
  `classes()`/tailwind-merge; unlayered component CSS beats helm utilities
  (they live in Tailwind's `utilities` layer). Overlays render in the CDK
  overlay container (`z-index: 2000`, above Leaflet) — style overlay content
  via classes on the panel, not `:host` descendants.
- **History:** `docs/design-system/README.md` indexes the audit and the
  phase-1 → step-5 reports (what moved, bundle deltas). Never commit screenshots
  to the repo — review captures stay outside git (attach to the PR instead).

## Other standing conventions

- **Colors are token-driven.** No hex literals in components except where a
  template must alpha-compose (`accent + '14'`) — and then the value must
  mirror a token, with a comment saying which.
- **Palette: crimson brand + slate accent.** The gold accent was retired
  because crimson + gold is a party pairing. Never reintroduce gold/yellow
  (or saffron, or black paired with the red) as brand chrome. Errors and
  negative numbers use `--status-critical-*`, never the brand.
  `npm run tokens:check` (a CI gate) fails if the retired gold values come
  back.
- **Zoneless app.** Async mutations of plain ngModel-bound fields need
  `ChangeDetectorRef.markForCheck()`.
- **i18n:** every user-facing literal goes through `i18n.t('English key')`
  with a Tamil entry in `src/app/core/i18n/translations.ts`. Config-array
  labels use `label`/`labelTa` pairs.
- **API changes:** any edit to `backend/api/openapi.json` requires
  `npm run api:gen` (regenerates web + iOS + Android clients) — CI's drift
  gate fails otherwise. Backend routes ↔ spec drift is tested by
  `go test ./cmd/server/` (use `-count=1`).
- **Go code must be `gofmt`-clean** — CI gates on it.
- **Data sources:** official government sites (tn.gov.in, ASI, UNESCO,
  HR&CE) are the source of truth; on conflict, the government site wins.
  Avoid drift-prone facts (fee amounts, phone numbers) in seed data.
