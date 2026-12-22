package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
	"nammatn/backend/internal/tourfares"
)

// HeritageHandler serves the public heritage layer: geocoded monuments, temples,
// forts, archaeological sites and natural landmarks, plus the civic tie-in
// (open issues around a site) that keeps heritage pages part of the platform's
// accountability mission.
type HeritageHandler struct {
	heritage *store.HeritageStore
	issues   *store.IssueStore
	visits   *store.VisitStore
	fares    *tourfares.Service
}

func NewHeritageHandler(heritage *store.HeritageStore, issues *store.IssueStore, visits *store.VisitStore) *HeritageHandler {
	return &HeritageHandler{heritage: heritage, issues: issues, visits: visits, fares: tourfares.New()}
}

func heritageFilterFromQuery(r *http.Request) store.HeritageFilter {
	q := r.URL.Query()
	f := store.HeritageFilter{
		Era:        q.Get("era"),
		Category:   q.Get("category"),
		Protection: q.Get("protection"),
		Q:          q.Get("q"),
		Flagship:   q.Get("flagship") == "true",
	}
	if raw := q.Get("district"); raw != "" {
		if id, err := strconv.Atoi(raw); err == nil {
			f.DistrictID = id
		}
	}
	return f
}

// Points returns lean map markers for the GIS layer (public; bounded catalog).
func (h *HeritageHandler) Points(w http.ResponseWriter, r *http.Request) {
	items, err := h.heritage.ListPoints(r.Context(), heritageFilterFromQuery(r))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load heritage points")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// List returns full site records for the explorer's list rail.
func (h *HeritageHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.heritage.List(r.Context(), heritageFilterFromQuery(r))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load heritage sites")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// Summary returns headline counts (total, UNESCO, per-era) for the welcome tile.
func (h *HeritageHandler) Summary(w http.ResponseWriter, r *http.Request) {
	sum, err := h.heritage.Summary(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load heritage summary")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, sum)
}

// Get returns one site's full detail by slug.
func (h *HeritageHandler) Get(w http.ResponseWriter, r *http.Request) {
	site, err := h.heritage.GetBySlug(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load heritage site")
		return
	}
	if site == nil {
		httputil.WriteError(w, http.StatusNotFound, "heritage site not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, site)
}

// NearbyIssues returns up to 5 open civic issues within 1 km of the site — the
// "citizens watching over their own monuments" block on the site page. Reuses
// the report-time similar-issues query (public visibility rules included).
func (h *HeritageHandler) NearbyIssues(w http.ResponseWriter, r *http.Request) {
	site, err := h.heritage.GetBySlug(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load heritage site")
		return
	}
	if site == nil {
		httputil.WriteError(w, http.StatusNotFound, "heritage site not found")
		return
	}
	items, err := h.issues.SimilarIssues(r.Context(), store.SimilarInput{
		Latitude:     site.Latitude,
		Longitude:    site.Longitude,
		RadiusMeters: 1000,
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load nearby issues")
		return
	}
	if items == nil {
		items = []store.Issue{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// Visit returns what a visitor needs around one place: the railway station and
// airport to use, the nearest government hospital and police station, and what
// other visitors say about toilets, water and the like.
func (h *HeritageHandler) Visit(w http.ResponseWriter, r *http.Request) {
	site, ok := h.site(w, r)
	if !ok {
		return
	}
	out, err := h.heritage.Visit(r.Context(), site)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load visit information")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

// RecordCondition counts one visitor's answer about one facility of a place.
// It stores totals only; a second answer from the same visitor on the same day
// is not counted.
func (h *HeritageHandler) RecordCondition(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Item string `json:"item"`
		Good *bool  `json:"good"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&in); err != nil || in.Good == nil || !store.IsConditionItem(in.Item) {
		httputil.WriteError(w, http.StatusBadRequest, "choose an item and say if it was good")
		return
	}
	site, ok := h.site(w, r)
	if !ok {
		return
	}
	day, digest, err := h.visits.Digest(r.Context(), clientIP(r), r.UserAgent(), "condition", site.Slug, in.Item)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not save your answer")
		return
	}
	counted, err := h.heritage.RecordCondition(r.Context(), site.ID, in.Item, *in.Good, day, digest)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not save your answer")
		return
	}
	items, err := h.heritage.Condition(r.Context(), site.ID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load answers")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"counted": counted, "condition": items})
}

// site loads the place named in the URL, or answers 404/500 and returns false.
func (h *HeritageHandler) site(w http.ResponseWriter, r *http.Request) (*store.HeritageSite, bool) {
	site, err := h.heritage.GetBySlug(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load heritage site")
		return nil, false
	}
	if site == nil {
		httputil.WriteError(w, http.StatusNotFound, "heritage site not found")
		return nil, false
	}
	return site, true
}

// DistrictIdentity returns one district's heritage strip: site count + GI-
// registered products (the "made only here" chips on district pages).
func (h *HeritageHandler) DistrictIdentity(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "districtID"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid district id")
		return
	}
	identity, err := h.heritage.DistrictIdentity(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load district identity")
		return
	}
	if identity == nil {
		httputil.WriteError(w, http.StatusNotFound, "district not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, identity)
}
