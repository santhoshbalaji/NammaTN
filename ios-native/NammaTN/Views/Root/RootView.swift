import SwiftUI

struct RootView: View {
    @Environment(AuthViewModel.self) private var authVM

    var body: some View {
        switch authVM.state {
        case .loading:
            SplashView()
        case .unauthenticated:
            LoginView()
        case .authenticated, .guest:
            AppTabView()
        }
    }
}

struct SplashView: View {
    var body: some View {
        ZStack {
            LinearGradient.brandHero.ignoresSafeArea()
            VStack(spacing: 16) {
                Image("BrandGlyph")
                    .resizable()
                    .scaledToFit()
                    .frame(width: 96, height: 96)
                Text("நம்ம தமிழ்நாடு")
                    .font(.system(size: 28, weight: .bold))
                    .foregroundStyle(.white)
                ProgressView()
                    .tint(.white.opacity(0.7))
                    .padding(.top, 8)
            }
        }
    }
}
