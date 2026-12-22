package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"nammatn/backend/internal/store"
	"nammatn/backend/internal/warddata"
)

func TestWhoIsInCharge(t *testing.T) {
	town, _ := warddata.BodyBySlug("ambur-municipality")
	fresh, _ := warddata.BodyBySlug("gandarvakottai-town-panchayat")
	for _, c := range []struct {
		town      *warddata.Body
		day, want string
	}{{town, "2027-03-01", chargeCouncil}, {town, "2027-03-02", chargeEnded}, {fresh, "2026-12-22", chargeNone}} {
		if got, _ := urbanCharge(c.town, c.day); got != c.want {
			t.Errorf("%s on %s: %s, want %s", c.town.Slug, c.day, got, c.want)
		}
	}
	if a, _ := ruralCharge("2027-04-19"); a != chargeOfficer {
		t.Error("the rural order runs to 19 April")
	}
	if a, _ := ruralCharge("2027-04-20"); a != chargeEnded {
		t.Error("the rural order is over on 20 April")
	}
}

func TestWardOverviewAndSearch(t *testing.T) {
	h := NewWardHandler(nil)
	h.now = func() time.Time { return time.Date(2027, 3, 1, 19, 0, 0, 0, time.UTC) } // 2 March in India
	w := httptest.NewRecorder()
	h.Overview(w, httptest.NewRequest(http.MethodGet, "/", nil))
	var out struct {
		Today     string
		Urban     struct{ Charge string }
		Rural     struct{ Charge string }
		Districts []wardDirectoryDistrict
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	places := 0
	for _, d := range out.Districts {
		places += len(d.Places)
	}
	if out.Today != "2027-03-02" || out.Urban.Charge != chargeEnded || out.Rural.Charge != chargeOfficer || len(out.Districts) != 38 || places != 650+388 {
		t.Errorf("overview %s %s %s %d %d", out.Today, out.Urban.Charge, out.Rural.Charge, len(out.Districts), places)
	}
	w = httptest.NewRecorder()
	h.Search(w, httptest.NewRequest(http.MethodGet, "/?q=madurai+52", nil))
	if !strings.HasPrefix(w.Body.String(), `{"items":[{"kind":"corporation","slug":"madurai-corporation"`) || !strings.Contains(w.Body.String(), `"ward":52`) {
		t.Errorf("search: %.300s", w.Body)
	}
}

func TestWardHit(t *testing.T) {
	ward := func(lgd int, no string) int { return wardHit(&store.WardPoint{BodyLGD: lgd, Ward: no}).Ward }
	b, _ := warddata.BodyBySlug("madurai-corporation")
	if ward(b.LGD, "52") != 52 || ward(b.LGD, "31_1") != 0 || ward(b.LGD, "Vaigai River") != 0 || ward(b.LGD, "900") != 0 {
		t.Error("only a ward with a councillor may be named")
	}
	v := warddata.Unions()[0].Panchayats[0]
	if hit := wardHit(&store.WardPoint{Village: v.LGD}); hit == nil || hit.Village != v.LGD || hit.Slug != warddata.Unions()[0].Slug {
		t.Errorf("village hit %+v", hit)
	}
	if wardHit(&store.WardPoint{}) != nil {
		t.Error("a point outside every place has no hit")
	}
}

func TestWardZones(t *testing.T) {
	f := func(z ...string) map[string]store.WardFacts {
		m := map[string]store.WardFacts{}
		for i, x := range z {
			m[string(rune('1'+i))] = store.WardFacts{Zone: x}
		}
		return m
	}
	if wardZones(f("HOSUR", "HOSUR", "")) != nil || wardZones(f("Zone 0", "0", "EAST")) != nil {
		t.Error("a name that every ward shares tells nothing")
	}
	if z := wardZones(f("EAST", "WEST")); z["2"] != "WEST" {
		t.Errorf("zones %v", z)
	}
}

func TestWardPagesForSearch(t *testing.T) {
	h := &SEOHeadHandler{base: "https://nammatn.in"}
	get := func(path string, l seoI18n) (*seoPage, string) {
		p, err := h.resolve(context.Background(), path, "", l)
		if err != nil || p == nil {
			t.Fatalf("%s: %v", path, err)
		}
		body, err := renderSEOBody(p)
		if err != nil {
			t.Fatal(err)
		}
		return p, body
	}
	paths := []string{seoWardHubPath, seoVisitPath}
	for _, b := range warddata.Bodies() {
		paths = append(paths, seoWardHubPath+"/"+b.Slug)
	}
	for _, u := range warddata.Unions() {
		paths = append(paths, seoWardHubPath+"/"+u.Slug)
	}
	titles := map[string]string{}
	for _, l := range []seoI18n{{}, {ta: true}} {
		for _, path := range paths {
			p, body := get(path, l)
			if len([]rune(p.Title)) > 66 || len([]rune(p.Description)) > 158 || strings.ContainsAny(p.Title+p.Description, "{}") || !strings.Contains(body, "<li>") && path != "/my-ward/gandarvakottai-town-panchayat" {
				t.Errorf("%s: %q %q %.200s", path, p.Title, p.Description, body)
			}
			if other := titles[p.Title]; other != "" {
				t.Logf("%s and %s share a title", path, other)
			}
			titles[p.Title] = path
			if !seoHasBody(path) {
				t.Errorf("%s sends no body", path)
			}
		}
	}
	p := seoWardPage("ambur-municipality", "2026-12-22", seoI18n{})
	body, _ := renderSEOBody(p)
	for _, want := range []string{"<h1>Ambur Municipality</h1>", "The council elected in 2022", "1 March 2027", "<li>Ward 1 — "} {
		if !strings.Contains(body, want) {
			t.Errorf("no %q in %.600s", want, body)
		}
	}
	if p, _ := get(seoVisitPath, seoI18n{}); p.Image != seoVisitImage {
		t.Errorf("visit image %q", p.Image)
	}
	if p, _ := get("/my-ward/nowhere", seoI18n{}); !p.NoIndex {
		t.Error("an unknown place must not be indexed")
	}
}
