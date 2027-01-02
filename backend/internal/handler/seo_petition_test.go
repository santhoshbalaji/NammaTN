package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"nammatn/backend/internal/store"
)

const (
	petitionBody = "The bridge over the channel was closed after the floods and school children now walk five kilometres around it every single day.\n\nPlease rebuild the bridge before the next monsoon."
	// Ends a script element and starts an SSI command, if it ever reaches the page unescaped.
	hostileTitle = `Rebuild </script><!--#include virtual="/api/v1/me" --> the channel bridge`
)

func fakePetition(id int) *store.SEOPetition {
	district := 3
	at := time.Date(2026, 11, 2, 10, 30, 0, 0, time.UTC)
	p := &store.SEOPetition{
		ID: id, Title: "Rebuild the Perungavoor channel bridge", Body: petitionBody,
		DistrictID: &district, DistrictName: "Thiruvallur", DistrictNameLocal: "திருவள்ளூர்", Area: "Perungavoor",
		AuthorFirstName: "Kavitha", AuthorDistrict: "Villupuram", AuthorDistrictLocal: "விழுப்புரம்",
		SignatureCount: 27, DisplayStatus: store.PetitionResponseRequested, Indexable: true,
		CreatedAt: at, UpdatedAt: at.Add(48 * time.Hour),
	}
	switch id {
	case 5: // too thin to index
		p.Body, p.Indexable = "", false
	case 6:
		p.Title = hostileTitle
		p.Body = hostileTitle + "\n" + petitionBody
		p.AuthorFirstName = `<img src=x>`
	case 7:
		p.DisplayStatus, p.SignatureCount, p.Statewide = store.PetitionReplied, 1, true
		p.DistrictID, p.DistrictName, p.DistrictNameLocal, p.Area = nil, "", "", ""
		p.Response, p.DepartmentName, p.ResponderName = "The work is sanctioned.", "Highways", "Highways official"
		p.ResponseSource, p.ResponseURL = "official", "javascript:alert(1)"
	}
	return p
}

// Petition answers like the store: hidden (8), merged (9) and missing rows are nil.
func (f *fakeSEOSource) Petition(_ context.Context, id int) (*store.SEOPetition, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	if id >= 4 && id <= 7 {
		return fakePetition(id), nil
	}
	return nil, nil
}

func (f *fakeSEOSource) TopPetitions(context.Context) ([]store.SEOPetition, error) {
	if f.err != nil {
		return nil, f.err
	}
	var out []store.SEOPetition
	for id := 1; id <= 14; id++ {
		p := *fakePetition(4)
		p.ID = id
		if id == 1 {
			p.Title = hostileTitle
		}
		out = append(out, p)
	}
	return out, nil
}

func seoBodyGet(t *testing.T, h *SEOHeadHandler, requestURI string, hdr ...string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/seo/body?"+requestURI, nil)
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeBody(rec, req)
	return rec.Code, rec.Body.String()
}

var ldScript = regexp.MustCompile(`<script type="application/ld\+json" id="seo-ld">(.*?)</script>`)

// ldGraph parses the head's JSON-LD and returns its nodes by @type.
func ldGraph(t *testing.T, head string) map[string]map[string]any {
	t.Helper()
	m := ldScript.FindStringSubmatch(head)
	if m == nil {
		t.Fatalf("no JSON-LD in %s", head)
	}
	var doc struct {
		Graph []map[string]any `json:"@graph"`
	}
	if err := json.Unmarshal([]byte(m[1]), &doc); err != nil {
		t.Fatalf("JSON-LD does not parse: %v\n%s", err, m[1])
	}
	out := map[string]map[string]any{}
	for _, n := range doc.Graph {
		out[n["@type"].(string)] = n
	}
	return out
}

func TestSEOPetitionHead(t *testing.T) {
	h, _ := newTestSEO()
	_, head := seoGet(t, h, "/makkal-arangam/4?utm_source=x&district=3")
	for _, want := range []string{
		"<title>Rebuild the Perungavoor channel bridge — petition, Thiruvallur · NammaTN</title>",
		`<meta name="description" content="The bridge over the channel was closed`,
		`<link rel="canonical" href="https://nammatn.in/makkal-arangam/4">`,
		`<link rel="alternate" hreflang="ta" href="https://nammatn.in/makkal-arangam/4?lang=ta">`,
		`<meta property="og:type" content="article">`,
	} {
		if !strings.Contains(head, want) {
			t.Errorf("missing %s\nin %s", want, head)
		}
	}
	if strings.Contains(head, "robots") {
		t.Errorf("an indexable petition must not be noindex: %s", head)
	}
	g := ldGraph(t, head)
	post := g["DiscussionForumPosting"]
	for k, want := range map[string]any{
		"headline": "Rebuild the Perungavoor channel bridge", "text": petitionBody,
		"url": "https://nammatn.in/makkal-arangam/4", "inLanguage": "en",
		"datePublished": "2026-11-02T10:30:00Z", "dateModified": "2026-11-04T10:30:00Z",
	} {
		if post[k] != want {
			t.Errorf("JSON-LD %s = %v, want %v", k, post[k], want)
		}
	}
	if name := post["author"].(map[string]any)["name"]; name != "Kavitha" {
		t.Errorf("author is the first name only, got %v", name)
	}
	stat := post["interactionStatistic"].(map[string]any)
	if stat["userInteractionCount"] != float64(27) || stat["interactionType"] != "https://schema.org/EndorseAction" {
		t.Errorf("signatures = %v", stat)
	}
	if n := len(g["BreadcrumbList"]["itemListElement"].([]any)); n != 2 {
		t.Errorf("breadcrumb has %d items", n)
	}

	_, ta := seoGet(t, h, "/makkal-arangam/4?lang=ta")
	for _, want := range []string{
		"<title>Rebuild the Perungavoor channel bridge — மனு, திருவள்ளூர் · NammaTN</title>",
		`<link rel="canonical" href="https://nammatn.in/makkal-arangam/4?lang=ta">`,
		`<meta property="og:url" content="https://nammatn.in/makkal-arangam/4?lang=ta">`,
		`"name":"நம்ம TN மக்கள் அரங்கம்"`,
		`"inLanguage":"en"`, // the text's script, not the page's language
	} {
		if !strings.Contains(ta, want) {
			t.Errorf("tamil: missing %s\nin %s", want, ta)
		}
	}
	if got := seoTextLang("பாலத்தை மீண்டும் கட்டுங்கள் NH 45"); got != "ta" {
		t.Errorf("Tamil text = %q", got)
	}
}

func TestSEOPetitionThinAndMissingGetNoLDAndNoBody(t *testing.T) {
	h, _ := newTestSEO()
	for _, uri := range []string{
		"/makkal-arangam/5",                                                                           // thin
		"/makkal-arangam/8",                                                                           // hidden
		"/makkal-arangam/9",                                                                           // merged
		"/makkal-arangam/404",                                                                         // missing
		"/makkal-arangam/0", "/makkal-arangam/x", "/makkal-arangam/+4", "/makkal-arangam/99999999999", // not ids
		"/makkal-arangam/5?lang=ta",
	} {
		code, head := seoGet(t, h, uri)
		if code != http.StatusOK || !strings.Contains(head, `<meta name="robots" content="noindex, follow">`) {
			t.Errorf("%s: want noindex, got %d %s", uri, code, head)
		}
		for _, bad := range []string{"canonical", "hreflang", "ld+json"} {
			if strings.Contains(head, bad) {
				t.Errorf("%s: noindex page carries %s: %s", uri, bad, head)
			}
		}
		if code, body := seoBodyGet(t, h, uri); code != http.StatusNoContent || body != "" {
			t.Errorf("%s: want no body, got %d %q", uri, code, body)
		}
	}
}

func TestSEOPetitionBody(t *testing.T) {
	h, _ := newTestSEO()
	code, body := seoBodyGet(t, h, "/makkal-arangam/4")
	if code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	for _, want := range []string{
		`<main class="seo-body">`, "<h1>Rebuild the Perungavoor channel bridge</h1>",
		"<p>Kavitha · Villupuram</p>", "<p>Perungavoor, Thiruvallur</p>",
		"<p>Community goal reached · 27 signatures</p>",
		"<p><strong>Independent — not the Government’s Makkal Arangam portal.</strong></p>",
		"<p>The bridge over the channel was closed", "<p>Please rebuild the bridge before the next monsoon.</p>",
		"NammaTN is independent of the Government.",
		`<a href="/makkal-arangam">All petitions</a>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s\nin %s", want, body)
		}
	}
	if count(body, "<h1>") != 1 || strings.Contains(body, "<h2>") {
		t.Errorf("one heading and no empty reply: %s", body)
	}
	_, ta := seoBodyGet(t, h, "/makkal-arangam/4?lang=ta")
	for _, want := range []string{
		"<p>Kavitha · விழுப்புரம்</p>", "<p>Perungavoor, திருவள்ளூர்</p>",
		"<p>சமூக இலக்கு எட்டப்பட்டது · 27 கையெழுத்துகள்</p>", "<strong>சுயாதீனத் தளம் — அரசின் மக்கள் அரங்கம் இணையதளம் அல்ல.</strong>", `<a href="/makkal-arangam?lang=ta">`,
	} {
		if !strings.Contains(ta, want) {
			t.Errorf("tamil: missing %s\nin %s", want, ta)
		}
	}
	_, replied := seoBodyGet(t, h, "/makkal-arangam/7")
	for _, want := range []string{
		"<p>Statewide</p>", "<p>Reply recorded · 1 signature</p>", "<h2>Reply</h2>",
		"<strong>Highways official</strong>", "<p>The work is sanctioned.</p>",
	} {
		if !strings.Contains(replied, want) {
			t.Errorf("reply: missing %s\nin %s", want, replied)
		}
	}
	if strings.Contains(replied, "javascript:") {
		t.Errorf("only https sources are linked: %s", replied)
	}
}

// All petition text is citizen-written: it stays text in the head, the body and
// the structured data.
func TestSEOPetitionHostileTextStaysInert(t *testing.T) {
	h, _ := newTestSEO()
	_, head := seoGet(t, h, "/makkal-arangam/6")
	_, body := seoBodyGet(t, h, "/makkal-arangam/6")
	_, hubHead := seoGet(t, h, "/makkal-arangam")
	_, hubBody := seoBodyGet(t, h, "/makkal-arangam")
	for name, out := range map[string]string{"head": head, "body": body, "hub head": hubHead, "hub body": hubBody} {
		for _, bad := range []string{"<!--", "<img", "</script><"} {
			// The only </script> allowed closes the JSON-LD element itself.
			if bad == "</script><" {
				if count(out, "</script>") > 1 {
					t.Errorf("%s: more than one </script>: %s", name, out)
				}
				continue
			}
			if strings.Contains(out, bad) {
				t.Errorf("%s: %q reached the page: %s", name, bad, out)
			}
		}
	}
	if strings.Contains(body, "<script") || strings.Contains(hubBody, "<script") {
		t.Error("the body has no scripts")
	}
	if got := ldGraph(t, head)["DiscussionForumPosting"]["headline"]; got != hostileTitle {
		t.Errorf("headline round-trips as text, got %v", got)
	}
	if !strings.Contains(body, "&lt;/script&gt;&lt;!--#include") {
		t.Errorf("the body shows the text escaped: %s", body)
	}
}

func TestSEOPetitionHub(t *testing.T) {
	h, f := newTestSEO()
	_, head := seoGet(t, h, "/makkal-arangam")
	g := ldGraph(t, head)
	items := g["ItemList"]["itemListElement"].([]any)
	if len(items) != 12 || items[1].(map[string]any)["url"] != "https://nammatn.in/makkal-arangam/2" {
		t.Errorf("want the first 12 petitions, got %d %v", len(items), items)
	}
	if len(g["BreadcrumbList"]["itemListElement"].([]any)) != 2 {
		t.Errorf("breadcrumb: %v", g["BreadcrumbList"])
	}
	code, body := seoBodyGet(t, h, "/makkal-arangam")
	if code != http.StatusOK || count(body, "<li>") != 14 || count(body, "<h1>") != 1 {
		t.Fatalf("hub body %d: %s", code, body)
	}
	if !strings.Contains(body, "<h1>NammaTN Makkal Arangam</h1><p><strong>Independent — not the Government’s Makkal Arangam portal.</strong></p>") {
		t.Errorf("hub name and label: %s", body)
	}
	if !strings.Contains(body, `<li><a href="/makkal-arangam/2">Rebuild the Perungavoor channel bridge</a> · 27 signatures</li>`) {
		t.Errorf("hub links: %s", body)
	}
	if _, ta := seoBodyGet(t, h, "/makkal-arangam?lang=ta"); !strings.Contains(ta, "<h1>நம்ம TN மக்கள் அரங்கம்</h1>") || !strings.Contains(ta, `href="/makkal-arangam/2?lang=ta"`) {
		t.Errorf("tamil hub: %s", ta)
	}
	// A filtered list is a different page from the one the body would describe.
	if code, body := seoBodyGet(t, h, "/makkal-arangam?district=3"); code != http.StatusNoContent || body != "" {
		t.Errorf("filtered hub: %d %q", code, body)
	}
	if _, filtered := seoGet(t, h, "/makkal-arangam?district=3"); strings.Contains(filtered, "ld+json") {
		t.Errorf("filtered hub has no list data: %s", filtered)
	}
	// Without the petitions the page keeps its title and description.
	f.err = errors.New("db down")
	h.cache = map[string]seoCacheEntry{}
	code, head = seoGet(t, h, "/makkal-arangam")
	if code != http.StatusOK || !strings.Contains(head, "<title>NammaTN Makkal Arangam · NammaTN</title>") || strings.Contains(head, "ld+json") {
		t.Errorf("hub without a database: %d %s", code, head)
	}
}

func TestSEOBodyAnswersEmptyElsewhere(t *testing.T) {
	h, f := newTestSEO()
	for _, uri := range []string{"", "/", "/privacy", "/issues", "/makkal-arangam/4/x", "/makkal-arangamx", "not-a-path"} {
		if code, body := seoBodyGet(t, h, uri); code != http.StatusNoContent || body != "" {
			t.Errorf("%s: want empty 204, got %d %q", uri, code, body)
		}
	}
	if f.calls != 0 {
		t.Errorf("pages without a body cost no lookup, got %d", f.calls)
	}
	// Portal hosts, live or not.
	for _, host := range []string{"perambur.nammatn.in", "nowhere.nammatn.in"} {
		req := httptest.NewRequest(http.MethodGet, "/seo/body?/makkal-arangam/4", nil)
		req.Host = host
		req.Header.Set("X-Portal-Host", "1")
		rec := httptest.NewRecorder()
		h.ServeBody(rec, req)
		if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
			t.Errorf("%s: want empty 204, got %d", host, rec.Code)
		}
	}
	f.err = errors.New("db down")
	if code, body := seoBodyGet(t, h, "/makkal-arangam/4"); code != http.StatusNoContent || body != "" {
		t.Errorf("source error: want empty 204, got %d %q", code, body)
	}
}

// The head and body of one URL come from one cache entry.
func TestSEOPetitionCache(t *testing.T) {
	h, f := newTestSEO()
	seoGet(t, h, "/makkal-arangam/4")
	seoBodyGet(t, h, "/makkal-arangam/4")
	seoBodyGet(t, h, "/makkal-arangam/4/?district=9&type=junk")
	if f.calls != 1 || len(h.cache) != 1 {
		t.Errorf("want one lookup and one entry, got %d and %d", f.calls, len(h.cache))
	}
}

// The body's Tamil must be what the page renders: translations.ts, else the
// Makkal Arangam dictionary.
func TestSEOBodyTamilMatchesClient(t *testing.T) {
	line := regexp.MustCompile(`(?m)^\s*(?:'((?:[^'\\]|\\.)*)'|"((?:[^"\\]|\\.)*)"):\s*(?:'((?:[^'\\]|\\.)*)'|"((?:[^"\\]|\\.)*)"),?\s*$`)
	dict := map[string]string{}
	for _, path := range []string{"../../../src/app/core/i18n/translations.ts", "../../../src/app/pages/makkal-arangam/petitions.i18n.ts",
		"../../../src/app/ui/dashboard/dashboard.i18n.ts", "../../../src/app/ui/detail/detail.i18n.ts", "../../../src/app/pages/police/police-structure.i18n.ts",
		"../../../src/app/pages/energy/substation-detail.component.ts", "../../../src/app/pages/visit/visit.i18n.ts"} {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Skipf("app source not found: %v", err)
		}
		// Long entries put the value on its own line.
		src := regexp.MustCompile(`:\n\s+(['"])`).ReplaceAllString(string(b), ": $1")
		for _, m := range line.FindAllStringSubmatch(src, -1) {
			if _, ok := dict[m[1]+m[2]]; !ok {
				dict[m[1]+m[2]] = m[3] + m[4]
			}
		}
	}
	for k, v := range seoBodyTA {
		if dict[k] != v {
			t.Errorf("seoBodyTA[%q] = %q, the app has %q", k, v, dict[k])
		}
	}
	for status, label := range seoStatusLabel {
		if _, ok := seoBodyTA[label]; !ok {
			t.Errorf("status %s label %q has no Tamil", status, label)
		}
	}
}

func TestSEOResponderNamesDepartmentInReadersLanguage(t *testing.T) {
	p := fakePetition(7)
	p.DepartmentNameLocal = "நெடுஞ்சாலைகள் துறை"
	if got := seoResponder(p, seoI18n{}); got != "Highways official" {
		t.Errorf("en = %q", got)
	}
	if got := seoResponder(p, seoI18n{ta: true}); !strings.Contains(got, p.DepartmentNameLocal) || strings.Contains(got, "Highways") {
		t.Errorf("ta = %q", got)
	}
	p.DepartmentNameLocal = ""
	if got := seoResponder(p, seoI18n{ta: true}); !strings.Contains(got, "Highways") {
		t.Errorf("ta without a Tamil name = %q", got)
	}
}

// A petition across several districts names them, as the petition page does.
func TestSEOPetitionBodyNamesSeveralDistricts(t *testing.T) {
	p := fakePetition(8)
	p.Statewide, p.DistrictID, p.DistrictName, p.DistrictNameLocal, p.Area = true, nil, "", "", "Ignored"
	p.Districts = []store.PetitionDistrict{
		{ID: 25, Name: "Thanjavur", NameLocal: "தஞ்சாவூர்"},
		{ID: 30, Name: "Tiruchirappalli", NameLocal: "திருச்சிராப்பள்ளி"},
		{ID: 37, Name: "Villupuram"},
	}
	if got := seoPetitionBody(p, seoI18n{}).Place; got != "Thanjavur, Tiruchirappalli, Villupuram" {
		t.Errorf("en place = %q", got)
	}
	if got := seoPetitionBody(p, seoI18n{ta: true}).Place; got != "தஞ்சாவூர், திருச்சிராப்பள்ளி, Villupuram" {
		t.Errorf("ta place = %q", got)
	}
}
