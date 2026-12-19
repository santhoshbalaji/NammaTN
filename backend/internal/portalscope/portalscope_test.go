package portalscope

import (
	"testing"

	"nammatn/backend/internal/store"
)

// TestOfficialScopeIssueWhereMatchesStore is the safety proof required by
// Phase 4: for an OFFICIAL-kind Scope, Scope.IssueWhere("i", 1) must be
// byte-identical to store.OfficialScopeWhere("i", 1) — the single source of
// truth every existing /official/* query has always used (as
// "i.id IN (" + officialScopeSubquery + ")" with args []any{userID}). This
// proves /portal/insights (etc.) run the exact same SQL for an official caller
// as /official/insights always has — no drift, no accidental behavior change.
func TestOfficialScopeIssueWhereMatchesStore(t *testing.T) {
	userID := "11111111-1111-1111-1111-111111111111"
	scope := Scope{Kind: KindOfficial, UserID: userID}

	gotSQL, gotArgs := scope.IssueWhere("i", 1)
	wantSQL, _ := store.OfficialScopeWhere("i", 1)
	wantArgs := []any{userID}

	if gotSQL != wantSQL {
		t.Fatalf("Scope.IssueWhere SQL diverged from store.OfficialScopeWhere:\ngot:  %q\nwant: %q", gotSQL, wantSQL)
	}
	if len(gotArgs) != len(wantArgs) || gotArgs[0] != wantArgs[0] {
		t.Fatalf("Scope.IssueWhere args = %v, want %v", gotArgs, wantArgs)
	}
}

// TestOfficialScopeIssueWhereRenumbers pins the renumbering behavior when the
// official scope fragment isn't first in a composed query (argStart > 1).
func TestOfficialScopeIssueWhereRenumbers(t *testing.T) {
	scope := Scope{Kind: KindOfficial, UserID: "u1"}
	gotSQL, gotArgs := scope.IssueWhere("x", 5)
	wantSQL, _ := store.OfficialScopeWhere("x", 5)
	if gotSQL != wantSQL {
		t.Fatalf("renumbered IssueWhere diverged:\ngot:  %q\nwant: %q", gotSQL, wantSQL)
	}
	if len(gotArgs) != 1 || gotArgs[0] != "u1" {
		t.Fatalf("renumbered IssueWhere args = %v, want [u1]", gotArgs)
	}
}

// TestEmptyScopeIsEmpty pins the zero-value convention (see Scope.IsEmpty doc):
// an unresolved scope, an official scope with no userID, and a police scope
// with no active assignments must all report IsEmpty() so handlers short-circuit
// to a zero-value payload instead of running a query that matches nothing.
func TestEmptyScopeIsEmpty(t *testing.T) {
	cases := []struct {
		name  string
		scope Scope
	}{
		{"zero value", Scope{}},
		{"official, no userID", Scope{Kind: KindOfficial}},
		{"police, no assignments", Scope{Kind: KindPolice}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if !c.scope.IsEmpty() {
				t.Fatalf("expected IsEmpty() = true for %+v", c.scope)
			}
		})
	}
}

// TestNonEmptyScopesAreNotEmpty covers the health (always non-empty — ministry
// tier is intentionally unfiltered) and admin (statewide) kinds, plus a
// populated official scope.
func TestNonEmptyScopesAreNotEmpty(t *testing.T) {
	cases := []struct {
		name  string
		scope Scope
	}{
		{"official with userID", Scope{Kind: KindOfficial, UserID: "u1"}},
		{"health ministry (no filter)", Scope{Kind: KindHealth, HealthMinistry: true}},
		{"health district", Scope{Kind: KindHealth, HealthDistrictIDs: []int{1, 2}}},
		{"admin", Scope{Kind: KindAdmin}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.scope.IsEmpty() {
				t.Fatalf("expected IsEmpty() = false for %+v", c.scope)
			}
		})
	}
}

// TestHealthIssueWhereMirrorsStore pins the health-kind fragment shapes against
// the same ministry/district/hospital tiers store.issueScopeFilter encodes
// (see hospital_insights.go), just parameterized on alias/argStart instead of
// always "i"/$1.
func TestHealthIssueWhereMirrorsStore(t *testing.T) {
	t.Run("ministry", func(t *testing.T) {
		s := Scope{Kind: KindHealth, HealthMinistry: true}
		sql, args := s.IssueWhere("i", 1)
		if sql != "i.is_public AND i.department_slug = $1" {
			t.Fatalf("ministry SQL = %q", sql)
		}
		if len(args) != 1 || args[0] != "health" {
			t.Fatalf("ministry args = %v", args)
		}
	})
	// Fail-closed: a district/hospital-tier health caller with no resolvable
	// assignment (empty id slices, ministry flag unset) must match NO rows, not
	// widen to the statewide health predicate.
	t.Run("empty non-ministry fails closed", func(t *testing.T) {
		s := Scope{Kind: KindHealth}
		sql, args := s.IssueWhere("i", 1)
		if sql != "FALSE" || args != nil {
			t.Fatalf("empty health scope IssueWhere = (%q, %v), want (\"FALSE\", nil)", sql, args)
		}
	})
	t.Run("district", func(t *testing.T) {
		s := Scope{Kind: KindHealth, HealthDistrictIDs: []int{7, 9}}
		sql, args := s.IssueWhere("i", 1)
		if sql != "i.is_public AND i.department_slug = $1 AND i.district_id = ANY($2::int[])" {
			t.Fatalf("district SQL = %q", sql)
		}
		if len(args) != 2 || args[0] != "health" {
			t.Fatalf("district args = %v", args)
		}
	})
	t.Run("hospital", func(t *testing.T) {
		s := Scope{Kind: KindHealth, HealthHospitalIDs: []int{42}}
		sql, args := s.IssueWhere("i", 1)
		if sql != "i.is_public AND i.hospital_id = ANY($1::int[])" {
			t.Fatalf("hospital SQL = %q", sql)
		}
		if len(args) != 1 {
			t.Fatalf("hospital args = %v", args)
		}
	})
}

// TestPoliceIssueWhereStationScope pins the simplest police scope shape
// (single active station assignment, not women-scoped) against
// store.policeScopeCondition's documented station clause shape.
func TestPoliceIssueWhereStationScope(t *testing.T) {
	stationID := 5
	s := Scope{
		Kind: KindPolice,
		PoliceAssignments: []PoliceScopeAssignment{
			{Assignment: store.PoliceAssignment{Scope: "station", StationID: &stationID, Active: true}, WomenScoped: false},
		},
	}
	sql, args := s.IssueWhere("i", 1)
	// Double-wrapped parens are intentional: they mirror store.policeScopeExpr,
	// which always wraps the OR-joined clause list in an outer "(...)" even for
	// a single clause, and policeScopeCondition's own women-safety guard adds
	// its own inner "(...)". Semantically harmless, but pinned here so this test
	// stays a true equivalence proof rather than a "prettier" reimplementation.
	want := "((i.police_station_id = $1 AND NOT (i.category_id IN (SELECT id FROM issue_categories WHERE slug = 'women-safety'))))"
	if sql != want {
		t.Fatalf("station SQL =\n%q\nwant:\n%q", sql, want)
	}
	if len(args) != 1 || args[0] != stationID {
		t.Fatalf("station args = %v", args)
	}
}

// TestPoliceIssueWhereNoActiveAssignments pins the "no resolvable assignment"
// fallback to a predicate matching nothing, never everything.
func TestPoliceIssueWhereNoActiveAssignments(t *testing.T) {
	s := Scope{Kind: KindPolice}
	sql, args := s.IssueWhere("i", 1)
	if sql != "FALSE" || args != nil {
		t.Fatalf("empty police scope IssueWhere = (%q, %v), want (\"FALSE\", nil)", sql, args)
	}
}

// TestAdminIssueWhereStatewideByDefault pins today's /portal/* admin behavior:
// no acting-as department set => unfiltered statewide TRUE, unchanged.
func TestAdminIssueWhereStatewideByDefault(t *testing.T) {
	s := Scope{Kind: KindAdmin}
	sql, args := s.IssueWhere("i", 1)
	if sql != "TRUE" || args != nil {
		t.Fatalf("statewide admin IssueWhere = (%q, %v), want (\"TRUE\", nil)", sql, args)
	}
}

// TestAdminIssueWhereActingAsDepartment pins the acting-as-department narrowing:
// when AdminDepartmentSlug is set, IssueWhere must be byte-identical to
// store.DepartmentScopeWhere, parameterized on the acted-as department slug —
// never "TRUE", so an admin's /portal/* Insights/Map tabs reflect only that
// department once they've opted into one.
func TestAdminIssueWhereActingAsDepartment(t *testing.T) {
	s := Scope{Kind: KindAdmin, AdminDepartmentSlug: "municipal-admin"}
	gotSQL, gotArgs := s.IssueWhere("i", 1)
	wantSQL := store.DepartmentScopeWhere("i", 1)
	if gotSQL != wantSQL {
		t.Fatalf("acting-as-department IssueWhere SQL = %q, want %q", gotSQL, wantSQL)
	}
	if len(gotArgs) != 1 || gotArgs[0] != "municipal-admin" {
		t.Fatalf("acting-as-department IssueWhere args = %v, want [municipal-admin]", gotArgs)
	}
}
