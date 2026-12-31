// DO NOT EDIT — generated from backend/api/openapi.json by scripts/openapi-codegen/generate.mjs. Run `npm run api:gen`.
import Foundation

enum API {
    /// A type-erased, Sendable JSON value for schema-less fields (JSONB attributes).
    enum AnyCodableValue: Codable, Sendable {
        case string(String), int(Int), double(Double), bool(Bool)
        case array([AnyCodableValue]), object([String: AnyCodableValue]), null

        init(from decoder: Decoder) throws {
            let c = try decoder.singleValueContainer()
            if c.decodeNil() { self = .null }
            else if let v = try? c.decode(Bool.self) { self = .bool(v) }
            else if let v = try? c.decode(Int.self) { self = .int(v) }
            else if let v = try? c.decode(Double.self) { self = .double(v) }
            else if let v = try? c.decode(String.self) { self = .string(v) }
            else if let v = try? c.decode([AnyCodableValue].self) { self = .array(v) }
            else if let v = try? c.decode([String: AnyCodableValue].self) { self = .object(v) }
            else { self = .null }
        }

        func encode(to encoder: Encoder) throws {
            var c = encoder.singleValueContainer()
            switch self {
            case .null: try c.encodeNil()
            case .bool(let v): try c.encode(v)
            case .int(let v): try c.encode(v)
            case .double(let v): try c.encode(v)
            case .string(let v): try c.encode(v)
            case .array(let v): try c.encode(v)
            case .object(let v): try c.encode(v)
            }
        }
    }

    struct AnnouncementAmount: Codable, Sendable {
        var value: Double
        var unit: String  // (one of: INR crore, INR lakh)
    }

    struct AnnouncementCandidate: Codable, Sendable {
        var id: Int
        var fiscalYear: String
        var registryId: String
        var departmentSlug: String
        var departmentGroup: String
        var demandNo: Int
        var title: String
        var announcementType: String
        var targetScope: String
        var geography: String
        var districtSlugs: [String]
        var districtMappingBasis: String
        var districtMappingNote: String
        var currentYearAmount: AnnouncementAmount?
        var totalProjectCost: AnnouncementAmount?
        var nonAdditive: Bool
        var reconciliationNote: String
        var speechReference: String
        var sourceUrl: String
        var page: Int
        var sourceText: String
        var status: String  // (one of: pending, approved, rejected)
        var reviewNote: String
        var reviewedBy: String
        var reviewedAt: String?
        var createdAt: String
        var resubmitted: Bool
    }

    struct AnnouncementCandidateQueue: Codable, Sendable {
        var items: [AnnouncementCandidate]
        var counts: [String: Int]
    }

    struct AnnouncementCandidateReview: Codable, Sendable {
        var note: String?
        var checked: Bool?
    }

    struct AppConfig: Codable, Sendable {
        var platform: String?
        var currentVersion: String?
        var minSupportedVersion: String?
        var latestVersion: String?
        var upgradeRequired: Bool?
        var upgradeAvailable: Bool?
        var featureFlags: [String: Bool]?
        var officialMakkalArangamUrl: String?
    }

    struct AppleSignInRequest: Codable, Sendable {
        var identityToken: String
        var rawNonce: String?
        var fullName: String?
    }

    struct AreaFollowRequest: Codable, Sendable {
        var follower: String
        var district: String?
        var lang: String?
        var subscription: [String: AnyCodableValue]?
    }

    struct AssetDepartmentRelation: Codable, Sendable {
        var departmentSlug: String
        var departmentName: String
        var relation: String
    }

    struct AuditedAccounts: Codable, Sendable {
        var year: String
        var years: [String]
        var sourceUrl: String
        var listingUrl: String
        var readByOcr: Bool
        var transcribed: Bool
        var provision: Double
        var actual: Double
        var saving: Double
        var grants: [AuditedGrant]
        var trend: [AuditedYear]
    }

    struct AuditedGrant: Codable, Sendable {
        var key: String
        var number: Int?
        var name: String
        var pageUrl: String
        var departmentSlugs: [String]
        var netOfRecoveries: Bool
        var statewideCharge: Bool
        var provision: Double
        var actual: Double
        var saving: Double
        var savingPct: Double?
        var surrendered: Double
        var lines: [AuditedLine]
    }

    struct AuditedLine: Codable, Sendable {
        var section: String  // (one of: revenue, capital, loan)
        var kind: String  // (one of: voted, charged)
        var original: Double
        var supplementary: Double
        var provision: Double
        var actual: Double
        var saving: Double
        var surrendered: Double?
    }

    struct AuditedYear: Codable, Sendable {
        var year: String
        var sourceUrl: String
        var readByOcr: Bool
        var transcribed: Bool
        var provision: Double
        var actual: Double
        var saving: Double
        var savingPct: AnyCodableValue
        var surrendered: Double
    }

    struct AuditEntry: Codable, Sendable {
        var id: Int?
        var actorId: String?
        var actorName: String?
        var action: String?
        var target: String?
        var ipHash: String?
        var status: Int?
        var createdAt: String?
    }

    struct AuditFinding: Codable, Sendable {
        var reportId: String
        var reportNumber: String
        var reportTitle: String
        var reportType: String
        var tabledDate: String
        var kind: String  // (one of: paragraph, recommendation, conclusion, overview)
        var para: String
        var title: String
        var section: String
        var chapter: String
        var department: String
        var pdfPage: Int
        var pageUrl: String
        var refParas: [String]
        var refPageUrl: String
        var summary: String
        var amountsCr: [Double]
        var scanned: Bool
    }

    struct AuthResponse: Codable, Sendable {
        var accessToken: String?
        var refreshToken: String?
        var user: User?
    }

    struct BudgetCurrentYear: Codable, Sendable {
        var current: String
        var previous: String
        var running: String
        var upcoming: [String]
        var years: [String]
    }

    struct BudgetFigureColumn: Codable, Sendable {
        var key: String
        var fiscalYear: String
        var stage: String  // (one of: accounts, re, be, ibe, rbe, estimate, spentToDate)
        var label: String
    }

    struct BudgetRollover: Codable, Sendable {
        var targetYear: String
        var scheduled: Bool
        var running: Bool
        var datasets: [BudgetRolloverDataset]
        var sources: [BudgetWatchSource]
    }

    struct BudgetRolloverDataset: Codable, Sendable {
        var key: String  // (one of: demand_books, speech, citizen_budget, mtfp, works_books, pub60, policy_notes, cag_appropriation, cag_finance, rbi_state_finances)
        var fiscalYear: String
        var state: String  // (one of: none, detected, arriving, changed)
        var found: Int
        var expected: Int
        var firstSeenAt: String?
        var lastSeenAt: String?
        var changedAt: String?
        var nextAction: String
        var documents: [BudgetWatchDocument]
    }

    struct BudgetSourceIndex: Codable, Sendable {
        var department: String?
        var fiscalYear: String
        var documents: [SourceDocument]
        var datasets: [DownloadDataset]
    }

    struct BudgetWatchDocument: Codable, Sendable {
        var fiscalYear: String
        var dataset: String
        var url: String
        var title: String
        var item: String?
        var sourceKey: String
        var sha256: String?
        var previousSha256: String?
        var sizeBytes: Int
        var seenCount: Int
        var checkError: String?
        var listingOnly: Bool
        var firstSeenAt: String
        var lastSeenAt: String?
        var confirmedAt: String?
        var changedAt: String?
    }

    struct BudgetWatchSource: Codable, Sendable {
        var key: String
        var name: String
        var url: String
        var lastAttemptAt: String?
        var lastSuccessAt: String?
        var failingSince: String?
        var lastError: String?
        var lastItems: Int
        var lastMatches: Int
    }

    struct BudgetWorkLine: Codable, Sendable {
        var id: String
        var publication: String
        var departmentSlug: String
        var demand: Int
        var head: String
        var headTitle: String
        var serial: Int
        var code: String
        var title: String
        var titleFromHead: Bool
        var group: String
        var division: String
        var districts: [String]
        var districtBasis: String  // (one of: named, division, )
        var sanction: String
        var sanctioned: Double?
        var kind: String
        var page: Int
        var pageUrl: String
        var estimate: Double?
        var spentTo2025: Double?
        var re2025: Double?
        var ibe2026: Double?
        var rbe2026: Double?
        var values: [String: Double?]?
        var electrical: [String: AnyCodableValue]?
        var electricalDivision: String?
    }

    struct CadrePost: Codable, Sendable {
        var id: Int
        var designation: String
        var cadreType: String  // (one of: ais, state, subordinate)
        var service: String?
        var departmentSlug: String?
        var recruitmentMethod: String?  // (one of: direct, promotion, both, )
        var feederCategory: String?
        var qualifyingService: String?
        var eligibility: String?
        var source: String
        var sourceUrl: String?
        var updatedAt: String
    }

    struct CadreStrengthRow: Codable, Sendable {
        var cadreType: String
        var service: String
        var designation: String
        var sanctioned: Int
        var filled: Int
        var asOf: String?
        var source: String?
    }

    struct CagAppropriationAccounts: Codable, Sendable {
        var indexUrl: String
        var archiveUrl: String
        var editions: [CagAppropriationEdition]
    }

    struct CagAppropriationEdition: Codable, Sendable {
        var year: String
        var url: String
    }

    struct CagAuditReport: Codable, Sendable {
        var id: String
        var reportNumber: String
        var reportYear: Int
        var type: String
        var title: String
        var tabledDate: String
        var url: String?
        var pdfUrl: String?
        var departmentSlugs: [String]
    }

    struct Category: Codable, Sendable {
        var slug: String?
        var name: String?
        var nameLocal: String?
        var icon: String?
        var sensitive: Bool?
        var fields: [[String: AnyCodableValue]]?
    }

    struct CentralAmount: Codable, Sendable {
        var year: Double
        var prev: Double
    }

    struct CentralEstimates: Codable, Sendable {
        var title: String
        var edition: String
        var accountsYear: String
        var revisedYear: String
        var budgetYear: String
        var url: String
        var grantsUrl: String
        var taxShare: EstimateSeries
        var grants: EstimateSeries
        var css: EstimateSeries
        var financeCommission: EstimateSeries
        var otherTransfers: EstimateSeries
        var schemes: [EstimateScheme]
        var columns: [BudgetFigureColumn]?
    }

    struct CentralFunds: Codable, Sendable {
        var year: String
        var prevYear: String
        var receipts: CentralReceipts
        var receiptsUrl: String
        var grantsUrl: String
        var releasesUrl: String
        var releaseTotal: Double
        var releasePrevTotal: Double
        var schemes: [CentralScheme]
        var estimates: CentralEstimates
        var direct: DirectTransfers
    }

    struct CentralReceipts: Codable, Sendable {
        var taxShare: CentralAmount
        var grants: CentralAmount
        var css: CentralAmount
        var financeCommission: CentralAmount
        var otherTransfers: CentralAmount
        var gstCompensation: CentralAmount
    }

    struct CentralScheme: Codable, Sendable {
        var group: String  // (one of: css, financeCommission, otherTransfers)
        var name: String
        var shortName: String
        var departmentSlug: String
        var release: Double
        var releasePrev: Double
        var notInPfms: Bool
        var pageUrl: String
    }

    struct CreateIssueRequest: Codable, Sendable {
        var title: String
        var description: String?
        var category: String
        var acId: Int?
        var districtId: Int?
        var villageId: Int?
        var latitude: Double?
        var longitude: Double?
        var photoUrl: String?
        var isPublic: Bool?
        var departmentSlug: String?
        var mineralAssetId: Int?
        var attributes: [String: AnyCodableValue]?
    }

    struct DepartmentActualsSave: Codable, Sendable {
        var revisedEstimate: Double?
        var spentToDate: Double
        var asOfDate: String?
        var note: String?
        var sourceUrl: String?
    }

    struct DepartmentAllocationSave: Codable, Sendable {
        var demandNo: Int?
        var allocatedRevenue: Double
        var allocatedCapital: Double
    }

    struct DepartmentAsset: Codable, Sendable {
        var assetType: String
        var id: Int
        var name: String
        var district: String?
        var relation: String
        var ownerDepartmentSlug: String
    }

    struct DepartmentBudgetAllocation: Codable, Sendable {
        var demandNo: Int?
        var allocatedRevenue: Double
        var allocatedCapital: Double
        var allocatedLoans: Double
        var allocated: Double
        var allocationStatus: String
        var note: String?
        var sourceUrl: String?
    }

    struct DepartmentBudgetDepartment: Codable, Sendable {
        var slug: String
        var name: String
        var nameLocal: String?
        var category: String?
        var description: String?
        var headquarters: String?
        var website: String?
    }

    struct DepartmentBudgetDocuments: Codable, Sendable {
        var policyNotes: [DepartmentPolicyNote]
        var demandBooks: [DepartmentDemandBook]
        var cagGrantNumbers: [Int]
        var appropriationAccounts: CagAppropriationAccounts
        var auditReports: [CagAuditReport]
    }

    struct DepartmentBudgetPage: Codable, Sendable {
        var department: DepartmentBudgetDepartment
        var fiscalYear: String
        var allocation: DepartmentBudgetAllocation?
        var stateDepartmentalTotal: Double
        var demands: [[String: AnyCodableValue]]
        var announcements: [[String: AnyCodableValue]]
        var schemes: [[String: AnyCodableValue]]
        var documents: DepartmentBudgetDocuments
        var demandMappingNote: String?
        var policyNoteTables: [PublishedPolicyNoteTable]
        var audited: [String: AnyCodableValue]?
        var works: [String: AnyCodableValue]?
        var centralFunds: DepartmentCentralFunds
        var schemeDistricts: [SchemeDistricts]
        var auditFindings: [AuditFinding]
        var asOf: String
    }

    struct DepartmentCentralFunds: Codable, Sendable {
        var year: String
        var prevYear: String
        var releasesUrl: String
        var release: Double
        var releasePrev: Double
        var stateRelease: Double
        var stateReleasePrev: Double
        var schemes: [CentralScheme]
        var estimates: DepartmentEstimates
        var direct: DepartmentDirect
    }

    struct DepartmentDemandBook: Codable, Sendable {
        var number: Int
        var name: String
        var url: String
    }

    struct DepartmentDirect: Codable, Sendable {
        var year: String
        var prevYear: String
        var url: String
        var heading: String
        var closingNote: String
        var closingUrl: String
        var total: CentralAmount
        var schemes: [DirectTransfer]
    }

    struct DepartmentEstimates: Codable, Sendable {
        var edition: String
        var accountsYear: String
        var revisedYear: String
        var budgetYear: String
        var url: String
        var grantsUrl: String
        var total: EstimateSeries
        var schemes: [EstimateScheme]
        var columns: [BudgetFigureColumn]?
    }

    struct DepartmentPolicyNote: Codable, Sendable {
        var url: String
        var year: String
        var pageCount: Int
    }

    struct DepartmentRowSave: Codable, Sendable {
        var allocation: DepartmentAllocationSave?
        var actuals: DepartmentActualsSave?
        var openingDebt: Double?
    }

    struct DepartmentWorkforce: Codable, Sendable {
        var ais: [String: Int]
        var aisTotal: Int
        var stateCadre: [CadreStrengthRow]
        var keyPosts: [CadrePost]
        var note: String?
    }

    struct DepartmentWorks: Codable, Sendable {
        var book: WorksBookSummary
        var districts: Int
        var top: [BudgetWorkLine]
        var differences: [WorksHeadDifference]
        var columns: [BudgetFigureColumn]?
    }

    struct DeviceRegistration: Codable, Sendable {
        var platform: String  // (one of: ios, android)
        var token: String
        var locale: String?  // (one of: en, ta)
    }

    struct DirectTransfer: Codable, Sendable {
        var section: String  // (one of: centralSector, css)
        var sl: Int
        var scheme: String
        var agency: String
        var amount: Double?
        var amountPrev: Double?
        var pageUrl: String
        var departmentSlugs: [String]
        var mappedBy: String  // (one of: agency, schemeName, )
    }

    struct DirectTransfers: Codable, Sendable {
        var year: String
        var prevYear: String
        var url: String
        var heading: String
        var closingNote: String
        var closingUrl: String
        var total: CentralAmount
        var centralSector: CentralAmount
        var centrallySponsored: CentralAmount
        var schemes: [DirectTransfer]
    }

    struct DistrictIndustry: Codable, Sendable {
        var id: Int
        var lgdCode: Int
        var slug: String
        var name: String
        var nameLocal: String?
        var population: Int?
        var populationYear: Int?
        var majorIndustries: [String]
        var leadingSectors: [String]
        var udyamTotal: Int
        var udyamMicro: Int
        var udyamSmall: Int
        var udyamMedium: Int
        var udyamManufacturing: Int
        var udyamServices: Int
        var gddpCrore: Double
        var manufacturingGvaCrore: Double
        var perCapitaIncomeRupees: Int
        var businessRegistrationsPer10k: Double?
        var manufacturingSharePct: Double?
        var mouCount: Int
        var committedInvestmentCrore: Double
        var committedJobs: Int
        var operatingProjects: Int
        var industrialSites: Int
        var industrialAvailableAcres: Double
        var commercialAvailableAcres: Double
        var openConstraints: Int
        var dataCompletenessPct: Int
        var hasDistrictEmploymentData: Bool
    }

    struct DistrictIssueCount: Codable, Sendable {
        var districtId: Int
        var districtName: String
        var `open`: Int
        var total: Int
    }

    struct DownloadDataset: Codable, Sendable {
        var key: String  // (one of: department-allocations, demand-books, audited-grants, central-funds, central-estimates, central-direct-transfers, state-comparison, jjm-districts, jjm-years, wdc-pmksy-districts, wdc-pmksy-years, works, audit-findings, policy-note-tables, monthly-actuals, sources)
        var edition: String
        var unit: String
        var publisher: String
        var sourceUrl: String
        var rows: Int
        var path: String
    }

    struct Error: Codable, Sendable {
        var error: String
        var code: String?  // (one of: validation_error, unauthorized, invalid_credentials, forbidden, not_found, email_taken, registration_disabled, oauth_invalid, admin_account_oauth, voting_disabled, rate_limited, internal_error, petition_closed)
    }

    struct EstimateScheme: Codable, Sendable {
        var group: String  // (one of: css, financeCommission, otherTransfers)
        var code: String
        var name: String
        var schemeCode: String
        var values: EstimateSeries
        var pageUrl: String
        var demandNo: Int
        var departmentSlugs: [String]
        var mappedBy: String  // (one of: demandNumber, schemeName, )
    }

    struct EstimateSeries: Codable, Sendable {
        var accounts: Double?
        var revised: Double?
        var interim: Double?
        var budget: Double?
        var byColumn: [String: Double?]?
    }

    struct FiscalYearStatus: Codable, Sendable {
        var fiscalYear: String
        var status: String  // (one of: published, draft)
        var sourceUrl: String
        var note: String
        var publishedByName: String
        var publishedAt: String?
    }

    struct GoogleSignInRequest: Codable, Sendable {
        var idToken: String
    }

    struct Home: Codable, Sendable {
        var nearPulse: HomeNearPulse?
        var recentIssues: [Issue]?
        var myOpenIssues: HomeMyOpenIssues?
        var leaderboard: [HomeLeaderboardRow]?
        var topIssueTypes: [HomeIssueType]?
        var representatives: [HomeRepresentative]?
        var modules: [HomeModule]?
    }

    struct HomeIssueType: Codable, Sendable {
        var categorySlug: String?
        var name: String?
        var count: Int?
    }

    struct HomeLeaderboardRow: Codable, Sendable {
        var rank: Int?
        var name: String?
        var points: Int?
    }

    struct HomeModule: Codable, Sendable {
        var key: String?
        var title: String?
        var titleLocal: String?
        var icon: String?
        var route: String?
        var enabled: Bool?
    }

    struct HomeMyOpenIssues: Codable, Sendable {
        var count: Int?
        var items: [Issue]?
    }

    struct HomeNearPulse: Codable, Sendable {
        var statewideTotal: Int?
        var nearTotal: Int?
        var nearOpen: Int?
        var locationLabel: String?
    }

    struct HomeRepresentative: Codable, Sendable {
        var role: String?
        var name: String?
        var party: String?
        var constituency: String?
    }

    struct HrmConsolidatedWorkforceRow: Codable, Sendable {
        var departmentSlug: String
        var departmentName: String
        var ais: [String: Int]
        var aisTotal: Int
        var stateCadreCurated: Bool
        var stateSanctioned: Int
        var stateFilled: Int
    }

    struct IndustrialSite: Codable, Sendable {
        var id: Int
        var name: String
        var districtId: Int?
        var districtLgd: Int?
        var districtName: String?
        var sourceDistrict: String
        var districtCategory: String?
        var industrialAvailableAcres: Double?
        var industrialCostLakhPerAcre: Double?
        var commercialAvailableAcres: Double?
        var commercialCostLakhPerAcre: Double?
        var latitude: Double?
        var longitude: Double?
        var sourceName: String
        var sourceUrl: String
    }

    struct IndustriesOverview: Codable, Sendable {
        var generatedAt: String
        var dataAsOf: String?
        var headline: IndustryHeadline
        var coverage: IndustryEvidenceCoverage
        var stages: [IndustryStageCount]
        var gaps: [IndustryGap]
        var districts: [DistrictIndustry]
        var mous: [InvestmentMou]
        var events: [InvestmentEvent]
        var sources: [IndustrySource]
        var officialAggregates: [IndustryOfficialAggregate]
        var parkRegister: IndustryParkRegister?
        var stateMetrics: [IndustryStateMetric]
    }

    struct IndustryCandidate: Codable, Sendable {
        var id: Int
        var sourceKey: String?
        var sourceName: String?
        var entityType: String  // (one of: mou, event, milestone, constraint)
        var externalRef: String?
        var dedupeKey: String
        var payload: [String: AnyCodableValue]
        var confidence: Double?
        var reviewStatus: String  // (one of: pending, accepted, rejected)
        var reviewNote: String?
        var createdAt: String
    }

    struct IndustryCandidateBatch: Codable, Sendable {
        var items: [IndustryCandidateInput]
    }

    struct IndustryCandidateImportResult: Codable, Sendable {
        var received: Int
        var written: Int
        var reviewStatus: String  // (one of: pending)
    }

    struct IndustryCandidateInput: Codable, Sendable {
        var sourceKey: String
        var entityType: String  // (one of: mou, event, milestone, constraint)
        var externalRef: String?
        var dedupeKey: String
        var payload: [String: AnyCodableValue]
        var confidence: Double?
    }

    struct IndustryCandidateReviewRequest: Codable, Sendable {
        var action: String  // (one of: accept, reject)
        var note: String?
    }

    struct IndustryConstraint: Codable, Sendable {
        var id: Int
        var districtId: Int?
        var districtLgd: Int?
        var districtName: String?
        var mouId: Int?
        var mouTitle: String?
        var category: String
        var severity: String  // (one of: low, medium, high, critical)
        var title: String
        var detail: String?
        var status: String  // (one of: open, monitoring, resolved)
        var owner: String?
        var sourceName: String?
        var sourceUrl: String?
        var raisedOn: String
    }

    struct IndustryConstraintInput: Codable, Sendable {
        var districtLgd: Int?
        var mouId: Int?
        var category: String  // (one of: land, power, water, logistics, skills, approvals, finance, evidence, other)
        var severity: String  // (one of: low, medium, high, critical)
        var title: String
        var detail: String?
        var status: String  // (one of: open, monitoring, resolved)
        var owner: String?
        var sourceKey: String?
        var sourceUrl: String?
        var raisedOn: String?
        var `public`: Bool
    }

    struct IndustryEvidenceCoverage: Codable, Sendable {
        var districts: Int
        var udyamDistricts: Int
        var incomeDistricts: Int
        var employmentDistricts: Int
        var mouStatusNotPublished: Int
        var industrialSites: Int
        var geocodedIndustrialSites: Int
        var pendingCandidates: Int
    }

    struct IndustryGap: Codable, Sendable {
        var key: String
        var severity: String  // (one of: low, medium, high, critical)
        var title: String
        var detail: String
        var action: String
        var count: Int
        var derived: Bool
    }

    struct IndustryHeadline: Codable, Sendable {
        var udyamRegistrations: Int
        var registeredFactories: Int
        var factoryWorkers: Int
        var factoryPersonsEngaged: Int
        var verifiedMous: Int
        var committedInvestmentCrore: Double
        var committedJobs: Int
        var operatingProjects: Int
        var industrialSites: Int
        var industrialAvailableAcres: Double
        var commercialAvailableAcres: Double
        var officialMous: Int?
        var officialCommittedInvestmentCrore: Double?
        var officialJobs: Int?
        var officialPeriodLabel: String?
    }

    struct IndustryMouDistrict: Codable, Sendable {
        var id: Int
        var lgdCode: Int
        var name: String
        var nameLocal: String?
        var committedInvestmentCrore: Double?
        var committedJobs: Int?
    }

    struct IndustryMouParty: Codable, Sendable {
        var name: String
        var role: String
        var isPrimary: Bool
    }

    struct IndustryMutationResult: Codable, Sendable {
        var id: Int
        var key: String?
        var mouId: Int?
        var projectStage: String?  // (one of: status_not_published, awaiting_details, site_identification, approvals, land_allotted, construction, operations, stalled, withdrawn)
    }

    struct IndustryOfficialAggregate: Codable, Sendable {
        var slug: String
        var kind: String  // (one of: commitments, implementation)
        var title: String
        var scopeNote: String?
        var periodLabel: String
        var periodStart: String?
        var asOf: String?
        var eventSlug: String?
        var mouCount: Int?
        var investmentCrore: Double?
        var jobs: Int?
        var jobsBasis: String?
        var baseMouCount: Int?
        var baseInvestmentCrore: Double?
        var baseJobs: Int?
        var namedParties: [String]
        var headline: Bool
        var evidenceNote: String?
        var sourceName: String
        var sourceUrl: String
        var sourcePage: String?
    }

    struct IndustryParkRegister: Codable, Sendable {
        var parks: [IndustryParkRegisterEntry]
        var parkCount: Int
        var sezCount: Int
        var districtCount: Int
        var totalExtentAcres: Double
        var sezAcres: Double
        var sourceName: String
        var sourceUrl: String
        var sourcePage: String?
    }

    struct IndustryParkRegisterEntry: Codable, Sendable {
        var slNo: Int
        var name: String
        var districtLgd: Int?
        var districtName: String?
        var districtNameLocal: String?
        var sourceDistrict: String
        var totalExtentAcres: Double
        var sezAcres: Double?
    }

    struct IndustryReviewResult: Codable, Sendable {
        var id: Int
        var reviewStatus: String  // (one of: accepted, rejected)
    }

    struct IndustrySource: Codable, Sendable {
        var id: Int
        var key: String
        var name: String
        var publisher: String
        var url: String
        var resourceId: String?
        var kind: String  // (one of: official, operator, derived)
        var cadence: String?
        var methodologyNote: String?
        var licenceNote: String?
        var dataAsOf: String?
        var lastSuccessAt: String?
    }

    struct IndustrySourceInput: Codable, Sendable {
        var key: String
        var name: String
        var publisher: String
        var url: String?
        var resourceId: String?
        var kind: String  // (one of: official, operator, derived)
        var cadence: String?
        var methodologyNote: String
        var licenceNote: String?
        var dataAsOf: String?
    }

    struct IndustryStageCount: Codable, Sendable {
        var stage: String  // (one of: status_not_published, awaiting_details, site_identification, approvals, land_allotted, construction, operations, stalled, withdrawn)
        var count: Int
    }

    struct IndustryStateMetric: Codable, Sendable {
        var key: String
        var periodLabel: String
        var value: Double
        var unit: String
        var provisional: Bool
        var observedOn: String?
        var sourceKey: String
        var sourceName: String
        var sourceUrl: String
        var sourceNote: String?
    }

    struct IndustryStructure: Codable, Sendable {
        var noteYear: String
        var retrieved: String
        var pageConvention: String
        var departments: [IndustryStructureDepartment]
    }

    struct IndustryStructureAgency: Codable, Sendable {
        var slug: String
        var name: String
        var abbr: String?
        var kind: String  // (one of: agency, corporation, undertaking, directorate, institute, mission)
        var function: String
        var url: String?
        var pages: String
        var units: [IndustryStructureUnit]?
    }

    struct IndustryStructureDepartment: Codable, Sendable {
        var slug: String
        var name: String
        var abbr: String?
        var function: String
        var url: String?
        var sourceTitle: String
        var sourceUrl: String
        var sourcePage: String
        var agencies: [IndustryStructureAgency]
    }

    struct IndustryStructureUnit: Codable, Sendable {
        var name: String
        var count: Int
        var pages: String
    }

    struct InvestmentEvent: Codable, Sendable {
        var id: Int
        var slug: String
        var name: String
        var occurredOn: String?
        var venue: String?
        var description: String?
        var captureStatus: String  // (one of: planned, capture_open, concluded, cancelled)
        var verificationState: String  // (one of: candidate, verified, rejected)
        var sourceName: String?
        var sourceUrl: String?
        var mouCount: Int?
        var investmentCrore: Double?
        var committedJobs: Int?
        var reportedSummary: InvestmentEventReportedSummary?
        var breakdowns: [InvestmentEventBreakdown]
    }

    struct InvestmentEventBreakdown: Codable, Sendable {
        var id: Int
        var scope: String  // (one of: event, first_100_days, implementation)
        var dimension: String  // (one of: sector, district, geography, investor_profile, project_status)
        var category: String
        var districtLgd: Int?
        var districtName: String?
        var projectCount: Int?
        var committedInvestmentCrore: Double?
        var projectedJobs: Int?
        var evidenceNote: String?
        var sourceUrl: String?
        var sourcePage: String?
    }

    struct InvestmentEventInput: Codable, Sendable {
        var slug: String
        var name: String
        var occurredOn: String?
        var venue: String?
        var description: String?
        var captureStatus: String  // (one of: planned, capture_open, concluded, cancelled)
        var verificationState: String  // (one of: candidate, verified, rejected)
        var sourceKey: String?
        var sourceUrl: String?
        var `public`: Bool
    }

    struct InvestmentEventReportedSummary: Codable, Sendable {
        var companyMouCount: Int
        var institutionalPactCount: Int
        var projectCount: Int?
        var committedInvestmentCrore: Double
        var projectedJobs: Int
        var first100DaysInvestmentCrore: Double?
        var first100DaysProjectedJobs: Int?
        var sectorCount: Int?
        var districtCount: Int?
        var individualRegisterStatus: String  // (one of: not_published, partial, complete)
        var evidenceNote: String?
        var statusAsOf: String?
        var sourceName: String?
        var sourceUrl: String?
        var institutionalPartners: [String]
        var sourcePage: String?
    }

    struct InvestmentMilestoneInput: Codable, Sendable {
        var stage: String  // (one of: status_not_published, awaiting_details, site_identification, approvals, land_allotted, construction, operations, stalled, withdrawn)
        var milestoneStatus: String  // (one of: planned, completed, delayed, blocked)
        var milestoneOn: String?
        var note: String
        var sourceKey: String?
        var sourceUrl: String?
    }

    struct InvestmentMou: Codable, Sendable {
        var id: Int
        var externalRef: String?
        var title: String
        var sector: String?
        var eventId: Int?
        var eventSlug: String?
        var eventName: String?
        var signedOn: String?
        var agreementStatus: String  // (one of: announced, signed, amended, expired, withdrawn)
        var projectStage: String  // (one of: status_not_published, awaiting_details, site_identification, approvals, land_allotted, construction, operations, stalled, withdrawn)
        var verificationState: String  // (one of: candidate, verified, rejected)
        var committedInvestmentCrore: Double?
        var committedJobs: Int?
        var parties: [IndustryMouParty]
        var districts: [IndustryMouDistrict]
        var sourceName: String?
        var sourceUrl: String?
        var evidenceNote: String?
        var statusAsOf: String?
        var lastMilestone: String?
        var lastMilestoneOn: String?
        var implementationStatusGap: Bool
    }

    struct Issue: Codable, Sendable {
        var id: Int?
        var title: String?
        var description: String?
        var category: String?
        var categorySlug: String?
        var categoryName: String?
        var severity: String?
        var displayStatus: String?
        var reportStatus: String?
        var fixStatus: String?
        var districtId: Int?
        var districtName: String?
        var acId: Int?
        var acName: String?
        var wardId: Int?
        var wardName: String?
        var wardNameLocal: String?
        var wardZone: String?
        var wardBodyName: String?
        var wardBodyNameLocal: String?
        var wardBodyKind: String?
        var latitude: Double?
        var longitude: Double?
        var photoUrl: String?
        var isPublic: Bool?
        var visibilityLocked: Bool?
        var confirmCount: Int?
        var disputeCount: Int?
        var createdAt: String?
        var policeStatus: String?
        var policeStatusAt: String?
        var policeAcknowledgedAt: String?
        var policeResolvedAt: String?
        var policeFirRef: String?
        var policeActedBy: String?
    }

    struct IssueDetail: Codable, Sendable {
        var id: Int?
        var title: String?
        var description: String?
        var category: String?
        var categorySlug: String?
        var categoryName: String?
        var severity: String?
        var displayStatus: String?
        var reportStatus: String?
        var fixStatus: String?
        var districtId: Int?
        var districtName: String?
        var acId: Int?
        var acName: String?
        var wardId: Int?
        var wardName: String?
        var wardNameLocal: String?
        var wardZone: String?
        var wardBodyName: String?
        var wardBodyNameLocal: String?
        var wardBodyKind: String?
        var latitude: Double?
        var longitude: Double?
        var photoUrl: String?
        var isPublic: Bool?
        var visibilityLocked: Bool?
        var confirmCount: Int?
        var disputeCount: Int?
        var createdAt: String?
        var policeStatus: String?
        var policeStatusAt: String?
        var policeAcknowledgedAt: String?
        var policeResolvedAt: String?
        var policeFirRef: String?
        var policeActedBy: String?
        var departmentSlug: String?
        var departmentName: String?
        var duplicateOfId: Int?
        var needsDetails: Bool?
        var photoHidden: Bool?
        var indexable: Bool?
        var followerCount: Int?
        var mlaName: String?
        var mpName: String?
        var attributes: [String: AnyCodableValue]?
        var routedTo: [String: AnyCodableValue]?
    }

    struct IssuePoint: Codable, Sendable {
        var id: Int?
        var title: String?
        var categorySlug: String?
        var categoryName: String?
        var categoryIcon: String?
        var status: String?
        var severity: String?
        var districtName: String?
        var photoUrl: String?
        var latitude: Double?
        var longitude: Double?
        var acId: Int?
        var acName: String?
        var approximate: Bool?
    }

    struct IssueSummary: Codable, Sendable {
        var total: Int?
        var unverified: Int?
        var verified: Int?
        var fixPending: Int?
        var resolved: Int?
        var disputed: Int?
        var byCategory: [[String: AnyCodableValue]]?
    }

    struct JJMCumulative: Codable, Sendable {
        var centralReleaseCr: Double
        var expTotalCr: Double
    }

    struct JJMDistrict: Codable, Sendable {
        var lgdCode: Int
        var name: String
        var sourceName: String
        var sourceCode: String
        var households: Int
        var withTap: Int
        var withTapAtStart: Int
        var villages: Int
        var villagesFull: Int
        var villagesCertified: Int
        var reportedFull: Bool
        var certified: Bool
        var spend: [JJMSpend]
    }

    struct JJMDistricts: Codable, Sendable {
        var source: JJMSource
        var state: JJMState
        var cumulative: JJMCumulative
        var years: [JJMYear]
        var districts: [JJMDistrict]
    }

    struct JJMSource: Codable, Sendable {
        var coverage: String
        var coverageReport: String
        var districtSpend: String
        var stateFinance: String
        var cag: String
    }

    struct JJMSpend: Codable, Sendable {
        var fy: String
        var schemes: Int
        var centralLakh: Double
        var stateLakh: Double
    }

    struct JJMState: Codable, Sendable {
        var households: Int
        var withTap: Int
        var withTapAtStart: Int
        var householdsApr2019: Int
        var householdsApr2020: Int
        var districtsFull: Int
        var districtsCertified: Int
        var villages: Int
        var villagesFull: Int
        var villagesCertified: Int
    }

    struct JJMYear: Codable, Sendable {
        var fy: String
        var openingCr: Double
        var allocationCr: Double
        var centralReleaseCr: Double
        var stateReleaseCr: Double?
        var expCentralCr: Double
        var expStateCr: Double
        var expTotalCr: Double
        var interestCr: Double
        var otherDepositsCr: Double
        var closingCr: Double
        var schemeSpendLakh: Double
        var schemes: Int
    }

    struct LiveContact: Codable, Sendable {
        var name: String
        var designation: String
        var phone: String?
        var email: String?
        var key: String
        var office: String?
        var sourceUrl: String?
    }

    struct LiveContacts: Codable, Sendable {
        var sourceName: String
        var sourceUrl: String
        var fetchedAt: String?
        var stale: Bool
        var contacts: [LiveContact]
    }

    struct LocationResult: Codable, Sendable {
        var districtId: Int?
        var districtName: String?
        var talukId: Int?
        var talukName: String?
        var villageId: Int?
        var villageName: String?
        var assemblyConstituencyId: Int?
        var assemblyConstituencyName: String?
        var wardId: Int?
        var wardName: String?
        var wardZone: String?
        var localBodyId: Int?
        var localBodyName: String?
        var localBodyKind: String?
    }

    struct LoginRequest: Codable, Sendable {
        var email: String
        var password: String
    }

    struct MapCluster: Codable, Sendable {
        var latitude: Double?
        var longitude: Double?
        var count: Int?
    }

    struct MapResponse: Codable, Sendable {
        var clustered: Bool?
        var points: [IssuePoint]?
        var clusters: [MapCluster]?
    }

    struct MineralAssetDetail: Codable, Sendable {
        var id: Int
        var name: String
        var nameLocal: String?
        var kind: String  // (one of: quarry, lease, dmf_work)
        var mineral: String?  // (one of: river_sand, rough_stone, gravel, limestone, granite, other)
        var status: String  // (one of: active, expired, suspended)
        var lesseeMasked: String?
        var validFrom: String?
        var validTo: String?
        var districtId: Int?
        var districtName: String?
        var talukId: Int?
        var talukName: String?
        var latitude: Double?
        var longitude: Double?
        var openIssues: Int
        var resolvedIssues: Int
        var ownerDepartmentSlug: String
        var ownerDepartmentName: String
        var asOf: String?
        var leaseExpired: Bool?
        var relatedDepartments: [AssetDepartmentRelation]
        var statusHistory: [MineralAssetStatusChange]?
    }

    struct MineralAssetStatusChange: Codable, Sendable {
        var oldStatus: String  // (one of: active, expired, suspended)
        var newStatus: String  // (one of: active, expired, suspended)
        var reason: String?
        var changedAt: String
    }

    struct NearPulse: Codable, Sendable {
        var total: Int?
        var nearCount: Int?
        var locationLabel: String?
    }

    struct Notification: Codable, Sendable {
        var id: Int?
        var type: String?
        var title: String?
        var body: String?
        var titleTa: String?
        var bodyTa: String?
        var actorName: String?
        var issueId: Int?
        var entityType: String?
        var entityId: Int?
        var read: Bool?
        var readAt: String?
        var createdAt: String?
    }

    struct PageCount: Codable, Sendable {
        var path: String
        var views: Int
        var visitors: Int
        var entries: Int
        var tamil: Int
    }

    struct PageDay: Codable, Sendable {
        var day: String
        var views: Int
        var visitors: Int
        var signedIn: Int?
    }

    struct PageReport: Codable, Sendable {
        var days: Int
        var since: String
        var views: Int
        var tamil: Int
        var weekUnique: Int
        var monthUnique: Int
        var daily: [PageDay]
        var sections: [PageCount]
        var pages: [PageCount]
        var sources: [VisitCount]
        var devices: [VisitCount]
    }

    struct PageView: Codable, Sendable {
        var path: String
        var tamil: Bool?
        var entry: Bool?
    }

    struct Petition: Codable, Sendable {
        var id: Int
        var title: String
        var body: String
        var departmentSlug: String?
        var departmentName: String?
        var departmentNameLocal: String?
        var statewide: Bool
        var districtId: Int?
        var districtName: String?
        var districtNameLocal: String?
        var districts: [PetitionDistrict]?
        var area: String?
        var topic: String?
        var topicName: String?
        var topicNameLocal: String?
        var authorFirstName: String
        var authorDistrict: String?
        var authorDistrictLocal: String?
        var authorName: String
        var signatureCount: Int
        var signed: Bool
        var mine: Bool
        var displayStatus: String  // (one of: gathering, response_requested, replied, accepted, implemented, declined, hidden, merged)
        var nextMilestone: Int?
        var goal: PetitionGoal?
        var milestoneAt: String?
        var officialMarks: [PetitionOfficialMark]?
        var response: String?
        var responderName: String?
        var responseSource: String?  // (one of: official, recorded)
        var responseUrl: String?
        var respondedAt: String?
        var hiddenReason: String?  // (one of: vague, place_problem, personal_request, moderation, review)
        var reviewReasons: [String]?
        var mergedIntoId: Int?
        var movedIssueId: Int?
        var indexable: Bool
        var createdAt: String
        var updatedAt: String
        var openFlags: Int?
        var proposedLinks: Int?
    }

    struct PetitionCheckRequest: Codable, Sendable {
        var title: String
        var body: String
        var statewide: Bool
        var districtId: Int?
        var area: String?
    }

    struct PetitionCheckResult: Codable, Sendable {
        var problems: [PetitionProblem]
        var warnings: [String]
        var similar: [SimilarPetition]
    }

    struct PetitionContext: Codable, Sendable {
        var decides: [PetitionDecider]
        var panels: [PetitionContextPanel]
        var petitions: [SimilarPetition]
        var reports: [PetitionContextReport]
        var links: [PetitionContextLink]
    }

    struct PetitionContextColumn: Codable, Sendable {
        var label: String
        var labelLocal: String
        var numeric: Bool?
    }

    struct PetitionContextLink: Codable, Sendable {
        var id: Int
        var kind: String  // (one of: hospital, police_station, local_body, scheme, commitment, policy_table, source)
        var relation: String  // (one of: serves_area, related_programme, official_statement)
        var title: String
        var titleLocal: String?
        var place: String?
        var placeLocal: String?
        var status: String?
        var target: String?
        var page: String?
        var url: String
        var sourceUrl: String
        var sourceTitle: String?
        var asOf: String?
    }

    struct PetitionContextPanel: Codable, Sendable {
        var topic: String
        var title: String
        var titleLocal: String?
        var asOf: String
        var sourceUrl: String
        var sourceName: String
        var link: String?
        var columns: [PetitionContextColumn]
        var rows: [[String]]
        var rowsLocal: [[String]]
        var truncated: Bool?
    }

    struct PetitionContextReport: Codable, Sendable {
        var id: Int
        var title: String
        var status: String
    }

    struct PetitionCreateRequest: Codable, Sendable {
        var title: String
        var body: String
        var statewide: Bool
        var districtId: Int?
        var area: String?
        var departmentSlug: String?
    }

    struct PetitionDecider: Codable, Sendable {
        var role: String  // (one of: department, minister, collector, mlas)
        var name: String
        var nameLocal: String?
        var office: String?
        var place: String?
        var placeLocal: String?
        var count: Int?
        var link: String
        var sourceUrl: String
        var asOf: String?
    }

    struct PetitionDistrict: Codable, Sendable {
        var id: Int
        var name: String
        var nameLocal: String?
    }

    struct PetitionGoal: Codable, Sendable {
        var target: Int
        var remaining: Int
    }

    struct PetitionLink: Codable, Sendable {
        var id: Int
        var petitionId: Int
        var targetType: String  // (one of: hospital, police_station, local_body, scheme, commitment, policy_table, source)
        var targetId: String
        var relation: String  // (one of: serves_area, related_programme, official_statement)
        var sourceUrl: String
        var sourceTitle: String
        var sourceDate: String?
        var sourcePage: String?
        var status: String  // (one of: proposed, approved, rejected)
        var origin: String  // (one of: rule, review, admin)
        var ruleVersion: String?
        var note: String?
        var label: String
        var problem: String?
        var reviewedAt: String?
        var createdAt: String
    }

    struct PetitionLinkInput: Codable, Sendable {
        var targetType: String  // (one of: hospital, police_station, local_body, scheme, commitment, policy_table, source)
        var targetId: String?
        var relation: String  // (one of: serves_area, related_programme, official_statement)
        var sourceUrl: String
        var sourceTitle: String?
        var sourceDate: String?
        var sourcePage: String?
        var note: String?
        var origin: String?  // (one of: admin, review)
    }

    struct PetitionLinkList: Codable, Sendable {
        var items: [PetitionLink]
    }

    struct PetitionLinkReview: Codable, Sendable {
        var status: String  // (one of: approved, rejected)
    }

    struct PetitionMergeRequest: Codable, Sendable {
        var intoId: Int
    }

    struct PetitionMoveRequest: Codable, Sendable {
        var categorySlug: String
        var districtId: Int?
        var locationText: String?
        var title: String?
    }

    struct PetitionMoveResult: Codable, Sendable {
        var petitionId: Int
        var issueId: Int
    }

    struct PetitionOfficialMark: Codable, Sendable {
        var signatures: Int
        var reached: Bool
    }

    struct PetitionPage: Codable, Sendable {
        var items: [Petition]
        var total: Int
        var page: Int
        var pageSize: Int
        var summary: PetitionSummary
        var held: Int?
        var linksToReview: Int?
    }

    struct PetitionPlaceUpdate: Codable, Sendable {
        var departmentSlug: String?
        var districtId: Int?
        var statewide: Bool?
        var districtIds: [Int]?
        var area: String?
        var topic: String?
    }

    struct PetitionProblem: Codable, Sendable {
        var code: String  // (one of: title_short, title_long, body_short, body_long, body_repeats_title, place_required, contact_details, all_caps, repeated_chars, repeated_words, mostly_symbols, too_many_links, duplicate)
        var field: String  // (one of: title, body, area, place)
        var petitionId: Int?
    }

    struct PetitionQualityError: Codable, Sendable {
        var error: String
        var code: String  // (one of: petition_quality)
        var problems: [PetitionProblem]
    }

    struct PetitionQuotaError: Codable, Sendable {
        var error: String
        var code: String  // (one of: petition_quota)
        var retryAfterSeconds: Int
    }

    struct PetitionReplyRequest: Codable, Sendable {
        var outcome: String  // (one of: replied, accepted, implemented, declined)
        var response: String
        var sourceUrl: String?
    }

    struct PetitionSignResult: Codable, Sendable {
        var id: Int
        var signatureCount: Int
        var signed: Bool
        var displayStatus: String  // (one of: gathering, response_requested, replied, accepted, implemented, declined, hidden, merged)
        var nextMilestone: Int?
        var goal: PetitionGoal?
        var milestoneReached: Bool
    }

    struct PetitionSummary: Codable, Sendable {
        var petitions: Int
        var signatures: Int
        var responseRequested: Int
        var replied: Int
        var answered: Int?
        var reachedGoal: Int?
        var districts: Int?
    }

    struct PetitionTopic: Codable, Sendable {
        var slug: String
        var name: String
        var nameLocal: String
    }

    struct PetitionTopicList: Codable, Sendable {
        var items: [PetitionTopic]
    }

    struct PetitionVisibilityRequest: Codable, Sendable {
        var visibility: String  // (one of: published, hidden)
        var reason: String?  // (one of: vague, place_problem, personal_request, moderation)
    }

    struct PetitionX: Codable, Sendable {
        var eligible: Bool
        var draft: XDraft?
        var recipients: [XRecipient]
        var missing: [XRecipient]
    }

    struct PoliceAssignment: Codable, Sendable {
        var id: Int?
        var userId: String?
        var userName: String?
        var userEmail: String?
        var scope: String?  // (one of: station, unit, wing, state)
        var stationId: Int?
        var stationName: String?
        var unitId: Int?
        var unitName: String?
        var wingSlug: String?
        var rankLabel: String?
        var displayLabel: String?
        var active: Bool?
        var createdAt: String?
        var revokedAt: String?
    }

    struct PoliceBreakdownRow: Codable, Sendable {
        var slug: String?
        var name: String?
        var total: Int?
        var resolved: Int?
        var resolvedRate: Double?
    }

    struct PoliceHierarchy: Codable, Sendable {
        var levels: [PoliceHierarchyLevel]
        var divisions: [PoliceHierarchyDivision]
        var postCount: Int
        var vacantCount: Int
        var stationCount: Int
        var unitId: Int
        var asOf: String
    }

    struct PoliceHierarchyDivision: Codable, Sendable {
        var name: String
        var special: Bool?
        var officers: [PoliceHierarchyPost]
        var stations: [PoliceHierarchyStation]
    }

    struct PoliceHierarchyLevel: Codable, Sendable {
        var post: String
        var rankAbbr: String?
        var posts: [PoliceHierarchyPost]
    }

    struct PoliceHierarchyPost: Codable, Sendable {
        var post: String
        var rankAbbr: String?
        var place: String?
        var name: String?
        var vacant: Bool?
    }

    struct PoliceHierarchyStation: Codable, Sendable {
        var name: String
        var stationId: Int?
        var officer: String?
        var vacant: Bool?
    }

    struct PoliceInsights: Codable, Sendable {
        var total: Int?
        var byStatus: [String: AnyCodableValue]?
        var `open`: Int?
        var resolvedRate: Double?
        var avgResponseMinutes: Double?
        var avgResolutionHours: Double?
        var byCategory: [[String: AnyCodableValue]]?
        var bySeverity: [String: Int]?
        var byWing: [PoliceBreakdownRow]?
        var byDistrict: [PoliceBreakdownRow]?
    }

    struct PoliceOrgFact: Codable, Sendable {
        var label: String
        var value: AnyCodableValue
        var page: String
    }

    struct PoliceOrgHead: Codable, Sendable {
        var name: String
        var designation: String
        var rankAbbr: String?
        var unitId: Int
        var asOf: String
        var source: String
        var sourceLabel: String?
        var curated: Bool?
        var note: String?
        var dateNotPublished: Bool?
    }

    struct PoliceOrgOfficer: Codable, Sendable {
        var name: String
        var vacant: Bool?
        var designation: String
        var unitId: Int
        var asOf: String
    }

    struct PoliceOrgReference: Codable, Sendable {
        var label: String
        var url: String
    }

    struct PoliceOrgSubDivision: Codable, Sendable {
        var name: String
        var rankAbbr: String?
        var officer: String?
        var vacant: Bool?
        var stationCount: Int
    }

    struct PoliceOrgUnit: Codable, Sendable {
        var id: Int
        var slug: String
        var name: String
        var nameTa: String?
        var kind: String  // (one of: state_hq, wing, sub_wing, zone, range, district, commissionerate, cp_district, railway_district, battalion, unit)
        var parent: String?
        var headRank: String?
        var headTitle: String?
        var abbr: String?
        var group: String?
        var summary: String?
        var facts: [PoliceOrgFact]
        var sourcePage: String
        var noteYear: String
        var sort: Int
        var districtId: Int?
        var districtName: String?
        var childCount: Int
        var stationCount: Int
        var officeCount: Int
        var officerCount: Int
        var officeId: Int?
        var head: PoliceOrgHead?
        var headVacant: Bool?
        var subDivisions: [PoliceOrgSubDivision]?
    }

    struct PoliceResponsiveness: Codable, Sendable {
        var total: Int?
        var resolved: Int?
        var resolvedRate: Double?
        var avgResponseMinutes: Double?
        var avgResolutionHours: Double?
        var byDistrict: [PoliceResponsivenessDistrict]?
    }

    struct PoliceResponsivenessDistrict: Codable, Sendable {
        var districtId: Int?
        var districtName: String?
        var total: Int?
        var resolved: Int?
        var resolvedRate: Double?
        var avgResponseMinutes: Double?
    }

    struct PoliceStructure: Codable, Sendable {
        var source: PoliceStructureSource
        var strength: [[String: AnyCodableValue]]
        var strengthTotal: Int
        var strengthPage: String
        var stations: [[String: AnyCodableValue]]
        var stationsTotal: Int
        var stationsTotalNote: String
        var stationsMapped: Int
        var counts: [String: Int]
        var groups: [[String: AnyCodableValue]]
        var nodes: [PoliceOrgUnit]
    }

    struct PoliceStructureNode: Codable, Sendable {
        var id: Int
        var slug: String
        var name: String
        var nameTa: String?
        var kind: String  // (one of: state_hq, wing, sub_wing, zone, range, district, commissionerate, cp_district, railway_district, battalion, unit)
        var parent: String?
        var headRank: String?
        var headTitle: String?
        var abbr: String?
        var group: String?
        var summary: String?
        var facts: [PoliceOrgFact]
        var sourcePage: String
        var noteYear: String
        var sort: Int
        var districtId: Int?
        var districtName: String?
        var childCount: Int
        var stationCount: Int
        var officeCount: Int
        var officerCount: Int
        var officeId: Int?
        var head: PoliceOrgHead?
        var headVacant: Bool?
        var subDivisions: [PoliceOrgSubDivision]?
        var chain: [PoliceOrgUnit]
        var children: [PoliceOrgUnit]
        var officers: [PoliceOrgOfficer]?
        var hierarchy: PoliceHierarchy?
        var references: [PoliceOrgReference]?
        var postsReference: PoliceOrgReference?
        var posts: [[String: AnyCodableValue]]
        var offices: [[String: AnyCodableValue]]
        var source: PoliceStructureSource
    }

    struct PoliceStructureSource: Codable, Sendable {
        var url: String
        var title: String
        var noteYear: String
        var dataTo: String
        var retrieved: String
        var pageConvention: String
        var liveSource: String
    }

    struct PolicyNoteQueue: Codable, Sendable {
        var items: [PolicyNoteTable]
        var counts: [String: Int]
    }

    struct PolicyNoteReview: Codable, Sendable {
        var note: String?
        var checked: Bool?
    }

    struct PolicyNoteTable: Codable, Sendable {
        var id: Int
        var departmentSlug: String
        var noteUrl: String
        var noteYear: String
        var pdfPage: Int
        var pdfPageEnd: Int
        var printedPage: String
        var title: String
        var titleIsDescriptive: Bool
        var unit: String
        var period: String
        var scope: String
        var columns: [String]
        var rows: [[String]]
        var notes: String
        var sourceText: String
        var checks: String
        var status: String  // (one of: pending, approved, rejected)
        var reviewNote: String
        var reviewedBy: String
        var reviewedAt: String?
        var createdAt: String
        var resubmitted: Bool
    }

    struct ProductFeedbackAdminItem: Codable, Sendable {
        var id: Int
        var referenceCode: String
        var category: String  // (one of: bug, suggestion, content_correction, accessibility, other)
        var rating: Int
        var message: String
        var pagePath: String
        var locale: String  // (one of: en, ta)
        var allowContact: Bool
        var status: String  // (one of: new, reviewing, planned, resolved, closed)
        var priority: String  // (one of: low, normal, high)
        var adminResponse: String
        var adminNote: String
        var userId: String?
        var userDisplayName: String?
        var userEmail: String?
        var reviewedBy: String?
        var reviewerName: String?
        var reviewedAt: String?
        var createdAt: String
        var updatedAt: String
    }

    struct ProductFeedbackAdminPage: Codable, Sendable {
        var items: [ProductFeedbackAdminItem]
        var total: Int
        var limit: Int
        var offset: Int
    }

    struct ProductFeedbackCreateRequest: Codable, Sendable {
        var category: String  // (one of: bug, suggestion, content_correction, accessibility, other)
        var rating: Int
        var message: String
        var pagePath: String
        var locale: String  // (one of: en, ta)
        var allowContact: Bool?
        var idempotencyKey: String
        var website: String?
    }

    struct ProductFeedbackItem: Codable, Sendable {
        var id: Int
        var referenceCode: String
        var category: String  // (one of: bug, suggestion, content_correction, accessibility, other)
        var rating: Int
        var message: String
        var pagePath: String
        var locale: String  // (one of: en, ta)
        var status: String  // (one of: new, reviewing, planned, resolved, closed)
        var priority: String  // (one of: low, normal, high)
        var adminResponse: String?
        var createdAt: String
        var updatedAt: String
    }

    struct ProductFeedbackReceipt: Codable, Sendable {
        var id: Int
        var referenceCode: String
        var status: String  // (one of: new, reviewing, planned, resolved, closed)
        var createdAt: String
        var signedIn: Bool
    }

    struct ProductFeedbackSummary: Codable, Sendable {
        var total: Int
        var new: Int
        var reviewing: Int
        var planned: Int
        var resolved: Int
        var closed: Int
        var lastSevenDays: Int
        var averageRating: Double
    }

    struct ProductFeedbackUpdateRequest: Codable, Sendable {
        var status: String?  // (one of: new, reviewing, planned, resolved, closed)
        var priority: String?  // (one of: low, normal, high)
        var adminResponse: String?
        var adminNote: String?
    }

    struct PublishedPolicyNoteTable: Codable, Sendable {
        var id: Int
        var noteUrl: String
        var noteYear: String
        var pdfPage: Int
        var pdfPageEnd: Int
        var printedPage: String
        var title: String
        var titleIsDescriptive: Bool
        var unit: String
        var period: String
        var scope: String
        var columns: [String]
        var rows: [[String]]
        var notes: String
        var reviewedAt: String
    }

    struct RefreshRequest: Codable, Sendable {
        var refreshToken: String?
    }

    struct RegisterRequest: Codable, Sendable {
        var email: String
        var password: String
        var displayName: String?
    }

    struct Reputation: Codable, Sendable {
        var points: Int?
        var level: Int?
        var levelName: String?
        var nextLevelPoints: Int?
        var reportsResolved: Int?
        var currentStreak: Int?
        var longestStreak: Int?
        var badges: [[String: AnyCodableValue]]?
    }

    struct ResolveLocationRequest: Codable, Sendable {
        var lat: Double
        var lon: Double
    }

    struct SchemeDistricts: Codable, Sendable {
        var scheme: String  // (one of: jjm, wdc-pmksy)
        var asOf: String
        var departmentSlugs: [String]
        var jjm: JJMDistricts?
        var wdc: WDCDistricts?
    }

    struct SimilarPetition: Codable, Sendable {
        var id: Int
        var title: String
        var signatureCount: Int
        var districtName: String
        var districtNameLocal: String?
        var statewide: Bool
        var districtCount: Int?
    }

    struct SourceDocument: Codable, Sendable {
        var key: String
        var title: String
        var kind: String  // (one of: budget, demand-book, works-book, budget-publication, appropriation-accounts, finance-accounts, monthly-accounts, audit-report, policy-note, state-finances)
        var publisher: String  // (one of: finance-dept, cag, department, rbi)
        var year: String
        var url: String
        var use: String  // (one of: state-position, allocations, works, audited, central-funds, monthly, audit-findings, policy-note-tables, state-comparison, reference)
        var figures: Bool
        var departmentSlugs: [String]
    }

    struct StateFinances: Codable, Sendable {
        var edition: String
        var title: String
        var publisher: String
        var released: String
        var indexUrl: String
        var years: [StateFinancesYear]
        var indicators: [StateFinancesIndicator]
        var states: [StateFinancesRow]
        var allStates: StateFinancesAll
        var documents: [StateFinancesDocument]
        var checks: [StateFinancesCheck]
        var gsdpMaxGapPercent: Double
    }

    struct StateFinancesAll: Codable, Sendable {
        var name: String
        var denominator: String
        var raw: StateFinancesRaw
        var values: StateFinancesValues
        var approx: StateFinancesApprox
    }

    struct StateFinancesApprox: Codable, Sendable {
        var gfdGsdp: [Bool]
        var rdGsdp: [Bool]
    }

    struct StateFinancesCheck: Codable, Sendable {
        var name: String
        var printed: Double
        var computed: Double
        var tolerance: Double
    }

    struct StateFinancesDocument: Codable, Sendable {
        var statement: String
        var id: String
        var title: String
        var url: String
        var sha256: String
        var bytes: Int
    }

    struct StateFinancesIndicator: Codable, Sendable {
        var key: String  // (one of: gfdGsdp, rdGsdp, liabGsdp, interestRr, committedRe)
        var label: String
        var unit: String  // (one of: pct_gsdp, pct_revenue_receipts, pct_revenue_expenditure)
        var derived: Bool
        var sources: [StateFinancesSource]
    }

    struct StateFinancesRaw: Codable, Sendable {
        var revenueReceipts: [Double]
        var revenueExpenditure: [Double]
        var revenueDeficit: [Double]
        var grossFiscalDeficit: [Double]
        var interestPayments: [Double]
        var outstandingLiabilities: [Double]
        var impliedGsdp: [Double]
    }

    struct StateFinancesRow: Codable, Sendable {
        var code: String
        var name: String
        var kind: String  // (one of: state, ut)
        var raw: StateFinancesRaw
        var values: StateFinancesValues
        var approx: StateFinancesApprox
    }

    struct StateFinancesSource: Codable, Sendable {
        var statement: String
        var title: String
        var url: String
    }

    struct StateFinancesValues: Codable, Sendable {
        var gfdGsdp: [Double]
        var rdGsdp: [Double]
        var liabGsdp: [Double]
        var interestRr: [Double]
        var committedRe: [Double]
    }

    struct StateFinancesYear: Codable, Sendable {
        var key: String
        var stage: String  // (one of: accounts, revised, budget)
        var label: String
    }

    struct UpdateProfileRequest: Codable, Sendable {
        var phone: String?
        var address: String?
        var districtId: Int?
        var talukId: Int?
        var villageId: Int?
        var assemblyConstituencyId: Int?
    }

    struct User: Codable, Sendable {
        var id: String?
        var email: String?
        var displayName: String?
        var avatarUrl: String?
        var roles: [String]?
        var authProvider: String?  // (one of: local, google, apple)
        var districtId: Int?
        var talukId: Int?
        var villageId: Int?
        var assemblyConstituencyId: Int?
    }

    struct UserProfile: Codable, Sendable {
        var id: String?
        var email: String?
        var displayName: String?
        var avatarUrl: String?
        var roles: [String]?
        var authProvider: String?  // (one of: local, google, apple)
        var districtId: Int?
        var talukId: Int?
        var villageId: Int?
        var assemblyConstituencyId: Int?
        var phone: String?
        var address: String?
        var districtName: String?
        var talukName: String?
        var villageName: String?
        var assemblyConstituencyName: String?
        var acNumber: Int?
    }

    struct VisitCount: Codable, Sendable {
        var name: String
        var visits: Int
    }

    struct VisitRequest: Codable, Sendable {
        var seen: String?  // (one of: never, week, month, older)
        var weekFirst: Bool?
        var monthFirst: Bool?
        var source: String?  // (one of: search, ai, social, other, direct)
        var signedIn: Bool?
    }

    struct VisitWeek: Codable, Sendable {
        var weekStart: String
        var visitors: Int
        var unique: Int
        var visits: Int
        var new: Int
        var returnedWithinWeek: Int
        var returnedWithinMonth: Int
        var returnedLater: Int
    }

    struct VoteRequest: Codable, Sendable {
        var vote: String  // (one of: confirm, dispute)
    }

    struct WaterAssetDetail: Codable, Sendable {
        var id: Int
        var name: String
        var nameLocal: String?
        var type: String
        var basinName: String?
        var custodian: String?
        var capacityMcft: Double?
        var areaHa: Double?
        var districtId: Int?
        var districtName: String?
        var talukId: Int?
        var talukName: String?
        var latitude: Double?
        var longitude: Double?
        var currentStorageMcft: Double?
        var storagePercent: Double?
        var storageUpdatedAt: String?
        var openIssues: Int
        var resolvedIssues: Int
        var encroachmentReports: Int
        var avgRating: Double?
        var ownerDepartmentSlug: String
        var ownerDepartmentName: String
        var relatedDepartments: [AssetDepartmentRelation]
    }

    struct WDCDistrict: Codable, Sendable {
        var lgdCode: Int
        var name: String
        var sourceName: String
        var projects: Int
        var areaHa: Double
        var costLakh: Double
        var centralLakh: Double
        var stateLakh: Double
        var expenditureRs: Int
        var expenditureByLevel: WDCLevels
        var personDays: Int
        var farmers: Int
        var farmersWomen: Int
        var projectList: [WDCProject]
        var outputs: [WDCOutput]
    }

    struct WDCDistricts: Codable, Sendable {
        var source: WDCSource
        var state: WDCState
        var years: [WDCYear]
        var goiReleases: [WDCRelease]
        var districts: [WDCDistrict]
    }

    struct WDCLevels: Codable, Sendable {
        var district: Int
        var block: Int
        var gram: Int
        var village: Int
    }

    struct WDCOutput: Codable, Sendable {
        var code: String
        var label: String
        var unit: String
        var target: Double
        var achieved: Double
    }

    struct WDCProject: Codable, Sendable {
        var name: String
        var fy: String
        var sanctioned: String
        var areaHa: Double
        var costLakh: Double
        var centralLakh: Double
        var stateLakh: Double
    }

    struct WDCRelease: Codable, Sendable {
        var fy: String
        var sanctionNo: String
        var date: String
        var amountRs: Int
    }

    struct WDCReport: Codable, Sendable {
        var id: String
        var title: String
        var url: String
    }

    struct WDCSource: Codable, Sendable {
        var portal: String
        var reports: [WDCReport]
    }

    struct WDCState: Codable, Sendable {
        var projects: Int
        var areaHa: Double
        var costLakh: Double
        var centralLakh: Double
        var stateLakh: Double
        var expenditureRs: Int
        var stateLevelExpenditureRs: Int
        var personDays: Int
        var farmers: Int
        var farmersWomen: Int
        var outputs: [WDCOutput]
    }

    struct WDCYear: Codable, Sendable {
        var fy: String
        var goiReleaseRs: Int
        var centralToSlnaRs: Int
        var stateToSlnaRs: Int
        var expenditureLakh: Double?
    }

    struct WebPushRequest: Codable, Sendable {
        var subscription: [String: AnyCodableValue]
        var locale: String?  // (one of: en, ta)
    }

    struct WorkAmounts: Codable, Sendable {
        var estimate: Double?
        var spentTo2025: Double?
        var re2025: Double?
        var ibe2026: Double?
        var rbe2026: Double?
        var values: [String: Double?]?
    }

    struct WorksBooksPage: Codable, Sendable {
        var fiscalYear: String
        var books: [WorksBookSummary]
        var differences: [WorksHeadDifference]
        var districts: [WorksDistrictCount]
        var total: Int
        var offset: Int
        var limit: Int
        var items: [BudgetWorkLine]
        var columns: [BudgetFigureColumn]?
    }

    struct WorksBookSummary: Codable, Sendable {
        var publication: String
        var departmentSlug: String
        var title: String
        var sourceUrl: String
        var works: Int
        var heads: Int
        var headsReconciled: Int
        var estimate: Double
        var spentTo2025: Double
        var re2025: Double
        var ibe2026: Double
        var rbe2026: Double
        var values: [String: Double]?
    }

    struct WorksDistrictCount: Codable, Sendable {
        var slug: String
        var works: Int
        var rbe2026: Double
        var values: [String: Double]?
    }

    struct WorksHeadDifference: Codable, Sendable {
        var publication: String
        var head: String
        var title: String
        var page: Int
        var pageUrl: String
        var difference: [String: Double]
        var values: [String: Double]?
    }

    struct XDraft: Codable, Sendable {
        var stage: String  // (one of: initial, followup, escalation_minister, escalation_cm, resolution, supporter)
        var text: String
        var url: String
        var mentions: [String]
        var inReplyTo: String?
        var intentUrl: String
        var weighted: Int
        var recipients: [XRecipient]
    }

    struct XFeedback: Codable, Sendable {
        var reports: [XFeedbackReport]
        var added: [XFeedbackTag]
        var removed: [XFeedbackTag]
    }

    struct XFeedbackReport: Codable, Sendable {
        var ids: [Int]
        var kind: String
        var officeRole: String
        var officeLabel: String
        var handle: String
        var currentHandle: String
        var reports: Int
        var users: Int
        var issues: [Int]
        var sourceUrls: [String]
        var notes: [String]
        var status: String
        var lastAt: String
        var knownAs: String?
    }

    struct XFeedbackReview: Codable, Sendable {
        var ids: [Int]
        var status: String  // (one of: accepted, rejected, new)
        var note: String?
        var applyAsCandidate: Bool?
    }

    struct XFeedbackTag: Codable, Sendable {
        var handle: String
        var times: Int
        var users: Int
        var suggested: Int?
        var issues: [Int]
        var areas: [String]
        var knownAs: String?
    }

    struct XHandleSuggestion: Codable, Sendable {
        var kind: String  // (one of: missing, wrong)
        var officeRole: String?
        var officeLabel: String?
        var handle: String?
        var currentHandle: String?
        var sourceUrl: String?
        var note: String?
    }

    struct XLinkRequest: Codable, Sendable {
        var url: String
        var stage: String?  // (one of: initial, followup, escalation_minister, escalation_cm, resolution, supporter)
    }

    struct XOfficialHandle: Codable, Sendable {
        var id: Int
        var kind: String  // (one of: cm_office, chief_minister, minister, mla)
        var name: String
        var acNumber: Int
        var party: String
        var handle: String
        var status: String  // (one of: verified, candidate, unresolved)
        var sourceUrls: [String]
        var evidence: String
        var notes: String
        var active: Bool
        var updatedAt: String?
    }

    struct XPost: Codable, Sendable {
        var id: Int
        var postId: String
        var url: String
        var stage: String  // (one of: initial, followup, escalation_minister, escalation_cm, resolution, supporter, response)
        var authorHandle: String
        var authorName: String
        var text: String
        var mentions: [String]
        var byReporter: Bool
        var official: Bool
        var officialLabel: String?
        var recordedAt: String
        var canRemove: Bool
    }

    struct XRecipient: Codable, Sendable {
        var role: String  // (one of: institution, district, mla, minister, chief_minister, cm_office)
        var label: String
        var handle: String?
        var sourceUrl: String?
    }

    struct XStage: Codable, Sendable {
        var stage: String  // (one of: initial, followup, escalation_minister, escalation_cm, resolution, supporter)
        var days: Int
        var dueAt: String
        var posted: Bool
    }

    struct XTagEditRequest: Codable, Sendable {
        var stage: String?
        var used: [String]
    }

    struct XTracker: Codable, Sendable {
        var issueId: Int
        var eligible: Bool
        var resolved: Bool
        var ageDays: Int
        var isReporter: Bool
        var dueStage: String?  // (one of: initial, followup, escalation_minister, escalation_cm, resolution, supporter)
        var nextStage: XStage?
        var stages: [XStage]
        var draft: XDraft?
        var missing: [XRecipient]
        var authorities: [XRecipient]
        var posts: [XPost]
        var responses: [XPost]
        var hashtag: String
        var cardStage: String?
        var cardUrl: String?
    }

}
