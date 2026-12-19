# NammaTN design system

The app's UI is built only from **spartan/ui** (brain from npm, helm generated
into `src/app/ui/helm`) and the page patterns and services in `src/app/ui/`,
on the design tokens. The rules for writing UI code live in the repo's
[`CLAUDE.md`](../../CLAUDE.md) → "UI widgets"; the visual rules (colour roles,
hover/selected, maps, scales) in [`src/styles/rules.md`](../../src/styles/rules.md).
The living reference is the **`/design-system`** page
(`src/app/pages/design-system/`): every helm component, every `src/app/ui`
pattern and the token scales in light/dark × EN/தமிழ்.

Guardrails in CI (frontend job): `npm run ui:lint` (strict — any raw widget,
hex colour, native dialog or inline style fails), `npm run tokens:check`,
`npm run api:check`.

**Screenshots are not stored in the repo** (owner decision, 2026-11-16). Review
captures (before/after, flows) live outside git — attach them to the PR or keep
them locally. The per-round reports below keep their text findings only;
`.gitignore` blocks images under `docs/design-system/`.

## How we got here

| Report | What it covered |
|---|---|
| [audit/](audit/) | Every public page and portal: raw widgets and the migration order. |
| [phase1](phase1/README.md) | spartan/ui as the component layer (Angular 22, Tailwind 4) with no visual change. |
| [step1](step1/README.md) | The /issues look locked into tokens and scales (`--ds-*`), helm re-skinned. |
| [step2](step2/README.md) | /issues, issue detail and report. |
| [step3a](step3a/README.md) | Government hub, police, districts, hospitals. |
| [step3b](step3b/README.md) | Budget, industries, announcements, landing/home, heritage, TN map. |
| [step3c](step3c/README.md) | The remaining public pages. |
| [step4a](step4a/README.md) | The staff portals; `PromptService`. |
| [step4b](step4b/README.md) | The admin console. |
| [step5](step5/README.md) | Final: ui:lint 33 → 0 and strict, `uiBtn` for the initial bundle, last bespoke widgets (bell, scope switcher, share dialog, finance grids), legacy CSS and unused tokens deleted, docs. |
| [map-pages](map-pages/README.md) | Consistent map pages: one map frame (`ui-map-frame`), the /issues layout as `ui-map-page`, `ui-rank-panel`; /tamil-nadu/map, /heritage, /water-resources, /natural-resources and every other public map. |
| [directory-pages](directory-pages/README.md) | Consistent directory pages: `ui-directory-page` (the /issues list column), `ui-directory-toolbar`, `ui-result-count`, the directory-card anatomy on `ui-list-card` (photo / initials, stats line, chevron) and `displayCase` for ALL-CAPS data; /hospitals, /police/stations, /government/police, /assemblies, Ministers, departments, officers, districts. |
| [dashboard-pages](dashboard-pages/README.md) | Consistent dashboard pages: `ui-dashboard-page` (the /issues header and spacing), `ui-source-note`, `ui-tab-nav`, `ui-chart-legend`, the `ui-stat-tile` "unavailable" state and the `ui-panel` foot; /budget (all 7 tabs), /announcements (4 registers), /energy, /roads, /industries (5 tabs), /workforce, /explore, /open-data. |
| [detail-pages](detail-pages/README.md) | Consistent detail pages: `ui-detail-page` (breadcrumb always; header with display-cased title, meta line, badges, secondary links → one red “Report an issue here”; notice / source note; KPI strip; main panels + a right rail for location, authority, contact and representatives), `ui-breadcrumb`, `ui-detail-map` (round-1 frame as a mini map), the Minister page out of the hub; hospital, police station / office, Assembly, Minister, district, department + public record, waterbody, substation, quarry, heritage site / timeline, issue. |
| [staff-portals](staff-portals/README.md) | Round 5 (final): staff portals, admin console and signed-in pages on the same patterns. Portal shell header order (context · language · theme · notifications · Citizen view · account), helm bell, `ui-tab-nav` section tabs; work queues and portal maps on `ui-map-page contained` (new mode); insights on `ui-dashboard-page`; pinned editable-table actions column (`uiActionsCell`); URL tabs; no eyebrows / heading icons; `displayCase` for ALL-CAPS staff data. |
| [full-width](full-width/README.md) | Full-width pages: detail pages lose the 1152px cap, new `ui-form-page` (/report, /feedback) and `ui-prose-page` + `ui-toc` (/about, legal), Makkal Arangam on `ui-dashboard-page`, /design-system full width; 390–2560 checked. |
