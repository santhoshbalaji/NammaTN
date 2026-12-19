import XCTest
@testable import NammaTN

// Verifies the offline report queue: enqueue persists to disk and survives a new
// instance; flush replays queued reports and clears them on success; a failed
// send keeps the item queued for a later retry.
final class ReportOutboxTests: XCTestCase {

    // ReportOutbox now persists to Application Support/report_outbox.json (Caches is
    // purgeable). Reference the outbox's own resolved paths so the test tracks the
    // production location, and clear BOTH the canonical and legacy files between tests.
    private var storageURL: URL { ReportOutbox.resolveStorageURL() }
    private var legacyURL: URL { ReportOutbox.legacyStorageURL() }

    override func setUp() {
        super.setUp()
        try? FileManager.default.removeItem(at: storageURL)
        try? FileManager.default.removeItem(at: legacyURL)
    }

    override func tearDown() {
        try? FileManager.default.removeItem(at: storageURL)
        try? FileManager.default.removeItem(at: legacyURL)
        StubURLProtocol.setHandler { _ in (200, Data()) }
        super.tearDown()
    }

    private func makeAPI() -> APIClient {
        APIClient(tokenStore: MemoryTokenStore(), session: StubURLProtocol.makeSession())
    }

    /// enqueue writes the item to disk; a fresh instance reading the same file
    /// sees the persisted report.
    func testEnqueuePersistsAcrossInstances() async {
        let api = makeAPI()
        let outbox = ReportOutbox(api: api)
        await outbox.enqueue(payload: ["title": "Pothole", "category": "roads-potholes"],
                             imageData: Data([0x01, 0x02, 0x03]))
        let count = await outbox.count
        XCTAssertEqual(count, 1)

        // A new instance loads from the same Application Support file.
        let reloaded = ReportOutbox(api: api)
        let reloadedCount = await reloaded.count
        XCTAssertEqual(reloadedCount, 1, "queued report should persist across instances")
    }

    func testConfidentialCategoriesAreNeverPersisted() async {
        let outbox = ReportOutbox(api: makeAPI())
        for slug in ["women-safety", "crime-reporting", "corruption-bribery", "mining-quarrying"] {
            XCTAssertTrue(ReportPrivacy.isConfidential(slug))
            await outbox.enqueue(payload: ["categorySlug": slug], imageData: Data([1]))
        }
        await outbox.enqueue(payload: ["category": "crime-reporting"], imageData: Data([1]))
        let count = await outbox.count
        XCTAssertEqual(count, 0)
        XCTAssertFalse(FileManager.default.fileExists(atPath: storageURL.path))
        XCTAssertFalse(ReportPrivacy.isConfidential("roads-potholes"))
    }

    /// flush replays the queued report (POST /issues) and clears it on success.
    func testFlushReplaysAndClearsOnSuccess() async {
        StubURLProtocol.setHandler { req in
            switch req.url?.path {
            case "/api/v1/uploads/presign":
                return (200, Self.presignResponse)
            case "/upload":
                return (200, Data())
            case "/api/v1/issues":
                XCTAssertEqual(req.httpMethod, "POST")
                return (200, Data("{\"id\":1}".utf8))
            default:
                return (404, Data())
            }
        }
        let outbox = ReportOutbox(api: makeAPI())
        await outbox.enqueue(payload: ["title": "Broken light"], imageData: Data([0xAA]))

        let sent = await outbox.flush()
        XCTAssertEqual(sent, 1, "one queued report should be sent")
        let remaining = await outbox.count
        XCTAssertEqual(remaining, 0, "queue should be empty after a successful flush")
        XCTAssertGreaterThanOrEqual(StubURLProtocol.hits(for: "/api/v1/issues"), 1)
    }

    /// A failed send leaves the report queued for a later retry.
    func testFailedFlushKeepsReportQueued() async {
        StubURLProtocol.setHandler { _ in (500, Data()) }  // server error
        let outbox = ReportOutbox(api: makeAPI())
        await outbox.enqueue(payload: ["title": "Sewage overflow"], imageData: Data([0xBB]))

        let sent = await outbox.flush()
        XCTAssertEqual(sent, 0, "nothing should be reported as sent on failure")
        let remaining = await outbox.count
        XCTAssertEqual(remaining, 1, "failed report stays queued for retry")
    }

    /// B2: a queue file left behind in the old Caches location is migrated to
    /// Application Support on first run and its reports survive.
    func testMigratesLegacyCachesQueueToApplicationSupport() async {
        // Seed a legacy Caches file with one queued report, with NO canonical file.
        let legacyItem = PendingReport(
            id: UUID(), payload: ["title": "Legacy report"],
            imageData: Data([0xCC]), queuedAt: Date())
        let data = try! JSONEncoder().encode([legacyItem])
        try! data.write(to: legacyURL, options: .atomic)

        let outbox = ReportOutbox(api: makeAPI())
        let count = await outbox.count
        XCTAssertEqual(count, 1, "legacy queued report should migrate and load")
        // The legacy file is consumed; the canonical file now holds the queue.
        XCTAssertFalse(FileManager.default.fileExists(atPath: legacyURL.path),
                       "legacy Caches file should be removed after migration")
        XCTAssertTrue(FileManager.default.fileExists(atPath: storageURL.path),
                      "queue should now live in Application Support")
    }

    /// C7: a flushed report sends its stable id as the Idempotency-Key header, and
    /// that key is identical across retries of the SAME report (so the server can
    /// de-duplicate a report it already received).
    func testFlushSendsStableIdempotencyKey() async {
        // First flush fails (server 500) but we capture the key it sent; second flush
        // of the same still-queued report must reuse the identical key.
        final class KeyBox: @unchecked Sendable {
            private let lock = NSLock()
            private var keys: [String] = []
            func record(_ k: String?) { lock.lock(); if let k { keys.append(k) }; lock.unlock() }
            var all: [String] { lock.lock(); defer { lock.unlock() }; return keys }
        }
        // A tiny lock-guarded flag so the (synchronous) protocol handler and the
        // (async) test body share `failNext` without touching NSLock from async code.
        final class Flag: @unchecked Sendable {
            private let lock = NSLock()
            private var value: Bool
            init(_ v: Bool) { value = v }
            func get() -> Bool { lock.lock(); defer { lock.unlock() }; return value }
            func set(_ v: Bool) { lock.lock(); value = v; lock.unlock() }
        }
        let box = KeyBox()
        let failNext = Flag(true)

        StubURLProtocol.setHandler { req in
            switch req.url?.path {
            case "/api/v1/uploads/presign":
                return (200, Self.presignResponse)
            case "/upload":
                return (200, Data())
            case "/api/v1/issues":
                box.record(req.value(forHTTPHeaderField: ReportOutbox.idempotencyHeader))
                return failNext.get()
                    ? (500, Data())
                    : (200, Data("{\"id\":1}".utf8))
            default:
                return (404, Data())
            }
        }

        let outbox = ReportOutbox(api: makeAPI())
        await outbox.enqueue(payload: ["title": "Pothole"], imageData: Data([0x01]))

        _ = await outbox.flush()                 // attempt 1 → 500, stays queued
        failNext.set(false)
        let sent = await outbox.flush()           // attempt 2 → 200, succeeds
        XCTAssertEqual(sent, 1)

        let keys = box.all
        XCTAssertEqual(keys.count, 2, "two send attempts were made")
        XCTAssertFalse(keys[0].isEmpty, "an Idempotency-Key header must be present")
        XCTAssertEqual(keys[0], keys[1],
                       "the idempotency key must be stable across retries of the same report")
    }

    private static let presignResponse = Data(
        "{\"uploadUrl\":\"https://storage.test/upload\",\"publicUrl\":\"https://cdn.test/report.jpg\"}".utf8)
}
