// Package portalscope unifies the three department-portal scope idioms that grew
// up independently for /official/*, /police/*, and /health-portal/*:
//
//   - official: officialScopeSubquery — department + optional district, resolved
//     from official_assignments (store/issues.go).
//   - police: policeScopeExpr — an OR-of-active-assignments fragment over
//     station/unit/wing/state scopes, with the women-safety guard applied per
//     assignment (store/issues.go).
//   - health: hospitalScopeFilter / issueScopeFilter — ministry (no filter) /
//     district (ANY($n) over district ids) / hospital (ANY($n) over hospital
//     ids) tiers (store/hospital_insights.go), resolved the same way
//     handler/hospital_insights.go's PortalInsights does today.
//
// Scope normalizes all three into one value a generic /portal/* handler can
// resolve once (via Resolve) and then hand to any of the Portal* store methods
// via IssueWhere — without changing a single byte of the SQL the existing
// /official/*, /police/*, or /health-portal/* endpoints already run.
package portalscope

import (
	"context"
	"fmt"
	"strings"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/store"
)

// Kind identifies which of the three portal idioms a resolved Scope represents.
type Kind string

const (
	KindNone     Kind = ""
	KindOfficial Kind = "official"
	KindPolice   Kind = "police"
	KindHealth   Kind = "health"
	KindAdmin    Kind = "admin"
)

// Scope is the normalized result of resolving a signed-in portal user's
// department/jurisdiction. IsEmpty reports whether the caller has no resolvable
// assignment in any of the three idioms (e.g. an official role with zero active
// official_assignments rows) — the generic handler convention (see PoliceInsights)
// is to return a zero-value payload rather than an error in that case.
type Scope struct {
	Kind Kind

	// OFFICIAL: the userID whose active official_assignments scope the query.
	UserID string

	// POLICE: the officer's active assignments, each paired with its resolved
	// women-scoped flag (see store.AssignmentIsWomenScoped) — resolved once by
	// Resolve so IssueWhere itself never needs a ctx/db round trip.
	PoliceAssignments []PoliceScopeAssignment

	// HEALTH: ministry (HealthMinistry) / district (DistrictIDs) / hospital
	// (HospitalIDs). HealthMinistry must be set explicitly for the statewide
	// tier — a district/hospital caller with empty ID slices is NOT ministry and
	// IssueWhere fails closed for it (see healthIssueWhere).
	HealthMinistry    bool
	HealthDistrictIDs []int
	HealthHospitalIDs []int

	// ADMIN: set when a pure-admin caller (the "admin" role with no official/
	// police/health provisioning) is "acting as" a department via a validated
	// ?department=<slug> request param — see Resolve. Empty means no acting-as
	// department was requested (or the slug didn't match a real department),
	// which keeps today's statewide-admin behavior on /portal/* (IssueWhere
	// returns "TRUE" as it always has for this Kind).
	AdminDepartmentSlug string
}

// PoliceScopeAssignment pairs an active police assignment with its resolved
// women-scoped flag (see store.AssignmentIsWomenScoped) — resolved once, up
// front, by Resolve so IssueWhere can stay a pure string-building function.
type PoliceScopeAssignment struct {
	Assignment  store.PoliceAssignment
	WomenScoped bool
}

// IsEmpty reports whether the scope resolves to "nothing" — no active official
// assignment, no active police assignment, and (for health) not applicable here
// since ministry-tier is intentionally unfiltered and never empty. Handlers use
// this to short-circuit to a zero-value payload instead of running a query that
// would return all-zero aggregates anyway (official/police), matching the
// PoliceInsights convention of "empty scope, not an error".
func (s Scope) IsEmpty() bool {
	switch s.Kind {
	case KindOfficial:
		return s.UserID == ""
	case KindPolice:
		return len(s.PoliceAssignments) == 0
	case KindHealth, KindAdmin:
		return false
	default:
		return true
	}
}

// IssueWhere returns a parameterized WHERE fragment restricting issues (aliased
// alias, e.g. "i") to this scope, plus its args in order, with placeholders
// numbered from $argStart. For KindOfficial this is byte-for-byte the same
// predicate officialScopeSubquery has always produced (see
// store.OfficialScopeWhere, the single source of truth both sides call into).
func (s Scope) IssueWhere(alias string, argStart int) (string, []any) {
	switch s.Kind {
	case KindOfficial:
		sql, _ := store.OfficialScopeWhere(alias, argStart)
		return sql, []any{s.UserID}

	case KindPolice:
		return policeIssueWhere(alias, argStart, s.PoliceAssignments)

	case KindHealth:
		return healthIssueWhere(alias, argStart, s.HealthMinistry, s.HealthDistrictIDs, s.HealthHospitalIDs)

	case KindAdmin:
		if s.AdminDepartmentSlug != "" {
			// Acting-as: an admin browsing /portal/* with ?department=<slug> gets
			// the same statewide, department-only predicate a department lead
			// would (see store.DepartmentScopeWhere), so their Insights/Map tabs
			// reflect the acted-as department instead of everything.
			return store.DepartmentScopeWhere(alias, argStart), []any{s.AdminDepartmentSlug}
		}
		// Statewide, unfiltered — admin sees everything, mirroring the ministry
		// health tier's "no filter" convention.
		return "TRUE", nil

	default:
		// No resolvable scope: a predicate that matches nothing, so a caller that
		// forgets to check IsEmpty first still gets a safe (empty) result set
		// instead of accidentally seeing every issue.
		return "FALSE", nil
	}
}

// policeIssueWhere mirrors IssueStore.policeScopeExpr's OR-of-active-assignments
// fragment, rebuilt here against an arbitrary alias/argStart. The per-assignment
// clause shapes (station/wing/unit/state, with the women-safety guard) are
// re-derived rather than imported, since policeScopeExpr needs a live ctx +
// *IssueStore (it looks up each station's women-scoped flag) — Resolve does that
// lookup once, up front, and normalizes the result into womenScopedAssignment.
func policeIssueWhere(alias string, argStart int, assignments []PoliceScopeAssignment) (string, []any) {
	var clauses []string
	var args []any
	pos := argStart
	for _, pa := range assignments {
		if !pa.Assignment.Active {
			continue
		}
		clause, newArgs, newPos := policeAssignmentClause(alias, pos, pa.Assignment, pa.WomenScoped)
		if clause == "" {
			continue
		}
		clauses = append(clauses, clause)
		args = append(args, newArgs...)
		pos = newPos
	}
	if len(clauses) == 0 {
		return "FALSE", nil
	}
	joined := clauses[0]
	for _, c := range clauses[1:] {
		joined += " OR " + c
	}
	return "(" + joined + ")", args
}

// womenSafetyIssueExprFmt mirrors store's womenSafetyIssueExpr (unexported),
// parameterized on alias.
func womenSafetyIssueExprFmt(alias string) string {
	return fmt.Sprintf(`(%s.category_id IN (SELECT id FROM issue_categories WHERE slug = 'women-safety'))`, alias)
}

// policeAssignmentClause mirrors store.policeScopeCondition for a single
// assignment, returning (clause, args, nextArgPos).
func policeAssignmentClause(alias string, argPos int, a store.PoliceAssignment, womenScoped bool) (string, []any, int) {
	guard := func(cond string) string {
		if womenScoped {
			return cond
		}
		return "(" + cond + " AND NOT " + womenSafetyIssueExprFmt(alias) + ")"
	}

	switch a.Scope {
	case "station":
		if a.StationID == nil {
			return "", nil, argPos
		}
		clause := guard(fmt.Sprintf("%s.police_station_id = $%d", alias, argPos))
		return clause, []any{*a.StationID}, argPos + 1

	case "wing":
		slug := strings.TrimSpace(a.WingSlug)
		if slug == "" {
			return "", nil, argPos
		}
		clause := guard(fmt.Sprintf("%s.wing_slug = $%d", alias, argPos))
		return clause, []any{slug}, argPos + 1

	case "unit":
		if a.UnitID == nil {
			return "", nil, argPos
		}
		clause := guard(fmt.Sprintf(`%s.police_station_id IN (
			SELECT ps.id FROM police_stations ps
			WHERE ps.district_id = (
				SELECT pu.revenue_district_id FROM police_units pu WHERE pu.id = $%d
			)
		)`, alias, argPos))
		return clause, []any{*a.UnitID}, argPos + 1

	case "state":
		clause := guard(fmt.Sprintf("(%s.police_station_id IS NOT NULL OR (%s.wing_slug IS NOT NULL AND %s.wing_slug <> ''))", alias, alias, alias))
		return clause, nil, argPos

	default:
		return "", nil, argPos
	}
}

// healthIssueWhere mirrors store.issueScopeFilter: ministry (all health-dept
// issues) / district (ANY($n) over district ids) / hospital (ANY($n) over
// hospital ids). A non-ministry caller with empty id slices fails closed
// ("FALSE") rather than widening to the statewide health predicate.
func healthIssueWhere(alias string, argStart int, ministry bool, districtIDs, hospitalIDs []int) (string, []any) {
	switch {
	case len(hospitalIDs) > 0:
		return fmt.Sprintf("%s.is_public AND %s.hospital_id = ANY($%d::int[])", alias, alias, argStart),
			[]any{hospitalIDs}
	case len(districtIDs) > 0:
		return fmt.Sprintf("%s.is_public AND %s.department_slug = $%d AND %s.district_id = ANY($%d::int[])",
				alias, alias, argStart, alias, argStart+1),
			[]any{"health", districtIDs}
	case ministry:
		return fmt.Sprintf("%s.is_public AND %s.department_slug = $%d", alias, alias, argStart),
			[]any{"health"}
	default:
		// District/hospital tier with no resolvable assignment: fail closed.
		return "FALSE", nil
	}
}

// Deps carries the stores Resolve needs to look up a caller's assignments in
// each of the three idioms.
type Deps struct {
	Officials   *store.OfficialStore
	Police      *store.PoliceAssignmentStore
	Hospitals   *store.HospitalStore
	Issues      *store.IssueStore      // needed to resolve each police assignment's women-scoped flag
	Departments *store.DepartmentStore // needed to validate an admin's ?department= acting-as slug
}

// Resolve determines a signed-in portal user's Scope from their JWT roles, with
// role precedence official → police → health → admin (the first matching role
// wins, mirroring how a user is provisioned into exactly one portal in practice).
// Returns an empty Scope (Kind unset, IsEmpty() true) when none of the roles
// resolve to an actual assignment, so handlers can return a zero-value payload
// instead of erroring — the PoliceInsights convention.
//
// adminDepartmentSlug is the caller's raw ?department= query param, only
// consulted for the admin case (see the "admin" branch below): a real official/
// police/health assignment always wins over it, so a provisioned officer can
// never have their own scope narrowed (or widened) by a stray query param.
func Resolve(ctx context.Context, claims *auth.Claims, deps Deps, adminDepartmentSlug string) (Scope, error) {
	if claims == nil {
		return Scope{}, nil
	}

	switch {
	case hasRole(claims.Roles, "official"):
		return Scope{Kind: KindOfficial, UserID: claims.UserID}, nil

	case hasRole(claims.Roles, "police"):
		assignments, err := deps.Police.ListForUser(ctx, claims.UserID)
		if err != nil {
			return Scope{}, err
		}
		resolved := make([]PoliceScopeAssignment, 0, len(assignments))
		for _, a := range assignments {
			if !a.Active {
				continue
			}
			resolved = append(resolved, PoliceScopeAssignment{
				Assignment:  a,
				WomenScoped: deps.Issues.AssignmentIsWomenScoped(ctx, a),
			})
		}
		return Scope{Kind: KindPolice, PoliceAssignments: resolved}, nil

	case hasRole(claims.Roles, "health_dept"):
		// Ministry tier: ministry ADMINS and health_dept both get statewide, per
		// handler/hospital_insights.go's PortalInsights precedent.
		return Scope{Kind: KindHealth, HealthMinistry: true}, nil

	case hasRole(claims.Roles, "health_district"):
		districts, err := deps.Hospitals.DistrictsForOfficer(ctx, claims.UserID)
		if err != nil {
			return Scope{}, err
		}
		ids := make([]int, len(districts))
		for i, d := range districts {
			ids[i] = d.ID
		}
		return Scope{Kind: KindHealth, HealthDistrictIDs: ids}, nil

	case hasRole(claims.Roles, "hospital_manager"):
		hosp, err := deps.Hospitals.ListManagedByUser(ctx, claims.UserID)
		if err != nil {
			return Scope{}, err
		}
		ids := make([]int, len(hosp))
		for i, h := range hosp {
			ids[i] = h.ID
		}
		return Scope{Kind: KindHealth, HealthHospitalIDs: ids}, nil

	case hasRole(claims.Roles, "admin"):
		slug := strings.TrimSpace(adminDepartmentSlug)
		if slug != "" && deps.Departments != nil {
			if _, err := deps.Departments.GetCatalog(ctx, slug); err == nil {
				return Scope{Kind: KindAdmin, AdminDepartmentSlug: slug}, nil
			}
			// Unknown slug: fall through to the statewide default rather than
			// erroring — an admin typo'ing ?department= should see the same
			// statewide view they'd get without the param, not a 500.
		}
		return Scope{Kind: KindAdmin}, nil

	default:
		return Scope{}, nil
	}
}

func hasRole(roles []string, want string) bool {
	for _, r := range roles {
		if r == want {
			return true
		}
	}
	return false
}
