package store

import (
	"bytes"
	"compress/gzip"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"nammatn/backend/internal/policedata"
)

//go:embed data/spatial-2026-10-13.json.gz
var reviewedSpatialJSON []byte

type referenceSpatialSnapshot struct {
	CheckedOn string
	Sources   []referenceSource
	Stations  []struct {
		SourceKey, Name     string
		Latitude, Longitude float64
	}
	Substations []SubstationInput
	Reservoirs  []WaterAssetInput
	Divisions   []RoadAssetInput
	Hospitals   []ImportedHospital
}

func loadReferenceSpatialSnapshot() (referenceSpatialSnapshot, error) {
	var s referenceSpatialSnapshot
	z, err := gzip.NewReader(bytes.NewReader(reviewedSpatialJSON))
	if err != nil {
		return s, err
	}
	defer z.Close()
	if err = json.NewDecoder(z).Decode(&s); err != nil {
		return s, err
	}
	if s.CheckedOn != spatialSnapshotCheckedOn || len(s.Stations) != 1315 || len(s.Substations) != 1872 || len(s.Reservoirs) != 90 || len(s.Divisions) != 45 || len(s.Hospitals) != 2621 {
		return s, fmt.Errorf("incomplete reviewed spatial snapshot")
	}
	return s, nil
}

// Uses the same transaction and stable source keys as the reference refresh.
// No absent-record deletion: only the selected reference layers were reviewed;
// tanks, ports and other independently maintained assets remain untouched.
func applyReviewedSpatialSnapshot(ctx context.Context, tx pgx.Tx, s referenceSpatialSnapshot) error {
	if _, err := upsertReferenceSubstations(ctx, tx, s.Substations); err != nil {
		return err
	}
	if _, err := upsertReferenceWater(ctx, tx, s.Reservoirs); err != nil {
		return err
	}
	if _, err := upsertReferenceRoads(ctx, tx, s.Divisions); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS police_station_source_links (
 source_key TEXT PRIMARY KEY, station_id INTEGER NOT NULL REFERENCES police_stations(id) ON DELETE CASCADE)`); err != nil {
		return err
	}
	for _, station := range s.Stations {
		var id int
		err := tx.QueryRow(ctx, `SELECT station_id FROM police_station_source_links WHERE source_key=$1`, station.SourceKey).Scan(&id)
		if err != nil && err != pgx.ErrNoRows {
			return err
		}
		if id == 0 {
			// Reuse a unique nearby OSM identity only when its normalized name
			// also matches. Keep its ID and source key so existing citizen links
			// and future OSM imports cannot create a second copy of that record.
			rows, err := tx.Query(ctx, `SELECT id,name FROM police_stations p WHERE source='osm'
 AND ST_DWithin(geom::geography,ST_SetSRID(ST_MakePoint($1,$2),4326)::geography,150)
 AND NOT EXISTS(SELECT 1 FROM police_station_source_links l WHERE l.station_id=p.id)`, station.Longitude, station.Latitude)
			if err != nil {
				return err
			}
			matches := []int{}
			for rows.Next() {
				var candidate int
				var name string
				if err = rows.Scan(&candidate, &name); err != nil {
					rows.Close()
					return err
				}
				if normStationName(name) == normStationName(station.Name) {
					matches = append(matches, candidate)
				}
			}
			err = rows.Err()
			rows.Close()
			if err != nil {
				return err
			}
			if len(matches) == 1 {
				id = matches[0]
			}
		}
		if id == 0 {
			err = tx.QueryRow(ctx, `INSERT INTO police_stations(source_key,name,station_type,latitude,longitude,geom,source)
 VALUES($1,$2,$3,$4,$5,ST_SetSRID(ST_MakePoint($5,$4),4326),'tngis')
 ON CONFLICT(source_key) DO UPDATE SET name=EXCLUDED.name,latitude=EXCLUDED.latitude,longitude=EXCLUDED.longitude,geom=EXCLUDED.geom,source='tngis',updated_at=now() RETURNING id`, station.SourceKey, station.Name, policedata.ClassifyStationType(station.Name), station.Latitude, station.Longitude).Scan(&id)
		} else {
			_, err = tx.Exec(ctx, `UPDATE police_stations SET name=$1,latitude=$2,longitude=$3,geom=ST_SetSRID(ST_MakePoint($3,$2),4326),source='tngis',updated_at=now() WHERE id=$4`, station.Name, station.Latitude, station.Longitude, id)
		}
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO police_station_source_links(source_key,station_id) VALUES($1,$2) ON CONFLICT(source_key) DO NOTHING`, station.SourceKey, id); err != nil {
			return err
		}
	}
	return applyReviewedHospitals(ctx, tx, s.Hospitals)
}

func referenceHospitalKey(name string) string {
	s := NormalizeName(name)
	for _, word := range []string{"GOVERNMENT", "GOVT", "HOSPITAL", "PRIMARY HEALTH CENTRE", "PRIMARY HEALTH CENTER", "COMMUNITY HEALTH CENTRE", "COMMUNITY HEALTH CENTER", "PHC", "CHC"} {
		s = strings.ReplaceAll(" "+s+" ", " "+word+" ", " ")
		s = strings.Join(strings.Fields(s), " ")
	}
	return s
}

func applyReviewedHospitals(ctx context.Context, tx pgx.Tx, hospitals []ImportedHospital) error {
	if _, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS hospital_source_links (
 source_key TEXT PRIMARY KEY, hospital_id INTEGER NOT NULL REFERENCES hospitals(id) ON DELETE CASCADE)`); err != nil {
		return err
	}
	districts := map[string]int{}
	rows, err := tx.Query(ctx, `SELECT id,name FROM districts`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id int
		var name string
		if err = rows.Scan(&id, &name); err != nil {
			rows.Close()
			return err
		}
		districts[NormalizeName(name)] = id
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, h := range hospitals {
		district := NormalizeName(h.DistrictName)
		if district == "SIVAGANGAI" {
			district = "SIVAGANGA"
		}
		districtID := districts[district]
		if districtID == 0 {
			return fmt.Errorf("health district %s is unmatched", h.DistrictName)
		}
		var id int
		err := tx.QueryRow(ctx, `SELECT hospital_id FROM hospital_source_links WHERE source_key=$1`, h.ExternalRef).Scan(&id)
		if err != nil && err != pgx.ErrNoRows {
			return err
		}
		if id == 0 {
			rows, err := tx.Query(ctx, `SELECT id,name FROM hospitals h WHERE district_id=$1
 AND NOT EXISTS(SELECT 1 FROM hospital_source_links l WHERE l.hospital_id=h.id)
 AND (hospital_type=$2 OR (hospital_type IN ('Taluk','Government Hospital') AND $2='Government Hospital'))`, districtID, h.HospitalType)
			if err != nil {
				return err
			}
			matches := []int{}
			for rows.Next() {
				var candidate int
				var name string
				if err = rows.Scan(&candidate, &name); err != nil {
					rows.Close()
					return err
				}
				if key := referenceHospitalKey(name); key != "" && key == referenceHospitalKey(h.Name) {
					matches = append(matches, candidate)
				}
			}
			err = rows.Err()
			rows.Close()
			if err != nil {
				return err
			}
			if len(matches) == 1 {
				id = matches[0]
			}
		}
		if id == 0 {
			err = tx.QueryRow(ctx, `INSERT INTO hospitals(name,hospital_type,district_id,district_name,latitude,longitude,source,external_ref)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT(external_ref) WHERE external_ref IS NOT NULL DO UPDATE SET name=EXCLUDED.name,hospital_type=EXCLUDED.hospital_type,district_id=EXCLUDED.district_id,district_name=EXCLUDED.district_name,latitude=EXCLUDED.latitude,longitude=EXCLUDED.longitude,source=EXCLUDED.source,updated_at=now() RETURNING id`, h.Name, h.HospitalType, districtID, h.DistrictName, h.Latitude, h.Longitude, h.Source, h.ExternalRef).Scan(&id)
		} else {
			// Preserve manager-owned operational data, existing contacts and IDs.
			_, err = tx.Exec(ctx, `UPDATE hospitals SET name=$1,latitude=$2,longitude=$3,source=$4,updated_at=now() WHERE id=$5`, h.Name, h.Latitude, h.Longitude, h.Source, id)
		}
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO hospital_source_links(source_key,hospital_id) VALUES($1,$2) ON CONFLICT(source_key) DO NOTHING`, h.ExternalRef, id); err != nil {
			return err
		}
	}
	return nil
}
