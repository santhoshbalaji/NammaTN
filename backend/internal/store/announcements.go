package store

import (
	"context"
	"sort"
)

// GradeSummary holds the commitment counts for one scope: by delivery stage
// (the furthest stage with official evidence) and by the legacy status field.
// There is deliberately no letter grade: missing evidence is not a verdict on
// the government, and a stage only says what can be proved.
type GradeSummary struct {
	Total        int            `json:"total"`
	Achieved     int            `json:"achieved"`
	InProgress   int            `json:"inProgress"`
	Promised     int            `json:"promised"`
	Stalled      int            `json:"stalled"`
	Dropped      int            `json:"dropped"`
	Achievements int            `json:"achievements"`
	Stages       map[string]int `json:"stages"`
	// WithOfficialStep counts commitments past "pledged".
	WithOfficialStep int `json:"withOfficialStep"`
}

// DepartmentGrade is a department with its commitment summary.
type DepartmentGrade struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
	GradeSummary
}

// YearCount is the number of achievements delivered in one calendar year.
type YearCount struct {
	Year     int `json:"year"`
	Achieved int `json:"achieved"`
}

// GovernmentScorecard is the top-level payload for the scorecard page.
type GovernmentScorecard struct {
	Overall     GradeSummary      `json:"overall"`
	Departments []DepartmentGrade `json:"departments"`
	ByYear      []YearCount       `json:"byYear"`
	// LatestEvidenceDate is the newest official document across commitments.
	LatestEvidenceDate string `json:"latestEvidenceDate,omitempty"`
}

// DepartmentAnnouncements is the per-department detail payload.
type DepartmentAnnouncements struct {
	Slug         string        `json:"slug"`
	Name         string        `json:"name"`
	Summary      GradeSummary  `json:"summary"`
	Commitments  []Commitment  `json:"commitments"`
	Achievements []Achievement `json:"achievements"`
}

// buildGradeSummary counts commitments (with their stages attached) by stage
// and status.
func buildGradeSummary(commitments []Commitment, achievementCount int) GradeSummary {
	gs := GradeSummary{Achievements: achievementCount, Stages: stageCounts(commitments)}
	for _, c := range commitments {
		gs.Total++
		if c.Stage != "" && c.Stage != StagePledged {
			gs.WithOfficialStep++
		}
		switch c.Status {
		case "achieved":
			gs.Achieved++
		case "in_progress":
			gs.InProgress++
		case "promised":
			gs.Promised++
		case "stalled":
			gs.Stalled++
		case "dropped":
			gs.Dropped++
		}
	}
	return gs
}

// GovernmentScorecard returns the overall and per-department commitment
// summaries plus a year-by-year achievement count.
func (s *ProgressStore) GovernmentScorecard(ctx context.Context) (*GovernmentScorecard, error) {
	all, err := s.AllCommitments(ctx)
	if err != nil {
		return nil, err
	}
	achByDept := map[string]int{}
	achRows, err := s.pool.Query(ctx, `SELECT department_slug, COUNT(*) FROM achievements GROUP BY department_slug`)
	if err != nil {
		return nil, err
	}
	for achRows.Next() {
		var slug string
		var n int
		if err := achRows.Scan(&slug, &n); err != nil {
			achRows.Close()
			return nil, err
		}
		achByDept[slug] = n
	}
	achRows.Close()
	if err := achRows.Err(); err != nil {
		return nil, err
	}

	byDept := map[string][]Commitment{}
	names := map[string]string{}
	latest := ""
	for _, c := range all {
		byDept[c.DepartmentSlug] = append(byDept[c.DepartmentSlug], c)
		names[c.DepartmentSlug] = c.DepartmentName
		if c.LatestEvidenceDate > latest {
			latest = c.LatestEvidenceDate
		}
	}
	deptGrades := make([]DepartmentGrade, 0, len(byDept))
	totalAch := 0
	for slug, cs := range byDept {
		deptGrades = append(deptGrades, DepartmentGrade{Slug: slug, Name: names[slug], GradeSummary: buildGradeSummary(cs, achByDept[slug])})
		totalAch += achByDept[slug]
	}
	sort.Slice(deptGrades, func(i, j int) bool { return deptGrades[i].Name < deptGrades[j].Name })
	overall := buildGradeSummary(all, totalAch)

	// ── Achievements by year ──────────────────────────────────────────────────
	yearRows, err := s.pool.Query(ctx, `
		SELECT
			EXTRACT(YEAR FROM COALESCE(achieved_date, created_at::date))::int AS yr,
			COUNT(*) AS cnt
		FROM achievements
		GROUP BY yr
		ORDER BY yr`)
	if err != nil {
		return nil, err
	}
	defer yearRows.Close()
	byYear := []YearCount{}
	for yearRows.Next() {
		var yc YearCount
		if err := yearRows.Scan(&yc.Year, &yc.Achieved); err != nil {
			return nil, err
		}
		byYear = append(byYear, yc)
	}
	if err := yearRows.Err(); err != nil {
		return nil, err
	}
	return &GovernmentScorecard{Overall: overall, Departments: deptGrades, ByYear: byYear, LatestEvidenceDate: latest}, nil
}

// DepartmentAnnouncements returns commitments (with delivery stages) + achievements + a summary
// for a single department identified by slug.
func (s *ProgressStore) DepartmentAnnouncements(ctx context.Context, slug string) (*DepartmentAnnouncements, error) {
	// Look up display name (best-effort; fall back to slug).
	var name string
	err := s.pool.QueryRow(ctx, `SELECT COALESCE(name, $1) FROM departments WHERE slug = $1`, slug).Scan(&name)
	if err != nil {
		// Table exists but row absent, or any other error — use slug as name.
		name = slug
	}

	commitments, err := s.ListCommitments(ctx, slug)
	if err != nil {
		return nil, err
	}

	achievements, err := s.ListAchievements(ctx, slug)
	if err != nil {
		return nil, err
	}

	if commitments == nil {
		commitments = []Commitment{}
	}
	if err := s.attachDelivery(ctx, commitments); err != nil {
		return nil, err
	}
	if achievements == nil {
		achievements = []Achievement{}
	}

	summary := buildGradeSummary(commitments, len(achievements))

	return &DepartmentAnnouncements{
		Slug:         slug,
		Name:         name,
		Summary:      summary,
		Commitments:  commitments,
		Achievements: achievements,
	}, nil
}
