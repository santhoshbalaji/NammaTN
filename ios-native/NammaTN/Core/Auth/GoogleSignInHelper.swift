import GoogleSignIn
import UIKit

/// Wraps GIDSignIn for use from async/await SwiftUI contexts.
@MainActor
final class GoogleSignInHelper {

    static let shared = GoogleSignInHelper()

    private init() {
        GIDSignIn.sharedInstance.configuration = GIDConfiguration(
            clientID: "875300393873-lmpglccpl03gv6ahn4d5csk6uuvb998n.apps.googleusercontent.com"
        )
    }

    /// Presents the Google sign-in sheet and returns the user's ID token string.
    func signIn() async throws -> String {
        guard let windowScene = UIApplication.shared.connectedScenes
            .compactMap({ $0 as? UIWindowScene }).first,
              let rootVC = windowScene.keyWindow?.rootViewController else {
            throw GoogleAuthError.noRootViewController
        }

        let result = try await GIDSignIn.sharedInstance.signIn(withPresenting: rootVC)
        guard let idToken = result.user.idToken?.tokenString else {
            throw GoogleAuthError.noIDToken
        }
        return idToken
    }

    /// Handles the callback URL after the Google OAuth redirect (call from onOpenURL).
    func handle(_ url: URL) {
        GIDSignIn.sharedInstance.handle(url)
    }

    /// Restores a previously signed-in Google session (optional — we use our own tokens).
    func restorePreviousSignIn() async {
        try? await GIDSignIn.sharedInstance.restorePreviousSignIn()
    }

    enum GoogleAuthError: LocalizedError {
        case noRootViewController
        case noIDToken

        var errorDescription: String? {
            switch self {
            case .noRootViewController: return "Could not find the app window."
            case .noIDToken: return "Google did not return an ID token."
            }
        }
    }
}
