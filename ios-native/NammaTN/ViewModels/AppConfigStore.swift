import Foundation

// Observable holder for the backend app-config. Fetched once on launch (and again
// after sign-in). Views read `featureFlags` to gate optional features and the root
// view observes `upgradeRequired` to present the blocking "please update" screen.
@Observable
@MainActor
final class AppConfigStore {
    private(set) var config: API.AppConfig?
    private(set) var featureFlags: [String: Bool] = [:]

    private let service: AppConfigService

    init(service: AppConfigService) {
        self.service = service
    }

    /// True when this build is below the server's minimum supported version and
    /// must be updated before it can be used.
    var upgradeRequired: Bool { config?.upgradeRequired == true }

    /// True when a newer build exists but the current one still works.
    var upgradeAvailable: Bool { config?.upgradeAvailable == true }

    /// Convenience flag lookup — defaults to `false` for unknown / unfetched flags.
    func isEnabled(_ flag: String) -> Bool { featureFlags[flag] ?? false }

    func refresh() async {
        guard let cfg = try? await service.fetch() else { return }
        config = cfg
        featureFlags = cfg.featureFlags ?? [:]
    }
}
