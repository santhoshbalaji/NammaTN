import SwiftUI

struct FeedView: View {
    @Environment(AppDependencies.self) private var deps
    @Environment(AuthViewModel.self) private var authVM
    @Binding var deepLinkIssueId: Int?
    @State private var vm: FeedViewModel?
    @State private var homeVM: HomeViewModel?
    @State private var selectedIssueId: Int?
    @State private var showMap = false
    /// The open report sheet (category intent or facility pre-fill), if any.
    @State private var reportRequest: ReportSheetRequest?
    /// A facility report requested from the full-screen map, opened once the map
    /// has dismissed (a sheet can't present while the cover is going away).
    @State private var pendingFacilityReport: ReportPrefill?

    var body: some View {
        Group {
            if let vm {
                FeedContent(vm: vm, homeVM: homeVM, showMap: $showMap,
                            onSelectIssue: { selectedIssueId = $0 },
                            onReportIntent: { slug in
                                reportRequest = ReportSheetRequest(categorySlug: slug)
                            },
                            authUser: authVM.currentUser,
                            isAuthenticated: authVM.isAuthenticated,
                            onSignInRequired: authVM.requireSignIn)
            } else {
                LoadingView()
            }
        }
        .navigationBarHidden(true)
        .task {
            if vm == nil {
                let v = FeedViewModel(deps: deps, isAuthenticated: authVM.isAuthenticated)
                vm = v
                await v.load()
            }
            if homeVM == nil {
                let h = HomeViewModel(deps: deps)
                homeVM = h
                // acId/districtId are optional hints for the representatives section —
                // the signed-in user's profile only carries names today, not ids, so
                // the server falls back to whatever it can infer from the viewer token.
                await h.load()
            }
        }
        // Single destination for the whole feed. `.id(id)` gives every issue a
        // distinct view identity so navigating to a different issue always builds
        // a fresh IssueDetailView (its @State view-model reloads for that id)
        // instead of reusing the previous one and showing the wrong issue.
        .navigationDestination(item: $selectedIssueId) { id in
            IssueDetailView(issueId: id)
                .id(id)
        }
        // Report-completion deep links route through the SAME destination above.
        // Two navigationDestination modifiers for the same type intermittently
        // mis-route taps (Apple advises a single destination per data type).
        .onChange(of: deepLinkIssueId) { _, newId in
            guard let newId else { return }
            deepLinkIssueId = nil
            selectedIssueId = newId
        }
        // Returning from an issue detail (selectedIssueId → nil). A deep-link launch
        // pushes that detail over the feed immediately, which cancels the feed's
        // initial load (SwiftUI cancels `.task` while the view is covered) and leaves
        // it empty. Reload on the way back so the feed isn't stuck on "No issues".
        .onChange(of: selectedIssueId) { _, id in
            if id == nil, let vm, vm.issues.isEmpty, !vm.isLoading {
                Task { await vm.load() }
            }
        }
        .fullScreenCover(isPresented: $showMap, onDismiss: {
            guard let prefill = pendingFacilityReport else { return }
            pendingFacilityReport = nil
            reportRequest = ReportSheetRequest(prefill: prefill)
        }) {
            NavigationStack {
                IssuesMapView(onReportAtFacility: { prefill in
                    pendingFacilityReport = prefill
                    showMap = false
                })
                    .toolbar {
                        ToolbarItem(placement: .cancellationAction) {
                            Button("Close".loc) { showMap = false }
                        }
                    }
                    .navigationDestination(for: Int.self) { id in
                        IssueDetailView(issueId: id)
                            .id(id)
                    }
            }
        }
        // A guided-intent chip on the Home sections preselects a category and
        // opens the same report sheet as the tab bar's Report action.
        .sheet(item: $reportRequest) { request in
            NavigationStack {
                ReportView(preselectedCategorySlug: request.categorySlug, prefill: request.prefill, onComplete: { id in
                    reportRequest = nil
                    if let id {
                        selectedIssueId = id
                    }
                })
            }
        }
    }
}

struct FeedContent: View {
    @Bindable var vm: FeedViewModel
    var homeVM: HomeViewModel?
    @Binding var showMap: Bool
    let onSelectIssue: (Int) -> Void
    let onReportIntent: (String) -> Void
    let authUser: AuthUser?
    let isAuthenticated: Bool
    let onSignInRequired: () -> Void
    @State private var debounceTask: Task<Void, Never>?
    /// Issue awaiting the "Help verify" confirmation dialog.
    @State private var verifyCandidate: Issue?

    var body: some View {
        ScrollView {
            LazyVStack(spacing: 0) {
                FeedHeroView(
                    user: authUser,
                    pulse: vm.nearPulse,
                    unreadCount: vm.unreadCount,
                    onMapTap: { showMap = true },
                    onNotificationsTap: {},  // Handled by tab
                    homePulse: homeVM?.home.nearPulse
                )
                .padding(.top, 8)
                .padding(.bottom, 12)

                if let homeVM {
                    HomeSectionsView(
                        home: homeVM.home,
                        authUser: authUser,
                        onSelectIssue: onSelectIssue,
                        onReportIntent: onReportIntent
                    )
                    .padding(.bottom, 12)
                }

                // Scope tabs
                Picker("Scope".loc, selection: Binding(get: { vm.scope }, set: { vm.setScope($0) })) {
                    ForEach(FeedScope.allCases.filter { isAuthenticated || $0 != .following }, id: \.self) { s in
                        Text(s.label).tag(s)
                    }
                }
                .pickerStyle(.segmented)
                .padding(.horizontal, 16)
                .padding(.bottom, 10)

                // Search bar (only for all/near)
                if vm.scope != .following {
                    HStack {
                        Image(systemName: "magnifyingglass").foregroundStyle(AppColors.ink3)
                        TextField("Search issues…".loc, text: Binding(
                            get: { vm.searchText },
                            set: { q in
                                vm.searchText = q
                                debounceTask?.cancel()
                                debounceTask = Task {
                                    try? await Task.sleep(nanoseconds: 400_000_000)
                                    guard !Task.isCancelled else { return }
                                    vm.setSearch(q)
                                }
                            }
                        ))
                        .submitLabel(.search)
                    }
                    .padding(10)
                    .background(AppColors.muted, in: RoundedRectangle(cornerRadius: 12))
                    .padding(.horizontal, 16)
                    .padding(.bottom, 12)
                }

                if vm.isOffline {
                    OfflineBannerView()
                        .padding(.horizontal, 16)
                        .padding(.bottom, 8)
                }

                if vm.isLoading {
                    LoadingView().frame(height: 200)
                } else if let err = vm.errorMessage {
                    ErrorStateView(message: err) { Task { await vm.load() } }
                        .frame(height: 300)
                } else if vm.issues.isEmpty {
                    EmptyStateView(icon: "doc.text.magnifyingglass",
                                   title: "No issues yet".loc,
                                   subtitle: "Be the first to report a civic issue in your area.".loc)
                        .frame(height: 300)
                } else {
                    // Prefetch distance: kick off the next page once a row ~8 from
                    // the end appears, so the list keeps scrolling without a visible
                    // stall waiting on the last row.
                    let prefetchIndex = max(0, vm.issues.count - 8)
                    ForEach(Array(vm.issues.enumerated()), id: \.element.id) { index, issue in
                        Button { onSelectIssue(issue.id) } label: {
                            IssueCard(issue: issue, onHelpVerify: {
                                Haptics.tap()
                                if isAuthenticated {
                                    verifyCandidate = issue
                                } else {
                                    onSignInRequired()
                                }
                            })
                                .padding(.horizontal, 12)
                                .padding(.vertical, 5)
                        }
                        .buttonStyle(.plain)
                        .task {
                            if index == prefetchIndex { await vm.loadMore() }
                        }
                    }
                    if vm.isLoadingMore {
                        ProgressView().tint(AppColors.brand).padding()
                    }
                }
            }
            .padding(.bottom, 120)
        }
        .background(AppColors.page)
        // "Help verify" confirms only after the citizen says they have seen it —
        // a vote is a public attestation, so it is never one stray tap.
        .confirmationDialog(
            verifyCandidate?.verification.gate == "fix" ? "Has it been fixed?".loc : "Is this issue real?".loc,
            isPresented: Binding(get: { verifyCandidate != nil }, set: { if !$0 { verifyCandidate = nil } }),
            titleVisibility: .visible,
            presenting: verifyCandidate
        ) { issue in
            Button(issue.verification.gate == "fix" ? "Confirm fix".loc : "Confirm".loc) {
                Task { await vm.helpVerify(issue) }
            }
            Button("View details".loc) { onSelectIssue(issue.id) }
            Button("Cancel".loc, role: .cancel) {}
        } message: { issue in
            Text(issue.title)
        }
        .alert("Error".loc, isPresented: Binding(
            get: { vm.actionError != nil },
            set: { if !$0 { vm.actionError = nil } }
        )) {
            Button("OK".loc) { vm.actionError = nil }
        } message: {
            Text(vm.actionError ?? "")
        }
        .refreshable {
            async let feedRefresh: Void = vm.refresh()
            async let homeRefresh: Void = homeVM?.load() ?? {}()
            _ = await (feedRefresh, homeRefresh)
        }
    }
}
