import Foundation

// Persistent queue for reports filed while offline.
//
// Storage lives in Application Support (NOT Caches): Caches is purgeable — iOS may
// evict it under disk pressure, silently dropping a citizen's queued report before
// it ever reaches the backend. Application Support is backed up and never purged.
// Any queue previously written to Caches is migrated on first run.
//
// Each queued report carries a STABLE id (created at enqueue time, persisted). On a
// retried `POST /issues` that id is sent as the `Idempotency-Key` header so a report
// that was actually received by the server — but whose response we never saw — is
// de-duplicated rather than filed twice.
actor ReportOutbox {
    private let api: APIClient
    private var queue: [PendingReport] = []
    private let storageURL: URL

    // Header the backend reads to de-duplicate retried report submissions.
    static let idempotencyHeader = "Idempotency-Key"

    init(api: APIClient) {
        self.api = api
        let url = Self.resolveStorageURL()
        self.storageURL = url
        // Load before the actor is published. The previous unstructured Task could
        // finish after enqueue(), replacing a freshly appended item with stale disk
        // state and making an immediate flush send zero reports.
        self.queue = Self.migrateAndLoad(storageURL: url)
    }

    var count: Int { queue.count }

    /// Queue a report for later send. Pass `id` to reuse a key already used for an
    /// in-flight direct submit that failed offline — so the outbox retry carries the
    /// SAME Idempotency-Key and the backend de-dupes if it had in fact received it.
    func enqueue(payload: [String: String], imageData: Data, id: UUID = UUID()) {
        guard !ReportPrivacy.isConfidential(payload["categorySlug"] ?? payload["category"]) else { return }
        let item = PendingReport(
            id: id, payload: payload, imageData: imageData, queuedAt: Date()
        )
        queue.append(item)
        save()
    }

    // Attempt to send all queued reports. Returns number sent.
    func flush() async -> Int {
        guard !queue.isEmpty else { return 0 }
        var sent = 0
        var remaining: [PendingReport] = []
        for item in queue {
            do {
                // Stable per-report key: a re-sent report never duplicates (the
                // backend de-dupes the create on its Idempotency-Key).
                _ = try await api.submitIssueReport(
                    fields: item.payload,
                    imageData: item.imageData,
                    idempotencyKey: item.id
                )
                sent += 1
            } catch {
                remaining.append(item)
            }
        }
        queue = remaining
        save()
        return sent
    }

    // MARK: - Storage location

    /// The canonical on-disk location: Application Support/report_outbox.json.
    /// Application Support is created if it does not yet exist (unlike Caches, iOS
    /// does not guarantee its presence).
    static func resolveStorageURL() -> URL {
        let fm = FileManager.default
        let dir = (try? fm.url(for: .applicationSupportDirectory, in: .userDomainMask,
                               appropriateFor: nil, create: true))
            ?? fm.urls(for: .applicationSupportDirectory, in: .userDomainMask).first!
        // `create: true` makes the directory, but be defensive on the fallback path.
        if !fm.fileExists(atPath: dir.path) {
            try? fm.createDirectory(at: dir, withIntermediateDirectories: true)
        }
        return dir.appendingPathComponent("report_outbox.json")
    }

    /// The legacy Caches location reports used to be queued to.
    static func legacyStorageURL() -> URL {
        FileManager.default.urls(for: .cachesDirectory, in: .userDomainMask).first!
            .appendingPathComponent("report_outbox.json")
    }

    // MARK: - Persistence

    /// On first run after the storage move: if a queue file still sits in Caches and
    /// none exists yet in Application Support, move it over so in-flight reports are
    /// not lost. Then load whatever is at the canonical location.
    private static func migrateAndLoad(storageURL: URL) -> [PendingReport] {
        let fm = FileManager.default
        let legacy = legacyStorageURL()
        if fm.fileExists(atPath: legacy.path), !fm.fileExists(atPath: storageURL.path) {
            // Prefer an atomic move; fall back to copy+remove if the move fails.
            do {
                try fm.moveItem(at: legacy, to: storageURL)
            } catch {
                if let data = try? Data(contentsOf: legacy) {
                    try? data.write(to: storageURL, options: .atomic)
                }
                try? fm.removeItem(at: legacy)
            }
        }
        guard let data = try? Data(contentsOf: storageURL),
              let items = try? JSONDecoder().decode([PendingReport].self, from: data) else { return [] }
        return items
    }

    private func save() {
        guard let data = try? JSONEncoder().encode(queue) else { return }
        try? data.write(to: storageURL, options: .atomic)
    }
}
