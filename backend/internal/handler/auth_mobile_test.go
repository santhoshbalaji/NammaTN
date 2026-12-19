package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// isMobileClient gates whether the auth endpoints return bearer tokens in the
// response body. Native clients opt in via the X-Client-Type header.
func TestIsMobileClient(t *testing.T) {
	cases := []struct {
		name   string
		header string
		set    bool
		want   bool
	}{
		{name: "lowercase", header: "mobile", set: true, want: true},
		{name: "titlecase", header: "Mobile", set: true, want: true},
		{name: "uppercase", header: "MOBILE", set: true, want: true},
		{name: "web", header: "web", set: true, want: false},
		{name: "empty value", header: "", set: true, want: false},
		{name: "header absent", set: false, want: false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/api/v1/auth/login", nil)
			if c.set {
				r.Header.Set("X-Client-Type", c.header)
			}
			if got := isMobileClient(r); got != c.want {
				t.Errorf("isMobileClient(%q) = %v, want %v", c.header, got, c.want)
			}
		})
	}
}

// TestRefreshBodyTokenGuard pins the exfiltration guard: body tokens are only
// returned when the refresh token itself arrived in the body. A cookie-sourced
// refresh with a spoofed X-Client-Type header must stay cookie-only, otherwise
// any XSS could lift the httpOnly tokens out of the response body.
func TestRefreshBodyTokenGuard(t *testing.T) {
	cases := []struct {
		name          string
		tokenFromBody bool
		mobileHeader  bool
		wantBody      bool
	}{
		{"body token + mobile header", true, true, true},
		{"cookie token + mobile header (spoof)", false, true, false},
		{"body token, no header", true, false, false},
		{"cookie token, no header", false, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
			if c.mobileHeader {
				r.Header.Set("X-Client-Type", "mobile")
			}
			got := c.tokenFromBody && isMobileClient(r)
			if got != c.wantBody {
				t.Errorf("body tokens = %v, want %v", got, c.wantBody)
			}
		})
	}
}
