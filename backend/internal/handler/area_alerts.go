package handler

// The evening alert of "My Area": at most one a day for each browser, and only
// when there is something new in a district it follows.

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"nammatn/backend/internal/damdata"
	"nammatn/backend/internal/holidays"
	"nammatn/backend/internal/jobdata"
	"nammatn/backend/internal/store"
	"nammatn/backend/internal/webpush"
)

const (
	alertHour    = 18 // six in the evening, Indian time
	alertLastly  = 21 // after a long stop, no alert later than this
	alertWorkers = 8
	damAlertPct  = 90.0
	damAlertMcft = 500.0 // smaller dams fill and empty too often to be news
)

var istZone = time.FixedZone("IST", 5*3600+1800)

// RunAlerts sends the evening alerts until ctx ends.
func (h *AreaHandler) RunAlerts(ctx context.Context) {
	for {
		if now := time.Now().In(istZone); now.Hour() >= alertHour && now.Hour() < alertLastly {
			if n, err := h.sendAlerts(ctx, now); err != nil {
				log.Printf("area alerts: %v", err)
			} else if n > 0 {
				log.Printf("area alerts: sent %d", n)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(10 * time.Minute):
		}
	}
}

// areaNews is what is new in one district since yesterday evening.
type areaNews struct {
	area      *store.Area
	fullDams  []*damdata.Entry
	pct       map[string]float64
	officers  []store.AreaOfficer
	officerN  int
	petitions []store.AreaPetition
	petitionN int
	jobs      []*store.JobRow
}

func (n *areaNews) empty() bool {
	return n == nil || len(n.fullDams) == 0 && n.officerN == 0 && n.petitionN == 0 && len(n.jobs) == 0
}

func (n *areaNews) onlyJobs() bool {
	return len(n.jobs) > 0 && len(n.fullDams) == 0 && n.officerN == 0 && n.petitionN == 0
}

func (h *AreaHandler) news(ctx context.Context, slug string, dams *store.DamDay, now time.Time) (*areaNews, error) {
	a, err := h.areas.District(ctx, slug)
	if err != nil || a == nil {
		return nil, err
	}
	// From six yesterday to six today, however late the alert goes out: what
	// comes in later waits for tomorrow's, and nothing is told twice.
	until := time.Date(now.Year(), now.Month(), now.Day(), alertHour, 0, 0, 0, istZone)
	since := until.AddDate(0, 0, -1)
	n := &areaNews{area: a, pct: map[string]float64{}}
	if n.officers, n.officerN, err = h.areas.NewOfficers(ctx, a.ID, since, until, 1); err != nil {
		return nil, err
	}
	if n.petitions, n.petitionN, err = h.areas.Petitions(ctx, a.ID, since, until, 1); err != nil {
		return nil, err
	}
	if h.jobs != nil {
		board, err := h.jobs.Board(ctx)
		if err != nil {
			return nil, err
		}
		n.jobs = newJobs(board, slug, since, until, now)
	}
	if dams != nil {
		for _, e := range damdata.OfDistrict(slug) {
			if l := dams.Dams[e.Slug]; damJustFull(l, now.Format(time.DateOnly)) {
				n.fullDams = append(n.fullDams, e)
				n.pct[e.Slug] = l.Pct
			}
		}
	}
	return n, nil
}

// jobNewsDays: an office's page can list notices we have not seen before that
// are old; only those posted lately are news.
const jobNewsDays = 7

// newJobs are the district's jobs first seen between the two moments that can
// still be applied for, the soonest last day first.
func newJobs(b *store.JobBoard, slug string, since, until, now time.Time) []*store.JobRow {
	if b == nil {
		return nil
	}
	var out []*store.JobRow
	oldest, at := since.AddDate(0, 0, -jobNewsDays).Format(time.DateOnly), now.Format("2006-01-02T15:04")
	for i := range b.Notices {
		n := &b.Notices[i]
		s := jobdata.SourceByKey(n.Source)
		if s == nil || s.District != slug || n.FirstSeen.Before(since) || !n.FirstSeen.Before(until) || n.Posted != "" && n.Posted < oldest || !n.Open(at) {
			continue
		}
		out = append(out, n)
	}
	const never = "9999"
	slices.SortStableFunc(out, func(a, b *store.JobRow) int {
		return cmp.Compare(cmp.Or(a.LastDate, never), cmp.Or(b.LastDate, never))
	})
	return out
}

// damJustFull: today's report is the first in two weeks with the dam this full.
func damJustFull(l *store.DamLevel, today string) bool {
	return l != nil && l.Day == today && l.CapacityMcft >= damAlertMcft && l.Pct >= damAlertPct && l.Peak14 != nil && *l.Peak14 < damAlertPct
}

func (h *AreaHandler) sendAlerts(ctx context.Context, now time.Time) (int, error) {
	day := now.Format(time.DateOnly)
	due, err := h.areas.AlertsDue(ctx, day)
	if err != nil || len(due) == 0 {
		return 0, err
	}
	dams, err := h.dams.dams.Latest(ctx)
	if err != nil {
		return 0, err
	}
	news := map[string]*areaNews{}
	for _, f := range due {
		for _, d := range f.Districts {
			if _, ok := news[d]; ok {
				continue
			}
			if news[d], err = h.news(ctx, d, dams, now); err != nil {
				return 0, err
			}
		}
	}
	tomorrow, isHoliday := holidays.On(now.AddDate(0, 0, 1).Format(time.DateOnly))
	var holiday *holidays.Day
	if isHoliday {
		holiday = &tomorrow
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	sent := 0
	slots := make(chan struct{}, alertWorkers)
	for _, f := range due {
		list := make([]*areaNews, 0, len(f.Districts))
		for _, d := range f.Districts {
			if n := news[d]; n != nil {
				list = append(list, n)
			}
		}
		msg := areaAlert(f.Lang == "ta", holiday, list)
		if msg == nil {
			continue
		}
		slots <- struct{}{}
		wg.Add(1)
		go func() {
			defer func() { <-slots; wg.Done() }()
			if ok, err := h.areas.ClaimAlert(ctx, f.ID, day); err != nil || !ok {
				return
			}
			switch err := h.push.Send(ctx, f.Sub, msg, 6*time.Hour); {
			case errors.Is(err, webpush.ErrGone):
				_ = h.areas.DropAlerts(ctx, f.ID, f.Sub.Endpoint)
			case err != nil:
				log.Printf("area alerts: %v", err)
			default:
				mu.Lock()
				sent++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return sent, nil
}

// jobShort names a job by its first posts, else by the notice's title.
func jobShort(n *store.JobRow, pick func(en, ta string) string) string {
	if len(n.Posts) == 0 {
		return pick(n.Title, n.TitleTa)
	}
	names := make([]string, 0, 3)
	for _, p := range n.Posts[:min(3, len(n.Posts))] {
		names = append(names, pick(p.En, p.Ta))
	}
	return strings.Join(names, ", ")
}

// areaAlert writes one browser's alert in the form Angular's service worker
// shows, or nil when there is nothing to say.
func areaAlert(ta bool, holiday *holidays.Day, list []*areaNews) []byte {
	pick := func(en, taText string) string {
		if ta && taText != "" {
			return taText
		}
		return en
	}
	name := func(a *store.Area) string {
		if seoTamilScript.MatchString(a.NameLocal) {
			return pick(a.Name, a.NameLocal)
		}
		return a.Name
	}
	var lines []string
	for _, n := range list {
		if n.empty() {
			continue
		}
		var parts []string
		for _, e := range n.fullDams {
			full, pct := e.FullName(), math.Floor(n.pct[e.Slug])
			parts = append(parts, pick(fmt.Sprintf("%s is %.0f%% full", full.En, pct), fmt.Sprintf("%s %.0f%% நிரம்பியுள்ளது", full.Ta, pct)))
		}
		switch {
		case n.officerN == 1:
			parts = append(parts, pick("a post has a new officer", "ஒரு பதவிக்குப் புதிய அலுவலர்"))
		case n.officerN > 1:
			parts = append(parts, pick(fmt.Sprintf("%d posts have new officers", n.officerN), fmt.Sprintf("%d பதவிகளுக்குப் புதிய அலுவலர்கள்", n.officerN)))
		}
		switch {
		case n.petitionN == 1:
			parts = append(parts, pick("new petition: ", "புதிய மனு: ")+seoClip(n.petitions[0].Title, 90))
		case n.petitionN > 1:
			parts = append(parts, pick(fmt.Sprintf("%d new petitions", n.petitionN), fmt.Sprintf("%d புதிய மனுக்கள்", n.petitionN)))
		}
		switch len(n.jobs) {
		case 0:
		case 1:
			parts = append(parts, pick("new government job: ", "புதிய அரசு வேலை: ")+seoClip(jobShort(n.jobs[0], pick), 90))
		default:
			parts = append(parts, pick(fmt.Sprintf("%d new government jobs", len(n.jobs)), fmt.Sprintf("%d புதிய அரசு வேலைகள்", len(n.jobs))))
		}
		lines = append(lines, name(n.area)+": "+strings.Join(parts, "; "))
	}
	if holiday == nil && len(lines) == 0 {
		return nil
	}
	var title string
	switch {
	case holiday != nil && holiday.Banks:
		title = pick("Banks are closed tomorrow", "நாளை வங்கிகள் மூடப்பட்டிருக்கும்")
	case holiday != nil:
		title = pick("Holiday tomorrow: "+holiday.Name, "நாளை விடுமுறை: "+holiday.NameLocal)
	case len(list) == 1:
		title = pick("New in ", "புதிய செய்தி: ") + name(list[0].area)
	default:
		title = pick("New in your districts", "உங்கள் மாவட்டங்களில் புதியவை")
	}
	if len(lines) == 0 {
		if holiday.Banks {
			lines = []string{pick("Government offices are open.", "அரசு அலுவலகங்கள் திறந்திருக்கும்.")}
		} else {
			lines = []string{pick("Government offices are closed.", "அரசு அலுவலகங்கள் மூடப்பட்டிருக்கும்.")}
			if holiday.Moon {
				lines[0] += pick(" The day can move by one when the moon is sighted.", " பிறை தெரிவதைப் பொறுத்து ஒரு நாள் மாறலாம்.")
			}
		}
	}
	link := "/my-area"
	if len(list) == 1 {
		link = "/my-area?district=" + list[0].area.Slug
		if holiday == nil && list[0].onlyJobs() {
			link = seoJobHubPath + "/" + list[0].area.Slug
		}
	}
	raw, err := json.Marshal(map[string]any{"notification": map[string]any{
		"title": title, "body": strings.Join(lines, "\n"), "icon": "/assets/logo/icon-192.png?v=cs1", "badge": "/assets/logo/icon-192.png?v=cs1",
		"tag": "my-area", "lang": pick("en", "ta"),
		"data": map[string]any{"onActionClick": map[string]any{"default": map[string]string{"operation": "navigateLastFocusedOrOpen", "url": link}}},
	}})
	if err != nil || len(raw) > webpush.MaxPayload {
		return nil
	}
	return raw
}
