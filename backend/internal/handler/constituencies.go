package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

type ConstituencyHandler struct {
	constituencies *store.ConstituencyStore
	government     *store.GovernmentStore
}

func NewConstituencyHandler(constituencies *store.ConstituencyStore, government *store.GovernmentStore) *ConstituencyHandler {
	return &ConstituencyHandler{constituencies: constituencies, government: government}
}

// ListByDistrict returns the assembly constituencies for a district (by numeric id).
// Used by the profile page to populate the AC dropdown after district selection.
func (h *ConstituencyHandler) ListByDistrict(w http.ResponseWriter, r *http.Request) {
	districtID, err := strconv.Atoi(chi.URLParam(r, "districtID"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid district id")
		return
	}
	acs, err := h.constituencies.ListByDistrictID(r.Context(), districtID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load constituencies")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, acs)
}

// ListAll returns every assembly constituency (with district), for the report
// form's mandatory constituency picker.
func (h *ConstituencyHandler) ListAll(w http.ResponseWriter, r *http.Request) {
	acs, err := h.constituencies.ListAll(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load constituencies")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, acs)
}

// ListAllPCs returns every parliamentary constituency (for the MP-assignment picker).
func (h *ConstituencyHandler) ListAllPCs(w http.ResponseWriter, r *http.Request) {
	pcs, err := h.constituencies.ListAllPCs(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load parliamentary constituencies")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, pcs)
}

// Representatives returns a district's assembly + parliamentary constituencies (public).
func (h *ConstituencyHandler) Representatives(w http.ResponseWriter, r *http.Request) {
	slug := strings.ToLower(strings.TrimSpace(chi.URLParam(r, "slug")))
	if slug == "" {
		httputil.WriteError(w, http.StatusBadRequest, "invalid district")
		return
	}
	reps, err := h.constituencies.ListByDistrictSlug(r.Context(), slug)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load representatives")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, reps)
}

// SyncMLAs replaces MLA names from synced election records (admin "Data & Sync").
func (h *ConstituencyHandler) SyncMLAs(w http.ResponseWriter, r *http.Request) {
	h.sync(w, r, true)
}

// SyncMPs replaces MP names from synced election records (admin "Data & Sync").
func (h *ConstituencyHandler) SyncMPs(w http.ResponseWriter, r *http.Request) {
	h.sync(w, r, false)
}

func (h *ConstituencyHandler) sync(w http.ResponseWriter, r *http.Request, assembly bool) {
	var records []store.ElectionRecord
	if err := json.NewDecoder(r.Body).Decode(&records); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if len(records) == 0 {
		httputil.WriteError(w, http.StatusBadRequest, "no records provided")
		return
	}
	var matched int
	var err error
	if assembly {
		matched, err = h.constituencies.SyncAssembly(r.Context(), records)
	} else {
		matched, err = h.constituencies.SyncParliamentary(r.Context(), records)
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "sync failed")
		return
	}
	// A fresh MLA sync can change who holds a seat, so re-apply the official
	// vacancies and re-attach (or clear) official photos to match the named member.
	if assembly {
		if _, err := h.constituencies.ReconcileOfficialMLAs(r.Context()); err != nil {
			log.Printf("reconcile official MLA roster after sync: %v", err)
		}
		if _, err := h.government.BackfillMinisterPhotos(r.Context()); err != nil {
			log.Printf("backfill minister photos after sync: %v", err)
		}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"synced": matched, "received": len(records)})
}
