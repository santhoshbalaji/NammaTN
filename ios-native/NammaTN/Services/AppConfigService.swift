import Foundation

// Fetches the per-platform app configuration the backend serves at GET /app-config.
// The server reads X-Client-Type ("ios") + X-Client-Version (set in APIClient) and
// returns whether this build must / may upgrade, plus a feature-flag map the UI
// can gate optional features on.
struct AppConfigService: Sendable {
    private let api: APIClient

    init(api: APIClient) { self.api = api }

    func fetch() async throws -> API.AppConfig {
        try await api.get(APIEndpoints.getAppConfig.path)
    }
}
