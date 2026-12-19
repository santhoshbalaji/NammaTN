package storage

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEnsurePublicBucketStopsOnDeniedHead(t *testing.T) {
	requests := make(chan string, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.Method + " " + r.URL.RequestURI()
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()
	client, err := NewS3Client(server.URL, "http://unused.invalid", "public-uploads", "us-east-1", "test", "test", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := client.EnsurePublicBucket(t.Context(), false); err == nil || !strings.Contains(err.Error(), "check bucket") {
		t.Fatalf("EnsurePublicBucket error = %v, want bucket check error", err)
	}
	select {
	case got := <-requests:
		if got != "HEAD /public-uploads" {
			t.Errorf("request = %q, want internal endpoint bucket check", got)
		}
	default:
		t.Fatal("no request reached the internal endpoint")
	}
	select {
	case got := <-requests:
		t.Errorf("unexpected request after access denial: %s", got)
	default:
	}
}
