package handler

import (
	"context"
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

// ServiceHandler drives the Right-to-Service workflow: department officials move
// a grievance through its service lifecycle under an SLA, citizens rate the
// outcome, and breaches escalate to the department leads.
type ServiceHandler struct {
	service       *store.ServiceStore
	officials     *store.OfficialStore
	notifications *store.NotificationStore
	// hospitals is wired via SetHealthScope once HospitalHandler exists (it's
	// constructed later than ServiceHandler in main.go), giving an in-scope
	// health-tier actor (health_dept/health_district/hospital_manager) the same
	// SetStatus access as a department official, without needing the 'official' role.
	hospitals *HospitalHandler
	// police + issues are wired via SetPoliceScope (Phase 3): they let an in-scope
	// police officer drive the SAME canonical service track, with the police
	// extensions (FIR, audit log, women-safety guard, citizen-visible "TN Police"
	// timeline entry) applied via the existing IssueStore.PoliceAction.
	police *store.PoliceAssignmentStore
	issues *store.IssueStore
}

func NewServiceHandler(service *store.ServiceStore, officials *store.OfficialStore, notifications *store.NotificationStore) *ServiceHandler {
	return &ServiceHandler{service: service, officials: officials, notifications: notifications}
}

// SetHealthScope wires the health-tier scope check SetStatus needs. Called
// once from main.go after HospitalHandler is constructed.
func (h *ServiceHandler) SetHealthScope(hospitals *HospitalHandler) {
	h.hospitals = hospitals
}

// SetPoliceScope wires the police scope check + issue store the unified SetStatus
// needs so an in-scope police officer can act through the canonical service track.
// Called once from main.go after the police stores exist.
func (h *ServiceHandler) SetPoliceScope(police *store.PoliceAssignmentStore, issues *store.IssueStore) {
	h.police = police
	h.issues = issues
}

func serviceStatusTitle(status string) string {
	switch status {
	case "acknowledged":
		return "Your report was acknowledged"
	case "in_progress":
		return "Work has started on your report"
	case "resolved":
		return "Your report was marked resolved"
	case "rejected":
		return "Your report was closed"
	default:
		return "Your report was updated"
	}
}

type serviceStatusRequest struct {
	Status string `json:"status"`
	Note   string `json:"note"`
	FirRef string `json:"firRef"` // police extension: FIR/CSR reference (optional)
}

// SetStatus transitions an issue's service status. Allowed for an admin, an
// official assigned to the issue's department, or an in-scope health-tier
// actor (health_dept/health_district/hospital_manager) when the issue is a
// health-department issue. (POST /issues/{id}/service-status)
func (h *ServiceHandler) SetStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid issue id")
		return
	}
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	// isPoliceActor is set when access is granted via a matching police assignment
	// (not the official or health strategy) — it triggers the police extensions on
	// the status write below. policeAssignments is captured for the audit label.
	// actorChannel records which workspace/scope drove the transition, journaled
	// alongside the status change in issue_status_events.
	isPoliceActor := false
	var policeAssignments []store.PoliceAssignment
	actorChannel := "department"
	if hasRole(claims.Roles, "admin") {
		actorChannel = "admin"
	} else {
		_, allowed, err := h.officials.CanActOnIssue(r.Context(), claims.UserID, id)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not verify access")
			return
		}
		if !allowed && h.hospitals != nil {
			_, allowed, _, err = h.hospitals.resolveHealthActionScope(r.Context(), claims, id)
			if err != nil {
				httputil.WriteError(w, http.StatusInternalServerError, "could not verify access")
				return
			}
			if allowed {
				actorChannel = "health"
			}
		}
		if !allowed && h.police != nil && h.issues != nil {
			policeAssignments, err = h.police.ListForUser(r.Context(), claims.UserID)
			if err != nil {
				httputil.WriteError(w, http.StatusInternalServerError, "could not verify access")
				return
			}
			pAllowed, perr := h.issues.CanActOnIssue(r.Context(), claims.UserID, id, policeAssignments)
			if perr != nil {
				httputil.WriteError(w, http.StatusInternalServerError, "could not verify access")
				return
			}
			if pAllowed {
				allowed = true
				isPoliceActor = true
				actorChannel = "police"
			}
		}
		if !allowed {
			httputil.WriteError(w, http.StatusForbidden, "you are not assigned to this issue's department")
			return
		}
	}

	var req serviceStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	st, ictx, escalated, err := h.service.SetStatus(r.Context(), id, strings.TrimSpace(req.Status), strings.TrimSpace(req.Note), claims.UserID, actorChannel)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrInvalidServiceStatus):
			httputil.WriteError(w, http.StatusBadRequest, "invalid service status")
		case errors.Is(err, store.ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, "issue not found")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "could not update status")
		}
		return
	}

	// Police extension: when an in-scope police officer acts, apply the police track
	// (FIR, audit log, first-transition timestamps, and the citizen-visible
	// "TN Police" timeline entry) via the existing tested PoliceAction path — the
	// women-safety guard was already enforced in the auth gate above. PoliceAction
	// also notifies the reporter + followers, so the generic reporter notify below
	// is skipped when this runs. Police statuses are acknowledged|in_progress|
	// action_taken|resolved; a service-only status (received/rejected) skips the
	// mirror and notifies normally.
	policeNotified := false
	if isPoliceActor && h.issues != nil && store.ValidPoliceStatus(strings.TrimSpace(req.Status)) {
		label := ""
		if len(policeAssignments) > 0 {
			label = policeAssignments[0].DisplayLabel
		}
		if _, perr := h.issues.PoliceAction(r.Context(), store.PoliceActionInput{
			IssueID:    id,
			UserID:     claims.UserID,
			Status:     strings.TrimSpace(req.Status),
			Note:       strings.TrimSpace(req.Note),
			FirRef:     strings.TrimSpace(req.FirRef),
			ScopeLabel: label,
		}); perr == nil {
			policeNotified = true
		}
		// On error the canonical service_status is already set; the police mirror
		// re-applies on the officer's next action.
	}

	// Notify the reporter, and escalate to department leads on a fresh breach.
	if !policeNotified {
		h.emitStatusNotifications(r.Context(), id, claims.UserID, st, ictx, escalated)
	}
	httputil.WriteJSON(w, http.StatusOK, st)
}

// SetStatusAndNotify runs the same store-level status transition as SetStatus's
// HTTP handler above (no police/health-scope handling — callers that need that
// use SetStatus directly), then emits the identical notification set. Exported
// for OfficialHandler.BulkStatus, which loops this per-issue so a bulk action
// notifies exactly like a single POST /issues/{id}/service-status call.
func (h *ServiceHandler) SetStatusAndNotify(ctx context.Context, issueID int, status, note, actorUserID, actorChannel string) (*store.ServiceState, error) {
	st, ictx, escalated, err := h.service.SetStatus(ctx, issueID, status, note, actorUserID, actorChannel)
	if err != nil {
		return nil, err
	}
	h.emitStatusNotifications(ctx, issueID, actorUserID, st, ictx, escalated)
	return st, nil
}

// emitStatusNotifications notifies the reporter of a service-status transition,
// and escalates to the department leads when the transition just crossed the SLA
// deadline for the first time. Shared by the single-issue SetStatus path above and
// the official bulk-status action (see OfficialHandler.BulkStatus) so both surfaces
// emit identical notifications.
func (h *ServiceHandler) emitStatusNotifications(ctx context.Context, issueID int, actorUserID string, st *store.ServiceState, ictx *store.IssueContext, escalated bool) {
	if ictx.ReporterUserID != "" {
		_ = h.notifications.Emit(ctx, store.NotifyInput{
			RecipientID: ictx.ReporterUserID,
			ActorID:     actorUserID,
			Type:        "service_status",
			IssueID:     issueID,
			Title:       serviceStatusTitle(st.ServiceStatus),
			Body:        st.ServiceNote,
			Sensitive:   store.SensitiveCategory(ictx.CategorySlug),
		})
	}
	if escalated && ictx.DepartmentSlug != "" {
		if leads, err := h.officials.DepartmentLeadUserIDs(ctx, ictx.DepartmentSlug); err == nil && len(leads) > 0 {
			_ = h.notifications.EmitMany(ctx, leads, store.NotifyInput{
				ActorID: actorUserID,
				Type:    "sla_breach",
				IssueID: issueID,
				Title:   "Service deadline breached",
				Body:    "A grievance has crossed its Right-to-Service deadline.",
			})
		}
	}
}

// GetStatus returns an issue's service state. (GET /issues/{id}/service-status)
func (h *ServiceHandler) GetStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid issue id")
		return
	}
	st, err := h.service.GetState(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "issue not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not load service status")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, st)
}

type feedbackRequest struct {
	Rating int `json:"rating"`
}

// Feedback records the reporter's satisfaction rating. (POST /issues/{id}/service-feedback)
func (h *ServiceHandler) Feedback(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid issue id")
		return
	}
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	var req feedbackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	st, err := h.service.SubmitFeedback(r.Context(), id, req.Rating, claims.UserID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "issue not found, or you are not its reporter")
			return
		}
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, st)
}

// SweepBreaches flags overdue grievances and notifies department leads. Intended
// for an admin or a scheduled trigger. (POST /admin/service/sweep-breaches)
func (h *ServiceHandler) SweepBreaches(w http.ResponseWriter, r *http.Request) {
	breaches, err := h.service.SweepBreaches(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not sweep breaches")
		return
	}
	for _, b := range breaches {
		if b.ReporterUserID != "" {
			_ = h.notifications.Emit(r.Context(), store.NotifyInput{
				RecipientID: b.ReporterUserID, Type: "sla_breach", IssueID: b.IssueID,
				Title:     "Service deadline passed",
				Body:      "Your grievance has been escalated to the department lead.",
				Sensitive: store.SensitiveCategory(b.CategorySlug),
			})
		}
		if b.DepartmentSlug != "" {
			if leads, err := h.officials.DepartmentLeadUserIDs(r.Context(), b.DepartmentSlug); err == nil && len(leads) > 0 {
				_ = h.notifications.EmitMany(r.Context(), leads, store.NotifyInput{
					Type: "sla_breach", IssueID: b.IssueID,
					Title: "Service deadline breached", Body: "A grievance has crossed its Right-to-Service deadline.",
				})
			}
		}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"escalated": len(breaches)})
}
