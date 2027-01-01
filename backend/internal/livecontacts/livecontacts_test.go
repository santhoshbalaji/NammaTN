package livecontacts

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParsePolicePublicPage(t *testing.T) {
	page, err := policeSectionBody(fixture(t, "police_public_district.json"))
	if err != nil {
		t.Fatal(err)
	}
	cs := ParsePolicePublicPage(page)
	// Vacant rows dropped; the PIO row is kept under its own role; the station
	// rows carry the station landline, falling back to the mobile.
	want := []Contact{
		{Name: "N. Arunkumar", Designation: "SUPERINTENDENT OF POLICE", Office: "Testpur", Phone: "0400-2000001", Email: "sp.test@tncctns.gov.in"},
		{Name: "Venu", Designation: "ADDITIONAL SUPERINTENDENT OF POLICE", Office: "Testpur", Phone: "9000000201"},
		{Name: "Public Information Officer", Designation: "Public Information Officer", Office: "ADSP - Hqrs", Phone: "0400-2000001", Email: "sp.test@tncctns.gov.in"},
		{Name: "Meena R, IPS", Designation: "DEPUTY SUPERINTENDENT OF POLICE", Office: "Northtown", Phone: "9000000301", Email: "dsp.north@tncctns.gov.in"},
		{Name: "Kala S", Designation: "Station House Officer", Office: "Northtown", Phone: "94981-00401", Email: "sho.north@tncctns.gov.in"},
		{Name: "Ravi K", Designation: "Station House Officer", Office: "Southtown", Phone: "9000000403", Email: "sho.south@tncctns.gov.in"},
	}
	if len(cs) != len(want) {
		t.Fatalf("contacts = %d (%+v), want %d", len(cs), cs, len(want))
	}
	for i, w := range want {
		w.Key = ContactKey(w.Name, w.Designation)
		if cs[i] != w {
			t.Errorf("contact %d = %+v, want %+v", i, cs[i], w)
		}
	}
	// The roster spells the SP "Arunkumar N", post without the abbreviation.
	if cs[0].Key != ContactKey("Arunkumar N", "Superintendent of Police") {
		t.Fatalf("SP key %q does not match the roster spelling", cs[0].Key)
	}

	unit, _ := policeSectionBody(fixture(t, "police_public_unit.json"))
	us := ParsePolicePublicPage(unit)
	if len(us) != 1 || us[0].Designation != "DGP CB CID" || us[0].Name != "B. Devi, IPS" || us[0].Phone != "044-20000001" || us[0].Office != "" {
		t.Fatalf("special unit = %+v (control room has no officer and is skipped)", us)
	}
}

func TestFirstListedPhone(t *testing.T) {
	for in, want := range map[string]string{
		"9958380462 04652-220417":                     "9958380462",
		"04151 - 221313":                              "04151 - 221313",
		"8851541380 0427-2274747/2403399,94981-55055": "8851541380",
		"044-28448000,044-28447701":                   "044-28448000",
		"94981-01412":                                 "94981-01412",
		"-":                                           "",
	} {
		if got := FirstListedPhone(in); got != want {
			t.Errorf("FirstListedPhone(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPoliceSectionFor(t *testing.T) {
	for _, tc := range []struct{ unit, code, page string }{
		{"MADURAI", "MDU-D-1772453899941-533102", PoliceContactPage},
		{"MADURAI CITY", "MDU-C-1772791311406-533102", PoliceContactPage},
		{"THE NILGIRIS", "", PoliceContactPage},
		{"CBCID SOUTH", "", PoliceSpecialUnitContactPage},
		{"CSCID - MADURAI", "", PoliceSpecialUnitContactPage},
	} {
		s, ok := PoliceSectionFor(tc.unit)
		if !ok || s.PageURL() != tc.page || (tc.code != "" && s.Code != tc.code) {
			t.Errorf("PoliceSectionFor(%q) = %+v, %v", tc.unit, s, ok)
		}
	}
	if s, ok := PoliceSectionFor("Q-BRANCH CID"); ok {
		t.Errorf("unmapped unit resolved to %+v", s)
	}
}

func TestParseSecretaries(t *testing.T) {
	secs := ParseSecretaries(string(fixture(t, "secretaries.html")))
	if len(secs) != 2 {
		t.Fatalf("secretaries = %d, want 2", len(secs))
	}
	a := secs[0]
	if a.Department != "Agriculture - Farmers Welfare Department" || a.Name != "Thiru N Testname IAS" ||
		a.Designation != "Agricultural Production Commissioner and Secretary to Government" ||
		a.Phone != "20000001" || a.Email != "agrisec@example.gov.in" {
		t.Fatalf("secretary = %+v", a)
	}
	if secs[1].Department != "BC, MBC & Minorities Welfare Department" || secs[1].Email != "bcsec@example.gov.in" {
		t.Fatalf("secretary 2 = %+v", secs[1])
	}
}

func TestParseCollectors(t *testing.T) {
	cs := ParseCollectors(string(fixture(t, "collectors.html")))
	if len(cs) != 2 {
		t.Fatalf("collectors = %d, want 2", len(cs))
	}
	if cs[0].District != "Ariyalur" || cs[0].Name != "Tmt N. Testname, IAS.," || cs[0].Phone != "200001" || cs[0].Email != "collrtest@example.in" {
		t.Fatalf("collector = %+v", cs[0])
	}
	if cs[1].District != "The Nilgiris" || cs[1].Email != "" || FirstPhone(cs[1].Phone) != "0423-2000003" {
		t.Fatalf("collector 2 = %+v", cs[1])
	}
}

func TestParseHOD(t *testing.T) {
	links := ParseHODLinks(string(fixture(t, "hod_list.html")))
	if len(links) != 2 || links[1].Organisation != "Directorate of Test & Samples" ||
		links[0].URL != HODDetailBase+"MTAzOQ==&category_value=NA==" {
		t.Fatalf("links = %+v", links)
	}
	rows := ParseHODDetail(string(fixture(t, "hod_detail.html")))
	if len(rows) != 2 || rows[0].Designation != "Director (ADW)" || rows[0].Phone != "20000005, 20000006" {
		t.Fatalf("rows = %+v", rows)
	}
	if got := CleanOfficerName(rows[0].Name); got != "K. Testraj, IAS" {
		t.Fatalf("clean name = %q", got)
	}
	if CleanOfficerName(rows[1].Name) != "" {
		t.Fatal("placeholder '-' must clean to empty")
	}
}

func TestNameKey(t *testing.T) {
	same := [][2]string{
		{"Tmt N. Mirunalini, IAS.,", "Mirunalini N"},
		{"Dr K. Senthil Raj, IAS.,", "K. Senthil Raj, IAS"},
		{"Thiru V. Dakshinamoorthy, IAS.,", "V Dakshinamoorthy"},
	}
	for _, p := range same {
		if NameKey(p[0]) != NameKey(p[1]) {
			t.Errorf("NameKey(%q)=%q != NameKey(%q)=%q", p[0], NameKey(p[0]), p[1], NameKey(p[1]))
		}
	}
	if NameKey("A. Kumar") == NameKey("B. Kumar") {
		t.Error("different initials must not collide")
	}
}

// fakeClock lets the cache tests advance time deterministically.
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fakeClock) now() time.Time      { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *fakeClock) add(d time.Duration) { c.mu.Lock(); c.t = c.t.Add(d); c.mu.Unlock() }

func TestCacheTTLAndStaleFallback(t *testing.T) {
	clk := &fakeClock{t: time.Date(2026, 11, 15, 10, 0, 0, 0, time.UTC)}
	c := NewCache(time.Hour, time.Second)
	c.now = clk.now
	ctx := context.Background()
	var calls int32
	fail := false
	fetch := func(context.Context) (any, error) {
		atomic.AddInt32(&calls, 1)
		if fail {
			return nil, errors.New("down")
		}
		return "v", nil
	}

	l := c.Get(ctx, "k", fetch)
	if l.Value != "v" || l.Stale || !l.FetchedAt.Equal(clk.now()) {
		t.Fatalf("first = %+v", l)
	}
	first := l.FetchedAt
	clk.add(30 * time.Minute)
	if l = c.Get(ctx, "k", fetch); calls != 1 || l.Stale {
		t.Fatalf("within TTL must hit cache: calls=%d %+v", calls, l)
	}

	// Expired + source down → last copy, marked stale, original fetchedAt.
	clk.add(time.Hour)
	fail = true
	l = c.Get(ctx, "k", fetch)
	if calls != 2 || l.Value != "v" || !l.Stale || !l.FetchedAt.Equal(first) {
		t.Fatalf("stale fallback: calls=%d %+v", calls, l)
	}
	// Within the failure backoff the source is not retried.
	if l = c.Get(ctx, "k", fetch); calls != 2 || !l.Stale {
		t.Fatalf("backoff: calls=%d %+v", calls, l)
	}
	// After the backoff, a recovered source refreshes the entry.
	clk.add(2 * time.Minute)
	fail = false
	if l = c.Get(ctx, "k", fetch); calls != 3 || l.Stale || l.Value != "v" {
		t.Fatalf("recovered: calls=%d %+v", calls, l)
	}

	// Never fetched + source down → empty lookup.
	fail = true
	if l = c.Get(ctx, "other", fetch); l.Value != nil || !l.FetchedAt.IsZero() || l.Stale {
		t.Fatalf("empty: %+v", l)
	}
}

func TestCacheSingleflight(t *testing.T) {
	c := NewCache(time.Hour, 5*time.Second)
	var calls int32
	release := make(chan struct{})
	fetch := func(context.Context) (any, error) {
		atomic.AddInt32(&calls, 1)
		<-release
		return 42, nil
	}
	var wg sync.WaitGroup
	results := make([]Lookup, 20)
	for i := range results {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i] = c.Get(context.Background(), "k", fetch)
		}(i)
	}
	time.Sleep(50 * time.Millisecond)
	close(release)
	wg.Wait()
	if calls != 1 {
		t.Fatalf("fetch ran %d times, want 1", calls)
	}
	for _, r := range results {
		if r.Value != 42 {
			t.Fatalf("result = %+v", r)
		}
	}
}

func TestCacheCallerCancelDoesNotPoison(t *testing.T) {
	c := NewCache(time.Hour, 5*time.Second)
	release := make(chan struct{})
	fetch := func(ctx context.Context) (any, error) {
		<-release
		return "ok", ctx.Err()
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if l := c.Get(ctx, "k", fetch); l.Value != nil {
		t.Fatalf("cancelled caller should return empty, got %+v", l)
	}
	close(release)
	// The detached fetch completes and fills the cache for the next caller.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if l := c.Get(context.Background(), "k", fetch); l.Value == "ok" {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("detached fetch never populated the cache")
}

func TestServiceFetchesAndFallsBack(t *testing.T) {
	var down atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down.Load() {
			http.Error(w, "boom", http.StatusBadGateway)
			return
		}
		if ua := r.Header.Get("User-Agent"); ua != UserAgent {
			t.Errorf("User-Agent = %q", ua)
		}
		switch r.URL.Path {
		case "/section":
			var req struct {
				Code string `json:"appSectionCode"`
			}
			if r.Method != http.MethodPost || json.NewDecoder(r.Body).Decode(&req) != nil || req.Code != "MDU-D-1772453899941-533102" {
				t.Errorf("section request %s %+v", r.Method, req)
			}
			_, _ = w.Write(fixture(t, "police_public_district.json"))
		case "/collectors":
			_, _ = w.Write(fixture(t, "collectors.html"))
		case "/secretaries":
			_, _ = w.Write(fixture(t, "secretaries.html"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	s := New()
	s.policeSectionURL = srv.URL + "/section"
	s.collectorsURL = srv.URL + "/collectors"
	s.secretariesURL = srv.URL + "/secretaries"
	ctx := context.Background()

	p := s.PoliceUnit(ctx, "MADURAI")
	if len(p.Contacts) != 6 || p.FetchedAt == nil || p.Stale || p.SourceURL != PoliceContactPage {
		t.Fatalf("police = %+v", p)
	}
	col := s.Collectors(ctx)
	if len(col.Contacts) != 2 || col.Contacts[1].Phone != "0423-2000003" || col.SourceURL != CollectorsURL {
		t.Fatalf("collectors = %+v", col)
	}
	sec := s.Secretaries(ctx)
	if len(sec.Contacts) != 2 || sec.Contacts[0].Email != "agrisec@example.gov.in" {
		t.Fatalf("secretaries = %+v", sec)
	}

	// Source down, nothing cached for this unit → empty, no fetchedAt.
	down.Store(true)
	empty := s.PoliceUnit(ctx, "MADURAI CITY")
	if len(empty.Contacts) != 0 || empty.FetchedAt != nil || empty.Stale {
		t.Fatalf("empty = %+v", empty)
	}
	if HostOf(empty.SourceURL) != "www.police.tn.gov.in" {
		t.Fatalf("host = %q", HostOf(empty.SourceURL))
	}
}

func TestOfficerDisplayName(t *testing.T) {
	for in, want := range map[string]string{
		"Thiru . Venu":                   "Venu",
		"Thiru.Chardrakumar":             "Chardrakumar",
		"Tmt.S. Kala":                    "S. Kala",
		"Thiru N. Devanathan ":           "N. Devanathan",
		"Aswini, IPS":                    "Aswini, IPS",
		"ThiruV. Maniyarasan":            "V. Maniyarasan",
		"Thirumurugan.K":                 "Thirumurugan.K",
		"Tmt. S. AmuthaTmt. A. Nagamani": "S. Amutha, A. Nagamani",
	} {
		if got := officerDisplayName(in); got != want {
			t.Errorf("officerDisplayName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCleanPoliceNameDoubled(t *testing.T) {
	for in, want := range map[string]string{
		"Sethumanimathavan C Sethumanimathavan C": "Sethumanimathavan C",
		"Ravi Ravi":     "Ravi",
		"Ravi Kumar":    "Ravi Kumar",
		"A B A":         "A B A",
		" null ":        "",
		"Kala S Kala S": "Kala S",
	} {
		if got := CleanPoliceName(in); got != want {
			t.Errorf("CleanPoliceName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPoliceOwnSectionFor(t *testing.T) {
	if _, ok := PoliceOwnSectionFor("MADURAI"); !ok {
		t.Error("MADURAI has its own block")
	}
	if _, ok := PoliceOwnSectionFor("THE NILGIRIS"); !ok {
		t.Error("THE NILGIRIS (alias) has its own block")
	}
	// CB-CID branches share the CB CID block: not a roster of their own.
	if _, ok := PoliceOwnSectionFor("CBCID SOUTH"); ok {
		t.Error("CBCID SOUTH must not take the shared CB CID block as its roster")
	}
	if _, ok := PoliceSectionFor("CBCID SOUTH"); !ok {
		t.Error("CBCID SOUTH still gets the shared block for contacts")
	}
}
