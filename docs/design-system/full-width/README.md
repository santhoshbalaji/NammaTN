# Full-width pages

A live audit (1920px viewport, shell content column 1600px; 1680px cap at
2560) found four page families that did not fill the content column the way
the directory, dashboard and map pages and `/issues/:id` do. This round
puts them all on the full width. Desktop and mobile were both checked.
(The captures are not stored in the repo.)

| Was | Pages | Fix |
|---|---|---|
| A · detail pages capped at 1152px, centred | hospital, police station / office, Assembly, Minister, district, department + public record, waterbody, substation, quarry, heritage site, heritage timeline | `ui-detail-page`: cap removed. The main column takes the rest; the rail stays 17.5–21rem (20–24rem at ≥1600px). |
| B · old generic `ui-page` capped at 1152px | /makkal-arangam, /feedback, /design-system | Makkal Arangam on `ui-dashboard-page`; /feedback on the new `ui-form-page`; /design-system `ui-page width="full"`. |
| C · 736px centred prose column | /about, /privacy, /terms, /disclaimer | New `ui-prose-page`: header aligned left, prose ≤ 52rem (≈72ch) aligned left, right rail. |
| D · 720px centred form | /report | New `ui-form-page`: form in the main column, context rail. |

Left unchanged on purpose: /welcome, /login, /admin-login, not-found.

## New patterns (`src/app/ui/layout/`)

- **`ui-form-page`**: slots `.fp-head`, `.fp-notice`,
  `.fp-body > .fp-main + .fp-rail` and `.fp-after`.
  - The form card fills the main column. `.fp-field` caps a field at
    `--fp-field-max` (46rem); `.fp-wide` uses the full card (category tiles).
  - The rail drops below the form under 1024px. `.fp-only-wide` and
    `.fp-only-narrow` choose where a block shows: duplicate suggestions sit
    in the rail on desktop and next to the constituency field on phones.
  - `.fp-submit` is at least 44px tall on phones.
- **`ui-prose-page`**: slots `.pp-head` and
  `.pp-body > .pp-main + .pp-rail`.
  - The rail holds context panels first, then the TOC last. On desktop the
    rail stretches to the body height so the TOC sticks.
  - Under 1024px the rail drops below the prose. The rail TOC is hidden, and
    `.pp-toc-narrow` (a collapsible TOC) shows at the top instead.
- **`ui-toc`** ("On this page"):
  - It takes a static `items` list, so it is prerender-safe and never
    scrapes the DOM.
  - Each link is a real `path#id` href. A click scrolls to the section and
    focuses it. In collapsible mode it collapses first, then scrolls.
  - The section in view gets `aria-current="location"` from an
    IntersectionObserver (client only).
  - The collapsible variant uses helm `hlmCollapsible` with a trigger at
    least 44px tall.
- **`LAYOUT_TA`** (`layout.i18n.ts`) is a lazy page-level Tamil dictionary,
  so the initial bundle is unchanged.
- Both patterns are demonstrated on `/design-system`.

## Per page

- **Detail pages**: full width. Header actions are at least 44px on phones.
  The rail stacks under the main column under 1024px, as before.
- **/makkal-arangam**:
  - Header: the primary action is "Submit an idea". Signed in, it focuses the
    title field; signed out, it goes to sign-in.
  - Main column: the idea box (title and department side by side, detail
    below), then "Top citizen ideas" (`ui-list-card`, upvote, pager).
  - Rail: "Open consultations" (list cards, support/oppose, pager) and "How
    it works".
  - URL paging (`page/size` and `cpage/csize`) is unchanged.
- **/feedback**:
  - The form card is the main column; the message and contact fields keep
    the 46rem measure.
  - Rail: "The right place" and "Not public by default".
  - The history list sits under the body.
- **/report**:
  - Header is `ui-page-header`. Rail: "Where your report goes" (the live
    classification plus the independence disclosure), "How community
    verification works" (hidden for women-safety reports), and similar issues
    nearby.
  - On phones the disclosure stays at the top of the form, and the similar
    issues appear after the constituency field.
  - Unchanged behaviour: deep-link prefills, the duplicate check (#216),
    drafts, the map picker, category tiles, sensitive mode and submission.
- **Legal pages**:
  - Breadcrumb, then the header aligned left. Prose ≤ 52rem aligned left.
  - Rail: "Legal documents" (current document marked) and a sticky "On this
    page" built from each section's `id`.
  - On phones: a row of document tabs (≥44px) and a collapsible "On this
    page". The document text is unchanged.
- **/about**:
  - The text is unchanged: sole developer, independence, funding, no company affiliation.
  - Rail: "At a glance" (the three facts) and "Contact" (email, feedback and
    the emergency note).
  - No TOC: the page is short, so the spec's "facts as rail panels" option
    applies.

## Audit: page column width / available, before → after (EN, light)

| Page | Pattern (before → after) | 1920: column / available | 2560: column / available |
|---|---|---|---|
| `/hospitals/1280` | ui-detail-page → ui-detail-page | 1152 → **1600** / 1600 | 1152 → **1680** / 1680 |
| `/police/stations/1430` | ui-detail-page → ui-detail-page | 1152 → **1600** / 1600 | 1152 → **1680** / 1680 |
| `/police/offices/18` | ui-detail-page → ui-detail-page | 1152 → **1600** / 1600 | 1152 → **1680** / 1680 |
| `/assemblies/sriperumbudur` | ui-detail-page → ui-detail-page | 1152 → **1600** / 1600 | 1152 → **1680** / 1680 |
| `/government/ministers/c-joseph-vijay` | ui-detail-page → ui-detail-page | 1152 → **1600** / 1600 | 1152 → **1680** / 1680 |
| `/districts/chennai` | ui-detail-page → ui-detail-page | 1152 → **1600** / 1600 | 1152 → **1680** / 1680 |
| `/departments/health` | ui-detail-page → ui-detail-page | 1152 → **1600** / 1600 | 1152 → **1680** / 1680 |
| `/departments/health/dashboard` | ui-detail-page → ui-detail-page | 1152 → **1600** / 1600 | 1152 → **1680** / 1680 |
| `/water-resources/1` | ui-detail-page → ui-detail-page | 1152 → **1600** / 1600 | 1152 → **1680** / 1680 |
| `/energy/substations/1` | ui-detail-page → ui-detail-page | 1152 → **1600** / 1600 | 1152 → **1680** / 1680 |
| `/natural-resources/assets/3` | ui-detail-page → ui-detail-page | 1152 → **1600** / 1600 | 1152 → **1680** / 1680 |
| `/heritage/srivilliputhur-andal-temple` | ui-detail-page → ui-detail-page | 1152 → **1600** / 1600 | 1152 → **1680** / 1680 |
| `/heritage/timeline` | ui-detail-page → ui-detail-page | 1152 → **1600** / 1600 | 1152 → **1680** / 1680 |
| `/makkal-arangam` | ui-page → ui-dashboard-page | 1152 → **1600** / 1600 | 1152 → **1680** / 1680 |
| `/feedback` | ui-page → ui-form-page | 1152 → **1600** / 1600 | 1152 → **1680** / 1680 |
| `/report` | app-report-issue → ui-form-page | 1600 → **1600** / 1600 | 1680 → **1680** / 1680 |
| `/about` | ui-page → ui-prose-page | 736 → **1600** / 1600 | 736 → **1680** / 1680 |
| `/privacy` | ui-page → ui-prose-page | 736 → **1600** / 1600 | 736 → **1680** / 1680 |
| `/terms` | ui-page → ui-prose-page | 736 → **1600** / 1600 | 736 → **1680** / 1680 |
| `/disclaimer` | ui-page → ui-prose-page | 736 → **1600** / 1600 | 736 → **1680** / 1680 |
| `/design-system` | ui-page → ui-page | 1152 → **1600** / 1600 | 1152 → **1680** / 1680 |

/report was already a full-width host, but its form was 720px. Now the form
fills the main column (about 1190px at 1920), next to a 22rem rail.

Full matrix: 21 pages × 2560 / 1920 / 1440 / 768 / 390 × EN / தமிழ் ×
light / dark = 420 captures before and 420 after. After:

- every capture has exactly one h1;
- no capture has horizontal overflow;
- no capture logged a console error;
- every page fills the content column at ≥1440px.

## Flows tested locally (no submissions)

The production build was served locally, with `/api` proxied read-only
(only GET/HEAD; writes get a 403). 53 of 53 checks passed:

- **/report**:
  - deep link `?category=&acId=` selects the category and the seat;
  - the rail shows the classification;
  - 3 similar issues in the rail at 1920, and after the constituency field
    at 390 (the other copy is hidden);
  - the map picker opens;
  - the draft is saved on in-app navigation and restored;
  - a category tile click selects;
  - the submit button is ≥44px at 390.
- **/feedback**: rating, category and the message counter work; the rail sits
  right at 1920 and below at 390; submit is ≥44px.
- **/makkal-arangam**: the idea box, both panels with their empty states, and
  a primary action ≥44px at 390.
- **Legal**:
  - a TOC click updates the hash and lands the section at the top;
  - the TOC stays stuck in view and marks the current entry;
  - a `#fragment` deep link lands on its section;
  - at 390 the collapsible opens, jumps below the sticky top bar and
    collapses again.
- **Detail**: the department Overview → Public record tab works; the rail is
  right at 1920 and below at 390.

## Bundle

- Initial bundle: 772.41 kB raw, the same as main.
- Lazy chunks added: `ui-form-page` 2.0 kB, `ui-prose-page` 1.9 kB,
  `ui-toc` 6.1 kB, `LAYOUT_TA` 4.6 kB.
- Lazy page chunks that grew: /report +2.6 kB, Makkal Arangam +2.0 kB, legal
  layout +1.4 kB, /design-system +6.3 kB.
