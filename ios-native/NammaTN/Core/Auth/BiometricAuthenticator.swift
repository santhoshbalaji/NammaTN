import Foundation
import LocalAuthentication

/// Thin wrapper around `LAContext` for the opt-in App Lock feature. Tries Face
/// ID / Touch ID first; `.deviceOwnerAuthentication` (rather than
/// `...WithBiometrics`) means the system automatically falls back to the
/// device passcode when biometrics are unavailable, not enrolled, or fail
/// enough times to be locked out — so a citizen who covers the camera or has no
/// biometrics set up is never locked out of their own reports.
@MainActor
enum BiometricAuthenticator {
    /// Prompts for Face ID / Touch ID / passcode. Returns `true` only on a
    /// successful device-owner authentication. Returns `false` on cancel,
    /// failure, or if authentication simply isn't available on the device —
    /// callers must treat `false` as "keep the shield up", never as success.
    static func authenticate(reason: String) async -> Bool {
        let context = LAContext()
        var error: NSError?
        guard context.canEvaluatePolicy(.deviceOwnerAuthentication, error: &error) else {
            return false
        }
        return await withCheckedContinuation { continuation in
            context.evaluatePolicy(.deviceOwnerAuthentication, localizedReason: reason) { success, _ in
                continuation.resume(returning: success)
            }
        }
    }
}
