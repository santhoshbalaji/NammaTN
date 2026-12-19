import CryptoKit
import Foundation

/// Nonce utilities for "Sign in with Apple". The raw nonce is sent to our backend;
/// its SHA-256 is set on the Apple request and echoed back in the token's `nonce`
/// claim, which the backend re-derives and compares (replay protection).
enum AppleSignInHelper {

    /// A cryptographically-random URL-safe nonce. Swift's default RNG draws from a
    /// secure source on Apple platforms.
    static func randomNonce(length: Int = 32) -> String {
        let charset = Array("0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz-._")
        return String((0..<length).map { _ in charset.randomElement()! })
    }

    /// Lowercase hex SHA-256 of the input (the encoding Apple expects on the request
    /// nonce and the form the backend compares against).
    static func sha256(_ input: String) -> String {
        SHA256.hash(data: Data(input.utf8)).map { String(format: "%02x", $0) }.joined()
    }
}
