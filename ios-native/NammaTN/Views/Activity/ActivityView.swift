import SwiftUI

struct ActivityView: View {
    @Environment(AppDependencies.self) private var deps
    @State private var vm: ActivityViewModel?
    @State private var selectedIssueId: Int?
    @State private var showMyReports = false

    var body: some View {
        Group {
            if let vm {
                ActivityContent(
                    vm: vm,
                    onSelectIssue: { selectedIssueId = $0 },
                    showMyReports: $showMyReports
                )
            } else {
                LoadingView()
            }
        }
        .navigationTitle("Activity".loc)
        .navigationDestination(item: $selectedIssueId) { id in
            IssueDetailView(issueId: id)
                .id(id)
        }
        .sheet(isPresented: $showMyReports) {
            NavigationStack { MyReportsView() }
        }
        .task {
            if vm == nil {
                let v = ActivityViewModel(deps: deps)
                vm = v
                await v.load()
            }
        }
    }
}

struct ActivityContent: View {
    @Bindable var vm: ActivityViewModel
    let onSelectIssue: (Int) -> Void
    @Binding var showMyReports: Bool

    var body: some View {
        if vm.isLoading {
            LoadingView()
        } else if let err = vm.errorMessage {
            ErrorStateView(message: err) { Task { await vm.load() } }
        } else if let rep = vm.reputation {
            List {
                // Reputation hero card with streak
                Section {
                    ReputationCard(rep: rep)
                        .listRowInsets(EdgeInsets())
                        .listRowBackground(Color.clear)
                }

                // Stats grid
                Section("Stats".loc) {
                    StatRow(label: "Reports filed".loc,    value: rep.stats.reportsFiled)
                    StatRow(label: "Reports verified".loc, value: rep.stats.reportsVerified)
                    StatRow(label: "Reports resolved".loc, value: rep.stats.reportsResolved)
                    StatRow(label: "Votes cast".loc,       value: rep.stats.votesCast)
                    StatRow(label: "Updates posted".loc,   value: rep.stats.updatesPosted)
                    StatRow(label: "Current streak".loc,   value: rep.stats.currentStreak, suffix: "days".loc)
                    StatRow(label: "Longest streak".loc,   value: rep.stats.longestStreak, suffix: "days".loc)
                }

                // My recent reports
                if !vm.myReports.isEmpty {
                    Section {
                        ForEach(vm.myReports) { issue in
                            Button { onSelectIssue(issue.id) } label: {
                                HStack {
                                    Text(issue.title)
                                        .font(.system(.subheadline))
                                        .foregroundStyle(AppColors.ink)
                                        .lineLimit(1)
                                    Spacer(minLength: 8)
                                    StatusPill(status: issue.displayStatus)
                                }
                            }
                            .buttonStyle(.plain)
                        }
                        Button { showMyReports = true } label: {
                            Text("See all my reports".loc)
                                .font(.callout.weight(.medium))
                                .foregroundStyle(AppColors.brand)
                        }
                    } header: {
                        Text("My reports".loc)
                    }
                }

                // Badge gallery — visual grid
                Section {
                    let earned = rep.allBadges.filter { $0.earned }.count
                    LazyVGrid(
                        columns: Array(repeating: GridItem(.flexible(), spacing: 10), count: 3),
                        spacing: 10
                    ) {
                        ForEach(rep.allBadges) { badge in
                            BadgeTile(badge: badge)
                        }
                    }
                    .listRowInsets(EdgeInsets(top: 10, leading: 10, bottom: 12, trailing: 10))
                    .listRowBackground(Color.clear)
                    if rep.allBadges.isEmpty {
                        Text("Badges appear as you contribute.".loc)
                            .font(.caption).foregroundStyle(AppColors.ink3)
                    }
                } header: {
                    let earned = rep.allBadges.filter { $0.earned }.count
                    Text("\("Badges".loc) (\(earned)/\(rep.allBadges.count))")
                }

                // Leaderboard
                Section("Top contributors".loc) {
                    Toggle("Show me on leaderboard".loc, isOn: Binding(
                        get: { rep.leaderboardOptIn },
                        set: { _ in Task { await vm.toggleLeaderboard() } }
                    ))
                    .tint(AppColors.brand)

                    if vm.leaderboard.isEmpty {
                        Text("No contributors on the board yet — opt in to be first.".loc)
                            .font(.caption).foregroundStyle(AppColors.ink3)
                    } else {
                        ForEach(vm.leaderboard) { entry in
                            LeaderboardRow(entry: entry)
                        }
                    }
                }
            }
            .listStyle(.insetGrouped)
            .refreshable { await vm.load() }
        }
    }
}

// MARK: - Reputation Card

struct ReputationCard: View {
    let rep: Reputation

    var body: some View {
        ZStack {
            LinearGradient.brandHero.ignoresSafeArea()
            VStack(spacing: 10) {
                Text("\(rep.points) \("pts".loc)")
                    .font(.system(size: 36, weight: .bold))
                    .foregroundStyle(.white)
                Text(rep.level)
                    .font(.system(.body, weight: .semibold))
                    .foregroundStyle(AppColors.civic)

                // Streak pill
                if rep.stats.currentStreak > 0 {
                    HStack(spacing: 6) {
                        Image(systemName: "flame.fill")
                            .font(.system(.footnote))
                            .foregroundStyle(AppColors.civic)
                        Text("\(rep.stats.currentStreak) \("day streak".loc)")
                            .font(.caption.weight(.semibold))
                            .foregroundStyle(.white)
                    }
                    .padding(.horizontal, 12)
                    .padding(.vertical, 6)
                    .background(.white.opacity(0.15), in: Capsule())
                }

                if let next = rep.nextLevel {
                    VStack(spacing: 5) {
                        ProgressView(value: rep.levelProgress)
                            .tint(AppColors.civic)
                            .background(.white.opacity(0.2), in: Capsule())
                        Text("→ \(next)")
                            .font(.caption)
                            .foregroundStyle(.white.opacity(0.7))
                    }
                    .padding(.horizontal, 32)
                }
            }
            .padding(.vertical, 24)
        }
        .clipShape(RoundedRectangle(cornerRadius: 20))
        .padding(.horizontal, 16)
        .padding(.vertical, 8)
    }
}

// MARK: - Stats Row

struct StatRow: View {
    let label: String
    let value: Int
    var suffix = ""

    var body: some View {
        HStack {
            Text(label).foregroundStyle(AppColors.ink)
            Spacer()
            Text(suffix.isEmpty ? "\(value)" : "\(value) \(suffix)")
                .font(.system(.subheadline, weight: .semibold))
                .foregroundStyle(AppColors.brand)
                .contentTransition(.numericText())
        }
    }
}

// MARK: - Badge Tile (grid cell)

struct BadgeTile: View {
    let badge: BadgeStatus

    var body: some View {
        VStack(spacing: 8) {
            Image(systemName: badge.earned ? "rosette" : "circle.dashed")
                .font(.title2)
                .foregroundStyle(badge.earned ? AppColors.civic : AppColors.ink3)
            Text(badge.label)
                .font(.system(.caption2, weight: badge.earned ? .semibold : .regular))
                .foregroundStyle(badge.earned ? AppColors.ink : AppColors.ink3)
                .multilineTextAlignment(.center)
                .lineLimit(2)
        }
        .frame(maxWidth: .infinity)
        .padding(.vertical, 12)
        .background(
            RoundedRectangle(cornerRadius: 12)
                .fill(badge.earned ? AppColors.brandSoft : AppColors.muted)
                .overlay(
                    RoundedRectangle(cornerRadius: 12)
                        .stroke(badge.earned ? AppColors.brand.opacity(0.25) : AppColors.border, lineWidth: 1)
                )
        )
        .opacity(badge.earned ? 1 : 0.55)
    }
}

// MARK: - Leaderboard Row

struct LeaderboardRow: View {
    let entry: LeaderboardEntry

    var body: some View {
        HStack {
            if let rank = entry.rank {
                Text("#\(rank)")
                    .font(.system(.footnote, design: .monospaced, weight: .bold))
                    .foregroundStyle(rank <= 3 ? AppColors.civic : AppColors.ink3)
                    .frame(width: 34)
            }
            VStack(alignment: .leading, spacing: 1) {
                Text(entry.displayName).foregroundStyle(AppColors.ink)
                if !entry.level.isEmpty {
                    Text(entry.level)
                        .font(.caption).foregroundStyle(AppColors.ink3)
                }
            }
            Spacer()
            Text("\(entry.points) \("pts".loc)")
                .font(.system(.footnote, weight: .semibold))
                .foregroundStyle(AppColors.brand)
        }
    }
}
