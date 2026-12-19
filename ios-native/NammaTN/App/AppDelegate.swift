import UIKit
import UserNotifications

// UIKit application delegate bridged into the SwiftUI lifecycle via
// @UIApplicationDelegateAdaptor. It owns the APNs lifecycle:
//   • requestPushAuthorization() — called once the user is authenticated.
//   • didRegisterForRemoteNotificationsWithDeviceToken — hex-encodes the token and
//     registers it with the backend (POST /devices).
//   • userNotificationCenter(_:didReceive:) — reads userInfo["issueId"] and hands
//     it to AppDependencies so the shell can route to that issue (same path the
//     in-app deep links use).
@MainActor
final class AppDelegate: NSObject, UIApplicationDelegate, UNUserNotificationCenterDelegate {
    // Injected by NammaTNApp once the SwiftUI-owned dependency graph exists.
    var deps: AppDependencies? {
        didSet {
            routeColdLaunchIfReady()
            // Flush a Universal Link captured by SceneDelegate during cold launch,
            // now that the SwiftUI dependency graph exists to route it.
            if let deps { LaunchDeepLink.drain(into: deps) }
        }
    }

    /// Hex APNs token from the most recent successful registration, kept so we can
    /// unregister it on logout.
    private var lastDeviceToken: String?

    func application(
        _ application: UIApplication,
        didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]? = nil
    ) -> Bool {
        UNUserNotificationCenter.current().delegate = self
        UNUserNotificationCenter.current().setNotificationCategories(Self.notificationCategories)
        // Cold-launch from a notification tap: route once deps are wired.
        if let payload = launchOptions?[.remoteNotification] as? [AnyHashable: Any],
           let link = DeepLink.parse(pushUserInfo: payload) {
            pendingColdLaunchLink = link
        }
        return true
    }

    // MARK: - Notification categories / actions

    /// Category identifier the backend stamps on a verification push (`aps.category`)
    /// so the notification banner offers Confirm + View actions without opening the app.
    static let verificationCategoryId = "VERIFICATION"
    static let confirmActionId = "CONFIRM_ACTION"
    static let viewActionId = "VIEW_ACTION"

    private static var notificationCategories: Set<UNNotificationCategory> {
        let confirm = UNNotificationAction(
            identifier: confirmActionId,
            title: "Confirm".loc,
            options: [.authenticationRequired]
        )
        let view = UNNotificationAction(
            identifier: viewActionId,
            title: "View".loc,
            options: [.foreground]
        )
        let verification = UNNotificationCategory(
            identifier: verificationCategoryId,
            actions: [confirm, view],
            intentIdentifiers: [],
            options: []
        )
        return [verification]
    }

    // Route every new scene through SceneDelegate so it can read COLD-LAUNCH
    // Universal Links from `connectionOptions.userActivities` (the only place they
    // are delivered at launch). SceneDelegate does not own a window — SwiftUI's
    // WindowGroup still renders the UI.
    func application(
        _ application: UIApplication,
        configurationForConnecting connectingSceneSession: UISceneSession,
        options: UIScene.ConnectionOptions
    ) -> UISceneConfiguration {
        let config = UISceneConfiguration(name: nil, sessionRole: connectingSceneSession.role)
        config.delegateClass = SceneDelegate.self
        return config
    }

    /// Holds a route parsed from a cold-launch payload until `deps` is set.
    private var pendingColdLaunchLink: DeepLink? {
        didSet { routeColdLaunchIfReady() }
    }

    /// Call after authentication: ask for permission, then register with APNs.
    /// No-op until APNs is provisioned (AppConfig.Features.pushNotifications) so we
    /// never prompt for notifications we can't yet deliver.
    func requestPushAuthorization() {
        guard AppConfig.Features.pushNotifications else { return }
        Task { @MainActor in
            let center = UNUserNotificationCenter.current()
            let granted = (try? await center.requestAuthorization(options: [.alert, .sound, .badge])) ?? false
            if granted {
                UIApplication.shared.registerForRemoteNotifications()
            }
        }
    }

    // MARK: - APNs registration

    func application(
        _ application: UIApplication,
        didRegisterForRemoteNotificationsWithDeviceToken deviceToken: Data
    ) {
        let hexToken = deviceToken.map { String(format: "%02x", $0) }.joined()
        lastDeviceToken = hexToken
        let locale = LanguagePreference.current
        Task { [weak self] in
            try? await self?.deps?.devicesService.register(token: hexToken, locale: locale)
        }
    }

    /// The in-app language changed (English ⇄ தமிழ்). Re-register the existing push
    /// token with the new locale so server-sent notifications follow the UI
    /// language. No-op until a token exists (not signed in / not yet registered).
    func languageDidChange() {
        guard let token = lastDeviceToken, let deps else { return }
        let locale = LanguagePreference.current
        Task { try? await deps.devicesService.register(token: token, locale: locale) }
    }

    /// Unregister the current device token on logout so a signed-out user stops
    /// receiving pushes for this account.
    func unregisterPush() {
        guard let token = lastDeviceToken, let deps else { return }
        Task { try? await deps.devicesService.unregister(token: token) }
    }

    func application(
        _ application: UIApplication,
        didFailToRegisterForRemoteNotificationsWithError error: Error
    ) {
        // Expected on the simulator / without a provisioning profile. Non-fatal.
        print("[NammaTN] APNs registration failed: \(error.localizedDescription)")
    }

    // MARK: - Notification handling

    // Show banners while the app is in the foreground too.
    // `nonisolated` because the protocol requirement is non-isolated and its
    // parameters (UNUserNotificationCenter / UNNotification) aren't Sendable — we
    // don't touch main-actor state here, so just return the options.
    nonisolated func userNotificationCenter(
        _ center: UNUserNotificationCenter,
        willPresent notification: UNNotification
    ) async -> UNNotificationPresentationOptions {
        [.banner, .sound, .badge]
    }

    // User tapped a notification, or a Confirm/View action button on it. Extract
    // the Sendable issueId + action identifier from the non-Sendable response
    // synchronously, then hop to the main actor to act on AppDependencies.
    nonisolated func userNotificationCenter(
        _ center: UNUserNotificationCenter,
        didReceive response: UNNotificationResponse
    ) async {
        // Every push type (verification, follow-up, resolved, x_escalation_due,
        // x_official_response, …) carries `issueId`; a non-issue route may carry
        // a `url` instead (see DeepLink.parse(pushUserInfo:)).
        let link = DeepLink.parse(pushUserInfo: response.notification.request.content.userInfo)
        guard let link else { return }
        switch (response.actionIdentifier, link) {
        case (Self.confirmActionId, .issue(let issueId, _)):
            // Confirm inline — vote directly, no need to open the app or route
            // anywhere. Best-effort: the user can still confirm from the issue
            // detail screen if this silently fails (e.g. offline).
            let issuesService = await MainActor.run { self.deps?.issuesService }
            guard let issuesService else { return }
            _ = try? await issuesService.vote(id: issueId, gate: "report", value: "confirm")
        default:
            // Default tap, or the explicit "View" action — open the issue detail
            // (same path as the in-app deep links).
            await MainActor.run {
                self.deps?.route(link)
            }
        }
    }

    // MARK: - Helpers

    private func routeColdLaunchIfReady() {
        guard let link = pendingColdLaunchLink, let deps else { return }
        deps.route(link)
        pendingColdLaunchLink = nil
    }

    /// Parse an https Universal Link path (/issues/<id>, /issue/<id> or the X
    /// share-card /i/<id>) to an issue id. Report links return nil here — use
    /// `DeepLink.parse(webURL:)` for the full route.
    nonisolated static func issueId(fromWebURL url: URL) -> Int? {
        if case .issue(let id, _) = DeepLink.parse(webURL: url) { return id }
        return nil
    }

    /// The push payload may encode issueId as a number or a string.
    nonisolated static func issueId(from userInfo: [AnyHashable: Any]) -> Int? {
        DeepLink.issueId(from: userInfo)
    }
}
