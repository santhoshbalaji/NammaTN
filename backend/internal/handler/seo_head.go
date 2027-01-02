package handler

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"nammatn/backend/internal/heritagedata"
	"nammatn/backend/internal/store"
	"nammatn/backend/internal/warddata"
)

// seoSource is the data behind the head fragment (store.SEOStore +
// store.PublicDashboardStore in production; a fake in tests). Single-record
// lookups return (nil, nil) when the record does not exist.
type seoSource interface {
	Hospital(ctx context.Context, id int) (*store.SEOHospital, error)
	HospitalTotals(ctx context.Context) (*store.HospitalStats, error)
	Station(ctx context.Context, id int) (*store.SEOStation, error)
	PoliceOffice(ctx context.Context, id int) (*store.SEOPoliceOffice, error)
	District(ctx context.Context, slug string) (*store.SEODistrict, error)
	Heritage(ctx context.Context, slug string) (*store.SEOHeritage, error)
	Department(ctx context.Context, slug string) (*store.SEODepartment, error)
	WaterAsset(ctx context.Context, id int) (*store.SEOWaterAsset, error)
	MineralAsset(ctx context.Context, id int) (*store.SEOMineralAsset, error)
	Substation(ctx context.Context, id int) (*store.SEOSubstation, error)
	Issue(ctx context.Context, id int) (*store.SEOIssue, error)
	Petition(ctx context.Context, id int) (*store.SEOPetition, error)
	TopPetitions(ctx context.Context) ([]store.SEOPetition, error)
	ListAssemblies(ctx context.Context) ([]store.PublicAssemblyRow, error)
	ListMinisters(ctx context.Context) ([]store.PublicMinisterRow, error)
	EnabledPortalSlugs(ctx context.Context) ([]string, error)
}

type seoStores struct {
	*store.SEOStore
	dashboards     *store.PublicDashboardStore
	constituencies *store.ConstituencyStore
}

func (s seoStores) EnabledPortalSlugs(ctx context.Context) ([]string, error) {
	items, err := s.constituencies.ListEnabledPortals(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it.Slug)
	}
	return out, nil
}

func (s seoStores) ListAssemblies(ctx context.Context) ([]store.PublicAssemblyRow, error) {
	return s.dashboards.ListAssemblies(ctx)
}

func (s seoStores) ListMinisters(ctx context.Context) ([]store.PublicMinisterRow, error) {
	return s.dashboards.ListMinisters(ctx)
}

// SEOHeadHandler serves GET /seo/head?<request-uri> (and GET /seo/body, see
// seo_body.go): the per-URL <head>
// fragment nginx SSI-includes into the client-render app shell
// (index.csr.html), so every record page carries its own title, description,
// canonical and hreflang in the raw HTML instead of one shared shell.
//
// The whole query string is the original request URI ("/hospitals/12?lang=ta").
// An empty 204 means "nothing to add" — nginx then outputs the shell's default
// title/description (the SSI stub) — and so does any failure: this endpoint
// must never take a page down or print an error into it.
type SEOHeadHandler struct {
	src  seoSource
	dams seoDamSource
	jobs seoJobSource
	// budget is nil until SetBudget: the pages then have a head and no body.
	budget seoBudgetSource
	base   string
	ttl    time.Duration

	mu    sync.Mutex
	cache map[string]seoCacheEntry
	// Assemblies and ministers resolve from their (small, aggregate) lists.
	lists struct {
		at         time.Time
		assemblies map[string]*store.PublicAssemblyRow
		ministers  map[string]*store.PublicMinisterRow
		portals    map[string]bool // enabled constituency-portal slugs
		portalsAt  time.Time
	}
}

// seoCacheEntry holds both fragments of one URL, so they always agree.
type seoCacheEntry struct {
	head string
	body string // "" for every page without a server-written body
	exp  time.Time
}

const seoCacheMax = 20000

func NewSEOHeadHandler(seo *store.SEOStore, dashboards *store.PublicDashboardStore, constituencies *store.ConstituencyStore) *SEOHeadHandler {
	return newSEOHeadHandler(seoStores{seo, dashboards, constituencies})
}

func newSEOHeadHandler(src seoSource) *SEOHeadHandler {
	base := strings.TrimRight(os.Getenv("PUBLIC_BASE_URL"), "/")
	if base == "" {
		base = "https://nammatn.in"
	}
	return &SEOHeadHandler{src: src, base: base, ttl: 5 * time.Minute, cache: map[string]seoCacheEntry{}}
}

func (h *SEOHeadHandler) Serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	// Constituency-portal hosts: a live (admin-enabled) portal canonicalises to
	// its own subdomain, which the client handles — leave those to it. Any
	// other <slug>.nammatn.in (a seat whose portal is off, or no seat at all)
	// renders the "coming soon" / "not available" page, which the client marks
	// noindex; say so in the raw HTML too, or every made-up subdomain is a
	// crawlable copy of the shell with no canonical.
	if r.Header.Get("X-Portal-Host") == "1" {
		ctx, cancel := context.WithTimeout(r.Context(), 1200*time.Millisecond)
		defer cancel()
		live, err := h.livePortal(ctx, r.Host)
		if err != nil || live {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(renderSEOHead(h.base, *seoNotFound(), false)))
		return
	}
	raw := r.URL.RawQuery
	if raw == "" || len(raw) > 2048 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 1200*time.Millisecond)
	defer cancel()
	e, err := h.fragments(ctx, raw)
	if err != nil || e.head == "" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(e.head))
}

// fragments returns the head and body HTML for a request URI (both "" =
// nothing to add), cached per canonical key.
func (h *SEOHeadHandler) fragments(ctx context.Context, requestURI string) (seoCacheEntry, error) {
	var none seoCacheEntry
	u, err := url.ParseRequestURI(requestURI)
	if err != nil || !strings.HasPrefix(u.Path, "/") {
		return none, nil
	}
	q := u.Query()
	ta := q.Get("lang") == "ta"
	filters := seoCanonicalQuery(q)
	path := u.Path
	if len(path) > 1 {
		path = strings.TrimRight(path, "/")
	}
	// A petition or issue page ignores filters; keeping them out of the key
	// stops made-up query strings from filling the cache with copies of its body.
	if strings.HasPrefix(path, seoPetitionHubPath+"/") || strings.HasPrefix(path, seoIssueHubPath+"/") {
		filters = ""
	}
	key := path + "?" + filters
	if ta {
		key += "&ta"
	}
	now := time.Now()
	h.mu.Lock()
	if e, ok := h.cache[key]; ok && now.Before(e.exp) {
		h.mu.Unlock()
		return e, nil
	}
	h.mu.Unlock()

	page, err := h.resolve(ctx, path, filters, seoI18n{ta: ta})
	if err != nil {
		return none, err
	}
	out := none
	ttl := h.ttl
	if page != nil {
		out.head = renderSEOHead(h.base, *page, ta)
		// A body that cannot be written must not take the title and description with it.
		if out.body, err = renderSEOBody(page); err != nil {
			slog.Error("seo body", "path", path, "error", err)
		}
		if page.NoIndex || page.retry {
			// A record may be created right after a miss — re-check sooner.
			ttl = time.Minute
		}
	}
	out.exp = now.Add(ttl)
	h.mu.Lock()
	if len(h.cache) >= seoCacheMax {
		for k, e := range h.cache {
			if now.After(e.exp) || len(h.cache) >= seoCacheMax {
				delete(h.cache, k)
			}
		}
	}
	h.cache[key] = out
	h.mu.Unlock()
	return out, nil
}

func seoNotFound() *seoPage { return &seoPage{NoIndex: true} }

// seoID parses a numeric record id the way the pages do (Number(param)):
// anything non-numeric is a definite not-found.
func seoID(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

// resolve maps a path to its page metadata; nil means the path is not one
// this endpoint describes (auth-gated pages, unknown URLs). filters is the
// URL's canonical query without lang (seoCanonicalQuery) — only hub pages
// keep it; record pages are canonical without it.
func (h *SEOHeadHandler) resolve(ctx context.Context, path, filters string, l seoI18n) (*seoPage, error) {
	if hub, ok := seoHubs[path]; ok {
		p := &seoPage{Title: l.t(hub.title), Description: l.t(hub.desc), Path: path, Type: "website"}
		if !hub.fixed {
			// The client keeps CANONICAL_PARAMS in the canonical (a filtered
			// hub is its own page), so the raw HTML must say the same.
			p.Query = filters
		}
		// A filtered list is its own page, so the unfiltered list's
		// petitions are only written into the bare hub.
		if path == seoPetitionHubPath && filters == "" {
			h.addPetitionHub(ctx, p, l)
		}
		if path == seoToursPath {
			seoAddTours(h.base, p, l)
		}
		if path == seoVisitPath && filters == "" {
			seoAddTrips(h.base, p, l)
		}
		if path == seoMapPath {
			if q, err := url.ParseQuery(filters); err == nil && q.Get("district") != "" {
				d, err := h.src.District(ctx, warddata.DistrictSlug(q.Get("district")))
				if err != nil {
					return nil, err
				}
				if d != nil {
					seoDistrictMapPage(p, d, l)
				}
			}
		}
		if path == seoWardHubPath && filters == "" {
			seoWardHubBody(p, l)
		}
		if path == seoDamHubPath && filters == "" {
			seoDamHubBody(p, h.damDay(ctx), l)
		}
		if path == seoJobHubPath && filters == "" {
			seoJobHubBody(p, h.jobBoard(ctx), l)
		}
		if path == seoExamHubPath && filters == "" {
			seoExamHubBody(p, l)
		}
		if path == seoBenefitHubPath && filters == "" {
			seoBenefitHubBody(p, l)
		}
		if path == seoAreaPath {
			seoAreaBody(p, l)
		}
		if strings.HasPrefix(path, seoBudgetPrefix) && filters == "" {
			h.addBudgetPage(ctx, p, path, l)
		}
		if path == seoHospitalHubPath && filters == "" {
			h.addHospitalHub(ctx, p, l)
		}
		return p, nil
	}
	if title, ok := seoNoIndexRoutes[path]; ok {
		return &seoPage{Title: l.t(title), NoIndex: true}, nil
	}
	seg := strings.Split(strings.TrimPrefix(path, "/"), "/")
	switch {
	case len(seg) == 3 && seg[0] == "budget" && seg[1] == "demands":
		if seoID(seg[2]) == 0 {
			return seoNotFound(), nil
		}
		return h.seoDemandPage(ctx, seoID(seg[2]), l)
	case len(seg) == 2 && seg[0] == "hospitals":
		id := seoID(seg[1])
		if id == 0 {
			return seoNotFound(), nil
		}
		rec, err := h.src.Hospital(ctx, id)
		if err != nil || rec == nil {
			return seoNotFoundOr(err)
		}
		p := seoHospitalPage(rec, l)
		return &p, nil
	case len(seg) == 3 && seg[0] == "police" && seg[1] == "stations":
		id := seoID(seg[2])
		if id == 0 {
			return seoNotFound(), nil
		}
		rec, err := h.src.Station(ctx, id)
		if err != nil || rec == nil {
			return seoNotFoundOr(err)
		}
		p := seoStationPage(rec, l)
		p.Body = seoStationBody(rec, l)
		return &p, nil
	case len(seg) == 3 && seg[0] == "police" && seg[1] == "structure":
		return seoPoliceStructurePage(seg[2], l), nil
	case len(seg) == 3 && seg[0] == "police" && seg[1] == "offices":
		id := seoID(seg[2])
		if id == 0 {
			return seoNotFound(), nil
		}
		rec, err := h.src.PoliceOffice(ctx, id)
		if err != nil || rec == nil {
			return seoNotFoundOr(err)
		}
		p := seoPoliceOfficePage(rec, l)
		p.Body = seoPoliceOfficeBody(rec, l)
		return &p, nil
	case len(seg) == 2 && seg[0] == "makkal-arangam":
		id := seoPetitionID(seg[1])
		if id == 0 {
			return seoNotFound(), nil
		}
		rec, err := h.src.Petition(ctx, id)
		if err != nil || rec == nil {
			return seoNotFoundOr(err)
		}
		p := seoPetitionPage(h.base, rec, l)
		return &p, nil
	case len(seg) == 2 && seg[0] == "issues":
		id := seoID(seg[1])
		if id == 0 {
			return seoNotFound(), nil
		}
		rec, err := h.src.Issue(ctx, id)
		if err != nil || rec == nil || !rec.IsPublic {
			// Hidden reports answer 404 to the public, so they read as missing.
			return seoNotFoundOr(err)
		}
		p := seoIssuePage(h.base, rec, l)
		return &p, nil
	case len(seg) == 2 && seg[0] == "districts" && seg[1] != "":
		rec, err := h.src.District(ctx, seg[1])
		if err != nil || rec == nil {
			return seoNotFoundOr(err)
		}
		p := seoDistrictPage(rec, l)
		seoDistrictDams(&p, rec.Slug, h.damDay(ctx), damText(damDistrict[rec.Slug], l), l)
		return &p, nil
	case len(seg) == 2 && seg[0] == "heritage" && seg[1] != "":
		rec, err := h.src.Heritage(ctx, seg[1])
		if err != nil || rec == nil {
			return seoNotFoundOr(err)
		}
		p := seoHeritagePage(h.base, rec, l)
		return &p, nil
	case len(seg) == 2 && seg[0] == "visit" && seg[1] != "":
		trip, ok := heritagedata.TripBySlug(seg[1])
		if !ok {
			return seoNotFound(), nil
		}
		p := seoTripPage(h.base, trip, l)
		return &p, nil
	case len(seg) == 2 && seg[0] == "my-ward" && seg[1] != "":
		if p := seoWardPage(seg[1], istNow()[:10], l); p != nil {
			return p, nil
		}
		return seoNotFound(), nil
	case len(seg) == 2 && seg[0] == "jobs" && seg[1] != "":
		if p := seoJobDistrictPage(seg[1], h.jobBoard(ctx), l); p != nil {
			return p, nil
		}
		return seoNotFound(), nil
	case len(seg) == 2 && seg[0] == "exams" && seg[1] != "":
		if p := seoExamPage(seg[1], l); p != nil {
			return p, nil
		}
		return seoNotFound(), nil
	case len(seg) == 2 && seg[0] == "benefits" && seg[1] != "":
		if p := seoBenefitPage(seg[1], l); p != nil {
			return p, nil
		}
		return seoNotFound(), nil
	case len(seg) == 2 && seg[0] == "dams" && seg[1] != "":
		if p := seoDamPage(seg[1], h.damDay(ctx), l); p != nil {
			return p, nil
		}
		return seoNotFound(), nil
	case len(seg) == 2 && seg[0] == "departments" && seg[1] != "":
		rec, err := h.src.Department(ctx, seg[1])
		if err != nil || rec == nil {
			return seoNotFoundOr(err)
		}
		p := seoDepartmentPage(rec, l)
		return &p, nil
	case len(seg) == 3 && seg[0] == "departments" && seg[1] != "" && seg[2] == "dashboard":
		// The dashboard API lower-cases the slug; so does its canonical.
		rec, err := h.src.Department(ctx, strings.ToLower(seg[1]))
		if err != nil || rec == nil {
			return seoNotFoundOr(err)
		}
		p := seoDepartmentDashboardPage(rec, l)
		return &p, nil
	case len(seg) == 3 && seg[0] == "departments" && seg[1] != "" && seg[2] == "budget":
		rec, err := h.src.Department(ctx, strings.ToLower(seg[1]))
		if err != nil || rec == nil {
			return seoNotFoundOr(err)
		}
		p := seoDepartmentBudgetPage(rec, l)
		return &p, nil
	case len(seg) == 2 && seg[0] == "water-resources":
		id := seoID(seg[1])
		if id == 0 {
			return seoNotFound(), nil
		}
		rec, err := h.src.WaterAsset(ctx, id)
		if err != nil || rec == nil {
			return seoNotFoundOr(err)
		}
		p := seoWaterAssetPage(rec, l)
		return &p, nil
	case len(seg) == 3 && seg[0] == "natural-resources" && seg[1] == "assets":
		id := seoID(seg[2])
		if id == 0 {
			return seoNotFound(), nil
		}
		rec, err := h.src.MineralAsset(ctx, id)
		if err != nil || rec == nil {
			return seoNotFoundOr(err)
		}
		p := seoMineralAssetPage(rec, l)
		return &p, nil
	case len(seg) == 3 && seg[0] == "energy" && seg[1] == "substations":
		id := seoID(seg[2])
		if id == 0 {
			return seoNotFound(), nil
		}
		rec, err := h.src.Substation(ctx, id)
		if err != nil || rec == nil {
			return seoNotFoundOr(err)
		}
		p := seoSubstationPage(rec, l)
		p.Body = seoSubstationBody(rec, l)
		return &p, nil
	case len(seg) == 2 && seg[0] == "assemblies" && seg[1] != "":
		a, _, err := h.lookupLists(ctx)
		if err != nil {
			return nil, err
		}
		rec, ok := a[seg[1]]
		if !ok {
			return seoNotFound(), nil
		}
		p := seoAssemblyPage(rec, l)
		return &p, nil
	case len(seg) == 3 && seg[0] == "government" && seg[1] == "ministers" && seg[2] != "":
		_, m, err := h.lookupLists(ctx)
		if err != nil {
			return nil, err
		}
		rec, ok := m[seg[2]]
		if !ok {
			return seoNotFound(), nil
		}
		p := seoMinisterPage(rec, l)
		return &p, nil
	}
	return nil, nil
}

func seoNotFoundOr(err error) (*seoPage, error) {
	if err != nil {
		return nil, err
	}
	return seoNotFound(), nil
}

// lookupLists returns the assembly and minister lists keyed by slug, refreshed
// at most once per TTL (one aggregate query each, shared by all ~250 pages).
func (h *SEOHeadHandler) lookupLists(ctx context.Context) (map[string]*store.PublicAssemblyRow, map[string]*store.PublicMinisterRow, error) {
	h.mu.Lock()
	if h.lists.assemblies != nil && time.Since(h.lists.at) < h.ttl {
		a, m := h.lists.assemblies, h.lists.ministers
		h.mu.Unlock()
		return a, m, nil
	}
	h.mu.Unlock()
	assemblies, err := h.src.ListAssemblies(ctx)
	if err != nil {
		return nil, nil, err
	}
	ministers, err := h.src.ListMinisters(ctx)
	if err != nil {
		return nil, nil, err
	}
	a := make(map[string]*store.PublicAssemblyRow, len(assemblies))
	for i := range assemblies {
		if assemblies[i].Slug != "" {
			a[assemblies[i].Slug] = &assemblies[i]
		}
	}
	m := make(map[string]*store.PublicMinisterRow, len(ministers))
	for i := range ministers {
		if ministers[i].Slug != "" {
			m[ministers[i].Slug] = &ministers[i]
		}
	}
	h.mu.Lock()
	h.lists.at, h.lists.assemblies, h.lists.ministers = time.Now(), a, m
	h.mu.Unlock()
	return a, m, nil
}

// livePortal reports whether host (perambur.nammatn.in) is an admin-enabled
// constituency portal. The enabled set is one small query, refreshed at most
// once per TTL.
func (h *SEOHeadHandler) livePortal(ctx context.Context, host string) (bool, error) {
	label := strings.ToLower(host)
	if i := strings.IndexByte(label, ':'); i >= 0 {
		label = label[:i]
	}
	if i := strings.IndexByte(label, '.'); i >= 0 {
		label = label[:i]
	}
	h.mu.Lock()
	if h.lists.portals != nil && time.Since(h.lists.portalsAt) < h.ttl {
		live := h.lists.portals[label]
		h.mu.Unlock()
		return live, nil
	}
	h.mu.Unlock()
	slugs, err := h.src.EnabledPortalSlugs(ctx)
	if err != nil {
		return false, err
	}
	set := make(map[string]bool, len(slugs))
	for _, s := range slugs {
		set[strings.ToLower(s)] = true
	}
	h.mu.Lock()
	h.lists.portalsAt, h.lists.portals = time.Now(), set
	h.mu.Unlock()
	return set[label], nil
}
