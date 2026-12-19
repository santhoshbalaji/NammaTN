package store

import (
	"context"
	"time"
)

// The budget watcher (internal/budgetwatch) records every document it finds
// for the next budget year, and which datasets the admins were already told
// about. Its sources share commitment_watch_sources (UpsertWatchSource /
// MarkWatchRun) under this key prefix.
const BudgetWatchSourcePrefix = "budget-"

// BudgetWatchDocument is one official document the watcher found.
type BudgetWatchDocument struct {
	FiscalYear     string `json:"fiscalYear"`
	Dataset        string `json:"dataset"`
	URL            string `json:"url"`
	Title          string `json:"title"`
	Item           string `json:"item,omitempty"` // demand or publication number, Policy Note code
	SourceKey      string `json:"sourceKey"`
	SHA256         string `json:"sha256,omitempty"`
	PreviousSHA256 string `json:"previousSha256,omitempty"`
	SizeBytes      int64  `json:"sizeBytes"`
	ETag           string `json:"-"`
	LastModified   string `json:"-"`
	// SeenCount is the number of consecutive polls that passed every check; at
	// two the document is confirmed and stays so.
	SeenCount   int        `json:"seenCount"`
	CheckError  string     `json:"checkError,omitempty"`
	ListingOnly bool       `json:"listingOnly"`
	FirstSeenAt time.Time  `json:"firstSeenAt"`
	LastSeenAt  *time.Time `json:"lastSeenAt,omitempty"`
	ConfirmedAt *time.Time `json:"confirmedAt,omitempty"`
	ChangedAt   *time.Time `json:"changedAt,omitempty"`
}

// BudgetWatchSource is one source of the budget watcher and its freshness.
type BudgetWatchSource struct {
	Key           string     `json:"key"`
	Name          string     `json:"name"`
	URL           string     `json:"url"`
	LastAttemptAt *time.Time `json:"lastAttemptAt,omitempty"`
	LastSuccessAt *time.Time `json:"lastSuccessAt,omitempty"`
	// FailingSince is the first failed read since the last successful one.
	FailingSince *time.Time `json:"failingSince,omitempty"`
	LastError    string     `json:"lastError,omitempty"`
	LastItems    int        `json:"lastItems"`
	LastMatches  int        `json:"lastMatches"`
}

// EnsureBudgetWatchSchema creates the document and alert tables. Run after
// EnsureWatchSchema (the shared source table).
func (s *ProgressStore) EnsureBudgetWatchSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS budget_watch_documents (
			fiscal_year     TEXT NOT NULL,
			url             TEXT NOT NULL CHECK (url ~ '^https?://'),
			dataset         TEXT NOT NULL,
			title           TEXT NOT NULL DEFAULT '',
			item            TEXT NOT NULL DEFAULT '',
			source_key      TEXT NOT NULL,
			sha256          TEXT NOT NULL DEFAULT '',
			previous_sha256 TEXT NOT NULL DEFAULT '',
			size_bytes      BIGINT NOT NULL DEFAULT 0,
			etag            TEXT NOT NULL DEFAULT '',
			last_modified   TEXT NOT NULL DEFAULT '',
			seen_count      INTEGER NOT NULL DEFAULT 0,
			check_error     TEXT NOT NULL DEFAULT '',
			listing_only    BOOLEAN NOT NULL DEFAULT false,
			first_seen_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
			last_seen_at    TIMESTAMPTZ,
			confirmed_at    TIMESTAMPTZ,
			changed_at      TIMESTAMPTZ,
			PRIMARY KEY (fiscal_year, url)
		);
		CREATE TABLE IF NOT EXISTS budget_watch_alerts (
			fiscal_year TEXT NOT NULL,
			dataset     TEXT NOT NULL,
			signature   TEXT NOT NULL,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
			PRIMARY KEY (fiscal_year, dataset, signature)
		);`)
	return err
}

// BudgetWatchDocuments returns the documents recorded for the given years.
func (s *ProgressStore) BudgetWatchDocuments(ctx context.Context, fiscalYears []string) ([]BudgetWatchDocument, error) {
	rows, err := s.pool.Query(ctx, `SELECT fiscal_year, dataset, url, title, item, source_key, sha256, previous_sha256, size_bytes,
			etag, last_modified, seen_count, check_error, listing_only, first_seen_at, last_seen_at, confirmed_at, changed_at
		FROM budget_watch_documents WHERE fiscal_year = ANY($1) ORDER BY fiscal_year, dataset, url`, fiscalYears)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []BudgetWatchDocument{}
	for rows.Next() {
		var d BudgetWatchDocument
		if err := rows.Scan(&d.FiscalYear, &d.Dataset, &d.URL, &d.Title, &d.Item, &d.SourceKey, &d.SHA256, &d.PreviousSHA256, &d.SizeBytes,
			&d.ETag, &d.LastModified, &d.SeenCount, &d.CheckError, &d.ListingOnly, &d.FirstSeenAt, &d.LastSeenAt, &d.ConfirmedAt, &d.ChangedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// SaveBudgetWatchDocument inserts or replaces a document's record. The first
// sighting time is never overwritten.
func (s *ProgressStore) SaveBudgetWatchDocument(ctx context.Context, d BudgetWatchDocument) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO budget_watch_documents (fiscal_year, dataset, url, title, item, source_key, sha256,
			previous_sha256, size_bytes, etag, last_modified, seen_count, check_error, listing_only, first_seen_at, last_seen_at,
			confirmed_at, changed_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)
		ON CONFLICT (fiscal_year, url) DO UPDATE SET dataset=EXCLUDED.dataset, title=EXCLUDED.title, item=EXCLUDED.item,
			source_key=EXCLUDED.source_key, sha256=EXCLUDED.sha256, previous_sha256=EXCLUDED.previous_sha256,
			size_bytes=EXCLUDED.size_bytes, etag=EXCLUDED.etag, last_modified=EXCLUDED.last_modified, seen_count=EXCLUDED.seen_count,
			check_error=EXCLUDED.check_error, listing_only=EXCLUDED.listing_only, last_seen_at=EXCLUDED.last_seen_at,
			confirmed_at=EXCLUDED.confirmed_at, changed_at=EXCLUDED.changed_at`,
		d.FiscalYear, d.Dataset, d.URL, truncate(d.Title, 300), d.Item, d.SourceKey, d.SHA256, d.PreviousSHA256, d.SizeBytes,
		d.ETag, d.LastModified, d.SeenCount, truncate(d.CheckError, 300), d.ListingOnly, d.FirstSeenAt, d.LastSeenAt, d.ConfirmedAt, d.ChangedAt)
	return err
}

// ClaimBudgetWatchAlert records that an alert is being sent; false when it
// already was.
func (s *ProgressStore) ClaimBudgetWatchAlert(ctx context.Context, fiscalYear, dataset, signature string) (bool, error) {
	tag, err := s.pool.Exec(ctx, `INSERT INTO budget_watch_alerts (fiscal_year, dataset, signature) VALUES ($1,$2,$3)
		ON CONFLICT DO NOTHING`, fiscalYear, dataset, signature)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// ReleaseBudgetWatchAlert undoes a claim whose notification was not sent.
func (s *ProgressStore) ReleaseBudgetWatchAlert(ctx context.Context, fiscalYear, dataset, signature string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM budget_watch_alerts WHERE fiscal_year=$1 AND dataset=$2 AND signature=$3`,
		fiscalYear, dataset, signature)
	return err
}

// AdminUserIDs lists the users holding the admin role.
func (s *ProgressStore) AdminUserIDs(ctx context.Context) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT ur.user_id::text FROM user_roles ur JOIN roles r ON r.id = ur.role_id
		WHERE r.name = 'admin' ORDER BY 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// BudgetWatchSources lists the budget watcher's sources and their freshness.
func (s *ProgressStore) BudgetWatchSources(ctx context.Context) ([]BudgetWatchSource, error) {
	rows, err := s.pool.Query(ctx, `SELECT key, name, url, last_attempt_at, last_success_at, failing_since, last_error, last_items, last_matches
		FROM commitment_watch_sources WHERE starts_with(key, $1) ORDER BY key`, BudgetWatchSourcePrefix)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []BudgetWatchSource{}
	for rows.Next() {
		var w BudgetWatchSource
		if err := rows.Scan(&w.Key, &w.Name, &w.URL, &w.LastAttemptAt, &w.LastSuccessAt, &w.FailingSince, &w.LastError, &w.LastItems, &w.LastMatches); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}
