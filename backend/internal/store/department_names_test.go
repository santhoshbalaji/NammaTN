package store

import (
	"context"
	"testing"

	"nammatn/backend/internal/deptdata"
)

// The seed's Tamil names must reach rows that existed before the column, and the
// petition reads must carry them.
func TestDepartmentTamilNames(t *testing.T) {
	f := newPetitionFixture(t)
	ctx := context.Background()
	s := NewDepartmentStore(f.pool)

	slug, blank := "test-ta-"+f.word, "test-ta-blank-"+f.word
	f.exec(`INSERT INTO departments (slug, name, category) VALUES ($1, 'Tamil Name Dept', 'Test'), ($2, 'No Tamil Dept', 'Test')`, slug, blank)
	t.Cleanup(func() {
		_, _ = f.pool.Exec(context.Background(), `DELETE FROM departments WHERE slug = ANY($1)`, []string{slug, blank})
	})
	f.exec(`UPDATE departments SET name_local = 'முந்தையது' WHERE slug = $1`, blank)

	seed := []deptdata.Department{{Slug: slug, NameLocal: "சோதனைத் துறை"}, {Slug: blank}}
	for run, want := range []int{1, 0} {
		n, err := s.EnsureDepartmentNames(ctx, seed)
		if err != nil || n != want {
			t.Fatalf("run %d: changed %d, %v; want %d", run, n, err, want)
		}
	}

	d, err := s.GetCatalog(ctx, slug)
	if err != nil || d.NameLocal != "சோதனைத் துறை" {
		t.Fatalf("catalog: %+v, %v", d, err)
	}
	if d, err = s.GetCatalog(ctx, blank); err != nil || d.NameLocal != "முந்தையது" {
		t.Fatalf("a department with no seeded name was changed: %+v, %v", d, err)
	}

	id := f.petition(f.user("Kavitha R"), "Tamil department petition")
	f.exec(`UPDATE proposals SET department_slug = $2 WHERE id = $1`, id, slug)
	page, err := f.s.ListPetitions(ctx, PetitionFilter{Query: f.word})
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("list: %+v, %v", page, err)
	}
	if got := page.Items[0]; got.DepartmentName != "Tamil Name Dept" || got.DepartmentNameLocal != "சோதனைத் துறை" {
		t.Errorf("petition department = %q / %q", got.DepartmentName, got.DepartmentNameLocal)
	}
}
