package store

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// TestCuratedCadreStrengthSeedIsHonest pins the §7 data-honesty gate: this
// package must never ship a fabricated sanctioned/filled figure. Today no
// state/subordinate cadre figure has been checked against a citable source
// (see curatedCadreStrengthSeed's doc comment), so the seed set is empty; if
// this test ever needs updating because someone added rows, every added row
// must carry a real `Source` citation — an empty Source is the fabrication
// smell this test also guards against.
func TestCuratedCadreStrengthSeedIsHonest(t *testing.T) {
	for i, row := range curatedCadreStrengthSeed {
		if row.Source == "" {
			t.Errorf("curatedCadreStrengthSeed[%d] (%s/%s/%s) has no Source citation — never seed a number without one",
				i, row.DepartmentSlug, row.CadreType, row.Service)
		}
		if row.CadreType == "ais" {
			t.Errorf("curatedCadreStrengthSeed[%d]: cadre_type must not be 'ais' — AIS counts are always derived, never curated", i)
		}
	}
}

// TestAISServicesZeroFilled confirms DerivedAISCounts' zero-fill list is
// exactly the three All India Services the public panel promises — no silent
// drift if a service is added/renamed elsewhere.
func TestAISServicesZeroFilled(t *testing.T) {
	want := map[string]bool{"IAS": true, "IPS": true, "IFS": true}
	if len(aisServices) != len(want) {
		t.Fatalf("aisServices = %v, want exactly IAS/IPS/IFS", aisServices)
	}
	for _, s := range aisServices {
		if !want[s] {
			t.Errorf("unexpected service %q in aisServices", s)
		}
	}
}

// TestWorkforceNoteDisclosesDerivation pins that the honesty disclosure (§7)
// actually mentions both halves of the payload: the derived-AIS caveat and
// the curated/empty-is-honest behaviour for state cadre. A silently-dropped
// disclosure would defeat the whole point of shipping it.
func TestWorkforceNoteDisclosesDerivation(t *testing.T) {
	mustContain := []string{"derived", "current posting", "curated", "not yet available"}
	for _, sub := range mustContain {
		if !containsFold(workforceNote, sub) {
			t.Errorf("workforceNote missing expected disclosure phrase %q:\n%s", sub, workforceNote)
		}
	}
}

func containsFold(s, sub string) bool {
	ls, lsub := []rune(s), []rune(sub)
	// crude case-insensitive substring check without pulling in strings.ToLower
	// twice per call site; fine for a handful of short test assertions.
	toLower := func(rs []rune) []rune {
		out := make([]rune, len(rs))
		for i, r := range rs {
			if r >= 'A' && r <= 'Z' {
				r += 'a' - 'A'
			}
			out[i] = r
		}
		return out
	}
	ls, lsub = toLower(ls), toLower(lsub)
	sStr, subStr := string(ls), string(lsub)
	for i := 0; i+len(subStr) <= len(sStr); i++ {
		if sStr[i:i+len(subStr)] == subStr {
			return true
		}
	}
	return false
}

// TestDepartmentCadreStrengthUpsertIdempotencyAndDerivedCounts exercises the
// store end-to-end against a real database: Upsert idempotency (same key
// refreshes rather than duplicates), ForDepartment excluding nothing but
// ordering stably, Workforce's exclusion of any stray 'ais' curated row, and
// the DerivedAISCounts count shape against synthetic ais_officers rows (one
// Active, one Retired) so the assertion does not depend on the dev DB's seed
// state and pins that only Active officers are counted.
func TestDepartmentCadreStrengthUpsertIdempotencyAndDerivedCounts(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewDepartmentCadreStrengthStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	// AIS-derivation assertions below insert directly into ais_officers, so
	// make sure the department_slug column (added by this phase) exists even
	// against a database volume seeded before this change.
	if err := NewAISOfficerStore(pool).EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure ais_officers schema: %v", err)
	}

	const testSlug = "cadre-strength-test-dept"
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM department_cadre_strength WHERE department_slug = $1`, testSlug)
	})

	// ---- Upsert idempotency ----
	row := CadreStrengthRow{
		DepartmentSlug: testSlug, CadreType: "state", Service: "Deputy Collector",
		Sanctioned: 40, Filled: 35, AsOf: "2024-03-31", Source: "test fixture",
	}
	if err := s.Upsert(ctx, row); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	row.Sanctioned, row.Filled = 42, 38 // simulate a refreshed figure at the same key
	if err := s.Upsert(ctx, row); err != nil {
		t.Fatalf("re-upsert: %v", err)
	}
	var count int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM department_cadre_strength WHERE department_slug = $1`, testSlug).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("row count after two upserts at the same key = %d, want 1 (idempotent)", count)
	}

	got, err := s.ForDepartment(ctx, testSlug)
	if err != nil {
		t.Fatalf("for department: %v", err)
	}
	if len(got) != 1 || got[0].Sanctioned != 42 || got[0].Filled != 38 {
		t.Fatalf("ForDepartment = %+v, want the refreshed figures (sanctioned=42, filled=38)", got)
	}
	if got[0].Source != "test fixture" {
		t.Errorf("Source not round-tripped: got %q", got[0].Source)
	}

	// Add a curated 'ais' STRENGTH row (sanctioned/filled — e.g. an IFS
	// establishment figure from a staff-strength statement). It is surfaced by
	// Workforce as a strength row, distinct from the derived named-count pills.
	if err := s.Upsert(ctx, CadreStrengthRow{DepartmentSlug: testSlug, CadreType: "ais", Service: "IAS", Sanctioned: 5, Filled: 5}); err != nil {
		t.Fatalf("upsert ais row: %v", err)
	}

	// ---- DerivedAISCounts / Workforce, against synthetic ais_officers rows ----
	// AIS counts are derived straight from ais_officers.department_slug (the
	// officer's current posting, resolved) — no org_members/officer_assignments
	// involved any more (see DerivedAISCounts's doc comment).
	var officerID int
	if err := pool.QueryRow(ctx,
		`INSERT INTO ais_officers (name, service, department_slug, status) VALUES ('Cadre Strength Test Officer', 'IAS', $1, 'Active')
		 ON CONFLICT (name, service) DO UPDATE SET department_slug = EXCLUDED.department_slug, status = 'Active'
		 RETURNING id`, testSlug).Scan(&officerID); err != nil {
		t.Fatalf("insert test ais_officer: %v", err)
	}
	// An inactive officer mapped to the same department must NOT be counted.
	var inactiveID int
	if err := pool.QueryRow(ctx,
		`INSERT INTO ais_officers (name, service, department_slug, status) VALUES ('Cadre Strength Test Officer Inactive', 'IAS', $1, 'Retired')
		 ON CONFLICT (name, service) DO UPDATE SET department_slug = EXCLUDED.department_slug, status = 'Retired'
		 RETURNING id`, testSlug).Scan(&inactiveID); err != nil {
		t.Fatalf("insert inactive test ais_officer: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM ais_officers WHERE id = ANY($1)`, []int{officerID, inactiveID})
	})

	counts, err := s.DerivedAISCounts(ctx, testSlug)
	if err != nil {
		t.Fatalf("derived ais counts: %v", err)
	}
	if counts["IAS"] != 1 {
		t.Errorf("DerivedAISCounts[IAS] = %d, want 1 (one Active synthetic officer mapped, one Retired excluded)", counts["IAS"])
	}
	if counts["IPS"] != 0 || counts["IFS"] != 0 {
		t.Errorf("DerivedAISCounts should zero-fill unmapped services: got %+v", counts)
	}

	wf, err := s.Workforce(ctx, testSlug, nil)
	if err != nil {
		t.Fatalf("workforce: %v", err)
	}
	if wf.AIS["IAS"] != 1 || wf.AISTotal != 1 {
		t.Errorf("Workforce AIS = %+v (total %d), want IAS=1, total=1", wf.AIS, wf.AISTotal)
	}
	// A curated cadre_type='ais' row is a *sanctioned/in-position strength* figure
	// (e.g. Forest Dept's IFS establishment), distinct from the derived named-count
	// pills — it IS surfaced (dropping it silently discarded real data).
	foundAISStrength := false
	for _, r := range wf.StateCadre {
		if r.CadreType == "ais" && r.Service == "IAS" {
			foundAISStrength = true
			if r.Sanctioned != 5 || r.Filled != 5 {
				t.Errorf("Workforce ais-strength row = %+v, want sanctioned=5 filled=5", r)
			}
		}
	}
	if !foundAISStrength {
		t.Error("Workforce.StateCadre should include the curated 'ais' strength row (real establishment data, not a named count)")
	}
	foundState := false
	for _, r := range wf.StateCadre {
		if r.CadreType == "state" && r.Service == "Deputy Collector" {
			foundState = true
			if r.Sanctioned != 42 || r.Filled != 38 {
				t.Errorf("Workforce.StateCadre state row = %+v, want sanctioned=42 filled=38", r)
			}
		}
	}
	if !foundState {
		t.Error("Workforce.StateCadre missing the curated state-cadre row seeded above")
	}
	if wf.Note == "" {
		t.Error("Workforce.Note must carry the honesty disclosure")
	}
	if wf.KeyPosts == nil || len(wf.KeyPosts) != 0 {
		t.Errorf("Workforce.KeyPosts with a nil CadrePostStore = %+v, want an empty (never nil) slice", wf.KeyPosts)
	}
}

// TestWorkforceStateCadreEmptyIsNonNilJSON pins the frontend-facing contract for
// a department that has NO curated cadre_strength rows: StateCadre (and KeyPosts)
// must serialize as a JSON empty array `[]`, never `null`. A nil Go slice marshals
// to `null`, and the department page's `wf.stateCadre.length` (DepartmentWorkforce-
// Component) would then throw "Cannot read properties of null (reading 'length')"
// on every change-detection pass. Regression guard for that bug — a future refactor
// that returns the raw (possibly nil) ForDepartment slice must fail here.
func TestWorkforceStateCadreEmptyIsNonNilJSON(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewDepartmentCadreStrengthStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	if err := NewAISOfficerStore(pool).EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure ais_officers schema: %v", err)
	}

	// A slug with no curated department_cadre_strength rows and no mapped AIS
	// officers — the exact "nothing curated yet" state that /departments/home hit.
	const emptySlug = "cadre-strength-empty-test-dept"
	if _, err := pool.Exec(ctx, `DELETE FROM department_cadre_strength WHERE department_slug = $1`, emptySlug); err != nil {
		t.Fatalf("clean pre-existing rows: %v", err)
	}

	wf, err := s.Workforce(ctx, emptySlug, nil)
	if err != nil {
		t.Fatalf("workforce: %v", err)
	}
	if wf.StateCadre == nil {
		t.Fatal("Workforce.StateCadre is nil for a department with no curated rows — it must be an empty (non-nil) slice, else it serializes to JSON null")
	}
	if len(wf.StateCadre) != 0 {
		t.Fatalf("Workforce.StateCadre = %+v, want empty for a department with no curated rows", wf.StateCadre)
	}

	// The real contract is the wire shape the Angular client parses.
	blob, err := json.Marshal(wf)
	if err != nil {
		t.Fatalf("marshal workforce: %v", err)
	}
	body := string(blob)
	if strings.Contains(body, `"stateCadre":null`) {
		t.Errorf("Workforce serialized stateCadre as JSON null — the frontend's wf.stateCadre.length would throw:\n%s", body)
	}
	if !strings.Contains(body, `"stateCadre":[]`) {
		t.Errorf("Workforce should serialize an empty stateCadre as [], got:\n%s", body)
	}
	if strings.Contains(body, `"keyPosts":null`) || !strings.Contains(body, `"keyPosts":[]`) {
		t.Errorf("Workforce should serialize an empty keyPosts as [], never null, got:\n%s", body)
	}
}

// TestConsolidatedWorkforce pins the H1 HRM cross-department matrix
// (docs/nrd-hrm-departmental-portals.md §3.2 item 3, §6.2) against a real
// database: every department must appear exactly once (even one with zero
// AIS mapping and zero curated cadre), AIS counts must match the same
// per-department derivation DerivedAISCounts already proves, curated
// state-cadre rows must be summed and flagged StateCadreCurated=true, and a
// department with no curated row at all must come back honestly-empty
// (StateCadreCurated=false, §7) rather than a fabricated zero.
func TestConsolidatedWorkforce(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewDepartmentCadreStrengthStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	// AIS-derivation assertions below insert directly into ais_officers, so
	// make sure the department_slug column (added by this phase) exists even
	// against a database volume seeded before this change.
	if err := NewAISOfficerStore(pool).EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure ais_officers schema: %v", err)
	}

	const withAIS = "consolidated-test-dept-ais"
	const withCadre = "consolidated-test-dept-cadre"
	const bare = "consolidated-test-dept-bare"

	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM department_cadre_strength WHERE department_slug = ANY($1)`,
			[]string{withAIS, withCadre, bare})
	})

	// withAIS: one department with a synthetic Active ais_officers row (real
	// derivation source, docs/nrd-hrm-departmental-portals.md §3.2), plus a
	// second officer whose posting resolved to NO department (department_slug
	// = '') to prove unresolved officers never attach to any row.
	if _, err := pool.Exec(ctx,
		`INSERT INTO departments (slug, name, category) VALUES ($1, 'Consolidated Test Dept AIS', 'Testing')
		 ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name`, withAIS); err != nil {
		t.Fatalf("insert ais dept: %v", err)
	}
	var officerID int
	if err := pool.QueryRow(ctx,
		`INSERT INTO ais_officers (name, service, department_slug, status) VALUES ('Consolidated Test Officer', 'IPS', $1, 'Active')
		 ON CONFLICT (name, service) DO UPDATE SET department_slug = EXCLUDED.department_slug, status = 'Active'
		 RETURNING id`, withAIS).Scan(&officerID); err != nil {
		t.Fatalf("insert ais_officer: %v", err)
	}
	var unresolvedID int
	if err := pool.QueryRow(ctx,
		`INSERT INTO ais_officers (name, service, department_slug, status) VALUES ('Consolidated Test Officer Unresolved', 'IPS', '', 'Active')
		 ON CONFLICT (name, service) DO UPDATE SET department_slug = EXCLUDED.department_slug, status = 'Active'
		 RETURNING id`).Scan(&unresolvedID); err != nil {
		t.Fatalf("insert unresolved ais_officer: %v", err)
	}

	// withCadre: a second department with only a curated state-cadre row, no
	// AIS mapping at all — proves the two halves aggregate independently.
	if _, err := pool.Exec(ctx,
		`INSERT INTO departments (slug, name, category) VALUES ($1, 'Consolidated Test Dept Cadre', 'Testing')
		 ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name`, withCadre); err != nil {
		t.Fatalf("insert cadre dept: %v", err)
	}
	if err := s.Upsert(ctx, CadreStrengthRow{
		DepartmentSlug: withCadre, CadreType: "state", Service: "Test Service A",
		Sanctioned: 10, Filled: 7, Source: "test fixture",
	}); err != nil {
		t.Fatalf("upsert cadre row A: %v", err)
	}
	if err := s.Upsert(ctx, CadreStrengthRow{
		DepartmentSlug: withCadre, CadreType: "subordinate", Service: "Test Service B",
		Sanctioned: 5, Filled: 5, Source: "test fixture",
	}); err != nil {
		t.Fatalf("upsert cadre row B: %v", err)
	}

	// bare: a third department with neither — must still appear, honestly
	// empty on both halves.
	if _, err := pool.Exec(ctx,
		`INSERT INTO departments (slug, name, category) VALUES ($1, 'Consolidated Test Dept Bare', 'Testing')
		 ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name`, bare); err != nil {
		t.Fatalf("insert bare dept: %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM ais_officers WHERE id = ANY($1)`, []int{officerID, unresolvedID})
		_, _ = pool.Exec(ctx, `DELETE FROM departments WHERE slug = ANY($1)`, []string{withAIS, withCadre, bare})
	})

	rows, err := s.ConsolidatedWorkforce(ctx)
	if err != nil {
		t.Fatalf("consolidated workforce: %v", err)
	}
	if len(rows) == 0 {
		t.Fatal("ConsolidatedWorkforce returned no rows")
	}

	byslug := map[string]ConsolidatedWorkforceRow{}
	for _, r := range rows {
		if _, dup := byslug[r.DepartmentSlug]; dup {
			t.Errorf("department %q appeared more than once in the consolidated matrix", r.DepartmentSlug)
		}
		byslug[r.DepartmentSlug] = r
	}

	aisRow, ok := byslug[withAIS]
	if !ok {
		t.Fatalf("withAIS department missing from consolidated matrix")
	}
	if aisRow.AIS["IPS"] != 1 || aisRow.AISTotal != 1 {
		t.Errorf("withAIS row AIS = %+v (total %d), want IPS=1, total=1", aisRow.AIS, aisRow.AISTotal)
	}
	if aisRow.AIS["IAS"] != 0 || aisRow.AIS["IFS"] != 0 {
		t.Errorf("withAIS row must zero-fill unmapped services: got %+v", aisRow.AIS)
	}
	if aisRow.StateCadreCurated {
		t.Error("withAIS row has no curated cadre — StateCadreCurated must be false")
	}
	if aisRow.DepartmentName != "Consolidated Test Dept AIS" {
		t.Errorf("withAIS DepartmentName = %q, want the seeded name", aisRow.DepartmentName)
	}

	cadreRow, ok := byslug[withCadre]
	if !ok {
		t.Fatalf("withCadre department missing from consolidated matrix")
	}
	if cadreRow.AISTotal != 0 {
		t.Errorf("withCadre row AISTotal = %d, want 0 (no officer mapped)", cadreRow.AISTotal)
	}
	if !cadreRow.StateCadreCurated {
		t.Error("withCadre row has curated rows — StateCadreCurated must be true")
	}
	if cadreRow.StateSanctioned != 15 || cadreRow.StateFilled != 12 {
		t.Errorf("withCadre StateSanctioned/StateFilled = %d/%d, want summed 15/12", cadreRow.StateSanctioned, cadreRow.StateFilled)
	}

	bareRow, ok := byslug[bare]
	if !ok {
		t.Fatalf("bare department missing from consolidated matrix")
	}
	if bareRow.AISTotal != 0 || bareRow.StateCadreCurated || bareRow.StateSanctioned != 0 || bareRow.StateFilled != 0 {
		t.Errorf("bare row = %+v, want every field at its honest-empty zero value", bareRow)
	}
	for _, svc := range aisServices {
		if _, present := bareRow.AIS[svc]; !present {
			t.Errorf("bare row AIS map missing zero-filled key %q", svc)
		}
	}

	// Sort order: AIS total descending. The AIS-bearing department (total=1)
	// must sort before both zero-AIS departments.
	aisIdx, cadreIdx, bareIdx := -1, -1, -1
	for i, r := range rows {
		switch r.DepartmentSlug {
		case withAIS:
			aisIdx = i
		case withCadre:
			cadreIdx = i
		case bare:
			bareIdx = i
		}
	}
	if aisIdx > cadreIdx || aisIdx > bareIdx {
		t.Errorf("sort order wrong: withAIS (idx %d) should sort before withCadre (idx %d) and bare (idx %d)", aisIdx, cadreIdx, bareIdx)
	}
}
