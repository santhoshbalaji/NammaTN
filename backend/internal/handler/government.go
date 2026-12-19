package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

type GovernmentHandler struct {
	govt *store.GovernmentStore
}

func NewGovernmentHandler(govt *store.GovernmentStore) *GovernmentHandler {
	return &GovernmentHandler{govt: govt}
}

func (h *GovernmentHandler) ListOfficials(w http.ResponseWriter, r *http.Request) {
	items, err := h.govt.ListAll(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load officials")
		return
	}
	if items == nil {
		items = []store.GovernmentOfficial{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *GovernmentHandler) GetOfficial(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	item, err := h.govt.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "official not found")
		} else {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load official")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}

func (h *GovernmentHandler) SyncOfficials(w http.ResponseWriter, r *http.Request) {
	var officials []store.SyncInput
	if err := json.NewDecoder(r.Body).Decode(&officials); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if len(officials) == 0 {
		httputil.WriteError(w, http.StatusBadRequest, "no officials provided")
		return
	}
	count, err := h.govt.SyncAll(r.Context(), officials)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "sync failed")
		return
	}
	if _, err := h.govt.BackfillMinisterPhotos(r.Context()); err != nil {
		log.Printf("backfill minister photos after sync: %v", err)
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"synced": count})
}
