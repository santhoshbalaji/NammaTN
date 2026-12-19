package store

import (
	"context"
	"fmt"
	"strings"
)

// HealthIssueScope encodes the portal-tier access boundary for health issues.
// Ministry tier sets Ministry=true (statewide, all health issues).
// District tier sets DistrictIDs (health issues in those districts).
// Hospital tier sets HospitalIDs (issues linked to those hospitals).
//
// Ministry MUST be set explicitly. A district- or hospital-tier caller with an
// empty ID slice is NOT ministry: ListHealthIssues fails closed (returns no
// rows) rather than widening to every statewide health issue.
type HealthIssueScope struct {
	Ministry    bool
	DistrictIDs []int
	HospitalIDs []int
}

// ListHealthIssues returns public health issues scoped to the caller's portal
// tier. status="" returns all; status="open" excludes resolved/rejected/closed.
func (s *IssueStore) ListHealthIssues(ctx context.Context, scope HealthIssueScope, status string) ([]Issue, error) {
	var whereParts []string
	var args []any

	nextArg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}

	if len(scope.HospitalIDs) > 0 {
		// Hospital tier: issues linked to any of the managed hospitals.
		// pgx accepts []int directly for ANY($1::int[]).
		ph := nextArg(scope.HospitalIDs)
		whereParts = append(whereParts, "i.hospital_id = ANY("+ph+"::int[])")
	} else if len(scope.DistrictIDs) > 0 {
		// District tier: health issues within the officer's district(s).
		whereParts = append(whereParts, "i.department_slug = 'health'")
		ph := nextArg(scope.DistrictIDs)
		whereParts = append(whereParts, "i.district_id = ANY("+ph+"::int[])")
	} else if scope.Ministry {
		// Ministry tier: every health-department issue, statewide.
		whereParts = append(whereParts, "i.department_slug = 'health'")
	} else {
		// District/hospital tier with no resolvable assignment: fail closed —
		// return an empty set rather than every statewide health issue.
		return []Issue{}, nil
	}

	whereParts = append(whereParts, "i.is_public = TRUE")

	if status == "open" {
		whereParts = append(whereParts, "i.status NOT IN ('resolved','rejected','closed')")
	}

	where := strings.Join(whereParts, " AND ")
	query := issueSelect + " WHERE " + where + " ORDER BY i.created_at DESC"

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Issue
	for rows.Next() {
		iss, err := scanIssue(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, iss)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if out == nil {
		out = []Issue{}
	}

	// Flag which issues already have an official reply, in one bulk query, so the
	// portal's "Has official reply" badge/filter is reliable on first load
	// (previously it depended on lazily-loading each issue's timeline).
	if len(out) > 0 {
		ids := make([]int, len(out))
		for i := range out {
			ids[i] = out[i].ID
		}
		replied, rerr := s.issueIDsWithOfficialReply(ctx, ids)
		if rerr != nil {
			return nil, rerr
		}
		for i := range out {
			if replied[out[i].ID] {
				out[i].HasOfficialReply = true
			}
		}
	}
	return out, nil
}

// issueIDsWithOfficialReply returns the subset of the given issue IDs that have
// at least one official (badged) reply in their update thread.
func (s *IssueStore) issueIDsWithOfficialReply(ctx context.Context, ids []int) (map[int]bool, error) {
	out := make(map[int]bool, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT issue_id
		FROM issue_updates
		WHERE is_official = TRUE AND issue_id = ANY($1::int[])`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

// HealthIssueScopeCheck fetches department/district/hospital info for a single
// issue. Used by the portal reply handler to verify scope before posting.
// deptHealth is true when the issue belongs to department_slug='health'.
func (s *IssueStore) HealthIssueScopeCheck(ctx context.Context, issueID int) (deptHealth bool, districtID int, hospitalID int, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT department_slug = 'health',
		       COALESCE(district_id, 0),
		       COALESCE(hospital_id, 0)
		FROM issues
		WHERE id = $1`, issueID).Scan(&deptHealth, &districtID, &hospitalID)
	return
}
