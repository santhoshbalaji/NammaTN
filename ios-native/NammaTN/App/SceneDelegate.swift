import UIKit

// Captures incoming Universal Links at the SCENE level. This is the only reliable
// place to read a COLD-LAUNCH universal link in a SwiftUI lifecycle app: at launch
// the link arrives in `connectionOptions.userActivities` here — it reaches NEITHER
// the app delegate's `continue` NOR SwiftUI's `.onContinueUserActivity`.
//
// We deliberately do NOT create or assign a `window`: SwiftUI's `WindowGroup` still
// owns and renders the UI. This delegate only forwards the URL into the app's
// dependency graph (via LaunchDeepLink), so adding it does not change what's drawn.
final class SceneDelegate: UIResponder, UIWindowSceneDelegate {
    func scene(_ scene: UIScene, willConnectTo session: UISceneSession,
               options connectionOptions: UIScene.ConnectionOptions) {
        for activity in connectionOptions.userActivities
        where activity.activityType == NSUserActivityTypeBrowsingWeb {
            if let url = activity.webpageURL { LaunchDeepLink.deliver(url) }
        }
    }

    // Universal Link tapped while the app is already running (warm).
    func scene(_ scene: UIScene, continue userActivity: NSUserActivity) {
        guard userActivity.activityType == NSUserActivityTypeBrowsingWeb,
              let url = userActivity.webpageURL else { return }
        LaunchDeepLink.deliver(url)
    }
}

// Bridges a scene-level Universal Link into the SwiftUI-owned AppDependencies.
@MainActor
enum LaunchDeepLink {
    /// Holds a URL that arrived before AppDependencies existed (cold launch), until
    /// AppDelegate.deps is wired and `drain(into:)` flushes it.
    static var pending: URL?

    static func deliver(_ url: URL) {
        if let deps = (UIApplication.shared.delegate as? AppDelegate)?.deps {
            route(url, into: deps)
        } else {
            pending = url
        }
    }

    static func drain(into deps: AppDependencies) {
        guard let url = pending else { return }
        pending = nil
        route(url, into: deps)
    }

    /// Routes `/issues/{id}`, `/i/{id}` (X share links) and `/report?…` (pre-filled
    /// report) — see `DeepLink.parse(webURL:)`.
    private static func route(_ url: URL, into deps: AppDependencies) {
        if let link = DeepLink.parse(webURL: url) {
            deps.route(link)
        }
    }
}
