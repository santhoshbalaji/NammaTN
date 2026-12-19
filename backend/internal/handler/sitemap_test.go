package handler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

// Every sitemap <loc> must be a final canonical URL: Google treats redirecting
// or non-canonical sitemap entries as errors. "/" 302s anonymous visitors to
// /welcome, and nginx 301s trailing slashes away.
func TestSitemapXMLEscape(t *testing.T) {
	if got := xmlEscape("https://nammatn.in/a&b?x=<1>"); got != "https://nammatn.in/a&amp;b?x=&lt;1&gt;" {
		t.Fatalf("xmlEscape = %q", got)
	}
}

func TestSitemapStaticPathsAreCanonical(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range sitemapStatic {
		if p == "/" {
			t.Errorf("sitemap lists %q, which redirects to /welcome", p)
		}
		if !strings.HasPrefix(p, "/") || strings.HasSuffix(p, "/") || strings.ContainsAny(p, "?#") {
			t.Errorf("sitemap path %q is not canonical (leading slash, no trailing slash, no query)", p)
		}
		if seen[p] {
			t.Errorf("sitemap path %q listed twice", p)
		}
		seen[p] = true
	}
	type rec struct{ prefix, query string }
	var all []rec
	for _, rs := range sitemapRecords {
		for _, r := range rs {
			all = append(all, rec{r.prefix, r.query})
		}
	}
	for _, r := range sitemapNamedRecords {
		all = append(all, rec{r.prefix, r.query})
	}
	for _, rec := range all {
		if !strings.HasPrefix(rec.prefix, "/") || !strings.HasSuffix(rec.prefix, "/") {
			t.Errorf("record prefix %q must be /section/ so prefix+key is a canonical path", rec.prefix)
		}
		if !strings.HasPrefix(strings.TrimSpace(rec.query), "SELECT ") {
			t.Errorf("record query for %q must be a single SELECT", rec.prefix)
		}
	}
	known := map[string]bool{}
	for _, s := range sitemapSections {
		known[s] = true
	}
	for s := range sitemapRecords {
		if !known[s] {
			t.Errorf("record section %q is not listed in sitemapSections", s)
		}
	}
	for s, r := range sitemapNamedRecords {
		if !known[s] {
			t.Errorf("named section %q is not listed in sitemapSections", s)
		}
		// Thin-record filtering needs the name; inactive rows 404 on the page.
		q := strings.Join(strings.Fields(r.query), " ")
		if !(strings.HasPrefix(q, "SELECT id, name FROM") || strings.HasPrefix(q, "SELECT wa.id, wa.name FROM")) ||
			!(strings.Contains(q, "WHERE active") || strings.Contains(q, "WHERE wa.active")) {
			t.Errorf("named section %q must select (id, name) of active rows: %s", s, r.query)
		}
	}
}

func TestSitemapIndexListsEverySection(t *testing.T) {
	h := &SitemapHandler{base: "https://nammatn.in"}
	rec := httptest.NewRecorder()
	h.Serve(rec, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))
	body := rec.Body.String()
	if !strings.Contains(body, `<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`) {
		t.Fatalf("not a sitemap index: %s", body)
	}
	for _, s := range sitemapSections {
		if !strings.Contains(body, "<loc>https://nammatn.in/sitemap-"+s+".xml</loc>") {
			t.Errorf("index misses section %q", s)
		}
	}
	// No made-up lastmod: the index has no real change date per section.
	if strings.Contains(body, "<lastmod>") {
		t.Errorf("index must not carry a lastmod: %s", body)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/xml") {
		t.Errorf("content type %q", ct)
	}
}

func TestSitemapUnknownSectionIs404(t *testing.T) {
	h := &SitemapHandler{base: "https://nammatn.in"}
	r := chi.NewRouter()
	r.Get("/sitemap-{section}.xml", h.ServeSection)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/sitemap-nope.xml", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown section: want 404, got %d", rec.Code)
	}
}

func TestSitemapURLSetHreflangAndLimit(t *testing.T) {
	h := &SitemapHandler{base: "https://nammatn.in"}
	one := h.renderURLSet([]sitemapEntry{{"/water-resources/7", "2026-11-01"}})
	for _, want := range []string{
		`<loc>https://nammatn.in/water-resources/7</loc><lastmod>2026-11-01</lastmod>`,
		`<xhtml:link rel="alternate" hreflang="en" href="https://nammatn.in/water-resources/7"/>`,
		`<xhtml:link rel="alternate" hreflang="ta" href="https://nammatn.in/water-resources/7?lang=ta"/>`,
		`<xhtml:link rel="alternate" hreflang="x-default" href="https://nammatn.in/water-resources/7"/>`,
	} {
		if !strings.Contains(one, want) {
			t.Errorf("missing %s in %s", want, one)
		}
	}
	many := make([]sitemapEntry, sitemapMaxURLs+10)
	for i := range many {
		many[i] = sitemapEntry{fmt.Sprintf("/water-resources/%d", i+1), "2026-11-01"}
	}
	out := h.renderURLSet(many)
	if n := strings.Count(out, "<url>"); n != sitemapMaxURLs {
		t.Errorf("want the file capped at %d URLs, got %d", sitemapMaxURLs, n)
	}
	if len(out) > sitemapMaxBytes || !strings.HasSuffix(out, "</urlset>\n") {
		t.Errorf("capped file must stay valid and under %d bytes (got %d)", sitemapMaxBytes, len(out))
	}
}

// A water body is submitted only when it has a public citizen report: no
// size, type or storage figure alone puts it in the sitemap (the head fragment
// marks those pages noindex).
func TestSitemapWaterListsOnlyReportedRecords(t *testing.T) {
	q := strings.Join(strings.Fields(sitemapNamedRecords["water"].query), " ")
	want := "SELECT wa.id, wa.name FROM water_assets wa WHERE wa.active " +
		"AND EXISTS (SELECT 1 FROM issues i WHERE i.water_asset_id = wa.id AND i.is_public) " +
		"ORDER BY wa.id"
	if q != want {
		t.Errorf("water sitemap query = %s\nwant %s", q, want)
	}
}

// Every static sitemap page must have a server-rendered head (or be a
// prerendered page), or Google gets the bare shell for a submitted URL.
func TestSitemapStaticPagesHaveAHead(t *testing.T) {
	for _, p := range sitemapStatic {
		if _, ok := seoHubs[p]; !ok {
			t.Errorf("sitemap page %q has no seoHubs entry", p)
		}
	}
}

// Police pages carry the date their contacts last changed, so search engines
// re-crawl old copies that still show numbers we no longer publish.
func TestSitemapPoliceContentChanged(t *testing.T) {
	d, err := time.Parse("2006-01-02", sitemapContentChanged["police"])
	if err != nil {
		t.Fatalf("police lastmod %q is not a date", sitemapContentChanged["police"])
	}
	if d.Before(time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("police lastmod %s predates the 2026-11-28 contact withholding", d.Format("2006-01-02"))
	}
}
