package store

import (
	"context"
	"testing"
)

// TestTownInsideAVillageIsMunicipal draws a town at sea, so no seeded boundary
// interferes: a revenue village inside the town goes to the municipal department,
// one beside it to rural development.
func TestTownInsideAVillageIsMunicipal(t *testing.T) {
	f := newReviewFixture(t)
	ctx := context.Background()
	var village, town int
	if err := f.pool.QueryRow(ctx, `SELECT id FROM villages ORDER BY id LIMIT 1`).Scan(&village); err != nil {
		t.Skipf("needs a seeded village: %v", err)
	}
	if err := f.pool.QueryRow(ctx, `INSERT INTO local_bodies (name, kind, source, source_ref, active, geom)
		VALUES ('Routing Test Town', 'municipality', 'test', 'routing-test-town', TRUE, ST_Multi(ST_MakeEnvelope(81.0, 6.0, 81.1, 6.1, 4326))) RETURNING id`).Scan(&town); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = f.pool.Exec(context.Background(), `DELETE FROM local_bodies WHERE id = $1`, town) })
	road := map[string]any{"damageType": "Pothole", "roadClass": "Village / panchayat road"}
	for name, tc := range map[string]struct {
		in   CreateIssueInput
		want string
	}{
		"in town":           {CreateIssueInput{CategorySlug: "streetlights", VillageID: village, Latitude: 6.05, Longitude: 81.05}, "municipal-admin"},
		"beside town":       {CreateIssueInput{CategorySlug: "streetlights", VillageID: village, Latitude: 6.15, Longitude: 81.05}, "rural-development"},
		"village, no GPS":   {CreateIssueInput{CategorySlug: "streetlights", VillageID: village}, "rural-development"},
		"road in town":      {CreateIssueInput{CategorySlug: "roads-potholes", Attributes: road, Latitude: 6.05, Longitude: 81.05}, "municipal-admin"},
		"road in village":   {CreateIssueInput{CategorySlug: "roads-potholes", Attributes: road, Latitude: 6.15, Longitude: 81.05}, "rural-development"},
		"reporter's choice": {CreateIssueInput{CategorySlug: "streetlights", DepartmentSlug: "rural-development", Latitude: 6.05, Longitude: 81.05}, "rural-development"},
	} {
		if got := f.get(f.issue(tc.in)).DepartmentSlug; got != tc.want {
			t.Errorf("%s: %s, want %s", name, got, tc.want)
		}
	}
}
