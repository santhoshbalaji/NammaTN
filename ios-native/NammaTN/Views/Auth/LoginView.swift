import AuthenticationServices
import SwiftUI

struct LoginView: View {
    @Environment(AuthViewModel.self) private var authVM
    @Environment(\.colorScheme) private var colorScheme
    @State private var isGoogleLoading = false
    @State private var appleRawNonce = ""

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(spacing: 0) {
                    // Hero
                    ZStack {
                        LinearGradient.brandHero.ignoresSafeArea(edges: .top)
                        VStack(spacing: 8) {
                            Image("BrandGlyph")
                                .resizable()
                                .scaledToFit()
                                .frame(width: 68, height: 68)
                            Text("நம்ம தமிழ்நாடு")
                                .font(.system(size: 26, weight: .bold))
                                .foregroundStyle(.white)
                            Text("Civic reporting for Tamil Nadu".loc)
                                .font(.subheadline)
                                .foregroundStyle(.white.opacity(0.8))
                        }
                        .padding(.vertical, 48)
                    }
                    .frame(maxWidth: .infinity)

                    VStack(spacing: 16) {
                        Text("Sign in".loc)
                            .font(.title2.weight(.bold))
                            .foregroundStyle(AppColors.ink)
                            .frame(maxWidth: .infinity, alignment: .leading)

                        Text("Sign in to report civic issues and track government progress. Continuing creates your account automatically.".loc)
                            .font(.subheadline)
                            .foregroundStyle(AppColors.ink2)
                            .frame(maxWidth: .infinity, alignment: .leading)

                        // ── Sign in with Apple — live (gated by AppConfig.Features.appleSignIn,
                        // currently enabled). Required alongside Google Sign-In per App Store
                        // Review Guideline 4.8. ──
                        if AppConfig.Features.appleSignIn {
                            SignInWithAppleButton(.signIn) { request in
                                let nonce = AppleSignInHelper.randomNonce()
                                appleRawNonce = nonce
                                request.requestedScopes = [.fullName, .email]
                                request.nonce = AppleSignInHelper.sha256(nonce)
                            } onCompletion: { result in
                                handleApple(result)
                            }
                            .signInWithAppleButtonStyle(colorScheme == .dark ? .white : .black)
                            .frame(height: 50)
                            .clipShape(RoundedRectangle(cornerRadius: 12))
                            .padding(.top, 4)
                        }

                        // ── Google Sign In (this is also how you sign up) ──
                        Button {
                            Task {
                                Haptics.tap()
                                isGoogleLoading = true
                                await authVM.googleSignIn()
                                isGoogleLoading = false
                            }
                        } label: {
                            HStack(spacing: 10) {
                                if isGoogleLoading {
                                    ProgressView().tint(Color(hex: 0x1F1F1F))
                                } else {
                                    GoogleGLogo()
                                }
                                // Fixed dark on the always-white Google button (per Google
                                // branding) — must NOT use adaptive ink or it vanishes in dark.
                                Text(isGoogleLoading ? "Signing in…".loc : "Continue with Google".loc)
                                    .font(.system(.callout, weight: .semibold))
                                    .foregroundStyle(Color(hex: 0x1F1F1F))
                            }
                            .frame(maxWidth: .infinity)
                            .padding(.vertical, 15)
                            .background(.white, in: RoundedRectangle(cornerRadius: 12))
                            .overlay(RoundedRectangle(cornerRadius: 12).stroke(AppColors.border, lineWidth: 1))
                        }
                        .disabled(isGoogleLoading)
                        .shadow(color: .black.opacity(0.06), radius: 4, y: 2)
                        .padding(.top, 4)

                        Button {
                            Haptics.tap()
                            authVM.continueAsGuest()
                        } label: {
                            Text("Browse and report as a guest".loc)
                                .font(.system(.callout, weight: .semibold))
                                .frame(maxWidth: .infinity)
                                .padding(.vertical, 13)
                        }
                        .buttonStyle(.bordered)
                        .tint(AppColors.brand)
                        .disabled(isGoogleLoading)

                        if let err = authVM.errorMessage {
                            Text(err)
                                .font(.callout)
                                .foregroundStyle(.red)
                                .multilineTextAlignment(.center)
                                .frame(maxWidth: .infinity)
                        }

                        Spacer(minLength: 24)

                        // ── Staff / Admin email login (kept subtle, matching web) ──
                        HStack(spacing: 4) {
                            Text("Staff or admin?".loc)
                                .font(.footnote)
                                .foregroundStyle(AppColors.ink3)
                            NavigationLink(destination: StaffLoginView()) {
                                Text("Sign in with email".loc)
                                    .font(.footnote.weight(.semibold))
                                    .foregroundStyle(AppColors.brand)
                            }
                        }
                        .frame(maxWidth: .infinity)

                        Text("A free platform to report and track civic issues in Tamil Nadu.".loc)
                            .font(.caption)
                            .foregroundStyle(AppColors.ink3)
                            .multilineTextAlignment(.center)
                            .padding(.horizontal, 16)
                            .padding(.top, 4)

                        // What NammaTN is — and is not: reports are never delivered
                        // to government (P0-1 platform disclosure, web parity).
                        Text(PlatformDisclosure.key.loc)
                            .font(.caption2)
                            .foregroundStyle(AppColors.ink3)
                            .multilineTextAlignment(.center)
                            .fixedSize(horizontal: false, vertical: true)
                            .padding(.horizontal, 16)
                    }
                    .padding(24)
                }
            }
            .background(AppColors.page)
            .navigationBarHidden(true)
        }
    }

    /// Extracts the Sendable pieces of the Apple credential synchronously (on the
    /// main thread) and hands plain values to the view model, keeping Swift 6 strict
    /// concurrency happy (ASAuthorization isn't Sendable).
    private func handleApple(_ result: Result<ASAuthorization, any Error>) {
        switch result {
        case .success(let auth):
            guard let cred = auth.credential as? ASAuthorizationAppleIDCredential,
                  let tokenData = cred.identityToken,
                  let token = String(data: tokenData, encoding: .utf8) else {
                authVM.errorMessage = "Apple did not return an identity token.".loc
                return
            }
            let name = [cred.fullName?.givenName, cred.fullName?.familyName]
                .compactMap { $0 }
                .joined(separator: " ")
            let nonce = appleRawNonce
            Task {
                await authVM.appleSignIn(
                    identityToken: token,
                    rawNonce: nonce,
                    fullName: name.isEmpty ? nil : name)
            }
        case .failure(let error):
            // User dismissed the sheet — not an error worth surfacing.
            if let e = error as? ASAuthorizationError, e.code == .canceled { return }
            authVM.errorMessage = error.localizedDescription
        }
    }
}

/// Minimal multi-coloured Google "G" icon drawn in SwiftUI.
struct GoogleGLogo: View {
    var body: some View {
        ZStack {
            // Colour arcs (blue, red, yellow, green — clockwise from right)
            Arc(start: -15, end:  90).stroke(Color(hex: "#4285F4"), lineWidth: 5)  // blue
            Arc(start:  90, end: 200).stroke(Color(hex: "#EA4335"), lineWidth: 5)  // red
            Arc(start: 200, end: 255).stroke(Color(hex: "#FBBC05"), lineWidth: 5)  // yellow
            Arc(start: 255, end: 345).stroke(Color(hex: "#34A853"), lineWidth: 5)  // green
            // White inset hiding the inner arc so it looks like a ring opening
            Circle().fill(.white).frame(width: 9, height: 9)
            // The horizontal "crossbar" of the G
            Rectangle().fill(Color(hex: "#4285F4")).frame(width: 9, height: 5).offset(x: 5)
        }
        .frame(width: 20, height: 20)
    }
}

private struct Arc: Shape {
    let start: Double
    let end: Double
    func path(in rect: CGRect) -> Path {
        var p = Path()
        p.addArc(center: CGPoint(x: rect.midX, y: rect.midY),
                 radius: rect.width / 2,
                 startAngle: .degrees(start),
                 endAngle: .degrees(end),
                 clockwise: false)
        return p
    }
}

private extension Color {
    init(hex: String) {
        let h = hex.hasPrefix("#") ? String(hex.dropFirst()) : hex
        let v = UInt64(h, radix: 16) ?? 0
        self.init(red: Double((v >> 16) & 0xFF) / 255,
                  green: Double((v >> 8) & 0xFF) / 255,
                  blue: Double(v & 0xFF) / 255)
    }
}
