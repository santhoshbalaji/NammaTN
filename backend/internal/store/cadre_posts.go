package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CadrePostStore backs the X3 eligibility registry (docs/nrd-hrm-departmental-
// portals.md §3.2, item 2): HRM's actual mandate is uniform service rules
// across departments, and this table is the citizen/portal-facing surface of
// that mandate — what recruitment method, feeder post, qualifying service and
// eligibility it takes to hold a given post. Every row is CURATED, never
// derived: eligibility text and recruitment mechanics live in TN Special
// Rules and TNPSC notifications (PDF/prose, bucket B in §10.1), so this store
// only ever writes what SeedCuratedCadrePosts (or a future HRM authoring UI)
// puts in — never an inferred or estimated rule. See §7: no invented
// eligibility, ever; an empty result for a post/department is the honest
// answer when nothing has been curated yet.
type CadrePostStore struct {
	pool *pgxpool.Pool
}

func NewCadrePostStore(pool *pgxpool.Pool) *CadrePostStore {
	return &CadrePostStore{pool: pool}
}

// validCadrePostTypes / validRecruitmentMethods are the closed enums the
// schema comment documents; enforced in Upsert so a future authoring path
// (portal editor) cannot silently write a typo'd value the frontend has no
// copy for.
var validCadrePostTypes = map[string]bool{"ais": true, "state": true, "subordinate": true}
var validRecruitmentMethods = map[string]bool{"": true, "direct": true, "promotion": true, "both": true}

// EnsureSchema creates the cadre_posts table if absent. Safe to re-run on
// every boot (existing DB volumes bootstrap here rather than from db/init,
// which only runs on a fresh volume).
func (s *CadrePostStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS cadre_posts (
			id                 SERIAL PRIMARY KEY,
			designation        TEXT        NOT NULL,
			cadre_type         TEXT        NOT NULL, -- 'ais' | 'state' | 'subordinate'
			service            TEXT        NOT NULL DEFAULT '',
			department_slug    TEXT        NOT NULL DEFAULT '', -- '' = cross-department post
			recruitment_method TEXT        NOT NULL DEFAULT '', -- 'direct' | 'promotion' | 'both' | ''
			feeder_category    TEXT        NOT NULL DEFAULT '',
			qualifying_service TEXT        NOT NULL DEFAULT '',
			eligibility        TEXT        NOT NULL DEFAULT '',
			source             TEXT        NOT NULL DEFAULT '',
			source_url         TEXT        NOT NULL DEFAULT '',
			updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE (designation, department_slug)
		);
		CREATE INDEX IF NOT EXISTS idx_cadre_posts_department ON cadre_posts (department_slug);
		CREATE INDEX IF NOT EXISTS idx_cadre_posts_cadre_service ON cadre_posts (cadre_type, service);`)
	return err
}

// CadrePost is one post's eligibility/service-rules entry — the read shape
// returned by List/Get/ForDepartment and embedded as keyPosts on GET
// /departments/{slug}/workforce.
type CadrePost struct {
	ID                int       `json:"id"`
	Designation       string    `json:"designation"`
	CadreType         string    `json:"cadreType"` // 'ais' | 'state' | 'subordinate'
	Service           string    `json:"service,omitempty"`
	DepartmentSlug    string    `json:"departmentSlug,omitempty"` // '' = cross-department post
	RecruitmentMethod string    `json:"recruitmentMethod,omitempty"`
	FeederCategory    string    `json:"feederCategory,omitempty"`
	QualifyingService string    `json:"qualifyingService,omitempty"`
	Eligibility       string    `json:"eligibility,omitempty"`
	Source            string    `json:"source"`
	SourceURL         string    `json:"sourceUrl,omitempty"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

// CadrePostInput is the write shape for Upsert — what the curated seed (and
// any future HRM authoring UI) populates. ID and UpdatedAt are server-assigned.
type CadrePostInput struct {
	Designation       string
	CadreType         string
	Service           string
	DepartmentSlug    string
	RecruitmentMethod string
	FeederCategory    string
	QualifyingService string
	Eligibility       string
	Source            string
	SourceURL         string
}

// Upsert idempotently writes one cadre-post row, keyed by (designation,
// department_slug). Re-running with the same key just refreshes the row.
// Rejects an unrecognised cadre_type/recruitment_method and — the §7 honesty
// gate — a missing Source: eligibility text without a citation must never
// reach the table.
func (s *CadrePostStore) Upsert(ctx context.Context, in CadrePostInput) error {
	if !validCadrePostTypes[in.CadreType] {
		return fmt.Errorf("cadre_posts: invalid cadre_type %q (want ais|state|subordinate)", in.CadreType)
	}
	if !validRecruitmentMethods[in.RecruitmentMethod] {
		return fmt.Errorf("cadre_posts: invalid recruitment_method %q (want direct|promotion|both|'')", in.RecruitmentMethod)
	}
	if in.Source == "" {
		return fmt.Errorf("cadre_posts: source is required — never seed eligibility without a citation (§7)")
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO cadre_posts
			(designation, cadre_type, service, department_slug, recruitment_method,
			 feeder_category, qualifying_service, eligibility, source, source_url, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, now())
		ON CONFLICT (designation, department_slug) DO UPDATE SET
			cadre_type         = EXCLUDED.cadre_type,
			service            = EXCLUDED.service,
			recruitment_method = EXCLUDED.recruitment_method,
			feeder_category    = EXCLUDED.feeder_category,
			qualifying_service = EXCLUDED.qualifying_service,
			eligibility        = EXCLUDED.eligibility,
			source             = EXCLUDED.source,
			source_url         = EXCLUDED.source_url,
			updated_at         = now()`,
		in.Designation, in.CadreType, in.Service, in.DepartmentSlug, in.RecruitmentMethod,
		in.FeederCategory, in.QualifyingService, in.Eligibility, in.Source, in.SourceURL)
	return err
}

const cadrePostSelectCols = `id, designation, cadre_type, service, department_slug, recruitment_method,
	feeder_category, qualifying_service, eligibility, source, source_url, updated_at`

func scanCadrePost(row interface{ Scan(dest ...any) error }) (*CadrePost, error) {
	var p CadrePost
	if err := row.Scan(&p.ID, &p.Designation, &p.CadreType, &p.Service, &p.DepartmentSlug, &p.RecruitmentMethod,
		&p.FeederCategory, &p.QualifyingService, &p.Eligibility, &p.Source, &p.SourceURL, &p.UpdatedAt); err != nil {
		return nil, err
	}
	return &p, nil
}

// Get returns one cadre post by id, or (nil, nil) when absent.
func (s *CadrePostStore) Get(ctx context.Context, id int) (*CadrePost, error) {
	p, err := scanCadrePost(s.pool.QueryRow(ctx, `SELECT `+cadrePostSelectCols+` FROM cadre_posts WHERE id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return p, nil
}

// CadrePostFilter narrows List to a department and/or cadre type; both are
// optional — an empty filter returns the whole registry.
type CadrePostFilter struct {
	DepartmentSlug string
	CadreType      string
}

// List returns cadre posts matching an optional department/cadre-type filter,
// ordered for stable display. This is the general-purpose accessor backing
// GET /cadre-posts; ForDepartment (below) is the department-page composite.
func (s *CadrePostStore) List(ctx context.Context, f CadrePostFilter) ([]CadrePost, error) {
	query := `SELECT ` + cadrePostSelectCols + ` FROM cadre_posts WHERE TRUE`
	args := []any{}
	if f.DepartmentSlug != "" {
		args = append(args, f.DepartmentSlug)
		query += fmt.Sprintf(" AND department_slug = $%d", len(args))
	}
	if f.CadreType != "" {
		args = append(args, f.CadreType)
		query += fmt.Sprintf(" AND cadre_type = $%d", len(args))
	}
	query += " ORDER BY department_slug, designation"
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCadrePosts(rows)
}

// ForDepartment returns every post that applies to one department: posts it
// owns (department_slug = slug) plus cross-department posts (department_slug
// = ”) such as District Collector. This is the read path for the keyPosts
// field on GET /departments/{slug}/workforce (docs/nrd-hrm-departmental-
// portals.md §3.2). Department-specific posts sort first.
func (s *CadrePostStore) ForDepartment(ctx context.Context, slug string) ([]CadrePost, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+cadrePostSelectCols+`
		FROM cadre_posts
		WHERE department_slug = $1 OR department_slug = ''
		ORDER BY department_slug DESC, designation`, slug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCadrePosts(rows)
}

func scanCadrePosts(rows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}) ([]CadrePost, error) {
	out := []CadrePost{}
	for rows.Next() {
		var p CadrePost
		if err := rows.Scan(&p.ID, &p.Designation, &p.CadreType, &p.Service, &p.DepartmentSlug, &p.RecruitmentMethod,
			&p.FeederCategory, &p.QualifyingService, &p.Eligibility, &p.Source, &p.SourceURL, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// ---- Curated seed: eligibility registry starter set (§7 honesty gate) ----
//
// curatedCadrePostsSeed is DELIBERATELY SMALL: only posts whose recruitment
// mechanics and eligibility are genuinely public and citable against a named
// TN Special Rules chapter or TNPSC notification, kept deliberately GENERIC
// where a precise figure (e.g. an exact number of years of qualifying
// service) would be drift-prone or unverified from here — "as prescribed in
// the Special Rules" rather than an invented number. Extend this slice only
// once a specific rule/notification has actually been read, never by
// extrapolating from a comparable post.
var curatedCadrePostsSeed = []CadrePostInput{
	{
		Designation:       "Deputy Collector",
		CadreType:         "state",
		Service:           "Tamil Nadu Civil Service (Executive Branch)",
		DepartmentSlug:    "", // cross-department: Deputy Collectors serve across Revenue field units statewide
		RecruitmentMethod: "both",
		FeederCategory:    "Deputy Tahsildar / Assistant Section Officer (Secretariat) and other prescribed Group I feeder posts",
		QualifyingService: "qualifying service in the feeder grade as prescribed in the Special Rules",
		Eligibility: "Recruited partly by direct TNPSC Group I examination (a recognised university degree and the " +
			"prescribed age limits) and partly by promotion from feeder categories who have completed the " +
			"qualifying service prescribed in the Special Rules.",
		Source:    "Tamil Nadu Special Rules for the Tamil Nadu Civil Service (Executive Branch); TNPSC Group I Services Combined Civil Services Examination notification",
		SourceURL: "https://www.tnpsc.gov.in/",
	},
	{
		Designation:       "District Collector",
		CadreType:         "ais",
		Service:           "IAS",
		DepartmentSlug:    "", // cross-department: one Collector per district, not owned by a single secretariat department
		RecruitmentMethod: "both",
		FeederCategory:    "Indian Administrative Service cadre — direct recruits (UPSC Civil Services Examination) or officers promoted/inducted from the Tamil Nadu Civil Service",
		QualifyingService: "IAS seniority and service conditions prescribed for a District Collector-level posting under the state's cadre management norms",
		Eligibility: "Held by an IAS officer of the Tamil Nadu cadre, allotted either directly through the UPSC Civil " +
			"Services Examination or by promotion/deputation from the state civil service, subject to the seniority " +
			"and service conditions the state government and DoPT prescribe for the posting.",
		Source:    "All India Services Act, 1951 and the All India Services (Conditions of Service) framework; Government of Tamil Nadu cadre allocation orders",
		SourceURL: "https://dopt.gov.in/",
	},
	{
		Designation:       "Assistant Director (Geology)",
		CadreType:         "state",
		Service:           "Tamil Nadu Geology and Mining Service",
		DepartmentSlug:    "natural-resources",
		RecruitmentMethod: "both",
		FeederCategory:    "Geologist / Assistant Geologist, Directorate of Geology and Mining",
		QualifyingService: "qualifying service in the feeder grade as prescribed in the DGM Special Rules",
		Eligibility: "A postgraduate degree in Geology/Applied Geology (M.Sc. or equivalent) from a recognised " +
			"university is the prescribed academic qualification; the post is filled partly by direct TNPSC " +
			"recruitment and partly by promotion from the feeder grade after the qualifying service prescribed in " +
			"the Special Rules.",
		Source:    "Tamil Nadu Directorate of Geology and Mining Service Special Rules",
		SourceURL: "https://tnmines.tn.gov.in/",
	},
	{
		Designation:       "Tahsildar",
		CadreType:         "subordinate",
		Service:           "Tamil Nadu Revenue Subordinate Service",
		DepartmentSlug:    "revenue-disaster-management",
		RecruitmentMethod: "both",
		FeederCategory:    "Deputy Tahsildar",
		QualifyingService: "qualifying service in the Deputy Tahsildar grade as prescribed in the Special Rules",
		Eligibility: "Recruited partly by direct TNPSC Combined Civil Services Examination (Group II) and partly by " +
			"promotion from Deputy Tahsildars who have completed the qualifying service prescribed in the Special Rules.",
		Source:    "Tamil Nadu Special Rules for the Tamil Nadu Revenue Subordinate Service; TNPSC Combined Civil Services Examination (Group II) notification",
		SourceURL: "https://www.tnpsc.gov.in/",
	},
}

// SeedCuratedCadrePosts inserts/refreshes the starter set above. Idempotent
// (ON CONFLICT DO UPDATE via Upsert) and safe to re-run every boot. Returns
// the number of rows written.
func (s *CadrePostStore) SeedCuratedCadrePosts(ctx context.Context) (int, error) {
	n := 0
	for _, row := range curatedCadrePostsSeed {
		if err := s.Upsert(ctx, row); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}
