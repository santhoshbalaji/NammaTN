package store

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/heritagedata"
)

// HeritageStore manages the curated heritage-sites layer: monuments, temples,
// forts, archaeological sites and natural landmarks, geocoded and classified by
// historical era for the citizen GIS map.
type HeritageStore struct {
	pool *pgxpool.Pool
}

func NewHeritageStore(pool *pgxpool.Pool) *HeritageStore {
	return &HeritageStore{pool: pool}
}

// EnsureSchema idempotently creates the heritage_sites table and indexes.
func (s *HeritageStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS heritage_sites (
			id            SERIAL PRIMARY KEY,
			slug          TEXT NOT NULL UNIQUE,
			name          TEXT NOT NULL,
			name_local    TEXT NOT NULL DEFAULT '',
			category      TEXT NOT NULL DEFAULT 'monument',
			era           TEXT NOT NULL DEFAULT '',
			dynasty       TEXT NOT NULL DEFAULT '',
			built_label   TEXT NOT NULL DEFAULT '',
			protection    TEXT NOT NULL DEFAULT '',
			district_id   INTEGER REFERENCES districts(id) ON DELETE SET NULL,
			district_name TEXT NOT NULL DEFAULT '',
			location      TEXT NOT NULL DEFAULT '',
			summary       TEXT NOT NULL DEFAULT '',
			summary_local TEXT NOT NULL DEFAULT '',
			source_url    TEXT NOT NULL DEFAULT '',
			latitude      DOUBLE PRECISION NOT NULL,
			longitude     DOUBLE PRECISION NOT NULL,
			flagship      BOOLEAN NOT NULL DEFAULT FALSE,
			created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_heritage_sites_era      ON heritage_sites (era);
		CREATE INDEX IF NOT EXISTS idx_heritage_sites_category ON heritage_sites (category);
		CREATE INDEX IF NOT EXISTS idx_heritage_sites_district ON heritage_sites (district_id);

		-- "Plan your visit" strip: standard hours / fee class / how to reach.
		-- Empty when uncurated — the UI hides missing rows.
		ALTER TABLE heritage_sites ADD COLUMN IF NOT EXISTS visit_hours  TEXT NOT NULL DEFAULT '';
		ALTER TABLE heritage_sites ADD COLUMN IF NOT EXISTS visit_entry  TEXT NOT NULL DEFAULT '';
		ALTER TABLE heritage_sites ADD COLUMN IF NOT EXISTS visit_access TEXT NOT NULL DEFAULT '';`)
	if err != nil {
		return err
	}
	return s.ensureConditionSchema(ctx)
}

// SeedReconcile upserts the curated catalog on every boot (keyed by slug), so
// content edits in heritagedata ship with a deploy — the catalog is code-managed
// reference data, like district profiles. It then re-links district_id from the
// districts table by (aliased) name, so a heritage site follows the canonical
// district row even if districts were re-imported.
func (s *HeritageStore) SeedReconcile(ctx context.Context) error {
	batch := &pgx.Batch{}
	for _, site := range heritagedata.Sites {
		visit := heritagedata.VisitFor(site.Slug)
		batch.Queue(`
			INSERT INTO heritage_sites
				(slug, name, name_local, category, era, dynasty, built_label, protection,
				 district_name, location, summary, summary_local, source_url, latitude, longitude, flagship,
				 visit_hours, visit_entry, visit_access)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)
			ON CONFLICT (slug) DO UPDATE SET
				name = EXCLUDED.name, name_local = EXCLUDED.name_local,
				category = EXCLUDED.category, era = EXCLUDED.era, dynasty = EXCLUDED.dynasty,
				built_label = EXCLUDED.built_label, protection = EXCLUDED.protection,
				district_name = EXCLUDED.district_name, location = EXCLUDED.location,
				summary = EXCLUDED.summary, summary_local = EXCLUDED.summary_local,
				source_url = EXCLUDED.source_url, latitude = EXCLUDED.latitude,
				longitude = EXCLUDED.longitude, flagship = EXCLUDED.flagship,
				visit_hours = EXCLUDED.visit_hours, visit_entry = EXCLUDED.visit_entry,
				visit_access = EXCLUDED.visit_access,
				updated_at = now()`,
			site.Slug, site.Name, site.NameTa, site.Category, site.Era, site.Dynasty,
			site.BuiltLabel, site.Protection, site.District, site.Location,
			site.Summary, site.SummaryTa, site.SourceURL, site.Lat, site.Lng, site.Flagship,
			visit.Hours, visit.Entry, visit.Access)
	}
	res := s.pool.SendBatch(ctx, batch)
	if err := res.Close(); err != nil {
		return err
	}

	// Link district_id by name. normalizeDistrict handles the common LGD-name
	// variants so the seed's district labels match the canonical districts rows.
	_, err := s.pool.Exec(ctx, `
		UPDATE heritage_sites hs
		SET district_id = d.id
		FROM districts d
		WHERE lower(replace(replace(d.name,' ',''),'the','')) =
		      lower(replace(replace(hs.district_name,' ',''),'the',''))`)
	return err
}

// ---- Types ----

// HeritagePoint is the lean map marker for the public GIS layer.
type HeritagePoint struct {
	ID         int     `json:"id"`
	Slug       string  `json:"slug"`
	Name       string  `json:"name"`
	NameLocal  string  `json:"nameLocal,omitempty"`
	Category   string  `json:"category"`
	Era        string  `json:"era"`
	Protection string  `json:"protection,omitempty"`
	DistrictID int     `json:"districtId,omitempty"`
	District   string  `json:"district,omitempty"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	Flagship   bool    `json:"flagship,omitempty"`
}

// HeritageSite is the full detail payload.
type HeritageSite struct {
	ReferenceSourceURL string    `json:"referenceSourceUrl,omitempty"`
	ReferenceCheckedOn string    `json:"referenceCheckedOn,omitempty"`
	ReferenceScope     string    `json:"referenceScope,omitempty"`
	ID                 int       `json:"id"`
	Slug               string    `json:"slug"`
	Name               string    `json:"name"`
	NameLocal          string    `json:"nameLocal,omitempty"`
	Category           string    `json:"category"`
	Era                string    `json:"era"`
	Dynasty            string    `json:"dynasty,omitempty"`
	BuiltLabel         string    `json:"builtLabel,omitempty"`
	Protection         string    `json:"protection,omitempty"`
	DistrictID         int       `json:"districtId,omitempty"`
	District           string    `json:"district,omitempty"`
	Location           string    `json:"location,omitempty"`
	Summary            string    `json:"summary"`
	SummaryLocal       string    `json:"summaryLocal,omitempty"`
	SourceURL          string    `json:"sourceUrl,omitempty"`
	Latitude           float64   `json:"latitude"`
	Longitude          float64   `json:"longitude"`
	Flagship           bool      `json:"flagship,omitempty"`
	VisitHours         string    `json:"visitHours,omitempty"`
	VisitEntry         string    `json:"visitEntry,omitempty"`
	VisitAccess        string    `json:"visitAccess,omitempty"`
	VisitHoursLocal    string    `json:"visitHoursLocal,omitempty"`
	VisitEntryLocal    string    `json:"visitEntryLocal,omitempty"`
	VisitNote          string    `json:"visitNote,omitempty"`
	VisitNoteLocal     string    `json:"visitNoteLocal,omitempty"`
	VisitSourceURL     string    `json:"visitSourceUrl,omitempty"`
	VisitCheckedOn     string    `json:"visitCheckedOn,omitempty"`
	UpdatedAt          time.Time `json:"updatedAt"`
}

// HeritageFilter narrows the public list/points queries.
type HeritageFilter struct {
	Era        string
	Category   string
	Protection string
	DistrictID int
	Q          string
	Flagship   bool
}

// HeritageEraCount is one era's site count for the summary payload.
type HeritageEraCount struct {
	Era   string `json:"era"`
	Count int    `json:"count"`
}

// HeritageSummary powers the welcome-page tile and the explorer header.
type HeritageSummary struct {
	Total     int                `json:"total"`
	UNESCO    int                `json:"unesco"`
	ASI       int                `json:"asi"`
	Districts int                `json:"districts"`
	ByEra     []HeritageEraCount `json:"byEra"`
}

// HeritageDistrictIdentity is one district's heritage identity strip: geocoded
// site count plus its GI-registered products.
type HeritageDistrictIdentity struct {
	DistrictID int      `json:"districtId,omitempty"`
	District   string   `json:"district"`
	SiteCount  int      `json:"siteCount"`
	GIProducts []string `json:"giProducts,omitempty"`
}

func heritageConds(f HeritageFilter) (string, []any) {
	conds := []string{"TRUE"}
	var args []any
	add := func(cond string, val any) {
		args = append(args, val)
		conds = append(conds, strings.Replace(cond, "?", "$"+strconv.Itoa(len(args)), 1))
	}
	if f.Era != "" {
		add("era = ?", f.Era)
	}
	if f.Category != "" {
		add("category = ?", f.Category)
	}
	if f.Protection != "" {
		add("protection = ?", f.Protection)
	}
	if f.DistrictID > 0 {
		add("district_id = ?", f.DistrictID)
	}
	if f.Q != "" {
		args = append(args, f.Q)
		p := "$" + strconv.Itoa(len(args))
		conds = append(conds, "(name ILIKE '%'||"+p+"||'%' OR name_local ILIKE '%'||"+p+"||'%' OR location ILIKE '%'||"+p+"||'%')")
	}
	if f.Flagship {
		conds = append(conds, "flagship")
	}
	return strings.Join(conds, " AND "), args
}

// ListPoints returns lean markers for the map layer, optionally filtered.
func (s *HeritageStore) ListPoints(ctx context.Context, f HeritageFilter) ([]HeritagePoint, error) {
	where, args := heritageConds(f)
	rows, err := s.pool.Query(ctx, `
		SELECT id, slug, name, name_local, category, era, protection,
		       COALESCE(district_id,0), district_name, latitude, longitude, flagship
		FROM heritage_sites WHERE `+where+` ORDER BY name`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []HeritagePoint{}
	for rows.Next() {
		var p HeritagePoint
		if err := rows.Scan(&p.ID, &p.Slug, &p.Name, &p.NameLocal, &p.Category, &p.Era,
			&p.Protection, &p.DistrictID, &p.District, &p.Latitude, &p.Longitude, &p.Flagship); err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

// List returns full site records, optionally filtered (the explorer's list rail).
func (s *HeritageStore) List(ctx context.Context, f HeritageFilter) ([]HeritageSite, error) {
	where, args := heritageConds(f)
	rows, err := s.pool.Query(ctx, heritageSelect+` WHERE `+where+` ORDER BY flagship DESC, name`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []HeritageSite{}
	for rows.Next() {
		site, err := scanHeritageSite(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, site)
	}
	return items, rows.Err()
}

const heritageSelect = `
	SELECT id, slug, name, name_local, category, era, dynasty, built_label, protection,
	       COALESCE(district_id,0), district_name, location, summary, summary_local,
	       source_url, latitude, longitude, flagship,
	       visit_hours, visit_entry, visit_access, updated_at
	FROM heritage_sites`

func scanHeritageSite(row pgx.Row) (HeritageSite, error) {
	var h HeritageSite
	err := row.Scan(&h.ID, &h.Slug, &h.Name, &h.NameLocal, &h.Category, &h.Era, &h.Dynasty,
		&h.BuiltLabel, &h.Protection, &h.DistrictID, &h.District, &h.Location,
		&h.Summary, &h.SummaryLocal, &h.SourceURL, &h.Latitude, &h.Longitude, &h.Flagship,
		&h.VisitHours, &h.VisitEntry, &h.VisitAccess, &h.UpdatedAt)
	review := heritagedata.ReviewFor(h.Slug)
	h.ReferenceSourceURL, h.ReferenceCheckedOn, h.ReferenceScope = review.SourceURL, review.CheckedOn, review.Scope
	visit := heritagedata.VisitFor(h.Slug)
	h.VisitHoursLocal, h.VisitEntryLocal = visit.HoursTa, visit.EntryTa
	h.VisitNote, h.VisitNoteLocal = visit.Note, visit.NoteTa
	h.VisitSourceURL, h.VisitCheckedOn = visit.SourceURL, visit.CheckedOn
	return h, err
}

// GetBySlug returns one site, or nil when absent.
func (s *HeritageStore) GetBySlug(ctx context.Context, slug string) (*HeritageSite, error) {
	site, err := scanHeritageSite(s.pool.QueryRow(ctx, heritageSelect+` WHERE slug = $1`, slug))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &site, nil
}

// Summary returns headline counts for the welcome tile and explorer header.
func (s *HeritageStore) Summary(ctx context.Context) (*HeritageSummary, error) {
	sum := &HeritageSummary{ByEra: []HeritageEraCount{}}
	err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*),
		       COUNT(*) FILTER (WHERE protection = 'UNESCO'),
		       COUNT(*) FILTER (WHERE protection = 'ASI'),
		       COUNT(DISTINCT district_name)
		FROM heritage_sites`).Scan(&sum.Total, &sum.UNESCO, &sum.ASI, &sum.Districts)
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	rows, err := s.pool.Query(ctx, `SELECT era, COUNT(*) FROM heritage_sites GROUP BY era`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var era string
		var n int
		if err := rows.Scan(&era, &n); err != nil {
			return nil, err
		}
		counts[era] = n
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Emit eras in canonical chronological order.
	for _, era := range heritagedata.Eras {
		if n := counts[era]; n > 0 {
			sum.ByEra = append(sum.ByEra, HeritageEraCount{Era: era, Count: n})
		}
	}
	return sum, nil
}

// DistrictIdentity returns one district's heritage strip (site count + GI
// products) — the GI catalog is code-managed reference data served from memory.
func (s *HeritageStore) DistrictIdentity(ctx context.Context, districtID int) (*HeritageDistrictIdentity, error) {
	out := &HeritageDistrictIdentity{DistrictID: districtID}
	err := s.pool.QueryRow(ctx, `
		SELECT COALESCE(MAX(d.name),''), COUNT(hs.id)
		FROM districts d
		LEFT JOIN heritage_sites hs ON hs.district_id = d.id
		WHERE d.id = $1`, districtID).Scan(&out.District, &out.SiteCount)
	if err != nil {
		return nil, err
	}
	if out.District == "" {
		return nil, nil
	}
	out.GIProducts = giProductsFor(out.District)
	return out, nil
}

// giProductsFor matches a canonical district name against the GI catalog,
// tolerant of spacing/"The " prefix variants.
func giProductsFor(district string) []string {
	norm := func(s string) string {
		return strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(s, " ", ""), "the", ""))
	}
	want := norm(district)
	for _, gi := range heritagedata.GIProducts {
		if norm(gi.District) == want {
			return gi.Products
		}
	}
	return nil
}
