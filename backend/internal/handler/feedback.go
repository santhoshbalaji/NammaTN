package handler

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// ProductFeedbackHandler serves private feedback about the NammaTN product.
// The feature is fail-closed behind remote config so the API can ship before
// the public entry point is enabled.
type ProductFeedbackHandler struct {
	feedback      *store.ProductFeedbackStore
	notifications *store.NotificationStore
	enabled       bool
}

func NewProductFeedbackHandler(feedback *store.ProductFeedbackStore, notifications *store.NotificationStore, enabled bool) *ProductFeedbackHandler {
	return &ProductFeedbackHandler{feedback: feedback, notifications: notifications, enabled: enabled}
}

var validFeedbackCategory = map[string]bool{
	"bug": true, "suggestion": true, "content_correction": true, "accessibility": true, "other": true,
}

var validFeedbackStatus = map[string]bool{
	"new": true, "reviewing": true, "planned": true, "resolved": true, "closed": true,
}

var validFeedbackPriority = map[string]bool{"low": true, "normal": true, "high": true}

type createProductFeedbackRequest struct {
	Category       string `json:"category"`
	Rating         int    `json:"rating"`
	Message        string `json:"message"`
	PagePath       string `json:"pagePath"`
	Locale         string `json:"locale"`
	AllowContact   bool   `json:"allowContact"`
	IdempotencyKey string `json:"idempotencyKey"`
	Website        string `json:"website"` // honeypot; real users never see it
}

type createProductFeedbackResponse struct {
	ID            int64     `json:"id"`
	ReferenceCode string    `json:"referenceCode"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"createdAt"`
	SignedIn      bool      `json:"signedIn"`
}

func (h *ProductFeedbackHandler) featureAvailable(w http.ResponseWriter) bool {
	if h != nil && h.enabled && h.feedback != nil {
		return true
	}
	httputil.WriteErrorCode(w, http.StatusNotFound, httputil.CodeNotFound, "feedback is not available")
	return false
}

func feedbackReference() (string, error) {
	b := make([]byte, 5)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "FB-" + strings.ToUpper(hex.EncodeToString(b)), nil
}

func clipRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) > limit {
		return string(runes[:limit])
	}
	return value
}

func feedbackPagePath(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "/"
	}
	u, err := url.Parse(raw)
	if err != nil || u.Path == "" {
		return "/"
	}
	path := u.Path
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return clipRunes(path, 300)
}

func (h *ProductFeedbackHandler) Create(w http.ResponseWriter, r *http.Request) {
	if !h.featureAvailable(w) {
		return
	}
	var req createProductFeedbackRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid request body")
		return
	}

	category := strings.TrimSpace(req.Category)
	message := strings.TrimSpace(req.Message)
	locale := strings.TrimSpace(req.Locale)
	if locale == "" {
		locale = "en"
	}
	if !validFeedbackCategory[category] {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "choose a valid feedback category")
		return
	}
	if req.Rating < 1 || req.Rating > 5 {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "rating must be between 1 and 5")
		return
	}
	if n := utf8.RuneCountInString(message); n < 5 || n > 4000 {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "feedback must be between 5 and 4000 characters")
		return
	}
	if locale != "en" && locale != "ta" {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "locale must be en or ta")
		return
	}
	if !uuidRe.MatchString(strings.TrimSpace(req.IdempotencyKey)) {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "a valid idempotency key is required")
		return
	}

	claims, signedIn := auth.ClaimsFromContext(r.Context())
	userID := ""
	if signedIn && claims != nil {
		userID = claims.UserID
	}
	reference, err := feedbackReference()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not submit feedback")
		return
	}

	// Bots commonly populate every input. Return a normal-looking receipt while
	// deliberately storing nothing, so the honeypot cannot be tuned by probing.
	if strings.TrimSpace(req.Website) != "" {
		httputil.WriteJSON(w, http.StatusCreated, createProductFeedbackResponse{
			ReferenceCode: reference, Status: "new", CreatedAt: time.Now().UTC(), SignedIn: signedIn,
		})
		return
	}

	receipt, err := h.feedback.Create(r.Context(), store.CreateProductFeedbackInput{
		ReferenceCode: reference, IdempotencyKey: strings.TrimSpace(req.IdempotencyKey),
		UserID: userID, Category: category, Rating: req.Rating, Message: message,
		PagePath: feedbackPagePath(req.PagePath), Locale: locale,
		AllowContact: signedIn && req.AllowContact,
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not submit feedback")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, createProductFeedbackResponse{
		ID: receipt.ID, ReferenceCode: receipt.ReferenceCode, Status: receipt.Status,
		CreatedAt: receipt.CreatedAt, SignedIn: receipt.SignedIn,
	})
}

func (h *ProductFeedbackHandler) Mine(w http.ResponseWriter, r *http.Request) {
	if !h.featureAvailable(w) {
		return
	}
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteErrorCode(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "sign in required")
		return
	}
	items, err := h.feedback.ListMine(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load your feedback")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *ProductFeedbackHandler) AdminList(w http.ResponseWriter, r *http.Request) {
	if !h.featureAvailable(w) {
		return
	}
	limit, offset := paginationParams(r)
	rating := 0
	if raw := strings.TrimSpace(r.URL.Query().Get("rating")); raw != "" {
		var err error
		rating, err = strconv.Atoi(raw)
		if err != nil || rating < 1 || rating > 5 {
			httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid rating filter")
			return
		}
	}
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	identity := strings.TrimSpace(r.URL.Query().Get("identity"))
	if status != "" && !validFeedbackStatus[status] {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid status filter")
		return
	}
	if category != "" && !validFeedbackCategory[category] {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid category filter")
		return
	}
	if identity != "" && identity != "signed_in" && identity != "anonymous" {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid identity filter")
		return
	}
	page, err := h.feedback.ListAdmin(r.Context(), store.ProductFeedbackAdminFilter{
		Status: status, Category: category, Identity: identity, Rating: rating,
		Query: clipRunes(strings.TrimSpace(r.URL.Query().Get("q")), 200), Limit: limit, Offset: offset,
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load feedback")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (h *ProductFeedbackHandler) AdminSummary(w http.ResponseWriter, r *http.Request) {
	if !h.featureAvailable(w) {
		return
	}
	summary, err := h.feedback.Summary(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load feedback summary")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, summary)
}

type updateProductFeedbackRequest struct {
	Status        *string `json:"status"`
	Priority      *string `json:"priority"`
	AdminResponse *string `json:"adminResponse"`
	AdminNote     *string `json:"adminNote"`
}

func (h *ProductFeedbackHandler) AdminUpdate(w http.ResponseWriter, r *http.Request) {
	if !h.featureAvailable(w) {
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid feedback id")
		return
	}
	var req updateProductFeedbackRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid request body")
		return
	}
	if req.Status == nil && req.Priority == nil && req.AdminResponse == nil && req.AdminNote == nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "provide at least one field to update")
		return
	}
	if req.Status != nil && !validFeedbackStatus[strings.TrimSpace(*req.Status)] {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid feedback status")
		return
	}
	if req.Priority != nil && !validFeedbackPriority[strings.TrimSpace(*req.Priority)] {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid feedback priority")
		return
	}
	if req.AdminResponse != nil && utf8.RuneCountInString(*req.AdminResponse) > 4000 {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "public response is too long")
		return
	}
	if req.AdminNote != nil && utf8.RuneCountInString(*req.AdminNote) > 8000 {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "private note is too long")
		return
	}
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteErrorCode(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "sign in required")
		return
	}
	change, err := h.feedback.UpdateAdmin(r.Context(), id, store.UpdateProductFeedbackInput{
		Status: req.Status, Priority: req.Priority, AdminResponse: req.AdminResponse,
		AdminNote: req.AdminNote, ReviewedBy: claims.UserID,
	})
	if err != nil {
		if errors.Is(err, store.ErrFeedbackNotFound) {
			httputil.WriteErrorCode(w, http.StatusNotFound, httputil.CodeNotFound, "feedback not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not update feedback")
		return
	}

	statusChanged := change.Before.Status != change.After.Status
	responseChanged := change.Before.AdminResponse != change.After.AdminResponse
	if change.After.UserID != "" && (statusChanged || responseChanged) {
		title, body := feedbackUpdateCopy(change.After)
		if err := h.notifications.Emit(r.Context(), store.NotifyInput{
			RecipientID: change.After.UserID, ActorID: claims.UserID,
			ActorName: claims.Email, Type: fmt.Sprintf("feedback_update_%d", id),
			Title: title, Body: body, Sensitive: true,
		}); err != nil {
			log.Printf("feedback notification %d: %v", id, err)
		}
	}
	httputil.WriteJSON(w, http.StatusOK, change.After)
}

func feedbackUpdateCopy(item store.ProductFeedbackAdminItem) (string, string) {
	if item.Locale == "ta" {
		title := "உங்கள் நம்ம TN கருத்து புதுப்பிக்கப்பட்டது"
		status := map[string]string{
			"new": "பெறப்பட்டது", "reviewing": "மதிப்பாய்வில்", "planned": "திட்டமிடப்பட்டது",
			"resolved": "தீர்க்கப்பட்டது", "closed": "மூடப்பட்டது",
		}[item.Status]
		if item.AdminResponse != "" {
			return title, item.AdminResponse
		}
		return title, fmt.Sprintf("நிலை: %s · %s", status, item.ReferenceCode)
	}
	title := "Your NammaTN feedback was updated"
	status := map[string]string{
		"new": "Received", "reviewing": "In review", "planned": "Planned",
		"resolved": "Resolved", "closed": "Closed",
	}[item.Status]
	if item.AdminResponse != "" {
		return title, item.AdminResponse
	}
	return title, fmt.Sprintf("Status: %s · %s", status, item.ReferenceCode)
}
