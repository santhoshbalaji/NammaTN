import Foundation
@testable import NammaTN

// In-memory TokenStoring double for tests. The real Keychain-backed TokenStore
// isn't writable from a hosted unit-test bundle, so APIClient tests inject this.
actor MemoryTokenStore: TokenStoring {
    private var access: String?
    private var refresh: String?

    init(access: String? = nil, refresh: String? = nil) {
        self.access = access
        self.refresh = refresh
    }

    func readAccess() -> String? { access }
    func readRefresh() -> String? { refresh }
    func save(access: String, refresh: String) { self.access = access; self.refresh = refresh }
    func clear() { access = nil; refresh = nil }
}
