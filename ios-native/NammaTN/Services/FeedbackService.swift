import Foundation

/// Private product feedback to the NammaTN team (PR #167). This is NOT a civic
/// grievance and is never routed to a department, Minister or MLA. Anonymous or
/// signed-in (the bearer token, when present, links it to the account).
/// Backend: POST /feedback (feature-flagged by `productFeedback`).
struct FeedbackService: Sendable {
    private let api: APIClient

    init(api: APIClient) { self.api = api }

    func submit(_ request: API.ProductFeedbackCreateRequest) async throws -> API.ProductFeedbackReceipt {
        try await api.post(APIEndpoints.createProductFeedback.path, body: request)
    }
}

/// Pure validation + request building for the feedback form (mirrors the web
/// FeedbackComponent and the backend handler limits).
enum FeedbackForm {
    static let minLength = 5
    static let maxLength = 4000
    static let pagePath = "/profile"

    enum Category: String, CaseIterable, Identifiable, Sendable {
        case bug, suggestion, content_correction, accessibility, other
        var id: String { rawValue }

        /// English keys — the same labels/hints as the web feedback page.
        var labelKey: String {
            switch self {
            case .bug:                return "Something is broken"
            case .suggestion:         return "An idea"
            case .content_correction: return "Content correction"
            case .accessibility:      return "Accessibility"
            case .other:              return "Something else"
            }
        }

        var hintKey: String {
            switch self {
            case .bug:                return "A page or action did not work"
            case .suggestion:         return "A way NammaTN could work better"
            case .content_correction: return "Information looks wrong or outdated"
            case .accessibility:      return "Something is difficult to see or use"
            case .other:              return "Anything that does not fit above"
            }
        }
    }

    /// Rating labels 0…5, English keys (index 0 = nothing chosen yet).
    static let ratingLabelKeys = ["Choose a rating", "Very difficult", "Difficult", "Okay", "Good", "Excellent"]

    /// Returns the English key of the first validation error, or nil when valid.
    /// Length is counted in characters (grapheme clusters), as the web does with
    /// `Array.from(message).length`.
    static func validationErrorKey(rating: Int, message: String) -> String? {
        if rating < 1 || rating > 5 { return "Please choose a rating." }
        let count = message.trimmingCharacters(in: .whitespacesAndNewlines).count
        if count < minLength { return "Please share at least a few words." }
        if count > maxLength { return "Please keep your feedback under 4,000 characters." }
        return nil
    }

    static func request(category: Category, rating: Int, message: String, locale: String,
                        signedIn: Bool, allowContact: Bool, idempotencyKey: UUID) -> API.ProductFeedbackCreateRequest {
        API.ProductFeedbackCreateRequest(
            category: category.rawValue,
            rating: rating,
            message: message.trimmingCharacters(in: .whitespacesAndNewlines),
            pagePath: pagePath,
            locale: locale == "ta" ? "ta" : "en",
            allowContact: signedIn && allowContact,
            idempotencyKey: idempotencyKey.uuidString.lowercased(),
            website: nil
        )
    }
}
