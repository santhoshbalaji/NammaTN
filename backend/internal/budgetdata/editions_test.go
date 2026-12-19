package budgetdata

import (
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// The binary embeds only the real 2026-27 books; testdata/ holds a fake
// 2027-28 edition (normal-year columns) that tests load beside them.
func TestEmbeddedEditionsAre2026_27Only(t *testing.T) {
	for name, years := range map[string]func() ([]string, error){
		"demand": DemandBookYears, "works": WorksYears, "estimates": CentralEstimateYears,
	} {
		got, err := years()
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, []string{"2026-27"}) {
			t.Errorf("%s editions %v, want only 2026-27", name, got)
		}
	}
}

func useFake2027_28(t *testing.T) {
	t.Helper()
	t.Cleanup(AddEditionsForTest(os.DirFS("testdata")))
}

func TestTwoEditionsCoexist(t *testing.T) {
	before, err := DemandBooks()
	if err != nil {
		t.Fatal(err)
	}
	beforeEst, err := CentralEstimatesState()
	if err != nil {
		t.Fatal(err)
	}
	useFake2027_28(t)

	for name, years := range map[string]func() ([]string, error){
		"demand": DemandBookYears, "works": WorksYears, "estimates": CentralEstimateYears,
	} {
		got, err := years()
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, []string{"2027-28", "2026-27"}) {
			t.Errorf("%s editions %v", name, got)
		}
	}

	// 2027-28: a normal year's columns, values keyed by them, named 2026-27
	// fields left empty.
	b, ok, err := DemandBooksFor("2027-28")
	if err != nil || !ok {
		t.Fatalf("2027-28 demand books: %v %v", ok, err)
	}
	if len(b.Demands) != 3 || b.Version != "BE" || b.HeadlineColumn().Key != "be_2027_28" {
		t.Fatalf("2027-28 book: %d demands, version %s, headline %+v", len(b.Demands), b.Version, b.HeadlineColumn())
	}
	if d := b.Demands[0]; d.Net.Value("be_2027_28") != 120 || d.Net.Value("re_2026_27") != 105 || d.Net.RBE2026_27 != 0 {
		t.Fatalf("2027-28 demand 19 net %+v", d.Net)
	}
	// 2026-27 is untouched by the second edition.
	old, ok, err := DemandBooksFor("2026-27")
	if err != nil || !ok || len(old.Demands) != 57 || old.HeadlineColumn().Key != "rbe_2026_27" {
		t.Fatalf("2026-27 book: %v %v %d", ok, err, len(old.Demands))
	}
	for i := range old.Demands {
		if old.Demands[i].Net.RBE2026_27 != before.Demands[i].Net.RBE2026_27 {
			t.Fatalf("2026-27 demand %d changed", old.Demands[i].DemandNo)
		}
	}
	if latest, _ := DemandBooks(); latest.FiscalYear != "2027-28" {
		t.Fatalf("DemandBooks() should be the newest edition, got %s", latest.FiscalYear)
	}

	w, ok, err := WorksFor("2027-28")
	if err != nil || !ok || len(w.Works) != 3 || w.HeadlineColumn().Key != "be_2027_28" {
		t.Fatalf("2027-28 works: %v %v", ok, err)
	}
	if l := w.Works[1]; l.RBE2026 != nil || l.Values["be_2027_28"] == nil || *l.Values["be_2027_28"] != 30000 || l.Values["spent_to_2025_26"] != nil {
		t.Fatalf("2027-28 work line %+v", l.WorkAmounts)
	}
	if old, ok, _ := WorksFor("2026-27"); !ok || len(old.Works) != 609+3052+1010 {
		t.Fatal("2026-27 works changed")
	}

	est, ok, err := CentralEstimatesStateFor("2027-28")
	if err != nil || !ok {
		t.Fatalf("2027-28 estimates: %v %v", ok, err)
	}
	// Named fields by stage: budget = BE 2027-28 (last), revised = RE 2026-27,
	// interim = none in a normal year.
	if g := est.Grants; *g.Budget != 30 || *g.Revised != 25 || g.Interim != nil || *g.Accounts != 20 || *g.ByColumn["be_2026_27"] != 26 {
		t.Fatalf("2027-28 grants %+v", g)
	}
	if est.BudgetYear != "2027-28" || len(est.Schemes) != 2 || est.Schemes[0].Name != "Test fixture health scheme" {
		t.Fatalf("2027-28 estimates %+v", est)
	}
	de, _, err := DepartmentTransfersFor("2027-28", "health")
	if err != nil || len(de.Schemes) != 1 || *de.Total.Budget != 18 {
		t.Fatalf("2027-28 health estimates %+v %v", de, err)
	}
	old26, ok, _ := CentralEstimatesStateFor("2026-27")
	if !ok || old26.BudgetYear != "2026-27" || *old26.Grants.Budget != *beforeEst.Grants.Budget || len(old26.Schemes) != len(beforeEst.Schemes) {
		t.Fatal("2026-27 estimates changed")
	}
	if _, ok, _ := CentralEstimatesStateFor("2030-31"); ok {
		t.Fatal("an unknown year has no estimates")
	}
}

func TestEditionsRestore(t *testing.T) {
	restore := AddEditionsForTest(os.DirFS("testdata"))
	if y, _ := WorksYears(); len(y) != 2 {
		t.Fatalf("with testdata: %v", y)
	}
	restore()
	if y, _ := WorksYears(); !slices.Equal(y, []string{"2026-27"}) {
		t.Fatalf("after restore: %v", y)
	}
}

func TestEditionFileMustNameItsYear(t *testing.T) {
	raw, err := os.ReadFile("testdata/works_books_2027_28.json")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(AddEditionsForTest(fstest.MapFS{"works_books_2028_29.json": {Data: raw}}))
	if _, err := WorksYears(); err == nil || !strings.Contains(err.Error(), "must be named works_books_2027_28.json") {
		t.Fatalf("misnamed edition: %v", err)
	}
}

func TestClosestEdition(t *testing.T) {
	years := []string{"2026-27", "2027-28"}
	for fy, want := range map[string]string{
		"2026-27": "2026-27", "2027-28": "2027-28", "2028-29": "2027-28", "2025-26": "2026-27",
	} {
		if got := ClosestEdition(years, fy); got != want {
			t.Errorf("ClosestEdition(%s) = %s, want %s", fy, got, want)
		}
	}
	if ClosestEdition(nil, "2026-27") != "" {
		t.Error("no editions")
	}
}
