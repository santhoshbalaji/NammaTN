import Foundation

// Whether the citizen has opted into biometric/passcode app-lock. Persisted with
// @AppStorage (mirrors LanguagePreference's pattern) and read by PrivacyShieldView
// to decide whether to keep the shield up on foreground until authentication
// succeeds. Off by default — this is an opt-in hardening feature, not a default
// gate, so it never surprises a citizen who just wants to check a report quickly.
enum AppLockSetting {
    static let storageKey = "in.nammatn.app_lock_enabled"
    static let `default` = false
}
