import Foundation
import CoreLocation

@Observable
@MainActor
final class ProfileViewModel {
    var isDetectingLocation = false
    var locationError: String?
    var myReports: [Issue] = []
    var isLoadingReports = false

    // Data-rights (DPDP) UI state.
    var isExporting = false
    var isDeleting = false
    var dataRightsError: String?
    /// Set when an export is ready — drives the share sheet. Cleared on dismiss.
    var exportFileURL: URL?

    private let profileService: ProfileService
    private let issuesService: IssuesService
    private let locationService: LocationService
    private let authVM: AuthViewModel

    init(deps: AppDependencies, authVM: AuthViewModel) {
        self.profileService = deps.profileService
        self.issuesService  = deps.issuesService
        self.locationService = deps.locationService
        self.authVM         = authVM
    }

    func detectAndSaveLocation() async {
        isDetectingLocation = true
        locationError = nil
        do {
            let loc = try await locationService.current()
            let resolved = try await profileService.resolveLocation(lat: loc.latitude, lon: loc.longitude)
            let updatedUser = try await profileService.saveLocation(resolved: resolved)
            authVM.updateUser(updatedUser)
        } catch {
            locationError = (error as? LocationError)?.errorDescription
                         ?? (error as? APIError)?.message
                         ?? error.localizedDescription
        }
        isDetectingLocation = false
    }

    func loadMyReports() async {
        isLoadingReports = true
        myReports = (try? await issuesService.myReports()) ?? []
        isLoadingReports = false
    }

    // MARK: - Data rights (DPDP)

    /// Fetch the user's data export, write it to a temp `.json` file, and expose its
    /// URL so the view can present a share sheet (save to Files, AirDrop, mail, …).
    func downloadMyData() async {
        isExporting = true
        dataRightsError = nil
        do {
            let data = try await profileService.exportMyData()
            let stamp = ISO8601DateFormatter().string(from: Date())
                .replacingOccurrences(of: ":", with: "-")
            let url = FileManager.default.temporaryDirectory
                .appendingPathComponent("nammatn-data-export-\(stamp).json")
            try data.write(to: url, options: .atomic)
            exportFileURL = url
        } catch {
            dataRightsError = (error as? APIError)?.message ?? error.localizedDescription
        }
        isExporting = false
    }

    /// Permanently delete the account. On success AuthViewModel flips to
    /// unauthenticated, which routes the app back to the login screen.
    func deleteAccount() async {
        isDeleting = true
        dataRightsError = nil
        do {
            try await authVM.deleteAccount()
        } catch {
            dataRightsError = (error as? APIError)?.message ?? error.localizedDescription
        }
        isDeleting = false
    }
}
