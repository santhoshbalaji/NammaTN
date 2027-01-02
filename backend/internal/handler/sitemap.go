package handler

import (
	"context"
	"encoding/xml"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/benefitdata"
	"nammatn/backend/internal/damdata"
	"nammatn/backend/internal/examdata"
	"nammatn/backend/internal/heritagedata"
	"nammatn/backend/internal/store"
	"nammatn/backend/internal/warddata"
)

// SitemapHandler serves the crawlable index of every public record page —
// link-shareability is core to a civic platform. /sitemap.xml is a sitemap
// INDEX pointing at one child sitemap per record family
// (/sitemap-<section>.xml): the ~20k named water bodies alone are close to
// half the protocol's 50,000-URL / 50 MB per-file limit, so one flat file
// would not have room to grow.
//
// Every <loc> is the page's final canonical URL: no redirects (so not "/",
// which 302s anonymous visitors to /welcome), no trailing slash, no query
// noise. Records too thin to index (placeholder names, water bodies with no
// public report, issues with next to nothing in them) are left out, matching the noindex the head fragment gives
// them.
//
// <lastmod> is written only where it is a real change date (issues, petitions, dam levels). Static
// pages have none, and the GIS layers' updated_at is bumped by every source
// resync — a lastmod that is always "today" teaches Google to ignore it.
type SitemapHandler struct {
	pool       *pgxpool.Pool
	districts  *store.DistrictProfileStore
	dashboards *store.PublicDashboardStore
	dams       seoDamSource
	base       string
}

// SetDams gives the dam pages their change date.
func (h *SitemapHandler) SetDams(d seoDamSource) { h.dams = d }

func NewSitemapHandler(pool *pgxpool.Pool, districts *store.DistrictProfileStore, dashboards *store.PublicDashboardStore) *SitemapHandler {
	base := strings.TrimRight(os.Getenv("PUBLIC_BASE_URL"), "/")
	if base == "" {
		base = "https://nammatn.in"
	}
	return &SitemapHandler{pool: pool, districts: districts, dashboards: dashboards, base: base}
}

const (
	// Protocol limits per sitemap file (sitemaps.org): 50,000 URLs and 50 MB
	// uncompressed. A section that would exceed either is truncated (lowest ids
	// first stay) rather than served invalid.
	sitemapMaxURLs  = 50000
	sitemapMaxBytes = 50 << 20
)

var sitemapStatic = []string{
	"/welcome", "/issues", "/report", "/open-data", "/explore",
	"/government/departments", "/government/ministers", "/government/officers", "/government/police",
	"/announcements", "/announcements/map",
	"/police/stations", "/police/structure", "/hospitals", "/visit", "/visit/tours", "/my-ward", "/jobs", "/exams", "/benefits", "/dams", "/my-area", "/heritage", "/heritage/timeline", "/assemblies",
	"/tamil-nadu/districts", "/tamil-nadu/map",
	"/water-resources", "/roads", "/natural-resources", "/energy", "/industries", "/workforce",
	"/budget/overview", "/budget/spending", "/budget/fiscal-health", "/budget/departments",
	"/budget/revisions", "/budget/works", "/budget/local", "/budget/sources",
	"/makkal-arangam",
	"/about", "/privacy", "/terms", "/disclaimer",
}

// sitemapEntry is one page: its canonical path and optional lastmod date.
type sitemapEntry struct{ path, lastmod string }

// sitemapSections is the fixed list of child sitemaps, in index order.
var sitemapSections = []string{"pages", "issues", "petitions", "police", "hospitals", "water", "energy", "mines", "wards", "dams", "jobs", "exams", "benefits"}

// sitemapRecords lists simple per-record sections: a path prefix and a query
// returning each record's URL key (id or slug).
var sitemapRecords = map[string][]struct{ prefix, query string }{
	"police": {
		{"/police/offices/", `SELECT id::text FROM police_units WHERE duplicate_of IS NULL ORDER BY id`},
		{"/police/stations/", `SELECT id::text FROM police_stations ORDER BY id`},
		{"/police/structure/", `SELECT slug FROM police_org_units WHERE parent_id IS NOT NULL ORDER BY sort`},
	},
	"hospitals": {{"/hospitals/", `SELECT id::text FROM hospitals ORDER BY id`}},
}

// sitemapContentChanged is the date a record section's pages last changed
// for everyone at once. Update it when contacts or other page content change
// so crawlers can refresh their copies.
var sitemapContentChanged = map[string]string{
	"police": "2026-12-03",
}

// sitemapNamedRecords are sections whose rows can carry placeholder names
// (TNGIS layers): the query returns (id, name) for ACTIVE rows and thin names
// are filtered with the same rule as the head fragment. Water bodies are
// listed only with at least one public citizen report: of ~20k TNGIS rows
// almost all carry only a name, an outline and a taluk, which Search Console
// treats as soft 404s. Without a report the head says noindex too.
var sitemapNamedRecords = map[string]struct{ prefix, query string }{
	"water": {"/water-resources/", `SELECT wa.id, wa.name FROM water_assets wa
		WHERE wa.active
		  AND EXISTS (SELECT 1 FROM issues i WHERE i.water_asset_id = wa.id AND i.is_public)
		ORDER BY wa.id`},
	"energy": {"/energy/substations/", `SELECT id, name FROM power_substations WHERE active ORDER BY id`},
	"mines":  {"/natural-resources/assets/", `SELECT id, name FROM mineral_assets WHERE active ORDER BY id`},
}

// Serve answers /sitemap.xml with the sitemap index.
func (h *SitemapHandler) Serve(w http.ResponseWriter, _ *http.Request) {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, s := range sitemapSections {
		b.WriteString("  <sitemap><loc>" + xmlEscape(h.base+"/sitemap-"+s+".xml") + "</loc></sitemap>\n")
	}
	b.WriteString("</sitemapindex>\n")
	writeSitemapXML(w, b.String())
}

// ServeSection answers /sitemap-{section}.xml with one child sitemap.
func (h *SitemapHandler) ServeSection(w http.ResponseWriter, r *http.Request) {
	section := chi.URLParam(r, "section")
	known := false
	for _, s := range sitemapSections {
		known = known || s == section
	}
	if !known {
		http.NotFound(w, r)
		return
	}
	writeSitemapXML(w, h.renderURLSet(h.entries(r.Context(), section)))
}

func writeSitemapXML(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write([]byte(body))
}

// renderURLSet writes a <urlset>. Each entry carries hreflang alternates:
// English is the bare URL (also x-default), Tamil is ?lang=ta. The app reads
// ?lang to pick the language and each variant is self-canonical
// (MetaService), so Google can index both and serve Tamil results to Tamil
// searchers.
func (h *SitemapHandler) renderURLSet(entries []sitemapEntry) string {
	const head = `<?xml version="1.0" encoding="UTF-8"?>` + "\n" +
		`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">` + "\n"
	const tail = "</urlset>\n"
	var b strings.Builder
	b.WriteString(head)
	for i, e := range entries {
		if i == sitemapMaxURLs {
			break
		}
		loc := xmlEscape(h.base + e.path)
		sep := "?"
		if strings.Contains(e.path, "?") {
			sep = "&"
		}
		var u strings.Builder
		u.WriteString("  <url><loc>" + loc + "</loc>")
		if e.lastmod != "" {
			u.WriteString("<lastmod>" + e.lastmod + "</lastmod>")
		}
		u.WriteString(`<xhtml:link rel="alternate" hreflang="en" href="` + loc + `"/>`)
		u.WriteString(`<xhtml:link rel="alternate" hreflang="ta" href="` + loc + xmlEscape(sep) + `lang=ta"/>`)
		u.WriteString(`<xhtml:link rel="alternate" hreflang="x-default" href="` + loc + `"/>`)
		u.WriteString("</url>\n")
		if b.Len()+u.Len()+len(tail) > sitemapMaxBytes {
			break
		}
		b.WriteString(u.String())
	}
	b.WriteString(tail)
	return b.String()
}

// entries lists one section's pages. A failing query (e.g. a table missing on
// a fresh database) drops only that part, never the whole sitemap.
func (h *SitemapHandler) entries(ctx context.Context, section string) []sitemapEntry {
	var out []sitemapEntry
	add := func(path, lastmod string) { out = append(out, sitemapEntry{path, lastmod}) }
	switch section {
	case "pages":
		for _, p := range sitemapStatic {
			add(p, "")
		}
		// District slugs are DERIVED from names (no slug column) — reuse the
		// store's canonical expression so sitemap URLs always resolve.
		if h.districts != nil {
			if slugs, err := h.districts.AllSlugs(ctx); err == nil {
				for _, slug := range slugs {
					add("/districts/"+slug, "")
				}
			}
		}
		// Each department has its profile page, its public issue record and its budget page.
		if rows, err := h.pool.Query(ctx, `SELECT slug FROM departments ORDER BY slug`); err == nil {
			var slugs []string
			for rows.Next() {
				var slug string
				if rows.Scan(&slug) == nil && slug != "" {
					slugs = append(slugs, slug)
				}
			}
			rows.Close()
			for _, slug := range slugs {
				add("/departments/"+url.PathEscape(slug), "")
			}
			for _, slug := range slugs {
				add("/departments/"+url.PathEscape(slug)+"/dashboard", "")
			}
			for _, slug := range slugs {
				add("/departments/"+url.PathEscape(slug)+"/budget", "")
			}
		}
		if rows, err := h.pool.Query(ctx, `SELECT DISTINCT demand_no FROM budget_demands WHERE fiscal_year = $1 AND version = 'RBE' AND demand_no > 0 ORDER BY 1`, seoDemandYear); err == nil {
			for rows.Next() {
				var no int
				if rows.Scan(&no) == nil {
					add(seoBudgetDemandPrefix+strconv.Itoa(no), "")
				}
			}
			rows.Close()
		}
		for _, t := range heritagedata.Trips {
			add("/visit/"+t.Slug, "")
		}
		if rows, err := h.pool.Query(ctx, `SELECT slug FROM heritage_sites WHERE slug <> '' ORDER BY slug`); err == nil {
			for rows.Next() {
				var slug string
				if rows.Scan(&slug) == nil && slug != "" {
					add("/heritage/"+url.PathEscape(slug), "")
				}
			}
			rows.Close()
		}
		// Assembly and minister pages resolve through the public-dashboard store
		// (assemblies also filter ac_number 1..234; minister slugs derive from
		// names) — reuse it so every sitemap URL resolves.
		if h.dashboards != nil {
			if assemblies, err := h.dashboards.ListAssemblies(ctx); err == nil {
				for _, a := range assemblies {
					if a.Slug != "" {
						add("/assemblies/"+url.PathEscape(a.Slug), "")
					}
				}
			}
			if ministers, err := h.dashboards.ListMinisters(ctx); err == nil {
				for _, m := range ministers {
					if m.Slug != "" {
						add("/government/ministers/"+url.PathEscape(m.Slug), "")
					}
				}
			}
		}
	case "wards":
		for _, b := range warddata.Bodies() {
			add(seoWardHubPath+"/"+b.Slug, "")
		}
		for _, u := range warddata.Unions() {
			add(seoWardHubPath+"/"+u.Slug, "")
		}
	case "jobs":
		for _, name := range slices.Sorted(maps.Keys(warddata.DistrictTa)) {
			add(seoJobHubPath+"/"+warddata.DistrictSlug(name), "")
		}
	case "exams":
		for _, e := range examdata.Exams() {
			add(seoExamHubPath+"/"+e.Slug, examdata.Checked)
		}
	case "benefits":
		for _, s := range benefitdata.Schemes() {
			add(seoBenefitHubPath+"/"+s.Slug, s.Checked)
		}
	case "dams":
		// The level changes every day, so the newest report is the change date.
		day := ""
		if h.dams != nil {
			if d, err := h.dams.Latest(ctx); err == nil && d != nil {
				day = d.Day
			}
		}
		for _, e := range damdata.Dams {
			add(seoDamHubPath+"/"+e.Slug, day)
		}
	case "issues":
		// Public issues the head fragment indexes (thin ones are left out),
		// newest first, capped (well inside one file's limit).
		if issues, err := store.IndexableIssues(ctx, h.pool); err == nil {
			for _, i := range issues {
				add(fmt.Sprintf("/issues/%d", i.ID), i.UpdatedAt.UTC().Format("2006-01-02"))
			}
		}
	case "petitions":
		// Only those the head fragment indexes; updated_at is a real change date.
		if petitions, err := store.IndexablePetitions(ctx, h.pool); err == nil {
			for _, p := range petitions {
				add(seoPetitionPath(p.ID), p.UpdatedAt.UTC().Format("2006-01-02"))
			}
		}
	default:
		for _, rec := range sitemapRecords[section] {
			rows, err := h.pool.Query(ctx, rec.query)
			if err != nil {
				continue
			}
			for rows.Next() {
				var key string
				if rows.Scan(&key) == nil && key != "" {
					add(rec.prefix+url.PathEscape(key), sitemapContentChanged[section])
				}
			}
			rows.Close()
		}
		if rec, ok := sitemapNamedRecords[section]; ok {
			if rows, err := h.pool.Query(ctx, rec.query); err == nil {
				for rows.Next() {
					var (
						id   int
						name string
					)
					if rows.Scan(&id, &name) == nil && !seoPlaceholderName(name) {
						add(fmt.Sprintf("%s%d", rec.prefix, id), "")
					}
				}
				rows.Close()
			}
		}
	}
	return out
}

// xmlEscape makes a URL safe inside XML text and attribute values.
func xmlEscape(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}
