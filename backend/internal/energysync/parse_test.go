package energysync

import (
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"nammatn/backend/internal/store"
)

func rowsFile(t *testing.T, name string) []string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimRight(string(b), "\n"), "\n")
}

func near(a, b float64) bool { return math.Abs(a-b) < 0.005 }

// The CEA/NPP Southern table for 31 Oct 2026, read straight from the PDF.
func TestParseCapacityFromPDF(t *testing.T) {
	raw, err := os.ReadFile("testdata/capacity2-Southern-2026-10.pdf")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := pdfRows(raw)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseCapacity(rows)
	if err != nil {
		t.Fatal(err)
	}
	tn := got[store.GeoTamilNadu]
	want := CapacityRow{State: store.GeoTamilNadu, Coal: 12202.50, Lignite: 3640, Gas: 724.58, Hydro: 2203.20, RES: 28247.12, Nuclear: 2440, Total: 49457.40,
		StateSector: 8652.43, PrivateSector: 32094.41, CentralSector: 8710.56}
	if tn != want {
		t.Fatalf("Tamil Nadu = %+v\nwant %+v", tn, want)
	}
	for _, st := range []string{"Karnataka", "Kerala", "Andhra Pradesh", "Telangana"} {
		if got[st].Total <= 0 {
			t.Fatalf("%s missing: %+v", st, got)
		}
	}
	if !near(got["Andhra Pradesh"].Total, 33109.46) {
		t.Fatalf("Andhra Pradesh total = %v", got["Andhra Pradesh"].Total)
	}
}

func TestParseCapacityOtherRegionsAndIndia(t *testing.T) {
	cases := map[string]map[string]float64{
		"capacity2-Western-2026-10.rows.txt":  {"Maharashtra": 61079.13, "Gujarat": 80285.82},
		"capacity2-Northern-2026-10.rows.txt": {"Uttar Pradesh": 42067.72},
		"capacity1-2026-10.rows.txt":          {store.GeoAllIndia: 563113.33},
	}
	for file, want := range cases {
		got, err := ParseCapacity(rowsFile(t, file))
		if err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		for st, total := range want {
			if !near(got[st].Total, total) {
				t.Fatalf("%s: %s total = %v, want %v", file, st, got[st].Total, total)
			}
		}
	}
}

func TestParseCapacityRejectsInconsistentTotals(t *testing.T) {
	rows := []string{"Tamil Nadu", "1.00 | 0.00 | 0.00 | 0.00 | 1.00 | 0.00 | 0.00 | 0.00 | 99.00", "Total of Tamil Nadu"}
	if _, err := ParseCapacity(rows); err == nil || !strings.Contains(err.Error(), "fuels add to") {
		t.Fatalf("want a sum-check error, got %v", err)
	}
	if _, err := ParseCapacity([]string{"maintenance page"}); err == nil {
		t.Fatal("an empty table must fail")
	}
}

// The NLDC daily report for 25 Nov 2026.
func TestParseDailyPSP(t *testing.T) {
	got, err := ParseDailyPSP(rowsFile(t, "nldc-psp-2026-11-25.rows.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if tn := got[store.GeoTamilNadu]; tn != (PSPRow{State: store.GeoTamilNadu, DemandMetMW: 18019, PeakShortageMW: 0, EnergyMetMU: 370.9, EnergyShortMU: 0}) {
		t.Fatalf("Tamil Nadu = %+v", tn)
	}
	// Region-prefixed rows ("NR | UP", "WR | Maharashtra", "SR | Karnataka").
	for st, mw := range map[string]float64{"Uttar Pradesh": 18816, "Maharashtra": 28989, "Karnataka": 18300, "Gujarat": 24853, "Andhra Pradesh": 10843, "Telangana": 13486, "Kerala": 4852} {
		if got[st].DemandMetMW != mw {
			t.Fatalf("%s demand met = %v, want %v", st, got[st].DemandMetMW, mw)
		}
	}
}

func TestParseDailyPSPGuards(t *testing.T) {
	bad := []string{"C. Power Supply Position in States", "SR | Tamil Nadu | 99 | 0 | 1.0 | 0.0 | 0.0 | 0/ 0 | 0.00"}
	if _, err := ParseDailyPSP(bad); err == nil || !strings.Contains(err.Error(), "implausible") {
		t.Fatalf("want implausible-value error, got %v", err)
	}
	if _, err := ParseDailyPSP([]string{"no table"}); err == nil {
		t.Fatal("a report without Tamil Nadu must fail")
	}
}

func TestDatesAndURLs(t *testing.T) {
	if d, ok := reportDate("25.11.26_NLDC_PSP"); !ok || !d.Equal(time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("reportDate = %v %v", d, ok)
	}
	if fy := fiscalYear(time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)); fy != "2026-27" {
		t.Fatalf("fiscalYear = %s", fy)
	}
	u := capacityURLs(time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC))
	if u[0] != "https://npp.gov.in/public-reports/cea/monthly/installcap/2026/OCT/capacity2-Southern-2026-10.pdf" ||
		u[3] != "https://npp.gov.in/public-reports/cea/monthly/installcap/2026/OCT/capacity1-2026-10.pdf" {
		t.Fatalf("capacity URLs = %v", u)
	}
}
