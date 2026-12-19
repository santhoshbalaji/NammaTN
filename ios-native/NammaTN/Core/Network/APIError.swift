import Foundation

struct APIError: Error, LocalizedError {
    let statusCode: Int?
    let message: String
    /// Stable machine-readable code from the server error envelope (see the
    /// backend httputil.Code* taxonomy). Branch on this rather than the message —
    /// e.g. to localize, or to special-case invalid_credentials / voting_disabled.
    let code: String?

    var errorDescription: String? { message }

    static let sessionExpired = APIError(statusCode: 401, message: "Session expired. Please sign in again.")
    static let network = APIError(statusCode: nil, message: "No internet connection. Please check your network.")

    init(statusCode: Int?, message: String, code: String? = nil) {
        self.statusCode = statusCode
        self.message = message
        self.code = code
    }

    /// Sentinel code for a cancelled request (task cancellation, e.g. a pull-to-
    /// refresh interrupted by a re-render). Callers branch on this to ignore it
    /// rather than surfacing "cancelled" as a real failure.
    static let cancelledCode = "cancelled"

    /// True when this represents a cancelled request, not a genuine error.
    var isCancelled: Bool { code == Self.cancelledCode }

    init(from error: Error) {
        if let api = error as? APIError {
            self = api
        } else if error is CancellationError {
            self.init(statusCode: nil, message: "cancelled", code: Self.cancelledCode)
        } else if let url = error as? URLError {
            switch url.code {
            case .notConnectedToInternet, .networkConnectionLost:
                self = .network
            case .cancelled:
                self.init(statusCode: nil, message: "cancelled", code: Self.cancelledCode)
            default:
                self.init(statusCode: nil, message: url.localizedDescription)
            }
        } else {
            self.init(statusCode: nil, message: error.localizedDescription)
        }
    }

    static func from(response: HTTPURLResponse, data: Data) -> APIError {
        let body = try? JSONDecoder().decode(ErrorBody.self, from: data)
        let msg = body?.error ?? HTTPURLResponse.localizedString(forStatusCode: response.statusCode)
        return APIError(statusCode: response.statusCode, message: msg, code: body?.code)
    }

    private struct ErrorBody: Decodable {
        let error: String
        let code: String?
    }
}
