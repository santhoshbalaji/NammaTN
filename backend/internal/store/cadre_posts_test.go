package store

import (
	"context"
	"testing"
)

// TestCuratedCadrePostsSeedIsHonest pins the §7 data-honesty gate for the X3
// eligibility registry: every curated row must cite a real Source, and every
// enum value must be one the frontend actually has copy for. A blank Source
// or a stray enum value is the fabrication/typo smell this test guards
// against before it ever reaches SeedCuratedCadrePosts.
func TestCuratedCadrePostsSeedIsHonest(t *testing.T) {
	seenKey := map[string]bool{}
	for i, row := range curatedCadrePostsSeed {
		if row.Source == "" {
			t.Errorf("curatedCadrePostsSeed[%d] (%s/%s) has no Source citation — never seed eligibility without one",
				i, row.Designation, row.DepartmentSlug)
		}
		if row.Designation == "" {
			t.Errorf("curatedCadrePostsSeed[%d]: empty designation", i)
		}
		if row.Eligibility == "" {
			t.Errorf("curatedCadrePostsSeed[%d] (%s): empty eligibility text", i, row.Designation)
		}
		if !validCadrePostTypes[row.CadreType] {
			t.Errorf("curatedCadrePostsSeed[%d] (%s): invalid cadre_type %q", i, row.Designation, row.CadreType)
		}
		if !validRecruitmentMethods[row.RecruitmentMethod] {
			t.Errorf("curatedCadrePostsSeed[%d] (%s): invalid recruitment_method %q", i, row.Designation, row.RecruitmentMethod)
		}
		key := row.Designation + "|" + row.DepartmentSlug
		if seenKey[key] {
			t.Errorf("curatedCadrePostsSeed[%d]: duplicate (designation, departmentSlug) key %q", i, key)
		}
		seenKey[key] = true
	}
}

// TestCadrePostEnumValidity exercises the enum guard directly (independent of
// what happens to be in the current seed set), so a future seed addition with
// a typo'd cadre_type/recruitment_method fails at Upsert-validation time, not
// silently at the database.
func TestCadrePostEnumValidity(t *testing.T) {
	for _, ct := range []string{"ais", "state", "subordinate"} {
		if !validCadrePostTypes[ct] {
			t.Errorf("expected %q to be a valid cadre_type", ct)
		}
	}
	for _, bad := range []string{"", "AIS", "central", "unknown"} {
		if validCadrePostTypes[bad] {
			t.Errorf("did not expect %q to be a valid cadre_type", bad)
		}
	}
	for _, rm := range []string{"", "direct", "promotion", "both"} {
		if !validRecruitmentMethods[rm] {
			t.Errorf("expected %q to be a valid recruitment_method", rm)
		}
	}
	for _, bad := range []string{"deputation", "DIRECT", "both-ways"} {
		if validRecruitmentMethods[bad] {
			t.Errorf("did not expect %q to be a valid recruitment_method", bad)
		}
	}
}

// TestCadrePostsUpsertGetListForDepartment exercises the store end-to-end
// against a real database: Upsert's honesty guard (rejects a missing Source
// and an invalid enum), idempotency (same key refreshes rather than
// duplicates), Get by id, List's department/cadre-type filters, and
// ForDepartment's union of department-owned + cross-department (”) posts —
// the read path GET /departments/{slug}/workforce relies on for keyPosts.
func TestCadrePostsUpsertGetListForDepartment(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewCadrePostStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}

	const testSlug = "cadre-posts-test-dept"
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM cadre_posts WHERE department_slug IN ($1, '')  AND designation LIKE 'Test %'`, testSlug)
	})

	// ---- Upsert honesty/enum guards ----
	if err := s.Upsert(ctx, CadrePostInput{Designation: "Test Post No Source", CadreType: "state"}); err == nil {
		t.Error("Upsert with empty Source should have failed (§7 honesty gate)")
	}
	if err := s.Upsert(ctx, CadrePostInput{Designation: "Test Post Bad Enum", CadreType: "central", Source: "fixture"}); err == nil {
		t.Error("Upsert with an invalid cadre_type should have failed")
	}
	if err := s.Upsert(ctx, CadrePostInput{Designation: "Test Post Bad Method", CadreType: "state", RecruitmentMethod: "deputation", Source: "fixture"}); err == nil {
		t.Error("Upsert with an invalid recruitment_method should have failed")
	}

	// ---- Upsert idempotency ----
	in := CadrePostInput{
		Designation: "Test Deputy Something", CadreType: "state", Service: "Test Service",
		DepartmentSlug: testSlug, RecruitmentMethod: "both",
		FeederCategory: "Test Feeder", QualifyingService: "as prescribed in the Special Rules",
		Eligibility: "Test eligibility text.", Source: "test fixture", SourceURL: "https://example.tn.gov.in/",
	}
	if err := s.Upsert(ctx, in); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	in.Eligibility = "Refreshed eligibility text." // simulate a corrected figure at the same key
	if err := s.Upsert(ctx, in); err != nil {
		t.Fatalf("re-upsert: %v", err)
	}
	var count int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM cadre_posts WHERE designation = $1 AND department_slug = $2`,
		in.Designation, testSlug).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("row count after two upserts at the same key = %d, want 1 (idempotent)", count)
	}

	// ---- Get ----
	list, err := s.List(ctx, CadrePostFilter{DepartmentSlug: testSlug})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("List(department=%s) = %d rows, want 1", testSlug, len(list))
	}
	got, err := s.Get(ctx, list[0].ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got == nil {
		t.Fatal("Get returned nil for a row that was just inserted")
	}
	if got.Eligibility != "Refreshed eligibility text." {
		t.Errorf("Get.Eligibility = %q, want the refreshed text", got.Eligibility)
	}
	if got.Source != "test fixture" {
		t.Errorf("Get.Source not round-tripped: got %q", got.Source)
	}
	if missing, err := s.Get(ctx, -1); err != nil || missing != nil {
		t.Errorf("Get(-1) = (%v, %v), want (nil, nil)", missing, err)
	}

	// ---- List cadre-type filter ----
	byType, err := s.List(ctx, CadrePostFilter{CadreType: "state", DepartmentSlug: testSlug})
	if err != nil {
		t.Fatalf("list by cadre type: %v", err)
	}
	if len(byType) != 1 {
		t.Fatalf("List(cadreType=state, department=%s) = %d rows, want 1", testSlug, len(byType))
	}
	if noMatch, err := s.List(ctx, CadrePostFilter{CadreType: "ais", DepartmentSlug: testSlug}); err != nil || len(noMatch) != 0 {
		t.Errorf("List(cadreType=ais, department=%s) = %d rows, want 0", testSlug, len(noMatch))
	}

	// ---- ForDepartment: union of department-owned + cross-department ('') ----
	crossCutting := CadrePostInput{
		Designation: "Test Cross-Department Post", CadreType: "ais", Service: "IAS",
		DepartmentSlug: "", RecruitmentMethod: "both",
		Eligibility: "Test cross-department eligibility text.", Source: "test fixture",
	}
	if err := s.Upsert(ctx, crossCutting); err != nil {
		t.Fatalf("upsert cross-department post: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM cadre_posts WHERE designation = $1 AND department_slug = ''`, crossCutting.Designation)
	})

	forDept, err := s.ForDepartment(ctx, testSlug)
	if err != nil {
		t.Fatalf("for department: %v", err)
	}
	var sawOwned, sawCrossCutting bool
	for _, p := range forDept {
		if p.Designation == in.Designation && p.DepartmentSlug == testSlug {
			sawOwned = true
		}
		if p.Designation == crossCutting.Designation && p.DepartmentSlug == "" {
			sawCrossCutting = true
		}
	}
	if !sawOwned {
		t.Error("ForDepartment missing the department-owned post")
	}
	if !sawCrossCutting {
		t.Error("ForDepartment missing the cross-department ('') post")
	}

	// A department with no posts of its own still sees the cross-department post.
	unrelated, err := s.ForDepartment(ctx, "cadre-posts-unrelated-dept")
	if err != nil {
		t.Fatalf("for unrelated department: %v", err)
	}
	found := false
	for _, p := range unrelated {
		if p.Designation == crossCutting.Designation {
			found = true
		}
	}
	if !found {
		t.Error("ForDepartment for an unrelated department should still surface cross-department ('') posts")
	}
}
