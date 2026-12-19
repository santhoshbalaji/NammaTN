import SwiftUI

struct StatusPill: View {
    let status: IssueDisplayStatus

    var body: some View {
        Text(status.label)
            .font(.system(.caption2, weight: .semibold))
            .foregroundStyle(fgColor)
            .padding(.horizontal, 9)
            .padding(.vertical, 4)
            .background(bgColor, in: Capsule())
    }

    private var bgColor: Color {
        switch status {
        case .unverified:  return AppColors.statusReportedBg
        case .verified:    return AppColors.statusVerifiedBg
        case .disputed:    return AppColors.statusDisputedBg
        case .fixPending:  return AppColors.statusPendingBg
        case .resolved:    return AppColors.statusResolvedBg
        case .fixDisputed: return AppColors.statusDisputedBg
        case .unknown:     return AppColors.statusReportedBg
        }
    }

    private var fgColor: Color {
        switch status {
        case .unverified:  return AppColors.statusReported
        case .verified:    return AppColors.statusVerified
        case .disputed:    return AppColors.statusDisputed
        case .fixPending:  return AppColors.statusPending
        case .resolved:    return AppColors.statusResolved
        case .fixDisputed: return AppColors.statusDisputed
        case .unknown:     return AppColors.statusReported
        }
    }
}
