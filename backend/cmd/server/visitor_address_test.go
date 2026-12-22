package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVisitorAddress(t *testing.T) {
	for _, c := range []struct {
		name string
		h    map[string]string
		want string
	}{
		{"set by nginx", map[string]string{"X-Real-IP": "203.0.113.7"}, "203.0.113.7"},
		{"IPv6", map[string]string{"X-Real-IP": "2001:db8::1"}, "2001:db8::1"},
		{"a caller cannot choose its own", map[string]string{"X-Real-IP": "203.0.113.7", "True-Client-IP": "198.51.100.1", "X-Forwarded-For": "198.51.100.2"}, "203.0.113.7"},
		{"nothing set", nil, "192.0.2.1:1234"},
		{"not an address", map[string]string{"X-Real-IP": "nonsense"}, "192.0.2.1:1234"},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		for k, v := range c.h {
			r.Header.Set(k, v)
		}
		got := ""
		visitorAddress(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r.RemoteAddr })).ServeHTTP(httptest.NewRecorder(), r)
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
