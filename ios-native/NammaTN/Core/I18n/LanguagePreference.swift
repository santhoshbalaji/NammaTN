import Foundation
import SwiftUI

// Runtime language override for the app (English ⇄ தமிழ்), persisted with
// @AppStorage — mirrors the web app's localStorage-backed toggle. Setting the
// environment `\.locale` to the chosen language makes every `String(localized:)`
// (resolved against Localizable.xcstrings) re-render in that language without an
// app restart.
enum LanguagePreference {
    static let storageKey = "in.nammatn.app_language"

    /// Default to the system language when it is Tamil, otherwise English.
    static var `default`: String {
        let preferred = Locale.preferredLanguages.first ?? "en"
        return preferred.hasPrefix("ta") ? "ta" : "en"
    }

    /// The active UI language code ("en" | "ta") — the persisted choice, else the
    /// system-derived default. Sent to the backend (push locale, feedback).
    static var current: String {
        let code = UserDefaults.standard.string(forKey: storageKey) ?? `default`
        return code == "ta" ? "ta" : "en"
    }

    static func locale(for code: String) -> Locale {
        Locale(identifier: code)
    }

    /// All selectable languages, in display order.
    static let all: [(code: String, label: String)] = [
        ("en", "English"),
        ("ta", "தமிழ்"),
    ]

    static func nextCode(after code: String) -> String {
        code == "ta" ? "en" : "ta"
    }
}
