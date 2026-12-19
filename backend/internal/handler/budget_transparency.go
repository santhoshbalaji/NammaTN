package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"nammatn/backend/internal/budgetyear"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// BudgetTransparencyHandler serves the source-linked RBE/IBE explorer and the
// budget-to-delivery layer. These are public, read-only projections; official
// expenditure actuals remain in BudgetHandler's live ledger.
type BudgetTransparencyHandler struct {
	transparency *store.BudgetTransparencyStore
	budget       *store.BudgetStore
}

func NewBudgetTransparencyHandler(transparency *store.BudgetTransparencyStore, budget *store.BudgetStore) *BudgetTransparencyHandler {
	return &BudgetTransparencyHandler{transparency: transparency, budget: budget}
}

func (h *BudgetTransparencyHandler) year(r *http.Request) string {
	return requestedOrCurrentYear(r, h.budget)
}

// requestedOrCurrentYear is ?year= when given, else the current budget year
// (currentBudgetYear). If the published years cannot be read, the running
// financial year is used rather than failing a public read.
func requestedOrCurrentYear(r *http.Request, budget *store.BudgetStore) string {
	if fy := strings.TrimSpace(r.URL.Query().Get("year")); fy != "" {
		return fy
	}
	if budget != nil {
		if fy, err := currentBudgetYear(r.Context(), budget); err == nil {
			return fy
		} else {
			log.Printf("budget: current year: %v", err)
		}
	}
	return budgetyear.Running(time.Now())
}

func (h *BudgetTransparencyHandler) Transparency(w http.ResponseWriter, r *http.Request) {
	v, err := h.transparency.Transparency(r.Context(), h.year(r))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load budget transparency")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, v)
}

func (h *BudgetTransparencyHandler) Sources(w http.ResponseWriter, r *http.Request) {
	v, err := h.transparency.ListSources(r.Context(), h.year(r), r.URL.Query().Get("version"))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load budget sources")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, v)
}

func (h *BudgetTransparencyHandler) Demands(w http.ResponseWriter, r *http.Request) {
	v, err := h.transparency.ListDemands(r.Context(), h.year(r), r.URL.Query().Get("version"), r.URL.Query().Get("department"))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load budget demands")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, v)
}

func (h *BudgetTransparencyHandler) Announcements(w http.ResponseWriter, r *http.Request) {
	v, err := h.transparency.ListAnnouncements(r.Context(), h.year(r), r.URL.Query().Get("department"), r.URL.Query().Get("status"), r.URL.Query().Get("district"), r.URL.Query().Get("scope"))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load budget announcements")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, v)
}

func (h *BudgetTransparencyHandler) Works(w http.ResponseWriter, r *http.Request) {
	v, err := h.transparency.ListWorks(r.Context(), h.year(r), r.URL.Query().Get("district"), r.URL.Query().Get("publication"))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load budget works")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, v)
}

func (h *BudgetTransparencyHandler) Delivery(w http.ResponseWriter, r *http.Request) {
	v, err := h.transparency.ListDelivery(r.Context(), h.year(r), r.URL.Query().Get("department"))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load budget delivery")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, v)
}

func (h *BudgetTransparencyHandler) Districts(w http.ResponseWriter, r *http.Request) {
	v, err := h.transparency.ListDistricts(r.Context(), h.year(r))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load district budget summaries")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, v)
}

func (h *BudgetTransparencyHandler) District(w http.ResponseWriter, r *http.Request) {
	v, err := h.transparency.District(r.Context(), h.year(r), chi.URLParam(r, "slug"))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "no budget transparency for this district")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not load district budget")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, v)
}

// Demand returns one demand for grants with its heads of department and major
// heads from the official demand book.
func (h *BudgetTransparencyHandler) Demand(w http.ResponseWriter, r *http.Request) {
	no, err := strconv.Atoi(chi.URLParam(r, "demandNo"))
	if err != nil || no < 1 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid demand number")
		return
	}
	v, err := h.transparency.DemandDetail(r.Context(), h.year(r), no)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "no such demand for this year")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not load demand")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, v)
}

// MonthlyActuals returns CAG's monthly receipts and expenditure for the year.
func (h *BudgetTransparencyHandler) MonthlyActuals(w http.ResponseWriter, r *http.Request) {
	v, err := h.transparency.MonthlyActuals(r.Context(), h.year(r))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load monthly actuals")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, v)
}

// BudgetJSON is a stable machine-readable alias for the transparency payload.
func (h *BudgetTransparencyHandler) BudgetJSON(w http.ResponseWriter, r *http.Request) {
	year := h.year(r)
	v, err := h.transparency.Transparency(r.Context(), year)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not export budget data")
		return
	}
	filenameYear := strings.NewReplacer("/", "-", "\\", "-", `"`, "").Replace(year)
	w.Header().Set("Content-Disposition", `attachment; filename="nammatn-budget-`+filenameYear+`.json"`)
	httputil.WriteJSON(w, http.StatusOK, v)
}
