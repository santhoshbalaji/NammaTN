import SwiftUI

struct NotificationsView: View {
    @Environment(AppDependencies.self) private var deps
    @State private var vm: NotificationsViewModel?
    @State private var selectedIssueId: Int?

    var body: some View {
        Group {
            if let vm {
                NotificationsContent(vm: vm, onSelectIssue: { id, type in
                    // X accountability notifications open the issue scrolled to
                    // its X section (anchor "x").
                    if XAccountability.notificationTypes.contains(type) {
                        deps.pendingIssueAnchor = IssueAnchorRequest(issueId: id, anchor: XAccountability.anchor)
                    }
                    selectedIssueId = id
                })
            } else {
                LoadingView()
            }
        }
        .navigationTitle("Notifications".loc)
        .task {
            if vm == nil {
                let v = NotificationsViewModel(deps: deps)
                vm = v
                await v.load()
            }
        }
        .navigationDestination(item: $selectedIssueId) { id in
            IssueDetailView(issueId: id)
                .id(id)
        }
        .toolbar {
            if let vm, !vm.notifications.isEmpty {
                ToolbarItem(placement: .navigationBarTrailing) {
                    Button("Mark all read".loc) { Task { await vm.markAllRead() } }
                        .font(.callout)
                        .foregroundStyle(AppColors.brand)
                }
            }
        }
    }
}

struct NotificationsContent: View {
    @Bindable var vm: NotificationsViewModel
    let onSelectIssue: (_ issueId: Int, _ type: String) -> Void

    var body: some View {
        if vm.isLoading {
            LoadingView()
        } else if let err = vm.errorMessage {
            ErrorStateView(message: err) { Task { await vm.load() } }
        } else if vm.notifications.isEmpty {
            EmptyStateView(icon: "bell.slash", title: "No notifications".loc, subtitle: "You'll be notified when your reports get verified or followed up.".loc)
        } else {
            List {
                ForEach(vm.notifications) { item in
                    NotificationRow(item: item)
                        .listRowBackground(item.read ? AppColors.page : AppColors.brandSoft.opacity(0.35))
                        .contentShape(Rectangle())
                        .onTapGesture {
                            Task { await vm.markRead(item) }
                            if let id = item.issueId { onSelectIssue(id, item.type) }
                        }
                        .swipeActions(edge: .leading, allowsFullSwipe: true) {
                            if !item.read {
                                Button {
                                    Task { await vm.markRead(item) }
                                } label: {
                                    Label("Mark read".loc, systemImage: "checkmark")
                                }
                                .tint(AppColors.brand)
                            }
                        }
                }
            }
            .listStyle(.plain)
            .refreshable { await vm.load() }
        }
    }
}

struct NotificationRow: View {
    let item: NotificationItem

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            HStack(alignment: .top) {
                Image(systemName: iconName)
                    .font(.system(.callout))
                    .foregroundStyle(iconColor)
                    .frame(width: 24)
                VStack(alignment: .leading, spacing: 2) {
                    Text(item.displayTitle)
                        .font(.system(.subheadline, weight: item.read ? .regular : .semibold))
                        .foregroundStyle(AppColors.ink)
                    if !item.displayBody.isEmpty {
                        Text(item.displayBody)
                            .font(.caption)
                            .foregroundStyle(AppColors.ink2)
                            .lineLimit(2)
                    }
                }
                Spacer()
                if !item.read {
                    Circle().fill(AppColors.brand).frame(width: 8, height: 8)
                }
            }
            RelativeTimeLabel(date: item.createdAt)
                .padding(.leading, 30)
        }
        .padding(.vertical, 6)
    }

    private var iconName: String {
        switch item.type {
        case "confirm":   return "checkmark.circle.fill"
        case "dispute":   return "xmark.circle.fill"
        case "follow":    return "bell.fill"
        case "resolved":  return "star.fill"
        case "update":    return "bubble.right.fill"
        // X accountability (spec §9: a megaphone): an escalation step is due /
        // an official replied on X — told apart by colour below.
        case "x_escalation_due", "x_official_response": return "megaphone.fill"
        default:          return "bell.circle.fill"
        }
    }

    private var iconColor: Color {
        switch item.type {
        case "confirm":  return AppColors.statusVerified
        case "dispute":  return AppColors.statusDisputed
        case "resolved": return AppColors.statusResolved
        case "x_escalation_due":    return AppColors.statusPending
        case "x_official_response": return AppColors.statusVerified
        default:         return AppColors.brand
        }
    }
}
