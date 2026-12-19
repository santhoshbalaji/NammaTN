package store

import (
	"context"
	"fmt"
	"time"
)

// HealthInsightsScope carries the resolved scope for an insights query.
// Ministry: Ministry=true → statewide, no filter.
// District: DistrictIDs set, HospitalIDs nil.
// Hospital: HospitalIDs set.
//
// Ministry MUST be set explicitly for the statewide tier. A district- or
// hospital-tier caller whose ID slice is empty (no assignments, or a lookup
// error upstream) is NOT ministry: the scope filters fail closed (match no
// rows) rather than silently widening to statewide. See hospitalScopeFilter /
// issueScopeFilter.
type HealthInsightsScope struct {
	Ministry    bool
	DistrictIDs []int
	HospitalIDs []int
}

// HealthLabelCount is a generic (label, count) pair for bar charts.
type HealthLabelCount struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

// DistrictCoverage is one row in the ministry-tier district breakdown.
type DistrictCoverage struct {
	Name          string `json:"name"`
	Hospitals     int    `json:"hospitals"`
	BedsTotal     int    `json:"bedsTotal"`
	BedsAvailable int    `json:"bedsAvailable"`
}

// IssueInsights holds the health-issues summary.
type IssueInsights struct {
	Open       int                `json:"open"`
	Total      int                `json:"total"`
	ByCategory []HealthLabelCount `json:"byCategory"`
}

// RecentHospital is one row in the recently-updated list.
type RecentHospital struct {
	Name          string    `json:"name"`
	DistrictName  string    `json:"districtName"`
	UpdatedAt     time.Time `json:"updatedAt"`
	UpdatedByName string    `json:"updatedByName"`
}

// DataQuality captures hospitals with missing/stale data within scope.
type DataQuality struct {
	NoBeds    int `json:"noBeds"`
	NoDoctors int `json:"noDoctors"`
	Stale     int `json:"stale"`
	Total     int `json:"total"`
}

// DistrictLeagueRow is one row in the ministry-tier district league table.
type DistrictLeagueRow struct {
	Name         string `json:"name"`
	Hospitals    int    `json:"hospitals"`
	OccupancyPct int    `json:"occupancyPct"`
	OpenIssues   int    `json:"openIssues"`
}

// HospitalLite is a lightweight hospital row for the district-tier monitoring table.
type HospitalLite struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	HospitalType   string `json:"hospitalType"`
	OccupancyPct   int    `json:"occupancyPct"`
	DoctorsPresent int    `json:"doctorsPresent"`
	DoctorsTotal   int    `json:"doctorsTotal"`
	OpenIssues     int    `json:"openIssues"`
	IsDistrictHead bool   `json:"isDistrictHead"`
}

// FacilitySnapshot is the single-hospital cockpit payload for the hospital tier.
type FacilitySnapshot struct {
	ID             int               `json:"id"`
	Name           string            `json:"name"`
	BedsTotal      int               `json:"bedsTotal"`
	BedsAvailable  int               `json:"bedsAvailable"`
	OccupancyPct   int               `json:"occupancyPct"`
	OccupancyKnown bool              `json:"occupancyKnown"`
	BedsReported   bool              `json:"bedsReported"`
	Wards          []HospitalBedWard `json:"wards"`
	DoctorsPresent int               `json:"doctorsPresent"`
	DoctorsTotal   int               `json:"doctorsTotal"`
	OpenIssues     int               `json:"openIssues"`
	OpdHours       string            `json:"opdHours"`
	Is24h          bool              `json:"is24h"`
	IsEmergency    bool              `json:"isEmergency"`
	UpdatedAt      time.Time         `json:"updatedAt"`
	UpdatedByName  string            `json:"updatedByName"`
	// BedsUpdatedAt is when availability was last reported (null = never).
	BedsUpdatedAt *time.Time `json:"bedsUpdatedAt,omitempty"`
}

// HealthInsights is the full payload for GET /api/v1/health-portal/insights.
type HealthInsights struct {
	Tier       string `json:"tier"`
	ScopeLabel string `json:"scopeLabel"`

	Hospitals int                `json:"hospitals"`
	ByType    []HealthLabelCount `json:"byType"`

	BedsTotal     int `json:"bedsTotal"`
	BedsAvailable int `json:"bedsAvailable"`
	OccupancyPct  int `json:"occupancyPct"`
	// OccupancyKnown is false when NO hospital in scope has reported bed
	// availability — occupancyPct/bedsAvailable are then not meaningful and the
	// UI should show "not reported" rather than a misleading 0/100%.
	OccupancyKnown bool `json:"occupancyKnown"`
	// BedsReportedHospitals: how many hospitals in scope have a non-null
	// beds_available (i.e. contribute to the occupancy figure).
	BedsReportedHospitals int `json:"bedsReportedHospitals"`

	DoctorsPresent int `json:"doctorsPresent"`
	DoctorsTotal   int `json:"doctorsTotal"`

	StaleCount int `json:"staleCount"`
	StaleDays  int `json:"staleDays"`

	DistrictCoverage []DistrictCoverage `json:"districtCoverage"`

	Issues IssueInsights `json:"issues"`

	RecentlyUpdated []RecentHospital `json:"recentlyUpdated"`

	// ── new richer fields ────────────────────────────────────────────────────

	// IssuesByStatus: triage breakdown (status → count) for all scoped issues.
	IssuesByStatus []HealthLabelCount `json:"issuesByStatus"`

	// DataQuality: attention card — hospitals with missing/stale data.
	DataQuality DataQuality `json:"dataQuality"`

	// DistrictLeague: ministry-only ranked district table (empty for other tiers).
	DistrictLeague []DistrictLeagueRow `json:"districtLeague"`

	// Taluks: district-only hospitals-per-taluk breakdown (empty for other tiers).
	Taluks []HealthLabelCount `json:"taluks"`

	// HospitalsDetail: district-only per-hospital monitoring rows (empty for other tiers).
	HospitalsDetail []HospitalLite `json:"hospitalsDetail"`

	// Facility: hospital-only single-facility cockpit (nil for other tiers).
	Facility *FacilitySnapshot `json:"facility,omitempty"`
}

// hospitalScopeFilter returns (WHERE clause, args) for the hospitals table.
// clause starts with "WHERE" or is empty for ministry.
func hospitalScopeFilter(scope HealthInsightsScope) (string, []any) {
	switch {
	case len(scope.HospitalIDs) > 0:
		return "WHERE id = ANY($1::int[])", []any{scope.HospitalIDs}
	case len(scope.DistrictIDs) > 0:
		return "WHERE district_id = ANY($1::int[])", []any{scope.DistrictIDs}
	case scope.Ministry:
		return "", nil // statewide, unfiltered
	default:
		// District/hospital tier with no resolvable assignment: fail closed.
		return "WHERE FALSE", nil
	}
}

// issueScopeFilter returns (WHERE clause, args) for the issues table.
func issueScopeFilter(scope HealthInsightsScope) (string, []any) {
	switch {
	case len(scope.HospitalIDs) > 0:
		return "WHERE i.is_public AND i.hospital_id = ANY($1::int[])",
			[]any{scope.HospitalIDs}
	case len(scope.DistrictIDs) > 0:
		return "WHERE i.is_public AND i.department_slug = $1 AND i.district_id = ANY($2::int[])",
			[]any{"health", scope.DistrictIDs}
	case scope.Ministry:
		return "WHERE i.is_public AND i.department_slug = $1", []any{"health"}
	default:
		// District/hospital tier with no resolvable assignment: fail closed.
		return "WHERE FALSE", nil
	}
}

// Insights returns health insights aggregated over the caller's scope.
func (s *HospitalStore) Insights(ctx context.Context, scope HealthInsightsScope) (*HealthInsights, error) {
	hospWhere, hospArgs := hospitalScopeFilter(scope)

	out := &HealthInsights{
		StaleDays:        30,
		ByType:           []HealthLabelCount{},
		DistrictCoverage: []DistrictCoverage{},
		RecentlyUpdated:  []RecentHospital{},
		Issues: IssueInsights{
			ByCategory: []HealthLabelCount{},
		},
		IssuesByStatus:  []HealthLabelCount{},
		DistrictLeague:  []DistrictLeagueRow{},
		Taluks:          []HealthLabelCount{},
		HospitalsDetail: []HospitalLite{},
	}

	// ── 1. Hospital aggregate ─────────────────────────────────────────────────
	// Occupancy is computed ONLY over hospitals that have actually reported a
	// bed_available figure. A NULL beds_available means "not reported", NOT
	// "zero available" — folding nulls into the sum used to make every
	// unreported hospital read as 100% occupied. beds_total_reported /
	// beds_available_reported restrict to the reported subset; beds_available
	// exposed to the client is likewise the reported figure.
	var bedsTotalReported int
	row := s.pool.QueryRow(ctx, fmt.Sprintf(`
		SELECT
			COUNT(*)                                                              AS hospitals,
			COALESCE(SUM(beds_total), 0)                                          AS beds_total,
			COALESCE(SUM(beds_available) FILTER (WHERE beds_available IS NOT NULL), 0)                 AS beds_available_reported,
			COALESCE(SUM(beds_total)     FILTER (WHERE beds_available IS NOT NULL), 0)                 AS beds_total_reported,
			COUNT(*) FILTER (WHERE beds_available IS NOT NULL)                     AS beds_reported_hospitals,
			COUNT(*) FILTER (WHERE updated_at < now() - interval '30 days')       AS stale_count
		FROM hospitals
		%s`, hospWhere), hospArgs...)
	if err := row.Scan(&out.Hospitals, &out.BedsTotal, &out.BedsAvailable, &bedsTotalReported, &out.BedsReportedHospitals, &out.StaleCount); err != nil {
		return nil, fmt.Errorf("hospital aggregate: %w", err)
	}
	if out.BedsReportedHospitals > 0 && bedsTotalReported > 0 {
		occupied := bedsTotalReported - out.BedsAvailable
		if occupied < 0 {
			occupied = 0
		}
		out.OccupancyPct = int(float64(occupied) / float64(bedsTotalReported) * 100)
		out.OccupancyKnown = true
	}

	// ── 2. By type ────────────────────────────────────────────────────────────
	if err := func() error {
		rows, err := s.pool.Query(ctx, fmt.Sprintf(`
			SELECT hospital_type, COUNT(*) AS cnt
			FROM hospitals %s
			GROUP BY hospital_type ORDER BY cnt DESC`, hospWhere), hospArgs...)
		if err != nil {
			return fmt.Errorf("byType: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var lc HealthLabelCount
			if err := rows.Scan(&lc.Label, &lc.Count); err != nil {
				return fmt.Errorf("byType scan: %w", err)
			}
			out.ByType = append(out.ByType, lc)
		}
		return rows.Err()
	}(); err != nil {
		return nil, err
	}

	// ── 3. Doctor presence from staff JSONB ───────────────────────────────────
	{
		var staffWhere string
		switch {
		case len(scope.HospitalIDs) > 0:
			staffWhere = "WHERE h.id = ANY($1::int[])"
		case len(scope.DistrictIDs) > 0:
			staffWhere = "WHERE h.district_id = ANY($1::int[])"
		case scope.Ministry:
			staffWhere = ""
		default:
			staffWhere = "WHERE FALSE" // fail closed — never count staff statewide for an empty scope
		}
		staffRow := s.pool.QueryRow(ctx, fmt.Sprintf(`
			SELECT
				COUNT(s)                                                                AS total,
				COUNT(s) FILTER (WHERE COALESCE((s->>'presentToday')::boolean, false)) AS present
			FROM hospitals h, jsonb_array_elements(h.staff) s
			%s`, staffWhere), hospArgs...)
		if err := staffRow.Scan(&out.DoctorsTotal, &out.DoctorsPresent); err != nil {
			return nil, fmt.Errorf("staff aggregate: %w", err)
		}
	}

	// ── 4. District coverage (ministry only) ──────────────────────────────────
	if scope.Ministry {
		if err := func() error {
			dcRows, err := s.pool.Query(ctx, `
				SELECT
					district_name,
					COUNT(*)                                       AS hospitals,
					COALESCE(SUM(beds_total), 0)                  AS beds_total,
					COALESCE(SUM(COALESCE(beds_available, 0)), 0) AS beds_available
				FROM hospitals
				WHERE district_name <> ''
				GROUP BY district_name
				ORDER BY hospitals DESC, district_name
				LIMIT 40`)
			if err != nil {
				return fmt.Errorf("districtCoverage: %w", err)
			}
			defer dcRows.Close()
			for dcRows.Next() {
				var dc DistrictCoverage
				if err := dcRows.Scan(&dc.Name, &dc.Hospitals, &dc.BedsTotal, &dc.BedsAvailable); err != nil {
					return fmt.Errorf("districtCoverage scan: %w", err)
				}
				out.DistrictCoverage = append(out.DistrictCoverage, dc)
			}
			return dcRows.Err()
		}(); err != nil {
			return nil, err
		}
	}

	// ── 5. Issues summary ─────────────────────────────────────────────────────
	{
		issueWhere, issueArgs := issueScopeFilter(scope)

		issueRow := s.pool.QueryRow(ctx, fmt.Sprintf(`
			SELECT
				COUNT(*)                                                                 AS total,
				COUNT(*) FILTER (WHERE i.status NOT IN ('resolved','rejected','closed')) AS open
			FROM issues i
			%s`, issueWhere), issueArgs...)
		if err := issueRow.Scan(&out.Issues.Total, &out.Issues.Open); err != nil {
			return nil, fmt.Errorf("issue aggregate: %w", err)
		}

		if err := func() error {
			catRows, err := s.pool.Query(ctx, fmt.Sprintf(`
				SELECT COALESCE(c.name, 'Other') AS label, COUNT(*) AS cnt
				FROM issues i
				LEFT JOIN issue_categories c ON c.id = i.category_id
				%s
				GROUP BY c.name
				ORDER BY cnt DESC
				LIMIT 6`, issueWhere), issueArgs...)
			if err != nil {
				return fmt.Errorf("issue byCategory: %w", err)
			}
			defer catRows.Close()
			for catRows.Next() {
				var lc HealthLabelCount
				if err := catRows.Scan(&lc.Label, &lc.Count); err != nil {
					return fmt.Errorf("issue byCategory scan: %w", err)
				}
				out.Issues.ByCategory = append(out.Issues.ByCategory, lc)
			}
			return catRows.Err()
		}(); err != nil {
			return nil, err
		}

		// ── 5b. Issues by status (triage breakdown) ───────────────────────────
		if err := func() error {
			statusRows, err := s.pool.Query(ctx, fmt.Sprintf(`
				SELECT i.status AS label, COUNT(*) AS cnt
				FROM issues i
				%s
				GROUP BY i.status
				ORDER BY cnt DESC`, issueWhere), issueArgs...)
			if err != nil {
				return fmt.Errorf("issuesByStatus: %w", err)
			}
			defer statusRows.Close()
			for statusRows.Next() {
				var lc HealthLabelCount
				if err := statusRows.Scan(&lc.Label, &lc.Count); err != nil {
					return fmt.Errorf("issuesByStatus scan: %w", err)
				}
				out.IssuesByStatus = append(out.IssuesByStatus, lc)
			}
			return statusRows.Err()
		}(); err != nil {
			return nil, err
		}
	}

	// ── 6. Recently updated ────────────────────────────────────────────────────
	if err := func() error {
		recentRows, err := s.pool.Query(ctx, fmt.Sprintf(`
			SELECT name, COALESCE(district_name,''), updated_at, COALESCE(updated_by_name,'')
			FROM hospitals
			%s
			ORDER BY updated_at DESC
			LIMIT 5`, hospWhere), hospArgs...)
		if err != nil {
			return fmt.Errorf("recentlyUpdated: %w", err)
		}
		defer recentRows.Close()
		for recentRows.Next() {
			var r RecentHospital
			if err := recentRows.Scan(&r.Name, &r.DistrictName, &r.UpdatedAt, &r.UpdatedByName); err != nil {
				return fmt.Errorf("recentlyUpdated scan: %w", err)
			}
			out.RecentlyUpdated = append(out.RecentlyUpdated, r)
		}
		return recentRows.Err()
	}(); err != nil {
		return nil, err
	}

	// ── 7. Data quality (attention card) ─────────────────────────────────────
	{
		dqRow := s.pool.QueryRow(ctx, fmt.Sprintf(`
			SELECT
				COUNT(*)                                                              AS total,
				COUNT(*) FILTER (WHERE COALESCE(beds_total, 0) = 0)                  AS no_beds,
				COUNT(*) FILTER (WHERE jsonb_array_length(COALESCE(staff, '[]'::jsonb)) = 0
				                       OR NOT EXISTS (
				                           SELECT 1 FROM jsonb_array_elements(COALESCE(staff,'[]'::jsonb)) s
				                           WHERE COALESCE((s->>'presentToday')::boolean, false)
				                       ))                                             AS no_doctors,
				COUNT(*) FILTER (WHERE updated_at < now() - interval '30 days')      AS stale
			FROM hospitals
			%s`, hospWhere), hospArgs...)
		if err := dqRow.Scan(
			&out.DataQuality.Total,
			&out.DataQuality.NoBeds,
			&out.DataQuality.NoDoctors,
			&out.DataQuality.Stale,
		); err != nil {
			return nil, fmt.Errorf("dataQuality: %w", err)
		}
	}

	// ── 8. Ministry-only: District league ─────────────────────────────────────
	isMinistry := scope.Ministry
	if isMinistry {
		if err := func() error {
			// open_issues is an independent per-district count via a correlated
			// subquery — NOT a join against hospitals, which would multiply the
			// issue count by the number of hospitals in the district.
			leagueRows, err := s.pool.Query(ctx, `
				SELECT
					d.name,
					COUNT(h.id)                                                              AS hospitals,
					-- Occupancy over the REPORTED subset only; -1 = "not reported"
					-- (no hospital in the district has a beds_available figure).
					CASE WHEN SUM(h.beds_total) FILTER (WHERE h.beds_available IS NOT NULL) > 0
					     THEN CAST(
					          (SUM(h.beds_total) FILTER (WHERE h.beds_available IS NOT NULL)
					           - SUM(h.beds_available) FILTER (WHERE h.beds_available IS NOT NULL))::float
					          / SUM(h.beds_total) FILTER (WHERE h.beds_available IS NOT NULL)::float * 100 AS int)
					     ELSE -1 END                                                         AS occupancy_pct,
					-- Open health issues in the district, matched on the district_id FK
					-- (not the denormalized district_name text, which can drift).
					COALESCE((
						SELECT COUNT(*) FROM issues i
						WHERE i.is_public
						  AND i.department_slug = 'health'
						  AND i.status NOT IN ('resolved','rejected','closed')
						  AND i.district_id = h.district_id
					), 0)                                                                    AS open_issues
				FROM hospitals h
				JOIN districts d ON d.id = h.district_id
				GROUP BY h.district_id, d.name
				ORDER BY hospitals DESC
				LIMIT 15`)
			if err != nil {
				return fmt.Errorf("districtLeague: %w", err)
			}
			defer leagueRows.Close()
			for leagueRows.Next() {
				var lr DistrictLeagueRow
				if err := leagueRows.Scan(&lr.Name, &lr.Hospitals, &lr.OccupancyPct, &lr.OpenIssues); err != nil {
					return fmt.Errorf("districtLeague scan: %w", err)
				}
				out.DistrictLeague = append(out.DistrictLeague, lr)
			}
			return leagueRows.Err()
		}(); err != nil {
			return nil, err
		}
	}

	// ── 9. District-only: Taluks breakdown ───────────────────────────────────
	isDistrict := len(scope.DistrictIDs) > 0 && len(scope.HospitalIDs) == 0
	if isDistrict {
		if err := func() error {
			talukRows, err := s.pool.Query(ctx, fmt.Sprintf(`
				SELECT COALESCE(NULLIF(taluk_name,''), 'Unknown') AS label, COUNT(*) AS cnt
				FROM hospitals
				%s
				GROUP BY taluk_name
				ORDER BY cnt DESC`, hospWhere), hospArgs...)
			if err != nil {
				return fmt.Errorf("taluks: %w", err)
			}
			defer talukRows.Close()
			for talukRows.Next() {
				var lc HealthLabelCount
				if err := talukRows.Scan(&lc.Label, &lc.Count); err != nil {
					return fmt.Errorf("taluks scan: %w", err)
				}
				out.Taluks = append(out.Taluks, lc)
			}
			return talukRows.Err()
		}(); err != nil {
			return nil, err
		}

		// ── 9b. District-only: per-hospital monitoring table ──────────────────
		if err := func() error {
			detailRows, err := s.pool.Query(ctx, fmt.Sprintf(`
				SELECT
					h.id,
					h.name,
					h.hospital_type,
					-- -1 = availability not reported for this hospital.
					CASE WHEN h.beds_available IS NOT NULL AND COALESCE(h.beds_total, 0) > 0
					     THEN CAST(
					          (h.beds_total - h.beds_available)::float
					          / h.beds_total::float * 100 AS int)
					     ELSE -1 END                                           AS occupancy_pct,
					(SELECT COUNT(s) FILTER (WHERE COALESCE((s->>'presentToday')::boolean, false))
					 FROM jsonb_array_elements(COALESCE(h.staff,'[]'::jsonb)) s)  AS doctors_present,
					(SELECT COUNT(s)
					 FROM jsonb_array_elements(COALESCE(h.staff,'[]'::jsonb)) s)  AS doctors_total,
					(SELECT COUNT(*)
					 FROM issues i
					 WHERE i.hospital_id = h.id
					   AND i.status NOT IN ('resolved','rejected','closed'))       AS open_issues,
					COALESCE(h.is_district_head, false)                           AS is_district_head
				FROM hospitals h
				%s
				ORDER BY h.is_district_head DESC, h.name
				LIMIT 80`, hospWhere), hospArgs...)
			if err != nil {
				return fmt.Errorf("hospitalsDetail: %w", err)
			}
			defer detailRows.Close()
			for detailRows.Next() {
				var hl HospitalLite
				if err := detailRows.Scan(
					&hl.ID, &hl.Name, &hl.HospitalType,
					&hl.OccupancyPct, &hl.DoctorsPresent, &hl.DoctorsTotal,
					&hl.OpenIssues, &hl.IsDistrictHead,
				); err != nil {
					return fmt.Errorf("hospitalsDetail scan: %w", err)
				}
				out.HospitalsDetail = append(out.HospitalsDetail, hl)
			}
			return detailRows.Err()
		}(); err != nil {
			return nil, err
		}
	}

	// ── 10. Hospital-only: single-facility cockpit ────────────────────────────
	isHospital := len(scope.HospitalIDs) > 0
	if isHospital {
		// Pick the district-HQ hospital among the managed set if there is one,
		// else the lowest id — deterministic, rather than an arbitrary [0].
		targetID := scope.HospitalIDs[0]
		if len(scope.HospitalIDs) > 1 {
			if err := s.pool.QueryRow(ctx, `
				SELECT id FROM hospitals
				WHERE id = ANY($1::int[])
				ORDER BY is_district_head DESC, id
				LIMIT 1`, scope.HospitalIDs).Scan(&targetID); err != nil {
				targetID = scope.HospitalIDs[0] // fall back on any error
			}
		}

		// Fetch base record.
		hd, err := s.Get(ctx, targetID)
		if err != nil {
			// Non-fatal: leave Facility nil.
			hd = nil
		}
		if hd != nil {
			bedsAvail := 0
			bedsReported := hd.BedsAvailable != nil
			if bedsReported {
				bedsAvail = *hd.BedsAvailable
			}
			fs := &FacilitySnapshot{
				ID:            hd.ID,
				Name:          hd.Name,
				BedsTotal:     hd.BedsTotal,
				BedsAvailable: bedsAvail,
				BedsReported:  bedsReported,
				Wards:         hd.BedWards,
				OpdHours:      hd.OpdHours,
				Is24h:         hd.Is24h,
				IsEmergency:   hd.IsEmergency,
				UpdatedAt:     hd.UpdatedAt,
				UpdatedByName: hd.UpdatedByName,
				BedsUpdatedAt: hd.BedsUpdatedAt,
			}
			// Occupancy only when availability is actually reported — a NULL
			// beds_available is "not reported", not "0 available / 100% full".
			if bedsReported && fs.BedsTotal > 0 {
				occupied := fs.BedsTotal - fs.BedsAvailable
				if occupied < 0 {
					occupied = 0
				}
				fs.OccupancyPct = int(float64(occupied) / float64(fs.BedsTotal) * 100)
				fs.OccupancyKnown = true
			}

			// Doctor counts from staff JSONB.
			staffRow2 := s.pool.QueryRow(ctx, `
				SELECT
					COUNT(s)                                                                AS total,
					COUNT(s) FILTER (WHERE COALESCE((s->>'presentToday')::boolean, false)) AS present
				FROM hospitals h, jsonb_array_elements(h.staff) s
				WHERE h.id = $1`, targetID)
			var dt, dp int
			if err2 := staffRow2.Scan(&dt, &dp); err2 == nil {
				fs.DoctorsTotal = dt
				fs.DoctorsPresent = dp
			}

			// Open issues for this facility.
			issueRow2 := s.pool.QueryRow(ctx, `
				SELECT COUNT(*) FROM issues
				WHERE hospital_id = $1 AND status NOT IN ('resolved','rejected','closed')`, targetID)
			_ = issueRow2.Scan(&fs.OpenIssues)

			out.Facility = fs
		}
	}

	return out, nil
}
