import SwiftUI

// Full-screen, non-dismissable gate shown when the backend reports this build is
// below the minimum supported version (app-config `upgradeRequired`). There is no
// close affordance — the only action is to open the App Store and update.
struct UpgradeRequiredView: View {
    // Placeholder — swap for the real App Store product URL once the listing exists.
    private static let appStoreURL = URL(string: "https://apps.apple.com/app/nammatn")!

    var body: some View {
        ZStack {
            LinearGradient.brandHero.ignoresSafeArea()
            VStack(spacing: 20) {
                Spacer()
                Image(systemName: "arrow.up.circle.fill")
                    .font(.system(size: 72, weight: .semibold))
                    .foregroundStyle(.white)
                Text(String(localized: "Please update NammaTN"))
                    .font(.system(size: 26, weight: .bold))
                    .foregroundStyle(.white)
                    .multilineTextAlignment(.center)
                Text(String(localized: "This version is no longer supported. Update to the latest version to keep reporting and tracking civic issues."))
                    .font(.subheadline)
                    .foregroundStyle(.white.opacity(0.85))
                    .multilineTextAlignment(.center)
                    .padding(.horizontal, 32)
                Spacer()
                Button {
                    UIApplication.shared.open(Self.appStoreURL)
                } label: {
                    Text(String(localized: "Update now"))
                        .font(.system(.headline, weight: .semibold))
                        .foregroundStyle(AppColors.brand)
                        .frame(maxWidth: .infinity)
                        .padding(.vertical, 16)
                        .background(.white, in: RoundedRectangle(cornerRadius: 14))
                }
                .padding(.horizontal, 32)
                .padding(.bottom, 40)
            }
        }
        // Block the interactive swipe-to-dismiss even if ever presented as a sheet.
        .interactiveDismissDisabled(true)
    }
}
