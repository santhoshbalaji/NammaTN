import SwiftUI
import PhotosUI
import MapKit

struct ReportView: View {
    /// A category slug to preselect on open — set when the report sheet is
    /// launched from a Home guided-intent chip (e.g. "women-safety" routes
    /// straight into the sensitive branch instead of leaving the picker blank).
    var preselectedCategorySlug: String? = nil
    /// Pre-fill from a `/report?category=…&mineralAssetId=…` link or a map
    /// facility tap ("Report an issue here"). Wins over `preselectedCategorySlug`.
    var prefill: ReportPrefill? = nil
    let onComplete: (Int?) -> Void
    @Environment(AppDependencies.self) private var deps
    @Environment(AuthViewModel.self) private var authVM
    @State private var vm: ReportViewModel?
    @State private var showLocationPicker = false
    @State private var showSuccess: IssueIDWrapper?

    var body: some View {
        Group {
            if let vm {
                ReportFormView(
                    vm: vm,
                    showLocationPicker: $showLocationPicker,
                    onSubmit: handleResult
                )
            } else {
                LoadingView()
            }
        }
        .task {
            if vm == nil {
                let v = ReportViewModel(deps: deps, isAnonymous: !authVM.isAuthenticated)
                vm = v
                if let prefill {
                    await v.apply(prefill)
                } else if let slug = preselectedCategorySlug {
                    v.setCategory(slug)
                }
            }
        }
        .navigationTitle("Report an issue".loc)
        .navigationBarTitleDisplayMode(.inline)
        // Redact this screen while a recording/mirroring is in progress once a
        // women-safety / sensitive category has been selected.
        .sensitiveContent(vm?.isSensitive ?? false)
        .toolbar {
            ToolbarItem(placement: .cancellationAction) {
                Button("Cancel".loc) { onComplete(nil) }
            }
        }
        .sheet(isPresented: $showLocationPicker) {
            if let vm {
                NavigationStack {
                    LocationPickerView { lat, lon in
                        showLocationPicker = false
                        Task { await vm.setManualLocation(lat: lat, lon: lon) }
                    }
                }
            }
        }
        .sheet(item: $showSuccess) { wrapper in
            SuccessPanel(
                issueId: wrapper.id,
                title: vm?.title ?? "",
                xShareable: XAccountability.shareableAfterReport(isPublic: vm?.isPublic ?? false,
                                                                 categorySlug: vm?.categorySlug),
                onDone: {
                    showSuccess = nil
                    onComplete(wrapper.id)
                },
                onShareOnX: {
                    // Open the new issue scrolled to its X section (anchor "x").
                    deps.pendingIssueAnchor = IssueAnchorRequest(issueId: wrapper.id, anchor: XAccountability.anchor)
                    showSuccess = nil
                    onComplete(wrapper.id)
                })
        }
    }

    private func handleResult(_ result: ReportResult) {
        switch result {
        case .success(let id): showSuccess = IssueIDWrapper(id: id)
        case .queued:          onComplete(nil)
        case .error:           break
        }
    }
}

struct ReportFormView: View {
    @Bindable var vm: ReportViewModel
    @Binding var showLocationPicker: Bool
    let onSubmit: (ReportResult) -> Void
    @State private var selectedPhotoItem: PhotosPickerItem?

    var body: some View {
        ScrollView {
            VStack(spacing: 16) {
                // Outbox banner
                if vm.outboxCount > 0 {
                    OutboxBanner(count: vm.outboxCount) { Task { _ = await vm.flushOutbox() } }
                }


                if vm.isAnonymous {
                    Text("You are reporting without an account. The report will be public unless it is a sensitive safety report. Photos and offline saving require an account.".loc)
                        .font(.callout)
                        .foregroundStyle(AppColors.ink2)
                        .padding(12)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .background(AppColors.muted, in: RoundedRectangle(cornerRadius: 12))
                }

                // Anonymous reporting has no authenticated upload-presign. Hide the
                // picker so a guest can never select a photo that would be discarded.
                if !vm.isAnonymous {
                    PhotoCaptureCard(
                        photoData: vm.photoData,
                        isCapturing: vm.isCapturing,
                        selectedItem: $selectedPhotoItem
                    )
                    .onChange(of: selectedPhotoItem) { _, item in
                        guard let item else { return }
                        Task {
                            vm.isCapturing = true
                            if let data = try? await item.loadTransferable(type: Data.self) {
                                let processed = await Task.detached(priority: .userInitiated) {
                                    resizeAndStrip(data)
                                }.value
                                await MainActor.run { vm.setPhoto(processed) }
                            }
                            vm.isCapturing = false
                        }
                    }
                }

                // Location row
                LocationRowView(
                    result: vm.locationResult,
                    isLocating: vm.isLocating,
                    error: vm.locationError,
                    canCapturePhoto: !vm.isAnonymous,
                    onRetry: { Task { await vm.fetchLocation() } },
                    onMapPick: { showLocationPicker = true }
                )

                // The facility / quarry this report is explicitly about.
                if let target = vm.linkedTarget {
                    LinkedTargetChip(target: target) { vm.clearLinkedTarget() }
                }

                if vm.locationResult != nil || vm.isResolving {
                    ConstituencyHint(resolving: vm.isResolving, resolved: vm.resolvedLocation)
                }

                // Category picker
                CategoryGrid(
                    categories: vm.categories,
                    selected: vm.categorySlug,
                    onSelect: { vm.setCategory($0) }
                )

                // Similar issues
                if !vm.similarIssues.isEmpty && !vm.similarDismissed {
                    SimilarCard(issues: vm.similarIssues) { vm.similarDismissed = true }
                }

                // Sensitive banner
                if vm.isSensitive { SensitiveBanner() }

                // Category-specific parameters (declared per category by the backend)
                if !vm.selectedCategoryFields.isEmpty {
                    CategoryFieldsSection(fields: vm.selectedCategoryFields, attributes: $vm.attributes)
                }

                // Title
                VStack(alignment: .leading, spacing: 6) {
                    Text("Title".loc).font(.subheadline.weight(.semibold)).foregroundStyle(AppColors.ink)
                    TextField("e.g. Deep pothole near the bus stop".loc, text: $vm.title)
                        .textFieldStyle(.roundedBorder)
                        .sentenceCase()
                }

                // Description
                VStack(alignment: .leading, spacing: 6) {
                    Text("Description (optional)".loc).font(.subheadline.weight(.semibold)).foregroundStyle(AppColors.ink)
                    TextField("Add any detail that helps fix it faster…".loc, text: $vm.description, axis: .vertical)
                        .lineLimit(3...6)
                        .textFieldStyle(.roundedBorder)
                        .sentenceCase()
                }

                // Public toggle
                if !vm.isSensitive && !vm.isAnonymous {
                    Toggle(isOn: $vm.isPublic) {
                        VStack(alignment: .leading, spacing: 2) {
                            Text("Public".loc).font(.system(.subheadline)).foregroundStyle(AppColors.ink)
                            Text(vm.isPublic
                                 ? "Visible to others who can confirm it".loc
                                 : "Only you can see this report".loc)
                                .font(.caption).foregroundStyle(AppColors.ink3)
                        }
                    }
                    .tint(AppColors.brand)
                }

                // Submit
                VStack(spacing: 8) {
                    if let error = vm.submitError {
                        Text(error)
                            .font(.caption)
                            .foregroundStyle(AppColors.statusCritical)
                            .frame(maxWidth: .infinity, alignment: .leading)
                    }

                    Button {
                        Haptics.tap()
                        Task {
                            let result = await vm.submit()
                            if case .error = result {
                                // Shown inline above; stay on the form so the
                                // citizen can retry once back online.
                                return
                            }
                            onSubmit(result)
                        }
                    } label: {
                        HStack {
                            if vm.isSubmitting { ProgressView().tint(.white) }
                            Label(vm.isSubmitting
                                  ? "Submitting…".loc
                                  : (vm.isAnonymous ? "Submit anonymous report".loc : "Submit report".loc),
                                  systemImage: "paperplane.fill")
                            .fontWeight(.semibold)
                        }
                        .frame(maxWidth: .infinity)
                        .padding(.vertical, 14)
                    }
                    .buttonStyle(.borderedProminent)
                    .tint(AppColors.brandFill)
                    .disabled(!vm.canSubmit)

                    Text(vm.isAnonymous
                         ? "Anonymous reports need an internet connection and are not saved on this device.".loc
                         : (vm.isSensitive
                            ? "Sensitive reports are submitted online only — they aren't saved on this device.".loc
                            : "No signal? It's saved and sent automatically later.".loc))
                        .font(.caption)
                        .foregroundStyle(AppColors.ink3)
                }
            }
            .padding(16)
            .padding(.bottom, 40)
        }
        .background(AppColors.page)
    }
}

struct PhotoCaptureCard: View {
    let photoData: Data?
    let isCapturing: Bool
    @Binding var selectedItem: PhotosPickerItem?

    var body: some View {
        PhotosPicker(selection: $selectedItem, matching: .images, photoLibrary: .shared()) {
            ZStack {
                if isCapturing {
                    ProgressView().tint(.white)
                } else if let data = photoData, let uiImage = UIImage(data: data) {
                    Image(uiImage: uiImage)
                        .resizable()
                        .aspectRatio(contentMode: .fill)
                        .clipped()
                        .overlay(alignment: .bottomTrailing) {
                            Label("Retake".loc, systemImage: "arrow.clockwise")
                                .font(.system(.caption))
                                .foregroundStyle(.white)
                                .padding(.horizontal, 10)
                                .padding(.vertical, 6)
                                .background(.black.opacity(0.55), in: Capsule())
                                .padding(10)
                        }
                        .overlay(alignment: .bottomLeading) {
                            Label("Metadata stripped".loc, systemImage: "shield")
                                .font(.system(.caption2))
                                .foregroundStyle(Color(hex: 0x6EE7B7))
                                .padding(10)
                        }
                } else {
                    VStack(spacing: 10) {
                        Image(systemName: "camera.fill")
                            .font(.system(size: 36))
                            .foregroundStyle(.white)
                        Text("Tap to add photo".loc)
                            .font(.system(.subheadline, weight: .semibold))
                            .foregroundStyle(.white)
                        Text("Photo of the issue · GPS auto-tagged".loc)
                            .font(.caption)
                            .foregroundStyle(.white.opacity(0.7))
                    }
                }
            }
            .frame(maxWidth: .infinity)
            .frame(height: 200)
            .background(AppColors.navy)
            .clipShape(RoundedRectangle(cornerRadius: 16))
        }
    }
}

struct LocationRowView: View {
    let result: LocationResult?
    let isLocating: Bool
    let error: String?
    let canCapturePhoto: Bool
    let onRetry: () -> Void
    let onMapPick: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            HStack(spacing: 10) {
                if isLocating {
                    ProgressView().tint(AppColors.brand).scaleEffect(0.8)
                } else {
                    Image(systemName: iconName)
                        .foregroundStyle(iconColor)
                }
                Text(labelText)
                    .font(.system(.footnote))
                    .foregroundStyle(AppColors.ink2)
                    .lineLimit(2)
                Spacer()
                if error != nil {
                    Button("Retry".loc, action: onRetry)
                        .font(.caption)
                        .foregroundStyle(AppColors.brand)
                }
            }
            .padding(12)
            .background(AppColors.muted, in: RoundedRectangle(cornerRadius: 14))

            Button {
                onMapPick()
            } label: {
                Label("Set location on map".loc, systemImage: "map")
                    .font(.system(.footnote, weight: .medium))
                    .foregroundStyle(AppColors.brand)
            }
        }
    }

    private var iconName: String {
        if let _ = result { return "location.fill" }
        if let _ = error  { return "location.slash.fill" }
        return "location.circle"
    }

    private var iconColor: Color {
        if result != nil { return AppColors.statusVerified }
        if error != nil  { return AppColors.statusDisputed }
        return AppColors.ink3
    }

    private var labelText: String {
        if isLocating { return "Locating you…".loc }
        if let r = result { return "\("Location locked".loc) · \(String(format: "%.4f", r.latitude)), \(String(format: "%.4f", r.longitude))" }
        if let e = error { return e }
        return canCapturePhoto
            ? "Location will be tagged after you add a photo".loc
            : "Choose the issue location on the map below".loc
    }
}

struct ConstituencyHint: View {
    let resolving: Bool
    let resolved: ResolvedLocation?

    var body: some View {
        HStack(spacing: 8) {
            if resolving {
                ProgressView().tint(AppColors.brand).scaleEffect(0.7)
                Text("Finding your constituency…".loc)
                    .font(.caption)
                    .foregroundStyle(AppColors.brand)
            } else if let r = resolved, r.hasAC {
                Image(systemName: "checkmark.circle.fill")
                    .foregroundStyle(AppColors.statusVerified)
                    .font(.caption)
                VStack(alignment: .leading, spacing: 2) {
                    Text("\("Constituency".loc) · \(r.acName ?? "")")
                        .font(.caption)
                        .foregroundStyle(AppColors.statusVerified)
                    // Urban points: the ULB ward / local body the report falls in.
                    if let local = r.localAuthorityLine {
                        Text("\("Local authority".loc) · \(local)")
                            .font(.caption)
                            .foregroundStyle(AppColors.ink2)
                            .fixedSize(horizontal: false, vertical: true)
                    }
                }
            } else {
                Image(systemName: "cloud.fill")
                    .foregroundStyle(AppColors.ink3)
                    .font(.caption)
                Text("Constituency will be matched when you're back online.".loc)
                    .font(.caption)
                    .foregroundStyle(AppColors.ink2)
            }
        }
    }
}

/// "Reporting about this hospital / police station / quarry" chip with a clear
/// button — mirrors the web report form's facility banners.
struct LinkedTargetChip: View {
    let target: LinkedReportTarget
    let onClear: () -> Void

    var body: some View {
        HStack(spacing: 10) {
            Image(systemName: target.systemImage)
                .foregroundStyle(AppColors.brand)
            VStack(alignment: .leading, spacing: 2) {
                Text(target.label)
                    .font(.caption)
                    .foregroundStyle(AppColors.ink3)
                if let name = target.name, !name.isEmpty {
                    Text(name)
                        .font(.system(.subheadline, weight: .semibold))
                        .foregroundStyle(AppColors.ink)
                        .lineLimit(2)
                }
            }
            Spacer()
            Button(action: onClear) {
                Image(systemName: "xmark.circle.fill")
                    .foregroundStyle(AppColors.ink3)
            }
            .accessibilityLabel("Remove".loc)
        }
        .padding(12)
        .background(AppColors.brandSoft, in: RoundedRectangle(cornerRadius: 12))
    }
}

struct CategoryGrid: View {
    let categories: [IssueCategory]
    let selected: String?
    let onSelect: (String) -> Void

    private let fallback = kFallbackCategories

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("What's the issue?".loc)
                .font(.subheadline.weight(.semibold))
                .foregroundStyle(AppColors.ink)
            FlowLayout(spacing: 8) {
                ForEach(categories.isEmpty ? fallback : categories) { cat in
                    Button { Haptics.selection(); onSelect(cat.slug) } label: {
                        Text(cat.displayName)
                            .font(.system(.footnote, weight: selected == cat.slug ? .semibold : .medium))
                            .foregroundStyle(selected == cat.slug ? .white : AppColors.brand)
                            .padding(.horizontal, 13)
                            .padding(.vertical, 9)
                            .background(
                                Capsule().fill(selected == cat.slug ? AppColors.brand : AppColors.brandSoft)
                            )
                    }
                }
            }
        }
    }
}

/// Renders one input per `CategoryField` declared by the backend for the
/// selected category, binding each to `attributes[field.key]`.
struct CategoryFieldsSection: View {
    let fields: [CategoryField]
    @Binding var attributes: [String: String]

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            ForEach(fields) { field in
                CategoryFieldInput(field: field, value: binding(for: field.key))
            }
        }
    }

    private func binding(for key: String) -> Binding<String> {
        Binding(
            get: { attributes[key] ?? "" },
            set: { attributes[key] = $0 }
        )
    }
}

struct CategoryFieldInput: View {
    let field: CategoryField
    @Binding var value: String

    private var label: String { Loc.pick(field.label, field.labelLocal) }

    var body: some View {
        switch field.type {
        case .checkbox:
            Toggle(isOn: Binding(
                get: { value == "true" },
                set: { value = $0 ? "true" : "false" }
            )) {
                VStack(alignment: .leading, spacing: 2) {
                    Text(label).font(.system(.subheadline)).foregroundStyle(AppColors.ink)
                    if let help = field.help {
                        Text(help).font(.caption).foregroundStyle(AppColors.ink3)
                    }
                }
            }
            .tint(AppColors.brand)

        case .select:
            VStack(alignment: .leading, spacing: 6) {
                fieldLabel
                Picker(label, selection: $value) {
                    Text("— Select —".loc).tag("")
                    ForEach(field.options ?? [], id: \.self) { option in
                        Text(option).tag(option)
                    }
                }
                .pickerStyle(.menu)
                .tint(AppColors.brand)
                if let help = field.help {
                    Text(help).font(.caption).foregroundStyle(AppColors.ink3)
                }
            }

        case .textarea:
            VStack(alignment: .leading, spacing: 6) {
                fieldLabel
                TextField(field.placeholder ?? "", text: $value, axis: .vertical)
                    .lineLimit(3...6)
                    .textFieldStyle(.roundedBorder)
                if let help = field.help {
                    Text(help).font(.caption).foregroundStyle(AppColors.ink3)
                }
            }

        case .number, .tel, .date, .text, .unknown:
            VStack(alignment: .leading, spacing: 6) {
                fieldLabel
                TextField(field.placeholder ?? "", text: $value)
                    .textFieldStyle(.roundedBorder)
                    .keyboardType(keyboardType)
                if let help = field.help {
                    Text(help).font(.caption).foregroundStyle(AppColors.ink3)
                }
            }
        }
    }

    private var fieldLabel: some View {
        HStack(spacing: 4) {
            Text(label).font(.subheadline.weight(.semibold)).foregroundStyle(AppColors.ink)
            if !field.required {
                Text("optional".loc).font(.caption).foregroundStyle(AppColors.ink3)
            }
        }
    }

    private var keyboardType: UIKeyboardType {
        switch field.type {
        case .number: return .decimalPad
        case .tel:    return .phonePad
        default:      return .default
        }
    }
}

struct SimilarCard: View {
    let issues: [Issue]
    let onDismiss: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack {
                Image(systemName: "lightbulb.fill")
                    .foregroundStyle(Color(hex: 0x92400E))
                Text("Similar issues nearby".loc)
                    .font(.system(.footnote, weight: .semibold))
                    .foregroundStyle(Color(hex: 0x92400E))
                Spacer()
                Button(action: onDismiss) {
                    Image(systemName: "xmark").foregroundStyle(Color(hex: 0x92400E))
                }
            }
            Text("Already reported? Confirming an existing one gets it verified faster.".loc)
                .font(.caption)
                .foregroundStyle(Color(hex: 0x92400E))
            ForEach(issues.prefix(3)) { issue in
                HStack {
                    Text(issue.title)
                        .font(.system(.footnote))
                        .foregroundStyle(AppColors.ink)
                        .lineLimit(1)
                    Spacer()
                    Image(systemName: "chevron.right")
                        .font(.caption)
                        .foregroundStyle(AppColors.ink3)
                }
                .padding(10)
                .background(AppColors.card, in: RoundedRectangle(cornerRadius: 9))
            }
        }
        .padding(13)
        .background(Color(hex: 0xFEF9C3), in: RoundedRectangle(cornerRadius: 12))
        .overlay(RoundedRectangle(cornerRadius: 12).stroke(Color(hex: 0xFDE68A)))
    }
}

struct SensitiveBanner: View {
    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(alignment: .top, spacing: 10) {
                Image(systemName: "shield.lefthalf.filled")
                    .foregroundStyle(Color(hex: 0xBE123C))
                    .font(.system(.headline))
                Text("In immediate danger? Call 112 now. This report is private by default and isn't open to public voting.".loc)
                    .font(.system(.caption))
                    .foregroundStyle(Color(hex: 0x9F1239))
            }
            Text("Describe what happened — the facts and the place. Please don't name or accuse a private individual; this is a civic report, not a police complaint.".loc)
                .font(.system(.caption))
                .foregroundStyle(Color(hex: 0x9F1239))
            Button {
                guard let url = URL(string: "tel://112") else { return }
                UIApplication.shared.open(url)
            } label: {
                Label("Call 112".loc, systemImage: "phone.fill")
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 12)
            }
            .buttonStyle(.borderedProminent)
            .tint(Color(hex: 0xBE123C))
        }
        .padding(13)
        .background(Color(hex: 0xFFF1F2), in: RoundedRectangle(cornerRadius: 12))
        .overlay(RoundedRectangle(cornerRadius: 12).stroke(Color(hex: 0xFECDD3)))
    }
}

struct OutboxBanner: View {
    let count: Int
    let onRetry: () -> Void

    var body: some View {
        HStack(spacing: 10) {
            Image(systemName: "cloud.fill").foregroundStyle(AppColors.civicHover)
            Text(count == 1 ? "1 report waiting to send".loc : "\(count) \("reports waiting to send".loc)")
                .font(.system(.footnote, weight: .medium))
                .foregroundStyle(AppColors.civicHover)
            Spacer()
            Button("Retry now".loc, action: onRetry)
                .font(.caption)
                .foregroundStyle(AppColors.civicHover)
        }
        .padding(12)
        .background(AppColors.civicSoft, in: RoundedRectangle(cornerRadius: 12))
        .overlay(RoundedRectangle(cornerRadius: 12).stroke(AppColors.civicTint))
    }
}

struct SuccessPanel: View {
    let issueId: Int
    let title: String
    /// Public and not a confidential category (§8 of the X accountability spec).
    var xShareable = false
    let onDone: () -> Void
    var onShareOnX: (() -> Void)? = nil
    @State private var shared = false

    var body: some View {
        // Scrolls when the content (with the X invite, at large Dynamic Type)
        // outgrows the sheet; otherwise stays vertically centred.
        GeometryReader { geo in
            ScrollView {
                content.frame(minHeight: geo.size.height)
            }
        }
        .presentationDetents([.large])
        .presentationDragIndicator(.visible)
    }

    private var content: some View {
        VStack(spacing: 20) {
            Spacer()
            Circle()
                .fill(Color(hex: 0xDCFCE7))
                .frame(width: 72, height: 72)
                .overlay(
                    Image(systemName: "checkmark")
                        .font(.system(size: 32, weight: .bold))
                        .foregroundStyle(Color(hex: 0x16A34A))
                )
            Text("\("Report".loc) #\(issueId) \("filed".loc)")
                .font(.system(.title3, weight: .bold))
                .foregroundStyle(AppColors.ink)
            Text("Get neighbours to confirm it — sharing your report helps it get verified faster.".loc)
                .font(.system(.subheadline))
                .foregroundStyle(AppColors.ink2)
                .multilineTextAlignment(.center)
                .padding(.horizontal, 32)
            Button {
                let text = "\(String(format: "I just reported \"%@\" on NammaTN.".loc, title))\n\("If you've seen this issue too, confirm it so it gets verified faster:".loc)\nhttps://nammatn.in/issues/\(issueId)"
                let av = UIActivityViewController(activityItems: [text], applicationActivities: nil)
                UIApplication.shared.firstKeyWindow?.rootViewController?.present(av, animated: true)
            } label: {
                Label("Share with neighbours".loc, systemImage: "square.and.arrow.up")
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 14)
            }
            .buttonStyle(.borderedProminent)
            .tint(AppColors.brandFill)
            .padding(.horizontal, 32)
            // Officials rarely use NammaTN but are active on X: invite the reporter
            // to post it, tagged, from their own account (eligible reports only).
            if xShareable, let onShareOnX {
                XInviteCard(onShare: onShareOnX)
                    .padding(.horizontal, 24)
            }
            Button("View my report".loc, action: onDone)
                .buttonStyle(.bordered)
                .tint(AppColors.brand)
            Spacer()
        }
    }
}

/// Post-report "Share on X" invite (web copy from report-issue.component.ts).
private struct XInviteCard: View {
    let onShare: () -> Void

    var body: some View {
        HStack(alignment: .top, spacing: 12) {
            Text(verbatim: "𝕏")
                .font(.system(.title3, weight: .heavy))
                .foregroundStyle(AppColors.card)
                .frame(width: 36, height: 36)
                .background(AppColors.ink, in: RoundedRectangle(cornerRadius: 9))
                .accessibilityHidden(true)
            VStack(alignment: .leading, spacing: 8) {
                Text("Make the officials see it".loc)
                    .font(.subheadline.weight(.bold))
                    .foregroundStyle(AppColors.ink)
                Text("Post it on X from your own account with the responsible officials tagged. NammaTN tracks the thread and reminds you to escalate if it stays unresolved.".loc)
                    .font(.footnote)
                    .foregroundStyle(AppColors.ink2)
                    .fixedSize(horizontal: false, vertical: true)
                Button(action: onShare) {
                    Text("Share on X to tag the officials".loc)
                        .font(.subheadline.weight(.semibold))
                        .frame(maxWidth: .infinity)
                        .padding(.vertical, 8)
                }
                .buttonStyle(.borderedProminent)
                .tint(AppColors.ink)
            }
        }
        .padding(14)
        .background(AppColors.muted, in: RoundedRectangle(cornerRadius: 14))
        .overlay(RoundedRectangle(cornerRadius: 14).stroke(AppColors.border))
        .accessibilityElement(children: .contain)
        .accessibilityLabel("Hold officials accountable on X".loc)
    }
}

// Simple flow layout for the category chips
struct FlowLayout: Layout {
    var spacing: CGFloat = 8

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let width = proposal.width ?? 0
        var x: CGFloat = 0, y: CGFloat = 0, maxH: CGFloat = 0, rowH: CGFloat = 0
        for v in subviews {
            let s = v.sizeThatFits(.unspecified)
            if x + s.width > width && x > 0 { y += rowH + spacing; x = 0; rowH = 0 }
            x += s.width + spacing; rowH = max(rowH, s.height); maxH = max(maxH, y + rowH)
        }
        return CGSize(width: width, height: maxH)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        var x = bounds.minX, y = bounds.minY, rowH: CGFloat = 0
        for v in subviews {
            let s = v.sizeThatFits(.unspecified)
            if x + s.width > bounds.maxX && x > bounds.minX { y += rowH + spacing; x = bounds.minX; rowH = 0 }
            v.place(at: CGPoint(x: x, y: y), proposal: ProposedViewSize(s))
            x += s.width + spacing; rowH = max(rowH, s.height)
        }
    }
}

/// One presentation of the report sheet. Present it with `.sheet(item:)` rather
/// than `isPresented` + separate @State: an `isPresented` sheet's content can be
/// built from stale state (the parent body never reads the pre-fill), which
/// opened facility reports without their location / facility link.
struct ReportSheetRequest: Identifiable {
    let id = UUID()
    var categorySlug: String? = nil
    var prefill: ReportPrefill? = nil
}
