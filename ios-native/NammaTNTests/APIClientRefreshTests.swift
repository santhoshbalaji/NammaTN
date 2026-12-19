import XCTest
@testable import NammaTN

// Verifies APIClient's transparent 401 → /auth/refresh → replay behaviour, and
// that the single-flight guard issues exactly one refresh even under concurrency.
final class APIClientRefreshTests: XCTestCase {

    private struct Payload: Codable, Equatable { let ok: Bool }

    override func tearDown() {
        StubURLProtocol.setHandler { _ in (200, Data()) }
        super.tearDown()
    }

    /// A single 401 on a protected route triggers exactly one /auth/refresh and
    /// then replays the original request, which now succeeds.
    func testSingle401TriggersOneRefreshAndReplays() async throws {
        let ts = MemoryTokenStore(access: "stale-access", refresh: "good-refresh")
        let api = APIClient(tokenStore: ts, session: StubURLProtocol.makeSession())

        // First hit to /data returns 401; after refresh, the replay returns 200.
        // We approximate "first vs replay" by the Authorization header: the replay
        // carries the new access token written by /auth/refresh.
        StubURLProtocol.setHandler { req in
            let path = req.url?.path ?? ""
            let auth = req.value(forHTTPHeaderField: "Authorization") ?? ""
            if path.hasSuffix("/auth/refresh") {
                let body = try! JSONSerialization.data(withJSONObject: [
                    "accessToken": "fresh-access", "refreshToken": "fresh-refresh",
                ])
                return (200, body)
            }
            if path.hasSuffix("/data") {
                if auth.contains("fresh-access") {
                    return (200, try! JSONEncoder().encode(Payload(ok: true)))
                }
                return (401, Data())
            }
            return (404, Data())
        }

        let result: Payload = try await api.get("/data")
        XCTAssertEqual(result, Payload(ok: true))
        XCTAssertEqual(StubURLProtocol.hits(for: "/api/v1/auth/refresh"), 1,
                       "expected exactly one refresh call")

        // The refreshed token pair was persisted.
        let access = await ts.readAccess()
        XCTAssertEqual(access, "fresh-access")
    }

    /// The single-flight guard under concurrency: many simultaneous 401s must
    /// trigger EXACTLY ONE /auth/refresh, and every parked request must then replay
    /// with the fresh token and succeed (no spurious logout for the losers of the
    /// refresh race). This is the A3 regression: previously concurrent 401s saw
    /// `tryRefresh` return false immediately and failed with sessionExpired.
    func testConcurrent401sIssueExactlyOneRefreshAndAllReplay() async throws {
        let ts = MemoryTokenStore(access: "stale-access", refresh: "good-refresh")
        let api = APIClient(tokenStore: ts, session: StubURLProtocol.makeSession())

        // Gate the refresh so all five requests pile up on their 401 before the
        // single refresh resolves — maximising contention on the single-flight path.
        let refreshGate = RefreshGate()

        StubURLProtocol.setHandler { req in
            let path = req.url?.path ?? ""
            if path.hasSuffix("/auth/refresh") {
                refreshGate.holdBriefly()
                let body = try! JSONSerialization.data(withJSONObject: [
                    "accessToken": "fresh-access", "refreshToken": "fresh-refresh",
                ])
                return (200, body)
            }
            // Protected route 401s on the stale token; succeeds once refreshed.
            let auth = req.value(forHTTPHeaderField: "Authorization") ?? ""
            return auth.contains("fresh-access")
                ? (200, try! JSONEncoder().encode(Payload(ok: true)))
                : (401, Data())
        }

        // Fire several protected requests concurrently; all see 401 first. Collect
        // each result so we can assert NONE of them spuriously failed.
        let results = await withTaskGroup(of: Bool.self) { group -> [Bool] in
            for _ in 0..<5 {
                group.addTask {
                    do {
                        let p: Payload = try await api.get("/data")
                        return p.ok
                    } catch {
                        return false
                    }
                }
            }
            var out: [Bool] = []
            for await ok in group { out.append(ok) }
            return out
        }

        XCTAssertEqual(results.count, 5)
        XCTAssertTrue(results.allSatisfy { $0 },
                      "every concurrent 401'd request must replay successfully, not log out")
        XCTAssertEqual(StubURLProtocol.hits(for: "/api/v1/auth/refresh"), 1,
                       "single-flight guard must issue EXACTLY one refresh")

        // The token pair persisted exactly once.
        let access = await ts.readAccess()
        XCTAssertEqual(access, "fresh-access")
    }

    /// A 401 with no usable refresh token clears the session and surfaces
    /// APIError.sessionExpired (no infinite retry).
    func testFailedRefreshClearsSession() async throws {
        let ts = MemoryTokenStore(access: "stale-access", refresh: "dead-refresh")
        let api = APIClient(tokenStore: ts, session: StubURLProtocol.makeSession())

        StubURLProtocol.setHandler { req in
            let path = req.url?.path ?? ""
            if path.hasSuffix("/auth/refresh") { return (401, Data()) }  // refresh rejected
            return (401, Data())
        }

        do {
            let _: Payload = try await api.get("/data")
            XCTFail("expected sessionExpired")
        } catch let error as APIError {
            // APIError isn't Equatable; match the sessionExpired shape.
            XCTAssertEqual(error.statusCode, APIError.sessionExpired.statusCode)
            XCTAssertEqual(error.message, APIError.sessionExpired.message)
        }
        let access = await ts.readAccess()
        XCTAssertNil(access, "token store should be cleared after a failed refresh")
    }

    /// A guest/public request carries no bearer token. Its 401 must surface as an
    /// ordinary response error without attempting refresh or invoking the global
    /// session-expired callback (which would bounce the guest to LoginView).
    func test401WithoutAccessTokenDoesNotRefreshOrExpireSession() async throws {
        let ts = MemoryTokenStore()
        let api = APIClient(tokenStore: ts, session: StubURLProtocol.makeSession())
        let counter = SessionExpiryCounter()
        await api.setSessionExpired { await counter.increment() }

        StubURLProtocol.setHandler { _ in (401, Data()) }

        do {
            let _: Payload = try await api.get("/account-only")
            XCTFail("expected the original 401 to surface")
        } catch let error as APIError {
            XCTAssertEqual(error.statusCode, 401)
        }

        let expiryCount = await counter.value
        XCTAssertEqual(expiryCount, 0, "a guest has no session to expire")
        XCTAssertEqual(StubURLProtocol.hits(for: "/api/v1/auth/refresh"), 0)
    }

    func testGuestFeedPolicySkipsAccountOnlyRequests() {
        let guest = FeedRequestPolicy.forSession(isAuthenticated: false)
        let signedIn = FeedRequestPolicy.forSession(isAuthenticated: true)
        XCTAssertFalse(guest.loadsAccountOnlyData)
        XCTAssertTrue(signedIn.loadsAccountOnlyData)
    }

    func testSessionExpiryPolicyPreservesGuestOnly() {
        if case .guest = AuthState.guest.afterSessionExpiry {
            // Expected.
        } else {
            XCTFail("guest mode must survive an unrelated session-expired callback")
        }
        if case .unauthenticated = AuthState.loading.afterSessionExpiry {
            // Expected.
        } else {
            XCTFail("a non-guest expired session must return to authentication")
        }
    }
}

/// Briefly blocks the protocol-loading thread inside the refresh handler so the
/// other concurrent requests are guaranteed to be parked on the single-flight
/// continuation by the time the refresh resolves.
private final class RefreshGate: @unchecked Sendable {
    func holdBriefly() { Thread.sleep(forTimeInterval: 0.05) }
}

private actor SessionExpiryCounter {
    private(set) var value = 0
    func increment() { value += 1 }
}
