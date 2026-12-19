package store

import (
	"context"
	"fmt"
	"testing"
)

// sqPolygon is a square WKT polygon with lower-left (x0,y0) and side `side` degrees.
func sqPolygon(x0, y0, side float64) string {
	return fmt.Sprintf("POLYGON((%f %f,%f %f,%f %f,%f %f,%f %f))",
		x0, y0, x0+side, y0, x0+side, y0+side, x0, y0+side, x0, y0)
}

// TestReconcileDetailedACBoundaries verifies the ward-dissolve rule: a seat whose
// wards tile its whole coarse boundary gets a detailed geom; a seat whose wards
// cover only part of it (partly-rural) is left alone. Gated on TEST_DATABASE_URL.
func TestReconcileDetailedACBoundaries(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	c := NewConstituencyStore(pool)
	if err := c.EnsureSchema(ctx); err != nil {
		t.Fatalf("constituency schema: %v", err)
	}
	sp := NewSpatialStore(pool)
	if err := sp.EnsureSchema(ctx); err != nil {
		t.Fatalf("spatial schema: %v", err)
	}

	const acFull = 9201 // wards tile the whole seat  -> detailed
	const acPart = 9202 // wards cover a corner only  -> left coarse
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM corporation_wards WHERE corporation='ZZTEST'`)
		_, _ = pool.Exec(ctx, `DELETE FROM assembly_constituencies WHERE ac_number IN ($1,$2)`, acFull, acPart)
	})

	// Two seats, each a 0.10° x 0.10° square, far offshore so nothing real overlaps.
	mk := func(acnum int, name string, x0 float64) {
		if _, err := pool.Exec(ctx, `
			INSERT INTO assembly_constituencies (ac_number, name, reservation, geom)
			VALUES ($1, $2, 'GEN', ST_Multi(ST_GeomFromText($3, 4326)))
			ON CONFLICT (ac_number) DO UPDATE SET geom = EXCLUDED.geom`, acnum, name, sqPolygon(x0, 5.0, 0.10)); err != nil {
			t.Fatalf("insert AC %d: %v", acnum, err)
		}
	}
	mk(acFull, "ZZ Full Urban", 70.0)
	mk(acPart, "ZZ Partly Rural", 71.0)

	// acFull: four 0.05° wards tiling the whole square (union ≈ 1.0× area).
	ward := func(no string, x0, y0 float64) {
		if _, err := pool.Exec(ctx, `
			INSERT INTO corporation_wards (source, corporation, ward_no, geom)
			VALUES ('corp', 'ZZTEST', $1, ST_Multi(ST_GeomFromText($2, 4326)))`, no, sqPolygon(x0, y0, 0.05)); err != nil {
			t.Fatalf("insert ward %s: %v", no, err)
		}
	}
	ward("F1", 70.00, 5.00)
	ward("F2", 70.05, 5.00)
	ward("F3", 70.00, 5.05)
	ward("F4", 70.05, 5.05)
	// acPart: two small wards covering only one 0.05° corner (~25% of the seat).
	ward("P1", 71.00, 5.00)
	ward("P2", 71.00, 5.05)

	if _, err := sp.ReconcileDetailedACBoundaries(ctx); err != nil {
		t.Fatalf("reconcile: %v", err)
	}

	hasDetailed := func(acnum int) bool {
		var yes bool
		if err := pool.QueryRow(ctx, `SELECT geom_detailed IS NOT NULL FROM assembly_constituencies WHERE ac_number=$1`, acnum).Scan(&yes); err != nil {
			t.Fatalf("read %d: %v", acnum, err)
		}
		return yes
	}

	if !hasDetailed(acFull) {
		t.Error("fully-tiled seat should get a detailed (ward-dissolved) boundary")
	}
	if hasDetailed(acPart) {
		t.Error("partly-covered seat must be left on its coarse boundary (no detailed geom)")
	}

	// Idempotent: a second run keeps the full seat detailed, the partial seat coarse.
	if _, err := sp.ReconcileDetailedACBoundaries(ctx); err != nil {
		t.Fatalf("second reconcile: %v", err)
	}
	if !hasDetailed(acFull) || hasDetailed(acPart) {
		t.Error("reconcile is not idempotent")
	}
}
