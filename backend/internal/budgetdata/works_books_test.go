package budgetdata

import (
	"slices"
	"strings"
	"testing"
)

func val(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}

func cols(a WorkAmounts) [5]int64 {
	return [5]int64{val(a.Estimate), val(a.SpentTo2025), val(a.RE2025), val(a.IBE2026), val(a.RBE2026)}
}

// Every head's works must add up to the totals recorded for it, and the
// budget columns (RE, interim BE, revised BE) to the book's printed TOTAL.
func TestWorksBooksReconcile(t *testing.T) {
	w, err := Works()
	if err != nil {
		t.Fatal(err)
	}
	if w.FiscalYear != "2026-27" {
		t.Fatalf("fiscal year %q", w.FiscalYear)
	}
	counts := map[string]int{}
	sums := map[string][5]int64{}
	for _, l := range w.Works {
		counts[l.Publication]++
		k := l.HeadKey
		s := sums[k]
		for i, v := range cols(l.WorkAmounts) {
			s[i] += v
		}
		sums[k] = s
		if strings.TrimSpace(l.Title) == "" || l.Head == "" || l.Page == 0 {
			t.Errorf("%s: missing title, head or page", l.ID)
		}
		if l.DistrictBasis == "" && len(l.Districts) > 0 || l.DistrictBasis != "" && len(l.Districts) == 0 {
			t.Errorf("%s: district basis %q with %v", l.ID, l.DistrictBasis, l.Districts)
		}
	}
	for pub, n := range map[string]int{"58": 609, "59": 3052, "67": 1010} {
		if counts[pub] != n {
			t.Errorf("publication %s: %d works, want %d", pub, counts[pub], n)
		}
	}
	reconciled := map[string]int{}
	for _, h := range w.Heads {
		k := h.Key
		if sum := sums[k]; !slices.Equal(sum[:], h.LinesTotal) {
			t.Errorf("%s: works add up to %v, dataset says %v", k, sums[k], h.LinesTotal)
		}
		for _, i := range []int{2, 3, 4} {
			if h.LinesTotal[i] != h.PrintedTotal[i] {
				t.Errorf("%s: budget column %d is %d, printed %d", k, i, h.LinesTotal[i], h.PrintedTotal[i])
			}
		}
		if h.Reconciles {
			reconciled[h.Publication]++
		} else if len(h.Difference) == 0 {
			t.Errorf("%s: not reconciled but no difference recorded", k)
		}
	}
	for pub, n := range map[string]int{"58": 24, "59": 107, "67": 141} {
		if reconciled[pub] != n {
			t.Errorf("publication %s: %d heads reconcile, want %d", pub, reconciled[pub], n)
		}
	}
}

// Districts must be the app's district slugs.
func TestWorksBooksDistricts(t *testing.T) {
	w, err := Works()
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, s := range []string{
		"ariyalur", "chengalpattu", "chennai", "coimbatore", "cuddalore", "dharmapuri", "dindigul", "erode",
		"kallakurichi", "kanchipuram", "kanniyakumari", "karur", "krishnagiri", "madurai", "mayiladuthurai", "nagapattinam",
		"namakkal", "perambalur", "pudukkottai", "ramanathapuram", "ranipet", "salem", "sivaganga", "tenkasi",
		"thanjavur", "theni", "the-nilgiris", "thiruvallur", "thiruvarur", "tiruchirappalli", "tirunelveli", "tirupathur",
		"tiruppur", "tiruvannamalai", "tuticorin", "vellore", "villupuram", "virudhunagar",
	} {
		known[s] = true
	}
	for _, l := range w.Works {
		for _, d := range l.Districts {
			if !known[d] {
				t.Errorf("%s: unknown district %q", l.ID, d)
			}
		}
	}
	// p. 4 of Publication 58: a Sub Registrar office in Thiruvallur district.
	for _, l := range w.Works {
		if l.Publication == "58" && l.Code == "C4386" {
			if l.Districts[0] != "thiruvallur" || l.DistrictBasis != "named" || val(l.Estimate) != 27300 || val(l.RE2025) != 27300 {
				t.Errorf("C4386: %+v", l)
			}
			return
		}
	}
	t.Error("C4386 not found")
}

func TestWorksBooksPublications(t *testing.T) {
	w, err := Works()
	if err != nil {
		t.Fatal(err)
	}
	for slug, pub := range map[string]string{"public-works": "58", "highways": "59", "water-resources": "67"} {
		p, ok := w.PublicationForDepartment(slug)
		if !ok || p.Publication != pub || !strings.HasPrefix(p.URL, "https://financedept.tn.gov.in/") {
			t.Errorf("%s: %+v", slug, p)
		}
	}
	if _, ok := w.PublicationForDepartment("health"); ok {
		t.Error("health has no works book")
	}
}
