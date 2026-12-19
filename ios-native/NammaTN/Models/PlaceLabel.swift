import Foundation

/// Builds the short "where" label shown on issue cards and the detail header.
///
/// Mirrors the web issue card's `placeLabel` (PR #129): candidates are taken in
/// order (most specific first), blanks are skipped and exact duplicates are
/// dropped case-insensitively — a taluk is often named after its district, so
/// "Chengalpattu, Chengalpattu" collapses to "Chengalpattu".
enum PlaceLabel {
    static let fallback = "Tamil Nadu"

    static func compose(_ candidates: [String?], limit: Int = 2) -> String {
        var seen = Set<String>()
        var parts: [String] = []
        for raw in candidates {
            guard let value = raw?.trimmingCharacters(in: .whitespacesAndNewlines), !value.isEmpty else { continue }
            let key = value.lowercased()
            guard !seen.contains(key) else { continue }
            seen.insert(key)
            parts.append(value)
            if parts.count == limit { break }
        }
        return parts.isEmpty ? fallback.loc : parts.joined(separator: ", ")
    }

    /// The ordered candidates for an issue: the reporter's own place text, then
    /// the ULB ward + its body (urban) or the revenue village (rural), then taluk
    /// and district. Ward / body names use the Tamil variant in Tamil mode.
    static func candidates(locationText: String?, wardName: String?, wardNameLocal: String?,
                           wardBodyName: String?, wardBodyNameLocal: String?,
                           villageName: String?, talukName: String?, districtName: String?) -> [String?] {
        let hasWard = !(wardName?.trimmingCharacters(in: .whitespaces).isEmpty ?? true)
        let ward = hasWard ? wardName.map { Loc.pick($0, wardNameLocal) } : nil
        let body = hasWard ? wardBodyName.map { Loc.pick($0, wardBodyNameLocal) } : nil
        return [locationText, ward, body, hasWard ? nil : villageName, talukName, districtName]
    }
}
