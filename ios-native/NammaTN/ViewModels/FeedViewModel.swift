import Foundation
import WidgetKit

/** Account-only feed context is skipped entirely for public guest sessions. */
struct FeedRequestPolicy: Equatable, Sendable {
    let loadsAccountOnlyData: Bool

    static func forSession(isAuthenticated: Bool) -> FeedRequestPolicy {
        FeedRequestPolicy(loadsAccountOnlyData: isAuthenticated)
    }
}

@Observable
@MainActor
final class FeedViewModel {
    var issues: [Issue] = []
    var isLoading = false
    var isLoadingMore = false
    var errorMessage: String?
    /// Set when a reload fails but cached/current rows are still on screen —
    /// a soft banner rather than replacing the list with a blocking error.
    var isOffline = false
    var scope: FeedScope = .all
    var searchText = ""
    var hasMore = true
    var nearPulse = NearPulse()
    var categories: [IssueCategory] = kFallbackCategories
    var unreadCount = 0
    var outboxCount = 0
    /// Error from a card-level action ("Help verify") — shown as an alert so it
    /// never replaces the list.
    var actionError: String?

    /// Opaque cursor for the next page, per the shared web/Android/iOS keyset
    /// pagination contract. `nil` means either "first page" or "no more pages" —
    /// `hasMore` disambiguates which.
    private var nextCursor: String?

    private let pageSize = 30

    private let issuesService: IssuesService
    private let notificationsService: NotificationsService
    private let outbox: ReportOutbox
    private let snapshotCache: FeedSnapshotCache
    private let requestPolicy: FeedRequestPolicy

    /// The scope a cache seed/persist was last performed for, so a fast
    /// scope-switch doesn't seed stale rows from a race with an in-flight load.
    private var seededScope: FeedScope?

    /// Removes any repeated ids so the list always has unique identities — a
    /// duplicate id in a SwiftUI ForEach makes taps open the wrong row.
    private func deduped(_ list: [Issue]) -> [Issue] {
        var seen = Set<Int>()
        return list.filter { seen.insert($0.id).inserted }
    }

    /// "Help verify" from a feed card: casts a confirm on the issue's open gate
    /// (report, or fix once a fix is claimed) with the same vote call the detail
    /// screen and the push "Confirm" action use, then applies the new counts.
    func helpVerify(_ issue: Issue) async {
        let gate = issue.verification.gate
        do {
            let updated = try await issuesService.vote(id: issue.id, gate: gate, value: "confirm")
            if let idx = issues.firstIndex(where: { $0.id == issue.id }) {
                issues[idx].applyVerification(from: updated)
            }
        } catch {
            actionError = (error as? APIError)?.message ?? error.localizedDescription
        }
    }

    init(deps: AppDependencies, isAuthenticated: Bool) {
        self.issuesService = deps.issuesService
        self.notificationsService = deps.notificationsService
        self.outbox = deps.reportOutbox
        self.snapshotCache = deps.feedSnapshotCache
        self.requestPolicy = .forSession(isAuthenticated: isAuthenticated)
    }

    private func loadAccountContext() async throws -> (pulse: NearPulse, unread: Int) {
        guard requestPolicy.loadsAccountOnlyData else { return (NearPulse(), 0) }
        async let pulse = issuesService.nearPulse()
        async let unread = notificationsService.unreadCount()
        return try await (pulse, unread)
    }

    func load() async {
        // Seed instantly from disk before touching the network, so a cold
        // start (or a switch to a scope we haven't shown yet this session)
        // renders real rows on the very first frame instead of a full-screen
        // spinner. Skip while a search is active — the cache only ever holds
        // the unfiltered first page. `seededScope` guards against re-seeding
        // (and clobbering fresher in-memory rows) on a plain refresh of the
        // scope we're already showing.
        if seededScope != scope, searchText.isEmpty {
            let cached = await snapshotCache.load(scope: scope)
            if !cached.isEmpty {
                issues = cached
            }
            seededScope = scope
        }
        // Only show the full-screen loader when we have nothing to show yet —
        // a seeded cache means the list is already on screen.
        isLoading = issues.isEmpty
        await reload()
        isLoading = false
    }

    func refresh() async {
        // Pull-to-refresh has its own spinner — do NOT flip `isLoading`. Swapping the
        // list out for LoadingView mid-pull tears down the scroll view that owns the
        // refresh task, cancelling the in-flight requests (URLError.cancelled). Keep
        // the existing rows visible and just replace them when the data returns.
        await reload()
    }

    private func reload() async {
        errorMessage = nil
        let scopeAtRequest = scope
        let isSearching = !searchText.isEmpty
        nextCursor = nil
        hasMore = true
        do {
            async let pageRes  = issuesService.feedPage(scope: scope, cursor: nil, search: searchText.isEmpty ? nil : searchText, limit: pageSize)
            async let cats     = issuesService.categories()
            async let account  = loadAccountContext()
            let (p, c, accountContext) = try await (pageRes, cats, account)
            let fresh    = deduped(p.issues)
            issues       = fresh
            isOffline    = false
            nearPulse    = accountContext.pulse
            categories   = c.isEmpty ? kFallbackCategories : c
            unreadCount  = accountContext.unread
            nextCursor   = p.nextCursor
            hasMore      = p.hasMore
            // Publish the near-pulse to the shared App Group so the home-screen
            // widget can show it; refresh the widget timelines.
            SharedStore.updatePulse(
                near: accountContext.pulse.nearCount,
                total: accountContext.pulse.total,
                locationLabel: accountContext.pulse.locationLabel
            )
            WidgetCenter.shared.reloadAllTimelines()
            // Persist the first page as the cold-start/offline seed for this
            // scope. Never cache while a search is active — the cache is only
            // ever the unfiltered first page.
            if !isSearching {
                seededScope = scopeAtRequest
                await snapshotCache.save(fresh, scope: scopeAtRequest)
            }
        } catch {
            // A cancelled request (interrupted refresh / superseded load) is not a
            // failure — leave the current list untouched, show no error.
            if let api = error as? APIError, api.isCancelled { return }
            // If we already have rows on screen (from a cache seed or a prior
            // successful load), don't blow the list away with a blocking error —
            // this is the offline case, so keep the cached rows and show a soft
            // banner instead.
            if !issues.isEmpty {
                isOffline = true
            } else {
                errorMessage = (error as? APIError)?.message ?? error.localizedDescription
            }
        }
        outboxCount = await outbox.count
    }

    func loadMore() async {
        guard !isLoadingMore, hasMore, scope != .following else { return }
        isLoadingMore = true
        do {
            let p = try await issuesService.feedPage(scope: scope, cursor: nextCursor, search: searchText.isEmpty ? nil : searchText, limit: pageSize)
            // Only append ids we don't already have — never create duplicate rows.
            let existing = Set(issues.map(\.id))
            let fresh = p.issues.filter { !existing.contains($0.id) }
            issues.append(contentsOf: fresh)
            nextCursor = p.nextCursor
            hasMore = p.hasMore && !fresh.isEmpty
        } catch {}
        isLoadingMore = false
    }

    func setScope(_ s: FeedScope) {
        scope = s
        Task { await load() }
    }

    func setSearch(_ q: String) {
        searchText = q
        Task { await load() }
    }

    func invalidateIssue(_ updated: IssueDetail) {
        if let idx = issues.firstIndex(where: { $0.id == updated.id }) {
            // Rebuild the list-card from the detail model
            issues[idx] = issues[idx] // trigger re-render; detail shows on its own screen
        }
    }
}
