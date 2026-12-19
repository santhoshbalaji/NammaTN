package livecontacts

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWithholdContactsDropsRowWithoutMutatingInput(t *testing.T) {
	setTestWithheldPhones(t)
	in := []Contact{
		{Name: "A", Phone: fixtureWithheld, Email: "a@police.test"},
		{Name: "B", Phone: "1000000143"},
	}
	out := WithholdContacts(in)
	if len(out) != 1 || out[0].Name != "B" {
		t.Fatal("expected only the clean contact")
	}
	if len(in) != 2 || in[0].Phone != fixtureWithheld || in[0].Email != "a@police.test" || in[1].Phone != "1000000143" {
		t.Fatal("input contacts were changed")
	}
	clean := []Contact{{Name: "B", Phone: "1000000143"}}
	if got := WithholdContacts(clean); &got[0] != &clean[0] {
		t.Fatal("clean input should be returned as is")
	}
}

// The live police lookup never serves a withheld number, even when the
// official page lists it.
func TestPoliceUnitWithholdsNumber(t *testing.T) {
	setTestWithheldPhones(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := `<table><tr><th>S.No</th><th>Officer Name</th><th>District Name</th><th>Contact Number</th><th>Email</th></tr>` +
			`<tr><td colspan="5">SUPERINTENDENT OF POLICE - SP</td></tr>` +
			`<tr><td>1</td><td>Officer One</td><td>Fixture District</td><td>` + fixtureWithheld + `</td><td>sp@police.test</td></tr>` +
			`<tr><td colspan="5">DEPUTY SUPERINTENDENT OF POLICE - DSP</td></tr>` +
			`<tr><td>1</td><td>Officer Two</td><td>Fixture District</td><td>1000000143</td><td></td></tr></table>`
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]string{"contentTmpltCon": page}})
	}))
	defer srv.Close()
	s := New()
	s.policeSectionURL = srv.URL
	r := s.PoliceUnit(context.Background(), "COIMBATORE")
	if len(r.Contacts) != 1 || r.Contacts[0].Name != "Officer Two" {
		t.Fatal("live lookup did not drop only the withheld contact")
	}
}

const (
	fixtureKeyHex       = "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"
	fixtureCanary       = "643095685777dde1207b60f8c8190dde9e35c32556da6805f1d85fe1889eaf16"
	fixtureWithheld     = "1000000142"
	fixtureWithheldHash = "e10d26ea027d59e9fb7dcb31cee88119999ab23c89dfa28c1e2c73bfaebc8538"
)

func setTestWithheldPhones(t *testing.T) {
	t.Helper()
	matcher, err := NewWithheldPhoneMatcher(fixtureKeyHex, fixtureCanary, map[string]string{
		fixtureWithheldHash: "2026-01-01",
	})
	if err != nil {
		t.Fatal(err)
	}
	previous := withheldPhoneMatcher
	withheldPhoneMatcher = matcher
	t.Cleanup(func() { withheldPhoneMatcher = previous })
}

func TestIsWithheldPhone(t *testing.T) {
	setTestWithheldPhones(t)
	for _, tc := range []struct {
		name, input string
		want        bool
	}{
		{"national", fixtureWithheld, true},
		{"international", "+91" + fixtureWithheld, true},
		{"trunk prefix", "0" + fixtureWithheld, true},
		{"spaces", "+91 10000 00142", true},
		{"hyphens", "010000-00142", true},
		{"several numbers", "short code 999; +91 (10000) 00142 / short code 100", true},
		{"digits across separators", "10000 / 00142", true},
		{"different number", "+91 10000 00143", false},
		{"short code", "100", false},
		{"empty", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsWithheldPhone(tc.input); got != tc.want {
				t.Errorf("matched = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestWithheldPhoneKeyValidation(t *testing.T) {
	for _, tc := range []struct {
		name, key, canary string
		want              bool
	}{
		{"valid", fixtureKeyHex, fixtureCanary, true},
		{"missing", "", fixtureCanary, false},
		{"malformed", strings.Repeat("zz", 32), fixtureCanary, false},
		{"wrong length", fixtureKeyHex[:62], fixtureCanary, false},
		{"wrong key", strings.Repeat("01", 32), fixtureCanary, false},
		{"wrong canary", fixtureKeyHex, fixtureWithheldHash, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			matcher, err := NewWithheldPhoneMatcher(tc.key, tc.canary, nil)
			if (err == nil) != tc.want || (matcher != nil) != tc.want {
				t.Fatal("unexpected key validation result")
			}
		})
	}
}

func TestWithheldPhoneMatchingDisabledWithoutKey(t *testing.T) {
	setTestWithheldPhones(t)
	if err := ConfigureWithheldPhones(""); err == nil || IsWithheldPhone(fixtureWithheld) {
		t.Fatal("missing key did not disable keyed matching")
	}
}
