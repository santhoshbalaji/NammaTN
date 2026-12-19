export interface BudgetSource {
  id: number;
  fiscalYear: string;
  version: string;
  publicationNo: string;
  title: string;
  category: string;
  sourceUrl: string;
  sourcePage?: string;
  priority?: string;
  valueNote?: string;
  note?: string;
  parseStatus: string;
  checksum?: string;
  retrievedAt: string;
}

export interface BudgetDemand {
  fiscalYear: string;
  version: string;
  demandNo: number;
  demandTitle: string;
  parentGroup: string;
  departmentSlug: string;
  departmentName: string;
  allocation?: number;
  allocationScope: 'standalone' | 'combined' | 'unallocated' | string;
  scopeNote: string;
  keyContent: string;
  nammatnModuleCoverage: string;
  dataCompletenessStatus: string;
  coverageStatus: string;
  recommendedContent: string;
  sourcePublication: string;
  sourceUrl: string;
  sourcePage?: string;
  /** Gross RBE 2026-27 amounts from the demand book (₹ crore). */
  bookRevenue?: number;
  bookCapital?: number;
  bookLoan?: number;
  bookTotal?: number;
  bookVoted?: number;
  bookCharged?: number;
  /** Net expenditure totals for the four columns every demand book prints. */
  netAccounts2024_25?: number;
  netRe2025_26?: number;
  netIbe2026_27?: number;
  netRbe2026_27?: number;
  /** Pension, interest and debt repayment: statewide charges, not a department's programme. */
  statewideCharge?: boolean;
}

/** One head of department inside a demand (gross RBE, ₹ crore). */
export interface BudgetDemandUnit {
  code: string;
  name: string;
  votedRevenue: number;
  votedCapital: number;
  votedLoan: number;
  chargedTotal: number;
  total: number;
  sourcePages: string;
}

/** One major head of a demand's net expenditure table (₹ crore). */
export interface BudgetDemandHead {
  majorHead: string;
  name: string;
  accounts2024_25: number;
  re2025_26: number;
  ibe2026_27: number;
  rbe2026_27: number;
}

export interface BudgetDemandDetail extends BudgetDemand {
  units: BudgetDemandUnit[];
  majorHeads: BudgetDemandHead[];
}

/** One CAG Monthly Key Indicators line (₹ crore). */
export interface MonthlyIndicator {
  key: string;
  label: string;
  budgetEstimate: number;
  actual: number | null;
  pctOfBudget: number | null;
  prevYearPct: number | null;
}

export interface MonthlyActuals {
  month: string;
  sourceUrl: string;
  indicators: MonthlyIndicator[];
}

export interface MonthlyActualsResponse {
  fiscalYear: string;
  latestMonth: string;
  budgetBasis: string;
  publisher: string;
  listingUrl: string;
  checkedAt: string | null;
  months: MonthlyActuals[];
}

export interface BudgetRevisionMetric {
  fiscalYear: string;
  metricKey: string;
  label: string;
  unit: string;
  ibeValue: number;
  rbeValue: number;
  change: number;
  percentChange: number;
  interpretation: string;
  sourceUrl: string;
}

export interface BudgetAnnouncement {
  registryId: string;
  fiscalYear: string;
  departmentGroup: string;
  departmentSlug: string;
  departmentName: string;
  demandNo?: number;
  title: string;
  rbeAmount?: number;
  totalProjectCost?: number;
  amountType: string;
  amountPurpose?: string;
  fundingSource: string;
  fundingStatus: string;
  programmePeriod?: string;
  currentYearProvision?: number;
  nonAdditive: boolean;
  reconciliationStatus: string;
  reconciliationNote?: string;
  parentRegistryId?: string;
  componentType: string;
  targetScope: string;
  geography: string;
  districtSlug?: string;
  districtSlugs?: string[];
  districtAllocation?: number;
  districtAmountType: string;
  districtMappingNote?: string;
  districtMappingBasis: string;
  geographyScope: 'statewide' | 'multi_district' | 'district' | string;
  announcementType: string;
  initialStatus: string;
  trackingFields: string;
  speechReference: string;
  sourceUrl: string;
  deliveryStatus: string;
  deliveryStage: string;
  evidenceUrl?: string;
  lastUpdated?: string;
  auditCandidateId?: string;
  curationPriority?: string;
  /** Delivery stage: announced/funded from the speech, further only with a dated official document. */
  stage?: 'announced' | 'funded' | 'ordered' | 'launched' | 'delivering';
  stagePartial?: boolean;
  evidence?: AnnouncementEvidence[];
}

/** A dated official document that moves a budget announcement on (G.O., launch, delivery figures). */
export interface AnnouncementEvidence {
  id: number;
  registryId: string;
  stage: 'announced' | 'funded' | 'ordered' | 'launched' | 'delivering';
  date: string;
  summary: string;
  publisher: string;
  url: string;
  coverage: 'full' | 'partial';
}

export interface BudgetWork {
  workId: string;
  fiscalYear: string;
  publicationNo: string;
  departmentSlug: string;
  departmentName: string;
  title: string;
  workType: string;
  geography: string;
  districtSlug?: string;
  constituencySlug?: string;
  estimatedCost?: number;
  rbeAllocation?: number;
  releasedAmount?: number;
  spentAmount?: number;
  physicalProgress?: number;
  status: string;
  dataStatus: string;
  latitude?: number;
  longitude?: number;
  issueCategorySlug?: string;
  relatedAnnouncementId?: string;
  sourceUrl: string;
  sourcePage?: string;
}

export interface BudgetMtfp {
  fiscalYear: string;
  stage: string;
  receipts: number;
  revenueExpenditure: number;
  revenueDeficit: number;
  capitalExpenditure: number;
  interestPayments: number;
  fiscalDeficitGsdp: number;
  liabilitiesGsdp: number;
  sourceUrl: string;
  note: string;
}

export interface BudgetDeliveryUpdate {
  id: number;
  fiscalYear: string;
  entityType: string;
  entityId: string;
  stage: string;
  status: string;
  verificationStatus: string;
  targetText: string;
  achievedText: string;
  evidenceUrl?: string;
  note: string;
  asOfDate?: string;
  sourceUrl: string;
}

export interface BudgetDistrictSummary {
  fiscalYear: string;
  districtId: number;
  districtSlug: string;
  districtName: string;
  districtAllocation: number | null;
  allocationStatus: string;
  statewideInitiatives: number;
  sharedAnnouncementCount: number;
  sharedRbeAmount: number;
  sharedCurrentYearProvision: number;
  sharedNonAdditiveRbeAmount: number;
  sharedProjectCost: number;
  districtAnnouncementCount: number;
  districtRbeAmount: number;
  districtProjectCost: number;
  districtPooledAnnouncementCount: number;
  districtPooledRbeAmount: number;
  districtPooledCurrentYearProvision: number;
  districtPooledNonAdditiveRbeAmount: number;
  districtPooledProjectCost: number;
  districtWorks: number;
  districtWorkRbeAmount: number;
  districtWorkEstimatedCost: number;
  openIssueCount: number;
  coverageStatus: string;
  note: string;
  sourceUrl: string;
}

export interface BudgetTransparencySummary {
  sourceCount: number;
  officialRbeSourceCount: number;
  comparisonBaselineCount: number;
  demandCount: number;
  allocatedDemandCount: number;
  combinedDemandCount: number;
  standaloneAllocation: number;
  announcementCount: number;
  sharedAnnouncementCount: number;
  districtAnnouncementCount: number;
  districtRbeAmount: number;
  districtPooledAnnouncementCount: number;
  districtPooledRbeAmount: number;
  sharedCurrentYearProvision: number;
  sharedNonAdditiveRbeAmount: number;
  districtPooledCurrentYearProvision: number;
  districtPooledNonAdditiveRbeAmount: number;
  gapCandidateCount: number;
  auditCandidateCount: number;
  resolvedAuditCandidateCount: number;
  gapAbsentCandidateCount: number;
  gapMissingComponentCount: number;
  gapP0CandidateCount: number;
  gapP1CandidateCount: number;
  criticalRowDefectCount: number;
  resolvedCriticalRowDefectCount: number;
  worksCount: number;
  locatedWorksCount: number;
  districtCount: number;
  coveredDistrictCount: number;
}

export interface BudgetTransparency {
  fiscalYear: string;
  summary: BudgetTransparencySummary;
  sources: BudgetSource[];
  revisions: BudgetRevisionMetric[];
  demands: BudgetDemand[];
  announcements: BudgetAnnouncement[];
  works: BudgetWork[];
  mtfp: BudgetMtfp[];
  districts: BudgetDistrictSummary[];
  delivery: BudgetDeliveryUpdate[];
}
