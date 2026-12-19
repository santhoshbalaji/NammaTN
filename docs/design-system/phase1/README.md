# Design-system migration — Phase 1: spartan/ui foundation

Branch `ui/spartan-foundation` (stacked on `chore/angular-22`).

**Goal of phase 1:** make spartan/ui the component layer **without any visual
change**. Pages were not touched; the `src/app/ui/*` primitives keep their
selectors and inputs and now run on spartan brain + helm internally.

## What changed

| Primitive (public API unchanged) | Now built on |
|---|---|
| `hlmInput` | helm `HlmInput` itself (brain `BrnInput`), recipe re-skinned to the tokens |
| `hlmSelect` | helm `classes()` merge, native-select recipe on the tokens (directive form, so `ngModel`/`(change)` on native `<select>` keep working) |
| `ui-button` | helm `hlmBtn` (brain `BrnButton`), `buttonVariants` re-skinned per rules.md §3 |
| `ui-dialog` | helm `hlm-dialog` (brain `BrnDialog` → CDK dialog: focus trap, Esc, backdrop, focus restore, scroll block) |
| `ui-confirm-dialog` | helm `hlm-alert-dialog` (`role="alertdialog"`), backdrop/Esc report `cancelled` |
| `ui-combobox` | brain autocomplete (`BrnAutocomplete` + ActiveDescendantKeyManager) in a helm popover |
| `ui-switch` | brain `BrnSwitch` / `BrnSwitchThumb`, kept *controlled* (snaps back if the parent refuses) |
| `ui-skeleton` / `ui-card` / `ui-alert` / `ui-empty-state` | helm `hlmSkeleton` / `hlmCard` / `hlmAlert` / `hlmEmpty*` slots |

Generated (not yet adopted by pages): tabs, badge, table, pagination, tooltip,
sonner, field, label, checkbox, radio-group, textarea, dropdown-menu, popover,
sheet, separator, select, spinner, input-group, autocomplete, combobox — all
under `src/app/ui/helm/`, themed through the token mapping in
`src/styles/spartan-theme.css`.

## Screenshots

Production build served statically, public read-only API data, 1440×1000,
headless Chrome, `prefers-reduced-motion`. **Before** = `chore/angular-22`
(identical to `main`, see below); **after** = `ui/spartan-foundation`.

| Screen | Light before / after | Dark before / after | Pixel diff |
|---|---|---|---|
| `/welcome` | before · after | before · after | 0.00% |
| `/issues` | before · after | before · after | 0.00% |
| `/hospitals` | before · after | before · after | 0.00% |
| `/police` | before · after | before · after | 0.00% |
| `/departments/finance` | before · after | before · after | 0.00% |
| `/report` (form, `hlmInput`/`hlmSelect`) | before · after | before · after | 0.00% |
| `/report`, title input focused | before · after | before · after | 0.00% |
| `ui-dialog` ("Hold officials accountable on X", `/issues/135`) | before · after | before · after | 0.00% |
| `ui-combobox` (`/workforce`, typed "heal") | before · after | before · after | 0.00% |

Pixel diffs were measured on the lossless PNG captures (pixelmatch,
threshold 0.1); the files committed here are WebP re-encodes to keep the repo
small. The Angular 22 build was also compared against `main`: 0.00% on every
screen.

### Regressions found and fixed during the comparison

- **Dialog line-height (1–2 px shift):** helm's content recipe carries
  `text-sm`, which left a 22.86 px line-height after the font size was
  restored. Pinned `line-height: 1.5` on the panel.
- **Dialog focus ring:** brain/CDK focused the overlay container on open and
  the app-wide `:focus-visible` rule drew a crimson frame. `autoFocus` now
  targets the panel, as before.
- **Combobox panel offset:** helm's popover default `sideOffset` is 6 px; the
  old panel sat 4 px below the input.
- **`aria-describedby` wiped:** brain's `BrnFieldControlDescribedBy` host-binds
  `aria-describedby` and would have dropped page-supplied values on
  `hlmInput`. The helm input now exposes it as an input (merged with field
  ids); `hlmSelect` doesn't use it.
- **Escape cleared the combobox:** brain resets the value on Escape while the
  panel is closed; the wrapper swallows that case so Escape only closes the
  panel (old contract).

## Not covered visually

`ui-switch` and `ui-confirm-dialog` only appear on staff pages behind sign-in,
so they are covered by unit tests instead (`src/app/ui/primitives.spec.ts`:
switch controlled/refused, confirm/cancel/Escape/backdrop, combobox filter /
pick / Escape, button + input attributes).

## Cost

Global stylesheet 69.4 kB → 142.8 kB raw (11.8 → 20.2 kB transfer): the brain
preset (CDK overlay CSS, tw-animate-css, state variants) plus utilities for
every generated helm component — Tailwind scans `src/app/ui/helm`, so the not
yet adopted components already contribute their classes.
