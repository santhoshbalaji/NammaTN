package store

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"nammatn/backend/internal/budgetyear"
)

// The commitment watcher (internal/commitwatch) reads official listings
// (government press releases, the Gazette) every day and queues each document
// whose title matches a pledge. Nothing reaches the public page until a staff
// member approves it as evidence with a stage, date and summary; a rejected
// document is kept so it is never queued again.

// CommitmentCandidate is one official document waiting for (or past) review.
type CommitmentCandidate struct {
	ID            int64    `json:"id"`
	SourceKey     string   `json:"sourceKey"`
	SourceName    string   `json:"sourceName"`
	URL           string   `json:"url"`
	Title         string   `json:"title"`
	PublishedOn   string   `json:"publishedOn"` // YYYY-MM-DD
	CommitmentIDs []int    `json:"commitmentIds"`
	Pledges       []string `json:"pledges"` // titles, same order as CommitmentIDs
	// Budget announcements the title matched (registry ids of FiscalYear).
	FiscalYear    string     `json:"fiscalYear,omitempty"`
	RegistryIDs   []string   `json:"registryIds"`
	Announcements []string   `json:"announcements"` // "A-006 · Vetri Laptop Scheme", same order
	Matched       []string   `json:"matched"`       // keywords that matched
	Status        string     `json:"status"`        // pending | approved | rejected
	ReviewNote    string     `json:"reviewNote,omitempty"`
	ReviewedAt    *time.Time `json:"reviewedAt,omitempty"`
	EvidenceID    *int64     `json:"evidenceId,omitempty"`
	CreatedAt     time.Time  `json:"createdAt"`
}

// CommitmentWatchSource is one official listing the watcher reads.
type CommitmentWatchSource struct {
	Key           string     `json:"key"`
	Name          string     `json:"name"`
	URL           string     `json:"url"`
	LastAttemptAt *time.Time `json:"lastAttemptAt,omitempty"`
	LastSuccessAt *time.Time `json:"lastSuccessAt,omitempty"`
	LastError     string     `json:"lastError,omitempty"`
	LastItems     int        `json:"lastItems"`
	LastMatches   int        `json:"lastMatches"`
}

// EnsureWatchSchema creates the review queue and the watched-source table.
func (s *ProgressStore) EnsureWatchSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS commitment_watch_sources (
			key             TEXT PRIMARY KEY,
			name            TEXT NOT NULL,
			url             TEXT NOT NULL,
			last_attempt_at TIMESTAMPTZ,
			last_success_at TIMESTAMPTZ,
			last_error      TEXT NOT NULL DEFAULT '',
			last_items      INTEGER NOT NULL DEFAULT 0,
			last_matches    INTEGER NOT NULL DEFAULT 0
		);
		CREATE TABLE IF NOT EXISTS commitment_candidates (
			id             BIGSERIAL PRIMARY KEY,
			source_key     TEXT NOT NULL REFERENCES commitment_watch_sources (key) ON DELETE CASCADE,
			url            TEXT NOT NULL UNIQUE CHECK (url ~ '^https://'),
			title          TEXT NOT NULL,
			published_on   DATE NOT NULL,
			commitment_ids INTEGER[] NOT NULL DEFAULT '{}',
			matched        TEXT[] NOT NULL DEFAULT '{}',
			status         TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','approved','rejected')),
			review_note    TEXT NOT NULL DEFAULT '',
			reviewed_by    TEXT NOT NULL DEFAULT '',
			reviewed_at    TIMESTAMPTZ,
			evidence_id    BIGINT REFERENCES commitment_evidence (id) ON DELETE SET NULL,
			created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_commitment_candidates_status ON commitment_candidates (status, published_on DESC);
		ALTER TABLE commitment_candidates ADD COLUMN IF NOT EXISTS fiscal_year TEXT NOT NULL DEFAULT '';
		ALTER TABLE commitment_candidates ADD COLUMN IF NOT EXISTS registry_ids TEXT[] NOT NULL DEFAULT '{}';
		ALTER TABLE commitment_candidates ADD COLUMN IF NOT EXISTS announcement_evidence_id BIGINT;
		ALTER TABLE commitment_watch_sources ADD COLUMN IF NOT EXISTS failing_since TIMESTAMPTZ;`)
	return err
}

// UpsertWatchSource registers a watched listing.
func (s *ProgressStore) UpsertWatchSource(ctx context.Context, key, name, url string) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO commitment_watch_sources (key, name, url) VALUES ($1,$2,$3)
		ON CONFLICT (key) DO UPDATE SET name=EXCLUDED.name, url=EXCLUDED.url`, key, name, url)
	return err
}

// MarkWatchRun records the outcome of reading one listing.
func (s *ProgressStore) MarkWatchRun(ctx context.Context, key string, items, matches int, runErr error) error {
	if runErr != nil {
		_, err := s.pool.Exec(ctx, `UPDATE commitment_watch_sources SET last_attempt_at=now(), last_error=$2,
			failing_since=COALESCE(failing_since, now()) WHERE key=$1`,
			key, truncate(runErr.Error(), 500))
		return err
	}
	_, err := s.pool.Exec(ctx, `UPDATE commitment_watch_sources SET last_attempt_at=now(), last_success_at=now(), last_error='',
		failing_since=NULL, last_items=$2, last_matches=$3 WHERE key=$1`, key, items, matches)
	return err
}

// WatchSources lists the commitment watcher's listings and their freshness
// (the budget watcher's sources share the table).
func (s *ProgressStore) WatchSources(ctx context.Context) ([]CommitmentWatchSource, error) {
	rows, err := s.pool.Query(ctx, `SELECT key, name, url, last_attempt_at, last_success_at, last_error, last_items, last_matches
		FROM commitment_watch_sources WHERE NOT starts_with(key, $1) ORDER BY key`, BudgetWatchSourcePrefix)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CommitmentWatchSource{}
	for rows.Next() {
		var w CommitmentWatchSource
		if err := rows.Scan(&w.Key, &w.Name, &w.URL, &w.LastAttemptAt, &w.LastSuccessAt, &w.LastError, &w.LastItems, &w.LastMatches); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

// ManifestoPledges returns id → title for the manifesto pledges (the watcher's match targets).
func (s *ProgressStore) ManifestoPledges(ctx context.Context) (map[string]int, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, title FROM commitments WHERE kind = 'manifesto'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var id int
		var t string
		if err := rows.Scan(&id, &t); err != nil {
			return nil, err
		}
		out[t] = id
	}
	return out, rows.Err()
}

// AnnouncementTitles returns the current budget year's announcements
// (registry id → title), or nothing when the budget register is absent.
func (s *ProgressStore) AnnouncementTitles(ctx context.Context) (string, map[string]string, error) {
	out := map[string]string{}
	var exists bool
	if err := s.pool.QueryRow(ctx, `SELECT to_regclass('budget_announcements_registry') IS NOT NULL`).Scan(&exists); err != nil || !exists {
		return "", out, err
	}
	// The current budget year, not simply the newest in the register: a budget
	// presented in February must not stop matching the year still running.
	var years []string
	if err := s.pool.QueryRow(ctx, `SELECT COALESCE(array_agg(DISTINCT fiscal_year), ARRAY[]::text[]) FROM budget_announcements_registry`).Scan(&years); err != nil || len(years) == 0 {
		return "", out, err
	}
	fy := budgetyear.Current(time.Now(), years)
	rows, err := s.pool.Query(ctx, `SELECT registry_id, title FROM budget_announcements_registry WHERE fiscal_year=$1`, fy)
	if err != nil {
		return "", nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, title string
		if err := rows.Scan(&id, &title); err != nil {
			return "", nil, err
		}
		out[id] = title
	}
	return fy, out, rows.Err()
}

// QueueCandidate adds a matched document unless its URL is already queued
// (any status) or already used as evidence. Reports whether it was added.
func (s *ProgressStore) QueueCandidate(ctx context.Context, sourceKey, url, title string, published time.Time, commitmentIDs []int, fiscalYear string, registryIDs []string, matched []string) (bool, error) {
	if commitmentIDs == nil {
		commitmentIDs = []int{}
	}
	if registryIDs == nil {
		registryIDs = []string{}
	}
	tag, err := s.pool.Exec(ctx, `INSERT INTO commitment_candidates (source_key, url, title, published_on, commitment_ids, fiscal_year, registry_ids, matched)
		SELECT $1,$2,$3,$4,$5,$6,$7,$8
		WHERE NOT EXISTS (SELECT 1 FROM commitment_evidence e WHERE e.url = $2)
		  AND NOT EXISTS (SELECT 1 FROM announcement_evidence e WHERE e.url = $2)
		ON CONFLICT (url) DO NOTHING`, sourceKey, url, title, published, commitmentIDs, fiscalYear, registryIDs, matched)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// ListCandidates returns the queue for one status, newest documents first.
func (s *ProgressStore) ListCandidates(ctx context.Context, status string, limit int) ([]CommitmentCandidate, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	rows, err := s.pool.Query(ctx, `SELECT c.id, c.source_key, w.name, c.url, c.title, to_char(c.published_on,'YYYY-MM-DD'),
			c.commitment_ids, c.matched, c.status, c.review_note, c.reviewed_at, COALESCE(c.evidence_id, c.announcement_evidence_id), c.created_at,
			c.fiscal_year, c.registry_ids,
			COALESCE((SELECT array_agg(m.title ORDER BY array_position(c.commitment_ids, m.id))
			          FROM commitments m WHERE m.id = ANY(c.commitment_ids)), '{}')
		FROM commitment_candidates c JOIN commitment_watch_sources w ON w.key = c.source_key
		WHERE c.status = $1 ORDER BY c.published_on DESC, c.id DESC LIMIT $2`, status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CommitmentCandidate{}
	for rows.Next() {
		var c CommitmentCandidate
		if err := rows.Scan(&c.ID, &c.SourceKey, &c.SourceName, &c.URL, &c.Title, &c.PublishedOn, &c.CommitmentIDs, &c.Matched,
			&c.Status, &c.ReviewNote, &c.ReviewedAt, &c.EvidenceID, &c.CreatedAt, &c.FiscalYear, &c.RegistryIDs, &c.Pledges); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	// Label the matched budget announcements (when the register exists).
	_, titles, err := s.AnnouncementTitles(ctx)
	if err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Announcements = make([]string, len(out[i].RegistryIDs))
		for j, id := range out[i].RegistryIDs {
			out[i].Announcements[j] = id + " · " + titles[id]
		}
	}
	return out, nil
}

// ApproveInput turns a candidate into published evidence.
type ApproveInput struct {
	// Target is "commitment" (a pledge, default) or "announcement" (a budget announcement).
	Target       string `json:"target"`
	RegistryID   string `json:"registryId"`
	CommitmentID int    `json:"commitmentId"`
	Stage        string `json:"stage"`
	Date         string `json:"date"`
	Summary      string `json:"summary"`
	Publisher    string `json:"publisher"`
	Coverage     string `json:"coverage"`
	Note         string `json:"note"`
}

// ErrCandidateNotPending is returned when a candidate was already reviewed or does not exist.
var ErrCandidateNotPending = errors.New("candidate is not pending")

var isoDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// Validate checks an approval before it is written.
func (in *ApproveInput) Validate() error {
	in.Summary, in.Publisher, in.Note = strings.TrimSpace(in.Summary), strings.TrimSpace(in.Publisher), strings.TrimSpace(in.Note)
	if in.Target == "" {
		in.Target = "commitment"
	}
	switch in.Target {
	case "commitment":
		if in.CommitmentID <= 0 {
			return errors.New("choose the pledge this document supports")
		}
	case "announcement":
		if strings.TrimSpace(in.RegistryID) == "" {
			return errors.New("choose the budget announcement this document supports")
		}
	default:
		return errors.New("target must be commitment or announcement")
	}
	if stageIndex(in.Stage) == 0 {
		return errors.New("stage must be announced, funded, ordered, launched or delivering")
	}
	if !isoDate.MatchString(in.Date) {
		return errors.New("date must be YYYY-MM-DD")
	}
	if _, err := time.Parse("2006-01-02", in.Date); err != nil {
		return errors.New("date is not a real date")
	}
	if len(in.Summary) < 20 || len(in.Summary) > 600 {
		return errors.New("summary must be 20–600 characters: what the document says, in plain words")
	}
	if in.Publisher == "" || len(in.Publisher) > 200 {
		return errors.New("publisher is required")
	}
	if in.Coverage == "" {
		in.Coverage = "full"
	}
	if in.Coverage != "full" && in.Coverage != "partial" {
		return errors.New("coverage must be full or partial")
	}
	return nil
}

// ApproveCandidate publishes a pending candidate as evidence for a pledge, in one transaction.
func (s *ProgressStore) ApproveCandidate(ctx context.Context, id int64, in ApproveInput, reviewer string) (*CommitmentEvidence, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	var url, fy string
	if err := tx.QueryRow(ctx, `SELECT url, fiscal_year FROM commitment_candidates WHERE id=$1 AND status='pending' FOR UPDATE`, id).Scan(&url, &fy); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCandidateNotPending
		}
		return nil, err
	}
	note := "Approved from the review queue"
	if reviewer != "" {
		note += " by user " + reviewer
	}
	if in.Target == "announcement" {
		if fy == "" {
			if fy, _, err = s.AnnouncementTitles(ctx); err != nil {
				return nil, err
			}
		}
		var ok bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM budget_announcements_registry WHERE fiscal_year=$1 AND registry_id=$2)`, fy, in.RegistryID).Scan(&ok); err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("budget announcement %s (%s) does not exist", in.RegistryID, fy)
		}
		e := CommitmentEvidence{Stage: in.Stage, Date: in.Date, Summary: in.Summary, Publisher: in.Publisher, URL: url, Coverage: in.Coverage}
		if err := tx.QueryRow(ctx, `INSERT INTO announcement_evidence (fiscal_year, registry_id, stage, evidence_date, summary, publisher, url, coverage, reviewed_note)
			VALUES ($1,$2,$3,$4::date,$5,$6,$7,$8,$9)
			ON CONFLICT (fiscal_year, registry_id, stage, evidence_date, url) DO UPDATE SET summary=EXCLUDED.summary, publisher=EXCLUDED.publisher,
			  coverage=EXCLUDED.coverage, reviewed_note=EXCLUDED.reviewed_note, updated_at=now()
			RETURNING id`, fy, in.RegistryID, in.Stage, in.Date, in.Summary, in.Publisher, url, in.Coverage, note).Scan(&e.ID); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `UPDATE commitment_candidates SET status='approved', review_note=$2, reviewed_by=$3, reviewed_at=now(), announcement_evidence_id=$4 WHERE id=$1`,
			id, in.Note, reviewer, e.ID); err != nil {
			return nil, err
		}
		return &e, tx.Commit(ctx)
	}
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM commitments WHERE id=$1)`, in.CommitmentID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, fmt.Errorf("pledge %d does not exist", in.CommitmentID)
	}
	e := CommitmentEvidence{CommitmentID: in.CommitmentID, Stage: in.Stage, Date: in.Date, Summary: in.Summary, Publisher: in.Publisher, URL: url, Coverage: in.Coverage}
	if err := tx.QueryRow(ctx, `INSERT INTO commitment_evidence (commitment_id, stage, evidence_date, summary, publisher, url, coverage, reviewed_note)
		VALUES ($1,$2,$3::date,$4,$5,$6,$7,$8)
		ON CONFLICT (commitment_id, stage, evidence_date, url) DO UPDATE SET summary=EXCLUDED.summary, publisher=EXCLUDED.publisher,
		  coverage=EXCLUDED.coverage, reviewed_note=EXCLUDED.reviewed_note, updated_at=now()
		RETURNING id`, e.CommitmentID, e.Stage, e.Date, e.Summary, e.Publisher, e.URL, e.Coverage, note).Scan(&e.ID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE commitment_candidates SET status='approved', review_note=$2, reviewed_by=$3, reviewed_at=now(), evidence_id=$4 WHERE id=$1`,
		id, in.Note, reviewer, e.ID); err != nil {
		return nil, err
	}
	return &e, tx.Commit(ctx)
}

// RejectCandidate closes a pending candidate without publishing it.
func (s *ProgressStore) RejectCandidate(ctx context.Context, id int64, note, reviewer string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE commitment_candidates SET status='rejected', review_note=$2, reviewed_by=$3, reviewed_at=now()
		WHERE id=$1 AND status='pending'`, id, truncate(strings.TrimSpace(note), 500), reviewer)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrCandidateNotPending
	}
	return nil
}
