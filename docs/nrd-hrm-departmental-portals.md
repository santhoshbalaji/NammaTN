# Specialised pages, departmental portals & the cross-department interlinking layer
## Natural Resources & Human Resources Management

**Three ideas, one platform:** (1) public transparency pages, (2) departmental staff portals, and (3) a **cross-department data-ownership + interlinking layer** so an asset or a post lives in one department but surfaces, correctly attributed, in every related one.

**Status:** Research & provisioning proposal (not yet built)
**Date:** 2026-07-07
**Depends on:** public transparency stack (PRs #62–#67), unified portal shell (PR #73), PWD extension-tab pattern (PRs #84–#88), budget transparency (PR #63), AIS roster + `officer_assignments`.

---

## 0. Executive summary

Two access tiers per department, joined by one interlinking layer:

| | Natural Resources (NRD) | HR Management (HRM) |
|---|---|---|
| **Public tier** | assets map, report illegal mining, budget line, schemes, officers, public grievance feed | workforce transparency: per-department staff strength, AIS/cadre counts, eligibility, financials |
| **Departmental tier** | enforcement queue (sensitive-safe), mineral-asset registry, SLA insights | consolidated cadre-strength matrix, AIS cadre mgmt, eligibility/service-rules registry |
| **Interlink role** | *owns* mineral/quarry assets; *regulates* river sand-reaches that Water Resources *owns* | *consolidates* every department's staff strength (AIS + state cadre) that each department *owns* |

**The interlinking principle (this round's core ask):** every asset and every post has **one canonical owner department**, plus typed **related-department links**, so the same record shows in both places from each department's angle. A Cauvery sand-reach is a **Water Resources** asset *and* a **Natural Resources** sand-mining regulatory reach — one row, two portals. Every department's staff strength (AIS + state cadre) is **owned** at the department and **rolled up** in HRM.

**What already exists:** both departments seeded (`natural-resources` `deptdata/data.go:802`, `hr-management` `data.go:769`); per-department budget (`/budget/departments/{slug}`), schemes, org-tree officers, public AIS roster (`/ais-officers`), department-filtered issues — all public. `org_members.department_id` links posts→departments; `officer_assignments (target_type,target_id)` links AIS officers→posts.

**What's net-new (all greenfield):** (1) **asset ownership** — no asset table has an owner column; (2) **`mineral_assets`** registry; (3) **asset↔department link table** for multi-department surfacing; (4) **cadre-strength model** — no sanctioned-strength/cadre-type exists; (5) **post eligibility registry**; (6) `mining-quarrying` grievance category + sensitive mode; (7) HRM cross-department workforce aggregate.

---

## 1. Department research (official sources)

Per the data-sources rule, tn.gov.in / official sites are the source of truth.

**Natural Resources (NRD):** stand-alone department since Jan 2022 (directorate since 2010 under Industries). Mandate = mines & minerals; **Directorate of Geology & Mining (DGM)** ([tnmines.tn.gov.in](https://tnmines.tn.gov.in/)); PSUs TAMIN & TANMAG. Functions: exploration, concessions/leases, transport permits, revenue (₹2,191 Cr FY24-25 target — *drift-prone, don't seed*), **curbing illegal mining**. Field: head → regional → District Mineral Offices → geo-technical centres → **flying squads**. E-gov: **MIMAS** ([mimas.tn.gov.in](https://mimas.tn.gov.in/dist/)) transactional permits — we complement, not replicate. ([Wikipedia](https://en.wikipedia.org/wiki/Department_of_Natural_Resources_(Tamil_Nadu)))

**HR Management (HRM):** P&AR (1976) **renamed HRM 30.06.2021**. Mandate = recruitment, training (Anna Institute of Management), **uniform service rules across all departments**. Purview: TNPSC, TN Information Commission, State Vigilance Commission, DVAC. Customer = government itself → public face is a workforce-transparency window, departmental face is a workforce workspace; no citizen grievance intake. ([Wikipedia](https://en.wikipedia.org/wiki/Department_of_Human_Resources_Management_(Tamil_Nadu)), [tn.gov.in/department/22](https://www.tn.gov.in/department/22))

---

## 2. Reuse map & schema ground-truth

All public reads live in one `auth.OptionalAuthenticate` chi group (`main.go:1462-1621`); base `/api/v1`.

| Need | Endpoint / table | Status |
|---|---|---|
| Per-department financials | `GET /budget/departments/{slug}` (`store/budget.go`) | ✅ public |
| Schemes by department | `GET /schemes?department={slug}` | ✅ public |
| Officers / leadership | `GET /departments/{slug}` org tree | ✅ public |
| AIS roster | `GET /ais-officers`, `/government/officers` | ✅ public |
| Public grievance feed | `GET /issues?department={slug}` | ✅ public |
| Create issue pre-scoped | `/report?category={slug}` | ✅ public |
| Post → department link | `org_members.department_id` (`department.go:73`) | ✅ exists |
| AIS officer → post link | `officer_assignments(target_type,target_id)` (`ais_officers.go:93`) | ✅ exists |
| Issue → asset link | `issues.water_asset_id`/`road_asset_id` (soft FK, auto-tag) | ✅ exists |
| **Asset → owning department** | — | ❌ **missing** (only free-text `custodian`, `water_assets.go:37`) |
| **Asset → multiple departments** | — | ❌ **missing** |
| **Sanctioned strength / cadre-type / eligibility per post** | — | ❌ **nowhere in the codebase** |
| **AIS/postings count per department** | derivable via `officer_assignments→org_members.department_id` | ⚠️ no query yet; misses free-text `current_posting`-only officers |
| Minerals / quarry assets | — | ❌ greenfield |

**Two correctness notes surfaced by the schema check, to respect:**
1. **Water grievances route to `public-works` (PWD), not `water-resources`** (`issues.go:3745-3748`). The `water-resources` slug appears only in budget/schemes. So "ownership" of water *assets* (custody) and "routing" of water *grievances* (engineering works → PWD) are different axes — the interlink model must keep both, not conflate them.
2. **`asset_type` is a 2-value enum** (`reservoir|tank`; `division|minor_port`) — there is **no dam/ery kind**. Any richer classification is new.

---

## 3. The cross-department interlinking layer (this round's focus)

Two sub-models: **asset ownership** and **workforce ownership**. Both follow the same principle — *one canonical owner + typed related-department links + roll-ups* — and both reuse existing cross-ref conventions.

### 3.1 Asset ownership & multi-department surfacing

**Add a canonical owner, then a link table for the rest.**

- **Owner column** on every asset table — `department_slug TEXT` (nullable), mirroring `issues.department_slug` (pattern B). Backfilled by rule (see table below); replaces the free-text `custodian` as the structured owner. This is where the data "lives".
- **`entity_department_links`** — one polymorphic table (modelled exactly on `officer_assignments`, `ais_officers.go:93`):

  ```
  entity_department_links(
    id, target_type TEXT, target_id BIGINT,   -- 'water_asset' | 'road_asset' | 'river_segment' | 'mineral_asset'
    department_slug TEXT,                       -- the related department
    relation TEXT,                              -- 'owner' | 'regulator' | 'stakeholder'
    source TEXT, synced_at TIMESTAMPTZ,
    UNIQUE(target_type, target_id, department_slug, relation))
  ```

  So a single asset surfaces in N departments, each with a typed relation. **No cascade** (like the issue↔asset FKs) so an asset resync never orphans links.

**Ownership assignment (the "appropriate department" rule):**

| Asset | Owner (`department_slug`) | Related departments (`relation`) | Rationale |
|---|---|---|---|
| Reservoir / tank (`water_assets`) | `water-resources` | `public-works` (regulator — flood/engineering works), `rural-development` (stakeholder — minor irrigation tanks) | WRD holds custody; PWD does the engineering; grievances still route to PWD |
| **River reach** (`river_segments`) | `water-resources` | **`natural-resources` (regulator — riverbed sand mining)**, `public-works` (stakeholder — flood) | The flagship interlink: a river is a WRD asset *and* an NRD sand-mining reach |
| Quarry / mineral lease (`mineral_assets`, new) | `natural-resources` | `environment-forests` (regulator — if near forest/waterbody), `revenue-disaster-management` (stakeholder — land) | Minerals are NRD's; environment/land are stakeholders |
| Highways division (`road_assets` `division`) | `highways` | `public-works` (stakeholder) | Owner implicit today in `asset_type`; make explicit |
| Minor port (`road_assets` `minor_port`) | `highways` (Maritime Board) | — | Curated seed |

**How it shows in both departments (the endpoint):**
`GET /departments/{slug}/assets` returns the union of *owned* assets (`asset.department_slug = {slug}`) **and** *linked* assets (`entity_department_links` rows for `{slug}`), each tagged `relation` and `ownerSlug`. So:
- `/water-resources` shows the Cauvery reach as **Owned · custody**.
- `/natural-resources` shows the **same reach** as **Regulated · sand mining**, with a chip "Water body owned by Water Resources →".
- Both portals can act on it in their own lane (WRD: storage/desilting; NRD: illegal-mining enforcement) — the enforcement issue is already asset-linked via `water_asset_id`.

### 3.2 Workforce ownership & consolidation (AIS + state cadre + eligibility)

Each department **owns** its staff strength; HRM **consolidates** it. Three greenfield pieces:

1. **`department_cadre_strength`** — staff strength per department, per cadre:
   ```
   department_cadre_strength(
     department_slug, cadre_type TEXT,   -- 'ais' | 'state' | 'subordinate'
     service TEXT,                        -- 'IAS'|'IPS'|'IFS' | state service name
     sanctioned INT, filled INT,
     as_of DATE, source TEXT,
     PRIMARY KEY(department_slug, cadre_type, service))
   ```
   - **AIS `filled`** is *derived*, not entered: count `officer_assignments (target_type='org_member') → org_members.department_id → departments`, grouped by service. (Caveat §7: misses officers linked only by free-text `current_posting`; H-phase includes a `current_posting → slug` reconcile.)
   - **`sanctioned`** and **state-cadre** figures come from HRM policy notes / cadre-strength statements (curated, resync-proof — dam-storage pattern); never fabricated.

2. **`cadre_posts`** — the eligibility / service-rules registry for postings (HRM's actual mandate):
   ```
   cadre_posts(
     id, designation TEXT, cadre_type TEXT, service TEXT,
     department_slug TEXT NULL,            -- null = cross-department post
     recruitment_method TEXT,              -- 'direct (TNPSC)' | 'promotion' | 'both'
     feeder_category TEXT,                 -- e.g. 'Deputy Collector' for Collector
     qualifying_service TEXT,              -- e.g. '8 years in feeder grade'
     eligibility TEXT, source TEXT)
   ```
   Optionally referenced from an org post via a nullable `org_members.cadre_post_id`, so a post on the tree can show "what it takes to hold it".

3. **Endpoints:**
   - `GET /departments/{slug}/workforce` (public) → `{ ais: {IAS,IPS,IFS counts}, state: [{service, sanctioned, filled}], keyPosts: [cadre_posts] }` — powers each department page's **Staff strength** panel and answers "capture each department's staff strength".
   - `GET /cadre-posts/{id}` (public) → eligibility card.
   - `GET /portal/hrm/cadre-strength` (departmental, `hr-management` assignment) → the **consolidated matrix** across all 43 departments — answers "consolidated in the HRD".

**The interlink, both directions:**
- On a **department page** → "43 IAS · 12 IPS posts here" links to the AIS roster filtered to that department; each key post links to its eligibility card.
- On the **HRM portal** → the consolidated matrix drills into any department (reusing the same `/workforce` data), and each cell links back to that department's page. One dataset, owned per-department, consolidated centrally.

### 3.3 Why this shape (conventions honoured)
- **Owner column** = the `issues.department_slug` pattern (fast filter, one owner).
- **`entity_department_links`** = the `officer_assignments` polymorphic pattern (many relations, idempotent upsert, no cascade).
- **Derived AIS counts** reuse the existing `officer_assignments → org_members.department_id` join — no new linking, just a `GROUP BY`.
- Everything keyed by `department_slug`, so it composes with the public stack and portalscope with zero new roles.

---

## 4. PUBLIC tier — design

### 4.1 Natural Resources `/natural-resources`
Civic module (Geography, place-aware; model = `/water-resources`). Sections: **Assets map** (owned quarries/leases + **linked** river sand-reaches & water bodies, each with an owner chip) · **Report illegal mining** (→ `/report?category=mining-quarrying`, sensitive banner) · **Financials** (`/budget/departments/natural-resources`) · **Schemes** (DMF/PMKKKY) · **Leadership & officers** (org tree) · **Public grievance feed** (`/issues?department=natural-resources`).

### 4.2 Water Resources `/water-resources` (existing page, extended)
Add the **owner/related chips** and a "Regulated by Natural Resources (sand mining)" cross-link on river reaches — the same asset, its other face. Low-cost, high-legibility proof of the interlink.

### 4.3 HR Management `/workforce`
Department picker (`ui-combobox`) → for the chosen department: **Staff & officers** (org tree) · **Staff strength** (AIS IAS/IPS/IFS counts + state cadre sanctioned/filled bars) · **Key-post eligibility** (cadre_posts cards — recruitment method, feeder, qualifying service) · **Financials** (allocation + schemes). Landing roll-up: total AIS cadre, departments by vacancy, state establishment aggregate (labelled *state-level*).

### 4.4 Report & feed (both)
Deep-link `/report?category=<slug>` pre-selects category and auto-routes; `/issues?department=<slug>` is the public feed. HRM has no grievance category (links to RTI/DVAC services instead).

---

## 5. DEPARTMENTAL tier — design (PWD extension-tab pattern, gated on `departmentSlug`)

**Natural Resources Portal:** Overview (open reports, SLA, hotspots) · **Enforcement** (issue queue filtered to `mining-quarrying`, sensitive geotags in-scope) · **Mineral assets** (map + registry write to `/portal/mineral-assets`, cross-links to owning/related depts + linked reports) · Insights · People.

**HR Management Portal:** Overview · **Workforce** (consolidated cadre-strength matrix, all 43 depts × cadre; vacancy-by-department `<app-echart>`; org drill-down) · **Cadre (AIS)** (roster CRUD granted to HRM officials via handler assignment check; officer↔post mapping) · **Eligibility** (cadre_posts registry editor — HRM owns service rules) · **Financials** (allocation/scheme roll-ups; establishment labelled state-level) · Insights · People.

---

## 6. Gap analysis

| # | Gap | Tier | Dept | Severity |
|---|---|---|---|---|
| G1 | No `mining-quarrying` grievance category → `natural-resources` | Public | NRD | Blocker |
| G2 | Illegal-mining reporting needs reporter-safety (sensitive) mode | Public | NRD | High (launch) |
| G3 | `mineral_assets` registry — greenfield | Both | NRD | Medium |
| **G4** | **No owner column on any asset table** (only free-text `custodian`) | Interlink | both | **High** |
| **G5** | **No asset↔department link table** for multi-department surfacing | Interlink | both | **High** |
| **G6** | **No sanctioned-strength / cadre-type model** — `department_cadre_strength` new | Interlink | HRM | **High** |
| **G7** | **No post-eligibility registry** — `cadre_posts` new | Interlink | HRM | Medium |
| G8 | AIS→department only indirect; no per-dept count query; free-text `current_posting` unreconciled | Interlink | HRM | Medium (data quality) |
| G9 | HRM cross-department read vs portalscope per-dept scoping | Dept | HRM | Design (§ below) |
| G10 | `ais_officers` write is admin-only — HRM can't maintain cadre | Dept | HRM | High |
| G11 | No `/natural-resources` / `/workforce` public pages | Public | both | Medium |
| G12 | Per-department payroll/establishment doesn't exist (state-level only) | Both | HRM | Honesty (§7) |

**Extension tabs, not standalone shells:** NRD/HRM are plain `official` departments; PWD proves extension tabs give a specialised-portal feel with zero new roles. **HRM cross-department read** = endpoints under `/portal/hrm/*` that `RequireRoles(official)` **and** verify an active `hr-management` `official_assignments` row in the handler (read-only aggregates; writes stay per-scope). No role sprawl, portalscope untouched.

---

## 7. Data & honesty guardrails

- **Financials that exist:** per-department allocation/capital/spend/debt (`/budget/departments/{slug}`) + scheme allocations. Use these.
- **Do NOT claim per-department payroll/establishment** — only a **state-level** aggregate exists (`budget.go:140`). Label it *state-level*; show per-department payroll as *not available*.
- **AIS `filled` counts are derived** from `officer_assignments`; label "as mapped from postings," and disclose that officers linked only by free-text `current_posting` may be undercounted until reconciled.
- **`sanctioned` / state-cadre strength & eligibility** come from HRM cadre statements / service rules (curated, `source` + `as_of`, resync-proof). Never interpolate a number.
- **Asset owner backfill** is rule-based (§3.1) and stored with `source`; keep the free-text `custodian` as a display hint but treat `department_slug` as the structured owner.
- **Sensitive mining reports** reuse women-safety mechanics (identity suppression + AC-centroid public pins) — launch requirement.
- **`asset_type` has no dam/ery kind** — don't invent one in copy; describe by `basin_name`/`custodian` where needed.

---

## 8. Phased plan

| Phase | Tier | Scope | Est. |
|---|---|---|---|
| **N0 / H0** | Dept | Provision officials — generic portal works immediately | 0 code |
| **X1** | Interlink | Asset `department_slug` owner column + rule backfill + `entity_department_links` table; `GET /departments/{slug}/assets`; owner/related chips on `/water-resources` & `/natural-resources` | ~2–3 days |
| **N1** | Public | `mining-quarrying` category + sensitive mode + report deep-link + feed | ~1 day |
| **N2** | Both | `mineral_assets` store/API + portal Mineral-assets & Enforcement tabs; register asset links | ~3–4 days |
| **N3** | Public | `/natural-resources` civic page | ~1–2 days |
| **X2** | Interlink | `department_cadre_strength` + derived AIS count query + `current_posting→slug` reconcile; `GET /departments/{slug}/workforce`; Staff-strength panel on dept pages | ~3 days |
| **X3** | Interlink | `cadre_posts` eligibility registry + `GET /cadre-posts/{id}` + eligibility cards | ~2 days |
| **H1** | Both | `GET /portal/hrm/cadre-strength` consolidated matrix + Workforce tab | ~2 days |
| **H2/H3** | Public/Dept | `/workforce` public page + Cadre & Eligibility portal tabs (AIS write for HRM) | ~3 days |
| **H4** | Dept | Financials tab (allocation/scheme roll-ups) | ~1 day |

**Recommended order:** X1 first (it proves the interlink cheaply on data that already exists), then N1 (makes NRD real), then X2→X3→H1 (workforce ownership → consolidation).

---

## 9. Conventions checklist (every phase)

- [ ] `openapi.json` edited → `npm run api:gen`; `go test ./cmd/server/ -count=1` (route↔spec drift)
- [ ] Literals via `i18n.t()` + Tamil in `translations.ts`; config arrays use `label`/`labelTa`
- [ ] Widgets from `src/app/ui/` (`ui-combobox` for pickers); tokens for color; zoneless → `markForCheck()`
- [ ] `gofmt`-clean Go; portal entries in `portal-modules.ts`; public pages in `civic-modules.ts`
- [ ] Charts via lazy `<app-echart>`; maps degrade to empty states
- [ ] Cross-ref tables follow `officer_assignments` pattern; asset owner follows `issues.department_slug`; **no cascade** on links
- [ ] Financials/strength labelled per §7 (no per-department payroll; derived counts disclosed)

## 10. Data requirements & public sourcing

**Bottom line:** ~70% of what these pages render is **already in the platform**. Of the rest, almost everything is **publicly available but PDF-locked** (District Survey Reports, CAG strength statements, service rules) — so the cost is *one-time curated extraction stored resync-proof* (the dam-storage-levels pattern), not a live integration. Only two things aren't sourceable: per-department payroll (doesn't exist anywhere) and the owner-mapping (it's a rule we author, not a dataset).

### 10.1 Four sourcing buckets

- **A — Already in the platform** (no new sourcing): reuse as-is.
- **B — Public but PDF/prose** (curated extraction; store with `source` + `as_of`, resync-proof; never auto-scraped live): the bulk of the net-new data.
- **C — Structured public feed** (TNGIS WFS / existing sync): only where a layer actually exists.
- **D — Authored / user-generated** (no external source): rules and citizen input.

### 10.2 Master data-requirements table

| Page / section | Dataset needed | Bucket | Public source | Format | Verdict |
|---|---|---|---|---|---|
| NRD & HRM — financials | Per-dept allocation, capital/revenue, spend | **A** | already ingested (2025-26 Demands for Grants) | — | ✅ have it |
| NRD & HRM — schemes | Scheme allocations by dept | **A** | already ingested | — | ✅ have it |
| Both — officers / org tree | Posts + published incumbents | **A** | tn.gov.in HOD directory (already scraped) | — | ✅ have it |
| HRM — AIS roster & per-dept counts | IAS/IPS/IFS officers, service, posting | **A** | already ingested; counts derived from `officer_assignments` | — | ✅ have it (counts = new query) |
| Both — grievance feed | Public issues by dept | **A** / **D** | citizens create them | — | ✅ mechanism exists; NRD needs the new category |
| NRD assets — water bodies, rivers | Reservoirs/tanks, river reaches | **A/C** | TNGIS WFS (already synced) | WFS | ✅ have it |
| NRD assets — roads/ports | Highways divisions, minor ports | **A** | TNGIS + curated seed | — | ✅ have it |
| **NRD assets — quarries & leases** | Lease location, area, mineral, validity, status | **B** | **DGM District Survey Reports** ([tnmines.tn.gov.in/district-survey-reports.php](https://tnmines.tn.gov.in/district-survey-reports.php)) — annexures list leases w/ location, area, validity; per-district NIC portals mirror them | **PDF** | ⚠️ public, PDF-extract per district; **check TNGIS for a mineral layer first** (structured beats PDF) |
| NRD — revenue/production figures | ₹ revenue, output tonnage | **B** | DGM policy note / MIMAS dashboards | PDF/portal | ⛔ **drift-prone — do NOT seed**; link out to policy note instead |
| **HRM — cadre strength (sanctioned/filled)** | Per-dept, per-cadre sanctioned vs in-position | **B** | **CAG / Pr. Accountant General (Audit) TN — "Sanctioned Strength & Men in Position"** ([cag.gov.in](https://cag.gov.in/ag2/tamil-nadu/en/page-ag2-tamil-nadu-page-ersa-tamil-nadu-ss-mip)); TN budget establishment statements | tables/PDF | ⚠️ public, authoritative, PDF-extract; refresh annually |
| **HRM — post eligibility / service rules** | Recruitment method, feeder post, qualifying service | **B** | TN **Special Rules** per service + **TNPSC notification PDFs** (e.g. Group I) + TN Govt Servants (Conditions of Service) Act | PDF/prose | ⚠️ public, PDF-extract; curate the key posts, not all |
| HRM — AIS establishment / civil list | IAS/IPS/IFS establishment & seniority | **B** | TN **Civil List** ([esr.tn.gov.in/…/civillist](https://www.esr.tn.gov.in/Files/civillist/)) | PDF | ✅/⚠️ partly have; civil list enriches it |
| **Interlink — asset owner mapping** | Which dept owns/relates to each asset | **D** | *rule we author* (§3.1 table), stored in `entity_department_links` | — | ✅ no external source — it's a mapping rule |
| **Interlink — HRM consolidation** | All-dept cadre matrix | **A+B** | derived (AIS counts) + CAG strength (above) | — | ✅ composition of A + B |
| Any — per-department payroll | Salary/establishment spend by dept | — | **does not exist** (only state-level aggregate) | — | ⛔ unavailable; label "state-level" / "not available" |

### 10.3 Sourcing principles (carry into every phase)

- **Prefer structured over PDF.** Before committing to PDF extraction for minerals, query the **TNGIS WFS** catalogue for a Geology/Mining layer — if it exists, it syncs like water/road assets (bucket C) and skips the DSR PDFs entirely.
- **PDF data is curated + resync-proof.** Extract once, store with `source` + `source_ref` + `as_of`, mark `curated=true` so a re-sync never clobbers it — exactly how dam storage levels work today.
- **Never seed drift-prone facts** (revenue targets, fee amounts, phone numbers, live vacancy%). Show them only if a live authoritative feed exists; otherwise link out.
- **Government site wins on conflict** (project data-sources rule). DSRs and CAG statements are authoritative; district NIC mirrors are convenience copies.
- **Disclose derivation.** AIS counts are derived from postings (undercount caveat); cadre strength is "as of <date> per CAG"; eligibility is "per Special Rules, may lag amendments."
- **MIMAS is transactional, not a bulk source.** It runs live lease/permit workflows; we don't scrape it — we complement it and deep-link.

## 11. Mock UI/UX

Interactive token-styled mockups accompany this document (session artifact "NRD & HRM — public, departmental & interlinked"), in three parts: **Public** (NRD page with owner chips, report flow, HRM workforce with staff-strength + eligibility), **Departmental** (NRD portal, HRM consolidated cadre matrix), and **Interlink** (the river-sand-reach shown in both Water Resources and Natural Resources; the workforce ownership↔consolidation diagram). Canonical tokens only, light + dark.

### Sources
- [Department of Natural Resources (Tamil Nadu) — Wikipedia](https://en.wikipedia.org/wiki/Department_of_Natural_Resources_(Tamil_Nadu)) · [Geology & Mining — tnmines.tn.gov.in](https://tnmines.tn.gov.in/) · [MIMAS](https://mimas.tn.gov.in/dist/)
- [Department of Human Resources Management (Tamil Nadu) — Wikipedia](https://en.wikipedia.org/wiki/Department_of_Human_Resources_Management_(Tamil_Nadu)) · [HRM — tn.gov.in/department/22](https://www.tn.gov.in/department/22) · [Anna Institute / TNTA](https://www.karuvoolam.tn.gov.in/web/tnta/about-us-hrm)
