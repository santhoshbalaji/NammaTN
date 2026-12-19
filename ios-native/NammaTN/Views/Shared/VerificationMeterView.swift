import SwiftUI

/// N/3 community-confirmation meter (web issue-card right rail, PR #129): the
/// state label, three segments filled by confirmations, and the "N/3
/// confirmations" count. Settled states (verified / disputed / resolved) show
/// only the label. An optional "Help verify" / "Confirm fix" action sits beside it.
struct VerificationMeterView: View {
    let state: VerificationMeterState
    var compact = false
    var onHelpVerify: (() -> Void)? = nil

    private var tint: Color {
        switch state.tone {
        case .pending: return AppColors.statusReported
        case .good:    return AppColors.statusResolved
        case .bad:     return AppColors.statusDisputed
        case .fix:     return AppColors.statusPending
        }
    }

    var body: some View {
        HStack(alignment: .center, spacing: 10) {
            VStack(alignment: .leading, spacing: 4) {
                Text(state.labelKey.loc)
                    .font(.system(compact ? .caption2 : .caption, weight: .semibold))
                    .foregroundStyle(tint)
                if !state.settled {
                    HStack(spacing: 6) {
                        HStack(spacing: 3) {
                            ForEach(0..<state.total, id: \.self) { seg in
                                Capsule()
                                    .fill(seg < state.current ? tint : AppColors.border)
                                    .frame(width: compact ? 16 : 22, height: compact ? 4 : 5)
                            }
                        }
                        Text("\(state.confirms)/\(state.total) \("confirmations".loc)")
                            .font(.system(compact ? .caption2 : .caption))
                            .foregroundStyle(AppColors.ink3)
                            .contentTransition(.numericText())
                    }
                    .accessibilityElement(children: .ignore)
                    .accessibilityLabel("\(state.confirms)/\(state.total) \("confirmations".loc)")
                }
            }
            Spacer(minLength: 0)
            if let onHelpVerify, state.canHelpVerify {
                Button(action: onHelpVerify) {
                    Label(state.ctaKey.loc, systemImage: state.gate == "fix" ? "checkmark.seal" : "checkmark.circle")
                        .font(.system(.caption, weight: .semibold))
                        .padding(.horizontal, 10)
                        .padding(.vertical, 6)
                        .background(tint.opacity(0.12), in: Capsule())
                        .foregroundStyle(tint)
                }
                .buttonStyle(.plain)
            }
        }
    }
}
