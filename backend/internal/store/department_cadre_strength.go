package store

import (
	"context"
	"sort"

	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/hrmdata"
)

// DepartmentCadreStrengthStore backs the X2 workforce-ownership interlink
// (docs/nrd-hrm-departmental-portals.md §3.2): each department "owns" its
// staff strength, split into two very different data qualities that must
// never be blurred (see §7 — data & honesty guardrails):
//
//   - AIS (IAS/IPS/IFS) "filled" counts are DERIVED, live, and real — computed
//     by counting ais_officers rows whose department_slug (the officer's
//     current posting, resolved to a department — see hrmsync.
//     ResolveDepartmentSlug and AISOfficerStore.SeedOfficers) matches and
//     whose status is 'Active'. Nothing is stored for these; DerivedAISCounts
//     recomputes them on every read.
//   - State/subordinate cadre sanctioned & filled strength is NOT derivable
//     from anything in the platform — it comes only from curated, sourced
//     figures (CAG "Sanctioned Strength & Men in Position" statements, HRM
//     policy notes, department staff-strength returns). Those rows live in
//     department_cadre_strength, entered only when a real citable figure
//     exists (see SeedCuratedCadreStrength / SeedFromStaffStrength). An empty
//     result for a department is the honest answer when no sourced figure has
//     been curated yet — never a guessed number.
type DepartmentCadreStrengthStore struct {
	pool *pgxpool.Pool
}

func NewDepartmentCadreStrengthStore(pool *pgxpool.Pool) *DepartmentCadreStrengthStore {
	return &DepartmentCadreStrengthStore{pool: pool}
}

// EnsureSchema creates the department_cadre_strength table if absent (existing
// DB volumes bootstrap here rather than from db/init, which only runs on a
// fresh volume).
func (s *DepartmentCadreStrengthStore) EnsureSchema(ctx context.Context) error {
	// `designation` (the posting/grade within a service, '' = a whole-service
	// line) joined the primary key so a service can be broken down into its
	// individual postings, department-wise and rolled up in HRM. Fresh volumes
	// get the 4-column PK directly; existing volumes are migrated in place
	// (add the column, then swap the 3-column PK for the 4-column one).
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS department_cadre_strength (
			department_slug TEXT        NOT NULL,
			cadre_type      TEXT        NOT NULL, -- 'ais' | 'state' | 'subordinate'
			service         TEXT        NOT NULL DEFAULT '',
			designation     TEXT        NOT NULL DEFAULT '', -- posting/grade; '' = whole-service line
			sanctioned      INTEGER     NOT NULL DEFAULT 0,
			filled          INTEGER     NOT NULL DEFAULT 0,
			as_of           DATE,
			source          TEXT        NOT NULL DEFAULT '',
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			PRIMARY KEY (department_slug, cadre_type, service, designation)
		);
		ALTER TABLE department_cadre_strength
			ADD COLUMN IF NOT EXISTS designation TEXT NOT NULL DEFAULT '';
		DO $$
		BEGIN
			IF EXISTS (
				SELECT 1 FROM pg_constraint
				WHERE conname = 'department_cadre_strength_pkey'
				  AND array_length(conkey, 1) = 3
			) THEN
				ALTER TABLE department_cadre_strength DROP CONSTRAINT department_cadre_strength_pkey;
				ALTER TABLE department_cadre_strength
					ADD PRIMARY KEY (department_slug, cadre_type, service, designation);
			END IF;
		END $$;
		CREATE INDEX IF NOT EXISTS idx_department_cadre_strength_department
			ON department_cadre_strength (department_slug);`)
	return err
}

// CadreStrengthRow is one curated cadre-strength entry for a department. It is
// never used to carry AIS counts (those are always derived — see
// DerivedAISCounts); cadre_type on a row read back via ForDepartment /
// Workforce is 'state' or 'subordinate'.
type CadreStrengthRow struct {
	DepartmentSlug string `json:"-"`
	CadreType      string `json:"cadreType"` // 'state' | 'subordinate'
	Service        string `json:"service"`
	// Designation is the posting/grade within the service (e.g. "Executive
	// Engineer"); "" is a whole-service line. A service is either one ''-line
	// OR a set of named postings — never both — so totals are a plain SUM.
	Designation string `json:"designation"`
	Sanctioned  int    `json:"sanctioned"`
	Filled      int    `json:"filled"`
	AsOf        string `json:"asOf,omitempty"` // ISO date, e.g. "2024-03-31"
	Source      string `json:"source,omitempty"`
}

// Upsert idempotently writes one curated cadre-strength row, keyed by
// (department_slug, cadre_type, service). Re-running with the same key just
// refreshes the figures/source/as_of.
func (s *DepartmentCadreStrengthStore) Upsert(ctx context.Context, row CadreStrengthRow) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO department_cadre_strength
			(department_slug, cadre_type, service, designation, sanctioned, filled, as_of, source, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7,'')::date, $8, now())
		ON CONFLICT (department_slug, cadre_type, service, designation) DO UPDATE SET
			sanctioned = EXCLUDED.sanctioned,
			filled     = EXCLUDED.filled,
			as_of      = EXCLUDED.as_of,
			source     = EXCLUDED.source,
			updated_at = now()`,
		row.DepartmentSlug, row.CadreType, row.Service, row.Designation, row.Sanctioned, row.Filled, row.AsOf, row.Source)
	return err
}

// Delete removes one cadre-strength row identified by its full key
// (department_slug, cadre_type, service, designation). Returns the number of
// rows removed (0 if the key didn't exist).
func (s *DepartmentCadreStrengthStore) Delete(ctx context.Context, slug, cadreType, service, designation string) (int64, error) {
	tag, err := s.pool.Exec(ctx, `
		DELETE FROM department_cadre_strength
		WHERE department_slug = $1 AND cadre_type = $2 AND service = $3 AND designation = $4`,
		slug, cadreType, service, designation)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// ForDepartment returns every curated department_cadre_strength row for one
// department (any cadre_type), ordered for stable display. This is the
// general-purpose accessor; Workforce (below) is the composite read that
// backs the public endpoint and excludes 'ais' rows (AIS is always derived,
// never curated here).
func (s *DepartmentCadreStrengthStore) ForDepartment(ctx context.Context, slug string) ([]CadreStrengthRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT department_slug, cadre_type, service, designation, sanctioned, filled, COALESCE(as_of::text, ''), source
		FROM department_cadre_strength
		WHERE department_slug = $1
		ORDER BY cadre_type, service, designation`, slug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CadreStrengthRow{}
	for rows.Next() {
		var r CadreStrengthRow
		if err := rows.Scan(&r.DepartmentSlug, &r.CadreType, &r.Service, &r.Designation, &r.Sanctioned, &r.Filled, &r.AsOf, &r.Source); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// aisServices are the three All India Services shown on every department's
// panel, zero-filled even when a department has no posting mapped yet, so the
// API shape is stable regardless of data coverage.
var aisServices = []string{"IAS", "IPS", "IFS"}

// DerivedAISCounts computes, per service, how many Active AIS officers are
// CURRENTLY posted to a department — counted directly from
// ais_officers.department_slug, the officer's current posting resolved to a
// department (hrmsync.ResolveDepartmentSlug, applied at seed/sync time by
// AISOfficerStore.SeedOfficers / ReconcileFromPosts). This is deliberately a
// live query, not a stored figure: it always reflects the current roster.
//
// This literally means "as mapped from current_posting → department_slug"
// (§7 disclosure): an officer whose current_posting text could not be
// resolved to one of the 43 secretariat departments has department_slug = ”
// and is not counted against any department.
func (s *DepartmentCadreStrengthStore) DerivedAISCounts(ctx context.Context, slug string) (map[string]int, error) {
	counts := make(map[string]int, len(aisServices))
	for _, svc := range aisServices {
		counts[svc] = 0
	}
	rows, err := s.pool.Query(ctx, `
		SELECT service, COUNT(DISTINCT id)
		FROM ais_officers
		WHERE department_slug = $1 AND service = ANY($2) AND status = 'Active'
		GROUP BY service`, slug, aisServices)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var service string
		var n int
		if err := rows.Scan(&service, &n); err != nil {
			return nil, err
		}
		counts[service] = n
	}
	return counts, rows.Err()
}

// Workforce is the composite read backing GET /departments/{slug}/workforce —
// one department's owned staff strength (docs/nrd-hrm-departmental-portals.md
// §3.2). AIS is always derived and real; StateCadre is curated and may be
// empty (never fabricated — see §7 and the package doc comment above).
// KeyPosts (X3) is the eligibility/service-rules registry for posts that
// apply to this department — also curated, also may be empty.
type Workforce struct {
	DepartmentSlug string             `json:"-"`
	AIS            map[string]int     `json:"ais"`
	AISTotal       int                `json:"aisTotal"`
	StateCadre     []CadreStrengthRow `json:"stateCadre"`
	KeyPosts       []CadrePost        `json:"keyPosts"`
	Note           string             `json:"note,omitempty"`
}

// workforceNote discloses, in one sentence, how each half of the payload was
// produced — required reading before this ships on a public page (§7).
const workforceNote = "IAS/IPS/IFS counts are derived from each Active officer's current posting, resolved to a " +
	"department. State and subordinate cadre strength is shown only where a sourced figure has been " +
	"curated; an empty list means that figure is not yet available — it is never estimated."

// posts may be nil (callers that don't have a CadrePostStore wired up yet get
// an empty, never a fabricated, keyPosts list) — kept as an explicit
// parameter rather than a field on this store so DepartmentCadreStrengthStore
// does not need to depend on CadrePostStore's construction order in main.go.
func (s *DepartmentCadreStrengthStore) Workforce(ctx context.Context, slug string, posts *CadrePostStore) (*Workforce, error) {
	ais, err := s.DerivedAISCounts(ctx, slug)
	if err != nil {
		return nil, err
	}
	total := 0
	for _, n := range ais {
		total += n
	}
	rows, err := s.ForDepartment(ctx, slug)
	if err != nil {
		return nil, err
	}
	// Include every curated strength row — state, subordinate, AND ais. The `ais`
	// map above is the count of *named* officers (derived from postings); a
	// cadre_type='ais' row here is a *sanctioned/in-position strength* figure
	// (e.g. the Forest Dept's IFS 95 sanctioned / 85 in position from its staff-
	// strength statement), a different metric. Both are honest and both belong on
	// the page — dropping the ais strength row silently discarded real data.
	// Non-nil even when empty (a nil slice serializes as JSON null, which the
	// frontend's `stateCadre.length` would choke on). Includes every cadre_type.
	stateCadre := make([]CadreStrengthRow, 0, len(rows))
	stateCadre = append(stateCadre, rows...)
	keyPosts := []CadrePost{}
	if posts != nil {
		keyPosts, err = posts.ForDepartment(ctx, slug)
		if err != nil {
			return nil, err
		}
	}
	return &Workforce{
		DepartmentSlug: slug,
		AIS:            ais,
		AISTotal:       total,
		StateCadre:     stateCadre,
		KeyPosts:       keyPosts,
		Note:           workforceNote,
	}, nil
}

// ConsolidatedWorkforceRow is one department's row in the HRM cross-
// department cadre matrix (docs/nrd-hrm-departmental-portals.md §3.2 item 3,
// §6.2 — H1). AIS is always derived, live, and real — exactly the same
// number DerivedAISCounts/Workforce would return for this department.
// StateCadreCurated distinguishes "curated figures exist for this department
// and sum to these numbers" from "nothing has been curated yet": the latter
// must render as an honest "not available", never a fabricated 0 (§7) — the
// zero-value StateSanctioned/StateFilled below are meaningless unless
// StateCadreCurated is true.
type ConsolidatedWorkforceRow struct {
	DepartmentSlug    string         `json:"departmentSlug"`
	DepartmentName    string         `json:"departmentName"`
	AIS               map[string]int `json:"ais"`
	AISTotal          int            `json:"aisTotal"`
	StateCadreCurated bool           `json:"stateCadreCurated"`
	StateSanctioned   int            `json:"stateSanctioned"`
	StateFilled       int            `json:"stateFilled"`
}

// ConsolidatedWorkforce is the composite read backing GET
// /portal/hrm/cadre-strength (docs/nrd-hrm-departmental-portals.md §3.2 item
// 3, §6.2) — the HRM-only cross-department roll-up that answers "consolidated
// in the HRD". One row per department, for EVERY department (not just those
// with a mapped posting, so a department with zero AIS coverage still shows
// up rather than silently vanishing from the matrix).
//
// Deliberately three queries total, not one-per-department: the AIS count is
// grouped across all departments at once (same ais_officers.department_slug
// derivation as DerivedAISCounts, just without the WHERE department_slug =
// $1 filter), and the curated state/subordinate cadre rows are aggregated per
// department in a second grouped query. A third, tiny query supplies the full
// department list so departments with no AIS mapping and no curated cadre
// rows still appear, named, with honest zeros.
func (s *DepartmentCadreStrengthStore) ConsolidatedWorkforce(ctx context.Context) ([]ConsolidatedWorkforceRow, error) {
	byslug := map[string]*ConsolidatedWorkforceRow{}
	order := make([]string, 0, 64)

	deptRows, err := s.pool.Query(ctx, `SELECT slug, name FROM departments ORDER BY display_order, name`)
	if err != nil {
		return nil, err
	}
	for deptRows.Next() {
		var slug, name string
		if err := deptRows.Scan(&slug, &name); err != nil {
			deptRows.Close()
			return nil, err
		}
		row := &ConsolidatedWorkforceRow{DepartmentSlug: slug, DepartmentName: name, AIS: make(map[string]int, len(aisServices))}
		for _, svc := range aisServices {
			row.AIS[svc] = 0
		}
		byslug[slug] = row
		order = append(order, slug)
	}
	if err := deptRows.Err(); err != nil {
		deptRows.Close()
		return nil, err
	}
	deptRows.Close()

	// One grouped count for AIS officers across every department at once — the
	// same ais_officers.department_slug derivation DerivedAISCounts uses, just
	// without the WHERE department_slug = $1 filter. Officers whose posting
	// could not be resolved to a department (department_slug = '') fall
	// outside every department row here, same as DerivedAISCounts.
	aisRows, err := s.pool.Query(ctx, `
		SELECT department_slug, service, COUNT(DISTINCT id)
		FROM ais_officers
		WHERE department_slug <> '' AND service = ANY($1) AND status = 'Active'
		GROUP BY department_slug, service`, aisServices)
	if err != nil {
		return nil, err
	}
	for aisRows.Next() {
		var slug, service string
		var n int
		if err := aisRows.Scan(&slug, &service, &n); err != nil {
			aisRows.Close()
			return nil, err
		}
		if row, ok := byslug[slug]; ok {
			row.AIS[service] = n
			row.AISTotal += n
		}
	}
	if err := aisRows.Err(); err != nil {
		aisRows.Close()
		return nil, err
	}
	aisRows.Close()

	// Curated state/subordinate cadre, summed per department. A department
	// with zero rows here is UNCURATED, not "zero cadre" — StateCadreCurated
	// stays false and the sums stay at their zero default (§7 honesty gate).
	cadreRows, err := s.pool.Query(ctx, `
		SELECT department_slug, COALESCE(SUM(sanctioned),0), COALESCE(SUM(filled),0)
		FROM department_cadre_strength
		WHERE cadre_type <> 'ais'
		GROUP BY department_slug`)
	if err != nil {
		return nil, err
	}
	for cadreRows.Next() {
		var slug string
		var sanctioned, filled int
		if err := cadreRows.Scan(&slug, &sanctioned, &filled); err != nil {
			cadreRows.Close()
			return nil, err
		}
		if row, ok := byslug[slug]; ok {
			row.StateCadreCurated = true
			row.StateSanctioned = sanctioned
			row.StateFilled = filled
		}
	}
	if err := cadreRows.Err(); err != nil {
		cadreRows.Close()
		return nil, err
	}
	cadreRows.Close()

	out := make([]ConsolidatedWorkforceRow, 0, len(order))
	for _, slug := range order {
		out = append(out, *byslug[slug])
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].AISTotal != out[j].AISTotal {
			return out[i].AISTotal > out[j].AISTotal
		}
		return out[i].DepartmentName < out[j].DepartmentName
	})
	return out, nil
}

// ---- Curated seed: state/subordinate cadre strength (§7 honesty gate) ----
//
// curatedCadreStrengthSeed is DELIBERATELY EMPTY. State and subordinate cadre
// sanctioned/filled strength exists publicly (CAG "Sanctioned Strength & Men
// in Position" statements, per docs/nrd-hrm-departmental-portals.md §10.2),
// but as a per-department, per-service breakdown inside PDF tables that has
// not yet been extracted and verified against a citable page/table reference.
// Per §7 ("never fabricate numbers"), shipping a plausible-looking number
// without a checked citation is worse than shipping none: the honest state
// today is an empty curated set, so GET /departments/{slug}/workforce returns
// an empty stateCadre array and the UI shows an explicit "not available yet"
// state. Extend this slice (each row citing its `source` + `asOf`) once a
// specific CAG/HRM figure has actually been read off the source document —
// never estimated from department size, comparable departments, etc.
var curatedCadreStrengthSeed = []CadreStrengthRow{}

// SeedCuratedCadreStrength inserts only the rows above — currently none (see
// curatedCadreStrengthSeed doc comment). Idempotent and safe to re-run every
// boot: existing rows are refreshed via Upsert rather than duplicated.
// Returns the number of rows written (0 today).
func (s *DepartmentCadreStrengthStore) SeedCuratedCadreStrength(ctx context.Context) (int, error) {
	n := 0
	for _, row := range curatedCadreStrengthSeed {
		if err := s.Upsert(ctx, row); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// SeedFromStaffStrength idempotently upserts a batch of real, sourced
// departmental staff-strength rows (docs/nrd-hrm-departmental-portals.md
// §3.2/§7 — hrmdata.StaffStrength, or the equivalent parsed from a live
// sync), stamping every row with the same source/asOf citation. Unlike
// curatedCadreStrengthSeed (deliberately empty — see its doc comment above),
// this is the real, committed dataset: it is safe and correct to re-run every
// boot (Upsert refreshes rather than duplicates). Returns the number of rows
// written.
func (s *DepartmentCadreStrengthStore) SeedFromStaffStrength(ctx context.Context, rows []hrmdata.SeedCadreRow, source, asOf string) (int, error) {
	n := 0
	for _, r := range rows {
		if err := s.Upsert(ctx, CadreStrengthRow{
			DepartmentSlug: r.DepartmentSlug,
			CadreType:      r.CadreType,
			Service:        r.Service,
			Sanctioned:     r.Sanctioned,
			Filled:         r.Filled,
			AsOf:           asOf,
			Source:         source,
		}); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}
