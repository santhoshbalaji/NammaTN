import CoreLocation
import Foundation

enum LocationError: Error, LocalizedError {
    case denied
    case restricted
    case unavailable
    case timeout

    var errorDescription: String? {
        switch self {
        case .denied:      return "Location access denied. Enable it in Settings › NammaTN › Location.".loc
        case .restricted:  return "Location access is restricted on this device.".loc
        case .unavailable: return "Location services are unavailable.".loc
        case .timeout:     return "Could not get your location. Try again.".loc
        }
    }
}

struct LocationResult: Sendable {
    let latitude: Double
    let longitude: Double
    let accuracy: Double
}

@MainActor
final class LocationService: NSObject, CLLocationManagerDelegate {
    private let manager = CLLocationManager()
    private var continuation: CheckedContinuation<LocationResult, Error>?
    private var timeoutTask: Task<Void, Never>?
    /// True while we're waiting for the user to answer the first-run permission
    /// prompt; the location request is deferred until authorization resolves.
    private var awaitingAuthorization = false

    override init() {
        super.init()
        manager.delegate = self
        manager.desiredAccuracy = kCLLocationAccuracyHundredMeters
    }

    /// Requests a single location fix. On first use this triggers the system
    /// permission prompt and waits for the user's answer before locating, so it
    /// works correctly the very first time (no authorization race).
    func current() async throws -> LocationResult {
        // Only one in-flight request at a time.
        if continuation != nil {
            throw LocationError.unavailable
        }

        switch manager.authorizationStatus {
        case .denied:     throw LocationError.denied
        case .restricted: throw LocationError.restricted
        default:          break
        }

        return try await withCheckedThrowingContinuation { cont in
            self.continuation = cont
            self.startTimeout()

            switch manager.authorizationStatus {
            case .authorizedWhenInUse, .authorizedAlways:
                awaitingAuthorization = false
                manager.requestLocation()
            case .notDetermined:
                // Defer the location request until didChangeAuthorization fires.
                awaitingAuthorization = true
                manager.requestWhenInUseAuthorization()
            default:
                finish(throwing: LocationError.denied)
            }
        }
    }

    func requestPermission() {
        manager.requestWhenInUseAuthorization()
    }

    // MARK: - Continuation plumbing

    private func startTimeout() {
        timeoutTask?.cancel()
        timeoutTask = Task { [weak self] in
            try? await Task.sleep(nanoseconds: 15_000_000_000) // 15s
            await MainActor.run {
                guard let self, self.continuation != nil else { return }
                self.finish(throwing: LocationError.timeout)
            }
        }
    }

    private func finish(returning result: LocationResult) {
        timeoutTask?.cancel(); timeoutTask = nil
        awaitingAuthorization = false
        continuation?.resume(returning: result)
        continuation = nil
    }

    private func finish(throwing error: Error) {
        timeoutTask?.cancel(); timeoutTask = nil
        awaitingAuthorization = false
        continuation?.resume(throwing: error)
        continuation = nil
    }

    // MARK: - CLLocationManagerDelegate

    nonisolated func locationManagerDidChangeAuthorization(_ manager: CLLocationManager) {
        Task { @MainActor in
            guard awaitingAuthorization, continuation != nil else { return }
            switch self.manager.authorizationStatus {
            case .authorizedWhenInUse, .authorizedAlways:
                awaitingAuthorization = false
                self.manager.requestLocation()
            case .denied:
                finish(throwing: LocationError.denied)
            case .restricted:
                finish(throwing: LocationError.restricted)
            case .notDetermined:
                break // still waiting for the user's answer
            @unknown default:
                finish(throwing: LocationError.unavailable)
            }
        }
    }

    nonisolated func locationManager(_ manager: CLLocationManager, didUpdateLocations locations: [CLLocation]) {
        Task { @MainActor in
            guard let loc = locations.first else { return }
            finish(returning: LocationResult(
                latitude: loc.coordinate.latitude,
                longitude: loc.coordinate.longitude,
                accuracy: loc.horizontalAccuracy
            ))
        }
    }

    nonisolated func locationManager(_ manager: CLLocationManager, didFailWithError error: Error) {
        Task { @MainActor in
            // A transient kCLErrorLocationUnknown can arrive before a real fix;
            // ignore it and let requestLocation keep trying (or the timeout fire).
            if let err = error as? CLError {
                switch err.code {
                case .denied:
                    finish(throwing: LocationError.denied)
                case .locationUnknown:
                    return
                default:
                    finish(throwing: LocationError.unavailable)
                }
            } else {
                finish(throwing: LocationError.unavailable)
            }
        }
    }
}
