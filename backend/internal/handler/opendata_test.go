package handler

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"nammatn/backend/internal/store"
)

// seedLocatedIssue creates a public issue with GPS coordinates so it appears in
// the map/open-data Points query.
func seedLocatedIssue(t *testing.T, s *store.IssueStore, reporterID string) int {
	t.Helper()
	id, err := s.Create(context.Background(), store.CreateIssueInput{
		Title:        "open-data export test issue",
		CategorySlug: "other",
		ReporterID:   reporterID,
		ReporterName: "OpenData Test",
		Latitude:     13.0827,
		Longitude:    80.2707,
		IsPublic:     true,
	})
	if err != nil {
		t.Fatalf("create located issue: %v", err)
	}
	t.Cleanup(func() { _ = s.Delete(context.Background(), id) })
	return id
}

func TestOpenDataIssuesCSV(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	var reporter string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM users LIMIT 1`).Scan(&reporter); err != nil {
		t.Fatalf("need a seeded user: %v", err)
	}
	issues := store.NewIssueStore(pool)
	id := seedLocatedIssue(t, issues, reporter)

	h := NewOpenDataHandler(issues)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/open-data/issues.csv", nil)
	rec := httptest.NewRecorder()
	h.IssuesCSV(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Errorf("content-type = %q, want text/csv", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "nammatn-issues.csv") {
		t.Errorf("missing download filename, got %q", cd)
	}
	rows, err := csv.NewReader(strings.NewReader(rec.Body.String())).ReadAll()
	if err != nil {
		t.Fatalf("export is not valid CSV: %v", err)
	}
	if len(rows) < 2 {
		t.Fatalf("expected a header + at least one row, got %d rows", len(rows))
	}
	header := strings.Join(rows[0], ",")
	for _, col := range []string{"id", "status", "latitude", "longitude"} {
		if !strings.Contains(header, col) {
			t.Errorf("CSV header missing %q: %s", col, header)
		}
	}
	found := false
	for _, r := range rows[1:] {
		if r[0] == strconv.Itoa(id) {
			found = true
		}
	}
	if !found {
		t.Errorf("seeded public issue %d not present in CSV export", id)
	}
}

func TestOpenDataIssuesGeoJSON(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	var reporter string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM users LIMIT 1`).Scan(&reporter); err != nil {
		t.Fatalf("need a seeded user: %v", err)
	}
	issues := store.NewIssueStore(pool)
	id := seedLocatedIssue(t, issues, reporter)

	h := NewOpenDataHandler(issues)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/open-data/issues.geojson", nil)
	rec := httptest.NewRecorder()
	h.IssuesGeoJSON(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var fc struct {
		Type     string `json:"type"`
		Features []struct {
			Type     string `json:"type"`
			Geometry struct {
				Type        string    `json:"type"`
				Coordinates []float64 `json:"coordinates"`
			} `json:"geometry"`
			Properties struct {
				ID int `json:"id"`
			} `json:"properties"`
		} `json:"features"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &fc); err != nil {
		t.Fatalf("invalid GeoJSON: %v", err)
	}
	if fc.Type != "FeatureCollection" {
		t.Errorf("type = %q, want FeatureCollection", fc.Type)
	}
	found := false
	for _, f := range fc.Features {
		if f.Properties.ID == id {
			found = true
			if f.Geometry.Type != "Point" || len(f.Geometry.Coordinates) != 2 {
				t.Errorf("bad geometry for issue %d: %+v", id, f.Geometry)
			}
			// GeoJSON is [lng, lat] order.
			if f.Geometry.Coordinates[0] < 80 || f.Geometry.Coordinates[0] > 81 {
				t.Errorf("expected lng ~80.27 first, got %v", f.Geometry.Coordinates)
			}
		}
	}
	if !found {
		t.Errorf("seeded issue %d not in GeoJSON", id)
	}
}
