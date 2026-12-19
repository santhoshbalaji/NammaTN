package handler

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"strings"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// OpenDataHandler serves the public open-data exports (CSV + GeoJSON) that back
// the /open-data page. Everything here is built from the same public,
// already-anonymous issue data the citizen map shows — private reports
// (is_public=false, e.g. women-safety) are excluded by the underlying store
// queries, so no sensitive record can leak through an export.
type OpenDataHandler struct {
	issues       *store.IssueStore
	transparency *store.BudgetTransparencyStore
}

func NewOpenDataHandler(issues *store.IssueStore, transparency ...*store.BudgetTransparencyStore) *OpenDataHandler {
	h := &OpenDataHandler{issues: issues}
	if len(transparency) > 0 {
		h.transparency = transparency[0]
	}
	return h
}

func (h *OpenDataHandler) SetBudgetTransparency(transparency *store.BudgetTransparencyStore) {
	h.transparency = transparency
}

// downloadHeaders sets the content type, a download filename, and a short CDN
// cache window (the data changes slowly and is fully public).
func downloadHeaders(w http.ResponseWriter, contentType, filename string) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", "attachment; filename=\""+filename+"\"")
	w.Header().Set("Cache-Control", "public, max-age=300")
}

// IssuesCSV exports every public, locatable issue as CSV.
func (h *OpenDataHandler) IssuesCSV(w http.ResponseWriter, r *http.Request) {
	points, err := h.issues.Points(r.Context(), store.IssueFilter{})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not export issues")
		return
	}
	downloadHeaders(w, "text/csv; charset=utf-8", "nammatn-issues.csv")
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{
		"id", "title", "status", "severity", "category_slug", "category_name",
		"district", "assembly_constituency", "latitude", "longitude", "approximate_location",
	})
	for _, p := range points {
		_ = cw.Write([]string{
			strconv.Itoa(p.ID), p.Title, p.Status, p.Severity, p.CategorySlug, p.CategoryName,
			p.DistrictName, p.AcName,
			strconv.FormatFloat(p.Latitude, 'f', 6, 64),
			strconv.FormatFloat(p.Longitude, 'f', 6, 64),
			strconv.FormatBool(p.Approximate),
		})
	}
	cw.Flush()
}

// IssuesGeoJSON exports the same public issues as a GeoJSON FeatureCollection
// (directly loadable in QGIS, Leaflet, Mapbox, etc.).
func (h *OpenDataHandler) IssuesGeoJSON(w http.ResponseWriter, r *http.Request) {
	points, err := h.issues.Points(r.Context(), store.IssueFilter{})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not export issues")
		return
	}
	features := make([]map[string]any, 0, len(points))
	for _, p := range points {
		features = append(features, map[string]any{
			"type": "Feature",
			"geometry": map[string]any{
				"type":        "Point",
				"coordinates": []float64{p.Longitude, p.Latitude},
			},
			"properties": map[string]any{
				"id":           p.ID,
				"title":        p.Title,
				"status":       p.Status,
				"severity":     p.Severity,
				"category":     p.CategorySlug,
				"categoryName": p.CategoryName,
				"district":     p.DistrictName,
				"constituency": p.AcName,
				"approximate":  p.Approximate,
			},
		})
	}
	downloadHeaders(w, "application/geo+json; charset=utf-8", "nammatn-issues.geojson")
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"type":     "FeatureCollection",
		"features": features,
	})
}

// SummaryCSV exports the state-wide grievance counts by category as CSV.
func (h *OpenDataHandler) SummaryCSV(w http.ResponseWriter, r *http.Request) {
	summary, err := h.issues.Summary(r.Context(), 0, 0)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not export summary")
		return
	}
	downloadHeaders(w, "text/csv; charset=utf-8", "nammatn-issues-summary.csv")
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"category_slug", "category_name", "count"})
	for _, c := range summary.ByCategory {
		_ = cw.Write([]string{c.Slug, c.Name, strconv.Itoa(c.Count)})
	}
	// A totals row makes the file self-describing without a join.
	_ = cw.Write([]string{"_total", "All categories", strconv.Itoa(summary.Total)})
	cw.Flush()
}

// BudgetJSON publishes the complete source-linked budget transparency payload.
func (h *OpenDataHandler) BudgetJSON(w http.ResponseWriter, r *http.Request) {
	if h.transparency == nil {
		httputil.WriteError(w, http.StatusServiceUnavailable, "budget export is not configured")
		return
	}
	v, err := h.transparency.Transparency(r.Context(), r.URL.Query().Get("year"))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not export budget")
		return
	}
	downloadHeaders(w, "application/json; charset=utf-8", "nammatn-budget.json")
	httputil.WriteJSON(w, http.StatusOK, v)
}

// BudgetCSV is a flat demand-level export. Combined parent allocations are
// repeated with an explicit scope field so downstream users cannot accidentally
// sum them as independent totals.
func (h *OpenDataHandler) BudgetCSV(w http.ResponseWriter, r *http.Request) {
	if h.transparency == nil {
		httputil.WriteError(w, http.StatusServiceUnavailable, "budget export is not configured")
		return
	}
	year := r.URL.Query().Get("year")
	v, err := h.transparency.ListDemands(r.Context(), year, store.DemandBookVersion(year), r.URL.Query().Get("department"))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not export budget demands")
		return
	}
	downloadHeaders(w, "text/csv; charset=utf-8", "nammatn-budget-demands.csv")
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"fiscal_year", "version", "demand_no", "demand_title", "department_slug", "department_name", "allocation_cr", "allocation_scope", "scope_note", "coverage_status", "nammatn_module_coverage", "data_completeness_status", "source_publication", "source_url"})
	for _, d := range v {
		allocation := ""
		if d.Allocation != nil {
			allocation = strconv.FormatFloat(*d.Allocation, 'f', 2, 64)
		}
		_ = cw.Write([]string{d.FiscalYear, d.Version, strconv.Itoa(d.DemandNo), d.DemandTitle, d.DepartmentSlug, d.DepartmentName, allocation, d.AllocationScope, d.ScopeNote, d.CoverageStatus, d.NammatnModuleCoverage, d.DataCompletenessStatus, d.SourcePublication, d.SourceURL})
	}
	cw.Flush()
}

// AnnouncementsCSV publishes the district-enriched speech registry.
func (h *OpenDataHandler) AnnouncementsCSV(w http.ResponseWriter, r *http.Request) {
	if h.transparency == nil {
		httputil.WriteError(w, http.StatusServiceUnavailable, "budget export is not configured")
		return
	}
	v, err := h.transparency.ListAnnouncements(r.Context(), r.URL.Query().Get("year"), r.URL.Query().Get("department"), r.URL.Query().Get("status"))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not export announcements")
		return
	}
	downloadHeaders(w, "text/csv; charset=utf-8", "nammatn-budget-announcements.csv")
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"registry_id", "fiscal_year", "department_slug", "demand_no", "title", "rbe_amount_cr", "total_project_cost_cr", "amount_type", "amount_purpose", "funding_source", "funding_status", "programme_period", "current_year_provision_cr", "non_additive", "reconciliation_status", "reconciliation_note", "parent_registry_id", "component_type", "target_scope", "geography", "district_slug", "district_slugs", "district_allocation_cr", "district_amount_type", "district_mapping_note", "geography_scope", "type", "status", "speech_reference", "source_url"})
	for _, a := range v {
		rbe, total, currentYear, demand, districtAllocation := "", "", "", "", ""
		if a.RBEAmount != nil {
			rbe = strconv.FormatFloat(*a.RBEAmount, 'f', 2, 64)
		}
		if a.TotalProjectCost != nil {
			total = strconv.FormatFloat(*a.TotalProjectCost, 'f', 2, 64)
		}
		if a.CurrentYearProvision != nil {
			currentYear = strconv.FormatFloat(*a.CurrentYearProvision, 'f', 2, 64)
		}
		if a.DemandNo != nil {
			demand = strconv.Itoa(*a.DemandNo)
		}
		if a.DistrictAllocation != nil {
			districtAllocation = strconv.FormatFloat(*a.DistrictAllocation, 'f', 2, 64)
		}
		_ = cw.Write([]string{a.RegistryID, a.FiscalYear, a.DepartmentSlug, demand, a.Title, rbe, total, a.AmountType, a.AmountPurpose, a.FundingSource, a.FundingStatus, a.ProgrammePeriod, currentYear, strconv.FormatBool(a.NonAdditive), a.ReconciliationStatus, a.ReconciliationNote, a.ParentRegistryID, a.ComponentType, a.TargetScope, a.Geography, a.DistrictSlug, strings.Join(a.DistrictSlugs, "|"), districtAllocation, a.DistrictAmountType, a.DistrictMappingNote, a.GeographyScope, a.AnnouncementType, a.DeliveryStatus, a.SpeechReference, a.SourceURL})
	}
	cw.Flush()
}

// WorksGeoJSON is directly consumable by QGIS/Leaflet. Source-catalogued rows
// without coordinates remain in the properties list but do not become fake map
// points.
func (h *OpenDataHandler) WorksGeoJSON(w http.ResponseWriter, r *http.Request) {
	if h.transparency == nil {
		httputil.WriteError(w, http.StatusServiceUnavailable, "budget export is not configured")
		return
	}
	v, err := h.transparency.ListWorks(r.Context(), r.URL.Query().Get("year"), r.URL.Query().Get("district"), r.URL.Query().Get("publication"))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not export works")
		return
	}
	features := make([]map[string]any, 0)
	for _, work := range v {
		if work.Latitude == nil || work.Longitude == nil {
			continue
		}
		features = append(features, map[string]any{"type": "Feature", "geometry": map[string]any{"type": "Point", "coordinates": []float64{*work.Longitude, *work.Latitude}}, "properties": map[string]any{"workId": work.WorkID, "publicationNo": work.PublicationNo, "title": work.Title, "department": work.DepartmentName, "status": work.Status, "dataStatus": work.DataStatus, "sourceUrl": work.SourceURL}})
	}
	downloadHeaders(w, "application/geo+json; charset=utf-8", "nammatn-budget-works.geojson")
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"type": "FeatureCollection", "features": features})
}
