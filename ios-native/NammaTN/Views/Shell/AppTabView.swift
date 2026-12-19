import SwiftUI

struct AppTabView: View {
    @Environment(AuthViewModel.self) private var authVM
    @Environment(AppDependencies.self) private var deps
    @State private var selectedTab = 0
    /// The open report sheet (tab-bar action or a `/report` pre-fill), if any.
    @State private var reportRequest: ReportSheetRequest?
    @State private var deepLinkIssueId: Int?

    var body: some View {
        // All tabs stay alive so scroll position / state is preserved on switch.
        ZStack {
            tab(0) { NavigationStack { FeedView(deepLinkIssueId: $deepLinkIssueId) } }
            tab(1) { NavigationStack { accountView { NotificationsView() } } }
            tab(2) { NavigationStack { accountView { ActivityView() } } }
            tab(3) { NavigationStack { accountView { ProfileView() } } }
        }
        // The user is authenticated by the time this shell is on screen — now ask
        // for push permission and register the device with the backend.
        .task {
            if authVM.isAuthenticated,
               let delegate = UIApplication.shared.delegate as? AppDelegate {
                delegate.requestPushAuthorization()
            }
        }
        // A tapped push sets deps.pendingDeepLinkIssueId — route it to the feed's
        // existing deep-link binding (which opens the issue detail).
        .onChange(of: deps.pendingDeepLinkIssueId) { _, newId in
            guard let newId else { return }
            deps.pendingDeepLinkIssueId = nil
            selectedTab = 0
            deepLinkIssueId = newId
        }
        // A `nammatn://report` deep link (App Intent / Shortcut) opens the report sheet.
        .onChange(of: deps.pendingShowReport) { _, show in
            guard show else { return }
            openPendingReport()
        }
        // The "Track my reports" App Intent switches to the Activity tab.
        .onChange(of: deps.pendingShowActivity) { _, show in
            guard show else { return }
            deps.pendingShowActivity = false
            selectedTab = 2
        }
        // Cold launch: a Universal Link / push / intent sets the pending route BEFORE
        // this shell exists to observe it via the onChange handlers above (the value
        // is already set by the time the view mounts, so onChange never fires). Apply
        // any pending route once, on appear.
        .onAppear {
            // Back from a sign-in prompt raised inside a screen (e.g. the X
            // section's "Sign in to link your post"): return to that screen.
            if let link = deps.signInReturnLink {
                deps.signInReturnLink = nil
                deps.route(link)
            }
            if let id = deps.pendingDeepLinkIssueId {
                deps.pendingDeepLinkIssueId = nil
                selectedTab = 0
                deepLinkIssueId = id
            }
            if deps.pendingShowActivity {
                deps.pendingShowActivity = false
                selectedTab = 2
            }
            if deps.pendingShowReport {
                openPendingReport()
            }
        }
        // The bar is a bottom safe-area inset: content is laid out above it and
        // the bar's background covers the home-indicator strip automatically.
        .safeAreaInset(edge: .bottom, spacing: 0) {
            CustomTabBar(
                selectedTab: $selectedTab,
                onReport: {
                    Haptics.tap()
                    reportRequest = ReportSheetRequest()
                }
            )
        }
        .ignoresSafeArea(.keyboard, edges: .bottom)
        .sheet(item: $reportRequest) { request in
            NavigationStack {
                ReportView(prefill: request.prefill, onComplete: { id in
                    reportRequest = nil
                    if let id {
                        deepLinkIssueId = id
                        selectedTab = 0
                    }
                })
                // A new pre-fill (second /report link while the sheet is open)
                // rebuilds the form so it applies.
                .id(request.id)
            }
        }
        // Lets the Home modules grid (and any other Home section) route a handful
        // of well-known web paths to the matching native tab/screen instead of
        // always falling back to the in-app browser.
        .environment(\.openHomeModuleRoute, routeHomeModule)
    }

    /// Consume a pending report deep link (`/report?category=…` link, App Intent,
    /// widget) and open the report sheet with its pre-fill. A sheet that is
    /// already open is rebuilt so the new pre-fill applies.
    private func openPendingReport() {
        deps.pendingShowReport = false
        let prefill = deps.pendingReportPrefill
        deps.pendingReportPrefill = nil
        selectedTab = 0
        reportRequest = ReportSheetRequest(prefill: prefill)
    }

    /// Maps a subset of the web's civic-module routes onto native destinations.
    /// Returns true when handled; false tells the caller to open the route in an
    /// in-app browser instead.
    private func routeHomeModule(_ route: String) -> Bool {
        switch route {
        case "/report":
            reportRequest = ReportSheetRequest()
            return true
        case "/feed", "/", "/home":
            selectedTab = 0
            return true
        case "/profile":
            selectedTab = 3
            return true
        case "/activity":
            selectedTab = 2
            return true
        default:
            return false
        }
    }

    @ViewBuilder
    private func tab<V: View>(_ index: Int, @ViewBuilder _ content: () -> V) -> some View {
        content()
            .opacity(selectedTab == index ? 1 : 0)
            .allowsHitTesting(selectedTab == index)
            .accessibilityHidden(selectedTab != index)
    }

    @ViewBuilder
    private func accountView<V: View>(@ViewBuilder content: () -> V) -> some View {
        if authVM.isAuthenticated {
            content()
        } else {
            GuestGateView(onSignIn: authVM.requireSignIn)
        }
    }
}

private struct GuestGateView: View {
    let onSignIn: () -> Void
    @State private var showFeedback = false

    var body: some View {
        ContentUnavailableView {
            Label("Sign in to use this feature".loc, systemImage: "person.crop.circle.badge.exclamationmark")
        } description: {
            Text("Alerts, activity, follows and your profile are tied to an account. Public issues and anonymous reporting remain available without signing in.".loc)
        } actions: {
            Button("Sign in or create an account".loc, action: onSignIn)
                .buttonStyle(.borderedProminent)
                .tint(AppColors.brandFill)
            // Product feedback is open to guests too (submitted anonymously).
            Button("Share feedback".loc) { showFeedback = true }
                .buttonStyle(.borderless)
                .tint(AppColors.brand)
        }
        .sheet(isPresented: $showFeedback) {
            NavigationStack { FeedbackView() }
        }
    }
}

// MARK: - Custom bottom bar

/// Compact tab bar with four small destinations and a raised central Report
/// action — replaces the system tab bar so the primary "Report" CTA has a
/// clear, non-overlapping home.
struct CustomTabBar: View {
    @Binding var selectedTab: Int
    let onReport: () -> Void

    private let items: [(label: String, icon: String)] = [
        ("Home", "house"),
        ("Alerts", "bell"),
        ("Activity", "chart.bar"),
        ("Profile", "person.circle")
    ]

    var body: some View {
        HStack(spacing: 0) {
            tabButton(0)
            tabButton(1)
            Color.clear.frame(width: 64)   // gap for the central Report button
            tabButton(2)
            tabButton(3)
        }
        .frame(maxWidth: .infinity)
        .frame(height: 50)
        .background { TabBarSurface() }
        // Raised Report FAB as an overlay so it can poke above the bar without
        // changing the bar's measured height (which drives the content inset).
        .overlay(alignment: .top) {
            reportButton.offset(y: -22)
        }
    }

    private func tabButton(_ index: Int) -> some View {
        let isSelected = selectedTab == index
        return Button {
            Haptics.tap()
            selectedTab = index
        } label: {
            VStack(spacing: 3) {
                Image(systemName: items[index].icon)
                    .font(.system(size: 18, weight: isSelected ? .semibold : .regular))
                Text(items[index].label.loc)
                    .font(.system(size: 10, weight: .medium))
                    .lineLimit(1)
                    .minimumScaleFactor(0.8)
            }
            .foregroundStyle(isSelected ? AppColors.brand : AppColors.ink3)
            .frame(maxWidth: .infinity)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
    }

    private var reportButton: some View {
        Button(action: onReport) {
            VStack(spacing: 2) {
                Image(systemName: "plus")
                    .font(.system(size: 22, weight: .bold))
                    .foregroundStyle(.white)
                    .frame(width: 52, height: 52)
                    .background(AppColors.brandFill, in: Circle())
                    .overlay(Circle().stroke(AppColors.card, lineWidth: 3))
                    .shadow(color: AppColors.brandFill.opacity(0.35), radius: 8, y: 3)
                Text("Report".loc)
                    .font(.system(size: 10, weight: .semibold))
                    .foregroundStyle(AppColors.brand)
            }
        }
        .buttonStyle(.plain)
        .accessibilityLabel("Report an issue".loc)
    }
}

// MARK: - Tab bar surface (Liquid Glass on iOS 26, opaque fallback below)

/// The tab bar background. On iOS 26 it adopts the system Liquid Glass material
/// (translucent, light-reactive) so the bar matches the rest of the redesigned
/// system chrome; on iOS 17–25 it falls back to a flat card surface with a
/// hairline + soft shadow. The background extends into the home-indicator strip.
private struct TabBarSurface: View {
    var body: some View {
        if #available(iOS 26.0, *) {
            Rectangle()
                .fill(.clear)
                .glassEffect(.regular, in: Rectangle())
                .ignoresSafeArea(edges: .bottom)
        } else {
            AppColors.card
                .overlay(Rectangle().fill(AppColors.border).frame(height: 0.5), alignment: .top)
                .shadow(color: .black.opacity(0.06), radius: 8, y: -2)
                .ignoresSafeArea(edges: .bottom)
        }
    }
}
