package jobdata

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"nammatn/backend/internal/livecontacts"
)

// Keeper is where the notices are kept.
type Keeper interface {
	// Save replaces what a source lists now.
	Save(ctx context.Context, source string, ns []Notice) error
	// Failed notes that a source could not be read; its last notices stay.
	Failed(ctx context.Context, source, why string) error
	// TriedAt says when each source was last asked, read or not.
	TriedAt(ctx context.Context) (map[string]time.Time, error)
}

const (
	every   = 3 * time.Hour   // between two readings of a source
	gap     = 2 * time.Second // between two sources
	maxPage = 4 << 20
)

var ist = time.FixedZone("IST", 5*3600+1800)

// Sync reads every source some times a day, one after the other and slowly.
// A restart does not read again what was just read.
func Sync(ctx context.Context, keep Keeper) {
	client := &http.Client{Timeout: 40 * time.Second}
	for {
		if h := time.Now().In(ist).Hour(); h >= 6 && h < 23 {
			round(ctx, client, keep)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(15 * time.Minute):
		}
	}
}

func round(ctx context.Context, client *http.Client, keep Keeper) {
	tried, err := keep.TriedAt(ctx)
	if err != nil {
		log.Printf("jobs: %v", err)
		return
	}
	read, failed := 0, 0
	for _, s := range Sources {
		if time.Since(tried[s.Key]) < every {
			continue
		}
		ns, err := s.read(ctx, client)
		if err == nil {
			err = keep.Save(ctx, s.Key, ns)
		}
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			failed++
			log.Printf("jobs: %s: %v", s.Key, err)
			if err := keep.Failed(ctx, s.Key, err.Error()); err != nil {
				log.Printf("jobs: %s: %v", s.Key, err)
			}
		} else {
			read++
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(gap):
		}
	}
	if read+failed > 0 {
		log.Printf("jobs: read %d source(s), %d failed", read, failed)
	}
}

func (s *Source) read(ctx context.Context, client *http.Client) ([]Notice, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", livecontacts.UserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxPage))
	if err != nil {
		return nil, err
	}
	return s.Parse(string(raw))
}
