# NammaTN Design System — Rules

The operating rules for the **near-white × brand crimson** system. Source of truth:
`design-tokens/tokens.json` (→ `npm run tokens:gen` → [`_tokens-generated.css`](./_tokens-generated.css)),
[`design-tokens.css`](./design-tokens.css), [`maps-design-tokens.css`](./maps-design-tokens.css),
[`spartan-theme.css`](./spartan-theme.css). **Living reference: `/design-system`** — every
helm component, every `src/app/ui` pattern and the token scales, in light/dark × EN/தமிழ்.
(The static `mock-*.html` / `tokens-preview.html` pages were retired in design-system step 5.)
Component rules — which primitive to use, the strict `ui:lint`, headings, pagination, the
initial-bundle `uiBtn` — live in the repo's `CLAUDE.md` → "UI widgets".

> **North star:** *Near-white is the system, crimson is the punctuation.* Clean near-white
> and cool light-grey own ~90% of every screen; **brand crimson red** is spent like a precious
> ingredient and **slate** is its rare, cool companion. The mood is **light, crisp, civic** —
> hierarchy comes from light/shade + whitespace + soft shadow + hairline borders, not from
> coloring backgrounds. Palette tone reference: nammakasa.in (clean white surfaces,
> cool-grey borders, red highlights). The gold accent was retired (crimson + gold is a party
> pairing); slate balances the crimson. NammaTN is non-partisan — no party logos/branding.

---

## 1. Color roles

| Role | Token family | Used for |
|------|-------------|----------|
| **Near-white / light cool-grey** | `--surface-*`, `--stone-*` | EVERY surface + chrome: page, sidebar, headers, bands |
| **Pure white** | `--surface-card` / `--surface-raised` | a **focused** surface: cards, modals, popovers, map tooltips |
| **Cool grey stone** | `--stone-*`, `--text-*`, `--border-*` | all text, borders, neutral hover/selected tints |
| **brand crimson** (brand) | `--brand-*` | accent ONLY: buttons, links, active states, focus, **controls**, map pins/highlights, choropleth data |
| **Slate** (civic) | `--civic-*` | secondary accent: civic CTAs, tags, highlights — **slate fills carry DARK text** |
| **Status** | `--status-*` | functional civic state only (blue/teal/amber/green/orange/red) — independent of brand |

**Hard rule:** crimson/slate are **never a large surface / background**. Chrome is near-white / cool-grey.
Never paint a page, sidebar, card, row, or nav background with `--brand-*` / `--civic-*`
(small badges, pins, the choropleth data scale, and map highlights are the only exceptions).

---

## 2. Interaction states — THE rule

**Hover is neutral.** Surfaces and *unselected* controls — rows, nav, cards, filter chips,
pickers, segmented toggles, secondary / ghost buttons — use `--surface-hover` on hover (a
light cool-grey). **Never a red/slate wash on hover.** The one exception: a *solid* button
(`--brand-fill` / `--civic` / `--brand-soft`) darkens its own fill on hover, staying inside
its color family — that's the button's state, not a hover wash.

**Match the hover / selected tint to the surface it sits on.** The near-white sidebar uses a
slightly deeper step of cool grey for hover (`--sb-bg-hover`) and a gentle `--sb-text-hover`.
The **selected** sidebar item reuses that hover tone (`--sb-active-bg`) and relies on **crimson
text + a 3px crimson bar** to read as selected — the background stays subtle, not a brighter pill.

**Selected is crimson, where the context calls for it:**

- **Controls** (filter chips, category / severity pickers, segmented toggles): the selected
  option reads crimson —
  - soft / outline pill → `--control-selected` (light red) + crimson border (`--brand`) +
    crimson text (`--brand`), semibold;
  - primary / active filter (e.g. "All sectors") → solid `--brand-fill` + white text.
- **Surfaces** (list rows, nav items): the selected item stays a neutral tint
  (`--surface-selected`) **+ a crimson accent** (crimson text and/or a 3px crimson indicator bar).
  Red does **not** fill the surface.

> **Why:** crimson is reserved for **commitment** — the chosen thing — not for the transient
> hover affordance. Neutral hover everywhere keeps surfaces calm; a crimson *selected* state
> marks intent. Selecting *into* red is fine; hovering *into* red is not.

---

## 3. Buttons (flat — no shadow)

| Variant | Fill | Text | Hover |
|---------|------|------|-------|
| **Primary** | `--brand-fill` (deep crimson) | white | `--brand-fill-hover` |
| **Civic CTA** | `--civic` (slate) | **dark ink** (`--civic-fg`) | `--civic-hover` |
| **Secondary** | white + `--border-strong` | `--text-primary` | `--surface-hover` (neutral) |
| **Soft** | `--brand-soft` (light red) | `--brand` | `--brand-soft-hover` |
| **Ghost** | transparent | `--text-secondary` | `--surface-hover` (neutral) |

Radius `rounded-lg` (the `.hlm-btn` base) / `rounded-md` for `sm`/`xs`; pill only for chips and
marketing CTAs. Buttons are **flat**. In code these are the helm button variants
(`helm/button/src/lib/hlm-button.variants.ts`): `default` (primary), `secondary`, `outline`,
`ghost`, `destructive` (status-critical, never the brand), `link` — via `hlmBtn`, or `uiBtn` in
the initial bundle.

---

## 4. Accessibility

- Body / label text ≥ **4.5:1** (WCAG AA); large or bold text ≥ 3:1.
- **Slate is light — white text FAILS on it.** Slate fills (`--civic`) use **dark ink**
  (`--civic-fg`). For slate-coloured *text or icons* use only the deep slate `--text-civic`
  (`--civic-800`, #475569, 7.6:1 on white) — never `--civic` / `--civic-hover` as text.
- **Crimson `--brand` (#A00000) on white ≈ 8.4:1** — good for links/labels. Primary-button fill
  is the deeper `--brand-fill` (#7A0000, 11.5:1 with white).
- **Dark mode** lifts the brand to #EB5A5A (5.7:1 on the page, 5.0:1 on cards); the old
  `--brand-500` (#D63B3B) was only 4.2:1.
- Status hues are preserved and independent of brand. Brand crimson (#A00000) is kept distinct
  from `--status-critical` red (#DC2626) — one is the deep brand, the other a brighter functional
  error. **Errors, overspend and negative numbers use `--status-critical-*`, never the brand.**
- Neutrals are cool grey (Tailwind-gray family), never beige.

---

## 5. Maps

- **Terrain is near-white cool-grey** (canvas = `--terrain-canvas`, water = muted grey-teal) so
  the red highlights and choropleth are the only saturated things on the map. Matches nammakasa.in.
- **Choropleth = crimson sequential scale** (`--map-fill-1..5`) — the *one* place red fills an
  area, because it encodes **data**, not chrome.
- District **hover** = light-red highlight; **selected** = stronger red highlight + crimson
  boundary (the maps resolve `--brand-*` through `tokenColor()`).
- Qualitative / division fills = muted earthy **categorical** palette (`--map-cat-1..8`).
- Status / office pins keep functional hues (resolved pin stays **green**); chrome (tooltips,
  zoom controls) = white floating + neutral hover.

---

## 6. Typography · spacing · elevation

- **Fonts:** Plus Jakarta Sans (UI), Noto Sans Tamil (Tamil), system mono.
- **Voice:** bold, expressive display headings + quiet, lighter body; all-caps,
  letter-spaced micro-labels for eyebrows / stat labels.
- **Muted text is surface-relative.** Use `--text-muted` (stone-400) on **white / card**
  surfaces; use `--text-muted-warm` (stone-500, a darker step — legacy name, now cool-grey) on
  the light-grey bands / sidebar where the lower contrast needs it.
- **Spacing:** 4px grid. Roomy card padding (16–24px); generous section gaps.
- **Radius:** 8–16px (cards 12–16, buttons/inputs 8).

### 6a. The /issues scale (spartan/ui default look)

The /issues board is the reference look. Its geometry is locked as scales in
`design-tokens/tokens.json` → `scale` (→ `--ds-*` in `_tokens-generated.css` →
Tailwind utilities in `src/styles.css`). Helm recipes and the `src/app/ui`
patterns use these; new code should too.

| Scale | Utility | Value | Used for |
|-------|---------|-------|----------|
| radius sm | `rounded-ds-sm` | 0.5rem | controls, rows, pager buttons (spartan `--radius`) |
| radius md | `rounded-ds-md` | 0.7rem | stat tiles, thumbnails, muted notes, popovers |
| radius lg | `rounded-ds-lg` | 0.9rem | cards, tables, empty states |
| radius pill | `rounded-ds-pill` | 9999px | chips, badges, bars |
| headline | `text-ds-headline` | 1.5rem / 700 | detail / form page `h1` (issue detail, report) |
| page title | `text-ds-page-title` | 1.25rem / 700 | page `h1` |
| section title | `text-ds-section-title` | 1rem / 700 | section heads |
| card title | `text-ds-card-title` | 1rem / 650 | list-card titles |
| stat | `text-ds-stat` | 1.3rem / 700 | KPI numbers |
| body | `text-ds-body` | 0.86rem / 400 | descriptions, table cells |
| label | `text-ds-label` | 0.82rem / 600 | chips, toggles, tabs |
| meta | `text-ds-meta` | 0.78rem / 500 | meta rows, notes, breadcrumbs |
| tagline | `text-ds-tagline` | 0.75rem / 600 | Tamil tagline, "9h ago" |
| micro | `text-ds-micro` | 0.72rem / 600 | badges, tile labels, eyebrows |
| shadow | `shadow-ds-xs` → `shadow-ds-md` | `--shadow-xs` / `--shadow-md` | card rest → hover |
| space | `p-/gap-ds-2xs…2xl` | .25 · .45 · .6 · .8 · 1 · 1.5 · 2rem | tile gap (xs), card padding (md), gutters (lg) |

Borders are 1px hairlines (`--border-default`; `--border-soft` inside cards;
`--border-strong` only on hover/interactive). The only coloured left bar is the
civic notice (3px `--civic`). Live catalogue: `/design-system`.
- **Elevation:** neutral, soft, used sparingly. Cards lean on hairline border + whitespace;
  modals/popovers use shadow. White = "this surface is elevated/focused."

---

## 7. Token discipline

- **`design-tokens.css` is the SINGLE source of truth for every raw color value.** All
  primitives live there — the UI palette and the map-domain primitives (§1f). **To change *any*
  color, edit this file and nothing else.**
- **Role-named ramps:** the brand ramps are `--brand-50…950` (crimson) and `--civic-50…900`
  (slate) — named by role, never by hue, so a palette change is a `design-tokens/tokens.json`
  edit + `npm run tokens:gen`. The functional/success greens (`--status-green-*`) and the earthy categorical
  (`--earth-green`) are SEPARATE.
- **`maps-design-tokens.css` holds NO raw color values** — every `--map-*` color token is a
  `var()` reference to a primitive in `design-tokens.css`. It must load *after* `design-tokens.css`.
- **Never hardcode** hex/rgb/hsl in components — use tokens. Documented exceptions only:
  `PARTY_COLORS`, the Google-OAuth logo, `tokenColor()` canvas fallbacks. Guard: `scripts/audit-hex.sh`.
- **JS/canvas/Leaflet need literal strings** — resolve tokens at runtime via
  `tokenColor('--x')` (`src/app/core/theme/token-color.ts`), never hardcode.
- Namespaces: surfaces → `--surface-*`; text → `--text-*`; borders → `--border-*`;
  brand → `--brand-*`; civic → `--civic-*`; **controls → `--control-*`**; status → `--status-*`;
  maps → `--map-*` (all `var()` refs).
- **Unused tokens get deleted.** Step 5 removed 113 custom properties nothing read (old
  spacing/weight/z scales, map label/motion tokens, heat overlays). Before adding a token, use
  an existing one or a `--ds-*` scale; `--chart-*` / `--sidebar-*` in `spartan-theme.css` stay
  (spartan's theme contract for future helm components).

---

## 8. Quick do / don't

**Do**
- Near-white / cool-grey surfaces; white cards that pop via hairline border + soft shadow.
- Neutral hover on **everything** (rows, nav, cards, chips, pickers, toggles, buttons).
- Crimson **selected** state on chips / pickers / toggles (light-red fill, or solid `--brand-fill` + white).
- Crimson as a *thin accent* (text / 3px bar) on neutral selected rows & nav.
- White text on deep crimson; **dark** text on slate; flat buttons. Red map highlights.

**Don't**
- Use red/slate on **hover** anywhere — hover is always neutral cool-grey.
- Red/slate-fill a row / nav / card / page background.
- White text on slate (fails AA); merge brand crimson with status-critical red; use the brand for errors.
- Warm/beige neutrals — neutrals are cool grey.
