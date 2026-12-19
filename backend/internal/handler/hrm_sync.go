package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"nammatn/backend/internal/hrmsync"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// HRMSyncHandler runs the admin-triggered refresh sync for AIS-officer
// postings and departmental staff-strength (docs/nrd-hrm-departmental-portals.md
// §3.2, part C). The committed seeds (hrmdata/ais_officers.json — 204 real
// IAS postings; hrmdata/staff_strength.json — 7 real Forest rows) cover what
// was reachable while building this feature; IPS/IFS current postings and
// every other department's staff-strength page are on hosts reachable only
// from the deployed server (not this dev/CI sandbox), so refreshing them is
// an explicit admin action rather than a boot-time seed. Every write goes
// through the same store paths the boot seed uses (AISOfficerStore.SeedOfficers,
// DepartmentCadreStrengthStore.SeedFromStaffStrength) — a sync never invents
// data, only ingests what it actually fetched and parsed (§7).
type HRMSyncHandler struct {
	officers *store.AISOfficerStore
	cadre    *store.DepartmentCadreStrengthStore
}

func NewHRMSyncHandler(officers *store.AISOfficerStore, cadre *store.DepartmentCadreStrengthStore) *HRMSyncHandler {
	return &HRMSyncHandler{officers: officers, cadre: cadre}
}

// defaultPostingsURLs are the known current-postings pages for each AIS
// service. IFS has no known public current-postings URL yet, so it has no
// default — pass one explicitly in the request body ({"urls":{"ifs":"..."}})
// once a source is identified.
var defaultPostingsURLs = map[string]string{
	"ias": "https://tnsectdemo.tn.gov.in/ias/currentpostings.php",
	"ips": "https://www.esr.tn.gov.in/tnpolice/currentpostings.php",
}

var serviceForSourceKey = map[string]string{"ias": "IAS", "ips": "IPS", "ifs": "IFS"}

// sourceKeyOrder is fixed so the response's "sources" list is stable.
var sourceKeyOrder = []string{"ias", "ips", "ifs"}

type syncAISOfficersRequest struct {
	// URLs overrides/extends defaultPostingsURLs, keyed by "ias"/"ips"/"ifs".
	// An explicit empty string opts that service out of this sync run.
	URLs map[string]string `json:"urls"`
}

type syncAISOfficersSourceResult struct {
	Service string `json:"service"`
	URL     string `json:"url"`
	Parsed  int    `json:"parsed"`
	Written int    `json:"written"`
	Error   string `json:"error,omitempty"`
}

// SyncAISOfficers fetches each configured (or defaulted) current-postings
// source, parses it, resolves each posting's department, and upserts the
// officers into the roster (department_slug included). A single unreachable
// or unparseable source reports its own error in the response and does NOT
// fail the other sources' sync — admin-only (route-gated).
func (h *HRMSyncHandler) SyncAISOfficers(w http.ResponseWriter, r *http.Request) {
	var req syncAISOfficersRequest
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req) // body is optional; a malformed/absent body just means "use the defaults"
	}

	urls := make(map[string]string, len(defaultPostingsURLs))
	for k, v := range defaultPostingsURLs {
		urls[k] = v
	}
	for k, v := range req.URLs {
		if v == "" {
			delete(urls, k) // explicit "" opts this service out of this run
			continue
		}
		urls[k] = v
	}

	results := make([]syncAISOfficersSourceResult, 0, len(sourceKeyOrder))
	totalWritten := 0
	for _, key := range sourceKeyOrder {
		url := urls[key]
		if url == "" {
			continue
		}
		service := serviceForSourceKey[key]
		res := syncAISOfficersSourceResult{Service: service, URL: url}

		page, err := hrmsync.FetchPage(r.Context(), url)
		if err != nil {
			res.Error = "fetch failed: " + err.Error()
			results = append(results, res)
			continue
		}
		officers := hrmsync.ParseCurrentPostings(page, service)
		res.Parsed = len(officers)
		if len(officers) == 0 {
			res.Error = "no officer rows parsed — the source page format may have changed"
			results = append(results, res)
			continue
		}
		n, err := h.officers.SeedOfficers(r.Context(), officers)
		if err != nil {
			res.Error = "store write failed: " + err.Error()
			results = append(results, res)
			continue
		}
		res.Written = n
		totalWritten += n
		results = append(results, res)
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"sources": results,
		"written": totalWritten,
	})
}

type syncStaffStrengthRequest struct {
	DepartmentSlug string `json:"departmentSlug"`
	URL            string `json:"url"`
}

// SyncStaffStrength fetches one department's staff-strength page, parses it,
// and upserts the rows with a citation of the source URL and today's date
// (docs/nrd-hrm-departmental-portals.md §7 — sourced + dated is required for
// any curated cadre-strength figure). Admin-only (route-gated).
func (h *HRMSyncHandler) SyncStaffStrength(w http.ResponseWriter, r *http.Request) {
	var req syncStaffStrengthRequest
	if r.Body == nil || json.NewDecoder(r.Body).Decode(&req) != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.DepartmentSlug = strings.TrimSpace(req.DepartmentSlug)
	req.URL = strings.TrimSpace(req.URL)
	if req.DepartmentSlug == "" || req.URL == "" {
		httputil.WriteError(w, http.StatusBadRequest, "departmentSlug and url are required")
		return
	}

	page, err := hrmsync.FetchPage(r.Context(), req.URL)
	if err != nil {
		httputil.WriteError(w, http.StatusBadGateway, "could not reach "+req.URL)
		return
	}
	rows := hrmsync.ParseStaffStrength(page, req.DepartmentSlug)
	if len(rows) == 0 {
		httputil.WriteError(w, http.StatusUnprocessableEntity, "no staff-strength rows parsed — the source page format may have changed")
		return
	}
	source := "admin sync: " + req.URL
	asOf := time.Now().UTC().Format("2006-01-02")
	n, err := h.cadre.SeedFromStaffStrength(r.Context(), rows, source, asOf)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not save staff strength")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"departmentSlug": req.DepartmentSlug,
		"parsed":         len(rows),
		"written":        n,
		"source":         source,
		"asOf":           asOf,
	})
}
