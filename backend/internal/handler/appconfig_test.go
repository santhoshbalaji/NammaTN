package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"nammatn/backend/internal/config"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.0.0", "1.0.0", 0},
		{"1.0.0", "1.0.1", -1},
		{"1.2.0", "1.1.9", 1},
		{"2.0.0", "1.9.9", 1},
		{"1.0", "1.0.0", 0},        // missing components treated as 0
		{"1.0.0", "1.0", 0},        // and the reverse
		{"1.0.0-beta", "1.0.0", 0}, // pre-release suffix ignored
		{"", "1.0.0", -1},          // empty < anything with a positive component
		{"1.0.0", "", 1},
		{"", "", 0},
		{"1.10.0", "1.9.0", 1}, // numeric, not lexicographic
	}
	for _, c := range cases {
		if got := compareVersions(c.a, c.b); got != c.want {
			t.Errorf("compareVersions(%q,%q)=%d want %d", c.a, c.b, got, c.want)
		}
	}
}

func appConfigHandler() *AppConfigHandler {
	return NewAppConfigHandler(config.AppConfig{
		MinVersionIOS:        "1.2.0",
		MinVersionAndroid:    "1.1.0",
		LatestVersionIOS:     "1.5.0",
		LatestVersionAndroid: "1.5.0",
		FeatureFlags:         map[string]bool{"pushNotifications": true, "openData": true},
	})
}

func getAppConfig(t *testing.T, clientType, clientVersion string) appConfigResponse {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/app-config", nil)
	if clientType != "" {
		req.Header.Set("X-Client-Type", clientType)
	}
	if clientVersion != "" {
		req.Header.Set("X-Client-Version", clientVersion)
	}
	rec := httptest.NewRecorder()
	appConfigHandler().Get(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var resp appConfigResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return resp
}

func TestAppConfigForcesUpgradeBelowMin(t *testing.T) {
	resp := getAppConfig(t, "ios", "1.0.0")
	if !resp.UpgradeRequired {
		t.Error("ios 1.0.0 is below min 1.2.0 → upgradeRequired should be true")
	}
	if !resp.UpgradeAvailable {
		t.Error("ios 1.0.0 is below latest 1.5.0 → upgradeAvailable should be true")
	}
	if resp.Platform != "ios" || resp.MinSupportedVersion != "1.2.0" {
		t.Errorf("unexpected resp %+v", resp)
	}
}

func TestAppConfigCurrentVersionNotGated(t *testing.T) {
	resp := getAppConfig(t, "android", "1.5.0")
	if resp.UpgradeRequired {
		t.Error("android 1.5.0 is at/above min → upgradeRequired should be false")
	}
	if resp.UpgradeAvailable {
		t.Error("android 1.5.0 equals latest → upgradeAvailable should be false")
	}
}

func TestAppConfigMissingVersionNeverLocksOut(t *testing.T) {
	// A native client that fails to send X-Client-Version must never be force-
	// upgraded — a header bug should degrade gracefully, not brick the app.
	resp := getAppConfig(t, "ios", "")
	if resp.UpgradeRequired {
		t.Error("missing version must not force an upgrade")
	}
}

func TestAppConfigWebIsEvergreen(t *testing.T) {
	resp := getAppConfig(t, "web", "")
	if resp.Platform != "web" || resp.UpgradeRequired {
		t.Errorf("web should be evergreen and never gated, got %+v", resp)
	}
	if !resp.FeatureFlags["openData"] {
		t.Error("feature flags should be returned to web too")
	}
}

// The Government's Makkal Arangam portal is linked only once it is configured;
// the field is always present, empty until then.
func TestAppConfigOfficialMakkalArangamURL(t *testing.T) {
	for _, want := range []string{"", "https://makkalarangam.tn.gov.in/"} {
		h := NewAppConfigHandler(config.AppConfig{OfficialMakkalArangamURL: want})
		rec := httptest.NewRecorder()
		h.Get(rec, httptest.NewRequest(http.MethodGet, "/api/v1/app-config", nil))
		var raw map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
			t.Fatal(err)
		}
		if got, ok := raw["officialMakkalArangamUrl"]; !ok || got != want {
			t.Errorf("officialMakkalArangamUrl = %v (present %v), want %q", got, ok, want)
		}
	}
}
