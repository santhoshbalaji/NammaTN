import Foundation
import UIKit

enum AuthState: Sendable {
    case loading
    case authenticated(AuthUser)
    case guest
    case unauthenticated
}

extension AuthState {
    /// A guest has no bearer session to expire, so unrelated public-request errors
    /// must not throw them out of the public shell.
    var afterSessionExpiry: AuthState {
        if case .guest = self { return .guest }
        return .unauthenticated
    }
}

@Observable
@MainActor
final class AuthViewModel {
    var state: AuthState = .loading
    var errorMessage: String?

    private let authService: AuthService
    private let api: APIClient
    private let profileService: ProfileService

    init(deps: AppDependencies) {
        self.authService = deps.authService
        self.api         = deps.api
        self.profileService = deps.profileService
        Task { await self.restore() }
        // Wire session-expired callback
        Task {
            await deps.api.setSessionExpired { [weak self] in
                await MainActor.run {
                    guard let self else { return }
                    self.state = self.state.afterSessionExpiry
                }
            }
        }
    }

    var isAuthenticated: Bool {
        if case .authenticated = state { return true }
        return false
    }

    var isResolved: Bool {
        if case .loading = state { return false }
        return true
    }

    var currentUser: AuthUser? {
        if case .authenticated(let u) = state { return u }
        return nil
    }

    func continueAsGuest() {
        errorMessage = nil
        state = .guest
    }

    func requireSignIn() {
        state = .unauthenticated
    }

    func login(email: String, password: String) async {
        errorMessage = nil
        do {
            let user = try await authService.login(email: email, password: password)
            state = .authenticated(user)
        } catch {
            errorMessage = (error as? APIError)?.message ?? error.localizedDescription
        }
    }

    func googleSignIn() async {
        errorMessage = nil
        do {
            let idToken = try await GoogleSignInHelper.shared.signIn()
            let user = try await authService.googleSignIn(idToken: idToken)
            state = .authenticated(user)
        } catch {
            let msg = (error as? APIError)?.message ?? error.localizedDescription
            // User-cancelled the Google sheet — suppress. (TODO: tighten to a typed
            // GIDSignInError.canceled check once iOS can be built — Xcode license.)
            if !msg.lowercased().contains("cancel") {
                errorMessage = msg
            }
        }
    }

    func appleSignIn(identityToken: String, rawNonce: String, fullName: String?) async {
        errorMessage = nil
        do {
            let user = try await authService.appleSignIn(
                identityToken: identityToken, rawNonce: rawNonce, fullName: fullName)
            state = .authenticated(user)
        } catch {
            errorMessage = (error as? APIError)?.message ?? error.localizedDescription
        }
    }

    func logout() async {
        // Stop pushes for this account before the token pair is cleared.
        (UIApplication.shared.delegate as? AppDelegate)?.unregisterPush()
        await authService.logout()
        state = .unauthenticated
    }

    /// Permanently delete the signed-in account, then drop the local session and
    /// return to the login screen. Throws so the UI can surface a failure (and keep
    /// the user signed in) if the server rejects the deletion.
    func deleteAccount() async throws {
        // Stop pushes for this device/account first.
        (UIApplication.shared.delegate as? AppDelegate)?.unregisterPush()
        try await profileService.deleteMyAccount()
        // Account is gone server-side — clear the now-invalid local tokens (no
        // /auth/logout round-trip) and hard-reset to unauthenticated.
        await authService.clearLocalSession()
        state = .unauthenticated
    }

    func updateUser(_ user: AuthUser) {
        state = .authenticated(user)
    }

    private func restore() async {
        do {
            let user = try await authService.currentUser()
            state = .authenticated(user)
        } catch {
            state = .unauthenticated
        }
    }
}

// Extend APIClient to accept the session-expired closure after init
extension APIClient {
    func setSessionExpired(_ callback: @escaping @Sendable () async -> Void) {
        self.onSessionExpired = callback
    }
}
