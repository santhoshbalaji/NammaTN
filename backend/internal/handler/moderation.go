package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// ModerationHandler serves the user-generated-content safeguards required for the
// App Store (Guideline 1.2) and Play Store: a signed-in citizen can flag
// objectionable content, and block or unblock another citizen. Every action is
// scoped to the caller's own account.
type ModerationHandler struct {
	mod       *store.ModerationStore
	issues    *store.IssueStore
	petitions *store.ParticipationStore
}

func NewModerationHandler(mod *store.ModerationStore, issues *store.IssueStore, petitions *store.ParticipationStore) *ModerationHandler {
	return &ModerationHandler{mod: mod, issues: issues, petitions: petitions}
}

// The content types an admin can act on from the moderation queue.
var validModerationTarget = map[string]bool{
	"issue":                 true,
	"proposal":              true,
	"consultation_response": true,
	"x_post":                true,
	"x_response":            true,
}

// uuidRe matches the canonical 8-4-4-4-12 hyphenated UUID that identifies a user.
var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// FlagContent records a report that a piece of user-generated content is
// objectionable, for staff to review and remove. Idempotent per user+item.
func (h *ModerationHandler) FlagContent(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteErrorCode(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "sign in required")
		return
	}
	var body struct {
		TargetType string `json:"targetType"`
		TargetID   string `json:"targetId"`
		Reason     string `json:"reason"`
		Note       string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	switch err := h.mod.FlagContent(r.Context(), claims.UserID, body.TargetType, body.TargetID, body.Reason, body.Note); err {
	case nil:
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	case store.ErrInvalidFlagTarget, store.ErrInvalidFlagReason:
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, err.Error())
	default:
		httputil.WriteError(w, http.StatusInternalServerError, "could not submit report")
	}
}

// BlockUser hides the target citizen's content from the caller. The target id is
// the opaque author id exposed on reports and comments.
func (h *ModerationHandler) BlockUser(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteErrorCode(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "sign in required")
		return
	}
	target := chi.URLParam(r, "id")
	if !uuidRe.MatchString(target) {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid user id")
		return
	}
	if target == claims.UserID {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "you cannot block yourself")
		return
	}
	if err := h.mod.BlockUser(r.Context(), claims.UserID, target); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not block user")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// UnblockUser reverses a prior block.
func (h *ModerationHandler) UnblockUser(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteErrorCode(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "sign in required")
		return
	}
	target := chi.URLParam(r, "id")
	if !uuidRe.MatchString(target) {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid user id")
		return
	}
	if err := h.mod.UnblockUser(r.Context(), claims.UserID, target); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not unblock user")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// MyBlocks lists the caller's blocked user ids so clients can filter those
// authors out of feeds and comment threads locally.
func (h *ModerationHandler) MyBlocks(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteErrorCode(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "sign in required")
		return
	}
	ids, err := h.mod.BlockedUserIDs(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load blocked users")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"blockedUserIds": ids})
}

// ---- Admin moderation queue (admin role only) ----

// AdminListFlags returns the moderation queue: content with open flags, grouped
// by item, with reasons + a short summary so an admin can triage.
func (h *ModerationHandler) AdminListFlags(w http.ResponseWriter, r *http.Request) {
	items, err := h.mod.ListOpenFlaggedItems(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load flagged content")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

// AdminActOnFlag hides an item from public view, removes it, or dismisses its
// flags, then resolves the item's open flags accordingly.
func (h *ModerationHandler) AdminActOnFlag(w http.ResponseWriter, r *http.Request) {
	var body struct {
		TargetType string `json:"targetType"`
		TargetID   string `json:"targetId"`
		Action     string `json:"action"` // hide | remove | dismiss
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	targetType := strings.TrimSpace(body.TargetType)
	targetID := strings.TrimSpace(body.TargetID)
	action := strings.TrimSpace(body.Action)

	if !validModerationTarget[targetType] {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid target type")
		return
	}

	switch action {
	case "dismiss":
		if err := h.mod.ResolveFlags(r.Context(), targetType, targetID, store.FlagStatusDismissed); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not update flags")
			return
		}

	case "hide":
		if targetType != "issue" && targetType != "proposal" {
			httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "hiding from public view is only supported for reports and petitions")
			return
		}
		id, err := strconv.Atoi(targetID)
		if err != nil {
			httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid target id")
			return
		}
		if targetType == "proposal" {
			claims, _ := auth.ClaimsFromContext(r.Context())
			actor := ""
			if claims != nil {
				actor = claims.UserID
			}
			if err := h.petitions.SetPetitionVisibility(r.Context(), id, "hidden", "moderation", actor); err != nil {
				writePetitionError(w, err, "could not hide content")
				return
			}
			// Also for a petition that was hidden already, where nothing changed.
			_ = h.mod.ResolveFlags(r.Context(), targetType, targetID, store.FlagStatusHidden)
			break
		}
		if err := h.mod.HideIssue(r.Context(), id); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not hide content")
			return
		}
		// Move the report's photos out of the public bucket.
		if err := h.issues.SyncIssueMedia(context.WithoutCancel(r.Context()), id); err != nil {
			slog.Warn("moderation: move hidden report photos", "issue", id, "err", err)
		}
		_ = h.mod.ResolveFlags(r.Context(), targetType, targetID, store.FlagStatusHidden)

	case "remove":
		id, err := strconv.Atoi(targetID)
		if err != nil {
			httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "invalid target id")
			return
		}
		var derr error
		switch targetType {
		case "issue":
			derr = h.issues.Delete(r.Context(), id)
		case "proposal":
			derr = h.mod.DeleteProposal(r.Context(), id)
		case "consultation_response":
			derr = h.mod.DeleteConsultationResponse(r.Context(), id)
		case "x_post", "x_response":
			derr = h.mod.RemoveXItem(r.Context(), targetType, id)
		}
		if derr != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not remove content")
			return
		}
		_ = h.mod.ResolveFlags(r.Context(), targetType, targetID, store.FlagStatusRemoved)

	default:
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "unknown action")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}
