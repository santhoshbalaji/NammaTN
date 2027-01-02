import { inject } from '@angular/core';
import { Router, Routes } from '@angular/router';
import { authGuard, guestGuard, landingGuard } from './core/auth/auth.guard';
import { roleGuard } from './core/auth/role.guard';
import { portalLandingGuard } from './core/portal/portal-landing.guard';
import { portalComingSoonMatch, portalNotFoundMatch, portalResolvedMatch, portalToStatewideGuard } from './core/tenant/tenant.match';
import { ShellComponent } from './layout/shell.component';

// Page components are lazy-loaded so the initial bundle stays small — heavy,
// rarely-first-visited pages (admin, the d3-geo maps, detail views) load on demand.
export const routes: Routes = [
  {
    path: 'login',
    title: 'Sign in',
    data: { robots: 'noindex' },
    canActivate: [guestGuard],
    loadComponent: () => import('./pages/login/login.component').then((m) => m.LoginComponent)
  },
  {
    // Admin-only email/password login — not linked from the main UI.
    path: 'admin-login',
    title: 'Staff login',
    data: { robots: 'noindex' },
    canActivate: [guestGuard],
    loadComponent: () => import('./pages/admin-login/admin-login.component').then((m) => m.AdminLoginComponent)
  },
  {
    // Public landing page — the anonymous front door (full-screen, no app shell).
    // Signed-in users are bounced to the in-app home hub by the guest guard.
    path: 'welcome',
    canActivate: [guestGuard],
    loadComponent: () => import('./pages/landing/landing.component').then((m) => m.LandingComponent)
  },
  {
    // Chrome-less embeddable widgets for press / NGOs (no app shell). Framing is
    // permitted only here via the nginx `location /embed` block. /embed/map and
    // /embed/accountability.
    path: 'embed/:kind',
    title: 'NammaTN embed',
    loadComponent: () => import('./pages/embed/embed.component').then((m) => m.EmbedComponent)
  },
  // ── Per-constituency portals (subdomain hosts, e.g. perambur.nammatn.in) ──
  // On a portal subdomain the host resolves (at startup) to one assembly
  // constituency; this route then renders a standalone white-label shell scoped
  // to that AC. canMatch matches only on portal hosts, so the apex app is
  // unaffected — and because it runs before landingGuard, it pre-empts the
  // anonymous → /welcome redirect for portals.
  {
    path: '',
    canMatch: [portalResolvedMatch],
    loadComponent: () =>
      import('./pages/constituency-portal/constituency-portal-shell.component').then(
        (m) => m.ConstituencyPortalShellComponent
      ),
    children: [
      {
        // Portal home: a personalized constituency landing (hero + framed AC map +
        // KPIs + latest reports + CTAs).
        path: '',
        loadComponent: () =>
          import('./pages/constituency-portal/portal-landing.component').then((m) => m.PortalLandingComponent),
      },
      {
        // The existing citizen issues board, auto-scoped to the tenant seat
        // (IssuesListComponent reads TenantService and locks the AC filter + frames
        // its map to the constituency). Same page, filtered.
        path: 'issues',
        title: 'Issues',
        loadComponent: () => import('./pages/issues/issues-list.component').then((m) => m.IssuesListComponent),
      },
      {
        path: 'issues/:id',
        title: 'Issue',
        loadComponent: () => import('./pages/issues/issue-detail.component').then((m) => m.IssueDetailComponent),
      },
      {
        // Anonymous reporting is allowed (no auth guard) — the form locks the AC
        // to this constituency (see report-issue.component tenant-lock mode).
        path: 'report',
        title: 'Report an issue',
        data: { description: 'Report a civic issue anywhere in Tamil Nadu — potholes, garbage, water supply, streetlights and more — with a photo and location, and track it to a fix on NammaTN.' },
        loadComponent: () => import('./pages/issues/report-issue.component').then((m) => m.ReportIssueComponent),
      },
      {
        // MLA Command Centre — the seat's authenticated office cockpit. Guards
        // enforce sign-in + the representative role; the shell verifies the
        // caller's MLA assignment matches THIS seat (backend re-derives scope
        // from the assignment on every /rep/* call regardless).
        path: 'mla',
        title: 'MLA Command Centre',
        canActivate: [authGuard, roleGuard(['representative'])],
        loadComponent: () => import('./pages/mla-command/mla-shell.component').then((m) => m.MlaShellComponent),
        children: [
          { path: '', loadComponent: () => import('./pages/mla-command/mla-overview.component').then((m) => m.MlaOverviewComponent) },
          { path: 'inbox', loadComponent: () => import('./pages/mla-command/mla-inbox.component').then((m) => m.MlaInboxComponent) },
          { path: 'map', loadComponent: () => import('./pages/mla-command/mla-map.component').then((m) => m.MlaMapComponent) },
          { path: 'analytics', loadComponent: () => import('./pages/mla-command/mla-analytics.component').then((m) => m.MlaAnalyticsComponent) },
        ],
      },
      // Anything else continues on the statewide app at the same path.
      { path: '**', title: 'Page not found', data: { robots: 'noindex' }, canActivate: [portalToStatewideGuard], loadComponent: () => import('./pages/not-found/not-found.component').then((m) => m.NotFoundComponent) },
    ],
  },
  // A real seat whose portal an admin hasn't enabled yet → a branded "coming soon".
  {
    path: '**',
    data: { robots: 'noindex' },
    canMatch: [portalComingSoonMatch],
    loadComponent: () =>
      import('./pages/constituency-portal/portal-coming-soon.component').then((m) => m.PortalComingSoonComponent),
  },
  // An unknown portal subdomain (slug didn't resolve) → a small "not available"
  // page rather than the full statewide app.
  {
    path: '**',
    data: { robots: 'noindex' },
    canMatch: [portalNotFoundMatch],
    loadComponent: () =>
      import('./pages/constituency-portal/portal-not-found.component').then((m) => m.PortalNotFoundComponent),
  },
  {
    // One unified public app shell — NammaTN. Government-reference data is
    // open data (civic transparency): all reads render for everyone. Only writing a
    // grievance (report) and staff tooling (admin) require auth, guarded per-route.
    path: '',
    component: ShellComponent,
    children: [
      // Home hub: quick civic actions + service discovery. Signed-in users only —
      // anonymous visitors are sent to the public landing page (/welcome).
      { path: '', title: 'Home', canActivate: [landingGuard], loadComponent: () => import('./pages/home/home.component').then((m) => m.HomeComponent) },

      // ── Report & Track — citizen civic (the primary product) ──
      { path: 'issues', title: 'Citizen issues', loadComponent: () => import('./pages/issues/issues-list.component').then((m) => m.IssuesListComponent) },
      { path: 'issues/:id', title: 'Issue', loadComponent: () => import('./pages/issues/issue-detail.component').then((m) => m.IssueDetailComponent) },
      {
        // One report flow — quick-first (category chips + auto-GPS + photo) with an
        // "Add more details" expander. /report/quick redirects here for back-compat.
        path: 'report',
        title: 'Report an issue',
        data: { description: 'Report a civic issue anywhere in Tamil Nadu — potholes, garbage, water supply, streetlights and more — with a photo and location, and track it to a fix on NammaTN.' },
        loadComponent: () => import('./pages/issues/report-issue.component').then((m) => m.ReportIssueComponent)
      },
      { path: 'report/quick', redirectTo: 'report', pathMatch: 'full' },
      {
        path: 'feedback',
        title: 'Share feedback',
        loadComponent: () => import('./pages/feedback/feedback.component').then((m) => m.FeedbackComponent)
      },

      // ── Explore — the "understand your government & TN" hub: registry-driven
      //    tiles for every civic module (Government, Hospitals, Announcements,
      //    Districts & map, …). One door, grows by editing civic-modules.ts. ──
      { path: 'explore', title: 'Explore', data: { description: 'Every NammaTN civic module in one place — government, districts, hospitals, police, water bodies, the state budget and more, across Tamil Nadu.' }, loadComponent: () => import('./pages/explore/explore.component').then((m) => m.ExploreComponent) },

      // Public, read-only Assembly accountability records. These use dedicated
      // aggregate projections and never mount the authenticated MLA workspace.
      { path: 'assemblies', title: 'Assembly constituencies', data: { description: 'All 234 assembly constituencies of Tamil Nadu — the MLA and citizen-reported civic issues for each seat, independently tracked on NammaTN.' }, loadComponent: () => import('./pages/public-dashboards/assembly-directory.component').then((m) => m.AssemblyDirectoryComponent) },
      { path: 'assemblies/:slug', title: 'Assembly constituency public record', loadComponent: () => import('./pages/public-dashboards/assembly-dashboard.component').then((m) => m.AssemblyDashboardComponent) },

      // Minister detail is a standalone record page (breadcrumb back to the hub's
      // Ministers tab), not a child of the hub — detail pages never render
      // inside a hub's header and tabs. Registered before the hub so it matches first.
      { path: 'government/ministers/:slug', title: 'Minister portfolio public record', loadComponent: () => import('./pages/public-dashboards/minister-dashboard.component').then((m) => m.MinisterDashboardComponent) },

      // ── Government — "who's responsible" (public reference). One hub, three tabs. ──
      {
        path: 'government',
        loadComponent: () => import('./pages/government/government-hub.component').then((m) => m.GovernmentHubComponent),
        children: [
          { path: '', pathMatch: 'full', redirectTo: 'departments' },
          // Who governs — institutions & people.
          { path: 'departments', title: 'Departments', data: { description: 'Departments of the Government of Tamil Nadu — leadership, commitments, delivery and related citizen issues, on NammaTN.' }, loadComponent: () => import('./pages/departments/departments.component').then((m) => m.DepartmentsComponent) },
          { path: 'ministers', title: 'Ministers public records', data: { description: 'Public records of Tamil Nadu ministers — portfolios, departments and the citizen issues in each portfolio, on NammaTN.' }, loadComponent: () => import('./pages/public-dashboards/minister-directory.component').then((m) => m.MinisterDirectoryComponent) },
          { path: 'officers', title: 'IAS · IPS · IFS officers', data: { description: 'IAS, IPS and IFS officers serving in Tamil Nadu — postings and departments from official sources, on NammaTN.' }, loadComponent: () => import('./pages/ais-officers/ais-officers.component').then((m) => m.AisOfficersComponent) },
          { path: 'police', title: 'Police', data: { description: 'Tamil Nadu Police on NammaTN — how the force is organised, police stations, district police offices and officers.' }, loadComponent: () => import('./pages/police/police.component').then((m) => m.PoliceComponent) },
          // Public commitment tracking has one canonical destination outside
          // this organisational hub. Keep old bookmarks, but do not offer a
          // second public presentation of the same commitment data.
          {
            path: 'promises',
            redirectTo: () => inject(Router).createUrlTree(['/announcements'], { queryParams: { type: 'commitment' } }),
          },
          { path: 'accountability', redirectTo: () => inject(Router).createUrlTree(['/assemblies']) }
        ]
      },
      // Department detail is the drill-down (kept top-level — widely linked).
      { path: 'departments/:slug/dashboard', title: 'Department public record', loadComponent: () => import('./pages/public-dashboards/department-dashboard.component').then((m) => m.PublicDepartmentDashboardComponent) },
      { path: 'departments/:slug/budget', title: 'Department budget', loadComponent: () => import('./pages/public-dashboards/department-budget.component').then((m) => m.DepartmentBudgetComponent) },
      { path: 'departments/:slug', title: 'Department', loadComponent: () => import('./pages/departments/department-detail.component').then((m) => m.DepartmentDetailComponent) },
      // Back-compat redirects for the old flat routes.
      { path: 'departments', redirectTo: 'government/departments', pathMatch: 'full' },
      { path: 'ministers', redirectTo: 'government/ministers', pathMatch: 'full' },
      { path: 'ais-officers', redirectTo: 'government/officers', pathMatch: 'full' },

      // ── Old progress routes now enter the canonical commitments register.
      //    Accountability remains an organisational performance view. ──
      { path: 'progress', redirectTo: () => inject(Router).createUrlTree(['/announcements'], { queryParams: { type: 'commitment' } }) },
      { path: 'sectors', redirectTo: () => inject(Router).createUrlTree(['/announcements'], { queryParams: { type: 'commitment' } }) },
      { path: 'accountability', redirectTo: 'government/accountability', pathMatch: 'full' },

      // ── Tamil Nadu — geography hub (public). Two tabs: districts · local map. ──
      {
        path: 'tamil-nadu',
        loadComponent: () => import('./pages/tamilnadu/tamilnadu-hub.component').then((m) => m.TamilNaduHubComponent),
        children: [
          { path: '', pathMatch: 'full', redirectTo: 'districts' },
          { path: 'districts', title: 'Districts', data: { description: 'Every district of Tamil Nadu — elected representatives, departments, offices and citizen issues, district by district, on NammaTN.' }, loadComponent: () => import('./pages/districts/districts.component').then((m) => m.DistrictsComponent) },
          { path: 'map', title: 'Tamil Nadu district map: taluks & villages', data: { description: 'Map of Tamil Nadu’s 38 districts with their revenue divisions, taluks and villages, and the offices of the Collector, RDO, Tahsildar and VAO, on NammaTN.' }, loadComponent: () => import('./pages/dashboard/dashboard.component').then((m) => m.DashboardComponent) }
        ]
      },
      // District detail is the drill-down (kept top-level — widely linked).
      { path: 'districts/:slug', title: 'District', loadComponent: () => import('./pages/districts/district-detail.component').then((m) => m.DistrictDetailComponent) },
      // Back-compat redirects for the old flat geography routes.
      { path: 'districts', redirectTo: 'tamil-nadu/districts', pathMatch: 'full' },
      { path: 'jurisdiction', redirectTo: 'tamil-nadu/map', pathMatch: 'full' },

      // ── Heritage of Tamil Nadu — GIS explorer, era timeline & site pages. ──
      // (Static 'timeline' registered before the ':slug' catch-all.)
      { path: 'heritage', title: 'Heritage of Tamil Nadu', loadComponent: () => import('./pages/heritage/heritage-explorer.component').then((m) => m.HeritageExplorerComponent) },
      { path: 'heritage/timeline', title: 'Tamil Nadu through time', loadComponent: () => import('./pages/heritage/heritage-timeline.component').then((m) => m.HeritageTimelineComponent) },
      { path: 'heritage/:slug', title: 'Heritage site', loadComponent: () => import('./pages/heritage/heritage-site-detail.component').then((m) => m.HeritageSiteDetailComponent) },

      // ── Visit Tamil Nadu — festival dates, pilgrim circuits and day trips. ──
      { path: 'visit', title: 'Visit Tamil Nadu: temple timings, trips and festival dates', data: { description: 'Opening hours, pilgrim circuits, day trips, festival dates and girivalam times for Tamil Nadu, with how to reach each place and what visitors say about it.' }, loadComponent: () => import('./pages/visit/visit.component').then((m) => m.VisitComponent) },
      { path: 'visit/tours', title: 'Government tours in Tamil Nadu: TTDC, TNSTC and IRCTC', data: { description: 'Tour packages within Tamil Nadu sold by TTDC, TNSTC and IRCTC, with today’s fares, days and starting city, and the official page to book each one.' }, loadComponent: () => import('./pages/visit/tours.component').then((m) => m.ToursComponent) },
      { path: 'visit/plan', title: 'My plan', data: { robots: 'noindex' }, loadComponent: () => import('./pages/visit/plan.component').then((m) => m.PlanComponent) },
      { path: 'visit/:slug', title: 'Visit Tamil Nadu', loadComponent: () => import('./pages/visit/trip.component').then((m) => m.TripComponent) },

      // ── Who runs my ward now? — councillors, and officers in charge of towns and villages. ──
      { path: 'my-ward', title: 'Who runs my ward now? Councillors of every town in Tamil Nadu', data: { description: 'Find your ward councillor, or the officer in charge, in 650 towns and 12,500 village panchayats of Tamil Nadu, and see until when they are in charge.' }, loadComponent: () => import('./pages/my-ward/my-ward.component').then((m) => m.MyWardComponent) },
      { path: 'my-ward/:slug', title: 'Who runs my ward now?', loadComponent: () => import('./pages/my-ward/ward-place.component').then((m) => m.WardPlaceComponent) },

      // ── My Area — news of the districts the reader follows — and the daily dam levels. ──
      { path: 'my-area', title: 'My Area: dam levels, holidays and news of your district', data: { description: 'Follow your district in Tamil Nadu: dam levels, government holidays, new officers, petitions and citizen reports, with an alert when something is new.' }, loadComponent: () => import('./pages/my-area/my-area.component').then((m) => m.MyAreaComponent) },
      // ── Government jobs open now, from the recruiting offices' own pages. ──
      { path: 'jobs', title: 'Government jobs in Tamil Nadu open now: 38 districts and TNPSC', data: { description: 'Government jobs you can apply for today in Tamil Nadu, with the last date and the official notice: 38 districts, TNPSC and TRB. Checked every day.' }, loadComponent: () => import('./pages/jobs/jobs.component').then((m) => m.JobsComponent) },
      { path: 'jobs/:district', title: 'Government jobs open now', loadComponent: () => import('./pages/jobs/jobs.component').then((m) => m.JobsComponent) },

      // ── The big recruitment exams and who may write them; the answers stay in the browser. ──
      { path: 'exams', title: 'Government jobs by degree: which posts can I apply for?', data: { description: 'Answer a few questions and see the Tamil Nadu and Union government posts open to your degree, diploma or class, with the age limit and the official rule.' }, loadComponent: () => import('./pages/exams/exams.component').then((m) => m.ExamsComponent) },
      { path: 'exams/:slug', title: 'Age limit, qualification, stages', loadComponent: () => import('./pages/exams/exam.component').then((m) => m.ExamComponent) },

      // ── Which government benefits a person may get; the answers stay in the browser. ──
      { path: 'benefits', title: 'Tamil Nadu government schemes: which benefits can I get?', data: { description: 'Answer a few questions and see the pensions, scholarships, loans and other Tamil Nadu government help you may get, with the papers and how to apply.' }, loadComponent: () => import('./pages/benefits/benefits.component').then((m) => m.BenefitsComponent) },
      { path: 'benefits/:slug', title: 'Who can get it, how to apply', loadComponent: () => import('./pages/benefits/benefit.component').then((m) => m.BenefitComponent) },

      { path: 'dams', title: 'Dam water levels in Tamil Nadu today: Mettur, Vaigai and 87 more', data: { description: 'Today’s water level and storage in 89 dams and lakes of Tamil Nadu, from the Government’s daily report, with the change since yesterday and last year.' }, loadComponent: () => import('./pages/dams/dams.component').then((m) => m.DamsComponent) },
      { path: 'dams/:slug', title: 'Dam levels today', loadComponent: () => import('./pages/dams/dam-detail.component').then((m) => m.DamDetailComponent) },

      // ── Water bodies & dams — reservoirs, tanks & rivers with citizen reports. ──
      { path: 'water-resources', title: 'Water bodies & dams', data: { description: 'Reservoirs, dams and tanks of Tamil Nadu on a map — location, custodian and citizen-reported issues such as encroachment, on NammaTN.' }, loadComponent: () => import('./pages/water-resources/water-resources.component').then((m) => m.WaterResourcesComponent) },
      { path: 'water-resources/:id', title: 'Waterbody', loadComponent: () => import('./pages/water-resources/water-asset-detail.component').then((m) => m.WaterAssetDetailComponent) },

      // ── Roads & highways — district scorecard + highway divisions & minor ports. ──
      { path: 'roads', title: 'Roads & highways', data: { description: 'Roads and highways in Tamil Nadu — district road scorecards, highway divisions, minor ports and citizen-reported road issues, on NammaTN.' }, loadComponent: () => import('./pages/roads/roads.component').then((m) => m.RoadsComponent) },

      // ── Mines & minerals — quarries/leases, illegal-mining reports, budget, schemes, officers. ──
      // Static path before :id (a quarry/lease detail — lease validity, complaint count, status trace).
      { path: 'natural-resources', title: 'Mines & minerals', data: { description: 'Report illegal mining in Tamil Nadu in confidence, and see public mining complaints by district, the department’s budget, schemes and officers, on NammaTN.' }, loadComponent: () => import('./pages/natural-resources/natural-resources.component').then((m) => m.NaturalResourcesComponent) },
      { path: 'natural-resources/assets/:id', title: 'Quarry / lease', loadComponent: () => import('./pages/natural-resources/mineral-asset-detail.component').then((m) => m.MineralAssetDetailComponent) },

      // Energy — public power-sector transparency (grid KPIs, generation mix,
      // substation map, track power complaints). Static path before :id.
      { path: 'energy', title: 'Power & energy', data: { description: 'Tamil Nadu’s power sector in public view — grid indicators, generation mix, substations and citizen-reported power issues, on NammaTN.' }, loadComponent: () => import('./pages/energy/energy.component').then((m) => m.EnergyComponent) },
      { path: 'energy/substations/:id', title: 'Substation', loadComponent: () => import('./pages/energy/substation-detail.component').then((m) => m.SubstationDetailComponent) },

      // Industries & Investment Observatory — businesses, district economy,
      // evidence-linked MoUs, implementation stages and industrial-land GIS.
      { path: 'industries', title: 'Industries & Investment Observatory', data: { description: 'Industries and investment in Tamil Nadu — district economies, evidence-linked investment MoUs, implementation stages and industrial land, on NammaTN.' }, loadComponent: () => import('./pages/industries/industries-observatory.component').then((m) => m.IndustriesObservatoryComponent) },

      // ── Government workforce (H3) — AIS cadre, state establishment & key-post eligibility, by department. ──
      { path: 'workforce', title: 'Government workforce', data: { description: 'Tamil Nadu government workforce — All India Services cadre, state establishment and key-post eligibility by department, on NammaTN.' }, loadComponent: () => import('./pages/workforce/workforce.component').then((m) => m.WorkforceComponent) },

      // ── Hospitals — public directory of government hospitals (facilities & staff). ──
      { path: 'hospitals', title: 'Hospitals', loadComponent: () => import('./pages/hospitals/hospitals-list.component').then((m) => m.HospitalsListComponent) },
      { path: 'hospitals/:id', title: 'Hospital', loadComponent: () => import('./pages/hospitals/hospital-detail.component').then((m) => m.HospitalDetailComponent) },

      // ── Police stations — browse/search the first-class station directory + detail. ──
      { path: 'police/structure', title: 'How Tamil Nadu Police is organised', loadComponent: () => import('./pages/police/police-structure.component').then((m) => m.PoliceStructureComponent) },
      { path: 'police/structure/:slug', title: 'Police structure', loadComponent: () => import('./pages/police/police-structure-node.component').then((m) => m.PoliceStructureNodeComponent) },
      { path: 'police/stations', title: 'Police stations', loadComponent: () => import('./pages/police/police-stations-list.component').then((m) => m.PoliceStationsListComponent) },
      { path: 'police/stations/:id', title: 'Police station', loadComponent: () => import('./pages/police/police-station-detail.component').then((m) => m.PoliceStationDetailComponent) },
      // ── Police office (unit) detail — officers, jurisdiction, its stations. ──
      { path: 'police/offices/:id', title: 'Police office', loadComponent: () => import('./pages/police/police-office-detail.component').then((m) => m.PoliceOfficeDetailComponent) },
      {
        path: 'hospitals/:id/manage',
        title: 'Manage hospital',
        canActivate: [authGuard, roleGuard(['hospital_manager', 'health_district', 'health_dept', 'admin'])],
        loadComponent: () => import('./pages/hospitals/hospital-manage.component').then((m) => m.HospitalManageComponent)
      },
      // Old citizen-shell staff routes — superseded by the standalone portal.
      // Redirect so bookmarks and any inbound links land in the right place.
      { path: 'hospital-admin', redirectTo: '/health-portal', pathMatch: 'full' },
      { path: 'health-admin', redirectTo: '/health-portal', pathMatch: 'full' },

      // ── Commitments & delivery — one public home for commitments, budget
      //    announcements, schemes and their source-linked evidence. ──
      { path: 'announcements', title: 'Commitments & delivery', data: { description: 'Government of Tamil Nadu commitments, budget announcements and schemes, each with source-linked evidence of delivery. Independent public record on NammaTN.' }, loadComponent: () => import('./pages/announcements/announcements-scorecard.component').then((m) => m.AnnouncementsScorecardComponent) },
      { path: 'announcements/map', title: 'District delivery map', data: { description: 'District-by-district map of Tamil Nadu government commitments and budget announcements and how far each has been delivered, on NammaTN.' }, loadComponent: () => import('./pages/announcements/announcements-district-map.component').then((m) => m.AnnouncementsDistrictMapComponent) },
      {
        path: 'announcements/:slug',
        redirectTo: ({ params, queryParams }) => inject(Router).createUrlTree(['/announcements'], {
          queryParams: { ...queryParams, department: params['slug'] },
        }),
      },

      // ── One demand for grants — before the hub, which would otherwise claim /budget/*. ──
      { path: 'budget/demands/:demandNo', title: 'Demand for grants', loadComponent: () => import('./pages/budget/budget-demand-detail.component').then((m) => m.BudgetDemandDetailComponent) },

      // ── State budget — hub with four tab pages (Overview · Spending · Fiscal Health · Departments). ──
      {
        path: 'budget',
        loadComponent: () => import('./pages/budget/budget-hub.component').then((m) => m.BudgetHubComponent),
        children: [
          { path: '', pathMatch: 'full', redirectTo: 'overview' },
          { path: 'overview', title: 'Tamil Nadu budget: overview', data: { description: 'The Tamil Nadu state budget at a glance — receipts, spending, deficits and debt from official budget documents, on NammaTN.' }, loadComponent: () => import('./pages/budget/budget-overview.component').then((m) => m.BudgetOverviewComponent) },
          { path: 'spending', title: 'Tamil Nadu budget: receipts & spending', data: { description: 'Where Tamil Nadu’s money comes from and where it goes — receipts and spending from the state budget, on NammaTN.' }, loadComponent: () => import('./pages/budget/budget-spending.component').then((m) => m.BudgetSpendingComponent) },
          { path: 'fiscal-health', title: 'Tamil Nadu budget: deficit, debt & fiscal health', data: { description: 'Tamil Nadu’s fiscal health — deficits, debt and key fiscal indicators from official budget documents, on NammaTN.' }, loadComponent: () => import('./pages/budget/budget-fiscal-health.component').then((m) => m.BudgetFiscalHealthComponent) },
          { path: 'departments', title: 'Tamil Nadu budget by department', data: { description: 'Tamil Nadu budget allocations by department and demand for grants, from official budget documents, on NammaTN.' }, loadComponent: () => import('./pages/budget/budget-departments.component').then((m) => m.BudgetDepartmentsComponent) },
          { path: 'revisions', title: 'Tamil Nadu budget: RBE versus IBE', data: { description: 'Revised budget estimates (RBE) compared with interim budget estimates (IBE) for Tamil Nadu, with the official demand books behind them, on NammaTN.' }, loadComponent: () => import('./pages/budget/budget-revisions.component').then((m) => m.BudgetRevisionsComponent) },
          {
            path: 'announcements',
            redirectTo: () => inject(Router).createUrlTree(['/announcements'], { queryParams: { type: 'budget' } }),
          },
          { path: 'sources', title: 'Tamil Nadu budget: sources & downloads', data: { description: 'Every official document behind Tamil Nadu’s budget figures on NammaTN — Finance Department publications, CAG accounts and audit reports, Policy Notes — and the data as CSV downloads.' }, loadComponent: () => import('./pages/budget/budget-sources.component').then((m) => m.BudgetSourcesComponent) },
          { path: 'works', title: 'Tamil Nadu budget: list of works', data: { description: 'Works listed in Tamil Nadu’s budget works books, with their source-backed locations, on NammaTN.' }, loadComponent: () => import('./pages/budget/budget-works.component').then((m) => m.BudgetWorksComponent) },
          {
            path: 'delivery',
            redirectTo: () => inject(Router).createUrlTree(['/announcements'], { queryParams: { type: 'budget' } }),
          },
          { path: 'local', title: 'Tamil Nadu budget by district', data: { description: 'The Tamil Nadu budget for your district — key figures and the budget announcements for each district, on NammaTN.' }, loadComponent: () => import('./pages/budget/budget-local.component').then((m) => m.BudgetLocalComponent) },
        ],
      },

      // ── Legacy scheme directory URL — schemes now live in commitments & delivery. ──
      {
        path: 'schemes',
        redirectTo: () => inject(Router).createUrlTree(['/announcements'], { queryParams: { type: 'scheme' } }),
      },

      // ── Department budget workspace — superseded by the standalone Finance
      //    Portal. Redirect so bookmarks and any inbound links land there. ──
      { path: 'budget-admin', redirectTo: '/finance-portal', pathMatch: 'full' },

      // ── Department workspace hub — superseded by the standalone Department
      //    Portal. Redirect so bookmarks and any inbound links land there. ──
      { path: 'department', redirectTo: '/department-portal', pathMatch: 'full' },

      // ── NammaTN Makkal Arangam — public petitions + policy consultations. ──
      { path: 'makkal-arangam', title: 'NammaTN Makkal Arangam', data: { description: 'NammaTN Makkal Arangam — start or sign a public petition for Tamil Nadu and see replies recorded from departments. Independent: not the Government’s portal.' }, loadComponent: () => import('./pages/makkal-arangam/makkal-arangam.component').then((m) => m.MakkalArangamComponent) },
      { path: 'makkal-arangam/new', title: 'Start a petition', data: { robots: 'noindex' }, loadComponent: () => import('./pages/makkal-arangam/petition-start.component').then((m) => m.PetitionStartComponent) },
      { path: 'makkal-arangam/:id', loadComponent: () => import('./pages/makkal-arangam/petition-detail.component').then((m) => m.PetitionDetailComponent) },

      // ── Notifications (authed) ──
      {
        path: 'notifications',
        title: 'Notifications',
        canActivate: [authGuard],
        loadComponent: () => import('./pages/notifications/notifications.component').then((m) => m.NotificationsComponent)
      },

      // ── Government official workspace (role-guarded 'official') — redirects
      //    to the standalone Department Portal ──
      { path: 'gov', redirectTo: '/department-portal', pathMatch: 'full' },
      { path: 'gov/queue', redirectTo: '/department-portal/issues', pathMatch: 'full' },
      { path: 'gov/overview', redirectTo: '/department-portal/home', pathMatch: 'full' },

      // ── Police desk (role-guarded 'police') — redirects to the new portal ──
      { path: 'police-desk', redirectTo: '/police-portal', pathMatch: 'full' },
      { path: 'police-desk/queue', redirectTo: '/police-portal/issues', pathMatch: 'full' },
      { path: 'police-desk/overview', redirectTo: '/police-portal/home', pathMatch: 'full' },

      // ── Elected-representative workspace (role-guarded 'representative') ──
      {
        path: 'rep',
        canActivate: [authGuard, roleGuard(['representative'])],
        loadComponent: () => import('./pages/representative/rep-shell.component').then((m) => m.RepShellComponent),
        children: [
          { path: '', pathMatch: 'full', redirectTo: 'queue' },
          { path: 'queue', title: 'Constituency queue', loadComponent: () => import('./pages/representative/rep-queue.component').then((m) => m.RepQueueComponent) },
          { path: 'overview', title: 'Constituency overview', loadComponent: () => import('./pages/representative/rep-overview.component').then((m) => m.RepOverviewComponent) }
        ]
      },

      // ── User profile ──
      {
        path: 'profile',
        title: 'My profile',
        canActivate: [authGuard],
        loadComponent: () => import('./pages/profile/profile.component').then((m) => m.ProfileComponent)
      },

      // ── My Contributions — now a tab inside the profile page; this path keeps
      //    existing deep-links working by opening the Contributions tab. ──
      {
        path: 'contributions',
        title: 'My contributions',
        canActivate: [authGuard],
        data: { tab: 'contributions' },
        loadComponent: () => import('./pages/profile/profile.component').then((m) => m.ProfileComponent)
      },

      // ── Open data (public) — downloadable civic dataset (CSV / GeoJSON) ──
      { path: 'open-data', title: 'Open Data', loadComponent: () => import('./pages/open-data/open-data.component').then((m) => m.OpenDataComponent) },

      // ── About (public) — who builds NammaTN, funding, independence, contact ──
      { path: 'about', title: 'About', loadComponent: () => import('./pages/about/about.component').then((m) => m.AboutComponent) },

      // ── Design system reference (public, noindex; not in the sitemap or the
      //    sidebar) — every spartan helm component + src/app/ui page pattern. ──
      { path: 'design-system', title: 'Design system', data: { robots: 'noindex' }, loadComponent: () => import('./pages/design-system/design-system.component').then((m) => m.DesignSystemComponent) },

      // ── Legal (public) — privacy, terms & disclaimer ──
      { path: 'privacy', title: 'Privacy', loadComponent: () => import('./pages/legal/privacy.component').then((m) => m.PrivacyComponent) },
      { path: 'terms', title: 'Terms', loadComponent: () => import('./pages/legal/terms.component').then((m) => m.TermsComponent) },
      { path: 'disclaimer', title: 'Disclaimer', loadComponent: () => import('./pages/legal/disclaimer.component').then((m) => m.DisclaimerComponent) },

      // ── Crime & Safety Insights — relocated into the standalone Police Portal
      //    (analysts/admins granted `crime_insights` or `admin` reach it there
      //    without needing an active police assignment). Redirect old deep-links. ──
      { path: 'insights/crime', redirectTo: '/police-portal/crime-insights', pathMatch: 'full' },

      // ── CM / Ministers governance dashboard — restricted to the `cm_dashboard`
      //    role (admins included); deeper insights kept off the public view. ──
      {
        path: 'insights/cm',
        title: 'CM Governance Dashboard',
        canActivate: [authGuard, roleGuard(['cm_dashboard', 'admin'])],
        loadComponent: () => import('./pages/insights/cm-dashboard.component').then((m) => m.CmDashboardComponent)
      },

      // ── Admin only ──
      {
        path: 'admin/social/directory',
        title: 'Government X directory',
        canActivate: [authGuard, roleGuard(['admin'])],
        loadComponent: () =>
          import('./pages/admin/admin-social-directory.component').then((m) => m.AdminSocialDirectoryComponent)
      },
      {
        path: 'admin/petitions',
        title: 'Petitions',
        canActivate: [authGuard, roleGuard(['admin'])],
        loadComponent: () =>
          import('./pages/admin/admin-petitions.component').then((m) => m.AdminPetitionsComponent)
      },
      {
        path: 'admin/visits',
        title: 'Visitors',
        canActivate: [authGuard, roleGuard(['admin'])],
        loadComponent: () =>
          import('./pages/admin/admin-visits.component').then((m) => m.AdminVisitsComponent)
      },
      {
        path: 'admin/officer-updates',
        title: 'Officer updates',
        canActivate: [authGuard, roleGuard(['admin'])],
        loadComponent: () =>
          import('./pages/admin/admin-officer-updates.component').then((m) => m.AdminOfficerUpdatesComponent)
      },
      {
        path: 'admin/policy-notes',
        title: 'Policy Note review',
        canActivate: [authGuard, roleGuard(['admin'])],
        loadComponent: () =>
          import('./pages/admin/admin-policy-notes-review.component').then((m) => m.AdminPolicyNotesReviewComponent)
      },
      {
        path: 'admin/budget-announcements',
        title: 'Budget announcement review',
        canActivate: [authGuard, roleGuard(['admin'])],
        loadComponent: () =>
          import('./pages/admin/admin-budget-announcements-review.component').then((m) => m.AdminBudgetAnnouncementsReviewComponent)
      },
      {
        path: 'admin/budget-rollover',
        title: 'Budget rollover',
        canActivate: [authGuard, roleGuard(['admin'])],
        loadComponent: () =>
          import('./pages/admin/admin-budget-rollover.component').then((m) => m.AdminBudgetRolloverComponent)
      },
      {
        path: 'admin/commitments',
        title: 'Commitment evidence review',
        canActivate: [authGuard, roleGuard(['admin'])],
        loadComponent: () =>
          import('./pages/admin/admin-commitments-review.component').then((m) => m.AdminCommitmentsReviewComponent)
      },
      {
        path: 'admin/social/feedback',
        title: 'Citizen feedback on X tags',
        canActivate: [authGuard, roleGuard(['admin'])],
        loadComponent: () =>
          import('./pages/admin/admin-social-feedback.component').then((m) => m.AdminSocialFeedbackComponent)
      },
      {
        path: 'admin/social/officials',
        title: 'Office-holder X handles',
        canActivate: [authGuard, roleGuard(['admin'])],
        loadComponent: () =>
          import('./pages/admin/admin-social-officials.component').then((m) => m.AdminSocialOfficialsComponent)
      },
      {
        path: 'admin/feedback',
        title: 'Public feedback — Admin',
        canActivate: [authGuard, roleGuard(['admin'])],
        loadComponent: () =>
          import('./pages/admin/admin-feedback.component').then((m) => m.AdminFeedbackComponent)
      },
      {
        path: 'admin',
        title: 'Admin',
        canActivate: [authGuard, roleGuard(['admin'])],
        loadComponent: () => import('./pages/admin/admin.component').then((m) => m.AdminComponent)
      },
      {
        // Dedicated user-provisioning page within the admin console.
        path: 'admin/users/new',
        title: 'Create user — Admin',
        canActivate: [authGuard, roleGuard(['admin'])],
        loadComponent: () =>
          import('./pages/admin/admin-user-provision.component').then((m) => m.AdminUserProvisionComponent)
      },
      {
        // Enable/disable the per-constituency MLA portals (staged rollout).
        path: 'admin/constituency-portals',
        title: 'Constituency portals — Admin',
        canActivate: [authGuard, roleGuard(['admin'])],
        loadComponent: () =>
          import('./pages/admin/admin-constituency-portals.component').then((m) => m.AdminConstituencyPortalsComponent)
      },
      {
        path: 'admin/industries',
        title: 'Industries Data Desk — Admin',
        canActivate: [authGuard, roleGuard(['admin'])],
        loadComponent: () =>
          import('./pages/admin/admin-industries.component').then((m) => m.AdminIndustriesComponent)
      },

      // ── One-door smart landing — /portal. Signed-in staff hit this and are bounced
      // to their correct standalone portal by role (see portal-landing.guard.ts);
      // PORTAL_MODULES (core/portal/portal-modules.ts) documents what they'll find
      // once there. Admins fall through the guard (no matching redirect) to the
      // directory component, which lists every department and links to its portal.
      // Inside ShellComponent so the directory keeps the sidebar + page padding —
      // it's a navigation page, not a portal workspace. ──
      {
        path: 'portal',
        title: 'Department Portal',
        canActivate: [authGuard, portalLandingGuard],
        loadComponent: () =>
          import('./pages/portal-directory/portal-directory.component').then((m) => m.PortalDirectoryComponent),
      }
    ]
  },
  // ── Health Department Operations Portal — standalone shell (NOT inside ShellComponent).
  // Role-gated: health_dept (ministry), health_district, hospital_manager, or admin.
  {
    path: 'health-portal',
    canActivate: [authGuard, roleGuard(['health_dept', 'health_district', 'hospital_manager', 'admin'])],
    loadComponent: () => import('./pages/health-portal/health-portal-shell.component').then((m) => m.HealthPortalShellComponent),
    children: [
      { path: '', pathMatch: 'full', redirectTo: 'home' },
      {
        path: 'home',
        title: 'Health Portal',
        loadComponent: () => import('./pages/health-portal/health-portal-home.component').then((m) => m.HealthPortalHomeComponent)
      },
      {
        path: 'hospitals',
        title: 'Hospitals — Health Portal',
        loadComponent: () => import('./pages/health-portal/health-portal-hospitals.component').then((m) => m.HealthPortalHospitalsComponent)
      },
      {
        // Reuse the existing rich tabbed workspace inside the portal shell.
        // The workspace detects `/health-portal` in the URL and adjusts its back-link.
        path: 'hospitals/:id',
        title: 'Manage hospital — Health Portal',
        loadComponent: () => import('./pages/hospitals/hospital-manage.component').then((m) => m.HospitalManageComponent)
      },
      {
        // People & access: district officers (ministry) + hospital managers (ministry/district).
        path: 'people',
        title: 'People — Health Portal',
        loadComponent: () => import('./pages/health-portal/health-portal-people.component').then((m) => m.HealthPortalPeopleComponent)
      },
      {
        // Health issues in scope — reply-only official responses.
        path: 'issues',
        title: 'Issues — Health Portal',
        loadComponent: () => import('./pages/health-portal/health-portal-issues.component').then((m) => m.HealthPortalIssuesComponent)
      },
      {
        path: 'insights',
        title: 'Insights — Health Portal',
        loadComponent: () => import('./pages/health-portal/health-portal-insights.component').then((m) => m.HealthPortalInsightsComponent)
      },
      {
        path: 'map',
        title: 'Map — Health Portal',
        loadComponent: () => import('./pages/health-portal/health-portal-map.component').then((m) => m.HealthPortalMapComponent)
      },
      {
        // Full issue detail — reuses the shared citizen component, which renders
        // inside this portal's own chrome (no citizen sidebar). It detects
        // `/health-portal` in the URL to adapt its back-link/navigation.
        path: 'issues/:id',
        title: 'Issue — Health Portal',
        loadComponent: () => import('./pages/issues/issue-detail.component').then((m) => m.IssueDetailComponent)
      },
      {
        // Common editable subpages — reuse the generic Department Portal editors,
        // locked to the Health department by the shell (ActingDepartmentService).
        // Nav-gated to the Health state-lead / admin; the backend re-checks writes.
        path: 'organisation',
        title: 'Organisation — Health Portal',
        loadComponent: () => import('./pages/department-portal/department-portal-organisation.component').then((m) => m.DepartmentPortalOrganisationComponent)
      },
      {
        path: 'financials-report',
        title: 'Financials — Health Portal',
        loadComponent: () => import('./pages/department-portal/department-portal-my-financials.component').then((m) => m.DepartmentPortalMyFinancialsComponent)
      },
      {
        path: 'workforce-strength',
        title: 'Workforce — Health Portal',
        loadComponent: () => import('./pages/department-portal/department-portal-my-workforce.component').then((m) => m.DepartmentPortalMyWorkforceComponent)
      }
    ]
  },
  // ── Energy Portal — standalone operations desk for Energy Dept staff.
  //    Own shell (no citizen sidebar); energy officials hold the generic
  //    'official' role scoped to the 'energy' department, so Issues/Insights/Map
  //    reuse the shared scoped surfaces.
  {
    path: 'energy-portal',
    canActivate: [authGuard, roleGuard(['energy', 'admin'])],
    loadComponent: () => import('./pages/energy-portal/energy-portal-shell.component').then((m) => m.EnergyPortalShellComponent),
    children: [
      { path: '', pathMatch: 'full', redirectTo: 'home' },
      {
        path: 'home',
        title: 'Energy Portal',
        loadComponent: () => import('./pages/energy-portal/energy-portal-home.component').then((m) => m.EnergyPortalHomeComponent)
      },
      {
        path: 'substations',
        title: 'Substations — Energy Portal',
        loadComponent: () => import('./pages/energy-portal/energy-portal-substations.component').then((m) => m.EnergyPortalSubstationsComponent)
      },
      {
        path: 'generation',
        title: 'Generation — Energy Portal',
        loadComponent: () => import('./pages/energy-portal/energy-portal-generation.component').then((m) => m.EnergyPortalGenerationComponent)
      },
      {
        // Electricity / streetlight grievances in scope.
        path: 'issues',
        title: 'Issues — Energy Portal',
        loadComponent: () => import('./pages/energy-portal/energy-portal-issues.component').then((m) => m.EnergyPortalIssuesComponent)
      },
      {
        path: 'insights',
        title: 'Insights — Energy Portal',
        loadComponent: () => import('./pages/energy-portal/energy-portal-insights.component').then((m) => m.EnergyPortalInsightsComponent)
      },
      {
        path: 'map',
        title: 'Map — Energy Portal',
        loadComponent: () => import('./pages/energy-portal/energy-portal-map.component').then((m) => m.EnergyPortalMapComponent)
      },
      {
        // Freshness of every official source behind /energy (staff only).
        path: 'sources',
        title: 'Data sources — Energy Portal',
        loadComponent: () => import('./pages/energy-portal/energy-portal-sources.component').then((m) => m.EnergyPortalSourcesComponent)
      },
      {
        // Staff provisioning — reuses the generic Department Portal provisioning
        // (state-lead delegated + admin), which is department-agnostic.
        path: 'people',
        title: 'People — Energy Portal',
        loadComponent: () => import('./pages/department-portal/department-portal-people.component').then((m) => m.DepartmentPortalPeopleComponent)
      },
      {
        // Common editable subpages — reuse the generic Department Portal editors,
        // which self-resolve the caller's own led department (energy) and degrade
        // to an empty state for non-leads; the backend re-checks every write.
        // Nav-gated in the shell to the energy state-lead / admin. These tally
        // into the Finance + HR Management roll-ups exactly as for any department.
        path: 'organisation',
        title: 'Organisation — Energy Portal',
        loadComponent: () => import('./pages/department-portal/department-portal-organisation.component').then((m) => m.DepartmentPortalOrganisationComponent)
      },
      {
        path: 'financials-report',
        title: 'Financials — Energy Portal',
        loadComponent: () => import('./pages/department-portal/department-portal-my-financials.component').then((m) => m.DepartmentPortalMyFinancialsComponent)
      },
      {
        path: 'workforce-strength',
        title: 'Workforce — Energy Portal',
        loadComponent: () => import('./pages/department-portal/department-portal-my-workforce.component').then((m) => m.DepartmentPortalMyWorkforceComponent)
      },
      {
        // Full issue detail — reuses the shared citizen component inside this
        // portal's own chrome (it detects the portal path in the URL).
        path: 'issues/:id',
        title: 'Issue — Energy Portal',
        loadComponent: () => import('./pages/issues/issue-detail.component').then((m) => m.IssueDetailComponent)
      }
    ]
  },
  // ── Finance Portal — standalone back-office for Finance Dept staff.
  //    Own shell (no citizen sidebar); gated to 'finance' and 'admin' roles.
  {
    path: 'finance-portal',
    canActivate: [authGuard, roleGuard(['finance', 'admin'])],
    loadComponent: () =>
      import('./pages/finance-portal/finance-portal-shell.component').then(
        (m) => m.FinancePortalShellComponent
      ),
    children: [
      {
        path: '',
        pathMatch: 'full',
        title: 'Finance Portal',
        loadComponent: () =>
          import('./pages/finance-portal/finance-portal-home.component').then(
            (m) => m.FinancePortalHomeComponent
          )
      },
      {
        path: 'state-position',
        title: 'State Fiscal Position — Finance Portal',
        loadComponent: () =>
          import('./pages/finance-portal/finance-portal-state-position.component').then(
            (m) => m.FinancePortalStatePositionComponent
          )
      },
      {
        path: 'departments',
        title: 'Department Allocations — Finance Portal',
        loadComponent: () =>
          import('./pages/finance-portal/finance-portal-departments.component').then(
            (m) => m.FinancePortalDepartmentsComponent
          )
      },
      {
        path: 'quarterly',
        title: 'Quarterly Ledger — Finance Portal',
        loadComponent: () =>
          import('./pages/finance-portal/finance-portal-quarterly.component').then(
            (m) => m.FinancePortalQuarterlyComponent
          )
      },
      {
        path: 'schemes',
        title: 'Schemes Editor — Finance Portal',
        loadComponent: () =>
          import('./pages/finance-portal/finance-portal-schemes.component').then(
            (m) => m.FinancePortalSchemesComponent
          )
      },
      {
        path: 'trends',
        title: 'Fiscal Trends — Finance Portal',
        loadComponent: () =>
          import('./pages/finance-portal/finance-portal-trends.component').then(
            (m) => m.FinancePortalTrendsComponent
          )
      },
      {
        // Common editable subpages — reuse the generic Department Portal editors,
        // locked to the Finance department by the shell (ActingDepartmentService).
        // Nav-gated to the Finance lead / admin; the backend re-checks writes.
        path: 'organisation',
        title: 'Organisation — Finance Portal',
        loadComponent: () =>
          import('./pages/department-portal/department-portal-organisation.component').then(
            (m) => m.DepartmentPortalOrganisationComponent
          )
      },
      {
        path: 'financials-report',
        title: 'Financials — Finance Portal',
        loadComponent: () =>
          import('./pages/department-portal/department-portal-my-financials.component').then(
            (m) => m.DepartmentPortalMyFinancialsComponent
          )
      },
      {
        path: 'workforce-strength',
        title: 'Workforce — Finance Portal',
        loadComponent: () =>
          import('./pages/department-portal/department-portal-my-workforce.component').then(
            (m) => m.DepartmentPortalMyWorkforceComponent
          )
      }
    ]
  },
  // ── Police Operations Portal — STANDALONE (no citizen sidebar) ──
  // Placed as a TOP-LEVEL sibling of the ShellComponent route (path: ''),
  // so the citizen sidebar/shell NEVER renders here.
  {
    path: 'police-portal',
    loadComponent: () =>
      import('./pages/police-portal/police-portal-shell.component').then((m) => m.PolicePortalShellComponent),
    // Widened beyond 'police': the Crime & Safety Insights tab now lives here
    // too, so analysts/admins granted `crime_insights` (or `admin`) can reach
    // the portal without an active police assignment. Nav visibility inside
    // the shell still scopes Home/Routed Issues/People to actual officers.
    canActivate: [authGuard, roleGuard(['police', 'crime_insights', 'admin'])],
    children: [
      { path: '', pathMatch: 'full', redirectTo: 'home' },
      {
        path: 'home',
        title: 'Police Portal',
        loadComponent: () =>
          import('./pages/police-portal/police-portal-home.component').then(
            (m) => m.PolicePortalHomeComponent
          ),
      },
      {
        path: 'issues',
        title: 'Routed Issues',
        loadComponent: () =>
          import('./pages/police-desk/police-queue.component').then(
            (m) => m.PoliceQueueComponent
          ),
      },
      {
        // Full issue detail — reuses the shared citizen component inside this
        // portal's own chrome (no citizen sidebar). It detects `/police-portal`
        // in the URL to adapt its back-link/navigation.
        path: 'issues/:id',
        title: 'Issue — Police Portal',
        loadComponent: () =>
          import('./pages/issues/issue-detail.component').then(
            (m) => m.IssueDetailComponent
          ),
      },
      {
        path: 'crime-insights',
        title: 'Crime & Safety Insights',
        loadComponent: () =>
          import('./pages/insights/crime-insights.component').then(
            (m) => m.CrimeInsightsComponent
          ),
      },
      {
        path: 'insights',
        title: 'Insights — Police Portal',
        loadComponent: () =>
          import('./pages/police-portal/police-portal-insights.component').then(
            (m) => m.PolicePortalInsightsComponent
          ),
      },
      {
        path: 'map',
        title: 'Map — Police Portal',
        loadComponent: () =>
          import('./pages/police-portal/police-portal-map.component').then(
            (m) => m.PolicePortalMapComponent
          ),
      },
      {
        path: 'people',
        title: 'Police People',
        loadComponent: () =>
          import('./pages/police-portal/police-portal-people.component').then(
            (m) => m.PolicePortalPeopleComponent
          ),
      },
      {
        // Common editable subpages — the Home department's Organisation /
        // Financials / Workforce, locked to 'home' by the shell
        // (ActingDepartmentService). Nav-gated to admin; the backend re-checks
        // writes (only admin / a 'home' official lead can mutate).
        path: 'organisation',
        title: 'Organisation — Police Portal',
        loadComponent: () =>
          import('./pages/department-portal/department-portal-organisation.component').then(
            (m) => m.DepartmentPortalOrganisationComponent
          ),
      },
      {
        path: 'financials-report',
        title: 'Financials — Police Portal',
        loadComponent: () =>
          import('./pages/department-portal/department-portal-my-financials.component').then(
            (m) => m.DepartmentPortalMyFinancialsComponent
          ),
      },
      {
        path: 'workforce-strength',
        title: 'Workforce — Police Portal',
        loadComponent: () =>
          import('./pages/department-portal/department-portal-my-workforce.component').then(
            (m) => m.DepartmentPortalMyWorkforceComponent
          ),
      },
    ],
  },
  // ── Department Portal — STANDALONE (no citizen sidebar) ──
  // Generic triage workspace for the ~40 departments that aren't Police/Health/
  // Finance: view scoped issues (status/reassign happen on the shared issue
  // detail page), department stats, and admin-only staff provisioning.
  {
    path: 'department-portal',
    canActivate: [authGuard, roleGuard(['official', 'admin'])],
    loadComponent: () =>
      import('./pages/department-portal/department-portal-shell.component').then(
        (m) => m.DepartmentPortalShellComponent
      ),
    children: [
      { path: '', pathMatch: 'full', redirectTo: 'home' },
      {
        path: 'home',
        title: 'Department Portal',
        loadComponent: () =>
          import('./pages/department-portal/department-portal-home.component').then(
            (m) => m.DepartmentPortalHomeComponent
          ),
      },
      {
        path: 'issues',
        title: 'Routed Issues — Department Portal',
        loadComponent: () =>
          import('./pages/department-portal/department-portal-issues.component').then(
            (m) => m.DepartmentPortalIssuesComponent
          ),
      },
      {
        path: 'people',
        title: 'People — Department Portal',
        // Admins provision any department; state-level department leads provision
        // their own district staff. Fine-grained authority is enforced in the
        // component + backend.
        canActivate: [roleGuard(['official', 'admin'])],
        loadComponent: () =>
          import('./pages/department-portal/department-portal-people.component').then(
            (m) => m.DepartmentPortalPeopleComponent
          ),
      },
      {
        // Common editable subpage — organisation structure (postings +
        // officers). Nav-gated in the shell to department leads / HR Management
        // / an admin acting on a department; the backend re-checks every write
        // (DepartmentOrgHandler.authorizeStructure).
        path: 'organisation',
        title: 'Organisation — Department Portal',
        loadComponent: () =>
          import('./pages/department-portal/department-portal-organisation.component').then(
            (m) => m.DepartmentPortalOrganisationComponent
          ),
      },
      {
        // Common editable subpage — the department's OWN workforce: cadre &
        // service strength drilled into postings (sanctioned / in-position;
        // vacant derived). Nav-gated to leads / HR Management / an admin acting
        // on the department; backend re-checks (HRMHandler.authorizeDept).
        // Rolls up into the HR Management 'workforce' consolidated matrix.
        path: 'workforce-strength',
        title: 'Workforce — Department Portal',
        loadComponent: () =>
          import('./pages/department-portal/department-portal-my-workforce.component').then(
            (m) => m.DepartmentPortalMyWorkforceComponent
          ),
      },
      {
        // Common editable subpage — the department's OWN financials: reports
        // actuals / opening debt / quarterly ledger against the Finance-set
        // allocation (read-only), via the department-scoped budget endpoints.
        // Nav-gated in the shell to the department's leads / an admin acting on
        // it; the backend re-checks (CanManageDepartment). Distinct from the
        // HR Management 'financials' cross-department roll-up below.
        path: 'financials-report',
        title: 'Financials — Department Portal',
        loadComponent: () =>
          import('./pages/department-portal/department-portal-my-financials.component').then(
            (m) => m.DepartmentPortalMyFinancialsComponent
          ),
      },
      {
        // PWD-only extension tabs (Phase 3) — nav-gated to public-works
        // officials in the shell; the views themselves degrade to empty states.
        path: 'water-assets',
        title: 'Water assets — Department Portal',
        loadComponent: () =>
          import('./pages/department-portal/department-portal-water-assets.component').then(
            (m) => m.DepartmentPortalWaterAssetsComponent
          ),
      },
      {
        path: 'monsoon',
        title: 'Monsoon readiness — Department Portal',
        loadComponent: () =>
          import('./pages/department-portal/department-portal-monsoon.component').then(
            (m) => m.DepartmentPortalMonsoonComponent
          ),
      },
      {
        // Natural Resources-only extension tabs (N2) — nav-gated to
        // natural-resources officials in the shell; the views themselves
        // degrade to empty states for anyone else who navigates here directly.
        path: 'mineral-assets',
        title: 'Mineral assets — Department Portal',
        loadComponent: () =>
          import('./pages/department-portal/department-portal-mineral-assets.component').then(
            (m) => m.DepartmentPortalMineralAssetsComponent
          ),
      },
      {
        path: 'enforcement',
        title: 'Enforcement — Department Portal',
        loadComponent: () =>
          import('./pages/department-portal/department-portal-enforcement.component').then(
            (m) => m.DepartmentPortalEnforcementComponent
          ),
      },
      {
        // HR Management-only extension tab (H1) — nav-gated to hr-management
        // officials in the shell; the view itself degrades to an empty state
        // for anyone else who navigates here directly.
        path: 'workforce',
        title: 'Workforce — Department Portal',
        loadComponent: () =>
          import('./pages/department-portal/department-portal-workforce.component').then(
            (m) => m.DepartmentPortalWorkforceComponent
          ),
      },
      {
        // HR Management-only extension tab (H2) — the AIS roster + officer↔
        // post mapping maintenance UI, relocated from /government/officers.
        // Nav-gated to hr-management officials in the shell.
        path: 'cadre',
        title: 'Cadre (AIS) — Department Portal',
        loadComponent: () =>
          import('./pages/department-portal/department-portal-cadre.component').then(
            (m) => m.DepartmentPortalCadreComponent
          ),
      },
      {
        // HR Management-only extension tab (H2) — the cadre_posts eligibility /
        // service-rules registry, read-only (see component doc comment for why).
        // Nav-gated to hr-management officials in the shell.
        path: 'eligibility',
        title: 'Eligibility — Department Portal',
        loadComponent: () =>
          import('./pages/department-portal/department-portal-eligibility.component').then(
            (m) => m.DepartmentPortalEligibilityComponent
          ),
      },
      {
        // HR Management-only extension tab (H4) — cross-department financial
        // roll-up (allocation/scheme totals, sortable) + the state-level
        // establishment aggregate. Nav-gated to hr-management officials in
        // the shell; the view itself degrades to an empty state for anyone
        // else who navigates here directly.
        path: 'financials',
        title: 'Financials — Department Portal',
        loadComponent: () =>
          import('./pages/department-portal/department-portal-financials.component').then(
            (m) => m.DepartmentPortalFinancialsComponent
          ),
      },
      {
        path: 'insights',
        title: 'Insights — Department Portal',
        loadComponent: () =>
          import('./pages/department-portal/department-portal-insights.component').then(
            (m) => m.DepartmentPortalInsightsComponent
          ),
      },
      {
        path: 'map',
        title: 'Map — Department Portal',
        loadComponent: () =>
          import('./pages/department-portal/department-portal-map.component').then(
            (m) => m.DepartmentPortalMapComponent
          ),
      },
      {
        // Full issue detail — reuses the shared citizen component inside this
        // portal's own chrome (no citizen sidebar). It detects `/department-portal`
        // in the URL to adapt its back-link/navigation.
        path: 'issues/:id',
        title: 'Issue — Department Portal',
        loadComponent: () =>
          import('./pages/issues/issue-detail.component').then(
            (m) => m.IssueDetailComponent
          ),
      },
    ],
  },
  // Unknown routes: a real not-found page (noindex; nginx sends HTTP 404 for
  // unknown top-level paths) instead of silently redirecting to the home page.
  { path: '**', title: 'Page not found', data: { robots: 'noindex' }, loadComponent: () => import('./pages/not-found/not-found.component').then((m) => m.NotFoundComponent) }
];
