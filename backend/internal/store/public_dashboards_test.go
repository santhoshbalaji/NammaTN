package store

import (
	"reflect"
	"testing"
)

func TestPublicMLASourceURL(t *testing.T) {
	tests := map[string]string{
		"tvkvijay.com":                               "https://tvkvijay.com/en/election-candidates/tamilnadu",
		"Tamil Nadu Council of Ministers":            "https://en.wikipedia.org/wiki/Tamil_Nadu_Council_of_Ministers",
		"Wikipedia: Tamil Nadu Legislative Assembly": "https://en.wikipedia.org/wiki/Tamil_Nadu_Legislative_Assembly",
		"https://example.org/roster":                 "https://example.org/roster",
		"unverified label":                           "",
	}
	for input, want := range tests {
		if got := publicMLASourceURL(input); got != want {
			t.Errorf("publicMLASourceURL(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestPublicMinisterSlug(t *testing.T) {
	tests := map[string]string{
		"C. Joseph Vijay":         "c-joseph-vijay",
		"  A. M. Shahjahan  ":     "a-m-shahjahan",
		"Vijay Tamilan Parthiban": "vijay-tamilan-parthiban",
	}
	for input, want := range tests {
		if got := publicMinisterSlug(input); got != want {
			t.Errorf("publicMinisterSlug(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestPublicMinisterDepartmentSlugsUsesCanonicalPortfolioMap(t *testing.T) {
	tests := map[string][]string{
		"P. Viswanathan":   {"higher-education"},
		"A. Maduraiveeran": {},
		"Aadhav Arjuna":    {"public-works", "highways", "youth-sports"},
		"K. Thennarasu":    {},
	}
	for name, want := range tests {
		if got := publicMinisterDepartmentSlugs(name); !reflect.DeepEqual(got, want) {
			t.Errorf("publicMinisterDepartmentSlugs(%q) = %#v, want %#v", name, got, want)
		}
	}
}

func TestAddPublicDashboardCounts(t *testing.T) {
	total := PublicDashboardCounts{Total: 3, Open: 2, Resolved: 1}
	addPublicDashboardCounts(&total, PublicDashboardCounts{Total: 4, Open: 3, Verified: 2, FixPending: 1, Resolved: 1, Disputed: 1})
	want := PublicDashboardCounts{Total: 7, Open: 5, Verified: 2, FixPending: 1, Resolved: 2, Disputed: 1}
	if !reflect.DeepEqual(total, want) {
		t.Fatalf("counts = %#v, want %#v", total, want)
	}
}
