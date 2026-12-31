// DO NOT EDIT — generated from backend/api/openapi.json by scripts/openapi-codegen/generate.mjs. Run `npm run api:gen`.
package app.nammatn.data.generated

import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonElement

@Serializable
data class AnnouncementAmount(
    val value: Double,
    val unit: String  // (one of: INR crore, INR lakh)
)

@Serializable
data class AnnouncementCandidate(
    val id: Int,
    val fiscalYear: String,
    val registryId: String,
    val departmentSlug: String,
    val departmentGroup: String,
    val demandNo: Int,
    val title: String,
    val announcementType: String,
    val targetScope: String,
    val geography: String,
    val districtSlugs: List<String>,
    val districtMappingBasis: String,
    val districtMappingNote: String,
    val currentYearAmount: AnnouncementAmount? = null,
    val totalProjectCost: AnnouncementAmount? = null,
    val nonAdditive: Boolean,
    val reconciliationNote: String,
    val speechReference: String,
    val sourceUrl: String,
    val page: Int,
    val sourceText: String,
    val status: String,  // (one of: pending, approved, rejected)
    val reviewNote: String,
    val reviewedBy: String,
    val reviewedAt: String? = null,
    val createdAt: String,
    val resubmitted: Boolean
)

@Serializable
data class AnnouncementCandidateQueue(
    val items: List<AnnouncementCandidate>,
    val counts: Map<String, Int>
)

@Serializable
data class AnnouncementCandidateReview(
    val note: String? = null,
    val checked: Boolean? = null
)

@Serializable
data class AppConfig(
    val platform: String? = null,
    val currentVersion: String? = null,
    val minSupportedVersion: String? = null,
    val latestVersion: String? = null,
    val upgradeRequired: Boolean? = null,
    val upgradeAvailable: Boolean? = null,
    val featureFlags: Map<String, Boolean>? = null,
    val officialMakkalArangamUrl: String? = null
)

@Serializable
data class AppleSignInRequest(
    val identityToken: String,
    val rawNonce: String? = null,
    val fullName: String? = null
)

@Serializable
data class AreaFollowRequest(
    val follower: String,
    val district: String? = null,
    val lang: String? = null,
    val subscription: Map<String, JsonElement>? = null
)

@Serializable
data class AssetDepartmentRelation(
    val departmentSlug: String,
    val departmentName: String,
    val relation: String
)

@Serializable
data class AuditedAccounts(
    val year: String,
    val years: List<String>,
    val sourceUrl: String,
    val listingUrl: String,
    val readByOcr: Boolean,
    val transcribed: Boolean,
    val provision: Double,
    val `actual`: Double,
    val saving: Double,
    val grants: List<AuditedGrant>,
    val trend: List<AuditedYear>
)

@Serializable
data class AuditedGrant(
    val key: String,
    val number: Int? = null,
    val name: String,
    val pageUrl: String,
    val departmentSlugs: List<String>,
    val netOfRecoveries: Boolean,
    val statewideCharge: Boolean,
    val provision: Double,
    val `actual`: Double,
    val saving: Double,
    val savingPct: Double? = null,
    val surrendered: Double,
    val lines: List<AuditedLine>
)

@Serializable
data class AuditedLine(
    val section: String,  // (one of: revenue, capital, loan)
    val kind: String,  // (one of: voted, charged)
    val original: Double,
    val supplementary: Double,
    val provision: Double,
    val `actual`: Double,
    val saving: Double,
    val surrendered: Double? = null
)

@Serializable
data class AuditedYear(
    val year: String,
    val sourceUrl: String,
    val readByOcr: Boolean,
    val transcribed: Boolean,
    val provision: Double,
    val `actual`: Double,
    val saving: Double,
    val savingPct: JsonElement,
    val surrendered: Double
)

@Serializable
data class AuditEntry(
    val id: Int? = null,
    val actorId: String? = null,
    val actorName: String? = null,
    val action: String? = null,
    val target: String? = null,
    val ipHash: String? = null,
    val status: Int? = null,
    val createdAt: String? = null
)

@Serializable
data class AuditFinding(
    val reportId: String,
    val reportNumber: String,
    val reportTitle: String,
    val reportType: String,
    val tabledDate: String,
    val kind: String,  // (one of: paragraph, recommendation, conclusion, overview)
    val para: String,
    val title: String,
    val section: String,
    val chapter: String,
    val department: String,
    val pdfPage: Int,
    val pageUrl: String,
    val refParas: List<String>,
    val refPageUrl: String,
    val summary: String,
    val amountsCr: List<Double>,
    val scanned: Boolean
)

@Serializable
data class AuthResponse(
    val accessToken: String? = null,
    val refreshToken: String? = null,
    val user: User? = null
)

@Serializable
data class BudgetCurrentYear(
    val current: String,
    val previous: String,
    val running: String,
    val upcoming: List<String>,
    val years: List<String>
)

@Serializable
data class BudgetFigureColumn(
    val key: String,
    val fiscalYear: String,
    val stage: String,  // (one of: accounts, re, be, ibe, rbe, estimate, spentToDate)
    val label: String
)

@Serializable
data class BudgetRollover(
    val targetYear: String,
    val scheduled: Boolean,
    val running: Boolean,
    val datasets: List<BudgetRolloverDataset>,
    val sources: List<BudgetWatchSource>
)

@Serializable
data class BudgetRolloverDataset(
    val key: String,  // (one of: demand_books, speech, citizen_budget, mtfp, works_books, pub60, policy_notes, cag_appropriation, cag_finance, rbi_state_finances)
    val fiscalYear: String,
    val state: String,  // (one of: none, detected, arriving, changed)
    val found: Int,
    val expected: Int,
    val firstSeenAt: String? = null,
    val lastSeenAt: String? = null,
    val changedAt: String? = null,
    val nextAction: String,
    val documents: List<BudgetWatchDocument>
)

@Serializable
data class BudgetSourceIndex(
    val department: String? = null,
    val fiscalYear: String,
    val documents: List<SourceDocument>,
    val datasets: List<DownloadDataset>
)

@Serializable
data class BudgetWatchDocument(
    val fiscalYear: String,
    val dataset: String,
    val url: String,
    val title: String,
    val item: String? = null,
    val sourceKey: String,
    val sha256: String? = null,
    val previousSha256: String? = null,
    val sizeBytes: Int,
    val seenCount: Int,
    val checkError: String? = null,
    val listingOnly: Boolean,
    val firstSeenAt: String,
    val lastSeenAt: String? = null,
    val confirmedAt: String? = null,
    val changedAt: String? = null
)

@Serializable
data class BudgetWatchSource(
    val key: String,
    val name: String,
    val url: String,
    val lastAttemptAt: String? = null,
    val lastSuccessAt: String? = null,
    val failingSince: String? = null,
    val lastError: String? = null,
    val lastItems: Int,
    val lastMatches: Int
)

@Serializable
data class BudgetWorkLine(
    val id: String,
    val publication: String,
    val departmentSlug: String,
    val demand: Int,
    val head: String,
    val headTitle: String,
    val serial: Int,
    val code: String,
    val title: String,
    val titleFromHead: Boolean,
    val group: String,
    val division: String,
    val districts: List<String>,
    val districtBasis: String,  // (one of: named, division, )
    val sanction: String,
    val sanctioned: Double? = null,
    val kind: String,
    val page: Int,
    val pageUrl: String,
    val estimate: Double? = null,
    val spentTo2025: Double? = null,
    val re2025: Double? = null,
    val ibe2026: Double? = null,
    val rbe2026: Double? = null,
    val values: Map<String, Double?>? = null,
    val electrical: Map<String, JsonElement>? = null,
    val electricalDivision: String? = null
)

@Serializable
data class CadrePost(
    val id: Int,
    val designation: String,
    val cadreType: String,  // (one of: ais, state, subordinate)
    val service: String? = null,
    val departmentSlug: String? = null,
    val recruitmentMethod: String? = null,  // (one of: direct, promotion, both, )
    val feederCategory: String? = null,
    val qualifyingService: String? = null,
    val eligibility: String? = null,
    val source: String,
    val sourceUrl: String? = null,
    val updatedAt: String
)

@Serializable
data class CadreStrengthRow(
    val cadreType: String,
    val service: String,
    val designation: String,
    val sanctioned: Int,
    val filled: Int,
    val asOf: String? = null,
    val source: String? = null
)

@Serializable
data class CagAppropriationAccounts(
    val indexUrl: String,
    val archiveUrl: String,
    val editions: List<CagAppropriationEdition>
)

@Serializable
data class CagAppropriationEdition(
    val year: String,
    val url: String
)

@Serializable
data class CagAuditReport(
    val id: String,
    val reportNumber: String,
    val reportYear: Int,
    val type: String,
    val title: String,
    val tabledDate: String,
    val url: String? = null,
    val pdfUrl: String? = null,
    val departmentSlugs: List<String>
)

@Serializable
data class Category(
    val slug: String? = null,
    val name: String? = null,
    val nameLocal: String? = null,
    val icon: String? = null,
    val sensitive: Boolean? = null,
    val fields: List<Map<String, JsonElement>>? = null
)

@Serializable
data class CentralAmount(
    val year: Double,
    val prev: Double
)

@Serializable
data class CentralEstimates(
    val title: String,
    val edition: String,
    val accountsYear: String,
    val revisedYear: String,
    val budgetYear: String,
    val url: String,
    val grantsUrl: String,
    val taxShare: EstimateSeries,
    val grants: EstimateSeries,
    val css: EstimateSeries,
    val financeCommission: EstimateSeries,
    val otherTransfers: EstimateSeries,
    val schemes: List<EstimateScheme>,
    val columns: List<BudgetFigureColumn>? = null
)

@Serializable
data class CentralFunds(
    val year: String,
    val prevYear: String,
    val receipts: CentralReceipts,
    val receiptsUrl: String,
    val grantsUrl: String,
    val releasesUrl: String,
    val releaseTotal: Double,
    val releasePrevTotal: Double,
    val schemes: List<CentralScheme>,
    val estimates: CentralEstimates,
    val direct: DirectTransfers
)

@Serializable
data class CentralReceipts(
    val taxShare: CentralAmount,
    val grants: CentralAmount,
    val css: CentralAmount,
    val financeCommission: CentralAmount,
    val otherTransfers: CentralAmount,
    val gstCompensation: CentralAmount
)

@Serializable
data class CentralScheme(
    val group: String,  // (one of: css, financeCommission, otherTransfers)
    val name: String,
    val shortName: String,
    val departmentSlug: String,
    val release: Double,
    val releasePrev: Double,
    val notInPfms: Boolean,
    val pageUrl: String
)

@Serializable
data class CreateIssueRequest(
    val title: String,
    val description: String? = null,
    val category: String,
    val acId: Int? = null,
    val districtId: Int? = null,
    val villageId: Int? = null,
    val latitude: Double? = null,
    val longitude: Double? = null,
    val photoUrl: String? = null,
    val isPublic: Boolean? = null,
    val departmentSlug: String? = null,
    val mineralAssetId: Int? = null,
    val attributes: Map<String, JsonElement>? = null
)

@Serializable
data class DepartmentActualsSave(
    val revisedEstimate: Double? = null,
    val spentToDate: Double,
    val asOfDate: String? = null,
    val note: String? = null,
    val sourceUrl: String? = null
)

@Serializable
data class DepartmentAllocationSave(
    val demandNo: Int? = null,
    val allocatedRevenue: Double,
    val allocatedCapital: Double
)

@Serializable
data class DepartmentAsset(
    val assetType: String,
    val id: Int,
    val name: String,
    val district: String? = null,
    val relation: String,
    val ownerDepartmentSlug: String
)

@Serializable
data class DepartmentBudgetAllocation(
    val demandNo: Int? = null,
    val allocatedRevenue: Double,
    val allocatedCapital: Double,
    val allocatedLoans: Double,
    val allocated: Double,
    val allocationStatus: String,
    val note: String? = null,
    val sourceUrl: String? = null
)

@Serializable
data class DepartmentBudgetDepartment(
    val slug: String,
    val name: String,
    val nameLocal: String? = null,
    val category: String? = null,
    val description: String? = null,
    val headquarters: String? = null,
    val website: String? = null
)

@Serializable
data class DepartmentBudgetDocuments(
    val policyNotes: List<DepartmentPolicyNote>,
    val demandBooks: List<DepartmentDemandBook>,
    val cagGrantNumbers: List<Int>,
    val appropriationAccounts: CagAppropriationAccounts,
    val auditReports: List<CagAuditReport>
)

@Serializable
data class DepartmentBudgetPage(
    val department: DepartmentBudgetDepartment,
    val fiscalYear: String,
    val allocation: DepartmentBudgetAllocation? = null,
    val stateDepartmentalTotal: Double,
    val demands: List<Map<String, JsonElement>>,
    val announcements: List<Map<String, JsonElement>>,
    val schemes: List<Map<String, JsonElement>>,
    val documents: DepartmentBudgetDocuments,
    val demandMappingNote: String? = null,
    val policyNoteTables: List<PublishedPolicyNoteTable>,
    val audited: Map<String, JsonElement>? = null,
    val works: Map<String, JsonElement>? = null,
    val centralFunds: DepartmentCentralFunds,
    val schemeDistricts: List<SchemeDistricts>,
    val auditFindings: List<AuditFinding>,
    val asOf: String
)

@Serializable
data class DepartmentCentralFunds(
    val year: String,
    val prevYear: String,
    val releasesUrl: String,
    val release: Double,
    val releasePrev: Double,
    val stateRelease: Double,
    val stateReleasePrev: Double,
    val schemes: List<CentralScheme>,
    val estimates: DepartmentEstimates,
    val direct: DepartmentDirect
)

@Serializable
data class DepartmentDemandBook(
    val number: Int,
    val name: String,
    val url: String
)

@Serializable
data class DepartmentDirect(
    val year: String,
    val prevYear: String,
    val url: String,
    val heading: String,
    val closingNote: String,
    val closingUrl: String,
    val total: CentralAmount,
    val schemes: List<DirectTransfer>
)

@Serializable
data class DepartmentEstimates(
    val edition: String,
    val accountsYear: String,
    val revisedYear: String,
    val budgetYear: String,
    val url: String,
    val grantsUrl: String,
    val total: EstimateSeries,
    val schemes: List<EstimateScheme>,
    val columns: List<BudgetFigureColumn>? = null
)

@Serializable
data class DepartmentPolicyNote(
    val url: String,
    val year: String,
    val pageCount: Int
)

@Serializable
data class DepartmentRowSave(
    val allocation: DepartmentAllocationSave? = null,
    val actuals: DepartmentActualsSave? = null,
    val openingDebt: Double? = null
)

@Serializable
data class DepartmentWorkforce(
    val ais: Map<String, Int>,
    val aisTotal: Int,
    val stateCadre: List<CadreStrengthRow>,
    val keyPosts: List<CadrePost>,
    val note: String? = null
)

@Serializable
data class DepartmentWorks(
    val book: WorksBookSummary,
    val districts: Int,
    val top: List<BudgetWorkLine>,
    val differences: List<WorksHeadDifference>,
    val columns: List<BudgetFigureColumn>? = null
)

@Serializable
data class DeviceRegistration(
    val platform: String,  // (one of: ios, android)
    val token: String,
    val locale: String? = null  // (one of: en, ta)
)

@Serializable
data class DirectTransfer(
    val section: String,  // (one of: centralSector, css)
    val sl: Int,
    val scheme: String,
    val agency: String,
    val amount: Double? = null,
    val amountPrev: Double? = null,
    val pageUrl: String,
    val departmentSlugs: List<String>,
    val mappedBy: String  // (one of: agency, schemeName, )
)

@Serializable
data class DirectTransfers(
    val year: String,
    val prevYear: String,
    val url: String,
    val heading: String,
    val closingNote: String,
    val closingUrl: String,
    val total: CentralAmount,
    val centralSector: CentralAmount,
    val centrallySponsored: CentralAmount,
    val schemes: List<DirectTransfer>
)

@Serializable
data class DistrictIndustry(
    val id: Int,
    val lgdCode: Int,
    val slug: String,
    val name: String,
    val nameLocal: String? = null,
    val population: Int? = null,
    val populationYear: Int? = null,
    val majorIndustries: List<String>,
    val leadingSectors: List<String>,
    val udyamTotal: Int,
    val udyamMicro: Int,
    val udyamSmall: Int,
    val udyamMedium: Int,
    val udyamManufacturing: Int,
    val udyamServices: Int,
    val gddpCrore: Double,
    val manufacturingGvaCrore: Double,
    val perCapitaIncomeRupees: Int,
    val businessRegistrationsPer10k: Double? = null,
    val manufacturingSharePct: Double? = null,
    val mouCount: Int,
    val committedInvestmentCrore: Double,
    val committedJobs: Int,
    val operatingProjects: Int,
    val industrialSites: Int,
    val industrialAvailableAcres: Double,
    val commercialAvailableAcres: Double,
    val openConstraints: Int,
    val dataCompletenessPct: Int,
    val hasDistrictEmploymentData: Boolean
)

@Serializable
data class DistrictIssueCount(
    val districtId: Int,
    val districtName: String,
    val `open`: Int,
    val total: Int
)

@Serializable
data class DownloadDataset(
    val key: String,  // (one of: department-allocations, demand-books, audited-grants, central-funds, central-estimates, central-direct-transfers, state-comparison, jjm-districts, jjm-years, wdc-pmksy-districts, wdc-pmksy-years, works, audit-findings, policy-note-tables, monthly-actuals, sources)
    val edition: String,
    val unit: String,
    val publisher: String,
    val sourceUrl: String,
    val rows: Int,
    val path: String
)

@Serializable
data class Error(
    val error: String,
    val code: String? = null  // (one of: validation_error, unauthorized, invalid_credentials, forbidden, not_found, email_taken, registration_disabled, oauth_invalid, admin_account_oauth, voting_disabled, rate_limited, internal_error, petition_closed)
)

@Serializable
data class EstimateScheme(
    val group: String,  // (one of: css, financeCommission, otherTransfers)
    val code: String,
    val name: String,
    val schemeCode: String,
    val values: EstimateSeries,
    val pageUrl: String,
    val demandNo: Int,
    val departmentSlugs: List<String>,
    val mappedBy: String  // (one of: demandNumber, schemeName, )
)

@Serializable
data class EstimateSeries(
    val accounts: Double? = null,
    val revised: Double? = null,
    val interim: Double? = null,
    val budget: Double? = null,
    val byColumn: Map<String, Double?>? = null
)

@Serializable
data class FiscalYearStatus(
    val fiscalYear: String,
    val status: String,  // (one of: published, draft)
    val sourceUrl: String,
    val note: String,
    val publishedByName: String,
    val publishedAt: String? = null
)

@Serializable
data class GoogleSignInRequest(
    val idToken: String
)

@Serializable
data class Home(
    val nearPulse: HomeNearPulse? = null,
    val recentIssues: List<Issue>? = null,
    val myOpenIssues: HomeMyOpenIssues? = null,
    val leaderboard: List<HomeLeaderboardRow>? = null,
    val topIssueTypes: List<HomeIssueType>? = null,
    val representatives: List<HomeRepresentative>? = null,
    val modules: List<HomeModule>? = null
)

@Serializable
data class HomeIssueType(
    val categorySlug: String? = null,
    val name: String? = null,
    val count: Int? = null
)

@Serializable
data class HomeLeaderboardRow(
    val rank: Int? = null,
    val name: String? = null,
    val points: Int? = null
)

@Serializable
data class HomeModule(
    val key: String? = null,
    val title: String? = null,
    val titleLocal: String? = null,
    val icon: String? = null,
    val route: String? = null,
    val enabled: Boolean? = null
)

@Serializable
data class HomeMyOpenIssues(
    val count: Int? = null,
    val items: List<Issue>? = null
)

@Serializable
data class HomeNearPulse(
    val statewideTotal: Int? = null,
    val nearTotal: Int? = null,
    val nearOpen: Int? = null,
    val locationLabel: String? = null
)

@Serializable
data class HomeRepresentative(
    val role: String? = null,
    val name: String? = null,
    val party: String? = null,
    val constituency: String? = null
)

@Serializable
data class HrmConsolidatedWorkforceRow(
    val departmentSlug: String,
    val departmentName: String,
    val ais: Map<String, Int>,
    val aisTotal: Int,
    val stateCadreCurated: Boolean,
    val stateSanctioned: Int,
    val stateFilled: Int
)

@Serializable
data class IndustrialSite(
    val id: Int,
    val name: String,
    val districtId: Int? = null,
    val districtLgd: Int? = null,
    val districtName: String? = null,
    val sourceDistrict: String,
    val districtCategory: String? = null,
    val industrialAvailableAcres: Double? = null,
    val industrialCostLakhPerAcre: Double? = null,
    val commercialAvailableAcres: Double? = null,
    val commercialCostLakhPerAcre: Double? = null,
    val latitude: Double? = null,
    val longitude: Double? = null,
    val sourceName: String,
    val sourceUrl: String
)

@Serializable
data class IndustriesOverview(
    val generatedAt: String,
    val dataAsOf: String? = null,
    val headline: IndustryHeadline,
    val coverage: IndustryEvidenceCoverage,
    val stages: List<IndustryStageCount>,
    val gaps: List<IndustryGap>,
    val districts: List<DistrictIndustry>,
    val mous: List<InvestmentMou>,
    val events: List<InvestmentEvent>,
    val sources: List<IndustrySource>,
    val officialAggregates: List<IndustryOfficialAggregate>,
    val parkRegister: IndustryParkRegister? = null,
    val stateMetrics: List<IndustryStateMetric>
)

@Serializable
data class IndustryCandidate(
    val id: Int,
    val sourceKey: String? = null,
    val sourceName: String? = null,
    val entityType: String,  // (one of: mou, event, milestone, constraint)
    val externalRef: String? = null,
    val dedupeKey: String,
    val payload: Map<String, JsonElement>,
    val confidence: Double? = null,
    val reviewStatus: String,  // (one of: pending, accepted, rejected)
    val reviewNote: String? = null,
    val createdAt: String
)

@Serializable
data class IndustryCandidateBatch(
    val items: List<IndustryCandidateInput>
)

@Serializable
data class IndustryCandidateImportResult(
    val received: Int,
    val written: Int,
    val reviewStatus: String  // (one of: pending)
)

@Serializable
data class IndustryCandidateInput(
    val sourceKey: String,
    val entityType: String,  // (one of: mou, event, milestone, constraint)
    val externalRef: String? = null,
    val dedupeKey: String,
    val payload: Map<String, JsonElement>,
    val confidence: Double? = null
)

@Serializable
data class IndustryCandidateReviewRequest(
    val action: String,  // (one of: accept, reject)
    val note: String? = null
)

@Serializable
data class IndustryConstraint(
    val id: Int,
    val districtId: Int? = null,
    val districtLgd: Int? = null,
    val districtName: String? = null,
    val mouId: Int? = null,
    val mouTitle: String? = null,
    val category: String,
    val severity: String,  // (one of: low, medium, high, critical)
    val title: String,
    val detail: String? = null,
    val status: String,  // (one of: open, monitoring, resolved)
    val owner: String? = null,
    val sourceName: String? = null,
    val sourceUrl: String? = null,
    val raisedOn: String
)

@Serializable
data class IndustryConstraintInput(
    val districtLgd: Int? = null,
    val mouId: Int? = null,
    val category: String,  // (one of: land, power, water, logistics, skills, approvals, finance, evidence, other)
    val severity: String,  // (one of: low, medium, high, critical)
    val title: String,
    val detail: String? = null,
    val status: String,  // (one of: open, monitoring, resolved)
    val owner: String? = null,
    val sourceKey: String? = null,
    val sourceUrl: String? = null,
    val raisedOn: String? = null,
    val `public`: Boolean
)

@Serializable
data class IndustryEvidenceCoverage(
    val districts: Int,
    val udyamDistricts: Int,
    val incomeDistricts: Int,
    val employmentDistricts: Int,
    val mouStatusNotPublished: Int,
    val industrialSites: Int,
    val geocodedIndustrialSites: Int,
    val pendingCandidates: Int
)

@Serializable
data class IndustryGap(
    val key: String,
    val severity: String,  // (one of: low, medium, high, critical)
    val title: String,
    val detail: String,
    val action: String,
    val count: Int,
    val derived: Boolean
)

@Serializable
data class IndustryHeadline(
    val udyamRegistrations: Int,
    val registeredFactories: Int,
    val factoryWorkers: Int,
    val factoryPersonsEngaged: Int,
    val verifiedMous: Int,
    val committedInvestmentCrore: Double,
    val committedJobs: Int,
    val operatingProjects: Int,
    val industrialSites: Int,
    val industrialAvailableAcres: Double,
    val commercialAvailableAcres: Double,
    val officialMous: Int? = null,
    val officialCommittedInvestmentCrore: Double? = null,
    val officialJobs: Int? = null,
    val officialPeriodLabel: String? = null
)

@Serializable
data class IndustryMouDistrict(
    val id: Int,
    val lgdCode: Int,
    val name: String,
    val nameLocal: String? = null,
    val committedInvestmentCrore: Double? = null,
    val committedJobs: Int? = null
)

@Serializable
data class IndustryMouParty(
    val name: String,
    val role: String,
    val isPrimary: Boolean
)

@Serializable
data class IndustryMutationResult(
    val id: Int,
    val key: String? = null,
    val mouId: Int? = null,
    val projectStage: String? = null  // (one of: status_not_published, awaiting_details, site_identification, approvals, land_allotted, construction, operations, stalled, withdrawn)
)

@Serializable
data class IndustryOfficialAggregate(
    val slug: String,
    val kind: String,  // (one of: commitments, implementation)
    val title: String,
    val scopeNote: String? = null,
    val periodLabel: String,
    val periodStart: String? = null,
    val asOf: String? = null,
    val eventSlug: String? = null,
    val mouCount: Int? = null,
    val investmentCrore: Double? = null,
    val jobs: Int? = null,
    val jobsBasis: String? = null,
    val baseMouCount: Int? = null,
    val baseInvestmentCrore: Double? = null,
    val baseJobs: Int? = null,
    val namedParties: List<String>,
    val headline: Boolean,
    val evidenceNote: String? = null,
    val sourceName: String,
    val sourceUrl: String,
    val sourcePage: String? = null
)

@Serializable
data class IndustryParkRegister(
    val parks: List<IndustryParkRegisterEntry>,
    val parkCount: Int,
    val sezCount: Int,
    val districtCount: Int,
    val totalExtentAcres: Double,
    val sezAcres: Double,
    val sourceName: String,
    val sourceUrl: String,
    val sourcePage: String? = null
)

@Serializable
data class IndustryParkRegisterEntry(
    val slNo: Int,
    val name: String,
    val districtLgd: Int? = null,
    val districtName: String? = null,
    val districtNameLocal: String? = null,
    val sourceDistrict: String,
    val totalExtentAcres: Double,
    val sezAcres: Double? = null
)

@Serializable
data class IndustryReviewResult(
    val id: Int,
    val reviewStatus: String  // (one of: accepted, rejected)
)

@Serializable
data class IndustrySource(
    val id: Int,
    val key: String,
    val name: String,
    val publisher: String,
    val url: String,
    val resourceId: String? = null,
    val kind: String,  // (one of: official, operator, derived)
    val cadence: String? = null,
    val methodologyNote: String? = null,
    val licenceNote: String? = null,
    val dataAsOf: String? = null,
    val lastSuccessAt: String? = null
)

@Serializable
data class IndustrySourceInput(
    val key: String,
    val name: String,
    val publisher: String,
    val url: String? = null,
    val resourceId: String? = null,
    val kind: String,  // (one of: official, operator, derived)
    val cadence: String? = null,
    val methodologyNote: String,
    val licenceNote: String? = null,
    val dataAsOf: String? = null
)

@Serializable
data class IndustryStageCount(
    val stage: String,  // (one of: status_not_published, awaiting_details, site_identification, approvals, land_allotted, construction, operations, stalled, withdrawn)
    val count: Int
)

@Serializable
data class IndustryStateMetric(
    val key: String,
    val periodLabel: String,
    val value: Double,
    val unit: String,
    val provisional: Boolean,
    val observedOn: String? = null,
    val sourceKey: String,
    val sourceName: String,
    val sourceUrl: String,
    val sourceNote: String? = null
)

@Serializable
data class IndustryStructure(
    val noteYear: String,
    val retrieved: String,
    val pageConvention: String,
    val departments: List<IndustryStructureDepartment>
)

@Serializable
data class IndustryStructureAgency(
    val slug: String,
    val name: String,
    val abbr: String? = null,
    val kind: String,  // (one of: agency, corporation, undertaking, directorate, institute, mission)
    val function: String,
    val url: String? = null,
    val pages: String,
    val units: List<IndustryStructureUnit>? = null
)

@Serializable
data class IndustryStructureDepartment(
    val slug: String,
    val name: String,
    val abbr: String? = null,
    val function: String,
    val url: String? = null,
    val sourceTitle: String,
    val sourceUrl: String,
    val sourcePage: String,
    val agencies: List<IndustryStructureAgency>
)

@Serializable
data class IndustryStructureUnit(
    val name: String,
    val count: Int,
    val pages: String
)

@Serializable
data class InvestmentEvent(
    val id: Int,
    val slug: String,
    val name: String,
    val occurredOn: String? = null,
    val venue: String? = null,
    val description: String? = null,
    val captureStatus: String,  // (one of: planned, capture_open, concluded, cancelled)
    val verificationState: String,  // (one of: candidate, verified, rejected)
    val sourceName: String? = null,
    val sourceUrl: String? = null,
    val mouCount: Int? = null,
    val investmentCrore: Double? = null,
    val committedJobs: Int? = null,
    val reportedSummary: InvestmentEventReportedSummary? = null,
    val breakdowns: List<InvestmentEventBreakdown>
)

@Serializable
data class InvestmentEventBreakdown(
    val id: Int,
    val scope: String,  // (one of: event, first_100_days, implementation)
    val dimension: String,  // (one of: sector, district, geography, investor_profile, project_status)
    val category: String,
    val districtLgd: Int? = null,
    val districtName: String? = null,
    val projectCount: Int? = null,
    val committedInvestmentCrore: Double? = null,
    val projectedJobs: Int? = null,
    val evidenceNote: String? = null,
    val sourceUrl: String? = null,
    val sourcePage: String? = null
)

@Serializable
data class InvestmentEventInput(
    val slug: String,
    val name: String,
    val occurredOn: String? = null,
    val venue: String? = null,
    val description: String? = null,
    val captureStatus: String,  // (one of: planned, capture_open, concluded, cancelled)
    val verificationState: String,  // (one of: candidate, verified, rejected)
    val sourceKey: String? = null,
    val sourceUrl: String? = null,
    val `public`: Boolean
)

@Serializable
data class InvestmentEventReportedSummary(
    val companyMouCount: Int,
    val institutionalPactCount: Int,
    val projectCount: Int? = null,
    val committedInvestmentCrore: Double,
    val projectedJobs: Int,
    val first100DaysInvestmentCrore: Double? = null,
    val first100DaysProjectedJobs: Int? = null,
    val sectorCount: Int? = null,
    val districtCount: Int? = null,
    val individualRegisterStatus: String,  // (one of: not_published, partial, complete)
    val evidenceNote: String? = null,
    val statusAsOf: String? = null,
    val sourceName: String? = null,
    val sourceUrl: String? = null,
    val institutionalPartners: List<String>,
    val sourcePage: String? = null
)

@Serializable
data class InvestmentMilestoneInput(
    val stage: String,  // (one of: status_not_published, awaiting_details, site_identification, approvals, land_allotted, construction, operations, stalled, withdrawn)
    val milestoneStatus: String,  // (one of: planned, completed, delayed, blocked)
    val milestoneOn: String? = null,
    val note: String,
    val sourceKey: String? = null,
    val sourceUrl: String? = null
)

@Serializable
data class InvestmentMou(
    val id: Int,
    val externalRef: String? = null,
    val title: String,
    val sector: String? = null,
    val eventId: Int? = null,
    val eventSlug: String? = null,
    val eventName: String? = null,
    val signedOn: String? = null,
    val agreementStatus: String,  // (one of: announced, signed, amended, expired, withdrawn)
    val projectStage: String,  // (one of: status_not_published, awaiting_details, site_identification, approvals, land_allotted, construction, operations, stalled, withdrawn)
    val verificationState: String,  // (one of: candidate, verified, rejected)
    val committedInvestmentCrore: Double? = null,
    val committedJobs: Int? = null,
    val parties: List<IndustryMouParty>,
    val districts: List<IndustryMouDistrict>,
    val sourceName: String? = null,
    val sourceUrl: String? = null,
    val evidenceNote: String? = null,
    val statusAsOf: String? = null,
    val lastMilestone: String? = null,
    val lastMilestoneOn: String? = null,
    val implementationStatusGap: Boolean
)

@Serializable
data class Issue(
    val id: Int? = null,
    val title: String? = null,
    val description: String? = null,
    val category: String? = null,
    val categorySlug: String? = null,
    val categoryName: String? = null,
    val severity: String? = null,
    val displayStatus: String? = null,
    val reportStatus: String? = null,
    val fixStatus: String? = null,
    val districtId: Int? = null,
    val districtName: String? = null,
    val acId: Int? = null,
    val acName: String? = null,
    val wardId: Int? = null,
    val wardName: String? = null,
    val wardNameLocal: String? = null,
    val wardZone: String? = null,
    val wardBodyName: String? = null,
    val wardBodyNameLocal: String? = null,
    val wardBodyKind: String? = null,
    val latitude: Double? = null,
    val longitude: Double? = null,
    val photoUrl: String? = null,
    val isPublic: Boolean? = null,
    val visibilityLocked: Boolean? = null,
    val confirmCount: Int? = null,
    val disputeCount: Int? = null,
    val createdAt: String? = null,
    val policeStatus: String? = null,
    val policeStatusAt: String? = null,
    val policeAcknowledgedAt: String? = null,
    val policeResolvedAt: String? = null,
    val policeFirRef: String? = null,
    val policeActedBy: String? = null
)

@Serializable
data class IssueDetail(
    val id: Int? = null,
    val title: String? = null,
    val description: String? = null,
    val category: String? = null,
    val categorySlug: String? = null,
    val categoryName: String? = null,
    val severity: String? = null,
    val displayStatus: String? = null,
    val reportStatus: String? = null,
    val fixStatus: String? = null,
    val districtId: Int? = null,
    val districtName: String? = null,
    val acId: Int? = null,
    val acName: String? = null,
    val wardId: Int? = null,
    val wardName: String? = null,
    val wardNameLocal: String? = null,
    val wardZone: String? = null,
    val wardBodyName: String? = null,
    val wardBodyNameLocal: String? = null,
    val wardBodyKind: String? = null,
    val latitude: Double? = null,
    val longitude: Double? = null,
    val photoUrl: String? = null,
    val isPublic: Boolean? = null,
    val visibilityLocked: Boolean? = null,
    val confirmCount: Int? = null,
    val disputeCount: Int? = null,
    val createdAt: String? = null,
    val policeStatus: String? = null,
    val policeStatusAt: String? = null,
    val policeAcknowledgedAt: String? = null,
    val policeResolvedAt: String? = null,
    val policeFirRef: String? = null,
    val policeActedBy: String? = null,
    val departmentSlug: String? = null,
    val departmentName: String? = null,
    val duplicateOfId: Int? = null,
    val needsDetails: Boolean? = null,
    val photoHidden: Boolean? = null,
    val indexable: Boolean? = null,
    val followerCount: Int? = null,
    val mlaName: String? = null,
    val mpName: String? = null,
    val attributes: Map<String, JsonElement>? = null,
    val routedTo: Map<String, JsonElement>? = null
)

@Serializable
data class IssuePoint(
    val id: Int? = null,
    val title: String? = null,
    val categorySlug: String? = null,
    val categoryName: String? = null,
    val categoryIcon: String? = null,
    val status: String? = null,
    val severity: String? = null,
    val districtName: String? = null,
    val photoUrl: String? = null,
    val latitude: Double? = null,
    val longitude: Double? = null,
    val acId: Int? = null,
    val acName: String? = null,
    val approximate: Boolean? = null
)

@Serializable
data class IssueSummary(
    val total: Int? = null,
    val unverified: Int? = null,
    val verified: Int? = null,
    val fixPending: Int? = null,
    val resolved: Int? = null,
    val disputed: Int? = null,
    val byCategory: List<Map<String, JsonElement>>? = null
)

@Serializable
data class JJMCumulative(
    val centralReleaseCr: Double,
    val expTotalCr: Double
)

@Serializable
data class JJMDistrict(
    val lgdCode: Int,
    val name: String,
    val sourceName: String,
    val sourceCode: String,
    val households: Int,
    val withTap: Int,
    val withTapAtStart: Int,
    val villages: Int,
    val villagesFull: Int,
    val villagesCertified: Int,
    val reportedFull: Boolean,
    val certified: Boolean,
    val spend: List<JJMSpend>
)

@Serializable
data class JJMDistricts(
    val source: JJMSource,
    val state: JJMState,
    val cumulative: JJMCumulative,
    val years: List<JJMYear>,
    val districts: List<JJMDistrict>
)

@Serializable
data class JJMSource(
    val coverage: String,
    val coverageReport: String,
    val districtSpend: String,
    val stateFinance: String,
    val cag: String
)

@Serializable
data class JJMSpend(
    val fy: String,
    val schemes: Int,
    val centralLakh: Double,
    val stateLakh: Double
)

@Serializable
data class JJMState(
    val households: Int,
    val withTap: Int,
    val withTapAtStart: Int,
    val householdsApr2019: Int,
    val householdsApr2020: Int,
    val districtsFull: Int,
    val districtsCertified: Int,
    val villages: Int,
    val villagesFull: Int,
    val villagesCertified: Int
)

@Serializable
data class JJMYear(
    val fy: String,
    val openingCr: Double,
    val allocationCr: Double,
    val centralReleaseCr: Double,
    val stateReleaseCr: Double? = null,
    val expCentralCr: Double,
    val expStateCr: Double,
    val expTotalCr: Double,
    val interestCr: Double,
    val otherDepositsCr: Double,
    val closingCr: Double,
    val schemeSpendLakh: Double,
    val schemes: Int
)

@Serializable
data class LiveContact(
    val name: String,
    val designation: String,
    val phone: String? = null,
    val email: String? = null,
    val key: String,
    val office: String? = null,
    val sourceUrl: String? = null
)

@Serializable
data class LiveContacts(
    val sourceName: String,
    val sourceUrl: String,
    val fetchedAt: String? = null,
    val stale: Boolean,
    val contacts: List<LiveContact>
)

@Serializable
data class LocationResult(
    val districtId: Int? = null,
    val districtName: String? = null,
    val talukId: Int? = null,
    val talukName: String? = null,
    val villageId: Int? = null,
    val villageName: String? = null,
    val assemblyConstituencyId: Int? = null,
    val assemblyConstituencyName: String? = null,
    val wardId: Int? = null,
    val wardName: String? = null,
    val wardZone: String? = null,
    val localBodyId: Int? = null,
    val localBodyName: String? = null,
    val localBodyKind: String? = null
)

@Serializable
data class LoginRequest(
    val email: String,
    val password: String
)

@Serializable
data class MapCluster(
    val latitude: Double? = null,
    val longitude: Double? = null,
    val count: Int? = null
)

@Serializable
data class MapResponse(
    val clustered: Boolean? = null,
    val points: List<IssuePoint>? = null,
    val clusters: List<MapCluster>? = null
)

@Serializable
data class MineralAssetDetail(
    val id: Int,
    val name: String,
    val nameLocal: String? = null,
    val kind: String,  // (one of: quarry, lease, dmf_work)
    val mineral: String? = null,  // (one of: river_sand, rough_stone, gravel, limestone, granite, other)
    val status: String,  // (one of: active, expired, suspended)
    val lesseeMasked: String? = null,
    val validFrom: String? = null,
    val validTo: String? = null,
    val districtId: Int? = null,
    val districtName: String? = null,
    val talukId: Int? = null,
    val talukName: String? = null,
    val latitude: Double? = null,
    val longitude: Double? = null,
    val openIssues: Int,
    val resolvedIssues: Int,
    val ownerDepartmentSlug: String,
    val ownerDepartmentName: String,
    val asOf: String? = null,
    val leaseExpired: Boolean? = null,
    val relatedDepartments: List<AssetDepartmentRelation>,
    val statusHistory: List<MineralAssetStatusChange>? = null
)

@Serializable
data class MineralAssetStatusChange(
    val oldStatus: String,  // (one of: active, expired, suspended)
    val newStatus: String,  // (one of: active, expired, suspended)
    val reason: String? = null,
    val changedAt: String
)

@Serializable
data class NearPulse(
    val total: Int? = null,
    val nearCount: Int? = null,
    val locationLabel: String? = null
)

@Serializable
data class Notification(
    val id: Int? = null,
    val type: String? = null,
    val title: String? = null,
    val body: String? = null,
    val titleTa: String? = null,
    val bodyTa: String? = null,
    val actorName: String? = null,
    val issueId: Int? = null,
    val entityType: String? = null,
    val entityId: Int? = null,
    val read: Boolean? = null,
    val readAt: String? = null,
    val createdAt: String? = null
)

@Serializable
data class PageCount(
    val path: String,
    val views: Int,
    val visitors: Int,
    val entries: Int,
    val tamil: Int
)

@Serializable
data class PageDay(
    val day: String,
    val views: Int,
    val visitors: Int,
    val signedIn: Int? = null
)

@Serializable
data class PageReport(
    val days: Int,
    val since: String,
    val views: Int,
    val tamil: Int,
    val weekUnique: Int,
    val monthUnique: Int,
    val daily: List<PageDay>,
    val sections: List<PageCount>,
    val pages: List<PageCount>,
    val sources: List<VisitCount>,
    val devices: List<VisitCount>
)

@Serializable
data class PageView(
    val path: String,
    val tamil: Boolean? = null,
    val entry: Boolean? = null
)

@Serializable
data class Petition(
    val id: Int,
    val title: String,
    val body: String,
    val departmentSlug: String? = null,
    val departmentName: String? = null,
    val departmentNameLocal: String? = null,
    val statewide: Boolean,
    val districtId: Int? = null,
    val districtName: String? = null,
    val districtNameLocal: String? = null,
    val districts: List<PetitionDistrict>? = null,
    val area: String? = null,
    val topic: String? = null,
    val topicName: String? = null,
    val topicNameLocal: String? = null,
    val authorFirstName: String,
    val authorDistrict: String? = null,
    val authorDistrictLocal: String? = null,
    val authorName: String,
    val signatureCount: Int,
    val signed: Boolean,
    val mine: Boolean,
    val displayStatus: String,  // (one of: gathering, response_requested, replied, accepted, implemented, declined, hidden, merged)
    val nextMilestone: Int? = null,
    val goal: PetitionGoal? = null,
    val milestoneAt: String? = null,
    val officialMarks: List<PetitionOfficialMark>? = null,
    val response: String? = null,
    val responderName: String? = null,
    val responseSource: String? = null,  // (one of: official, recorded)
    val responseUrl: String? = null,
    val respondedAt: String? = null,
    val hiddenReason: String? = null,  // (one of: vague, place_problem, personal_request, moderation, review)
    val reviewReasons: List<String>? = null,
    val mergedIntoId: Int? = null,
    val movedIssueId: Int? = null,
    val indexable: Boolean,
    val createdAt: String,
    val updatedAt: String,
    val openFlags: Int? = null,
    val proposedLinks: Int? = null
)

@Serializable
data class PetitionCheckRequest(
    val title: String,
    val body: String,
    val statewide: Boolean,
    val districtId: Int? = null,
    val area: String? = null
)

@Serializable
data class PetitionCheckResult(
    val problems: List<PetitionProblem>,
    val warnings: List<String>,
    val similar: List<SimilarPetition>
)

@Serializable
data class PetitionContext(
    val decides: List<PetitionDecider>,
    val panels: List<PetitionContextPanel>,
    val petitions: List<SimilarPetition>,
    val reports: List<PetitionContextReport>,
    val links: List<PetitionContextLink>
)

@Serializable
data class PetitionContextColumn(
    val label: String,
    val labelLocal: String,
    val numeric: Boolean? = null
)

@Serializable
data class PetitionContextLink(
    val id: Int,
    val kind: String,  // (one of: hospital, police_station, local_body, scheme, commitment, policy_table, source)
    val relation: String,  // (one of: serves_area, related_programme, official_statement)
    val title: String,
    val titleLocal: String? = null,
    val place: String? = null,
    val placeLocal: String? = null,
    val status: String? = null,
    val target: String? = null,
    val page: String? = null,
    val url: String,
    val sourceUrl: String,
    val sourceTitle: String? = null,
    val asOf: String? = null
)

@Serializable
data class PetitionContextPanel(
    val topic: String,
    val title: String,
    val titleLocal: String? = null,
    val asOf: String,
    val sourceUrl: String,
    val sourceName: String,
    val link: String? = null,
    val columns: List<PetitionContextColumn>,
    val rows: List<List<String>>,
    val rowsLocal: List<List<String>>,
    val truncated: Boolean? = null
)

@Serializable
data class PetitionContextReport(
    val id: Int,
    val title: String,
    val status: String
)

@Serializable
data class PetitionCreateRequest(
    val title: String,
    val body: String,
    val statewide: Boolean,
    val districtId: Int? = null,
    val area: String? = null,
    val departmentSlug: String? = null
)

@Serializable
data class PetitionDecider(
    val role: String,  // (one of: department, minister, collector, mlas)
    val name: String,
    val nameLocal: String? = null,
    val office: String? = null,
    val place: String? = null,
    val placeLocal: String? = null,
    val count: Int? = null,
    val link: String,
    val sourceUrl: String,
    val asOf: String? = null
)

@Serializable
data class PetitionDistrict(
    val id: Int,
    val name: String,
    val nameLocal: String? = null
)

@Serializable
data class PetitionGoal(
    val target: Int,
    val remaining: Int
)

@Serializable
data class PetitionLink(
    val id: Int,
    val petitionId: Int,
    val targetType: String,  // (one of: hospital, police_station, local_body, scheme, commitment, policy_table, source)
    val targetId: String,
    val relation: String,  // (one of: serves_area, related_programme, official_statement)
    val sourceUrl: String,
    val sourceTitle: String,
    val sourceDate: String? = null,
    val sourcePage: String? = null,
    val status: String,  // (one of: proposed, approved, rejected)
    val origin: String,  // (one of: rule, review, admin)
    val ruleVersion: String? = null,
    val note: String? = null,
    val label: String,
    val problem: String? = null,
    val reviewedAt: String? = null,
    val createdAt: String
)

@Serializable
data class PetitionLinkInput(
    val targetType: String,  // (one of: hospital, police_station, local_body, scheme, commitment, policy_table, source)
    val targetId: String? = null,
    val relation: String,  // (one of: serves_area, related_programme, official_statement)
    val sourceUrl: String,
    val sourceTitle: String? = null,
    val sourceDate: String? = null,
    val sourcePage: String? = null,
    val note: String? = null,
    val origin: String? = null  // (one of: admin, review)
)

@Serializable
data class PetitionLinkList(
    val items: List<PetitionLink>
)

@Serializable
data class PetitionLinkReview(
    val status: String  // (one of: approved, rejected)
)

@Serializable
data class PetitionMergeRequest(
    val intoId: Int
)

@Serializable
data class PetitionMoveRequest(
    val categorySlug: String,
    val districtId: Int? = null,
    val locationText: String? = null,
    val title: String? = null
)

@Serializable
data class PetitionMoveResult(
    val petitionId: Int,
    val issueId: Int
)

@Serializable
data class PetitionOfficialMark(
    val signatures: Int,
    val reached: Boolean
)

@Serializable
data class PetitionPage(
    val items: List<Petition>,
    val total: Int,
    val page: Int,
    val pageSize: Int,
    val summary: PetitionSummary,
    val held: Int? = null,
    val linksToReview: Int? = null
)

@Serializable
data class PetitionPlaceUpdate(
    val departmentSlug: String? = null,
    val districtId: Int? = null,
    val statewide: Boolean? = null,
    val districtIds: List<Int>? = null,
    val area: String? = null,
    val topic: String? = null
)

@Serializable
data class PetitionProblem(
    val code: String,  // (one of: title_short, title_long, body_short, body_long, body_repeats_title, place_required, contact_details, all_caps, repeated_chars, repeated_words, mostly_symbols, too_many_links, duplicate)
    val `field`: String,  // (one of: title, body, area, place)
    val petitionId: Int? = null
)

@Serializable
data class PetitionQualityError(
    val error: String,
    val code: String,  // (one of: petition_quality)
    val problems: List<PetitionProblem>
)

@Serializable
data class PetitionQuotaError(
    val error: String,
    val code: String,  // (one of: petition_quota)
    val retryAfterSeconds: Int
)

@Serializable
data class PetitionReplyRequest(
    val outcome: String,  // (one of: replied, accepted, implemented, declined)
    val response: String,
    val sourceUrl: String? = null
)

@Serializable
data class PetitionSignResult(
    val id: Int,
    val signatureCount: Int,
    val signed: Boolean,
    val displayStatus: String,  // (one of: gathering, response_requested, replied, accepted, implemented, declined, hidden, merged)
    val nextMilestone: Int? = null,
    val goal: PetitionGoal? = null,
    val milestoneReached: Boolean
)

@Serializable
data class PetitionSummary(
    val petitions: Int,
    val signatures: Int,
    val responseRequested: Int,
    val replied: Int,
    val answered: Int? = null,
    val reachedGoal: Int? = null,
    val districts: Int? = null
)

@Serializable
data class PetitionTopic(
    val slug: String,
    val name: String,
    val nameLocal: String
)

@Serializable
data class PetitionTopicList(
    val items: List<PetitionTopic>
)

@Serializable
data class PetitionVisibilityRequest(
    val visibility: String,  // (one of: published, hidden)
    val reason: String? = null  // (one of: vague, place_problem, personal_request, moderation)
)

@Serializable
data class PetitionX(
    val eligible: Boolean,
    val draft: XDraft? = null,
    val recipients: List<XRecipient>,
    val missing: List<XRecipient>
)

@Serializable
data class PoliceAssignment(
    val id: Int? = null,
    val userId: String? = null,
    val userName: String? = null,
    val userEmail: String? = null,
    val scope: String? = null,  // (one of: station, unit, wing, state)
    val stationId: Int? = null,
    val stationName: String? = null,
    val unitId: Int? = null,
    val unitName: String? = null,
    val wingSlug: String? = null,
    val rankLabel: String? = null,
    val displayLabel: String? = null,
    val active: Boolean? = null,
    val createdAt: String? = null,
    val revokedAt: String? = null
)

@Serializable
data class PoliceBreakdownRow(
    val slug: String? = null,
    val name: String? = null,
    val total: Int? = null,
    val resolved: Int? = null,
    val resolvedRate: Double? = null
)

@Serializable
data class PoliceHierarchy(
    val levels: List<PoliceHierarchyLevel>,
    val divisions: List<PoliceHierarchyDivision>,
    val postCount: Int,
    val vacantCount: Int,
    val stationCount: Int,
    val unitId: Int,
    val asOf: String
)

@Serializable
data class PoliceHierarchyDivision(
    val name: String,
    val special: Boolean? = null,
    val officers: List<PoliceHierarchyPost>,
    val stations: List<PoliceHierarchyStation>
)

@Serializable
data class PoliceHierarchyLevel(
    val post: String,
    val rankAbbr: String? = null,
    val posts: List<PoliceHierarchyPost>
)

@Serializable
data class PoliceHierarchyPost(
    val post: String,
    val rankAbbr: String? = null,
    val place: String? = null,
    val name: String? = null,
    val vacant: Boolean? = null
)

@Serializable
data class PoliceHierarchyStation(
    val name: String,
    val stationId: Int? = null,
    val officer: String? = null,
    val vacant: Boolean? = null
)

@Serializable
data class PoliceInsights(
    val total: Int? = null,
    val byStatus: Map<String, JsonElement>? = null,
    val `open`: Int? = null,
    val resolvedRate: Double? = null,
    val avgResponseMinutes: Double? = null,
    val avgResolutionHours: Double? = null,
    val byCategory: List<Map<String, JsonElement>>? = null,
    val bySeverity: Map<String, Int>? = null,
    val byWing: List<PoliceBreakdownRow>? = null,
    val byDistrict: List<PoliceBreakdownRow>? = null
)

@Serializable
data class PoliceOrgFact(
    val label: String,
    val value: JsonElement,
    val page: String
)

@Serializable
data class PoliceOrgHead(
    val name: String,
    val designation: String,
    val rankAbbr: String? = null,
    val unitId: Int,
    val asOf: String,
    val source: String,
    val sourceLabel: String? = null,
    val curated: Boolean? = null,
    val note: String? = null,
    val dateNotPublished: Boolean? = null
)

@Serializable
data class PoliceOrgOfficer(
    val name: String,
    val vacant: Boolean? = null,
    val designation: String,
    val unitId: Int,
    val asOf: String
)

@Serializable
data class PoliceOrgReference(
    val label: String,
    val url: String
)

@Serializable
data class PoliceOrgSubDivision(
    val name: String,
    val rankAbbr: String? = null,
    val officer: String? = null,
    val vacant: Boolean? = null,
    val stationCount: Int
)

@Serializable
data class PoliceOrgUnit(
    val id: Int,
    val slug: String,
    val name: String,
    val nameTa: String? = null,
    val kind: String,  // (one of: state_hq, wing, sub_wing, zone, range, district, commissionerate, cp_district, railway_district, battalion, unit)
    val parent: String? = null,
    val headRank: String? = null,
    val headTitle: String? = null,
    val abbr: String? = null,
    val group: String? = null,
    val summary: String? = null,
    val facts: List<PoliceOrgFact>,
    val sourcePage: String,
    val noteYear: String,
    val sort: Int,
    val districtId: Int? = null,
    val districtName: String? = null,
    val childCount: Int,
    val stationCount: Int,
    val officeCount: Int,
    val officerCount: Int,
    val officeId: Int? = null,
    val head: PoliceOrgHead? = null,
    val headVacant: Boolean? = null,
    val subDivisions: List<PoliceOrgSubDivision>? = null
)

@Serializable
data class PoliceResponsiveness(
    val total: Int? = null,
    val resolved: Int? = null,
    val resolvedRate: Double? = null,
    val avgResponseMinutes: Double? = null,
    val avgResolutionHours: Double? = null,
    val byDistrict: List<PoliceResponsivenessDistrict>? = null
)

@Serializable
data class PoliceResponsivenessDistrict(
    val districtId: Int? = null,
    val districtName: String? = null,
    val total: Int? = null,
    val resolved: Int? = null,
    val resolvedRate: Double? = null,
    val avgResponseMinutes: Double? = null
)

@Serializable
data class PoliceStructure(
    val source: PoliceStructureSource,
    val strength: List<Map<String, JsonElement>>,
    val strengthTotal: Int,
    val strengthPage: String,
    val stations: List<Map<String, JsonElement>>,
    val stationsTotal: Int,
    val stationsTotalNote: String,
    val stationsMapped: Int,
    val counts: Map<String, Int>,
    val groups: List<Map<String, JsonElement>>,
    val nodes: List<PoliceOrgUnit>
)

@Serializable
data class PoliceStructureNode(
    val id: Int,
    val slug: String,
    val name: String,
    val nameTa: String? = null,
    val kind: String,  // (one of: state_hq, wing, sub_wing, zone, range, district, commissionerate, cp_district, railway_district, battalion, unit)
    val parent: String? = null,
    val headRank: String? = null,
    val headTitle: String? = null,
    val abbr: String? = null,
    val group: String? = null,
    val summary: String? = null,
    val facts: List<PoliceOrgFact>,
    val sourcePage: String,
    val noteYear: String,
    val sort: Int,
    val districtId: Int? = null,
    val districtName: String? = null,
    val childCount: Int,
    val stationCount: Int,
    val officeCount: Int,
    val officerCount: Int,
    val officeId: Int? = null,
    val head: PoliceOrgHead? = null,
    val headVacant: Boolean? = null,
    val subDivisions: List<PoliceOrgSubDivision>? = null,
    val chain: List<PoliceOrgUnit>,
    val children: List<PoliceOrgUnit>,
    val officers: List<PoliceOrgOfficer>? = null,
    val hierarchy: PoliceHierarchy? = null,
    val references: List<PoliceOrgReference>? = null,
    val postsReference: PoliceOrgReference? = null,
    val posts: List<Map<String, JsonElement>>,
    val offices: List<Map<String, JsonElement>>,
    val source: PoliceStructureSource
)

@Serializable
data class PoliceStructureSource(
    val url: String,
    val title: String,
    val noteYear: String,
    val dataTo: String,
    val retrieved: String,
    val pageConvention: String,
    val liveSource: String
)

@Serializable
data class PolicyNoteQueue(
    val items: List<PolicyNoteTable>,
    val counts: Map<String, Int>
)

@Serializable
data class PolicyNoteReview(
    val note: String? = null,
    val checked: Boolean? = null
)

@Serializable
data class PolicyNoteTable(
    val id: Int,
    val departmentSlug: String,
    val noteUrl: String,
    val noteYear: String,
    val pdfPage: Int,
    val pdfPageEnd: Int,
    val printedPage: String,
    val title: String,
    val titleIsDescriptive: Boolean,
    val unit: String,
    val period: String,
    val scope: String,
    val columns: List<String>,
    val rows: List<List<String>>,
    val notes: String,
    val sourceText: String,
    val checks: String,
    val status: String,  // (one of: pending, approved, rejected)
    val reviewNote: String,
    val reviewedBy: String,
    val reviewedAt: String? = null,
    val createdAt: String,
    val resubmitted: Boolean
)

@Serializable
data class ProductFeedbackAdminItem(
    val id: Int,
    val referenceCode: String,
    val category: String,  // (one of: bug, suggestion, content_correction, accessibility, other)
    val rating: Int,
    val message: String,
    val pagePath: String,
    val locale: String,  // (one of: en, ta)
    val allowContact: Boolean,
    val status: String,  // (one of: new, reviewing, planned, resolved, closed)
    val priority: String,  // (one of: low, normal, high)
    val adminResponse: String,
    val adminNote: String,
    val userId: String? = null,
    val userDisplayName: String? = null,
    val userEmail: String? = null,
    val reviewedBy: String? = null,
    val reviewerName: String? = null,
    val reviewedAt: String? = null,
    val createdAt: String,
    val updatedAt: String
)

@Serializable
data class ProductFeedbackAdminPage(
    val items: List<ProductFeedbackAdminItem>,
    val total: Int,
    val limit: Int,
    val offset: Int
)

@Serializable
data class ProductFeedbackCreateRequest(
    val category: String,  // (one of: bug, suggestion, content_correction, accessibility, other)
    val rating: Int,
    val message: String,
    val pagePath: String,
    val locale: String,  // (one of: en, ta)
    val allowContact: Boolean? = null,
    val idempotencyKey: String,
    val website: String? = null
)

@Serializable
data class ProductFeedbackItem(
    val id: Int,
    val referenceCode: String,
    val category: String,  // (one of: bug, suggestion, content_correction, accessibility, other)
    val rating: Int,
    val message: String,
    val pagePath: String,
    val locale: String,  // (one of: en, ta)
    val status: String,  // (one of: new, reviewing, planned, resolved, closed)
    val priority: String,  // (one of: low, normal, high)
    val adminResponse: String? = null,
    val createdAt: String,
    val updatedAt: String
)

@Serializable
data class ProductFeedbackReceipt(
    val id: Int,
    val referenceCode: String,
    val status: String,  // (one of: new, reviewing, planned, resolved, closed)
    val createdAt: String,
    val signedIn: Boolean
)

@Serializable
data class ProductFeedbackSummary(
    val total: Int,
    val new: Int,
    val reviewing: Int,
    val planned: Int,
    val resolved: Int,
    val closed: Int,
    val lastSevenDays: Int,
    val averageRating: Double
)

@Serializable
data class ProductFeedbackUpdateRequest(
    val status: String? = null,  // (one of: new, reviewing, planned, resolved, closed)
    val priority: String? = null,  // (one of: low, normal, high)
    val adminResponse: String? = null,
    val adminNote: String? = null
)

@Serializable
data class PublishedPolicyNoteTable(
    val id: Int,
    val noteUrl: String,
    val noteYear: String,
    val pdfPage: Int,
    val pdfPageEnd: Int,
    val printedPage: String,
    val title: String,
    val titleIsDescriptive: Boolean,
    val unit: String,
    val period: String,
    val scope: String,
    val columns: List<String>,
    val rows: List<List<String>>,
    val notes: String,
    val reviewedAt: String
)

@Serializable
data class RefreshRequest(
    val refreshToken: String? = null
)

@Serializable
data class RegisterRequest(
    val email: String,
    val password: String,
    val displayName: String? = null
)

@Serializable
data class Reputation(
    val points: Int? = null,
    val level: Int? = null,
    val levelName: String? = null,
    val nextLevelPoints: Int? = null,
    val reportsResolved: Int? = null,
    val currentStreak: Int? = null,
    val longestStreak: Int? = null,
    val badges: List<Map<String, JsonElement>>? = null
)

@Serializable
data class ResolveLocationRequest(
    val lat: Double,
    val lon: Double
)

@Serializable
data class SchemeDistricts(
    val scheme: String,  // (one of: jjm, wdc-pmksy)
    val asOf: String,
    val departmentSlugs: List<String>,
    val jjm: JJMDistricts? = null,
    val wdc: WDCDistricts? = null
)

@Serializable
data class SimilarPetition(
    val id: Int,
    val title: String,
    val signatureCount: Int,
    val districtName: String,
    val districtNameLocal: String? = null,
    val statewide: Boolean,
    val districtCount: Int? = null
)

@Serializable
data class SourceDocument(
    val key: String,
    val title: String,
    val kind: String,  // (one of: budget, demand-book, works-book, budget-publication, appropriation-accounts, finance-accounts, monthly-accounts, audit-report, policy-note, state-finances)
    val publisher: String,  // (one of: finance-dept, cag, department, rbi)
    val year: String,
    val url: String,
    val use: String,  // (one of: state-position, allocations, works, audited, central-funds, monthly, audit-findings, policy-note-tables, state-comparison, reference)
    val figures: Boolean,
    val departmentSlugs: List<String>
)

@Serializable
data class StateFinances(
    val edition: String,
    val title: String,
    val publisher: String,
    val released: String,
    val indexUrl: String,
    val years: List<StateFinancesYear>,
    val indicators: List<StateFinancesIndicator>,
    val states: List<StateFinancesRow>,
    val allStates: StateFinancesAll,
    val documents: List<StateFinancesDocument>,
    val checks: List<StateFinancesCheck>,
    val gsdpMaxGapPercent: Double
)

@Serializable
data class StateFinancesAll(
    val name: String,
    val denominator: String,
    val raw: StateFinancesRaw,
    val values: StateFinancesValues,
    val approx: StateFinancesApprox
)

@Serializable
data class StateFinancesApprox(
    val gfdGsdp: List<Boolean>,
    val rdGsdp: List<Boolean>
)

@Serializable
data class StateFinancesCheck(
    val name: String,
    val printed: Double,
    val computed: Double,
    val tolerance: Double
)

@Serializable
data class StateFinancesDocument(
    val statement: String,
    val id: String,
    val title: String,
    val url: String,
    val sha256: String,
    val bytes: Int
)

@Serializable
data class StateFinancesIndicator(
    val key: String,  // (one of: gfdGsdp, rdGsdp, liabGsdp, interestRr, committedRe)
    val label: String,
    val unit: String,  // (one of: pct_gsdp, pct_revenue_receipts, pct_revenue_expenditure)
    val derived: Boolean,
    val sources: List<StateFinancesSource>
)

@Serializable
data class StateFinancesRaw(
    val revenueReceipts: List<Double>,
    val revenueExpenditure: List<Double>,
    val revenueDeficit: List<Double>,
    val grossFiscalDeficit: List<Double>,
    val interestPayments: List<Double>,
    val outstandingLiabilities: List<Double>,
    val impliedGsdp: List<Double>
)

@Serializable
data class StateFinancesRow(
    val code: String,
    val name: String,
    val kind: String,  // (one of: state, ut)
    val raw: StateFinancesRaw,
    val values: StateFinancesValues,
    val approx: StateFinancesApprox
)

@Serializable
data class StateFinancesSource(
    val statement: String,
    val title: String,
    val url: String
)

@Serializable
data class StateFinancesValues(
    val gfdGsdp: List<Double>,
    val rdGsdp: List<Double>,
    val liabGsdp: List<Double>,
    val interestRr: List<Double>,
    val committedRe: List<Double>
)

@Serializable
data class StateFinancesYear(
    val key: String,
    val stage: String,  // (one of: accounts, revised, budget)
    val label: String
)

@Serializable
data class UpdateProfileRequest(
    val phone: String? = null,
    val address: String? = null,
    val districtId: Int? = null,
    val talukId: Int? = null,
    val villageId: Int? = null,
    val assemblyConstituencyId: Int? = null
)

@Serializable
data class User(
    val id: String? = null,
    val email: String? = null,
    val displayName: String? = null,
    val avatarUrl: String? = null,
    val roles: List<String>? = null,
    val authProvider: String? = null,  // (one of: local, google, apple)
    val districtId: Int? = null,
    val talukId: Int? = null,
    val villageId: Int? = null,
    val assemblyConstituencyId: Int? = null
)

@Serializable
data class UserProfile(
    val id: String? = null,
    val email: String? = null,
    val displayName: String? = null,
    val avatarUrl: String? = null,
    val roles: List<String>? = null,
    val authProvider: String? = null,  // (one of: local, google, apple)
    val districtId: Int? = null,
    val talukId: Int? = null,
    val villageId: Int? = null,
    val assemblyConstituencyId: Int? = null,
    val phone: String? = null,
    val address: String? = null,
    val districtName: String? = null,
    val talukName: String? = null,
    val villageName: String? = null,
    val assemblyConstituencyName: String? = null,
    val acNumber: Int? = null
)

@Serializable
data class VisitCount(
    val name: String,
    val visits: Int
)

@Serializable
data class VisitRequest(
    val seen: String? = null,  // (one of: never, week, month, older)
    val weekFirst: Boolean? = null,
    val monthFirst: Boolean? = null,
    val source: String? = null,  // (one of: search, ai, social, other, direct)
    val signedIn: Boolean? = null
)

@Serializable
data class VisitWeek(
    val weekStart: String,
    val visitors: Int,
    val unique: Int,
    val visits: Int,
    val new: Int,
    val returnedWithinWeek: Int,
    val returnedWithinMonth: Int,
    val returnedLater: Int
)

@Serializable
data class VoteRequest(
    val vote: String  // (one of: confirm, dispute)
)

@Serializable
data class WaterAssetDetail(
    val id: Int,
    val name: String,
    val nameLocal: String? = null,
    val type: String,
    val basinName: String? = null,
    val custodian: String? = null,
    val capacityMcft: Double? = null,
    val areaHa: Double? = null,
    val districtId: Int? = null,
    val districtName: String? = null,
    val talukId: Int? = null,
    val talukName: String? = null,
    val latitude: Double? = null,
    val longitude: Double? = null,
    val currentStorageMcft: Double? = null,
    val storagePercent: Double? = null,
    val storageUpdatedAt: String? = null,
    val openIssues: Int,
    val resolvedIssues: Int,
    val encroachmentReports: Int,
    val avgRating: Double? = null,
    val ownerDepartmentSlug: String,
    val ownerDepartmentName: String,
    val relatedDepartments: List<AssetDepartmentRelation>
)

@Serializable
data class WDCDistrict(
    val lgdCode: Int,
    val name: String,
    val sourceName: String,
    val projects: Int,
    val areaHa: Double,
    val costLakh: Double,
    val centralLakh: Double,
    val stateLakh: Double,
    val expenditureRs: Int,
    val expenditureByLevel: WDCLevels,
    val personDays: Int,
    val farmers: Int,
    val farmersWomen: Int,
    val projectList: List<WDCProject>,
    val outputs: List<WDCOutput>
)

@Serializable
data class WDCDistricts(
    val source: WDCSource,
    val state: WDCState,
    val years: List<WDCYear>,
    val goiReleases: List<WDCRelease>,
    val districts: List<WDCDistrict>
)

@Serializable
data class WDCLevels(
    val district: Int,
    val block: Int,
    val gram: Int,
    val village: Int
)

@Serializable
data class WDCOutput(
    val code: String,
    val label: String,
    val unit: String,
    val target: Double,
    val achieved: Double
)

@Serializable
data class WDCProject(
    val name: String,
    val fy: String,
    val sanctioned: String,
    val areaHa: Double,
    val costLakh: Double,
    val centralLakh: Double,
    val stateLakh: Double
)

@Serializable
data class WDCRelease(
    val fy: String,
    val sanctionNo: String,
    val date: String,
    val amountRs: Int
)

@Serializable
data class WDCReport(
    val id: String,
    val title: String,
    val url: String
)

@Serializable
data class WDCSource(
    val portal: String,
    val reports: List<WDCReport>
)

@Serializable
data class WDCState(
    val projects: Int,
    val areaHa: Double,
    val costLakh: Double,
    val centralLakh: Double,
    val stateLakh: Double,
    val expenditureRs: Int,
    val stateLevelExpenditureRs: Int,
    val personDays: Int,
    val farmers: Int,
    val farmersWomen: Int,
    val outputs: List<WDCOutput>
)

@Serializable
data class WDCYear(
    val fy: String,
    val goiReleaseRs: Int,
    val centralToSlnaRs: Int,
    val stateToSlnaRs: Int,
    val expenditureLakh: Double? = null
)

@Serializable
data class WebPushRequest(
    val subscription: Map<String, JsonElement>,
    val locale: String? = null  // (one of: en, ta)
)

@Serializable
data class WorkAmounts(
    val estimate: Double? = null,
    val spentTo2025: Double? = null,
    val re2025: Double? = null,
    val ibe2026: Double? = null,
    val rbe2026: Double? = null,
    val values: Map<String, Double?>? = null
)

@Serializable
data class WorksBooksPage(
    val fiscalYear: String,
    val books: List<WorksBookSummary>,
    val differences: List<WorksHeadDifference>,
    val districts: List<WorksDistrictCount>,
    val total: Int,
    val offset: Int,
    val limit: Int,
    val items: List<BudgetWorkLine>,
    val columns: List<BudgetFigureColumn>? = null
)

@Serializable
data class WorksBookSummary(
    val publication: String,
    val departmentSlug: String,
    val title: String,
    val sourceUrl: String,
    val works: Int,
    val heads: Int,
    val headsReconciled: Int,
    val estimate: Double,
    val spentTo2025: Double,
    val re2025: Double,
    val ibe2026: Double,
    val rbe2026: Double,
    val values: Map<String, Double>? = null
)

@Serializable
data class WorksDistrictCount(
    val slug: String,
    val works: Int,
    val rbe2026: Double,
    val values: Map<String, Double>? = null
)

@Serializable
data class WorksHeadDifference(
    val publication: String,
    val head: String,
    val title: String,
    val page: Int,
    val pageUrl: String,
    val difference: Map<String, Double>,
    val values: Map<String, Double>? = null
)

@Serializable
data class XDraft(
    val stage: String,  // (one of: initial, followup, escalation_minister, escalation_cm, resolution, supporter)
    val text: String,
    val url: String,
    val mentions: List<String>,
    val inReplyTo: String? = null,
    val intentUrl: String,
    val weighted: Int,
    val recipients: List<XRecipient>
)

@Serializable
data class XFeedback(
    val reports: List<XFeedbackReport>,
    val added: List<XFeedbackTag>,
    val removed: List<XFeedbackTag>
)

@Serializable
data class XFeedbackReport(
    val ids: List<Int>,
    val kind: String,
    val officeRole: String,
    val officeLabel: String,
    val handle: String,
    val currentHandle: String,
    val reports: Int,
    val users: Int,
    val issues: List<Int>,
    val sourceUrls: List<String>,
    val notes: List<String>,
    val status: String,
    val lastAt: String,
    val knownAs: String? = null
)

@Serializable
data class XFeedbackReview(
    val ids: List<Int>,
    val status: String,  // (one of: accepted, rejected, new)
    val note: String? = null,
    val applyAsCandidate: Boolean? = null
)

@Serializable
data class XFeedbackTag(
    val handle: String,
    val times: Int,
    val users: Int,
    val suggested: Int? = null,
    val issues: List<Int>,
    val areas: List<String>,
    val knownAs: String? = null
)

@Serializable
data class XHandleSuggestion(
    val kind: String,  // (one of: missing, wrong)
    val officeRole: String? = null,
    val officeLabel: String? = null,
    val handle: String? = null,
    val currentHandle: String? = null,
    val sourceUrl: String? = null,
    val note: String? = null
)

@Serializable
data class XLinkRequest(
    val url: String,
    val stage: String? = null  // (one of: initial, followup, escalation_minister, escalation_cm, resolution, supporter)
)

@Serializable
data class XOfficialHandle(
    val id: Int,
    val kind: String,  // (one of: cm_office, chief_minister, minister, mla)
    val name: String,
    val acNumber: Int,
    val party: String,
    val handle: String,
    val status: String,  // (one of: verified, candidate, unresolved)
    val sourceUrls: List<String>,
    val evidence: String,
    val notes: String,
    val active: Boolean,
    val updatedAt: String? = null
)

@Serializable
data class XPost(
    val id: Int,
    val postId: String,
    val url: String,
    val stage: String,  // (one of: initial, followup, escalation_minister, escalation_cm, resolution, supporter, response)
    val authorHandle: String,
    val authorName: String,
    val text: String,
    val mentions: List<String>,
    val byReporter: Boolean,
    val official: Boolean,
    val officialLabel: String? = null,
    val recordedAt: String,
    val canRemove: Boolean
)

@Serializable
data class XRecipient(
    val role: String,  // (one of: institution, district, mla, minister, chief_minister, cm_office)
    val label: String,
    val handle: String? = null,
    val sourceUrl: String? = null
)

@Serializable
data class XStage(
    val stage: String,  // (one of: initial, followup, escalation_minister, escalation_cm, resolution, supporter)
    val days: Int,
    val dueAt: String,
    val posted: Boolean
)

@Serializable
data class XTagEditRequest(
    val stage: String? = null,
    val used: List<String>
)

@Serializable
data class XTracker(
    val issueId: Int,
    val eligible: Boolean,
    val resolved: Boolean,
    val ageDays: Int,
    val isReporter: Boolean,
    val dueStage: String? = null,  // (one of: initial, followup, escalation_minister, escalation_cm, resolution, supporter)
    val nextStage: XStage? = null,
    val stages: List<XStage>,
    val draft: XDraft? = null,
    val missing: List<XRecipient>,
    val authorities: List<XRecipient>,
    val posts: List<XPost>,
    val responses: List<XPost>,
    val hashtag: String,
    val cardStage: String? = null,
    val cardUrl: String? = null
)

