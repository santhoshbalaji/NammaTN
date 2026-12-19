import Foundation

// Central DI container — one singleton shared via @Environment throughout the app.
@Observable
@MainActor
final class AppDependencies {
    let tokenStore   = TokenStore()
    let api: APIClient
    let authService: AuthService
    let issuesService: IssuesService
    let homeService: HomeService
    let profileService: ProfileService
    let moderationService: ModerationService
    let notificationsService: NotificationsService
    let activityService: ActivityService
    let appConfigService: AppConfigService
    let devicesService: DevicesService
    let publicRecordsService: PublicRecordsService
    let facilitiesService: FacilitiesService
    let feedbackService: FeedbackService
    let socialService: SocialService
    let reportOutbox: ReportOutbox
    let feedSnapshotCache = FeedSnapshotCache()
    let locationService = LocationService()
    let appConfig: AppConfigStore

    /// Set by the AppDelegate when a push notification is tapped (its `userInfo`
    /// carried an `issueId`). The shell observes this and routes to the issue,
    /// mirroring the in-app deep-link path. Reset to nil once consumed.
    var pendingDeepLinkIssueId: Int?

    /// A section of an issue's detail page to scroll to once it opens (e.g. the X
    /// accountability section, anchor "x", from an X notification or the post-
    /// report "Share on X" invite). Consumed by the matching IssueDetailView.
    var pendingIssueAnchor: IssueAnchorRequest?

    /// Where to go back to after a sign-in prompt raised from inside a screen
    /// (e.g. "Sign in to link your post" on the X section). The shell re-routes
    /// here once it reappears after LoginView.
    var signInReturnLink: DeepLink?

    /// Set by a `nammatn://report` deep link (App Intent / Shortcut / Siri). The
    /// shell observes this and opens the report sheet. Reset to false once consumed.
    var pendingShowReport = false

    /// Optional pre-fill for the report sheet opened by `pendingShowReport` — set
    /// by a `https://nammatn.in/report?category=…&mineralAssetId=…` link (or the
    /// `nammatn://report` equivalent). Consumed together with `pendingShowReport`.
    var pendingReportPrefill: ReportPrefill?

    /// Set by the "Track my reports" App Intent. The shell observes this and
    /// switches to the Activity tab. Reset to false once consumed.
    var pendingShowActivity = false

    /// Apply a pending intent action handed over via the shared App Group by an
    /// out-of-process App Intent / Shortcut. Called on launch and on foreground.
    func consumePendingIntentAction() {
        switch SharedStore.consumePendingAction() {
        case "report": pendingShowReport = true
        case "track":  pendingShowActivity = true
        default:       break
        }
    }

    /// Apply a parsed deep link (Universal Link, custom scheme or push payload):
    /// an issue opens its detail; a report link opens the pre-filled report sheet.
    func route(_ link: DeepLink) {
        switch link {
        case .issue(let id, let anchor):
            if let anchor { pendingIssueAnchor = IssueAnchorRequest(issueId: id, anchor: anchor) }
            pendingDeepLinkIssueId = id
        case .report(let prefill):
            pendingReportPrefill = prefill
            pendingShowReport = true
        }
    }

    /// Take the pending scroll anchor if it targets `issueId`.
    func consumeIssueAnchor(for issueId: Int) -> String? {
        guard let req = pendingIssueAnchor, req.issueId == issueId else { return nil }
        pendingIssueAnchor = nil
        return req.anchor
    }

    init() {
        let ts  = TokenStore()
        let api = APIClient(tokenStore: ts)
        let appConfigService = AppConfigService(api: api)
        self.api                  = api
        self.authService          = AuthService(api: api, tokenStore: ts)
        self.issuesService        = IssuesService(api: api)
        self.homeService          = HomeService(api: api)
        self.profileService       = ProfileService(api: api)
        self.moderationService    = ModerationService(api: api)
        self.notificationsService = NotificationsService(api: api)
        self.activityService      = ActivityService(api: api)
        self.appConfigService     = appConfigService
        self.devicesService       = DevicesService(api: api)
        self.publicRecordsService = PublicRecordsService(api: api)
        self.facilitiesService    = FacilitiesService(api: api)
        self.feedbackService      = FeedbackService(api: api)
        self.socialService        = SocialService(api: api)
        self.reportOutbox         = ReportOutbox(api: api)
        self.appConfig            = AppConfigStore(service: appConfigService)
    }
}

/// A request to open an issue scrolled to one of its sections.
struct IssueAnchorRequest: Equatable, Sendable {
    let issueId: Int
    let anchor: String
}
