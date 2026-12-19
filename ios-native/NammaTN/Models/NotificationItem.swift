import Foundation

struct NotificationItem: Identifiable, Decodable, Sendable {
    let id: Int
    let type: String
    let title: String
    let body: String
    /// Tamil copy (optional) — shown instead of title/body when the app UI
    /// language is Tamil; English is the fallback.
    let titleTa: String?
    let bodyTa: String?
    let issueId: Int?
    let actorName: String?
    let read: Bool
    let createdAt: Date?

    enum CodingKeys: String, CodingKey {
        case id, type, title, body, titleTa, bodyTa, issueId, actorName, read, createdAt
    }

    /// Title in the current UI language (Tamil when available, else English).
    var displayTitle: String { Loc.pick(title, titleTa) }
    /// Body in the current UI language (Tamil when available, else English).
    var displayBody: String { Loc.pick(body, bodyTa) }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id        = try c.decode(Int.self, forKey: .id)
        type      = try c.decodeIfPresent(String.self, forKey: .type) ?? ""
        title     = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        body      = try c.decodeIfPresent(String.self, forKey: .body) ?? ""
        titleTa   = try c.decodeIfPresent(String.self, forKey: .titleTa)
        bodyTa    = try c.decodeIfPresent(String.self, forKey: .bodyTa)
        issueId   = try c.decodeIfPresent(Int.self, forKey: .issueId)
        actorName = try c.decodeIfPresent(String.self, forKey: .actorName)
        read      = try c.decodeIfPresent(Bool.self, forKey: .read) ?? false
        if let raw = try c.decodeIfPresent(String.self, forKey: .createdAt) {
            createdAt = ISO8601DateFormatter().date(from: raw)
        } else { createdAt = nil }
    }
}
