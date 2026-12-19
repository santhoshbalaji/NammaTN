import Foundation

/// The rows of the issue-detail "Public classification" card (P0-1 + F-1).
///
/// Everything here is a NammaTN classification for public reference — the card
/// always carries the disclosure that the report was NOT sent to or acknowledged
/// by the department, Minister, MLA or their offices. Mirrors the web route card
/// (src/app/pages/issues/issue-detail.component.ts).
enum PublicClassification {
    enum Kind: String, Sendable {
        case department, localAuthority, serviceAgency, ward, responsibleOfficial, office, districtAdmin, slaDue
    }

    struct Row: Identifiable, Equatable, Sendable {
        var id: Kind { kind }
        let kind: Kind
        /// English localisation key for the row title (rendered with `.loc`).
        let titleKey: String
        let value: String
        let secondary: String?
        /// A dialable number for tap-to-call (helpline / office phone).
        let phone: String?
        let date: Date?
        let systemImage: String
    }

    /// English key of the disclosure note (web `translations.ts` key, verbatim).
    static let disclosureKey =
        "This is a NammaTN classification for public reference. This report was not sent to or acknowledged by the department, Minister, MLA or their offices."

    /// Local-body kind → English label key.
    static func kindLabelKey(_ kind: String?) -> String? {
        switch kind?.lowercased() {
        case "corporation":    return "Corporation"
        case "municipality":   return "Municipality"
        case "town_panchayat": return "Town Panchayat"
        default:               return nil
        }
    }

    /// Digits (and a leading +) only, so `tel:` URLs work with spaced / dashed numbers.
    static func dialable(_ raw: String?) -> String? {
        guard let raw else { return nil }
        var out = ""
        for ch in raw.trimmingCharacters(in: .whitespaces) {
            if ch.isNumber { out.append(ch) } else if ch == "+" && out.isEmpty { out.append(ch) }
        }
        return out.count >= 3 ? out : nil
    }

    /// Builds the classification rows for an issue, in display order. Rows with
    /// no data are omitted; the department row is always present (falling back
    /// to the category, then a generic label). With verified `district` X
    /// accounts and no office on record, a "District administration" row
    /// carries them (web: shown when there is no Collector line).
    static func rows(for d: IssueDetail, x: XAuthorityHandles = .empty) -> [Row] {
        var rows: [Row] = []
        let r = d.routedTo

        let department = r?.departmentName ?? d.departmentName ?? d.categoryName
        rows.append(Row(kind: .department, titleKey: "Relevant department",
                        value: department ?? "Relevant department".loc, secondary: nil,
                        phone: nil, date: nil, systemImage: "building.columns"))

        if let body = r?.localBodyName {
            // "Madurai Corporation" already names its kind — only add it when missing.
            let kindKey = kindLabelKey(r?.localBodyKind)
            let showKind = kindKey.map { !body.lowercased().contains($0.lowercased().components(separatedBy: " ").last ?? "") } ?? false
            rows.append(Row(kind: .localAuthority, titleKey: "Local authority", value: body,
                            secondary: showKind ? kindKey?.loc : nil,
                            phone: nil, date: nil, systemImage: "building.2"))
        }

        if let wardName = d.wardName {
            let ward = Loc.pick(wardName, d.wardNameLocal)
            let body = d.wardBodyName.map { Loc.pick($0, d.wardBodyNameLocal) }
            let extra = [d.wardZone, body].compactMap { $0 }.filter { !$0.isEmpty }
            rows.append(Row(kind: .ward, titleKey: "Ward", value: ward,
                            secondary: extra.isEmpty ? nil : extra.joined(separator: " · "),
                            phone: nil, date: nil, systemImage: "square.grid.3x3"))
        }

        if let agencyName = r?.deliveryAgencyName {
            let abbr = r?.deliveryAgencyAbbr
            let value = abbr ?? agencyName
            rows.append(Row(kind: .serviceAgency, titleKey: "Service agency", value: value,
                            secondary: (abbr != nil && abbr != agencyName) ? agencyName : nil,
                            phone: dialable(r?.deliveryAgencyHelpline), date: nil,
                            systemImage: "wrench.and.screwdriver"))
        }

        if let name = r?.responsibleName ?? r?.responsibleLabel {
            let label = (r?.responsibleName != nil) ? r?.responsibleLabel : nil
            rows.append(Row(kind: .responsibleOfficial, titleKey: "Responsible official", value: name,
                            secondary: label, phone: nil, date: nil, systemImage: "person.text.rectangle"))
        }

        if let office = r?.officeName {
            rows.append(Row(kind: .office, titleKey: "Office", value: office,
                            secondary: r?.officeAddress, phone: dialable(r?.officePhone), date: nil,
                            systemImage: "mappin.and.ellipse"))
        } else if r != nil, let district = x.district.first {
            rows.append(Row(kind: .districtAdmin, titleKey: "District administration", value: district.label,
                            secondary: nil, phone: nil, date: nil, systemImage: "building.columns.fill"))
        }

        if let due = d.slaDueAt {
            rows.append(Row(kind: .slaDue, titleKey: "Due by", value: "",
                            secondary: nil, phone: nil, date: due, systemImage: "calendar.badge.clock"))
        }
        return rows
    }
}

/// The platform-level disclosure (web translations.ts, landing page): shown
/// wherever the app explains what NammaTN is (sign-in screen, Profile → About).
enum PlatformDisclosure {
    static let key =
        "NammaTN is an independent civic platform, not a government grievance portal. Reports are classified for public tracking and are not sent to or acknowledged by any department, Minister, MLA or their offices."
}

/// Officials' verified X accounts placed next to the authority they belong to
/// in the issue-detail classification card (web PR #173: `xInstitutions`,
/// `xRole`, `xLeaders`, `localBodyKey` in issue-detail.component.ts). The data
/// is `XTracker.authorities` from the already-loaded X tracker.
struct XAuthorityHandles: Equatable, Sendable {
    struct Handle: Identifiable, Equatable, Sendable {
        var id: String { "\(role):\(handle)" }
        let role: String
        let label: String
        let handle: String

        var url: URL? { URL(string: "https://x.com/\(handle)") }
    }

    /// Institution accounts that are not the local body's (next to the department).
    var department: [Handle] = []
    /// The local body's own institution account(s) (next to the Local authority row).
    var localBody: [Handle] = []
    /// District administration / Collector accounts.
    var district: [Handle] = []
    var mla: [Handle] = []
    /// Ministers first, then the CM's Office (web `xLeaders`).
    var leaders: [Handle] = []

    static let empty = XAuthorityHandles()

    /// The handles shown under a classification row.
    func handles(for kind: PublicClassification.Kind) -> [Handle] {
        switch kind {
        case .department: return department
        case .localAuthority: return localBody
        case .office, .districtAdmin: return district
        default: return []
        }
    }

    var isEmpty: Bool {
        department.isEmpty && localBody.isEmpty && district.isEmpty && mla.isEmpty && leaders.isEmpty
    }

    /// Splits the tracker's authorities by role, matching institution accounts
    /// to the issue's local body by name. Entries without a handle are dropped;
    /// `chief_minister` is not placed (the web shows only `cm_office`).
    static func place(_ authorities: [(role: String, label: String, handle: String?)],
                      localBodyName: String?) -> XAuthorityHandles {
        let all: [Handle] = authorities.compactMap { a in
            let h = (a.handle ?? "").trimmingCharacters(in: .whitespaces)
            return h.isEmpty ? nil : Handle(role: a.role, label: a.label, handle: h)
        }
        func role(_ r: String) -> [Handle] { all.filter { $0.role == r } }
        let lb = localBodyKey(localBodyName ?? "")
        let inst = role("institution")
        var out = XAuthorityHandles()
        out.localBody = inst.filter { isLocalBody(label: $0.label, key: lb) }
        out.department = inst.filter { !isLocalBody(label: $0.label, key: lb) }
        out.district = role("district")
        out.mla = role("mla")
        out.leaders = role("minister") + role("cm_office")
        return out
    }

    static func place(_ authorities: [API.XRecipient], localBodyName: String?) -> XAuthorityHandles {
        place(authorities.map { ($0.role, $0.label, $0.handle) }, localBodyName: localBodyName)
    }

    /// JS `\b` is ASCII-only (`\w` = [A-Za-z0-9_]); ICU's `\b` is Unicode-aware,
    /// so spell the boundary out to match the web byte-for-byte.
    private static let genericWord = try! NSRegularExpression(
        pattern: #"(?<![A-Za-z0-9_])(greater|city|municipal|corporation|municipality|town|panchayat|council|the|of)(?![A-Za-z0-9_])"#)

    /// Local-body name without generic words, so "Chennai" matches "Greater
    /// Chennai Corporation" (web `localBodyKey`, ported exactly).
    static func localBodyKey(_ name: String) -> String {
        let lower = name.lowercased()
        let stripped = genericWord.stringByReplacingMatches(
            in: lower, range: NSRange(lower.startIndex..., in: lower), withTemplate: "")
        return String(stripped.unicodeScalars.filter { ("a"..."z").contains($0) || ("0"..."9").contains($0) }
            .map(Character.init))
    }

    /// Whether an institution account (by label) is the issue's local body,
    /// given that body's `localBodyKey`.
    static func isLocalBody(label: String, key lb: String) -> Bool {
        let k = localBodyKey(label)
        guard !lb.isEmpty, !k.isEmpty else { return false }
        return k == lb || (lb.count >= 4 && k.contains(lb)) || (k.count >= 4 && lb.contains(k))
    }
}
