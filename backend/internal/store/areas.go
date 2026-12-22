package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/webpush"
)

// AreaStore backs "My Area": what is new in a district, and the people who
// follow one. Following needs no account. A browser makes up a random key; we
// keep only its digest, the districts, the language and, when alerts are on,
// the address its push service gave it.
type AreaStore struct{ pool *pgxpool.Pool }

func NewAreaStore(pool *pgxpool.Pool) *AreaStore { return &AreaStore{pool: pool} }

func (s *AreaStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS area_followers (
			follower   TEXT PRIMARY KEY, -- SHA-256 of the browser's random key
			lang       TEXT NOT NULL DEFAULT 'en',
			endpoint   TEXT NOT NULL DEFAULT '',
			p256dh     TEXT NOT NULL DEFAULT '',
			auth       TEXT NOT NULL DEFAULT '',
			last_alert DATE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE TABLE IF NOT EXISTS area_follows (
			follower   TEXT NOT NULL REFERENCES area_followers (follower) ON DELETE CASCADE,
			district   TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			PRIMARY KEY (follower, district)
		);
		-- One key pair for this site, made on the first start.
		CREATE TABLE IF NOT EXISTS web_push_key (
			id          BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (id),
			private_key BYTEA NOT NULL
		);`)
	return err
}

// PushKey returns the site's key for web push, making it on the first call.
func (s *AreaStore) PushKey(ctx context.Context) (*webpush.Key, error) {
	fresh, err := webpush.NewKey()
	if err != nil {
		return nil, err
	}
	raw, err := fresh.Bytes()
	if err != nil {
		return nil, err
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO web_push_key (private_key) VALUES ($1) ON CONFLICT DO NOTHING`, raw); err != nil {
		return nil, err
	}
	if err := s.pool.QueryRow(ctx, `SELECT private_key FROM web_push_key`).Scan(&raw); err != nil {
		return nil, err
	}
	return webpush.ParseKey(raw)
}

// MaxFollows is how many districts one browser can follow.
const MaxFollows = 5

var (
	ErrUnknownDistrict = errors.New("unknown district")
	ErrTooManyFollows  = errors.New("too many districts")
	ErrNotFollowing    = errors.New("not following any district")
)

func followerID(key string) string {
	sum := sha256.Sum256([]byte("area-follower|" + key))
	return hex.EncodeToString(sum[:])
}

// Follow adds a district to a browser's list.
func (s *AreaStore) Follow(ctx context.Context, key, lang, district string) error {
	id := followerID(key)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var known bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM districts d WHERE `+slugExpr+` = $1)`, district).Scan(&known); err != nil {
		return err
	}
	if !known {
		return ErrUnknownDistrict
	}
	// The upsert locks the row, so two taps at once cannot pass the limit.
	if _, err := tx.Exec(ctx, `
		INSERT INTO area_followers (follower, lang) VALUES ($1, $2)
		ON CONFLICT (follower) DO UPDATE SET lang = EXCLUDED.lang, updated_at = now()`, id, lang); err != nil {
		return err
	}
	var others int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM area_follows WHERE follower = $1 AND district <> $2`, id, district).Scan(&others); err != nil {
		return err
	}
	if others >= MaxFollows {
		return ErrTooManyFollows
	}
	if _, err := tx.Exec(ctx, `INSERT INTO area_follows (follower, district) VALUES ($1, $2) ON CONFLICT DO NOTHING`, id, district); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Unfollow drops a district; the last one takes everything we keep with it.
func (s *AreaStore) Unfollow(ctx context.Context, key, district string) error {
	id := followerID(key)
	if _, err := s.pool.Exec(ctx, `DELETE FROM area_follows WHERE follower = $1 AND district = $2`, id, district); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, `
		DELETE FROM area_followers f WHERE f.follower = $1
		  AND NOT EXISTS (SELECT 1 FROM area_follows a WHERE a.follower = f.follower)`, id)
	return err
}

// SetAlerts turns a browser's alerts on, or off with an empty subscription.
func (s *AreaStore) SetAlerts(ctx context.Context, key, lang string, sub webpush.Subscription) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE area_followers SET lang = $2, endpoint = $3, p256dh = $4, auth = $5, updated_at = now()
		WHERE follower = $1`, followerID(key), lang, sub.Endpoint, sub.P256dh, sub.Auth)
	if err == nil && tag.RowsAffected() == 0 && sub.Endpoint != "" {
		return ErrNotFollowing
	}
	return err
}

// AreaFollower is one browser with alerts on.
type AreaFollower struct {
	ID        string
	Lang      string
	Sub       webpush.Subscription
	Districts []string
}

// AlertsDue lists the browsers with alerts on that got none on day.
func (s *AreaStore) AlertsDue(ctx context.Context, day string) ([]AreaFollower, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT f.follower, f.lang, f.endpoint, f.p256dh, f.auth, array_agg(a.district ORDER BY a.created_at, a.district)
		FROM area_followers f JOIN area_follows a USING (follower)
		WHERE f.endpoint <> '' AND (f.last_alert IS NULL OR f.last_alert < $1::date)
		GROUP BY f.follower`, day)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AreaFollower
	for rows.Next() {
		var f AreaFollower
		if err := rows.Scan(&f.ID, &f.Lang, &f.Sub.Endpoint, &f.Sub.P256dh, &f.Sub.Auth, &f.Districts); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// ClaimAlert marks a browser as alerted on day before the message goes out, so
// a restart never sends it twice. false: somebody else has it.
func (s *AreaStore) ClaimAlert(ctx context.Context, id, day string) (bool, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE area_followers SET last_alert = $2::date
		WHERE follower = $1 AND endpoint <> '' AND (last_alert IS NULL OR last_alert < $2::date)`, id, day)
	return err == nil && tag.RowsAffected() == 1, err
}

// DropAlerts forgets an address its push service no longer knows.
func (s *AreaStore) DropAlerts(ctx context.Context, id, endpoint string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE area_followers SET endpoint = '', p256dh = '', auth = '' WHERE follower = $1 AND endpoint = $2`, id, endpoint)
	return err
}

// FollowCounts is the number of followers per district, for the admin page.
type FollowCounts struct {
	People    int            `json:"people"`
	Alerts    int            `json:"alerts"`
	Districts map[string]int `json:"districts"`
}

func (s *AreaStore) Counts(ctx context.Context) (*FollowCounts, error) {
	out := &FollowCounts{Districts: map[string]int{}}
	if err := s.pool.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE endpoint <> '') FROM area_followers`).Scan(&out.People, &out.Alerts); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `SELECT district, count(*) FROM area_follows GROUP BY 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var d string
		var n int
		if err := rows.Scan(&d, &n); err != nil {
			return nil, err
		}
		out.Districts[d] = n
	}
	return out, rows.Err()
}

// Area is one district.
type Area struct {
	ID        int    `json:"id"`
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	NameLocal string `json:"nameLocal"`
}

// District finds a district by slug; nil when there is none.
func (s *AreaStore) District(ctx context.Context, slug string) (*Area, error) {
	var a Area
	err := s.pool.QueryRow(ctx, `SELECT d.id, `+slugExpr+`, d.name, COALESCE(d.name_local, '') FROM districts d WHERE `+slugExpr+` = $1 LIMIT 1`, slug).
		Scan(&a.ID, &a.Slug, &a.Name, &a.NameLocal)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// AreaPetition is a published petition of a district.
type AreaPetition struct {
	ID         int       `json:"id"`
	Title      string    `json:"title"`
	Signatures int       `json:"signatures"`
	CreatedAt  time.Time `json:"createdAt"`
}

// Petitions returns the newest published petitions of a district and how many
// there are, published between two times; zero times mean all.
func (s *AreaStore) Petitions(ctx context.Context, district int, since, until time.Time, limit int) ([]AreaPetition, int, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT p.id, p.title, p.upvotes, p.created_at, count(*) OVER ()
		FROM proposals p
		WHERE p.visibility = 'published'
		  AND (p.district_id = $1 OR EXISTS (SELECT 1 FROM proposal_districts x WHERE x.proposal_id = p.id AND x.district_id = $1))
		  AND ($2::timestamptz IS NULL OR COALESCE(p.reviewed_at, p.created_at) > $2 AND p.created_at > $2 - interval '4 days')
		  AND ($4::timestamptz IS NULL OR COALESCE(p.reviewed_at, p.created_at) <= $4)
		ORDER BY p.created_at DESC, p.id DESC LIMIT $3`, district, timeArg(since), limit, timeArg(until))
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out, total := []AreaPetition{}, 0
	for rows.Next() {
		var p AreaPetition
		if err := rows.Scan(&p.ID, &p.Title, &p.Signatures, &p.CreatedAt, &total); err != nil {
			return nil, 0, err
		}
		out = append(out, p)
	}
	return out, total, rows.Err()
}

func timeArg(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t
}

// AreaOfficer is a post of a district that has a new holder.
type AreaOfficer struct {
	Office   string `json:"office"`             // police office, or "" for the Collector
	OfficeID *int   `json:"officeId,omitempty"` // of /police/offices/:id
	Post     string `json:"post"`
	Name     string `json:"name"`
	Day      string `json:"day"` // when we saw the change
}

// NewOfficers lists the posts of a district whose holder changed
// between two times (a zero until means now), seniors first. A name is shown only while the official page still lists it
// for that post, so a name taken down there also goes here.
func (s *AreaStore) NewOfficers(ctx context.Context, district int, since, until time.Time, limit int) ([]AreaOfficer, int, error) {
	rows, err := s.pool.Query(ctx, `
		WITH ch AS (
			SELECT DISTINCT ON (c.source, c.scope, c.post, c.new_name) c.*, r.finished_at
			FROM officer_changes c JOIN officer_refresh_runs r ON r.id = c.run_id
			WHERE r.finished_at > $2 AND ($4::timestamptz IS NULL OR r.finished_at <= $4) AND c.change <> 'removed' AND c.new_name <> ''
			ORDER BY c.source, c.scope, c.post, c.new_name, r.finished_at DESC
		), hit AS (
			SELECT pu.name AS office, pu.id AS office_id, ch.post, po.name, ch.finished_at, 1 AS grp, po.rank_order AS rank
			FROM ch
			JOIN police_units pu ON pu.name = ch.scope AND pu.revenue_district_id = $1 AND pu.duplicate_of IS NULL
			JOIN LATERAL (
				SELECT o.name, o.rank_order FROM police_officers o
				WHERE o.unit_id = pu.id AND o.name = ch.new_name
				  AND ch.post = o.designation || CASE WHEN COALESCE(o.station, '') NOT IN ('', pu.name) THEN ' · ' || o.station ELSE '' END
				LIMIT 1
			) po ON TRUE
			WHERE ch.source = 'police'
			UNION ALL
			SELECT '', NULL, ch.post, dc.name, ch.finished_at, 0, 0
			FROM ch
			JOIN districts d ON d.id = $1
			JOIN district_collectors dc ON dc.district = ch.scope AND dc.name = ch.new_name
				AND regexp_replace(lower(dc.district), '[^a-z]', '', 'g') = regexp_replace(lower(d.name), '[^a-z]', '', 'g')
			WHERE ch.source = 'collector'
		)
		SELECT office, office_id, post, name, to_char(finished_at AT TIME ZONE 'Asia/Kolkata', 'YYYY-MM-DD'), count(*) OVER ()
		FROM hit ORDER BY grp, (post ILIKE 'station house%'), rank, finished_at DESC, post LIMIT $3`, district, since, limit, timeArg(until))
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out, total := []AreaOfficer{}, 0
	for rows.Next() {
		var o AreaOfficer
		if err := rows.Scan(&o.Office, &o.OfficeID, &o.Post, &o.Name, &o.Day, &total); err != nil {
			return nil, 0, err
		}
		out = append(out, o)
	}
	return out, total, rows.Err()
}

// AreaReports counts a district's public citizen reports.
type AreaReports struct {
	Month int `json:"month"` // reported in the last 30 days
	Open  int `json:"open"`
	Fixed int `json:"fixed"`
}

func (s *AreaStore) Reports(ctx context.Context, district int) (AreaReports, error) {
	var r AreaReports
	err := s.pool.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE created_at > now() - interval '30 days'),
		       count(*) FILTER (WHERE fix_status IS DISTINCT FROM 'verified'),
		       count(*) FILTER (WHERE fix_status = 'verified')
		FROM issues WHERE district_id = $1 AND is_public`, district).Scan(&r.Month, &r.Open, &r.Fixed)
	return r, err
}
