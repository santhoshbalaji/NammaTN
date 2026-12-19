import Foundation

struct AuthTokens: Decodable {
    let accessToken: String
    let refreshToken: String
}

struct AuthUser: Decodable, Sendable {
    let id: String
    let email: String
    let displayName: String
    let avatarUrl: String?
    let roles: [String]
    let districtName: String?
    let talukName: String?
    let villageName: String?
    let assemblyConstituencyName: String?

    var isAdmin: Bool { roles.contains("admin") }

    var initials: String {
        let name = displayName.trimmingCharacters(in: .whitespaces)
        guard !name.isEmpty else { return email.first.map { String($0).uppercased() } ?? "?" }
        let parts = name.components(separatedBy: .whitespaces).filter { !$0.isEmpty }
        guard !parts.isEmpty else { return "?" }
        if parts.count == 1 { return String(parts[0].prefix(1)).uppercased() }
        return (String(parts[0].prefix(1)) + String(parts.last!.prefix(1))).uppercased()
    }

    var locationLabel: String? {
        let parts = [villageName, talukName, districtName].compactMap { $0?.isEmpty == false ? $0 : nil }
        return parts.isEmpty ? nil : parts.prefix(2).joined(separator: ", ")
    }

    enum CodingKeys: String, CodingKey {
        case id, email, displayName, avatarUrl, roles
        case districtName, talukName, villageName, assemblyConstituencyName
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id          = try (try? c.decode(Int.self, forKey: .id)).map { String($0) }
                      ?? c.decode(String.self, forKey: .id)
        email       = try c.decodeIfPresent(String.self, forKey: .email) ?? ""
        displayName = try c.decodeIfPresent(String.self, forKey: .displayName) ?? ""
        avatarUrl   = try c.decodeIfPresent(String.self, forKey: .avatarUrl)
        roles       = try c.decodeIfPresent([String].self, forKey: .roles) ?? []
        districtName  = try c.decodeIfPresent(String.self, forKey: .districtName)
        talukName     = try c.decodeIfPresent(String.self, forKey: .talukName)
        villageName   = try c.decodeIfPresent(String.self, forKey: .villageName)
        assemblyConstituencyName = try c.decodeIfPresent(String.self, forKey: .assemblyConstituencyName)
    }
}

struct AuthResponse: Decodable {
    let accessToken: String
    let refreshToken: String
    let user: AuthUser
}
