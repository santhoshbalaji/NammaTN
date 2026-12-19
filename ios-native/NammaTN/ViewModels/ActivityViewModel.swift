import Foundation
import WidgetKit

@Observable
@MainActor
final class ActivityViewModel {
    var reputation: Reputation?
    var leaderboard: [LeaderboardEntry] = []
    var myReports: [Issue] = []
    var isLoading = false
    var isBusy = false
    var errorMessage: String?

    private let service: ActivityService
    private let issuesService: IssuesService

    init(deps: AppDependencies) {
        self.service = deps.activityService
        self.issuesService = deps.issuesService
    }

    func load() async {
        isLoading = true
        errorMessage = nil
        do {
            async let rep     = service.reputation()
            async let lb      = service.leaderboard()
            async let reports = issuesService.myReports()
            let (r, l, reps)  = try await (rep, lb, reports)
            reputation  = r
            leaderboard = l
            myReports   = Array(reps.prefix(5))
            // Publish the citizen's total report count to the shared App Group for
            // the home-screen widget, then refresh the widget timelines.
            SharedStore.updateMyReports(r.stats.reportsFiled)
            WidgetCenter.shared.reloadAllTimelines()
        } catch {
            errorMessage = (error as? APIError)?.message ?? error.localizedDescription
        }
        isLoading = false
    }

    func toggleLeaderboard() async {
        guard let rep = reputation, !isBusy else { return }
        isBusy = true
        do {
            try await service.setLeaderboardOptIn(optIn: !rep.leaderboardOptIn)
            reputation = try await service.reputation()
        } catch {
            errorMessage = (error as? APIError)?.message ?? error.localizedDescription
        }
        isBusy = false
    }
}
