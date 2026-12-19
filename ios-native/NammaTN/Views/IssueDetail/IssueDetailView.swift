import SwiftUI
import MapKit
import PhotosUI

struct IssueDetailView: View {
    let issueId: Int
    @Environment(AppDependencies.self) private var deps
    @Environment(AuthViewModel.self) private var authVM
    @State private var vm: IssueDetailViewModel?
    @State private var showMarkFixed = false
    @State private var showUpdateSheet = false
    @State private var showReportSheet = false

    var body: some View {
        Group {
            if let vm {
                IssueDetailContent(
                    vm: vm,
                    isAuthenticated: authVM.isAuthenticated,
                    showMarkFixed: $showMarkFixed,
                    showUpdateSheet: $showUpdateSheet
                )
            } else {
                LoadingView()
            }
        }
        .task {
            if vm == nil {
                let v = IssueDetailViewModel(issueId: issueId, deps: deps)
                vm = v
                consumeAnchor()
                await v.load()
            }
        }
        // An X notification / "Share on X" tap for THIS issue while it is already
        // on screen: scroll to the X section again.
        .onChange(of: deps.pendingIssueAnchor) { _, _ in consumeAnchor() }
        .navigationTitle("Issue".loc)
        .navigationBarTitleDisplayMode(.inline)
        // Redact this screen while a recording/mirroring is in progress — a
        // women-safety / sensitive report must never be exposed to a capture.
        .sensitiveContent(vm?.detail?.sensitive ?? false)
        .toolbar {
            if let d = vm?.detail {
                ToolbarItem(placement: .navigationBarTrailing) {
                    Menu {
                        // Share the canonical web link (unfurls with the issue's
                        // title + photo), with the title as subject / message.
                        ShareLink(
                            item: d.webURL,
                            subject: Text(d.title),
                            message: Text("\(d.title)\n\("Seen this too? Confirm it on NammaTN:".loc)"),
                            preview: SharePreview(d.title)
                        ) {
                            Label("Share".loc, systemImage: "square.and.arrow.up")
                        }
                        if authVM.isAuthenticated {
                            Button(role: .destructive) { showReportSheet = true } label: {
                                Label("Report".loc, systemImage: "flag")
                            }
                        }
                    } label: {
                        Image(systemName: "ellipsis.circle")
                    }
                    .accessibilityLabel("More".loc)
                }
            }
        }
        .sheet(isPresented: $showReportSheet) {
            ReportContentSheet(target: .issue, targetId: String(issueId))
        }
    }

    /// Deep link / notification aimed at a section of this issue (anchor "x").
    private func consumeAnchor() {
        guard let vm, let anchor = deps.consumeIssueAnchor(for: issueId) else { return }
        if anchor == XAccountability.anchor { vm.x.requestScroll() }
    }
}

// MARK: - Detail Content

struct IssueDetailContent: View {
    @Bindable var vm: IssueDetailViewModel
    let isAuthenticated: Bool
    @Binding var showMarkFixed: Bool
    @Binding var showUpdateSheet: Bool
    @State private var showPhotoFullscreen = false

    /// Verified official X accounts from the loaded X tracker, placed per authority.
    private func xHandles(_ detail: IssueDetail) -> XAuthorityHandles {
        guard let authorities = vm.x.tracker?.authorities, !authorities.isEmpty else { return .empty }
        return XAuthorityHandles.place(authorities, localBodyName: detail.routedTo?.localBodyName)
    }

    var body: some View {
        if let err = vm.errorMessage, vm.detail == nil {
            ErrorStateView(message: err) { Task { await vm.refresh() } }
        } else if let detail = vm.detail {
            ScrollViewReader { proxy in
            ScrollView {
                VStack(alignment: .leading, spacing: 0) {

                    // Hero photo – tap to zoom
                    if let url = detail.photoUrl.flatMap({ URL(string: $0) }) {
                        ZStack(alignment: .bottomTrailing) {
                            // Fixed-size box that the photo fills/crops INTO via an
                            // overlay — so a wide/high-res image can't stretch the
                            // layout wider than the screen (.frame(maxWidth:.infinity)
                            // alone does not cap an aspect-fill image's width).
                            Color.clear
                                .frame(maxWidth: .infinity)
                                .frame(height: 240)
                                .overlay { CachedAsyncImage(url: url) }
                                .clipped()
                                .clipShape(RoundedRectangle(cornerRadius: 16))
                            Button { showPhotoFullscreen = true } label: {
                                Image(systemName: "arrow.up.left.and.arrow.down.right")
                                    .font(.system(.footnote, weight: .semibold))
                                    .foregroundStyle(.white)
                                    .padding(7)
                                    .glassControl(in: RoundedRectangle(cornerRadius: 8))
                            }
                            .padding(10)
                        }
                        .contentShape(Rectangle())
                        .onTapGesture { showPhotoFullscreen = true }
                        .padding(.horizontal, 14)
                        .padding(.top, 10)
                        .fullScreenCover(isPresented: $showPhotoFullscreen) {
                            PhotoFullscreenView(url: url) { showPhotoFullscreen = false }
                        }
                    }

                    VStack(alignment: .leading, spacing: 16) {
                        // Title + status
                        HStack(alignment: .top) {
                            Text(detail.title)
                                .font(.system(.title2, weight: .bold))
                                .foregroundStyle(AppColors.ink)
                                // Allow the title to wrap instead of claiming its full
                                // single-line width (which stretched the whole column
                                // wider than the screen and clipped every line).
                                .fixedSize(horizontal: false, vertical: true)
                                .frame(maxWidth: .infinity, alignment: .leading)
                            StatusPill(status: detail.displayStatus)
                        }

                        // Private badge
                        if !detail.isPublic {
                            Label("Private report".loc, systemImage: "lock.fill")
                                .font(.caption)
                                .foregroundStyle(.white)
                                .padding(.horizontal, 10)
                                .padding(.vertical, 5)
                                .background(AppColors.navy, in: Capsule())
                        }

                        // Meta
                        VStack(alignment: .leading, spacing: 6) {
                            if !detail.placeLabel.isEmpty {
                                Label(detail.placeLabel, systemImage: "mappin.circle")
                                    .font(.subheadline)
                                    .foregroundStyle(AppColors.ink2)
                            }
                            if let cat = detail.categoryName {
                                Label(cat, systemImage: "tag")
                                    .font(.subheadline)
                                    .foregroundStyle(AppColors.ink2)
                            }
                            if let name = detail.reporterName {
                                Label("\("Reported by".loc) \(name)", systemImage: "person")
                                    .font(.caption)
                                    .foregroundStyle(AppColors.ink3)
                            }
                            RelativeTimeLabel(date: detail.createdAt)
                        }

                        // Description
                        if !detail.description.isEmpty {
                            Text(detail.description)
                                .font(.body)
                                .foregroundStyle(AppColors.ink2)
                        }

                        Divider()

                        // 5-stage progress timeline
                        VStack(alignment: .leading, spacing: 10) {
                            Text("Progress".loc)
                                .font(.subheadline.weight(.semibold))
                                .foregroundStyle(AppColors.ink)
                            IssueProgressTimeline(detail: detail)
                        }

                        Divider()

                        // Verification / sensitive banner
                        if detail.sensitive {
                            SensitiveDetailBanner()
                        } else if isAuthenticated {
                            VerificationSection(detail: detail, vm: vm, showMarkFixed: $showMarkFixed)
                        } else {
                            GuestVerificationSummary(detail: detail)
                        }

                        Divider()

                        // Public classification (never "routed to": the report is not
                        // sent to or acknowledged by any department / Minister / MLA).
                        PublicClassificationCard(
                            detail: detail, x: xHandles(detail),
                            canTagOnX: vm.x.tracker?.draft != nil,
                            onTagOnX: { vm.x.requestScroll() }
                        )
                        Divider()

                        // X accountability (citizen-posted, official-tagged threads).
                        // Anchor "x": X notifications and the post-report "Share on
                        // X" invite scroll here once it has loaded. Renders nothing
                        // until loaded / on a load error, so the Divider is inside.
                        IssueXTrackerSection(vm: vm.x, detail: detail, isAuthenticated: isAuthenticated)
                            .id(XAccountability.anchor)
                        if vm.x.tracker != nil { Divider() }

                        // Right-to-Service department SLA track
                        if let svc = vm.serviceStatus {
                            ServiceStatusCard(status: svc, isReporter: detail.isReporter, vm: vm)
                            Divider()
                        }

                        // Read-only police track (set only when TN Police has acted)
                        if let policeStatus = detail.policeStatus {
                            PoliceStatusCard(
                                policeStatus: policeStatus,
                                policeStatusAt: detail.policeStatusAt,
                                policeFirRef: detail.policeFirRef
                            )
                            Divider()
                        }

                        // Map pin
                        if let lat = detail.latitude, let lng = detail.longitude {
                            MiniMapView(lat: lat, lng: lng)
                            Divider()
                        }

                        // MLA, with verified X accounts of the MLA, Minister(s) and
                        // CM's Office next to them (web `xRole('mla')` / `xLeaders`).
                        if detail.mlaName != nil || !xHandles(detail).leaders.isEmpty {
                            ElectedRepsXBlock(detail: detail, x: xHandles(detail))
                            Divider()
                        }

                        // Related public records (Assembly · department · Minister)
                        if !vm.accountabilityLinks.isEmpty {
                            AccountabilitySection(links: vm.accountabilityLinks)
                            Divider()
                        }

                        // Updates thread
                        UpdatesSection(updates: vm.updates)

                        // Reporter-only secondary actions
                        if detail.isReporter && isAuthenticated {
                            Divider()
                            ReporterActions(detail: detail, vm: vm, showUpdateSheet: $showUpdateSheet)
                        }
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(16)
                }
                .padding(.bottom, 100)
            }
            .background(AppColors.page)
            .onChange(of: vm.x.scrollRequest) { _, _ in
                // Let the freshly loaded section lay out before scrolling to it.
                Task { @MainActor in
                    try? await Task.sleep(for: .milliseconds(150))
                    withAnimation { proxy.scrollTo(XAccountability.anchor, anchor: .top) }
                }
            }
            }
            .refreshable { await vm.refresh() }
            .safeAreaInset(edge: .bottom) {
                if isAuthenticated {
                    FollowBar(detail: detail, vm: vm)
                }
            }
            .sheet(isPresented: $showMarkFixed) {
                MarkFixedSheet(issueId: detail.id, vm: vm)
            }
            .sheet(isPresented: $showUpdateSheet) {
                PostUpdateSheet(vm: vm)
            }
            .alert("Error".loc, isPresented: .constant(vm.errorMessage != nil && vm.detail != nil)) {
                Button("OK".loc) { vm.errorMessage = nil }
            } message: {
                Text(vm.errorMessage ?? "")
            }
        } else {
            LoadingView()
        }
    }
}

private struct GuestVerificationSummary: View {
    let detail: IssueDetail

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text("Community verification".loc)
                .font(.subheadline.weight(.semibold))
                .foregroundStyle(AppColors.ink)
            VerificationMeterView(state: detail.verification)
            Text("\(detail.reportConfirms) \("confirmed".loc) · \(detail.reportDisputes) \("disputed".loc)")
                .font(.caption)
                .foregroundStyle(AppColors.ink3)
            Text("Sign in to confirm, dispute or follow this issue.".loc)
                .font(.caption)
                .foregroundStyle(AppColors.ink2)
        }
    }
}

// MARK: - Photo fullscreen

struct PhotoFullscreenView: View {
    let url: URL
    let onDismiss: () -> Void

    var body: some View {
        ZStack(alignment: .topTrailing) {
            Color.black.ignoresSafeArea()
            AsyncImage(url: url) { phase in
                switch phase {
                case .success(let img):
                    img.resizable().scaledToFit()
                        .frame(maxWidth: .infinity, maxHeight: .infinity)
                case .failure:
                    Image(systemName: "photo.slash")
                        .font(.largeTitle).foregroundStyle(.white.opacity(0.5))
                default:
                    ProgressView().tint(.white)
                }
            }
            Button(action: onDismiss) {
                Image(systemName: "xmark.circle.fill")
                    .font(.title)
                    .foregroundStyle(.white.opacity(0.9))
                    .background(Color.black.opacity(0.35), in: Circle())
            }
            .padding(.top, 56)
            .padding(.trailing, 20)
        }
        .onTapGesture { onDismiss() }
    }
}

// MARK: - Progress Timeline

fileprivate enum TimelineStage { case done, active, pending }

struct IssueProgressTimeline: View {
    let detail: IssueDetail

    private var stages: [(TimelineStage, String, String)] {
        [
            (.done, "Reported".loc, "Submitted to the public record".loc),
            (
                detail.reportVerified ? .done : .active,
                "Community verification".loc,
                detail.reportVerified
                    ? "\(detail.reportConfirms) \("citizens confirmed it".loc)"
                    : "\(detail.reportConfirms) \("of 3 confirmations needed".loc)"
            ),
            (
                detail.fixClaimed ? .done : (detail.reportVerified ? .active : .pending),
                "Department response".loc,
                "\("Classified under".loc) \(detail.routedTo?.departmentName ?? detail.departmentName ?? "the relevant department".loc)"
            ),
            (
                detail.fixClaimed ? .done : .pending,
                "Reporter marks it fixed".loc,
                detail.fixClaimed ? "Marked fixed — community verifying".loc : "Awaiting a fix".loc
            ),
            (
                detail.resolved ? .done : .pending,
                "Resolved".loc,
                detail.resolved ? "Confirmed fixed by the community".loc : "Not yet resolved".loc
            ),
        ]
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            ForEach(Array(stages.enumerated()), id: \.offset) { i, stage in
                TimelineStageRow(
                    stage: stage.0,
                    title: stage.1,
                    subtitle: stage.2,
                    isLast: i == stages.count - 1
                )
            }
        }
    }
}

private struct TimelineStageRow: View {
    let stage: TimelineStage
    let title: String
    let subtitle: String
    let isLast: Bool

    private var dotBorder: Color {
        switch stage {
        case .done:    return AppColors.statusResolved
        case .active:  return AppColors.brand
        case .pending: return AppColors.border
        }
    }
    private var dotFill: Color {
        switch stage {
        case .done:    return AppColors.statusResolved
        case .active:  return AppColors.brand
        case .pending: return AppColors.page
        }
    }

    var body: some View {
        HStack(alignment: .top, spacing: 10) {
            // Timeline column: dot + connecting line
            VStack(spacing: 2) {
                ZStack {
                    Circle().fill(dotFill)
                        .overlay(Circle().strokeBorder(dotBorder, lineWidth: 2))
                        .frame(width: 14, height: 14)
                    if stage == .done {
                        Image(systemName: "checkmark")
                            .font(.system(size: 7.5, weight: .bold))
                            .foregroundStyle(.white)
                    } else if stage == .active {
                        Circle().fill(.white).frame(width: 5, height: 5)
                    }
                }
                if !isLast {
                    Rectangle().fill(AppColors.border).frame(width: 2, height: 28)
                }
            }
            .frame(width: 14)

            // Text column
            VStack(alignment: .leading, spacing: 2) {
                Text(title)
                    .font(.system(.footnote, weight: stage != .pending ? .semibold : .regular))
                    .foregroundStyle(stage != .pending ? AppColors.ink : AppColors.ink3)
                Text(subtitle)
                    .font(.system(.caption2))
                    .foregroundStyle(AppColors.ink3)
                    .fixedSize(horizontal: false, vertical: true)
            }
            .padding(.bottom, isLast ? 0 : 12)
            .frame(maxWidth: .infinity, alignment: .leading)
        }
    }
}

// MARK: - Sensitive Banner (detail view variant)

struct SensitiveDetailBanner: View {
    private let rose800 = Color(red: 0.62, green: 0.07, blue: 0.24)
    private let rose700 = Color(red: 0.74, green: 0.07, blue: 0.24)
    private let rose50  = Color(red: 1.0,  green: 0.94, blue: 0.95)
    private let rose200 = Color(red: 0.99, green: 0.80, blue: 0.83)

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(spacing: 8) {
                Image(systemName: "lock.shield.fill").foregroundStyle(rose700)
                Text("Confidential report".loc)
                    .font(.system(.subheadline, weight: .semibold))
                    .foregroundStyle(rose800)
            }
            Text("Community verification is disabled for safety reports — handled confidentially.".loc)
                .font(.system(.footnote))
                .foregroundStyle(rose800)
                .fixedSize(horizontal: false, vertical: true)
            Button {
                guard let url = URL(string: "tel://112") else { return }
                UIApplication.shared.open(url)
            } label: {
                Label("Call 112 Emergency".loc, systemImage: "phone.fill")
                    .frame(maxWidth: .infinity)
            }
            .buttonStyle(.borderedProminent)
            .tint(rose700)
        }
        .padding(14)
        .background(rose50, in: RoundedRectangle(cornerRadius: 14))
        .overlay(RoundedRectangle(cornerRadius: 14).stroke(rose200, lineWidth: 1))
    }
}

// MARK: - Verification Section

struct VerificationSection: View {
    let detail: IssueDetail
    @Bindable var vm: IssueDetailViewModel
    @Binding var showMarkFixed: Bool

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {

            // N/3 community-confirmation meter (report gate, or fix gate once a fix is claimed)
            VerificationMeterView(state: detail.verification)

            // Reporter header / non-reporter prompt
            if detail.isReporter {
                Text("You reported this".loc)
                    .font(.subheadline.weight(.semibold)).foregroundStyle(AppColors.ink)
                Text("\(detail.reportConfirms) \("confirmed".loc) · \(detail.reportDisputes) \("disputed".loc)")
                    .font(.caption).foregroundStyle(AppColors.ink3)
            } else {
                Text("Is this issue real?".loc)
                    .font(.subheadline.weight(.semibold)).foregroundStyle(AppColors.ink)
                Text("3 confirmations verify it · 3 disputes contest it · tap again to undo.".loc)
                    .font(.caption).foregroundStyle(AppColors.ink3)
                    .fixedSize(horizontal: false, vertical: true)
                HStack(spacing: 10) {
                    VoteButton(
                        label: "Confirm".loc,
                        icon: "checkmark.circle.fill",
                        count: detail.reportConfirms,
                        active: detail.myReportVote == "confirm",
                        activeColor: AppColors.statusVerified
                    ) {
                        Haptics.tap()
                        Task { await vm.vote(gate: "report", value: "confirm") }
                    }
                    VoteButton(
                        label: "Dispute".loc,
                        icon: "xmark.circle",
                        count: detail.reportDisputes,
                        active: detail.myReportVote == "dispute",
                        activeColor: AppColors.statusDisputed
                    ) {
                        Haptics.tap()
                        Task { await vm.vote(gate: "report", value: "dispute") }
                    }
                }
            }

            // "Resolved it?" card for reporters while fix not yet claimed
            if detail.isReporter && detail.fixStatus == "none" {
                Divider()
                VStack(alignment: .leading, spacing: 8) {
                    Text("Resolved it?".loc)
                        .font(.subheadline.weight(.semibold)).foregroundStyle(AppColors.ink)
                    Text("Mark it fixed and the community will verify.".loc)
                        .font(.caption).foregroundStyle(AppColors.ink2)
                    Button {
                        Haptics.tap()
                        showMarkFixed = true
                    } label: {
                        Label("Mark as fixed".loc, systemImage: "checkmark.seal.fill")
                            .frame(maxWidth: .infinity)
                    }
                    .buttonStyle(.borderedProminent)
                    .tint(AppColors.statusResolved)
                }
                .padding(12)
                .background(AppColors.muted, in: RoundedRectangle(cornerRadius: 12))
            }

            // Fix vote section (visible when reporter claims a fix)
            if detail.fixClaimed {
                Divider()
                if detail.isReporter {
                    HStack(spacing: 8) {
                        Image(systemName: "checkmark.seal.fill")
                            .foregroundStyle(AppColors.statusResolved)
                        Text(detail.fixedNote?.isEmpty == false ? detail.fixedNote! : "You marked this fixed.".loc)
                            .font(.subheadline).foregroundStyle(AppColors.ink2)
                    }
                } else {
                    Text("Has it been fixed?".loc)
                        .font(.subheadline.weight(.semibold)).foregroundStyle(AppColors.ink)
                    if let note = detail.fixedNote {
                        Text(note).font(.caption).foregroundStyle(AppColors.ink2)
                    }
                    HStack(spacing: 10) {
                        VoteButton(
                            label: "Confirm fix".loc,
                            icon: "checkmark.seal.fill",
                            count: detail.fixConfirms,
                            active: detail.myFixVote == "confirm",
                            activeColor: AppColors.statusResolved
                        ) {
                            Haptics.tap()
                            Task { await vm.vote(gate: "fix", value: "confirm") }
                        }
                        VoteButton(
                            label: "Dispute fix".loc,
                            icon: "xmark.seal",
                            count: detail.fixDisputes,
                            active: detail.myFixVote == "dispute",
                            activeColor: AppColors.statusDisputed
                        ) {
                            Haptics.tap()
                            Task { await vm.vote(gate: "fix", value: "dispute") }
                        }
                    }
                }
            }
        }
    }
}

// MARK: - Vote Button

struct VoteButton: View {
    let label: String
    let icon: String
    let count: Int
    let active: Bool
    let activeColor: Color
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 6) {
                Image(systemName: icon)
                    .font(.system(.subheadline))
                Text("\(count) \(label)")
                    .font(.system(.footnote, weight: .medium))
                    .contentTransition(.numericText())
            }
            .foregroundStyle(active ? activeColor : AppColors.ink2)
            .padding(.horizontal, 12)
            .padding(.vertical, 11)
            .frame(maxWidth: .infinity)
            .background(
                RoundedRectangle(cornerRadius: 10)
                    .fill(active ? activeColor.opacity(0.12) : AppColors.muted)
                    .overlay(RoundedRectangle(cornerRadius: 10)
                        .stroke(active ? activeColor : AppColors.border, lineWidth: 1))
            )
            .animation(.spring(response: 0.25, dampingFraction: 0.8), value: active)
        }
        .buttonStyle(.plain)
    }
}

// MARK: - Follow Bar

struct FollowBar: View {
    let detail: IssueDetail
    @Bindable var vm: IssueDetailViewModel

    var body: some View {
        HStack(spacing: 12) {
            Button {
                Haptics.tap()
                Task { await vm.toggleFollow() }
            } label: {
                Label(
                    detail.isFollowing ? "\("Following".loc) (\(detail.followerCount))" : "Follow".loc,
                    systemImage: detail.isFollowing ? "bell.fill" : "bell"
                )
                .font(.system(.subheadline, weight: .medium))
                .foregroundStyle(detail.isFollowing ? AppColors.brand : AppColors.ink2)
                .padding(.horizontal, 16).padding(.vertical, 12)
                .background(
                    RoundedRectangle(cornerRadius: 12)
                        .fill(detail.isFollowing ? AppColors.brandSoft : AppColors.muted)
                )
                .animation(.spring(response: 0.2, dampingFraction: 0.7), value: detail.isFollowing)
            }
            Spacer()
        }
        .padding(.horizontal, 16).padding(.vertical, 10)
        .glassControl(in: Rectangle())
    }
}

// MARK: - Public Classification Card

/// The issue's public classification (department / local authority / ward /
/// service agency / responsible official / SLA) with the mandatory disclosure
/// that the report was NOT sent to or acknowledged by any of them (P0-1, F-1).
struct PublicClassificationCard: View {
    let detail: IssueDetail
    /// Officials' verified X accounts, shown under the row they belong to.
    var x: XAuthorityHandles = .empty
    /// The X tracker has a draft post: offer "Tag them on X".
    var canTagOnX = false
    var onTagOnX: () -> Void = {}

    private var rows: [PublicClassification.Row] { PublicClassification.rows(for: detail, x: x) }

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            Label("Public classification".loc, systemImage: "tag.fill")
                .font(.caption.weight(.semibold)).foregroundStyle(AppColors.ink3)

            Text(PublicClassification.disclosureKey.loc)
                .font(.caption)
                .foregroundStyle(AppColors.ink2)
                .fixedSize(horizontal: false, vertical: true)
                .accessibilityAddTraits(.isStaticText)

            if detail.routedTo == nil {
                Text("Classification pending.".loc)
                    .font(.caption).foregroundStyle(AppColors.ink3)
            }

            ForEach(rows) { row in
                ClassificationRowView(row: row, handles: detail.routedTo == nil ? [] : x.handles(for: row.kind))
            }

            if !x.isEmpty {
                Divider()
                HStack(alignment: .firstTextBaseline, spacing: 8) {
                    Text("X accounts shown are verified from official sources.".loc)
                        .font(.caption2)
                        .foregroundStyle(AppColors.ink2)
                        .fixedSize(horizontal: false, vertical: true)
                    Spacer(minLength: 0)
                    if canTagOnX {
                        Button(action: onTagOnX) {
                            Label("Tag them on X".loc, systemImage: "arrow.down.right")
                                .font(.caption.weight(.semibold))
                                .foregroundStyle(AppColors.brand)
                        }
                        .buttonStyle(.plain)
                    }
                }
            }
        }
        .padding(12)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(AppColors.muted, in: RoundedRectangle(cornerRadius: 12))
    }
}

private struct ClassificationRowView: View {
    let row: PublicClassification.Row
    var handles: [XAuthorityHandles.Handle] = []

    var body: some View {
        HStack(alignment: .top, spacing: 10) {
            Image(systemName: row.systemImage)
                .font(.footnote)
                .foregroundStyle(AppColors.ink3)
                .frame(width: 18)
            VStack(alignment: .leading, spacing: 2) {
                Text(row.titleKey.loc)
                    .font(.caption2.weight(.semibold))
                    .foregroundStyle(AppColors.ink3)
                if let date = row.date {
                    Text(date, format: .dateTime.day().month(.abbreviated).year())
                        .font(.subheadline.weight(.medium))
                        .foregroundStyle(AppColors.ink)
                } else {
                    Text(row.value)
                        .font(.subheadline.weight(row.kind == .department ? .semibold : .medium))
                        .foregroundStyle(AppColors.ink)
                        .fixedSize(horizontal: false, vertical: true)
                }
                if let secondary = row.secondary, !secondary.isEmpty {
                    Text(secondary)
                        .font(.caption)
                        .foregroundStyle(AppColors.ink2)
                        .fixedSize(horizontal: false, vertical: true)
                }
                if let phone = row.phone, let url = URL(string: "tel://\(phone)") {
                    Button {
                        UIApplication.shared.open(url)
                    } label: {
                        Label(phone, systemImage: "phone.fill")
                            .font(.caption.weight(.medium))
                            .foregroundStyle(AppColors.brand)
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel("\("Call".loc) \(phone)")
                }
                if !handles.isEmpty {
                    XHandleChips(handles: handles).padding(.top, 2)
                }
            }
            Spacer(minLength: 0)
        }
    }
}

// MARK: - Verified X handles

/// Links to officials' verified X accounts ("𝕏 @handle" capsules), shown next
/// to the office or person they belong to (web `app-x-handles`).
struct XHandleChips: View {
    let handles: [XAuthorityHandles.Handle]

    var body: some View {
        FlowLayout(spacing: 6) {
            ForEach(handles) { h in
                if let url = h.url {
                    Link(destination: url) {
                        HStack(spacing: 3) {
                            Text(verbatim: "𝕏").font(.caption2.weight(.heavy))
                            Text(verbatim: "@\(h.handle)").font(.caption.weight(.semibold))
                                .lineLimit(1).truncationMode(.tail)
                        }
                        .foregroundStyle(AppColors.ink)
                        .padding(.leading, 6).padding(.trailing, 8).padding(.vertical, 2)
                        .background(AppColors.page, in: Capsule())
                        .overlay(Capsule().stroke(AppColors.border, lineWidth: 1))
                    }
                    .accessibilityElement(children: .ignore)
                    .accessibilityLabel("\(h.label) \("on X".loc): @\(h.handle)")
                    .accessibilityAddTraits(.isLink)
                }
            }
        }
    }
}

/// The MLA line with their verified X account, plus the Minister(s) and CM's
/// Office with theirs (web `reps-block`: `xRole('mla')` + `xLeaders`).
struct ElectedRepsXBlock: View {
    let detail: IssueDetail
    let x: XAuthorityHandles

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            if let mla = detail.mlaName {
                Label(
                    mla + (detail.mlaParty.map { " · \($0)" } ?? ""),
                    systemImage: "person.badge.shield.checkmark"
                )
                .font(.subheadline)
                .foregroundStyle(AppColors.ink2)
                if !x.mla.isEmpty { XHandleChips(handles: x.mla).padding(.leading, 28) }
            }
            ForEach(x.leaders) { leader in
                Label {
                    Text(verbatim: "\(leader.role == "cm_office" ? "CMO" : "Minister".loc) \(leader.label)")
                } icon: {
                    Image(systemName: leader.role == "cm_office" ? "building.columns" : "person.crop.square")
                }
                .font(.subheadline)
                .foregroundStyle(AppColors.ink2)
                XHandleChips(handles: [leader]).padding(.leading, 28)
            }
        }
    }
}

// MARK: - Accountability links

/// "Related public records": the web record pages for the issue's Assembly
/// constituency, department dashboard and portfolio Minister(s) (F-8), opened in
/// the in-app browser. They are public records only — not delivery targets.
struct AccountabilitySection: View {
    let links: [AccountabilityLink]
    @State private var openURL: IdentifiableURL?

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            VStack(alignment: .leading, spacing: 2) {
                Text("Public accountability".loc)
                    .font(.caption.weight(.semibold))
                    .foregroundStyle(AppColors.ink3)
                Text("Related public records".loc)
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(AppColors.ink)
            }
            ForEach(links) { link in
                Button { openURL = IdentifiableURL(url: link.url) } label: {
                    HStack(spacing: 10) {
                        Image(systemName: icon(for: link.kind))
                            .foregroundStyle(AppColors.brand)
                            .frame(width: 22)
                        VStack(alignment: .leading, spacing: 1) {
                            Text(link.captionKey.loc)
                                .font(.caption2)
                                .foregroundStyle(AppColors.ink3)
                            Text(link.title)
                                .font(.subheadline.weight(.medium))
                                .foregroundStyle(AppColors.ink)
                                .multilineTextAlignment(.leading)
                            if let sub = link.subtitle {
                                Text(sub).font(.caption).foregroundStyle(AppColors.ink2)
                            }
                        }
                        Spacer()
                        Image(systemName: "arrow.up.right.square")
                            .foregroundStyle(AppColors.ink3)
                    }
                    .padding(10)
                    .background(AppColors.muted, in: RoundedRectangle(cornerRadius: 10))
                }
                .buttonStyle(.plain)
                .accessibilityHint("Open record".loc)
            }
            Text("\("Classification only".loc). \("These links show public records associated with this report’s location and department. They do not mean an MLA, Minister or department received, acknowledged or acted on the report.".loc)")
                .font(.caption2)
                .foregroundStyle(AppColors.ink3)
                .fixedSize(horizontal: false, vertical: true)
        }
        .sheet(item: $openURL) { wrapper in
            SafariView(url: wrapper.url).ignoresSafeArea()
        }
    }

    private func icon(for kind: AccountabilityLink.Kind) -> String {
        switch kind {
        case .assembly:   return "mappin.and.ellipse"
        case .department: return "building.columns"
        case .minister:   return "person.crop.square"
        }
    }
}

// MARK: - Mini Map

struct MiniMapView: View {
    let lat: Double
    let lng: Double

    var body: some View {
        Map(initialPosition: .region(MKCoordinateRegion(
            center: CLLocationCoordinate2D(latitude: lat, longitude: lng),
            span: MKCoordinateSpan(latitudeDelta: 0.01, longitudeDelta: 0.01)
        ))) {
            Annotation("Issue".loc, coordinate: CLLocationCoordinate2D(latitude: lat, longitude: lng)) {
                Image(systemName: "mappin.circle.fill")
                    .foregroundStyle(AppColors.brand).font(.title)
            }
        }
        .frame(height: 180)
        .clipShape(RoundedRectangle(cornerRadius: 14))
        .disabled(true)
    }
}

// MARK: - Updates Section

struct UpdatesSection: View {
    let updates: [IssueUpdate]

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            Text(updates.isEmpty ? "Updates".loc : "\("Updates".loc) (\(updates.count))")
                .font(.subheadline.weight(.semibold)).foregroundStyle(AppColors.ink)
            if updates.isEmpty {
                Text("No updates yet.".loc)
                    .font(.caption).foregroundStyle(AppColors.ink3).padding(.vertical, 4)
            } else {
                ForEach(updates) { u in
                    VStack(alignment: .leading, spacing: 6) {
                        HStack {
                            Text(u.authorName)
                                .font(.caption.weight(.semibold)).foregroundStyle(AppColors.ink2)
                            Spacer()
                            RelativeTimeLabel(date: u.createdAt)
                        }
                        if !u.body.isEmpty {
                            Text(u.body).font(.body).foregroundStyle(AppColors.ink)
                        }
                        if let urlStr = u.photoUrl, let url = URL(string: urlStr) {
                            CachedAsyncImage(url: url)
                                .frame(maxWidth: .infinity).frame(height: 140)
                                .clipShape(RoundedRectangle(cornerRadius: 10))
                        }
                    }
                    .padding(12)
                    .background(AppColors.muted, in: RoundedRectangle(cornerRadius: 12))
                }
            }
        }
    }
}

// MARK: - Reporter Actions

struct ReporterActions: View {
    let detail: IssueDetail
    @Bindable var vm: IssueDetailViewModel
    @Binding var showUpdateSheet: Bool

    var body: some View {
        VStack(spacing: 10) {
            Button { showUpdateSheet = true } label: {
                Label("Post an update".loc, systemImage: "bubble.right")
                    .frame(maxWidth: .infinity)
            }
            .buttonStyle(.bordered)
            .tint(AppColors.brand)

            Button {
                Haptics.tap()
                Task { await vm.toggleVisibility() }
            } label: {
                Label(
                    detail.isPublic ? "Make private".loc : "Make public".loc,
                    systemImage: detail.isPublic ? "lock" : "globe"
                )
                .frame(maxWidth: .infinity)
            }
            .buttonStyle(.bordered)
            .tint(AppColors.ink3)
        }
        .padding(.top, 4)
    }
}

// MARK: - Mark Fixed Sheet

struct MarkFixedSheet: View {
    let issueId: Int
    @Bindable var vm: IssueDetailViewModel
    @Environment(\.dismiss) private var dismiss
    @State private var note = ""
    @State private var photoItem: PhotosPickerItem?
    @State private var photoData: Data?

    var body: some View {
        NavigationStack {
            Form {
                Section("What was done? (optional)".loc) {
                    TextField("Describe the fix…".loc, text: $note, axis: .vertical)
                        .lineLimit(3...6)
                        .sentenceCase()
                }
                Section("Evidence photo (optional)".loc) {
                    PhotosPicker(selection: $photoItem, matching: .images) {
                        if photoData != nil {
                            Label("Photo attached".loc, systemImage: "checkmark.circle.fill")
                                .foregroundStyle(AppColors.statusResolved)
                        } else {
                            Label("Add a photo of the fix".loc, systemImage: "camera.badge.plus")
                                .foregroundStyle(AppColors.brand)
                        }
                    }
                    if photoData != nil {
                        Button(role: .destructive) { photoData = nil; photoItem = nil } label: {
                            Label("Remove photo".loc, systemImage: "trash")
                        }
                    }
                }
            }
            .navigationTitle("Mark as fixed".loc)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Cancel".loc) { dismiss() }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button("Confirm".loc) {
                        Task {
                            await vm.markFixed(note: note, photoData: photoData)
                            if vm.errorMessage == nil { dismiss() }
                        }
                    }
                    .disabled(vm.isBusy)
                }
            }
            .overlay {
                if vm.isBusy {
                    ProgressView().scaleEffect(1.4)
                        .frame(maxWidth: .infinity, maxHeight: .infinity)
                        .background(.ultraThinMaterial)
                }
            }
        }
        .onChange(of: photoItem) { _, item in
            Task { photoData = try? await item?.loadTransferable(type: Data.self) }
        }
        .presentationDetents([.medium, .large])
    }
}

// MARK: - Post Update Sheet

struct PostUpdateSheet: View {
    @Bindable var vm: IssueDetailViewModel
    @Environment(\.dismiss) private var dismiss
    @State private var updateText = ""
    @State private var photoItem: PhotosPickerItem?
    @State private var photoData: Data?
    @State private var isUploading = false

    var body: some View {
        NavigationStack {
            Form {
                Section("Update".loc) {
                    TextField("What's the latest status?".loc, text: $updateText, axis: .vertical)
                        .lineLimit(3...8)
                        .sentenceCase()
                }
                Section("Photo (optional)".loc) {
                    PhotosPicker(selection: $photoItem, matching: .images) {
                        if photoData != nil {
                            Label("Photo attached".loc, systemImage: "checkmark.circle.fill")
                                .foregroundStyle(AppColors.statusResolved)
                        } else {
                            Label("Add a photo".loc, systemImage: "photo.badge.plus")
                                .foregroundStyle(AppColors.brand)
                        }
                    }
                    if photoData != nil {
                        Button(role: .destructive) { photoData = nil; photoItem = nil } label: {
                            Label("Remove photo".loc, systemImage: "trash")
                        }
                    }
                }
            }
            .navigationTitle("Post an update".loc)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Cancel".loc) { dismiss() } }
                ToolbarItem(placement: .confirmationAction) {
                    Button("Post".loc) {
                        Task {
                            isUploading = true
                            await vm.postUpdate(body: updateText, photoData: photoData)
                            isUploading = false
                            if vm.errorMessage == nil { dismiss() }
                        }
                    }
                    .disabled(updateText.trimmingCharacters(in: .whitespaces).isEmpty || isUploading)
                }
            }
            .overlay {
                if isUploading {
                    VStack(spacing: 12) {
                        ProgressView().scaleEffect(1.4)
                        Text(photoData != nil ? "Uploading photo…".loc : "Posting…".loc)
                            .font(.callout).foregroundStyle(AppColors.ink2)
                    }
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
                    .background(.ultraThinMaterial)
                }
            }
        }
        .onChange(of: photoItem) { _, item in
            Task { photoData = try? await item?.loadTransferable(type: Data.self) }
        }
        .presentationDetents([.medium, .large])
    }
}
