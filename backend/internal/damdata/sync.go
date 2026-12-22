package damdata

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"nammatn/backend/internal/livecontacts"
)

// FirstDay is the first report the Government still serves.
const FirstDay = "2025-01-01"

// errNone: no report was published for the day.
var errNone = errors.New("no dam report for this day")

// Keeper is where the reports are kept.
type Keeper interface {
	Save(ctx context.Context, day time.Time, rs []Reading) error
	MissingDays(ctx context.Context, from, to string) ([]time.Time, error)
}

var ist = time.FixedZone("IST", 5*3600+1800)

// Sync reads today's report through the day and fills the days we never
// asked for, one at a time and slowly, so the source is not loaded.
func Sync(ctx context.Context, keep Keeper) {
	client := &http.Client{Timeout: 40 * time.Second}
	for {
		today := time.Now().In(ist)
		// The report is out by the morning; it is read again until night
		// because figures can be corrected during the day.
		if err := one(ctx, client, keep, today, false); err != nil && !errors.Is(err, errNone) {
			log.Printf("dam levels: today: %v", err)
		}
		if days, err := keep.MissingDays(ctx, FirstDay, today.AddDate(0, 0, -1).Format(time.DateOnly)); err != nil {
			log.Printf("dam levels: missing days: %v", err)
		} else if n := fill(ctx, client, keep, days, today); n > 0 {
			log.Printf("dam levels: read %d earlier report(s)", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait(time.Now().In(ist))):
		}
	}
}

// wait is an hour by day; at night it is until six in the morning.
func wait(now time.Time) time.Duration {
	six := time.Date(now.Year(), now.Month(), now.Day(), 6, 0, 0, 0, ist)
	switch {
	case now.Before(six):
		return six.Sub(now)
	case now.Hour() >= 22:
		return six.AddDate(0, 0, 1).Sub(now)
	}
	return time.Hour
}

func fill(ctx context.Context, client *http.Client, keep Keeper, days []time.Time, today time.Time) int {
	n, failed := 0, 0
	for _, d := range days {
		// A day without a report is settled once it is three days old.
		err := one(ctx, client, keep, d, today.Sub(d) > 4*24*time.Hour)
		switch {
		case err == nil:
			n, failed = n+1, 0
		case errors.Is(err, errNone):
		default:
			if failed++; failed == 3 { // the source is down: try again in an hour
				log.Printf("dam levels: %s: %v", d.Format(time.DateOnly), err)
				return n
			}
		}
		select {
		case <-ctx.Done():
			return n
		case <-time.After(2 * time.Second):
		}
	}
	return n
}

// one reads one day. settle marks a day without a usable report as asked for.
func one(ctx context.Context, client *http.Client, keep Keeper, day time.Time, settle bool) error {
	raw, err := fetch(ctx, client, URL(day))
	if err == nil {
		var at time.Time
		var rs []Reading
		if at, rs, err = Parse(raw); err == nil {
			if at.Format(time.DateOnly) == day.Format(time.DateOnly) {
				return keep.Save(ctx, day, rs)
			}
			err = fmt.Errorf("dam report of %s is dated %s", day.Format(time.DateOnly), at.Format(time.DateOnly))
		}
		if settle {
			log.Printf("dam levels: left out: %v", err)
			return keep.Save(ctx, day, nil)
		}
		return err
	}
	if errors.Is(err, errNone) && settle {
		if err := keep.Save(ctx, day, nil); err != nil {
			return err
		}
	}
	return err
}

func fetch(ctx context.Context, client *http.Client, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", livecontacts.UserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	case http.StatusNotFound:
		return nil, errNone
	}
	return nil, fmt.Errorf("dam report: status %d", resp.StatusCode)
}
