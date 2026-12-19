# Round 5: consistent staff portals and admin console

Branch `ui/consistent-staff-portals` (captured against `main` 85a262e3, rebased onto 3cd32e75 = + PR #214's red report CTA, after rounds 1–4:
[map pages](../map-pages/README.md), [directory pages](../directory-pages/README.md),
[dashboard pages](../dashboard-pages/README.md), [detail pages](../detail-pages/README.md)).
This is the last round of the page-by-page pass. It covers the staff portals
(Department, Health, Police, Energy, Finance, HRM and NRD views), the MLA
command centre, the representative workspace, the CM dashboard, the hospital
workspace, the admin console and the signed-in citizen pages. /issues is still
the reference, and every change applies a pattern from rounds 1–4. Only one
small pattern was added: the `contained` mode of `ui-map-page`, used for staff
work queues and maps.

Role gating, fail-closed scope logic, API calls and payloads, write flows and
party labels are unchanged. No SEO file was touched.

Screenshots are not stored in the repo (owner rule). The before/after captures
(71 surfaces × 1440/390 × EN/தமிழ் × light/dark), the flow screenshots and one
side-by-side composite per surface are kept outside git, under the session
scratchpad at `…/scratchpad/round5/{before,after,compare,flows}/`.

## Shared pieces

| Piece | What changed |
|---|---|
| `app-portal-shell` | **One header-action order for every portal:** a context control (projected, e.g. the Finance financial year) · language · theme · notifications · Citizen view · account (name + Sign out). The theme toggle was only on the Police portal, and it is now built into every portal. The hand-rolled bell popover (absolute panel, no Escape, no outside click) is replaced by the citizen shell's `app-notification-bell` (helm popover). The section nav is now `ui-tab-nav` (link tabs without icons, `queryParamsHandling="preserve"`, per-tab `exact`). Role and scope chips and the crimson Police header are kept. |
| `ui-map-page` `contained` (**new mode**) | The /issues board inside a staff portal's padded, scrolling column. It uses page scroll with no list gutter, and the rail is a rounded card that sticks under the portal header. Used by the issue queue, the portal maps and the MLA map. It is shown on `/design-system`. |
| `app-issue-queue` (Department, Energy, Police, enforcement) | Moved from map **left** / list right to the /issues order: list column (header with *Export CSV* as the action · saved-view chips + *Save current view* · filter bar with **sort last** · `1–25 issues` count + select-all · cards · pager) and the map rail on the right. It now reads `?districtId=`, `?status=` and `?sla=` on load (see Bugs). |
| `app-portal-insights` (all four portals) | `ui-dashboard-page`: level-2 header with a description, `db-kpis`, and every section a `ui-panel` (trend, pipeline donut with its built-in `ui-chart-legend`, backlog, issue mix, district benchmark, satisfaction). The satisfaction caveat is a `ui-source-note` in the panel foot. The highways road-class card is a panel. |
| `app-portal-geo` (all four portal maps) | `ui-map-page contained`: KPI strip (total · open · breached · on the map), the layer toggles as chips, then the *District map* choropleth and *Top hotspots* table as panels. The issue map is in the rail, with **Districts by open issues** (`ui-rank-panel`, the /issues Hotspots card) under it; pressing a row opens that district's queue. |
| `editable-table` → `uiActionsCell` (**new directive**) | Pins the actions column (`th` and `td`) to the right edge of `hlmTableContainer`: sticky, card surface, a hairline on its left edge, and the editing tint inside an editing row. Used by the Finance departments, quarterly and trends grids, the Department portal *Financials* and *Workforce* grids, and the `/design-system` demo. |
| `staff.i18n.ts` (lazy) | The new Tamil strings are registered through `injectStaffI18n()` (the `I18nService.extend` pattern), so the eager dictionary and the initial bundle do not grow. |
| `ui-tab-nav` | `UiTab.exact` was added for route tabs whose link is a prefix of the others (the portal root, `/mla`). |

### Composition rules for staff pages

- **One h1 per page.** Inside a portal it is the shell's brand title. A view's header is `ui-page-header [level]="2"`, and its panels are level 3. A record opened inside a portal (issue detail) uses an h2 title. A standalone staff page (admin, CM dashboard, /hospitals/:id/manage, /rep, profile, notifications) owns its h1.
- **No eyebrows, and no icons in headings, tabs or KPI tiles.** The eyebrows *Administration*, *Finance Portal · Home*, *Representative*, *MLA Command Centre*, *Restricted · CM & ministers* and *Government Workspace · Confidential* were removed. The page's title and role chips already say this.
- **KPI tiles** use `db-kpis` / `mp-kpis` with `ui-stat-tile wrap`. Colour is used only for a status (pending, verified, resolved, critical). Brand-red first tiles, green "rates", red deficits, the median resolution time and bribe totals are now neutral. "Breached" is always `critical` (it was `disputed` on some pages).
- **Tabs** are `ui-tab-nav` link tabs. In-page tabs became `?tab=` query tabs, so Back, Forward and deep links work. A URL with no `?tab=` shows the first tab.
- **Work queues and maps** use `ui-map-page contained`. **Lists** use `ui-directory-page`. **Dashboards and registries** use `ui-dashboard-page` + `ui-panel`.
- **ALL-CAPS data** (hospital names such as "KATHIVAKKAM UHP", MLA/MP names on the home page) goes through `displayCase` / `| displayCase`. Uppercase micro-labels were changed to sentence-case labels.

## Per portal / page

| Area | Change |
|---|---|
| **Portal shell** (Department, Health, Police, Energy, Finance, constituency portal) | Header order, helm bell, theme toggle on every portal, `ui-tab-nav` section tabs (no icons). |
| **Department portal: Home** | `ui-dashboard-page`. KPI strip, then *Service levels* (`ui-panel` with its own strip), *Triage queue* (panel with count and *Open the issue queue*), *By category* + *Map of your jurisdiction* (panels in `db-grid`, *Open the map*). |
| **Department portal: Issues / Enforcement** | Shared queue on the /issues layout (above). |
| **Department portal: Insights / Map** | Shared insights and map (above). |
| **Department portal: Organisation, Financials, Workforce, Water assets, Mineral assets, Cadre, People, Financial roll-up** | `ui-dashboard-page` + `db-head`. KPI containers moved to `db-kpis`. Editable grids have the pinned actions column. |
| **Department portal: Monsoon readiness** | Bare `<h3>` sections and the card became `ui-panel`s. *Median resolution* is neutral. |
| **Department portal: Workforce roll-up (HRM)** | `db-kpis` (no brand first tile). *AIS cadre by department* and *Consolidated cadre matrix* are panels (the filter is in `[actions]`). |
| **Department portal: Eligibility (HRM)** | The registry is a panel with a count, and the filter is in `[actions]`. |
| **Health portal: Home** | `db-kpis` without tile icons. Uppercase sub-labels were changed to sentence case. |
| **Health portal: Hospitals** | `ui-directory-page`: header (+ *Add hospital*) · type chips · *needs attention* applied tag · `ui-directory-toolbar` (search · district · **sort last**) · `ui-result-count` · 2-column card grid · pager. Names use `displayCase`. URL state is unchanged. |
| **Health portal: Issues** | The status chips and sort moved out of the header. The `7 total · 7 open` badge pills became a KPI strip (Total · Open · High severity · Resolved), with the status chips under it. The toolbar is search · severity · district · category · **sort last**, with a `N of M issues` count. *Conversation* / *Post official response* labels are no longer ALL CAPS. Hospital names use `displayCase`. |
| **Health portal: People** | Helm in-page tabs with icons became `ui-tab-nav` `?tab=officers|managers`. *Current officers* is no longer ALL CAPS. |
| **Health portal: Insights / Map** | Shared. |
| **Hospital workspace** (`/hospitals/:id/manage`, `/health-portal/hospitals/:id`) | The title uses `displayCase` (it was "KATHIVAKKAM UHP"). Standalone pages get the round-4 breadcrumb Hospitals › name › Manage (with an h1 while loading); inside the portal, "Back to hospitals" is kept. Tabs are `?tab=` link tabs, with the doctor count as the tab count. KPI tiles have no icons, and the ★ glyph is a lucide star. |
| **Police portal** | Home: `db-kpis`, and *Resolution rate* is neutral. Queue, insights and map are shared. Crime insights: in-page tabs became `?tab=` link tabs, the eyebrow was removed, and tiles use `db-kpis`. The theme toggle now comes from the shell. |
| **Energy portal** | Home: `db-kpis` without tile icons, and *Renewable share* is neutral. Substations, generation and people are on `ui-dashboard-page`. Queue, insights and map are shared. |
| **Finance portal** | Home: no eyebrow. *Departments with data · last updated by* is now the header's `ui-source-note`. Deficit tiles are neutral. The editor links are chevron cards. State position: the four bare `<h2>` sections (which sat at the wrong level under the view's h2) are `ui-panel`s. Departments, quarterly and trends: **the actions column is pinned** (backlog). Schemes and trends: no eyebrow. |
| **MLA command centre** (`/mla`) | The header keeps the seat name and *Office view*. The icon link tabs became `ui-tab-nav`. Overview: `db-kpis`. Map: map left / 15rem list right became `ui-map-page contained` (KPI strip, layer chips with the ward count, *Densest clusters* panel with the hotspot caveat in its foot, *Wards by open issues* rank panel under the map). The *Wards* chip is no longer disabled at 0; choosing it explains that there are none. |
| **Representative** (`/rep`) | No eyebrow. Tabs are `ui-tab-nav`, and the portal notice moved under the tabs (the header → tabs → notice order). |
| **CM dashboard** | No eyebrow. `db-kpis`. |
| **Portal directory** (`/portal`) | No eyebrow. |
| **Admin console** (all tabs) and its desks | No eyebrows. `app-admin-nav` tabs and section headings have no icons. **Role badges show labels** (*Hospital manager*, *Health department*, *District health officer*, *Finance*, *Energy*, *Police*), not raw codes such as `hospital_manager`. *Industries Data Desk*: helm in-page tabs became `?tab=` link tabs with counts, and uppercase fact labels were removed. *Public feedback*, *X directory*, *X handles*, *X feedback*, *Constituency portals*, *Provisioning* are on `ui-dashboard-page` with brand-red tiles neutral. |
| **Signed-in home** (`/`) | Heading icons removed. MLA and MP names use `displayCase`. Uppercase labels were changed to sentence case. |
| **/profile · /contributions** | Helm in-page tabs became `ui-tab-nav` **route** tabs (`/profile` ⇄ `/contributions`, so Back and Forward work). The four card sections are `ui-panel [level]="2"`. |
| **/notifications** | `ui-directory-page`: header, push notices as `dp-notice`, list, pager. |
| **Notification bell** | *Turn on desktop alerts* uses the lucide bell icon instead of the 🔔 emoji (backlog). |
| **`/design-system`** | New demo: *app-portal-shell · ui-map-page contained · staff work queue* (rules + a contained queue with chips, filter bar with sort last, count, cards, pager, map slot, rank panel) and a snippet. The editable-table demo and snippet use `uiActionsCell`. |

## Bugs fixed

1. **Finance department grid: Save/Cancel were off-screen at laptop width** (backlog). The actions column is now sticky. Verified at 1280: the grid overflows sideways, Save sits at x = 1191 inside the 1200 px container edge, and editing and saving a row works.
2. **Two `<h1>`s on every portal issue page** (`/department-portal/issues/:id` etc.: the portal brand plus the issue title). The title is an h2 inside a portal, and the public page is unchanged. Reproduced in all 8 "before" states.
3. **The insights "Open queue" action and the portal-map district click did not filter the queue.** They passed `?districtId=` / `?districtName=`, and the queue read neither. The queue now seeds district, status and deadline from the URL, and the map passes the district id.
4. **Admin users table showed raw role codes** (`hospital_manager`, `health_dept`, `health_district`, `police`, `finance`, `energy`).
5. **ALL-CAPS hospital names** in the hospital workspace title, the health issues list and detail, and the health hospital directory.
6. **ALL-CAPS labels** (*CONVERSATION*, *POST OFFICIAL RESPONSE*, *CURRENT OFFICERS*) and uppercase micro-labels on staff pages.
7. **In-page tabs lost their state** on refresh, Back and links (health people, crime insights, hospital workspace, industries desk, profile). They are now URL tabs.
8. **The portal bell popover** did not close on Escape or an outside click. It is now the helm popover.
9. **Theme toggle missing** on four of the five portals.
10. **Untranslated staff queue labels in Tamil:** the default queue labels ("All statuses", "All categories", the empty text) and the SLA chip ("Breached · 16d over", "Due in 2d", "On time (10d)", "No deadline") were English on the Department and Energy portals.
11. Found while testing: the new query-param tabs did not return to the first tab when Back removed `?tab=`. Fixed before the captures.

## Verification

- `npm run build` (production): no budget warnings. The only warning is leaflet "not ESM", the same as main.
- Unit tests: 46 files, **242 tests**, all pass. This includes the new `src/app/ui/patterns-staff.spec.ts`: shell tabs without icons, header-action order, `exact` tabs, `contained` map page, `uiActionsCell`, queue deep links, and STAFF_TA not overlapping TA.
- `npm run ui:lint` reports **0** (strict). `npm run tokens:check` and `npm run api:check` are OK.
- **Local stack:** PostGIS 16 in Docker plus the Go API, seeded on boot. There were 204 synthetic issues (24 in the Kancheepuram seat), and the local admin was given every staff role plus Department (PWD, NRD, HRM, Health, Energy, Home, Finance, Highways), MLA (Kancheepuram, portal enabled), health-district and police-state assignments. **Local DB only; nothing touched production.** Production builds of main and of the branch were served by a small static server that proxied `/api` to the local API. Headless Chrome was driven over CDP. 390 px used `Emulation.setDeviceMetricsOverride`. The MLA pages ran on `kancheepuram.localhost`.
- **Captures:** 71 surfaces × {1440, 390} × {EN, தமிழ்} × {light, dark}, before and after. In the "after" set, every page has exactly one h1 and there is **no horizontal overflow at 390**. The only console errors are harness artefacts, and main shows the same ones: the local API's rate limiter answered some requests with **429** when three browsers ran at once. One composite per surface is in `compare/`.
- **Flows** (`flows/flows.json`): **19/19 pass** against the local stack:

| Flow | Result |
|---|---|
| Queue layout | List left, map rail right, sort select last, 25 cards |
| Queue status filter | *Verified* filter: every card is Verified |
| Queue paging | Next → `26–50` |
| Act on issues | Select a card → bulk *Acknowledge* → toast "1 updated." |
| Prompt dialog | *Save current view* → PromptService dialog → name → chip "My breaches" + toast |
| Queue deep link | `?districtId=` (Chennai) → district select set, every card in Chennai |
| Portal issue | Exactly one h1 |
| Portal map → queue | Rail rank row "Chennai" → `/department-portal/issues?districtId=3`, filter applied |
| Portal map | Leaflet map in the rail; zoom-in by real click |
| Finance grid @1280 | Actions cell `position: sticky`, Save inside the container, edit + save OK |
| Confirm dialog | Admin → Manage → *Delete user* → destructive confirm → Cancel (nothing deleted) |
| Moderation | Flagged items → *Dismiss* → toast "Flags dismissed" |
| Provisioning | *Admin* type → email, name, password ×2 → *Create* → result notice; account created with admin + user roles |
| Tabs: health people | `?tab=managers` → Back → *District officers* |
| Tabs: crime insights | `?tab=women` deep link → *Women Safety* current |
| Tabs: profile | `/profile` → *Contributions* (`/contributions`) → Back → `/profile` |
| Tabs: industries desk | *Source register* → `?tab=sources` |
| Bell | Opens the helm popover; Escape closes it |
| Health hospitals | Search → `?q=Kathi`, count "1–2 of 2 hospitals" |

## Bundle

| | main (85a262e3) | this branch |
|---|---|---|
| Initial (est. transfer) | 263.74 kB | 263.75 kB before the rebase (`main-*.js` smaller; +0.01 kB is chunk-hash text); 263.71 kB rebased on 3cd32e75 |
| `main-*.js` (raw) | 332.27 kB | 330.79 kB |
| All JS (raw / gzip -9) | 5,799,857 / 1,683,537 B | 5,798,160 / 1,683,473 B |
| All CSS | 167,928 B | 168,300 B (+372 B: the sticky actions-cell utilities) |
| Budget warnings | none | none |

The 🔔 replacement uses `LucideBell`, which `main` already ships. Another bell
icon (`BellRing`) added 0.9 kB to `main-*.js`, so it was not used.

## Noted, not changed

- **Portal issue detail** keeps "Back to queue" rather than a breadcrumb (the round-4 decision for staff portals).
- The **health issues** page keeps its master–detail layout (list + reply pane), which no public page has. Only its order (KPIs → chips → toolbar → count) and labels were aligned.
- The **constituency-portal public pages** reuse /issues and friends. They pick up the shell changes only.
- Local data gaps (no district polygons in a fresh DB, so the issue maps draw markers without the TN outline; few police-wing issues) are fixture limits, the same on main.
