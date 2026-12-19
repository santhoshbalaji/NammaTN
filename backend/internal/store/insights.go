package store

import (
	"context"
	"fmt"
)

// ---- Types ---------------------------------------------------------------

// LabelCount is a generic (label, count) pair used across the insights queries.
type LabelCount struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

// MonthCount is a (YYYY-MM, count) pair for the monthly trend series.
type MonthCount struct {
	Month string `json:"month"`
	Count int    `json:"count"`
}

// CrimeCorruption holds aggregate corruption/bribery metrics.
type CrimeCorruption struct {
	Total         int          `json:"total"`
	TotalDemanded int64        `json:"totalDemanded"`
	TotalPaid     int64        `json:"totalPaid"`
	ByDepartment  []LabelCount `json:"byDepartment"`
	ByMethod      []LabelCount `json:"byMethod"`
}

// CrimeInsights is the full analytics payload for the admin Crime & Safety dashboard.
// Every field is an aggregate (COUNT/SUM) — no individual report is ever returned.
type CrimeInsights struct {
	TotalReports   int             `json:"totalReports"`
	ResolutionRate float64         `json:"resolutionRate"` // % resolved across the 4 categories
	Categories     []LabelCount    `json:"categories"`     // one entry per category slug
	Trend          []MonthCount    `json:"trend"`          // last 12 months, all 4 categories
	Hotspots       []LabelCount    `json:"hotspots"`       // top ~8 districts by count
	TopStations    []LabelCount    `json:"topStations"`    // top ~8 police stations by linked report count
	CrimeTypes     []LabelCount    `json:"crimeTypes"`     // crime-reporting → attributes->>'crimeType'
	IncidentTypes  []LabelCount    `json:"incidentTypes"`  // women-safety   → 'incidentType'
	HazardTypes    []LabelCount    `json:"hazardTypes"`    // public-safety  → 'hazardType'
	Corruption     CrimeCorruption `json:"corruption"`
}

// categoryLabels maps each slug to its human-readable label (fixed order for the UI).
var categoryLabels = []struct {
	slug  string
	label string
}{
	{"corruption-bribery", "Corruption & bribery"},
	{"crime-reporting", "Crime reports"},
	{"women-safety", "Women & child safety"},
	{"public-safety-hazards", "Public-safety hazards"},
}

// ---- Helper --------------------------------------------------------------

// queryLabelCounts runs a SELECT label, COUNT(*) ... GROUP BY 1 query and
// returns []LabelCount (never nil). The caller provides the full SQL and args.
func (s *IssueStore) queryLabelCounts(ctx context.Context, sql string, args ...any) ([]LabelCount, error) {
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return []LabelCount{}, err
	}
	defer rows.Close()
	out := []LabelCount{}
	for rows.Next() {
		var lc LabelCount
		if err := rows.Scan(&lc.Label, &lc.Count); err != nil {
			return []LabelCount{}, err
		}
		out = append(out, lc)
	}
	return out, rows.Err()
}

// ---- CrimeInsights -------------------------------------------------------

// CrimeInsights returns aggregate-only analytics for the four confidential
// issue categories. districtID = 0 means state-wide (no district filter).
//
// PRIVACY: every query uses COUNT/SUM + GROUP BY. No individual report id,
// title, description, reporter, photo, or location is ever selected or returned.
func (s *IssueStore) CrimeInsights(ctx context.Context, districtID int) (*CrimeInsights, error) {
	// Reusable base conditions.
	// $1 = districtID (0 → skip district filter)
	// The slug IN list is inlined as a literal — it is controlled code, not user input.
	const baseWhere = `
		FROM issues i
		JOIN issue_categories c ON c.id = i.category_id
		WHERE c.slug IN ('corruption-bribery','crime-reporting','women-safety','public-safety-hazards')
		  AND ($1 = 0 OR i.district_id = $1)`

	out := &CrimeInsights{
		Categories:    []LabelCount{},
		Trend:         []MonthCount{},
		Hotspots:      []LabelCount{},
		CrimeTypes:    []LabelCount{},
		IncidentTypes: []LabelCount{},
		HazardTypes:   []LabelCount{},
	}

	// ── TotalReports + ResolutionRate ────────────────────────────────────────
	var total int
	var resolutionRate float64
	err := s.pool.QueryRow(ctx, `
		SELECT
			COUNT(*),
			COALESCE(
				100.0 * COUNT(*) FILTER (WHERE i.fix_status = 'verified') /
				NULLIF(COUNT(*), 0),
				0
			)
		`+baseWhere, districtID).Scan(&total, &resolutionRate)
	if err != nil {
		return nil, err
	}
	out.TotalReports = total
	out.ResolutionRate = resolutionRate

	// ── Categories (fixed order) ─────────────────────────────────────────────
	// Query slug → count, then map to labels in the canonical order.
	slugCounts := map[string]int{}
	rows, err := s.pool.Query(ctx, `
		SELECT c.slug, COUNT(*)
		`+baseWhere+`
		GROUP BY c.slug`, districtID)
	if err != nil {
		return nil, err
	}
	func() {
		defer rows.Close()
		for rows.Next() {
			var slug string
			var cnt int
			_ = rows.Scan(&slug, &cnt)
			slugCounts[slug] = cnt
		}
	}()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, cl := range categoryLabels {
		out.Categories = append(out.Categories, LabelCount{
			Label: cl.label,
			Count: slugCounts[cl.slug],
		})
	}

	// ── Trend (last 12 months) ────────────────────────────────────────────────
	trendRows, err := s.pool.Query(ctx, `
		SELECT to_char(date_trunc('month', i.created_at), 'YYYY-MM') AS month, COUNT(*)
		`+baseWhere+`
		  AND i.created_at >= now() - interval '12 months'
		GROUP BY 1
		ORDER BY 1`, districtID)
	if err != nil {
		return nil, err
	}
	func() {
		defer trendRows.Close()
		for trendRows.Next() {
			var mc MonthCount
			if err2 := trendRows.Scan(&mc.Month, &mc.Count); err2 == nil {
				out.Trend = append(out.Trend, mc)
			}
		}
	}()
	if err := trendRows.Err(); err != nil {
		return nil, err
	}

	// ── Hotspots (top 8 districts by count) ──────────────────────────────────
	hotspots, err := s.queryLabelCounts(ctx, `
		SELECT d.name AS label, COUNT(*) AS count
		FROM issues i
		JOIN issue_categories c ON c.id = i.category_id
		JOIN districts d ON d.id = i.district_id
		WHERE c.slug IN ('corruption-bribery','crime-reporting','women-safety','public-safety-hazards')
		  AND d.name IS NOT NULL
		  AND ($1 = 0 OR i.district_id = $1)
		GROUP BY d.name
		ORDER BY count DESC
		LIMIT 8`, districtID)
	if err != nil {
		return nil, err
	}
	out.Hotspots = hotspots

	// ── Top police stations (crime/safety reports routed to or about a station) ──
	topStations, err := s.queryLabelCounts(ctx, `
		SELECT ps.name AS label, COUNT(*) AS count
		FROM issues i
		JOIN issue_categories c ON c.id = i.category_id
		JOIN police_stations ps ON ps.id = i.police_station_id
		WHERE c.slug IN ('crime-reporting','women-safety')
		  AND i.police_station_id IS NOT NULL
		  AND ($1 = 0 OR i.district_id = $1)
		GROUP BY ps.name
		ORDER BY count DESC
		LIMIT 8`, districtID)
	if err != nil {
		return nil, err
	}
	out.TopStations = topStations

	// ── CrimeTypes (crime-reporting → attributes->>'crimeType') ─────────────
	crimeTypes, err := s.queryLabelCounts(ctx, `
		SELECT COALESCE(i.attributes->>'crimeType', '') AS label, COUNT(*) AS count
		FROM issues i
		JOIN issue_categories c ON c.id = i.category_id
		WHERE c.slug = 'crime-reporting'
		  AND i.attributes->>'crimeType' IS NOT NULL
		  AND ($1 = 0 OR i.district_id = $1)
		GROUP BY 1
		ORDER BY count DESC`, districtID)
	if err != nil {
		return nil, err
	}
	out.CrimeTypes = crimeTypes

	// ── IncidentTypes (women-safety → 'incidentType') ────────────────────────
	incidentTypes, err := s.queryLabelCounts(ctx, `
		SELECT COALESCE(i.attributes->>'incidentType', '') AS label, COUNT(*) AS count
		FROM issues i
		JOIN issue_categories c ON c.id = i.category_id
		WHERE c.slug = 'women-safety'
		  AND i.attributes->>'incidentType' IS NOT NULL
		  AND ($1 = 0 OR i.district_id = $1)
		GROUP BY 1
		ORDER BY count DESC`, districtID)
	if err != nil {
		return nil, err
	}
	out.IncidentTypes = incidentTypes

	// ── HazardTypes (public-safety-hazards → 'hazardType') ───────────────────
	hazardTypes, err := s.queryLabelCounts(ctx, `
		SELECT COALESCE(i.attributes->>'hazardType', '') AS label, COUNT(*) AS count
		FROM issues i
		JOIN issue_categories c ON c.id = i.category_id
		WHERE c.slug = 'public-safety-hazards'
		  AND i.attributes->>'hazardType' IS NOT NULL
		  AND ($1 = 0 OR i.district_id = $1)
		GROUP BY 1
		ORDER BY count DESC`, districtID)
	if err != nil {
		return nil, err
	}
	out.HazardTypes = hazardTypes

	// ── Corruption sub-aggregate ─────────────────────────────────────────────
	// Total, TotalDemanded, TotalPaid — cast bribe columns to bigint via round.
	var corrTotal int
	var corrDemanded, corrPaid int64
	_ = s.pool.QueryRow(ctx, `
		SELECT
			COUNT(*),
			COALESCE(SUM(i.bribe_amount_demanded), 0)::bigint,
			COALESCE(SUM(i.bribe_amount_paid), 0)::bigint
		FROM issues i
		JOIN issue_categories c ON c.id = i.category_id
		WHERE c.slug = 'corruption-bribery'
		  AND ($1 = 0 OR i.district_id = $1)`, districtID).
		Scan(&corrTotal, &corrDemanded, &corrPaid)
	out.Corruption.Total = corrTotal
	out.Corruption.TotalDemanded = corrDemanded
	out.Corruption.TotalPaid = corrPaid

	// ByDepartment — group by department_slug (top 6)
	byDept, err := s.queryLabelCounts(ctx, `
		SELECT COALESCE(i.department_slug, 'unknown') AS label, COUNT(*) AS count
		FROM issues i
		JOIN issue_categories c ON c.id = i.category_id
		WHERE c.slug = 'corruption-bribery'
		  AND i.department_slug IS NOT NULL
		  AND ($1 = 0 OR i.district_id = $1)
		GROUP BY 1
		ORDER BY count DESC
		LIMIT 6`, districtID)
	if err != nil {
		return nil, err
	}
	out.Corruption.ByDepartment = byDept

	// ByMethod — group by bribe_payment_method column (top 5)
	byMethod, err := s.queryLabelCounts(ctx, `
		SELECT COALESCE(NULLIF(i.bribe_payment_method, ''), 'unspecified') AS label, COUNT(*) AS count
		FROM issues i
		JOIN issue_categories c ON c.id = i.category_id
		WHERE c.slug = 'corruption-bribery'
		  AND ($1 = 0 OR i.district_id = $1)
		GROUP BY 1
		ORDER BY count DESC
		LIMIT 5`, districtID)
	if err != nil {
		return nil, err
	}
	out.Corruption.ByMethod = byMethod

	return out, nil
}

// ---- ConfidentialStats -----------------------------------------------------

// ConfidentialStats is a compact summary for the home dashboard (staff-only):
// the total number of issues, how many are confidential, and a per-category
// breakdown of the confidential ones. Aggregate counts only — no individual report.
type ConfidentialStats struct {
	TotalIssues  int          `json:"totalIssues"`  // all issues, public + confidential
	Confidential int          `json:"confidential"` // issues in confidential categories
	ByCategory   []LabelCount `json:"byCategory"`   // confidential issues grouped by category
}

// ConfidentialStats returns the home-dashboard confidential summary. "Confidential"
// is defined by the category's confidential flag (corruption, crime, women-safety).
func (s *IssueStore) ConfidentialStats(ctx context.Context) (*ConfidentialStats, error) {
	out := &ConfidentialStats{ByCategory: []LabelCount{}}
	if err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM issues`).Scan(&out.TotalIssues); err != nil {
		return nil, err
	}
	if err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM issues i
		JOIN issue_categories c ON c.id = i.category_id
		WHERE c.confidential`).Scan(&out.Confidential); err != nil {
		return nil, err
	}
	byCat, err := s.queryLabelCounts(ctx, `
		SELECT c.name AS label, COUNT(*) AS count
		FROM issues i
		JOIN issue_categories c ON c.id = i.category_id
		WHERE c.confidential
		GROUP BY c.name
		ORDER BY count DESC, c.name`)
	if err != nil {
		return nil, err
	}
	out.ByCategory = byCat
	return out, nil
}

// ---- PoliceInsights (Phase 4) -----------------------------------------------

// PoliceBreakdownRow is one bucket (wing or district) in a police-insights
// breakdown: how many issues were routed there and how many are resolved.
type PoliceBreakdownRow struct {
	Slug         string  `json:"slug,omitempty"` // district_id or wing_slug
	Name         string  `json:"name"`
	Total        int     `json:"total"`
	Resolved     int     `json:"resolved"`
	ResolvedRate float64 `json:"resolvedRate"` // 0–100 rounded to 1 dp
}

// PoliceInsights is the scoped operational-metrics payload for a police
// officer's work-desk (Phase 4). All queries are scoped through
// IssueStore.policeScopeExpr so women-safety routing is honoured automatically.
type PoliceInsights struct {
	Total    int `json:"total"`
	ByStatus struct {
		New          int `json:"new"`
		Acknowledged int `json:"acknowledged"`
		InProgress   int `json:"inProgress"`
		ActionTaken  int `json:"actionTaken"`
		Resolved     int `json:"resolved"`
	} `json:"byStatus"`
	Open               int                  `json:"open"`
	ResolvedRate       float64              `json:"resolvedRate"`       // 0–100
	AvgResponseMinutes *float64             `json:"avgResponseMinutes"` // null when no data
	AvgResolutionHours *float64             `json:"avgResolutionHours"` // null when no data
	ByCategory         []CategoryCount      `json:"byCategory"`
	BySeverity         map[string]int       `json:"bySeverity"`
	ByWing             []PoliceBreakdownRow `json:"byWing"`
	ByDistrict         []PoliceBreakdownRow `json:"byDistrict"`
}

// PoliceInsights returns the operational metrics for a set of police
// assignments. Returns a zero-value PoliceInsights (not an error) when there
// are no resolvable active assignments.
func (s *IssueStore) PoliceInsights(ctx context.Context, assignments []PoliceAssignment) (*PoliceInsights, error) {
	out := &PoliceInsights{
		ByCategory: []CategoryCount{},
		BySeverity: map[string]int{},
		ByWing:     []PoliceBreakdownRow{},
		ByDistrict: []PoliceBreakdownRow{},
	}

	scopeExpr, args := s.policeScopeExpr(ctx, assignments, nil)
	if scopeExpr == "" {
		return out, nil
	}

	// ── Totals + status counts ────────────────────────────────────────────────
	var statNew, statAck, statInProgress, statAction, statResolved int
	if err := s.pool.QueryRow(ctx, fmt.Sprintf(`
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE i.police_status = ''),
			COUNT(*) FILTER (WHERE i.police_status = 'acknowledged'),
			COUNT(*) FILTER (WHERE i.police_status = 'in_progress'),
			COUNT(*) FILTER (WHERE i.police_status = 'action_taken'),
			COUNT(*) FILTER (WHERE i.police_status = 'resolved')
		FROM issues i WHERE %s`, scopeExpr), args...).Scan(
		&out.Total, &statNew, &statAck, &statInProgress, &statAction, &statResolved); err != nil {
		return nil, err
	}
	out.ByStatus.New = statNew
	out.ByStatus.Acknowledged = statAck
	out.ByStatus.InProgress = statInProgress
	out.ByStatus.ActionTaken = statAction
	out.ByStatus.Resolved = statResolved
	out.Open = out.Total - statResolved
	if out.Total > 0 {
		out.ResolvedRate = roundRate(float64(statResolved) / float64(out.Total) * 100)
	}

	// ── Average response time (created_at → police_acknowledged_at, minutes) ─
	var avgResp *float64
	if err := s.pool.QueryRow(ctx, fmt.Sprintf(`
		SELECT AVG(EXTRACT(EPOCH FROM (i.police_acknowledged_at - i.created_at)) / 60)
		FROM issues i
		WHERE %s AND i.police_acknowledged_at IS NOT NULL`, scopeExpr), args...).Scan(&avgResp); err != nil {
		return nil, err
	}
	out.AvgResponseMinutes = avgResp

	// ── Average resolution time (created_at → police_resolved_at, hours) ──────
	var avgRes *float64
	if err := s.pool.QueryRow(ctx, fmt.Sprintf(`
		SELECT AVG(EXTRACT(EPOCH FROM (i.police_resolved_at - i.created_at)) / 3600)
		FROM issues i
		WHERE %s AND i.police_resolved_at IS NOT NULL`, scopeExpr), args...).Scan(&avgRes); err != nil {
		return nil, err
	}
	out.AvgResolutionHours = avgRes

	// ── By category ──────────────────────────────────────────────────────────
	catRows, err := s.pool.Query(ctx, fmt.Sprintf(`
		SELECT COALESCE(c.slug,''), COALESCE(c.name,'Uncategorised'), COALESCE(c.name_local,''), COALESCE(c.icon,''), COUNT(*)
		FROM issues i
		LEFT JOIN issue_categories c ON c.id = i.category_id
		WHERE %s
		GROUP BY c.slug, c.name, c.name_local, c.icon
		ORDER BY COUNT(*) DESC`, scopeExpr), args...)
	if err != nil {
		return nil, err
	}
	func() {
		defer catRows.Close()
		for catRows.Next() {
			var cc CategoryCount
			if scanErr := catRows.Scan(&cc.Slug, &cc.Name, &cc.NameLocal, &cc.Icon, &cc.Count); scanErr == nil {
				out.ByCategory = append(out.ByCategory, cc)
			}
		}
	}()
	if err := catRows.Err(); err != nil {
		return nil, err
	}

	// ── By severity ──────────────────────────────────────────────────────────
	sevRows, err := s.pool.Query(ctx, fmt.Sprintf(`
		SELECT i.severity, COUNT(*)
		FROM issues i
		WHERE %s
		GROUP BY i.severity`, scopeExpr), args...)
	if err != nil {
		return nil, err
	}
	func() {
		defer sevRows.Close()
		for sevRows.Next() {
			var sev string
			var cnt int
			if scanErr := sevRows.Scan(&sev, &cnt); scanErr == nil {
				out.BySeverity[sev] = cnt
			}
		}
	}()
	if err := sevRows.Err(); err != nil {
		return nil, err
	}

	// ── By wing ──────────────────────────────────────────────────────────────
	wingRows, err := s.pool.Query(ctx, fmt.Sprintf(`
		SELECT COALESCE(i.wing_slug,''), COALESCE(i.wing_slug,'') AS name,
			COUNT(*),
			COUNT(*) FILTER (WHERE i.police_status = 'resolved')
		FROM issues i
		WHERE %s AND i.wing_slug IS NOT NULL AND i.wing_slug <> ''
		GROUP BY i.wing_slug
		ORDER BY COUNT(*) DESC
		LIMIT 20`, scopeExpr), args...)
	if err != nil {
		return nil, err
	}
	func() {
		defer wingRows.Close()
		for wingRows.Next() {
			var row PoliceBreakdownRow
			if scanErr := wingRows.Scan(&row.Slug, &row.Name, &row.Total, &row.Resolved); scanErr == nil {
				row.ResolvedRate = roundRate(float64(row.Resolved) / float64(max1(row.Total)) * 100)
				out.ByWing = append(out.ByWing, row)
			}
		}
	}()
	if err := wingRows.Err(); err != nil {
		return nil, err
	}

	// ── By district ──────────────────────────────────────────────────────────
	distRows, err := s.pool.Query(ctx, fmt.Sprintf(`
		SELECT COALESCE(d.id::text,''), COALESCE(d.name,'Unknown'),
			COUNT(*),
			COUNT(*) FILTER (WHERE i.police_status = 'resolved')
		FROM issues i
		LEFT JOIN districts d ON d.id = i.district_id
		WHERE %s
		GROUP BY d.id, d.name
		ORDER BY COUNT(*) DESC
		LIMIT 38`, scopeExpr), args...)
	if err != nil {
		return nil, err
	}
	func() {
		defer distRows.Close()
		for distRows.Next() {
			var row PoliceBreakdownRow
			if scanErr := distRows.Scan(&row.Slug, &row.Name, &row.Total, &row.Resolved); scanErr == nil {
				row.ResolvedRate = roundRate(float64(row.Resolved) / float64(max1(row.Total)) * 100)
				out.ByDistrict = append(out.ByDistrict, row)
			}
		}
	}()
	if err := distRows.Err(); err != nil {
		return nil, err
	}

	return out, nil
}

// ---- PoliceResponsiveness (public scorecard, Phase 4) -----------------------

// PoliceResponsivenessDistrict is the per-district slice of the public
// responsiveness scorecard.
type PoliceResponsivenessDistrict struct {
	DistrictID         int      `json:"districtId"`
	DistrictName       string   `json:"districtName"`
	Total              int      `json:"total"`
	Resolved           int      `json:"resolved"`
	ResolvedRate       float64  `json:"resolvedRate"`
	AvgResponseMinutes *float64 `json:"avgResponseMinutes"`
}

// PoliceResponsiveness is the public "are the police responsive?" aggregate:
// statewide + per-district, scoped to issues that carry a police_station_id
// (i.e. were explicitly routed to a police station by the reporter or the system).
type PoliceResponsiveness struct {
	Total              int                            `json:"total"`
	Resolved           int                            `json:"resolved"`
	ResolvedRate       float64                        `json:"resolvedRate"`
	AvgResponseMinutes *float64                       `json:"avgResponseMinutes"`
	AvgResolutionHours *float64                       `json:"avgResolutionHours"`
	ByDistrict         []PoliceResponsivenessDistrict `json:"byDistrict"`
}

// PoliceResponsivenessStats returns the public-facing police responsiveness
// scorecard. Only issues that were explicitly routed to a police station
// (police_station_id IS NOT NULL) are counted — these are the issues where a
// police response is expected.
func (s *IssueStore) PoliceResponsivenessStats(ctx context.Context) (*PoliceResponsiveness, error) {
	out := &PoliceResponsiveness{
		ByDistrict: []PoliceResponsivenessDistrict{},
	}

	// ── State-wide totals ────────────────────────────────────────────────────
	var avgResp, avgRes *float64
	if err := s.pool.QueryRow(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE police_status = 'resolved'),
			AVG(EXTRACT(EPOCH FROM (police_acknowledged_at - created_at)) / 60)
				FILTER (WHERE police_acknowledged_at IS NOT NULL),
			AVG(EXTRACT(EPOCH FROM (police_resolved_at   - created_at)) / 3600)
				FILTER (WHERE police_resolved_at IS NOT NULL)
		FROM issues
		WHERE police_station_id IS NOT NULL AND is_public`).Scan(
		&out.Total, &out.Resolved, &avgResp, &avgRes); err != nil {
		return nil, err
	}
	out.AvgResponseMinutes = avgResp
	out.AvgResolutionHours = avgRes
	if out.Total > 0 {
		out.ResolvedRate = roundRate(float64(out.Resolved) / float64(out.Total) * 100)
	}

	// ── Per-district breakdown ────────────────────────────────────────────────
	rows, err := s.pool.Query(ctx, `
		SELECT
			COALESCE(d.id, 0),
			COALESCE(d.name, 'Unknown'),
			COUNT(*),
			COUNT(*) FILTER (WHERE i.police_status = 'resolved'),
			AVG(EXTRACT(EPOCH FROM (i.police_acknowledged_at - i.created_at)) / 60)
				FILTER (WHERE i.police_acknowledged_at IS NOT NULL)
		FROM issues i
		LEFT JOIN districts d ON d.id = i.district_id
		WHERE i.police_station_id IS NOT NULL AND i.is_public
		GROUP BY d.id, d.name
		ORDER BY COUNT(*) DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var row PoliceResponsivenessDistrict
		var ar *float64
		if err := rows.Scan(&row.DistrictID, &row.DistrictName, &row.Total, &row.Resolved, &ar); err != nil {
			return nil, err
		}
		row.AvgResponseMinutes = ar
		if row.Total > 0 {
			row.ResolvedRate = roundRate(float64(row.Resolved) / float64(row.Total) * 100)
		}
		out.ByDistrict = append(out.ByDistrict, row)
	}
	return out, rows.Err()
}

// ---- helpers ----------------------------------------------------------------

// roundRate rounds a 0-100 percentage to one decimal place.
func roundRate(r float64) float64 {
	return float64(int(r*10+0.5)) / 10
}

// max1 returns n when n >= 1, else 1 (avoids division by zero in rate math).
func max1(n int) int {
	if n < 1 {
		return 1
	}
	return n
}
