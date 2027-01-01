package store

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
)

// hiddenPolicePlaces are entries of the map data that are not police stations:
// booths, offices, quarters, camps, and places of other forces. Someone looking
// for help must not be sent there. Checked one by one on 2027-01-01 among the
// places no official list names; approved by the owner.
var hiddenPolicePlaces = []string{
	// Booths
	"osm:node/2221603034",  // Police Assistance Booth Mugalivakam
	"osm:node/5079397364",  // Police Assistance Booth, Chennai
	"osm:node/687175330",   // Police Booth, Chennai
	"osm:node/687177364",   // Police Booth, Chennai
	"osm:node/934859086",   // Police Booth, Chennai
	"osm:node/6854765885",  // Police Booth, Chennai
	"osm:node/5367536437",  // Police Booth, Alandur
	"osm:node/1315141190",  // Police Booth, Sholinganallur
	"osm:node/2210021510",  // Police Booth, Sittalapakkam
	"osm:node/5226071789",  // Police Booth, Soranjeri
	"osm:node/13127975757", // Srinagar colony police booth
	"osm:node/4517325189",  // Help Booth, Salem
	"osm:node/4517325190",  // Police Help Booth, Salem
	// Offices and control rooms
	"osm:way/133585587",    // Commisioner Office, Coimbatore
	"osm:node/370481197",   // Office, Police Commissioner, Chengalpattu
	"osm:node/5079396769",  // District Commissioner Office, Tiruchirappalli
	"osm:node/803272013",   // District Police Office, Coimbatore North
	"osm:node/5079397456",  // District Police Office, Tiruchirappalli
	"osm:node/11282919361", // Maavatta Kaaval Aluvalagam - Tiruppur
	"osm:node/4445174109",  // Superintendent of Police, Kancheepuram
	"osm:node/4445321696",  // Sup, Sevilimedu
	"osm:node/4445321697",  // Anna Nagar Police Superintendent Station, Kancheepuram
	"osm:way/1184563416",   // Office Of Assistant Superintendent Of Police, Chengalpattu
	"osm:way/1107911282",   // Office of the Deputy Commissioner of Police, Pudupet
	"osm:way/1095915254",   // Office of the DGP, Civil Supplies CID, Chennai
	"osm:way/1131693908",   // Tamil Nadu Police Computer Communication Centre
	"osm:way/1131693910",   // Tamil Nadu State Crime Records Bureau
	"osm:node/12169790434", // Control Room, Chennai
	"osm:node/4446378287",  // Police Control Room Police Station, Salem
	// Armed reserves, battalions, training, quarters
	"osm:way/1120328241",   // Armed Reserve Police, Salem
	"osm:way/151586128",    // Nilgiri armed reserve
	"osm:node/12006228469", // Thiruvarur Armed Reserve
	"osm:way/130035512",    // Police training camp 4th battalion, Coimbatore
	"osm:way/1468160426",   // TN Police Battallion, Coimbatore
	"osm:node/5234779869",  // Tamil nadu special police battalion, Tiruchirappalli
	"osm:node/4592158996",  // TSP Police Camp, Tiruchirappalli
	"osm:way/1231867886",   // Police Recruit School Thiruvallur
	"osm:way/306980743",    // Police Quarters, Sankari
	// Not the state police
	"osm:node/4857137121", // CISF barracks
	"osm:node/7060026186", // Indian Army DB AREA
	"osm:node/7060019586", // Coast Guard Store Depot
	"osm:node/320968578",  // Chennai Central RPF
	"osm:node/8616517717", // Railway Protection Force, Sivaganga
}

// HidePolicePlaces moves the places above out of police_stations, each row kept
// whole, so no list, map, search or nearest-station answer names them. A place
// a report or officer points to stays. Taking a key off the list brings its row
// back, under its old id. Idempotent.
func (s *PoliceStore) HidePolicePlaces(ctx context.Context) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	hidden, err := tx.Exec(ctx, `
		WITH gone AS (
			DELETE FROM police_stations ps WHERE source_key = ANY($1)
				AND NOT EXISTS (SELECT 1 FROM issues i WHERE i.police_station_id = ps.id)
				AND NOT EXISTS (SELECT 1 FROM police_officers o WHERE o.police_station_id = ps.id)
				AND NOT EXISTS (SELECT 1 FROM police_assignments a WHERE a.station_id = ps.id)
				AND NOT EXISTS (SELECT 1 FROM police_station_merges m WHERE m.station_id = ps.id)
			RETURNING ps.id, ps.source_key, to_jsonb(ps) - 'geom' AS row)
		INSERT INTO police_places_hidden (old_id, source_key, old_row) SELECT id, source_key, row FROM gone`, hiddenPolicePlaces)
	if err != nil {
		return fmt.Errorf("hide police places: %w", err)
	}
	back, err := restorePolicePlaces(ctx, tx)
	if err != nil {
		return fmt.Errorf("bring back police places: %w", err)
	}
	if n := hidden.RowsAffected(); n+back > 0 {
		slog.Info("police places that are not stations", "hidden", n, "brought back", back)
	}
	return tx.Commit(ctx)
}

func restorePolicePlaces(ctx context.Context, tx pgx.Tx) (int64, error) {
	if _, err := tx.Exec(ctx, `
		INSERT INTO police_stations SELECT r.* FROM police_places_hidden h,
			LATERAL jsonb_populate_record(NULL::police_stations, h.old_row) r
		WHERE NOT (h.source_key = ANY($1)) ON CONFLICT DO NOTHING`, hiddenPolicePlaces); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE police_stations ps SET geom = ST_SetSRID(ST_MakePoint(longitude, latitude), 4326)
		FROM police_places_hidden h WHERE h.source_key = ps.source_key AND ps.geom IS NULL AND ps.latitude IS NOT NULL`); err != nil {
		return 0, err
	}
	tag, err := tx.Exec(ctx, `DELETE FROM police_places_hidden WHERE NOT (source_key = ANY($1))`, hiddenPolicePlaces)
	return tag.RowsAffected(), err
}
