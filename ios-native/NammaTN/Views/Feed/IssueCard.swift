import SwiftUI

struct IssueCard: View {
    let issue: Issue
    /// "Help verify" / "Confirm fix" from the card (feed only). Nil hides the action.
    var onHelpVerify: (() -> Void)? = nil

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            if let url = issue.photoUrl.flatMap({ URL(string: $0) }) {
                // Fixed-size box the photo fills/crops into via overlay, so a wide
                // image can't stretch the card wider than the screen.
                Color.clear
                    .frame(maxWidth: .infinity)
                    .frame(height: 160)
                    .overlay { CachedAsyncImage(url: url) }
                    .clipped()
                    // Decorative thumbnail — must never intercept the card's tap
                    // (otherwise the photo region doesn't open the issue).
                    .allowsHitTesting(false)
            }
            VStack(alignment: .leading, spacing: 8) {
                HStack(alignment: .top) {
                    Text(issue.title)
                        .font(.system(.subheadline, weight: .semibold))
                        .foregroundStyle(AppColors.ink)
                        .lineLimit(2)
                    Spacer()
                    StatusPill(status: issue.displayStatus)
                }

                HStack(spacing: 6) {
                    Image(systemName: "mappin.circle.fill")
                        .font(.caption)
                        .foregroundStyle(AppColors.brand)
                    Text(issue.placeLabel)
                        .font(.caption)
                        .foregroundStyle(AppColors.ink2)
                    Spacer()
                    if let cat = issue.categoryName {
                        Text(cat)
                            .font(.caption)
                            .foregroundStyle(AppColors.ink3)
                    }
                }

                // N/3 community-confirmation meter + "Help verify" (public, open gates only).
                VerificationMeterView(
                    state: issue.verification,
                    compact: true,
                    onHelpVerify: issue.isPublic ? onHelpVerify : nil
                )

                HStack(spacing: 12) {
                    Label("\(issue.reportConfirms)", systemImage: "checkmark.circle")
                        .font(.caption)
                        .foregroundStyle(AppColors.statusVerified)
                    if issue.reportDisputes > 0 {
                        Label("\(issue.reportDisputes)", systemImage: "xmark.circle")
                            .font(.caption)
                            .foregroundStyle(AppColors.statusDisputed)
                    }
                    Spacer()
                    RelativeTimeLabel(date: issue.createdAt)
                }
            }
            .padding(14)
        }
        .background(AppColors.card)
        .clipShape(RoundedRectangle(cornerRadius: 16))
        .shadow(color: .black.opacity(0.06), radius: 6, y: 2)
        // The whole card is one tap target (so taps anywhere — including over
        // the photo — open the issue).
        .contentShape(RoundedRectangle(cornerRadius: 16))
    }
}
