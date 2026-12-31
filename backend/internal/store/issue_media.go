package store

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/storage"
)

// Photos of a report follow its visibility. Uploads land in the public bucket
// (readable by anyone with the URL); when a report is hidden — by its reporter,
// by a moderator, or because a sensitive category is private from the start —
// its photos are moved to the private bucket and the stored URLs switch to the
// private form. Making the report public moves them back. Readers who may see
// a hidden report (its reporter, admins) get short-lived signed links.

// privateMedia is the installed mover/signer (nil: storage not configured).
// Package-level because issues are scanned by free functions (scanIssue).
var privateMedia atomic.Pointer[storage.PrivateMedia]

// SetPrivateMedia installs the private-media mover. Call once at startup.
func SetPrivateMedia(m storage.PrivateMedia) {
	if m == nil {
		privateMedia.Store(nil)
		return
	}
	privateMedia.Store(&m)
}

func currentPrivateMedia() storage.PrivateMedia {
	if p := privateMedia.Load(); p != nil {
		return *p
	}
	return nil
}

// signMediaURL turns a stored private URL into a short-lived signed link. Any
// other URL is returned unchanged. On a signing error the URL is dropped: the
// private form never opens in a browser anyway.
func signMediaURL(url string) string {
	m := currentPrivateMedia()
	if m == nil || url == "" {
		return url
	}
	key, ok := m.PrivateKey(url)
	if !ok {
		return url
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	signed, err := m.SignedURL(ctx, key)
	if err != nil {
		return ""
	}
	return signed
}

// issueMediaRef is one stored photo URL of a report.
type issueMediaRef struct {
	table string // "issues.photo_url" | "issues.fixed_photo_url" | "issue_updates.photo_url" | "issues.withheld_photo_url"
	id    int    // issue id or issue_update id
	url   string
	// private keeps the photo in the private bucket even while the report is public.
	private bool
}

// SyncIssueMedia puts a report's photos where its visibility says: private
// bucket when hidden, public bucket when public. Idempotent; safe to call after
// any change. A photo missing from both buckets is left as is (logged).
//
// One sync at a time per report, on any server: two that cross could each delete
// the copy the other had just made. Visibility is read under the lock, so whoever
// hides the report while its photos move has the last word.
func (s *IssueStore) SyncIssueMedia(ctx context.Context, issueID int) error {
	m := currentPrivateMedia()
	if m == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	// Everything below runs on this one connection, so waiting syncs never starve
	// the one that holds the lock.
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1, $2)`, issueMediaLock, issueID); err != nil {
		// It may have been granted as the wait was cut short: drop the session.
		_ = conn.Conn().Close(context.WithoutCancel(ctx))
		return err
	}
	defer func() {
		// A stalled connection must not hold up the pool; closing it frees the lock.
		done, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if _, err := conn.Exec(done, `SELECT pg_advisory_unlock($1, $2)`, issueMediaLock, issueID); err != nil {
			_ = conn.Conn().Close(done)
		}
	}()
	return syncIssueMedia(ctx, conn, m, issueID)
}

// issueMediaLock is the advisory-lock class of SyncIssueMedia ("IMED").
const issueMediaLock = 0x494d4544

func syncIssueMedia(ctx context.Context, conn *pgxpool.Conn, m storage.PrivateMedia, issueID int) error {
	var isPublic bool
	var photo, fixed, withheld string
	err := conn.QueryRow(ctx,
		`SELECT COALESCE(is_public, TRUE), COALESCE(photo_url,''), COALESCE(fixed_photo_url,''), withheld_photo_url FROM issues WHERE id = $1`,
		issueID).Scan(&isPublic, &photo, &fixed, &withheld)
	if err != nil {
		return err
	}
	refs := []issueMediaRef{
		{table: "issues.photo_url", id: issueID, url: photo},
		{table: "issues.fixed_photo_url", id: issueID, url: fixed},
		{table: "issues.withheld_photo_url", id: issueID, url: withheld, private: true},
	}
	rows, err := conn.Query(ctx, `SELECT id, photo_url FROM issue_updates WHERE issue_id = $1 AND COALESCE(photo_url,'') <> ''`, issueID)
	if err != nil {
		return err
	}
	for rows.Next() {
		var r issueMediaRef
		r.table = "issue_updates.photo_url"
		if err := rows.Scan(&r.id, &r.url); err != nil {
			rows.Close()
			return err
		}
		refs = append(refs, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	var firstErr error
	for _, r := range refs {
		if r.url == "" {
			continue
		}
		var key, next string
		var move func(context.Context, string) error
		if isPublic && !r.private {
			k, ok := m.PrivateKey(r.url)
			if !ok {
				continue
			}
			key, next, move = k, m.PublicURL(k), m.MakePublic
		} else {
			// A photo already recorded as private is checked too: a move that broke
			// off after copying leaves a public copy.
			k, ok := m.PublicKey(r.url)
			if !ok {
				k, ok = m.PrivateKey(r.url)
			}
			if !ok {
				continue
			}
			key, next, move = k, m.PrivateURL(k), m.MakePrivate
		}
		if err := move(ctx, key); err != nil {
			if errors.Is(err, storage.ErrMediaMissing) {
				slog.Warn("issue media: photo in neither bucket", "issue", issueID, "key", key)
				continue
			}
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		if err := setMediaURL(ctx, conn, r, next); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func setMediaURL(ctx context.Context, conn *pgxpool.Conn, r issueMediaRef, url string) error {
	var q string
	switch r.table {
	case "issues.photo_url":
		q = `UPDATE issues SET photo_url = $2 WHERE id = $1 AND photo_url = $3`
	case "issues.fixed_photo_url":
		q = `UPDATE issues SET fixed_photo_url = $2 WHERE id = $1 AND fixed_photo_url = $3`
	case "issues.withheld_photo_url":
		q = `UPDATE issues SET withheld_photo_url = $2 WHERE id = $1 AND withheld_photo_url = $3`
	case "issue_updates.photo_url":
		q = `UPDATE issue_updates SET photo_url = $2 WHERE id = $1 AND photo_url = $3`
	default:
		return fmt.Errorf("issue media: unknown column %s", r.table)
	}
	_, err := conn.Exec(ctx, q, r.id, url, r.url)
	return err
}

// syncMediaIfHidden moves newly added photos of a hidden report to the private
// bucket. Errors are logged; the boot reconcile retries.
func (s *IssueStore) syncMediaIfHidden(ctx context.Context, issueID int) {
	if currentPrivateMedia() == nil {
		return
	}
	var isPublic bool
	if err := s.pool.QueryRow(ctx, `SELECT COALESCE(is_public, TRUE) FROM issues WHERE id = $1`, issueID).Scan(&isPublic); err != nil || isPublic {
		return
	}
	if err := s.SyncIssueMedia(context.WithoutCancel(ctx), issueID); err != nil {
		slog.Warn("issue media: sync after new photo", "issue", issueID, "err", err)
	}
}

// ReconcileIssueMedia syncs every report whose photos may be in the wrong
// bucket: hidden reports (or withheld photos) with a public photo URL and
// public reports with a private one. Run at boot; returns how many reports it touched.
func (s *IssueStore) ReconcileIssueMedia(ctx context.Context) (int, error) {
	m := currentPrivateMedia()
	if m == nil {
		return 0, nil
	}
	pubPrefix := m.PublicURL("")
	privPrefix := m.PrivateURL("")
	rows, err := s.pool.Query(ctx, `
		SELECT i.id FROM issues i
		WHERE (NOT COALESCE(i.is_public, TRUE) AND (
		         starts_with(COALESCE(i.photo_url,''), $1) OR starts_with(COALESCE(i.fixed_photo_url,''), $1)
		         OR EXISTS (SELECT 1 FROM issue_updates u WHERE u.issue_id = i.id AND starts_with(COALESCE(u.photo_url,''), $1))))
		   OR (COALESCE(i.is_public, TRUE) AND (
		         starts_with(COALESCE(i.photo_url,''), $2) OR starts_with(COALESCE(i.fixed_photo_url,''), $2)
		         OR EXISTS (SELECT 1 FROM issue_updates u WHERE u.issue_id = i.id AND starts_with(COALESCE(u.photo_url,''), $2))))
		   OR starts_with(i.withheld_photo_url, $1)
		ORDER BY i.id`, pubPrefix, privPrefix)
	if err != nil {
		return 0, err
	}
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	var firstErr error
	for _, id := range ids {
		if err := s.SyncIssueMedia(ctx, id); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("issue %d: %w", id, err)
		}
	}
	return len(ids), firstErr
}
