package store

import "testing"

// TestOfficialScopeWhereMatchesSubquery is the safety proof for the Phase 4
// portalscope refactor: OfficialScopeWhere (the exported helper portalscope's
// Scope.IssueWhere delegates to for the OFFICIAL kind) must produce, for
// alias "i" and argStart 1, exactly the WHERE fragment every existing
// /official/* query has always inlined as `"i.id IN (" + officialScopeSubquery
// + ")"`. Any accidental edit to either string breaks this test, catching drift
// before it can silently change what an official's dashboard sees.
func TestOfficialScopeWhereMatchesSubquery(t *testing.T) {
	want := "i.id IN (" + officialScopeSubquery + ")"
	got, args := OfficialScopeWhere("i", 1)
	if got != want {
		t.Fatalf("OfficialScopeWhere(\"i\", 1) diverged from the inline officialScopeSubquery usage:\ngot:  %q\nwant: %q", got, want)
	}
	if args != nil {
		t.Fatalf("OfficialScopeWhere args = %v, want nil (userID is bound by the caller via $1)", args)
	}
}

// TestOfficialScopeWhereRenumbers checks the argStart/alias parameterization
// portalscope relies on when the official scope isn't the first fragment in a
// query (e.g. composed after other WHERE clauses).
func TestOfficialScopeWhereRenumbers(t *testing.T) {
	got, _ := OfficialScopeWhere("x", 3)
	want := `x.id IN (
	SELECT i2.id FROM issues i2
	JOIN official_assignments oa ON oa.user_id = $3 AND oa.active
		AND oa.department_slug = i2.department_slug
		AND (oa.district_id IS NULL OR oa.district_id = i2.district_id)
	WHERE i2.duplicate_of_id IS NULL)`
	if got != want {
		t.Fatalf("OfficialScopeWhere(\"x\", 3) =\n%q\nwant:\n%q", got, want)
	}
}

// TestDepartmentScopeWhere pins the acting-as-department fragment shape: unlike
// OfficialScopeWhere it has no official_assignments join at all — just a direct,
// statewide department_slug equality — since it exists precisely for an admin
// with no such row.
func TestDepartmentScopeWhere(t *testing.T) {
	if got, want := DepartmentScopeWhere("i", 1), "i.department_slug = $1 AND i.duplicate_of_id IS NULL"; got != want {
		t.Fatalf("DepartmentScopeWhere(\"i\", 1) = %q, want %q", got, want)
	}
	if got, want := DepartmentScopeWhere("x", 4), "x.department_slug = $4 AND x.duplicate_of_id IS NULL"; got != want {
		t.Fatalf("DepartmentScopeWhere(\"x\", 4) = %q, want %q", got, want)
	}
}
