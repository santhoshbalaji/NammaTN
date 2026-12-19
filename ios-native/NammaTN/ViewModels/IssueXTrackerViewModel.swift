import SwiftUI
import UIKit

/// State + actions for the X accountability section on issue detail
/// (docs/x-accountability-native-spec.md). Port of the web
/// `IssueXTrackerComponent`: citizens post from their OWN X account through X's
/// composer with the responsible officials pre-tagged, then paste the link back
/// so the thread is tracked here. NammaTN never posts to X.
@Observable
@MainActor
final class IssueXTrackerViewModel {
    /// An editable tag chip: a researched recipient or a handle the citizen added.
    struct Tag: Identifiable, Equatable {
        let handle: String
        let role: String
        let label: String
        let sourceUrl: String?
        let custom: Bool
        var id: String { handle.lowercased() }
    }

    /// The "suggest / report a handle" form (§6).
    struct FeedbackForm: Identifiable, Equatable {
        enum Kind: Equatable { case missing, wrong }
        let id = UUID()
        let kind: Kind
        var currentHandle: String?
        /// `role|label` of the office (missing), or `other|`.
        var office: String
        var other = ""
        var handle = ""
        var source = ""
        var note = ""
    }

    let issueId: Int
    private let social: SocialService

    // Tracker + composer state.
    private(set) var tracker: API.XTracker?
    var text = ""
    private(set) var tags: [Tag] = []
    var newTag = ""
    private(set) var tagError: String?
    private(set) var lastCustom = ""
    private(set) var opened = false
    private(set) var copied = false
    var postURL = ""
    var responseURL = ""
    private(set) var busy = false
    var errorText: String?
    private(set) var notice: String?
    var feedback: FeedbackForm?

    // Share images.
    private(set) var portrait: UIImage?
    /// False while the reporter's link-preview card uploads (≤ 8 s).
    private(set) var cardReady = true

    /// Bumped when the view should scroll the section into view (anchor "x").
    private(set) var scrollRequest = 0
    private var pendingScroll = false

    /// Issue facts for the share images (title, photo, place, status…).
    var issue: IssueDetail? {
        didSet { if issue?.photoUrl != oldValue?.photoUrl || oldValue == nil { scheduleRender(debounce: false) } }
    }

    private var renderKey = ""
    private var rerenderTask: Task<Void, Never>?
    private var copiedTask: Task<Void, Never>?

    init(issueId: Int, social: SocialService) {
        self.issueId = issueId
        self.social = social
    }

    // MARK: - Derived

    var weight: Int { XAccountability.postWeight(text) }
    var isOverLimit: Bool { weight > XAccountability.limit }
    var canPost: Bool { !isOverLimit && cardReady }
    var timeline: [API.XPost] {
        guard let t = tracker else { return [] }
        return XAccountability.timeline(posts: t.posts, responses: t.responses)
    }

    // MARK: - Loading

    /// Initial / context-change load (issue, language, session). A failure hides
    /// the section — it is additive and must never block the issue page.
    func load() async {
        do {
            let t = try await social.tracker(issueId: issueId, lang: LanguagePreference.current)
            apply(t)
        } catch {
            if (error as? APIError)?.isCancelled == true || error is CancellationError { return }
            tracker = nil
        }
    }

    /// Ask the view to scroll here once the tracker is (or becomes) available.
    func requestScroll() {
        if tracker != nil { scrollRequest += 1 } else { pendingScroll = true }
    }

    private func apply(_ t: API.XTracker) {
        tracker = t
        text = t.draft?.text ?? ""
        tags = (t.draft?.recipients ?? []).compactMap { r in
            guard let h = r.handle, !h.isEmpty else { return nil }
            return Tag(handle: h, role: r.role, label: r.label, sourceUrl: r.sourceUrl, custom: false)
        }
        lastCustom = ""
        feedback = nil
        if pendingScroll {
            pendingScroll = false
            scrollRequest += 1
        }
        scheduleRender(debounce: false)
    }

    // MARK: - Tags

    func removeTag(_ handle: String) {
        tags.removeAll { $0.handle.lowercased() == handle.lowercased() }
        text = XAccountability.removeMention(text: text, handle: handle)
        if lastCustom.lowercased() == handle.lowercased() { lastCustom = "" }
        scheduleRender(debounce: true)
    }

    func addTag() {
        tagError = nil
        // An empty submit (e.g. the keyboard's return key on a blank field) is a
        // no-op, not a validation error.
        let raw = newTag.trimmingCharacters(in: .whitespacesAndNewlines)
        if raw.isEmpty || raw == "@" { newTag = ""; return }
        guard let h = XAccountability.normalizedHandle(newTag) else {
            tagError = XAccountability.errorKeys["x_bad_handle"]?.loc
            return
        }
        if tags.contains(where: { $0.handle.lowercased() == h.lowercased() }) { newTag = ""; return }
        let existing = tags.map(\.handle)
        tags.append(Tag(handle: h, role: "custom", label: "", sourceUrl: nil, custom: true))
        text = XAccountability.insertMention(text: text, handle: h, existing: existing)
        newTag = ""
        lastCustom = h
        scheduleRender(debounce: true)
    }

    // MARK: - Handle suggestions (§6)

    func openWrongAccount(_ tag: Tag) {
        feedback = FeedbackForm(kind: .wrong, currentHandle: tag.handle, office: "other|")
    }

    /// `office` prefills the picker from a missing-office row; `handle` from the
    /// "Is @h an official's account?" hint.
    func openMissing(office: API.XRecipient? = nil, handle: String = "") {
        let first = tracker?.missing.first
        let value: String
        if let office { value = "\(office.role)|\(office.label)" }
        else if let first, handle.isEmpty { value = "\(first.role)|\(first.label)" }
        else { value = "other|" }
        var form = FeedbackForm(kind: .missing, office: value)
        form.handle = handle
        feedback = form
    }

    func sendFeedback() async -> Bool {
        guard let fb = feedback, !busy else { return false }
        let body: API.XHandleSuggestion
        switch fb.kind {
        case .wrong:
            body = API.XHandleSuggestion(kind: "wrong", officeRole: nil, officeLabel: nil, handle: fb.handle,
                                         currentHandle: fb.currentHandle ?? "",
                                         sourceUrl: fb.source.trimmingCharacters(in: .whitespacesAndNewlines),
                                         note: fb.note)
        case .missing:
            let parts = fb.office.split(separator: "|", maxSplits: 1, omittingEmptySubsequences: false).map(String.init)
            let role = parts.first ?? "other"
            let label = role == "other" ? fb.other.trimmingCharacters(in: .whitespacesAndNewlines)
                                        : (parts.count > 1 ? parts[1] : "")
            body = API.XHandleSuggestion(kind: "missing", officeRole: role, officeLabel: label, handle: fb.handle,
                                         currentHandle: nil,
                                         sourceUrl: fb.source.trimmingCharacters(in: .whitespacesAndNewlines),
                                         note: fb.note)
        }
        busy = true
        errorText = nil
        notice = nil
        defer { busy = false }
        do {
            try await social.suggestHandle(issueId: issueId, body: body)
            feedback = nil
            lastCustom = ""
            notice = "Thank you. Our team will check it against official sources.".loc
            return true
        } catch {
            errorText = Self.message(for: error)
            return false
        }
    }

    // MARK: - Posting

    /// "Post on X": open X's composer with the EDITED text.
    func openX() {
        guard let d = tracker?.draft, !isOverLimit,
              let url = XAccountability.intentURL(text: text, url: d.url, inReplyTo: d.inReplyTo) else { return }
        UIApplication.shared.open(url)
        opened = true
        logTagEdit()
    }

    /// Share-sheet text for "Post on X with image".
    var shareText: String? {
        guard let d = tracker?.draft else { return nil }
        return XAccountability.shareText(text: text, url: d.url)
    }

    /// A completed share counts as posting.
    func didShareWithImage() {
        opened = true
        logTagEdit()
    }

    func copy() {
        guard let d = tracker?.draft else { return }
        UIPasteboard.general.string = XAccountability.copyText(text: text, url: d.url)
        copied = true
        copiedTask?.cancel()
        copiedTask = Task { [weak self] in
            try? await Task.sleep(for: .seconds(2))
            guard !Task.isCancelled else { return }
            self?.copied = false
        }
    }

    /// Record which tags the citizen kept/added when pressing Post (signed in only).
    private func logTagEdit() {
        guard let d = tracker?.draft, isSignedIn else { return }
        let used = tags.map(\.handle)
        let social = social, id = issueId
        Task { try? await social.tagEdit(issueId: id, stage: d.stage, used: used) }
    }

    var isSignedIn = false

    // MARK: - Writes (§5)

    func recordPost() async {
        let url = postURL.trimmingCharacters(in: .whitespacesAndNewlines)
        guard tracker != nil, !url.isEmpty, !busy else { return }
        let stage = tracker?.draft?.stage ?? "initial"
        await run(ok: "Your post is linked. Thank you for keeping this visible.".loc, after: { $0.postURL = "" }) { s, id in
            try await s.recordPost(issueId: id, url: url, stage: stage)
        }
    }

    func recordResponse() async {
        let url = responseURL.trimmingCharacters(in: .whitespacesAndNewlines)
        guard tracker != nil, !url.isEmpty, !busy else { return }
        await run(ok: "Official reply recorded.".loc, after: { $0.responseURL = "" }) { s, id in
            try await s.recordResponse(issueId: id, url: url)
        }
    }

    func remove(_ item: API.XPost) async {
        guard tracker != nil, !busy else { return }
        let kind = XAccountability.removeKind(stage: item.stage)
        await run(ok: "Link removed.".loc) { s, id in
            try await s.remove(issueId: id, kind: kind, itemId: item.id)
        }
    }

    private func run(ok: String, after: ((IssueXTrackerViewModel) -> Void)? = nil,
                     _ action: @escaping @Sendable (SocialService, Int) async throws -> Void) async {
        busy = true
        errorText = nil
        notice = nil
        defer { busy = false }
        do {
            try await action(social, issueId)
            after?(self)
            opened = false
            notice = ok
            // Refetch; on failure keep the current state.
            if let t = try? await social.tracker(issueId: issueId, lang: LanguagePreference.current) {
                apply(t)
            }
        } catch {
            errorText = Self.message(for: error)
        }
    }

    /// Stable `{code}` → localized text; otherwise the server's message (web
    /// parity), else the generic fallback.
    nonisolated static func message(for error: Error) -> String {
        if let api = error as? APIError {
            if let key = XAccountability.errorKey(code: api.code) { return key.loc }
            if !api.isCancelled, !api.message.isEmpty, api.code != nil || api.statusCode == nil { return api.message }
        }
        return XAccountability.genericErrorKey.loc
    }

    // MARK: - Share images (§7)

    func scheduleRender(debounce: Bool) {
        rerenderTask?.cancel()
        rerenderTask = Task { [weak self] in
            if debounce {
                try? await Task.sleep(for: .milliseconds(400))
                guard !Task.isCancelled else { return }
            }
            await self?.render()
        }
    }

    private func render() async {
        guard let t = tracker, let d = t.draft, t.eligible, let issue else { return }
        let stage = XAccountability.cardStage(t)
        let key = [String(t.issueId), stage, tags.map(\.handle).joined(separator: ","),
                   LanguagePreference.current, issue.photoUrl ?? ""].joined(separator: "|")
        guard key != renderKey else { return }
        renderKey = key

        var photo: UIImage?
        if let raw = issue.photoUrl, let url = URL(string: raw) {
            photo = await ImageDownsampler.shared.load(url: url, maxPixelSize: 1200)
        }
        guard key == renderKey, !Task.isCancelled else { return }

        let data = cardData(t, draft: d, issue: issue, photo: photo, stage: stage)
        portrait = XShareCardRenderer.portrait(data)

        // The reporter refreshes the link-preview card when the stage moves on.
        guard t.isReporter, t.cardStage != stage else { return }
        cardReady = false
        let unblock = Task { [weak self] in
            try? await Task.sleep(for: .seconds(8))   // never block posting for long
            if !Task.isCancelled { self?.cardReady = true }
        }
        defer { unblock.cancel(); cardReady = true }
        guard let png = XShareCardRenderer.landscape(data)?.pngData() else { return }
        do {
            let url = try await social.uploadCard(png: png, issueId: issueId)
            try await social.setCard(issueId: issueId, url: url, stage: stage)
            tracker?.cardStage = stage   // don't re-upload for the same stage
        } catch {
            // Ignored: the server falls back to the photo card.
        }
    }

    private func cardData(_ t: API.XTracker, draft d: API.XDraft, issue: IssueDetail, photo: UIImage?,
                          stage: String) -> XShareCardData {
        let parts = XAccountability.headlineParts(cardStage: stage)
        let headline = parts.withDay ? "\("Day".loc) \(t.ageDays) · \(parts.key.loc)" : parts.key.loc
        let steps = XAccountability.cardSteps(stages: t.stages.map { ($0.stage, $0.posted) }, cardStage: stage,
                                              resolved: t.resolved)
            .map { XShareCardData.Step(label: XAccountability.stageLabelKey($0.stage).loc, state: $0.state) }
        return XShareCardData(
            issueId: issue.id,
            title: issue.title,
            description: issue.description,
            photo: photo,
            categoryName: issue.categoryName,
            statusLabel: issue.displayStatus.label,
            statusColor: issue.displayStatus.cardColor,
            district: issue.districtName,
            constituency: issue.acName,
            url: d.url,
            headline: headline,
            steps: steps,
            tagged: tags.isEmpty ? d.mentions : tags.map(\.handle))
    }
}

extension IssueDisplayStatus {
    /// Status dot colour on the share card (same tokens as `StatusPill`).
    var cardColor: Color {
        switch self {
        case .unverified, .unknown: return AppColors.statusReported
        case .verified: return AppColors.statusVerified
        case .disputed, .fixDisputed: return AppColors.statusDisputed
        case .fixPending: return AppColors.statusPending
        case .resolved: return AppColors.statusResolved
        }
    }
}
