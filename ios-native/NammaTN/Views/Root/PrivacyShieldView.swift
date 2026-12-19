import SwiftUI
import Combine

// Tracks whether a sensitive report/detail (e.g. Women & Child Safety) is
// currently on screen. Views showing sensitive content register/unregister via
// `.sensitiveContent(true)` (see below); `PrivacyShieldView` reads it to decide
// whether to redact during screen recording, and any future caller can use it
// to gate other privacy-sensitive behaviour.
@MainActor
final class SensitiveContentGuard: ObservableObject {
    static let shared = SensitiveContentGuard()

    /// Depth counter rather than a bool so nested/replaced sensitive screens
    /// (e.g. a sensitive issue pushed from another sensitive issue) don't
    /// prematurely clear the flag when only one of them disappears.
    @Published private(set) var isSensitiveScreenVisible = false
    private var depth = 0

    func enter() {
        depth += 1
        isSensitiveScreenVisible = depth > 0
    }

    func leave() {
        depth = max(0, depth - 1)
        isSensitiveScreenVisible = depth > 0
    }
}

private struct SensitiveContentModifier: ViewModifier {
    let isSensitive: Bool

    func body(content: Content) -> some View {
        content
            .onAppear { if isSensitive { SensitiveContentGuard.shared.enter() } }
            .onDisappear { if isSensitive { SensitiveContentGuard.shared.leave() } }
    }
}

extension View {
    /// Mark this view as showing sensitive content (women-safety / other
    /// sensitive-category reports) so the privacy shield redacts it while the
    /// screen is being recorded or mirrored.
    func sensitiveContent(_ isSensitive: Bool) -> some View {
        modifier(SensitiveContentModifier(isSensitive: isSensitive))
    }
}

// Opaque brand cover shown:
//   • whenever the scene is `.inactive`/`.background` — so the app-switcher
//     snapshot and the moment-of-backgrounding never leak a citizen's report
//     content (including sensitive women-safety reports) to anyone glancing at
//     the switcher or a screenshot of it.
//   • whenever `UIScreen.main.isCaptured` is true (screen recording / AirPlay
//     mirroring / screen sharing) AND a sensitive report/detail is currently on
//     screen — recording of ordinary civic reports is fine, but a sensitive
//     report must never be exposed to a recording or mirrored display.
//   • (opt-in) whenever App Lock is enabled and the app has just returned to
//     `.active` after being backgrounded — the shield stays up until Face ID /
//     Touch ID / passcode succeeds, so a citizen who enabled App Lock never has
//     their reports visible to whoever picks up the unlocked phone.
struct PrivacyShieldView: View {
    let phase: ScenePhase
    @ObservedObject private var sensitiveGuard = SensitiveContentGuard.shared
    @State private var isScreenCaptured = UIScreen.main.isCaptured
    @AppStorage(AppLockSetting.storageKey) private var appLockEnabled = AppLockSetting.default
    // Starts `true` when App Lock is on so a cold launch also requires
    // authentication, not just a return from background.
    @State private var isAppLocked = AppLockSetting.default
    @State private var isAuthenticating = false

    private var isBackgrounded: Bool { phase != .active }
    private var shouldRedactForCapture: Bool { isScreenCaptured && sensitiveGuard.isSensitiveScreenVisible }
    private var isShown: Bool { isBackgrounded || shouldRedactForCapture || isAppLocked }

    var body: some View {
        ZStack {
            if isShown {
                cover
                    .transition(.opacity)
                    .accessibilityHidden(true)
            }
        }
        .animation(.easeInOut(duration: 0.15), value: isShown)
        .onReceive(NotificationCenter.default.publisher(for: UIScreen.capturedDidChangeNotification)) { _ in
            isScreenCaptured = UIScreen.main.isCaptured
        }
        .onAppear {
            // Cold launch: if App Lock is on, require auth before anything shows.
            if appLockEnabled { isAppLocked = true }
        }
        .onChange(of: phase) { oldPhase, newPhase in
            guard appLockEnabled else { return }
            if newPhase != .active {
                // Leaving foreground always re-arms the lock, even mid-auth.
                isAppLocked = true
            } else if oldPhase != .active {
                authenticateIfNeeded()
            }
        }
        .onChange(of: appLockEnabled) { _, enabled in
            // Toggled on right now (already foregrounded) — no need to challenge
            // immediately; toggled off — drop any pending lock right away.
            if !enabled { isAppLocked = false }
        }
        .allowsHitTesting(isShown)
    }

    private func authenticateIfNeeded() {
        guard isAppLocked, !isAuthenticating else { return }
        isAuthenticating = true
        Task {
            let success = await BiometricAuthenticator.authenticate(
                reason: "Unlock NammaTN to view your reports".loc
            )
            isAuthenticating = false
            // Only clear the lock if we're still in the foreground and App Lock
            // is still enabled — a cancel, failure, or a re-background in the
            // meantime must leave the shield up.
            if success && phase == .active && appLockEnabled {
                isAppLocked = false
            }
        }
    }

    private var cover: some View {
        ZStack {
            LinearGradient.brandHero.ignoresSafeArea()
            VStack(spacing: 16) {
                Image("BrandGlyph")
                    .resizable()
                    .scaledToFit()
                    .frame(width: 72, height: 72)
                if shouldRedactForCapture && !isBackgrounded && !isAppLocked {
                    Text("Content hidden while screen is being recorded".loc)
                        .font(.system(size: 15, weight: .semibold))
                        .foregroundStyle(.white.opacity(0.9))
                        .multilineTextAlignment(.center)
                        .padding(.horizontal, 32)
                }
                if isAppLocked && !isBackgrounded {
                    if isAuthenticating {
                        ProgressView().tint(.white)
                    } else {
                        VStack(spacing: 12) {
                            Text("NammaTN is locked".loc)
                                .font(.system(size: 15, weight: .semibold))
                                .foregroundStyle(.white.opacity(0.9))
                            Button {
                                authenticateIfNeeded()
                            } label: {
                                Text("Unlock".loc)
                                    .font(.system(size: 15, weight: .semibold))
                                    .foregroundStyle(AppColors.brand)
                                    .padding(.horizontal, 24)
                                    .padding(.vertical, 10)
                                    .background(.white, in: Capsule())
                            }
                        }
                        .padding(.horizontal, 32)
                    }
                }
            }
        }
        .task {
            // First time the cover appears locked in the foreground (e.g. cold
            // launch with App Lock on), kick off authentication automatically.
            if isAppLocked && !isBackgrounded { authenticateIfNeeded() }
        }
    }
}
