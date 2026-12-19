import Foundation

struct AuthService: Sendable {
    private let api: APIClient
    private let tokenStore: TokenStore

    init(api: APIClient, tokenStore: TokenStore) {
        self.api = api
        self.tokenStore = tokenStore
    }

    func login(email: String, password: String) async throws -> AuthUser {
        let res: AuthResponse = try await api.post("/auth/login", body: [
            "email": email, "password": password
        ])
        await tokenStore.save(access: res.accessToken, refresh: res.refreshToken)
        return res.user
    }

    func currentUser() async throws -> AuthUser {
        try await api.get("/auth/me")
    }

    func googleSignIn(idToken: String) async throws -> AuthUser {
        struct Req: Encodable { let idToken: String }
        let res: AuthResponse = try await api.post("/auth/google", body: Req(idToken: idToken))
        await tokenStore.save(access: res.accessToken, refresh: res.refreshToken)
        return res.user
    }

    func appleSignIn(identityToken: String, rawNonce: String, fullName: String?) async throws -> AuthUser {
        // The backend reads the email from the verified token; only the full name
        // (first-authorization only) and the raw nonce come from the client.
        struct Req: Encodable {
            let identityToken: String
            let rawNonce: String
            let fullName: String?
        }
        let res: AuthResponse = try await api.post("/auth/apple", body: Req(
            identityToken: identityToken, rawNonce: rawNonce, fullName: fullName))
        await tokenStore.save(access: res.accessToken, refresh: res.refreshToken)
        return res.user
    }

    func logout() async {
        try? await api.post("/auth/logout", body: EmptyBody()) as EmptyResponse
        await tokenStore.clear()
    }

    /// Clear the local token pair only — no server round-trip. Used after the
    /// account has already been deleted server-side (its tokens are now invalid).
    func clearLocalSession() async {
        await tokenStore.clear()
    }

    private struct EmptyBody: Encodable {}
    private struct EmptyResponse: Decodable {}
}
