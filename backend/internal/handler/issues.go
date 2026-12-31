package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// IssueHandler serves citizen-reported grievances. Reads are public (civic
// transparency); creating an issue requires an authenticated citizen.
type IssueHandler struct {
	issues   *store.IssueStore
	users    *store.UserStore
	progress *store.ProgressStore
	// Reassign-scope collaborators — set via SetReassignScopes once all three
	// exist (they're constructed later than issueHandler in main.go). nil-safe:
	// reassignAuthCheckers simply skips any path whose collaborator isn't set.
	officials         *store.OfficialStore
	policeAssignments *store.PoliceAssignmentStore
	hospitals         *HospitalHandler // reused for its resolveHealthActionScope helper
	// constituencies enforces per-subdomain constituency-portal scoping on create
	// (host → seat). nil-safe: when unset (or on the apex host) it's a no-op.
	constituencies *store.ConstituencyStore
}

func NewIssueHandler(issues *store.IssueStore, users *store.UserStore, progress *store.ProgressStore) *IssueHandler {
	return &IssueHandler{issues: issues, users: users, progress: progress}
}

// SetConstituencyStore wires the constituency store used to enforce server-side
// portal scoping on issue creation. Called once from main.go.
func (h *IssueHandler) SetConstituencyStore(constituencies *store.ConstituencyStore) {
	h.constituencies = constituencies
}

// SetReassignScopes wires the collaborators Reassign needs to authorize an
// in-scope department official, police officer, or health-tier actor (in
// addition to the reporter/admin who could already reassign). Called once
// from main.go after officials/policeAssignments/hospitals are constructed.
func (h *IssueHandler) SetReassignScopes(officials *store.OfficialStore, policeAssignments *store.PoliceAssignmentStore, hospitals *HospitalHandler) {
	h.officials = officials
	h.policeAssignments = policeAssignments
	h.hospitals = hospitals
}

var validSeverity = map[string]bool{"low": true, "medium": true, "high": true, "critical": true}

func (h *IssueHandler) Categories(w http.ResponseWriter, r *http.Request) {
	items, err := h.issues.ListCategories(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load categories")
		return
	}
	if items == nil {
		items = []store.IssueCategory{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *IssueHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.IssueFilter{
		Status:         strings.TrimSpace(q.Get("status")),
		CategorySlug:   strings.TrimSpace(q.Get("category")),
		DepartmentSlug: strings.TrimSpace(q.Get("department")),
		Q:              strings.TrimSpace(q.Get("q")),
		Sort:           strings.TrimSpace(q.Get("sort")),
	}
	if sev := strings.TrimSpace(q.Get("severity")); validSeverity[sev] {
		f.Severity = sev
	}
	if v, err := strconv.Atoi(q.Get("districtId")); err == nil {
		f.DistrictID = v
	}
	if v, err := strconv.Atoi(q.Get("acId")); err == nil {
		f.AcID = v
	}
	if v, err := strconv.Atoi(q.Get("villageId")); err == nil {
		f.VillageID = v
	}
	if v, err := strconv.Atoi(q.Get("hospitalId")); err == nil {
		f.HospitalID = v
	}
	if v, err := strconv.Atoi(q.Get("policeStationId")); err == nil {
		f.PoliceStationID = v
	}
	if v, err := strconv.Atoi(q.Get("waterAssetId")); err == nil {
		f.WaterAssetID = v
	}
	if v, err := strconv.Atoi(q.Get("roadAssetId")); err == nil {
		f.RoadAssetID = v
	}
	if v, err := strconv.Atoi(q.Get("limit")); err == nil {
		f.Limit = v
	}
	if v, err := strconv.Atoi(q.Get("offset")); err == nil {
		f.Offset = v
	}
	// Optional keyset cursor (see store.EncodeCursor/DecodeCursor). Absent, List
	// behaves exactly as before (OFFSET-based) — the web client relies on this.
	f.Cursor = strings.TrimSpace(q.Get("cursor"))
	// Capture the viewer (if signed in) so the store can anonymise reporter names
	// on every issue the viewer did not report.
	viewerID := ""
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok {
		viewerID = claims.UserID
	}
	if strings.EqualFold(q.Get("mine"), "true") {
		if viewerID == "" {
			// "My Reports" needs a signed-in user; nothing to show otherwise.
			writePaginatedIssues(w, []store.Issue{}, "", false)
			return
		}
		f.ReporterID = viewerID
	}
	items, nextCursor, hasMore, err := h.issues.List(r.Context(), f, viewerID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load issues")
		return
	}
	if items == nil {
		items = []store.Issue{}
	}
	writePaginatedIssues(w, items, nextCursor, hasMore)
}

// writePaginatedIssues writes the bare issues array (unchanged response body —
// still just `[...]`, never wrapped) plus the additive X-Next-Cursor/X-Has-More
// headers from the shared keyset-cursor contract. Native clients read the
// headers; the web client ignores them and keeps working off offset/limit.
func writePaginatedIssues(w http.ResponseWriter, items []store.Issue, nextCursor string, hasMore bool) {
	w.Header().Set("X-Next-Cursor", nextCursor)
	w.Header().Set("X-Has-More", strconv.FormatBool(hasMore))
	httputil.WriteJSON(w, http.StatusOK, items)
}

// issueDetailResponse wraps IssueDetail with optional related commitments.
type issueDetailResponse struct {
	*store.IssueDetail
	RelatedCommitments []store.Commitment `json:"relatedCommitments,omitempty"`
}

func (h *IssueHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid issue id")
		return
	}
	viewerID := ""
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok {
		viewerID = claims.UserID
	}
	item, err := h.issues.Get(r.Context(), id, viewerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteErrorCode(w, http.StatusNotFound, httputil.CodeNotFound, "issue not found")
		} else {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load issue")
		}
		return
	}
	// A hidden (confidential) issue is visible only to: its reporter, admins (for
	// moderation), and an official whose department/jurisdiction it is routed to —
	// so the concerned department can view and resolve it. The public never sees it.
	if !item.IsPublic && !item.IsReporter && !claimsHaveRole(r, "admin") {
		covered := false
		if viewerID != "" {
			if ok, err := h.issues.OfficialCovers(r.Context(), id, viewerID); err == nil {
				covered = ok
			}
		}
		if !covered && item.HiddenAsDuplicate && item.DuplicateOfID > 0 {
			// The link still works for people who have it: it leads to the original.
			httputil.WriteJSON(w, http.StatusNotFound, duplicateIssueResponse{
				Error: "this report repeats another one", Code: httputil.CodeIssueDuplicate, DuplicateOfID: item.DuplicateOfID})
			return
		}
		if !covered {
			httputil.WriteErrorCode(w, http.StatusNotFound, httputil.CodeNotFound, "issue not found")
			return
		}
	}
	resp := issueDetailResponse{IssueDetail: item}
	if h.progress != nil {
		related, err := h.progress.RelatedCommitmentsForIssue(r.Context(), item.CategorySlug, item.DepartmentSlug, item.DistrictID)
		if err == nil && len(related) > 0 {
			resp.RelatedCommitments = related
		}
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *IssueHandler) Summary(w http.ResponseWriter, r *http.Request) {
	districtID := 0
	if v := strings.TrimSpace(r.URL.Query().Get("districtId")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			districtID = n
		}
	}
	acID := 0
	if v := strings.TrimSpace(r.URL.Query().Get("acId")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			acID = n
		}
	}
	summary, err := h.issues.Summary(r.Context(), districtID, acID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load issue summary")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, summary)
}

// DistrictCounts returns per-district public-report tallies for one category —
// e.g. mining-quarrying, powering the "where mining is being reported" view.
// Aggregate + public-only, so it exposes no complainant (see store method).
func (h *IssueHandler) DistrictCounts(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.URL.Query().Get("category"))
	if slug == "" {
		httputil.WriteError(w, http.StatusBadRequest, "category is required")
		return
	}
	counts, err := h.issues.CategoryCountsByDistrict(r.Context(), slug)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load district counts")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, counts)
}

// nearPulseResponse mirrors the NearPulse model on the native clients
// (ios-native IssuesService.swift, android-native data/model/Location.kt).
type nearPulseResponse struct {
	Total         int    `json:"total"`
	NearCount     int    `json:"nearCount"`
	LocationLabel string `json:"locationLabel,omitempty"`
}

// NearPulse powers the feed hero: the total number of public issues, how many are
// in the signed-in user's saved district, and a short label for that location.
func (h *IssueHandler) NearPulse(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteErrorCode(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "unauthorized")
		return
	}

	districtID := 0
	label := ""
	if profile, err := h.users.GetProfile(r.Context(), claims.UserID); err == nil {
		if profile.DistrictID != nil {
			districtID = *profile.DistrictID
		}
		label = nearPulseLabel(profile)
	}

	total, near, err := h.issues.NearCounts(r.Context(), districtID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load near pulse")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, nearPulseResponse{Total: total, NearCount: near, LocationLabel: label})
}

// nearPulseLabel builds a short "village, taluk"-style label from the first two
// non-empty of village/taluk/district, matching the clients' locationLabel logic.
func nearPulseLabel(p *store.UserProfile) string {
	var parts []string
	for _, n := range []string{p.VillageName, p.TalukName, p.DistrictName} {
		if strings.TrimSpace(n) != "" {
			parts = append(parts, n)
		}
	}
	if len(parts) > 2 {
		parts = parts[:2]
	}
	return strings.Join(parts, ", ")
}

// Leaderboard ranks constituencies/districts by reported issues + resolution rate.
func (h *IssueHandler) Leaderboard(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	scope := strings.TrimSpace(q.Get("scope"))
	if scope != "district" {
		scope = "ac"
	}
	minReports := 1
	if v, err := strconv.Atoi(q.Get("minReports")); err == nil && v > 0 {
		minReports = v
	}
	rows, err := h.issues.Leaderboard(r.Context(), scope, strings.TrimSpace(q.Get("sort")), minReports, 250)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load leaderboard")
		return
	}
	if rows == nil {
		rows = []store.LeaderboardRow{}
	}
	httputil.WriteJSON(w, http.StatusOK, rows)
}

// Points is the raw-marker map endpoint. It requires a viewport bbox (mirroring
// MapPoints) so a broad/absent filter cannot pull every public issue in one
// unbounded response — an amplification-shaped DoS surface. Without a bbox it
// returns an empty list rather than erroring, so existing callers degrade
// gracefully instead of breaking. The store also hard-caps rows at
// store.MaxMapPoints regardless.
//
//	GET /issues/points?bbox=minLng,minLat,maxLng,maxLat[&facets...]
func (h *IssueHandler) Points(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.IssueFilter{
		Status:         strings.TrimSpace(q.Get("status")),
		CategorySlug:   strings.TrimSpace(q.Get("category")),
		DepartmentSlug: strings.TrimSpace(q.Get("department")),
		Q:              strings.TrimSpace(q.Get("q")),
	}
	if sev := strings.TrimSpace(q.Get("severity")); validSeverity[sev] {
		f.Severity = sev
	}
	if v, err := strconv.Atoi(q.Get("districtId")); err == nil {
		f.DistrictID = v
	}
	if v, err := strconv.Atoi(q.Get("acId")); err == nil {
		f.AcID = v
	}
	if v, err := strconv.Atoi(q.Get("villageId")); err == nil {
		f.VillageID = v
	}
	if bbox := parseBBox(q.Get("bbox")); bbox != nil {
		f.HasBBox = true
		f.MinLng, f.MinLat, f.MaxLng, f.MaxLat = bbox[0], bbox[1], bbox[2], bbox[3]
	}

	// Always query points. Most web callers (landing, district-detail, issues-list)
	// request the whole map without a bbox; gating on HasBBox returned an empty map
	// for all of them. store.Points caps the result at MaxMapPoints regardless.
	items := []store.IssuePoint{}
	pts, err := h.issues.Points(r.Context(), f)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load issue points")
		return
	}
	if pts != nil {
		items = pts
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// mapPointsClusterThreshold is the point count above which a viewport is
// returned as server-side clusters instead of individual markers.
const mapPointsClusterThreshold = 400

// MapPoints is the viewport map endpoint: it bounds the result to a bbox and,
// when the viewport holds many issues, returns server-side clusters instead of
// every marker — keeping the payload small on the citizen map.
//
//	GET /issues/map-points?bbox=minLng,minLat,maxLng,maxLat&zoom=N[&facets...]
func (h *IssueHandler) MapPoints(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.IssueFilter{
		Status:         strings.TrimSpace(q.Get("status")),
		CategorySlug:   strings.TrimSpace(q.Get("category")),
		DepartmentSlug: strings.TrimSpace(q.Get("department")),
		Q:              strings.TrimSpace(q.Get("q")),
	}
	if sev := strings.TrimSpace(q.Get("severity")); validSeverity[sev] {
		f.Severity = sev
	}
	if v, err := strconv.Atoi(q.Get("districtId")); err == nil {
		f.DistrictID = v
	}
	if v, err := strconv.Atoi(q.Get("acId")); err == nil {
		f.AcID = v
	}
	if v, err := strconv.Atoi(q.Get("villageId")); err == nil {
		f.VillageID = v
	}
	if bbox := parseBBox(q.Get("bbox")); bbox != nil {
		f.HasBBox = true
		f.MinLng, f.MinLat, f.MaxLng, f.MaxLat = bbox[0], bbox[1], bbox[2], bbox[3]
	}

	count, err := h.issues.CountPoints(r.Context(), f)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load map points")
		return
	}

	resp := store.MapResponse{Points: []store.IssuePoint{}, Clusters: []store.MapCluster{}}
	// Cluster only when there are many points AND we have a viewport to size the
	// grid against; otherwise return individual markers.
	if count > mapPointsClusterThreshold && f.HasBBox {
		// ~32 cluster cells across the viewport width.
		gridDeg := (f.MaxLng - f.MinLng) / 32
		if gridDeg < 0.01 {
			gridDeg = 0.01
		}
		clusters, err := h.issues.ClusterPoints(r.Context(), f, gridDeg)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not cluster map points")
			return
		}
		resp.Clustered = true
		if clusters != nil {
			resp.Clusters = clusters
		}
	} else {
		points, err := h.issues.Points(r.Context(), f)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load map points")
			return
		}
		if points != nil {
			resp.Points = points
		}
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

// parseBBox parses "minLng,minLat,maxLng,maxLat" into [4]float64, normalizing
// swapped min/max. Returns nil when malformed.
func parseBBox(s string) []float64 {
	parts := strings.Split(strings.TrimSpace(s), ",")
	if len(parts) != 4 {
		return nil
	}
	out := make([]float64, 4)
	for i, p := range parts {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil {
			return nil
		}
		out[i] = v
	}
	if out[0] > out[2] {
		out[0], out[2] = out[2], out[0]
	}
	if out[1] > out[3] {
		out[1], out[3] = out[3], out[1]
	}
	return out
}

type createIssueRequest struct {
	Title               string         `json:"title"`
	Description         string         `json:"description"`
	Category            string         `json:"category"` // category slug
	DistrictID          int            `json:"districtId"`
	TalukID             int            `json:"talukId"`
	VillageID           int            `json:"villageId"`
	AcID                int            `json:"acId"`
	LocationText        string         `json:"locationText"`
	Latitude            float64        `json:"latitude"`
	Longitude           float64        `json:"longitude"`
	PhotoURL            string         `json:"photoUrl"`
	Severity            string         `json:"severity"`
	BribeAmountDemanded *float64       `json:"bribeAmountDemanded"`
	BribeAmountPaid     *float64       `json:"bribeAmountPaid"`
	BribePaymentMethod  string         `json:"bribePaymentMethod"`
	IsPublic            *bool          `json:"isPublic"`        // default public, sensitive categories default private (see resolveIsPublic/anonymousIsPublic)
	DepartmentSlug      string         `json:"departmentSlug"`  // optional manual routing override
	HospitalID          int            `json:"hospitalId"`      // optional facility this issue is about
	PoliceStationID     int            `json:"policeStationId"` // optional police station this issue is about
	WaterAssetID        int            `json:"waterAssetId"`    // optional waterbody this issue is about
	RoadAssetID         int            `json:"roadAssetId"`     // optional road asset (minor port) this issue is about
	MineralAssetID      int            `json:"mineralAssetId"`  // optional quarry/lease this issue is about (from a quarry page)
	Attributes          map[string]any `json:"attributes"`      // category-specific parameters
}

// portalSlugFromHost extracts a constituency-portal slug from a request host —
// the leftmost DNS label of a real subdomain, mirroring the web TenantService.
// Returns "" for the apex (domain.tld), infra hosts (www/media/staging/api/app),
// bare hosts, IPs and localhost — i.e. anything that isn't a seat subdomain.
func portalSlugFromHost(host string) string {
	host = strings.ToLower(strings.TrimSpace(host))
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h // strip :port
	}
	if host == "" || host == "localhost" || net.ParseIP(host) != nil {
		return ""
	}
	labels := strings.Split(host, ".")
	if len(labels) < 3 { // apex "nammatn.in" has no seat subdomain
		return ""
	}
	switch labels[0] {
	case "www", "media", "staging", "api", "app":
		return ""
	default:
		return labels[0]
	}
}

// enforcePortalLock applies server-side constituency-portal scoping to a report.
// When the request arrives on a live seat subdomain (e.g. perambur.nammatn.in),
// the issue is forced onto that seat's ac_id regardless of the client payload,
// and any pinned coordinates must fall inside the seat. This is the server-side
// backstop for the portal report UI's client-side boundary lock — it holds even
// against a crafted request that bypasses the browser. A no-op on the apex host
// (and when the constituency store isn't wired). Returns a client-facing message
// when the point is outside, for the caller to reply 400.
func (h *IssueHandler) enforcePortalLock(r *http.Request, in *store.CreateIssueInput) string {
	if h.constituencies == nil {
		return ""
	}
	slug := portalSlugFromHost(r.Host)
	if slug == "" {
		return ""
	}
	portal, err := h.constituencies.PortalBySlug(r.Context(), slug)
	if err != nil || portal == nil || !portal.Enabled {
		return "" // unknown/disabled subdomain → behave like the apex app
	}
	// Lock the seat server-side (the client sends this already; don't trust it).
	in.AcID = portal.ID
	if in.Latitude != 0 || in.Longitude != 0 {
		inside, err := h.constituencies.PointWithinAC(r.Context(), portal.ID, in.Latitude, in.Longitude)
		if err == nil && !inside {
			return "the pinned location is outside this constituency portal's area"
		}
	}
	return ""
}

// Create reports a new issue. The reporter is taken from the auth token; the
// category determines the responsible department (resolved in the store).
func (h *IssueHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "authentication required to report an issue")
		return
	}

	var req createIssueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Category = strings.TrimSpace(req.Category)
	req.PhotoURL = strings.TrimSpace(req.PhotoURL)
	req.BribePaymentMethod = strings.TrimSpace(req.BribePaymentMethod)
	if msg := validateCreateRequest(&req); msg != "" {
		httputil.WriteError(w, http.StatusBadRequest, msg)
		return
	}
	attrs, amsg := store.ValidateAttributes(req.Category, req.Attributes)
	if amsg != "" {
		httputil.WriteError(w, http.StatusBadRequest, amsg)
		return
	}

	in := store.CreateIssueInput{
		Title:               req.Title,
		Description:         strings.TrimSpace(req.Description),
		CategorySlug:        req.Category,
		DistrictID:          req.DistrictID,
		TalukID:             req.TalukID,
		VillageID:           req.VillageID,
		AcID:                req.AcID,
		LocationText:        strings.TrimSpace(req.LocationText),
		Latitude:            req.Latitude,
		Longitude:           req.Longitude,
		PhotoURL:            strings.TrimSpace(req.PhotoURL),
		ReporterID:          claims.UserID,
		ReporterName:        h.issues.UserDisplayName(r.Context(), claims.UserID),
		Severity:            req.Severity,
		BribeAmountDemanded: req.BribeAmountDemanded,
		BribeAmountPaid:     req.BribeAmountPaid,
		BribePaymentMethod:  strings.TrimSpace(req.BribePaymentMethod),
		IsPublic:            resolveIsPublic(req.Category, req.IsPublic),
		DepartmentSlug:      strings.TrimSpace(req.DepartmentSlug),
		HospitalID:          req.HospitalID,
		PoliceStationID:     req.PoliceStationID,
		WaterAssetID:        req.WaterAssetID,
		RoadAssetID:         req.RoadAssetID,
		MineralAssetID:      req.MineralAssetID,
		Attributes:          attrs,
		// Offline-outbox retries carry a stable Idempotency-Key so a re-sent
		// report returns the original issue instead of creating a duplicate.
		IdempotencyKey: strings.TrimSpace(r.Header.Get("Idempotency-Key")),
	}
	// Server-side constituency-portal scoping (host → seat), a backstop for the
	// portal report's client-side AC lock + boundary restriction.
	if msg := h.enforcePortalLock(r, &in); msg != "" {
		httputil.WriteError(w, http.StatusBadRequest, msg)
		return
	}
	id, err := h.issues.Create(r.Context(), in)
	if err != nil {
		if msg, bad := createErrorMessage(err); bad {
			httputil.WriteError(w, http.StatusBadRequest, msg)
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not create issue")
		return
	}

	detail, err := h.issues.Get(r.Context(), id, claims.UserID)
	if err != nil {
		httputil.WriteJSON(w, http.StatusCreated, map[string]any{"id": id})
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, detail)
}

// validPaymentMethod is the set of recognised bribe payment methods.
var validPaymentMethod = map[string]bool{
	"cash": true, "online": true, "cheque": true, "kind": true, "other": true,
}

// createErrorMessage maps Create's bad-input sentinels to a client message. The
// bool is true when the error is a 400 (client) rather than a 500 (server).
func createErrorMessage(err error) (string, bool) {
	var unknownCat store.ErrUnknownCategory
	if errors.As(err, &unknownCat) {
		return unknownCat.Error(), true
	}
	var unknownDept store.ErrUnknownDepartment
	if errors.As(err, &unknownDept) {
		return unknownDept.Error(), true
	}
	return "", false
}

// resolveIsPublic applies the reporter's explicit visibility choice; when the
// client sends none, reports are public — except sensitive categories (e.g.
// women-safety), which are confidential and default to private.
func resolveIsPublic(category string, choice *bool) bool {
	if choice != nil {
		return *choice
	}
	return !store.SensitiveCategory(category)
}

// anonymousIsPublic resolves visibility for an anonymous report: forced public
// for ordinary categories (there is no account to manage a hidden report), but
// sensitive categories stay private unless the reporter explicitly publishes.
func anonymousIsPublic(category string, choice *bool) bool {
	if store.SensitiveCategory(category) {
		return choice != nil && *choice
	}
	return true
}

// validateCreateRequest applies the shared validation rules for both Create and
// CreateAnonymous, returning an error message or "".
func validateCreateRequest(req *createIssueRequest) string {
	if req.Title == "" {
		return "title is required"
	}
	if req.Category == "" {
		return "category is required"
	}
	// The assembly constituency is mandatory so every issue is mappable — it is
	// auto-detected from GPS, or selected manually when no location is shared.
	if req.AcID == 0 {
		return "assembly constituency is required — use your location to auto-detect it, or select it manually"
	}
	if req.Severity != "" && !validSeverity[req.Severity] {
		return "severity must be one of low, medium, high, critical"
	}
	if len(req.Title) > 200 {
		return "title must be 200 characters or fewer"
	}
	if len(req.Description) > 5000 {
		return "description must be 5000 characters or fewer"
	}
	if req.Latitude < -90 || req.Latitude > 90 || req.Longitude < -180 || req.Longitude > 180 {
		return "coordinates are out of range"
	}
	if req.PhotoURL != "" && !strings.HasPrefix(req.PhotoURL, "http://") && !strings.HasPrefix(req.PhotoURL, "https://") {
		return "photo URL must be an http(s) link"
	}
	if req.BribePaymentMethod != "" && !validPaymentMethod[req.BribePaymentMethod] {
		return "payment method must be one of cash, online, cheque, kind, other"
	}
	if req.BribeAmountDemanded != nil && *req.BribeAmountDemanded < 0 {
		return "bribe amount demanded must be non-negative"
	}
	if req.BribeAmountPaid != nil && *req.BribeAmountPaid < 0 {
		return "bribe amount paid must be non-negative"
	}
	return ""
}

// CreateAnonymous reports a new issue without authentication. The reporter is
// recorded as "Anonymous Citizen" with no user account link. Rate-limited by IP
// in the router; no additional auth check here.
func (h *IssueHandler) CreateAnonymous(w http.ResponseWriter, r *http.Request) {
	var req createIssueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Category = strings.TrimSpace(req.Category)
	req.PhotoURL = strings.TrimSpace(req.PhotoURL)
	req.BribePaymentMethod = strings.TrimSpace(req.BribePaymentMethod)
	if msg := validateCreateRequest(&req); msg != "" {
		httputil.WriteError(w, http.StatusBadRequest, msg)
		return
	}
	attrs, amsg := store.ValidateAttributes(req.Category, req.Attributes)
	if amsg != "" {
		httputil.WriteError(w, http.StatusBadRequest, amsg)
		return
	}

	in := store.CreateIssueInput{
		Title:               req.Title,
		Description:         strings.TrimSpace(req.Description),
		CategorySlug:        req.Category,
		DistrictID:          req.DistrictID,
		TalukID:             req.TalukID,
		VillageID:           req.VillageID,
		AcID:                req.AcID,
		LocationText:        strings.TrimSpace(req.LocationText),
		Latitude:            req.Latitude,
		Longitude:           req.Longitude,
		PhotoURL:            req.PhotoURL,
		ReporterID:          "",
		ReporterName:        "Anonymous Citizen",
		Severity:            req.Severity,
		BribeAmountDemanded: req.BribeAmountDemanded,
		BribeAmountPaid:     req.BribeAmountPaid,
		BribePaymentMethod:  req.BribePaymentMethod,
		IsPublic:            anonymousIsPublic(req.Category, req.IsPublic),
		DepartmentSlug:      strings.TrimSpace(req.DepartmentSlug),
		HospitalID:          req.HospitalID,
		PoliceStationID:     req.PoliceStationID,
		WaterAssetID:        req.WaterAssetID,
		RoadAssetID:         req.RoadAssetID,
		MineralAssetID:      req.MineralAssetID,
		Attributes:          attrs,
	}
	// Same server-side portal scoping as the authenticated path.
	if msg := h.enforcePortalLock(r, &in); msg != "" {
		httputil.WriteError(w, http.StatusBadRequest, msg)
		return
	}
	id, err := h.issues.Create(r.Context(), in)
	if err != nil {
		if msg, bad := createErrorMessage(err); bad {
			httputil.WriteError(w, http.StatusBadRequest, msg)
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not create issue")
		return
	}

	detail, err := h.issues.Get(r.Context(), id, "")
	if err != nil {
		httputil.WriteJSON(w, http.StatusCreated, map[string]any{"id": id})
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, detail)
}

type voteRequest struct {
	Gate  string `json:"gate"`  // report | fix
	Value string `json:"value"` // confirm | dispute
}

type markFixedRequest struct {
	Note     string `json:"note"`
	PhotoURL string `json:"photoUrl"`
}

// Vote records the citizen's confirm/dispute on the report or fix gate.
func (h *IssueHandler) Vote(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "authentication required to verify an issue")
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid issue id")
		return
	}
	// A hidden issue is votable only by its reporter (who is then blocked by the
	// reporter-cannot-vote rule) and admins; everyone else gets a 404 so the vote
	// never mutates tallies on — or leaks the detail of — an issue they can't see.
	if !issueVisibleOr404(w, r, h.issues, id) {
		return
	}
	var req voteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Gate, req.Value = strings.TrimSpace(req.Gate), strings.TrimSpace(req.Value)
	if req.Gate != "report" && req.Gate != "fix" {
		httputil.WriteError(w, http.StatusBadRequest, "gate must be 'report' or 'fix'")
		return
	}
	if req.Value != "confirm" && req.Value != "dispute" {
		httputil.WriteError(w, http.StatusBadRequest, "value must be 'confirm' or 'dispute'")
		return
	}
	detail, err := h.issues.Vote(r.Context(), id, claims.UserID, req.Gate, req.Value)
	if err != nil {
		h.writeVoteError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

// RetractVote removes the citizen's vote on a gate (?gate=report|fix).
func (h *IssueHandler) RetractVote(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid issue id")
		return
	}
	// Retract returns the full issue detail, so apply the read-path visibility gate:
	// a hidden issue 404s for anyone but its reporter and admins.
	if !issueVisibleOr404(w, r, h.issues, id) {
		return
	}
	gate := strings.TrimSpace(r.URL.Query().Get("gate"))
	if gate != "report" && gate != "fix" {
		httputil.WriteError(w, http.StatusBadRequest, "gate must be 'report' or 'fix'")
		return
	}
	detail, err := h.issues.RetractVote(r.Context(), id, claims.UserID, gate)
	if err != nil {
		h.writeVoteError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

// MarkFixed lets the reporter declare their own issue resolved, opening the fix gate.
func (h *IssueHandler) MarkFixed(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid issue id")
		return
	}
	var req markFixedRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.PhotoURL = strings.TrimSpace(req.PhotoURL)
	if req.PhotoURL != "" && !strings.HasPrefix(req.PhotoURL, "http://") && !strings.HasPrefix(req.PhotoURL, "https://") {
		httputil.WriteError(w, http.StatusBadRequest, "photo URL must be an http(s) link")
		return
	}
	if len(req.Note) > 2000 {
		httputil.WriteError(w, http.StatusBadRequest, "note must be 2000 characters or fewer")
		return
	}
	detail, err := h.issues.MarkFixed(r.Context(), id, claims.UserID, strings.TrimSpace(req.Note), req.PhotoURL)
	if err != nil {
		h.writeVoteError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

// claimsHaveRole reports whether the request's auth claims include a role.
func claimsHaveRole(r *http.Request, role string) bool {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		return false
	}
	for _, x := range claims.Roles {
		if x == role {
			return true
		}
	}
	return false
}

// issueVisibleOr404 enforces the GET /issues/{id} visibility rule on any endpoint
// that touches a single issue (reads and writes alike): a hidden issue
// (is_public = FALSE) is reachable only by its reporter and admins. It writes a 404
// and returns false when the caller may not see the issue — and a nonexistent id is
// a 404 too — so a hidden id is indistinguishable from a missing one (never a 403,
// which would confirm the id exists and reopen sequential-id enumeration). Callers
// return immediately when it returns false.
func issueVisibleOr404(w http.ResponseWriter, r *http.Request, issues *store.IssueStore, id int) bool {
	viewerID := ""
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok {
		viewerID = claims.UserID
	}
	visible, err := issues.CanView(r.Context(), id, viewerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteErrorCode(w, http.StatusNotFound, httputil.CodeNotFound, "issue not found")
		} else {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load issue")
		}
		return false
	}
	if !visible && !claimsHaveRole(r, "admin") {
		httputil.WriteErrorCode(w, http.StatusNotFound, httputil.CodeNotFound, "issue not found")
		return false
	}
	return true
}

type setVisibilityRequest struct {
	IsPublic bool `json:"isPublic"`
}

// SetVisibility lets the reporter hide their issue from public view, or re-publish it.
func (h *IssueHandler) SetVisibility(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid issue id")
		return
	}
	var req setVisibilityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	detail, err := h.issues.SetVisibility(r.Context(), id, claims.UserID, req.IsPublic)
	if err != nil {
		h.writeVoteError(w, err) // ErrNotReporter → 403, ErrIssueNotFound → 404
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

type reassignRequest struct {
	DepartmentSlug string `json:"departmentSlug"`
}

// Reassign changes an issue's responsible department. Permitted for the reporter or
// an admin; the change is logged transparently on the issue thread.
func (h *IssueHandler) Reassign(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid issue id")
		return
	}
	var req reassignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	detail, err := h.issues.Reassign(r.Context(), id, strings.TrimSpace(req.DepartmentSlug), claims.UserID,
		claimsHaveRole(r, "admin"), h.reassignAuthCheckers(r, claims))
	if err != nil {
		h.writeVoteError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

// reassignAuthCheckers builds the scope-check closures Reassign uses to decide
// whether an in-scope department official, police officer, or health-tier actor
// (none of whom are the reporter or an admin) may reroute an issue. Each
// closure captures claims.UserID itself. Police assignments are loaded eagerly
// here (once per request) only when the caller actually holds the police role,
// to avoid a needless query otherwise.
func (h *IssueHandler) reassignAuthCheckers(r *http.Request, claims *auth.Claims) store.ReassignAuthCheckers {
	checkers := store.ReassignAuthCheckers{}
	if h.officials != nil {
		checkers.OfficialCanAct = func(ctx context.Context, issueID int) (bool, error) {
			_, ok, err := h.officials.CanActOnIssue(ctx, claims.UserID, issueID)
			return ok, err
		}
	}
	if h.policeAssignments != nil && claimsHaveRole(r, "police") {
		if assignments, err := h.policeAssignments.ListForUser(r.Context(), claims.UserID); err == nil {
			checkers.PoliceAssignments = assignments
		}
	}
	if h.hospitals != nil {
		checkers.HealthCanAct = func(ctx context.Context, issueID int) (bool, error) {
			_, allowed, _, err := h.hospitals.resolveHealthActionScope(ctx, claims, issueID)
			return allowed, err
		}
	}
	return checkers
}

// Delete permanently removes an issue. Admin-only — the route is guarded by
// RequireRoles("admin") in the router; no additional ownership check is needed.
func (h *IssueHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid issue id")
		return
	}
	if err := h.issues.Delete(r.Context(), id); err != nil {
		if errors.Is(err, store.ErrIssueNotFound) {
			httputil.WriteErrorCode(w, http.StatusNotFound, httputil.CodeNotFound, "issue not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not delete issue")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})
}

// ListUpdates returns all updates for a given issue, newest first.
func (h *IssueHandler) ListUpdates(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid issue id")
		return
	}
	// Same rule as GET /issues/{id}: a hidden issue's thread is visible only to
	// its reporter (and admins) — 404 so hidden ids look absent, not protected.
	if !issueVisibleOr404(w, r, h.issues, id) {
		return
	}
	items, err := h.issues.ListUpdates(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load updates")
		return
	}
	if items == nil {
		items = []store.IssueUpdate{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

type addUpdateRequest struct {
	Body       string `json:"body"`
	PhotoURL   string `json:"photoUrl"`
	UpdateType string `json:"updateType"` // "note" | "fix_evidence"
}

// AddUpdate lets an authenticated citizen post a note or fix-evidence on an issue.
func (h *IssueHandler) AddUpdate(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "authentication required to add an update")
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid issue id")
		return
	}
	// Posting to a hidden issue's thread would leak its existence and spam the
	// reporter/followers with notifications: only the reporter and admins may post
	// to a hidden thread; everyone else gets a 404.
	if !issueVisibleOr404(w, r, h.issues, id) {
		return
	}
	var req addUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Body = strings.TrimSpace(req.Body)
	req.PhotoURL = strings.TrimSpace(req.PhotoURL)
	if req.Body == "" && req.PhotoURL == "" {
		httputil.WriteError(w, http.StatusBadRequest, "write something or add a photo")
		return
	}
	if len(req.Body) > 5000 {
		httputil.WriteError(w, http.StatusBadRequest, "body must be 5000 characters or fewer")
		return
	}
	if req.PhotoURL != "" && !strings.HasPrefix(req.PhotoURL, "http://") && !strings.HasPrefix(req.PhotoURL, "https://") {
		httputil.WriteError(w, http.StatusBadRequest, "photo URL must be an http(s) link")
		return
	}
	if req.UpdateType != "" && req.UpdateType != "note" && req.UpdateType != "fix_evidence" {
		httputil.WriteError(w, http.StatusBadRequest, "updateType must be 'note' or 'fix_evidence'")
		return
	}
	update, err := h.issues.AddUpdate(r.Context(), store.AddUpdateInput{
		IssueID:    id,
		UserID:     claims.UserID,
		Body:       req.Body,
		PhotoURL:   req.PhotoURL,
		UpdateType: req.UpdateType,
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not add update")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, update)
}

// writeVoteError maps store sentinels to HTTP status codes.
func (h *IssueHandler) writeVoteError(w http.ResponseWriter, err error) {
	var unknownDept store.ErrUnknownDepartment
	switch {
	case errors.Is(err, store.ErrIssueNotFound):
		httputil.WriteErrorCode(w, http.StatusNotFound, httputil.CodeNotFound, "issue not found")
	case errors.Is(err, store.ErrReporterCannotVote), errors.Is(err, store.ErrNotReporter), errors.Is(err, store.ErrCannotReassign):
		httputil.WriteErrorCode(w, http.StatusForbidden, httputil.CodeForbidden, err.Error())
	case errors.Is(err, store.ErrVisibilityLocked):
		httputil.WriteError(w, http.StatusConflict, err.Error())
	case errors.Is(err, store.ErrVotingDisabled):
		httputil.WriteErrorCode(w, http.StatusConflict, httputil.CodeVotingDisabled, err.Error())
	case errors.Is(err, store.ErrFixNotStarted):
		httputil.WriteError(w, http.StatusConflict, err.Error())
	case errors.As(err, &unknownDept):
		httputil.WriteError(w, http.StatusBadRequest, unknownDept.Error())
	default:
		httputil.WriteError(w, http.StatusInternalServerError, "could not record your action")
	}
}

// ── NammaTN (platform) moderation of a single issue ──────────────────────────

type adminVisibilityRequest struct {
	IsPublic *bool `json:"isPublic"`
}

// AdminSetVisibility (admin) hides an issue from public view and locks it so the
// reporter cannot re-publish it, or makes it public again and clears the lock.
func (h *IssueHandler) AdminSetVisibility(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid issue id")
		return
	}
	var req adminVisibilityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.IsPublic == nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "isPublic is required")
		return
	}
	claims, _ := auth.ClaimsFromContext(r.Context())
	viewer := ""
	if claims != nil {
		viewer = claims.UserID
	}
	if err := h.issues.AdminSetVisibility(r.Context(), id, *req.IsPublic, viewer); err != nil {
		h.writeVoteError(w, err)
		return
	}
	detail, err := h.issues.Get(r.Context(), id, viewer)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load issue")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

type platformReplyRequest struct {
	Body string `json:"body"`
}

// PlatformReply (admin) posts a reply badged and named "NammaTN" for questions
// about the site. It also works on hidden issues and notifies the reporter
// and followers.
func (h *IssueHandler) PlatformReply(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid issue id")
		return
	}
	var req platformReplyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	body := strings.TrimSpace(req.Body)
	if body == "" || len([]rune(body)) > 5000 {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "reply must be 1–5000 characters")
		return
	}
	u, err := h.issues.AddPlatformReply(r.Context(), id, claims.UserID, body)
	if err != nil {
		h.writeVoteError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, u)
}

// ── Admin category management ─────────────────────────────────────────────────

// AdminListCategories returns all categories (active + inactive) for admin management.
func (h *IssueHandler) AdminListCategories(w http.ResponseWriter, r *http.Request) {
	items, err := h.issues.AdminListCategories(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load categories")
		return
	}
	if items == nil {
		items = []store.IssueCategory{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// AdminCreateCategory creates a new issue category.
func (h *IssueHandler) AdminCreateCategory(w http.ResponseWriter, r *http.Request) {
	var in store.AdminCategoryInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	cat, err := h.issues.AdminCreateCategory(r.Context(), in)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, cat)
}

// AdminUpdateCategory updates an existing category by id.
func (h *IssueHandler) AdminUpdateCategory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid category id")
		return
	}
	var in store.AdminCategoryInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	cat, err := h.issues.AdminUpdateCategory(r.Context(), id, in)
	if err != nil {
		if err.Error() == "category not found" {
			httputil.WriteError(w, http.StatusNotFound, "category not found")
		} else {
			httputil.WriteError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	httputil.WriteJSON(w, http.StatusOK, cat)
}
