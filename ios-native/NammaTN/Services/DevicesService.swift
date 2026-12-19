import Foundation

// Registers / unregisters this device's APNs token with the backend so it can
// deliver push notifications (issue verified, followed-up, resolved, …).
// Backend: POST /devices {platform:"ios", token, locale}  ·  DELETE /devices {token}
// Auth is required, so these are only called once the user is signed in.
struct DevicesService: Sendable {
    private let api: APIClient

    init(api: APIClient) { self.api = api }

    /// Registers (or re-registers) the token. `locale` ("en" | "ta") is the app's
    /// current UI language, so the backend sends push copy in that language;
    /// re-registering the same token with a new locale updates it in place.
    func register(token: String, locale: String) async throws {
        let body = API.DeviceRegistration(platform: APIClient.clientType, token: token, locale: locale)
        let _: EmptyResponse = try await api.post(APIEndpoints.postDevices.path, body: body)
    }

    func unregister(token: String) async throws {
        // DELETE carries a body here; APIClient.delete has no body param, so send
        // it through the generic sender via a tiny passthrough.
        let _: EmptyResponse = try await api.deleteWithBody(
            APIEndpoints.deleteDevices.path,
            body: TokenBody(token: token)
        )
    }

    private struct TokenBody: Encodable { let token: String }
    private struct EmptyResponse: Decodable {}
}
