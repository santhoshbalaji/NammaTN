package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Commitment is a government promise/pledge attributed to a department.
type Commitment struct {
	ID                   int       `json:"id"`
	DepartmentSlug       string    `json:"departmentSlug"`
	Title                string    `json:"title"`
	Description          string    `json:"description,omitempty"`
	Kind                 string    `json:"kind,omitempty"` // manifesto | budget | scheme | other
	Status               string    `json:"status"`         // promised | in_progress | achieved | stalled | dropped
	Target               string    `json:"target,omitempty"`
	SourceURL            string    `json:"sourceUrl,omitempty"`
	CreatedAt            time.Time `json:"createdAt"`
	UpdatedAt            time.Time `json:"updatedAt"`
	RelatedCategorySlugs []string  `json:"relatedCategorySlugs,omitempty"`
	DistrictID           *int      `json:"districtId,omitempty"`
	OpenIssueCount       int       `json:"openIssueCount,omitempty"`
	// Delivery (commitment_evidence.go): the furthest stage with a dated
	// official document, the documents themselves, and the official terms
	// where they differ from the pledge. Filled by the announcements reads.
	DepartmentName     string               `json:"departmentName,omitempty"`
	Stage              string               `json:"stage,omitempty"`
	StagePartial       bool                 `json:"stagePartial,omitempty"`
	GovVersion         string               `json:"govVersion,omitempty"`
	GovVersionURL      string               `json:"govVersionUrl,omitempty"`
	LatestEvidenceDate string               `json:"latestEvidenceDate,omitempty"`
	Evidence           []CommitmentEvidence `json:"evidence,omitempty"`
}

// Achievement is a delivered outcome, optionally tied to the commitment it fulfils.
type Achievement struct {
	ID             int       `json:"id"`
	DepartmentSlug string    `json:"departmentSlug"`
	Title          string    `json:"title"`
	Description    string    `json:"description,omitempty"`
	AchievedOn     string    `json:"achievedOn,omitempty"`
	CommitmentID   *int      `json:"commitmentId,omitempty"`
	SourceURL      string    `json:"sourceUrl,omitempty"`
	CreatedAt      time.Time `json:"createdAt"`
	AchievedDate   *string   `json:"achievedDate,omitempty"` // ISO date string "YYYY-MM-DD" or nil
}

// ProgressSummary holds the per-department commitment counts by status.
type ProgressSummary struct {
	TotalCommitments  int `json:"totalCommitments"`
	Promised          int `json:"promised"`
	InProgress        int `json:"inProgress"`
	Achieved          int `json:"achieved"`
	Stalled           int `json:"stalled"`
	Dropped           int `json:"dropped"`
	TotalAchievements int `json:"totalAchievements"`
}

// DepartmentProgress is the full progress payload for one department.
type DepartmentProgress struct {
	Summary      ProgressSummary `json:"summary"`
	Commitments  []Commitment    `json:"commitments"`
	Achievements []Achievement   `json:"achievements"`
}

// SectorScorecard rolls commitment progress up to a sector (department category).
type SectorScorecard struct {
	Category         string `json:"category"`
	Departments      int    `json:"departments"`
	TotalCommitments int    `json:"totalCommitments"`
	Achieved         int    `json:"achieved"`
	InProgress       int    `json:"inProgress"`
	Promised         int    `json:"promised"`
}

// CommitmentInput is the create/update payload for a commitment.
type CommitmentInput struct {
	DepartmentSlug       string
	Title                string
	Description          string
	Kind                 string
	Status               string
	Target               string
	SourceURL            string
	RelatedCategorySlugs []string
	DistrictID           *int
}

// AchievementInput is the create/update payload for an achievement.
type AchievementInput struct {
	DepartmentSlug string
	Title          string
	Description    string
	AchievedOn     string
	CommitmentID   *int
	SourceURL      string
	AchievedDate   string // ISO date "YYYY-MM-DD", optional
}

type ProgressStore struct {
	pool *pgxpool.Pool
}

func NewProgressStore(pool *pgxpool.Pool) *ProgressStore {
	return &ProgressStore{pool: pool}
}

// EnsureSchema creates the progress tables if absent (existing DB volumes bootstrap
// here; db/init SQL only runs on a fresh volume).
func (s *ProgressStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS commitments (
			id              SERIAL PRIMARY KEY,
			department_slug TEXT NOT NULL,
			title           TEXT NOT NULL,
			description     TEXT NOT NULL DEFAULT '',
			kind            TEXT NOT NULL DEFAULT 'other',
			status          TEXT NOT NULL DEFAULT 'promised'
			                  CHECK (status IN ('promised','in_progress','achieved','stalled','dropped')),
			target          TEXT NOT NULL DEFAULT '',
			source_url      TEXT NOT NULL DEFAULT '',
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE TABLE IF NOT EXISTS achievements (
			id              SERIAL PRIMARY KEY,
			department_slug TEXT NOT NULL,
			title           TEXT NOT NULL,
			description     TEXT NOT NULL DEFAULT '',
			achieved_on     TEXT NOT NULL DEFAULT '',
			commitment_id   INTEGER REFERENCES commitments (id) ON DELETE SET NULL,
			source_url      TEXT NOT NULL DEFAULT '',
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_commitments_department ON commitments (department_slug);
		CREATE INDEX IF NOT EXISTS idx_commitments_status ON commitments (status);
		CREATE INDEX IF NOT EXISTS idx_achievements_department ON achievements (department_slug);
		CREATE INDEX IF NOT EXISTS idx_achievements_commitment ON achievements (commitment_id);
		ALTER TABLE commitments ADD COLUMN IF NOT EXISTS related_category_slugs TEXT[] NOT NULL DEFAULT '{}';
		ALTER TABLE commitments ADD COLUMN IF NOT EXISTS district_id INTEGER REFERENCES districts (id) ON DELETE SET NULL;
		CREATE INDEX IF NOT EXISTS idx_commitments_district ON commitments (district_id);
		ALTER TABLE achievements ADD COLUMN IF NOT EXISTS achieved_date DATE;
		CREATE INDEX IF NOT EXISTS idx_achievements_date ON achievements (achieved_date DESC NULLS LAST);`)
	return err
}

func (s *ProgressStore) IsSeeded(ctx context.Context) (bool, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM commitments`).Scan(&n)
	return n > 0, err
}

func scanCommitment(row interface{ Scan(...any) error }) (Commitment, error) {
	var c Commitment
	err := row.Scan(&c.ID, &c.DepartmentSlug, &c.Title, &c.Description, &c.Kind,
		&c.Status, &c.Target, &c.SourceURL, &c.CreatedAt, &c.UpdatedAt,
		&c.RelatedCategorySlugs, &c.DistrictID)
	return c, err
}

const commitmentCols = `id, department_slug, title, COALESCE(description,''), COALESCE(kind,'other'),
	status, COALESCE(target,''), COALESCE(source_url,''), created_at, updated_at,
	COALESCE(related_category_slugs, '{}'), district_id`

// ListCommitments returns a department's commitments, newest-first by status priority.
func (s *ProgressStore) ListCommitments(ctx context.Context, slug string) ([]Commitment, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+commitmentCols+`
		FROM commitments WHERE department_slug = $1
		ORDER BY CASE status WHEN 'achieved' THEN 0 WHEN 'in_progress' THEN 1 WHEN 'promised' THEN 2
			WHEN 'stalled' THEN 3 ELSE 4 END, updated_at DESC`, slug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Commitment
	for rows.Next() {
		c, err := scanCommitment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ListAchievements returns a department's achievements, newest-first.
func (s *ProgressStore) ListAchievements(ctx context.Context, slug string) ([]Achievement, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, department_slug, title, COALESCE(description,''), COALESCE(achieved_on,''),
			commitment_id, COALESCE(source_url,''), created_at,
			achieved_date::TEXT
		FROM achievements WHERE department_slug = $1
		ORDER BY created_at DESC`, slug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Achievement
	for rows.Next() {
		var a Achievement
		var achievedDate *string
		if err := rows.Scan(&a.ID, &a.DepartmentSlug, &a.Title, &a.Description, &a.AchievedOn,
			&a.CommitmentID, &a.SourceURL, &a.CreatedAt, &achievedDate); err != nil {
			return nil, err
		}
		a.AchievedDate = achievedDate
		out = append(out, a)
	}
	return out, rows.Err()
}

// GetDepartmentProgress returns commitments + achievements + a status summary.
// Commitments with related_category_slugs get their open_issue_count populated
// via a single SQL query that counts unresolved issues matching those categories.
func (s *ProgressStore) GetDepartmentProgress(ctx context.Context, slug string) (*DepartmentProgress, error) {
	commitments, err := s.ListCommitments(ctx, slug)
	if err != nil {
		return nil, err
	}
	achievements, err := s.ListAchievements(ctx, slug)
	if err != nil {
		return nil, err
	}

	// Populate OpenIssueCount: for each commitment that has relatedCategorySlugs,
	// count open issues whose category matches any of those slugs.
	// Use a single subquery per commitment (department pages are small, so N+1 is fine here).
	for i, c := range commitments {
		if len(c.RelatedCategorySlugs) == 0 {
			continue
		}
		var n int
		err := s.pool.QueryRow(ctx, `
			SELECT COUNT(*) FROM issues i
			JOIN issue_categories ic ON ic.id = i.category_id
			WHERE ic.slug = ANY($1)
			  AND i.status NOT IN ('resolved', 'rejected', 'closed')`,
			c.RelatedCategorySlugs).Scan(&n)
		if err == nil {
			commitments[i].OpenIssueCount = n
		}
	}

	out := &DepartmentProgress{Commitments: commitments, Achievements: achievements}
	out.Summary.TotalCommitments = len(commitments)
	out.Summary.TotalAchievements = len(achievements)
	for _, c := range commitments {
		switch c.Status {
		case "promised":
			out.Summary.Promised++
		case "in_progress":
			out.Summary.InProgress++
		case "achieved":
			out.Summary.Achieved++
		case "stalled":
			out.Summary.Stalled++
		case "dropped":
			out.Summary.Dropped++
		}
	}
	return out, nil
}

// SectorScorecards rolls commitment progress up by department category.
func (s *ProgressStore) SectorScorecards(ctx context.Context) ([]SectorScorecard, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT d.category,
			COUNT(DISTINCT d.slug) AS departments,
			COUNT(c.id) AS total,
			COUNT(c.id) FILTER (WHERE c.status = 'achieved') AS achieved,
			COUNT(c.id) FILTER (WHERE c.status = 'in_progress') AS in_progress,
			COUNT(c.id) FILTER (WHERE c.status = 'promised') AS promised
		FROM departments d
		LEFT JOIN commitments c ON c.department_slug = d.slug
		GROUP BY d.category
		ORDER BY d.category`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SectorScorecard
	for rows.Next() {
		var sc SectorScorecard
		if err := rows.Scan(&sc.Category, &sc.Departments, &sc.TotalCommitments,
			&sc.Achieved, &sc.InProgress, &sc.Promised); err != nil {
			return nil, err
		}
		out = append(out, sc)
	}
	return out, rows.Err()
}

// ---- CRUD (admin) ----

func (s *ProgressStore) CreateCommitment(ctx context.Context, in CommitmentInput) (*Commitment, error) {
	slugs := in.RelatedCategorySlugs
	if slugs == nil {
		slugs = []string{}
	}
	row := s.pool.QueryRow(ctx, `
		INSERT INTO commitments (department_slug, title, description, kind, status, target, source_url, related_category_slugs, district_id)
		VALUES ($1, $2, $3, COALESCE(NULLIF($4,''),'other'), COALESCE(NULLIF($5,''),'promised'), $6, $7, $8::TEXT[], $9)
		RETURNING `+commitmentCols,
		in.DepartmentSlug, in.Title, in.Description, in.Kind, in.Status, in.Target, in.SourceURL, slugs, in.DistrictID)
	c, err := scanCommitment(row)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *ProgressStore) UpdateCommitment(ctx context.Context, id int, in CommitmentInput) (*Commitment, error) {
	slugs := in.RelatedCategorySlugs
	if slugs == nil {
		slugs = []string{}
	}
	row := s.pool.QueryRow(ctx, `
		UPDATE commitments SET title=$2, description=$3, kind=COALESCE(NULLIF($4,''),'other'),
			status=COALESCE(NULLIF($5,''),'promised'), target=$6, source_url=$7,
			related_category_slugs=$8::TEXT[], district_id=$9, updated_at=now()
		WHERE id=$1
		RETURNING `+commitmentCols,
		id, in.Title, in.Description, in.Kind, in.Status, in.Target, in.SourceURL, slugs, in.DistrictID)
	c, err := scanCommitment(row)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *ProgressStore) DeleteCommitment(ctx context.Context, id int) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM commitments WHERE id = $1`, id)
	return err
}

func (s *ProgressStore) CreateAchievement(ctx context.Context, in AchievementInput) (*Achievement, error) {
	var a Achievement
	var achievedDate *string
	err := s.pool.QueryRow(ctx, `
		INSERT INTO achievements (department_slug, title, description, achieved_on, commitment_id, source_url, achieved_date)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, '')::DATE)
		RETURNING id, department_slug, title, COALESCE(description,''), COALESCE(achieved_on,''), commitment_id, COALESCE(source_url,''), created_at,
			achieved_date::TEXT`,
		in.DepartmentSlug, in.Title, in.Description, in.AchievedOn, in.CommitmentID, in.SourceURL, in.AchievedDate).Scan(
		&a.ID, &a.DepartmentSlug, &a.Title, &a.Description, &a.AchievedOn, &a.CommitmentID, &a.SourceURL, &a.CreatedAt, &achievedDate)
	if err != nil {
		return nil, err
	}
	a.AchievedDate = achievedDate
	return &a, nil
}

func (s *ProgressStore) UpdateAchievement(ctx context.Context, id int, in AchievementInput) (*Achievement, error) {
	var a Achievement
	var achievedDate *string
	err := s.pool.QueryRow(ctx, `
		UPDATE achievements SET title=$2, description=$3, achieved_on=$4, commitment_id=$5, source_url=$6,
			achieved_date=NULLIF($7, '')::DATE
		WHERE id=$1
		RETURNING id, department_slug, title, COALESCE(description,''), COALESCE(achieved_on,''), commitment_id, COALESCE(source_url,''), created_at,
			achieved_date::TEXT`,
		id, in.Title, in.Description, in.AchievedOn, in.CommitmentID, in.SourceURL, in.AchievedDate).Scan(
		&a.ID, &a.DepartmentSlug, &a.Title, &a.Description, &a.AchievedOn, &a.CommitmentID, &a.SourceURL, &a.CreatedAt, &achievedDate)
	if err != nil {
		return nil, err
	}
	a.AchievedDate = achievedDate
	return &a, nil
}

func (s *ProgressStore) DeleteAchievement(ctx context.Context, id int) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM achievements WHERE id = $1`, id)
	return err
}

// RelatedCommitmentsForIssue returns commitments whose related_category_slugs overlap
// with the issue's category, or whose department_slug matches, scoped to the issue's
// district (or state-wide commitments where district_id IS NULL).
func (s *ProgressStore) RelatedCommitmentsForIssue(ctx context.Context, categorySlug, departmentSlug string, districtID int) ([]Commitment, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+commitmentCols+`
		FROM commitments
		WHERE ($1 = ANY(related_category_slugs) OR department_slug = $2)
		  AND (district_id IS NULL OR district_id = $3)
		ORDER BY CASE status WHEN 'achieved' THEN 0 WHEN 'in_progress' THEN 1 WHEN 'promised' THEN 2
			WHEN 'stalled' THEN 3 ELSE 4 END, created_at DESC
		LIMIT 5`,
		categorySlug, departmentSlug, districtID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Commitment
	for rows.Next() {
		c, err := scanCommitment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// Seed loads the governing party's manifesto promises so the tracker starts from the
// commitments the government has made to citizens. The TVK government (sworn in May 2026,
// its first term) is tracked here: every pledge starts as "promised"; achievements are
// added as they are delivered. Source: the official TVK 2026 election manifesto.
func (s *ProgressStore) Seed(ctx context.Context) error {
	const src = "https://tvkvijay.com/en/manifesto"
	commitments := []struct{ dept, title, desc string }{
		// Women & social welfare
		{"social-welfare", "₹2,500 monthly assistance for women heads of family", "Madhippumigu Magalir Thittam — ₹2,500 every month for each woman head of household, up to age 60."},
		{"social-welfare", "8 grams of gold and a silk saree for brides", "Annan Seer Thittam — one sovereign (8g) of gold and a quality silk saree for brides from families earning below ₹5 lakh a year."},
		{"social-welfare", "₹3,000 monthly pension for seniors, widows and the differently-abled", "Monthly social-security pension for senior citizens, widows and persons with disabilities."},
		{"social-welfare", "₹15,000 a year for mothers of schoolgirls", "Annual assistance to mothers to support girls studying in Classes 1–12."},
		{"social-welfare", "Interest-free loans up to ₹5 lakh for women's Self-Help Groups", "Collateral- and interest-free credit for women-led SHGs."},
		// Employment & youth
		{"labour", "₹4,000 monthly unemployment allowance for graduates", "Monthly allowance for unemployed graduates (around 10 lakh beneficiaries)."},
		{"labour", "₹2,500 monthly allowance for unemployed diploma holders", "Monthly support for diploma holders seeking employment."},
		{"labour", "₹8,000 monthly allowance for unemployed ITI holders", "Monthly support for ITI-qualified youth seeking employment."},
		// Education
		{"higher-education", "Collateral-free education loans up to ₹20 lakh", "Education loans from Class 12 through PhD with no collateral."},
		{"higher-education", "Free AI-powered competitive-exam coaching", "Free AI-assisted coaching centres for competitive examinations."},
		{"school-education", "100 residential Kamarajar Special Schools", "World-class residential schools established across the state."},
		// Health
		{"health", "₹25 lakh family health insurance", "Comprehensive health-insurance cover of ₹25 lakh per family."},
		{"health", "Free annual health check-ups and hospital modernisation", "Yearly health check-ups for all citizens and upgrading of government hospitals."},
		// Agriculture & fisheries
		{"agriculture", "Full crop-loan waiver for small farmers", "Waiver of cooperative crop loans for small and marginal farmers."},
		{"agriculture", "Legally guaranteed MSP for paddy and sugarcane", "Statutory minimum-support-price procurement for key crops."},
		{"animal-husbandry", "₹27,000 lean-season relief and subsidised diesel for fishermen", "Lean-season income support and a fuel subsidy for fishing families."},
		{"animal-husbandry", "₹25 lakh accident insurance and statutory MSP for fish", "Accident cover for fishermen and a statutory minimum price for fish."},
		// Energy, water & fuel
		{"energy", "200 units of free electricity per household every month", "Free domestic power up to 200 units a month."},
		{"municipal-admin", "Piped drinking water to every household", "100% household tap-water coverage."},
		{"cooperation-food", "Six free LPG cylinders a year", "Annapoorani Super-6 Scheme — six free cooking-gas cylinders per family each year."},
		// Police & government employees
		{"home", "Police pay raised to ₹25,000 with hardship allowance", "Constabulary salary raised from ₹18,500 to ₹25,000 a month, plus a ₹1,000 hardship allowance."},
		{"public", "Permanent jobs for long-serving temporary staff", "Regularisation of temporary teachers, nurses and staff after five years of service."},
		{"public", "Transparent, time-bound government recruitment", "A published timeline and transparent process for all government recruitment."},
		// MSME
		{"msme", "Business licences within 21 days", "Time-bound licensing and ease-of-doing-business reforms for enterprises."},
	}

	for _, c := range commitments {
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO commitments (department_slug, title, description, kind, status, target, source_url)
			VALUES ($1, $2, $3, 'manifesto', 'promised', '', $4)`,
			c.dept, c.title, c.desc, src); err != nil {
			return err
		}
	}

	/*
		Legacy illustrative delivery data intentionally disabled.

		The following block used to add synthetic Budget/CM commitments, assign
		achieved and in-progress statuses, and create uncited achievement rows merely
		to make the scorecard look varied. It remains in this historical block only
		until the next seed-file cleanup; ReconcileProgressIntegrity removes any such
		rows from existing databases. Public delivery claims must instead be entered
		through the reviewed workflow with a distinct evidence URL.

		// ── Extra budget & CM-announcement commitments (kind: budget / other) ────
		// These give departments realistic mixed statuses so the scorecard shows
		// varied grades on a fresh seed rather than all "D".
		const budgetSrc = "https://finance.tn.gov.in/budget/2026-27"
		const cmSrc = "https://cms.tn.gov.in/announcements"
		extras := []struct{ dept, title, desc, kind, status string }{
			// health — well-funded, mix of achieved + in-progress
			{"health", "Launch 500 Health & Wellness Centres statewide", "Establish Health & Wellness Centres in every block to provide primary-care services.", "budget", "achieved"},
			{"health", "Deploy mobile medical units to rural taluks", "Weekly mobile clinics in all 385 rural taluks.", "budget", "in_progress"},
			{"health", "Upgrade 50 district hospitals to NABH standards", "National Accreditation Board certification for district hospitals.", "other", "in_progress"},
			// school-education — high achievement rate
			{"school-education", "Provide free tablets to Class 9–12 students", "One tablet per student in government schools for Classes 9 to 12.", "budget", "achieved"},
			{"school-education", "Build 200 Smart Classrooms", "Interactive smart classrooms in panchayat-union schools.", "budget", "achieved"},
			{"school-education", "Introduce coding education in all government schools", "Mandatory computer-science and coding curriculum from Class 6.", "other", "in_progress"},
			// social-welfare — partial progress
			{"social-welfare", "Open 1,000 new Anganwadi centres", "New Integrated Child Development Services centres across under-served blocks.", "budget", "in_progress"},
			{"social-welfare", "Expand Noon Meal Scheme to pre-schoolers", "Hot nutritious midday meals for Anganwadi children.", "budget", "promised"},
			// energy — moderate
			{"energy", "Install 10 GW of solar capacity by 2028", "State-owned solar farms + rooftop incentive scheme.", "budget", "in_progress"},
			{"energy", "Smart-meter rollout in all Chennai households", "Advanced metering infrastructure for reliable billing.", "other", "stalled"},
			// home — lower progress
			{"home", "Establish fast-track courts for cybercrime", "Dedicated cybercrime courts in all 38 districts.", "other", "promised"},
			{"home", "Equip all district police with body cameras", "Body-worn cameras for all beat officers.", "budget", "in_progress"},
			// municipal-admin — challenging
			{"municipal-admin", "Complete drainage network in all corporation areas", "Storm-water drainage in all urban local bodies.", "budget", "stalled"},
			{"municipal-admin", "Plant 1 crore trees under Green Tamil Nadu Mission", "Urban and peri-urban tree-planting drive.", "other", "in_progress"},
		}
		for _, e := range extras {
			var budSrc string
			if e.kind == "budget" {
				budSrc = budgetSrc
			} else {
				budSrc = cmSrc
			}
			if _, err := s.pool.Exec(ctx, `
				INSERT INTO commitments (department_slug, title, description, kind, status, target, source_url)
				VALUES ($1, $2, $3, $4, $5, '', $6)`,
				e.dept, e.title, e.desc, e.kind, e.status, budSrc); err != nil {
				return err
			}
		}

		// ── Promote some existing manifesto commitments to achieved / in_progress ─
		// health: 2 of the manifesto commitments → achieved
		if _, err := s.pool.Exec(ctx, `
			UPDATE commitments SET status = 'achieved', updated_at = now()
			WHERE department_slug = 'health' AND kind = 'manifesto' AND status = 'promised'
			AND id IN (SELECT id FROM commitments WHERE department_slug = 'health' AND kind = 'manifesto' ORDER BY id LIMIT 2)`); err != nil {
			return err
		}
		// health: 1 manifesto → in_progress
		if _, err := s.pool.Exec(ctx, `
			UPDATE commitments SET status = 'in_progress', updated_at = now()
			WHERE department_slug = 'health' AND kind = 'manifesto' AND status = 'promised'
			AND id IN (SELECT id FROM commitments WHERE department_slug = 'health' AND kind = 'manifesto' AND status = 'promised' ORDER BY id LIMIT 1)`); err != nil {
			return err
		}
		// school-education: 1 manifesto → achieved
		if _, err := s.pool.Exec(ctx, `
			UPDATE commitments SET status = 'achieved', updated_at = now()
			WHERE department_slug = 'school-education' AND kind = 'manifesto' AND status = 'promised'
			AND id IN (SELECT id FROM commitments WHERE department_slug = 'school-education' AND kind = 'manifesto' ORDER BY id LIMIT 1)`); err != nil {
			return err
		}
		// school-education: 1 manifesto → in_progress
		if _, err := s.pool.Exec(ctx, `
			UPDATE commitments SET status = 'in_progress', updated_at = now()
			WHERE department_slug = 'school-education' AND kind = 'manifesto' AND status = 'promised'
			AND id IN (SELECT id FROM commitments WHERE department_slug = 'school-education' AND kind = 'manifesto' AND status = 'promised' ORDER BY id LIMIT 1)`); err != nil {
			return err
		}
		// social-welfare: 1 manifesto → in_progress
		if _, err := s.pool.Exec(ctx, `
			UPDATE commitments SET status = 'in_progress', updated_at = now()
			WHERE department_slug = 'social-welfare' AND kind = 'manifesto' AND status = 'promised'
			AND id IN (SELECT id FROM commitments WHERE department_slug = 'social-welfare' AND kind = 'manifesto' ORDER BY id LIMIT 1)`); err != nil {
			return err
		}
		// energy: 1 manifesto → achieved
		if _, err := s.pool.Exec(ctx, `
			UPDATE commitments SET status = 'achieved', updated_at = now()
			WHERE department_slug = 'energy' AND kind = 'manifesto' AND status = 'promised'
			AND id IN (SELECT id FROM commitments WHERE department_slug = 'energy' AND kind = 'manifesto' ORDER BY id LIMIT 1)`); err != nil {
			return err
		}
		// labour: 1 manifesto → in_progress
		if _, err := s.pool.Exec(ctx, `
			UPDATE commitments SET status = 'in_progress', updated_at = now()
			WHERE department_slug = 'labour' AND kind = 'manifesto' AND status = 'promised'
			AND id IN (SELECT id FROM commitments WHERE department_slug = 'labour' AND kind = 'manifesto' ORDER BY id LIMIT 1)`); err != nil {
			return err
		}
		// agriculture: 1 manifesto → in_progress
		if _, err := s.pool.Exec(ctx, `
			UPDATE commitments SET status = 'in_progress', updated_at = now()
			WHERE department_slug = 'agriculture' AND kind = 'manifesto' AND status = 'promised'
			AND id IN (SELECT id FROM commitments WHERE department_slug = 'agriculture' AND kind = 'manifesto' ORDER BY id LIMIT 1)`); err != nil {
			return err
		}
		// cooperation-food: 1 manifesto → achieved (free LPG cylinders operationalised)
		if _, err := s.pool.Exec(ctx, `
			UPDATE commitments SET status = 'achieved', updated_at = now()
			WHERE department_slug = 'cooperation-food' AND kind = 'manifesto' AND status = 'promised'
			AND id IN (SELECT id FROM commitments WHERE department_slug = 'cooperation-food' AND kind = 'manifesto' ORDER BY id LIMIT 1)`); err != nil {
			return err
		}

		// ── Seed achievements across departments spread over 2026 & 2027 ──────────
		achievements := []struct {
			dept, title, desc, achievedOn, achievedDate string
		}{
			{"health", "500 Health & Wellness Centres inaugurated", "All 500 HWCs across Tamil Nadu formally opened by the Health Minister.", "January 2026", "2026-01-15"},
			{"health", "₹25 lakh health-insurance cards issued to 50 lakh families", "Comprehensive health-cover cards distributed in Phase 1 rollout.", "March 2026", "2026-03-20"},
			{"school-education", "Free tablets distributed to 8 lakh Class 9–12 students", "Tablets pre-loaded with educational content handed to all eligible students.", "February 2026", "2026-02-10"},
			{"school-education", "200 Smart Classrooms operationalised", "Interactive digital classrooms commissioned across 200 panchayat-union schools.", "April 2026", "2026-04-05"},
			{"school-education", "TVK residential schools academic programme launched", "First academic session at 30 newly built Kamarajar Special Schools commences.", "June 2026", "2026-06-01"},
			{"energy", "200-unit free electricity scheme activated statewide", "TANGEDCO billing system updated; first zero-bill month for eligible households.", "May 2026", "2026-05-01"},
			{"cooperation-food", "First 2 free LPG cylinders disbursed under Annapoorani Super-6", "Phase 1 LPG distribution completed for 2.4 crore ration-card families.", "April 2026", "2026-04-20"},
			{"social-welfare", "₹2,500 Madhippumigu Magalir Thittam first instalment paid", "First monthly instalment credited to 96 lakh women heads of households.", "June 2026", "2026-06-15"},
			{"agriculture", "Paddy MSP procurement season 2025-26 completed", "6.5 lakh MT of paddy procured at statutory MSP across 38 districts.", "January 2026", "2026-01-30"},
			{"higher-education", "Free AI coaching centres opened in 10 districts", "Phase 1 AI-powered competitive-exam coaching centres inaugurated.", "July 2026", "2026-07-01"},
			{"home", "1,000 police beat officers equipped with body cameras", "Pilot batch of body-worn cameras deployed across Chennai, Coimbatore and Madurai.", "August 2026", "2026-08-10"},
			{"municipal-admin", "50 lakh saplings planted under Green Tamil Nadu Mission", "Mid-year milestone of the 1-crore tree target achieved.", "September 2027", "2027-09-22"},
		}
		for _, a := range achievements {
			if _, err := s.pool.Exec(ctx, `
				INSERT INTO achievements (department_slug, title, description, achieved_on, source_url, achieved_date)
				VALUES ($1, $2, $3, $4, '', $5::DATE)`,
				a.dept, a.title, a.desc, a.achievedOn, a.achievedDate); err != nil {
				return err
			}
		}

	*/
	return nil
}
