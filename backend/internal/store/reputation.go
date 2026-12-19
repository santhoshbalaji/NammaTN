package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ReputationStats are a citizen's lifetime civic-activity counts, derived on
// demand from existing tables (no denormalized counters to drift). Streaks are the
// exception — they need per-day state, so they live on the users table.
type ReputationStats struct {
	ReportsFiled    int `json:"reportsFiled"`
	ReportsVerified int `json:"reportsVerified"`
	ReportsResolved int `json:"reportsResolved"`
	VotesCast       int `json:"votesCast"`
	UpdatesPosted   int `json:"updatesPosted"`
	CurrentStreak   int `json:"currentStreak"`
	LongestStreak   int `json:"longestStreak"`
}

// Badge is an earned reputation badge.
type Badge struct {
	Slug      string    `json:"slug"`
	Label     string    `json:"label"`
	AwardedAt time.Time `json:"awardedAt"`
}

// BadgeStatus is one badge in the full catalog, marked earned or locked — used to
// render progress (earned badges lit, locked badges greyed with their criteria).
type BadgeStatus struct {
	Slug      string     `json:"slug"`
	Label     string     `json:"label"`
	Criteria  string     `json:"criteria"`
	Earned    bool       `json:"earned"`
	AwardedAt *time.Time `json:"awardedAt,omitempty"`
}

// Reputation is the public reputation payload: points, a derived level, progress to
// the next level, and the badges (earned + the full catalog with locked state).
type Reputation struct {
	Points          int             `json:"points"`
	Level           string          `json:"level"`
	NextLevel       string          `json:"nextLevel,omitempty"`
	NextLevelPoints int             `json:"nextLevelPoints,omitempty"`
	Stats           ReputationStats `json:"stats"`
	Badges          []Badge         `json:"badges"`
	AllBadges       []BadgeStatus   `json:"allBadges"`
	// LeaderboardOptIn is only set on the owner's own reputation (MyReputation);
	// the public payload omits it.
	LeaderboardOptIn bool `json:"leaderboardOptIn"`
}

// badgeRule maps a badge slug to its label, a human criteria string, and an
// eligibility predicate over the user's stats. Order is the display order.
type badgeRule struct {
	Slug     string
	Label    string
	Criteria string
	Eligible func(ReputationStats) bool
}

var badgeRules = []badgeRule{
	{"first_report", "First Report", "File your first report", func(s ReputationStats) bool { return s.ReportsFiled >= 1 }},
	{"reporter_10", "Active Reporter", "File 10 reports", func(s ReputationStats) bool { return s.ReportsFiled >= 10 }},
	{"reporter_50", "Power Reporter", "File 50 reports", func(s ReputationStats) bool { return s.ReportsFiled >= 50 }},
	{"verified_reporter", "Verified Reporter", "Have 3 reports community-verified", func(s ReputationStats) bool { return s.ReportsVerified >= 3 }},
	{"problem_solver", "Problem Solver", "Get a report resolved", func(s ReputationStats) bool { return s.ReportsResolved >= 1 }},
	{"verifier", "Community Verifier", "Cast 10 verification votes", func(s ReputationStats) bool { return s.VotesCast >= 10 }},
	{"verifier_50", "Trusted Verifier", "Cast 50 verification votes", func(s ReputationStats) bool { return s.VotesCast >= 50 }},
	{"community_contributor", "Community Contributor", "Post 5 updates on issues", func(s ReputationStats) bool { return s.UpdatesPosted >= 5 }},
	{"streak_7", "On a Roll", "Stay active 7 days in a row", func(s ReputationStats) bool { return s.LongestStreak >= 7 }},
}

var badgeLabels = func() map[string]string {
	m := make(map[string]string, len(badgeRules))
	for _, r := range badgeRules {
		m[r.Slug] = r.Label
	}
	return m
}()

type ReputationStore struct {
	pool *pgxpool.Pool
}

func NewReputationStore(pool *pgxpool.Pool) *ReputationStore {
	return &ReputationStore{pool: pool}
}

// EnsureSchema mirrors the user_badges table from db/init/016_engagement.sql and
// adds the engagement columns on users (streaks + leaderboard opt-in). users is
// created by db/init; these ADD COLUMN IF NOT EXISTS bring existing volumes forward.
func (s *ReputationStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS user_badges (
			user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
			badge_slug TEXT NOT NULL,
			awarded_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			PRIMARY KEY (user_id, badge_slug)
		);
		CREATE INDEX IF NOT EXISTS idx_user_badges_user ON user_badges (user_id);

		-- Daily activity streak + opt-in to appear on the public contributor board.
		ALTER TABLE users ADD COLUMN IF NOT EXISTS current_streak    INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE users ADD COLUMN IF NOT EXISTS longest_streak     INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE users ADD COLUMN IF NOT EXISTS last_active_on     DATE;
		ALTER TABLE users ADD COLUMN IF NOT EXISTS leaderboard_opt_in BOOLEAN NOT NULL DEFAULT FALSE;`)
	return err
}

// ComputeStats returns a user's lifetime civic-activity counts plus their streak.
func (s *ReputationStore) ComputeStats(ctx context.Context, userID string) (ReputationStats, error) {
	var st ReputationStats
	err := s.pool.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM issues WHERE reporter_user_id = $1),
			(SELECT COUNT(*) FROM issues WHERE reporter_user_id = $1 AND report_status = 'verified'),
			(SELECT COUNT(*) FROM issues WHERE reporter_user_id = $1 AND fix_status = 'verified'),
			(SELECT COUNT(*) FROM issue_votes WHERE user_id = $1),
			(SELECT COUNT(*) FROM issue_updates WHERE user_id = $1 AND NOT is_official),
			COALESCE((SELECT current_streak FROM users WHERE id = $1), 0),
			COALESCE((SELECT longest_streak FROM users WHERE id = $1), 0)`,
		userID).Scan(&st.ReportsFiled, &st.ReportsVerified, &st.ReportsResolved,
		&st.VotesCast, &st.UpdatesPosted, &st.CurrentStreak, &st.LongestStreak)
	return st, err
}

// points scores civic activity into a single number. Resolution is rewarded most —
// the goal is issues actually fixed, not just filed.
func points(st ReputationStats) int {
	return st.ReportsFiled*10 + st.ReportsVerified*15 + st.ReportsResolved*20 + st.VotesCast*3 + st.UpdatesPosted*2
}

// levelThresholds is the points ladder, ascending. level()/nextLevel() read from it.
var levelThresholds = []struct {
	Points int
	Label  string
}{
	{0, "Newcomer"}, {20, "Contributor"}, {75, "Active Citizen"}, {200, "Civic Leader"}, {500, "Civic Champion"},
}

// level buckets points into a human label.
func level(p int) string {
	label := levelThresholds[0].Label
	for _, t := range levelThresholds {
		if p >= t.Points {
			label = t.Label
		}
	}
	return label
}

// nextLevel returns the next level label and its points threshold, or ("",0) at max.
func nextLevel(p int) (string, int) {
	for _, t := range levelThresholds {
		if p < t.Points {
			return t.Label, t.Points
		}
	}
	return "", 0
}

// EvaluateBadges awards any newly-earned badges for a user (idempotent) and is
// safe to call opportunistically after any civic action. Best-effort.
func (s *ReputationStore) EvaluateBadges(ctx context.Context, userID string) error {
	if userID == "" {
		return nil
	}
	st, err := s.ComputeStats(ctx, userID)
	if err != nil {
		return err
	}
	for _, rule := range badgeRules {
		if rule.Eligible(st) {
			if _, err := s.pool.Exec(ctx, `
				INSERT INTO user_badges (user_id, badge_slug) VALUES ($1, $2)
				ON CONFLICT (user_id, badge_slug) DO NOTHING`, userID, rule.Slug); err != nil {
				return err
			}
		}
	}
	return nil
}

// ListBadges returns a user's earned badges in award order.
func (s *ReputationStore) ListBadges(ctx context.Context, userID string) ([]Badge, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT badge_slug, awarded_at FROM user_badges WHERE user_id = $1 ORDER BY awarded_at`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Badge
	for rows.Next() {
		var b Badge
		if err := rows.Scan(&b.Slug, &b.AwardedAt); err != nil {
			return nil, err
		}
		b.Label = badgeLabels[b.Slug]
		if b.Label == "" {
			b.Label = b.Slug
		}
		items = append(items, b)
	}
	return items, rows.Err()
}

// Get returns the full reputation payload: stats, points, level + progress to the
// next level, earned badges, and the full badge catalog with locked state.
func (s *ReputationStore) Get(ctx context.Context, userID string) (*Reputation, error) {
	st, err := s.ComputeStats(ctx, userID)
	if err != nil {
		return nil, err
	}
	badges, err := s.ListBadges(ctx, userID)
	if err != nil {
		return nil, err
	}
	if badges == nil {
		badges = []Badge{}
	}
	earned := make(map[string]time.Time, len(badges))
	for _, b := range badges {
		earned[b.Slug] = b.AwardedAt
	}
	all := make([]BadgeStatus, 0, len(badgeRules))
	for _, rule := range badgeRules {
		bs := BadgeStatus{Slug: rule.Slug, Label: rule.Label, Criteria: rule.Criteria}
		if at, ok := earned[rule.Slug]; ok {
			t := at
			bs.Earned, bs.AwardedAt = true, &t
		}
		all = append(all, bs)
	}
	p := points(st)
	nl, nlp := nextLevel(p)
	return &Reputation{
		Points: p, Level: level(p), NextLevel: nl, NextLevelPoints: nlp,
		Stats: st, Badges: badges, AllBadges: all,
	}, nil
}

// TouchStreak records civic activity for today and advances the daily streak
// (idempotent within a day). Best-effort; called after any civic action, before
// EvaluateBadges so the streak badge can be awarded the same turn.
func (s *ReputationStore) TouchStreak(ctx context.Context, userID string) error {
	if userID == "" {
		return nil
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE users u SET
			current_streak = ns.cs,
			longest_streak = GREATEST(u.longest_streak, ns.cs),
			last_active_on = CURRENT_DATE
		FROM (
			SELECT CASE
				WHEN last_active_on = CURRENT_DATE     THEN current_streak
				WHEN last_active_on = CURRENT_DATE - 1 THEN current_streak + 1
				ELSE 1 END AS cs
			FROM users WHERE id = $1
		) ns
		WHERE u.id = $1`, userID)
	return err
}

// SetLeaderboardOptIn toggles whether the user appears on the public contributor board.
func (s *ReputationStore) SetLeaderboardOptIn(ctx context.Context, userID string, optIn bool) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET leaderboard_opt_in = $2 WHERE id = $1`, userID, optIn)
	return err
}

// LeaderboardOptIn reports whether the user has opted into the public board.
func (s *ReputationStore) LeaderboardOptIn(ctx context.Context, userID string) (bool, error) {
	var optIn bool
	err := s.pool.QueryRow(ctx, `SELECT COALESCE(leaderboard_opt_in, FALSE) FROM users WHERE id = $1`, userID).Scan(&optIn)
	return optIn, err
}

// ContributorRow is one ranked citizen on the public contributor leaderboard.
type ContributorRow struct {
	Rank            int    `json:"rank"`
	DisplayName     string `json:"displayName"`
	Points          int    `json:"points"`
	Level           string `json:"level"`
	ReportsFiled    int    `json:"reportsFiled"`
	ReportsResolved int    `json:"reportsResolved"`
}

// ContributorLeaderboard ranks opted-in citizens by civic points. Privacy: only
// users who set leaderboard_opt_in appear, shown by display name (no id/email).
func (s *ReputationStore) ContributorLeaderboard(ctx context.Context, limit int) ([]ContributorRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		WITH agg AS (
			SELECT COALESCE(NULLIF(u.display_name,''),'Citizen') AS name,
				(SELECT COUNT(*) FROM issues i WHERE i.reporter_user_id = u.id) AS filed,
				(SELECT COUNT(*) FROM issues i WHERE i.reporter_user_id = u.id AND i.report_status='verified') AS verified,
				(SELECT COUNT(*) FROM issues i WHERE i.reporter_user_id = u.id AND i.fix_status='verified') AS resolved,
				(SELECT COUNT(*) FROM issue_votes v WHERE v.user_id = u.id) AS votes,
				(SELECT COUNT(*) FROM issue_updates up WHERE up.user_id = u.id AND NOT up.is_official) AS updates
			FROM users u WHERE u.leaderboard_opt_in
		)
		SELECT name, filed, resolved,
			(filed*10 + verified*15 + resolved*20 + votes*3 + updates*2) AS pts
		FROM agg
		ORDER BY pts DESC, filed DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ContributorRow
	rank := 0
	for rows.Next() {
		rank++
		var c ContributorRow
		if err := rows.Scan(&c.DisplayName, &c.ReportsFiled, &c.ReportsResolved, &c.Points); err != nil {
			return nil, err
		}
		c.Rank = rank
		c.Level = level(c.Points)
		out = append(out, c)
	}
	return out, rows.Err()
}
