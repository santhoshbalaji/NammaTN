package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
	"nammatn/backend/internal/townofficers"
	"nammatn/backend/internal/warddata"
)

// WardHandler answers "who runs my ward now?": the councillor, or the officer
// the Government put in charge once an elected council's term is over.
type WardHandler struct {
	wards    *store.WardStore
	officers *townofficers.Service
	now      func() time.Time
}

func NewWardHandler(wards *store.WardStore) *WardHandler {
	return &WardHandler{wards: wards, officers: townofficers.New(), now: time.Now}
}

// Who holds office in a place.
const (
	chargeCouncil = "council" // the elected council
	chargeOfficer = "officer" // officers named in a government order
	chargeEnded   = "ended"   // the term or the order is over and we know of no new order
	chargeNone    = "none"    // a new town that has not elected a council yet
)

// urbanCharge is who runs a town on day, and until when.
func urbanCharge(b *warddata.Body, day string) (charge, until string) {
	switch {
	case len(b.Wards) == 0:
		return chargeNone, ""
	case warddata.UrbanTermOver(day):
		return chargeEnded, warddata.UrbanTermEnd
	}
	return chargeCouncil, warddata.UrbanTermEnd
}

func ruralCharge(day string) (charge, until string) {
	if warddata.RuralOrderOver(day) {
		return chargeEnded, warddata.RuralOrderTo
	}
	return chargeOfficer, warddata.RuralOrderTo
}

type wardDirectoryPlace struct {
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	NameLocal string `json:"nameLocal"`
	Kind      string `json:"kind"`
	Count     int    `json:"count"` // wards, or village panchayats
}

type wardDirectoryDistrict struct {
	Name      string               `json:"name"`
	NameLocal string               `json:"nameLocal"`
	Places    []wardDirectoryPlace `json:"places"`
}

func wardDirectory() []wardDirectoryDistrict {
	at := map[string]int{}
	out := []wardDirectoryDistrict{}
	add := func(district string, p wardDirectoryPlace) {
		i, ok := at[district]
		if !ok {
			i = len(out)
			at[district] = i
			out = append(out, wardDirectoryDistrict{Name: district, NameLocal: warddata.DistrictTa[district]})
		}
		out[i].Places = append(out[i].Places, p)
	}
	for _, kind := range []string{warddata.Corporation, warddata.Municipality, warddata.TownPanchayat} {
		for _, b := range warddata.Bodies() {
			if b.Kind == kind {
				add(b.District, wardDirectoryPlace{b.Slug, b.Name, b.NameTa, b.Kind, len(b.Wards)})
			}
		}
	}
	for _, u := range warddata.Unions() {
		add(u.District, wardDirectoryPlace{u.Slug, u.Name, u.NameTa, warddata.Union, len(u.Panchayats) + len(u.New)})
	}
	return out
}

// Overview returns who runs towns and villages now, and every place by district.
func (h *WardHandler) Overview(w http.ResponseWriter, _ *http.Request) {
	day := warddata.Today(h.now())
	urban, rural := chargeCouncil, chargeOfficer
	if warddata.UrbanTermOver(day) {
		urban = chargeEnded
	}
	if warddata.RuralOrderOver(day) {
		rural = chargeEnded
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"today": day, "checkedOn": warddata.CheckedOn,
		"urban":     map[string]any{"charge": urban, "from": warddata.UrbanTermStart, "until": warddata.UrbanTermEnd, "actUrl": warddata.ActURL, "resultsUrl": warddata.ResultsURL},
		"rural":     map[string]any{"charge": rural, "from": warddata.RuralOrderFrom, "until": warddata.RuralOrderTo, "order": warddata.RuralOrder},
		"districts": wardDirectory(),
	})
}

const maxWardHits = 12

// Search finds a town, union or village panchayat by name; "madurai 52" also picks the ward.
func (h *WardHandler) Search(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) > 200 {
		httputil.WriteError(w, http.StatusBadRequest, "search text is too long")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"items": warddata.Search(q, maxWardHits)})
}

// Locate finds the place, and the ward when its outline is known, at a point.
// It is a POST so that a reader's position never lands in a log.
func (h *WardHandler) Locate(w http.ResponseWriter, r *http.Request) {
	var req resolveLocationReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Lat < 7 || req.Lat > 15 || req.Lon < 75 || req.Lon > 82 {
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"place": nil})
		return
	}
	p, err := h.wards.Locate(r.Context(), req.Lat, req.Lon)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not find the place")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"place": wardHit(p)})
}

func wardHit(p *store.WardPoint) *warddata.Hit {
	if b, ok := warddata.BodyByLGD(p.BodyLGD); ok {
		hit := &warddata.Hit{Kind: b.Kind, Slug: b.Slug, Name: b.Name, NameTa: b.NameTa, District: b.District}
		// A lake or a split outline ("31_1") has no councillor of its own.
		if no, err := strconv.Atoi(p.Ward); err == nil && b.Ward(no) != nil {
			hit.Ward = no
		}
		return hit
	}
	if u, ok := warddata.UnionOfVillage(p.Village); ok {
		for _, v := range u.Panchayats {
			if v.LGD == p.Village {
				return &warddata.Hit{Kind: "village", Slug: u.Slug, Name: v.Name, District: u.District, Parent: u.Name, ParentTa: u.NameTa, Village: v.LGD}
			}
		}
	}
	return nil
}

type wardRow struct {
	No          int    `json:"no"`
	Name        string `json:"name"`
	Party       string `json:"party"`
	Reservation string `json:"reservation,omitempty"`
	Zone        string `json:"zone,omitempty"`
	Assembly    string `json:"assembly,omitempty"`
	Open        int    `json:"open,omitempty"`
}

type wardVillage struct {
	LGD  int    `json:"lgd,omitempty"`
	Name string `json:"name"`
	New  bool   `json:"isNew,omitempty"`
}

type wardOfficer struct {
	Name      string `json:"name"`
	CheckedOn string `json:"checkedOn"`
	SourceURL string `json:"sourceUrl"`
}

type wardPlace struct {
	Slug          string               `json:"slug"`
	Name          string               `json:"name"`
	NameLocal     string               `json:"nameLocal"`
	Kind          string               `json:"kind"`
	District      string               `json:"district"`
	DistrictLocal string               `json:"districtLocal"`
	DistrictSlug  string               `json:"districtSlug"`
	Today         string               `json:"today"`
	Charge        string               `json:"charge"`
	From          string               `json:"from,omitempty"`
	Until         string               `json:"until,omitempty"`
	Lat           float64              `json:"lat,omitempty"`
	Lng           float64              `json:"lng,omitempty"`
	OpenReports   int                  `json:"openReports"`
	Assemblies    []store.WardAssembly `json:"assemblies"`
	CheckedOn     string               `json:"checkedOn"`

	// Towns and cities.
	Email      string       `json:"email,omitempty"`
	Site       string       `json:"site,omitempty"`
	Officer    *wardOfficer `json:"officer,omitempty"`
	Wards      []wardRow    `json:"wards,omitempty"`
	ActURL     string       `json:"actUrl,omitempty"`
	ResultsURL string       `json:"resultsUrl,omitempty"`

	// Panchayat unions.
	Division   string          `json:"division,omitempty"`
	Order      *warddata.Order `json:"order,omitempty"`
	NewOrder   *warddata.Order `json:"newOrder,omitempty"`
	NewUntil   string          `json:"newUntil,omitempty"`
	NewUnions  []string        `json:"newUnions,omitempty"`
	Panchayats []wardVillage   `json:"panchayats,omitempty"`
}

// Place returns one town, city or panchayat union with everyone in it who holds office.
func (h *WardHandler) Place(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	var (
		out *wardPlace
		err error
	)
	if b, ok := warddata.BodyBySlug(slug); ok {
		out, err = h.body(r.Context(), b)
	} else if u, ok := warddata.UnionBySlug(slug); ok {
		out, err = h.union(r.Context(), u)
	} else {
		httputil.WriteError(w, http.StatusNotFound, "place not found")
		return
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load this place")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

func (h *WardHandler) body(ctx context.Context, b *warddata.Body) (*wardPlace, error) {
	f, err := h.wards.BodyFacts(ctx, b)
	if err != nil {
		return nil, err
	}
	out := &wardPlace{
		Slug: b.Slug, Name: b.Name, NameLocal: b.NameTa, Kind: b.Kind, District: b.District, DistrictLocal: warddata.DistrictTa[b.District], DistrictSlug: warddata.DistrictSlug(b.District),
		Lat: f.Lat, Lng: f.Lng, OpenReports: f.Open, Assemblies: f.Assemblies, CheckedOn: warddata.CheckedOn,
		Email: b.Email, Site: b.Site, Officer: h.officer(ctx, b), ActURL: warddata.ActURL, ResultsURL: warddata.ResultsURL,
	}
	out.Today = warddata.Today(h.now())
	out.Charge, out.Until = urbanCharge(b, out.Today)
	if out.Charge != chargeNone {
		out.From = warddata.UrbanTermStart
	}
	zones := wardZones(f.Wards)
	for _, x := range b.Wards {
		no := strconv.Itoa(x.No)
		out.Wards = append(out.Wards, wardRow{x.No, x.Name, x.Party, x.Reservation, zones[no], f.Wards[no].Assembly, f.Wards[no].Open})
	}
	return out, nil
}

// wardZones keeps the zone names that tell wards apart: some maps repeat the
// town's name, or "Zone 0", on every ward.
func wardZones(wards map[string]store.WardFacts) map[string]string {
	out, seen := map[string]string{}, map[string]bool{}
	for no, w := range wards {
		z := strings.TrimSpace(w.Zone)
		if z != "" && z != "0" && z != "Zone 0" {
			out[no], seen[z] = z, true
		}
	}
	if len(seen) < 2 {
		return nil
	}
	return out
}

// officer names a town panchayat's Executive Officer from the Directorate's
// list, or from our dated copy when the list does not answer in time.
func (h *WardHandler) officer(ctx context.Context, b *warddata.Body) *wardOfficer {
	if b.Source == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
	defer cancel()
	name, at, ok := h.officers.Name(ctx, b.Source)
	day := warddata.Today(at)
	if !ok {
		name, day = b.Officer, warddata.CheckedOn
	}
	if name == "" {
		return nil
	}
	return &wardOfficer{name, day, townofficers.PageURL}
}

func (h *WardHandler) union(ctx context.Context, u *warddata.PanchayatUnion) (*wardPlace, error) {
	f, err := h.wards.UnionFacts(ctx, u)
	if err != nil {
		return nil, err
	}
	out := &wardPlace{
		Slug: u.Slug, Name: u.Name, NameLocal: u.NameTa, Kind: warddata.Union, District: u.District, DistrictLocal: warddata.DistrictTa[u.District], DistrictSlug: warddata.DistrictSlug(u.District),
		From: warddata.RuralOrderFrom, OpenReports: f.Open, Assemblies: f.Assemblies, CheckedOn: warddata.CheckedOn,
		Division: u.Division, Order: &warddata.RuralOrder, NewUnions: warddata.NewUnions[u.District],
	}
	out.Today = warddata.Today(h.now())
	out.Charge, out.Until = ruralCharge(out.Today)
	for _, v := range u.Panchayats {
		out.Panchayats = append(out.Panchayats, wardVillage{LGD: v.LGD, Name: v.Name})
	}
	for _, n := range u.New {
		out.Panchayats = append(out.Panchayats, wardVillage{Name: n, New: true})
	}
	if len(u.New) > 0 {
		out.NewOrder, out.NewUntil = &warddata.NewPanchayatOrder, warddata.NewPanchayatOrderTo
	}
	return out, nil
}
