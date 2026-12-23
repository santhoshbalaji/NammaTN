package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"golang.org/x/sync/errgroup"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// HomeHandler composes the native-app home feed: one round-trip that folds
// together the pieces the web client fetches with ~8 separate calls (near-me
// pulse, recent issues, the signed-in citizen's own open reports, the
// leaderboard, top issue types, elected representatives, and the module
// registry). See SHARED /home CONTRACT in the API for the exact response shape.
type HomeHandler struct {
	issues         *store.IssueStore
	users          *store.UserStore
	reputation     *store.ReputationStore
	constituencies *store.ConstituencyStore
}

func NewHomeHandler(issues *store.IssueStore, users *store.UserStore, reputation *store.ReputationStore, constituencies *store.ConstituencyStore) *HomeHandler {
	return &HomeHandler{issues: issues, users: users, reputation: reputation, constituencies: constituencies}
}

// homeResponse mirrors the shared /home contract (backend + android-native +
// ios-native all implement this exact shape). Every field is present (empty
// slices/zero values rather than omitted) so clients can decode defensively.
type homeResponse struct {
	NearPulse       homeNearPulse        `json:"nearPulse"`
	RecentIssues    []store.Issue        `json:"recentIssues"`
	MyOpenIssues    homeMyOpenIssues     `json:"myOpenIssues"`
	Leaderboard     []homeLeaderboardRow `json:"leaderboard"`
	TopIssueTypes   []homeIssueType      `json:"topIssueTypes"`
	Representatives []homeRepresentative `json:"representatives"`
	Modules         []homeModule         `json:"modules"`
}

type homeNearPulse struct {
	StatewideTotal int    `json:"statewideTotal"`
	NearTotal      int    `json:"nearTotal"`
	NearOpen       int    `json:"nearOpen"`
	LocationLabel  string `json:"locationLabel,omitempty"`
}

type homeMyOpenIssues struct {
	Count int           `json:"count"`
	Items []store.Issue `json:"items"`
}

type homeLeaderboardRow struct {
	Rank   int    `json:"rank"`
	Name   string `json:"name"`
	Points int    `json:"points"`
}

type homeIssueType struct {
	CategorySlug string `json:"categorySlug"`
	Name         string `json:"name"`
	Count        int    `json:"count"`
}

type homeRepresentative struct {
	Role         string `json:"role"` // "MLA" | "MP"
	Name         string `json:"name"`
	Party        string `json:"party,omitempty"`
	Constituency string `json:"constituency,omitempty"`
}

type homeModule struct {
	Key        string `json:"key"`
	Title      string `json:"title"`
	TitleLocal string `json:"titleLocal,omitempty"`
	Icon       string `json:"icon,omitempty"`
	Route      string `json:"route"`
	Enabled    bool   `json:"enabled"`
}

const homeListLimit = 5

// Home composes the /home aggregate. Auth is optional (OptionalAuthenticate):
// a signed-in viewer gets myOpenIssues populated; everyone else gets its zero
// value. acId/districtId are optional query params used for the location-scoped
// pieces (nearPulse, representatives) when the caller isn't signed in or wants
// to preview a different area. Each sub-fetch is best-effort: a failing query
// logs and yields that field's zero/empty value rather than failing the request.
func (h *HomeHandler) Home(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := r.URL.Query()

	viewerID := ""
	if claims, ok := auth.ClaimsFromContext(ctx); ok {
		viewerID = claims.UserID
	}
	acID, _ := strconv.Atoi(strings.TrimSpace(q.Get("acId")))
	districtID, _ := strconv.Atoi(strings.TrimSpace(q.Get("districtId")))

	resp := homeResponse{
		RecentIssues:    []store.Issue{},
		MyOpenIssues:    homeMyOpenIssues{Items: []store.Issue{}},
		Leaderboard:     []homeLeaderboardRow{},
		TopIssueTypes:   []homeIssueType{},
		Representatives: []homeRepresentative{},
		Modules:         homeModules(),
	}

	// If the caller didn't pass a location, fall back to the signed-in viewer's
	// saved district/AC — same behaviour as the standalone near-pulse endpoint.
	locationLabel := ""
	if viewerID != "" && (districtID == 0 || acID == 0) {
		if profile, err := h.users.GetProfile(ctx, viewerID); err == nil {
			if districtID == 0 && profile.DistrictID != nil {
				districtID = *profile.DistrictID
			}
			if acID == 0 && profile.AssemblyConstituencyID != nil {
				acID = *profile.AssemblyConstituencyID
			}
			locationLabel = nearPulseLabel(profile)
		}
	}

	g, gctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		resp.NearPulse = h.fetchNearPulse(gctx, districtID, locationLabel)
		return nil
	})

	g.Go(func() error {
		items, err := h.fetchRecentIssues(gctx, viewerID)
		if err != nil {
			log.Printf("home: recent issues: %v", err)
			return nil
		}
		resp.RecentIssues = items
		return nil
	})

	if viewerID != "" {
		g.Go(func() error {
			items, err := h.fetchMyOpenIssues(gctx, viewerID)
			if err != nil {
				log.Printf("home: my open issues: %v", err)
				return nil
			}
			resp.MyOpenIssues = homeMyOpenIssues{Count: len(items), Items: items}
			return nil
		})
	}

	g.Go(func() error {
		rows, err := h.reputation.ContributorLeaderboard(gctx, 3)
		if err != nil {
			log.Printf("home: leaderboard: %v", err)
			return nil
		}
		out := make([]homeLeaderboardRow, 0, len(rows))
		for _, row := range rows {
			out = append(out, homeLeaderboardRow{Rank: row.Rank, Name: row.DisplayName, Points: row.Points})
		}
		resp.Leaderboard = out
		return nil
	})

	g.Go(func() error {
		summary, err := h.issues.Summary(gctx, 0, 0)
		if err != nil {
			log.Printf("home: top issue types: %v", err)
			return nil
		}
		out := make([]homeIssueType, 0, min(6, len(summary.ByCategory)))
		for i, cc := range summary.ByCategory {
			if i >= 6 {
				break
			}
			out = append(out, homeIssueType{CategorySlug: cc.Slug, Name: cc.Name, Count: cc.Count})
		}
		resp.TopIssueTypes = out
		return nil
	})

	if acID > 0 || districtID > 0 {
		g.Go(func() error {
			resp.Representatives = h.fetchRepresentatives(gctx, acID, districtID)
			return nil
		})
	}

	// Errors are never propagated (every sub-fetch swallows its own error above),
	// so this can only fail if a goroutine panics/returns non-nil, which none do.
	_ = g.Wait()

	httputil.WriteJSON(w, http.StatusOK, resp)
}

// fetchNearPulse composes the statewide/near counts via the same NearCounts
// query the standalone near-pulse endpoint uses, plus "near open" via Summary
// scoped to the district (total minus resolved — same "open" definition the
// leaderboard uses).
func (h *HomeHandler) fetchNearPulse(ctx context.Context, districtID int, label string) homeNearPulse {
	total, near, err := h.issues.NearCounts(ctx, districtID)
	if err != nil {
		log.Printf("home: near counts: %v", err)
		return homeNearPulse{LocationLabel: label}
	}
	out := homeNearPulse{StatewideTotal: total, NearTotal: near, LocationLabel: label}
	if districtID > 0 {
		if summary, err := h.issues.Summary(ctx, districtID, 0); err == nil {
			out.NearOpen = summary.Total - summary.Resolved
		} else {
			log.Printf("home: near open (district summary): %v", err)
		}
	}
	return out
}

// fetchRecentIssues returns up to 5 newest public issues, reusing the same
// List query (and Issue DTO) the /issues feed uses.
func (h *HomeHandler) fetchRecentIssues(ctx context.Context, viewerID string) ([]store.Issue, error) {
	items, _, _, err := h.issues.List(ctx, store.IssueFilter{Limit: homeListLimit}, viewerID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []store.Issue{}
	}
	return items, nil
}

// fetchMyOpenIssues returns up to 5 of the signed-in viewer's own not-yet-resolved
// reports, reusing List's ReporterID filter ("My Reports"). List has no single
// "open" status value (its Status filter matches one derived badge state at a
// time — resolved/fix_pending/fix_disputed/verified/disputed/unverified), so
// "open" is applied here as "not resolved" over a slightly larger fetched page.
func (h *HomeHandler) fetchMyOpenIssues(ctx context.Context, viewerID string) ([]store.Issue, error) {
	items, _, _, err := h.issues.List(ctx, store.IssueFilter{
		ReporterID: viewerID,
		Limit:      homeListLimit * 4, // headroom to still find 5 open ones after filtering resolved
	}, viewerID)
	if err != nil {
		return nil, err
	}
	out := make([]store.Issue, 0, homeListLimit)
	for _, it := range items {
		if it.FixStatus == "verified" {
			continue // resolved — not "open"
		}
		out = append(out, it)
		if len(out) == homeListLimit {
			break
		}
	}
	return out, nil
}

// fetchRepresentatives resolves the elected MLA (by acId, falling back to the
// AC covering districtId) and MP (by districtId, resolved from the AC's
// district when only acId is given) via ConstituencyStore. Best-effort: an
// unresolved or missing seat is simply omitted, never an error.
func (h *HomeHandler) fetchRepresentatives(ctx context.Context, acID, districtID int) []homeRepresentative {
	out := []homeRepresentative{}

	if acID > 0 {
		ac, err := h.constituencies.GetByID(ctx, acID)
		if err != nil {
			if !errors.Is(err, pgx.ErrNoRows) {
				log.Printf("home: representatives (AC lookup): %v", err)
			}
		} else {
			if ac.MLAName != "" {
				out = append(out, homeRepresentative{Role: "MLA", Name: ac.MLAName, Party: ac.MLAParty, Constituency: ac.Name})
			}
			if districtID == 0 {
				districtID = ac.DistrictID
			}
		}
	}

	if districtID > 0 {
		pc, err := h.constituencies.MPByDistrictID(ctx, districtID)
		if err != nil {
			if !errors.Is(err, pgx.ErrNoRows) {
				log.Printf("home: representatives (MP lookup): %v", err)
			}
		} else if pc.MPName != "" {
			out = append(out, homeRepresentative{Role: "MP", Name: pc.MPName, Party: pc.MPParty, Constituency: pc.Name})
		}
	}

	return out
}

// homeModules mirrors the web civic-module registry (src/app/core/modules/civic-modules.ts)
// as a static server-side list, so the native home can render the same module
// grid and later toggle modules server-side without a client release.
func homeModules() []homeModule {
	return []homeModule{
		{Key: "government", Title: "Government", TitleLocal: "அரசு", Icon: "building-2", Route: "/government", Enabled: true},
		{Key: "announcements", Title: "Commitments & delivery", TitleLocal: "வாக்குறுதிகள் & செயலாக்கம்", Icon: "flag", Route: "/announcements", Enabled: true},
		{Key: "budget", Title: "Budget & spending", TitleLocal: "நிதிநிலை", Icon: "chart-column", Route: "/budget", Enabled: true},
		{Key: "industries", Title: "Industries & investment", TitleLocal: "தொழில் & முதலீடு", Icon: "factory", Route: "/industries", Enabled: true},
		{Key: "makkal-arangam", Title: "NammaTN Makkal Arangam", TitleLocal: "நம்ம TN மக்கள் அரங்கம்", Icon: "users", Route: "/makkal-arangam", Enabled: true},
		{Key: "hospitals", Title: "Hospitals", TitleLocal: "மருத்துவமனைகள்", Icon: "heart-pulse", Route: "/hospitals", Enabled: true},
		{Key: "police", Title: "Police", TitleLocal: "காவல்துறை", Icon: "shield", Route: "/government/police", Enabled: true},
		{Key: "water-resources", Title: "Water Bodies & Dams", TitleLocal: "நீர்நிலைகள் & அணைகள்", Icon: "waves", Route: "/water-resources", Enabled: true},
		{Key: "roads", Title: "Roads & Highways", TitleLocal: "சாலைகள் & நெடுஞ்சாலைகள்", Icon: "route", Route: "/roads", Enabled: true},
		{Key: "energy", Title: "Power & Energy", TitleLocal: "மின்சாரம் & ஆற்றல்", Icon: "zap", Route: "/energy", Enabled: true},
		{Key: "natural-resources", Title: "Mines & minerals", TitleLocal: "சுரங்கங்கள் & கனிமங்கள்", Icon: "land-plot", Route: "/natural-resources", Enabled: true},
		{Key: "workforce", Title: "Government workforce", TitleLocal: "அரசு பணியாளர்கள்", Icon: "briefcase", Route: "/workforce", Enabled: true},
		{Key: "tamil-nadu", Title: "Districts & map", TitleLocal: "மாவட்டங்கள்", Icon: "map-pin", Route: "/tamil-nadu", Enabled: true},
		{Key: "my-ward", Title: "Who runs my ward now?", TitleLocal: "என் வார்டு இப்போது யார் பொறுப்பில்?", Icon: "house", Route: "/my-ward", Enabled: true},
		{Key: "my-area", Title: "My Area", TitleLocal: "என் பகுதி", Icon: "bell", Route: "/my-area", Enabled: true},
		{Key: "jobs", Title: "Government jobs", TitleLocal: "அரசு வேலைகள்", Icon: "briefcase", Route: "/jobs", Enabled: true},
		{Key: "exams", Title: "Which government jobs suit me?", TitleLocal: "எனக்கு ஏற்ற அரசு வேலைகள் எவை?", Icon: "graduation-cap", Route: "/exams", Enabled: true},
		{Key: "benefits", Title: "Which benefits can I get?", TitleLocal: "எனக்கு எந்த அரசு உதவிகள் கிடைக்கும்?", Icon: "hand-coins", Route: "/benefits", Enabled: true},
		{Key: "dams", Title: "Dam levels today", TitleLocal: "இன்றைய அணை நீர்மட்டம்", Icon: "droplets", Route: "/dams", Enabled: true},
		{Key: "visit", Title: "Visit Tamil Nadu", TitleLocal: "தமிழ்நாட்டைக் காணுங்கள்", Icon: "compass", Route: "/visit", Enabled: true},
		{Key: "heritage", Title: "Heritage & history", TitleLocal: "மரபு & வரலாறு", Icon: "landmark", Route: "/heritage", Enabled: true},
		{Key: "open-data", Title: "Open data", TitleLocal: "திறந்த தரவு", Icon: "database", Route: "/open-data", Enabled: true},
	}
}
