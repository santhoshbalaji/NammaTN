package handler

import (
	"net/http"
	"time"

	"nammatn/backend/internal/budgetwatch"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// BudgetWatchHandler serves the admin rollover page: what the budget watcher
// has found for the next budget year. Read-only apart from "check now".
type BudgetWatchHandler struct {
	progress *store.ProgressStore
	watcher  *budgetwatch.Watcher
	// scheduled reports whether the automatic poller is on (BUDGET_WATCH_ENABLED).
	scheduled bool
}

func NewBudgetWatchHandler(progress *store.ProgressStore, watcher *budgetwatch.Watcher, scheduled bool) *BudgetWatchHandler {
	return &BudgetWatchHandler{progress: progress, watcher: watcher, scheduled: scheduled}
}

// Status (GET /admin/budget-rollover, admin): per-dataset state and sources.
func (h *BudgetWatchHandler) Status(w http.ResponseWriter, r *http.Request) {
	targets, err := budgetwatch.TargetsAt(time.Now())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not work out the watched year")
		return
	}
	docs, err := h.progress.BudgetWatchDocuments(r.Context(), []string{targets.Budget, targets.CAG, targets.RBI})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load the documents")
		return
	}
	sources, err := h.progress.BudgetWatchSources(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load sources")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"targetYear": targets.Budget,
		"scheduled":  h.scheduled,
		"running":    h.watcher.Running(),
		"datasets":   budgetwatch.Summaries(targets, docs),
		"sources":    sources,
	})
}

// RunNow (POST /admin/budget-rollover/run, admin, rate-limited): check the
// sources now. Runs in the background; one at a time.
func (h *BudgetWatchHandler) RunNow(w http.ResponseWriter, _ *http.Request) {
	if !h.watcher.Start(30 * time.Minute) {
		httputil.WriteError(w, http.StatusConflict, "a check is already running")
		return
	}
	httputil.WriteJSON(w, http.StatusAccepted, map[string]string{"status": "started"})
}
