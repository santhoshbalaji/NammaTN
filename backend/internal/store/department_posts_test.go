package store

import (
	"context"
	"testing"
)

func TestDepartmentPostTable(t *testing.T) {
	tbl, err := departmentPosts()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, p := range tbl.Posts {
		if p.Name == "" || p.Title == "" || (p.Organisation == "") == (p.PoliceBlock == "") {
			t.Errorf("%s / %s: needs a name, a title and exactly one source", p.Department, p.Post)
		}
		k := p.Department + "|" + p.Post
		if seen[k] {
			t.Errorf("%s listed twice", k)
		}
		seen[k] = true
	}
	for _, p := range tbl.Unmatched {
		if p.Name != "" || seen[p.Department+"|"+p.Post] {
			t.Errorf("unmatched %s / %s must stay blank and unlisted", p.Department, p.Post)
		}
	}
	if len(tbl.Posts) < 50 || len(tbl.Heads) == 0 {
		t.Fatalf("table looks truncated: %d posts, %d heads", len(tbl.Posts), len(tbl.Heads))
	}
}

// Only the exact organisation and title name a holder: the rows below are the
// ones the old fuzzy match put in the wrong posts.
func TestOfficersByPostIsExact(t *testing.T) {
	listed := officersByPost([]OfficerInput{
		{SourceOrg: "School Education Directorate", Designation: "Director", Name: "S. Kannappan"},
		{SourceOrg: "Medical Education Directorate", Designation: "Deputy Director of Medical Education(A & R)", Name: "Hariharan"},
		{SourceOrg: "Director General of Police", Designation: "IGP, Administration ,", Name: "A.Radhika, IPS"},
		{SourceOrg: "Land Reforms", Designation: "Commissioner", Name: "A"},
		{SourceOrg: "Land Reforms", Designation: "Commissioner", Name: "B"},
	})
	if got := listed[postKey("School  Education Directorate", "Director")]; got != "S. Kannappan" {
		t.Errorf("director of school education = %q", got)
	}
	if got := listed[postKey("Hindu Religious and Charitable Endowments", "Commissioner")]; got != "" {
		t.Errorf("unlisted post filled with %q", got)
	}
	if got := listed[postKey("Land Reforms", "Commissioner")]; got != "" {
		t.Errorf("two holders listed, got %q", got)
	}
}

func TestApplyDepartmentPosts(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	depts, ais, dir := NewDepartmentStore(pool), NewAISOfficerStore(pool), NewDirectoryStore(pool)
	for _, f := range []func(context.Context) error{depts.EnsureSchema, dir.EnsureSchema, ais.EnsureSchema} {
		if err := f(ctx); err != nil {
			t.Fatal(err)
		}
	}
	tbl, _ := departmentPosts()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO departments (slug, name, category) VALUES ('youth-sports','Youth Welfare and Sports Development Department','x'), ('school-education','School Education Department','x') ON CONFLICT (slug) DO NOTHING`)
	exec(`DELETE FROM org_members WHERE department_id IN (SELECT id FROM departments WHERE slug IN ('youth-sports','school-education'))`)
	exec(`INSERT INTO org_members (department_id, name, designation, level) SELECT id, 'Mahender Kumar Rathod, IPS', 'Director of Youth Welfare', 'HOD' FROM departments WHERE slug='youth-sports'`)
	exec(`INSERT INTO org_members (department_id, name, designation, level) SELECT id, 'Hariharan,M.S.,Mch', 'Director of School Education', 'HOD' FROM departments WHERE slug='school-education'`)
	if _, err := ais.ReconcileFromPosts(ctx); err != nil {
		t.Fatal(err)
	}
	exec(`CREATE TABLE IF NOT EXISTS reference_data_refreshes (version TEXT PRIMARY KEY, checked_on DATE NOT NULL, sources JSONB NOT NULL, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`)
	exec(`DELETE FROM reference_data_refreshes WHERE version = $1`, tbl.Version)
	if applied, err := ApplyDepartmentPosts(ctx, pool); err != nil || !applied {
		t.Fatalf("apply: %v %v", applied, err)
	}
	var youth, school, posting string
	var links int
	row := pool.QueryRow(ctx, `SELECT
		(SELECT COALESCE(name,'') FROM org_members WHERE designation='Director of Youth Welfare'),
		(SELECT COALESCE(name,'') FROM org_members WHERE designation='Director of School Education'),
		(SELECT designation || current_posting FROM ais_officers WHERE name='Mahender Kumar Rathod'),
		(SELECT count(*) FROM officer_assignments oa JOIN org_members om ON om.id=oa.target_id AND oa.target_type='org_member' WHERE om.designation='Director of Youth Welfare')`)
	if err := row.Scan(&youth, &school, &posting, &links); err != nil {
		t.Fatal(err)
	}
	if youth != "" || school != "S. Kannappan" || posting != "" || links != 0 {
		t.Errorf("youth %q, school %q, posting %q, links %d", youth, school, posting, links)
	}
	if applied, err := ApplyDepartmentPosts(ctx, pool); err != nil || applied {
		t.Errorf("second run must be a no-op: %v %v", applied, err)
	}
}
