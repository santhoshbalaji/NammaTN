package handler

import (
	"math"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/heritagedata"
	"nammatn/backend/internal/httputil"
)

type tripSummary struct {
	Slug    string            `json:"slug"`
	Kind    string            `json:"kind"`
	Title   heritagedata.Text `json:"title"`
	Summary heritagedata.Text `json:"summary"`
	Stops   int               `json:"stops"`
}

type tripStop struct {
	Slug     string             `json:"slug,omitempty"`
	Name     heritagedata.Text  `json:"name"`
	District string             `json:"district,omitempty"`
	Note     heritagedata.Text  `json:"note"`
	Hours    heritagedata.Text  `json:"hours"`
	Station  *heritagedata.Text `json:"station,omitempty"`
	Lat      float64            `json:"latitude,omitempty"`
	Lng      float64            `json:"longitude,omitempty"`
	KmBefore float64            `json:"kmFromPrevious,omitempty"` // straight line
}

func summarise(t heritagedata.Trip) tripSummary {
	return tripSummary{t.Slug, t.Kind, t.Title, t.Summary, len(t.Stops)}
}

func tripStops(t heritagedata.Trip) []tripStop {
	out := make([]tripStop, len(t.Stops))
	var prev *heritagedata.Site
	for i, s := range t.Stops {
		out[i] = tripStop{Slug: s.Slug, Name: s.Name, Note: s.Note}
		site, ok := heritagedata.SiteBySlug(s.Slug)
		if !ok {
			prev = nil
			continue
		}
		visit, station := heritagedata.VisitFor(site.Slug), heritagedata.StationFor(site.Slug, site.Lat, site.Lng)
		out[i].Name = heritagedata.Text{En: site.Name, Ta: site.NameTa}
		out[i].District = site.District
		out[i].Hours = heritagedata.Text{En: visit.Hours, Ta: visit.HoursTa}
		out[i].Station = &heritagedata.Text{En: station.Name, Ta: station.NameTa}
		out[i].Lat, out[i].Lng = site.Lat, site.Lng
		if prev != nil {
			out[i].KmBefore = math.Round(heritagedata.DistanceKm(prev.Lat, prev.Lng, site.Lat, site.Lng)*10) / 10
		}
		prev = &site
	}
	return out
}

// istNow is the current date and time in India, in the form the calendar uses.
func istNow() string {
	return time.Now().In(time.FixedZone("IST", 5*3600+1800)).Format("2006-01-02T15:04")
}

// comingFullMoons and comingDays drop what is already over.
func comingFullMoons(now string) []heritagedata.FullMoon {
	out := []heritagedata.FullMoon{}
	for _, m := range heritagedata.FullMoons {
		if m.End >= now {
			out = append(out, m)
		}
	}
	return out
}

func comingDays(now string) []heritagedata.CalendarDay {
	out := []heritagedata.CalendarDay{}
	for _, d := range heritagedata.Calendar {
		if d.To >= now[:10] {
			out = append(out, d)
		}
	}
	return out
}

// Trips returns the pilgrim circuits and day trips, the coming festival days
// and the coming full moons.
func (h *HeritageHandler) Trips(w http.ResponseWriter, _ *http.Request) {
	trips := make([]tripSummary, len(heritagedata.Trips))
	for i, t := range heritagedata.Trips {
		trips[i] = summarise(t)
	}
	now := istNow()
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"trips": trips, "calendar": comingDays(now), "fullMoons": comingFullMoons(now),
	})
}

// Trip returns one trip with its stops; the girivalam trip has the full moons.
func (h *HeritageHandler) Trip(w http.ResponseWriter, r *http.Request) {
	t, ok := heritagedata.TripBySlug(chi.URLParam(r, "slug"))
	if !ok {
		httputil.WriteError(w, http.StatusNotFound, "trip not found")
		return
	}
	tips := t.Tips
	if tips == nil {
		tips = []heritagedata.Text{}
	}
	out := map[string]any{"slug": t.Slug, "kind": t.Kind, "title": t.Title, "summary": t.Summary, "stops": tripStops(t), "tips": tips}
	if t.Slug == heritagedata.GirivalamTrip {
		out["fullMoons"] = comingFullMoons(istNow())
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}
