import Foundation

/// Built-in confidential categories, matching the backend SensitiveCategory contract.
enum ReportPrivacy {
    static let miningCategorySlug = "mining-quarrying"

    static func isConfidential(_ slug: String?) -> Bool {
        guard let slug else { return false }
        return ["women-safety", "crime-reporting", "corruption-bribery", "mining-quarrying"].contains(slug)
    }
}

enum IssueDisplayStatus: String, Sendable {
    case unverified  = "unverified"
    case verified    = "verified"
    case disputed    = "disputed"
    case fixPending  = "fix_pending"
    case resolved    = "resolved"
    case fixDisputed = "fix_disputed"
    case unknown     = ""

    var label: String {
        switch self {
        case .unverified:  return "Reported".loc
        case .verified:    return "Verified".loc
        case .disputed:    return "Disputed".loc
        case .fixPending:  return "Fix pending".loc
        case .resolved:    return "Resolved".loc
        case .fixDisputed: return "Fix disputed".loc
        case .unknown:     return "Reported".loc
        }
    }

    init(wire: String?) {
        self = IssueDisplayStatus(rawValue: wire ?? "") ?? .unknown
    }
}

struct Issue: Identifiable, Codable, Sendable {
    let id: Int
    let title: String
    let description: String
    var displayStatus: IssueDisplayStatus
    let categorySlug: String?
    let categoryName: String?
    let categoryIcon: String?
    let departmentName: String?
    let districtName: String?
    let talukName: String?
    let villageName: String?
    let wardName: String?
    let wardNameLocal: String?
    let wardBodyName: String?
    let wardBodyNameLocal: String?
    let locationText: String?
    let latitude: Double?
    let longitude: Double?
    let mapLatitude: Double?
    let mapLongitude: Double?
    let approximate: Bool
    let photoUrl: String?
    let reporterName: String?
    let severity: String?
    // Community-verification tallies are `var` so a "Help verify" vote from the
    // feed card can apply the server's updated counts in place.
    var reportConfirms: Int
    var reportDisputes: Int
    var fixStatus: String
    var fixConfirms: Int
    var fixDisputes: Int
    let isPublic: Bool
    let createdAt: Date?
    let attributes: [String: AnyCodable]

    var confirmCount: Int {
        displayStatus == .fixPending ? fixConfirms : reportConfirms
    }

    var placeLabel: String {
        PlaceLabel.compose(PlaceLabel.candidates(
            locationText: locationText, wardName: wardName, wardNameLocal: wardNameLocal,
            wardBodyName: wardBodyName, wardBodyNameLocal: wardBodyNameLocal,
            villageName: villageName, talukName: talukName, districtName: districtName))
    }

    /// Community-verification meter state for this issue (N/3 confirmations).
    var verification: VerificationMeterState {
        VerificationMeterState(displayStatus: displayStatus,
                               reportConfirms: reportConfirms, reportDisputes: reportDisputes,
                               fixConfirms: fixConfirms, fixDisputes: fixDisputes)
    }

    /// Apply the counts from a vote response (the vote endpoint returns the full
    /// IssueDetail) to this list row.
    mutating func applyVerification(from detail: IssueDetail) {
        reportConfirms = detail.reportConfirms
        reportDisputes = detail.reportDisputes
        fixStatus = detail.fixStatus
        fixConfirms = detail.fixConfirms
        fixDisputes = detail.fixDisputes
        displayStatus = detail.displayStatus
    }

    var mapLat: Double? { latitude ?? mapLatitude }
    var mapLng: Double? { longitude ?? mapLongitude }
    var hasMapPoint: Bool { mapLat != nil && mapLng != nil }
    var isApproximate: Bool { approximate || (latitude == nil && mapLatitude != nil) }

    enum CodingKeys: String, CodingKey {
        case id, title, description, displayStatus, categorySlug, categoryName, categoryIcon
        case departmentName, districtName, talukName, locationText, latitude, longitude
        case villageName, wardName, wardNameLocal, wardBodyName, wardBodyNameLocal
        case mapLatitude, mapLongitude, approximate, photoUrl, reporterName, severity
        case reportConfirms, reportDisputes, fixStatus, fixConfirms, fixDisputes, isPublic, createdAt, attributes
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id           = try c.decode(Int.self, forKey: .id)
        title        = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        description  = try c.decodeIfPresent(String.self, forKey: .description) ?? ""
        displayStatus = IssueDisplayStatus(wire: try c.decodeIfPresent(String.self, forKey: .displayStatus))
        categorySlug = try c.decodeIfPresent(String.self, forKey: .categorySlug)
        categoryName = try c.decodeIfPresent(String.self, forKey: .categoryName)
        categoryIcon = try c.decodeIfPresent(String.self, forKey: .categoryIcon)
        departmentName = try c.decodeIfPresent(String.self, forKey: .departmentName)
        districtName = try c.decodeIfPresent(String.self, forKey: .districtName)
        talukName    = try c.decodeIfPresent(String.self, forKey: .talukName)
        villageName  = try c.decodeIfPresent(String.self, forKey: .villageName)
        wardName     = try c.decodeIfPresent(String.self, forKey: .wardName)
        wardNameLocal = try c.decodeIfPresent(String.self, forKey: .wardNameLocal)
        wardBodyName = try c.decodeIfPresent(String.self, forKey: .wardBodyName)
        wardBodyNameLocal = try c.decodeIfPresent(String.self, forKey: .wardBodyNameLocal)
        locationText = try c.decodeIfPresent(String.self, forKey: .locationText)
        latitude     = try c.decodeIfPresent(Double.self, forKey: .latitude)
        longitude    = try c.decodeIfPresent(Double.self, forKey: .longitude)
        mapLatitude  = try c.decodeIfPresent(Double.self, forKey: .mapLatitude)
        mapLongitude = try c.decodeIfPresent(Double.self, forKey: .mapLongitude)
        approximate  = try c.decodeIfPresent(Bool.self, forKey: .approximate) ?? false
        photoUrl     = try c.decodeIfPresent(String.self, forKey: .photoUrl).flatMap { $0.isEmpty ? nil : $0 }
        reporterName = try c.decodeIfPresent(String.self, forKey: .reporterName)
        severity     = try c.decodeIfPresent(String.self, forKey: .severity)
        reportConfirms = try c.decodeIfPresent(Int.self, forKey: .reportConfirms) ?? 0
        reportDisputes = try c.decodeIfPresent(Int.self, forKey: .reportDisputes) ?? 0
        fixStatus    = try c.decodeIfPresent(String.self, forKey: .fixStatus) ?? "none"
        fixConfirms  = try c.decodeIfPresent(Int.self, forKey: .fixConfirms) ?? 0
        fixDisputes  = try c.decodeIfPresent(Int.self, forKey: .fixDisputes) ?? 0
        isPublic     = try c.decodeIfPresent(Bool.self, forKey: .isPublic) ?? true
        if let raw = try c.decodeIfPresent(String.self, forKey: .createdAt) {
            createdAt = ISO8601DateFormatter().date(from: raw)
        } else { createdAt = nil }
        attributes = (try? c.decodeIfPresent([String: AnyCodable].self, forKey: .attributes)) ?? [:]
    }

    /// Round-trips a decoded Issue back to JSON — used by FeedSnapshotCache to
    /// persist the feed's first page for instant cold-start / offline reads.
    /// `createdAt` is re-encoded as an ISO8601 string so it decodes the same way
    /// it originally came in over the wire.
    func encode(to encoder: Encoder) throws {
        var c = encoder.container(keyedBy: CodingKeys.self)
        try c.encode(id, forKey: .id)
        try c.encode(title, forKey: .title)
        try c.encode(description, forKey: .description)
        try c.encode(displayStatus.rawValue, forKey: .displayStatus)
        try c.encodeIfPresent(categorySlug, forKey: .categorySlug)
        try c.encodeIfPresent(categoryName, forKey: .categoryName)
        try c.encodeIfPresent(categoryIcon, forKey: .categoryIcon)
        try c.encodeIfPresent(departmentName, forKey: .departmentName)
        try c.encodeIfPresent(districtName, forKey: .districtName)
        try c.encodeIfPresent(talukName, forKey: .talukName)
        try c.encodeIfPresent(villageName, forKey: .villageName)
        try c.encodeIfPresent(wardName, forKey: .wardName)
        try c.encodeIfPresent(wardNameLocal, forKey: .wardNameLocal)
        try c.encodeIfPresent(wardBodyName, forKey: .wardBodyName)
        try c.encodeIfPresent(wardBodyNameLocal, forKey: .wardBodyNameLocal)
        try c.encodeIfPresent(locationText, forKey: .locationText)
        try c.encodeIfPresent(latitude, forKey: .latitude)
        try c.encodeIfPresent(longitude, forKey: .longitude)
        try c.encodeIfPresent(mapLatitude, forKey: .mapLatitude)
        try c.encodeIfPresent(mapLongitude, forKey: .mapLongitude)
        try c.encode(approximate, forKey: .approximate)
        try c.encodeIfPresent(photoUrl, forKey: .photoUrl)
        try c.encodeIfPresent(reporterName, forKey: .reporterName)
        try c.encodeIfPresent(severity, forKey: .severity)
        try c.encode(reportConfirms, forKey: .reportConfirms)
        try c.encode(reportDisputes, forKey: .reportDisputes)
        try c.encode(fixStatus, forKey: .fixStatus)
        try c.encode(fixConfirms, forKey: .fixConfirms)
        try c.encode(fixDisputes, forKey: .fixDisputes)
        try c.encode(isPublic, forKey: .isPublic)
        if let createdAt {
            try c.encode(ISO8601DateFormatter().string(from: createdAt), forKey: .createdAt)
        }
        try c.encode(attributes, forKey: .attributes)
    }
}

/// One category-specific report parameter (see backend store.CategoryField /
/// web CategoryField in issue.models.ts).
enum CategoryFieldType: String, Decodable, Sendable {
    case text, textarea, number, select, tel, date, checkbox
    case unknown

    init(from decoder: Decoder) throws {
        let raw = try decoder.singleValueContainer().decode(String.self)
        self = CategoryFieldType(rawValue: raw) ?? .unknown
    }
}

struct CategoryField: Decodable, Sendable, Identifiable {
    var id: String { key }
    let key: String
    let label: String
    let labelLocal: String?
    let type: CategoryFieldType
    let options: [String]?
    let required: Bool
    let placeholder: String?
    let help: String?

    enum CodingKeys: String, CodingKey {
        case key, label, labelLocal, type, options, required, placeholder, help
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        key = try c.decode(String.self, forKey: .key)
        label = try c.decodeIfPresent(String.self, forKey: .label) ?? key
        labelLocal = try c.decodeIfPresent(String.self, forKey: .labelLocal)
        type = try c.decodeIfPresent(CategoryFieldType.self, forKey: .type) ?? .text
        options = try c.decodeIfPresent([String].self, forKey: .options)
        required = try c.decodeIfPresent(Bool.self, forKey: .required) ?? false
        placeholder = try c.decodeIfPresent(String.self, forKey: .placeholder)
        help = try c.decodeIfPresent(String.self, forKey: .help)
    }
}

struct IssueCategory: Identifiable, Decodable, Sendable {
    var id: String { slug }
    let slug: String
    let name: String
    let nameLocal: String?
    let icon: String?
    let fields: [CategoryField]

    /// Name in the current UI language (server `nameLocal` in Tamil mode).
    var displayName: String { Loc.pick(name, nameLocal) }

    enum CodingKeys: String, CodingKey { case slug, name, nameLocal, icon, categorySlug, categoryName, fields }

    init(slug: String, name: String, nameLocal: String? = nil, icon: String? = nil, fields: [CategoryField] = []) {
        self.slug = slug; self.name = name; self.nameLocal = nameLocal; self.icon = icon; self.fields = fields
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        slug = try (try? c.decode(String.self, forKey: .slug)) ?? c.decode(String.self, forKey: .categorySlug)
        name = try (try? c.decode(String.self, forKey: .name)) ?? c.decode(String.self, forKey: .categoryName)
        nameLocal = try c.decodeIfPresent(String.self, forKey: .nameLocal)
        icon = try c.decodeIfPresent(String.self, forKey: .icon)
        fields = try c.decodeIfPresent([CategoryField].self, forKey: .fields) ?? []
    }
}

let kFallbackCategories: [IssueCategory] = [
    .init(slug: "roads-potholes",        name: "Roads & Potholes", nameLocal: "சாலைகள் & பள்ளங்கள்"),
    .init(slug: "streetlights",          name: "Street Lights", nameLocal: "தெரு விளக்குகள்"),
    .init(slug: "water-supply",          name: "Water Supply", nameLocal: "குடிநீர் வழங்கல்"),
    .init(slug: "electricity",           name: "Electricity / Power", nameLocal: "மின்சாரம்"),
    .init(slug: "drainage-sewage",       name: "Drainage & Sewage", nameLocal: "வடிகால் & கழிவுநீர்"),
    .init(slug: "garbage-sanitation",    name: "Garbage & Sanitation", nameLocal: "குப்பை & சுகாதாரம்"),
    .init(slug: "public-health",         name: "Public Health", nameLocal: "பொது சுகாதாரம்"),
    .init(slug: "public-transport",      name: "Public Transport", nameLocal: "பொது போக்குவரத்து"),
    .init(slug: "ration-pds",            name: "Ration / PDS", nameLocal: "ரேஷன் / பொது விநியோகம்"),
    .init(slug: "education",             name: "Schools & Education", nameLocal: "பள்ளிகள் & கல்வி"),
    .init(slug: "land-revenue",          name: "Land & Revenue Records", nameLocal: "நிலம் & வருவாய் பதிவுகள்"),
    .init(slug: "environment",           name: "Pollution & Environment", nameLocal: "மாசு & சுற்றுச்சூழல்"),
    .init(slug: "corruption-bribery",    name: "Corruption / Bribery", nameLocal: "ஊழல் / லஞ்சம்"),
    .init(slug: "women-safety",          name: "Women & Child Safety", nameLocal: "பெண்கள் & குழந்தைகள் பாதுகாப்பு"),
    .init(slug: "stray-animals",         name: "Stray Animals & Menace", nameLocal: "தெருநாய் & விலங்கு தொல்லை"),
    .init(slug: "encroachment",          name: "Encroachment & Illegal Construction", nameLocal: "ஆக்கிரமிப்பு & சட்டவிரோத கட்டுமானம்"),
    .init(slug: "public-safety-hazards", name: "Public Safety & Hazards", nameLocal: "பொது பாதுகாப்பு & அபாயங்கள்"),
    .init(slug: "other",                 name: "Other", nameLocal: "மற்றவை"),
]

// Lightweight type-erased Codable value for JSONB attribute bags
struct AnyCodable: Codable, @unchecked Sendable {
    let value: Any
    init(_ value: Any) { self.value = value }
    init(from decoder: Decoder) throws {
        let c = try decoder.singleValueContainer()
        if let b = try? c.decode(Bool.self)   { value = b }
        else if let i = try? c.decode(Int.self)    { value = i }
        else if let d = try? c.decode(Double.self) { value = d }
        else if let s = try? c.decode(String.self) { value = s }
        else { value = "" }
    }
    func encode(to encoder: Encoder) throws {
        var c = encoder.singleValueContainer()
        switch value {
        case let b as Bool:   try c.encode(b)
        case let i as Int:    try c.encode(i)
        case let d as Double: try c.encode(d)
        case let s as String: try c.encode(s)
        default:              try c.encodeNil()
        }
    }
}
