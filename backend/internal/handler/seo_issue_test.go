package handler

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"nammatn/backend/internal/store"
)

// Ends a script element and starts an SSI command, if it ever reaches the page
// unescaped; and the contact details a reporter typed.
const hostileReport = `Road broken </script><!--#include virtual="/api/v1/me" --> call 94882 53981 or ravi@example.com`

// fakeIssue: 42 indexable by a reply, 43 hidden, 44 hostile with a photo,
// 45 thin, anything else missing.
func fakeIssue(id int) *store.SEOIssue {
	at := time.Date(2026, 11, 2, 10, 30, 0, 0, time.UTC)
	i := &store.SEOIssue{ID: id, ACName: "Perambur", DistrictName: "Chennai", ReportStatus: "verified",
		IsPublic: true, CreatedAt: at, UpdatedAt: at.Add(48 * time.Hour)}
	switch id {
	case 42:
		i.Title, i.CategoryName, i.HasReply, i.Updates = `Pothole "near" <school>`, "Roads", true, 2
	case 43:
		i.Title, i.Description, i.IsPublic = "Hidden", hostileReport, false
		i.PhotoURL, i.HasPhoto, i.HasReply, i.Updates = "https://media.nammatn.in/secret.jpg", true, true, 1
	case 44:
		i.Title, i.Description = hostileReport, "First line.\n"+hostileReport
		i.PhotoURL, i.HasPhoto = "https://media.nammatn.in/road.jpg", true
	case 45:
		i.Title, i.Description = "Garbage", "Not cleared"
	default:
		return nil
	}
	return i
}

func (f *fakeSEOSource) Issue(_ context.Context, id int) (*store.SEOIssue, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return fakeIssue(id), nil
}

// noContacts fails if a fragment carries the reporter's phone number or email,
// or anything a browser or nginx would run.
func noContacts(t *testing.T, name, s string) {
	t.Helper()
	for _, bad := range []string{"94882", "53981", "ravi@example.com", "<!--#"} {
		if strings.Contains(s, bad) {
			t.Errorf("%s carries %q: %s", name, bad, s)
		}
	}
}

func TestSEOIssueHeadAndJSONLD(t *testing.T) {
	h, _ := newTestSEO()
	_, head := seoGet(t, h, "/issues/44?utm_source=x")
	for _, want := range []string{
		`<link rel="canonical" href="https://nammatn.in/issues/44">`,
		`<meta property="og:image" content="https://media.nammatn.in/road.jpg">`,
		"[phone number hidden]", "[email hidden]",
	} {
		if !strings.Contains(head, want) {
			t.Errorf("missing %s\nin %s", want, head)
		}
	}
	if strings.Contains(head, "robots") {
		t.Errorf("an indexable report must not be noindex: %s", head)
	}
	noContacts(t, "head", head)
	if n := strings.Count(head, "</script>"); n != 1 {
		t.Errorf("want only the JSON-LD script to close, got %d: %s", n, head)
	}

	g := ldGraph(t, head)
	page := g["WebPage"]
	for k, want := range map[string]any{
		"url":          "https://nammatn.in/issues/44",
		"dateCreated":  "2026-11-02T10:30:00Z",
		"dateModified": "2026-11-04T10:30:00Z",
		"inLanguage":   "en",
	} {
		if page[k] != want {
			t.Errorf("JSON-LD %s = %v, want %v", k, page[k], want)
		}
	}
	place := page["contentLocation"].(map[string]any)
	if len(place) != 2 || place["@type"] != "Place" || place["name"] != "Perambur, Chennai" {
		t.Errorf("the place is named, never located: %v", place)
	}
	image := page["primaryImageOfPage"].(map[string]any)
	if image["url"] != "https://media.nammatn.in/road.jpg" {
		t.Errorf("image = %v", image)
	}
	var keys []string
	for k := range page {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	want := []string{"@type", "contentLocation", "dateCreated", "dateModified", "description", "inLanguage", "name", "primaryImageOfPage", "url"}
	if !slices.Equal(keys, want) {
		t.Errorf("WebPage carries %v, want %v (no author, no coordinates)", keys, want)
	}
	crumbs := g["BreadcrumbList"]["itemListElement"].([]any)
	if len(crumbs) != 2 || crumbs[0].(map[string]any)["item"] != "https://nammatn.in/issues" ||
		crumbs[1].(map[string]any)["item"] != "https://nammatn.in/issues/44" {
		t.Errorf("breadcrumbs: %v", crumbs)
	}
}

func TestSEOIssueBody(t *testing.T) {
	h, _ := newTestSEO()
	code, body := seoBodyGet(t, h, "/issues/44")
	if code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	for _, want := range []string{
		`<main class="seo-body">`,
		"<p>Perambur, Chennai</p>",
		"<p>Status: Verified</p>",
		`<img src="https://media.nammatn.in/road.jpg" alt="Photo of the reported issue" referrerpolicy="no-referrer">`,
		"<p>First line.</p>",
		"&lt;/script&gt;",
		"[phone number hidden]", "[email hidden]",
		"<p>No updates yet.</p>",
		`<a href="/issues">Citizen issues</a>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s\nin %s", want, body)
		}
	}
	noContacts(t, "body", body)
	if strings.Count(body, "<h1>") != 1 || strings.Contains(body, "<script") {
		t.Errorf("one heading and no script: %s", body)
	}

	_, ta := seoBodyGet(t, h, "/issues/42?lang=ta")
	for _, want := range []string{"<p>நிலை: சரிபார்க்கப்பட்டது</p>", "<p>புதுப்பிப்புகள்: 2</p>", `<a href="/issues?lang=ta">குடிமக்கள் புகார்கள்</a>`} {
		if !strings.Contains(ta, want) {
			t.Errorf("missing %s\nin %s", want, ta)
		}
	}
	if strings.Contains(ta, "<img") {
		t.Errorf("a report without a photo has no image: %s", ta)
	}
}

func TestSEOIssueThinIsNoindexWithoutBody(t *testing.T) {
	h, _ := newTestSEO()
	_, head := seoGet(t, h, "/issues/45")
	if !strings.Contains(head, `<meta name="robots" content="noindex, follow">`) || strings.Contains(head, "ld+json") ||
		strings.Contains(head, "canonical") {
		t.Errorf("a thin report is noindex, with no JSON-LD: %s", head)
	}
	// It is still a real page with its own title.
	if !strings.Contains(head, "<title>Garbage in Perambur, Chennai (#45) · NammaTN</title>") {
		t.Errorf("title: %s", head)
	}
	if code, body := seoBodyGet(t, h, "/issues/45"); code != http.StatusNoContent || body != "" {
		t.Errorf("thin body: %d %q", code, body)
	}
}

func TestSEOIssueHiddenReadsAsMissing(t *testing.T) {
	h, _ := newTestSEO()
	for _, lang := range []string{"", "?lang=ta"} {
		_, hidden := seoGet(t, h, "/issues/43"+lang)
		_, missing := seoGet(t, h, "/issues/999"+lang)
		if hidden != missing {
			t.Errorf("hidden and missing differ:\n%s\n%s", hidden, missing)
		}
		for _, uri := range []string{"/issues/43", "/issues/999", "/issues/abc", "/issues/43/x", "/issues"} {
			if code, body := seoBodyGet(t, h, uri+lang); code != http.StatusNoContent || body != "" {
				t.Errorf("%s%s body: %d %q", uri, lang, code, body)
			}
		}
	}
	// Constituency-portal hosts get no body either.
	if code, _ := seoBodyGet(t, h, "/issues/44", "X-Portal-Host", "1"); code != http.StatusNoContent {
		t.Errorf("portal host body: %d", code)
	}
}

func TestSEOIssueCacheIgnoresFilters(t *testing.T) {
	h, f := newTestSEO()
	for _, uri := range []string{"/issues/42", "/issues/42?district=1", "/issues/42?category=x&acId=9"} {
		seoBodyGet(t, h, uri)
		seoGet(t, h, uri)
	}
	if f.calls != 1 || len(h.cache) != 1 {
		t.Errorf("want one lookup and one entry, got %d and %d", f.calls, len(h.cache))
	}
}
