package handler

import (
	"net/http"
	"strings"
)

// Clients identify themselves with two headers so the backend can register
// per-device versions and enforce a minimum-supported-version gate:
//
//	X-Client-Type:    web | ios | android   (native apps already send "mobile")
//	X-Client-Version: the app's semantic version, e.g. 1.2.0
//
// Both are optional; callers default sensibly when absent (e.g. the web app may
// omit X-Client-Version, which the version gate treats as "always current").

// clientType returns the normalized X-Client-Type, or "" when absent.
func clientType(r *http.Request) string {
	return strings.ToLower(strings.TrimSpace(r.Header.Get("X-Client-Type")))
}

// clientVersion returns the trimmed X-Client-Version, or "" when absent.
func clientVersion(r *http.Request) string {
	return strings.TrimSpace(r.Header.Get("X-Client-Version"))
}
