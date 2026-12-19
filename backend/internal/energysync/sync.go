// Package energysync refreshes the official power statistics shown on the
// public /energy page: CEA/NPP installed capacity (monthly) and the Grid-India
// daily power supply position. Every fetch is validated before it is stored;
// a failed or implausible fetch leaves the last good values in place and is
// recorded on the source (energy_sources.last_error).
package energysync

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"nammatn/backend/internal/store"
)

var client = &http.Client{Timeout: 90 * time.Second}

const userAgent = "NammaTN-Energy/1.0 (+https://nammatn.in)"

func get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 16<<20))
}

// getPDF fetches a PDF and checks it really is one: some publisher routes
// answer HTTP 200 with an HTML error page.
func getPDF(ctx context.Context, url string) ([]byte, error) {
	b, err := get(ctx, url)
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(b, []byte("%PDF")) {
		return nil, fmt.Errorf("%s: not a PDF", url)
	}
	return b, nil
}

var ist = time.FixedZone("IST", 5*3600+1800)

// ── CEA/NPP installed capacity (monthly) ─────────────────────────────────────

const nppCapacityBase = "https://npp.gov.in/public-reports/cea/monthly/installcap"

// capacityURLs lists the location-wise tables for a month: the three regions
// that hold the comparison states, and the all-India summary.
func capacityURLs(month time.Time) []string {
	y, mon := month.Year(), strings.ToUpper(month.Format("Jan"))
	ym := month.Format("2006-01")
	base := fmt.Sprintf("%s/%d/%s", nppCapacityBase, y, mon)
	return []string{
		fmt.Sprintf("%s/capacity2-Southern-%s.pdf", base, ym),
		fmt.Sprintf("%s/capacity2-Western-%s.pdf", base, ym),
		fmt.Sprintf("%s/capacity2-Northern-%s.pdf", base, ym),
		fmt.Sprintf("%s/capacity1-%s.pdf", base, ym),
	}
}

// SyncCapacity imports the newest month CEA has published that is not yet
// stored (trying the last three months). All four tables must parse, and the
// set must include Tamil Nadu and All India, before anything is written.
func SyncCapacity(ctx context.Context, es *store.EnergyStore, now time.Time) (string, error) {
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, ist)
	for back := 1; back <= 3; back++ {
		month := first.AddDate(0, -back, 0)
		asOf := month.AddDate(0, 1, -1)
		period := time.Date(asOf.Year(), asOf.Month(), asOf.Day(), 0, 0, 0, 0, time.UTC)
		if has, err := es.HasEnergyPeriod(ctx, store.EnergySrcCEACapacity, store.MetricCapTotal, store.GeoAllIndia, period); err != nil {
			return "", err
		} else if has {
			return fmt.Sprintf("capacity for %s already stored", period.Format("Jan 2006")), nil
		}
		urls := capacityURLs(month)
		all := map[string]store.CapacityRowWithURL{}
		missing := false
		for _, u := range urls {
			b, err := getPDF(ctx, u)
			if err != nil {
				missing = true
				break
			}
			rows, err := pdfRows(b)
			if err != nil {
				return "", fmt.Errorf("%s: %w", u, err)
			}
			parsed, err := ParseCapacity(rows)
			if err != nil {
				return "", fmt.Errorf("%s: %w", u, err)
			}
			for st, r := range parsed {
				all[st] = store.CapacityRowWithURL{URL: u, Coal: r.Coal, Lignite: r.Lignite, Gas: r.Gas, Diesel: r.Diesel, Hydro: r.Hydro,
					RES: r.RES, Nuclear: r.Nuclear, Total: r.Total, StateSector: r.StateSector, PrivateSector: r.PrivateSector, CentralSector: r.CentralSector}
			}
		}
		if missing {
			continue // not published yet; try the month before
		}
		for _, need := range store.EnergyPeerStates {
			if _, ok := all[need]; !ok {
				return "", fmt.Errorf("capacity for %s: %s missing from the CEA tables", period.Format("Jan 2006"), need)
			}
		}
		if _, ok := all[store.GeoAllIndia]; !ok {
			return "", fmt.Errorf("capacity for %s: All India total missing", period.Format("Jan 2006"))
		}
		n, err := es.StoreCapacityMonth(ctx, period, all)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("capacity for %s: %d values", period.Format("Jan 2006"), n), nil
	}
	return "", errors.New("no CEA capacity table found for the last three months")
}

// ── Grid-India daily power supply position ───────────────────────────────────

const gridListURL = "https://webapi.grid-india.in/api/v1/file"
const gridFileBase = "https://webcdn.grid-india.in/"

type gridFile struct {
	Title    string `json:"Title_"`
	MimeType string `json:"MimeType"`
	FilePath string `json:"FilePath"`
}

// fiscalYear is the "2026-27" label Grid-India files reports under.
func fiscalYear(t time.Time) string {
	y := t.Year()
	if t.Month() < time.April {
		y--
	}
	return fmt.Sprintf("%d-%02d", y, (y+1)%100)
}

func listDaily(ctx context.Context, month time.Time) ([]gridFile, error) {
	body, _ := json.Marshal(map[string]string{"_source": "GRDW", "_type": "DAILY_PSP_REPORT",
		"_fileDate": fiscalYear(month), "_month": month.Format("01")})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, gridListURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("grid-india file list: %s", resp.Status)
	}
	var out struct {
		RetData []gridFile `json:"retData"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&out); err != nil {
		return nil, fmt.Errorf("grid-india file list: %w", err)
	}
	return out.RetData, nil
}

// reportDate reads the data date from a title like "25.11.26_NLDC_PSP".
func reportDate(title string) (time.Time, bool) {
	if len(title) < 8 {
		return time.Time{}, false
	}
	t, err := time.Parse("02.01.06", title[:8])
	return t, err == nil
}

// SyncDaily imports every daily report from the current and previous month
// that is not yet stored, up to maxFetch downloads per run (the first run
// backfills about six weeks; later runs fetch one or two new days).
func SyncDaily(ctx context.Context, es *store.EnergyStore, now time.Time, maxFetch int) (string, error) {
	cur := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	type item struct {
		date time.Time
		url  string
	}
	var todo []item
	for _, m := range []time.Time{cur, cur.AddDate(0, -1, 0)} {
		files, err := listDaily(ctx, m)
		if err != nil {
			return "", err
		}
		for _, f := range files {
			if f.MimeType != "application/pdf" || f.FilePath == "" {
				continue
			}
			d, ok := reportDate(f.Title)
			if !ok {
				continue
			}
			has, err := es.HasEnergyPeriod(ctx, store.EnergySrcGridDaily, store.MetricDemandMetMW, store.GeoTamilNadu, d)
			if err != nil {
				return "", err
			}
			if !has {
				todo = append(todo, item{d, gridFileBase + strings.TrimPrefix(f.FilePath, "/")})
			}
		}
	}
	sort.Slice(todo, func(i, j int) bool { return todo[i].date.After(todo[j].date) })
	if len(todo) > maxFetch {
		todo = todo[:maxFetch]
	}
	stored, failed := 0, 0
	var lastErr error
	for _, it := range todo {
		b, err := getPDF(ctx, it.url)
		if err == nil {
			var rows []string
			if rows, err = pdfRows(b); err == nil {
				var parsed map[string]PSPRow
				if parsed, err = ParseDailyPSP(rows); err == nil {
					_, err = es.StoreDailyPSP(ctx, it.date, it.url, toStore(parsed))
				}
			}
		}
		if err != nil {
			failed++
			lastErr = err
			log.Printf("energy daily %s: %v", it.date.Format("2006-01-02"), err)
			continue
		}
		stored++
	}
	if stored == 0 && failed > 0 {
		return "", lastErr
	}
	return fmt.Sprintf("daily reports: %d stored, %d failed", stored, failed), nil
}

func toStore(in map[string]PSPRow) map[string]store.DailyPSPRow {
	out := map[string]store.DailyPSPRow{}
	for k, v := range in {
		out[k] = store.DailyPSPRow{DemandMetMW: v.DemandMetMW, PeakShortageMW: v.PeakShortageMW, EnergyMetMU: v.EnergyMetMU, EnergyShortMU: v.EnergyShortMU}
	}
	return out
}

// running serialises refreshes: the scheduled run and a staff "Refresh now"
// never fetch the same feed at the same time.
var running sync.Mutex

// ErrBusy is returned when a refresh is already in progress.
var ErrBusy = errors.New("a refresh is already running")

// ErrNotAutomatic is returned for a source that is reviewed by hand.
var ErrNotAutomatic = errors.New("this source is reviewed by hand, not refreshed automatically")

func refresh(ctx context.Context, es *store.EnergyStore, key string, now time.Time, maxDaily int) (string, error) {
	var msg string
	var err error
	switch key {
	case store.EnergySrcGridDaily:
		msg, err = SyncDaily(ctx, es, now, maxDaily)
	case store.EnergySrcCEACapacity:
		msg, err = SyncCapacity(ctx, es, now)
	default:
		return "", ErrNotAutomatic
	}
	if err != nil {
		log.Printf("energy sync %s: %v", key, err)
	} else {
		log.Printf("energy sync %s: %s", key, msg)
	}
	if markErr := es.MarkEnergySync(context.WithoutCancel(ctx), key, err); markErr != nil {
		log.Printf("energy sync %s: record outcome: %v", key, markErr)
	}
	return msg, err
}

// RefreshSource refreshes one automatic feed now (staff "Refresh now") and
// records the outcome. It returns ErrBusy if another refresh is running.
func RefreshSource(ctx context.Context, es *store.EnergyStore, key string) (string, error) {
	if !store.IsAutomaticEnergySource(key) {
		return "", ErrNotAutomatic
	}
	if !running.TryLock() {
		return "", ErrBusy
	}
	defer running.Unlock()
	return refresh(ctx, es, key, time.Now().In(ist), 10)
}

// SyncAll refreshes every automated feed and records each outcome.
func SyncAll(ctx context.Context, es *store.EnergyStore) {
	running.Lock()
	defer running.Unlock()
	now := time.Now().In(ist)
	_, _ = refresh(ctx, es, store.EnergySrcGridDaily, now, 45)
	_, _ = refresh(ctx, es, store.EnergySrcCEACapacity, now, 0)
}
