// Command synctngis pre-syncs all TNGIS GIS data into the database in one shot:
// district + taluk boundaries, Tahsildar/RDO office coordinates, and revenue-village
// boundaries for every district. Unlike the HTTP endpoints it has no request
// timeout, so it is the right tool for the heavy statewide village pull.
//
//	go run ./cmd/synctngis
//	docker compose --profile tngis run --rm synctngis
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/config"
	"nammatn/backend/internal/store"
	"nammatn/backend/internal/tngis"
)

func main() {
	cfg := config.Load()
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db pool: %v", err)
	}
	defer pool.Close()

	spatial := store.NewSpatialStore(pool)
	if err := spatial.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure spatial schema: %v", err)
	}
	offices := store.NewOfficeStore(pool)
	syncer := tngis.NewSyncer(spatial, offices)

	log.Println("==> Syncing district + taluk boundaries and office coordinates...")
	core := syncer.SyncCore(ctx)
	log.Printf("    boundaries/offices: %+v", core)

	log.Println("==> Syncing revenue-village boundaries for every district (this takes a while)...")
	agg, err := syncer.SyncAllVillages(ctx, func(d store.DistrictRef, res tngis.VillageSyncResult, derr error) {
		if derr != nil {
			log.Printf("    %-18s ERROR: %v", d.Name, derr)
			return
		}
		log.Printf("    %-18s %4d matched / %4d fetched (+%d cadastral, +%d urban)", d.Name, res.Matched, res.Fetched, res.Filled, res.UrbanFilled)
	})
	if err != nil {
		log.Fatalf("village sync: %v", err)
	}
	log.Printf("    villages total: %d matched + %d filled from cadastral + %d filled from urban local bodies, across %d districts",
		agg.Matched, agg.Filled, agg.UrbanFilled, agg.Districts)

	log.Println("==> Syncing water assets (reservoirs + named tanks)...")
	waterAssets := store.NewWaterAssetStore(pool)
	if err := waterAssets.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure water assets schema: %v", err)
	}
	wres, err := tngis.NewWaterSyncer(waterAssets).SyncWaterAssets(ctx, func(msg string) {
		log.Printf("    %s", msg)
	})
	if err != nil {
		log.Fatalf("water asset sync: %v", err)
	}
	log.Printf("    water assets: %+v", wres)

	log.Println("==> Syncing urban local bodies (corporation/municipality boundaries)...")
	localBodies := store.NewLocalBodyStore(pool)
	if err := localBodies.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure local bodies schema: %v", err)
	}
	if _, err := localBodies.SeedCorporations(ctx); err != nil {
		log.Fatalf("seed corporations: %v", err)
	}
	// Non-fatal: the ULB layer name is unverified, so a miss must not abort the
	// rest of the sync (the 25 corporations still route via their centroids).
	if lbres, err := tngis.NewLocalBodySyncer(localBodies).SyncLocalBodies(ctx, func(msg string) {
		log.Printf("    %s", msg)
	}); err != nil {
		log.Printf("    local body sync skipped: %v", err)
	} else {
		log.Printf("    local bodies: %+v", lbres)
	}

	log.Println("==> Syncing road assets (H&MP divisions) + minor-port seed...")
	roadAssets := store.NewRoadAssetStore(pool)
	if err := roadAssets.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure road assets schema: %v", err)
	}
	if _, err := roadAssets.SeedMinorPorts(ctx); err != nil {
		log.Fatalf("seed minor ports: %v", err)
	}
	rres, err := tngis.NewRoadSyncer(roadAssets).SyncRoadAssets(ctx)
	if err != nil {
		log.Fatalf("road asset sync: %v", err)
	}
	log.Printf("    road assets: %+v", rres)

	log.Println("==> Syncing river segments (display layer)...")
	riverSegments := store.NewRiverSegmentStore(pool)
	if err := riverSegments.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure river segments schema: %v", err)
	}
	rivres, err := tngis.NewRiverSyncer(riverSegments).SyncRivers(ctx, func(msg string) { log.Printf("    %s", msg) })
	if err != nil {
		log.Fatalf("river sync: %v", err)
	}
	log.Printf("    rivers: %+v", rivres)

	log.Printf("==> Done %s: %d districts, %d villages matched (%d fetched).",
		time.Now().Format(time.RFC3339), agg.Districts, agg.Matched, agg.Fetched)
}
