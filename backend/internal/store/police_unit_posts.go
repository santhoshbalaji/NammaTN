package store

import (
	"context"
	"time"

	"nammatn/backend/internal/policedata"
)

// police_unit_posts holds every post an office's public Contact Us block
// lists, vacant ones included, with the sub-division each station is listed
// under. police_officers answers "who serves here"; this is the structure
// they serve in, so a post stays visible when nobody holds it.

// UnitHierarchy is an office's chain of posts with its source.
type UnitHierarchy struct {
	policedata.UnitHierarchy
	UnitID int       `json:"unitId"`
	AsOf   time.Time `json:"asOf"`
}

// StationSubDivision is the sub-division a station is listed under and the
// officers in charge of it.
type StationSubDivision struct {
	Name     string                     `json:"name"`
	Special  bool                       `json:"special,omitempty"`
	Officers []policedata.HierarchyPost `json:"officers"`
	// Station is the station's own row: its officer in charge, or vacant.
	Station policedata.HierarchyStation `json:"station"`
	UnitID  int                         `json:"unitId"`
	AsOf    time.Time                   `json:"asOf"`
}

// ReplaceUnitPosts stores a block's posts. A block read without a single post
// is a format change, not an office without posts: the last good list stays.
func (s *PoliceStore) ReplaceUnitPosts(ctx context.Context, unitID int, posts []policedata.UnitPost) error {
	if len(posts) == 0 {
		return nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `DELETE FROM police_unit_posts WHERE unit_id = $1`, unitID); err != nil {
		return err
	}
	for i, p := range posts {
		if _, err := tx.Exec(ctx, `
			INSERT INTO police_unit_posts (unit_id, sort, post, place, sub_division, holder, is_station, vacant)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			unitID, i, p.Post, p.Place, p.SubDivision, p.Holder, p.Station, p.Vacant); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// unitPosts loads an office's posts in page order.
func (s *PoliceStore) unitPosts(ctx context.Context, unitID int) (unit string, asOf time.Time, posts []policedata.UnitPost, err error) {
	rows, err := s.pool.Query(ctx, `
		SELECT u.name, p.updated_at, p.post, p.place, p.sub_division, p.holder, p.is_station, p.vacant
		FROM police_unit_posts p JOIN police_units u ON u.id = p.unit_id
		WHERE p.unit_id = $1 ORDER BY p.sort`, unitID)
	if err != nil {
		return "", time.Time{}, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p policedata.UnitPost
		if err := rows.Scan(&unit, &asOf, &p.Post, &p.Place, &p.SubDivision, &p.Holder, &p.Station, &p.Vacant); err != nil {
			return "", time.Time{}, nil, err
		}
		posts = append(posts, p)
	}
	return unit, asOf, posts, rows.Err()
}

// territorialHierarchies returns office id → chain of posts for every district,
// city and railway district office.
func (s *PoliceStore) territorialHierarchies(ctx context.Context) (map[int]policedata.UnitHierarchy, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT u.id, u.name, p.post, p.place, p.sub_division, p.holder, p.is_station, p.vacant
		FROM police_unit_posts p JOIN police_units u ON u.id = p.unit_id
		JOIN police_org_units o ON o.id = u.org_unit_id
		WHERE o.kind IN ('district','commissionerate','railway_district') ORDER BY u.id, p.sort`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	names, posts := map[int]string{}, map[int][]policedata.UnitPost{}
	for rows.Next() {
		var id int
		var name string
		var p policedata.UnitPost
		if err := rows.Scan(&id, &name, &p.Post, &p.Place, &p.SubDivision, &p.Holder, &p.Station, &p.Vacant); err != nil {
			return nil, err
		}
		names[id] = name
		posts[id] = append(posts[id], p)
	}
	out := make(map[int]policedata.UnitHierarchy, len(posts))
	for id, ps := range posts {
		out[id] = policedata.BuildUnitHierarchy(names[id], ps)
	}
	return out, rows.Err()
}

// unitHierarchy returns an office's chain of posts, nil when its block lists
// none. Stations on NammaTN are linked by name within the same police district
// or commissionerate.
func (s *PoliceStore) unitHierarchy(ctx context.Context, unitID int) (*UnitHierarchy, error) {
	unit, asOf, posts, err := s.unitPosts(ctx, unitID)
	if err != nil || len(posts) == 0 {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT ps.id, ps.name FROM police_stations ps
		JOIN police_units u ON u.org_unit_id = ps.org_unit_id
		WHERE u.id = $1 ORDER BY (ps.geom IS NULL), ps.id`, unitID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := newPostStationMatcher(posts)
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		// A station recorded twice links to its first record, a mapped one first.
		if i, ok := m.match(name); ok && posts[i].StationID == nil {
			posts[i].StationID = &id
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &UnitHierarchy{UnitHierarchy: policedata.BuildUnitHierarchy(unit, posts), UnitID: unitID, AsOf: asOf}, nil
}

// stationSubDivision finds the sub-division a station on record is listed
// under, nil when its name matches no single station of its office's block.
func (s *PoliceStore) stationSubDivision(ctx context.Context, stationID int, name string) (*StationSubDivision, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT p.unit_id FROM police_stations ps
		JOIN police_units u ON u.org_unit_id = ps.org_unit_id AND u.duplicate_of IS NULL
		JOIN police_unit_posts p ON p.unit_id = u.id AND p.is_station
		WHERE ps.id = $1`, stationID)
	if err != nil {
		return nil, err
	}
	var units []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		units = append(units, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil || len(units) != 1 {
		return nil, err
	}
	unit, asOf, posts, err := s.unitPosts(ctx, units[0])
	if err != nil {
		return nil, err
	}
	i, ok := newPostStationMatcher(posts).match(name)
	if !ok {
		return nil, nil
	}
	posts[i].StationID = &stationID
	for _, d := range policedata.BuildUnitHierarchy(unit, posts).Divisions {
		for _, st := range d.Stations {
			if st.StationID != nil {
				return &StationSubDivision{Name: d.Name, Special: d.Special, Officers: d.Officers, Station: st, UnitID: units[0], AsOf: asOf}, nil
			}
		}
	}
	return nil, nil
}

// postStationMatcher finds the one station row a station name belongs to: by
// exact key, else by the spelling-folded key. A key two rows share matches
// neither.
type postStationMatcher struct{ exact, loose map[string]int }

func newPostStationMatcher(posts []policedata.UnitPost) postStationMatcher {
	m := postStationMatcher{map[string]int{}, map[string]int{}}
	add := func(idx map[string]int, k string, i int) {
		if k == "" {
			return
		}
		if _, dup := idx[k]; dup {
			i = -1
		}
		idx[k] = i
	}
	for i, p := range posts {
		if p.Station {
			k, l := policedata.PostStationKeys(p.Place)
			add(m.exact, k, i)
			add(m.loose, l, i)
		}
	}
	return m
}

func (m postStationMatcher) match(name string) (int, bool) {
	k, l := policedata.PostStationKeys(name)
	if i, ok := m.exact[k]; ok {
		return i, i >= 0
	}
	i, ok := m.loose[l]
	return i, ok && i >= 0
}
