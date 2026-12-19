import Foundation

/// Government facility layers for the native map (port of the web seat map's
/// facility overlays, PR #152): hospitals, police stations and government
/// offices. Each statewide point set is small (hundreds to ~1k rows), so it is
/// fetched once per session and then clipped to the visible region on device.
/// Backend: GET /hospitals/points · /police/stations/points · /offices/points.
actor FacilitiesService {
    private let api: APIClient
    private var cache: [FacilityKind: [FacilityPoint]] = [:]

    init(api: APIClient) { self.api = api }

    func points(_ kind: FacilityKind) async throws -> [FacilityPoint] {
        if let cached = cache[kind] { return cached }
        let rows: [FacilityPoint] = try await api.get(kind.path)
        let valid = rows.filter { $0.hasCoordinate }
        cache[kind] = valid
        return valid
    }
}

enum FacilityKind: String, CaseIterable, Hashable, Sendable, Identifiable {
    case hospitals, police, offices

    var id: String { rawValue }

    var path: String {
        switch self {
        case .hospitals: return APIEndpoints.getHospitalsPoints.path
        case .police:    return APIEndpoints.getPoliceStationsPoints.path
        case .offices:   return APIEndpoints.getOfficesPoints.path
        }
    }

    /// English localisation key for the layer name (web overlay labels).
    var labelKey: String {
        switch self {
        case .hospitals: return "Hospitals"
        case .police:    return "Police stations"
        case .offices:   return "Govt. offices"
        }
    }

    var systemImage: String {
        switch self {
        case .hospitals: return "cross.case.fill"
        case .police:    return "shield.fill"
        case .offices:   return "building.columns.fill"
        }
    }

    /// The report pre-fill for "Report an issue here" on a facility of this kind —
    /// same mapping as the web seat map: offices → Government Buildings, police →
    /// Crime Reporting (+ station link), hospitals → Public Health (+ hospital link).
    func reportPrefill(for point: FacilityPoint) -> ReportPrefill {
        var p = ReportPrefill(placeName: point.name, latitude: point.latitude, longitude: point.longitude)
        switch self {
        case .offices:
            p.categorySlug = "govt-buildings"
        case .police:
            p.categorySlug = "crime-reporting"
            p.policeStationId = point.id
        case .hospitals:
            p.categorySlug = "public-health"
            p.hospitalId = point.id
        }
        return p
    }
}

/// A lean facility marker (id, name, point) — the shared shape of the three
/// `/…/points` endpoints (hospital / police rows also carry a `type`).
struct FacilityPoint: Decodable, Sendable, Hashable, Identifiable {
    let id: Int
    let name: String
    let type: String?
    let latitude: Double
    let longitude: Double

    var hasCoordinate: Bool { latitude != 0 && longitude != 0 }

    enum CodingKeys: String, CodingKey { case id, name, type, latitude, longitude }

    init(id: Int, name: String, type: String? = nil, latitude: Double, longitude: Double) {
        self.id = id; self.name = name; self.type = type
        self.latitude = latitude; self.longitude = longitude
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = try c.decode(Int.self, forKey: .id)
        name = try c.decodeIfPresent(String.self, forKey: .name) ?? ""
        type = try c.decodeIfPresent(String.self, forKey: .type)
        latitude = try c.decodeIfPresent(Double.self, forKey: .latitude) ?? 0
        longitude = try c.decodeIfPresent(Double.self, forKey: .longitude) ?? 0
    }

    /// Facilities inside a lat/lng box, capped so a wide view stays responsive.
    static func visible(_ points: [FacilityPoint], minLat: Double, maxLat: Double,
                        minLng: Double, maxLng: Double, cap: Int) -> [FacilityPoint] {
        var out: [FacilityPoint] = []
        out.reserveCapacity(min(cap, points.count))
        for p in points where p.latitude >= minLat && p.latitude <= maxLat
            && p.longitude >= minLng && p.longitude <= maxLng {
            out.append(p)
            if out.count == cap { break }
        }
        return out
    }
}
