package store

import (
	"context"
	"testing"
)

// TestDedupeOrgTrees verifies the heal for the historical double-seed: a
// department with two parallel root trees (same designation/level) collapses to
// one, the tree carrying the officer assignment is the one kept, the assignment
// is preserved, and a second run is a no-op (idempotent).
func TestDedupeOrgTrees(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewDepartmentStore(pool)

	const slug = "dedup-test-dept"
	var deptID int
	if err := pool.QueryRow(ctx, `
		INSERT INTO departments (slug, name, category, display_order)
		VALUES ($1, 'Dedup Test Dept', 'Test', 999) RETURNING id`, slug).Scan(&deptID); err != nil {
		t.Fatalf("insert dept: %v", err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM departments WHERE id = $1`, deptID) })

	// Two identical root trees: root -> child. The FIRST (lower id) carries the
	// officer assignment, so it must be the one kept.
	mkTree := func() (root, child int) {
		if err := pool.QueryRow(ctx, `INSERT INTO org_members (department_id, designation, level, position) VALUES ($1,'Secretary','Secretary',0) RETURNING id`, deptID).Scan(&root); err != nil {
			t.Fatalf("insert root: %v", err)
		}
		if err := pool.QueryRow(ctx, `INSERT INTO org_members (department_id, parent_id, designation, level, position) VALUES ($1,$2,'Director','HOD',0) RETURNING id`, deptID, root).Scan(&child); err != nil {
			t.Fatalf("insert child: %v", err)
		}
		return
	}
	keepRoot, keepChild := mkTree()
	dupRoot, _ := mkTree()

	// Map an AIS officer to the KEEPER's child post.
	var officerID int
	if err := pool.QueryRow(ctx, `
		INSERT INTO ais_officers (name, service, status) VALUES ('Dedup Test Officer','IAS','Active')
		ON CONFLICT (name, service) DO UPDATE SET status='Active' RETURNING id`).Scan(&officerID); err != nil {
		t.Fatalf("insert officer: %v", err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM ais_officers WHERE id=$1`, officerID) })
	if _, err := pool.Exec(ctx, `INSERT INTO officer_assignments (target_type, target_id, officer_id) VALUES ('org_member',$1,$2)`, keepChild, officerID); err != nil {
		t.Fatalf("assign: %v", err)
	}

	removed, err := s.DedupeOrgTrees(ctx)
	if err != nil {
		t.Fatalf("dedupe: %v", err)
	}
	if removed < 2 {
		t.Errorf("removed = %d, want >= 2 (the duplicate root + its child)", removed)
	}

	// Only the keeper tree survives for this department.
	var roots int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM org_members WHERE department_id=$1 AND parent_id IS NULL`, deptID).Scan(&roots); err != nil {
		t.Fatal(err)
	}
	if roots != 1 {
		t.Errorf("root count = %d, want 1", roots)
	}
	var keeperAlive, dupAlive bool
	_ = pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM org_members WHERE id=$1)`, keepRoot).Scan(&keeperAlive)
	_ = pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM org_members WHERE id=$1)`, dupRoot).Scan(&dupAlive)
	if !keeperAlive || dupAlive {
		t.Errorf("kept wrong tree: keeperAlive=%v dupAlive=%v (want true/false — the officer-bearing tree stays)", keeperAlive, dupAlive)
	}

	// The assignment survives on the kept child.
	var asg int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM officer_assignments WHERE target_type='org_member' AND target_id=$1`, keepChild).Scan(&asg); err != nil {
		t.Fatal(err)
	}
	if asg != 1 {
		t.Errorf("assignment on kept child = %d, want 1 (preserved)", asg)
	}

	// Idempotent: a second run removes nothing.
	if again, err := s.DedupeOrgTrees(ctx); err != nil || again != 0 {
		t.Errorf("second DedupeOrgTrees = (%d, %v), want (0, nil) — idempotent", again, err)
	}
}
