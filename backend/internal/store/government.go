package store

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/deptdata"
)

type GovernmentOfficial struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	NameLocal    string    `json:"nameLocal,omitempty"`
	Position     string    `json:"position"`
	Ministry     string    `json:"ministry"`
	Party        string    `json:"party"`
	Constituency string    `json:"constituency"`
	PhotoURL     string    `json:"photoUrl,omitempty"`
	Phone        string    `json:"phone,omitempty"`
	Email        string    `json:"email,omitempty"`
	SortOrder    int       `json:"sortOrder"`
	AcID         *int      `json:"acId,omitempty"` // FK to assembly_constituencies.id (nil if not yet resolved)
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type GovernmentStore struct {
	pool *pgxpool.Pool
}

func NewGovernmentStore(pool *pgxpool.Pool) *GovernmentStore {
	return &GovernmentStore{pool: pool}
}

// EnsureSchema adds new columns to government_officials for existing DB volumes.
func (s *GovernmentStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		ALTER TABLE government_officials ADD COLUMN IF NOT EXISTS ac_id INTEGER REFERENCES assembly_constituencies (id) ON DELETE SET NULL;
		CREATE INDEX IF NOT EXISTS idx_govt_officials_ac ON government_officials (ac_id);`)
	return err
}

// EnsureOfficials applies each reviewed Council of Ministers seed version once, so
// the government directory is complete even on databases first seeded before the
// full roster existed (the SQL seed only runs on an empty volume, and the Wikipedia
// sync would import the wrong cabinet). Roster fields (position, portfolio, party,
// constituency, order, ac_id) are refreshed from the seed; photo, phone and email
// (backfilled separately) are preserved. ac_id is resolved deterministically from
// the seed AC number. Officials no longer in the seed are pruned, so a name
// corrected to the real candidate doesn't leave an orphan row. Later syncs and
// administrator edits survive subsequent boots. Returns rows written.
func (s *GovernmentStore) EnsureOfficials(ctx context.Context, officials []deptdata.MinisterSeed) (int, error) {
	if len(officials) == 0 {
		return 0, fmt.Errorf("empty minister seed")
	}
	raw, err := json.Marshal(officials)
	if err != nil {
		return 0, err
	}
	version := fmt.Sprintf("%x", sha256.Sum256(raw))
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(20261013,2); CREATE TABLE IF NOT EXISTS government_seed_versions(version TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return 0, err
	}
	var applied bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM government_seed_versions WHERE version=$1)`, version).Scan(&applied); err != nil {
		return 0, err
	}
	if applied {
		return 0, tx.Commit(ctx)
	}
	n := 0
	names := make([]string, 0, len(officials))
	for _, o := range officials {
		names = append(names, o.Name)
		ct, err := tx.Exec(ctx, `
			INSERT INTO government_officials (name, position, ministry, party, constituency, sort_order, ac_id)
			VALUES ($1, $2, $3, $4, $5, $6, (SELECT id FROM assembly_constituencies WHERE ac_number = $7))
			ON CONFLICT (name) DO UPDATE SET
				position     = EXCLUDED.position,
				ministry     = EXCLUDED.ministry,
				party        = EXCLUDED.party,
				constituency = EXCLUDED.constituency,
				sort_order   = EXCLUDED.sort_order,
				ac_id        = COALESCE(EXCLUDED.ac_id, government_officials.ac_id)`,
			o.Name, o.Position, o.Ministry, o.Party, o.Constituency, o.SortOrder, o.AC)
		if err != nil {
			return n, err
		}
		n += int(ct.RowsAffected())
	}
	if _, err := tx.Exec(ctx, `DELETE FROM government_officials WHERE name <> ALL($1)`, names); err != nil {
		return n, err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO government_seed_versions(version) VALUES($1)`, version); err != nil {
		return 0, err
	}
	return n, tx.Commit(ctx)
}

func (s *GovernmentStore) ListAll(ctx context.Context) ([]GovernmentOfficial, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, COALESCE(name_local, ''), position, ministry, party, constituency,
		       COALESCE(photo_url, ''), COALESCE(phone, ''), COALESCE(email, ''),
		       sort_order, ac_id, created_at, updated_at
		FROM government_officials
		ORDER BY sort_order, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []GovernmentOfficial
	for rows.Next() {
		var o GovernmentOfficial
		if err := rows.Scan(
			&o.ID, &o.Name, &o.NameLocal, &o.Position, &o.Ministry,
			&o.Party, &o.Constituency, &o.PhotoURL, &o.Phone, &o.Email,
			&o.SortOrder, &o.AcID, &o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, o)
	}
	return items, rows.Err()
}

func (s *GovernmentStore) GetByID(ctx context.Context, id int) (*GovernmentOfficial, error) {
	var o GovernmentOfficial
	err := s.pool.QueryRow(ctx, `
		SELECT id, name, COALESCE(name_local, ''), position, ministry, party, constituency,
		       COALESCE(photo_url, ''), COALESCE(phone, ''), COALESCE(email, ''),
		       sort_order, ac_id, created_at, updated_at
		FROM government_officials WHERE id = $1`, id).Scan(
		&o.ID, &o.Name, &o.NameLocal, &o.Position, &o.Ministry,
		&o.Party, &o.Constituency, &o.PhotoURL, &o.Phone, &o.Email,
		&o.SortOrder, &o.AcID, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// SyncInput is the payload accepted by the sync endpoint.
type SyncInput struct {
	Name         string `json:"name"`
	NameLocal    string `json:"nameLocal"`
	Position     string `json:"position"`
	Ministry     string `json:"ministry"`
	Party        string `json:"party"`
	Constituency string `json:"constituency"`
	SortOrder    int    `json:"sortOrder"`
}

// SyncAll replaces all officials in a single transaction.
func (s *GovernmentStore) SyncAll(ctx context.Context, officials []SyncInput) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM government_officials`); err != nil {
		return 0, err
	}

	for _, o := range officials {
		_, err := tx.Exec(ctx, `
			INSERT INTO government_officials (name, name_local, position, ministry, party, constituency, sort_order)
			VALUES ($1, NULLIF($2, ''), $3, $4, $5, $6, $7)`,
			o.Name, o.NameLocal, o.Position, o.Ministry, o.Party, o.Constituency, o.SortOrder)
		if err != nil {
			return 0, err
		}
	}

	// Resolve constituency text → ac_id by fuzzy-matching against assembly_constituencies.
	_, err = tx.Exec(ctx, `
		UPDATE government_officials o
		SET ac_id = ac.id
		FROM assembly_constituencies ac
		WHERE LOWER(TRIM(o.constituency)) = LOWER(TRIM(ac.name))
		   OR LOWER(TRIM(o.constituency)) = LOWER(TRIM(ac.name_local))`)
	if err != nil {
		return 0, err
	}

	// Back-fill MLA name/party onto the matched assembly constituency rows.
	_, err = tx.Exec(ctx, `
		UPDATE assembly_constituencies ac
		SET mla_name = o.name, mla_party = o.party, mla_source = 'government_sync'
		FROM government_officials o
		WHERE o.ac_id = ac.id
		  AND o.ac_id IS NOT NULL`)
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return len(officials), nil
}

// BackfillMinisterPhotos copies mla_photo_url from the linked assembly constituency
// onto each government official's photo_url. Matching uses the ac_id FK if set,
// then falls back to a case-insensitive constituency name comparison (stripping the
// "(SC)" reserved-category suffix before comparing). The clear pass removes stale
// photos if a minister's constituency no longer has a photo. Self-correcting and
// idempotent — safe to call at boot and after every sync.
func (s *GovernmentStore) BackfillMinisterPhotos(ctx context.Context) (int, error) {
	set, err := s.pool.Exec(ctx, `
		UPDATE government_officials go
		SET photo_url = ac.mla_photo_url, updated_at = now()
		FROM assembly_constituencies ac
		WHERE ac.mla_photo_url IS NOT NULL
		  AND go.photo_url IS DISTINCT FROM ac.mla_photo_url
		  AND (
		    go.ac_id = ac.id
		    OR LOWER(TRIM(go.constituency)) = LOWER(TRIM(ac.name))
		    OR LOWER(REPLACE(TRIM(go.constituency),' (SC)','')) = LOWER(TRIM(ac.name))
		  )`)
	if err != nil {
		return 0, err
	}
	cleared, err := s.pool.Exec(ctx, `
		UPDATE government_officials go
		SET photo_url = NULL, updated_at = now()
		WHERE go.photo_url IS NOT NULL
		  AND NOT EXISTS (
		    SELECT 1 FROM assembly_constituencies ac
		    WHERE ac.mla_photo_url = go.photo_url
		      AND (
		        go.ac_id = ac.id
		        OR LOWER(TRIM(go.constituency)) = LOWER(TRIM(ac.name))
		        OR LOWER(REPLACE(TRIM(go.constituency),' (SC)','')) = LOWER(TRIM(ac.name))
		      )
		  )`)
	if err != nil {
		return 0, err
	}
	return int(set.RowsAffected() + cleared.RowsAffected()), nil
}
