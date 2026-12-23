package store

import (
	"context"
	"regexp"
	"strings"
	"time"
)

// maxPagesPerDay caps how many different pages one day can hold, so invented
// addresses cannot fill the table. Views beyond it count for the section only.
const maxPagesPerDay = 5000

// pageMonthsKept is how long the daily page totals are kept: two full years, to
// compare a month with the same month a year before.
const pageMonthsKept = 25

// publicSections are the first path segments whose pages are counted.
var publicSections = segments(`about announcements assemblies benefits budget contributions dams departments
	design-system disclaimer districts energy exams explore feedback government heritage hospitals industries
	issues jobs login makkal-arangam my-area my-ward natural-resources notifications open-data police privacy
	profile report roads tamil-nadu terms visit water-resources welcome workforce`)

// sectionOnly are public sections where the exact page is not recorded, because
// it is personal to the visitor or says nothing useful.
var sectionOnly = segments(`contributions login notifications profile`)

// uncountedSections are staff areas, embeds on other sites and old addresses
// that only redirect. A test keeps both lists in step with the routes nginx
// knows, so a new section has to be put in one of them.
var uncountedSections = segments(`accountability admin admin-login ais-officers analytics budget-admin cadre
	crime-insights delivery demands department department-portal eligibility embed energy-portal enforcement
	finance-portal financials financials-report fiscal-health generation gov health-admin health-portal home
	hospital-admin inbox insights jurisdiction local map mineral-assets ministers mla monsoon officers
	organisation overview people police-desk police-portal portal progress promises quarterly queue rep
	revisions schemes sectors sources spending state-position substations trends water-assets
	workforce-strength works`)

func segments(list string) map[string]bool {
	m := map[string]bool{}
	for _, s := range strings.Fields(list) {
		m[s] = true
	}
	return m
}

var pagePath = regexp.MustCompile(`^(/[a-z0-9][a-z0-9_-]{0,100}){1,5}$`)

// CountedPage returns the page a path is counted under, or "" when it is not
// counted. Anything after ? or # (searches, filters) is dropped, never stored.
func CountedPage(path string) string {
	if i := strings.IndexAny(path, "?#"); i >= 0 {
		path = path[:i]
	}
	path = strings.TrimRight(strings.ToLower(path), "/")
	if path == "" {
		return "/"
	}
	if path[0] != '/' {
		return ""
	}
	section, _, deeper := strings.Cut(path[1:], "/")
	if !publicSections[section] {
		return ""
	}
	if deeper && (sectionOnly[section] || !pagePath.MatchString(path)) {
		return "/" + section
	}
	return path
}

// PageView is one view of a public page.
type PageView struct {
	Path  string `json:"path"`
	Tamil bool   `json:"tamil"`
	Entry bool   `json:"entry"` // first page of a visit
}

func (s *VisitStore) ensurePageSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		-- Views of each public page per day. Totals only: no row says who looked.
		CREATE TABLE IF NOT EXISTS page_daily (
			day      DATE   NOT NULL,
			path     TEXT   NOT NULL,
			views    BIGINT NOT NULL DEFAULT 0,
			visitors BIGINT NOT NULL DEFAULT 0,
			entries  BIGINT NOT NULL DEFAULT 0,
			tamil    BIGINT NOT NULL DEFAULT 0,
			PRIMARY KEY (day, path)
		);
		-- Visits per day by where they came from and by kind of device.
		CREATE TABLE IF NOT EXISTS visit_facts (
			day    DATE   NOT NULL,
			fact   TEXT   NOT NULL,
			value  TEXT   NOT NULL,
			visits BIGINT NOT NULL DEFAULT 0,
			PRIMARY KEY (day, fact, value)
		);
		-- Browsers on their first visit of the week / of the month: real weekly
		-- and monthly uniques, worked out by the browser itself.
		ALTER TABLE visit_daily ADD COLUMN IF NOT EXISTS week_first  BIGINT NOT NULL DEFAULT 0;
		ALTER TABLE visit_daily ADD COLUMN IF NOT EXISTS month_first BIGINT NOT NULL DEFAULT 0;`)
	return err
}

// RecordPage counts one page view. The digest that keeps a visitor from counting
// twice for a page includes the page, so the digests of two pages cannot be
// matched to each other: nobody's path through the site can be put together.
func (s *VisitStore) RecordPage(ctx context.Context, ip, userAgent string, v PageView) error {
	path := CountedPage(v.Path)
	if path == "" {
		return nil
	}
	day, digest, err := s.Digest(ctx, ip, userAgent, "page", path)
	if err != nil {
		return err
	}
	tag, err := s.pool.Exec(ctx,
		`INSERT INTO visit_seen (day, visitor_hash) VALUES ($1, $2) ON CONFLICT DO NOTHING`, day, digest)
	if err != nil {
		return err
	}
	section := path
	if i := strings.IndexByte(path[1:], '/'); i > 0 {
		section = path[:i+1]
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO page_daily (day, path, views, visitors, entries, tamil)
		SELECT $1::date,
		       CASE WHEN EXISTS (SELECT 1 FROM page_daily WHERE day = $1::date AND path = $2)
		              OR (SELECT count(*) FROM page_daily WHERE day = $1::date) < $7
		            THEN $2 ELSE $3 END,
		       1, $4::bigint, $5::bigint, $6::bigint
		ON CONFLICT (day, path) DO UPDATE SET
			views    = page_daily.views + 1,
			visitors = page_daily.visitors + EXCLUDED.visitors,
			entries  = page_daily.entries + EXCLUDED.entries,
			tamil    = page_daily.tamil + EXCLUDED.tamil`,
		day, path, section, tag.RowsAffected(), one(v.Entry), one(v.Tamil), maxPagesPerDay)
	return err
}

func one(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// NamedCount is a label with its number of visits.
type NamedCount struct {
	Name   string `json:"name"`
	Visits int64  `json:"visits"`
}

// PageCount is one page, or one section, over a period. Visitors are daily
// visitors added up: someone who looks on two days counts twice.
type PageCount struct {
	Path     string `json:"path"`
	Views    int64  `json:"views"`
	Visitors int64  `json:"visitors"`
	Entries  int64  `json:"entries"`
	Tamil    int64  `json:"tamil"`
}

// PageDay is one day of page views and visitors. SignedIn is how many of the
// visitors were signed in; nil for days before that was counted.
type PageDay struct {
	Day      string `json:"day"`
	Views    int64  `json:"views"`
	Visitors int64  `json:"visitors"`
	SignedIn *int64 `json:"signedIn,omitempty"`
}

// PageReport is what visitors looked at over a period, for staff.
type PageReport struct {
	Days        int          `json:"days"`
	Since       string       `json:"since"` // first day with page views; "" when none
	Views       int64        `json:"views"`
	Tamil       int64        `json:"tamil"`
	WeekUnique  int64        `json:"weekUnique"`  // this week so far
	MonthUnique int64        `json:"monthUnique"` // this month so far
	Daily       []PageDay    `json:"daily"`
	Sections    []PageCount  `json:"sections"`
	Pages       []PageCount  `json:"pages"` // the 500 most viewed
	Sources     []NamedCount `json:"sources"`
	Devices     []NamedCount `json:"devices"`
}

// Pages reports the last n days, today included.
func (s *VisitStore) Pages(ctx context.Context, n int) (*PageReport, error) {
	now := time.Now().In(visitZone)
	today, from := now.Format(time.DateOnly), now.AddDate(0, 0, 1-n).Format(time.DateOnly)
	out := &PageReport{Days: n, Daily: []PageDay{}}
	err := s.pool.QueryRow(ctx, `
		SELECT COALESCE((SELECT to_char(min(day), 'YYYY-MM-DD') FROM page_daily), ''),
		       COALESCE((SELECT SUM(views) FROM page_daily WHERE day >= $1::date), 0)::bigint,
		       COALESCE((SELECT SUM(tamil) FROM page_daily WHERE day >= $1::date), 0)::bigint,
		       COALESCE((SELECT SUM(week_first)  FROM visit_daily WHERE day >= date_trunc('week',  $2::date)), 0)::bigint,
		       COALESCE((SELECT SUM(month_first) FROM visit_daily WHERE day >= date_trunc('month', $2::date)), 0)::bigint`,
		from, today).Scan(&out.Since, &out.Views, &out.Tamil, &out.WeekUnique, &out.MonthUnique)
	if err != nil {
		return nil, err
	}

	rows, err := s.pool.Query(ctx, `
		SELECT to_char(p.day, 'YYYY-MM-DD'), SUM(p.views)::bigint, COALESCE(max(v.uniques), 0)::bigint,
		       CASE WHEN p.day >= $2::date THEN COALESCE(max(v.signed_in), 0)::bigint END
		FROM page_daily p LEFT JOIN visit_daily v ON v.day = p.day
		WHERE p.day >= $1::date GROUP BY p.day ORDER BY p.day`, from, signedInSince)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var d PageDay
		if err := rows.Scan(&d.Day, &d.Views, &d.Visitors, &d.SignedIn); err != nil {
			return nil, err
		}
		out.Daily = append(out.Daily, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if out.Sections, err = s.pageCounts(ctx, `'/' || split_part(path, '/', 2)`, from, 100); err != nil {
		return nil, err
	}
	if out.Pages, err = s.pageCounts(ctx, `path`, from, 500); err != nil {
		return nil, err
	}
	if out.Sources, err = s.facts(ctx, "source", from); err != nil {
		return nil, err
	}
	out.Devices, err = s.facts(ctx, "device", from)
	return out, err
}

func (s *VisitStore) pageCounts(ctx context.Context, group, from string, limit int) ([]PageCount, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+group+` AS p, SUM(views)::bigint, SUM(visitors)::bigint, SUM(entries)::bigint, SUM(tamil)::bigint
		FROM page_daily WHERE day >= $1::date GROUP BY 1 ORDER BY 2 DESC, 1 LIMIT $2`, from, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PageCount{}
	for rows.Next() {
		var p PageCount
		if err := rows.Scan(&p.Path, &p.Views, &p.Visitors, &p.Entries, &p.Tamil); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *VisitStore) facts(ctx context.Context, fact, from string) ([]NamedCount, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT value, SUM(visits)::bigint FROM visit_facts
		WHERE fact = $1 AND day >= $2::date GROUP BY 1 ORDER BY 2 DESC, 1`, fact, from)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []NamedCount{}
	for rows.Next() {
		var c NamedCount
		if err := rows.Scan(&c.Name, &c.Visits); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
