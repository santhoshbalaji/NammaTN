package budgetwatch

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"nammatn/backend/internal/store"
)

type memSource struct {
	items, matches int
	err            error
}

type memStore struct {
	docs    map[string]store.BudgetWatchDocument
	sources map[string]memSource
	alerts  map[string]bool
}

func newMemStore() *memStore {
	return &memStore{docs: map[string]store.BudgetWatchDocument{}, sources: map[string]memSource{}, alerts: map[string]bool{}}
}

func (m *memStore) UpsertWatchSource(context.Context, string, string, string) error { return nil }
func (m *memStore) MarkWatchRun(_ context.Context, key string, items, matches int, err error) error {
	m.sources[key] = memSource{items, matches, err}
	return nil
}
func (m *memStore) BudgetWatchDocuments(_ context.Context, years []string) ([]store.BudgetWatchDocument, error) {
	var out []store.BudgetWatchDocument
	for _, d := range m.docs {
		for _, y := range years {
			if d.FiscalYear == y {
				out = append(out, d)
				break
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].URL < out[j].URL })
	return out, nil
}
func (m *memStore) SaveBudgetWatchDocument(_ context.Context, d store.BudgetWatchDocument) error {
	m.docs[d.URL] = d
	return nil
}
func (m *memStore) ClaimBudgetWatchAlert(_ context.Context, fy, ds, sig string) (bool, error) {
	k := fy + ds + sig
	if m.alerts[k] {
		return false, nil
	}
	m.alerts[k] = true
	return true, nil
}
func (m *memStore) ReleaseBudgetWatchAlert(_ context.Context, fy, ds, sig string) error {
	delete(m.alerts, fy+ds+sig)
	return nil
}
func (m *memStore) AdminUserIDs(context.Context) ([]string, error) { return []string{"admin-1"}, nil }

type memNotifier struct{ sent []store.NotifyInput }

func (n *memNotifier) EmitMany(_ context.Context, _ []string, in store.NotifyInput) error {
	n.sent = append(n.sent, in)
	return nil
}

func pdf(fill string) []byte {
	return []byte("%PDF-1.7\n" + strings.Repeat(fill, 60<<10))
}

type served struct {
	body        []byte
	contentType string
	modified    string // enables conditional GETs
	noHead      bool
}

type site struct {
	mu    sync.Mutex
	files map[string]served
	hits  map[string]int
}

func newSite() *site { return &site{files: map[string]served{}, hits: map[string]int{}} }

func (s *site) put(path string, f served) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.files[path] = f
}

func (s *site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	f, ok := s.files[r.URL.Path]
	s.hits[r.Method+" "+r.URL.Path]++
	s.mu.Unlock()
	if !strings.HasPrefix(r.UserAgent(), "NammaTN-budgetwatch/") || strings.Contains(r.UserAgent(), "@") {
		http.Error(w, "bad user agent", http.StatusTeapot)
		return
	}
	if !ok {
		http.NotFound(w, r)
		return
	}
	if r.Method == http.MethodHead && f.noHead {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if f.modified != "" {
		w.Header().Set("Last-Modified", f.modified)
		if r.Header.Get("If-Modified-Since") == f.modified {
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}
	ct := f.contentType
	if ct == "" {
		ct = "application/pdf"
	}
	w.Header().Set("Content-Type", ct)
	_, _ = w.Write(f.body)
}

// demandPage lists demand books 1..n for 2027-28 in the publications table.
func demandPage(n int) served {
	var b strings.Builder
	b.WriteString("<table>")
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, `<tr><td>2027-2028</td><td><a href="/docs/DemandBook_%d.pdf">%02d. DEPARTMENT</a></td></tr>`, i, i)
	}
	b.WriteString(`<tr><td>2026-2027</td><td><a href="/docs/old.pdf">01. DEPARTMENT</a></td></tr></table>`)
	return served{body: []byte(b.String()), contentType: "text/html"}
}

func htmlPage(s string) served { return served{body: []byte(s), contentType: "text/html"} }

type rig struct {
	w      *Watcher
	store  *memStore
	notify *memNotifier
	site   *site
	t      *testing.T
}

func newRig(t *testing.T) *rig {
	t.Helper()
	s := newSite()
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	// Every listing answers with some unrelated document until a test changes it.
	s.put("/publications", htmlPage(fixture(t, "publications_2026.html")))
	s.put("/speech", htmlPage(`<table><tr><td>2026-2027</td><td><a href="/docs/old.pdf">x</a></td></tr></table>`))
	s.put("/mtfp", htmlPage(`<table><tr><td>2026-2027</td><td><a href="/docs/old.pdf">x</a></td></tr></table>`))
	s.put("/cag358", htmlPage(`<h5>2024-25</h5><a href="/uploads/state_accounts_report/a-2024-25.pdf">View</a>`))
	s.put("/cag359", htmlPage(`<h5>2024-25</h5><a href="/uploads/state_accounts_report/f-2024-25.pdf">View</a>`))
	s.put("/rbi", htmlPage(`<table><tr><td>State Finances: A Study of Budgets of 2025-26</td></tr></table>`))
	m, n := newMemStore(), &memNotifier{}
	w := New(m, n)
	w.delay = 0
	w.src = Sources{
		Publications: srv.URL + "/publications", Speech: srv.URL + "/speech", MTFP: srv.URL + "/mtfp",
		PolicyNoteBase: srv.URL + "/pn/", CAGAppropriation: srv.URL + "/cag358", CAGFinance: srv.URL + "/cag359",
		RBIIndex: srv.URL + "/rbi",
	}
	w.targets = func(time.Time) (Targets, error) {
		return Targets{Budget: "2027-28", CAG: "2025-26", RBI: "2026-27", PolicyCodes: []string{"agri", "energy", "revenue"}}, nil
	}
	return &rig{w: w, store: m, notify: n, site: s, t: t}
}

func (r *rig) poll() map[string]Dataset {
	r.t.Helper()
	if !r.w.Run(context.Background()) {
		r.t.Fatal("already running")
	}
	targets, _ := r.w.targets(time.Now())
	docs, _ := r.store.BudgetWatchDocuments(context.Background(), []string{targets.Budget, targets.CAG, targets.RBI})
	out := map[string]Dataset{}
	for _, d := range Summaries(targets, docs) {
		out[d.Key] = d
	}
	return out
}

const speechRow = `<table><tr><td>2027-2028</td><td><a href="/docs/BS.pdf"><img></a></td></tr></table>`

func TestTwoPollsThenDetectedAndNotifiedOnce(t *testing.T) {
	r := newRig(t)
	got := r.poll()
	for key, d := range got {
		if d.State != StateNone || len(d.Documents) != 0 {
			t.Fatalf("%s before publication: %+v", key, d)
		}
	}
	r.site.put("/speech", htmlPage(speechRow))
	r.site.put("/docs/BS.pdf", served{body: pdf("a"), modified: "Mon, 01 Feb 2027 10:00:00 GMT"})
	got = r.poll()
	if d := got[DatasetSpeech]; d.State != StateNone || d.NextAction != actionSecond || len(r.notify.sent) != 0 {
		t.Fatalf("one sighting must not count: %+v, %d sent", d, len(r.notify.sent))
	}
	first := r.store.docs[r.w.src.Speech[:strings.LastIndex(r.w.src.Speech, "/")]+"/docs/BS.pdf"]
	got = r.poll() // the file answers 304 this time
	d := got[DatasetSpeech]
	if d.State != StateDetected || d.Found != 1 || d.Documents[0].SHA256 == "" || d.Documents[0].SHA256 != first.SHA256 {
		t.Fatalf("second sighting: %+v", d)
	}
	r.poll()
	if len(r.notify.sent) != 1 || r.notify.sent[0].Type != "budget_watch_speech_2027-28" || r.notify.sent[0].TitleTa == "" {
		t.Fatalf("notifications: %+v", r.notify.sent)
	}

	// The file is replaced: same address, new content.
	r.site.put("/docs/BS.pdf", served{body: pdf("b"), modified: "Tue, 02 Feb 2027 10:00:00 GMT"})
	d = r.poll()[DatasetSpeech]
	if d.State != StateChanged || d.ChangedAt == nil || d.Documents[0].PreviousSHA256 != first.SHA256 || d.Documents[0].SHA256 == first.SHA256 {
		t.Fatalf("replaced file: %+v", d)
	}
	r.poll()
	if len(r.notify.sent) != 2 || !strings.Contains(r.notify.sent[1].Title, "replaced") {
		t.Fatalf("one notification for the change: %+v", r.notify.sent)
	}
}

func TestSoftNotFoundAndSmallFilesDoNotCount(t *testing.T) {
	r := newRig(t)
	r.site.put("/speech", htmlPage(speechRow))
	r.site.put("/mtfp", htmlPage(`<table><tr><td>2027-2028</td><td><a href="/docs/mtfp.pdf"><img></a></td></tr></table>`))
	r.site.put("/docs/BS.pdf", htmlPage(fixture(t, "soft404.html"))) // HTTP 200, text/html, .pdf address
	r.site.put("/docs/mtfp.pdf", served{body: []byte("%PDF-1.7 tiny")})
	r.poll()
	r.poll()
	got := r.poll()
	for key, want := range map[string]string{DatasetSpeech: "not a PDF", DatasetMTFP: "KB"} {
		d := got[key]
		if d.State != StateNone || d.NextAction != actionFailed || len(d.Documents) != 1 || !strings.Contains(d.Documents[0].CheckError, want) {
			t.Fatalf("%s: %+v", key, d)
		}
	}
	if len(r.notify.sent) != 0 {
		t.Fatalf("notified: %+v", r.notify.sent)
	}
}

func TestSightingsMustBeConsecutive(t *testing.T) {
	r := newRig(t)
	r.site.put("/speech", htmlPage(speechRow))
	r.site.put("/docs/BS.pdf", served{body: pdf("a")})
	r.poll()
	r.site.put("/speech", htmlPage(`<table><tr><td>2026-2027</td><td><a href="/docs/old.pdf">x</a></td></tr></table>`))
	r.poll()
	r.site.put("/speech", htmlPage(speechRow))
	if d := r.poll()[DatasetSpeech]; d.State != StateNone {
		t.Fatalf("a gap restarts the count: %+v", d)
	}
	if d := r.poll()[DatasetSpeech]; d.State != StateDetected {
		t.Fatalf("then two in a row: %+v", d)
	}
}

func TestDemandBooksArriveThenBecomeOneTask(t *testing.T) {
	r := newRig(t)
	r.site.put("/publications", demandPage(49))
	for i := 1; i <= 50; i++ {
		r.site.put(fmt.Sprintf("/docs/DemandBook_%d.pdf", i), served{body: pdf("d")})
	}
	r.poll()
	d := r.poll()[DatasetDemandBooks]
	if d.State != StateArriving || d.Found != 49 || d.Expected != 57 || len(r.notify.sent) != 0 {
		t.Fatalf("49 books: %s %d/%d, %d sent", d.State, d.Found, d.Expected, len(r.notify.sent))
	}
	if d.Documents[0].Item != "1" || d.Documents[9].Item != "10" {
		t.Fatalf("numeric order: %s %s", d.Documents[0].Item, d.Documents[9].Item)
	}
	r.site.put("/publications", demandPage(50))
	r.poll()
	d = r.poll()[DatasetDemandBooks]
	if d.State != StateDetected || d.Found != 50 || len(r.notify.sent) != 1 {
		t.Fatalf("50 books: %s %d, %d sent", d.State, d.Found, len(r.notify.sent))
	}
}

func TestSameLinkOnTwoPagesIsOneSighting(t *testing.T) {
	r := newRig(t)
	menu := `<a href="/docs/CITIZEN-BUDGET-2027-28.pdf">Citizen Budget</a>`
	r.site.put("/speech", htmlPage(menu))
	r.site.put("/mtfp", htmlPage(menu))
	r.site.put("/docs/CITIZEN-BUDGET-2027-28.pdf", served{body: pdf("c")})
	if d := r.poll()[DatasetCitizenBudget]; d.State != StateNone || d.Documents[0].SeenCount != 1 {
		t.Fatalf("one poll: %+v", d)
	}
}

func TestPolicyNoteProbes(t *testing.T) {
	r := newRig(t)
	r.site.put("/pn/agri_e_pn_2027_28.pdf", served{body: pdf("p"), modified: "Mon, 01 Mar 2027 10:00:00 GMT"})
	r.site.put("/pn/energy_e_pn_2027_28.pdf", served{body: pdf("q"), noHead: true}) // HEAD refused: ranged GET
	r.site.put("/pn/revenue_e_pn_2027_28.pdf", htmlPage(fixture(t, "soft404.html")))
	r.poll()
	d := r.poll()[DatasetPolicyNotes]
	// The soft "not found" at a guessed address is not recorded at all.
	if d.State != StateDetected || d.Found != 2 || d.Expected != 3 || len(d.Documents) != 2 {
		t.Fatalf("policy notes: %+v", d)
	}
	if d.Documents[0].Item != "agri" || d.Documents[1].Item != "energy" {
		t.Fatalf("items: %+v", d.Documents)
	}
	if r.site.hits["HEAD /pn/agri_e_pn_2027_28.pdf"] != 1 {
		t.Fatalf("a recorded note is not probed again: %v", r.site.hits)
	}
	if s := r.store.sources[SourcePolicyNotes]; s.err != nil || s.items != 3 || s.matches != 2 {
		t.Fatalf("source: %+v", s)
	}
}

func TestRBIListingAndCAGAccounts(t *testing.T) {
	r := newRig(t)
	r.site.put("/rbi", htmlPage(`<table><tr><td>State Finances: A Study of Budgets of 2026-27</td><td><a href="https://elsewhere.example/x.pdf">PDF</a></td></tr></table>`))
	r.site.put("/cag359", htmlPage(`<h5>Finance Accounts VOL-I 2025-26</h5><a href="/uploads/state_accounts_report/f1.pdf">View</a>
		<h5>x 2025-26</h5><a href="https://elsewhere.example/uploads/state_accounts_report/f2.pdf">View</a>`))
	r.site.put("/uploads/state_accounts_report/f1.pdf", served{body: pdf("f")})
	r.poll()
	got := r.poll()
	// A link to a host that is not official is dropped.
	if d := got[DatasetRBI]; d.State != StateNone || len(d.Documents) != 0 {
		t.Fatalf("rbi off-site link: %+v", d)
	}
	if d := got[DatasetCAGFinance]; d.State != StateDetected || d.FiscalYear != "2025-26" || len(d.Documents) != 1 {
		t.Fatalf("cag finance: %+v", d)
	}
	r.site.put("/rbi", htmlPage(`<table><tr><td>State Finances: A Study of Budgets of 2026-27</td></tr></table>`))
	r.poll()
	if d := r.poll()[DatasetRBI]; d.State != StateDetected || !d.Documents[0].ListingOnly {
		t.Fatalf("rbi listing: %+v", d)
	}
}

func TestUnreachableSourcesAreRecordedNotFatal(t *testing.T) {
	r := newRig(t)
	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close()
	r.w.src.Publications = dead.URL + "/publications"
	r.w.src.PolicyNoteBase = dead.URL + "/pn/"
	r.site.put("/speech", htmlPage(speechRow))
	r.site.put("/docs/BS.pdf", served{body: pdf("a")})
	r.poll()
	got := r.poll()
	if r.store.sources[SourcePublications].err == nil || r.store.sources[SourcePolicyNotes].err == nil {
		t.Fatalf("sources: %+v", r.store.sources)
	}
	if got[DatasetSpeech].State != StateDetected || r.store.sources[SourceSpeech].err != nil {
		t.Fatalf("the other sources still work: %+v", got[DatasetSpeech])
	}
	// A server error on a confirmed document concludes nothing.
	srv := r.site.files["/docs/BS.pdf"]
	delete(r.site.files, "/docs/BS.pdf")
	d := r.poll()[DatasetSpeech]
	if d.State != StateDetected || d.Documents[0].CheckError != "HTTP 404" {
		t.Fatalf("missing after confirmation: %+v", d)
	}
	r.site.put("/docs/BS.pdf", srv)
	if d := r.poll()[DatasetSpeech]; d.State != StateDetected || d.Documents[0].CheckError != "" {
		t.Fatalf("back again: %+v", d)
	}
}
