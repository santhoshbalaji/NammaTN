import Foundation

struct ResolvedLocation: Decodable, Sendable {
    let districtId: Int?
    let districtName: String?
    let talukId: Int?
    let talukName: String?
    let villageId: Int?
    let villageName: String?
    let acId: Int?
    let acName: String?
    // Urban local-body hierarchy (store.LocationResult): the ULB containing the
    // point and, where TNGIS maps it, the exact ward. Empty for rural points.
    let wardId: Int?
    let wardName: String?
    let wardZone: String?
    let localBodyId: Int?
    let localBodyName: String?
    let localBodyKind: String?   // corporation | municipality | town_panchayat

    var hasAC: Bool { (acId ?? 0) > 0 }

    /// "Ward 52 · Central Zone-III · Madurai Corporation" for an urban point, the
    /// local body alone when no ward matched, nil for rural points.
    var localAuthorityLine: String? {
        let parts = [wardName, wardZone, localBodyName]
            .compactMap { $0?.trimmingCharacters(in: .whitespacesAndNewlines) }
            .filter { !$0.isEmpty }
        return parts.isEmpty ? nil : parts.joined(separator: " · ")
    }

    enum CodingKeys: String, CodingKey {
        case districtId, districtName, talukId, talukName
        case villageId, villageName
        // The backend names the assembly-constituency fields in full.
        case acId = "assemblyConstituencyId"
        case acName = "assemblyConstituencyName"
        case wardId, wardName, wardZone, localBodyId, localBodyName, localBodyKind
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        districtId   = try c.decodeIfPresent(Int.self, forKey: .districtId)
        districtName = try c.decodeIfPresent(String.self, forKey: .districtName)
        talukId      = try c.decodeIfPresent(Int.self, forKey: .talukId)
        talukName    = try c.decodeIfPresent(String.self, forKey: .talukName)
        villageId    = try c.decodeIfPresent(Int.self, forKey: .villageId)
        villageName  = try c.decodeIfPresent(String.self, forKey: .villageName)
        acId         = try c.decodeIfPresent(Int.self, forKey: .acId)
        acName       = try c.decodeIfPresent(String.self, forKey: .acName)
        wardId        = try c.decodeIfPresent(Int.self, forKey: .wardId)
        wardName      = try c.decodeIfPresent(String.self, forKey: .wardName)
        wardZone      = try c.decodeIfPresent(String.self, forKey: .wardZone)
        localBodyId   = try c.decodeIfPresent(Int.self, forKey: .localBodyId)
        localBodyName = try c.decodeIfPresent(String.self, forKey: .localBodyName)
        localBodyKind = try c.decodeIfPresent(String.self, forKey: .localBodyKind)
    }
}

struct NewReportPayload: Encodable, Sendable {
    let categorySlug: String
    let title: String
    let description: String
    let latitude: Double?
    let longitude: Double?
    let districtId: Int?
    let talukId: Int?
    let villageId: Int?
    let acId: Int?
    let isPublic: Bool
}

struct PendingReport: Codable, Sendable, Identifiable {
    let id: UUID
    let payload: [String: String]   // form fields for multipart
    let imageData: Data
    let queuedAt: Date
}
