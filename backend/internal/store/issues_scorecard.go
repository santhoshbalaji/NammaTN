package store

import "context"

// DepartmentScorecard is the public per-district accountability view for one
// department's issues — the data behind the citizen /roads district scorecard
// (and any future department scorecard page).
type DepartmentScorecard struct {
	DepartmentSlug string                    `json:"departmentSlug"`
	Districts      []ScorecardDistrictRow    `json:"districts"`
	ByRoadClass    []ScorecardRoadClassCount `json:"byRoadClass,omitempty"`
}

type ScorecardDistrictRow struct {
	DistrictID   int    `json:"districtId"`
	DistrictName string `json:"districtName"`
	Total        int    `json:"total"`
	Open         int    `json:"open"`
	Resolved     int    `json:"resolved"`
	// ResolutionRate is resolved/total in percent (0 when total is 0).
	ResolutionRate float64 `json:"resolutionRate"`
	// MedianResolutionDays is the median created→service-resolved time for the
	// district's resolved issues; nil when nothing has been resolved yet.
	MedianResolutionDays *float64 `json:"medianResolutionDays,omitempty"`
}

// ScorecardRoadClassCount is the open/total split per citizen-declared road
// class (the roads-potholes roadClass attribute). "Unspecified" collects
// reports that skipped the field.
type ScorecardRoadClassCount struct {
	Class string `json:"class"`
	Total int    `json:"total"`
	Open  int    `json:"open"`
}

// Scorecard aggregates one department's public issues per district, plus the
// road-class breakdown (meaningful for highways; harmless elsewhere).
func (s *IssueStore) Scorecard(ctx context.Context, departmentSlug string) (*DepartmentScorecard, error) {
	out := &DepartmentScorecard{DepartmentSlug: departmentSlug, Districts: []ScorecardDistrictRow{}}

	rows, err := s.pool.Query(ctx, `
		SELECT i.district_id, d.name,
		       count(*) AS total,
		       count(*) FILTER (WHERE i.status NOT IN ('resolved','closed','rejected')) AS open,
		       count(*) FILTER (WHERE i.status IN ('resolved','closed')) AS resolved,
		       percentile_cont(0.5) WITHIN GROUP (
		           ORDER BY EXTRACT(EPOCH FROM (i.service_resolved_at - i.created_at))/86400.0
		       ) FILTER (WHERE i.service_resolved_at IS NOT NULL) AS median_days
		FROM issues i
		JOIN districts d ON d.id = i.district_id
		WHERE i.department_slug = $1 AND i.is_public AND i.district_id IS NOT NULL
		GROUP BY i.district_id, d.name
		ORDER BY total DESC, d.name`, departmentSlug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var r ScorecardDistrictRow
		if err := rows.Scan(&r.DistrictID, &r.DistrictName, &r.Total, &r.Open, &r.Resolved, &r.MedianResolutionDays); err != nil {
			return nil, err
		}
		if r.Total > 0 {
			r.ResolutionRate = float64(r.Resolved) * 100 / float64(r.Total)
		}
		out.Districts = append(out.Districts, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	crows, err := s.pool.Query(ctx, `
		SELECT COALESCE(NULLIF(i.attributes->>'roadClass',''), 'Unspecified') AS class,
		       count(*) AS total,
		       count(*) FILTER (WHERE i.status NOT IN ('resolved','closed','rejected')) AS open
		FROM issues i
		WHERE i.department_slug = $1 AND i.is_public
		GROUP BY 1
		ORDER BY total DESC`, departmentSlug)
	if err != nil {
		return nil, err
	}
	defer crows.Close()
	for crows.Next() {
		var c ScorecardRoadClassCount
		if err := crows.Scan(&c.Class, &c.Total, &c.Open); err != nil {
			return nil, err
		}
		out.ByRoadClass = append(out.ByRoadClass, c)
	}
	return out, crows.Err()
}
