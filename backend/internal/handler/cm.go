package handler

import (
	"net/http"
	"sort"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// CMHandler serves the restricted Chief-Minister / ministers governance
// dashboard: deeper budget variance, fiscal ratios and grievance-SLA health that
// are NOT surfaced on the public dashboard. Gated by the 'cm_dashboard' role.
type CMHandler struct {
	budget  *store.BudgetStore
	service *store.ServiceStore
}

func NewCMHandler(budget *store.BudgetStore, service *store.ServiceStore) *CMHandler {
	return &CMHandler{budget: budget, service: service}
}

type cmDeptVariance struct {
	DepartmentSlug string  `json:"departmentSlug"`
	DepartmentName string  `json:"departmentName"`
	Allocated      float64 `json:"allocated"`
	SpentToDate    float64 `json:"spentToDate"`
	Utilisation    float64 `json:"utilisation"`
	Flag           string  `json:"flag"` // underspend | overspend | on_track
}

type cmFiscal struct {
	RevenueReceipts      float64 `json:"revenueReceipts"`
	TotalOutlay          float64 `json:"totalOutlay"`
	StateLoan            float64 `json:"stateLoan"`
	ConsolidatedSpent    float64 `json:"consolidatedSpent"`
	Utilisation          float64 `json:"utilisation"`
	RevenueDeficit       float64 `json:"revenueDeficit"`
	FiscalDeficit        float64 `json:"fiscalDeficit"`
	OutstandingDebt      float64 `json:"outstandingDebt"`
	DebtToGSDPPct        float64 `json:"debtToGsdpPct"`
	FiscalDeficitGSDPPct float64 `json:"fiscalDeficitToGsdpPct"`
}

// Overview returns the restricted CM/ministers governance dashboard.
// (GET /admin/cm/overview)
func (h *CMHandler) Overview(w http.ResponseWriter, r *http.Request) {
	fy, err := currentBudgetYear(r.Context(), h.budget)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not resolve fiscal year")
		return
	}
	ov, err := h.budget.Overview(r.Context(), fy)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load budget")
		return
	}
	sla, err := h.service.SLASummary(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load service summary")
		return
	}

	fiscal := cmFiscal{
		RevenueReceipts:   ov.RevenueReceipts,
		TotalOutlay:       ov.TotalOutlay,
		StateLoan:         ov.StateLoan,
		ConsolidatedSpent: ov.ConsolidatedSpent,
		Utilisation:       ov.Utilisation,
		RevenueDeficit:    ov.RevenueDeficit,
		FiscalDeficit:     ov.FiscalDeficit,
	}
	if ov.State != nil {
		fiscal.OutstandingDebt = ov.State.OutstandingDebt
		if ov.State.GSDP > 0 {
			fiscal.DebtToGSDPPct = ov.State.OutstandingDebt * 100 / ov.State.GSDP
			fiscal.FiscalDeficitGSDPPct = ov.FiscalDeficit * 100 / ov.State.GSDP
		}
	}

	variance := make([]cmDeptVariance, 0, len(ov.Departments))
	for _, d := range ov.Departments {
		flag := "on_track"
		if d.Allocated > 0 {
			if d.Utilisation > 100 {
				flag = "overspend"
			} else if d.Utilisation < 40 {
				flag = "underspend"
			}
		}
		variance = append(variance, cmDeptVariance{
			DepartmentSlug: d.DepartmentSlug, DepartmentName: d.DepartmentName,
			Allocated: d.Allocated, SpentToDate: d.SpentToDate, Utilisation: d.Utilisation, Flag: flag,
		})
	}
	laggards := append([]cmDeptVariance(nil), variance...)
	sort.Slice(laggards, func(i, j int) bool { return laggards[i].Utilisation < laggards[j].Utilisation })
	if len(laggards) > 5 {
		laggards = laggards[:5]
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"fiscalYear":  fy,
		"fiscal":      fiscal,
		"departments": variance,
		"laggards":    laggards,
		"sla":         sla,
	})
}
