package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/damdata"
	"nammatn/backend/internal/webpush"
)

func areaFixture(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is required for My Area integration tests")
	}
	ctx := context.Background()
	root, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("area_test_%d", time.Now().UnixNano())
	if _, err = root.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		root.Close()
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		_, _ = root.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		root.Close()
	})
	if _, err = pool.Exec(ctx, `
		CREATE TABLE districts (id int PRIMARY KEY, name text, name_local text);
		INSERT INTO districts VALUES (1,'Salem','சேலம்'),(2,'The Nilgiris','நீலகிரி'),(3,'Erode',''),(4,'Karur',''),(5,'Theni',''),(6,'Madurai','')`); err != nil {
		t.Fatal(err)
	}
	return pool
}

func TestAreaFollows(t *testing.T) {
	pool, ctx := areaFixture(t), context.Background()
	s := NewAreaStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	const key = "11111111-1111-4111-8111-111111111111"
	count := func(q string) (n int) {
		t.Helper()
		if err := pool.QueryRow(ctx, q).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	if err := s.Follow(ctx, key, "en", "atlantis"); !errors.Is(err, ErrUnknownDistrict) {
		t.Errorf("unknown district: %v", err)
	}
	sub := webpush.Subscription{Endpoint: "https://fcm.googleapis.com/x", P256dh: "p", Auth: "a"}
	if err := s.SetAlerts(ctx, key, "en", sub); !errors.Is(err, ErrNotFollowing) {
		t.Errorf("alerts without a district: %v", err)
	}
	for _, d := range []string{"salem", "the-nilgiris", "erode", "karur", "theni", "salem"} {
		if err := s.Follow(ctx, key, "ta", d); err != nil {
			t.Fatalf("follow %s: %v", d, err)
		}
	}
	if err := s.Follow(ctx, key, "ta", "madurai"); !errors.Is(err, ErrTooManyFollows) {
		t.Errorf("a sixth district: %v", err)
	}
	if n := count(`SELECT count(*) FROM area_followers WHERE follower LIKE '%1111%-%'`); n != 0 {
		t.Error("the browser's key itself is stored")
	}

	if err := s.SetAlerts(ctx, key, "ta", sub); err != nil {
		t.Fatal(err)
	}
	due, err := s.AlertsDue(ctx, "2026-12-22")
	if err != nil || len(due) != 1 || len(due[0].Districts) != 5 || due[0].Lang != "ta" || due[0].Sub != sub {
		t.Fatalf("due: %+v, %v", due, err)
	}
	for i, want := range []bool{true, false} {
		if ok, err := s.ClaimAlert(ctx, due[0].ID, "2026-12-22"); err != nil || ok != want {
			t.Errorf("claim %d: %v, %v", i, ok, err)
		}
	}
	if again, _ := s.AlertsDue(ctx, "2026-12-22"); len(again) != 0 {
		t.Error("due twice on one day")
	}
	if next, _ := s.AlertsDue(ctx, "2026-12-23"); len(next) != 1 {
		t.Error("not due the next day")
	}
	if err := s.DropAlerts(ctx, due[0].ID, sub.Endpoint); err != nil {
		t.Fatal(err)
	}
	if next, _ := s.AlertsDue(ctx, "2026-12-23"); len(next) != 0 {
		t.Error("due without an address")
	}

	for _, d := range []string{"salem", "the-nilgiris", "erode", "karur", "theni"} {
		if err := s.Unfollow(ctx, key, d); err != nil {
			t.Fatal(err)
		}
	}
	if n := count(`SELECT (SELECT count(*) FROM area_followers) + (SELECT count(*) FROM area_follows)`); n != 0 {
		t.Errorf("%d rows left after the last district", n)
	}

	a, err := s.PushKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.PushKey(ctx)
	if err != nil || a.Public() != b.Public() {
		t.Errorf("the push key changed: %v", err)
	}
}

func TestDamLevels(t *testing.T) {
	pool, ctx := areaFixture(t), context.Background()
	s := NewDamStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	at := func(d string) time.Time { v, _ := time.Parse(time.DateOnly, d); return v }
	save := func(d string, ft, mcft float64) {
		t.Helper()
		if err := s.Save(ctx, at(d), []damdata.Reading{{Dam: "mettur-dam", LevelFt: ft, FullFt: 120, StorageMcft: mcft, CapacityMcft: 93470}}); err != nil {
			t.Fatal(err)
		}
	}
	save("2025-12-22", 100, 65429)
	save("2026-12-20", 62, 26000)
	save("2026-12-22", 62.21, 26362)
	save("2026-12-22", 62.21, 26362) // the hourly check saves the same day again
	day, err := s.Latest(ctx)
	if err != nil || day == nil || day.Day != "2026-12-22" {
		t.Fatalf("latest: %+v, %v", day, err)
	}
	l := day.Dams["mettur-dam"]
	if l == nil || l.ChangeFt == nil || *l.ChangeFt < 0.2 || *l.ChangeFt > 0.22 || l.LastYear == nil || *l.LastYear < 69.9 || *l.LastYear > 70.1 {
		t.Errorf("level: %+v", l)
	}
	missing, err := s.MissingDays(ctx, "2026-12-19", "2026-12-22")
	if err != nil || len(missing) != 2 {
		t.Errorf("missing days: %v, %v", missing, err)
	}
	points, err := s.History(ctx, "mettur-dam", "2026-01-01")
	if err != nil || len(points) != 2 || points[0].Day != "2026-12-20" {
		t.Errorf("history: %+v, %v", points, err)
	}
}
