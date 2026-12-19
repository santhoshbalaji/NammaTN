import SwiftUI
import GoogleSignIn

@main
struct NammaTNApp: App {
    @UIApplicationDelegateAdaptor(AppDelegate.self) private var appDelegate
    @Environment(\.scenePhase) private var scenePhase
    @State private var deps  = AppDependencies()
    @State private var authVM: AuthViewModel?
    @AppStorage(LanguagePreference.storageKey) private var languageCode = LanguagePreference.default

    init() {
        // Initialise the shared Google Sign In helper (sets GIDClientID from code)
        _ = GoogleSignInHelper.shared
    }

    var body: some Scene {
        WindowGroup {
            Group {
                if deps.appConfig.upgradeRequired {
                    // Hard gate — blocks the whole app, auth state irrelevant.
                    UpgradeRequiredView()
                } else if let authVM {
                    RootView()
                        .environment(authVM)
                        .environment(deps)
                        .environment(deps.appConfig)
                        .task { await setupOutboxFlush() }
                        // A Shortcut / Siri / Spotlight intent launched us — apply
                        // the navigation it requested via the shared App Group.
                        .task { deps.consumePendingIntentAction() }
                } else {
                    SplashView()
                        .task {
                            // Hand the SwiftUI-owned deps to the UIKit AppDelegate so
                            // push-token callbacks can reach our services + routing.
                            appDelegate.deps = deps
                            await deps.appConfig.refresh()
                            authVM = AuthViewModel(deps: deps)
                        }
                }
            }
            // Runtime language override (English ⇄ தமிழ்) — mirrors the web's
            // persisted localStorage choice. `.id` forces a rebuild on toggle so
            // every String(localized:) re-resolves against the new locale.
            .environment(\.locale, LanguagePreference.locale(for: languageCode))
            .id(languageCode)
            // Re-register the push token with the new UI language so server-sent
            // notifications arrive in English or Tamil to match the app.
            .onChange(of: languageCode) { _, _ in
                appDelegate.languageDidChange()
            }
            // Opaque cover over EVERYTHING while inactive/backgrounded (so the
            // app-switcher snapshot never leaks a citizen's report), and while a
            // sensitive report/detail is on screen during a screen recording.
            .overlay { PrivacyShieldView(phase: scenePhase) }
            .onOpenURL { url in
                // nammatn:// deep links (Live Activity tap, widget, App Intents).
                if url.scheme == "nammatn" {
                    handleAppURL(url)
                    return
                }
                // Otherwise let GoogleSignIn handle its OAuth callback URL.
                GoogleSignInHelper.shared.handle(url)
            }
            // Universal Links (https://nammatn.in/issues/<id>) are handled at the
            // scene level (SceneDelegate) — the only place they're delivered on a
            // cold launch in a SwiftUI lifecycle app.
            // App already running when a Shortcut/Siri intent fires: consume the
            // pending action as we return to the foreground.
            .onChange(of: scenePhase) { _, phase in
                if phase == .active { deps.consumePendingIntentAction() }
            }
        }
    }

    private func setupOutboxFlush() async {
        let sent = await deps.reportOutbox.flush()
        if sent > 0 {
            print("[NammaTN] Flushed \(sent) queued report(s)")
        }
    }

    /// Route a `nammatn://` deep link from the Live Activity / widget / App Intents.
    ///   nammatn://issues/<id> → open that issue's detail
    ///   nammatn://report      → open the report sheet (optionally pre-filled)
    private func handleAppURL(_ url: URL) {
        if let link = DeepLink.parse(appURL: url) {
            deps.route(link)
        }
    }
}
