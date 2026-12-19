package store

import (
	"context"
	"errors"
	"strconv"

	"github.com/jackc/pgx/v5"
)

// Removed police offices keep their search traffic: Google goes on ranking
// /police/offices/<id> for weeks after a unit is deleted (the 2026-11-25
// rebuild from the public Contact Us pages removed 46 of them), so each
// removed id remembers where its page now lives and nginx answers a 301
// there instead of the not-found page.

// PoliceOfficePath is the public page of a police office.
func PoliceOfficePath(id int) string { return "/police/offices/" + strconv.Itoa(id) }

// PoliceOfficeRedirect returns where a removed office's page now lives, or ""
// when the id is a live office (a live unit always wins) or unknown.
func (s *PoliceStore) PoliceOfficeRedirect(ctx context.Context, id int) (string, error) {
	var path string
	err := s.pool.QueryRow(ctx, `
		SELECT r.target_path FROM police_office_redirects r
		WHERE r.old_id = $1 AND NOT EXISTS (SELECT 1 FROM police_units u WHERE u.id = r.old_id)`, id).Scan(&path)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return path, err
}

// recordPoliceOfficeRedirect runs when an office is deleted. Its page, and
// every older page that pointed at it, now go to newPath; with no successor
// ("") those redirects are dropped, so a chain never ends on a removed page.
func recordPoliceOfficeRedirect(ctx context.Context, tx pgx.Tx, oldID int, oldName, newPath string) error {
	oldPath := PoliceOfficePath(oldID)
	if newPath == "" {
		_, err := tx.Exec(ctx, `DELETE FROM police_office_redirects WHERE target_path = $1`, oldPath)
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE police_office_redirects SET target_path = $2 WHERE target_path = $1`, oldPath, newPath); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO police_office_redirects (old_id, old_name, target_path) VALUES ($1, $2, $3)
		ON CONFLICT (old_id) DO UPDATE SET old_name = EXCLUDED.old_name, target_path = EXCLUDED.target_path, created_at = now()`,
		oldID, oldName, newPath)
	return err
}

// LegacyPoliceOfficeRedirect is a removed office whose redirect is seeded at
// boot: to the live office of a public Contact Us block (Section code) or,
// when no block covers it, to a structure page (Path).
type LegacyPoliceOfficeRedirect struct {
	OldID   int
	OldName string
	Section string // public_section_code of the covering office
	Path    string // used when Section is ""
}

// SeedLegacyPoliceOfficeRedirects records redirects for offices removed
// before the table existed. Idempotent; an entry whose covering office does
// not exist on this database is skipped (and retried next boot), and a
// redirect recorded since (by a later removal) is left as it is.
func (s *PoliceStore) SeedLegacyPoliceOfficeRedirects(ctx context.Context, entries []LegacyPoliceOfficeRedirect) (int, error) {
	added := 0
	for _, e := range entries {
		path := e.Path
		if e.Section != "" {
			var id int
			err := s.pool.QueryRow(ctx, `SELECT id FROM police_units WHERE public_section_code = $1`, e.Section).Scan(&id)
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			if err != nil {
				return added, err
			}
			path = PoliceOfficePath(id)
		}
		if path == "" || path == PoliceOfficePath(e.OldID) {
			continue
		}
		ct, err := s.pool.Exec(ctx, `
			INSERT INTO police_office_redirects (old_id, old_name, target_path) VALUES ($1, $2, $3)
			ON CONFLICT (old_id) DO NOTHING`, e.OldID, e.OldName, path)
		if err != nil {
			return added, err
		}
		added += int(ct.RowsAffected())
	}
	return added, nil
}
