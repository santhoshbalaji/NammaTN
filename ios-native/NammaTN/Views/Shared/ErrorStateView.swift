import SwiftUI

struct ErrorStateView: View {
    let message: String
    var retryLabel = "Try again".loc
    var onRetry: (() -> Void)?

    var body: some View {
        VStack(spacing: 16) {
            Image(systemName: "cloud.slash")
                .font(.system(size: 44))
                .foregroundStyle(AppColors.ink3)
            Text(message)
                .font(.callout)
                .foregroundStyle(AppColors.ink2)
                .multilineTextAlignment(.center)
                .padding(.horizontal, 32)
            if let retry = onRetry {
                Button(retryLabel, action: retry)
                    .buttonStyle(.borderedProminent)
                    .tint(AppColors.brand)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }
}

struct EmptyStateView: View {
    let icon: String
    let title: String
    let subtitle: String

    var body: some View {
        VStack(spacing: 12) {
            Image(systemName: icon)
                .font(.system(size: 44))
                .foregroundStyle(AppColors.ink3)
            Text(title)
                .font(.headline)
                .foregroundStyle(AppColors.ink)
            Text(subtitle)
                .font(.subheadline)
                .foregroundStyle(AppColors.ink2)
                .multilineTextAlignment(.center)
                .padding(.horizontal, 32)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }
}

struct LoadingView: View {
    var body: some View {
        ProgressView()
            .tint(AppColors.brand)
            .frame(maxWidth: .infinity, maxHeight: .infinity)
    }
}

/// Soft, non-blocking notice shown when a refresh fails but cached rows are
/// still on screen — distinct from ErrorStateView, which replaces the whole
/// list. Lets a citizen keep reading previously-loaded issues while offline.
struct OfflineBannerView: View {
    var body: some View {
        HStack(spacing: 8) {
            Image(systemName: "wifi.slash")
                .foregroundStyle(AppColors.ink2)
            Text("You're offline — showing saved issues.".loc)
                .font(.footnote)
                .foregroundStyle(AppColors.ink2)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.horizontal, 12)
        .padding(.vertical, 8)
        .background(AppColors.muted, in: RoundedRectangle(cornerRadius: 10))
    }
}
