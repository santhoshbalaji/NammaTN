package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// DeliveryRelationshipHandler exposes the explicit editorial links between the
// three delivery registers. Public reads are open; writes are mounted in the
// finance/admin route group by the server.
type DeliveryRelationshipHandler struct {
	relationships *store.DeliveryRelationshipStore
}

func NewDeliveryRelationshipHandler(relationships *store.DeliveryRelationshipStore) *DeliveryRelationshipHandler {
	return &DeliveryRelationshipHandler{relationships: relationships}
}

type deliveryRelationshipRequest struct {
	FiscalYear       string `json:"fiscalYear"`
	SourceType       string `json:"sourceType"`
	SourceID         string `json:"sourceId"`
	TargetType       string `json:"targetType"`
	TargetID         string `json:"targetId"`
	RelationshipType string `json:"relationshipType"`
	Confidence       string `json:"confidence"`
	MatchBasis       string `json:"matchBasis"`
	SourceURL        string `json:"sourceUrl"`
	SourceReference  string `json:"sourceReference"`
	Note             string `json:"note"`
	ReviewedBy       string `json:"reviewedBy"`
}

func (req deliveryRelationshipRequest) input() store.DeliveryRecordRelationshipInput {
	return store.DeliveryRecordRelationshipInput{
		FiscalYear: req.FiscalYear, SourceType: req.SourceType, SourceID: req.SourceID,
		TargetType: req.TargetType, TargetID: req.TargetID, RelationshipType: req.RelationshipType,
		Confidence: req.Confidence, MatchBasis: req.MatchBasis, SourceURL: req.SourceURL,
		SourceReference: req.SourceReference, Note: req.Note, ReviewedBy: req.ReviewedBy,
	}
}

func decodeDeliveryRelationshipRequest(r *http.Request) (store.DeliveryRecordRelationshipInput, error) {
	var req deliveryRelationshipRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return store.DeliveryRecordRelationshipInput{}, errors.New("invalid JSON")
	}
	in := store.NormalizeDeliveryRelationshipInput(req.input())
	if err := store.ValidateDeliveryRelationshipInput(in); err != nil {
		return store.DeliveryRecordRelationshipInput{}, err
	}
	return in, nil
}

// List returns the source-reviewed relationships for a fiscal year.
// GET /announcements/relationships?year=2026-27
func (h *DeliveryRelationshipHandler) List(w http.ResponseWriter, r *http.Request) {
	relationships, err := h.relationships.List(r.Context(), strings.TrimSpace(r.URL.Query().Get("year")))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load delivery relationships")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, relationships)
}

// Create adds a reviewed relationship. POST /admin/delivery-relationships
func (h *DeliveryRelationshipHandler) Create(w http.ResponseWriter, r *http.Request) {
	in, err := decodeDeliveryRelationshipRequest(r)
	if err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, err.Error())
		return
	}
	relationship, err := h.relationships.Create(r.Context(), in)
	if err != nil {
		writeDeliveryRelationshipError(w, err, "create")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, relationship)
}

// Update replaces a reviewed relationship. PUT /admin/delivery-relationships/{id}
func (h *DeliveryRelationshipHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid relationship id")
		return
	}
	in, err := decodeDeliveryRelationshipRequest(r)
	if err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, err.Error())
		return
	}
	relationship, err := h.relationships.Update(r.Context(), id, in)
	if err != nil {
		writeDeliveryRelationshipError(w, err, "update")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, relationship)
}

// Delete removes a reviewed relationship. DELETE /admin/delivery-relationships/{id}
func (h *DeliveryRelationshipHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid relationship id")
		return
	}
	if err := h.relationships.Delete(r.Context(), id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "delivery relationship not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not delete delivery relationship")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func writeDeliveryRelationshipError(w http.ResponseWriter, err error, action string) {
	if errors.Is(err, pgx.ErrNoRows) {
		httputil.WriteError(w, http.StatusNotFound, "delivery relationship not found")
		return
	}
	message := err.Error()
	if strings.Contains(message, "does not exist") || strings.Contains(message, "must be") || strings.Contains(message, "required") || strings.Contains(message, "cannot be") {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, message)
		return
	}
	if strings.Contains(message, "duplicate key") {
		httputil.WriteError(w, http.StatusConflict, "this relationship already exists")
		return
	}
	httputil.WriteError(w, http.StatusInternalServerError, "could not "+action+" delivery relationship")
}
