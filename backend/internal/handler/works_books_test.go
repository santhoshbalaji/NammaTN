package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWorksBooksPageFilters(t *testing.T) {
	all, err := worksBooksPage("2026-27", worksQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if all.Total != 609+3052+1010 || len(all.Items) != 25 || all.Limit != 25 || len(all.Books) != 3 {
		t.Fatalf("default page: total %d items %d limit %d books %d", all.Total, len(all.Items), all.Limit, len(all.Books))
	}
	// default sort: largest revised budget 2026-27 first
	for i := 1; i < len(all.Items); i++ {
		if val0(all.Items[i].RBE2026) > val0(all.Items[i-1].RBE2026) {
			t.Fatalf("not sorted by RBE at %d", i)
		}
	}
	if len(all.Differences) != 7 {
		t.Errorf("differences: %d, want the 7 Water Resources heads", len(all.Differences))
	}
	var rbe float64
	for _, b := range all.Books {
		rbe += b.RBE2026
		if b.Works == 0 || b.HeadsReconciled > b.Heads || !strings.HasPrefix(b.SourceURL, "https://financedept.tn.gov.in/") {
			t.Errorf("book %+v", b)
		}
	}
	if rbe < 24031 || rbe > 24032 {
		t.Errorf("RBE 2026-27 across the three books = %.2f crore, want ₹24,031.44 crore", rbe)
	}

	hw, _ := worksBooksPage("2026-27", worksQuery{publication: "59", limit: 500})
	if hw.Total != 3052 || hw.Limit != 25 {
		t.Errorf("highways: total %d limit %d", hw.Total, hw.Limit)
	}
	for _, it := range hw.Items {
		if it.Publication != "59" || !strings.Contains(it.PageURL, "Publication_No_59-3.pdf#page=") {
			t.Fatalf("highways item %+v", it)
		}
	}
	if len(hw.Differences) != 0 {
		t.Errorf("highways has no differing heads, got %d", len(hw.Differences))
	}

	vel, _ := worksBooksPage("2026-27", worksQuery{district: "vellore", limit: 100})
	if vel.Total == 0 {
		t.Fatal("no works in Vellore")
	}
	for _, it := range vel.Items {
		found := false
		for _, d := range it.Districts {
			found = found || d == "vellore"
		}
		if !found {
			t.Fatalf("%s is not in Vellore: %v", it.ID, it.Districts)
		}
	}
	// the district facet ignores the district filter itself
	if len(vel.Districts) < 30 {
		t.Errorf("district facet has %d districts", len(vel.Districts))
	}

	q, _ := worksBooksPage("2026-27", worksQuery{q: "sub registrar ponneri"})
	if q.Total != 1 || q.Items[0].Code != "C4386" {
		t.Fatalf("search: %d results %+v", q.Total, q.Items)
	}

	last, _ := worksBooksPage("2026-27", worksQuery{publication: "58", offset: 600, sort: "book"})
	if len(last.Items) != 9 || last.Items[8].ID != "P58-00609" {
		t.Errorf("last page: %d items", len(last.Items))
	}
}

func TestDepartmentWorks(t *testing.T) {
	hw, err := departmentWorks("2026-27", "highways")
	if err != nil || hw == nil {
		t.Fatalf("highways: %v %v", hw, err)
	}
	if hw.Book.Publication != "59" || len(hw.Top) != 8 || hw.Districts < 30 {
		t.Errorf("highways: %+v", hw.Book)
	}
	if none, _ := departmentWorks("2026-27", "health"); none != nil {
		t.Error("health has no works book")
	}
	if none, _ := departmentWorks("2025-26", "highways"); none != nil {
		t.Error("only 2026-27 is on file")
	}
}

func TestWorksBooksHandler(t *testing.T) {
	h := &BudgetTransparencyHandler{}
	rec := httptest.NewRecorder()
	h.WorksBooks(rec, httptest.NewRequest(http.MethodGet, "/api/v1/budget/works-books?publication=67&limit=5&offset=5&q=tank", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var page WorksBooksPage
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if page.Offset != 5 || page.Limit != 5 || len(page.Items) != 5 || page.Total < 10 {
		t.Fatalf("page %d/%d items %d total %d", page.Offset, page.Limit, len(page.Items), page.Total)
	}
	for _, it := range page.Items {
		if it.Publication != "67" || it.Districts == nil {
			t.Fatalf("item %+v", it)
		}
	}
}
