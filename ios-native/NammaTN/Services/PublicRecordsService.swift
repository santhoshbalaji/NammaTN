import Foundation

/// Public, read-only accountability records (PR #163): the Assembly-constituency
/// and Minister-portfolio directories. Issue detail joins an issue's `acId` and
/// department slug against them to link the matching web record pages.
/// Backend: GET /public/assemblies · GET /public/ministers (unauthenticated).
actor PublicRecordsService {
    private let api: APIClient
    private var assemblies: [PublicAssemblyBrief]?
    private var ministers: [PublicMinisterBrief]?

    init(api: APIClient) { self.api = api }

    /// The statewide Assembly directory (cached for the session — 234 rows).
    func allAssemblies() async throws -> [PublicAssemblyBrief] {
        if let assemblies { return assemblies }
        let rows: [PublicAssemblyBrief] = try await api.get(APIEndpoints.listPublicAssemblyDashboards.path)
        assemblies = rows
        return rows
    }

    /// The Council of Ministers with their department portfolios (cached).
    func allMinisters() async throws -> [PublicMinisterBrief] {
        if let ministers { return ministers }
        let rows: [PublicMinisterBrief] = try await api.get(APIEndpoints.listPublicMinisterDashboards.path)
        ministers = rows
        return rows
    }

    /// Related public records for an issue. Each directory loads independently so
    /// an unavailable Minister list never removes a valid Assembly link (or vice
    /// versa); the department link needs no lookup.
    func links(acId: Int?, departmentSlug: String?, departmentName: String) async -> [AccountabilityLink] {
        let slug = departmentSlug?.trimmingCharacters(in: .whitespacesAndNewlines)
        let hasSlug = !(slug?.isEmpty ?? true)
        let assemblies = (acId != nil) ? ((try? await allAssemblies()) ?? []) : []
        let ministers = hasSlug ? ((try? await allMinisters()) ?? []) : []
        return AccountabilityLinks.build(acId: acId, departmentSlug: slug, departmentName: departmentName,
                                         assemblies: assemblies, ministers: ministers)
    }
}

/// `PublicAssemblyRow` subset (lenient decode — only what the link needs).
struct PublicAssemblyBrief: Decodable, Sendable, Equatable {
    let id: Int
    let acNumber: Int?
    let slug: String
    let name: String
    let nameLocal: String?
}

/// `PublicMinisterRow` subset.
struct PublicMinisterBrief: Decodable, Sendable, Equatable {
    struct Department: Decodable, Sendable, Equatable { let slug: String }
    let id: Int
    let slug: String
    let name: String
    let nameLocal: String?
    let position: String?
    let departments: [Department]

    init(id: Int, slug: String, name: String, nameLocal: String? = nil, position: String? = nil,
         departments: [Department]) {
        self.id = id; self.slug = slug; self.name = name; self.nameLocal = nameLocal
        self.position = position; self.departments = departments
    }

    enum CodingKeys: String, CodingKey { case id, slug, name, nameLocal, position, departments }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = try c.decode(Int.self, forKey: .id)
        slug = try c.decode(String.self, forKey: .slug)
        name = try c.decode(String.self, forKey: .name)
        nameLocal = try c.decodeIfPresent(String.self, forKey: .nameLocal)
        position = try c.decodeIfPresent(String.self, forKey: .position)
        departments = (try? c.decodeIfPresent([Department].self, forKey: .departments)) ?? []
    }
}

/// One "Related public records" link on issue detail, opened in the in-app browser.
struct AccountabilityLink: Identifiable, Equatable, Sendable {
    enum Kind: Sendable { case assembly, department, minister }
    var id: String { url.absoluteString }
    let kind: Kind
    /// English localisation key for the small caption above the title.
    let captionKey: String
    let title: String
    let subtitle: String?
    let url: URL
}

/// Pure builder for the accountability links (mirrors the web's
/// `findIssueAssembly` / `findIssuePortfolioMinisters` in
/// src/app/core/issues/issue-accountability.ts). Only links that can be built
/// reliably are returned: the Assembly by exact `acId` join (never a guessed slug),
/// the department dashboard from its canonical slug, and every Minister whose
/// portfolio lists that slug.
enum AccountabilityLinks {
    static let webBase = "https://nammatn.in"

    static func build(acId: Int?, departmentSlug: String?, departmentName: String,
                      assemblies: [PublicAssemblyBrief], ministers: [PublicMinisterBrief]) -> [AccountabilityLink] {
        var out: [AccountabilityLink] = []
        if let acId, let ac = assemblies.first(where: { $0.id == acId }),
           let url = url("/assemblies/", ac.slug) {
            let name = Loc.pick(ac.name, ac.nameLocal)
            out.append(AccountabilityLink(
                kind: .assembly, captionKey: "Assembly constituency",
                title: ac.acNumber.map { "AC \($0) · \(name)" } ?? name, subtitle: nil, url: url))
        }
        let slug = departmentSlug?.trimmingCharacters(in: .whitespacesAndNewlines).lowercased() ?? ""
        if !slug.isEmpty {
            if let url = url("/departments/", slug, suffix: "/dashboard") {
                out.append(AccountabilityLink(kind: .department, captionKey: "Department public record",
                                              title: departmentName, subtitle: nil, url: url))
            }
            for m in ministers where m.departments.contains(where: {
                $0.slug.trimmingCharacters(in: .whitespacesAndNewlines).lowercased() == slug
            }) {
                guard let url = url("/government/ministers/", m.slug) else { continue }
                out.append(AccountabilityLink(kind: .minister, captionKey: "Minister portfolio",
                                              title: Loc.pick(m.name, m.nameLocal),
                                              subtitle: m.position.map { $0.loc }, url: url))
            }
        }
        return out
    }

    /// Percent-encodes a slug path segment; nil for an empty / unsafe slug.
    private static func url(_ prefix: String, _ slug: String, suffix: String = "") -> URL? {
        let trimmed = slug.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !trimmed.isEmpty, !trimmed.contains("/"),
              let encoded = trimmed.addingPercentEncoding(withAllowedCharacters: .urlPathAllowed) else { return nil }
        return URL(string: webBase + prefix + encoded + suffix)
    }
}
