package handler

import "testing"

// TestPortalSlugFromHost pins the host→seat-slug rule used by the server-side
// constituency-portal lock on issue creation: only a real seat subdomain yields
// a slug; the apex, infra hosts, IPs and localhost must not (they behave like
// the statewide app). Mirrors the web TenantService.
func TestPortalSlugFromHost(t *testing.T) {
	cases := []struct {
		host string
		want string
	}{
		{"perambur.nammatn.in", "perambur"},
		{"perambur.nammatn.in:443", "perambur"},
		{"PERAMBUR.NammaTN.in", "perambur"},
		{"t-nagar.nammatn.in", "t-nagar"},
		{"nammatn.in", ""},         // apex — no seat subdomain
		{"www.nammatn.in", ""},     // infra host
		{"media.nammatn.in", ""},   // infra host
		{"staging.nammatn.in", ""}, // infra host
		{"api.nammatn.in", ""},     // infra host
		{"localhost", ""},
		{"localhost:4288", ""},
		{"127.0.0.1", ""},
		{"127.0.0.1:8099", ""},
		{"backend:8080", ""}, // internal docker host — 2 labels, not a seat
		{"", ""},
	}
	for _, c := range cases {
		if got := portalSlugFromHost(c.host); got != c.want {
			t.Errorf("portalSlugFromHost(%q) = %q, want %q", c.host, got, c.want)
		}
	}
}
