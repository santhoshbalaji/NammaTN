package handler

import (
	"context"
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
	Days    int               `json:"days"`
	For     []string          `json:"for"`
	Title   heritagedata.Text `json:"title"`
	Summary heritagedata.Text `json:"summary"`
	Stops   int               `json:"stops"`
	Points  [][2]float64      `json:"points"` // latitude and longitude of each stop we have a place for
}

// tour is one government tour as the page shows it; the fare comes separately.
type tour struct {
	ID       string            `json:"id"`
	Operator string            `json:"operator"`
	Title    heritagedata.Text `json:"title"`
	Route    heritagedata.Text `json:"route"`
	When     heritagedata.Text `json:"when"`
	From     []tourCity        `json:"from"`
	Days     int               `json:"days"`
	For      []string          `json:"for"`
	Trip     string            `json:"trip,omitempty"`
	URL      string            `json:"url"`
}

type tourCity struct {
	ID string `json:"id"`
	heritagedata.Text
}

// shownTours leaves out seasonal tours that are over; today is YYYY-MM-DD.
func shownTours(list []heritagedata.Tour, today string) []tour {
	out := []tour{}
	for _, t := range list {
		if t.Until == "" || t.Until >= today {
			from := make([]tourCity, len(t.From))
			for i, id := range t.From {
				from[i] = tourCity{id, heritagedata.TourCities[id]}
			}
			out = append(out, tour{t.ID(), t.Operator, t.Title, t.Route, t.When, from, t.Days, t.For, t.Trip, t.URL()})
		}
	}
	return out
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
	points := [][2]float64{}
	for _, s := range t.Stops {
		if site, ok := heritagedata.SiteBySlug(s.Slug); ok {
			points = append(points, [2]float64{site.Lat, site.Lng})
		}
	}
	return tripSummary{t.Slug, t.Kind, t.Days, t.For, t.Title, t.Summary, len(t.Stops), points}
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
	now := istNow()
	out := map[string]any{
		"slug": t.Slug, "kind": t.Kind, "days": t.Days, "for": t.For, "title": t.Title, "summary": t.Summary,
		"stops": tripStops(t), "tips": tips, "tours": shownTours(heritagedata.ToursForTrip(t.Slug), now[:10]),
	}
	if t.Slug == heritagedata.GirivalamTrip {
		out["fullMoons"] = comingFullMoons(now)
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

// Tours returns the tours sold by government operators within Tamil Nadu;
// ?place= keeps those that stop at one place.
func (h *HeritageHandler) Tours(w http.ResponseWriter, r *http.Request) {
	list := heritagedata.Tours
	if place := r.URL.Query().Get("place"); place != "" {
		list = heritagedata.ToursForPlace(place)
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"tours": shownTours(list, istNow()[:10]), "checkedOn": heritagedata.ToursCheckedOn,
	})
}

// TourFares returns what the operators charge now, read from their own sites.
func (h *HeritageHandler) TourFares(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	httputil.WriteJSON(w, http.StatusOK, h.fares.Get(ctx))
}
