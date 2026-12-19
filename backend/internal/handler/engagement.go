package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// EngagementHandler serves citizen engagement: follow/watch, me-too, duplicate
// detection, reputation, and the in-app notification center.
type EngagementHandler struct {
	issues        *store.IssueStore
	notifications *store.NotificationStore
	reputation    *store.ReputationStore
	hub           *NotificationHub // optional SSE fan-out; nil → clients poll
}

func NewEngagementHandler(issues *store.IssueStore, notifications *store.NotificationStore, reputation *store.ReputationStore) *EngagementHandler {
	return &EngagementHandler{issues: issues, notifications: notifications, reputation: reputation}
}

func issueIDParam(r *http.Request) (int, bool) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func (h *EngagementHandler) writeDetailOrError(w http.ResponseWriter, detail *store.IssueDetail, err error) {
	if err != nil {
		if errors.Is(err, store.ErrIssueNotFound) {
			httputil.WriteErrorCode(w, http.StatusNotFound, httputil.CodeNotFound, "issue not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not complete the action")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

// Follow makes the signed-in citizen watch an issue.
func (h *EngagementHandler) Follow(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in to follow issues")
		return
	}
	id, ok := issueIDParam(r)
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "invalid issue id")
		return
	}
	// Follow returns the full issue detail, so gate it like GET /issues/{id}: a
	// hidden issue 404s for anyone but its reporter and admins, keeping private
	// reports (e.g. women-safety) out of reach via sequential-id probing.
	if !issueVisibleOr404(w, r, h.issues, id) {
		return
	}
	detail, err := h.issues.Follow(r.Context(), id, claims.UserID)
	h.writeDetailOrError(w, detail, err)
}

// Unfollow stops watching an issue.
func (h *EngagementHandler) Unfollow(w http.ResponseWriter, r *http.Request) {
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
	// Same visibility gate as Follow — Unfollow also returns the full issue detail.
	if !issueVisibleOr404(w, r, h.issues, id) {
		return
	}
	detail, err := h.issues.Unfollow(r.Context(), id, claims.UserID)
	h.writeDetailOrError(w, detail, err)
}

// Following returns the issues the signed-in citizen watches.
func (h *EngagementHandler) Following(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		writePaginatedIssues(w, []store.Issue{}, "", false)
		return
	}
	limit, offset := paginationParams(r)
	cursor := strings.TrimSpace(r.URL.Query().Get("cursor"))
	items, nextCursor, hasMore, err := h.issues.ListFollowed(r.Context(), claims.UserID, limit, offset, cursor)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load followed issues")
		return
	}
	if items == nil {
		items = []store.Issue{}
	}
	writePaginatedIssues(w, items, nextCursor, hasMore)
}

// Similar returns open issues near a candidate report (duplicate detection).
func (h *EngagementHandler) Similar(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	in := store.SimilarInput{CategorySlug: strings.TrimSpace(q.Get("category"))}
	// Hidden issues surface only for their own reporter.
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok {
		in.ViewerID = claims.UserID
	}
	if v, err := strconv.ParseFloat(q.Get("lat"), 64); err == nil {
		in.Latitude = v
	}
	if v, err := strconv.ParseFloat(q.Get("lng"), 64); err == nil {
		in.Longitude = v
	}
	if v, err := strconv.Atoi(q.Get("districtId")); err == nil {
		in.DistrictID = v
	}
	if v, err := strconv.ParseFloat(q.Get("radius"), 64); err == nil {
		in.RadiusMeters = v
	}
	items, err := h.issues.SimilarIssues(r.Context(), in)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load similar issues")
		return
	}
	if items == nil {
		items = []store.Issue{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// MyReputation returns the signed-in citizen's full reputation (stats + badges).
func (h *EngagementHandler) MyReputation(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	rep, err := h.reputation.Get(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load reputation")
		return
	}
	if optIn, err := h.reputation.LeaderboardOptIn(r.Context(), claims.UserID); err == nil {
		rep.LeaderboardOptIn = optIn
	}
	httputil.WriteJSON(w, http.StatusOK, rep)
}

type leaderboardOptInRequest struct {
	OptIn bool `json:"optIn"`
}

// SetLeaderboardOptIn toggles whether the signed-in citizen appears on the public
// Top Contributors board.
func (h *EngagementHandler) SetLeaderboardOptIn(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	var req leaderboardOptInRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.reputation.SetLeaderboardOptIn(r.Context(), claims.UserID, req.OptIn); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not update preference")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"optIn": req.OptIn})
}

// ContributorLeaderboard returns the public ranking of opted-in citizens by civic
// points (display name only — no id/email).
func (h *EngagementHandler) ContributorLeaderboard(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	rows, err := h.reputation.ContributorLeaderboard(r.Context(), limit)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load leaderboard")
		return
	}
	if rows == nil {
		rows = []store.ContributorRow{}
	}
	httputil.WriteJSON(w, http.StatusOK, rows)
}

// PublicReputation returns a user's public reputation (points/level/badges only,
// no activity breakdown / PII).
func (h *EngagementHandler) PublicReputation(w http.ResponseWriter, r *http.Request) {
	userID := strings.TrimSpace(chi.URLParam(r, "id"))
	if userID == "" {
		httputil.WriteError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	rep, err := h.reputation.Get(r.Context(), userID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load reputation")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"points": rep.Points, "level": rep.Level, "badges": rep.Badges,
	})
}

// ── Notifications ────────────────────────────────────────────────────────────

// ListNotifications returns the signed-in user's notifications (newest first).
func (h *EngagementHandler) ListNotifications(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	limit, offset := paginationParams(r)
	unreadOnly := strings.EqualFold(r.URL.Query().Get("unread"), "true")
	items, err := h.notifications.List(r.Context(), claims.UserID, limit, offset, unreadOnly)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load notifications")
		return
	}
	if items == nil {
		items = []store.Notification{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// UnreadCount returns the signed-in user's unread notification count.
func (h *EngagementHandler) UnreadCount(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	n, err := h.notifications.UnreadCount(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load unread count")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"count": n})
}

// MarkNotificationRead marks one notification read.
func (h *EngagementHandler) MarkNotificationRead(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid notification id")
		return
	}
	if err := h.notifications.MarkRead(r.Context(), claims.UserID, id); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not update notification")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// MarkAllNotificationsRead marks every notification read for the user.
func (h *EngagementHandler) MarkAllNotificationsRead(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	n, err := h.notifications.MarkAllRead(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not update notifications")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"updated": n})
}

// paginationParams reads limit/offset query params with sane bounds.
func paginationParams(r *http.Request) (limit, offset int) {
	q := r.URL.Query()
	if v, err := strconv.Atoi(q.Get("limit")); err == nil {
		limit = v
	}
	if v, err := strconv.Atoi(q.Get("offset")); err == nil && v > 0 {
		offset = v
	}
	return limit, offset
}
