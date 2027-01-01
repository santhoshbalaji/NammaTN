package store

import (
	"context"
	"errors"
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
		_, _ = pool.Exec(ctx, `DELETE FROM job_readings WHERE notice_id IN (SELECT id FROM job_notices WHERE source = $1)`, src)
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

// A reading counts while the notice is the one that was read.
func TestJobReadings(t *testing.T) {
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
	const src, id = "district-karur", "t-reading"
	clean := func() {
		_, _ = pool.Exec(ctx, `DELETE FROM job_readings WHERE notice_id = $1`, id)
		_, _ = pool.Exec(ctx, `DELETE FROM job_notices WHERE id = $1`, id)
	}
	clean()
	defer clean()
	n := jobdata.Notice{ID: id, Source: src, Title: "A notice", URL: jobdata.SourceByKey(src).URL, Posted: "2026-12-30", LastDate: "2027-02-28"}
	save := func() {
		t.Helper()
		if err := s.Save(ctx, src, []jobdata.Notice{n}); err != nil {
			t.Fatal(err)
		}
	}
	row := func() *JobRow {
		t.Helper()
		b, err := s.Board(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for i := range b.Notices {
			if b.Notices[i].ID == id {
				return &b.Notices[i]
			}
		}
		return nil
	}
	toRead := func(all bool) *JobToRead {
		t.Helper()
		rows, err := s.ToRead(ctx, "2027-01-02T10:00", all)
		if err != nil {
			t.Fatal(err)
		}
		for i := range rows {
			if rows[i].Notice.ID == id {
				return &rows[i]
			}
		}
		return nil
	}
	save()
	todo := toRead(false)
	if todo == nil || todo.Reading != nil || row().Reading != nil {
		t.Fatalf("%+v", todo)
	}
	name := jobdata.Text{En: "Siddha Doctor", Ta: "சித்த மருத்துவர்"}
	reading := &jobdata.Reading{Kind: jobdata.ReadPosts, Document: n.URL, LastDate: "2027-01-07", LastTime: "17:00",
		Posts: []jobdata.Post{{Name: name, Routes: []jobdata.Route{{Level: "degree", UG: []string{"siddha"}, Text: jobdata.Text{En: "BSMS", Ta: "BSMS"}}}}}}
	if err := s.SaveReading(ctx, id, todo.Key, reading, "test"); err != nil {
		t.Fatal(err)
	}
	if r := row(); r.Reading == nil || r.LastDate != "2027-01-07" || r.LastTime != "17:00" || len(r.Posts) != 1 || r.Posts[0] != name {
		t.Errorf("%+v", r)
	}
	if toRead(false) != nil || toRead(true) == nil {
		t.Error("a notice that was read is only among all")
	}

	var wrong *JobReadingError
	bad := *reading
	bad.LastTime = "5 pm"
	if err := s.SaveReading(ctx, id, todo.Key, &bad, "test"); !errors.As(err, &wrong) {
		t.Errorf("%v", err)
	}
	if err := s.SaveReading(ctx, "t-none", todo.Key, reading, "test"); !errors.Is(err, ErrJobNotFound) {
		t.Errorf("%v", err)
	}

	// The office moves the last day: the old reading no longer counts.
	n.LastDate = "2027-02-10"
	save()
	if r := row(); r.Reading != nil || r.LastDate != "2027-02-10" {
		t.Errorf("%+v", r)
	}
	if err := s.SaveReading(ctx, id, todo.Key, reading, "test"); !errors.Is(err, ErrJobChanged) {
		t.Errorf("%v", err)
	}
	if todo = toRead(false); todo == nil || todo.Reading == nil {
		t.Fatalf("%+v", todo)
	}
	if err := s.SaveReading(ctx, id, todo.Key, &jobdata.Reading{Kind: jobdata.ReadNotJob, Document: n.URL}, "test"); err != nil {
		t.Fatal(err)
	}
	if r := row(); r != nil {
		t.Errorf("no job, but listed: %+v", r)
	}
}
