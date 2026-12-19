package energysync

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"nammatn/backend/internal/store"
)

// stateAliases maps the names the publishers print (lowercase letters only)
// to the canonical state names used as the series geo key.
var stateAliases = map[string]string{
	"tamilnadu": store.GeoTamilNadu, "maharashtra": "Maharashtra", "gujarat": "Gujarat",
	"karnataka": "Karnataka", "uttarpradesh": "Uttar Pradesh", "up": "Uttar Pradesh",
	"telangana": "Telangana", "andhrapradesh": "Andhra Pradesh", "ap": "Andhra Pradesh",
	"kerala": "Kerala", "allindia": store.GeoAllIndia,
}

var lettersOnly = regexp.MustCompile(`[^a-z]`)

func canonicalState(s string) (string, bool) {
	v, ok := stateAliases[lettersOnly.ReplaceAllString(strings.ToLower(s), "")]
	return v, ok
}

func number(s string) (float64, bool) {
	s = strings.ReplaceAll(strings.TrimSpace(s), ",", "")
	if s == "" || s == "-" {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}

// numbers parses every cell as a number; ok only if all are numeric.
func numbers(cells []string) ([]float64, bool) {
	out := make([]float64, 0, len(cells))
	for _, c := range cells {
		v, ok := number(c)
		if !ok {
			return nil, false
		}
		out = append(out, v)
	}
	return out, true
}

func cellsOf(row string) []string {
	parts := strings.Split(row, " | ")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

// CapacityRow is one state's installed capacity (MW) from a CEA/NPP
// location-wise table: coal, lignite, gas, diesel, hydro, RES, nuclear, total,
// plus the three ownership rows when the state block prints them.
type CapacityRow struct {
	State                                                  string
	Coal, Lignite, Gas, Diesel, Hydro, RES, Nuclear, Total float64
	StateSector, PrivateSector, CentralSector              float64
}

// capacityCols reads the 9 printed columns: Coal | Lignite | Gas | Diesel |
// Thermal total | Hydro | RES | Nuclear | Grand total.
func capacityCols(v []float64) CapacityRow {
	return CapacityRow{Coal: v[0], Lignite: v[1], Gas: v[2], Diesel: v[3], Hydro: v[5], RES: v[6], Nuclear: v[7], Total: v[8]}
}

// ParseCapacity reads a CEA/NPP "location wise … state-wise installed
// capacity" table (capacity2-<Region> or capacity1 for All India). A state
// block is its name, the STATE/PVT/CENTRAL SECTOR rows, a 9-number total row
// and a "Total of <State>" label (the All-India sheet prints the numbers on the
// label row). Only states in stateAliases are returned (the caller checks the
// full set across regions). Each total is checked against the sum of its fuels.
func ParseCapacity(rows []string) (map[string]CapacityRow, error) {
	out := map[string]CapacityRow{}
	var pending []float64
	sectors := map[string]float64{}
	for _, raw := range rows {
		cells := cellsOf(raw)
		if len(cells) == 0 || cells[0] == "" {
			continue
		}
		if strings.HasPrefix(strings.ToLower(cells[0]), "total of ") {
			name := strings.TrimSpace(cells[0][len("total of "):])
			vals := pending
			if inline, ok := numbers(cells[1:]); ok && len(inline) == 9 {
				vals = inline
			}
			if st, ok := canonicalState(name); ok && len(vals) == 9 {
				r := capacityCols(vals)
				r.State = st
				r.StateSector, r.PrivateSector, r.CentralSector = sectors["STATE SECTOR"], sectors["PVT SECTOR"], sectors["CENTRAL SECTOR"]
				sum := r.Coal + r.Lignite + r.Gas + r.Diesel + r.Hydro + r.RES + r.Nuclear
				if math.Abs(sum-r.Total) > 1 {
					return nil, fmt.Errorf("capacity for %s: fuels add to %.2f MW but the total is %.2f MW", st, sum, r.Total)
				}
				out[st] = r
			}
			pending, sectors = nil, map[string]float64{}
			continue
		}
		if len(cells) == 11 {
			if v, ok := numbers(cells[2:]); ok && strings.HasSuffix(cells[1], "SECTOR") {
				sectors[cells[1]] = v[8]
				continue
			}
		}
		if v, ok := numbers(cells); ok && len(v) == 9 {
			pending = v
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("capacity table has no known state rows; the layout may have changed")
	}
	return out, nil
}

// PSPRow is one state's line in the Grid-India daily power supply position.
type PSPRow struct {
	State                                                   string
	DemandMetMW, PeakShortageMW, EnergyMetMU, EnergyShortMU float64
}

var regionCodes = map[string]bool{"NR": true, "WR": true, "SR": true, "ER": true, "NER": true}

// ParseDailyPSP reads section C ("Power Supply Position in States") of the
// NLDC daily report: Max demand met during the day (MW) | Shortage at max
// demand (MW) | Energy met (MU) | Drawal schedule (MU) | OD/UD (MU) | ACE max |
// Energy shortage (MU). The first state of each region carries the region
// code as an extra leading cell. Tamil Nadu is required and range-checked.
func ParseDailyPSP(rows []string) (map[string]PSPRow, error) {
	out := map[string]PSPRow{}
	in := false
	for _, raw := range rows {
		low := strings.ToLower(raw)
		if strings.Contains(low, "power supply position in states") {
			in = true
			continue
		}
		if in && (strings.HasPrefix(low, "d. ") || strings.Contains(low, "transnational exchanges")) {
			break
		}
		if !in {
			continue
		}
		cells := cellsOf(raw)
		if len(cells) > 0 && regionCodes[cells[0]] {
			cells = cells[1:]
		}
		if len(cells) != 8 {
			continue
		}
		st, ok := canonicalState(cells[0])
		if !ok {
			continue
		}
		dm, ok1 := number(cells[1])
		sh, ok2 := number(cells[2])
		em, ok3 := number(cells[3])
		es, ok4 := number(cells[7])
		if !(ok1 && ok2 && ok3 && ok4) {
			continue
		}
		out[st] = PSPRow{State: st, DemandMetMW: dm, PeakShortageMW: sh, EnergyMetMU: em, EnergyShortMU: es}
	}
	tn, ok := out[store.GeoTamilNadu]
	if !ok {
		return nil, fmt.Errorf("daily report has no Tamil Nadu row; the layout may have changed")
	}
	if tn.DemandMetMW < 5000 || tn.DemandMetMW > 40000 || tn.EnergyMetMU < 50 || tn.EnergyMetMU > 1000 || tn.PeakShortageMW < 0 || tn.EnergyShortMU < 0 {
		return nil, fmt.Errorf("implausible Tamil Nadu values in daily report: %+v", tn)
	}
	return out, nil
}
