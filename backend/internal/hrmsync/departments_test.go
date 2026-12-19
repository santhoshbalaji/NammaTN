package hrmsync

import "testing"

// TestResolveDepartmentSlug pins the department-resolution rules (§7 — never
// guess): a recognised secretariat-department fragment maps to its slug, a
// known non-department entity (PSU/GoI/board) forces "", and a
// specific-over-general alias must win when both could match.
func TestResolveDepartmentSlug(t *testing.T) {
	cases := []struct {
		name    string
		posting string
		want    string
	}{
		{"energy department", "Energy Department Chennai", "energy"},
		{"psu ltd unmapped", "TN Salt Corporation Ltd.", ""},
		{"revenue admin and disaster specific alias wins", "REVENUE ADMINISTRATION AND DISASTER MANAGEMENT - Chennai", "revenue-disaster-management"},
		{"goi deputation unmapped", "M/O HOME AFFAIRS - New Delhi", ""},
		{"school education", "School Education Department, Chennai", "school-education"},
		{"forest", "Tamil Nadu Forest Department", "environment-forests"},
		{"unrecognised text stays unmapped", "Some Never-Seen Portfolio Text", ""},
		{"empty posting", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ResolveDepartmentSlug(tc.posting); got != tc.want {
				t.Errorf("ResolveDepartmentSlug(%q) = %q, want %q", tc.posting, got, tc.want)
			}
		})
	}
}

// TestResolveDepartmentSlugOrderMatters confirms the department alias list is
// scanned in order so a more specific fragment listed first wins over a
// shorter fragment it contains.
func TestResolveDepartmentSlugOrderMatters(t *testing.T) {
	got := ResolveDepartmentSlug("Commissionerate of Revenue Administration, Chennai")
	if got != "revenue-disaster-management" {
		t.Errorf("ResolveDepartmentSlug(commissionerate posting) = %q, want revenue-disaster-management", got)
	}
}
