package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// ─────────────────────────────────────────────────────────────────────────────
// MLA Command Centre — seat-scoped analytics for the representative workspace.
//
// Every query here is scoped by issues.ac_id (the AC row id) resolved
// server-side from the caller's active MLA assignment — never from the request
// host or query params. Aggregate-only: no reporter, description, or bribe
// field is ever selected. Confidential-category issues contribute to counts but
// are never listed (the queue already filters is_public via repScopeSubquery).
// ─────────────────────────────────────────────────────────────────────────────

// RepSeat identifies the assembly seat an MLA assignment is scoped to. It
// carries BOTH the AC row id (issues.ac_id scoping) and the ECI ac_number (the
// boundary-layer key) — they are not interchangeable (see ConstituencyPortal).
type RepSeat struct {
	ACID     int    `json:"acId"`
	ACNumber int    `json:"acNumber"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
}

// ActiveMLASeat resolves the user's oldest active MLA assignment to its seat.
// Returns ErrNotFound when the user holds no active MLA assignment (MP-only
// representatives do not get the seat-scoped command centre in v1).
func (s *RepresentativeStore) ActiveMLASeat(ctx context.Context, userID string) (*RepSeat, error) {
	var seat RepSeat
	err := s.pool.QueryRow(ctx, `
		SELECT ac.id, COALESCE(ac.ac_number, 0), COALESCE(ac.name, ''), COALESCE(ac.slug, '')
		FROM representative_assignments ra
		JOIN assembly_constituencies ac ON ac.id = ra.ac_id
		WHERE ra.user_id = $1 AND ra.active AND ra.kind = 'mla'
		ORDER BY ra.created_at ASC
		LIMIT 1`, userID).Scan(&seat.ACID, &seat.ACNumber, &seat.Name, &seat.Slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &seat, nil
}

// RepDepartmentRow is one routed department's open-load snapshot in a seat:
// who owes the seat what, and how stale their oldest open item is. Open here is
// the service (Right-to-Service) track, matching the department portals' own
// definition of what they still owe.
type RepDepartmentRow struct {
	Slug       string  `json:"slug"`
	Label      string  `json:"label"`
	Open       int     `json:"open"`
	OldestDays float64 `json:"oldestDays"`
	Total      int     `json:"total"`
}

// RepresentativeDepartments rolls the seat's issues up by routed department,
// busiest first.
func (s *IssueStore) RepresentativeDepartments(ctx context.Context, acID int) ([]RepDepartmentRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT
			COALESCE(NULLIF(i.department_slug, ''), 'unrouted'),
			COALESCE(d.name, INITCAP(REPLACE(COALESCE(NULLIF(i.department_slug, ''), 'unrouted'), '-', ' '))),
			COUNT(*) FILTER (WHERE i.service_status NOT IN ('resolved','rejected')),
			COALESCE(MAX(EXTRACT(EPOCH FROM (now() - i.created_at))/86400.0)
				FILTER (WHERE i.service_status NOT IN ('resolved','rejected')), 0),
			COUNT(*)
		FROM issues i
		LEFT JOIN departments d ON d.slug = i.department_slug
		WHERE i.ac_id = $1
		GROUP BY 1, 2
		ORDER BY 3 DESC, 5 DESC
		LIMIT 12`, acID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RepDepartmentRow
	for rows.Next() {
		var r RepDepartmentRow
		if err := rows.Scan(&r.Slug, &r.Label, &r.Open, &r.OldestDays, &r.Total); err != nil {
			return nil, err
		}
		r.OldestDays = roundRate(r.OldestDays)
		out = append(out, r)
	}
	return out, rows.Err()
}

// RepWardRow is one ward's (or, in rural seats, one revenue village's)
// aggregate in the seat. Open/resolved follow the community-verification track
// (fix verified = resolved), matching the representative summary the MLA
// already sees. Approximate (AC-centroid fallback) reports have no real geom
// and land in "Unattributed" unless their village is known.
type RepWardRow struct {
	// WardID is the local_bodies row id for ULB-ward rows; 0 for village-named
	// and Unattributed rows (those cannot be used as a ward filter).
	WardID     int     `json:"wardId"`
	Label      string  `json:"label"`
	Total      int     `json:"total"`
	Open       int     `json:"open"`
	MedianDays float64 `json:"medianDays"`
}

// wardBodySuffixSQL appends the parent ULB to a ward's name (" · Chengalpattu
// Municipality"). Ward names are only unique WITHIN their local body — every
// ULB numbers its wards from 1 — so a seat spanning more than one body (most
// seats outside the single-corporation city ones) otherwise shows several
// indistinguishable "Ward 1" rows. Expects the parent joined as `wp`.
const wardBodySuffixSQL = `COALESCE(' · ' || NULLIF(wp.name, ''), '')`

// RepresentativeWards rolls the seat's issues up by locality: the ULB ward
// jurisdiction layer (issues.ward_id → local_bodies kind='ward') → revenue
// village (issues.village_id, rural seats) → "Unattributed". Busiest-open
// first.
func (s *IssueStore) RepresentativeWards(ctx context.Context, acID int) ([]RepWardRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT
			COALESCE(w.id, 0),
			CASE
				WHEN COALESCE(w.name, '') <> '' THEN w.name || `+wardBodySuffixSQL+`
				WHEN COALESCE(v.name, '') <> '' THEN v.name
				ELSE 'Unattributed'
			END AS label,
			COUNT(*),
			COUNT(*) FILTER (WHERE i.fix_status IS DISTINCT FROM 'verified'),
			COALESCE(percentile_cont(0.5) WITHIN GROUP (
				ORDER BY EXTRACT(EPOCH FROM (i.fixed_at - i.created_at))/86400.0)
				FILTER (WHERE i.fix_status = 'verified' AND i.fixed_at IS NOT NULL), 0)
		FROM issues i
		LEFT JOIN local_bodies w ON w.id = i.ward_id AND w.kind = 'ward'
		LEFT JOIN local_bodies wp ON wp.id = w.parent_id
		LEFT JOIN villages v ON v.id = i.village_id
		WHERE i.ac_id = $1
		GROUP BY 1, 2
		ORDER BY 4 DESC, 3 DESC
		LIMIT 40`, acID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RepWardRow
	for rows.Next() {
		var r RepWardRow
		if err := rows.Scan(&r.WardID, &r.Label, &r.Total, &r.Open, &r.MedianDays); err != nil {
			return nil, err
		}
		r.MedianDays = roundRate(r.MedianDays)
		out = append(out, r)
	}
	return out, rows.Err()
}

// RepWardGeo is one ULB ward polygon + its issue rollup for the seat-fenced
// ward choropleth. Geometry is simplified server-side (topology-preserving) so
// the whole seat's ward set stays a small payload.
type RepWardGeo struct {
	WardID     int             `json:"wardId"`
	Label      string          `json:"label"`
	LabelLocal string          `json:"labelLocal,omitempty"`
	Total      int             `json:"total"`
	Open       int             `json:"open"`
	Geometry   json.RawMessage `json:"geojson"`
}

// RepresentativeWardGeo returns the ULB ward polygons that substantially
// overlap the seat (≥ 25% of the ward's area inside the constituency — border
// spillover from neighbouring seats is dropped), each with the seat's issue
// counts for that ward. Empty for fully-rural seats with no ULB wards.
func (s *IssueStore) RepresentativeWardGeo(ctx context.Context, acID int) ([]RepWardGeo, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT
			w.id,
			w.name || `+wardBodySuffixSQL+`,
			COALESCE(w.name_local, ''),
			COALESCE(cnt.total, 0),
			COALESCE(cnt.open, 0),
			ST_AsGeoJSON(ST_SimplifyPreserveTopology(w.geom, 0.00015), 6)
		FROM assembly_constituencies ac
		JOIN local_bodies w
			ON w.kind = 'ward' AND w.active AND w.geom IS NOT NULL
			AND ST_Intersects(w.geom, COALESCE(ac.geom_detailed, ac.geom))
			AND ST_Area(ST_Intersection(w.geom, COALESCE(ac.geom_detailed, ac.geom)))
				> 0.25 * NULLIF(ST_Area(w.geom), 0)
		LEFT JOIN local_bodies wp ON wp.id = w.parent_id
		LEFT JOIN LATERAL (
			SELECT COUNT(*) AS total,
				COUNT(*) FILTER (WHERE i.fix_status IS DISTINCT FROM 'verified') AS open
			FROM issues i
			WHERE i.ward_id = w.id AND i.ac_id = ac.id
		) cnt ON TRUE
		WHERE ac.id = $1 AND COALESCE(ac.geom_detailed, ac.geom) IS NOT NULL
		ORDER BY w.name
		LIMIT 120`, acID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RepWardGeo
	for rows.Next() {
		var r RepWardGeo
		var geo string
		if err := rows.Scan(&r.WardID, &r.Label, &r.LabelLocal, &r.Total, &r.Open, &geo); err != nil {
			return nil, err
		}
		r.Geometry = json.RawMessage(geo)
		out = append(out, r)
	}
	return out, rows.Err()
}

// RepEngagement is the mirror the command centre holds up to the office: how
// much of the community-verified backlog carries a badged representative reply,
// and how fast the first reply lands. "Verified" means the report reached the
// community-verified stage at some point (currently verified, or already into
// the fix pipeline).
type RepEngagement struct {
	VerifiedTotal        int          `json:"verifiedTotal"`
	VerifiedReplied      int          `json:"verifiedReplied"`
	ResponseCoverage     float64      `json:"responseCoverage"`
	MedianFirstReplyDays float64      `json:"medianFirstReplyDays"`
	RepliesByMonth       []LabelCount `json:"repliesByMonth"`
}

// RepresentativeEngagement computes the seat's reply-coverage metrics from
// issue_updates rows posted with official_kind mla/mp.
func (s *IssueStore) RepresentativeEngagement(ctx context.Context, acID int) (*RepEngagement, error) {
	out := &RepEngagement{RepliesByMonth: []LabelCount{}}
	err := s.pool.QueryRow(ctx, `
		WITH seat AS (
			SELECT i.id, i.created_at
			FROM issues i
			WHERE i.ac_id = $1
			  AND (i.report_status = 'verified' OR i.fix_status <> 'none')
		),
		first_reply AS (
			SELECT iu.issue_id, MIN(iu.created_at) AS first_at
			FROM issue_updates iu
			WHERE iu.official_kind IN ('mla','mp')
			GROUP BY iu.issue_id
		)
		SELECT
			COUNT(*),
			COUNT(fr.issue_id),
			COALESCE(percentile_cont(0.5) WITHIN GROUP (
				ORDER BY EXTRACT(EPOCH FROM (fr.first_at - st.created_at))/86400.0)
				FILTER (WHERE fr.issue_id IS NOT NULL), 0)
		FROM seat st
		LEFT JOIN first_reply fr ON fr.issue_id = st.id`, acID).Scan(
		&out.VerifiedTotal, &out.VerifiedReplied, &out.MedianFirstReplyDays)
	if err != nil {
		return nil, err
	}
	if out.VerifiedTotal > 0 {
		out.ResponseCoverage = roundRate(100.0 * float64(out.VerifiedReplied) / float64(out.VerifiedTotal))
	}
	out.MedianFirstReplyDays = roundRate(out.MedianFirstReplyDays)

	byMonth := map[string]int{}
	rows, err := s.pool.Query(ctx, `
		SELECT to_char(date_trunc('month', iu.created_at), 'YYYY-MM'), COUNT(*)
		FROM issue_updates iu
		JOIN issues i ON i.id = iu.issue_id
		WHERE i.ac_id = $1
		  AND iu.official_kind IN ('mla','mp')
		  AND iu.created_at >= date_trunc('month', now()) - interval '11 months'
		GROUP BY 1`, acID)
	if err != nil {
		return nil, err
	}
	func() {
		defer rows.Close()
		for rows.Next() {
			var m string
			var cnt int
			if scanErr := rows.Scan(&m, &cnt); scanErr == nil {
				byMonth[m] = cnt
			}
		}
	}()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Continuous ascending 12-month series, zero-filled — same idiom as the
	// insights trend.
	now := time.Now().UTC()
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -11, 0)
	for i := 0; i < 12; i++ {
		key := start.AddDate(0, i, 0).Format("2006-01")
		out.RepliesByMonth = append(out.RepliesByMonth, LabelCount{Label: key, Count: byMonth[key]})
	}
	return out, nil
}
