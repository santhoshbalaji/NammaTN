import Foundation
import Security

// Abstraction over the bearer-token store so APIClient can be exercised in unit
// tests with an in-memory double (the Keychain isn't writable from a hosted test
// bundle). Production uses the Keychain-backed `TokenStore`.
protocol TokenStoring: Sendable {
    func readAccess() async -> String?
    func readRefresh() async -> String?
    func save(access: String, refresh: String) async
    func clear() async
}

// Thread-safe Keychain wrapper for bearer token pair.
actor TokenStore: TokenStoring {
    private let accessKey  = "in.nammatn.access_token"
    private let refreshKey = "in.nammatn.refresh_token"

    func readAccess() -> String? { read(key: accessKey) }
    func readRefresh() -> String? { read(key: refreshKey) }

    func save(access: String, refresh: String) {
        write(key: accessKey, value: access)
        write(key: refreshKey, value: refresh)
    }

    func clear() {
        delete(key: accessKey)
        delete(key: refreshKey)
    }

    // MARK: - Private Keychain helpers

    private func read(key: String) -> String? {
        let query: [CFString: Any] = [
            kSecClass:            kSecClassGenericPassword,
            kSecAttrAccount:      key,
            kSecReturnData:       true,
            kSecMatchLimit:       kSecMatchLimitOne
        ]
        var result: CFTypeRef?
        guard SecItemCopyMatching(query as CFDictionary, &result) == errSecSuccess,
              let data = result as? Data,
              let string = String(data: data, encoding: .utf8) else { return nil }
        return string
    }

    private func write(key: String, value: String) {
        guard let data = value.data(using: .utf8) else { return }
        delete(key: key)
        let item: [CFString: Any] = [
            kSecClass:            kSecClassGenericPassword,
            kSecAttrAccount:      key,
            kSecValueData:        data,
            kSecAttrAccessible:   kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
        ]
        SecItemAdd(item as CFDictionary, nil)
    }

    private func delete(key: String) {
        let query: [CFString: Any] = [
            kSecClass:       kSecClassGenericPassword,
            kSecAttrAccount: key
        ]
        SecItemDelete(query as CFDictionary)
    }
}
