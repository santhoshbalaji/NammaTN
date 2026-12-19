package store

import (
	"context"
	"time"
)

// ---- Types ------------------------------------------------------------------

// OfficialInsights is the rich, department-scoped analytics payload for an
// official's insights dashboard. Every query is scoped through
// officialScopeSubquery (department + optional district, matching the official's
// active assignments) and is aggregate-only — no individual reporter, description,
// or bribe field is ever selected.
type OfficialInsights struct {
	Scope            OfficialInsightsScope  `json:"scope"`
	KPI              OfficialInsightsKPI    `json:"kpi"`
	Trend            []OfficialTrendPoint   `json:"trend"`
	CategorySeverity []CategorySeverityRow  `json:"categorySeverity"`
	Aging            []LabelCount           `json:"aging"`
	Pipeline         []LabelCount           `json:"pipeline"`
	ByDistrict       []DistrictBenchmarkRow `json:"byDistrict"`
	Satisfaction     OfficialSatisfaction   `json:"satisfaction"`
}

// OfficialInsightsScope describes whether the signed-in official's assignment(s)
// cover the whole state or a single district.
type OfficialInsightsScope struct {
	Statewide    bool   `json:"statewide"`
	DistrictName string `json:"districtName"`
}

// OfficialInsightsKPI is the top-line scorecard for the official's scope.
type OfficialInsightsKPI struct {
	Total                int     `json:"total"`
	Open                 int     `json:"open"`
	ResolvedRate         float64 `json:"resolvedRate"`
	MedianResolutionDays float64 `json:"medianResolutionDays"`
	P90ResolutionDays    float64 `json:"p90ResolutionDays"`
	AvgAckHours          float64 `json:"avgAckHours"`
	AvgRating            float64 `json:"avgRating"`
}

// OfficialTrendPoint is one month's opened/resolved counts in the 12-month trend.
type OfficialTrendPoint struct {
	Month    string `json:"month"`
	Opened   int    `json:"opened"`
	Resolved int    `json:"resolved"`
}

// CategorySeverityRow pivots one category's issues across the four severity tiers.
type CategorySeverityRow struct {
	Category string `json:"category"`
	Low      int    `json:"low"`
	Medium   int    `json:"medium"`
	High     int    `json:"high"`
	Critical int    `json:"critical"`
	Total    int    `json:"total"`
}

// DistrictBenchmarkRow is one district's operational metrics — for a
// district-scoped official this is a single-row slice (their own district only).
type DistrictBenchmarkRow struct {
	DistrictID           int     `json:"districtId"`
	Name                 string  `json:"name"`
	Total                int     `json:"total"`
	Open                 int     `json:"open"`
	Breached             int     `json:"breached"`
	ResolvedRate         float64 `json:"resolvedRate"`
	MedianResolutionDays float64 `json:"medianResolutionDays"`
}

// OfficialSatisfaction is the citizen-facing quality signal for the official's scope.
type OfficialSatisfaction struct {
	AvgRating              float64      `json:"avgRating"`
	RatingCount            int          `json:"ratingCount"`
	RatingHistogram        []LabelCount `json:"ratingHistogram"`
	ResolvedCount          int          `json:"resolvedCount"`
	CommunityConfirmedRate float64      `json:"communityConfirmedRate"`
	ContestedRate          float64      `json:"contestedRate"`
}

// pipelineStatuses is the canonical service_status track in display order.
var pipelineStatuses = []struct {
	status string
	label  string
}{
	{"received", "Received"},
	{"acknowledged", "Acknowledged"},
	{"in_progress", "In progress"},
	{"action_taken", "Action taken"},
	{"resolved", "Resolved"},
	{"rejected", "Rejected"},
}

// agingBuckets is the fixed backlog-age bucket order.
var agingBuckets = []string{"0-7", "7-30", "30-90", "90+"}

// OfficialInsights returns the rich analytics payload for a signed-in official's
// department/jurisdiction scope (see officialScopeSubquery). Delegates to
// portalInsights with the official scope fragment so /official/insights runs the
// byte-identical query it always has.
func (s *IssueStore) OfficialInsights(ctx context.Context, userID string) (*OfficialInsights, error) {
	return s.portalInsights(ctx, "i.id IN ("+officialScopeSubquery+")", []any{userID}, userID)
}

// PortalInsights is the generic, portalscope-gated equivalent of OfficialInsights —
// same query body, scoped via an arbitrary Scope (official, police, or health)
// instead of always officialScopeSubquery. The OfficialInsightsScope summary
// (statewide vs single-district) is official-assignment specific, so it is only
// populated when userID is non-empty (i.e. the caller resolved an official scope);
// for police/health scopes it is left zero-value.
func (s *IssueStore) PortalInsights(ctx context.Context, scopeSQL string, scopeArgs []any, userID string) (*OfficialInsights, error) {
	return s.portalInsights(ctx, scopeSQL, scopeArgs, userID)
}

// portalInsights is the shared query body for OfficialInsights/PortalInsights.
// scopeSQL is a self-contained boolean SQL fragment (e.g. "i.id IN (...)") whose
// placeholders are exactly scopeArgs, numbered $1..$len(scopeArgs). All queries
// are aggregate-only (COUNT/AVG/percentile_cont + GROUP BY) — no individual
// issue's reporter, description, or bribe fields are ever selected.
func (s *IssueStore) portalInsights(ctx context.Context, scopeSQL string, scopeArgs []any, userID string) (*OfficialInsights, error) {
	out := &OfficialInsights{
		Trend:            []OfficialTrendPoint{},
		CategorySeverity: []CategorySeverityRow{},
		Aging:            []LabelCount{},
		Pipeline:         []LabelCount{},
		ByDistrict:       []DistrictBenchmarkRow{},
	}

	// ── Scope ────────────────────────────────────────────────────────────────
	// The statewide/district-name summary is official-assignment specific (it
	// reads official_assignments directly); for non-official scopes it degrades
	// to a zero value, matching an official with no resolvable assignment.
	if userID != "" {
		scope, err := s.officialInsightsScope(ctx, userID)
		if err != nil {
			return nil, err
		}
		out.Scope = *scope
	}

	// ── KPI ──────────────────────────────────────────────────────────────────
	if err := s.pool.QueryRow(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE i.service_status NOT IN ('resolved','rejected')),
			COALESCE(
				100.0 * COUNT(*) FILTER (WHERE i.service_status = 'resolved') /
				NULLIF(COUNT(*), 0),
				0
			),
			COALESCE(percentile_cont(0.5) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM (i.service_resolved_at - i.created_at))/86400.0) FILTER (WHERE i.service_resolved_at IS NOT NULL), 0),
			COALESCE(percentile_cont(0.9) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM (i.service_resolved_at - i.created_at))/86400.0) FILTER (WHERE i.service_resolved_at IS NOT NULL), 0),
			COALESCE(AVG(EXTRACT(EPOCH FROM (i.acknowledged_at - i.created_at))/3600.0) FILTER (WHERE i.acknowledged_at IS NOT NULL), 0),
			COALESCE(AVG(i.citizen_rating), 0)
		FROM issues i WHERE `+scopeSQL, scopeArgs...).Scan(
		&out.KPI.Total, &out.KPI.Open, &out.KPI.ResolvedRate,
		&out.KPI.MedianResolutionDays, &out.KPI.P90ResolutionDays,
		&out.KPI.AvgAckHours, &out.KPI.AvgRating); err != nil {
		return nil, err
	}
	out.KPI.ResolvedRate = roundRate(out.KPI.ResolvedRate)

	// ── Trend (last 12 months, opened + resolved, merged into a continuous series) ──
	trend, err := s.portalInsightsTrend(ctx, scopeSQL, scopeArgs)
	if err != nil {
		return nil, err
	}
	out.Trend = trend

	// ── CategorySeverity ─────────────────────────────────────────────────────
	catSev, err := s.portalInsightsCategorySeverity(ctx, scopeSQL, scopeArgs)
	if err != nil {
		return nil, err
	}
	out.CategorySeverity = catSev

	// ── Aging (open backlog only, fixed bucket order) ───────────────────────
	agingCounts := map[string]int{}
	agingRows, err := s.pool.Query(ctx, `
		SELECT
			CASE
				WHEN now() - i.created_at < interval '7 days' THEN '0-7'
				WHEN now() - i.created_at < interval '30 days' THEN '7-30'
				WHEN now() - i.created_at < interval '90 days' THEN '30-90'
				ELSE '90+'
			END AS bucket,
			COUNT(*)
		FROM issues i
		WHERE `+scopeSQL+`
		  AND i.service_status NOT IN ('resolved','rejected')
		GROUP BY 1`, scopeArgs...)
	if err != nil {
		return nil, err
	}
	func() {
		defer agingRows.Close()
		for agingRows.Next() {
			var bucket string
			var cnt int
			if scanErr := agingRows.Scan(&bucket, &cnt); scanErr == nil {
				agingCounts[bucket] = cnt
			}
		}
	}()
	if err := agingRows.Err(); err != nil {
		return nil, err
	}
	for _, b := range agingBuckets {
		out.Aging = append(out.Aging, LabelCount{Label: b, Count: agingCounts[b]})
	}

	// ── Pipeline (fixed canonical status order) ─────────────────────────────
	pipelineCounts := make([]int, len(pipelineStatuses))
	pipelineScan := make([]any, len(pipelineStatuses))
	for i := range pipelineCounts {
		pipelineScan[i] = &pipelineCounts[i]
	}
	pipelineSQL := "SELECT "
	pipelineArgs := append([]any{}, scopeArgs...)
	for i, ps := range pipelineStatuses {
		if i > 0 {
			pipelineSQL += ", "
		}
		pipelineSQL += "COUNT(*) FILTER (WHERE i.service_status = '" + ps.status + "')"
	}
	pipelineSQL += " FROM issues i WHERE " + scopeSQL
	if err := s.pool.QueryRow(ctx, pipelineSQL, pipelineArgs...).Scan(pipelineScan...); err != nil {
		return nil, err
	}
	for i, ps := range pipelineStatuses {
		out.Pipeline = append(out.Pipeline, LabelCount{Label: ps.label, Count: pipelineCounts[i]})
	}

	// ── ByDistrict ───────────────────────────────────────────────────────────
	distRows, err := s.pool.Query(ctx, `
		SELECT
			COALESCE(d.id, 0),
			COALESCE(d.name, 'Unknown'),
			COUNT(*),
			COUNT(*) FILTER (WHERE i.service_status NOT IN ('resolved','rejected')),
			COUNT(*) FILTER (WHERE i.service_status NOT IN ('resolved','rejected') AND i.sla_due_at < now()),
			COALESCE(
				100.0 * COUNT(*) FILTER (WHERE i.service_status = 'resolved') /
				NULLIF(COUNT(*), 0),
				0
			),
			COALESCE(percentile_cont(0.5) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM (i.service_resolved_at - i.created_at))/86400.0) FILTER (WHERE i.service_resolved_at IS NOT NULL), 0)
		FROM issues i
		LEFT JOIN districts d ON d.id = i.district_id
		WHERE `+scopeSQL+`
		GROUP BY d.id, d.name
		ORDER BY COUNT(*) DESC
		LIMIT 38`, scopeArgs...)
	if err != nil {
		return nil, err
	}
	func() {
		defer distRows.Close()
		for distRows.Next() {
			var row DistrictBenchmarkRow
			if scanErr := distRows.Scan(&row.DistrictID, &row.Name, &row.Total, &row.Open,
				&row.Breached, &row.ResolvedRate, &row.MedianResolutionDays); scanErr == nil {
				row.ResolvedRate = roundRate(row.ResolvedRate)
				out.ByDistrict = append(out.ByDistrict, row)
			}
		}
	}()
	if err := distRows.Err(); err != nil {
		return nil, err
	}

	// ── Satisfaction ─────────────────────────────────────────────────────────
	satisfaction, err := s.portalInsightsSatisfaction(ctx, scopeSQL, scopeArgs)
	if err != nil {
		return nil, err
	}
	out.Satisfaction = *satisfaction

	return out, nil
}

// officialInsightsScope reports whether userID has a statewide (district_id IS
// NULL) active official assignment; otherwise it resolves the single district
// name their assignment(s) are scoped to (blank if ambiguous or unassigned).
func (s *IssueStore) officialInsightsScope(ctx context.Context, userID string) (*OfficialInsightsScope, error) {
	out := &OfficialInsightsScope{}
	var statewide bool
	if err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM official_assignments oa
			WHERE oa.user_id = $1 AND oa.active AND oa.district_id IS NULL
		)`, userID).Scan(&statewide); err != nil {
		return nil, err
	}
	out.Statewide = statewide
	if statewide {
		return out, nil
	}

	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT d.name
		FROM official_assignments oa
		JOIN districts d ON d.id = oa.district_id
		WHERE oa.user_id = $1 AND oa.active AND oa.district_id IS NOT NULL`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		if scanErr := rows.Scan(&name); scanErr == nil {
			names = append(names, name)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(names) == 1 {
		out.DistrictName = names[0]
	}
	return out, nil
}

// portalInsightsTrend runs the opened/resolved month-bucketed queries and
// merges them in Go into a continuous ascending 12-month series (missing months
// filled with zero) — the SQL queries only return months that have data.
func (s *IssueStore) portalInsightsTrend(ctx context.Context, scopeSQL string, scopeArgs []any) ([]OfficialTrendPoint, error) {
	opened := map[string]int{}
	if rows, err := s.pool.Query(ctx, `
		SELECT to_char(date_trunc('month', i.created_at), 'YYYY-MM') AS m, COUNT(*)
		FROM issues i
		WHERE `+scopeSQL+`
		  AND i.created_at >= date_trunc('month', now()) - interval '11 months'
		GROUP BY 1`, scopeArgs...); err != nil {
		return nil, err
	} else {
		func() {
			defer rows.Close()
			for rows.Next() {
				var m string
				var cnt int
				if scanErr := rows.Scan(&m, &cnt); scanErr == nil {
					opened[m] = cnt
				}
			}
		}()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	resolved := map[string]int{}
	if rows, err := s.pool.Query(ctx, `
		SELECT to_char(date_trunc('month', i.service_resolved_at), 'YYYY-MM') AS m, COUNT(*)
		FROM issues i
		WHERE `+scopeSQL+`
		  AND i.service_resolved_at >= date_trunc('month', now()) - interval '11 months'
		GROUP BY 1`, scopeArgs...); err != nil {
		return nil, err
	} else {
		func() {
			defer rows.Close()
			for rows.Next() {
				var m string
				var cnt int
				if scanErr := rows.Scan(&m, &cnt); scanErr == nil {
					resolved[m] = cnt
				}
			}
		}()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	// Compute the 12 month keys in Go (oldest to newest) so the series is
	// continuous regardless of which months either query returned data for.
	now := time.Now().UTC()
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -11, 0)
	out := make([]OfficialTrendPoint, 0, 12)
	for i := 0; i < 12; i++ {
		m := start.AddDate(0, i, 0)
		key := m.Format("2006-01")
		out = append(out, OfficialTrendPoint{
			Month:    key,
			Opened:   opened[key],
			Resolved: resolved[key],
		})
	}
	return out, nil
}

// portalInsightsCategorySeverity queries (category, severity) counts and
// pivots them in Go into one row per category with low/medium/high/critical
// columns, sorted descending by total.
func (s *IssueStore) portalInsightsCategorySeverity(ctx context.Context, scopeSQL string, scopeArgs []any) ([]CategorySeverityRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT COALESCE(c.name, 'Uncategorised'), i.severity, COUNT(*)
		FROM issues i
		LEFT JOIN issue_categories c ON c.id = i.category_id
		WHERE `+scopeSQL+`
		GROUP BY 1, 2`, scopeArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byCategory := map[string]*CategorySeverityRow{}
	var order []string
	for rows.Next() {
		var category, severity string
		var cnt int
		if err := rows.Scan(&category, &severity, &cnt); err != nil {
			return nil, err
		}
		row, ok := byCategory[category]
		if !ok {
			row = &CategorySeverityRow{Category: category}
			byCategory[category] = row
			order = append(order, category)
		}
		switch severity {
		case "low":
			row.Low = cnt
		case "medium":
			row.Medium = cnt
		case "high":
			row.High = cnt
		case "critical":
			row.Critical = cnt
		}
		row.Total += cnt
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]CategorySeverityRow, 0, len(order))
	for _, category := range order {
		out = append(out, *byCategory[category])
	}
	sortCategorySeverityByTotalDesc(out)
	return out, nil
}

// sortCategorySeverityByTotalDesc sorts rows descending by Total (stable, simple
// insertion sort — the row count here is at most the number of categories).
func sortCategorySeverityByTotalDesc(rows []CategorySeverityRow) {
	for i := 1; i < len(rows); i++ {
		for j := i; j > 0 && rows[j].Total > rows[j-1].Total; j-- {
			rows[j], rows[j-1] = rows[j-1], rows[j]
		}
	}
}

// portalInsightsSatisfaction returns the citizen-facing quality signal for the
// scope: average rating, rating count/histogram, resolved count, and
// the community-confirmed / contested rates among resolved issues.
func (s *IssueStore) portalInsightsSatisfaction(ctx context.Context, scopeSQL string, scopeArgs []any) (*OfficialSatisfaction, error) {
	out := &OfficialSatisfaction{RatingHistogram: []LabelCount{}}
	var resolvedCount int
	var confirmed, disputed int
	if err := s.pool.QueryRow(ctx, `
		SELECT
			COALESCE(AVG(i.citizen_rating), 0),
			COUNT(i.citizen_rating),
			COUNT(*) FILTER (WHERE i.service_status = 'resolved'),
			COUNT(*) FILTER (WHERE i.service_status = 'resolved' AND i.fix_status = 'verified'),
			COUNT(*) FILTER (WHERE i.service_status = 'resolved' AND i.fix_status = 'disputed')
		FROM issues i WHERE `+scopeSQL, scopeArgs...).Scan(
		&out.AvgRating, &out.RatingCount, &resolvedCount, &confirmed, &disputed); err != nil {
		return nil, err
	}
	out.ResolvedCount = resolvedCount
	out.CommunityConfirmedRate = roundRate(float64(confirmed) / float64(max1(resolvedCount)) * 100)
	out.ContestedRate = roundRate(float64(disputed) / float64(max1(resolvedCount)) * 100)

	histogram, err := s.queryLabelCounts(ctx, `
		SELECT i.citizen_rating::text, COUNT(*)
		FROM issues i
		WHERE `+scopeSQL+`
		  AND i.citizen_rating IS NOT NULL
		GROUP BY 1
		ORDER BY 1`, scopeArgs...)
	if err != nil {
		return nil, err
	}
	out.RatingHistogram = histogram

	return out, nil
}
