import Foundation

/// X accountability endpoints (citizen-posted, official-tagged X threads).
/// Mirrors the web `SocialService` (src/app/core/social/social.service.ts).
/// NammaTN never posts to X itself — these only read the tracker and record the
/// links a citizen pastes back.
struct SocialService: Sendable {
    let api: APIClient

    init(api: APIClient) { self.api = api }

    private func path(_ template: String, id: Int) -> String {
        template.replacingOccurrences(of: "{id}", with: String(id))
    }

    /// Public tracker, personalised (isReporter / draft / canRemove) when signed in —
    /// the APIClient attaches the bearer token whenever one is stored.
    func tracker(issueId: Int, lang: String) async throws -> API.XTracker {
        try await api.get(path(APIEndpoints.getIssueXTracker.path, id: issueId),
                          query: ["lang": lang == "ta" ? "ta" : "en"])
    }

    @discardableResult
    func recordPost(issueId: Int, url: String, stage: String) async throws -> API.XPost {
        try await api.post(path(APIEndpoints.recordIssueXPost.path, id: issueId),
                           body: API.XLinkRequest(url: url, stage: stage))
    }

    @discardableResult
    func recordResponse(issueId: Int, url: String) async throws -> API.XPost {
        try await api.post(path(APIEndpoints.recordIssueXResponse.path, id: issueId),
                           body: API.XLinkRequest(url: url, stage: nil))
    }

    /// Fire-and-forget log of the tags the citizen kept/added when pressing Post.
    func tagEdit(issueId: Int, stage: String, used: [String]) async throws {
        try await api.sendNoContent(method: APIEndpoints.recordIssueXTagEdit.method,
                                    path: path(APIEndpoints.recordIssueXTagEdit.path, id: issueId),
                                    body: API.XTagEditRequest(stage: stage, used: used))
    }

    /// Point the issue's X link preview at a freshly uploaded landscape card.
    func setCard(issueId: Int, url: String, stage: String) async throws {
        try await api.sendNoContent(method: APIEndpoints.setIssueXCard.method,
                                    path: path(APIEndpoints.setIssueXCard.path, id: issueId),
                                    body: API.XLinkRequest(url: url, stage: stage))
    }

    func suggestHandle(issueId: Int, body: API.XHandleSuggestion) async throws {
        try await api.sendNoContent(method: APIEndpoints.suggestIssueXHandle.method,
                                    path: path(APIEndpoints.suggestIssueXHandle.path, id: issueId),
                                    body: body)
    }

    /// `kind` is "posts" or "responses".
    func remove(issueId: Int, kind: String, itemId: Int) async throws {
        let p = path(APIEndpoints.removeIssueXItem.path, id: issueId)
            .replacingOccurrences(of: "{kind}", with: kind)
            .replacingOccurrences(of: "{itemId}", with: String(itemId))
        try await api.sendNoContent(method: APIEndpoints.removeIssueXItem.method, path: p)
    }

    /// Upload a rendered PNG through the app's existing presigned photo upload.
    func uploadCard(png: Data, issueId: Int) async throws -> String {
        try await api.uploadPhoto(png, contentType: "image/png", fileName: "nammatn-card-\(issueId).png")
    }
}
