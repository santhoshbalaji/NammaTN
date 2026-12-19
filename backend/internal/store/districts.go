package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/districtdata"
)

// slugExpr derives a URL slug from a district name in SQL, so the slug used in
// ListAll and the one resolved in GetBySlug always agree.
const slugExpr = `TRIM(BOTH '-' FROM LOWER(REGEXP_REPLACE(d.name, '[^a-z0-9]+', '-', 'gi')))`

// Landmark is a famous place within a district.
type Landmark struct {
	Name        string `json:"name"`
	Category    string `json:"category,omitempty"`
	Location    string `json:"location,omitempty"`
	Description string `json:"description,omitempty"`
	Source      string `json:"source,omitempty"`
}

// DistrictCard is the compact shape for the all-districts dashboard.
type DistrictCard struct {
	ID                   int      `json:"id"`
	LGDCode              int      `json:"lgdCode"`
	Slug                 string   `json:"slug"`
	Name                 string   `json:"name"`
	NameLocal            string   `json:"nameLocal,omitempty"`
	Headquarters         string   `json:"headquarters,omitempty"`
	Region               string   `json:"region,omitempty"`
	Population           int      `json:"population,omitempty"`
	PopulationYear       int      `json:"populationYear,omitempty"`
	AreaSqKm             float64  `json:"areaSqKm,omitempty"`
	LiteracyRate         float64  `json:"literacyRate,omitempty"`
	Density              int      `json:"density,omitempty"`
	KnownFor             []string `json:"knownFor"`
	LeadingSector        string   `json:"leadingSector,omitempty"`
	TopRevenueDepartment string   `json:"topRevenueDepartment,omitempty"`
	TopRevenueDeptSlug   string   `json:"topRevenueDepartmentSlug,omitempty"`
	RevenueDivisions     int      `json:"revenueDivisions"`
	Taluks               int      `json:"taluks"`
	Villages             int      `json:"villages"`
	HasProfile           bool     `json:"hasProfile"`
}

// DistrictProfile is the full detail shape for one district.
type DistrictProfile struct {
	ID                   int        `json:"id"`
	Slug                 string     `json:"slug"`
	Name                 string     `json:"name"`
	NameLocal            string     `json:"nameLocal,omitempty"`
	Headquarters         string     `json:"headquarters,omitempty"`
	FormedYear           int        `json:"formedYear,omitempty"`
	Region               string     `json:"region,omitempty"`
	AreaSqKm             float64    `json:"areaSqKm,omitempty"`
	Population           int        `json:"population,omitempty"`
	PopulationYear       int        `json:"populationYear,omitempty"`
	Density              int        `json:"density,omitempty"`
	LiteracyRate         float64    `json:"literacyRate,omitempty"`
	SexRatio             int        `json:"sexRatio,omitempty"`
	Overview             string     `json:"overview,omitempty"`
	KnownFor             []string   `json:"knownFor"`
	LeadingSectors       []string   `json:"leadingSectors"`
	KeyIndustries        []string   `json:"keyIndustries"`
	TopRevenueDepartment string     `json:"topRevenueDepartment,omitempty"`
	TopRevenueDeptSlug   string     `json:"topRevenueDepartmentSlug,omitempty"`
	RevenueNote          string     `json:"revenueNote,omitempty"`
	Source               string     `json:"source,omitempty"`
	Rivers               []string   `json:"rivers"`
	Terrain              string     `json:"terrain,omitempty"`
	Highways             []string   `json:"highways"`
	RailHubs             []string   `json:"railHubs"`
	Airports             []string   `json:"airports"`
	Ports                []string   `json:"ports"`
	GeographyNote        string     `json:"geographyNote,omitempty"`
	RevenueDivisions     int        `json:"revenueDivisions"`
	Taluks               int        `json:"taluks"`
	Villages             int        `json:"villages"`
	HasProfile           bool       `json:"hasProfile"`
	Landmarks            []Landmark `json:"landmarks"`
}

type DistrictProfileStore struct {
	pool *pgxpool.Pool
}

func NewDistrictProfileStore(pool *pgxpool.Pool) *DistrictProfileStore {
	return &DistrictProfileStore{pool: pool}
}

// EnsureSchema creates the district profile tables if absent (existing DB volumes
// bootstrap here; db/init SQL only runs on a fresh volume).
func (s *DistrictProfileStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS district_profiles (
			id SERIAL PRIMARY KEY,
			district_id INTEGER NOT NULL UNIQUE REFERENCES districts (id) ON DELETE CASCADE,
			headquarters TEXT,
			formed_year INTEGER,
			region TEXT,
			area_sq_km NUMERIC,
			population INTEGER,
			population_year INTEGER,
			density INTEGER,
			literacy_rate NUMERIC,
			sex_ratio INTEGER,
			overview TEXT,
			known_for TEXT[] NOT NULL DEFAULT '{}',
			leading_sectors TEXT[] NOT NULL DEFAULT '{}',
			key_industries TEXT[] NOT NULL DEFAULT '{}',
			top_revenue_department TEXT,
			top_revenue_department_slug TEXT,
			revenue_note TEXT,
			source TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE TABLE IF NOT EXISTS district_landmarks (
			id SERIAL PRIMARY KEY,
			district_id INTEGER NOT NULL REFERENCES districts (id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			category TEXT,
			location TEXT,
			description TEXT,
			sort_order INTEGER NOT NULL DEFAULT 0,
			source TEXT
		);
		CREATE INDEX IF NOT EXISTS idx_district_landmarks_district_id ON district_landmarks (district_id);
		ALTER TABLE district_profiles ADD COLUMN IF NOT EXISTS rivers TEXT[] NOT NULL DEFAULT '{}';
		ALTER TABLE district_profiles ADD COLUMN IF NOT EXISTS terrain TEXT;
		ALTER TABLE district_profiles ADD COLUMN IF NOT EXISTS highways TEXT[] NOT NULL DEFAULT '{}';
		ALTER TABLE district_profiles ADD COLUMN IF NOT EXISTS rail_hubs TEXT[] NOT NULL DEFAULT '{}';
		ALTER TABLE district_profiles ADD COLUMN IF NOT EXISTS airports TEXT[] NOT NULL DEFAULT '{}';
		ALTER TABLE district_profiles ADD COLUMN IF NOT EXISTS ports TEXT[] NOT NULL DEFAULT '{}';
		ALTER TABLE district_profiles ADD COLUMN IF NOT EXISTS geography_note TEXT;`)
	return err
}

func (s *DistrictProfileStore) IsSeeded(ctx context.Context) (bool, error) {
	var count int
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM district_profiles`).Scan(&count)
	return count > 0, err
}

// SeedResult reports how the curated dataset matched the districts table.
type SeedResult struct {
	Matched   int
	Unmatched []string // curated district names with no matching districts row
}

// Seed upserts the curated profiles + landmarks, matching each profile to a
// districts row by NormalizeName (identical to the officedata seed). Idempotent.
func (s *DistrictProfileStore) Seed(ctx context.Context, profiles []districtdata.Profile) (*SeedResult, error) {
	districtByName := map[string]int{}
	rows, err := s.pool.Query(ctx, `SELECT id, name FROM districts`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			rows.Close()
			return nil, err
		}
		districtByName[NormalizeName(name)] = id
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	res := &SeedResult{}
	for _, p := range profiles {
		districtID, ok := districtByName[NormalizeName(p.District)]
		if !ok {
			res.Unmatched = append(res.Unmatched, p.District)
			continue
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO district_profiles
				(district_id, headquarters, formed_year, region, area_sq_km, population, population_year,
				 density, literacy_rate, sex_ratio, overview, known_for, leading_sectors, key_industries,
				 top_revenue_department, top_revenue_department_slug, revenue_note, source,
				 rivers, terrain, highways, rail_hubs, airports, ports, geography_note, updated_at)
			VALUES ($1, NULLIF($2,''), NULLIF($3,0), NULLIF($4,''), NULLIF($5::numeric,0), NULLIF($6,0), NULLIF($7,0),
				NULLIF($8,0), NULLIF($9::numeric,0), NULLIF($10,0), NULLIF($11,''), $12, $13, $14,
				NULLIF($15,''), NULLIF($16,''), NULLIF($17,''), NULLIF($18,''),
				COALESCE($19::text[],'{}'), NULLIF($20,''), COALESCE($21::text[],'{}'), COALESCE($22::text[],'{}'),
				COALESCE($23::text[],'{}'), COALESCE($24::text[],'{}'), NULLIF($25,''), now())
			ON CONFLICT (district_id) DO UPDATE SET
				headquarters = EXCLUDED.headquarters,
				formed_year = EXCLUDED.formed_year,
				region = EXCLUDED.region,
				area_sq_km = EXCLUDED.area_sq_km,
				population = EXCLUDED.population,
				population_year = EXCLUDED.population_year,
				density = EXCLUDED.density,
				literacy_rate = EXCLUDED.literacy_rate,
				sex_ratio = EXCLUDED.sex_ratio,
				overview = EXCLUDED.overview,
				known_for = EXCLUDED.known_for,
				leading_sectors = EXCLUDED.leading_sectors,
				key_industries = EXCLUDED.key_industries,
				top_revenue_department = EXCLUDED.top_revenue_department,
				top_revenue_department_slug = EXCLUDED.top_revenue_department_slug,
				revenue_note = EXCLUDED.revenue_note,
				source = EXCLUDED.source,
				rivers = EXCLUDED.rivers,
				terrain = EXCLUDED.terrain,
				highways = EXCLUDED.highways,
				rail_hubs = EXCLUDED.rail_hubs,
				airports = EXCLUDED.airports,
				ports = EXCLUDED.ports,
				geography_note = EXCLUDED.geography_note,
				updated_at = now()`,
			districtID, p.Headquarters, p.FormedYear, p.Region, p.AreaSqKm, p.Population, p.PopulationYear,
			p.Density, p.LiteracyRate, p.SexRatio, p.Overview, p.KnownFor, p.LeadingSectors, p.KeyIndustries,
			p.TopRevenueDepartment, p.TopRevenueDeptSlug, p.RevenueNote, p.Source,
			p.Rivers, p.Terrain, p.Highways, p.RailHubs, p.Airports, p.Ports, p.GeographyNote); err != nil {
			return nil, err
		}

		// Replace this district's landmarks.
		if _, err := tx.Exec(ctx, `DELETE FROM district_landmarks WHERE district_id = $1`, districtID); err != nil {
			return nil, err
		}
		for i, lm := range p.Landmarks {
			if _, err := tx.Exec(ctx, `
				INSERT INTO district_landmarks (district_id, name, category, location, description, sort_order, source)
				VALUES ($1, $2, NULLIF($3,''), NULLIF($4,''), NULLIF($5,''), $6, NULLIF($7,''))`,
				districtID, lm.Name, lm.Category, lm.Location, lm.Description, i, lm.Source); err != nil {
				return nil, err
			}
		}
		res.Matched++
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return res, nil
}

// ListAll returns every district as a dashboard card. Districts without a curated
// profile still appear (HasProfile=false) so the list always covers all 38.
func (s *DistrictProfileStore) ListAll(ctx context.Context) ([]DistrictCard, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT d.id, d.lgd_code, `+slugExpr+` AS slug, d.name, COALESCE(d.name_local,''),
			COALESCE(p.headquarters,''), COALESCE(p.region,''),
			COALESCE(p.population,0), COALESCE(p.population_year,0),
			COALESCE(p.area_sq_km,0)::float8, COALESCE(p.literacy_rate,0)::float8, COALESCE(p.density,0),
			COALESCE(p.known_for,'{}'), COALESCE(p.leading_sectors,'{}'),
			COALESCE(p.top_revenue_department,''), COALESCE(p.top_revenue_department_slug,''),
			(p.district_id IS NOT NULL) AS has_profile,
			(SELECT COUNT(*) FROM revenue_divisions rd WHERE rd.district_id = d.id),
			(SELECT COUNT(*) FROM taluks t WHERE t.district_id = d.id),
			(SELECT COUNT(*) FROM villages v WHERE v.district_id = d.id)
		FROM districts d
		LEFT JOIN district_profiles p ON p.district_id = d.id
		ORDER BY d.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []DistrictCard{}
	for rows.Next() {
		var c DistrictCard
		var leadingSectors []string
		if err := rows.Scan(&c.ID, &c.LGDCode, &c.Slug, &c.Name, &c.NameLocal,
			&c.Headquarters, &c.Region, &c.Population, &c.PopulationYear,
			&c.AreaSqKm, &c.LiteracyRate, &c.Density,
			&c.KnownFor, &leadingSectors,
			&c.TopRevenueDepartment, &c.TopRevenueDeptSlug, &c.HasProfile,
			&c.RevenueDivisions, &c.Taluks, &c.Villages); err != nil {
			return nil, err
		}
		if len(leadingSectors) > 0 {
			c.LeadingSector = leadingSectors[0]
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

// AllSlugs returns every district's URL slug — the same derivation the
// /districts/:slug route resolves, for the sitemap.
func (s *DistrictProfileStore) AllSlugs(ctx context.Context) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+slugExpr+` FROM districts d ORDER BY d.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var slug string
		if err := rows.Scan(&slug); err != nil {
			return nil, err
		}
		if slug != "" {
			out = append(out, slug)
		}
	}
	return out, rows.Err()
}

// GetBySlug returns the full profile + landmarks for one district, or
// pgx.ErrNoRows if the slug does not match any district.
func (s *DistrictProfileStore) GetBySlug(ctx context.Context, slug string) (*DistrictProfile, error) {
	var p DistrictProfile
	err := s.pool.QueryRow(ctx, `
		SELECT d.id, `+slugExpr+` AS slug, d.name, COALESCE(d.name_local,''),
			COALESCE(pr.headquarters,''), COALESCE(pr.formed_year,0), COALESCE(pr.region,''),
			COALESCE(pr.area_sq_km,0)::float8, COALESCE(pr.population,0), COALESCE(pr.population_year,0),
			COALESCE(pr.density,0), COALESCE(pr.literacy_rate,0)::float8, COALESCE(pr.sex_ratio,0),
			COALESCE(pr.overview,''), COALESCE(pr.known_for,'{}'), COALESCE(pr.leading_sectors,'{}'),
			COALESCE(pr.key_industries,'{}'), COALESCE(pr.top_revenue_department,''),
			COALESCE(pr.top_revenue_department_slug,''), COALESCE(pr.revenue_note,''), COALESCE(pr.source,''),
			COALESCE(pr.rivers,'{}'), COALESCE(pr.terrain,''), COALESCE(pr.highways,'{}'),
			COALESCE(pr.rail_hubs,'{}'), COALESCE(pr.airports,'{}'), COALESCE(pr.ports,'{}'), COALESCE(pr.geography_note,''),
			(pr.district_id IS NOT NULL) AS has_profile,
			(SELECT COUNT(*) FROM revenue_divisions rd WHERE rd.district_id = d.id),
			(SELECT COUNT(*) FROM taluks t WHERE t.district_id = d.id),
			(SELECT COUNT(*) FROM villages v WHERE v.district_id = d.id)
		FROM districts d
		LEFT JOIN district_profiles pr ON pr.district_id = d.id
		WHERE `+slugExpr+` = $1`, slug).Scan(
		&p.ID, &p.Slug, &p.Name, &p.NameLocal,
		&p.Headquarters, &p.FormedYear, &p.Region,
		&p.AreaSqKm, &p.Population, &p.PopulationYear,
		&p.Density, &p.LiteracyRate, &p.SexRatio,
		&p.Overview, &p.KnownFor, &p.LeadingSectors,
		&p.KeyIndustries, &p.TopRevenueDepartment,
		&p.TopRevenueDeptSlug, &p.RevenueNote, &p.Source,
		&p.Rivers, &p.Terrain, &p.Highways, &p.RailHubs, &p.Airports, &p.Ports, &p.GeographyNote,
		&p.HasProfile, &p.RevenueDivisions, &p.Taluks, &p.Villages)
	if err != nil {
		return nil, err
	}

	lmRows, err := s.pool.Query(ctx, `
		SELECT name, COALESCE(category,''), COALESCE(location,''), COALESCE(description,''), COALESCE(source,'')
		FROM district_landmarks
		WHERE district_id = $1
		ORDER BY sort_order, name`, p.ID)
	if err != nil {
		return nil, err
	}
	defer lmRows.Close()
	p.Landmarks = []Landmark{}
	for lmRows.Next() {
		var lm Landmark
		if err := lmRows.Scan(&lm.Name, &lm.Category, &lm.Location, &lm.Description, &lm.Source); err != nil {
			return nil, err
		}
		p.Landmarks = append(p.Landmarks, lm)
	}
	if err := lmRows.Err(); err != nil {
		return nil, err
	}
	return &p, nil
}

// IsNotFound reports whether err is pgx.ErrNoRows (slug matched no district).
func IsNotFound(err error) bool { return errors.Is(err, pgx.ErrNoRows) }
