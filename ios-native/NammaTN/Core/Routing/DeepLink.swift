import Foundation

/// What the report form should be pre-filled with when it is opened from a link
/// (`https://nammatn.in/report?category=…&mineralAssetId=…`), a push payload, or a
/// facility marker on the map ("Report an issue here"). Every field is optional;
/// an empty prefill just opens a blank report.
struct ReportPrefill: Hashable, Sendable {
    var categorySlug: String?
    /// Quarry / lease this report is about (explicit id only — mirrors the web's
    /// `/report?mineralAssetId=` link from a quarry page).
    var mineralAssetId: Int?
    /// Government hospital this report is about (links the issue to that facility).
    var hospitalId: Int?
    /// Police station this report is about.
    var policeStationId: Int?
    /// Display name of the facility / place, shown as the "Reporting about" chip.
    var placeName: String?
    var latitude: Double?
    var longitude: Double?

    init(categorySlug: String? = nil, mineralAssetId: Int? = nil, hospitalId: Int? = nil,
         policeStationId: Int? = nil, placeName: String? = nil,
         latitude: Double? = nil, longitude: Double? = nil) {
        self.categorySlug = categorySlug
        self.mineralAssetId = mineralAssetId
        self.hospitalId = hospitalId
        self.policeStationId = policeStationId
        self.placeName = placeName
        self.latitude = latitude
        self.longitude = longitude
    }

    /// True when the prefill pins a concrete spot (both coordinates, non-zero).
    var hasCoordinate: Bool {
        guard let latitude, let longitude else { return false }
        return latitude != 0 && longitude != 0
    }
}

/// A navigation target parsed from a Universal Link (`https://nammatn.in/…`), a
/// custom-scheme link (`nammatn://…`), or a push payload.
enum DeepLink: Equatable, Sendable {
    /// An issue's detail page, optionally scrolled to a section (`anchor`, e.g.
    /// "x" for the X accountability section — `/issues/{id}#x`).
    case issue(Int, anchor: String? = nil)
    case report(ReportPrefill)

    /// Section anchors issue detail knows how to scroll to.
    static let knownIssueAnchors: Set<String> = [XAccountability.anchor]

    private static func anchor(from url: URL) -> String? {
        guard let f = url.fragment?.lowercased(), knownIssueAnchors.contains(f) else { return nil }
        return f
    }

    // MARK: - Universal Links (https://nammatn.in/…)

    /// Parses the web paths the app claims in apple-app-site-association:
    ///   /issues/{id}, /issue/{id}      → issue detail (`#x` → scrolled to the X section)
    ///   /i/{id}[?s=…]                  → issue detail (X share-card link; `s` ignored)
    ///   /report[?category=&mineralAssetId=&hospitalId=&policeStationId=&lat=&lng=&locationText=]
    ///                                   → report form, pre-filled
    static func parse(webURL url: URL) -> DeepLink? {
        let parts = url.pathComponents.filter { $0 != "/" && !$0.isEmpty }
        guard let first = parts.first?.lowercased() else { return nil }
        switch first {
        case "issues", "issue", "i":
            guard parts.count >= 2, let id = Int(parts[1]), id > 0 else { return nil }
            return .issue(id, anchor: anchor(from: url))
        case "report":
            // /report and the legacy /report/quick alias.
            guard parts.count == 1 || (parts.count == 2 && parts[1].lowercased() == "quick") else { return nil }
            return .report(reportPrefill(from: url))
        default:
            return nil
        }
    }

    // MARK: - Custom scheme (nammatn://…)

    /// `nammatn://issues/<id>`, `nammatn://issue/<id>`, `nammatn://i/<id>`,
    /// `nammatn://report[?category=…]` — used by the widget, Live Activity and
    /// App Intents.
    static func parse(appURL url: URL) -> DeepLink? {
        guard url.scheme?.lowercased() == "nammatn" else { return nil }
        let host = url.host?.lowercased() ?? ""
        let parts = url.pathComponents.filter { $0 != "/" && !$0.isEmpty }
        switch host {
        case "issues", "issue", "i":
            guard let first = parts.first, let id = Int(first), id > 0 else { return nil }
            return .issue(id, anchor: anchor(from: url))
        case "report":
            return .report(reportPrefill(from: url))
        default:
            return nil
        }
    }

    // MARK: - Push payloads

    /// A push carries `issueId` (number or string). It may instead carry a `url`
    /// (web or custom scheme) for non-issue routes such as a pre-filled report.
    /// X accountability pushes (`x_escalation_due`, `x_official_response`) open the
    /// issue scrolled to its X section.
    static func parse(pushUserInfo userInfo: [AnyHashable: Any]) -> DeepLink? {
        if let id = issueId(from: userInfo) {
            let type = userInfo["type"] as? String ?? ""
            return .issue(id, anchor: XAccountability.notificationTypes.contains(type) ? XAccountability.anchor : nil)
        }
        if let raw = userInfo["url"] as? String, let url = URL(string: raw) {
            return parse(appURL: url) ?? parse(webURL: url)
        }
        return nil
    }

    /// The push payload may encode issueId as a number or a string.
    static func issueId(from userInfo: [AnyHashable: Any]) -> Int? {
        if let n = userInfo["issueId"] as? Int { return n }
        if let s = userInfo["issueId"] as? String { return Int(s) }
        if let n = userInfo["issueId"] as? NSNumber { return n.intValue }
        return nil
    }

    // MARK: - Helpers

    private static func reportPrefill(from url: URL) -> ReportPrefill {
        let items = URLComponents(url: url, resolvingAgainstBaseURL: false)?.queryItems ?? []
        func value(_ name: String) -> String? {
            guard let v = items.first(where: { $0.name == name })?.value?
                .trimmingCharacters(in: .whitespacesAndNewlines), !v.isEmpty else { return nil }
            return v
        }
        func positiveInt(_ name: String) -> Int? {
            guard let v = value(name), let n = Int(v), n > 0 else { return nil }
            return n
        }
        func coordinate(_ name: String, limit: Double) -> Double? {
            guard let v = value(name), let d = Double(v), d.isFinite, d != 0, abs(d) <= limit else { return nil }
            return d
        }
        // Category slugs are lowercase kebab-case; anything else is ignored rather
        // than passed through to the form.
        let category = value("category").flatMap { slug -> String? in
            let allowed = CharacterSet(charactersIn: "abcdefghijklmnopqrstuvwxyz0123456789-")
            return slug.unicodeScalars.allSatisfy { allowed.contains($0) } && slug.count <= 64 ? slug : nil
        }
        var lat = coordinate("lat", limit: 90)
        var lng = coordinate("lng", limit: 180)
        if lat == nil || lng == nil { lat = nil; lng = nil }
        let place = value("facility") ?? value("station") ?? value("locationText")
        return ReportPrefill(
            categorySlug: category,
            mineralAssetId: positiveInt("mineralAssetId"),
            hospitalId: positiveInt("hospitalId"),
            policeStationId: positiveInt("policeStationId"),
            placeName: place.map { String($0.prefix(200)) },
            latitude: lat,
            longitude: lng
        )
    }
}
