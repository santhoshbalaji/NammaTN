import SwiftUI

// MARK: - Service Status Card (Right-to-Service department SLA track)

/// Citizen-facing view of the Right-to-Service workflow — mirrors the web
/// app's `app-service-status` (src/app/pages/issues/service-status.component.ts)
/// but read-only: department/admin/police actions happen in the staff portals,
/// not the citizen app. Shows the status label, an SLA badge, and — once
/// resolved — lets the reporter submit a 1-5 satisfaction rating.
struct ServiceStatusCard: View {
    let status: ServiceStatus
    let isReporter: Bool
    @Bindable var vm: IssueDetailViewModel

    private func statusLabel(_ s: String) -> String {
        switch s {
        case "received":     return "Received".loc
        case "acknowledged": return "Acknowledged".loc
        case "in_progress":  return "In progress".loc
        case "resolved":     return "Resolved".loc
        case "rejected":     return "Closed".loc
        default:             return s
        }
    }

    private var statusColor: Color {
        switch status.serviceStatus {
        case "resolved":    return AppColors.statusResolved
        case "in_progress": return AppColors.statusPending
        case "rejected":    return AppColors.ink3
        default:            return AppColors.statusReported
        }
    }

    private var slaBadge: (label: String, color: Color, bg: Color) {
        switch status.slaState {
        case "on_time":
            let label = status.daysLeft.map { String(format: "On track · %d days left".loc, $0) } ?? "On track".loc
            return (label, AppColors.statusResolved, AppColors.statusResolvedBg)
        case "due_soon":
            let label = status.daysLeft.map { String(format: "Due in %d days".loc, $0) } ?? "Due soon".loc
            return (label, AppColors.statusPending, AppColors.statusPendingBg)
        case "breached":
            let label = status.daysLeft.map { String(format: "Breached · %d days over".loc, abs($0)) } ?? "SLA breached".loc
            return (label, AppColors.statusCritical, AppColors.statusCriticalBg)
        case "resolved":
            return ("Resolved".loc, AppColors.statusResolved, AppColors.statusResolvedBg)
        case "rejected":
            return ("Closed".loc, AppColors.ink3, AppColors.muted)
        default:
            return ("Awaiting acknowledgement".loc, AppColors.ink3, AppColors.muted)
        }
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(alignment: .top) {
                Label("Department service".loc, systemImage: "building.columns")
                    .font(.system(.caption, weight: .bold))
                    .textCase(.uppercase)
                    .foregroundStyle(AppColors.brand)
                Spacer()
                Text(statusLabel(status.serviceStatus))
                    .font(.system(.caption, weight: .semibold))
                    .padding(.horizontal, 10).padding(.vertical, 3)
                    .background(statusColor.opacity(0.14), in: Capsule())
                    .foregroundStyle(statusColor)
            }

            HStack(spacing: 8) {
                let badge = slaBadge
                Text(badge.label)
                    .font(.system(.caption2, weight: .semibold))
                    .padding(.horizontal, 9).padding(.vertical, 3)
                    .background(badge.bg, in: Capsule())
                    .foregroundStyle(badge.color)
                if let by = status.serviceUpdatedBy, !by.isEmpty {
                    Text("\("Updated by".loc) \(by)")
                        .font(.caption2)
                        .foregroundStyle(AppColors.ink3)
                }
            }

            if status.escalatedAt != nil {
                Text("Escalated to the department lead for breaching the service deadline.".loc)
                    .font(.caption)
                    .foregroundStyle(AppColors.statusCritical)
                    .fixedSize(horizontal: false, vertical: true)
            }

            if let note = status.serviceNote, !note.isEmpty {
                Text(note)
                    .font(.caption)
                    .foregroundStyle(AppColors.ink2)
            }

            if let due = status.slaDueAt {
                Label("\("Due by".loc) \(due.formatted(date: .abbreviated, time: .omitted))", systemImage: "calendar")
                    .font(.caption2)
                    .foregroundStyle(AppColors.ink3)
            }

            // Reporter feedback once resolved.
            if isReporter && status.serviceStatus == "resolved" {
                Divider()
                if let rating = status.citizenRating {
                    Text(String(format: "You rated this service %d/5. Thank you.".loc, rating))
                        .font(.caption)
                        .foregroundStyle(AppColors.statusResolved)
                } else {
                    ServiceRatingPrompt(vm: vm)
                }
            }
        }
        .padding(14)
        .background(AppColors.card, in: RoundedRectangle(cornerRadius: 14))
        .overlay(RoundedRectangle(cornerRadius: 14).stroke(AppColors.border, lineWidth: 1))
    }
}

private struct ServiceRatingPrompt: View {
    @Bindable var vm: IssueDetailViewModel

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text("Rate this service".loc)
                .font(.caption.weight(.semibold))
                .foregroundStyle(AppColors.ink)
            HStack(spacing: 8) {
                ForEach(1...5, id: \.self) { n in
                    Button {
                        Haptics.tap()
                        Task { await vm.submitServiceRating(n) }
                    } label: {
                        Text("\(n)")
                            .font(.system(.footnote, weight: .semibold))
                            .frame(width: 28, height: 28)
                            .background(AppColors.muted, in: Circle())
                            .overlay(Circle().stroke(AppColors.border, lineWidth: 1))
                            .foregroundStyle(AppColors.ink)
                    }
                    .disabled(vm.isBusy)
                }
            }
        }
    }
}

// MARK: - Police Status Card (read-only citizen-visible track)

/// Read-only mirror of the web app's police status card — TN Police act on a
/// separate track from the department service status above; the citizen app
/// only ever displays it, it never lets a citizen change it.
struct PoliceStatusCard: View {
    let policeStatus: String
    let policeStatusAt: Date?
    let policeFirRef: String?

    private func label(_ s: String) -> String {
        switch s {
        case "acknowledged": return "Acknowledged".loc
        case "in_progress":  return "Under investigation".loc
        case "action_taken": return "Action recorded".loc
        case "resolved":     return "Resolved by police".loc
        default:             return s
        }
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Label("Police status".loc, systemImage: "shield.lefthalf.filled")
                .font(.system(.caption, weight: .bold))
                .textCase(.uppercase)
                .foregroundStyle(AppColors.navy)

            Text(label(policeStatus))
                .font(.system(.subheadline, weight: .semibold))
                .foregroundStyle(AppColors.ink)

            if let fir = policeFirRef, !fir.isEmpty {
                Text("\("FIR/CSR".loc): \(fir)")
                    .font(.caption)
                    .foregroundStyle(AppColors.ink2)
            }

            if let at = policeStatusAt {
                RelativeTimeLabel(date: at)
            }

            Text("Official track — recorded by TN Police, separate from community verification above.".loc)
                .font(.caption2)
                .foregroundStyle(AppColors.ink3)
                .fixedSize(horizontal: false, vertical: true)
        }
        .padding(14)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(AppColors.muted, in: RoundedRectangle(cornerRadius: 14))
    }
}
