package handler

import (
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestSEOStationBody(t *testing.T) {
	h, _ := newTestSEO()
	code, body := seoBodyGet(t, h, "/police/stations/291")
	if code != http.StatusOK {
		t.Fatalf("code %d", code)
	}
	for _, want := range []string{
		"<h1>Somangalam</h1>", "சோமங்கலம்", "Sriperumbudur · Kancheepuram", `href="/police/offices/12"`, "Law &amp; Order",
		`href="/report?`, "policeStationId=291", "call 112", "Officers at this station <span>(1)</span>",
		"M.Harish &lt;Kumar&gt;", `<link rel="preload" as="fetch" href="/api/v1/police/stations/291" crossorigin="use-credentials">`, `href="/api/v1/contacts/police-units/12"`, "Inspector of Police", "Senior officers <span>(1)</span>", "Superintendent of Police",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q in\n%s", want, body)
		}
	}
	if strings.Count(body, "<h1") != 1 || strings.Contains(body, "tel:") {
		t.Errorf("one h1 and no phone number, got\n%s", body)
	}
	_, ta := seoBodyGet(t, h, "/police/stations/291?lang=ta")
	for _, want := range []string{"<h1>சோமங்கலம்</h1>", "இந்த நிலையத்தில் உள்ள அதிகாரிகள்", `href="/police/offices/12?lang=ta"`, "lang=ta"} {
		if !strings.Contains(ta, want) {
			t.Errorf("Tamil: missing %q", want)
		}
	}
	if code, body := seoBodyGet(t, h, "/police/stations/5"); code != http.StatusNoContent || body != "" {
		t.Errorf("missing station: want empty 204, got %d %q", code, body)
	}
}

func TestSEOPoliceOfficeBody(t *testing.T) {
	h, _ := newTestSEO()
	_, body := seoBodyGet(t, h, "/police/offices/7")
	for _, want := range []string{
		"<h1>Ariyalur</h1>", "Central Zone · Covers Ariyalur district", "District police", "/report?districtId=1",
		"<dt>officers</dt><dd>3</dd>", "<dt>command</dt><dd>2</dd>", "<dt>stations mapped</dt><dd>18</dd>",
		"Officers <span>(3)</span>", "<h3>Superintendent of Police (SP) · 1</h3>", "<h3>Deputy Superintendent of Police (DSP) · 1</h3>",
		"Deputy Superintendent of Police · Jayankondam",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q in\n%s", want, body)
		}
	}
	// The page opens on the command officers only.
	if strings.Contains(body, "B. Mani") {
		t.Error("an officer below command rank is listed")
	}
	// No district and no officers: no report link, no empty section.
	_, body = seoBodyGet(t, h, "/police/offices/9")
	if !strings.Contains(body, "<h1>CB-CID</h1>") || strings.Contains(body, "/report") || strings.Contains(body, "<section>") {
		t.Errorf("special unit:\n%s", body)
	}
}

func TestSEOSubstationBody(t *testing.T) {
	h, _ := newTestSEO()
	_, body := seoBodyGet(t, h, "/energy/substations/12")
	for _, want := range []string{"<h1>", `href="tel:9498794987"`, "<b>94987 94987</b>", "category=electricity", " kV</span>"} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q in\n%s", want, body)
		}
	}
	// The number is written twice; both copies must say the same.
	src, err := os.ReadFile("../../../src/app/core/energy/power-help.ts")
	if err != nil {
		t.Skipf("app source not found: %v", err)
	}
	if !strings.Contains(string(src), "MINNAGAM = '"+seoMinnagam+"'") {
		t.Error("seoMinnagam and power-help.ts differ")
	}
}

// displayCase and nameInitials in src/app/ui/display-text.ts.
func TestSEODisplayCase(t *testing.T) {
	for in, want := range map[string]string{
		"SUPERINTENDENT OF POLICE": "Superintendent of Police", "M.HARISH": "M.Harish", "CB-CID": "CB-CID", "N4 PS": "N4 PS",
		"Government of Tamil Nadu": "Government of Tamil Nadu", "FARMER'S ZONE II": "Farmer's Zone II",
	} {
		if got := seoDisplayCase(in); got != want {
			t.Errorf("seoDisplayCase(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{"M. HARISH KUMAR": "HK", "A. Ravi": "RA", "": "?"} {
		if got := seoInitials(in); got != want {
			t.Errorf("seoInitials(%q) = %q, want %q", in, got, want)
		}
	}
}
