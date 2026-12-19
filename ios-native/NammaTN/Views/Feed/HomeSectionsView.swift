import SwiftUI
import SafariServices

/// Web-parity Home content, rendered as header sections above the feed list in
/// the first ("Home") tab — never blocks or replaces the feed: every section
/// quietly omits itself when its slice of `HomeResponse` is empty.
struct HomeSectionsView: View {
    let home: HomeResponse
    let authUser: AuthUser?
    let onSelectIssue: (Int) -> Void
    let onReportIntent: (String) -> Void

    @State private var safariURL: IdentifiableURL?

    var body: some View {
        VStack(alignment: .leading, spacing: 13) {
            // Statewide/near/open stats now live inside the hero card (FeedHeroView),
            // so there's no standalone pill row here — removes a redundant block and
            // the "total reports" / "statewide" duplication.
            GuidedIntentChipsView(onSelect: onReportIntent)

            if authUser != nil, home.myOpenIssues.count > 0 {
                MyOpenIssuesCard(myOpenIssues: home.myOpenIssues, onSelectIssue: onSelectIssue)
            }

            if !home.recentIssues.isEmpty {
                RecentIssuesRow(issues: home.recentIssues, onSelectIssue: onSelectIssue)
            }

            if !home.topIssueTypes.isEmpty {
                TopIssueTypesGrid(types: home.topIssueTypes)
            }

            if !home.leaderboard.isEmpty {
                LeaderboardStripView(entries: home.leaderboard)
            }

            if !home.representatives.isEmpty {
                RepresentativesCard(representatives: home.representatives)
            }

            if !home.modules.isEmpty {
                ModulesGridView(modules: home.modules, onOpenExternal: { url in
                    safariURL = IdentifiableURL(url: url)
                })
            }
        }
        .padding(.horizontal, 16)
        .sheet(item: $safariURL) { wrapper in
            SafariView(url: wrapper.url)
        }
    }
}

struct IdentifiableURL: Identifiable {
    let url: URL
    var id: String { url.absoluteString }
}

/// Thin SwiftUI wrapper around SFSafariViewController (SafariServices, no
/// extra dependency) — used for any web-only module tile without a native route.
struct SafariView: UIViewControllerRepresentable {
    let url: URL

    func makeUIViewController(context: Context) -> SFSafariViewController {
        SFSafariViewController(url: url)
    }

    func updateUIViewController(_ uiViewController: SFSafariViewController, context: Context) {}
}

// MARK: - Guided report intent chips

private struct ReportIntent: Identifiable {
    let id: String   // category slug
    let label: String
    let icon: String
    var sensitive: Bool = false
}

private let kHomeReportIntents: [ReportIntent] = [
    .init(id: "roads-potholes", label: "Pothole".loc, icon: "road.lanes"),
    .init(id: "streetlights", label: "Street light".loc, icon: "lightbulb"),
    .init(id: "water-supply", label: "Water".loc, icon: "drop"),
    .init(id: "garbage-sanitation", label: "Garbage".loc, icon: "trash"),
    .init(id: "electricity", label: "Power".loc, icon: "bolt"),
    .init(id: "women-safety", label: "Women & child safety".loc, icon: "shield.lefthalf.filled", sensitive: true),
]

struct GuidedIntentChipsView: View {
    let onSelect: (String) -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Report in one tap".loc)
                .font(.system(.footnote, weight: .semibold))
                .foregroundStyle(AppColors.ink2)
            ScrollView(.horizontal, showsIndicators: false) {
                HStack(spacing: 8) {
                    ForEach(kHomeReportIntents) { intent in
                        Button {
                            Haptics.selection()
                            onSelect(intent.id)
                        } label: {
                            Label(intent.label, systemImage: intent.icon)
                                .font(.system(.footnote, weight: .medium))
                                .foregroundStyle(intent.sensitive ? Color(hex: 0xBE123C) : AppColors.brand)
                                .padding(.horizontal, 13)
                                .padding(.vertical, 9)
                                .background(
                                    Capsule().fill(intent.sensitive ? Color(hex: 0xFFF1F2) : AppColors.brandSoft)
                                )
                        }
                    }
                }
            }
        }
    }
}

// MARK: - 3. My open reports

struct MyOpenIssuesCard: View {
    let myOpenIssues: HomeMyOpenIssues
    let onSelectIssue: (Int) -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack {
                Text("My open reports".loc)
                    .font(.system(.subheadline, weight: .semibold))
                    .foregroundStyle(AppColors.ink)
                Spacer()
                Text("\(myOpenIssues.count)")
                    .font(.system(.caption, weight: .bold))
                    .foregroundStyle(AppColors.brand)
                    .padding(.horizontal, 8)
                    .padding(.vertical, 3)
                    .background(AppColors.brandSoft, in: Capsule())
            }
            ForEach(myOpenIssues.items.prefix(5)) { issue in
                Button { onSelectIssue(issue.id) } label: {
                    HStack {
                        Text(issue.title)
                            .font(.system(.footnote))
                            .foregroundStyle(AppColors.ink)
                            .lineLimit(1)
                        Spacer(minLength: 8)
                        StatusPill(status: issue.displayStatus)
                    }
                }
                .buttonStyle(.plain)
            }
        }
        .padding(13)
        .background(AppColors.card, in: RoundedRectangle(cornerRadius: 14))
        .overlay(RoundedRectangle(cornerRadius: 14).stroke(AppColors.border))
    }
}

// MARK: - 4. Recent issues row

struct RecentIssuesRow: View {
    let issues: [Issue]
    let onSelectIssue: (Int) -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Recent reports".loc)
                .font(.system(.footnote, weight: .semibold))
                .foregroundStyle(AppColors.ink2)
            ScrollView(.horizontal, showsIndicators: false) {
                HStack(spacing: 10) {
                    ForEach(issues.prefix(5)) { issue in
                        Button { onSelectIssue(issue.id) } label: {
                            RecentIssueTile(issue: issue)
                        }
                        .buttonStyle(.plain)
                    }
                }
            }
        }
    }
}

struct RecentIssueTile: View {
    let issue: Issue

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(issue.title)
                .font(.system(.footnote, weight: .semibold))
                .foregroundStyle(AppColors.ink)
                .lineLimit(2)
                .frame(height: 32, alignment: .top)
            HStack {
                StatusPill(status: issue.displayStatus)
                Spacer()
            }
            Text(issue.placeLabel)
                .font(.caption2)
                .foregroundStyle(AppColors.ink3)
                .lineLimit(1)
        }
        .padding(11)
        .frame(width: 180, alignment: .leading)
        .background(AppColors.card, in: RoundedRectangle(cornerRadius: 12))
        .overlay(RoundedRectangle(cornerRadius: 12).stroke(AppColors.border))
    }
}

// MARK: - 5. Category tiles (top issue types)

struct TopIssueTypesGrid: View {
    let types: [HomeTopIssueType]

    private let columns = Array(repeating: GridItem(.flexible(), spacing: 8), count: 3)

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Trending issue types".loc)
                .font(.system(.footnote, weight: .semibold))
                .foregroundStyle(AppColors.ink2)
            LazyVGrid(columns: columns, spacing: 8) {
                ForEach(types.prefix(6)) { type in
                    VStack(spacing: 4) {
                        Text("\(type.count)")
                            .font(.system(.subheadline, weight: .bold))
                            .foregroundStyle(AppColors.brand)
                        Text(type.name)
                            .font(.caption2)
                            .foregroundStyle(AppColors.ink2)
                            .multilineTextAlignment(.center)
                            .lineLimit(2)
                    }
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 10)
                    .background(AppColors.muted, in: RoundedRectangle(cornerRadius: 10))
                }
            }
        }
    }
}

// MARK: - 6. Compact leaderboard strip

struct LeaderboardStripView: View {
    let entries: [HomeLeaderboardEntry]

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Top contributors".loc)
                .font(.system(.footnote, weight: .semibold))
                .foregroundStyle(AppColors.ink2)
            HStack(spacing: 8) {
                ForEach(entries.prefix(3)) { entry in
                    HStack(spacing: 6) {
                        Text("#\(entry.rank)")
                            .font(.system(.caption2, design: .monospaced, weight: .bold))
                            .foregroundStyle(AppColors.civicHover)
                        VStack(alignment: .leading, spacing: 0) {
                            Text(entry.name)
                                .font(.caption)
                                .foregroundStyle(AppColors.ink)
                                .lineLimit(1)
                            Text("\(entry.points) \("pts".loc)")
                                .font(.caption2)
                                .foregroundStyle(AppColors.ink3)
                        }
                    }
                    .padding(.horizontal, 10)
                    .padding(.vertical, 8)
                    .background(AppColors.muted, in: RoundedRectangle(cornerRadius: 10))
                }
            }
        }
    }
}

// MARK: - 7. Representatives card

struct RepresentativesCard: View {
    let representatives: [HomeRepresentative]

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Your representatives".loc)
                .font(.system(.footnote, weight: .semibold))
                .foregroundStyle(AppColors.ink2)
            VStack(spacing: 0) {
                ForEach(Array(representatives.enumerated()), id: \.offset) { index, rep in
                    HStack {
                        VStack(alignment: .leading, spacing: 2) {
                            Text(rep.name)
                                .font(.system(.footnote, weight: .semibold))
                                .foregroundStyle(AppColors.ink)
                            HStack(spacing: 4) {
                                Text(rep.role)
                                    .font(.caption2)
                                    .foregroundStyle(AppColors.ink3)
                                if let party = rep.party, !party.isEmpty {
                                    Text("· \(party)")
                                        .font(.caption2)
                                        .foregroundStyle(AppColors.ink3)
                                }
                            }
                        }
                        Spacer()
                        if let constituency = rep.constituency, !constituency.isEmpty {
                            Text(constituency)
                                .font(.caption2)
                                .foregroundStyle(AppColors.ink3)
                                .lineLimit(1)
                        }
                    }
                    .padding(.vertical, 8)
                    if index < representatives.count - 1 {
                        Divider()
                    }
                }
            }
            .padding(12)
            .background(AppColors.card, in: RoundedRectangle(cornerRadius: 12))
            .overlay(RoundedRectangle(cornerRadius: 12).stroke(AppColors.border))
        }
    }
}

// MARK: - 8. Modules grid

struct ModulesGridView: View {
    let modules: [HomeModule]
    let onOpenExternal: (URL) -> Void

    @Environment(\.openHomeModuleRoute) private var openRoute

    private let columns = Array(repeating: GridItem(.flexible(), spacing: 8), count: 4)

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Explore".loc)
                .font(.system(.footnote, weight: .semibold))
                .foregroundStyle(AppColors.ink2)
            LazyVGrid(columns: columns, spacing: 10) {
                ForEach(modules.filter(\.enabled)) { module in
                    Button {
                        Haptics.selection()
                        handleTap(module)
                    } label: {
                        VStack(spacing: 6) {
                            Image(systemName: module.icon.flatMap(sfSymbol) ?? "square.grid.2x2")
                                .font(.system(.title3))
                                .foregroundStyle(AppColors.brand)
                                .frame(width: 44, height: 44)
                                .background(AppColors.brandSoft, in: Circle())
                            Text(Loc.pick(module.title, module.titleLocal))
                                .font(.caption2)
                                .foregroundStyle(AppColors.ink)
                                .multilineTextAlignment(.center)
                                .lineLimit(2)
                        }
                    }
                    .buttonStyle(.plain)
                }
            }
        }
    }

    private func handleTap(_ module: HomeModule) {
        if let route = openRoute, route(module.route) {
            return  // Handled natively by the shell (report/feed/profile/activity).
        }
        let base = "https://nammatn.in"
        let path = module.route.hasPrefix("/") ? module.route : "/\(module.route)"
        if let url = URL(string: base + path) {
            onOpenExternal(url)
        }
    }

    /// The server sends the web's Lucide icon names (kebab-case, e.g.
    /// "chart-column") which don't exist as SF Symbols — map the handful the
    /// module registry actually uses onto an equivalent SF Symbol, falling back
    /// to a generic tile icon for anything unrecognised.
    private func sfSymbol(_ name: String) -> String? {
        let known: [String: String] = [
            "building-2":  "building.2",
            "flag":        "flag",
            "chart-column": "chart.bar",
            "book-open":   "book",
            "users":       "person.2",
            "heart-pulse": "heart.text.square",
            "shield":      "shield",
            "map-pin":     "mappin.and.ellipse",
            "database":    "cylinder",
            // Modules added with the 15-tile home registry (F-4).
            "factory":     "building.2.crop.circle",
            "waves":       "water.waves",
            "route":       "road.lanes",
            "zap":         "bolt.fill",
            "land-plot":   "mountain.2",
            "briefcase":   "briefcase",
            "landmark":    "building.columns",
        ]
        if let mapped = known[name] { return mapped }
        return UIImage(systemName: name) != nil ? name : nil
    }
}

/// Environment hook the app shell installs so a modules-grid tap can route to a
/// known in-app screen (report / feed / profile / activity) instead of always
/// falling back to the in-app browser. Returns true when it handled the route.
private struct OpenHomeModuleRouteKey: EnvironmentKey {
    static let defaultValue: (@MainActor (String) -> Bool)? = nil
}

extension EnvironmentValues {
    var openHomeModuleRoute: (@MainActor (String) -> Bool)? {
        get { self[OpenHomeModuleRouteKey.self] }
        set { self[OpenHomeModuleRouteKey.self] = newValue }
    }
}
