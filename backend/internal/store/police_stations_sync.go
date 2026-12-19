package store

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"nammatn/backend/internal/policedata"
)

// overpassEndpoint is the public OpenStreetMap Overpass API. amenity=police within
// the Tamil Nadu admin boundary supplements the reviewed official TNGIS station
// layer. Official coordinates take precedence for reconciled records. ODbL-licensed.
const overpassEndpoint = "https://overpass-api.de/api/interpreter"

const overpassQuery = `[out:json][timeout:120];area["name:en"="Tamil Nadu"]["admin_level"="4"]->.tn;(node["amenity"="police"](area.tn);way["amenity"="police"](area.tn);relation["amenity"="police"](area.tn););out tags center;`

type overpassResponse struct {
	Elements []struct {
		Type   string  `json:"type"`
		ID     int64   `json:"id"`
		Lat    float64 `json:"lat"`
		Lon    float64 `json:"lon"`
		Center *struct {
			Lat float64 `json:"lat"`
			Lon float64 `json:"lon"`
		} `json:"center"`
		Tags map[string]string `json:"tags"`
	} `json:"elements"`
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func osmAddress(tags map[string]string) string {
	parts := []string{}
	for _, k := range []string{"addr:housenumber", "addr:street", "addr:suburb", "addr:city", "addr:district", "addr:postcode"} {
		if v := strings.TrimSpace(tags[k]); v != "" {
			parts = append(parts, v)
		}
	}
	if len(parts) > 0 {
		return strings.Join(parts, ", ")
	}
	return strings.TrimSpace(tags["addr:full"])
}

// isNonPoliceCheckpost filters out features tagged amenity=police that are actually
// RTO / commercial-tax / forest / customs check posts, unless the name still reads
// as a police station.
func isNonPoliceCheckpost(name string) bool {
	ln := strings.ToLower(name)
	for _, kw := range []string{"rto", "tax check", "commercial tax", "forest", "customs", "excise", "fire station", "toll"} {
		if strings.Contains(ln, kw) {
			return !strings.Contains(ln, "police") && !strings.Contains(ln, " ps")
		}
	}
	return false
}

// fetchOSMStations queries Overpass live for TN police stations.
func fetchOSMStations(ctx context.Context) ([]PoliceStationInput, error) {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()

	form := url.Values{}
	form.Set("data", overpassQuery)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, overpassEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	// Overpass rejects requests without a descriptive User-Agent (HTTP 406).
	req.Header.Set("User-Agent", "NammaTN-civic/1.0 (police station enrichment; +https://nammatn.in)")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("overpass status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, err
	}
	var or overpassResponse
	if err := json.Unmarshal(body, &or); err != nil {
		return nil, err
	}

	out := make([]PoliceStationInput, 0, len(or.Elements))
	for _, e := range or.Elements {
		lat, lon := e.Lat, e.Lon
		if e.Type != "node" && e.Center != nil {
			lat, lon = e.Center.Lat, e.Center.Lon
		}
		if lat == 0 || lon == 0 {
			continue
		}
		name := firstNonEmpty(e.Tags["name"], e.Tags["name:en"], e.Tags["official_name"])
		if name == "" || isNonPoliceCheckpost(name) {
			continue
		}
		out = append(out, PoliceStationInput{
			SourceKey:   fmt.Sprintf("osm:%s/%d", e.Type, e.ID),
			Name:        name,
			NameLocal:   strings.TrimSpace(e.Tags["name:ta"]),
			StationType: policedata.ClassifyStationType(name),
			Address:     osmAddress(e.Tags),
			Latitude:    lat,
			Longitude:   lon,
			Source:      "osm",
		})
	}
	return out, nil
}

// embeddedStationInputs maps the bundled OSM snapshot to upsert inputs.
func embeddedStationInputs() []PoliceStationInput {
	seeds := policedata.SeedStations()
	inputs := make([]PoliceStationInput, 0, len(seeds))
	for _, sd := range seeds {
		inputs = append(inputs, PoliceStationInput{
			SourceKey:   sd.SourceKey(),
			Name:        sd.Name,
			NameLocal:   sd.NameTa,
			StationType: policedata.ClassifyStationType(sd.Name),
			Address:     sd.Address,
			Latitude:    sd.Lat,
			Longitude:   sd.Lon,
			Source:      "osm",
		})
	}
	return inputs
}

// StationSyncResult summarises a station directory refresh.
type StationSyncResult struct {
	Source           string `json:"source"` // "osm-live" | "embedded"
	Fetched          int    `json:"fetched"`
	Upserted         int    `json:"upserted"`
	Resolved         int    `json:"resolved"`         // spatial-join rows updated (pass 1)
	FallbackResolved int    `json:"fallbackResolved"` // centroid-distance rows resolved (pass 2)
	Unresolved       int    `json:"unresolved"`       // stations still missing district after both passes
}

// SyncStations refreshes the station directory: it tries the live Overpass API and
// falls back to the bundled snapshot if the network is unavailable or returns too
// little, then re-resolves district/taluk/unit from current boundaries.
func (s *PoliceStore) SyncStations(ctx context.Context) (StationSyncResult, error) {
	var res StationSyncResult
	inputs, err := fetchOSMStations(ctx)
	if err == nil && len(inputs) > 50 {
		res.Source = "osm-live"
	} else {
		res.Source = "embedded"
		inputs = embeddedStationInputs()
	}
	res.Fetched = len(inputs)

	n, err := s.UpsertStations(ctx, inputs)
	if err != nil {
		return res, err
	}
	res.Upserted = n

	jr, err := s.ResolveStationJurisdiction(ctx)
	if err != nil {
		return res, err
	}
	res.Resolved = jr.Updated
	res.FallbackResolved = jr.FallbackResolved
	res.Unresolved = jr.Unresolved
	return res, nil
}
