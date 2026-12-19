# Design system — Step 4b: the admin console onto spartan/ui

Branch `ui/ds-step4b-admin` (base `main` 8c40d130 = step 3c, PR #203). Every
admin page now uses `ui-page` + `ui-page-header` (one `<h1>`), the helm / ui
primitives, and one shared admin tab bar. Content, API calls, permissions and
the meaning of every action are unchanged; every action that had a confirm
still has one.

**ui-lint:** 1,070 → **584** counts (−486). Every file in scope is at **0**
except `layout/shell.component.html` (9) and `shared/onboarding/welcome-chooser`
(4) — see *Left alone*.

## Shared pieces

| Piece | What |
|---|---|
| `pages/admin/admin-nav.component.ts` (`app-admin-nav`) | One helm link-tab bar on every admin page (real links, one `aria-current="page"`, dividers between console · content desks · data desks; scrolls in one row at 390 px). Console sections are deep-linkable: `/admin?tab=moderation`, `?tab=police`, … (was in-memory state; Back/refresh lost the tab). Replaces three bespoke back-links / breadcrumb bars. |
| `pages/admin/admin.i18n.ts` + `I18nService.extend()` | The 413 new admin-only Tamil strings live in a **lazy** dictionary each admin page registers (`injectAdminI18n()`), not in the eager `translations.ts` — putting them there grew the initial bundle by 7.9 kB gz and crossed the 1.5 MB budget. The eager `TA` wins on overlap. |
| ConfirmService / ToastService | All 17 native `confirm()`/`alert()` in admin are gone. Confirms state *who* and *what* ("Revoke admin role? — Arun Prakash — They lose access to the admin console."); revokes, removes and deletes use the destructive variant. Successes and failures are toasts (the server's message as the description). |

No admin flow used `prompt()`, so no `PromptService` was needed.

## Per page

| Page | What changed |
|---|---|
| **Users** `/admin` | Search (`?q=`) + sortable, **paged** `ui-data-table` (15/30/60, `?page=`); helm avatars; sign-in and role badges (the base `user` role is no longer shown on every row — "Citizen" when alone); the five per-row buttons → one **Manage** helm dropdown menu (role toggles + destructive "Delete user"). Brand-coloured Google/Apple SVGs (hex) → neutral badges. |
| **Flagged content** | `ui-list-card`s (type, flag-count, public/hidden/deleted badges, reasons, "last flagged"); Hide (outline), Remove (destructive), Dismiss (ghost); paged; `ui-async` loading / empty / error + Retry. All labels translated (were English-only). |
| **Officials / Representatives / Police** | Assignment forms → helm card with labelled `hlmSelect`/`hlmInput`, spinner on submit, validation as a critical notice; lists → dense list cards with badges and a destructive Revoke; paged; empty states. |
| **Issue categories** | Form → helm card (2-col grid, helm checkboxes, sub-field rows with labelled fields); rows → helm cards with an `aria-expanded` disclosure; severity translated; Activate/Deactivate → toast. |
| **Data & Sync** | Task cards on helm card; Run → outline button + spinner; result → `ui-notice` (resolved / warn / critical). |
| **User provisioning** `/admin/users/new` | Segmented helm toggle groups for mode and account type; labelled fields; `ui-password-input`; result / errors as notices; user picker as list cards; reset-password native confirm → ConfirmService. |
| **Public feedback** `/admin/feedback` | Stat tiles; labelled filters; queue rows with status badges; `ui-pager`; reading pane on helm card; "Saved" → toast. |
| **X directory / X handles / X feedback** | Stat tiles (X handles: selectable, filter by status); paged sortable `ui-data-table`s; helm editors; filter chips; ~130 untranslated literals on the directory now translated. |
| **Industries Data Desk** | Stat tiles, helm line tabs for the panels, helm forms, candidate list cards with evidence notices, URL-paged lists; bespoke CSS 1,222 → 103 lines; the page had **no i18n at all** — now translated. |
| **Constituency portals** | Stat tiles, search + Live/Off chips in the URL, list cards with `ui-switch`, `ui-pager`. |
| **Admin login** `/admin-login` | Rebuilt like `/login`: brand mark over one helm card whose header is the page `<h1>` (there was none), critical notice for errors, labelled fields, spinner. **`shared/auth-form.css` deleted** (nothing else used it). |
| **Moderation (shared)** | `report-content-button`: hand-rolled `role="dialog"` panel → `ui-dialog` with a helm radio group; `blocked-accounts`: helm button, tokens. |
| **Leftovers** | `core/share` (22 hex) and `core/theme` (2 hex): the colours already resolve from live tokens at draw time; the hex fallbacks were unreachable. `follow-button`, `share-button` → `hlmBtn` (follow failures were silent → toast). `core/issues` hits were `style=""` inside comments. |

## Bugs fixed

- **Police officer list never rendered**: `GET /admin/police-officers` returns
  `{ assignments: [...] }` but the client typed it as an array; the list was
  empty/garbled and enrolling threw (`slice is not a function`) before the UI
  updated. Fixed in `PoliceService.listOfficerAssignments` (client only).
- **Revoking an MLA/MP had no confirm and swallowed errors** (officials and
  police both asked). Now confirms (destructive) and toasts.
- **Sync results showed every `note` as "Warning:"** — an informational note
  (e.g. "snapshot imported") now reads as Done; only `warning` is a warning.
- Admin tabs were in-memory: refresh/Back/links always landed on Users → `?tab=`.
- Provisioning: confirming a reset after switching the selected user would
  reset the *new* user's password; now aborts if the selection changed. Five
  option lists failed silently → one toast.
- Industries: zoneless writes without `markForCheck` (CSV loaded from a file did
  not render until the next unrelated change); Reject now asks first.
- Constituency portals: failed load showed an empty list; failed toggle
  silently reverted → Retry / error toast.
- Feedback desk: `page.items.some` without a null guard.
- X feedback: switching status briefly showed the old rows with the new
  actions → skeleton.
- Search icons overlapped the placeholder on three admin pages.
- `/admin/social/officials` overflowed the page at 390 px; `/admin/industries` overflowed on main at every width.
- Missing `<h1>` on `/admin-login`; the admin console's sub-pages each had a
  different header/back-link pattern.
- Test hygiene: `meta.service.spec` now clears `<head>` in `beforeEach` — the
  unit-test runner is non-isolated, and depending on file scheduling a `<title>`
  left by an earlier spec made it fail (service untouched).

## Bundle size (production build, vs main 8c40d130)

| | main | branch | |
|---|---|---|---|
| Initial total (est. transfer) | 270.00 kB | 270.06 kB | +0.06 kB (`I18nService.extend`, police list mapping) — no admin code or strings in the initial bundle. Putting the admin strings in `translations.ts` would have made it 277.9 kB and broken the 1.5 MB budget. |
| `styles.css` | 174.04 kB | 174.00 kB | −0.04 kB |

Lazy route chunks (gzip -9): admin console 20.5 → 21.8 kB (+1.2), feedback
8.3 → 7.8 (−0.5), X directory 13.3 → 14.5 (+1.2), X feedback 4.5 → 4.5, X
handles 4.8 → 5.5 (+0.6), constituency portals 3.5 → 3.8 (+0.4), industries
15.7 → 15.9 (+0.2), provisioning 6.7 → 7.4 (+0.7), admin login 3.1 → 2.3
(−0.8); `report-content-button` now its own 2.7 kB chunk (helm dialog) instead
of riding in the 32.6 kB issue-detail chunk. The admin Tamil dictionary is one
shared lazy chunk (11.9 kB gz) loaded only on admin routes.

## Screenshots

Production build served statically; `/api` proxied to a **local** backend +
PostGIS (docker, seeded locally: 19 users, a flagged issue + idea, 7 feedback
messages, assignments created by the flows). Nothing touched production.
Headless Chrome over CDP, 390 via `Emulation.setDeviceMetricsOverride`.

Full matrix: 15 pages × 1440/390 × EN/தமிழ் × light/dark = **120 captures**,
checked: **exactly one `<h1>`, no horizontal overflow and no console errors
on all 120** ([matrix.json](after/matrix.json)). The first pass caught
`/admin/social/officials` overflowing at 390 (206 px EN / 341 px தமிழ்; the
table's implicit grid track grew with it) — fixed. On main the same pages have
no `<h1>` on `/admin-login` and overflow on `/admin/industries` (62 px at 1440,
130 px at 390).

Committed: 1440 light EN, 1440 dark EN, 1440 light தமிழ், 390 light EN, 390
light தமிழ் in `after/` (e.g. `after/users-1440-light-en.webp`); 1440 light
EN/தமிழ் and 390 light EN from main in `before/`; key flow states in `flows/`
(confirm, destructive
confirm, toast,
Manage menu, தமிழ் confirm).

Pages: `users`, `moderation`, `officials`, `representatives`, `police`,
`categories`, `sync` (`/admin?tab=…`), `provision`, `feedback`, `x-directory`,
`x-officials`, `x-feedback`, `industries`, `portals`, `admin-login`.

## Interactive flows

`flows/flows.json` — **34/34** pass on the production build against the local
stack: admin password login (bad password → notice; good → console); user
search in the URL; paging; Make admin (dialog → Cancel changes nothing →
confirm → toast + badge); Revoke admin (destructive dialog → toast); grant
Crime Insights / CM Dashboard; Delete user (destructive, "cannot be undone");
assign official / representative / police (toasts, listed; revokes ask first);
police validation notice; moderation Hide + Dismiss (confirms, toasts, empty
state); category deactivate/activate toasts + edit form; provisioning create
(result notice) + reset-password confirm; a translated confirm in தமிழ்.

## Checks

`npm run build`, `npm test` (38 files, 183 tests; +3 in
`pages/admin/admin-step4b.spec.ts`), `npm run ui:lint` (baseline lowered),
`npm run tokens:check`, `npm run api:check`, `node --test
scripts/ui-lint/ui-lint.test.mjs` — all pass.

## Left alone / follow-ups

- **`layout/shell.component.html` (9) and `welcome-chooser` (4)**: both are in
  the initial bundle and `hlmBtn` (+ tailwind-merge, ~21 kB gz) is not — it
  loads lazily today. Converting them would grow every first load; they need a
  lighter initial-bundle button first.
- `ui-password-input` has untranslated "Show/Hide password" aria labels and
  strength labels.
- The share dialog is still the bespoke two-pane dialog (buttons are helm).
- Behaviour additions for review: confirms on revoking a representative and
  on rejecting an industries candidate.
