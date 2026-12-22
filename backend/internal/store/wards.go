package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/warddata"
)

// WardStore ties warddata (who runs each local body) to the map and to the
// issues people report: which ward or village panchayat a point is in, which
// MLA covers it, and how many reports are open there.
type WardStore struct{ pool *pgxpool.Pool }

func NewWardStore(pool *pgxpool.Pool) *WardStore { return &WardStore{pool: pool} }

func (s *WardStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS village_panchayats (
			lgd_code  INTEGER PRIMARY KEY,
			union_lgd INTEGER NOT NULL,
			geom      geometry(MultiPolygon, 4326) NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_village_panchayats_geom ON village_panchayats USING GIST (geom);
		CREATE INDEX IF NOT EXISTS idx_village_panchayats_union ON village_panchayats (union_lgd);`)
	return err
}

// Reconcile loads the village panchayat outlines once, and gives every town in
// local_bodies its official name, Tamil name and present kind. Three
// corporations were in the table twice (once without an outline); their
// reports and officials move to the row that has one. Safe on every boot.
func (s *WardStore) Reconcile(ctx context.Context) error {
	want := 0
	for _, u := range warddata.Unions() {
		want += len(u.Panchayats)
	}
	var have int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM village_panchayats`).Scan(&have); err != nil {
		return err
	}
	if have != want {
		if err := s.importVillages(ctx); err != nil {
			return fmt.Errorf("import village panchayats: %w", err)
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	batch := &pgx.Batch{}
	for _, b := range warddata.Bodies() {
		name, ta := localBodyLabel(&b)
		if b.LGD > 0 {
			batch.Queue(`UPDATE local_bodies SET name = $2, name_local = $3, kind = $4, updated_at = now()
				WHERE lgd_code = $1 AND kind <> 'ward' AND (name, name_local, kind) IS DISTINCT FROM ($2::text, $3::text, $4::text)`, b.LGD, name, ta, b.Kind)
			continue
		}
		batch.Queue(`INSERT INTO local_bodies (name, name_local, kind, district_id, source, source_ref)
			VALUES ($1, $2, $3, (SELECT id FROM districts WHERE name = $4), 'warddata', $5)
			ON CONFLICT (source, source_ref) DO UPDATE SET name = EXCLUDED.name, name_local = EXCLUDED.name_local, kind = EXCLUDED.kind`,
			name, ta, b.Kind, b.District, b.Slug)
	}
	if err := tx.SendBatch(ctx, batch).Close(); err != nil {
		return err
	}
	const twins = `SELECT a.id AS old, b.id AS keep FROM local_bodies a JOIN local_bodies b
		ON b.lgd_code IS NOT NULL AND b.kind = 'corporation' AND b.name = a.name AND b.id <> a.id
		WHERE a.source = 'seed' AND a.lgd_code IS NULL AND a.geom IS NULL`
	for _, sql := range []string{
		`UPDATE issues i SET local_body_id = t.keep FROM (` + twins + `) t WHERE i.local_body_id = t.old`,
		`UPDATE official_assignments o SET local_body_id = t.keep FROM (` + twins + `) t WHERE o.local_body_id = t.old`,
		`UPDATE local_bodies l SET active = FALSE FROM (` + twins + `) t WHERE l.id = t.old`,
	} {
		if _, err := tx.Exec(ctx, sql); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// localBodyLabel is the name local_bodies shows: a corporation carries the
// word, as its seed does, and other towns are known by their plain name.
func localBodyLabel(b *warddata.Body) (name, ta string) {
	if b.Kind == warddata.Corporation {
		if b.Name == "Greater Chennai" {
			return "Greater Chennai Corporation", "பெருநகர சென்னை மாநகராட்சி"
		}
		return b.Name + " Corporation", b.NameTa + " மாநகராட்சி"
	}
	return b.Name, b.NameTa
}

func (s *WardStore) importVillages(ctx context.Context) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM village_panchayats`); err != nil {
		return err
	}
	batch := &pgx.Batch{}
	flush := func() error {
		err := tx.SendBatch(ctx, batch).Close()
		batch = &pgx.Batch{}
		return err
	}
	if err := warddata.EachVillageShape(func(lgd int, wkt string) error {
		u, ok := warddata.UnionOfVillage(lgd)
		if !ok {
			return fmt.Errorf("village %d has no union", lgd)
		}
		batch.Queue(`INSERT INTO village_panchayats (lgd_code, union_lgd, geom)
			VALUES ($1, $2, ST_Multi(ST_CollectionExtract(ST_MakeValid(ST_GeomFromText($3, 4326)), 3)))`, lgd, u.LGD, wkt)
		if batch.Len() >= 500 {
			return flush()
		}
		return nil
	}); err != nil {
		return err
	}
	if err := flush(); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// WardAssembly is an assembly constituency and its MLA.
type WardAssembly struct {
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	NameLocal string `json:"nameLocal,omitempty"`
	MLA       string `json:"mla,omitempty"`
	Party     string `json:"party,omitempty"`
}

const wardAssemblyCols = `COALESCE(ac.slug,''), ac.name, COALESCE(ac.name_local,''), COALESCE(ac.mla_name,''), COALESCE(ac.mla_party,'')`

func (a *WardAssembly) dest() []any {
	return []any{&a.Slug, &a.Name, &a.NameLocal, &a.MLA, &a.Party}
}

// WardPoint is what the map says about a point: the town and ward, or the
// village panchayat.
type WardPoint struct {
	BodyLGD int
	Ward    string
	Village int
}

// Locate reads the map at a point. A town outline wins over a village
// panchayat: the village layer is older than some towns' present limits.
func (s *WardStore) Locate(ctx context.Context, lat, lng float64) (*WardPoint, error) {
	p := &WardPoint{}
	const at = `ST_SetSRID(ST_MakePoint($1, $2), 4326)`
	err := s.pool.QueryRow(ctx, `
		SELECT COALESCE(b.lgd_code, 0), COALESCE((SELECT w.ward_number FROM local_bodies w
			WHERE w.parent_id = b.id AND w.kind = 'ward' AND w.active AND ST_Covers(w.geom, `+at+`) ORDER BY w.id LIMIT 1), '')
		FROM local_bodies b
		WHERE b.kind <> 'ward' AND b.active AND b.geom IS NOT NULL AND ST_Covers(b.geom, `+at+`)
		ORDER BY b.id LIMIT 1`, lng, lat).Scan(&p.BodyLGD, &p.Ward)
	if errors.Is(err, pgx.ErrNoRows) {
		err = s.pool.QueryRow(ctx, `SELECT lgd_code FROM village_panchayats WHERE ST_Covers(geom, `+at+`) ORDER BY lgd_code LIMIT 1`, lng, lat).Scan(&p.Village)
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	return p, nil
}

// WardFacts is what the database adds to a ward.
type WardFacts struct {
	Zone     string
	Assembly string // slug, "" when the ward has no outline
	Open     int
}

// PlaceFacts is what the database adds to a town or a panchayat union.
type PlaceFacts struct {
	Assemblies []WardAssembly
	Open       int // public reports not yet confirmed fixed
	Wards      map[string]WardFacts
	Lat, Lng   float64
}

const openReport = `i.is_public AND i.fix_status <> 'verified'`

// assembliesOver lists the seats that cover a real part of an area (a sliver
// at the edge is a drawing difference, not a seat).
const assembliesOver = `, seat AS (
		SELECT ac.*, ST_Area(ST_Intersection(ST_MakeValid(ac.geom), area.g)) AS part,
		       LEAST(ST_Area(area.g), ST_Area(ac.geom)) AS whole
		FROM area, assembly_constituencies ac WHERE ac.geom IS NOT NULL AND ac.geom && area.g)
	SELECT ` + wardAssemblyCols + ` FROM seat ac WHERE part > 0.04 * whole ORDER BY part DESC`

// BodyFacts reads the facts of a town or city.
func (s *WardStore) BodyFacts(ctx context.Context, b *warddata.Body) (*PlaceFacts, error) {
	f := &PlaceFacts{Assemblies: []WardAssembly{}}
	if b.LGD == 0 {
		return f, nil
	}
	var id int
	err := s.pool.QueryRow(ctx, `SELECT id, COALESCE(ST_Y(centroid),0), COALESCE(ST_X(centroid),0) FROM local_bodies
		WHERE lgd_code = $1 AND kind <> 'ward' AND active ORDER BY id LIMIT 1`, b.LGD).Scan(&id, &f.Lat, &f.Lng)
	if errors.Is(err, pgx.ErrNoRows) {
		return f, nil
	}
	if err != nil {
		return nil, err
	}
	if f.Assemblies, err = s.assemblies(ctx, `WITH area AS MATERIALIZED (SELECT ST_MakeValid(geom) AS g FROM local_bodies WHERE id = $1)`+assembliesOver, id); err != nil {
		return nil, err
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM issues i WHERE `+openReport+`
		AND (i.local_body_id = $1 OR i.ward_id IN (SELECT id FROM local_bodies WHERE parent_id = $1)
		     OR i.geom IS NOT NULL AND ST_Covers((SELECT geom FROM local_bodies WHERE id = $1), i.geom))`, id).Scan(&f.Open); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT w.ward_number, w.zone_label,
		       COALESCE((SELECT ac.slug FROM assembly_constituencies ac WHERE ST_Covers(ac.geom, ST_PointOnSurface(w.geom)) ORDER BY ac.id LIMIT 1), ''),
		       (SELECT count(*) FROM issues i WHERE i.ward_id = w.id AND `+openReport+`)
		FROM local_bodies w WHERE w.parent_id = $1 AND w.kind = 'ward' AND w.active`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	f.Wards = map[string]WardFacts{}
	for rows.Next() {
		var no string
		var w WardFacts
		if err := rows.Scan(&no, &w.Zone, &w.Assembly, &w.Open); err != nil {
			return nil, err
		}
		f.Wards[no] = w
	}
	return f, rows.Err()
}

// UnionFacts reads the facts of a panchayat union.
func (s *WardStore) UnionFacts(ctx context.Context, u *warddata.PanchayatUnion) (*PlaceFacts, error) {
	f := &PlaceFacts{}
	const area = `WITH area AS MATERIALIZED (SELECT ST_UnaryUnion(ST_Collect(geom)) AS g FROM village_panchayats WHERE union_lgd = $1)`
	var err error
	if f.Assemblies, err = s.assemblies(ctx, area+assembliesOver, u.LGD); err != nil {
		return nil, err
	}
	err = s.pool.QueryRow(ctx, `SELECT count(DISTINCT i.id) FROM village_panchayats v
		JOIN issues i ON i.geom IS NOT NULL AND ST_Covers(v.geom, i.geom)
		WHERE v.union_lgd = $1 AND `+openReport, u.LGD).Scan(&f.Open)
	return f, err
}

func (s *WardStore) assemblies(ctx context.Context, sql string, id int) ([]WardAssembly, error) {
	rows, err := s.pool.Query(ctx, sql, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []WardAssembly{}
	for rows.Next() {
		var a WardAssembly
		if err := rows.Scan(a.dest()...); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
