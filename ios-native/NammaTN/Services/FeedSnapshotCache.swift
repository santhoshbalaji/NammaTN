import Foundation

// On-disk snapshot of the first feed page, per scope. Lets FeedViewModel seed
// the list instantly on cold start (and stay populated when offline) without
// waiting on the network — a plain Codable JSON file, not SwiftData/CoreData,
// since all we need is "the last ~40 rows we showed for this scope".
//
// Storage lives in Application Support (not Caches): Caches can be purged by
// iOS under disk pressure, which would silently blank the cold-start cache
// right when it matters most (low storage / poor connectivity).
actor FeedSnapshotCache {
    /// Cap the snapshot to the first page only — this is a cold-start seed,
    /// not a full offline archive.
    private static let maxItems = 40

    private let directoryURL: URL

    init() {
        self.directoryURL = Self.resolveDirectoryURL()
    }

    /// Persist the first page of `issues` for `scope`. Best-effort: a failed
    /// write is swallowed since this is a cache, not a source of truth.
    func save(_ issues: [Issue], scope: FeedScope) async {
        let capped = Array(issues.prefix(Self.maxItems))
        guard let data = try? JSONEncoder().encode(capped) else { return }
        try? data.write(to: fileURL(for: scope), options: .atomic)
    }

    /// Load the cached snapshot for `scope`. Returns `[]` when no file exists
    /// yet, or when the file is unreadable/corrupt — never throws.
    func load(scope: FeedScope) async -> [Issue] {
        guard let data = try? Data(contentsOf: fileURL(for: scope)),
              let issues = try? JSONDecoder().decode([Issue].self, from: data) else {
            return []
        }
        return issues
    }

    // MARK: - Storage location

    private func fileURL(for scope: FeedScope) -> URL {
        directoryURL.appendingPathComponent("feed_\(scope.rawValue).json")
    }

    private static func resolveDirectoryURL() -> URL {
        let fm = FileManager.default
        let dir = (try? fm.url(for: .applicationSupportDirectory, in: .userDomainMask,
                               appropriateFor: nil, create: true))
            ?? fm.urls(for: .applicationSupportDirectory, in: .userDomainMask).first!
        if !fm.fileExists(atPath: dir.path) {
            try? fm.createDirectory(at: dir, withIntermediateDirectories: true)
        }
        return dir
    }
}
