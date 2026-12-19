package handler

import (
	"net/http"
	"strconv"
	"strings"

	"nammatn/backend/internal/config"
	"nammatn/backend/internal/httputil"
)

// AppConfigHandler serves GET /app-config — the remote-config + forced-upgrade
// endpoint every client hits on launch (before auth). It reports the per-client
// minimum-supported and latest versions and whether this specific client (by
// X-Client-Type + X-Client-Version) must or may upgrade, plus the feature-flag
// map clients gate optional features on.
type AppConfigHandler struct {
	cfg config.AppConfig
}

func NewAppConfigHandler(cfg config.AppConfig) *AppConfigHandler {
	return &AppConfigHandler{cfg: cfg}
}

type appConfigResponse struct {
	Platform            string          `json:"platform"`
	CurrentVersion      string          `json:"currentVersion"`
	MinSupportedVersion string          `json:"minSupportedVersion"`
	LatestVersion       string          `json:"latestVersion"`
	UpgradeRequired     bool            `json:"upgradeRequired"`
	UpgradeAvailable    bool            `json:"upgradeAvailable"`
	FeatureFlags        map[string]bool `json:"featureFlags"`
	// OfficialMakkalArangamURL is the Government's own Makkal Arangam portal;
	// empty until it is launched and configured.
	OfficialMakkalArangamURL string `json:"officialMakkalArangamUrl"`
}

func (h *AppConfigHandler) Get(w http.ResponseWriter, r *http.Request) {
	platform := clientType(r)
	current := clientVersion(r)

	var minV, latestV string
	switch platform {
	case "ios":
		minV, latestV = h.cfg.MinVersionIOS, h.cfg.LatestVersionIOS
	case "android":
		minV, latestV = h.cfg.MinVersionAndroid, h.cfg.LatestVersionAndroid
	default:
		// web / unknown clients are evergreen (always on the latest deploy), so
		// they are never gated.
		platform = "web"
	}

	resp := appConfigResponse{
		Platform:            platform,
		CurrentVersion:      current,
		MinSupportedVersion: minV,
		LatestVersion:       latestV,
		FeatureFlags:        h.cfg.FeatureFlags,

		OfficialMakkalArangamURL: h.cfg.OfficialMakkalArangamURL,
	}
	// Only gate native clients that actually told us their version. An absent or
	// unparseable version is treated as "current" so a header bug can never lock
	// users out.
	if minV != "" && current != "" {
		resp.UpgradeRequired = compareVersions(current, minV) < 0
	}
	if latestV != "" && current != "" {
		resp.UpgradeAvailable = compareVersions(current, latestV) < 0
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

// compareVersions compares two dotted numeric versions ("1.2.0"). It returns -1
// if a < b, 0 if equal, +1 if a > b. Any pre-release/build suffix after '-' or
// '+' is ignored, and non-numeric or missing components are treated as 0, so a
// malformed version degrades to "equal/current" rather than erroring.
func compareVersions(a, b string) int {
	pa, pb := versionParts(a), versionParts(b)
	n := len(pa)
	if len(pb) > n {
		n = len(pb)
	}
	for i := 0; i < n; i++ {
		var x, y int
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
	}
	return 0
}

func versionParts(v string) []int {
	v = strings.TrimSpace(v)
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	if v == "" {
		return nil
	}
	fields := strings.Split(v, ".")
	out := make([]int, 0, len(fields))
	for _, f := range fields {
		n, _ := strconv.Atoi(strings.TrimSpace(f))
		out = append(out, n)
	}
	return out
}
