package policedata

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

// police_stations_osm.json is a cleaned snapshot of OpenStreetMap `amenity=police`
// features within Tamil Nadu (fetched via the Overpass API, ODbL-licensed). It is
// the only openly-available source that pairs a station name with coordinates —
// no official TN dataset gives names + GPS together (the police.tn.gov.in DigiGov
// API is a personnel directory with no coordinates, and there is no locality→station
// dataset or boundary GIS for TN). Coverage is partial (~360 of ~1,500 stations);
// it is a backbone to enrich, not a complete register.
//
//go:embed police_stations_osm.json
var stationsJSON []byte

// SeedStation is one OSM police feature: a named point (contact details are not
// stored — station officers' numbers come live from the TN Police directory).
type SeedStation struct {
	OsmType  string  `json:"osmType"`
	OsmID    int64   `json:"osmId"`
	Lat      float64 `json:"lat"`
	Lon      float64 `json:"lon"`
	Name     string  `json:"name"`
	NameTa   string  `json:"nameTa"`
	Address  string  `json:"address"`
	Operator string  `json:"operator"`
}

// SourceKey is the stable upsert key for an OSM-sourced station, e.g. "osm:node/42".
func (s SeedStation) SourceKey() string {
	return fmt.Sprintf("osm:%s/%d", s.OsmType, s.OsmID)
}

var (
	stationsOnce sync.Once
	stationsMem  []SeedStation
)

// SeedStations returns the embedded OSM station snapshot, parsed once.
func SeedStations() []SeedStation {
	stationsOnce.Do(func() {
		if err := json.Unmarshal(stationsJSON, &stationsMem); err != nil {
			// The file is committed and validated in CI; a parse failure here means
			// the snapshot was corrupted. Fail soft with an empty set rather than
			// panicking at boot.
			stationsMem = nil
		}
	})
	return stationsMem
}

// Station type taxonomy. Kept as plain strings (not an enum) so the DB and the
// frontend can carry unknown future values without a migration.
const (
	StationLawOrder = "law_and_order"
	StationAllWomen = "all_women"
	StationTraffic  = "traffic"
	StationCyber    = "cyber"
	StationRailway  = "railway"
	StationCoastal  = "coastal"
	StationArmed    = "armed"
	StationOutpost  = "outpost"
)

// ClassifyStationType infers a station's function from its name. Most stations are
// ordinary law-and-order stations; the specialised types (All-Women, traffic,
// cyber, railway, coastal, armed reserve, outposts) drive both display badges and
// category-aware routing (e.g. a women-safety report prefers an All-Women station).
func ClassifyStationType(name string) string {
	n := " " + strings.ToLower(name) + " "
	switch {
	case strings.Contains(n, "all women") || strings.Contains(n, "all-women") ||
		strings.Contains(n, "awps") || strings.Contains(n, "women police") ||
		strings.Contains(n, "mahila"):
		return StationAllWomen
	case strings.Contains(n, "traffic"):
		return StationTraffic
	case strings.Contains(n, "cyber"):
		return StationCyber
	case strings.Contains(n, "railway") || strings.Contains(n, " rpf ") ||
		strings.Contains(n, " grp ") || strings.Contains(n, "railway protection"):
		return StationRailway
	case strings.Contains(n, "coastal") || strings.Contains(n, "marine") ||
		strings.Contains(n, "sea shore"):
		return StationCoastal
	case strings.Contains(n, "armed reserve") || strings.Contains(n, "battalion") ||
		strings.Contains(n, " tsp ") || strings.Contains(n, "commando"):
		return StationArmed
	case strings.Contains(n, "outpost") || strings.Contains(n, "out post") ||
		strings.Contains(n, "check post") || strings.Contains(n, "chowki") ||
		strings.Contains(n, "picket"):
		return StationOutpost
	default:
		return StationLawOrder
	}
}

// StationTypeForCategory maps an issue category to the station type best suited to
// handle it, or "" when any (nearest) station is appropriate. Used to bias the
// nearest-station routing — e.g. women-safety → All-Women Police Station.
func StationTypeForCategory(categorySlug string) string {
	switch categorySlug {
	case "women-safety":
		return StationAllWomen
	default:
		return ""
	}
}
