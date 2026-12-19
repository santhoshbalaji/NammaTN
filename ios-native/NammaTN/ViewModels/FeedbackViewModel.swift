import Foundation

@Observable
@MainActor
final class FeedbackViewModel {
    var category: FeedbackForm.Category = .suggestion
    var rating = 0
    var message = ""
    var allowContact = false
    var isSubmitting = false
    var errorMessage: String?
    var receipt: API.ProductFeedbackReceipt?

    let isSignedIn: Bool
    /// Server feature flag `productFeedback` — the endpoint rejects submissions
    /// while it is off, so the form shows "opening soon" instead.
    let isEnabled: Bool

    private let service: FeedbackService
    /// One key per feedback attempt: a retried submit (lost response) is
    /// de-duplicated server-side; a fresh one is minted after a receipt.
    private var idempotencyKey = UUID()

    init(deps: AppDependencies, isSignedIn: Bool) {
        self.service = deps.feedbackService
        self.isSignedIn = isSignedIn
        self.isEnabled = deps.appConfig.isEnabled("productFeedback")
    }

    var ratingLabel: String {
        let keys = FeedbackForm.ratingLabelKeys
        return keys[min(max(rating, 0), keys.count - 1)].loc
    }

    var characterCount: Int { message.trimmingCharacters(in: .whitespacesAndNewlines).count }

    func submit() async {
        if let key = FeedbackForm.validationErrorKey(rating: rating, message: message) {
            errorMessage = key.loc
            return
        }
        isSubmitting = true
        errorMessage = nil
        defer { isSubmitting = false }
        let request = FeedbackForm.request(
            category: category, rating: rating, message: message,
            locale: LanguagePreference.current, signedIn: isSignedIn,
            allowContact: allowContact, idempotencyKey: idempotencyKey)
        do {
            receipt = try await service.submit(request)
        } catch {
            errorMessage = "We could not send your feedback. Please try again.".loc
        }
    }

    func startAnother() {
        category = .suggestion
        rating = 0
        message = ""
        allowContact = false
        errorMessage = nil
        receipt = nil
        idempotencyKey = UUID()
    }
}
