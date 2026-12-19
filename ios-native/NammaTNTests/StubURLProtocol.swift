import Foundation

// URLProtocol stub that lets each test script responses per request URL/path.
// The handler is set per-test and runs on the protocol's loading thread.
final class StubURLProtocol: URLProtocol, @unchecked Sendable {
    // (statusCode, body) keyed decision made from the request. Thread-safe via a lock.
    nonisolated(unsafe) static var handler: ((URLRequest) -> (Int, Data))?
    private static let lock = NSLock()

    /// Per-path hit counts, so tests can assert "exactly one /auth/refresh".
    nonisolated(unsafe) private static var _hits: [String: Int] = [:]

    static func setHandler(_ h: @escaping (URLRequest) -> (Int, Data)) {
        lock.lock(); defer { lock.unlock() }
        handler = h
        _hits = [:]
    }

    static func hits(for path: String) -> Int {
        lock.lock(); defer { lock.unlock() }
        return _hits[path] ?? 0
    }

    static func recordHit(_ path: String) {
        lock.lock(); defer { lock.unlock() }
        _hits[path, default: 0] += 1
    }

    override class func canInit(with request: URLRequest) -> Bool { true }
    override class func canonicalRequest(for request: URLRequest) -> URLRequest { request }

    override func startLoading() {
        let path = request.url?.path ?? ""
        Self.recordHit(path)
        let (status, body) = Self.handler?(request) ?? (200, Data())
        let response = HTTPURLResponse(
            url: request.url!, statusCode: status,
            httpVersion: "HTTP/1.1", headerFields: ["Content-Type": "application/json"])!
        client?.urlProtocol(self, didReceive: response, cacheStoragePolicy: .notAllowed)
        client?.urlProtocol(self, didLoad: body)
        client?.urlProtocolDidFinishLoading(self)
    }

    override func stopLoading() {}

    /// A URLSession whose only protocol is this stub.
    static func makeSession() -> URLSession {
        let config = URLSessionConfiguration.ephemeral
        config.protocolClasses = [StubURLProtocol.self]
        return URLSession(configuration: config)
    }
}
