package store

// Per-account quotas for starting and signing petitions. They are counted
// inside the write's own transaction, under a per-account lock, so they are
// hard caps; the per-IP and per-account limiters in front of the routes are a
// first line that fails open when their shared store has an error.

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
)

// PetitionQuotas are the per-account limits. A limit of 0 turns that rule off.
type PetitionQuotas struct {
	CreatePerDay  int // petitions started in 24 hours (held posts count)
	CreatePerWeek int // petitions started in 7 days
	SignPer10Min  int // signatures added in 10 minutes
	SignPerDay    int // signatures added in 24 hours
	// SignPerDayNewAccount replaces SignPerDay for an account younger than
	// the new-account window (SetNewAccountWindow).
	SignPerDayNewAccount int
}

// DefaultPetitionQuotas: 2 a day and 5 a week to start; 30 in 10 minutes and
// 60 a day to sign, 25 a day for a new account. Signing is generous on
// purpose: one account signs a petition once, so these only slow a script;
// on 18 Dec 2026 a genuine new account signed 23 petitions in 26 minutes.
// Coordinated pushes are caught by the daily review's burst checks instead.
func DefaultPetitionQuotas() PetitionQuotas {
	return PetitionQuotas{CreatePerDay: 2, CreatePerWeek: 5, SignPer10Min: 30, SignPerDay: 60, SignPerDayNewAccount: 25}
}

// SetQuotas replaces the per-account limits.
func (s *ParticipationStore) SetQuotas(q PetitionQuotas) { s.quotas = q }

// PetitionQuotaError: the account has used its quota. RetryAfter is how long
// until one more fits.
type PetitionQuotaError struct {
	Action     string // "create" or "sign"
	RetryAfter time.Duration
}

func (e *PetitionQuotaError) Error() string {
	return fmt.Sprintf("petition %s quota reached; retry in %s", e.Action, e.RetryAfter)
}

// quotaRule allows at most limit actions in any window ending now.
type quotaRule struct {
	limit  int
	window time.Duration
}

// quotaRetryAfter returns how long until one more action fits every rule,
// given when the earlier actions happened (any order), or 0 when it fits now.
func quotaRetryAfter(now time.Time, times []time.Time, rules []quotaRule) time.Duration {
	sorted := slices.Clone(times)
	slices.SortFunc(sorted, func(a, b time.Time) int { return a.Compare(b) })
	var wait time.Duration
	for _, r := range rules {
		if r.limit <= 0 {
			continue
		}
		var inWindow []time.Time
		for _, t := range sorted {
			if t.After(now.Add(-r.window)) {
				inWindow = append(inWindow, t)
			}
		}
		if len(inWindow) < r.limit {
			continue
		}
		// The oldest len-limit+1 of them must age out first.
		wait = max(wait, inWindow[len(inWindow)-r.limit].Add(r.window).Sub(now))
	}
	if wait > 0 && wait < time.Second {
		wait = time.Second
	}
	return wait
}

func longestWindow(rules []quotaRule) time.Duration {
	var w time.Duration
	for _, r := range rules {
		if r.limit > 0 {
			w = max(w, r.window)
		}
	}
	return w
}

// lockAccount serialises one account's quota-counted writes until the
// transaction ends, so two parallel requests cannot both pass a count.
func lockAccount(ctx context.Context, tx pgx.Tx, kind, userID string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1 || ':' || $2, 0))`, kind, userID)
	return err
}

// checkQuota reads the times of the account's earlier actions with sql (which
// takes the user id and a window in seconds) and fails with a
// PetitionQuotaError when one more would break a rule.
func checkQuota(ctx context.Context, tx pgx.Tx, action, userID, sql string, rules []quotaRule) error {
	window := longestWindow(rules)
	if window == 0 {
		return nil
	}
	var now time.Time
	if err := tx.QueryRow(ctx, `SELECT now()`).Scan(&now); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, sql, userID, window.Seconds())
	if err != nil {
		return err
	}
	times, err := pgx.CollectRows(rows, pgx.RowTo[time.Time])
	if err != nil {
		return err
	}
	if wait := quotaRetryAfter(now, times, rules); wait > 0 {
		return &PetitionQuotaError{Action: action, RetryAfter: wait}
	}
	return nil
}

// checkCreateQuota counts every post the author started, held or hidden ones
// included.
func (s *ParticipationStore) checkCreateQuota(ctx context.Context, tx pgx.Tx, authorID string) error {
	if authorID == "" {
		return nil
	}
	if err := lockAccount(ctx, tx, "petition-create", authorID); err != nil {
		return err
	}
	return checkQuota(ctx, tx, "create", authorID, `SELECT created_at FROM proposals
		WHERE author_user_id = $1 AND created_at > now() - make_interval(secs => $2)`,
		[]quotaRule{{s.quotas.CreatePerDay, 24 * time.Hour}, {s.quotas.CreatePerWeek, 7 * 24 * time.Hour}})
}

// checkSignQuota counts the signatures the account holds on other people's
// petitions, by when they were added. A repeat sign adds nothing and is never
// checked; withdrawing is never limited here.
func (s *ParticipationStore) checkSignQuota(ctx context.Context, tx pgx.Tx, userID string) error {
	if err := lockAccount(ctx, tx, "petition-sign", userID); err != nil {
		return err
	}
	perDay := s.quotas.SignPerDay
	if s.newAccountWindow > 0 && s.quotas.SignPerDayNewAccount > 0 {
		var fresh bool
		if err := tx.QueryRow(ctx, `SELECT COALESCE((SELECT created_at > now() - make_interval(secs => $2)
			FROM users WHERE id = $1), false)`, userID, s.newAccountWindow.Seconds()).Scan(&fresh); err != nil {
			return err
		}
		if fresh {
			perDay = s.quotas.SignPerDayNewAccount
		}
	}
	return checkQuota(ctx, tx, "sign", userID, `SELECT v.created_at FROM proposal_votes v
		JOIN proposals p ON p.id = v.proposal_id
		WHERE v.user_id = $1 AND v.created_at > now() - make_interval(secs => $2)
		  AND p.author_user_id IS DISTINCT FROM v.user_id`,
		[]quotaRule{{s.quotas.SignPer10Min, 10 * time.Minute}, {perDay, 24 * time.Hour}})
}
