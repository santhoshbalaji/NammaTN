package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/config"
	"nammatn/backend/internal/store"
)

const tnStateCode = "33"

type revenueMapping struct {
	District string `json:"district"`
	Division string `json:"division"`
	Taluk    string `json:"taluk"`
}

func main() {
	cfg := config.Load()
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = filepath.Join("..", "data", "lgd")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db pool: %v", err)
	}
	defer pool.Close()

	js := store.NewJurisdictionStore(pool)
	seeded, err := js.IsSeeded(ctx)
	if err != nil {
		log.Fatalf("check seeded: %v", err)
	}
	if seeded && os.Getenv("FORCE_SEED") != "true" {
		log.Println("jurisdiction data already seeded; set FORCE_SEED=true to reload")
		return
	}

	if seeded {
		log.Println("clearing existing jurisdiction data...")
		if err := js.ClearAll(ctx); err != nil {
			log.Fatalf("clear: %v", err)
		}
	}

	log.Println("loading districts...")
	districtPath := filepath.Join(dataDir, "districts.csv")
	districtRows, err := readCSV(districtPath)
	if err != nil {
		log.Fatalf("districts csv: %v", err)
	}

	districtIDByLGD := map[int]int{}
	districtIDByName := map[string]int{}
	districtNameByID := map[int]string{}
	// Districts added via the supplemental list below are absent from the LGD
	// subdistricts master; the revenue mapping is the only authority for their
	// taluks, so realign is allowed to move taluks into them (see realign step).
	newDistrictIDs := map[int]bool{}
	for _, row := range districtRows[1:] {
		if len(row) < 6 || row[1] != tnStateCode {
			continue
		}
		lgdCode, _ := strconv.Atoi(row[3])
		name := titleCase(row[5])
		nameLocal := ""
		if len(row) > 6 {
			nameLocal = row[6]
		}
		census := ""
		if len(row) > 8 {
			census = row[8]
		}
		id, err := js.InsertDistrict(ctx, lgdCode, name, nameLocal, census)
		if err != nil {
			log.Fatalf("insert district %s: %v", name, err)
		}
		districtIDByLGD[lgdCode] = id
		districtIDByName[store.NormalizeName(name)] = id
		districtNameByID[id] = name
	}
	log.Printf("inserted %d districts", len(districtIDByLGD))

	// Districts carved out after the LGD master list was published.
	for _, extra := range []struct {
		lgd  int
		name string
	}{
		{735, "Mayiladuthurai"},
	} {
		if _, exists := districtIDByLGD[extra.lgd]; exists {
			continue
		}
		id, err := js.InsertDistrict(ctx, extra.lgd, extra.name, "", "")
		if err != nil {
			log.Fatalf("insert supplemental district %s: %v", extra.name, err)
		}
		districtIDByLGD[extra.lgd] = id
		districtIDByName[store.NormalizeName(extra.name)] = id
		districtNameByID[id] = extra.name
		newDistrictIDs[id] = true
		log.Printf("inserted supplemental district %s (LGD %d)", extra.name, extra.lgd)
	}

	log.Println("loading revenue divisions and taluk mappings...")
	mappingPath := filepath.Join(dataDir, "tn-revenue-mapping.json")
	mappings, err := loadRevenueMapping(mappingPath)
	if err != nil {
		log.Fatalf("revenue mapping: %v", err)
	}

	divisionIDByKey := map[string]int{}
	talukDivisionByKey := map[string]int{}
	for _, m := range mappings {
		districtID, ok := districtIDByName[store.NormalizeName(m.District)]
		if !ok {
			continue
		}
		divKey := fmt.Sprintf("%d:%s", districtID, store.NormalizeName(m.Division))
		divID, ok := divisionIDByKey[divKey]
		if !ok {
			divID, err = js.InsertRevenueDivision(ctx, districtID, m.Division)
			if err != nil {
				log.Fatalf("insert division %s: %v", m.Division, err)
			}
			divisionIDByKey[divKey] = divID
		}
		talukKey := fmt.Sprintf("%d:%s", districtID, store.NormalizeName(m.Taluk))
		talukDivisionByKey[talukKey] = divID
	}
	log.Printf("mapped %d revenue divisions", len(divisionIDByKey))

	log.Println("loading taluks...")
	talukPath := filepath.Join(dataDir, "subdistricts.csv")
	talukRows, err := readCSV(talukPath)
	if err != nil {
		log.Fatalf("taluks csv: %v", err)
	}

	talukIDByLGD := map[int]int{}
	// Authoritative taluk->district index from the LGD master, keyed by
	// (districtID, normalized taluk name) so the realign step can scope name
	// matches to the correct district instead of matching globally.
	talukLGDByDistrictName := map[string]int{}
	talukDistrictByLGD := map[int]int{}
	for _, row := range talukRows[1:] {
		if len(row) < 8 || row[1] != tnStateCode {
			continue
		}
		districtLGD, _ := strconv.Atoi(row[3])
		districtID, ok := districtIDByLGD[districtLGD]
		if !ok {
			continue
		}
		talukLGD, _ := strconv.Atoi(row[5])
		name := titleCase(row[7])
		nameLocal := ""
		if len(row) > 8 {
			nameLocal = row[8]
		}
		census := ""
		if len(row) > 10 {
			census = row[10]
		}
		divID := 0
		if id, ok := talukDivisionByKey[fmt.Sprintf("%d:%s", districtID, store.NormalizeName(name))]; ok {
			divID = id
		} else if id, ok := talukDivisionByKey[fmt.Sprintf("%d:%s", districtID, store.NormalizeName(strings.ToUpper(row[7])))]; ok {
			divID = id
		}
		id, err := js.InsertTaluk(ctx, districtID, divID, talukLGD, name, nameLocal, census)
		if err != nil {
			log.Fatalf("insert taluk %s: %v", name, err)
		}
		talukIDByLGD[talukLGD] = id
		talukLGDByDistrictName[fmt.Sprintf("%d:%s", districtID, store.NormalizeName(name))] = talukLGD
		talukDistrictByLGD[talukLGD] = districtID
	}
	log.Printf("inserted %d taluks", len(talukIDByLGD))

	talukLGDByName := map[string]int{}
	for _, row := range talukRows[1:] {
		if len(row) < 8 || row[1] != tnStateCode {
			continue
		}
		talukLGD, _ := strconv.Atoi(row[5])
		talukLGDByName[store.NormalizeName(row[7])] = talukLGD
	}

	realigned := 0
	skippedCrossDistrict := 0
	for _, m := range mappings {
		districtID, ok := districtIDByName[store.NormalizeName(m.District)]
		if !ok {
			continue
		}
		talukNorm := store.NormalizeName(m.Taluk)
		// Authoritative path: the LGD master already places this taluk in this
		// district. Resolve the LGD code scoped to the district so we only ever
		// touch the taluk the mapping actually refers to.
		talukLGD, inDistrict := talukLGDByDistrictName[fmt.Sprintf("%d:%s", districtID, talukNorm)]
		if !inDistrict {
			globalLGD, exists := talukLGDByName[talukNorm]
			switch {
			case !exists:
				// Taluk name doesn't match any LGD taluk (e.g. a spelling variant
				// in the mapping); there's nothing to realign.
				continue
			case newDistrictIDs[districtID]:
				// District carved out after the LGD master was published (e.g.
				// Mayiladuthurai). The CSV has no taluks for it, so the revenue
				// mapping is the only authority and we honour the move.
				talukLGD = globalLGD
			default:
				// The taluk exists but the LGD master assigns it to a different,
				// already-known district. Trust the authoritative CSV and refuse to
				// let a mislabelled mapping cross-assign it across districts (this is
				// what had put Coimbatore's taluks under Chennai).
				log.Printf("skip cross-district mapping: taluk %q (LGD %d) belongs to %q per LGD, mapping claims %q",
					m.Taluk, globalLGD, districtNameByID[talukDistrictByLGD[globalLGD]], m.District)
				skippedCrossDistrict++
				continue
			}
		}
		divID := talukDivisionByKey[fmt.Sprintf("%d:%s", districtID, talukNorm)]
		if err := js.UpdateTalukJurisdiction(ctx, talukLGD, districtID, divID); err != nil {
			log.Fatalf("realign taluk %s: %v", m.Taluk, err)
		}
		realigned++
	}
	if skippedCrossDistrict > 0 {
		log.Printf("skipped %d cross-district taluk mappings (kept authoritative LGD assignment)", skippedCrossDistrict)
	}
	log.Printf("realigned %d taluk jurisdiction mappings", realigned)

	log.Println("loading villages...")
	villagePath := filepath.Join(dataDir, "tn-villages.csv")
	villageRows, err := readCSV(villagePath)
	if err != nil {
		log.Fatalf("villages csv: %v", err)
	}

	batch := make([][5]any, 0, 1000)
	inserted := 0
	for i, row := range villageRows[1:] {
		if len(row) < 7 {
			continue
		}
		talukLGD, _ := strconv.Atoi(row[2])
		talukID, ok := talukIDByLGD[talukLGD]
		if !ok {
			continue
		}
		districtLGD, _ := strconv.Atoi(row[1])
		districtID, ok := districtIDByLGD[districtLGD]
		if !ok {
			continue
		}
		name := titleCase(row[3])
		lgdCode := row[0]
		census := row[6]
		batch = append(batch, [5]any{districtID, talukID, lgdCode, name, census})
		if len(batch) == 1000 {
			if err := js.InsertVillageBatch(ctx, batch); err != nil {
				log.Fatalf("village batch: %v", err)
			}
			inserted += len(batch)
			batch = batch[:0]
		}
		if i > 0 && i%5000 == 0 {
			log.Printf("  ... %d villages processed", i)
		}
	}
	if len(batch) > 0 {
		if err := js.InsertVillageBatch(ctx, batch); err != nil {
			log.Fatalf("village batch: %v", err)
		}
		inserted += len(batch)
	}
	log.Printf("inserted %d villages", inserted)

	summary, err := js.Summary(ctx)
	if err != nil {
		log.Fatalf("summary: %v", err)
	}
	log.Printf("seed complete in %s: %+v", time.Now().Format(time.RFC3339), summary)
}

func readCSV(path string) ([][]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return csv.NewReader(f).ReadAll()
}

func loadRevenueMapping(path string) ([]revenueMapping, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var items []revenueMapping
	if err := json.Unmarshal(b, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func titleCase(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	words := strings.Fields(strings.ToLower(s))
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}
