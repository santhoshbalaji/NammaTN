import Foundation

// Shared GET /home contract (web + Android + iOS implement exactly this — see
// backend's composed, best-effort-per-field response). Every field is present
// on the wire, but we still decode defensively: a field the server dropped
// (older backend, one sub-query failing) resolves to its empty/zero value
// rather than failing the whole decode.

struct HomeNearPulse: Decodable, Sendable {
    let statewideTotal: Int
    let nearTotal: Int
    let nearOpen: Int
    let locationLabel: String?

    enum CodingKeys: String, CodingKey { case statewideTotal, nearTotal, nearOpen, locationLabel }

    init() { statewideTotal = 0; nearTotal = 0; nearOpen = 0; locationLabel = nil }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        statewideTotal = try c.decodeIfPresent(Int.self, forKey: .statewideTotal) ?? 0
        nearTotal      = try c.decodeIfPresent(Int.self, forKey: .nearTotal) ?? 0
        nearOpen       = try c.decodeIfPresent(Int.self, forKey: .nearOpen) ?? 0
        locationLabel  = try c.decodeIfPresent(String.self, forKey: .locationLabel)
    }
}

struct HomeMyOpenIssues: Decodable, Sendable {
    let count: Int
    let items: [Issue]

    enum CodingKeys: String, CodingKey { case count, items }

    init() { count = 0; items = [] }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        count = try c.decodeIfPresent(Int.self, forKey: .count) ?? 0
        items = try c.decodeIfPresent([Issue].self, forKey: .items) ?? []
    }
}

struct HomeLeaderboardEntry: Identifiable, Decodable, Sendable {
    var id: Int { rank }
    let rank: Int
    let name: String
    let points: Int

    enum CodingKeys: String, CodingKey { case rank, name, points }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        rank   = try c.decodeIfPresent(Int.self, forKey: .rank) ?? 0
        name   = try c.decodeIfPresent(String.self, forKey: .name) ?? ""
        points = try c.decodeIfPresent(Int.self, forKey: .points) ?? 0
    }
}

struct HomeTopIssueType: Identifiable, Decodable, Sendable {
    var id: String { categorySlug }
    let categorySlug: String
    let name: String
    let count: Int

    enum CodingKeys: String, CodingKey { case categorySlug, name, count }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        categorySlug = try c.decodeIfPresent(String.self, forKey: .categorySlug) ?? ""
        name         = try c.decodeIfPresent(String.self, forKey: .name) ?? ""
        count        = try c.decodeIfPresent(Int.self, forKey: .count) ?? 0
    }
}

struct HomeRepresentative: Identifiable, Decodable, Sendable {
    var id: String { role + name }
    let role: String
    let name: String
    let party: String?
    let constituency: String?

    enum CodingKeys: String, CodingKey { case role, name, party, constituency }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        role         = try c.decodeIfPresent(String.self, forKey: .role) ?? ""
        name         = try c.decodeIfPresent(String.self, forKey: .name) ?? ""
        party        = try c.decodeIfPresent(String.self, forKey: .party)
        constituency = try c.decodeIfPresent(String.self, forKey: .constituency)
    }
}

/// Mirrors the web civic-module registry entry — a tile in the modules grid.
/// `route` is a web path (e.g. "/hospitals"); the client maps a handful of
/// known-native routes onto in-app screens and opens everything else in an
/// in-app browser.
struct HomeModule: Identifiable, Decodable, Sendable {
    var id: String { key }
    let key: String
    let title: String
    let titleLocal: String?
    let icon: String?
    let route: String
    let enabled: Bool

    enum CodingKeys: String, CodingKey { case key, title, titleLocal, icon, route, enabled }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        key        = try c.decodeIfPresent(String.self, forKey: .key) ?? ""
        title      = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        titleLocal = try c.decodeIfPresent(String.self, forKey: .titleLocal)
        icon       = try c.decodeIfPresent(String.self, forKey: .icon)
        route      = try c.decodeIfPresent(String.self, forKey: .route) ?? ""
        enabled    = try c.decodeIfPresent(Bool.self, forKey: .enabled) ?? true
    }
}

/// The composed GET /home payload. Every field defaults to its empty/zero
/// value so a partially-populated (or entirely missing, pre-rollout backend)
/// response never crashes the decode — the view just renders fewer sections.
struct HomeResponse: Decodable, Sendable {
    let nearPulse: HomeNearPulse
    let recentIssues: [Issue]
    let myOpenIssues: HomeMyOpenIssues
    let leaderboard: [HomeLeaderboardEntry]
    let topIssueTypes: [HomeTopIssueType]
    let representatives: [HomeRepresentative]
    let modules: [HomeModule]

    enum CodingKeys: String, CodingKey {
        case nearPulse, recentIssues, myOpenIssues, leaderboard, topIssueTypes, representatives, modules
    }

    init() {
        nearPulse = HomeNearPulse()
        recentIssues = []
        myOpenIssues = HomeMyOpenIssues()
        leaderboard = []
        topIssueTypes = []
        representatives = []
        modules = []
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        nearPulse       = try c.decodeIfPresent(HomeNearPulse.self, forKey: .nearPulse) ?? HomeNearPulse()
        recentIssues    = try c.decodeIfPresent([Issue].self, forKey: .recentIssues) ?? []
        myOpenIssues    = try c.decodeIfPresent(HomeMyOpenIssues.self, forKey: .myOpenIssues) ?? HomeMyOpenIssues()
        leaderboard     = try c.decodeIfPresent([HomeLeaderboardEntry].self, forKey: .leaderboard) ?? []
        topIssueTypes   = try c.decodeIfPresent([HomeTopIssueType].self, forKey: .topIssueTypes) ?? []
        representatives = try c.decodeIfPresent([HomeRepresentative].self, forKey: .representatives) ?? []
        modules         = try c.decodeIfPresent([HomeModule].self, forKey: .modules) ?? []
    }
}
