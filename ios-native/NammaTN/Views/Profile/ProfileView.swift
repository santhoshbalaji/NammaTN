import SwiftUI
import LocalAuthentication

struct ProfileView: View {
    @Environment(AppDependencies.self) private var deps
    @Environment(AuthViewModel.self) private var authVM
    @State private var vm: ProfileViewModel?
    @State private var showMyReports = false
    @State private var showLogoutAlert = false
    @State private var showLegal = false
    @State private var showBlocked = false
    @State private var showDeleteAccountAlert = false
    @State private var showFeedback = false

    var body: some View {
        Group {
            if let vm {
                ProfileContent(
                    vm: vm,
                    user: authVM.currentUser,
                    showMyReports: $showMyReports,
                    showLogoutAlert: $showLogoutAlert,
                    showLegal: $showLegal,
                    showBlocked: $showBlocked,
                    showDeleteAccountAlert: $showDeleteAccountAlert,
                    showFeedback: $showFeedback
                )
            } else {
                LoadingView()
            }
        }
        .navigationTitle("Profile".loc)
        .task {
            if vm == nil { vm = ProfileViewModel(deps: deps, authVM: authVM) }
        }
        .sheet(isPresented: $showMyReports) {
            NavigationStack { MyReportsView() }
        }
        .confirmationDialog("Sign out?".loc, isPresented: $showLogoutAlert, titleVisibility: .visible) {
            Button("Sign out".loc, role: .destructive) { Task { await authVM.logout() } }
            Button("Cancel".loc, role: .cancel) {}
        } message: {
            Text("You can sign back in anytime to keep tracking your reports.".loc)
        }
        .confirmationDialog("Delete account?".loc, isPresented: $showDeleteAccountAlert, titleVisibility: .visible) {
            Button("Delete account".loc, role: .destructive) {
                Task { await vm?.deleteAccount() }
            }
            Button("Cancel".loc, role: .cancel) {}
        } message: {
            Text("This permanently erases your account and reports. This cannot be undone.".loc)
        }
        // Present the data-export share sheet when a file becomes available.
        .onChange(of: vm?.exportFileURL) { _, url in
            guard let url else { return }
            let av = UIActivityViewController(activityItems: [url], applicationActivities: nil)
            av.completionWithItemsHandler = { _, _, _, _ in vm?.exportFileURL = nil }
            UIApplication.shared.firstKeyWindow?.rootViewController?.present(av, animated: true)
        }
        // Surface any data-rights failure (export/delete) to the user.
        .alert("Something went wrong".loc, isPresented: Binding(
            get: { vm?.dataRightsError != nil },
            set: { if !$0 { vm?.dataRightsError = nil } }
        )) {
            Button("Close".loc, role: .cancel) { vm?.dataRightsError = nil }
        } message: {
            Text(vm?.dataRightsError ?? "")
        }
        .sheet(isPresented: $showLegal) { LegalSheet() }
        .sheet(isPresented: $showBlocked) {
            NavigationStack { BlockedAccountsView() }
        }
        .sheet(isPresented: $showFeedback) {
            NavigationStack { FeedbackView() }
        }
    }
}

struct ProfileContent: View {
    @Bindable var vm: ProfileViewModel
    let user: AuthUser?
    @Binding var showMyReports: Bool
    @Binding var showLogoutAlert: Bool
    @Binding var showLegal: Bool
    @Binding var showBlocked: Bool
    @Binding var showDeleteAccountAlert: Bool
    @Binding var showFeedback: Bool

    var body: some View {
        List {
            Section {
                // Avatar + name
                HStack(spacing: 16) {
                    Circle()
                        .fill(AppColors.brand)
                        .frame(width: 60, height: 60)
                        .overlay(
                            Text(user?.initials ?? "?")
                                .font(.system(.title2, weight: .semibold))
                                .foregroundStyle(.white)
                        )
                    VStack(alignment: .leading, spacing: 3) {
                        Text(user?.displayName.isEmpty == false ? user!.displayName : "Citizen".loc)
                            .font(.system(.headline, weight: .semibold))
                            .foregroundStyle(AppColors.ink)
                        Text(user?.email ?? "")
                            .font(.subheadline)
                            .foregroundStyle(AppColors.ink2)
                    }
                }
                .padding(.vertical, 6)
            }

            Section("Location".loc) {
                if let label = user?.locationLabel {
                    LabelRow(icon: "mappin.circle", text: label)
                }
                if let ac = user?.assemblyConstituencyName {
                    LabelRow(icon: "checkmark.shield", text: "\("Constituency".loc) · \(ac)")
                }
                Button {
                    Task { await vm.detectAndSaveLocation() }
                } label: {
                    HStack {
                        if vm.isDetectingLocation {
                            ProgressView().tint(AppColors.brand)
                        } else {
                            Image(systemName: "location.fill")
                                .foregroundStyle(AppColors.brand)
                        }
                        Text(vm.isDetectingLocation ? "Detecting…".loc : "Detect my location".loc)
                            .foregroundStyle(AppColors.brand)
                    }
                }
                .disabled(vm.isDetectingLocation)
                if let err = vm.locationError {
                    Text(err).font(.caption).foregroundStyle(.red)
                }
            }

            LanguageSection()

            AppLockSection()

            Section("Reports".loc) {
                Button { showMyReports = true } label: {
                    Label("My reports".loc, systemImage: "list.bullet.clipboard")
                        .foregroundStyle(AppColors.ink)
                }
            }

            Section("Safety".loc) {
                Button { showBlocked = true } label: {
                    Label("Blocked accounts".loc, systemImage: "person.crop.circle.badge.xmark")
                        .foregroundStyle(AppColors.ink)
                }
            }

            // ── About NammaTN: what the platform is (and is not), plus product feedback ──
            Section {
                Button { showFeedback = true } label: {
                    Label("Share feedback".loc, systemImage: "bubble.left.and.text.bubble.right")
                        .foregroundStyle(AppColors.ink)
                }
            } header: {
                Text("About NammaTN".loc)
            } footer: {
                Text(PlatformDisclosure.key.loc)
            }

            Section("Legal".loc) {
                Button { showLegal = true } label: {
                    Label("Privacy & data".loc, systemImage: "hand.raised")
                        .foregroundStyle(AppColors.ink)
                }
                Button {
                    guard let url = URL(string: "https://nammatn.in/terms") else { return }
                    UIApplication.shared.open(url)
                } label: {
                    Label("Terms of service".loc, systemImage: "doc.text")
                        .foregroundStyle(AppColors.ink)
                }
            }

            // ── Data rights (DPDP): export + erase ──
            Section {
                Button {
                    Task { await vm.downloadMyData() }
                } label: {
                    HStack {
                        if vm.isExporting {
                            ProgressView().tint(AppColors.brand)
                        } else {
                            Image(systemName: "square.and.arrow.down")
                                .foregroundStyle(AppColors.brand)
                        }
                        Text(vm.isExporting ? "Preparing…".loc : "Download my data".loc)
                            .foregroundStyle(AppColors.ink)
                    }
                }
                .disabled(vm.isExporting || vm.isDeleting)

                Button(role: .destructive) {
                    showDeleteAccountAlert = true
                } label: {
                    HStack {
                        if vm.isDeleting {
                            ProgressView().tint(.red)
                        } else {
                            Image(systemName: "trash")
                        }
                        Text(vm.isDeleting ? "Deleting…".loc : "Delete account".loc)
                    }
                }
                .disabled(vm.isExporting || vm.isDeleting)
            } header: {
                Text("Your data".loc)
            } footer: {
                Text("Download a copy of everything we hold for you, or permanently delete your account.".loc)
            }

            Section {
                Button(role: .destructive) {
                    showLogoutAlert = true
                } label: {
                    Label("Sign out".loc, systemImage: "rectangle.portrait.and.arrow.right")
                }
            }
        }
        .listStyle(.insetGrouped)
    }
}

struct LabelRow: View {
    let icon: String
    let text: String

    var body: some View {
        Label(text, systemImage: icon)
            .font(.subheadline)
            .foregroundStyle(AppColors.ink2)
    }
}

/// English ⇄ தமிழ் language picker. Persists the choice to @AppStorage (mirroring
/// the web app's localStorage toggle); NammaTNApp rebuilds the view tree on change
/// so every `.loc` string re-resolves against the new language bundle.
struct LanguageSection: View {
    @AppStorage(LanguagePreference.storageKey) private var languageCode = LanguagePreference.default

    var body: some View {
        Section("Language".loc) {
            Picker("Language".loc, selection: $languageCode) {
                ForEach(LanguagePreference.all, id: \.code) { lang in
                    Text(lang.label).tag(lang.code)
                }
            }
            .pickerStyle(.segmented)
            .onChange(of: languageCode) { _, _ in Haptics.selection() }
        }
    }
}

/// Opt-in App Lock toggle — requires Face ID / Touch ID / device passcode on
/// every return to the foreground. Off by default (see `AppLockSetting`).
struct AppLockSection: View {
    @AppStorage(AppLockSetting.storageKey) private var appLockEnabled = AppLockSetting.default

    /// Label reflects whichever device-owner method is actually available so we
    /// never claim "Face ID" on a Touch ID device or vice versa.
    private var methodLabel: String {
        let context = LAContext()
        var error: NSError?
        guard context.canEvaluatePolicy(.deviceOwnerAuthentication, error: &error) else {
            return "App Lock".loc
        }
        switch context.biometryType {
        case .faceID:  return "Face ID".loc
        case .touchID: return "Touch ID".loc
        default:       return "App Lock".loc
        }
    }

    var body: some View {
        Section {
            Toggle(isOn: $appLockEnabled) {
                Label(methodLabel, systemImage: "faceid")
                    .foregroundStyle(AppColors.ink)
            }
            .tint(AppColors.brand)
            .onChange(of: appLockEnabled) { _, _ in Haptics.selection() }
        } header: {
            Text("Security".loc)
        } footer: {
            Text("Require Face ID, Touch ID, or your device passcode to open NammaTN.".loc)
        }
    }
}

struct MyReportsView: View {
    @Environment(AppDependencies.self) private var deps
    @State private var issues: [Issue] = []
    @State private var outboxCount = 0
    @State private var isLoading = true
    @State private var selectedId: Int?

    var body: some View {
        Group {
            if isLoading {
                LoadingView()
            } else if issues.isEmpty && outboxCount == 0 {
                EmptyStateView(icon: "doc.text.magnifyingglass",
                               title: "No reports yet".loc,
                               subtitle: "Your reported civic issues will appear here.".loc)
            } else {
                List {
                    // Outbox pending banner
                    if outboxCount > 0 {
                        HStack(spacing: 12) {
                            Image(systemName: "icloud.and.arrow.up")
                                .foregroundStyle(AppColors.brand)
                            VStack(alignment: .leading, spacing: 2) {
                                Text(outboxCount == 1 ? "1 report waiting to send".loc : "\(outboxCount) \("reports waiting to send".loc)")
                                    .font(.system(.footnote, weight: .medium))
                                    .foregroundStyle(AppColors.ink)
                                Text("Will send automatically when back online.".loc)
                                    .font(.caption).foregroundStyle(AppColors.ink3)
                            }
                            Spacer()
                            Button("Retry".loc) {
                                Task {
                                    outboxCount = await deps.reportOutbox.flush() == 0
                                        ? await deps.reportOutbox.count : outboxCount
                                    issues = (try? await deps.issuesService.myReports()) ?? []
                                    outboxCount = await deps.reportOutbox.count
                                }
                            }
                            .font(.callout.weight(.medium))
                            .foregroundStyle(AppColors.brand)
                        }
                        .padding(12)
                        .background(AppColors.brandSoft, in: RoundedRectangle(cornerRadius: 12))
                        .listRowBackground(Color.clear)
                        .listRowInsets(EdgeInsets(top: 8, leading: 12, bottom: 4, trailing: 12))
                    }

                    ForEach(issues) { issue in
                        Button { selectedId = issue.id } label: {
                            IssueCard(issue: issue).padding(.vertical, 4)
                        }
                        .buttonStyle(.plain)
                        .listRowBackground(Color.clear)
                        .listRowInsets(EdgeInsets(top: 4, leading: 12, bottom: 4, trailing: 12))
                    }
                }
                .listStyle(.plain)
            }
        }
        .navigationTitle("My Reports".loc)
        .navigationDestination(item: $selectedId) { id in
            IssueDetailView(issueId: id)
                .id(id)
        }
        .task {
            async let fetchedIssues = deps.issuesService.myReports()
            async let fetchedCount = deps.reportOutbox.count
            issues = (try? await fetchedIssues) ?? []
            outboxCount = await fetchedCount
            isLoading = false
        }
    }
}

struct LegalSheet: View {
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        NavigationStack {
            List {
                Section {
                    LegalLink(icon: "hand.raised.fill",    label: "Privacy Policy".loc,  path: "privacy")
                    LegalLink(icon: "doc.text.fill",       label: "Terms of service".loc, path: "terms")
                    LegalLink(icon: "exclamationmark.shield.fill", label: "Disclaimer".loc, path: "disclaimer")
                }
            }
            .listStyle(.insetGrouped)
            .navigationTitle("Privacy & data".loc)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .navigationBarTrailing) {
                    Button("Done".loc) { dismiss() }
                }
            }
        }
        .presentationDetents([.medium])
    }
}

struct LegalLink: View {
    let icon: String
    let label: String
    let path: String

    var body: some View {
        Button {
            guard let url = URL(string: "https://nammatn.in/\(path)") else { return }
            UIApplication.shared.open(url)
        } label: {
            HStack {
                Label(label, systemImage: icon).foregroundStyle(AppColors.ink)
                Spacer()
                Image(systemName: "arrow.up.right.square").foregroundStyle(AppColors.ink3)
            }
        }
    }
}
