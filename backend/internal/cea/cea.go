// Package cea ingests the Central Electricity Authority (CEA) station-wise
// power-station list for Tamil Nadu into the generation register.
//
// CEA publishes station data only as Excel/PDF (National Power Portal,
// npp.gov.in / cea.nic.in) with no clean CSV/JSON API, and reports wind & solar
// as state aggregates rather than per-project. So this importer reads a CSV in
// the CEA station schema: a committed dataset ships embedded (a resync-proof
// nameplate list, the same "committed seed at boot" pattern as hrmdata), and an
// operator can point CEA_STATIONS_URL at a live CSV export (an OGD download or a
// converted CEA sheet) to refresh in place. Rows carry source 'cea' and, on
// import, supersede the curated seed so the register has a single authority.
package cea

import (
	"context"
	_ "embed"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"nammatn/backend/internal/store"
)

//go:embed tn_power_stations.csv
var embeddedCSV string

// EnvURL is the environment variable an operator sets to a live CEA/OGD CSV
// export; when unset the embedded dataset is used.
const EnvURL = "CEA_STATIONS_URL"

// fuelMap normalises CEA fuel/type labels to our fuel_type enum. Keys are
// lower-cased; unknown values fall through to the raw (lower-cased) token.
var fuelMap = map[string]string{
	"coal": "thermal", "thermal": "thermal", "thermal (coal)": "thermal",
	"lignite": "lignite",
	"gas":     "gas", "naphtha": "gas", "diesel": "gas", "liquid": "gas",
	"nuclear": "nuclear",
	"hydro":   "hydro", "hydel": "hydro", "hydro (pumped storage)": "hydro", "pumped storage": "hydro",
	"wind":  "wind",
	"solar": "solar", "solar pv": "solar",
	"biomass": "biomass", "bagasse": "biomass", "cogeneration": "biomass",
	"co-generation": "biomass", "bagasse cogeneration": "biomass",
	"waste to energy": "biomass", "waste-to-energy": "biomass", "msw": "biomass",
}

// normaliseFuel maps a CEA fuel label onto our enum.
func normaliseFuel(raw string) string {
	f := strings.ToLower(strings.TrimSpace(raw))
	if mapped, ok := fuelMap[f]; ok {
		return mapped
	}
	return f
}

// slug builds a stable source_ref suffix from a station name.
func slug(name string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			prevDash = false
		default:
			if !prevDash && b.Len() > 0 {
				b.WriteRune('-')
				prevDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

// tnBounds keeps a parsed row inside Tamil Nadu's rough bounding box, so a
// full-India CEA export can be pointed at CEA_STATIONS_URL and self-filter.
func inTamilNadu(lat, lon float64) bool {
	return lat >= 8.0 && lat <= 13.6 && lon >= 76.2 && lon <= 80.4
}

// LoadStations returns the CEA station list as generation inputs (source 'cea').
// When url is non-empty it is fetched (CSV); otherwise the embedded dataset is
// parsed. Rows outside Tamil Nadu, or missing a name/fuel/coordinates, are
// skipped so a national export can be used unchanged.
func LoadStations(ctx context.Context, url string) ([]store.GenerationInput, error) {
	raw := embeddedCSV
	source := "embedded dataset"
	if strings.TrimSpace(url) != "" {
		fetched, err := fetchCSV(ctx, url)
		if err != nil {
			return nil, fmt.Errorf("fetch CEA CSV: %w", err)
		}
		raw = fetched
		source = url
	}

	r := csv.NewReader(strings.NewReader(raw))
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("parse CEA CSV (%s): %w", source, err)
	}
	if len(records) < 2 {
		return nil, fmt.Errorf("CEA CSV (%s) has no data rows", source)
	}

	cols := headerIndex(records[0])
	need := []string{"name", "fuel", "installed_mw", "latitude", "longitude"}
	for _, c := range need {
		if _, ok := cols[c]; !ok {
			return nil, fmt.Errorf("CEA CSV (%s) missing column %q", source, c)
		}
	}

	out := make([]store.GenerationInput, 0, len(records)-1)
	for _, rec := range records[1:] {
		get := func(key string) string {
			if i, ok := cols[key]; ok && i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		name := get("name")
		fuel := normaliseFuel(get("fuel"))
		lat, latErr := strconv.ParseFloat(get("latitude"), 64)
		lon, lonErr := strconv.ParseFloat(get("longitude"), 64)
		if name == "" || fuel == "" || latErr != nil || lonErr != nil || !inTamilNadu(lat, lon) {
			continue
		}
		in := store.GenerationInput{
			Source:    "cea",
			SourceRef: "cea:" + slug(name),
			Name:      name,
			FuelType:  fuel,
			Utility:   get("utility"),
			Latitude:  lat,
			Longitude: lon,
		}
		if mw, err := strconv.ParseFloat(get("installed_mw"), 64); err == nil && mw > 0 {
			in.InstalledMW = &mw
		}
		if yr, err := strconv.Atoi(get("commissioned_year")); err == nil && yr >= 1900 && yr <= 2100 {
			in.CommissionedYear = &yr
		}
		out = append(out, in)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("CEA CSV (%s) yielded no Tamil Nadu stations", source)
	}
	return out, nil
}

// headerIndex maps normalised header names to their column position, tolerating
// common CEA header variants (e.g. "Installed Capacity (MW)" → installed_mw).
func headerIndex(header []string) map[string]int {
	alias := map[string]string{
		"station": "name", "station name": "name", "power station": "name", "name": "name",
		"fuel": "fuel", "type": "fuel", "fuel type": "fuel", "mode": "fuel",
		"utility": "utility", "sector": "utility", "developer": "utility", "operator": "utility",
		"installed_mw": "installed_mw", "installed mw": "installed_mw",
		"capacity": "installed_mw", "capacity (mw)": "installed_mw",
		"installed capacity": "installed_mw", "installed capacity (mw)": "installed_mw",
		"commissioned_year": "commissioned_year", "commissioned year": "commissioned_year",
		"year": "commissioned_year", "commissioned": "commissioned_year",
		"latitude": "latitude", "lat": "latitude",
		"longitude": "longitude", "lon": "longitude", "long": "longitude",
	}
	out := map[string]int{}
	for i, h := range header {
		key := strings.ToLower(strings.TrimSpace(h))
		if canon, ok := alias[key]; ok {
			if _, seen := out[canon]; !seen {
				out[canon] = i
			}
		}
	}
	return out
}

// fetchCSV downloads a CSV export with a bounded timeout.
func fetchCSV(ctx context.Context, url string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return "", err
	}
	return string(body), nil
}
