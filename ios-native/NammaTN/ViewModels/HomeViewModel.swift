import Foundation

/// Loads the composed GET /home payload rendered as header sections above the
/// feed. Independent of `FeedViewModel` on purpose — the home sections are
/// best-effort and must never block or fail the feed load below them, so a
/// failure here just leaves `home` at its empty default (every section
/// individually decides whether it has anything to show).
@Observable
@MainActor
final class HomeViewModel {
    private(set) var home = HomeResponse()
    private(set) var isLoading = false
    private(set) var hasLoaded = false

    private let homeService: HomeService

    init(deps: AppDependencies) {
        self.homeService = deps.homeService
    }

    func load(acId: Int? = nil, districtId: Int? = nil) async {
        isLoading = true
        defer { isLoading = false; hasLoaded = true }
        do {
            home = try await homeService.home(acId: acId, districtId: districtId)
        } catch {
            // Best-effort surface — an older backend without /home yet, or a
            // network blip, just means no home sections render this load.
            // The feed underneath is unaffected.
        }
    }
}
