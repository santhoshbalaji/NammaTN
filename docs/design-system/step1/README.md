# Design system — Step 1: lock the /issues look into spartan + foundation

Branch `ui/ds-step1-foundation` (base `main` 2d6398d9). Why: the two audits in
[`../audit/`](../audit/) — 19 of 30 helm packages had no consumers, every
page re-implemented its own header / stat tile / chip row / card / pager, and
30 native `confirm()`/`alert()`/`prompt()` calls remained.

**Decision (owner):** spartan/ui *is* the design system. The /issues look is
encoded into the tokens + helm recipes, not extracted as page CSS. This step is
the foundation only — **no feature page was migrated**.

## What changed

| Area | Change |
|---|---|
| Tokens | `design-tokens/tokens.json` → new `scale` block (radius sm/md/lg/pill = .5/.7/.9rem/pill · 9 type roles · shadow xs/md · space 2xs…2xl), generated as `--ds-*` into `_tokens-generated.css` by `tokens:gen` (native outputs unchanged). Tailwind utilities `rounded-ds-*`, `text-ds-*`, `shadow-ds-*`, `p-/gap-ds-*` in `src/styles.css`; helm's tailwind-merge taught the names; spartan `--radius` → `--ds-radius-sm` (same 0.5rem as before). |
| Helm (new) | toggle, toggle-group, accordion, collapsible, breadcrumb, avatar, progress, scroll-area, hover-card, calendar, date-picker, command — generated with the temporary CLI, re-skinned (`// NammaTN re-skin`). |
| Helm (re-skin of unused recipes) | badge (pill, micro, status-tone variants), card (hairline, ds-lg, shadow-ds-xs), table, tabs (line variant = crimson text + bar), sonner radius. |
| Feedback | `ToastService`, `ConfirmService` (Promise&lt;boolean&gt;, queued, destructive variant, translated OK/Cancel) rendered by one `ui-feedback-outlet` mounted in `app.ts` inside `@defer (on idle; when …)` — SSR/prerender-safe. |
| Patterns | `ui-page`, `ui-page-header`, `ui-stat-tile`, `ui-filter-chips`, `ui-notice`, `ui-list-card`, `ui-data-table` (+ `uiCell`), `ui-async`. |
| Reference | `/design-system` (public, `noindex`, not in sitemap/sidebar; nginx `$spa_route` updated). Every helm component + pattern, light/dark + EN/தமிழ் toggles, usage snippets. |
| Guardrail | `npm run ui:lint` ratchet + `scripts/ui-lint/baseline.json` (today's counts), wired into CI next to `tokens:check`. |
| Docs | CLAUDE.md UI section rewritten; rules.md §6a (the scale table); audits copied to `docs/design-system/audit/`. |

## Screenshots

Production build served statically (prerendered HTML, else `index.csr.html`),
`/api` replayed from one recorded cache so before/after see identical data,
headless Chrome, `prefers-reduced-motion`. **Before** = `main` 2d6398d9,
**after** = this branch. Pixel diff = pixelmatch (threshold 0.1) on the PNG
captures; committed files are WebP re-encodes.

### Existing pages — must be identical

| Screen (1440 px) | Before / after | Pixel diff |
|---|---|---|
| `/issues` | before · after | 0.000% |
| `/welcome` | before · after | 0.000% |
| `/government/police` | before · after | 0.000% |
| `/hospitals` | before · after | 0.000% |
| `/districts` | before · after | 0.000% |

Extra checks (not committed, same harness): full-page captures of the five
pages, `/issues` dark, `/login` (`ui-card`) and `/report` (`hlmInput` /
`hlmSelect`) — all 0.000%. (A later full-page re-run showed 0.04% on
`/welcome` and 0.002% on `/issues`: the live "9h" → "10h" relative timestamps
ticking over between captures, not a rendering change.)

### `/design-system`

| | Light EN | Light தமிழ் | Dark EN | Dark தமிழ் |
|---|---|---|---|---|
| 1440 px | view | view | view | view |
| 390 px | view | view | view | view |

Interactions: destructive confirm ·
toasts (dark) ·
dropdown menu (தமிழ்) ·
dialog (dark).

## Differences in existing wrapper components

None visible on the compared public pages. Two fixes touch the shared
destructive tone, which only appears behind sign-in (`ui-button
variant="destructive"`, `ui-confirm-dialog tone="danger"`):

- **Destructive button label colour.** helm's `text-destructive-foreground`
  had no Tailwind colour mapping, so the label inherited the page ink (dark on
  red in light mode). It is now `--destructive-foreground` — white in light
  mode, and dark ink in dark mode, where white on the lifted `#F26464` was only
  ~2.9:1.

## Cost

Global stylesheet 142.9 kB → ~169 kB raw (20.2 → ~22.9 kB transfer). Tailwind
scans `src/app/ui/helm`, so the newly generated components contribute their
utilities. Main bundle +5.7 kB (the deferred outlet trigger, ConfirmService
and the extended tailwind-merge config). The `/design-system` chunk is lazy.

## Dependencies

- **`ngx-scrollbar` ^19.1.5** (runtime) — added by the spartan generator for
  `scroll-area`; peers `@angular/* >=20`. `npm audit --omit=dev`: 0
  vulnerabilities.
- `@spartan-ng/cli` was installed `--no-save` only while generating; it is not
  in `package.json` / the lockfile.
