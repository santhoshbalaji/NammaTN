import Foundation

// Thread-safe URLSession client with bearer token, transparent refresh on 401.
// Backend contract: POST /auth/login|register|google -> { accessToken, refreshToken, user }
//                   POST /auth/refresh { refreshToken } -> { accessToken, refreshToken }
// All requests carry X-Client-Type: ios so the server returns tokens in body and
// treats this build as an iOS mobile client (app-config / version gating).
actor APIClient {
    private let tokenStore: any TokenStoring
    private let session: URLSession
    var onSessionExpired: @Sendable () async -> Void = {}

    /// Outcome of a refresh attempt, shared with every request that awaited an
    /// in-flight refresh. `.refreshed` means callers should replay with the new
    /// token; `.failed` means the session is dead and must be cleared.
    private enum RefreshOutcome: Sendable {
        case refreshed
        case failed
    }

    /// Single-flight refresh coordination. While a refresh is in flight, every
    /// other 401'd request parks a continuation here and is resumed with the same
    /// outcome — so N concurrent 401s trigger exactly ONE /auth/refresh.
    private var isRefreshing = false
    private var refreshWaiters: [CheckedContinuation<RefreshOutcome, Never>] = []

    /// Sent on every request so the backend can gate features / required upgrades
    /// per platform + build. Falls back to "ios"/"0" if the bundle keys are absent
    /// (e.g. in a unit-test host without an Info.plist).
    static let clientType = "ios"
    static let clientVersion: String =
        (Bundle.main.infoDictionary?["CFBundleShortVersionString"] as? String) ?? "0"

    init(tokenStore: any TokenStoring) {
        self.tokenStore = tokenStore
        let config = URLSessionConfiguration.default
        config.timeoutIntervalForRequest = 15
        config.timeoutIntervalForResource = 30
        self.session = URLSession(configuration: config)
    }

    /// Test seam: inject a custom token store + URLSession (e.g. an in-memory
    /// store and a session backed by a URLProtocol stub).
    init(tokenStore: any TokenStoring, session: URLSession) {
        self.tokenStore = tokenStore
        self.session = session
    }

    // MARK: - Public

    func get<T: Decodable>(_ path: String, query: [String: String]? = nil) async throws -> T {
        try await send(method: "GET", path: path, query: query)
    }

    /// Like `get`, but also hands back the response headers — used by the feed's
    /// cursor pagination, which reads `X-Next-Cursor` / `X-Has-More` alongside the
    /// bare JSON array body (the body shape is unchanged for existing callers).
    func getWithHeaders<T: Decodable>(_ path: String, query: [String: String]? = nil) async throws -> (T, HTTPHeaders) {
        let req = try await buildRequest(method: "GET", path: path, query: query)
        let (data, response) = try await executeWithRetry(request: req, isAuthPath: path.contains("/auth/"))
        guard let http = response as? HTTPURLResponse else { throw APIError.network }
        guard http.statusCode < 400 else { throw APIError.from(response: http, data: data) }
        do {
            let decoded = try JSONDecoder().decode(T.self, from: data)
            return (decoded, HTTPHeaders(http))
        } catch {
            throw APIError(statusCode: nil, message: "Unexpected server response.".loc)
        }
    }

    /// Fetch the raw response bytes (no JSON decoding) — used for downloads such as
    /// the data-rights export, which we hand straight to a share sheet / file save.
    /// Still flows through the transparent 401-refresh-replay path.
    func getRawData(_ path: String, query: [String: String]? = nil) async throws -> Data {
        let req = try await buildRequest(method: "GET", path: path, query: query)
        let (data, response) = try await executeWithRetry(request: req, isAuthPath: path.contains("/auth/"))
        guard let http = response as? HTTPURLResponse else { throw APIError.network }
        guard http.statusCode < 400 else { throw APIError.from(response: http, data: data) }
        return data
    }

    func post<T: Decodable>(_ path: String, body: Encodable? = nil) async throws -> T {
        try await send(method: "POST", path: path, body: body)
    }

    func patch<T: Decodable>(_ path: String, body: Encodable? = nil) async throws -> T {
        try await send(method: "PATCH", path: path, body: body)
    }

    func put<T: Decodable>(_ path: String, body: Encodable? = nil) async throws -> T {
        try await send(method: "PUT", path: path, body: body)
    }

    func delete<T: Decodable>(_ path: String) async throws -> T {
        try await send(method: "DELETE", path: path)
    }

    func deleteWithBody<T: Decodable>(_ path: String, body: Encodable) async throws -> T {
        try await send(method: "DELETE", path: path, body: body)
    }

    /// A request whose success response has no (or an ignorable) body — e.g. a
    /// `204 No Content` or a bare `201 Created`. Errors still map to `APIError`
    /// with the server's `{code}` so callers can localise them.
    func sendNoContent(method: String, path: String, query: [String: String]? = nil,
                       body: Encodable? = nil) async throws {
        var req = try await buildRequest(method: method, path: path, query: query)
        if let body {
            req.setValue("application/json", forHTTPHeaderField: "Content-Type")
            req.httpBody = try JSONEncoder().encode(body)
        }
        let (data, response) = try await executeWithRetry(request: req, isAuthPath: false)
        guard let http = response as? HTTPURLResponse else { throw APIError.network }
        guard http.statusCode < 400 else { throw APIError.from(response: http, data: data) }
    }

    // Photo upload mirrors the web app — the backend has NO multipart endpoint:
    // POST /uploads/presign → PUT the bytes to the short-lived signed URL → return
    // the permanent public URL to store as the issue's photoUrl.
    func uploadPhoto(_ imageData: Data, contentType: String = "image/jpeg",
                     fileName: String = "photo.jpg") async throws -> String {
        struct PresignReq: Encodable { let filename: String; let contentType: String; let size: Int }
        struct PresignRes: Decodable { let uploadUrl: String; let publicUrl: String }
        let res: PresignRes = try await post("/uploads/presign",
            body: PresignReq(filename: fileName, contentType: contentType, size: imageData.count))
        guard let url = URL(string: res.uploadUrl) else {
            throw APIError(statusCode: nil, message: "Invalid upload URL.")
        }
        // Direct PUT to storage — no Authorization header (the URL is pre-signed).
        // Content-Type must match what the URL was signed for.
        var req = URLRequest(url: url)
        req.httpMethod = "PUT"
        req.setValue(contentType, forHTTPHeaderField: "Content-Type")
        do {
            let (_, response) = try await session.upload(for: req, from: imageData)
            guard let http = response as? HTTPURLResponse, http.statusCode < 400 else {
                throw APIError(statusCode: (response as? HTTPURLResponse)?.statusCode,
                               message: "Photo upload failed.".loc)
            }
        } catch let e as APIError {
            throw e
        } catch {
            throw APIError(from: error) // network failure → callers treat as offline
        }
        return res.publicUrl
    }

    // JSON POST returning the raw response, allowing extra headers (e.g. the
    // Idempotency-Key a retried report carries). Like `send` but without decoding.
    func postRawJSON(_ path: String, jsonBody: Data, headers: [String: String] = [:]) async throws -> Data {
        var req = try await buildRequest(method: "POST", path: path)
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        for (k, v) in headers { req.setValue(v, forHTTPHeaderField: k) }
        req.httpBody = jsonBody

        let (data, response) = try await executeWithRetry(request: req, isAuthPath: false)
        guard let http = response as? HTTPURLResponse, http.statusCode < 400 else {
            throw APIError.from(response: response as! HTTPURLResponse, data: data)
        }
        return data
    }

    // Files a citizen report against the backend contract: upload the photo, then
    // POST /issues as typed JSON (category slug + numeric ids), carrying the stable
    // Idempotency-Key so a retried submit never duplicates. Returns the new issue id.
    func submitIssueReport(fields: [String: String], imageData: Data,
                           idempotencyKey: UUID) async throws -> Int {
        let photoUrl = try await uploadPhoto(imageData)
        let body = CreateIssueBody(fields: fields, photoUrl: photoUrl)
        let data = try await postRawJSON("/issues", jsonBody: try JSONEncoder().encode(body),
            headers: [ReportOutbox.idempotencyHeader: idempotencyKey.uuidString])
        struct NewIssue: Decodable { let id: Int }
        return try JSONDecoder().decode(NewIssue.self, from: data).id
    }

    /// Files a public report without an account. Guest reports intentionally omit
    /// photos because the upload-presign endpoint is authenticated.
    func submitAnonymousIssueReport(fields: [String: String]) async throws -> Int {
        let body = CreateIssueBody(fields: fields, photoUrl: nil)
        let data = try await postRawJSON(
            "/issues/anonymous", jsonBody: try JSONEncoder().encode(body))
        struct NewIssue: Decodable { let id: Int }
        return try JSONDecoder().decode(NewIssue.self, from: data).id
    }

    // MARK: - Private

    private func send<T: Decodable>(
        method: String, path: String, query: [String: String]? = nil, body: Encodable? = nil
    ) async throws -> T {
        var req = try await buildRequest(method: method, path: path, query: query)
        if let body {
            req.setValue("application/json", forHTTPHeaderField: "Content-Type")
            req.httpBody = try JSONEncoder().encode(body)
        }
        let (data, response) = try await executeWithRetry(request: req, isAuthPath: path.contains("/auth/"))
        guard let http = response as? HTTPURLResponse else { throw APIError.network }
        guard http.statusCode < 400 else { throw APIError.from(response: http, data: data) }
        do {
            return try JSONDecoder().decode(T.self, from: data)
        } catch {
            throw APIError(statusCode: nil, message: "Unexpected server response.".loc)
        }
    }

    private func buildRequest(method: String, path: String, query: [String: String]? = nil) async throws -> URLRequest {
        var components = URLComponents(url: AppConfig.apiBaseURL.appendingPathComponent(path), resolvingAgainstBaseURL: false)!
        if let query, !query.isEmpty {
            components.queryItems = query.map { URLQueryItem(name: $0.key, value: $0.value) }
        }
        guard let url = components.url else { throw APIError(statusCode: nil, message: "Invalid URL") }
        var req = URLRequest(url: url)
        req.httpMethod = method
        req.setValue(Self.clientType, forHTTPHeaderField: "X-Client-Type")
        req.setValue(Self.clientVersion, forHTTPHeaderField: "X-Client-Version")
        if let token = await tokenStore.readAccess() {
            req.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        }
        return req
    }

    private func executeWithRetry(request: URLRequest, isAuthPath: Bool) async throws -> (Data, URLResponse) {
        do {
            // Remember which access token this request carried so that, on a 401, we
            // can tell whether a *concurrent* request already refreshed it (in which
            // case we just replay with the newer token, no refresh of our own).
            let sentToken = request.value(forHTTPHeaderField: "Authorization")
            let (data, response) = try await session.data(for: request)
            guard let http = response as? HTTPURLResponse, http.statusCode == 401, !isAuthPath else {
                return (data, response)
            }

            // A guest/public request has no session to refresh or expire. Return the
            // original 401 to the caller without clearing tokens or firing the global
            // callback; otherwise one accidental account-only request ejects a guest
            // from the public shell back to LoginView.
            guard sentToken != nil else {
                return (data, response)
            }

            // If the stored token already moved on past the one we sent, a sibling
            // request refreshed it while we were in flight — replay immediately.
            if let current = await tokenStore.readAccess(), "Bearer \(current)" != sentToken {
                return try await replay(request)
            }

            // Otherwise coordinate a single-flight refresh: the first 401 performs the
            // refresh, all others await its outcome. Only a genuine failure logs out.
            switch await coordinatedRefresh() {
            case .refreshed:
                return try await replay(request)
            case .failed:
                await tokenStore.clear()
                await onSessionExpired()
                throw APIError.sessionExpired
            }
        } catch let e as APIError {
            throw e
        } catch {
            throw APIError(from: error)
        }
    }

    /// Re-issue a request with the freshest access token.
    private func replay(_ request: URLRequest) async throws -> (Data, URLResponse) {
        var retried = request
        if let token = await tokenStore.readAccess() {
            retried.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        }
        return try await session.data(for: retried)
    }

    /// Single-flight refresh. The first caller flips `isRefreshing` and runs the
    /// network refresh; concurrent callers park a continuation and are all resumed
    /// with the SAME outcome. Guarantees exactly one /auth/refresh per burst of 401s.
    private func coordinatedRefresh() async -> RefreshOutcome {
        if isRefreshing {
            // A refresh is already running — await its result instead of starting
            // another (this is the fix: previously concurrent 401s failed here).
            return await withCheckedContinuation { (cont: CheckedContinuation<RefreshOutcome, Never>) in
                refreshWaiters.append(cont)
            }
        }

        isRefreshing = true
        let outcome: RefreshOutcome = await performRefresh() ? .refreshed : .failed

        // Resume everyone who parked while we were refreshing, then reset state.
        let waiters = refreshWaiters
        refreshWaiters.removeAll()
        isRefreshing = false
        for cont in waiters { cont.resume(returning: outcome) }
        return outcome
    }

    /// Perform the actual /auth/refresh network call. Returns true if a new access
    /// token was obtained and persisted.
    private func performRefresh() async -> Bool {
        guard let refreshToken = await tokenStore.readRefresh() else { return false }
        do {
            let payload = ["refreshToken": refreshToken]
            var req = URLRequest(url: AppConfig.apiBaseURL.appendingPathComponent("/auth/refresh"))
            req.httpMethod = "POST"
            req.setValue("application/json", forHTTPHeaderField: "Content-Type")
            req.setValue(Self.clientType, forHTTPHeaderField: "X-Client-Type")
            req.setValue(Self.clientVersion, forHTTPHeaderField: "X-Client-Version")
            req.httpBody = try JSONSerialization.data(withJSONObject: payload)
            let (data, response) = try await session.data(for: req)
            // A non-2xx refresh (e.g. a rejected/expired refresh token) is a failure,
            // not a token to parse out of an error body.
            guard let http = response as? HTTPURLResponse, http.statusCode < 400 else { return false }
            let json = try JSONSerialization.jsonObject(with: data) as? [String: Any]
            if let access = json?["accessToken"] as? String {
                let newRefresh = json?["refreshToken"] as? String ?? refreshToken
                await tokenStore.save(access: access, refresh: newRefresh)
                return true
            }
        } catch {}
        return false
    }
}

// MARK: - Response headers

/// Sendable snapshot of the handful of response headers callers care about
/// (`HTTPURLResponse.allHeaderFields` is `[AnyHashable: Any]`, which can't cross
/// the `APIClient` actor boundary under Swift 6 strict concurrency).
struct HTTPHeaders: Sendable {
    private let values: [String: String]

    init(_ response: HTTPURLResponse) {
        var v: [String: String] = [:]
        for (key, value) in response.allHeaderFields {
            if let k = key as? String, let s = value as? String { v[k.lowercased()] = s }
        }
        values = v
    }

    subscript(_ name: String) -> String? { values[name.lowercased()] }
}

// MARK: - Report payload

/// JSON body for POST /issues — mirrors the backend `createIssueRequest` contract
/// (typed values, `category` slug, numeric ids). Built from the string field map the
/// report form and the offline outbox carry. Nil ids are omitted (synthesized
/// `encodeIfPresent`), so the backend sees its zero value = "not set".
private struct CreateIssueBody: Encodable {
    let title: String
    let description: String
    let category: String
    let latitude: Double
    let longitude: Double
    let isPublic: Bool
    let photoUrl: String?
    let districtId: Int?
    let talukId: Int?
    let villageId: Int?
    let acId: Int?
    /// Optional explicit links to the facility / asset this report is about —
    /// set only from a `/report?…` link or a map facility tap, never by proximity.
    let mineralAssetId: Int?
    let hospitalId: Int?
    let policeStationId: Int?
    /// Category-specific parameters (see `CategoryField`), sent as a nested JSON
    /// object so the backend's `map[string]any` attribute validation applies.
    let attributes: [String: String]?

    init(fields: [String: String], photoUrl: String?) {
        title = fields["title"] ?? ""
        description = fields["description"] ?? ""
        category = fields["categorySlug"] ?? ""   // form key is categorySlug; API key is category
        latitude = Double(fields["latitude"] ?? "") ?? 0
        longitude = Double(fields["longitude"] ?? "") ?? 0
        isPublic = fields["isPublic"] == "true"
        self.photoUrl = photoUrl
        districtId = fields["districtId"].flatMap { Int($0) }
        talukId = fields["talukId"].flatMap { Int($0) }
        villageId = fields["villageId"].flatMap { Int($0) }
        acId = fields["acId"].flatMap { Int($0) }
        mineralAssetId = fields["mineralAssetId"].flatMap { Int($0) }
        hospitalId = fields["hospitalId"].flatMap { Int($0) }
        policeStationId = fields["policeStationId"].flatMap { Int($0) }
        if let json = fields["attributes"], let data = json.data(using: .utf8) {
            attributes = try? JSONDecoder().decode([String: String].self, from: data)
        } else {
            attributes = nil
        }
    }
}
