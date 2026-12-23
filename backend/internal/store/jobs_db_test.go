package store

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/jobdata"
)

func TestJobBoardKeepsWhatIsListed(t *testing.T) {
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
	s := NewJobStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	const src = "test-source"
	defer func() {
		_, _ = pool.Exec(ctx, `DELETE FROM job_notices WHERE source = $1`, src)
		_, _ = pool.Exec(ctx, `DELETE FROM job_sources WHERE source = $1`, src)
	}()
	a := jobdata.Notice{ID: "t-a", Source: src, Title: "A", Posts: []jobdata.Text{{En: "Driver", Ta: "ஓட்டுநர்"}}, LastDate: "2027-01-05"}
	b := jobdata.Notice{ID: "t-b", Source: src, Title: "B"}
	save := func(ns ...jobdata.Notice) {
		t.Helper()
		if err := s.Save(ctx, src, ns); err != nil {
			t.Fatal(err)
		}
	}
	board := func() (map[string]JobRow, *time.Time) {
		t.Helper()
		b, err := s.Board(ctx)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]JobRow{}
		for _, r := range b.Notices {
			if r.Source == src {
				out[r.ID] = r
			}
		}
		at, ok := b.ReadAt[src]
		if !ok {
			return out, nil
		}
		return out, &at
	}

	save(a, b)
	got, read := board()
	if len(got) != 2 || got["t-a"].Posts[0].Ta != "ஓட்டுநர்" || got["t-a"].LastDate != "2027-01-05" || read == nil {
		t.Fatalf("%+v %v", got, read)
	}
	first := got["t-b"].FirstSeen

	// A page that cannot be read keeps its notices and the day it was last read.
	if err := s.Failed(ctx, src, "status 503"); err != nil {
		t.Fatal(err)
	}
	if after, at := board(); len(after) != 2 || !at.Equal(*read) {
		t.Errorf("%+v %v", after, at)
	}
	if tried, err := s.TriedAt(ctx); err != nil || !tried[src].After(*read) {
		t.Errorf("%v %v", tried, err)
	}

	// A notice taken off the page goes; one put back is not new.
	a.LastDate = "2027-01-12"
	save(a)
	if got, _ := board(); len(got) != 1 || got["t-a"].LastDate != "2027-01-12" {
		t.Errorf("%+v", got)
	}
	save(a, b)
	if got, _ := board(); len(got) != 2 || !got["t-b"].FirstSeen.Equal(first) {
		t.Errorf("%+v", got)
	}
	save()
	if got, _ := board(); len(got) != 0 {
		t.Errorf("%+v", got)
	}
}
