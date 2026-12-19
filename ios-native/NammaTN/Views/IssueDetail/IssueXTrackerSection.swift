import SwiftUI
import UIKit

/// "Hold officials accountable on X" — the X accountability section on issue
/// detail (docs/x-accountability-native-spec.md §1–§6). Mounted below the public
/// classification card with scroll anchor `XAccountability.anchor` ("x").
/// Renders nothing until the tracker loads, and nothing on a load error.
struct IssueXTrackerSection: View {
    @Bindable var vm: IssueXTrackerViewModel
    let detail: IssueDetail
    let isAuthenticated: Bool

    @Environment(AppDependencies.self) private var deps
    @Environment(AuthViewModel.self) private var authVM
    @State private var flagItem: FlagTarget?

    private struct FlagTarget: Identifiable {
        let id: Int
        let target: ModerationService.Target
    }

    var body: some View {
        // A real container (not `Group`) with an always-present zero-height
        // anchor: lifecycle modifiers on an empty Group never fire, so the
        // `.task` below would never load the tracker while it is still nil.
        VStack(alignment: .leading, spacing: 0) {
            Color.clear.frame(height: 0)
            if let t = vm.tracker {
                VStack(alignment: .leading, spacing: 14) {
                    header
                    ladder(t)
                    if !t.eligible {
                        Text("Confidential, private or disputed reports are not prepared for X, to protect reporters.".loc)
                            .font(.footnote)
                            .foregroundStyle(AppColors.ink2)
                            .fixedSize(horizontal: false, vertical: true)
                    } else if t.draft == nil, t.isReporter, let next = t.nextStage {
                        nextNote(next)
                    } else if let d = t.draft {
                        XComposerView(vm: vm, tracker: t, draft: d, isAuthenticated: isAuthenticated,
                                      onSignIn: promptSignIn)
                    }
                    messages
                    if !vm.timeline.isEmpty { timeline(t) }
                    if t.eligible, !t.posts.isEmpty, isAuthenticated { responseLinkBack }
                }
                .padding(14)
                .background(AppColors.card, in: RoundedRectangle(cornerRadius: 14))
                .overlay(RoundedRectangle(cornerRadius: 14).stroke(AppColors.border))
            }
        }
        .task(id: "\(LanguagePreference.current)|\(isAuthenticated)") {
            vm.isSignedIn = isAuthenticated
            await vm.load()
        }
        .onAppear { vm.issue = detail }
        .onChange(of: detail.photoUrl) { _, _ in vm.issue = detail }
        .sheet(item: $vm.feedback) { _ in
            XHandleSuggestionSheet(vm: vm)
        }
        .sheet(item: $flagItem) { item in
            ReportContentSheet(target: item.target, targetId: String(item.id))
        }
    }

    // MARK: - Header + ladder

    private var header: some View {
        HStack(alignment: .top, spacing: 12) {
            Text(verbatim: "𝕏")
                .font(.system(.title3, weight: .heavy))
                .foregroundStyle(AppColors.card)
                .frame(width: 36, height: 36)
                .background(AppColors.ink, in: RoundedRectangle(cornerRadius: 9))
                .accessibilityHidden(true)
            VStack(alignment: .leading, spacing: 4) {
                Text("Hold officials accountable on X".loc)
                    .font(.headline)
                    .foregroundStyle(AppColors.ink)
                    .accessibilityAddTraits(.isHeader)
                Text("Post from your own X account with the responsible officials tagged. The thread is tracked here and escalates if the issue stays unresolved.".loc)
                    .font(.footnote)
                    .foregroundStyle(AppColors.ink2)
                    .fixedSize(horizontal: false, vertical: true)
            }
        }
    }

    private func ladder(_ t: API.XTracker) -> some View {
        LazyVGrid(columns: [GridItem(.adaptive(minimum: 104), spacing: 6)], alignment: .leading, spacing: 6) {
            ForEach(t.stages, id: \.stage) { st in
                let state = XAccountability.stageRowState(st, dueStage: t.dueStage)
                LadderCell(label: XAccountability.stageLabelKey(st.stage).loc, state: state)
            }
            if t.resolved {
                let posted = t.posts.contains { $0.stage == "resolution" }
                LadderCell(label: "Resolved".loc, state: posted ? .posted : .dueNow)
            }
        }
        .accessibilityElement(children: .contain)
        .accessibilityLabel("Escalation steps".loc)
    }

    private func nextNote(_ next: API.XStage) -> some View {
        let date = XAccountability.parseDate(next.dueAt).map(XDateText.dayMonth) ?? ""
        return Text("\("Next:".loc) \(XAccountability.stageLabelKey(next.stage).loc) · \(date). \("We will remind you when it is time to post again.".loc)")
            .font(.footnote)
            .foregroundStyle(AppColors.ink2)
            .fixedSize(horizontal: false, vertical: true)
            .padding(10)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(AppColors.civicSoft)
            .overlay(alignment: .leading) { Rectangle().fill(AppColors.civic).frame(width: 3) }
    }

    @ViewBuilder
    private var messages: some View {
        if let err = vm.errorText, vm.feedback == nil {
            Text(err)
                .font(.footnote)
                .foregroundStyle(AppColors.statusCritical)
                .fixedSize(horizontal: false, vertical: true)
        }
        if let ok = vm.notice {
            Text(ok)
                .font(.footnote)
                .foregroundStyle(AppColors.statusResolved)
                .fixedSize(horizontal: false, vertical: true)
        }
    }

    // MARK: - Timeline

    private func timeline(_ t: API.XTracker) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack(alignment: .firstTextBaseline, spacing: 8) {
                Text("On X".loc)
                    .font(.subheadline.weight(.bold))
                    .foregroundStyle(AppColors.ink)
                    .accessibilityAddTraits(.isHeader)
                Text("\(t.posts.count) \("posts".loc) · \(t.responses.count) \("official responses".loc)")
                    .font(.caption)
                    .foregroundStyle(AppColors.ink2)
            }
            ForEach(vm.timeline, id: \.timelineKey) { p in
                timelineItem(p)
            }
        }
    }

    private func timelineItem(_ p: API.XPost) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            FlowLayout(spacing: 6) {
                Text(p.official ? (p.officialLabel?.isEmpty == false ? p.officialLabel! : "Official response".loc)
                                : XAccountability.stageLabelKey(p.stage).loc)
                    .font(.caption.weight(.semibold))
                    .foregroundStyle(p.official ? Color.white : AppColors.ink2)
                    .padding(.horizontal, 7).padding(.vertical, 2)
                    .background(p.official ? AppColors.statusVerified : AppColors.muted, in: Capsule())
                Text(p.authorName.isEmpty ? "@\(p.authorHandle)" : p.authorName)
                    .font(.caption.weight(.semibold))
                    .foregroundStyle(AppColors.ink)
                if p.byReporter {
                    Text("Reporter".loc)
                        .font(.caption.weight(.semibold))
                        .foregroundStyle(AppColors.brand)
                }
                if let date = XAccountability.parseDate(p.recordedAt) {
                    Text(XDateText.dayMonthYear(date))
                        .font(.caption)
                        .foregroundStyle(AppColors.ink2)
                }
            }
            if !p.text.isEmpty {
                Text(verbatim: p.text)
                    .font(.subheadline)
                    .foregroundStyle(AppColors.ink)
                    .fixedSize(horizontal: false, vertical: true)
                    .textSelection(.enabled)
            }
            HStack(spacing: 16) {
                if let url = URL(string: p.url) {
                    Link(destination: url) {
                        Label("View on X".loc, systemImage: "arrow.up.right")
                            .labelStyle(TrailingIconLabelStyle())
                            .font(.caption.weight(.semibold))
                            .foregroundStyle(AppColors.brand)
                    }
                }
                if p.canRemove {
                    Button {
                        Task { await vm.remove(p) }
                    } label: {
                        Label("Remove link".loc, systemImage: "trash")
                            .font(.caption)
                            .foregroundStyle(AppColors.ink2)
                    }
                    .buttonStyle(.plain)
                    .disabled(vm.busy)
                } else {
                    Button {
                        if isAuthenticated {
                            flagItem = FlagTarget(id: p.id, target: p.stage == "response" ? .xResponse : .xPost)
                        } else {
                            promptSignIn()
                        }
                    } label: {
                        Label("Report content".loc, systemImage: "flag")
                            .font(.caption)
                            .foregroundStyle(AppColors.ink2)
                    }
                    .buttonStyle(.plain)
                }
            }
        }
        .padding(10)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(p.official ? AppColors.statusVerifiedBg : AppColors.page, in: RoundedRectangle(cornerRadius: 10))
        .overlay(RoundedRectangle(cornerRadius: 10)
            .stroke(p.official ? AppColors.statusVerified.opacity(0.4) : AppColors.border))
    }

    private var responseLinkBack: some View {
        LinkBackField(
            label: "Did an official reply on X? Paste the link to their reply".loc,
            placeholder: "https://x.com/official/status/…",
            buttonTitle: "Record reply".loc,
            text: $vm.responseURL,
            busy: vm.busy
        ) {
            Task { await vm.recordResponse() }
        }
    }

    /// Sign-in prompt that returns to this issue's X section afterwards.
    private func promptSignIn() {
        deps.signInReturnLink = .issue(detail.id, anchor: XAccountability.anchor)
        authVM.requireSignIn()
    }
}

// MARK: - Composer (§3)

private struct XComposerView: View {
    @Bindable var vm: IssueXTrackerViewModel
    let tracker: API.XTracker
    let draft: API.XDraft
    let isAuthenticated: Bool
    let onSignIn: () -> Void
    @FocusState private var addFocused: Bool

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            Divider()
            Label {
                Text(title).font(.subheadline.weight(.semibold)).foregroundStyle(AppColors.ink)
            } icon: {
                Image(systemName: "megaphone.fill").foregroundStyle(AppColors.brand)
            }

            if !vm.tags.isEmpty {
                FlowLayout(spacing: 6) {
                    ForEach(vm.tags) { tag in chip(tag) }
                }
                .accessibilityElement(children: .contain)
                .accessibilityLabel("Officials tagged in this post".loc)
            }

            addTagRow
            if let err = vm.tagError {
                Text(err).font(.caption).foregroundStyle(AppColors.statusCritical)
            }
            if !vm.lastCustom.isEmpty, isAuthenticated {
                VStack(alignment: .leading, spacing: 2) {
                    Text("\("Is".loc) @\(vm.lastCustom) \("an official’s account?".loc)")
                        .font(.caption)
                        .foregroundStyle(AppColors.ink2)
                    Button("Tell us whose, so we can tag it for everyone".loc) {
                        vm.openMissing(handle: vm.lastCustom)
                    }
                    .font(.caption.weight(.semibold))
                    .foregroundStyle(AppColors.brand)
                }
            }
            if !tracker.missing.isEmpty { missingList }

            TextEditor(text: $vm.text)
                .font(.body)
                .frame(minHeight: 120)
                .padding(6)
                .scrollContentBackground(.hidden)
                .background(AppColors.page, in: RoundedRectangle(cornerRadius: 10))
                .overlay(RoundedRectangle(cornerRadius: 10).stroke(AppColors.border))
                .accessibilityLabel("Post text".loc)
            HStack(alignment: .firstTextBaseline) {
                Text("\(vm.weight)/\(XAccountability.limit)")
                    .font(.caption.weight(vm.isOverLimit ? .bold : .regular))
                    .monospacedDigit()
                    .foregroundStyle(vm.isOverLimit ? AppColors.statusCritical : AppColors.ink2)
                Spacer(minLength: 8)
                Text(verbatim: "+ \(draft.url)")
                    .font(.caption)
                    .foregroundStyle(AppColors.ink2)
                    .lineLimit(1)
                    .truncationMode(.middle)
            }

            if let img = vm.portrait {
                HStack(alignment: .center, spacing: 12) {
                    Image(uiImage: img)
                        .resizable()
                        .scaledToFit()
                        .frame(width: 104)
                        .clipShape(RoundedRectangle(cornerRadius: 7))
                        .overlay(RoundedRectangle(cornerRadius: 7).stroke(AppColors.border))
                        .accessibilityLabel("NammaTN image for this post".loc)
                    Text("This image is attached when you share to the X app.".loc)
                        .font(.caption)
                        .foregroundStyle(AppColors.ink2)
                        .fixedSize(horizontal: false, vertical: true)
                }
            }

            actions

            Text("You post from your own account and are responsible for what you say. Keep it factual and leave out personal details. A post on X is not an official complaint or receipt.".loc)
                .font(.caption)
                .foregroundStyle(AppColors.ink2)
                .fixedSize(horizontal: false, vertical: true)

            if isAuthenticated {
                LinkBackField(
                    label: vm.opened ? "Posted? Paste the link to your post so it is tracked here".loc
                                     : "Already posted? Paste the link to your post".loc,
                    placeholder: "https://x.com/you/status/…",
                    buttonTitle: "Save link".loc,
                    text: $vm.postURL,
                    busy: vm.busy
                ) {
                    Task { await vm.recordPost() }
                }
            } else {
                Button(action: onSignIn) {
                    (Text("Sign in".loc).fontWeight(.semibold).foregroundColor(AppColors.brand)
                     + Text(" " + "to link your post so it is tracked on this page.".loc).foregroundColor(AppColors.ink2))
                        .font(.caption)
                        .multilineTextAlignment(.leading)
                }
                .buttonStyle(.plain)
            }
        }
    }

    private var title: String {
        switch XAccountability.composerTitle(isReporter: tracker.isReporter, draftStage: draft.stage,
                                             ageDays: tracker.ageDays) {
        case .supporter: return "Add your voice: post that this affects you too".loc
        case .initial: return "Share this report on X".loc
        case .resolution: return "Close the loop: share that it was resolved".loc
        case .escalate(let day): return "\("Day".loc) \(day) · \("still unresolved, time to escalate".loc)"
        }
    }

    private func chip(_ tag: IssueXTrackerViewModel.Tag) -> some View {
        HStack(spacing: 5) {
            Text(tag.custom ? "Added by you".loc : XAccountability.roleLabelKey(tag.role).loc)
                .font(.caption)
                .foregroundStyle(AppColors.ink2)
            if let url = URL(string: "https://x.com/\(tag.handle)") {
                Link(destination: url) {
                    Text(verbatim: "@\(tag.handle)")
                        .font(.caption.weight(.semibold))
                        .foregroundStyle(AppColors.brand)
                }
            }
            if let src = tag.sourceUrl, let url = URL(string: src) {
                Link(destination: url) {
                    Image(systemName: "checkmark.seal.fill")
                        .font(.caption)
                        .foregroundStyle(AppColors.statusVerified)
                }
                .accessibilityLabel("Where this account is verified".loc)
            }
            if !tag.custom, isAuthenticated {
                Button { vm.openWrongAccount(tag) } label: {
                    Image(systemName: "flag").font(.caption2).foregroundStyle(AppColors.ink2)
                        .frame(minWidth: 22, minHeight: 22)
                }
                .buttonStyle(.plain)
                .accessibilityLabel("\("Report a wrong account:".loc) @\(tag.handle)")
                .accessibilityHint("Wrong account?".loc)
            }
            Button { vm.removeTag(tag.handle) } label: {
                Image(systemName: "xmark").font(.caption2.weight(.semibold)).foregroundStyle(AppColors.ink2)
                    .frame(minWidth: 22, minHeight: 22)
            }
            .buttonStyle(.plain)
            .accessibilityLabel("\("Remove from this post:".loc) @\(tag.handle)")
        }
        .padding(.leading, 9)
        .padding(.trailing, 4)
        .padding(.vertical, 3)
        .background(AppColors.page, in: Capsule())
        .overlay(
            Capsule().stroke(AppColors.border, style: StrokeStyle(lineWidth: 1, dash: tag.custom ? [4, 3] : []))
        )
    }

    private var addTagRow: some View {
        HStack(spacing: 8) {
            Text(verbatim: "@").font(.body.weight(.bold)).foregroundStyle(AppColors.ink2)
                .accessibilityHidden(true)
            TextField("Add an official’s X handle".loc, text: $vm.newTag)
                .textInputAutocapitalization(.never)
                .autocorrectionDisabled()
                .submitLabel(.done)
                .focused($addFocused)
                .onSubmit { vm.addTag() }
                .padding(.horizontal, 10).padding(.vertical, 8)
                .background(AppColors.page, in: RoundedRectangle(cornerRadius: 9))
                .overlay(RoundedRectangle(cornerRadius: 9).stroke(AppColors.border))
            Button("Add".loc) { vm.addTag() }
                .buttonStyle(.bordered)
                .tint(AppColors.brand)
                .disabled(vm.newTag.trimmingCharacters(in: .whitespaces).isEmpty)
        }
    }

    private var missingList: some View {
        VStack(alignment: .leading, spacing: 4) {
            Text("No verified X account on record yet for:".loc)
                .font(.caption)
                .foregroundStyle(AppColors.ink2)
            ForEach(Array(tracker.missing.enumerated()), id: \.offset) { _, m in
                HStack(spacing: 8) {
                    Text(m.label).font(.caption.weight(.medium)).foregroundStyle(AppColors.ink)
                    if isAuthenticated {
                        Button("Suggest their handle".loc) { vm.openMissing(office: m) }
                            .font(.caption.weight(.semibold))
                            .foregroundStyle(AppColors.brand)
                    }
                }
            }
        }
    }

    private var actions: some View {
        FlowLayout(spacing: 8) {
            if vm.portrait != nil {
                Button { shareWithImage() } label: {
                    HStack(spacing: 6) {
                        if !vm.cardReady { ProgressView().tint(.white) } else { Image(systemName: "square.and.arrow.up") }
                        Text("Post on X with image".loc)
                    }
                }
                .buttonStyle(.borderedProminent)
                .tint(AppColors.brandFill)
                .disabled(!vm.canPost)
                Button { vm.openX() } label: {
                    Label("Text only".loc, systemImage: "arrow.up.right").labelStyle(TrailingIconLabelStyle())
                }
                .buttonStyle(.bordered)
                .tint(AppColors.ink)
                .disabled(!vm.canPost)
            } else {
                Button { vm.openX() } label: {
                    HStack(spacing: 6) {
                        Text("Post on X".loc)
                        if !vm.cardReady { ProgressView().tint(.white) } else { Image(systemName: "arrow.up.right") }
                    }
                }
                .buttonStyle(.borderedProminent)
                .tint(AppColors.brandFill)
                .disabled(!vm.canPost)
            }
            Button { vm.copy() } label: {
                Label(vm.copied ? "Copied".loc : "Copy text".loc,
                      systemImage: vm.copied ? "checkmark" : "doc.on.doc")
            }
            .buttonStyle(.borderless)
            .tint(AppColors.brand)
        }
    }

    /// System share sheet with the PNG + "{text}\n{url}"; the citizen picks X.
    private func shareWithImage() {
        guard vm.canPost, let img = vm.portrait, let text = vm.shareText else { return }
        let av = UIActivityViewController(activityItems: [img, text], applicationActivities: nil)
        av.completionWithItemsHandler = { _, completed, _, _ in
            if completed { Task { @MainActor in vm.didShareWithImage() } }
        }
        UIApplication.shared.topMostViewController?.present(av, animated: true)
    }
}

// MARK: - Shared pieces

private struct LadderCell: View {
    let label: String
    let state: XAccountability.StageRowState

    private var isPosted: Bool { state == .posted }
    private var isDue: Bool { state == .dueNow }

    private var whenText: String {
        switch state {
        case .posted: return "Posted".loc
        case .dueNow: return "Due now".loc
        case .skipped: return "Skipped".loc
        case .dayZero: return "Day 0".loc
        case .date(let d): return XDateText.dayMonth(d)
        }
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 3) {
            ZStack {
                Circle()
                    .fill(isPosted ? AppColors.statusResolved : Color.clear)
                    .overlay(Circle().strokeBorder(isPosted ? AppColors.statusResolved : (isDue ? AppColors.brand : AppColors.ink3),
                                                   lineWidth: 1.5))
                    .frame(width: 16, height: 16)
                if isPosted {
                    Image(systemName: "checkmark").font(.system(size: 8, weight: .bold)).foregroundStyle(.white)
                }
            }
            Text(label)
                .font(.caption.weight(.semibold))
                .foregroundStyle(AppColors.ink)
                .fixedSize(horizontal: false, vertical: true)
            Text(whenText)
                .font(.caption2.weight(isDue ? .semibold : .regular))
                .foregroundStyle(isDue ? AppColors.brand : AppColors.ink2)
        }
        .padding(8)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(isDue ? AppColors.brandSoft : AppColors.muted, in: RoundedRectangle(cornerRadius: 9))
        .overlay(RoundedRectangle(cornerRadius: 9).stroke(isDue ? AppColors.brand : AppColors.border))
        .opacity(state == .skipped ? 0.6 : 1)
        .accessibilityElement(children: .combine)
    }
}

private struct LinkBackField: View {
    let label: String
    let placeholder: String
    let buttonTitle: String
    @Binding var text: String
    let busy: Bool
    let onSubmit: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(label)
                .font(.caption.weight(.semibold))
                .foregroundStyle(AppColors.ink2)
                .fixedSize(horizontal: false, vertical: true)
            ViewThatFits(in: .horizontal) {
                HStack(spacing: 8) { field; button }
                VStack(alignment: .leading, spacing: 8) { field; button }
            }
        }
    }

    private var field: some View {
        TextField(placeholder, text: $text)
            .keyboardType(.URL)
            .textContentType(.URL)
            .textInputAutocapitalization(.never)
            .autocorrectionDisabled()
            .submitLabel(.done)
            .onSubmit(onSubmit)
            .padding(.horizontal, 10).padding(.vertical, 8)
            .frame(minWidth: 180)
            .background(AppColors.page, in: RoundedRectangle(cornerRadius: 9))
            .overlay(RoundedRectangle(cornerRadius: 9).stroke(AppColors.border))
            .accessibilityLabel(label)
    }

    private var button: some View {
        Button(action: onSubmit) {
            if busy { ProgressView() } else { Text(buttonTitle) }
        }
        .buttonStyle(.bordered)
        .tint(AppColors.brand)
        .disabled(busy || text.trimmingCharacters(in: .whitespaces).isEmpty)
    }
}

private struct TrailingIconLabelStyle: LabelStyle {
    func makeBody(configuration: Configuration) -> some View {
        HStack(spacing: 4) { configuration.title; configuration.icon }
    }
}

/// "d MMM" / "d MMM y" in the active UI language.
enum XDateText {
    static func dayMonth(_ d: Date) -> String { format(d, "d MMM") }
    static func dayMonthYear(_ d: Date) -> String { format(d, "d MMM y") }

    private static func format(_ d: Date, _ pattern: String) -> String {
        let f = DateFormatter()
        f.locale = Locale(identifier: LanguagePreference.current)
        f.dateFormat = pattern
        return f.string(from: d)
    }
}

private extension API.XPost {
    /// Posts and responses have independent id spaces.
    var timelineKey: String { "\(stage)-\(id)" }
}

extension UIApplication {
    /// The top-most presented view controller (so a share sheet can present over
    /// any open sheet).
    var topMostViewController: UIViewController? {
        var vc = firstKeyWindow?.rootViewController
        while let presented = vc?.presentedViewController { vc = presented }
        return vc
    }
}
