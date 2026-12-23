package store

import (
	"context"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestVisitWeeksCountReturningDevices(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	s := NewVisitStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	latest := func() VisitWeek {
		w, err := s.Weeks(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		if len(w) == 0 {
			return VisitWeek{}
		}
		return w[0]
	}
	before := latest()
	// The apps send nothing and a made-up answer must not count or fail.
	for _, seen := range []SeenBefore{SeenNever, SeenWeek, SeenWeek, SeenMonth, SeenOlder, "", "hits = 0; --"} {
		if _, err := s.Record(ctx, "203.0.113.7", "test", Visit{Seen: seen}); err != nil {
			t.Fatalf("%q: %v", seen, err)
		}
	}
	a := latest()
	got := [5]int64{a.Visits - before.Visits, a.New - before.New, a.Week - before.Week, a.Month - before.Month, a.Older - before.Older}
	if want := [5]int64{7, 1, 2, 1, 1}; got != want {
		t.Errorf("visits/new/week/month/older = %v, want %v", got, want)
	}
}

func TestPageViewTotals(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	s := NewVisitStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE page_daily, visit_facts, visit_seen, visit_daily`); err != nil {
		t.Fatal(err)
	}
	const phone = "Mozilla/5.0 (Linux; Android 10; K) Chrome/140 Mobile Safari/537.36"
	for _, v := range []Visit{
		{Seen: SeenNever, WeekFirst: true, MonthFirst: true, Source: "search"},
		{Seen: SeenWeek, WeekFirst: true, Source: "https://example.com/private"},
		{Source: "social", SignedIn: true},
		{SignedIn: true}, // the same person again
	} {
		if _, err := s.Record(ctx, "203.0.113.7", phone, v); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []struct {
		ip string
		v  PageView
	}{
		{"203.0.113.7", PageView{Path: "/dams/mettur-dam?q=secret", Entry: true, Tamil: true}},
		{"203.0.113.7", PageView{Path: "/dams/mettur-dam"}},
		{"203.0.113.8", PageView{Path: "/dams/mettur-dam"}},
		{"2001:db8:1:1::5", PageView{Path: "/dams"}},
		{"2001:db8:1:1::6", PageView{Path: "/dams"}}, // the same phone, later
		{"203.0.113.7", PageView{Path: "/admin/visits"}},
		{"203.0.113.7", PageView{Path: "/made-up"}},
	} {
		if err := s.RecordPage(ctx, p.ip, phone, p.v); err != nil {
			t.Fatal(err)
		}
	}
	if r, err := s.Pages(ctx, 7); err != nil || time.Now().In(visitZone).Format(time.DateOnly) < signedInSince && r.Daily[0].SignedIn != nil {
		t.Errorf("a day before the split has one: %+v, %v", r, err)
	}
	defer func(d string) { signedInSince = d }(signedInSince)
	signedInSince = "2000-01-01"
	r, err := s.Pages(ctx, 7)
	if err != nil {
		t.Fatal(err)
	}
	if r.Views != 5 || r.Tamil != 1 || r.WeekUnique != 2 || r.MonthUnique != 1 || r.Since == "" {
		t.Errorf("totals = %+v", r)
	}
	if want := []PageCount{{"/dams/mettur-dam", 3, 2, 1, 1}, {"/dams", 2, 1, 0, 0}}; !reflect.DeepEqual(r.Pages, want) {
		t.Errorf("pages = %+v, want %+v", r.Pages, want)
	}
	if want := []PageCount{{"/dams", 5, 3, 1, 1}}; !reflect.DeepEqual(r.Sections, want) {
		t.Errorf("sections = %+v, want %+v", r.Sections, want)
	}
	if want := []NamedCount{{"search", 1}, {"social", 1}}; !reflect.DeepEqual(r.Sources, want) {
		t.Errorf("sources = %+v, want %+v", r.Sources, want)
	}
	if want := []NamedCount{{"phone", 4}}; !reflect.DeepEqual(r.Devices, want) {
		t.Errorf("devices = %+v, want %+v", r.Devices, want)
	}
	if len(r.Daily) != 1 || r.Daily[0].Views != 5 || r.Daily[0].Visitors != 1 || r.Daily[0].SignedIn == nil || *r.Daily[0].SignedIn != 1 {
		t.Errorf("daily = %+v", r.Daily)
	}

	// Once a day holds its limit of pages, a new one counts for its section and
	// a known one still counts for itself.
	if _, err := pool.Exec(ctx, `INSERT INTO page_daily (day, path) SELECT max(day), '/issues/x' || n FROM page_daily, generate_series(1, $1) n GROUP BY n`, maxPagesPerDay); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"/dams/new-one", "/dams/mettur-dam"} {
		if err := s.RecordPage(ctx, "203.0.113.9", phone, PageView{Path: p}); err != nil {
			t.Fatal(err)
		}
	}
	if r, err = s.Pages(ctx, 7); err != nil {
		t.Fatal(err)
	}
	if r.Pages[0].Views != 4 || r.Pages[1].Path != "/dams" || r.Pages[1].Views != 3 {
		t.Errorf("at the limit: %+v", r.Pages[:2])
	}
	// Old totals go when the day changes.
	if _, err := pool.Exec(ctx, `INSERT INTO page_daily (day, path) VALUES (current_date - 900, '/dams')`); err != nil {
		t.Fatal(err)
	}
	if _, _, err := NewVisitStore(pool).Digest(ctx, "203.0.113.7", phone); err != nil {
		t.Fatal(err)
	}
	var old int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM page_daily WHERE day < current_date - 800`).Scan(&old); err != nil || old != 0 {
		t.Errorf("old rows = %d, %v", old, err)
	}
}
