import Foundation

struct ReputationStats: Decodable, Sendable {
    let reportsFiled: Int
    let reportsVerified: Int
    let reportsResolved: Int
    let votesCast: Int
    let updatesPosted: Int
    let currentStreak: Int
    let longestStreak: Int

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        reportsFiled   = try c.decodeIfPresent(Int.self, forKey: .reportsFiled) ?? 0
        reportsVerified = try c.decodeIfPresent(Int.self, forKey: .reportsVerified) ?? 0
        reportsResolved = try c.decodeIfPresent(Int.self, forKey: .reportsResolved) ?? 0
        votesCast      = try c.decodeIfPresent(Int.self, forKey: .votesCast) ?? 0
        updatesPosted  = try c.decodeIfPresent(Int.self, forKey: .updatesPosted) ?? 0
        currentStreak  = try c.decodeIfPresent(Int.self, forKey: .currentStreak) ?? 0
        longestStreak  = try c.decodeIfPresent(Int.self, forKey: .longestStreak) ?? 0
    }
    enum CodingKeys: String, CodingKey {
        case reportsFiled, reportsVerified, reportsResolved, votesCast, updatesPosted, currentStreak, longestStreak
    }
}

struct BadgeStatus: Identifiable, Decodable, Sendable {
    var id: String { slug }
    let slug: String
    let label: String
    let criteria: String
    let earned: Bool
    let awardedAt: Date?

    enum CodingKeys: String, CodingKey { case slug, label, criteria, earned, awardedAt }
    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        slug      = try c.decodeIfPresent(String.self, forKey: .slug) ?? ""
        label     = try c.decodeIfPresent(String.self, forKey: .label) ?? ""
        criteria  = try c.decodeIfPresent(String.self, forKey: .criteria) ?? ""
        earned    = try c.decodeIfPresent(Bool.self, forKey: .earned) ?? false
        if let raw = try c.decodeIfPresent(String.self, forKey: .awardedAt) {
            awardedAt = ISO8601DateFormatter().date(from: raw)
        } else { awardedAt = nil }
    }
}

struct Reputation: Decodable, Sendable {
    let points: Int
    let level: String
    let nextLevel: String?
    let nextLevelPoints: Int?
    let stats: ReputationStats
    let allBadges: [BadgeStatus]
    let leaderboardOptIn: Bool

    var levelProgress: Double {
        guard let target = nextLevelPoints, target > 0 else { return 1 }
        return min(1, Double(points) / Double(target))
    }

    enum CodingKeys: String, CodingKey {
        case points, level, nextLevel, nextLevelPoints, stats, allBadges, leaderboardOptIn
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        points          = try c.decodeIfPresent(Int.self, forKey: .points) ?? 0
        level           = try c.decodeIfPresent(String.self, forKey: .level) ?? "Citizen"
        nextLevel       = try c.decodeIfPresent(String.self, forKey: .nextLevel)
        nextLevelPoints = try c.decodeIfPresent(Int.self, forKey: .nextLevelPoints)
        stats           = try c.decodeIfPresent(ReputationStats.self, forKey: .stats) ?? ReputationStats(from: decoder)
        allBadges       = try c.decodeIfPresent([BadgeStatus].self, forKey: .allBadges) ?? []
        leaderboardOptIn = try c.decodeIfPresent(Bool.self, forKey: .leaderboardOptIn) ?? false
    }
}

struct LeaderboardEntry: Identifiable, Decodable, Sendable {
    var id: Int { rank ?? 0 }
    let displayName: String
    let points: Int
    let level: String
    let rank: Int?

    enum CodingKeys: String, CodingKey { case displayName, name, points, level, rank }
    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        displayName = try (try? c.decode(String.self, forKey: .displayName)) ?? c.decode(String.self, forKey: .name)
        points = try c.decodeIfPresent(Int.self, forKey: .points) ?? 0
        level  = try c.decodeIfPresent(String.self, forKey: .level) ?? ""
        rank   = try c.decodeIfPresent(Int.self, forKey: .rank)
    }
}
