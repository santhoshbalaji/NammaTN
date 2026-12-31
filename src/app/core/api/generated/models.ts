// DO NOT EDIT — generated from backend/api/openapi.json by scripts/openapi-codegen/generate.mjs. Run `npm run api:gen`.
/* eslint-disable */

export interface AnnouncementAmount {
  value: number;
  unit: string; // (one of: INR crore, INR lakh)
}

export interface AnnouncementCandidate {
  id: number;
  fiscalYear: string;
  registryId: string;
  departmentSlug: string;
  departmentGroup: string;
  demandNo: number;
  title: string;
  announcementType: string;
  targetScope: string;
  geography: string;
  districtSlugs: string[];
  districtMappingBasis: string;
  districtMappingNote: string;
  currentYearAmount?: AnnouncementAmount | null;
  totalProjectCost?: AnnouncementAmount | null;
  nonAdditive: boolean;
  reconciliationNote: string;
  speechReference: string;
  sourceUrl: string;
  page: number;
  sourceText: string;
  status: string; // (one of: pending, approved, rejected)
  reviewNote: string;
  reviewedBy: string;
  reviewedAt?: string | null;
  createdAt: string;
  resubmitted: boolean;
}

export interface AnnouncementCandidateQueue {
  items: AnnouncementCandidate[];
  counts: Record<string, number>;
}

export interface AnnouncementCandidateReview {
  note?: string;
  checked?: boolean;
}

export interface AppConfig {
  platform?: string;
  currentVersion?: string;
  minSupportedVersion?: string;
  latestVersion?: string;
  upgradeRequired?: boolean;
  upgradeAvailable?: boolean;
  featureFlags?: Record<string, boolean>;
  officialMakkalArangamUrl?: string;
}

export interface AppleSignInRequest {
  identityToken: string;
  rawNonce?: string;
  fullName?: string;
}

export interface AreaFollowRequest {
  follower: string;
  district?: string;
  lang?: string;
  subscription?: Record<string, unknown>;
}

export interface AssetDepartmentRelation {
  departmentSlug: string;
  departmentName: string;
  relation: string;
}

export interface AuditedAccounts {
  year: string;
  years: string[];
  sourceUrl: string;
  listingUrl: string;
  readByOcr: boolean;
  transcribed: boolean;
  provision: number;
  actual: number;
  saving: number;
  grants: AuditedGrant[];
  trend: AuditedYear[];
}

export interface AuditedGrant {
  key: string;
  number?: number;
  name: string;
  pageUrl: string;
  departmentSlugs: string[];
  netOfRecoveries: boolean;
  statewideCharge: boolean;
  provision: number;
  actual: number;
  saving: number;
  savingPct?: number | null;
  surrendered: number;
  lines: AuditedLine[];
}

export interface AuditedLine {
  section: string; // (one of: revenue, capital, loan)
  kind: string; // (one of: voted, charged)
  original: number;
  supplementary: number;
  provision: number;
  actual: number;
  saving: number;
  surrendered?: number | null;
}

export interface AuditedYear {
  year: string;
  sourceUrl: string;
  readByOcr: boolean;
  transcribed: boolean;
  provision: number;
  actual: number;
  saving: number;
  savingPct: unknown;
  surrendered: number;
}

export interface AuditEntry {
  id?: number;
  actorId?: string;
  actorName?: string;
  action?: string;
  target?: string;
  ipHash?: string;
  status?: number;
  createdAt?: string;
}

export interface AuditFinding {
  reportId: string;
  reportNumber: string;
  reportTitle: string;
  reportType: string;
  tabledDate: string;
  kind: string; // (one of: paragraph, recommendation, conclusion, overview)
  para: string;
  title: string;
  section: string;
  chapter: string;
  department: string;
  pdfPage: number;
  pageUrl: string;
  refParas: string[];
  refPageUrl: string;
  summary: string;
  amountsCr: number[];
  scanned: boolean;
}

export interface AuthResponse {
  accessToken?: string;
  refreshToken?: string;
  user?: User;
}

export interface BudgetCurrentYear {
  current: string;
  previous: string;
  running: string;
  upcoming: string[];
  years: string[];
}

export interface BudgetFigureColumn {
  key: string;
  fiscalYear: string;
  stage: string; // (one of: accounts, re, be, ibe, rbe, estimate, spentToDate)
  label: string;
}

export interface BudgetRollover {
  targetYear: string;
  scheduled: boolean;
  running: boolean;
  datasets: BudgetRolloverDataset[];
  sources: BudgetWatchSource[];
}

export interface BudgetRolloverDataset {
  key: string; // (one of: demand_books, speech, citizen_budget, mtfp, works_books, pub60, policy_notes, cag_appropriation, cag_finance, rbi_state_finances)
  fiscalYear: string;
  state: string; // (one of: none, detected, arriving, changed)
  found: number;
  expected: number;
  firstSeenAt?: string;
  lastSeenAt?: string;
  changedAt?: string;
  nextAction: string;
  documents: BudgetWatchDocument[];
}

export interface BudgetSourceIndex {
  department?: string;
  fiscalYear: string;
  documents: SourceDocument[];
  datasets: DownloadDataset[];
}

export interface BudgetWatchDocument {
  fiscalYear: string;
  dataset: string;
  url: string;
  title: string;
  item?: string;
  sourceKey: string;
  sha256?: string;
  previousSha256?: string;
  sizeBytes: number;
  seenCount: number;
  checkError?: string;
  listingOnly: boolean;
  firstSeenAt: string;
  lastSeenAt?: string;
  confirmedAt?: string;
  changedAt?: string;
}

export interface BudgetWatchSource {
  key: string;
  name: string;
  url: string;
  lastAttemptAt?: string;
  lastSuccessAt?: string;
  failingSince?: string;
  lastError?: string;
  lastItems: number;
  lastMatches: number;
}

export interface BudgetWorkLine {
  id: string;
  publication: string;
  departmentSlug: string;
  demand: number;
  head: string;
  headTitle: string;
  serial: number;
  code: string;
  title: string;
  titleFromHead: boolean;
  group: string;
  division: string;
  districts: string[];
  districtBasis: string; // (one of: named, division, )
  sanction: string;
  sanctioned?: number | null;
  kind: string;
  page: number;
  pageUrl: string;
  estimate?: number | null;
  spentTo2025?: number | null;
  re2025?: number | null;
  ibe2026?: number | null;
  rbe2026?: number | null;
  values?: Record<string, number | null>;
  electrical?: Record<string, unknown>;
  electricalDivision?: string;
}

export interface CadrePost {
  id: number;
  designation: string;
  cadreType: string; // (one of: ais, state, subordinate)
  service?: string;
  departmentSlug?: string;
  recruitmentMethod?: string; // (one of: direct, promotion, both, )
  feederCategory?: string;
  qualifyingService?: string;
  eligibility?: string;
  source: string;
  sourceUrl?: string;
  updatedAt: string;
}

export interface CadreStrengthRow {
  cadreType: string;
  service: string;
  designation: string;
  sanctioned: number;
  filled: number;
  asOf?: string;
  source?: string;
}

export interface CagAppropriationAccounts {
  indexUrl: string;
  archiveUrl: string;
  editions: CagAppropriationEdition[];
}

export interface CagAppropriationEdition {
  year: string;
  url: string;
}

export interface CagAuditReport {
  id: string;
  reportNumber: string;
  reportYear: number;
  type: string;
  title: string;
  tabledDate: string;
  url?: string;
  pdfUrl?: string;
  departmentSlugs: string[];
}

export interface Category {
  slug?: string;
  name?: string;
  nameLocal?: string;
  icon?: string;
  sensitive?: boolean;
  fields?: Record<string, unknown>[];
}

export interface CentralAmount {
  year: number;
  prev: number;
}

export interface CentralEstimates {
  title: string;
  edition: string;
  accountsYear: string;
  revisedYear: string;
  budgetYear: string;
  url: string;
  grantsUrl: string;
  taxShare: EstimateSeries;
  grants: EstimateSeries;
  css: EstimateSeries;
  financeCommission: EstimateSeries;
  otherTransfers: EstimateSeries;
  schemes: EstimateScheme[];
  columns?: BudgetFigureColumn[];
}

export interface CentralFunds {
  year: string;
  prevYear: string;
  receipts: CentralReceipts;
  receiptsUrl: string;
  grantsUrl: string;
  releasesUrl: string;
  releaseTotal: number;
  releasePrevTotal: number;
  schemes: CentralScheme[];
  estimates: CentralEstimates;
  direct: DirectTransfers;
}

export interface CentralReceipts {
  taxShare: CentralAmount;
  grants: CentralAmount;
  css: CentralAmount;
  financeCommission: CentralAmount;
  otherTransfers: CentralAmount;
  gstCompensation: CentralAmount;
}

export interface CentralScheme {
  group: string; // (one of: css, financeCommission, otherTransfers)
  name: string;
  shortName: string;
  departmentSlug: string;
  release: number;
  releasePrev: number;
  notInPfms: boolean;
  pageUrl: string;
}

export interface CreateIssueRequest {
  title: string;
  description?: string;
  category: string;
  acId?: number;
  districtId?: number;
  villageId?: number;
  latitude?: number;
  longitude?: number;
  photoUrl?: string;
  isPublic?: boolean;
  departmentSlug?: string;
  mineralAssetId?: number;
  attributes?: Record<string, unknown>;
}

export interface DepartmentActualsSave {
  revisedEstimate?: number | null;
  spentToDate: number;
  asOfDate?: string | null;
  note?: string | null;
  sourceUrl?: string | null;
}

export interface DepartmentAllocationSave {
  demandNo?: number | null;
  allocatedRevenue: number;
  allocatedCapital: number;
}

export interface DepartmentAsset {
  assetType: string;
  id: number;
  name: string;
  district?: string;
  relation: string;
  ownerDepartmentSlug: string;
}

export interface DepartmentBudgetAllocation {
  demandNo?: number;
  allocatedRevenue: number;
  allocatedCapital: number;
  allocatedLoans: number;
  allocated: number;
  allocationStatus: string;
  note?: string;
  sourceUrl?: string;
}

export interface DepartmentBudgetDepartment {
  slug: string;
  name: string;
  nameLocal?: string;
  category?: string;
  description?: string;
  headquarters?: string;
  website?: string;
}

export interface DepartmentBudgetDocuments {
  policyNotes: DepartmentPolicyNote[];
  demandBooks: DepartmentDemandBook[];
  cagGrantNumbers: number[];
  appropriationAccounts: CagAppropriationAccounts;
  auditReports: CagAuditReport[];
}

export interface DepartmentBudgetPage {
  department: DepartmentBudgetDepartment;
  fiscalYear: string;
  allocation?: DepartmentBudgetAllocation;
  stateDepartmentalTotal: number;
  demands: Record<string, unknown>[];
  announcements: Record<string, unknown>[];
  schemes: Record<string, unknown>[];
  documents: DepartmentBudgetDocuments;
  demandMappingNote?: string;
  policyNoteTables: PublishedPolicyNoteTable[];
  audited?: Record<string, unknown> | null;
  works?: Record<string, unknown> | null;
  centralFunds: DepartmentCentralFunds;
  schemeDistricts: SchemeDistricts[];
  auditFindings: AuditFinding[];
  asOf: string;
}

export interface DepartmentCentralFunds {
  year: string;
  prevYear: string;
  releasesUrl: string;
  release: number;
  releasePrev: number;
  stateRelease: number;
  stateReleasePrev: number;
  schemes: CentralScheme[];
  estimates: DepartmentEstimates;
  direct: DepartmentDirect;
}

export interface DepartmentDemandBook {
  number: number;
  name: string;
  url: string;
}

export interface DepartmentDirect {
  year: string;
  prevYear: string;
  url: string;
  heading: string;
  closingNote: string;
  closingUrl: string;
  total: CentralAmount;
  schemes: DirectTransfer[];
}

export interface DepartmentEstimates {
  edition: string;
  accountsYear: string;
  revisedYear: string;
  budgetYear: string;
  url: string;
  grantsUrl: string;
  total: EstimateSeries;
  schemes: EstimateScheme[];
  columns?: BudgetFigureColumn[];
}

export interface DepartmentPolicyNote {
  url: string;
  year: string;
  pageCount: number;
}

export interface DepartmentRowSave {
  allocation?: DepartmentAllocationSave;
  actuals?: DepartmentActualsSave;
  openingDebt?: number | null;
}

export interface DepartmentWorkforce {
  ais: Record<string, number>;
  aisTotal: number;
  stateCadre: CadreStrengthRow[];
  keyPosts: CadrePost[];
  note?: string;
}

export interface DepartmentWorks {
  book: WorksBookSummary;
  districts: number;
  top: BudgetWorkLine[];
  differences: WorksHeadDifference[];
  columns?: BudgetFigureColumn[];
}

export interface DeviceRegistration {
  platform: string; // (one of: ios, android)
  token: string;
  locale?: string; // (one of: en, ta)
}

export interface DirectTransfer {
  section: string; // (one of: centralSector, css)
  sl: number;
  scheme: string;
  agency: string;
  amount?: number | null;
  amountPrev?: number | null;
  pageUrl: string;
  departmentSlugs: string[];
  mappedBy: string; // (one of: agency, schemeName, )
}

export interface DirectTransfers {
  year: string;
  prevYear: string;
  url: string;
  heading: string;
  closingNote: string;
  closingUrl: string;
  total: CentralAmount;
  centralSector: CentralAmount;
  centrallySponsored: CentralAmount;
  schemes: DirectTransfer[];
}

export interface DistrictIndustry {
  id: number;
  lgdCode: number;
  slug: string;
  name: string;
  nameLocal?: string;
  population?: number;
  populationYear?: number;
  majorIndustries: string[];
  leadingSectors: string[];
  udyamTotal: number;
  udyamMicro: number;
  udyamSmall: number;
  udyamMedium: number;
  udyamManufacturing: number;
  udyamServices: number;
  gddpCrore: number;
  manufacturingGvaCrore: number;
  perCapitaIncomeRupees: number;
  businessRegistrationsPer10k?: number;
  manufacturingSharePct?: number;
  mouCount: number;
  committedInvestmentCrore: number;
  committedJobs: number;
  operatingProjects: number;
  industrialSites: number;
  industrialAvailableAcres: number;
  commercialAvailableAcres: number;
  openConstraints: number;
  dataCompletenessPct: number;
  hasDistrictEmploymentData: boolean;
}

export interface DistrictIssueCount {
  districtId: number;
  districtName: string;
  open: number;
  total: number;
}

export interface DownloadDataset {
  key: string; // (one of: department-allocations, demand-books, audited-grants, central-funds, central-estimates, central-direct-transfers, state-comparison, jjm-districts, jjm-years, wdc-pmksy-districts, wdc-pmksy-years, works, audit-findings, policy-note-tables, monthly-actuals, sources)
  edition: string;
  unit: string;
  publisher: string;
  sourceUrl: string;
  rows: number;
  path: string;
}

export interface Error {
  error: string;
  code?: string; // (one of: validation_error, unauthorized, invalid_credentials, forbidden, not_found, email_taken, registration_disabled, oauth_invalid, admin_account_oauth, voting_disabled, rate_limited, internal_error, petition_closed)
}

export interface EstimateScheme {
  group: string; // (one of: css, financeCommission, otherTransfers)
  code: string;
  name: string;
  schemeCode: string;
  values: EstimateSeries;
  pageUrl: string;
  demandNo: number;
  departmentSlugs: string[];
  mappedBy: string; // (one of: demandNumber, schemeName, )
}

export interface EstimateSeries {
  accounts?: number | null;
  revised?: number | null;
  interim?: number | null;
  budget?: number | null;
  byColumn?: Record<string, number | null>;
}

export interface FiscalYearStatus {
  fiscalYear: string;
  status: string; // (one of: published, draft)
  sourceUrl: string;
  note: string;
  publishedByName: string;
  publishedAt?: string | null;
}

export interface GoogleSignInRequest {
  idToken: string;
}

export interface Home {
  nearPulse?: HomeNearPulse;
  recentIssues?: Issue[];
  myOpenIssues?: HomeMyOpenIssues;
  leaderboard?: HomeLeaderboardRow[];
  topIssueTypes?: HomeIssueType[];
  representatives?: HomeRepresentative[];
  modules?: HomeModule[];
}

export interface HomeIssueType {
  categorySlug?: string;
  name?: string;
  count?: number;
}

export interface HomeLeaderboardRow {
  rank?: number;
  name?: string;
  points?: number;
}

export interface HomeModule {
  key?: string;
  title?: string;
  titleLocal?: string | null;
  icon?: string | null;
  route?: string;
  enabled?: boolean;
}

export interface HomeMyOpenIssues {
  count?: number;
  items?: Issue[];
}

export interface HomeNearPulse {
  statewideTotal?: number;
  nearTotal?: number;
  nearOpen?: number;
  locationLabel?: string | null;
}

export interface HomeRepresentative {
  role?: string;
  name?: string;
  party?: string | null;
  constituency?: string | null;
}

export interface HrmConsolidatedWorkforceRow {
  departmentSlug: string;
  departmentName: string;
  ais: Record<string, number>;
  aisTotal: number;
  stateCadreCurated: boolean;
  stateSanctioned: number;
  stateFilled: number;
}

export interface IndustrialSite {
  id: number;
  name: string;
  districtId?: number;
  districtLgd?: number;
  districtName?: string;
  sourceDistrict: string;
  districtCategory?: string;
  industrialAvailableAcres?: number;
  industrialCostLakhPerAcre?: number;
  commercialAvailableAcres?: number;
  commercialCostLakhPerAcre?: number;
  latitude?: number;
  longitude?: number;
  sourceName: string;
  sourceUrl: string;
}

export interface IndustriesOverview {
  generatedAt: string;
  dataAsOf?: string;
  headline: IndustryHeadline;
  coverage: IndustryEvidenceCoverage;
  stages: IndustryStageCount[];
  gaps: IndustryGap[];
  districts: DistrictIndustry[];
  mous: InvestmentMou[];
  events: InvestmentEvent[];
  sources: IndustrySource[];
  officialAggregates: IndustryOfficialAggregate[];
  parkRegister?: IndustryParkRegister;
  stateMetrics: IndustryStateMetric[];
}

export interface IndustryCandidate {
  id: number;
  sourceKey?: string;
  sourceName?: string;
  entityType: string; // (one of: mou, event, milestone, constraint)
  externalRef?: string;
  dedupeKey: string;
  payload: Record<string, unknown>;
  confidence?: number;
  reviewStatus: string; // (one of: pending, accepted, rejected)
  reviewNote?: string;
  createdAt: string;
}

export interface IndustryCandidateBatch {
  items: IndustryCandidateInput[];
}

export interface IndustryCandidateImportResult {
  received: number;
  written: number;
  reviewStatus: string; // (one of: pending)
}

export interface IndustryCandidateInput {
  sourceKey: string;
  entityType: string; // (one of: mou, event, milestone, constraint)
  externalRef?: string;
  dedupeKey: string;
  payload: Record<string, unknown>;
  confidence?: number;
}

export interface IndustryCandidateReviewRequest {
  action: string; // (one of: accept, reject)
  note?: string;
}

export interface IndustryConstraint {
  id: number;
  districtId?: number;
  districtLgd?: number;
  districtName?: string;
  mouId?: number;
  mouTitle?: string;
  category: string;
  severity: string; // (one of: low, medium, high, critical)
  title: string;
  detail?: string;
  status: string; // (one of: open, monitoring, resolved)
  owner?: string;
  sourceName?: string;
  sourceUrl?: string;
  raisedOn: string;
}

export interface IndustryConstraintInput {
  districtLgd?: number;
  mouId?: number;
  category: string; // (one of: land, power, water, logistics, skills, approvals, finance, evidence, other)
  severity: string; // (one of: low, medium, high, critical)
  title: string;
  detail?: string;
  status: string; // (one of: open, monitoring, resolved)
  owner?: string;
  sourceKey?: string;
  sourceUrl?: string;
  raisedOn?: string;
  public: boolean;
}

export interface IndustryEvidenceCoverage {
  districts: number;
  udyamDistricts: number;
  incomeDistricts: number;
  employmentDistricts: number;
  mouStatusNotPublished: number;
  industrialSites: number;
  geocodedIndustrialSites: number;
  pendingCandidates: number;
}

export interface IndustryGap {
  key: string;
  severity: string; // (one of: low, medium, high, critical)
  title: string;
  detail: string;
  action: string;
  count: number;
  derived: boolean;
}

export interface IndustryHeadline {
  udyamRegistrations: number;
  registeredFactories: number;
  factoryWorkers: number;
  factoryPersonsEngaged: number;
  verifiedMous: number;
  committedInvestmentCrore: number;
  committedJobs: number;
  operatingProjects: number;
  industrialSites: number;
  industrialAvailableAcres: number;
  commercialAvailableAcres: number;
  officialMous?: number;
  officialCommittedInvestmentCrore?: number;
  officialJobs?: number;
  officialPeriodLabel?: string;
}

export interface IndustryMouDistrict {
  id: number;
  lgdCode: number;
  name: string;
  nameLocal?: string;
  committedInvestmentCrore?: number;
  committedJobs?: number;
}

export interface IndustryMouParty {
  name: string;
  role: string;
  isPrimary: boolean;
}

export interface IndustryMutationResult {
  id: number;
  key?: string;
  mouId?: number;
  projectStage?: string; // (one of: status_not_published, awaiting_details, site_identification, approvals, land_allotted, construction, operations, stalled, withdrawn)
}

export interface IndustryOfficialAggregate {
  slug: string;
  kind: string; // (one of: commitments, implementation)
  title: string;
  scopeNote?: string;
  periodLabel: string;
  periodStart?: string;
  asOf?: string;
  eventSlug?: string;
  mouCount?: number;
  investmentCrore?: number;
  jobs?: number;
  jobsBasis?: string;
  baseMouCount?: number;
  baseInvestmentCrore?: number;
  baseJobs?: number;
  namedParties: string[];
  headline: boolean;
  evidenceNote?: string;
  sourceName: string;
  sourceUrl: string;
  sourcePage?: string;
}

export interface IndustryParkRegister {
  parks: IndustryParkRegisterEntry[];
  parkCount: number;
  sezCount: number;
  districtCount: number;
  totalExtentAcres: number;
  sezAcres: number;
  sourceName: string;
  sourceUrl: string;
  sourcePage?: string;
}

export interface IndustryParkRegisterEntry {
  slNo: number;
  name: string;
  districtLgd?: number;
  districtName?: string;
  districtNameLocal?: string;
  sourceDistrict: string;
  totalExtentAcres: number;
  sezAcres?: number;
}

export interface IndustryReviewResult {
  id: number;
  reviewStatus: string; // (one of: accepted, rejected)
}

export interface IndustrySource {
  id: number;
  key: string;
  name: string;
  publisher: string;
  url: string;
  resourceId?: string;
  kind: string; // (one of: official, operator, derived)
  cadence?: string;
  methodologyNote?: string;
  licenceNote?: string;
  dataAsOf?: string;
  lastSuccessAt?: string;
}

export interface IndustrySourceInput {
  key: string;
  name: string;
  publisher: string;
  url?: string;
  resourceId?: string;
  kind: string; // (one of: official, operator, derived)
  cadence?: string;
  methodologyNote: string;
  licenceNote?: string;
  dataAsOf?: string;
}

export interface IndustryStageCount {
  stage: string; // (one of: status_not_published, awaiting_details, site_identification, approvals, land_allotted, construction, operations, stalled, withdrawn)
  count: number;
}

export interface IndustryStateMetric {
  key: string;
  periodLabel: string;
  value: number;
  unit: string;
  provisional: boolean;
  observedOn?: string;
  sourceKey: string;
  sourceName: string;
  sourceUrl: string;
  sourceNote?: string;
}

export interface IndustryStructure {
  noteYear: string;
  retrieved: string;
  pageConvention: string;
  departments: IndustryStructureDepartment[];
}

export interface IndustryStructureAgency {
  slug: string;
  name: string;
  abbr?: string;
  kind: string; // (one of: agency, corporation, undertaking, directorate, institute, mission)
  function: string;
  url?: string;
  pages: string;
  units?: IndustryStructureUnit[];
}

export interface IndustryStructureDepartment {
  slug: string;
  name: string;
  abbr?: string;
  function: string;
  url?: string;
  sourceTitle: string;
  sourceUrl: string;
  sourcePage: string;
  agencies: IndustryStructureAgency[];
}

export interface IndustryStructureUnit {
  name: string;
  count: number;
  pages: string;
}

export interface InvestmentEvent {
  id: number;
  slug: string;
  name: string;
  occurredOn?: string;
  venue?: string;
  description?: string;
  captureStatus: string; // (one of: planned, capture_open, concluded, cancelled)
  verificationState: string; // (one of: candidate, verified, rejected)
  sourceName?: string;
  sourceUrl?: string;
  mouCount?: number;
  investmentCrore?: number;
  committedJobs?: number;
  reportedSummary?: InvestmentEventReportedSummary;
  breakdowns: InvestmentEventBreakdown[];
}

export interface InvestmentEventBreakdown {
  id: number;
  scope: string; // (one of: event, first_100_days, implementation)
  dimension: string; // (one of: sector, district, geography, investor_profile, project_status)
  category: string;
  districtLgd?: number;
  districtName?: string;
  projectCount?: number;
  committedInvestmentCrore?: number;
  projectedJobs?: number;
  evidenceNote?: string;
  sourceUrl?: string;
  sourcePage?: string;
}

export interface InvestmentEventInput {
  slug: string;
  name: string;
  occurredOn?: string;
  venue?: string;
  description?: string;
  captureStatus: string; // (one of: planned, capture_open, concluded, cancelled)
  verificationState: string; // (one of: candidate, verified, rejected)
  sourceKey?: string;
  sourceUrl?: string;
  public: boolean;
}

export interface InvestmentEventReportedSummary {
  companyMouCount: number;
  institutionalPactCount: number;
  projectCount?: number;
  committedInvestmentCrore: number;
  projectedJobs: number;
  first100DaysInvestmentCrore?: number;
  first100DaysProjectedJobs?: number;
  sectorCount?: number;
  districtCount?: number;
  individualRegisterStatus: string; // (one of: not_published, partial, complete)
  evidenceNote?: string;
  statusAsOf?: string;
  sourceName?: string;
  sourceUrl?: string;
  institutionalPartners: string[];
  sourcePage?: string;
}

export interface InvestmentMilestoneInput {
  stage: string; // (one of: status_not_published, awaiting_details, site_identification, approvals, land_allotted, construction, operations, stalled, withdrawn)
  milestoneStatus: string; // (one of: planned, completed, delayed, blocked)
  milestoneOn?: string;
  note: string;
  sourceKey?: string;
  sourceUrl?: string;
}

export interface InvestmentMou {
  id: number;
  externalRef?: string;
  title: string;
  sector?: string;
  eventId?: number;
  eventSlug?: string;
  eventName?: string;
  signedOn?: string;
  agreementStatus: string; // (one of: announced, signed, amended, expired, withdrawn)
  projectStage: string; // (one of: status_not_published, awaiting_details, site_identification, approvals, land_allotted, construction, operations, stalled, withdrawn)
  verificationState: string; // (one of: candidate, verified, rejected)
  committedInvestmentCrore?: number;
  committedJobs?: number;
  parties: IndustryMouParty[];
  districts: IndustryMouDistrict[];
  sourceName?: string;
  sourceUrl?: string;
  evidenceNote?: string;
  statusAsOf?: string;
  lastMilestone?: string;
  lastMilestoneOn?: string;
  implementationStatusGap: boolean;
}

export interface Issue {
  id?: number;
  title?: string;
  description?: string;
  category?: string;
  categorySlug?: string;
  categoryName?: string;
  severity?: string;
  displayStatus?: string;
  reportStatus?: string;
  fixStatus?: string;
  districtId?: number | null;
  districtName?: string;
  acId?: number | null;
  acName?: string;
  wardId?: number | null;
  wardName?: string;
  wardNameLocal?: string;
  wardZone?: string;
  wardBodyName?: string;
  wardBodyNameLocal?: string;
  wardBodyKind?: string;
  latitude?: number | null;
  longitude?: number | null;
  photoUrl?: string | null;
  isPublic?: boolean;
  visibilityLocked?: boolean;
  confirmCount?: number;
  disputeCount?: number;
  createdAt?: string;
  policeStatus?: string | null;
  policeStatusAt?: string | null;
  policeAcknowledgedAt?: string | null;
  policeResolvedAt?: string | null;
  policeFirRef?: string;
  policeActedBy?: string | null;
}

export interface IssueDetail {
  id?: number;
  title?: string;
  description?: string;
  category?: string;
  categorySlug?: string;
  categoryName?: string;
  severity?: string;
  displayStatus?: string;
  reportStatus?: string;
  fixStatus?: string;
  districtId?: number | null;
  districtName?: string;
  acId?: number | null;
  acName?: string;
  wardId?: number | null;
  wardName?: string;
  wardNameLocal?: string;
  wardZone?: string;
  wardBodyName?: string;
  wardBodyNameLocal?: string;
  wardBodyKind?: string;
  latitude?: number | null;
  longitude?: number | null;
  photoUrl?: string | null;
  isPublic?: boolean;
  visibilityLocked?: boolean;
  confirmCount?: number;
  disputeCount?: number;
  createdAt?: string;
  policeStatus?: string | null;
  policeStatusAt?: string | null;
  policeAcknowledgedAt?: string | null;
  policeResolvedAt?: string | null;
  policeFirRef?: string;
  policeActedBy?: string | null;
  departmentSlug?: string;
  departmentName?: string;
  duplicateOfId?: number;
  needsDetails?: boolean;
  photoHidden?: boolean;
  indexable?: boolean;
  followerCount?: number;
  mlaName?: string;
  mpName?: string;
  attributes?: Record<string, unknown>;
  routedTo?: Record<string, unknown>;
}

export interface IssuePoint {
  id?: number;
  title?: string;
  categorySlug?: string;
  categoryName?: string;
  categoryIcon?: string;
  status?: string;
  severity?: string;
  districtName?: string;
  photoUrl?: string;
  latitude?: number;
  longitude?: number;
  acId?: number;
  acName?: string;
  approximate?: boolean;
}

export interface IssueSummary {
  total?: number;
  unverified?: number;
  verified?: number;
  fixPending?: number;
  resolved?: number;
  disputed?: number;
  byCategory?: Record<string, unknown>[];
}

export interface JJMCumulative {
  centralReleaseCr: number;
  expTotalCr: number;
}

export interface JJMDistrict {
  lgdCode: number;
  name: string;
  sourceName: string;
  sourceCode: string;
  households: number;
  withTap: number;
  withTapAtStart: number;
  villages: number;
  villagesFull: number;
  villagesCertified: number;
  reportedFull: boolean;
  certified: boolean;
  spend: JJMSpend[];
}

export interface JJMDistricts {
  source: JJMSource;
  state: JJMState;
  cumulative: JJMCumulative;
  years: JJMYear[];
  districts: JJMDistrict[];
}

export interface JJMSource {
  coverage: string;
  coverageReport: string;
  districtSpend: string;
  stateFinance: string;
  cag: string;
}

export interface JJMSpend {
  fy: string;
  schemes: number;
  centralLakh: number;
  stateLakh: number;
}

export interface JJMState {
  households: number;
  withTap: number;
  withTapAtStart: number;
  householdsApr2019: number;
  householdsApr2020: number;
  districtsFull: number;
  districtsCertified: number;
  villages: number;
  villagesFull: number;
  villagesCertified: number;
}

export interface JJMYear {
  fy: string;
  openingCr: number;
  allocationCr: number;
  centralReleaseCr: number;
  stateReleaseCr?: number | null;
  expCentralCr: number;
  expStateCr: number;
  expTotalCr: number;
  interestCr: number;
  otherDepositsCr: number;
  closingCr: number;
  schemeSpendLakh: number;
  schemes: number;
}

export interface LiveContact {
  name: string;
  designation: string;
  phone?: string;
  email?: string;
  key: string;
  office?: string;
  sourceUrl?: string;
}

export interface LiveContacts {
  sourceName: string;
  sourceUrl: string;
  fetchedAt?: string | null;
  stale: boolean;
  contacts: LiveContact[];
}

export interface LocationResult {
  districtId?: number | null;
  districtName?: string;
  talukId?: number | null;
  talukName?: string;
  villageId?: number | null;
  villageName?: string;
  assemblyConstituencyId?: number | null;
  assemblyConstituencyName?: string;
  wardId?: number | null;
  wardName?: string;
  wardZone?: string;
  localBodyId?: number | null;
  localBodyName?: string;
  localBodyKind?: string;
}

export interface LoginRequest {
  email: string;
  password: string;
}

export interface MapCluster {
  latitude?: number;
  longitude?: number;
  count?: number;
}

export interface MapResponse {
  clustered?: boolean;
  points?: IssuePoint[];
  clusters?: MapCluster[];
}

export interface MineralAssetDetail {
  id: number;
  name: string;
  nameLocal?: string;
  kind: string; // (one of: quarry, lease, dmf_work)
  mineral?: string; // (one of: river_sand, rough_stone, gravel, limestone, granite, other)
  status: string; // (one of: active, expired, suspended)
  lesseeMasked?: string;
  validFrom?: string;
  validTo?: string;
  districtId?: number;
  districtName?: string;
  talukId?: number;
  talukName?: string;
  latitude?: number;
  longitude?: number;
  openIssues: number;
  resolvedIssues: number;
  ownerDepartmentSlug: string;
  ownerDepartmentName: string;
  asOf?: string;
  leaseExpired?: boolean;
  relatedDepartments: AssetDepartmentRelation[];
  statusHistory?: MineralAssetStatusChange[];
}

export interface MineralAssetStatusChange {
  oldStatus: string; // (one of: active, expired, suspended)
  newStatus: string; // (one of: active, expired, suspended)
  reason?: string;
  changedAt: string;
}

export interface NearPulse {
  total?: number;
  nearCount?: number;
  locationLabel?: string | null;
}

export interface Notification {
  id?: number;
  type?: string;
  title?: string;
  body?: string;
  titleTa?: string;
  bodyTa?: string;
  actorName?: string;
  issueId?: number | null;
  entityType?: string;
  entityId?: number;
  read?: boolean;
  readAt?: string | null;
  createdAt?: string;
}

export interface PageCount {
  path: string;
  views: number;
  visitors: number;
  entries: number;
  tamil: number;
}

export interface PageDay {
  day: string;
  views: number;
  visitors: number;
  signedIn?: number;
}

export interface PageReport {
  days: number;
  since: string;
  views: number;
  tamil: number;
  weekUnique: number;
  monthUnique: number;
  daily: PageDay[];
  sections: PageCount[];
  pages: PageCount[];
  sources: VisitCount[];
  devices: VisitCount[];
}

export interface PageView {
  path: string;
  tamil?: boolean;
  entry?: boolean;
}

export interface Petition {
  id: number;
  title: string;
  body: string;
  departmentSlug?: string;
  departmentName?: string;
  departmentNameLocal?: string;
  statewide: boolean;
  districtId?: number | null;
  districtName?: string;
  districtNameLocal?: string;
  districts?: PetitionDistrict[];
  area?: string;
  topic?: string;
  topicName?: string;
  topicNameLocal?: string;
  authorFirstName: string;
  authorDistrict?: string;
  authorDistrictLocal?: string;
  authorName: string;
  signatureCount: number;
  signed: boolean;
  mine: boolean;
  displayStatus: string; // (one of: gathering, response_requested, replied, accepted, implemented, declined, hidden, merged)
  nextMilestone?: number | null;
  goal?: PetitionGoal | null;
  milestoneAt?: string | null;
  officialMarks?: PetitionOfficialMark[];
  response?: string;
  responderName?: string;
  responseSource?: string; // (one of: official, recorded)
  responseUrl?: string;
  respondedAt?: string | null;
  hiddenReason?: string; // (one of: vague, place_problem, personal_request, moderation, review)
  reviewReasons?: string[];
  mergedIntoId?: number | null;
  movedIssueId?: number | null;
  indexable: boolean;
  createdAt: string;
  updatedAt: string;
  openFlags?: number;
  proposedLinks?: number;
}

export interface PetitionCheckRequest {
  title: string;
  body: string;
  statewide: boolean;
  districtId?: number | null;
  area?: string;
}

export interface PetitionCheckResult {
  problems: PetitionProblem[];
  warnings: string[];
  similar: SimilarPetition[];
}

export interface PetitionContext {
  decides: PetitionDecider[];
  panels: PetitionContextPanel[];
  petitions: SimilarPetition[];
  reports: PetitionContextReport[];
  links: PetitionContextLink[];
}

export interface PetitionContextColumn {
  label: string;
  labelLocal: string;
  numeric?: boolean;
}

export interface PetitionContextLink {
  id: number;
  kind: string; // (one of: hospital, police_station, local_body, scheme, commitment, policy_table, source)
  relation: string; // (one of: serves_area, related_programme, official_statement)
  title: string;
  titleLocal?: string;
  place?: string;
  placeLocal?: string;
  status?: string;
  target?: string;
  page?: string;
  url: string;
  sourceUrl: string;
  sourceTitle?: string;
  asOf?: string;
}

export interface PetitionContextPanel {
  topic: string;
  title: string;
  titleLocal?: string;
  asOf: string;
  sourceUrl: string;
  sourceName: string;
  link?: string;
  columns: PetitionContextColumn[];
  rows: string[][];
  rowsLocal: string[][];
  truncated?: boolean;
}

export interface PetitionContextReport {
  id: number;
  title: string;
  status: string;
}

export interface PetitionCreateRequest {
  title: string;
  body: string;
  statewide: boolean;
  districtId?: number | null;
  area?: string;
  departmentSlug?: string;
}

export interface PetitionDecider {
  role: string; // (one of: department, minister, collector, mlas)
  name: string;
  nameLocal?: string;
  office?: string;
  place?: string;
  placeLocal?: string;
  count?: number;
  link: string;
  sourceUrl: string;
  asOf?: string;
}

export interface PetitionDistrict {
  id: number;
  name: string;
  nameLocal?: string;
}

export interface PetitionGoal {
  target: number;
  remaining: number;
}

export interface PetitionLink {
  id: number;
  petitionId: number;
  targetType: string; // (one of: hospital, police_station, local_body, scheme, commitment, policy_table, source)
  targetId: string;
  relation: string; // (one of: serves_area, related_programme, official_statement)
  sourceUrl: string;
  sourceTitle: string;
  sourceDate?: string;
  sourcePage?: string;
  status: string; // (one of: proposed, approved, rejected)
  origin: string; // (one of: rule, review, admin)
  ruleVersion?: string;
  note?: string;
  label: string;
  problem?: string;
  reviewedAt?: string;
  createdAt: string;
}

export interface PetitionLinkInput {
  targetType: string; // (one of: hospital, police_station, local_body, scheme, commitment, policy_table, source)
  targetId?: string;
  relation: string; // (one of: serves_area, related_programme, official_statement)
  sourceUrl: string;
  sourceTitle?: string;
  sourceDate?: string;
  sourcePage?: string;
  note?: string;
  origin?: string; // (one of: admin, review)
}

export interface PetitionLinkList {
  items: PetitionLink[];
}

export interface PetitionLinkReview {
  status: string; // (one of: approved, rejected)
}

export interface PetitionMergeRequest {
  intoId: number;
}

export interface PetitionMoveRequest {
  categorySlug: string;
  districtId?: number | null;
  locationText?: string;
  title?: string;
}

export interface PetitionMoveResult {
  petitionId: number;
  issueId: number;
}

export interface PetitionOfficialMark {
  signatures: number;
  reached: boolean;
}

export interface PetitionPage {
  items: Petition[];
  total: number;
  page: number;
  pageSize: number;
  summary: PetitionSummary;
  held?: number;
  linksToReview?: number;
}

export interface PetitionPlaceUpdate {
  departmentSlug?: string;
  districtId?: number;
  statewide?: boolean;
  districtIds?: number[];
  area?: string;
  topic?: string;
}

export interface PetitionProblem {
  code: string; // (one of: title_short, title_long, body_short, body_long, body_repeats_title, place_required, contact_details, all_caps, repeated_chars, repeated_words, mostly_symbols, too_many_links, duplicate)
  field: string; // (one of: title, body, area, place)
  petitionId?: number;
}

export interface PetitionQualityError {
  error: string;
  code: string; // (one of: petition_quality)
  problems: PetitionProblem[];
}

export interface PetitionQuotaError {
  error: string;
  code: string; // (one of: petition_quota)
  retryAfterSeconds: number;
}

export interface PetitionReplyRequest {
  outcome: string; // (one of: replied, accepted, implemented, declined)
  response: string;
  sourceUrl?: string;
}

export interface PetitionSignResult {
  id: number;
  signatureCount: number;
  signed: boolean;
  displayStatus: string; // (one of: gathering, response_requested, replied, accepted, implemented, declined, hidden, merged)
  nextMilestone?: number | null;
  goal?: PetitionGoal | null;
  milestoneReached: boolean;
}

export interface PetitionSummary {
  petitions: number;
  signatures: number;
  responseRequested: number;
  replied: number;
  answered?: number;
  reachedGoal?: number;
  districts?: number;
}

export interface PetitionTopic {
  slug: string;
  name: string;
  nameLocal: string;
}

export interface PetitionTopicList {
  items: PetitionTopic[];
}

export interface PetitionVisibilityRequest {
  visibility: string; // (one of: published, hidden)
  reason?: string; // (one of: vague, place_problem, personal_request, moderation)
}

export interface PetitionX {
  eligible: boolean;
  draft?: XDraft | null;
  recipients: XRecipient[];
  missing: XRecipient[];
}

export interface PoliceAssignment {
  id?: number;
  userId?: string;
  userName?: string;
  userEmail?: string;
  scope?: string; // (one of: station, unit, wing, state)
  stationId?: number | null;
  stationName?: string;
  unitId?: number | null;
  unitName?: string;
  wingSlug?: string;
  rankLabel?: string;
  displayLabel?: string;
  active?: boolean;
  createdAt?: string;
  revokedAt?: string | null;
}

export interface PoliceBreakdownRow {
  slug?: string;
  name?: string;
  total?: number;
  resolved?: number;
  resolvedRate?: number;
}

export interface PoliceHierarchy {
  levels: PoliceHierarchyLevel[];
  divisions: PoliceHierarchyDivision[];
  postCount: number;
  vacantCount: number;
  stationCount: number;
  unitId: number;
  asOf: string;
}

export interface PoliceHierarchyDivision {
  name: string;
  special?: boolean;
  officers: PoliceHierarchyPost[];
  stations: PoliceHierarchyStation[];
}

export interface PoliceHierarchyLevel {
  post: string;
  rankAbbr?: string;
  posts: PoliceHierarchyPost[];
}

export interface PoliceHierarchyPost {
  post: string;
  rankAbbr?: string;
  place?: string;
  name?: string;
  vacant?: boolean;
}

export interface PoliceHierarchyStation {
  name: string;
  stationId?: number;
  officer?: string;
  vacant?: boolean;
}

export interface PoliceInsights {
  total?: number;
  byStatus?: Record<string, unknown>;
  open?: number;
  resolvedRate?: number;
  avgResponseMinutes?: number | null;
  avgResolutionHours?: number | null;
  byCategory?: Record<string, unknown>[];
  bySeverity?: Record<string, number>;
  byWing?: PoliceBreakdownRow[];
  byDistrict?: PoliceBreakdownRow[];
}

export interface PoliceOrgFact {
  label: string;
  value: unknown;
  page: string;
}

export interface PoliceOrgHead {
  name: string;
  designation: string;
  rankAbbr?: string;
  unitId: number;
  asOf: string;
  source: string;
  sourceLabel?: string;
  curated?: boolean;
  note?: string;
  dateNotPublished?: boolean;
}

export interface PoliceOrgOfficer {
  name: string;
  vacant?: boolean;
  designation: string;
  unitId: number;
  asOf: string;
}

export interface PoliceOrgReference {
  label: string;
  url: string;
}

export interface PoliceOrgSubDivision {
  name: string;
  rankAbbr?: string;
  officer?: string;
  vacant?: boolean;
  stationCount: number;
}

export interface PoliceOrgUnit {
  id: number;
  slug: string;
  name: string;
  nameTa?: string;
  kind: string; // (one of: state_hq, wing, sub_wing, zone, range, district, commissionerate, cp_district, railway_district, battalion, unit)
  parent?: string;
  headRank?: string;
  headTitle?: string;
  abbr?: string;
  group?: string;
  summary?: string;
  facts: PoliceOrgFact[];
  sourcePage: string;
  noteYear: string;
  sort: number;
  districtId?: number;
  districtName?: string;
  childCount: number;
  stationCount: number;
  officeCount: number;
  officerCount: number;
  officeId?: number;
  head?: PoliceOrgHead;
  headVacant?: boolean;
  subDivisions?: PoliceOrgSubDivision[];
}

export interface PoliceResponsiveness {
  total?: number;
  resolved?: number;
  resolvedRate?: number;
  avgResponseMinutes?: number | null;
  avgResolutionHours?: number | null;
  byDistrict?: PoliceResponsivenessDistrict[];
}

export interface PoliceResponsivenessDistrict {
  districtId?: number;
  districtName?: string;
  total?: number;
  resolved?: number;
  resolvedRate?: number;
  avgResponseMinutes?: number | null;
}

export interface PoliceStructure {
  source: PoliceStructureSource;
  strength: Record<string, unknown>[];
  strengthTotal: number;
  strengthPage: string;
  stations: Record<string, unknown>[];
  stationsTotal: number;
  stationsTotalNote: string;
  stationsMapped: number;
  counts: Record<string, number>;
  groups: Record<string, unknown>[];
  nodes: PoliceOrgUnit[];
}

export interface PoliceStructureNode {
  id: number;
  slug: string;
  name: string;
  nameTa?: string;
  kind: string; // (one of: state_hq, wing, sub_wing, zone, range, district, commissionerate, cp_district, railway_district, battalion, unit)
  parent?: string;
  headRank?: string;
  headTitle?: string;
  abbr?: string;
  group?: string;
  summary?: string;
  facts: PoliceOrgFact[];
  sourcePage: string;
  noteYear: string;
  sort: number;
  districtId?: number;
  districtName?: string;
  childCount: number;
  stationCount: number;
  officeCount: number;
  officerCount: number;
  officeId?: number;
  head?: PoliceOrgHead;
  headVacant?: boolean;
  subDivisions?: PoliceOrgSubDivision[];
  chain: PoliceOrgUnit[];
  children: PoliceOrgUnit[];
  officers?: PoliceOrgOfficer[];
  hierarchy?: PoliceHierarchy;
  references?: PoliceOrgReference[];
  postsReference?: PoliceOrgReference;
  posts: Record<string, unknown>[];
  offices: Record<string, unknown>[];
  source: PoliceStructureSource;
}

export interface PoliceStructureSource {
  url: string;
  title: string;
  noteYear: string;
  dataTo: string;
  retrieved: string;
  pageConvention: string;
  liveSource: string;
}

export interface PolicyNoteQueue {
  items: PolicyNoteTable[];
  counts: Record<string, number>;
}

export interface PolicyNoteReview {
  note?: string;
  checked?: boolean;
}

export interface PolicyNoteTable {
  id: number;
  departmentSlug: string;
  noteUrl: string;
  noteYear: string;
  pdfPage: number;
  pdfPageEnd: number;
  printedPage: string;
  title: string;
  titleIsDescriptive: boolean;
  unit: string;
  period: string;
  scope: string;
  columns: string[];
  rows: string[][];
  notes: string;
  sourceText: string;
  checks: string;
  status: string; // (one of: pending, approved, rejected)
  reviewNote: string;
  reviewedBy: string;
  reviewedAt?: string | null;
  createdAt: string;
  resubmitted: boolean;
}

export interface ProductFeedbackAdminItem {
  id: number;
  referenceCode: string;
  category: string; // (one of: bug, suggestion, content_correction, accessibility, other)
  rating: number;
  message: string;
  pagePath: string;
  locale: string; // (one of: en, ta)
  allowContact: boolean;
  status: string; // (one of: new, reviewing, planned, resolved, closed)
  priority: string; // (one of: low, normal, high)
  adminResponse: string;
  adminNote: string;
  userId?: string;
  userDisplayName?: string;
  userEmail?: string;
  reviewedBy?: string;
  reviewerName?: string;
  reviewedAt?: string;
  createdAt: string;
  updatedAt: string;
}

export interface ProductFeedbackAdminPage {
  items: ProductFeedbackAdminItem[];
  total: number;
  limit: number;
  offset: number;
}

export interface ProductFeedbackCreateRequest {
  category: string; // (one of: bug, suggestion, content_correction, accessibility, other)
  rating: number;
  message: string;
  pagePath: string;
  locale: string; // (one of: en, ta)
  allowContact?: boolean;
  idempotencyKey: string;
  website?: string;
}

export interface ProductFeedbackItem {
  id: number;
  referenceCode: string;
  category: string; // (one of: bug, suggestion, content_correction, accessibility, other)
  rating: number;
  message: string;
  pagePath: string;
  locale: string; // (one of: en, ta)
  status: string; // (one of: new, reviewing, planned, resolved, closed)
  priority: string; // (one of: low, normal, high)
  adminResponse?: string;
  createdAt: string;
  updatedAt: string;
}

export interface ProductFeedbackReceipt {
  id: number;
  referenceCode: string;
  status: string; // (one of: new, reviewing, planned, resolved, closed)
  createdAt: string;
  signedIn: boolean;
}

export interface ProductFeedbackSummary {
  total: number;
  new: number;
  reviewing: number;
  planned: number;
  resolved: number;
  closed: number;
  lastSevenDays: number;
  averageRating: number;
}

export interface ProductFeedbackUpdateRequest {
  status?: string; // (one of: new, reviewing, planned, resolved, closed)
  priority?: string; // (one of: low, normal, high)
  adminResponse?: string;
  adminNote?: string;
}

export interface PublishedPolicyNoteTable {
  id: number;
  noteUrl: string;
  noteYear: string;
  pdfPage: number;
  pdfPageEnd: number;
  printedPage: string;
  title: string;
  titleIsDescriptive: boolean;
  unit: string;
  period: string;
  scope: string;
  columns: string[];
  rows: string[][];
  notes: string;
  reviewedAt: string;
}

export interface RefreshRequest {
  refreshToken?: string;
}

export interface RegisterRequest {
  email: string;
  password: string;
  displayName?: string;
}

export interface Reputation {
  points?: number;
  level?: number;
  levelName?: string;
  nextLevelPoints?: number;
  reportsResolved?: number;
  currentStreak?: number;
  longestStreak?: number;
  badges?: Record<string, unknown>[];
}

export interface ResolveLocationRequest {
  lat: number;
  lon: number;
}

export interface SchemeDistricts {
  scheme: string; // (one of: jjm, wdc-pmksy)
  asOf: string;
  departmentSlugs: string[];
  jjm?: JJMDistricts;
  wdc?: WDCDistricts;
}

export interface SimilarPetition {
  id: number;
  title: string;
  signatureCount: number;
  districtName: string;
  districtNameLocal?: string;
  statewide: boolean;
  districtCount?: number;
}

export interface SourceDocument {
  key: string;
  title: string;
  kind: string; // (one of: budget, demand-book, works-book, budget-publication, appropriation-accounts, finance-accounts, monthly-accounts, audit-report, policy-note, state-finances)
  publisher: string; // (one of: finance-dept, cag, department, rbi)
  year: string;
  url: string;
  use: string; // (one of: state-position, allocations, works, audited, central-funds, monthly, audit-findings, policy-note-tables, state-comparison, reference)
  figures: boolean;
  departmentSlugs: string[];
}

export interface StateFinances {
  edition: string;
  title: string;
  publisher: string;
  released: string;
  indexUrl: string;
  years: StateFinancesYear[];
  indicators: StateFinancesIndicator[];
  states: StateFinancesRow[];
  allStates: StateFinancesAll;
  documents: StateFinancesDocument[];
  checks: StateFinancesCheck[];
  gsdpMaxGapPercent: number;
}

export interface StateFinancesAll {
  name: string;
  denominator: string;
  raw: StateFinancesRaw;
  values: StateFinancesValues;
  approx: StateFinancesApprox;
}

export interface StateFinancesApprox {
  gfdGsdp: boolean[];
  rdGsdp: boolean[];
}

export interface StateFinancesCheck {
  name: string;
  printed: number;
  computed: number;
  tolerance: number;
}

export interface StateFinancesDocument {
  statement: string;
  id: string;
  title: string;
  url: string;
  sha256: string;
  bytes: number;
}

export interface StateFinancesIndicator {
  key: string; // (one of: gfdGsdp, rdGsdp, liabGsdp, interestRr, committedRe)
  label: string;
  unit: string; // (one of: pct_gsdp, pct_revenue_receipts, pct_revenue_expenditure)
  derived: boolean;
  sources: StateFinancesSource[];
}

export interface StateFinancesRaw {
  revenueReceipts: number[];
  revenueExpenditure: number[];
  revenueDeficit: number[];
  grossFiscalDeficit: number[];
  interestPayments: number[];
  outstandingLiabilities: number[];
  impliedGsdp: number[];
}

export interface StateFinancesRow {
  code: string;
  name: string;
  kind: string; // (one of: state, ut)
  raw: StateFinancesRaw;
  values: StateFinancesValues;
  approx: StateFinancesApprox;
}

export interface StateFinancesSource {
  statement: string;
  title: string;
  url: string;
}

export interface StateFinancesValues {
  gfdGsdp: number[];
  rdGsdp: number[];
  liabGsdp: number[];
  interestRr: number[];
  committedRe: number[];
}

export interface StateFinancesYear {
  key: string;
  stage: string; // (one of: accounts, revised, budget)
  label: string;
}

export interface UpdateProfileRequest {
  phone?: string;
  address?: string;
  districtId?: number;
  talukId?: number;
  villageId?: number;
  assemblyConstituencyId?: number;
}

export interface User {
  id?: string;
  email?: string;
  displayName?: string;
  avatarUrl?: string | null;
  roles?: string[];
  authProvider?: string; // (one of: local, google, apple)
  districtId?: number | null;
  talukId?: number | null;
  villageId?: number | null;
  assemblyConstituencyId?: number | null;
}

export interface UserProfile {
  id?: string;
  email?: string;
  displayName?: string;
  avatarUrl?: string | null;
  roles?: string[];
  authProvider?: string; // (one of: local, google, apple)
  districtId?: number | null;
  talukId?: number | null;
  villageId?: number | null;
  assemblyConstituencyId?: number | null;
  phone?: string;
  address?: string;
  districtName?: string;
  talukName?: string;
  villageName?: string;
  assemblyConstituencyName?: string;
  acNumber?: number;
}

export interface VisitCount {
  name: string;
  visits: number;
}

export interface VisitRequest {
  seen?: string; // (one of: never, week, month, older)
  weekFirst?: boolean;
  monthFirst?: boolean;
  source?: string; // (one of: search, ai, social, other, direct)
  signedIn?: boolean;
}

export interface VisitWeek {
  weekStart: string;
  visitors: number;
  unique: number;
  visits: number;
  new: number;
  returnedWithinWeek: number;
  returnedWithinMonth: number;
  returnedLater: number;
}

export interface VoteRequest {
  vote: string; // (one of: confirm, dispute)
}

export interface WaterAssetDetail {
  id: number;
  name: string;
  nameLocal?: string;
  type: string;
  basinName?: string;
  custodian?: string;
  capacityMcft?: number;
  areaHa?: number;
  districtId?: number;
  districtName?: string;
  talukId?: number;
  talukName?: string;
  latitude?: number;
  longitude?: number;
  currentStorageMcft?: number;
  storagePercent?: number;
  storageUpdatedAt?: string;
  openIssues: number;
  resolvedIssues: number;
  encroachmentReports: number;
  avgRating?: number;
  ownerDepartmentSlug: string;
  ownerDepartmentName: string;
  relatedDepartments: AssetDepartmentRelation[];
}

export interface WDCDistrict {
  lgdCode: number;
  name: string;
  sourceName: string;
  projects: number;
  areaHa: number;
  costLakh: number;
  centralLakh: number;
  stateLakh: number;
  expenditureRs: number;
  expenditureByLevel: WDCLevels;
  personDays: number;
  farmers: number;
  farmersWomen: number;
  projectList: WDCProject[];
  outputs: WDCOutput[];
}

export interface WDCDistricts {
  source: WDCSource;
  state: WDCState;
  years: WDCYear[];
  goiReleases: WDCRelease[];
  districts: WDCDistrict[];
}

export interface WDCLevels {
  district: number;
  block: number;
  gram: number;
  village: number;
}

export interface WDCOutput {
  code: string;
  label: string;
  unit: string;
  target: number;
  achieved: number;
}

export interface WDCProject {
  name: string;
  fy: string;
  sanctioned: string;
  areaHa: number;
  costLakh: number;
  centralLakh: number;
  stateLakh: number;
}

export interface WDCRelease {
  fy: string;
  sanctionNo: string;
  date: string;
  amountRs: number;
}

export interface WDCReport {
  id: string;
  title: string;
  url: string;
}

export interface WDCSource {
  portal: string;
  reports: WDCReport[];
}

export interface WDCState {
  projects: number;
  areaHa: number;
  costLakh: number;
  centralLakh: number;
  stateLakh: number;
  expenditureRs: number;
  stateLevelExpenditureRs: number;
  personDays: number;
  farmers: number;
  farmersWomen: number;
  outputs: WDCOutput[];
}

export interface WDCYear {
  fy: string;
  goiReleaseRs: number;
  centralToSlnaRs: number;
  stateToSlnaRs: number;
  expenditureLakh?: number | null;
}

export interface WebPushRequest {
  subscription: Record<string, unknown>;
  locale?: string; // (one of: en, ta)
}

export interface WorkAmounts {
  estimate?: number | null;
  spentTo2025?: number | null;
  re2025?: number | null;
  ibe2026?: number | null;
  rbe2026?: number | null;
  values?: Record<string, number | null>;
}

export interface WorksBooksPage {
  fiscalYear: string;
  books: WorksBookSummary[];
  differences: WorksHeadDifference[];
  districts: WorksDistrictCount[];
  total: number;
  offset: number;
  limit: number;
  items: BudgetWorkLine[];
  columns?: BudgetFigureColumn[];
}

export interface WorksBookSummary {
  publication: string;
  departmentSlug: string;
  title: string;
  sourceUrl: string;
  works: number;
  heads: number;
  headsReconciled: number;
  estimate: number;
  spentTo2025: number;
  re2025: number;
  ibe2026: number;
  rbe2026: number;
  values?: Record<string, number>;
}

export interface WorksDistrictCount {
  slug: string;
  works: number;
  rbe2026: number;
  values?: Record<string, number>;
}

export interface WorksHeadDifference {
  publication: string;
  head: string;
  title: string;
  page: number;
  pageUrl: string;
  difference: Record<string, number>;
  values?: Record<string, number>;
}

export interface XDraft {
  stage: string; // (one of: initial, followup, escalation_minister, escalation_cm, resolution, supporter)
  text: string;
  url: string;
  mentions: string[];
  inReplyTo?: string;
  intentUrl: string;
  weighted: number;
  recipients: XRecipient[];
}

export interface XFeedback {
  reports: XFeedbackReport[];
  added: XFeedbackTag[];
  removed: XFeedbackTag[];
}

export interface XFeedbackReport {
  ids: number[];
  kind: string;
  officeRole: string;
  officeLabel: string;
  handle: string;
  currentHandle: string;
  reports: number;
  users: number;
  issues: number[];
  sourceUrls: string[];
  notes: string[];
  status: string;
  lastAt: string;
  knownAs?: string;
}

export interface XFeedbackReview {
  ids: number[];
  status: string; // (one of: accepted, rejected, new)
  note?: string;
  applyAsCandidate?: boolean;
}

export interface XFeedbackTag {
  handle: string;
  times: number;
  users: number;
  suggested?: number;
  issues: number[];
  areas: string[];
  knownAs?: string;
}

export interface XHandleSuggestion {
  kind: string; // (one of: missing, wrong)
  officeRole?: string;
  officeLabel?: string;
  handle?: string;
  currentHandle?: string;
  sourceUrl?: string;
  note?: string;
}

export interface XLinkRequest {
  url: string;
  stage?: string; // (one of: initial, followup, escalation_minister, escalation_cm, resolution, supporter)
}

export interface XOfficialHandle {
  id: number;
  kind: string; // (one of: cm_office, chief_minister, minister, mla)
  name: string;
  acNumber: number;
  party: string;
  handle: string;
  status: string; // (one of: verified, candidate, unresolved)
  sourceUrls: string[];
  evidence: string;
  notes: string;
  active: boolean;
  updatedAt?: string;
}

export interface XPost {
  id: number;
  postId: string;
  url: string;
  stage: string; // (one of: initial, followup, escalation_minister, escalation_cm, resolution, supporter, response)
  authorHandle: string;
  authorName: string;
  text: string;
  mentions: string[];
  byReporter: boolean;
  official: boolean;
  officialLabel?: string;
  recordedAt: string;
  canRemove: boolean;
}

export interface XRecipient {
  role: string; // (one of: institution, district, mla, minister, chief_minister, cm_office)
  label: string;
  handle?: string;
  sourceUrl?: string;
}

export interface XStage {
  stage: string; // (one of: initial, followup, escalation_minister, escalation_cm, resolution, supporter)
  days: number;
  dueAt: string;
  posted: boolean;
}

export interface XTagEditRequest {
  stage?: string;
  used: string[];
}

export interface XTracker {
  issueId: number;
  eligible: boolean;
  resolved: boolean;
  ageDays: number;
  isReporter: boolean;
  dueStage?: string; // (one of: initial, followup, escalation_minister, escalation_cm, resolution, supporter)
  nextStage?: XStage;
  stages: XStage[];
  draft?: XDraft;
  missing: XRecipient[];
  authorities: XRecipient[];
  posts: XPost[];
  responses: XPost[];
  hashtag: string;
  cardStage?: string;
  cardUrl?: string;
}

