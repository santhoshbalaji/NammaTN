package handler

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/industrydata"
	"nammatn/backend/internal/industrysync"
	"nammatn/backend/internal/store"
)

type IndustryHandler struct{ industries *store.IndustryStore }

func NewIndustryHandler(industries *store.IndustryStore) *IndustryHandler {
	return &IndustryHandler{industries: industries}
}

func (h *IndustryHandler) Overview(w http.ResponseWriter, r *http.Request) {
	o, err := h.industries.Overview(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load industries overview")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, o)
}

// Structure serves the IIP&C and MSME departments and the agencies under
// each, from their 2026-27 Policy Notes (embedded, static reference data).
func (h *IndustryHandler) Structure(w http.ResponseWriter, r *http.Request) {
	s, err := industrydata.LoadStructure()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load the industries department structure")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	httputil.WriteJSON(w, http.StatusOK, s)
}

func (h *IndustryHandler) Districts(w http.ResponseWriter, r *http.Request) {
	rows, err := h.industries.ListDistrictIndustries(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load district industry data")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, rows)
}

func (h *IndustryHandler) MOUs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	lgd, _ := strconv.Atoi(q.Get("districtLgd"))
	rows, err := h.industries.ListMOUs(r.Context(), store.MOUFilter{Stage: q.Get("stage"), Sector: q.Get("sector"), DistrictLGD: lgd, EventSlug: q.Get("event")})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load investment agreements")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, rows)
}

func (h *IndustryHandler) Events(w http.ResponseWriter, r *http.Request) {
	rows, err := h.industries.ListEvents(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load investment events")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, rows)
}
func (h *IndustryHandler) Sources(w http.ResponseWriter, r *http.Request) {
	rows, err := h.industries.ListSources(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load industry sources")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, rows)
}
func (h *IndustryHandler) Sites(w http.ResponseWriter, r *http.Request) {
	lgd, _ := strconv.Atoi(r.URL.Query().Get("districtLgd"))
	rows, err := h.industries.ListIndustrialSites(r.Context(), lgd)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load industrial sites")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, rows)
}
func (h *IndustryHandler) Constraints(w http.ResponseWriter, r *http.Request) {
	rows, err := h.industries.ListConstraints(r.Context(), true)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load industry constraints")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, rows)
}

func actorID(r *http.Request) string {
	if c, ok := auth.ClaimsFromContext(r.Context()); ok && c != nil {
		return c.UserID
	}
	return ""
}

func decodeBody(r *http.Request, out any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return fmt.Errorf("request body must contain one JSON value")
	}
	return nil
}

func (h *IndustryHandler) AdminCandidates(w http.ResponseWriter, r *http.Request) {
	rows, err := h.industries.ListCandidates(r.Context(), r.URL.Query().Get("status"))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load ingestion candidates")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, rows)
}

type candidateBatch struct {
	Items []store.CandidateInput `json:"items"`
}

func (h *IndustryHandler) AdminCreateCandidates(w http.ResponseWriter, r *http.Request) {
	var items []store.CandidateInput
	contentType := strings.ToLower(r.Header.Get("Content-Type"))
	if strings.Contains(contentType, "text/csv") {
		var err error
		items, err = parseIndustryCandidateCSV(r.Body)
		if err != nil {
			httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, err.Error())
			return
		}
	} else {
		var body candidateBatch
		if err := decodeBody(r, &body); err != nil {
			httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid candidate batch: "+err.Error())
			return
		}
		items = body.Items
	}
	if len(items) == 0 {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "at least one candidate is required")
		return
	}
	n, err := h.industries.CreateCandidates(r.Context(), items, actorID(r))
	if err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"received": len(items), "written": n, "reviewStatus": "pending"})
}

type reviewCandidateRequest struct {
	Action string `json:"action"`
	Note   string `json:"note,omitempty"`
}

func (h *IndustryHandler) AdminReviewCandidate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid candidate id")
		return
	}
	var req reviewCandidateRequest
	if err := decodeBody(r, &req); err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid review request")
		return
	}
	if req.Action != "accept" && req.Action != "reject" {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "action must be accept or reject")
		return
	}
	if err := h.industries.ReviewCandidate(r.Context(), id, req.Action == "accept", strings.TrimSpace(req.Note), actorID(r)); err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"id": id, "reviewStatus": map[bool]string{true: "accepted", false: "rejected"}[req.Action == "accept"]})
}

func (h *IndustryHandler) AdminUpsertEvent(w http.ResponseWriter, r *http.Request) {
	var req store.EventInput
	if err := decodeBody(r, &req); err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid event: "+err.Error())
		return
	}
	id, err := h.industries.UpsertEvent(r.Context(), req)
	if err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"id": id})
}

type industrySourceRequest struct {
	Key             string `json:"key"`
	Name            string `json:"name"`
	Publisher       string `json:"publisher"`
	URL             string `json:"url"`
	ResourceID      string `json:"resourceId,omitempty"`
	Kind            string `json:"kind"`
	Cadence         string `json:"cadence,omitempty"`
	MethodologyNote string `json:"methodologyNote"`
	LicenceNote     string `json:"licenceNote,omitempty"`
	DataAsOf        string `json:"dataAsOf,omitempty"`
}

func (h *IndustryHandler) AdminUpsertSource(w http.ResponseWriter, r *http.Request) {
	var req industrySourceRequest
	if err := decodeBody(r, &req); err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid source: "+err.Error())
		return
	}
	if strings.TrimSpace(req.Key) == "" || strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Publisher) == "" || strings.TrimSpace(req.MethodologyNote) == "" {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "key, name, publisher and methodologyNote are required")
		return
	}
	var dataAsOf *time.Time
	if req.DataAsOf != "" {
		parsed, err := time.Parse("2006-01-02", req.DataAsOf)
		if err != nil {
			httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "dataAsOf must be YYYY-MM-DD")
			return
		}
		dataAsOf = &parsed
	}
	id, err := h.industries.UpsertSource(r.Context(), store.IndustrySourceInput{Key: req.Key, Name: req.Name, Publisher: req.Publisher, URL: req.URL, ResourceID: req.ResourceID, Kind: req.Kind, Cadence: req.Cadence, MethodologyNote: req.MethodologyNote, LicenceNote: req.LicenceNote, DataAsOf: dataAsOf})
	if err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"id": id, "key": req.Key})
}
func (h *IndustryHandler) AdminAddMilestone(w http.ResponseWriter, r *http.Request) {
	mouID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid MoU id")
		return
	}
	var req store.MilestoneInput
	if err := decodeBody(r, &req); err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid milestone: "+err.Error())
		return
	}
	req.MouID = mouID
	id, err := h.industries.AddVerifiedMilestone(r.Context(), req, actorID(r))
	if err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"id": id, "mouId": mouID, "projectStage": req.Stage})
}
func (h *IndustryHandler) AdminAddConstraint(w http.ResponseWriter, r *http.Request) {
	var req store.ConstraintInput
	if err := decodeBody(r, &req); err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid constraint: "+err.Error())
		return
	}
	id, err := h.industries.AddConstraint(r.Context(), req, actorID(r))
	if err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (h *IndustryHandler) AdminSyncUDYAM(w http.ResponseWriter, r *http.Request) {
	res, err := industrysync.SyncUDYAM(r.Context(), h.industries, os.Getenv("DATA_GOV_IN_API_KEY"), "manual")
	if err != nil {
		httputil.WriteError(w, http.StatusBadGateway, "UDYAM sync failed: "+err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"udyam": res})
}
func (h *IndustryHandler) AdminSyncSIPCOT(w http.ResponseWriter, r *http.Request) {
	res, err := industrysync.SyncSIPCOT(r.Context(), h.industries, "manual")
	if err != nil {
		httputil.WriteError(w, http.StatusBadGateway, "SIPCOT sync failed: "+err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}

func parseIndustryCandidateCSV(input io.Reader) ([]store.CandidateInput, error) {
	r := csv.NewReader(input)
	r.TrimLeadingSpace = true
	header, err := r.Read()
	if err != nil {
		return nil, err
	}
	cols := map[string]int{}
	for i, v := range header {
		cols[strings.ToLower(strings.TrimSpace(v))] = i
	}
	for _, key := range []string{"external_ref", "title", "company", "source_key"} {
		if _, ok := cols[key]; !ok {
			return nil, fmt.Errorf("candidate CSV missing %s", key)
		}
	}
	get := func(row []string, key string) string {
		if i, ok := cols[key]; ok && i < len(row) {
			return strings.TrimSpace(row[i])
		}
		return ""
	}
	out := []store.CandidateInput{}
	for line := 2; ; line++ {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		external := get(row, "external_ref")
		title := get(row, "title")
		company := get(row, "company")
		sourceKey := get(row, "source_key")
		if external == "" || title == "" || company == "" || sourceKey == "" {
			return nil, fmt.Errorf("line %d: external_ref, title, company and source_key are required", line)
		}
		districtCodes, err := parseInts(splitPipe(get(row, "district_lgd_codes")))
		if err != nil {
			return nil, fmt.Errorf("line %d: district_lgd_codes: %w", line, err)
		}
		p := store.MOUPayload{Title: title, Sector: get(row, "sector"), EventSlug: get(row, "event_slug"), SignedOn: get(row, "signed_on"), AgreementStatus: get(row, "agreement_status"), ProjectStage: get(row, "project_stage"), CompanyNames: splitPipe(company), DistrictLGDCodes: districtCodes, SourceURL: get(row, "source_url"), EvidenceNote: get(row, "evidence_note"), StatusAsOf: get(row, "status_as_of")}
		if p.AgreementStatus == "" {
			p.AgreementStatus = "signed"
		}
		if p.ProjectStage == "" {
			p.ProjectStage = "status_not_published"
		}
		if strings.TrimSpace(p.EvidenceNote) == "" {
			return nil, fmt.Errorf("line %d: evidence_note is required", line)
		}
		for field, value := range map[string]string{"signed_on": p.SignedOn, "status_as_of": p.StatusAsOf} {
			if value != "" {
				if _, err := time.Parse("2006-01-02", value); err != nil {
					return nil, fmt.Errorf("line %d: %s must be YYYY-MM-DD", line, field)
				}
			}
		}
		if v := get(row, "committed_investment_crore"); v != "" {
			n, e := strconv.ParseFloat(v, 64)
			if e != nil || n < 0 {
				return nil, fmt.Errorf("line %d: invalid committed_investment_crore", line)
			}
			p.CommittedInvestmentCrore = &n
		}
		if v := get(row, "committed_jobs"); v != "" {
			n, e := strconv.Atoi(v)
			if e != nil || n < 0 {
				return nil, fmt.Errorf("line %d: invalid committed_jobs", line)
			}
			p.CommittedJobs = &n
		}
		raw, _ := json.Marshal(p)
		sum := sha256.Sum256([]byte(sourceKey + ":" + external))
		out = append(out, store.CandidateInput{SourceKey: sourceKey, EntityType: "mou", ExternalRef: external, DedupeKey: "csv:" + hex.EncodeToString(sum[:12]), Payload: raw})
	}
	return out, nil
}

func splitPipe(v string) []string {
	parts := strings.Split(v, "|")
	out := []string{}
	for _, x := range parts {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}
func parseInts(values []string) ([]int, error) {
	out := []int{}
	for _, v := range values {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return nil, fmt.Errorf("invalid LGD code %q", v)
		}
		out = append(out, n)
	}
	return out, nil
}
