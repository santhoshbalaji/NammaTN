// Command syncindustries refreshes source-owned Industries Observatory data.
// It is designed for cron/systemd/Kubernetes jobs as well as one-off use:
//
//	go run ./cmd/syncindustries -source all
//	go run ./cmd/syncindustries -source udyam
//	go run ./cmd/syncindustries -source sipcot
//
// UDYAM requires DATA_GOV_IN_API_KEY. The command never auto-accepts MoU
// candidates; event/press-release ingestion stays behind the review queue.
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/config"
	"nammatn/backend/internal/industrysync"
	"nammatn/backend/internal/store"
)

func main() {
	source := flag.String("source", "all", "source to refresh: all, udyam, or sipcot")
	flag.Parse()
	if *source != "all" && *source != "udyam" && *source != "sipcot" {
		log.Fatalf("unknown -source %q", *source)
	}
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
	industries := store.NewIndustryStore(pool)
	if err := industries.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure industries schema: %v", err)
	}
	if err := industries.SeedReferenceData(ctx); err != nil {
		log.Fatalf("seed industry reference data: %v", err)
	}

	failed := false
	if *source == "all" || *source == "udyam" {
		res, err := industrysync.SyncUDYAM(ctx, industries, os.Getenv("DATA_GOV_IN_API_KEY"), "manual")
		if err != nil {
			log.Printf("UDYAM sync failed: %v", err)
			failed = true
		} else {
			log.Printf("UDYAM sync complete: %+v", res)
		}
	}
	if *source == "all" || *source == "sipcot" {
		res, err := industrysync.SyncSIPCOT(ctx, industries, "manual")
		if err != nil {
			log.Printf("SIPCOT sync failed: %v", err)
			failed = true
		} else {
			log.Printf("SIPCOT sync complete: %+v", res)
		}
	}
	if failed {
		os.Exit(1)
	}
}
