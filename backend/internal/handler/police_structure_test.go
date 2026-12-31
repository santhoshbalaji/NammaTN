package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/policedata"
	"nammatn/backend/internal/store"
)

func TestStructureSource(t *testing.T) {
	s, err := policedata.Structure()
	if err != nil {
		t.Fatal(err)
	}
	src := structureSource(s)
	if src.NoteYear != "2026-27" || src.DataTo != "2026-07-31" || src.URL == "" || src.LiveSource == "" {
		t.Errorf("source = %+v", src)
	}
}

func structureRouter(h *PoliceHandler) http.Handler {
	r := chi.NewRouter()
	r.Get("/police/structure", h.Structure)
	r.Get("/police/structure/{slug}", h.StructureNode)
	return r
}

// GET /police/structure and /police/structure/{slug} against a booted schema
// (TEST_DATABASE_URL).
func TestStructureHandlers(t *testing.T) {
	pool := testPool(t)
	ps := store.NewPoliceStore(pool)
	ctx := t.Context()
	if err := ps.EnsureStructureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := ps.LoadStructure(ctx); err != nil {
		t.Fatal(err)
	}
	h := NewPoliceHandler(ps, nil)
	srv := structureRouter(h)

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/police/structure", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("structure: %d %s", rec.Code, rec.Body)
	}
	var tree PoliceStructure
	if err := json.Unmarshal(rec.Body.Bytes(), &tree); err != nil {
		t.Fatal(err)
	}
	kinds := map[string]int{}
	for _, n := range tree.Nodes {
		kinds[n.Kind]++
	}
	if kinds["zone"] != 4 || kinds["range"] != 11 || kinds["district"] != 37 || kinds["commissionerate"] != 9 {
		t.Errorf("kinds %v", kinds)
	}
	if tree.StrengthTotal != 134667 || tree.Source.NoteYear != "2026-27" || tree.Counts["sub_divisions"] != 277 {
		t.Errorf("totals %d %q %v", tree.StrengthTotal, tree.Source.NoteYear, tree.Counts)
	}

	// The KPI count is the distinct stations on record, never a per-office sum.
	var onRecord int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM police_stations`).Scan(&onRecord); err != nil {
		t.Fatal(err)
	}
	if tree.StationsMapped != onRecord || tree.StationsTotal != 2050 {
		t.Errorf("stationsMapped %d (want %d), official %d", tree.StationsMapped, onRecord, tree.StationsTotal)
	}
	// The DGP / HoPF comes from the curated, officially sourced holder.
	for _, n := range tree.Nodes {
		if n.Slug != "tn-police" {
			continue
		}
		if n.Head == nil || !n.Head.Curated || n.Head.Name != "Dr. Mahesh Kumar Aggarwal" ||
			n.Head.Source != "https://www.police.tn.gov.in/digigov/infoServices/getDGPDtls" || n.Head.AsOf.Format("2006-01-02") != "2026-10-12" {
			t.Errorf("tn-police head = %+v", n.Head)
		}
	}

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/police/structure/cp-greater-chennai", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("node: %d %s", rec.Code, rec.Body)
	}
	var node PoliceStructureNode
	if err := json.Unmarshal(rec.Body.Bytes(), &node); err != nil {
		t.Fatal(err)
	}
	if node.Kind != "commissionerate" || len(node.Chain) != 1 || node.Chain[0].Slug != "tn-police" || len(node.Posts) != 3 {
		t.Errorf("greater chennai: kind %s chain %d posts %d", node.Kind, len(node.Chain), len(node.Posts))
	}

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/police/structure/not-a-unit", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown slug: %d", rec.Code)
	}
}

func TestSEOPoliceStructurePage(t *testing.T) {
	p := seoPoliceStructurePage("district-madurai", seoI18n{})
	if p == nil || p.NoIndex || p.Path != "/police/structure/district-madurai" ||
		p.Title != "Madurai District Police — Tamil Nadu Police structure" ||
		p.Description != "Madurai District Police: headed by the Superintendent of Police, under Madurai Range. Chain of command, posts and police stations from the Police Policy Note 2026-27." {
		t.Errorf("madurai: %+v", p)
	}
	// Units are looked up by name or short name: the title leads with it.
	for slug, want := range map[string]string{
		"ociu":           "OCIU: Organised Crime Intelligence Unit, Tamil Nadu Police",
		"tsp-battalions": "TSP: Tamil Nadu Special Police Battalions",
		"singappen-stf":  "Singappen Special Task Force, Tamil Nadu Police: role & who heads it",
		"q-branch-cid":   "Q Branch CID, Tamil Nadu Police: role & who heads it",
		"tndrf":          "Tamil Nadu Disaster Response Force: role & who heads it",
		"home-guards":    "Civil Defence and Home Guards, Tamil Nadu Police",
	} {
		if p := seoPoliceStructurePage(slug, seoI18n{}); p == nil || p.Title != want {
			t.Errorf("%s: %+v, want title %q", slug, p, want)
		}
	}
	if p := seoPoliceStructurePage("singappen-stf", seoI18n{}); p.Description != "Singappen Special Task Force: headed by the Inspector General of Police. New. A statewide task force for the safety of women and children." {
		t.Errorf("singappen: %q", p.Description)
	}
	if p := seoPoliceStructurePage("ociu", seoI18n{ta: true}); p.Title != "OCIU: Organised Crime Intelligence Unit, தமிழ்நாடு காவல்துறை" || strings.Contains(p.Description, "Formed in 2010") {
		t.Errorf("ociu ta: %+v", p)
	}
	if p := seoPoliceStructurePage("tn-police", seoI18n{}); p == nil || p.Path != "/police/structure" {
		t.Errorf("root: %+v", p)
	}
	if p := seoPoliceStructurePage("nope", seoI18n{}); p == nil || !p.NoIndex {
		t.Errorf("unknown: %+v", p)
	}
	if p := seoPoliceStructurePage("zone-south", seoI18n{ta: true}); p == nil || p.Title != "South Zone — தமிழ்நாடு காவல்துறை அமைப்பு" {
		t.Errorf("ta: %+v", p)
	}
}
