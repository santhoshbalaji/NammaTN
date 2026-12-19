// Command gensubsnapshot captures a TNGIS power-substation snapshot into
// internal/tngis/substation_snapshot.json, the offline dataset bundled into the
// server binary. Run it from a host that CAN reach the TNGIS GeoServer (the
// production VPS is firewalled from it); the server then imports this snapshot
// at boot / via the admin action instead of calling TNGIS live.
//
//	cd backend && go run ./cmd/gensubsnapshot            # default layer + output
//	go run ./cmd/gensubsnapshot -out ../some/path.json
//
// Only the property keys the importer reads are kept, so the file stays compact.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"nammatn/backend/internal/tngis"
)

// keepKeys are the substation attributes the importer's mapper reads.
var keepKeys = []string{
	"object_id", "sub_station", "volt_ratio", "total_capacity",
	"sub_station_type", "circle_name", "max_d_mva", "no_pr_tr",
	"number_of_in_feeder", "number_of_out_feeder",
	"in_feeder", "in_feeder_one", "in_feeder_two",
}

type outFeature struct {
	Geometry json.RawMessage `json:"geometry"`
	Props    map[string]any  `json:"properties"`
}

type outCollection struct {
	Type     string       `json:"type"`
	Features []outFeature `json:"features"`
}

func main() {
	layer := flag.String("layer", "generic_viewer:tn_substation", "TNGIS substation layer")
	out := flag.String("out", "internal/tngis/substation_snapshot.json", "output snapshot path")
	pageSize := flag.Int("page", 500, "WFS page size")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	client := tngis.NewClient()
	fc := outCollection{Type: "FeatureCollection", Features: []outFeature{}}
	for offset := 0; ; offset += *pageSize {
		page, err := client.GetFeaturesSorted(ctx, *layer, "", "object_id", *pageSize, offset)
		if err != nil {
			fmt.Fprintf(os.Stderr, "fetch @%d: %v\n", offset, err)
			os.Exit(1)
		}
		for _, ft := range page {
			trimmed := map[string]any{}
			for _, k := range keepKeys {
				if v, ok := ft.Props[k]; ok && v != nil {
					trimmed[k] = v
				}
			}
			fc.Features = append(fc.Features, outFeature{Geometry: ft.Geometry, Props: trimmed})
		}
		fmt.Fprintf(os.Stderr, "fetched %d (total %d)\n", len(page), len(fc.Features))
		if len(page) < *pageSize {
			break
		}
	}

	blob, err := json.Marshal(fc)
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal: %v\n", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, append(blob, '\n'), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write %s: %v\n", *out, err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s (%d features, %d bytes)\n", *out, len(fc.Features), len(blob))
}
