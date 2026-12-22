package handler

import (
	"log"
	"math"
	"net/http"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/damdata"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
	"nammatn/backend/internal/warddata"
)

// DamHandler serves the daily dam levels.
type DamHandler struct{ dams *store.DamStore }

func NewDamHandler(dams *store.DamStore) *DamHandler { return &DamHandler{dams: dams} }

type damRow struct {
	Slug          string         `json:"slug"`
	Name          damdata.Text   `json:"name"`
	Kind          string         `json:"kind"`
	District      damdata.Text   `json:"district"`
	DistrictSlug  string         `json:"districtSlug"`
	River         string         `json:"river"`
	RiverName     damdata.Text   `json:"riverName"`
	Kerala        bool           `json:"kerala,omitempty"`
	*damRowLevels `json:"level"` // null when the report has left it out for a week
}

type damRowLevels struct {
	Day          string   `json:"day"`
	LevelFt      float64  `json:"levelFt"`
	FullFt       float64  `json:"fullFt,omitempty"`
	StorageMcft  float64  `json:"storageMcft"`
	CapacityMcft float64  `json:"capacityMcft"`
	Pct          float64  `json:"pct"`
	ChangeFt     *float64 `json:"changeFt,omitempty"`
	LastYear     *float64 `json:"lastYear,omitempty"`
}

// damDistrict names a dam's district by its slug.
var damDistrict = func() map[string]damdata.Text {
	m := map[string]damdata.Text{}
	for name, ta := range warddata.DistrictTa {
		m[warddata.DistrictSlug(name)] = damdata.Text{En: name, Ta: ta}
	}
	return m
}()

func round(v float64, places int) float64 {
	p := math.Pow10(places)
	return math.Round(v*p) / p
}

func roundPtr(v *float64, places int) *float64 {
	if v == nil {
		return nil
	}
	r := round(*v, places)
	return &r
}

func damRowOf(e *damdata.Entry, day *store.DamDay) damRow {
	row := damRow{
		Slug: e.Slug, Name: e.FullName(), Kind: e.Kind, District: damDistrict[e.District], DistrictSlug: e.District,
		River: e.River, RiverName: damdata.Rivers[e.River], Kerala: e.Kerala,
	}
	if day == nil {
		return row
	}
	if l := day.Dams[e.Slug]; l != nil {
		row.damRowLevels = &damRowLevels{
			Day: l.Day, LevelFt: round(l.LevelFt, 2), FullFt: l.FullFt, StorageMcft: round(l.StorageMcft, 1), CapacityMcft: l.CapacityMcft,
			Pct: round(l.Pct, 1), ChangeFt: roundPtr(l.ChangeFt, 2), LastYear: roundPtr(l.LastYear, 1),
		}
	}
	return row
}

// damTotals is all the water in the listed dams, now and a year ago.
type damTotals struct {
	StorageMcft  float64  `json:"storageMcft"`
	CapacityMcft float64  `json:"capacityMcft"`
	Pct          float64  `json:"pct"`
	LastYear     *float64 `json:"lastYear,omitempty"`
}

// damSum adds up the dams. The year before counts only when at least nine in
// ten dams (by size) have a reading then; dams without one are left out of it.
func damSum(rows []damRow) *damTotals {
	var t damTotals
	var before, beforeCap float64
	for _, r := range rows {
		if r.damRowLevels == nil {
			continue
		}
		t.StorageMcft += r.StorageMcft
		t.CapacityMcft += r.CapacityMcft
		if r.LastYear != nil {
			before += *r.LastYear / 100 * r.CapacityMcft
			beforeCap += r.CapacityMcft
		}
	}
	if t.CapacityMcft == 0 {
		return nil
	}
	t.Pct = round(100*t.StorageMcft/t.CapacityMcft, 1)
	if beforeCap >= 0.9*t.CapacityMcft {
		v := round(100*before/beforeCap, 1)
		t.LastYear = &v
	}
	t.StorageMcft = round(t.StorageMcft, 0)
	return &t
}

func (h *DamHandler) latest(r *http.Request) *store.DamDay {
	day, err := h.dams.Latest(r.Context())
	if err != nil {
		log.Printf("dam levels: %v", err)
	}
	return day
}

// List returns every dam with its newest level.
func (h *DamHandler) List(w http.ResponseWriter, r *http.Request) {
	day := h.latest(r)
	if day == nil {
		httputil.WriteError(w, http.StatusServiceUnavailable, "the dam levels are not available now")
		return
	}
	rows := make([]damRow, len(damdata.Dams))
	for i := range damdata.Dams {
		rows[i] = damRowOf(&damdata.Dams[i], day)
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"day": day.Day, "today": istNow()[:10], "dams": rows, "total": damSum(rows),
		"rivers": damRivers(), "sourceUrl": damSourceURL(day.Day),
	})
}

type damRiver struct {
	Key  string       `json:"key"`
	Name damdata.Text `json:"name"`
}

func damRivers() []damRiver {
	out := make([]damRiver, len(damdata.RiverOrder))
	for i, k := range damdata.RiverOrder {
		out[i] = damRiver{k, damdata.Rivers[k]}
	}
	return out
}

// Get returns one dam with its readings since January 2025.
func (h *DamHandler) Get(w http.ResponseWriter, r *http.Request) {
	e := damdata.BySlug(chi.URLParam(r, "slug"))
	if e == nil {
		httputil.WriteError(w, http.StatusNotFound, "dam not found")
		return
	}
	history, err := h.dams.History(r.Context(), e.Slug, damdata.FirstDay)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load the dam")
		return
	}
	day := h.latest(r)
	out := map[string]any{"dam": damRowOf(e, day), "today": istNow()[:10], "history": history}
	near := []damRow{}
	for _, o := range damdata.OfDistrict(e.District) {
		if o != e {
			near = append(near, damRowOf(o, day))
		}
	}
	out["nearby"] = near
	if day != nil {
		out["sourceUrl"] = damSourceURL(day.Day)
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}
