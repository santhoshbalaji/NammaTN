package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// The source-health query against a real Postgres (TEST_DATABASE_URL; CI has
// no database — see #251).
func TestEnergySourceHealthAgainstPostgres(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is required for energy integration tests")
	}
	ctx := context.Background()
	root, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	schema := fmt.Sprintf("energy_health_test_%d", time.Now().UnixNano())
	if _, err := root.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer root.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	es := NewEnergyStore(pool)
	if err := es.EnsureStatsSchema(ctx); err != nil {
		t.Fatal(err)
	}
	for _, src := range append(append([]EnergySourceInput{}, EnergySourceCatalog...), EnergyPeerCatalog...) {
		if err := es.UpsertEnergySource(ctx, src); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := es.UpsertEnergyPoints(ctx, EnergySrcGridDaily, []EnergyPoint{
		{Metric: MetricDemandMetMW, Geo: GeoTamilNadu, Unit: "MW", Period: time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC), Value: 18019},
	}); err != nil {
		t.Fatal(err)
	}
	if err := es.MarkEnergySync(ctx, EnergySrcCEACapacity, errors.New("https://npp.gov.in/x.pdf: not a PDF")); err != nil {
		t.Fatal(err)
	}

	rows, err := es.SourceHealth(ctx, time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != len(EnergySourceCatalog)+len(EnergyPeerCatalog) {
		t.Fatalf("got %d sources", len(rows))
	}
	by := map[string]EnergySourceHealth{}
	for _, r := range rows {
		by[r.Key] = r
	}
	if d := by[EnergySrcGridDaily]; d.Status != EnergyHealthOK || d.Values != 1 || d.LastChangedAt == nil {
		t.Errorf("daily = %+v", d)
	}
	if c := by[EnergySrcCEACapacity]; c.Status != EnergyHealthFailing || c.ErrorKind != EnergyErrNotReport {
		t.Errorf("capacity = %+v", c)
	}
	if rows[0].Key != EnergySrcCEACapacity {
		t.Errorf("failing source should be listed first, got %s", rows[0].Key)
	}
}
