import Foundation

/// User-generated-content safeguards required by App Store Review Guideline 1.2:
/// report objectionable content, and block / unblock another citizen. Talks to the
/// backend moderation endpoints (see backend/internal/handler/moderation.go).
struct ModerationService: Sendable {
    private let api: APIClient

    init(api: APIClient) { self.api = api }

    /// The user-generated surfaces a citizen can report.
    enum Target: String {
        case issue
        case proposal
        case consultationResponse = "consultation_response"
        /// A citizen's X post linked on an issue's X timeline (targetId = item id).
        case xPost = "x_post"
        /// An official's X reply recorded on an issue's X timeline.
        case xResponse = "x_response"
    }

    /// Reason codes accepted by POST /flags. Raw values must match the backend's
    /// validFlagReason set exactly.
    enum Reason: String, CaseIterable, Identifiable {
        case spam
        case harassment
        case hateOrAbuse = "hate_or_abuse"
        case misinformation
        case personalInfo = "personal_info"
        case other

        var id: String { rawValue }

        var label: String {
            switch self {
            case .spam:           return "Spam or scam".loc
            case .harassment:     return "Harassment or bullying".loc
            case .hateOrAbuse:    return "Hate or abusive content".loc
            case .misinformation: return "False or misleading".loc
            case .personalInfo:   return "Shares someone's private information".loc
            case .other:          return "Something else".loc
            }
        }
    }

    /// Flag a piece of content for staff review. Idempotent server-side.
    func flag(target: Target, targetId: String, reason: Reason, note: String) async throws {
        struct Req: Encodable {
            let targetType: String
            let targetId: String
            let reason: String
            let note: String
        }
        let _: EmptyResponse = try await api.post(
            APIEndpoints.flagContent.path,
            body: Req(targetType: target.rawValue, targetId: targetId, reason: reason.rawValue, note: note))
    }

    /// The ids the signed-in user has blocked, so clients can hide those authors.
    func blockedUserIDs() async throws -> [String] {
        struct Resp: Decodable { let blockedUserIds: [String] }
        let r: Resp = try await api.get(APIEndpoints.listMyBlocks.path)
        return r.blockedUserIds
    }

    func block(userID: String) async throws {
        let _: EmptyResponse = try await api.post(substituteID(APIEndpoints.blockUser.path, id: userID))
    }

    func unblock(userID: String) async throws {
        let _: EmptyResponse = try await api.delete(substituteID(APIEndpoints.unblockUser.path, id: userID))
    }

    private func substituteID(_ template: String, id: String) -> String {
        template.replacingOccurrences(of: "{id}", with: id)
    }

    private struct EmptyResponse: Decodable {}
}
