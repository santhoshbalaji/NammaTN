package hrmsync

import "testing"

// currentPostingsFixture is a small, self-authored HTML fixture in the shape
// documented for the "currentpostings.php" table (docs/nrd-hrm-departmental-
// portals.md §3.2 / part C): Sl.No | Year/Native/State | Name |
// Department/Address | Phone/email | Date. The real source page has not been
// reachable from this sandbox (only from the deployed server, per the sync
// task's scope), so this fixture is written to the documented column layout
// and cross-checked against the already-committed, hand-verified
// hrmdata/ais_officers.json rows (VIKRAM KAPUR / ATULYA MISRA) so the parser
// is proven against real data shapes even without a live fetch.
const currentPostingsFixture = `
<table>
<tr><th>Sl.No</th><th>Year/State</th><th>Name</th><th>Department/Address</th><th>Phone/Email</th><th>Date</th></tr>
<tr>
  <td>1</td>
  <td>1988<br>Punjab</td>
  <td>Thiru VIKRAM KAPUR</td>
  <td>ACS / DIRECTOR, ANNA ADMINISTRATIVE STAFF COLLEGE CHENNAI</td>
  <td>044-12345678</td>
  <td>01-01-2026</td>
</tr>
<tr>
  <td>2</td>
  <td>1988<br>Uttar Pradesh</td>
  <td>Tmt. ATULYA MISRA</td>
  <td>Additional Chief Secretary to Government, Youth Welfare and Sports Development Department Chennai</td>
  <td>044-87654321</td>
  <td>02-01-2026</td>
</tr>
<tr>
  <td>3</td>
  <td>1995</td>
  <td>VACANT</td>
  <td>Some Department Chennai</td>
  <td></td>
  <td></td>
</tr>
</table>`

func TestParseCurrentPostings(t *testing.T) {
	got := ParseCurrentPostings(currentPostingsFixture, "IAS")
	if len(got) != 2 {
		t.Fatalf("ParseCurrentPostings returned %d officer(s), want 2 (vacant row must be skipped): %+v", len(got), got)
	}

	kapur := got[0]
	if kapur.Name != "VIKRAM KAPUR" {
		t.Errorf("row 1 Name = %q, want %q (honorific stripped)", kapur.Name, "VIKRAM KAPUR")
	}
	if kapur.Service != "IAS" {
		t.Errorf("row 1 Service = %q, want IAS", kapur.Service)
	}
	if kapur.BatchYear != 1988 {
		t.Errorf("row 1 BatchYear = %d, want 1988", kapur.BatchYear)
	}
	if kapur.HomeState != "Punjab" {
		t.Errorf("row 1 HomeState = %q, want %q", kapur.HomeState, "Punjab")
	}
	if kapur.Designation != "ACS / DIRECTOR" {
		t.Errorf("row 1 Designation = %q, want %q", kapur.Designation, "ACS / DIRECTOR")
	}
	if kapur.CurrentPosting != "ANNA ADMINISTRATIVE STAFF COLLEGE CHENNAI" {
		t.Errorf("row 1 CurrentPosting = %q, want %q", kapur.CurrentPosting, "ANNA ADMINISTRATIVE STAFF COLLEGE CHENNAI")
	}
	// This posting text has no department-alias fragment — DepartmentSlug
	// should honestly resolve empty rather than guessed (§7).
	if kapur.DepartmentSlug != "" {
		t.Errorf("row 1 DepartmentSlug = %q, want \"\" (staff-college posting is not one of the 43 departments)", kapur.DepartmentSlug)
	}

	misra := got[1]
	if misra.Name != "ATULYA MISRA" {
		t.Errorf("row 2 Name = %q, want %q", misra.Name, "ATULYA MISRA")
	}
	if misra.Designation != "Additional Chief Secretary to Government" {
		t.Errorf("row 2 Designation = %q, want %q", misra.Designation, "Additional Chief Secretary to Government")
	}
	if misra.CurrentPosting != "Youth Welfare and Sports Development Department Chennai" {
		t.Errorf("row 2 CurrentPosting = %q, want %q", misra.CurrentPosting, "Youth Welfare and Sports Development Department Chennai")
	}
	if misra.DepartmentSlug != "youth-sports" {
		t.Errorf("row 2 DepartmentSlug = %q, want youth-sports", misra.DepartmentSlug)
	}
}

// staffStrengthFixture mirrors the forest-department staff-strength table
// shape (Sl.No | Post | Sanctioned | In position | Vacant | Service) that
// backs the already-committed hrmdata/staff_strength.json rows, including
// thousands-separated figures as the real page renders them.
const staffStrengthFixture = `
<table>
<tr><th>Sl.No</th><th>Post</th><th>Sanctioned</th><th>In position</th><th>Vacant</th><th>Service</th></tr>
<tr>
  <td>1</td>
  <td>Tamil Nadu Forest Subordinate Service</td>
  <td>7,182</td>
  <td>6,124</td>
  <td>1,058</td>
  <td>Subordinate Service</td>
</tr>
<tr>
  <td>2</td>
  <td>Indian Forest Service</td>
  <td>95</td>
  <td>85</td>
  <td>10</td>
  <td>Indian Forest Service</td>
</tr>
<tr>
  <td>3</td>
  <td>Tamil Nadu Forest Service</td>
  <td>117</td>
  <td>82</td>
  <td>35</td>
  <td>State Service</td>
</tr>
</table>`

func TestParseStaffStrength(t *testing.T) {
	got := ParseStaffStrength(staffStrengthFixture, "environment-forests")
	if len(got) != 3 {
		t.Fatalf("ParseStaffStrength returned %d row(s), want 3: %+v", len(got), got)
	}

	subordinate := got[0]
	if subordinate.Service != "Tamil Nadu Forest Subordinate Service" || subordinate.Sanctioned != 7182 || subordinate.Filled != 6124 {
		t.Errorf("row 1 = %+v, want service=Tamil Nadu Forest Subordinate Service sanctioned=7182 filled=6124", subordinate)
	}
	if subordinate.CadreType != "subordinate" {
		t.Errorf("row 1 CadreType = %q, want subordinate", subordinate.CadreType)
	}
	if subordinate.DepartmentSlug != "environment-forests" {
		t.Errorf("row 1 DepartmentSlug = %q, want environment-forests", subordinate.DepartmentSlug)
	}

	ais := got[1]
	if ais.CadreType != "ais" {
		t.Errorf("row 2 CadreType = %q, want ais (Indian Forest Service)", ais.CadreType)
	}
	if ais.Sanctioned != 95 || ais.Filled != 85 {
		t.Errorf("row 2 sanctioned/filled = %d/%d, want 95/85", ais.Sanctioned, ais.Filled)
	}

	state := got[2]
	if state.CadreType != "state" {
		t.Errorf("row 3 CadreType = %q, want state", state.CadreType)
	}
	if state.Sanctioned != 117 || state.Filled != 82 {
		t.Errorf("row 3 sanctioned/filled = %d/%d, want 117/82", state.Sanctioned, state.Filled)
	}
}

func TestParseCurrentPostingsEmptyInputIsSafe(t *testing.T) {
	if got := ParseCurrentPostings("", "IAS"); len(got) != 0 {
		t.Errorf("ParseCurrentPostings(\"\") = %+v, want empty", got)
	}
	if got := ParseCurrentPostings("<html><body>no table here</body></html>", "IPS"); len(got) != 0 {
		t.Errorf("ParseCurrentPostings(no table) = %+v, want empty", got)
	}
}

func TestParseStaffStrengthEmptyInputIsSafe(t *testing.T) {
	if got := ParseStaffStrength("", "health"); len(got) != 0 {
		t.Errorf("ParseStaffStrength(\"\") = %+v, want empty", got)
	}
}
