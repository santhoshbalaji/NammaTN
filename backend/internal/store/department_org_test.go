package store

import (
	"context"
	"errors"
	"testing"
)

// TestOrgMemberCRUD exercises add / update / delete / reparent / department-
// resolve on a scratch department's org tree end to end (docs/nrd-hrm-
// departmental-portals.md §6.2 org-structure editing).
func TestOrgMemberCRUD(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewDepartmentStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}

	slug := "test-org-crud-dept"
	if _, err := pool.Exec(ctx, `
		INSERT INTO departments (slug, name, category)
		VALUES ($1, 'Test Org CRUD Dept', 'Test')
		ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name`, slug); err != nil {
		t.Fatalf("seed department: %v", err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM departments WHERE slug = $1`, slug) })

	otherSlug := "test-org-crud-dept-2"
	if _, err := pool.Exec(ctx, `
		INSERT INTO departments (slug, name, category)
		VALUES ($1, 'Other Test Org CRUD Dept', 'Test')
		ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name`, otherSlug); err != nil {
		t.Fatalf("seed other department: %v", err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM departments WHERE slug = $1`, otherSlug) })

	// AddOrgMember rejects an unknown department.
	if _, err := s.AddOrgMember(ctx, "nonexistent-dept-xyz-does-not-exist", nil, "X", "HOD", "", "", "", "", 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown dept: err = %v, want ErrNotFound", err)
	}

	root, err := s.AddOrgMember(ctx, slug, nil, "Test Secretary", "Secretary", "", "", "", "", 0)
	if err != nil {
		t.Fatalf("add root: %v", err)
	}
	if root.Designation != "Test Secretary" || root.Level != "Secretary" || root.ID == 0 {
		t.Fatalf("root = %+v", root)
	}

	// AddOrgMember rejects an unknown parent.
	badParent := 99999999
	if _, err := s.AddOrgMember(ctx, slug, &badParent, "X", "HOD", "", "", "", "", 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown parent: err = %v, want ErrNotFound", err)
	}

	child, err := s.AddOrgMember(ctx, slug, &root.ID, "Test HOD", "HOD", "A. Officer", "a@test.local", "9999999999", "Chennai", 0)
	if err != nil {
		t.Fatalf("add child: %v", err)
	}
	// Contact details are fetched live, never stored — even when supplied.
	if child.Name != "A. Officer" || child.Email != "" || child.Phone != "" {
		t.Fatalf("child = %+v", child)
	}

	// Cross-department parent is rejected — a post's department_id column is
	// independent of parent_id, so nesting it under a post in a different
	// department would desync the two.
	if _, err := s.AddOrgMember(ctx, otherSlug, &root.ID, "X", "HOD", "", "", "", "", 0); !errors.Is(err, ErrOrgMemberCrossDepartment) {
		t.Fatalf("cross-department add: err = %v, want ErrOrgMemberCrossDepartment", err)
	}

	// Update the child in place.
	updated, ok, err := s.UpdateOrgMember(ctx, child.ID, "Test HOD (Renamed)", "HOD", "B. Officer", "", "", "", 1)
	if err != nil || !ok {
		t.Fatalf("update child: ok=%v err=%v", ok, err)
	}
	if updated.Designation != "Test HOD (Renamed)" || updated.Name != "B. Officer" || updated.Email != "" {
		t.Fatalf("updated = %+v", updated)
	}
	if _, ok, err := s.UpdateOrgMember(ctx, 99999999, "X", "HOD", "", "", "", "", 0); err != nil || ok {
		t.Fatalf("update unknown post: ok=%v err=%v, want ok=false err=nil", ok, err)
	}

	// OrgMemberDepartmentSlug resolves a post back to its department.
	got, err := s.OrgMemberDepartmentSlug(ctx, child.ID)
	if err != nil || got != slug {
		t.Fatalf("OrgMemberDepartmentSlug = %q, %v; want %q, nil", got, err, slug)
	}
	if _, err := s.OrgMemberDepartmentSlug(ctx, 99999999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown post: err = %v, want ErrNotFound", err)
	}

	// Reparent cycle guard: a node cannot move under its own child...
	if ok, err := s.ReparentOrgMember(ctx, root.ID, &child.ID); !errors.Is(err, ErrOrgMemberCycle) {
		t.Fatalf("cycle guard (into own child): ok=%v err=%v, want ErrOrgMemberCycle", ok, err)
	}
	// ...nor become its own parent.
	if ok, err := s.ReparentOrgMember(ctx, root.ID, &root.ID); !errors.Is(err, ErrOrgMemberCycle) {
		t.Fatalf("cycle guard (self): ok=%v err=%v, want ErrOrgMemberCycle", ok, err)
	}
	// Reparent rejects a cross-department target too.
	otherRoot, err := s.AddOrgMember(ctx, otherSlug, nil, "Other Root", "Secretary", "", "", "", "", 0)
	if err != nil {
		t.Fatalf("add other-dept root: %v", err)
	}
	if ok, err := s.ReparentOrgMember(ctx, child.ID, &otherRoot.ID); !errors.Is(err, ErrOrgMemberCrossDepartment) {
		t.Fatalf("cross-department reparent: ok=%v err=%v, want ErrOrgMemberCrossDepartment", ok, err)
	}

	// A legitimate reparent onto a same-department sibling succeeds.
	sibling, err := s.AddOrgMember(ctx, slug, &root.ID, "Test Sibling HOD", "HOD", "", "", "", "", 1)
	if err != nil {
		t.Fatalf("add sibling: %v", err)
	}
	if ok, err := s.ReparentOrgMember(ctx, child.ID, &sibling.ID); err != nil || !ok {
		t.Fatalf("legit reparent: ok=%v err=%v", ok, err)
	}
	// Reparenting to nil makes it a new top-level root of the same department.
	if ok, err := s.ReparentOrgMember(ctx, child.ID, nil); err != nil || !ok {
		t.Fatalf("reparent to top level: ok=%v err=%v", ok, err)
	}
	if ok, err := s.ReparentOrgMember(ctx, 99999999, nil); err != nil || ok {
		t.Fatalf("reparent unknown post: ok=%v err=%v, want ok=false err=nil", ok, err)
	}

	// Delete the sibling (now childless — child was reparented away): removes exactly 1.
	removed, err := s.DeleteOrgMember(ctx, sibling.ID)
	if err != nil || removed != 1 {
		t.Fatalf("delete sibling: removed=%d err=%v", removed, err)
	}
	// Deleting again is a no-op (0 removed, no error).
	removed, err = s.DeleteOrgMember(ctx, sibling.ID)
	if err != nil || removed != 0 {
		t.Fatalf("delete again: removed=%d err=%v", removed, err)
	}
}

// TestDeleteOrgMemberRemovesSubtreeAndAssignments pins the documented cascade
// behaviour: deleting a post removes its whole subtree AND cleans up any
// officer↔post mappings pointing at any removed post (officer_assignments has
// no FK to org_members — it is polymorphic — so this must be explicit).
func TestDeleteOrgMemberRemovesSubtreeAndAssignments(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewDepartmentStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	aisStore := NewAISOfficerStore(pool)
	if err := aisStore.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure ais schema: %v", err)
	}

	slug := "test-org-subtree-dept"
	if _, err := pool.Exec(ctx, `
		INSERT INTO departments (slug, name, category)
		VALUES ($1, 'Test Org Subtree Dept', 'Test')
		ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name`, slug); err != nil {
		t.Fatalf("seed department: %v", err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM departments WHERE slug = $1`, slug) })

	root, err := s.AddOrgMember(ctx, slug, nil, "Root", "Secretary", "", "", "", "", 0)
	if err != nil {
		t.Fatalf("add root: %v", err)
	}
	child, err := s.AddOrgMember(ctx, slug, &root.ID, "Child", "HOD", "", "", "", "", 0)
	if err != nil {
		t.Fatalf("add child: %v", err)
	}
	grandchild, err := s.AddOrgMember(ctx, slug, &child.ID, "Grandchild", "Field", "", "", "", "", 0)
	if err != nil {
		t.Fatalf("add grandchild: %v", err)
	}

	officer, err := aisStore.Create(ctx, AISOfficerInput{Name: "Test Officer For Org Delete", Service: "IAS", Designation: "Collector"})
	if err != nil {
		t.Fatalf("create officer: %v", err)
	}
	t.Cleanup(func() { _ = aisStore.Delete(context.Background(), officer.ID) })
	if _, err := aisStore.SetAssignment(ctx, "org_member", grandchild.ID, officer.ID); err != nil {
		t.Fatalf("assign officer: %v", err)
	}

	removed, err := s.DeleteOrgMember(ctx, root.ID)
	if err != nil {
		t.Fatalf("delete root: %v", err)
	}
	if removed != 3 {
		t.Fatalf("removed = %d, want 3 (root + child + grandchild)", removed)
	}
	var remainingAssignments int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM officer_assignments WHERE target_type = 'org_member' AND target_id = $1`, grandchild.ID).Scan(&remainingAssignments); err != nil {
		t.Fatalf("count assignments: %v", err)
	}
	if remainingAssignments != 0 {
		t.Fatalf("officer_assignments not cleaned up: %d remain", remainingAssignments)
	}
}
