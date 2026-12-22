package policedata

import (
	"regexp"
	"strings"
)

// A police office's full chain of posts, as its public Contact Us block on
// police.tn.gov.in lists it: the head and command posts by rank, then each
// sub-division with the officer in charge and its police stations. Posts are
// part of the structure whether or not anyone holds them.

// UnitPost is one post an office's public block lists.
type UnitPost struct {
	Post        string // the post's designation
	Place       string // its charge: a branch, a sub-division, a station
	SubDivision string // station rows: the heading they are listed under
	Holder      string // "" when vacant or not named
	Station     bool
	Vacant      bool // the page says the post is vacant
	StationID   *int // police_stations.id, when the station is on NammaTN
}

// HierarchyPost is a post in the hierarchy.
type HierarchyPost struct {
	Post     string `json:"post"`
	RankAbbr string `json:"rankAbbr,omitempty"`
	Place    string `json:"place,omitempty"`
	Name     string `json:"name,omitempty"`
	Vacant   bool   `json:"vacant,omitempty"`
}

// HierarchyLevel is the posts of one rank above the sub-divisions.
type HierarchyLevel struct {
	Post     string          `json:"post"`
	RankAbbr string          `json:"rankAbbr,omitempty"`
	Posts    []HierarchyPost `json:"posts"`
}

// HierarchyStation is a police station and the officer in charge of it.
type HierarchyStation struct {
	Name      string `json:"name"`
	StationID *int   `json:"stationId,omitempty"`
	Officer   string `json:"officer,omitempty"`
	Vacant    bool   `json:"vacant,omitempty"`
}

// HierarchyDivision is a sub-division (a DSP's or ACP's charge) or a special
// wing the page lists the same way (PEW, DCB, TIW …).
type HierarchyDivision struct {
	Name     string             `json:"name"`
	Special  bool               `json:"special,omitempty"`
	Officers []HierarchyPost    `json:"officers"` // empty when the page lists no officer for it
	Stations []HierarchyStation `json:"stations"`
}

// UnitHierarchy is an office's whole chain of posts.
type UnitHierarchy struct {
	Levels       []HierarchyLevel    `json:"levels"`
	Divisions    []HierarchyDivision `json:"divisions"`
	PostCount    int                 `json:"postCount"`
	VacantCount  int                 `json:"vacantCount"`
	StationCount int                 `json:"stationCount"`
}

// HeadVacant reports that the page lists the SP / Commissioner post as vacant.
func (h UnitHierarchy) HeadVacant() bool {
	if len(h.Levels) == 0 {
		return false
	}
	switch h.Levels[0].Post {
	case "SUPERINTENDENT OF POLICE", "COMMISSIONER OF POLICE":
	default:
		return false
	}
	for _, p := range h.Levels[0].Posts {
		if !p.Vacant {
			return false
		}
	}
	return true
}

// divisionRank is the rank that holds a sub-division: a DSP in a district, an
// ACP in a city.
func divisionRank(post string) bool {
	switch RankAbbr(post) {
	case "DSP", "ACP", "ASP":
		return true
	}
	return false
}

// divisionAliases are reviewed pairs where a block spells or names one
// sub-division two ways: in the officer table and in the heading of the
// station table. Keyed by office, then by either wording. Checked against the
// pages on 2026-12-22.
var divisionAliases = map[string]map[string]string{
	"ARIYALUR":         {"JAYANKONDAM": "Jeyamkondam"},
	"CHENNAI CITY":     {"THIURVOTTIYUR": "Thiruvottiyur"},
	"DINDIGUL":         {"VEDASANDUR": "Vedasendur", "KODAIKKANAL": "Kodikkanal"},
	"NAMAKKAL":         {"VELLORE": "Vellur"},
	"SALEM CITY":       {"ANNADANAPATTY": "Annadhanapatty Range"},
	"THANJAVUR":        {"THANJAVUR": "Thanjavur Town"},
	"TIRUNELVELI CITY": {"TIRUNELVELI": "Palayamkottai"},
	"TIRUPPUR CITY":    {"AC CCB": "CCB"},
}

// Theni's page heads the Bodinayakanur stations "DCB" by mistake: its real DCB
// table follows further down.
const theniMisheaded = "Bodinayakkanur Town"

var (
	divisionNoise = regexp.MustCompile(`(?i)\s*(\(\s*pew\s*\)|\brange\b|\bsub\s*-?\s*division\b|-\s*$)`)
	// Wings listed beside the sub-divisions, by the abbreviation the pages use.
	specialDivisions = []struct{ key, name string }{
		{"PEW", "Prohibition Enforcement Wing"},
		{"PROHIBITION", "Prohibition Enforcement Wing"},
		{"DCB", "District Crime Branch"},
		{"DCRB", "District Crime Records Bureau"},
		{"TIW", "Traffic Investigation Wing"},
		{"CCB", "Central Crime Branch"},
		{"CRB", "Crime Records Bureau"},
		{"SJHR", "Social Justice and Human Rights"},
		{"IS", "Intelligence Section"},
		{"DOWRY", "Anti Dowry Cell"},
		{"OTHERS", "Other units"},
	}
)

func specialDivision(name string) (key, full string, ok bool) {
	for _, w := range strings.FieldsFunc(strings.ToUpper(name), func(r rune) bool { return r < 'A' || r > 'Z' }) {
		for _, s := range specialDivisions {
			if w == s.key {
				return s.key, s.name, true
			}
		}
	}
	return "", "", false
}

// divisionKey folds a sub-division's name for matching the officer table to
// the station headings of the same page.
func divisionKey(unit, name string) string {
	u := strings.ToUpper(strings.TrimSpace(unit))
	name = strings.TrimSpace(name)
	if a, ok := divisionAliases[u][strings.ToUpper(name)]; ok {
		name = a
	}
	name = strings.TrimSpace(divisionNoise.ReplaceAllString(name, " "))
	city := strings.TrimSuffix(u, " CITY")
	if key, _, ok := specialDivision(name); ok {
		if key == "PROHIBITION" {
			key = "PEW"
		}
		// "TIW North", "CCB-1", "PEW East": the part names which one. The
		// office's own name ("Mayiladuthurai-DCB", "TIW Tambaram") does not.
		part := strings.ToUpper(name)
		for _, drop := range []string{"PROHIBITION ENFORCEMENT WING", "ANTI DOWRY CELL", key, city, "THIRUPATHUR"} {
			part = strings.ReplaceAll(part, drop, " ")
		}
		return key + "|" + LooseStationKey(part)
	}
	if rest := strings.TrimSpace(strings.TrimPrefix(strings.ToUpper(name), city+" ")); u != city && rest != "" && rest != "TOWN" && rest != "JUNCTION" {
		name = rest // "Coimbatore Ukkadam Range"
	}
	return LooseStationKey(strings.NewReplacer("KANNIYA", "KANYA").Replace(strings.ToUpper(name)))
}

// BuildUnitHierarchy arranges the posts of an office's public block, in page
// order, into its chain of posts.
func BuildUnitHierarchy(unit string, posts []UnitPost) UnitHierarchy {
	h := UnitHierarchy{Levels: []HierarchyLevel{}, Divisions: []HierarchyDivision{}}
	levelAt := map[string]int{}
	divAt := map[string]int{}
	division := func(name string) *HierarchyDivision {
		k := divisionKey(unit, name)
		i, ok := divAt[k]
		if !ok {
			i = len(h.Divisions)
			divAt[k] = i
			d := HierarchyDivision{Name: divisionName(name), Officers: []HierarchyPost{}, Stations: []HierarchyStation{}}
			_, _, d.Special = specialDivision(name)
			h.Divisions = append(h.Divisions, d)
		}
		return &h.Divisions[i]
	}
	misheaded := false
	for _, p := range posts {
		if p.Station && strings.EqualFold(p.Place, theniMisheaded) && strings.EqualFold(unit, "THENI") && strings.EqualFold(p.SubDivision, "DCB") {
			misheaded = true
		}
	}
	for _, p := range posts {
		h.PostCount++
		if p.Vacant {
			h.VacantCount++
		}
		if p.Station {
			sub := p.SubDivision
			if misheaded && strings.EqualFold(sub, "DCB") && StationKey(p.Place) != "DCB" {
				sub = "Bodinayakanur"
			}
			d := division(sub)
			d.Stations = append(d.Stations, HierarchyStation{Name: p.Place, StationID: p.StationID, Officer: p.Holder, Vacant: p.Vacant})
			h.StationCount++
			continue
		}
		post := HierarchyPost{Post: p.Post, RankAbbr: RankAbbr(p.Post), Place: p.Place, Name: p.Holder, Vacant: p.Vacant}
		if divisionRank(p.Post) && p.Place != "" {
			d := division(p.Place)
			d.Officers = append(d.Officers, post)
			continue
		}
		i, ok := levelAt[p.Post]
		if !ok {
			i = len(h.Levels)
			levelAt[p.Post] = i
			h.Levels = append(h.Levels, HierarchyLevel{Post: p.Post, RankAbbr: post.RankAbbr})
		}
		h.Levels[i].Posts = append(h.Levels[i].Posts, post)
	}
	// A city that heads its stations by a Deputy Commissioner's half ("NORTH
	// RANGE") names that officer in the command posts ("North , Tiruppur City").
	for i := range h.Divisions {
		d := &h.Divisions[i]
		if len(d.Officers) > 0 || d.Special {
			continue
		}
		for _, l := range h.Levels {
			for _, p := range l.Posts {
				head, _, ok := strings.Cut(p.Place, ",")
				if ok && l.RankAbbr == "DCP" && strings.EqualFold(strings.TrimSpace(head), d.Name) {
					d.Officers = append(d.Officers, p)
				}
			}
		}
	}
	// Sub-divisions first, then the special wings, each in page order.
	var territorial, special []HierarchyDivision
	for _, d := range h.Divisions {
		if d.Special {
			special = append(special, d)
		} else {
			territorial = append(territorial, d)
		}
	}
	if len(h.Divisions) > 0 {
		h.Divisions = append(territorial, special...)
	}
	return h
}

// divisionName is the name shown: the page's own, with the wing abbreviations
// written out ("PEW East" → "Prohibition Enforcement Wing (PEW) East").
func divisionName(name string) string {
	n := strings.TrimSpace(divisionNoise.ReplaceAllString(name, " "))
	n = strings.Join(strings.Fields(n), " ")
	key, full, ok := specialDivision(n)
	if !ok {
		return n
	}
	if key == "PROHIBITION" {
		return full + " (PEW)"
	}
	if key == "DOWRY" || key == "OTHERS" {
		return full
	}
	re := regexp.MustCompile(`(?i)\b` + key + `\b`)
	rest := strings.Trim(re.ReplaceAllString(n, " "), " -")
	rest = strings.Join(strings.Fields(rest), " ")
	out := full + " (" + key + ")"
	if rest != "" {
		out += " " + rest
	}
	return out
}

var awpsAnywhere = regexp.MustCompile(`(?i)\b(A\s?WPS|AWSP|ALL WOMEN(\s+POLICE)?(\s+STATION|\s+PS)?)\b`)

// PostStationKeys are the exact and the spelling-folded key that match a
// station on a public block to a station on record. The blocks write an
// all-women station either way round ("AWPS-Ambur", "Ambur AWPS").
func PostStationKeys(name string) (exact, loose string) {
	n := strings.ReplaceAll(name, ".", " ") // "C1. Flower Bazaar"
	if awpsAnywhere.MatchString(n) {
		n = "AWPS " + StationKey(strings.Trim(awpsAnywhere.ReplaceAllString(n, " "), " -"))
	}
	exact = StationKey(n)
	return exact, LooseStationKey(exact)
}
