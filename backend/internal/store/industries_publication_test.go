package store

import "testing"

func TestIsPublishableIndustrySourceKind(t *testing.T) {
	tests := map[string]bool{
		"official": true,
		"operator": true,
		"derived":  false,
		"":         false,
		"media":    false,
	}
	for kind, want := range tests {
		if got := isPublishableIndustrySourceKind(kind); got != want {
			t.Fatalf("isPublishableIndustrySourceKind(%q) = %v, want %v", kind, got, want)
		}
	}
}
