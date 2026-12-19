package store

import "testing"

// TestHospitalScopeFilterFailsClosed pins the security-critical contract: only
// an explicit Ministry scope is statewide (empty WHERE). A district/hospital
// tier whose id slice is empty — no assignments, or an upstream lookup error —
// must fail CLOSED ("WHERE FALSE"), never fall through to the unfiltered
// statewide query.
func TestHospitalScopeFilterFailsClosed(t *testing.T) {
	cases := []struct {
		name      string
		scope     HealthInsightsScope
		wantWhere string
	}{
		{"ministry", HealthInsightsScope{Ministry: true}, ""},
		{"district", HealthInsightsScope{DistrictIDs: []int{3}}, "WHERE district_id = ANY($1::int[])"},
		{"hospital", HealthInsightsScope{HospitalIDs: []int{9}}, "WHERE id = ANY($1::int[])"},
		{"empty district tier fails closed", HealthInsightsScope{DistrictIDs: []int{}}, "WHERE FALSE"},
		{"empty hospital tier fails closed", HealthInsightsScope{HospitalIDs: []int{}}, "WHERE FALSE"},
		{"zero value fails closed", HealthInsightsScope{}, "WHERE FALSE"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			gotWhere, _ := hospitalScopeFilter(c.scope)
			if gotWhere != c.wantWhere {
				t.Fatalf("hospitalScopeFilter(%+v) where = %q, want %q", c.scope, gotWhere, c.wantWhere)
			}
		})
	}
}

// TestIssueScopeFilterFailsClosed is the issues-table counterpart of the above.
func TestIssueScopeFilterFailsClosed(t *testing.T) {
	cases := []struct {
		name      string
		scope     HealthInsightsScope
		wantWhere string
	}{
		{"ministry", HealthInsightsScope{Ministry: true}, "WHERE i.is_public AND i.department_slug = $1"},
		{"empty district tier fails closed", HealthInsightsScope{DistrictIDs: []int{}}, "WHERE FALSE"},
		{"empty hospital tier fails closed", HealthInsightsScope{HospitalIDs: []int{}}, "WHERE FALSE"},
		{"zero value fails closed", HealthInsightsScope{}, "WHERE FALSE"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			gotWhere, _ := issueScopeFilter(c.scope)
			if gotWhere != c.wantWhere {
				t.Fatalf("issueScopeFilter(%+v) where = %q, want %q", c.scope, gotWhere, c.wantWhere)
			}
		})
	}
}
