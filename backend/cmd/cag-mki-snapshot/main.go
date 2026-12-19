// Command cag-mki-snapshot fetches CAG's Tamil Nadu Monthly Key Indicator
// reports for the given years and prints them as JSON — used to refresh the
// embedded snapshot in internal/budgetdata (the server also refreshes itself).
//
//	go run ./cmd/cag-mki-snapshot 2026 > internal/budgetdata/cag_mki_snapshot.json
package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"sort"

	"nammatn/backend/internal/cagmki"
)

func main() {
	ctx := context.Background()
	f := cagmki.NewFetcher()
	links, err := f.ListLinks(ctx, os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}
	var reps []*cagmki.Report
	for _, l := range links {
		r, err := f.Fetch(ctx, l)
		if err != nil {
			log.Printf("skip %s: %v", l, err)
			continue
		}
		reps = append(reps, r)
	}
	sort.Slice(reps, func(i, j int) bool { return reps[i].Month < reps[j].Month })
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", " ")
	if err := enc.Encode(reps); err != nil {
		log.Fatal(err)
	}
}
