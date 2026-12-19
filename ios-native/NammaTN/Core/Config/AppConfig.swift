import Foundation

enum AppConfig {
    static var apiBaseURL: URL {
        let plist = Bundle.main.infoDictionary?["API_BASE_URL"] as? String ?? ""
        let resolved = plist.isEmpty ? "http://localhost:8080/api/v1" : plist
        return URL(string: resolved)!
    }

    /// Capability gates for features that depend on Apple Developer Program
    /// provisioning. Enabled (2026-06-28) now that the paid Apple team
    /// is in place and the matching entitlements
    /// (NammaTN.entitlements) / capabilities (project.yml) are restored. Apple
    /// sign-in is native (no Services ID needed); push still requires the APNs .p8
    /// key + topic to be set on the backend before deliveries actually flow.
    enum Features {
        /// Sign in with Apple — native flow on iOS, verified server-side against the
        /// app's bundle ID (in.nammatn.ios). Required by App Store Review Guideline
        /// 4.8 whenever a third-party login (Google) is offered.
        static let appleSignIn = true

        /// APNs push registration. When true the app requests notification
        /// permission after auth and registers its device token with the backend
        /// (POST /devices). Deliveries only flow once the backend has the APNs key
        /// (APNS_KEY_P8 / APNS_KEY_ID / APNS_TEAM_ID / APNS_TOPIC) configured.
        static let pushNotifications = true
    }
}
