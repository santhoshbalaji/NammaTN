import Foundation
import SwiftUI

// Runtime-correct localization lookup.
//
// SwiftUI's `Text("key")` honours `environment(\.locale)`, but `String(localized:)`
// resolves against the app's *bundle* localization at call time and ignores the
// SwiftUI environment. To make the in-app English ⇄ தமிழ் toggle flip BOTH paths
// live, we resolve strings against the `.lproj` bundle for the currently-chosen
// language (read from @AppStorage). The whole view tree is rebuilt on toggle
// (`.id(languageCode)` in NammaTNApp), so these re-resolve against the new bundle.
enum Loc {
    /// Bundle for the persisted language choice, falling back to the main bundle.
    static func bundle() -> Bundle {
        let code = UserDefaults.standard.string(forKey: LanguagePreference.storageKey)
            ?? LanguagePreference.default
        guard let path = Bundle.main.path(forResource: code, ofType: "lproj"),
              let b = Bundle(path: path) else {
            return .main
        }
        return b
    }

    /// Mirrors the web app's `i18n.pick(label, labelLocal)` — for server-provided
    /// strings (not in the static dictionary), prefer the Tamil variant when the
    /// active language is Tamil and one is present, else fall back to the English value.
    static func pick(_ value: String, _ localValue: String?) -> String {
        let code = UserDefaults.standard.string(forKey: LanguagePreference.storageKey)
            ?? LanguagePreference.default
        if code == "ta", let localValue, !localValue.isEmpty { return localValue }
        return value
    }
}

extension String {
    /// Localized lookup against the active-language bundle. The English string is
    /// the key (matching the web app's English-as-key dictionary). `String(localized:)`
    /// returns the table value for the resolved bundle.
    var loc: String {
        String(localized: String.LocalizationValue(self), bundle: Loc.bundle())
    }
}
