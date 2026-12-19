// Package tngis is a minimal client for the public Tamil Nadu GIS (TNGIS)
// GeoServer WFS at https://tngis.tn.gov.in/tngismaps, used to ingest authoritative
// boundaries (district/taluk/village) and office locations into our database.
//
// Layers are joined to our data by LGD code. See reference: the WFS GetFeature
// endpoint returns GeoJSON (geometry + attributes) and supports CQL_FILTER paging.
package tngis

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const baseURL = "https://tngis.tn.gov.in/tngismaps/wfs"

// Feature is one WFS feature: raw GeoJSON geometry plus a flat property bag.
type Feature struct {
	Geometry json.RawMessage `json:"geometry"`
	Props    map[string]any  `json:"properties"`
}

type featureCollection struct {
	Features []Feature `json:"features"`
}

// Str returns a property as a trimmed string ("" for missing/null/"None").
func (f Feature) Str(key string) string {
	v, ok := f.Props[key]
	if !ok || v == nil {
		return ""
	}
	s := fmt.Sprintf("%v", v)
	if s == "None" || s == "<nil>" {
		return ""
	}
	return s
}

// Float returns a property as a float64 (0 if missing/unparseable).
func (f Feature) Float(key string) float64 {
	switch v := f.Props[key].(type) {
	case float64:
		return v
	case string:
		n, _ := strconv.ParseFloat(v, 64)
		return n
	default:
		return 0
	}
}

// Int returns a property as an int (0 if missing/unparseable).
func (f Feature) Int(key string) int {
	switch v := f.Props[key].(type) {
	case float64:
		return int(v)
	case string:
		n, _ := strconv.Atoi(v)
		return n
	default:
		return 0
	}
}

// Client fetches GeoJSON features from the TNGIS WFS.
type Client struct {
	http *http.Client
}

func NewClient() *Client {
	return &Client{http: &http.Client{Timeout: 90 * time.Second}}
}

// GetFeatures fetches features of a layer as GeoJSON. cqlFilter may be empty.
// count <= 0 means no explicit limit (server default/cap applies).
func (c *Client) GetFeatures(ctx context.Context, typeName, cqlFilter string, count, startIndex int) ([]Feature, error) {
	return c.getFeatures(ctx, typeName, cqlFilter, "", count, startIndex)
}

// GetFeaturesSorted is GetFeatures with an explicit sortBy property. WFS paging
// (startIndex) is only deterministic with a stable sort, so page-walking callers
// must use this variant.
func (c *Client) GetFeaturesSorted(ctx context.Context, typeName, cqlFilter, sortBy string, count, startIndex int) ([]Feature, error) {
	return c.getFeatures(ctx, typeName, cqlFilter, sortBy, count, startIndex)
}

func (c *Client) getFeatures(ctx context.Context, typeName, cqlFilter, sortBy string, count, startIndex int) ([]Feature, error) {
	q := url.Values{}
	q.Set("service", "WFS")
	q.Set("version", "2.0.0")
	q.Set("request", "GetFeature")
	q.Set("typeNames", typeName)
	q.Set("outputFormat", "application/json")
	q.Set("srsName", "EPSG:4326")
	if cqlFilter != "" {
		q.Set("CQL_FILTER", cqlFilter)
	}
	if sortBy != "" {
		q.Set("sortBy", sortBy)
	}
	if count > 0 {
		q.Set("count", strconv.Itoa(count))
	}
	if startIndex > 0 {
		q.Set("startIndex", strconv.Itoa(startIndex))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; NammaTN/1.0)")
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tngis %s: status %d", typeName, resp.StatusCode)
	}
	// A WFS exception comes back as XML, not JSON — surface it clearly.
	if len(body) > 0 && body[0] == '<' {
		return nil, fmt.Errorf("tngis %s: service exception (non-JSON response)", typeName)
	}
	var fc featureCollection
	if err := json.Unmarshal(body, &fc); err != nil {
		return nil, fmt.Errorf("tngis %s: decode: %w", typeName, err)
	}
	return fc.Features, nil
}
