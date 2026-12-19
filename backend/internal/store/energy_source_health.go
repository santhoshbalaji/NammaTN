package store

import (
	"context"
	"strings"
	"time"
)

// Source health for the Energy portal's staff "Data sources" screen: whether
// each official feed behind /energy is up to date, what went wrong on the last
// automatic refresh (in plain words), and when to look for the next edition of
// the figures that are reviewed by hand.

// Health statuses.
const (
	EnergyHealthOK      = "ok"      // the newest expected figures are in place
	EnergyHealthLate    = "late"    // automatic feed: the newest figures should be out but are not stored
	EnergyHealthFailing = "failing" // automatic feed: the last refresh attempt failed
	EnergyHealthDue     = "due"     // reviewed by hand: a newer edition may be out — check and send it for review
	EnergyHealthNoData  = "nodata"  // nothing stored yet
)

// Plain-words kinds for a failed refresh (the UI translates them).
const (
	EnergyErrTimeout      = "timeout"       // the publisher's site did not answer in time
	EnergyErrUnreachable  = "unreachable"   // could not connect to the publisher's site
	EnergyErrNotPublished = "not_published" // the report for the period is not on the site yet (or moved)
	EnergyErrNotReport    = "not_report"    // the site sent a web page instead of the report
	EnergyErrLayout       = "layout"        // the report was read but its layout changed — needs a developer
	EnergyErrSiteError    = "site_error"    // the publisher's site returned a server error
	EnergyErrOther        = "other"
)

// energySchedule says how a feed is refreshed and when its next figures are due.
type energySchedule struct {
	automatic bool
	// every is how often the automatic refresh runs (for "next refresh").
	every time.Duration
	// expected returns the newest period that should be stored by `now`.
	expected func(now time.Time) time.Time
	// nextCheck returns when to look for figures newer than dataAsOf.
	nextCheck func(dataAsOf time.Time) time.Time
	// fallbackAsOf is the period of a reviewed source that stores no dated rows.
	fallbackAsOf string
}

func monthEnd(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC)
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// monthlyExpected: a month's tables are normally out by the 25th of the next
// month, so before the 25th the month before last is the newest expected.
func monthlyExpected(now time.Time) time.Time {
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	if now.Day() >= 25 {
		return monthEnd(first.AddDate(0, -1, 0))
	}
	return monthEnd(first.AddDate(0, -2, 0))
}

// monthlyNext: figures for the month after dataAsOf, from the 25th after it.
func monthlyNext(dataAsOf time.Time) time.Time {
	next := monthEnd(time.Date(dataAsOf.Year(), dataAsOf.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, 1, 0))
	return time.Date(next.Year(), next.Month()+1, 25, 0, 0, 0, 0, time.UTC)
}

// annualNext: the next year's figures, `lagMonths` after that year ends.
func annualNext(lagMonths int) func(time.Time) time.Time {
	return func(dataAsOf time.Time) time.Time {
		return dateOnly(dataAsOf).AddDate(1, lagMonths, 0)
	}
}

// energySchedules covers every source in EnergySourceCatalog and
// EnergyPeerCatalog (a test keeps them in step).
var energySchedules = map[string]energySchedule{
	EnergySrcGridDaily: {automatic: true, every: 6 * time.Hour,
		// Yesterday's report is out by the morning; allow two days' slack.
		expected:  func(now time.Time) time.Time { return dateOnly(now).AddDate(0, 0, -3) },
		nextCheck: func(d time.Time) time.Time { return dateOnly(d).AddDate(0, 0, 2) }},
	EnergySrcCEACapacity: {automatic: true, every: 6 * time.Hour, expected: monthlyExpected, nextCheck: monthlyNext},
	EnergySrcMNRE:        {expected: monthlyExpected, nextCheck: monthlyNext},
	// PFC's performance report for a year ending 31 March comes out the next year.
	EnergySrcPFC:         {nextCheck: annualNext(12)},
	EnergySrcRating:      {nextCheck: annualNext(12), fallbackAsOf: "2025-03-31"},
	EnergySrcSupplyHours: {nextCheck: annualNext(12)},
	EnergySrcPerCapita:   {nextCheck: annualNext(12)},
	// Parliament answers update the rooftop count each session (about every four months).
	EnergySrcRooftop: {nextCheck: func(d time.Time) time.Time { return dateOnly(d).AddDate(0, 4, 0) }},
}

// EnergySourceHealth is one row of the staff "Data sources" screen.
type EnergySourceHealth struct {
	Key           string     `json:"key"`
	Name          string     `json:"name"`
	Publisher     string     `json:"publisher"`
	URL           string     `json:"url"`
	Cadence       string     `json:"cadence"`
	Automatic     bool       `json:"automatic"`
	Status        string     `json:"status"`
	DataAsOf      *time.Time `json:"dataAsOf,omitempty"`
	ExpectedAsOf  *time.Time `json:"expectedAsOf,omitempty"`
	NextCheck     *time.Time `json:"nextCheck,omitempty"`
	NextRefreshAt *time.Time `json:"nextRefreshAt,omitempty"`
	LastAttemptAt *time.Time `json:"lastAttemptAt,omitempty"`
	LastSuccessAt *time.Time `json:"lastSuccessAt,omitempty"`
	LastChangedAt *time.Time `json:"lastChangedAt,omitempty"`
	Values        int        `json:"values"`
	ErrorKind     string     `json:"errorKind,omitempty"`
	ErrorDetail   string     `json:"errorDetail,omitempty"`
}

// EnergySourceHealthReport is the /energy-portal/sources payload.
type EnergySourceHealthReport struct {
	CheckedAt  time.Time            `json:"checkedAt"`
	CanRefresh bool                 `json:"canRefresh"`
	Sources    []EnergySourceHealth `json:"sources"`
}

// IsAutomaticEnergySource reports whether a source is refreshed by the
// built-in feed (and so can be refreshed on demand).
func IsAutomaticEnergySource(key string) bool {
	return energySchedules[key].automatic
}

// ClassifyEnergySyncError turns a stored refresh error into a plain-words kind.
func ClassifyEnergySyncError(raw string) string {
	e := strings.ToLower(raw)
	switch {
	case e == "":
		return ""
	case strings.Contains(e, "deadline exceeded") || strings.Contains(e, "timeout") || strings.Contains(e, "timed out"):
		return EnergyErrTimeout
	case strings.Contains(e, "no such host") || strings.Contains(e, "connection refused") || strings.Contains(e, "connection reset") ||
		strings.Contains(e, "network is unreachable") || strings.Contains(e, "tls:") || strings.Contains(e, "eof"):
		return EnergyErrUnreachable
	case strings.Contains(e, "not a pdf"):
		return EnergyErrNotReport
	case strings.Contains(e, "404") || strings.Contains(e, "no cea capacity table found"):
		return EnergyErrNotPublished
	case strings.Contains(e, " 50") || strings.Contains(e, "bad gateway") || strings.Contains(e, "service unavailable"):
		return EnergyErrSiteError
	case strings.Contains(e, "missing") || strings.Contains(e, "parse") || strings.Contains(e, "column") || strings.Contains(e, "row") ||
		strings.Contains(e, "implausible") || strings.Contains(e, "not found in"):
		return EnergyErrLayout
	}
	return EnergyErrOther
}

// assessEnergySource fills the status and the dates derived from the schedule.
func assessEnergySource(h *EnergySourceHealth, lastError string, now time.Time) {
	sc, known := energySchedules[h.Key]
	h.Automatic = sc.automatic
	if h.DataAsOf == nil && sc.fallbackAsOf != "" {
		if t, err := time.Parse("2006-01-02", sc.fallbackAsOf); err == nil {
			h.DataAsOf = &t
		}
	}
	if sc.expected != nil {
		e := sc.expected(now)
		h.ExpectedAsOf = &e
	}
	if h.DataAsOf != nil && sc.nextCheck != nil {
		n := sc.nextCheck(*h.DataAsOf)
		h.NextCheck = &n
	}
	if sc.automatic && sc.every > 0 && h.LastAttemptAt != nil {
		n := h.LastAttemptAt.Add(sc.every)
		h.NextRefreshAt = &n
	}
	if sc.automatic && lastError != "" {
		h.ErrorKind = ClassifyEnergySyncError(lastError)
		h.ErrorDetail = lastError
	}

	today := dateOnly(now)
	behind := h.DataAsOf != nil && h.ExpectedAsOf != nil && dateOnly(*h.DataAsOf).Before(*h.ExpectedAsOf)
	due := h.NextCheck != nil && !today.Before(*h.NextCheck)
	switch {
	case sc.automatic && lastError != "":
		h.Status = EnergyHealthFailing
	case h.DataAsOf == nil && (h.Values == 0 || !known):
		h.Status = EnergyHealthNoData
	case sc.automatic && behind:
		h.Status = EnergyHealthLate
	case !sc.automatic && (behind || due):
		h.Status = EnergyHealthDue
	default:
		h.Status = EnergyHealthOK
	}
}

// SourceHealth reports every energy source's freshness at `now`.
func (s *EnergyStore) SourceHealth(ctx context.Context, now time.Time) ([]EnergySourceHealth, error) {
	rows, err := s.pool.Query(ctx, `SELECT src.key, src.name, src.publisher, src.url, src.cadence, src.data_as_of,
			src.last_attempt_at, src.last_success_at, src.last_error,
			(SELECT count(*) FROM energy_series es WHERE es.source_key = src.key),
			(SELECT max(es.updated_at) FROM energy_series es WHERE es.source_key = src.key)
		FROM energy_sources src`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []EnergySourceHealth{}
	for rows.Next() {
		var h EnergySourceHealth
		var lastErr string
		if err := rows.Scan(&h.Key, &h.Name, &h.Publisher, &h.URL, &h.Cadence, &h.DataAsOf,
			&h.LastAttemptAt, &h.LastSuccessAt, &lastErr, &h.Values, &h.LastChangedAt); err != nil {
			return nil, err
		}
		assessEnergySource(&h, lastErr, now)
		out = append(out, h)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sortEnergyHealth(out)
	return out, nil
}

// sortEnergyHealth puts what needs attention first, then automatic feeds,
// then by name.
func sortEnergyHealth(rows []EnergySourceHealth) {
	rank := map[string]int{EnergyHealthFailing: 0, EnergyHealthLate: 1, EnergyHealthNoData: 2, EnergyHealthDue: 3, EnergyHealthOK: 4}
	less := func(a, b EnergySourceHealth) bool {
		if rank[a.Status] != rank[b.Status] {
			return rank[a.Status] < rank[b.Status]
		}
		if a.Automatic != b.Automatic {
			return a.Automatic
		}
		return a.Name < b.Name
	}
	for i := 1; i < len(rows); i++ {
		for j := i; j > 0 && less(rows[j], rows[j-1]); j-- {
			rows[j], rows[j-1] = rows[j-1], rows[j]
		}
	}
}
