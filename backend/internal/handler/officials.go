package handler

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// OfficialHandler serves the government-personnel workspace: admin assignment
// management, an official's scoped issue queue, and official (badged) replies.
// Officials comment only via Reply — BulkStatus is the one place this handler
// changes issue status, and it does so through ServiceHandler's shared workflow.
type OfficialHandler struct {
	officials   *store.OfficialStore
	issues      *store.IssueStore
	departments *store.DepartmentStore
	// service is wired via SetServiceHandler once ServiceHandler exists (it's
	// constructed just after OfficialHandler in main.go), giving BulkStatus the
	// same SetStatus + notification path as the single-issue service-status route.
	service *ServiceHandler
}

func NewOfficialHandler(officials *store.OfficialStore, issues *store.IssueStore, departments *store.DepartmentStore) *OfficialHandler {
	return &OfficialHandler{officials: officials, issues: issues, departments: departments}
}

// SetServiceHandler wires the Right-to-Service handler BulkStatus needs. Called
// once from main.go after ServiceHandler is constructed.
func (h *OfficialHandler) SetServiceHandler(service *ServiceHandler) {
	h.service = service
}

// ── Admin: manage assignments ────────────────────────────────────────────────

type promoteOfficialRequest struct {
	UserID         string `json:"userId"`
	DepartmentSlug string `json:"departmentSlug"`
	OfficeID       int    `json:"officeId"`
	DistrictID     int    `json:"districtId"`
	// Optional local-body scope: a ULB — or one of its kind='ward' sub-units —
	// this official is responsible for (the ward jurisdiction layer).
	LocalBodyID  int    `json:"localBodyId"`
	DisplayLabel string `json:"displayLabel"`
	RoleLevel    string `json:"roleLevel"` // lead | staff
}

// Promote grants a user the official role scoped to a department/office/district.
func (h *OfficialHandler) Promote(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.ClaimsFromContext(r.Context())
	var req promoteOfficialRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.UserID = strings.TrimSpace(req.UserID)
	if req.UserID == "" {
		httputil.WriteError(w, http.StatusBadRequest, "userId is required")
		return
	}
	if strings.TrimSpace(req.DepartmentSlug) == "" && req.OfficeID <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "a department or office is required")
		return
	}
	in := store.AssignOfficialInput{
		UserID:         req.UserID,
		DepartmentSlug: strings.TrimSpace(req.DepartmentSlug),
		OfficeID:       req.OfficeID,
		DistrictID:     req.DistrictID,
		LocalBodyID:    req.LocalBodyID,
		DisplayLabel:   strings.TrimSpace(req.DisplayLabel),
		RoleLevel:      strings.TrimSpace(req.RoleLevel),
	}
	if actor != nil {
		in.CreatedBy = actor.UserID
	}
	a, err := h.officials.Assign(r.Context(), in)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrAssignmentTarget):
			httputil.WriteError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, store.ErrAssignmentExists):
			httputil.WriteError(w, http.StatusConflict, err.Error())
		case errors.Is(err, store.ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, "user or office not found")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "could not assign official")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, a)
}

// ListAll returns every active official assignment (admin roster).
func (h *OfficialHandler) ListAll(w http.ResponseWriter, r *http.Request) {
	items, err := h.officials.ListAll(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load officials")
		return
	}
	if items == nil {
		items = []store.OfficialAssignment{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// ListForUser returns one user's active assignments (admin detail).
func (h *OfficialHandler) ListForUser(w http.ResponseWriter, r *http.Request) {
	userID := strings.TrimSpace(chi.URLParam(r, "userId"))
	if userID == "" {
		httputil.WriteError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	items, err := h.officials.ListForUser(r.Context(), userID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load assignments")
		return
	}
	if items == nil {
		items = []store.OfficialAssignment{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// Revoke deactivates an assignment.
func (h *OfficialHandler) Revoke(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "assignmentId"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid assignment id")
		return
	}
	if err := h.officials.Revoke(r.Context(), id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "assignment not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not revoke assignment")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"revoked": true, "id": id})
}

// ── Official: workspace ──────────────────────────────────────────────────────

// actingScope resolves the SQL scope predicate ($1-numbered) + its bind args for
// this /official/* request. A caller with the "official" role always gets their
// exact officialScopeSubquery(userID) predicate, byte-for-byte unchanged — a
// ?department= query param is ignored for them, their own assignments always
// win. A pure admin (no "official" role — the /official/* group also admits
// "admin" so the Department Portal is reachable without a real assignment) may
// act as a statewide department lead via ?department=<slug>. Fail-closed by
// design: an absent or unknown slug resolves to "FALSE", never every
// department's issues — an admin must opt into exactly one department at a time.
func (h *OfficialHandler) actingScope(r *http.Request, claims *auth.Claims) (string, []any) {
	if hasRole(claims.Roles, "official") {
		sql, _ := store.OfficialScopeWhere("i", 1)
		return sql, []any{claims.UserID}
	}
	dept, ok := h.actingDepartment(r)
	if !ok {
		return "FALSE", nil
	}
	return store.DepartmentScopeWhere("i", 1), []any{dept.ID}
}

// actingDepartment resolves and validates a pure admin's ?department=<slug>
// request param against the departments catalog. ok is false when the param is
// absent or doesn't match a real department — callers must treat that as "no
// scope", never "every department".
func (h *OfficialHandler) actingDepartment(r *http.Request) (*store.Department, bool) {
	slug := strings.TrimSpace(r.URL.Query().Get("department"))
	if slug == "" || h.departments == nil {
		return nil, false
	}
	dept, err := h.departments.GetCatalog(r.Context(), slug)
	if err != nil {
		return nil, false
	}
	return dept, true
}

// Me returns the signed-in official's own assignment scope. For a pure admin
// (no "official" role), it instead synthesizes a single statewide "acting as"
// assignment for a valid ?department=<slug> — or an empty list without one — so
// the Department Portal frontend always has an assignment shape to render.
func (h *OfficialHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	if !hasRole(claims.Roles, "official") {
		items := []store.OfficialAssignment{}
		if dept, ok := h.actingDepartment(r); ok {
			items = append(items, store.OfficialAssignment{
				DepartmentSlug: dept.ID,
				DepartmentName: dept.Name,
				DisplayLabel:   dept.Name + " (acting)",
				RoleLevel:      "lead",
				Synthetic:      true,
			})
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"assignments": items})
		return
	}
	items, err := h.officials.ListForUser(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load your assignments")
		return
	}
	if items == nil {
		items = []store.OfficialAssignment{}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"assignments": items})
}

// Queue returns the issues in the official's department/jurisdiction scope. With
// ?format=csv it streams the same scope + filters as an operational CSV export
// instead (uncapped at the API's small page size, up to a 10,000-row hard cap).
func (h *OfficialHandler) Queue(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	scopeSQL, scopeArgs := h.actingScope(r, claims)
	q := r.URL.Query()
	f := store.IssueFilter{
		Status:       strings.TrimSpace(q.Get("status")),
		CategorySlug: strings.TrimSpace(q.Get("category")),
		Sort:         strings.TrimSpace(q.Get("sort")),
		SLAState:     strings.TrimSpace(q.Get("slaState")),
	}
	if v, err := strconv.Atoi(q.Get("districtId")); err == nil {
		f.DistrictID = v
	}

	if strings.TrimSpace(q.Get("format")) == "csv" {
		items, err := h.issues.PortalQueueExport(r.Context(), scopeSQL, scopeArgs, f)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not export your queue")
			return
		}
		writeOfficialQueueCSV(w, items)
		return
	}

	limit, offset := paginationParams(r)
	f.Limit, f.Offset = limit, offset
	items, err := h.issues.PortalQueue(r.Context(), scopeSQL, scopeArgs, f)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load your queue")
		return
	}
	if items == nil {
		items = []store.Issue{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// writeOfficialQueueCSV streams the official's scoped queue as CSV, operational
// columns only. Reporter identity, description, bribe fields, and free-form
// attributes are never included — this is an operational export, not a data leak
// of anything the public queue already anonymises (see hideReporter).
func writeOfficialQueueCSV(w http.ResponseWriter, items []store.Issue) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\"nammatn-official-queue.csv\"")
	// Scoped, authenticated data — never cache or let a shared/browser cache retain it.
	w.Header().Set("Cache-Control", "no-store")
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{
		"id", "title", "category", "department_slug", "department_name",
		"district", "taluk", "status", "severity", "created_at", "is_public",
	})
	for _, i := range items {
		_ = cw.Write([]string{
			strconv.Itoa(i.ID), i.Title, i.CategoryName, i.DepartmentSlug, i.DepartmentName,
			i.DistrictName, i.TalukName, i.DisplayStatus, i.Severity,
			i.CreatedAt.Format("2006-01-02T15:04:05Z07:00"), strconv.FormatBool(i.IsPublic),
		})
	}
	cw.Flush()
}

// Summary returns status counts scoped to the official's assignments.
func (h *OfficialHandler) Summary(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	scopeSQL, scopeArgs := h.actingScope(r, claims)
	summary, err := h.issues.PortalSummary(r.Context(), scopeSQL, scopeArgs)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load summary")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, summary)
}

// Insights returns the rich, department-scoped analytics payload for the
// signed-in official's assignment scope (see IssueStore.OfficialInsights).
func (h *OfficialHandler) Insights(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	scopeSQL, scopeArgs := h.actingScope(r, claims)
	// The statewide/district-name scope summary inside PortalInsights is official-
	// assignment specific, so it's only requested for a real official — an admin
	// "acting as" a department has no official_assignments row to summarize.
	userID := ""
	if hasRole(claims.Roles, "official") {
		userID = claims.UserID
	}
	data, err := h.issues.PortalInsights(r.Context(), scopeSQL, scopeArgs, userID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load insights")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, data)
}

// Points returns map markers for the issues in the official's department/
// jurisdiction scope — same JSON shape as the public GET /issues/points, but
// scoped to the official's assignments (confidential issues included).
func (h *OfficialHandler) Points(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	scopeSQL, scopeArgs := h.actingScope(r, claims)
	q := r.URL.Query()
	f := store.IssueFilter{
		Status:       strings.TrimSpace(q.Get("status")),
		CategorySlug: strings.TrimSpace(q.Get("category")),
	}
	if v, err := strconv.Atoi(q.Get("districtId")); err == nil {
		f.DistrictID = v
	}
	items, err := h.issues.PortalPoints(r.Context(), scopeSQL, scopeArgs, f)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load issue points")
		return
	}
	if items == nil {
		items = []store.IssuePoint{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// hotspotCellKmDefault / min / max clamp ?cellKm to a sane grid size for the
// hotspot density map.
const (
	hotspotCellKmDefault = 1.0
	hotspotCellKmMin     = 0.25
	hotspotCellKmMax     = 10.0
)

// Hotspots returns a grid of occupied cells (density + SLA aggregates) over the
// official's scoped, genuinely-geotagged issues — GET /official/insights/hotspots?cellKm=1.
func (h *OfficialHandler) Hotspots(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	scopeSQL, scopeArgs := h.actingScope(r, claims)
	cellKm := hotspotCellKmDefault
	if v, err := strconv.ParseFloat(strings.TrimSpace(r.URL.Query().Get("cellKm")), 64); err == nil {
		cellKm = v
	}
	if cellKm < hotspotCellKmMin {
		cellKm = hotspotCellKmMin
	} else if cellKm > hotspotCellKmMax {
		cellKm = hotspotCellKmMax
	}
	gridDeg := cellKm / 111.0
	cells, err := h.issues.PortalHotspots(r.Context(), scopeSQL, scopeArgs, gridDeg)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load hotspots")
		return
	}
	if cells == nil {
		cells = []store.HotspotCell{}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"cells": cells})
}

// Geo returns the official's scoped issues aggregated by administrative unit
// (currently: district) — GET /official/insights/geo?level=district.
func (h *OfficialHandler) Geo(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	scopeSQL, scopeArgs := h.actingScope(r, claims)
	level, units, err := h.issues.PortalGeoStats(r.Context(), scopeSQL, scopeArgs, strings.TrimSpace(r.URL.Query().Get("level")))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load geo stats")
		return
	}
	if units == nil {
		units = []store.GeoUnit{}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"level": level, "units": units})
}

type officialReplyRequest struct {
	Body     string `json:"body"`
	PhotoURL string `json:"photoUrl"`
}

// Reply posts a badged government reply to an issue in the official's scope.
// Comment-only: this never changes issue status.
func (h *OfficialHandler) Reply(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	id, ok := issueIDParam(r)
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "invalid issue id")
		return
	}
	// Scope check: the official must be assigned to this issue's department/district.
	assignment, allowed, err := h.officials.CanActOnIssue(r.Context(), claims.UserID, id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not verify your scope")
		return
	}
	if !allowed {
		httputil.WriteError(w, http.StatusForbidden, "you are not assigned to this issue's department or jurisdiction")
		return
	}
	var req officialReplyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Body = strings.TrimSpace(req.Body)
	if req.Body == "" {
		httputil.WriteError(w, http.StatusBadRequest, "reply body is required")
		return
	}
	if len(req.Body) > 5000 {
		httputil.WriteError(w, http.StatusBadRequest, "reply must be 5000 characters or fewer")
		return
	}
	req.PhotoURL = strings.TrimSpace(req.PhotoURL)
	if req.PhotoURL != "" && !strings.HasPrefix(req.PhotoURL, "http://") && !strings.HasPrefix(req.PhotoURL, "https://") {
		httputil.WriteError(w, http.StatusBadRequest, "photo URL must be an http(s) link")
		return
	}
	update, err := h.issues.AddOfficialReply(r.Context(), id, claims.UserID, req.Body, req.PhotoURL,
		assignment.DisplayLabel, assignment.DepartmentName, assignment.ID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not post reply")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, update)
}

// maxBulkStatusIDs caps a single bulk-status request so one call can't hammer the
// SetStatus loop (and the notification fan-out it triggers) with an unbounded batch.
const maxBulkStatusIDs = 50

type bulkStatusRequest struct {
	IDs    []int  `json:"ids"`
	Status string `json:"status"`
	Note   string `json:"note"`
}

type bulkStatusSkip struct {
	ID     int    `json:"id"`
	Reason string `json:"reason"`
}

// BulkStatus transitions many issues to the same service status in one call —
// e.g. an official clearing a backlog of streetlight repairs to "resolved" in one
// action instead of one-by-one. Only ids within the official's scope (department +
// optional district, see officialScopeSubquery) are actioned; the rest come back
// as skipped with a reason, same as a per-id SetStatus call would reject them.
// Notifications match the single-issue POST /issues/{id}/service-status path
// exactly (see ServiceHandler.emitStatusNotifications).
func (h *OfficialHandler) BulkStatus(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	if h.service == nil {
		httputil.WriteError(w, http.StatusInternalServerError, "bulk status is not available")
		return
	}
	var req bulkStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if len(req.IDs) == 0 {
		httputil.WriteError(w, http.StatusBadRequest, "ids is required")
		return
	}
	if len(req.IDs) > maxBulkStatusIDs {
		httputil.WriteError(w, http.StatusBadRequest, fmt.Sprintf("at most %d ids per request", maxBulkStatusIDs))
		return
	}
	status := strings.TrimSpace(req.Status)
	note := strings.TrimSpace(req.Note)

	allowed, err := h.issues.OfficialInScopeIDs(r.Context(), claims.UserID, req.IDs)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not verify your scope")
		return
	}

	updated := []int{}
	skipped := []bulkStatusSkip{}
	for _, id := range req.IDs {
		if !allowed[id] {
			skipped = append(skipped, bulkStatusSkip{ID: id, Reason: "out of scope"})
			continue
		}
		if _, err := h.service.SetStatusAndNotify(r.Context(), id, status, note, claims.UserID, "department"); err != nil {
			skipped = append(skipped, bulkStatusSkip{ID: id, Reason: err.Error()})
			continue
		}
		updated = append(updated, id)
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"updated": updated, "skipped": skipped})
}

// Nearby returns up to 5 open issues near the given issue — same category,
// within 200m, excluding resolved/verified ones — scoped to the official's
// jurisdiction (see IssueStore.OfficialNearbyIssues) instead of the public
// visibility gate SimilarIssues uses, so it surfaces confidential in-scope
// duplicates (e.g. two women-safety reports of the same incident) too.
func (h *OfficialHandler) Nearby(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	id, ok := issueIDParam(r)
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "invalid issue id")
		return
	}
	// Scope check: the official must be assigned to the anchor issue's department/district.
	if _, allowed, err := h.officials.CanActOnIssue(r.Context(), claims.UserID, id); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not verify your scope")
		return
	} else if !allowed {
		httputil.WriteError(w, http.StatusForbidden, "you are not assigned to this issue's department or jurisdiction")
		return
	}
	items, err := h.issues.OfficialNearbyIssues(r.Context(), claims.UserID, id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load nearby issues")
		return
	}
	if items == nil {
		items = []store.Issue{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}
