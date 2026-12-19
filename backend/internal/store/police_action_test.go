package store

import (
	"context"
	"strings"
	"testing"
)

// TestValidPoliceStatus is a pure unit test (no DB) for the police status
// validation function used by PoliceAction to reject invalid inputs.
func TestValidPoliceStatus(t *testing.T) {
	valid := []string{"acknowledged", "in_progress", "action_taken", "resolved"}
	for _, s := range valid {
		if !ValidPoliceStatus(s) {
			t.Errorf("expected %q to be a valid police status", s)
		}
	}

	invalid := []string{
		"",
		"pending",   // community gate value, not a police status
		"verified",  // community gate value
		"submitted", // legacy status
		"open",
		"closed",
		"ACKNOWLEDGED",  // case-sensitive
		" acknowledged", // leading space
	}
	for _, s := range invalid {
		if ValidPoliceStatus(s) {
			t.Errorf("expected %q to be INVALID as a police status", s)
		}
	}
}

// TestPoliceStatusTransition checks that ValidPoliceStatus correctly identifies
// all four allowed police track state values and no others, covering the
// lifecycle: empty → acknowledged → in_progress → action_taken → resolved.
func TestPoliceStatusTransition(t *testing.T) {
	transitions := []struct {
		from string
		to   string
		ok   bool
	}{
		{from: "", to: "acknowledged", ok: true},
		{from: "acknowledged", to: "in_progress", ok: true},
		{from: "in_progress", to: "action_taken", ok: true},
		{from: "action_taken", to: "resolved", ok: true},
		// Going back or to any other value is a handler concern; the validator
		// only checks the target value, not the transition direction.
		{from: "resolved", to: "acknowledged", ok: true},
		{from: "acknowledged", to: "resolved", ok: true},
		{from: "in_progress", to: "resolved", ok: true},
		// Invalid targets.
		{from: "", to: "", ok: false},
		{from: "acknowledged", to: "done", ok: false},
		{from: "in_progress", to: "pending", ok: false},
	}

	for _, tc := range transitions {
		got := ValidPoliceStatus(tc.to)
		if got != tc.ok {
			t.Errorf("ValidPoliceStatus(%q) from %q = %v, want %v", tc.to, tc.from, got, tc.ok)
		}
	}
}

// TestPoliceScopeConditionState verifies that the "state" scope generates the
// correct SQL fragment without requiring a database connection.  This pins the
// pure logic of policeScopeCondition for regression safety. A women-scoped
// state assignment is impossible in practice, so it is built non-women-scoped:
// the women-safety exclusion must wrap the condition so a state officer never
// sees women-safety issues.
func TestPoliceScopeConditionState(t *testing.T) {
	a := PoliceAssignment{
		Scope:  "state",
		Active: true,
	}
	cond, _ := policeScopeCondition(a, false, nil)
	want := "((i.police_station_id IS NOT NULL OR (i.wing_slug IS NOT NULL AND i.wing_slug <> '')) AND NOT " + womenSafetyIssueExpr + ")"
	if cond != want {
		t.Errorf("state scope condition (non-women-scoped):\n  got  %q\n  want %q", cond, want)
	}
}

// TestPoliceScopeConditionWing verifies that the "wing" scope correctly generates
// the wing_slug equality check. A women-scoped wing (Singappenn Padai) has its
// condition unwrapped (it CAN see women-safety); a non-women wing is wrapped
// with the women-safety exclusion.
func TestPoliceScopeConditionWing(t *testing.T) {
	a := PoliceAssignment{
		Scope:    "wing",
		WingSlug: "dvac",
		Active:   true,
	}
	// Non-women wing: condition is wrapped with the women-safety exclusion.
	cond, args := policeScopeCondition(a, false, nil)
	if cond == "" {
		t.Error("expected non-empty condition for wing scope")
	}
	if len(args) != 1 || args[0] != "dvac" {
		t.Errorf("wing scope args = %v, want [\"dvac\"]", args)
	}
	if !strings.Contains(cond, "AND NOT "+womenSafetyIssueExpr) {
		t.Errorf("non-women wing condition should exclude women-safety, got %q", cond)
	}

	// Women-scoped wing (Singappenn Padai): condition is NOT wrapped.
	wa := PoliceAssignment{Scope: "wing", WingSlug: "singappenn-padai", Active: true}
	wcond, _ := policeScopeCondition(wa, true, nil)
	if strings.Contains(wcond, "women-safety") {
		t.Errorf("women-scoped wing condition should NOT exclude women-safety, got %q", wcond)
	}
}

// TestPoliceScopeConditionNoStation ensures that a "station" scope assignment
// with a nil StationID produces no condition (should not match any issue).
func TestPoliceScopeConditionNoStation(t *testing.T) {
	a := PoliceAssignment{
		Scope:     "station",
		StationID: nil,
		Active:    true,
	}
	cond, _ := policeScopeCondition(a, false, nil)
	if cond != "" {
		t.Errorf("station scope with nil StationID should produce empty condition, got %q", cond)
	}
}

// TestPoliceScopeConditionUnitExcludesWomenSafety pins that a unit-scope
// assignment (never women-scoped) wraps its condition with the women-safety
// exclusion, so a unit officer never sees women-safety issues in their queue.
func TestPoliceScopeConditionUnitExcludesWomenSafety(t *testing.T) {
	unitID := 7
	a := PoliceAssignment{Scope: "unit", UnitID: &unitID, Active: true}
	cond, _ := policeScopeCondition(a, false, nil)
	if cond == "" {
		t.Fatal("expected non-empty condition for unit scope")
	}
	if !strings.Contains(cond, "AND NOT "+womenSafetyIssueExpr) {
		t.Errorf("unit condition should exclude women-safety, got %q", cond)
	}
}

// TestPoliceScopeExprEmpty confirms that an empty or all-inactive assignments
// slice produces an empty expression. These cases never call assignmentIsWomen-
// Scoped (which would touch the DB), so a nil-pool store is safe here.
func TestPoliceScopeExprEmpty(t *testing.T) {
	s := &IssueStore{} // nil pool — not dereferenced for empty / inactive inputs

	expr, _ := s.policeScopeExpr(context.Background(), nil, nil)
	if expr != "" {
		t.Errorf("empty assignments: expected empty expr, got %q", expr)
	}

	inactiveStation := 1
	inactive := []PoliceAssignment{
		{Scope: "station", StationID: &inactiveStation, Active: false},
	}
	expr2, _ := s.policeScopeExpr(context.Background(), inactive, nil)
	if expr2 != "" {
		t.Errorf("all-inactive assignments: expected empty expr, got %q", expr2)
	}
}
