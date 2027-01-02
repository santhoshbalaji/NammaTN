package handler

import (
	"bufio"
	"context"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"nammatn/backend/internal/store"
)

type fakeSEOSource struct {
	err   error
	calls int
}

func (f *fakeSEOSource) Hospital(_ context.Context, id int) (*store.SEOHospital, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	if id == 1281 {
		return &store.SEOHospital{ID: 1281, Name: "PHC RASANAYAKANPATTI", HospitalType: "PHC", DistrictName: "PUDUKKOTTAI"}, nil
	}
	if id != 1280 {
		return nil, nil
	}
	return &store.SEOHospital{
		ID: 1280, Name: "RAJIV GANDHI GOVERNMENT GENERAL HOSPITAL", HospitalType: "Medical College",
		DistrictName: "CHENNAI", TalukName: "Chennai", BedsTotal: 3000, IsEmergency: true,
		Specialties: []string{"Cardiology", "Neurology"},
	}, nil
}

func (f *fakeSEOSource) HospitalTotals(context.Context) (*store.HospitalStats, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &store.HospitalStats{Total: 2621, Districts: 38, MedicalColleges: 41, PHCs: 1852}, nil
}

func (f *fakeSEOSource) Station(_ context.Context, id int) (*store.SEOStation, error) {
	if id != 291 {
		return nil, nil
	}
	return &store.SEOStation{ID: 291, Name: "Somangalam", StationType: "law_and_order", DistrictName: "Kancheepuram", TalukName: "Sriperumbudur",
		NameLocal: "சோமங்கலம்", UnitID: 12, UnitName: "KANCHEEPURAM", DistrictID: 3,
		Officers: []store.SEOOfficer{{Name: "M.HARISH <KUMAR>", Designation: "INSPECTOR OF POLICE"}},
		Contacts: []store.SEOOfficer{{Name: "K. Shanmugam", Designation: "SUPERINTENDENT OF POLICE", IsCommand: true, IsIPS: true}}}, nil
}

func (f *fakeSEOSource) PoliceOffice(_ context.Context, id int) (*store.SEOPoliceOffice, error) {
	switch id {
	case 7:
		return &store.SEOPoliceOffice{ID: 7, Name: "ARIYALUR", UnitType: "District", StationCount: 18, OfficerCount: 42,
			HeadName: "S. Selvaraj", HeadDesignation: "SUPERINTENDENT OF POLICE", DistrictID: 1, DistrictName: "Ariyalur", Zone: "Central",
			Officers: []store.SEOOfficer{
				{Name: "S. Selvaraj", Designation: "SUPERINTENDENT OF POLICE", RankOrder: 1, IsCommand: true, IsIPS: true},
				{Name: "A. Ravi", Designation: "DEPUTY SUPERINTENDENT OF POLICE", Station: "Jayankondam", RankOrder: 3, IsCommand: true},
				{Name: "B. Mani", Designation: "INSPECTOR OF POLICE", RankOrder: 5},
			}}, nil
	case 8:
		return &store.SEOPoliceOffice{ID: 8, Name: "COIMBATORE CITY", UnitType: "City", OfficerCount: 5}, nil
	case 9:
		return &store.SEOPoliceOffice{ID: 9, Name: "CB-CID", UnitType: "Special Unit", DisplayName: "Crime Branch CID", OfficerCount: 3}, nil
	}
	return nil, nil
}

func (f *fakeSEOSource) District(_ context.Context, slug string) (*store.SEODistrict, error) {
	switch slug {
	case "madurai":
		return &store.SEODistrict{Slug: "madurai", Name: "Madurai", NameLocal: "மதுரை", Overview: "Temple city on the Vaigai."}, nil
	case "ariyalur":
		return &store.SEODistrict{Slug: "ariyalur", Name: "Ariyalur", NameLocal: "ARIYALUR"}, nil
	}
	return nil, nil
}

func (f *fakeSEOSource) Heritage(_ context.Context, slug string) (*store.SEOHeritage, error) {
	if slug != "brihadisvara-temple" {
		return nil, nil
	}
	return &store.SEOHeritage{Slug: slug, Name: "Brihadisvara Temple", NameLocal: "பெருவுடையார் கோயில்", Summary: "Chola temple <1010 CE>.", SummaryLocal: "சோழர் கோயில்."}, nil
}

func (f *fakeSEOSource) Department(_ context.Context, slug string) (*store.SEODepartment, error) {
	if slug == "mudhalvarin-mugavari" {
		return &store.SEODepartment{Slug: slug, Name: "Mudalvarin Mugavari Department", Description: "CM's cell."}, nil
	}
	if slug != "health" {
		return nil, nil
	}
	return &store.SEODepartment{Slug: "health", Name: "Health & Family Welfare", Description: "Public health."}, nil
}

func (f *fakeSEOSource) WaterAsset(_ context.Context, id int) (*store.SEOWaterAsset, error) {
	switch id {
	case 77:
		return &store.SEOWaterAsset{ID: 77, Name: "PERIYA ERI", NameLocal: "பெரிய ஏரி", AssetType: "tank", BasinName: "VAIGAI",
			CapacityMcft: 41.6, AreaHa: 120.4, DistrictName: "MADURAI", TalukName: "Melur", HasPublicIssues: true}, nil
	case 78:
		return &store.SEOWaterAsset{ID: 78, Name: "N/A", AssetType: "tank", DistrictName: "Madurai", HasPublicIssues: true}, nil
	case 79:
		// Large reservoir with data of its own, but no public citizen report.
		return &store.SEOWaterAsset{ID: 79, Name: "VAIGAI DAM", AssetType: "reservoir", CapacityMcft: 6143,
			AreaHa: 2419, DistrictName: "THENI"}, nil
	}
	return nil, nil
}

func (f *fakeSEOSource) MineralAsset(_ context.Context, id int) (*store.SEOMineralAsset, error) {
	if id != 3 {
		return nil, nil
	}
	return &store.SEOMineralAsset{ID: 3, Name: "Cauvery riverbed sand reach, Karur", NameLocal: "காவிரி ஆற்று மணல் பகுதி, கரூர்",
		Kind: "lease", Mineral: "river_sand", DistrictName: "Karur", TalukName: "Karur"}, nil
}

func (f *fakeSEOSource) Substation(_ context.Context, id int) (*store.SEOSubstation, error) {
	switch id {
	case 12:
		return &store.SEOSubstation{ID: 12, Name: "PERUNGULAM", VoltageKV: 110, Utility: "TANTRANSCO", CapacityMVA: 32.5,
			DistrictName: "THOOTHUKUDI", TalukName: "Srivaikuntam"}, nil
	case 13:
		return &store.SEOSubstation{ID: 13, Name: "110/22 KV SEMBATTY SS", VoltageKV: 110}, nil
	}
	return nil, nil
}

func (f *fakeSEOSource) ListAssemblies(context.Context) ([]store.PublicAssemblyRow, error) {
	return []store.PublicAssemblyRow{{Slug: "perambur", Name: "Perambur", ACNumber: 12, District: "Chennai", MLAName: "A. B",
		PublicIssues: store.PublicDashboardCounts{Total: 9, Open: 4}}}, nil
}

func (f *fakeSEOSource) ListMinisters(context.Context) ([]store.PublicMinisterRow, error) {
	return []store.PublicMinisterRow{{Slug: "c-t-r-nirmal-kumar", Name: "C.T.R. Nirmal Kumar", Position: "Minister for Industries",
		Ministry: "Industries", Constituency: "Thiruvarur", Departments: []store.PublicMinisterDepartment{{Name: "Industries, Investment Promotion & Commerce", ShortName: "Industries"}}}}, nil
}

func (f *fakeSEOSource) EnabledPortalSlugs(context.Context) ([]string, error) {
	return []string{"perambur"}, nil
}

func seoGet(t *testing.T, h *SEOHeadHandler, requestURI string, hdr ...string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/seo/head?"+requestURI, nil)
	for i := 0; i+1 < len(hdr); i += 2 {
		if hdr[i] == "Host" {
			req.Host = hdr[i+1]
			continue
		}
		req.Header.Set(hdr[i], hdr[i+1])
	}
	rec := httptest.NewRecorder()
	h.Serve(rec, req)
	return rec.Code, rec.Body.String()
}

func newTestSEO() (*SEOHeadHandler, *fakeSEOSource) {
	f := &fakeSEOSource{}
	h := newSEOHeadHandler(f)
	h.base = "https://nammatn.in"
	return h, f
}

func count(s, sub string) int { return strings.Count(s, sub) }

func TestSEOHeadHospitalEnglishAndTamil(t *testing.T) {
	h, _ := newTestSEO()
	code, body := seoGet(t, h, "/hospitals/1280?utm_source=x&page=2")
	if code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	for _, want := range []string{
		"<title>Rajiv Gandhi Government General Hospital, Chennai — departments, beds &amp; facilities · NammaTN</title>",
		`<meta name="description" content="Government medical college hospital in Chennai — 3000 beds; 24-hour emergency; Cardiology, Neurology. Departments, facilities and patient issues on NammaTN.">`,
		`<link rel="canonical" href="https://nammatn.in/hospitals/1280">`,
		`<link rel="alternate" hreflang="en" href="https://nammatn.in/hospitals/1280">`,
		`<link rel="alternate" hreflang="ta" href="https://nammatn.in/hospitals/1280?lang=ta">`,
		`<link rel="alternate" hreflang="x-default" href="https://nammatn.in/hospitals/1280">`,
		`<meta property="og:url" content="https://nammatn.in/hospitals/1280">`,
		`<meta property="og:type" content="article">`,
		`<meta property="og:image" content="https://nammatn.in/assets/logo/icon-512.png">`,
		`<meta name="twitter:card" content="summary_large_image">`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s\nin %s", want, body)
		}
	}
	if count(body, "<title>") != 1 || count(body, `rel="canonical"`) != 1 || count(body, "hreflang=") != 3 {
		t.Errorf("want exactly one title/canonical and three hreflang links: %s", body)
	}
	if strings.Contains(body, "robots") {
		t.Errorf("a real record must not be noindex: %s", body)
	}

	_, ta := seoGet(t, h, "/hospitals/1280?lang=ta")
	for _, want := range []string{
		"<title>Rajiv Gandhi Government General Hospital, Chennai — துறைகள், படுக்கைகள் &amp; வசதிகள் · NammaTN</title>",
		"அரசு மருத்துவக் கல்லூரி மருத்துவமனை — Chennai — 3000 படுக்கைகள்",
		`<link rel="canonical" href="https://nammatn.in/hospitals/1280?lang=ta">`,
		`<meta property="og:url" content="https://nammatn.in/hospitals/1280?lang=ta">`,
		`<link rel="alternate" hreflang="en" href="https://nammatn.in/hospitals/1280">`,
	} {
		if !strings.Contains(ta, want) {
			t.Errorf("tamil: missing %s\nin %s", want, ta)
		}
	}
}

func TestSEOHeadMissingRecordsAreNoindex(t *testing.T) {
	h, _ := newTestSEO()
	for _, uri := range []string{"/hospitals/999999", "/hospitals/abc", "/police/stations/0", "/police/offices/404", "/police/offices/x", "/issues/43", "/issues/77",
		"/districts/atlantis", "/heritage/nowhere", "/departments/none", "/assemblies/nowhere", "/government/ministers/nobody",
		"/water-resources/1", "/water-resources/x", "/natural-resources/assets/99", "/natural-resources/assets/0",
		"/energy/substations/404", "/energy/substations/abc", "/departments/none/dashboard", "/departments/none/budget"} {
		code, body := seoGet(t, h, uri)
		if code != http.StatusOK || !strings.Contains(body, `<meta name="robots" content="noindex, follow">`) {
			t.Errorf("%s: want noindex, got %d %s", uri, code, body)
		}
		if strings.Contains(body, "canonical") || strings.Contains(body, "hreflang") {
			t.Errorf("%s: noindex page must not advertise canonical/alternates: %s", uri, body)
		}
		if !strings.Contains(body, "<title>NammaTN</title>") {
			t.Errorf("%s: want the default title: %s", uri, body)
		}
	}
}

func TestSEOHeadEmptyForUnknownAndLivePortal(t *testing.T) {
	h, f := newTestSEO()
	for _, uri := range []string{"/", "/profile", "/admin/users", "/hospitals/1/manage", "/budget/demands/abc", "not-a-path", "/nope"} {
		if code, body := seoGet(t, h, uri); code != http.StatusNoContent || body != "" {
			t.Errorf("%s: want empty 204, got %d %q", uri, code, body)
		}
	}
	// A live portal canonicalises to its own subdomain — the client's call.
	if code, body := seoGet(t, h, "/hospitals/1280", "X-Portal-Host", "1", "Host", "perambur.nammatn.in"); code != http.StatusNoContent || body != "" {
		t.Errorf("live portal host: want empty 204, got %d %q", code, body)
	}
	// Errors never leak into the page — the nginx stub (shell defaults) applies.
	h2, f2 := newTestSEO()
	f2.err = errors.New("db down")
	if code, body := seoGet(t, h2, "/hospitals/1280"); code != http.StatusNoContent || body != "" {
		t.Errorf("source error: want empty 204, got %d %q", code, body)
	}
	_ = f
}

// Any other portal-shaped subdomain renders "coming soon" / "not available"
// (noindex client-side): the raw HTML must say noindex too, for every path.
func TestSEOHeadUnknownPortalHostIsNoindex(t *testing.T) {
	h, _ := newTestSEO()
	for _, host := range []string{"zzqqx-not-a-seat.nammatn.in", "Kolathur.nammatn.in:443"} {
		for _, uri := range []string{"/", "/hospitals/1280", "/welcome"} {
			code, body := seoGet(t, h, uri, "X-Portal-Host", "1", "Host", host)
			if code != http.StatusOK || !strings.Contains(body, `<meta name="robots" content="noindex, follow">`) ||
				strings.Contains(body, "canonical") {
				t.Errorf("%s%s: want noindex without canonical, got %d %s", host, uri, code, body)
			}
		}
	}
}

// Hubs, the prerendered pages' Tamil URLs and filtered hubs all get a head;
// filtered hubs keep their CANONICAL_PARAMS (lang first) like canonicalPath.
func TestSEOHeadHubsFiltersAndTamilPrerendered(t *testing.T) {
	h, _ := newTestSEO()
	cases := []struct{ uri, want string }{
		{"/welcome?lang=ta", "<title>குடிமைப் பிரச்சினைகளைப் புகாரளியுங்கள் · உங்கள் அரசைக் கண்காணியுங்கள் · NammaTN</title>"},
		{"/welcome?lang=ta", `<link rel="canonical" href="https://nammatn.in/welcome?lang=ta">`},
		{"/welcome?lang=ta", `<link rel="alternate" hreflang="en" href="https://nammatn.in/welcome">`},
		{"/issues?lang=ta&category=roads", `<link rel="canonical" href="https://nammatn.in/issues?lang=ta">`},
		{"/about?lang=ta", "<title>எங்களைப் பற்றி · NammaTN</title>"},
		{"/privacy?lang=ta", `<link rel="canonical" href="https://nammatn.in/privacy?lang=ta">`},
		{"/water-resources", "<title>Water bodies &amp; dams · NammaTN</title>"},
		{"/water-resources", `content="Reservoirs, dams and tanks of Tamil Nadu on a map`},
		{"/water-resources?lang=ta", "<title>நீர்நிலைகள் &amp; அணைகள் · NammaTN</title>"},
		{"/budget/overview", `<link rel="canonical" href="https://nammatn.in/budget/overview">`},
		{"/budget/demands/12", "<title>Demand for grants · NammaTN</title>"},
		{"/budget/demands/12", `<link rel="canonical" href="https://nammatn.in/budget/demands/12">`},
		{"/police/stations?districtId=5&page=2&utm_source=x", `<link rel="canonical" href="https://nammatn.in/police/stations?districtId=5">`},
		{"/police/stations?districtId=5&lang=ta", `<link rel="canonical" href="https://nammatn.in/police/stations?lang=ta&amp;districtId=5">`},
		{"/police/stations?districtId=5", `<link rel="alternate" hreflang="ta" href="https://nammatn.in/police/stations?lang=ta&amp;districtId=5">`},
		{"/heritage?era=chola&district=Tamil%20Nadu*~", `<link rel="canonical" href="https://nammatn.in/heritage?district=Tamil+Nadu*%7E&amp;era=chola">`},
		{"/police/structure?type=x", `<link rel="canonical" href="https://nammatn.in/police/structure">`},
		{"/hospitals?lang=en", `<link rel="canonical" href="https://nammatn.in/hospitals">`},
	}
	for _, c := range cases {
		if _, body := seoGet(t, h, c.uri); !strings.Contains(body, c.want) {
			t.Errorf("%s: missing %s\nin %s", c.uri, c.want, body)
		}
	}
	for _, uri := range []string{"/login", "/login?returnUrl=%2Fprofile", "/admin-login", "/design-system"} {
		_, body := seoGet(t, h, uri)
		if !strings.Contains(body, `<meta name="robots" content="noindex, follow">`) || strings.Contains(body, "canonical") {
			t.Errorf("%s: want noindex without canonical: %s", uri, body)
		}
	}
}

func TestSEOHeadCachesPerCanonicalKey(t *testing.T) {
	h, f := newTestSEO()
	seoGet(t, h, "/hospitals/1280")
	seoGet(t, h, "/hospitals/1280?page=3")
	seoGet(t, h, "/hospitals/1280/")
	if f.calls != 1 {
		t.Errorf("want one lookup for one canonical URL, got %d", f.calls)
	}
	seoGet(t, h, "/hospitals/1280?lang=ta")
	if f.calls != 2 {
		t.Errorf("tamil variant is its own cache entry, got %d calls", f.calls)
	}
}

func TestSEOHeadRecordWording(t *testing.T) {
	h, _ := newTestSEO()
	cases := []struct{ uri, want string }{
		{"/tamil-nadu/map", "<title>Tamil Nadu district map: taluks &amp; villages · NammaTN</title>"},
		{"/tamil-nadu/map?district=Madurai", "<title>Madurai district map: taluks &amp; villages · NammaTN</title>"},
		{"/tamil-nadu/map?district=Madurai", `<link rel="canonical" href="https://nammatn.in/tamil-nadu/map?district=Madurai">`},
		{"/tamil-nadu/map?district=Madurai&lang=ta", "<title>மதுரை மாவட்ட வரைபடம்: வட்டங்கள் &amp; கிராமங்கள் · NammaTN</title>"},
		{"/tamil-nadu/map?district=Nowhere", "<title>Tamil Nadu district map: taluks &amp; villages · NammaTN</title>"},
		{"/police/stations/291", "<title>Somangalam Police Station, Kancheepuram — location &amp; officers · NammaTN</title>"},
		{"/police/stations/291", "(Sriperumbudur, Kancheepuram): location, police officers in charge"},
		{"/police/offices/7", "<title>Ariyalur district police officers list — SP, DSPs &amp; contacts · NammaTN</title>"},
		{"/police/offices/7", `content="Ariyalur police: 42 officers led by Superintendent of Police S. Selvaraj and 18 police stations, with designations and office contacts.`},
		{"/police/offices/7", `<link rel="canonical" href="https://nammatn.in/police/offices/7">`},
		{"/police/offices/7", `<link rel="alternate" hreflang="ta" href="https://nammatn.in/police/offices/7?lang=ta">`},
		{"/police/offices/7?lang=ta", "<title>Ariyalur மாவட்டக் காவல் அதிகாரிகள் பட்டியல் — SP, DSP &amp; தொடர்புகள் · NammaTN</title>"},
		{"/police/offices/7?lang=ta", "Ariyalur காவல்துறை: Superintendent of Police S. Selvaraj தலைமையில் 42 அதிகாரிகள் மற்றும் 18 காவல் நிலையங்கள்"},
		{"/police/offices/7?lang=ta", `<link rel="canonical" href="https://nammatn.in/police/offices/7?lang=ta">`},
		{"/police/offices/8", "<title>Coimbatore City police officers list — DCPs, ACPs &amp; contacts · NammaTN</title>"},
		{"/police/offices/8", `content="Coimbatore City police: 5 officers, with designations and office contacts. Independent public record on NammaTN."`},
		{"/police/offices/9", "<title>Crime Branch CID officers list &amp; contacts · NammaTN</title>"},
		{"/assemblies/perambur", "<title>Perambur assembly constituency (No. 12) — MLA &amp; civic issues · NammaTN</title>"},
		{"/assemblies/perambur", "MLA A. B, and 9 citizen-reported civic issues (4 open)"},
		{"/assemblies/perambur?lang=ta", "Perambur சட்டமன்றத் தொகுதி (எண் 12)"},
		{"/government/ministers/c-t-r-nirmal-kumar", "<title>C.T.R. Nirmal Kumar — Minister for Industries · NammaTN</title>"},
		{"/districts/madurai", "<title>Madurai district — Collector, police, MLAs &amp; taluks · NammaTN</title>"},
		{"/districts/madurai", `content="Madurai district, Tamil Nadu: who is the District Collector, the police leadership, the MLAs and MPs, its taluks, and the civic issues citizens report."`},
		{"/districts/madurai?lang=ta", "<title>மதுரை மாவட்டம் — ஆட்சியர், காவல்துறை, எம்எல்ஏக்கள் &amp; வட்டங்கள் · NammaTN</title>"},
		{"/districts/ariyalur?lang=ta", "<title>Ariyalur மாவட்டம் — ஆட்சியர், காவல்துறை, எம்எல்ஏக்கள் &amp; வட்டங்கள் · NammaTN</title>"},
		{"/heritage/brihadisvara-temple", `content="Chola temple &lt;1010 CE&gt;."`},
		{"/heritage/brihadisvara-temple?lang=ta", "<title>பெருவுடையார் கோயில்: செல்லும் வழி · NammaTN</title>"},
		{"/departments/health", "<title>Health &amp; Family Welfare · NammaTN</title>"},
		{"/departments/mudhalvarin-mugavari", "<title>Mudhalvarin Mugavari (CM Helpline 1100) — how to petition · NammaTN</title>"},
		{"/departments/mudhalvarin-mugavari", `content="How to petition Mudhalvarin Mugavari, the Chief Minister’s grievance cell: file on the official CM Helpline portal, call 1100 and track your grievance ID."`},
		{"/departments/mudhalvarin-mugavari?lang=ta", "<title>முதல்வரின் முகவரி (முதல்வர் உதவி மையம் 1100) — மனு அளிப்பது எப்படி · NammaTN</title>"},
		{"/departments/health?lang=ta", "Health &amp; Family Welfare, தமிழ்நாடு அரசு"},
		{"/issues/42", "<title>Pothole &#34;near&#34; &lt;school&gt; in Perambur, Chennai (#42) · NammaTN</title>"},
		{"/hospitals/1281", "<title>Phc Rasanayakanpatti, Pudukkottai — address &amp; patient issues · NammaTN</title>"},
		{"/hospitals/1281?lang=ta", "<title>Phc Rasanayakanpatti, Pudukkottai — முகவரி &amp; நோயாளர் புகார்கள் · NammaTN</title>"},
		{"/departments/health?lang=ta", "<title>Health &amp; Family Welfare — துறை விவரம் · NammaTN</title>"},
		{"/issues/42", `content="Roads issue reported on NammaTN. Location: Perambur, Chennai. Status: Verified."`},
		{"/water-resources/77", "<title>Periya Eri, Madurai — Tank profile &amp; citizen issues · NammaTN</title>"},
		{"/water-resources/77", `content="Tank in Melur, Madurai — Vaigai basin; 42 mcft capacity; 120 ha. Location, custodian and citizen-reported issues, including encroachment, on NammaTN."`},
		{"/water-resources/77", `<link rel="canonical" href="https://nammatn.in/water-resources/77">`},
		{"/water-resources/77?lang=ta", "<title>பெரிய ஏரி, Madurai — ஏரி / குளம் விவரம் &amp; மக்கள் புகார்கள் · NammaTN</title>"},
		{"/water-resources/77?lang=ta", "Vaigai படுகை; 42 மி.க.அடி கொள்ளளவு"},
		{"/water-resources/77?lang=ta", `<link rel="canonical" href="https://nammatn.in/water-resources/77?lang=ta">`},
		{"/natural-resources/assets/3", "<title>Cauvery riverbed sand reach, Karur — mining register record &amp; complaints · NammaTN</title>"},
		{"/natural-resources/assets/3", `content="Lease (River sand) in Karur in the public mining register: validity dates, record freshness and confidential citizen complaints on NammaTN."`},
		{"/natural-resources/assets/3?lang=ta", "<title>காவிரி ஆற்று மணல் பகுதி, கரூர் — சுரங்கப் பதிவேட்டுப் பதிவு &amp; புகார்கள் · NammaTN</title>"},
		{"/natural-resources/assets/3?lang=ta", "குத்தகை (ஆற்று மணல்) — Karur — பொதுச் சுரங்கப் பதிவேட்டில்"},
		{"/energy/substations/12", "<title>Perungulam Substation, Thoothukudi — power cut number &amp; details · NammaTN</title>"},
		{"/energy/substations/12", `content="110 kV substation in Srivaikuntam, Thoothukudi — TANTRANSCO; 33 MVA capacity. Complaint number for a power cut, planned cuts and reported power problems."`},
		{"/energy/substations/12?lang=ta", "<title>Perungulam துணை மின்நிலையம், Thoothukudi — மின்தடை புகார் எண் &amp; விவரங்கள் · NammaTN</title>"},
		{"/energy/substations/13", "<title>110/22 kV Sembatty SS — power cut number &amp; details · NammaTN</title>"},
		{"/departments/health/dashboard", "<title>Health &amp; Family Welfare — public issue record · NammaTN</title>"},
		{"/departments/Health/dashboard", `<link rel="canonical" href="https://nammatn.in/departments/health/dashboard">`},
		{"/departments/health/dashboard?lang=ta", "<title>Health &amp; Family Welfare — பொதுப் புகார் பதிவு · NammaTN</title>"},
		{"/departments/health/dashboard?lang=ta", `<link rel="alternate" hreflang="ta" href="https://nammatn.in/departments/health/dashboard?lang=ta">`},
		{"/departments/health/budget", "<title>Health &amp; Family Welfare — budget and spending · NammaTN</title>"},
		{"/departments/Health/budget", `<link rel="canonical" href="https://nammatn.in/departments/health/budget">`},
		{"/departments/health/budget?lang=ta", "<title>Health &amp; Family Welfare — நிதிநிலையும் செலவினமும் · NammaTN</title>"},
		{"/hospitals", "<title>Government hospitals in Tamil Nadu — directory, beds &amp; departments · NammaTN</title>"},
		{"/hospitals?page=4", `<link rel="canonical" href="https://nammatn.in/hospitals">`},
		{"/hospitals?lang=ta", "<title>தமிழ்நாட்டின் அரசு மருத்துவமனைகள்"},
		{"/assemblies", "<title>Assembly constituencies · NammaTN</title>"},
		{"/assemblies", `<meta property="og:type" content="website">`},
	}
	for _, c := range cases {
		if _, body := seoGet(t, h, c.uri); !strings.Contains(body, c.want) {
			t.Errorf("%s: missing %s\nin %s", c.uri, c.want, body)
		}
	}
}

func TestSEOTitleCaseAndClipMirrorPageMeta(t *testing.T) {
	for in, want := range map[string]string{
		"COIMBATORE CITY":                          "Coimbatore City",
		"INSPECTOR GENERAL OF POLICE":              "Inspector General of Police",
		"Rajiv Gandhi Government General Hospital": "Rajiv Gandhi Government General Hospital",
		"GH (SOUTH)/ANNEX":                         "Gh (South)/Annex",
	} {
		if got := seoTitleCase(in); got != want {
			t.Errorf("titleCase(%q) = %q, want %q", in, got, want)
		}
	}
	long := strings.Repeat("word ", 60)
	c := seoClip(long, 158)
	if n := len([]rune(c)); n > 158 || !strings.HasSuffix(c, "…") || strings.Contains(c, " …") {
		t.Errorf("clip = %q (%d runes)", c, n)
	}
	if seoClip("short", 158) != "short" {
		t.Error("short strings pass through")
	}
	ta := seoClip(strings.Repeat("தமிழ்நாடு ", 40), 158)
	if n := len([]rune(ta)); n > 158 {
		t.Errorf("tamil clip counts characters, got %d", n)
	}
}

// The Tamil wording must match the app's dictionary exactly, so the raw HTML
// and the client-rendered page agree.
func TestSEOTamilMatchesTranslations(t *testing.T) {
	f, err := os.Open("../../../src/app/core/i18n/translations.ts")
	if err != nil {
		t.Skipf("translations.ts not found: %v", err)
	}
	defer f.Close()
	single := regexp.MustCompile(`^\s*'((?:[^'\\]|\\.)*)':\s*'((?:[^'\\]|\\.)*)',?\s*$`)
	double := regexp.MustCompile(`^\s*"((?:[^"\\]|\\.)*)":\s*"((?:[^"\\]|\\.)*)",?\s*$`)
	dict := map[string]string{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		for _, re := range []*regexp.Regexp{single, double} {
			if m := re.FindStringSubmatch(sc.Text()); m != nil {
				if _, dup := dict[m[1]]; !dup {
					dict[m[1]] = strings.NewReplacer(`\'`, `'`, `\"`, `"`).Replace(m[2])
				}
			}
		}
	}
	for k, v := range seoTA {
		got, ok := dict[k]
		if !ok {
			t.Errorf("seoTA key not in translations.ts: %q", k)
			continue
		}
		if got != v {
			t.Errorf("seoTA[%q] = %q, translations.ts has %q", k, v, got)
		}
	}
}

// A water body with no public citizen report is noindex, whatever its size or
// type; one with a report (77) is indexed with canonical and alternates.
func TestSEOHeadWaterWithoutPublicReportsIsNoindex(t *testing.T) {
	h, _ := newTestSEO()
	for _, uri := range []string{"/water-resources/79", "/water-resources/79?lang=ta"} {
		code, body := seoGet(t, h, uri)
		if code != http.StatusOK || !strings.Contains(body, `<meta name="robots" content="noindex, follow">`) {
			t.Errorf("%s: want noindex, got %d %s", uri, code, body)
		}
		if strings.Contains(body, "canonical") || strings.Contains(body, "hreflang") {
			t.Errorf("%s: noindex page must not advertise canonical/alternates: %s", uri, body)
		}
		// Still the record's own title, for people who open or share the link.
		if !strings.Contains(body, "<title>") || strings.Contains(body, "<title>NammaTN</title>") {
			t.Errorf("%s: want the record's title: %s", uri, body)
		}
	}
	_, body := seoGet(t, h, "/water-resources/77")
	if strings.Contains(body, "robots") || !strings.Contains(body, `<link rel="canonical"`) {
		t.Errorf("a reported water body stays indexed: %s", body)
	}
}

// A record named only a placeholder is reachable but too thin to index: its
// head keeps the record's wording yet says noindex and advertises no URLs.
func TestSEOHeadThinRecordsAreNoindex(t *testing.T) {
	h, _ := newTestSEO()
	_, body := seoGet(t, h, "/water-resources/78")
	if !strings.Contains(body, `<meta name="robots" content="noindex, follow">`) {
		t.Errorf("placeholder-named tank must be noindex: %s", body)
	}
	if strings.Contains(body, "canonical") || strings.Contains(body, "hreflang") {
		t.Errorf("thin record must not advertise canonical/alternates: %s", body)
	}
	for in, want := range map[string]bool{
		"": true, " ": true, "-": true, "NA": true, "N/A": true, "nil": true, "0": true, "123": true, "Tank": true,
		"UNNAMED": true, "S.S.": true, "—": true,
		"Periya Eri": false, "PERUNGULAM": false, "பெரிய ஏரி": false, "110/22 KV SEMBATTY SS": false, "Arni": false,
	} {
		if got := seoPlaceholderName(in); got != want {
			t.Errorf("seoPlaceholderName(%q) = %v, want %v (keep in step with page-meta.ts)", in, got, want)
		}
	}
	for in, want := range map[string]string{
		"110/11KV V.K.PATTY SS": "110/11 kV V.K.Patty SS",
		"110/22 KV SEMBATTY SS": "110/22 kV Sembatty SS",
		"PERUNGULAM":            "Perungulam",
	} {
		if got := seoSubstationName(in); got != want {
			t.Errorf("seoSubstationName(%q) = %q, want %q", in, got, want)
		}
	}
}

// The hub wording must be what the client renders: every seoHubs title and
// description has to appear verbatim in the app source (a route's title /
// data.description, or a component's meta.set call).
func TestSEOHubWordingMatchesClient(t *testing.T) {
	var src strings.Builder
	for _, dir := range []string{"../../../src/app"} {
		err := walkTS(dir, func(b []byte) { src.Write(b) })
		if err != nil {
			t.Skipf("app source not found: %v", err)
		}
	}
	all := src.String()
	for path, hub := range seoHubs {
		for _, s := range []string{hub.title, hub.desc} {
			if s != "" && !strings.Contains(all, "'"+s+"'") {
				t.Errorf("%s: %q is not in the app source (keep seoHubs in step with app.routes.ts / meta.set)", path, s)
			}
		}
	}
	for path, title := range seoNoIndexRoutes {
		if !strings.Contains(all, "title: '"+title+"',\n    data: { robots: 'noindex' }") &&
			!strings.Contains(all, "title: '"+title+"', data: { robots: 'noindex' }") {
			t.Errorf("%s: the client route %q must be noindex too", path, title)
		}
	}
}

func walkTS(dir string, fn func([]byte)) error {
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".ts") || strings.HasSuffix(p, ".spec.ts") || strings.HasSuffix(p, "translations.ts") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err == nil {
			fn(b)
		}
		return err
	})
}
