package handler

import (
	"bytes"
	"context"
	"encoding/csv"
	"strings"
	"testing"
)

func TestCSVSafeNeutralisesFormulas(t *testing.T) {
	cases := map[string]string{
		"":             "",
		"12.5":         "12.5",
		"-3":           "-3",
		"=HYPERLINK()": "'=HYPERLINK()",
		"+1+2":         "'+1+2",
		"-x":           "'-x",
		"@SUM(A1)":     "'@SUM(A1)",
		"Roads":        "Roads",
		"https://a.b":  "https://a.b",
	}
	for in, want := range cases {
		if got := csvSafe(in); got != want {
			t.Errorf("csvSafe(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWriteCSVHasBOMAndHeader(t *testing.T) {
	b, err := writeCSV(&csvTable{header: []string{"a", "b"}, rows: [][]string{{"1", "=x"}}})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte("\ufeff")) {
		t.Fatal("missing UTF-8 BOM")
	}
	recs, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(b, []byte("\ufeff")))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 2 || recs[0][0] != "a" || recs[1][1] != "'=x" {
		t.Fatalf("unexpected CSV: %q", recs)
	}
}

// The embedded datasets need no database: every row must carry a source link,
// a department filter must only return that department's rows, and the
// statewide file must hold every department's rows.
func TestEmbeddedDatasets(t *testing.T) {
	ctx := context.Background()
	builders := map[string]datasetBuilder{
		"demand-books": csvDemandBooks, "audited-grants": csvAuditedGrants, "central-funds": csvCentralFunds,
		"works": csvWorks, "audit-findings": csvAuditFindings,
		"central-estimates": csvCentralEstimates, "central-direct-transfers": csvCentralDirect,
	}
	slugCol := map[string]string{"central-funds": "department_slug", "works": "department_slug", "audit-findings": "department_slugs", "audited-grants": "department_slugs",
		"central-estimates": "department_slugs", "central-direct-transfers": "department_slugs"}
	for key, build := range builders {
		all, err := build(ctx, nil, "2026-27", "")
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		if len(all.rows) == 0 {
			t.Fatalf("%s: no rows", key)
		}
		src := -1
		for i, h := range all.header {
			if strings.HasSuffix(h, "url") {
				src = i
			}
		}
		if src < 0 {
			t.Fatalf("%s: no source url column", key)
		}
		for _, r := range all.rows {
			if len(r) != len(all.header) {
				t.Fatalf("%s: row has %d cells, header %d", key, len(r), len(all.header))
			}
			if !strings.HasPrefix(r[src], "https://") {
				t.Fatalf("%s: row without an https source: %q", key, r)
			}
		}
		for _, slug := range []string{"public-works", "rural-development", "health"} {
			one, err := build(ctx, nil, "2026-27", slug)
			if err != nil {
				t.Fatalf("%s/%s: %v", key, slug, err)
			}
			if len(one.rows) > len(all.rows) {
				t.Fatalf("%s/%s: more rows than statewide", key, slug)
			}
			col, ok := slugCol[key]
			if !ok {
				continue
			}
			ci := -1
			for i, h := range one.header {
				if h == col {
					ci = i
				}
			}
			for _, r := range one.rows {
				if !containsString(strings.Split(r[ci], ";"), slug) {
					t.Fatalf("%s/%s: row for another department: %q", key, slug, r[ci])
				}
			}
		}
	}
	est, _ := csvCentralEstimates(ctx, nil, "2026-27", "")
	if len(est.rows) != 10+484 || est.header[8] != "revised_budget_2026_27_thousand" {
		t.Fatalf("central-estimates: %d rows, header %v", len(est.rows), est.header)
	}
	dt, _ := csvCentralDirect(ctx, nil, "", "")
	if len(dt.rows) != 127 || !strings.Contains(dt.rows[0][6], "Unaudited") {
		t.Fatalf("central-direct-transfers: %d rows, first %v", len(dt.rows), dt.rows[0])
	}
	if statewideOnly["central-estimates"] || statewideOnly["central-direct-transfers"] {
		t.Fatal("the Union-transfer datasets are filterable by department")
	}
	// A department keeps only the rows placed in it: Rural Development has
	// grant sub-heads (and the rows under them) and direct-transfer schemes.
	rdEst, _ := csvCentralEstimates(ctx, nil, "2026-27", "rural-development")
	rdDir, _ := csvCentralDirect(ctx, nil, "", "rural-development")
	if len(rdEst.rows) == 0 || len(rdEst.rows) >= len(est.rows) || len(rdDir.rows) == 0 || len(rdDir.rows) >= len(dt.rows) {
		t.Fatalf("rural-development Union-transfer rows: estimates %d of %d, direct %d of %d",
			len(rdEst.rows), len(est.rows), len(rdDir.rows), len(dt.rows))
	}
	// The hand placements reach the filtered downloads: a grant coded to
	// Finance but run by School Education, with its basis, and the hydrology
	// release placed in Water Resources.
	seEst, _ := csvCentralEstimates(ctx, nil, "2026-27", "school-education")
	moved := false
	for _, r := range seEst.rows {
		if r[2] == "1601.06.101.FI" {
			moved = r[10] == "16" && r[11] == "school-education" && r[12] == "schemeName" && r[13] != ""
		}
	}
	finEst, _ := csvCentralEstimates(ctx, nil, "2026-27", "finance")
	for _, r := range finEst.rows {
		if strings.HasPrefix(r[2], "1601.06") {
			t.Errorf("finance still carries scheme grant %s %s", r[2], r[4])
		}
	}
	wrDir, _ := csvCentralDirect(ctx, nil, "", "water-resources")
	if !moved || len(wrDir.rows) != 1 || wrDir.rows[0][2] != "National Hydrology Project" {
		t.Fatalf("hand placements: NILP moved %v, water-resources direct %v", moved, wrDir.rows)
	}
	w, _ := csvWorks(ctx, nil, "2026-27", "public-works")
	if len(w.rows) == 0 {
		t.Fatal("public-works has no works rows")
	}
	cf, _ := csvCentralFunds(ctx, nil, "", "")
	if len(cf.rows) != 73 {
		t.Fatalf("central funds rows = %d, want 73", len(cf.rows))
	}
}

// The audited-grants CSV carries every edition on file, newest first.
func TestAuditedGrantsCSVEveryYear(t *testing.T) {
	tb, err := csvAuditedGrants(context.Background(), nil, "", "home")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	for _, r := range tb.rows {
		seen[r[0]]++
	}
	if len(seen) != 16 || seen["2009-10"] != 5 || seen["2017-18"] != 5 || tb.rows[0][0] != "2024-25" || tb.edition != "2009-10 to 2024-25" {
		t.Errorf("years %v, first %s, edition %q", seen, tb.rows[0][0], tb.edition)
	}
}
