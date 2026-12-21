package policedata

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

// The official organisational structure of Tamil Nadu Police, as published in
// the Home Department's Police Policy Note (Demand No. 22). The dataset is
// curated by hand from the note's text and its two org charts (Chart I and
// Chart II, printed pages 222-223); every node carries its printed page.
// See docs/police-structure/README.md for how to refresh it each year.

//go:embed structure_2026_27.json
var structureJSON []byte

//go:embed police_ps_official.json
var officialPSJSON []byte

// OrgFact is one published figure about a node ("Marine police stations: 42").
// Value is a number or a short phrase, exactly as the note gives it.
type OrgFact struct {
	Label string `json:"label"`
	Value any    `json:"value"`
	Page  string `json:"page"`
}

// OrgPost is a sanctioned post (or group of posts) in a node.
type OrgPost struct {
	Title      string `json:"title"`
	Rank       string `json:"rank,omitempty"`
	Sanctioned *int   `json:"sanctioned,omitempty"`
	Page       string `json:"page"`
}

// OrgReference cites an official document that supplements the Policy Note.
type OrgReference struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// OrgNode is one unit of the structure: the State HQ, a zone, range, police
// district, commissionerate, wing, sub-wing, battalion or other unit.
type OrgNode struct {
	Slug             string         `json:"slug"`
	Name             string         `json:"name"`
	Kind             string         `json:"kind"`
	Parent           string         `json:"parent"`
	Page             string         `json:"page"`
	HeadRank         string         `json:"head_rank,omitempty"`
	HeadTitle        string         `json:"head_title,omitempty"`
	Group            string         `json:"group,omitempty"`
	Abbr             string         `json:"abbr,omitempty"`
	Summary          string         `json:"summary,omitempty"`
	Facts            []OrgFact      `json:"facts,omitempty"`
	Posts            []OrgPost      `json:"posts,omitempty"`
	References       []OrgReference `json:"references,omitempty"`
	PostsReference   *OrgReference  `json:"posts_reference,omitempty"`
	DigiGovOrgIDs    []string       `json:"digigov_org_ids,omitempty"`
	RevenueDistricts []string       `json:"revenue_districts,omitempty"`
	Sort             int            `json:"sort"`
	// Holder is a curated, officially sourced current holder of the head post,
	// for posts the DigiGov contact grid does not list (e.g. the DGP / HoPF).
	Holder *OrgHolder `json:"holder,omitempty"`
}

// OrgHolder is a named holder of a node's head post taken from an official
// government source (never news or wikis), with when it was true and seen.
type OrgHolder struct {
	Name        string `json:"name"`
	Title       string `json:"title"`        // the post as the source words it
	SourceURL   string `json:"source_url"`   // the official record (API / page / G.O.)
	SourceLabel string `json:"source_label"` // short label shown to citizens
	AsOf        string `json:"as_of"`        // YYYY-MM-DD the source states (e.g. its last-updated date)
	Seen        string `json:"seen"`         // YYYY-MM-DD NammaTN last read the source
	Note        string `json:"note,omitempty"`
	// DateNotPublished marks an official listing that names the holder but
	// publishes no date (e.g. the tn.gov.in HOD directory). as_of must then be
	// empty; the page shows the date NammaTN read the source and says the
	// posting date is not published. Owner decision 2026-12-21.
	DateNotPublished bool `json:"date_not_published,omitempty"`
}

// officialSourceHosts are the government domains a structure record may cite.
var officialSourceHosts = []string{"police.tn.gov.in", "tn.gov.in", "gov.in", "nic.in"}

// ValidateHolder checks a curated holder is complete and cites an official
// government site over https.
func ValidateHolder(h OrgHolder) error {
	if strings.TrimSpace(h.Name) == "" || strings.TrimSpace(h.Title) == "" || strings.TrimSpace(h.SourceLabel) == "" {
		return fmt.Errorf("name, title and source_label are required")
	}
	if _, err := time.Parse("2006-01-02", h.Seen); err != nil {
		return fmt.Errorf("seen %q: want YYYY-MM-DD", h.Seen)
	}
	if h.DateNotPublished {
		if h.AsOf != "" {
			return fmt.Errorf("as_of %q: must be empty when date_not_published", h.AsOf)
		}
	} else {
		if _, err := time.Parse("2006-01-02", h.AsOf); err != nil {
			return fmt.Errorf("as_of %q: want YYYY-MM-DD", h.AsOf)
		}
		if h.Seen < h.AsOf {
			return fmt.Errorf("seen %s is before as_of %s", h.Seen, h.AsOf)
		}
	}
	return validateOfficialSourceURL(h.SourceURL)
}

func validateOfficialSourceURL(source string) error {
	u, err := url.Parse(source)
	if err != nil || u.Scheme != "https" {
		return fmt.Errorf("source_url %q: want an https URL", source)
	}
	host := strings.ToLower(u.Hostname())
	for _, ok := range officialSourceHosts {
		if host == ok || host == "www."+ok || strings.HasSuffix(host, "."+ok) {
			return nil
		}
	}
	return fmt.Errorf("source_url host %q is not an official government site", host)
}

func validateOrgReference(ref OrgReference) error {
	if strings.TrimSpace(ref.Label) == "" {
		return fmt.Errorf("label is required")
	}
	return validateOfficialSourceURL(ref.URL)
}

// RankStrength is one row of the sanctioned-strength table.
type RankStrength struct {
	Rank       string `json:"rank"`
	Abbr       string `json:"abbr"`
	Sanctioned int    `json:"sanctioned"`
}

// StationCount is one row of the police-station table.
type StationCount struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Count int    `json:"count"`
	Page  string `json:"page"`
}

// OrgGroup is a heading of Chart II ("Crime", "Field", …).
type OrgGroup struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Page  string `json:"page"`
}

// OrgStructure is the whole curated dataset for one note year.
type OrgStructure struct {
	SourceURL         string         `json:"source_url"`
	SourceTitle       string         `json:"source_title"`
	NoteYear          string         `json:"note_year"`
	DataTo            string         `json:"data_to"`
	Retrieved         string         `json:"retrieved"`
	PageConvention    string         `json:"page_convention"`
	DigiGovSource     string         `json:"digigov_source"`
	Strength          []RankStrength `json:"strength"`
	StrengthPage      string         `json:"strength_page"`
	StrengthTotal     int            `json:"strength_total"`
	Stations          []StationCount `json:"stations"`
	StationsTotal     int            `json:"stations_total"`
	StationsTotalNote string         `json:"stations_total_note"`
	Counts            map[string]int `json:"counts"`
	Groups            []OrgGroup     `json:"groups"`
	// SharedRevenueDistricts may be policed partly by a commissionerate, so a
	// station there is never mapped by its revenue district alone.
	SharedRevenueDistricts     []string  `json:"shared_revenue_districts"`
	SharedRevenueDistrictsNote string    `json:"shared_revenue_districts_note"`
	Units                      []OrgNode `json:"units"`
}

// OfficialStation is one entry of an official station list.
type OfficialStation struct {
	OrgID string `json:"org_id"`
	Name  string `json:"name"`
}

// OfficialStationList is the official station list of one DigiGov organisation.
type OfficialStationList struct {
	DistOrgID string            `json:"dist_org_id"`
	Unit      string            `json:"unit"`
	Stations  []OfficialStation `json:"stations"`
}

// OfficialStations is the embedded snapshot of getPSListFromDistrict.
type OfficialStations struct {
	Source    string                `json:"source"`
	Retrieved string                `json:"retrieved"`
	Lists     []OfficialStationList `json:"lists"`
}

var (
	structOnce sync.Once
	structVal  OrgStructure
	structErr  error
	psOnce     sync.Once
	psVal      OfficialStations
	psErr      error
)

// Structure returns the embedded, validated organisational structure.
func Structure() (OrgStructure, error) {
	structOnce.Do(func() {
		if err := json.Unmarshal(structureJSON, &structVal); err != nil {
			structErr = fmt.Errorf("police structure: %w", err)
			return
		}
		structErr = ValidateStructure(structVal)
	})
	return structVal, structErr
}

// OfficialStationLists returns the embedded official station-list snapshot.
func OfficialStationLists() (OfficialStations, error) {
	psOnce.Do(func() {
		psErr = json.Unmarshal(officialPSJSON, &psVal)
	})
	return psVal, psErr
}

// OrgKinds are the node kinds the structure uses.
var OrgKinds = map[string]bool{
	"state_hq": true, "wing": true, "sub_wing": true, "zone": true, "range": true, "district": true,
	"commissionerate": true, "cp_district": true, "railway_district": true, "battalion": true, "unit": true,
}

// ValidateStructure checks the dataset's integrity: unique slugs, known kinds
// and parents, no cycles, the territorial chain (zone → range → district) and
// the published totals.
func ValidateStructure(s OrgStructure) error {
	by := map[string]OrgNode{}
	for _, u := range s.Units {
		if u.Slug == "" || u.Name == "" || u.Page == "" {
			return fmt.Errorf("node %q: slug, name and page are required", u.Slug)
		}
		if _, dup := by[u.Slug]; dup {
			return fmt.Errorf("duplicate slug %q", u.Slug)
		}
		if !OrgKinds[u.Kind] {
			return fmt.Errorf("node %q: unknown kind %q", u.Slug, u.Kind)
		}
		if u.Holder != nil {
			if err := ValidateHolder(*u.Holder); err != nil {
				return fmt.Errorf("node %q holder: %w", u.Slug, err)
			}
		}
		for _, ref := range u.References {
			if err := validateOrgReference(ref); err != nil {
				return fmt.Errorf("node %q reference: %w", u.Slug, err)
			}
		}
		if u.PostsReference != nil {
			if err := validateOrgReference(*u.PostsReference); err != nil {
				return fmt.Errorf("node %q posts reference: %w", u.Slug, err)
			}
		}
		by[u.Slug] = u
	}
	roots := 0
	for _, u := range s.Units {
		if u.Parent == "" {
			roots++
			if u.Kind != "state_hq" {
				return fmt.Errorf("node %q has no parent", u.Slug)
			}
			continue
		}
		p, ok := by[u.Parent]
		if !ok {
			return fmt.Errorf("node %q: unknown parent %q", u.Slug, u.Parent)
		}
		want := map[string]string{"zone": "state_hq", "range": "zone", "district": "range", "railway_district": "wing", "cp_district": "commissionerate", "commissionerate": "state_hq"}
		if k, ok := want[u.Kind]; ok && p.Kind != k {
			return fmt.Errorf("node %q (%s) sits under %q (%s), want a %s", u.Slug, u.Kind, p.Slug, p.Kind, k)
		}
		seen := map[string]bool{u.Slug: true}
		for cur := u.Parent; cur != ""; cur = by[cur].Parent {
			if seen[cur] {
				return fmt.Errorf("cycle at %q", u.Slug)
			}
			seen[cur] = true
		}
	}
	if roots != 1 {
		return fmt.Errorf("want exactly one state_hq root, got %d", roots)
	}
	count := map[string]int{}
	for _, u := range s.Units {
		count[u.Kind]++
	}
	for kind, key := range map[string]string{"zone": "zones", "range": "ranges", "district": "police_districts", "commissionerate": "commissionerates", "railway_district": "railway_police_districts"} {
		if count[kind] != s.Counts[key] {
			return fmt.Errorf("%d %s nodes, the note says %d", count[kind], kind, s.Counts[key])
		}
	}
	total := 0
	for _, r := range s.Strength {
		total += r.Sanctioned
	}
	if total != s.StrengthTotal {
		return fmt.Errorf("sanctioned strength rows add to %d, total says %d", total, s.StrengthTotal)
	}
	return nil
}

// ChainOf returns the node's ancestors, root first (excluding the node).
func (s OrgStructure) ChainOf(slug string) []OrgNode {
	by := map[string]OrgNode{}
	for _, u := range s.Units {
		by[u.Slug] = u
	}
	var chain []OrgNode
	for cur := by[slug].Parent; cur != ""; cur = by[cur].Parent {
		chain = append([]OrgNode{by[cur]}, chain...)
	}
	return chain
}

// HeadRankOrder is the most junior RankOrder a plausible head of the node may
// hold: "DGP/ADGP" → 2, "IGP/DIG" → 4, "SP" → 7. 0 when the head is unstated.
func HeadRankOrder(headRank string) int {
	max := 0
	for _, part := range strings.Split(headRank, "/") {
		o := 0
		switch strings.TrimSpace(part) {
		case "DGP":
			o = 1
		case "ADGP":
			o = 2
		case "IGP":
			o = 3
		case "DIG":
			o = 4
		case "SP":
			o = 7
		}
		if o > max {
			max = o
		}
	}
	return max
}

var (
	stationCode     = regexp.MustCompile(`^[A-Z]{1,2}\s?-?\s?\d{1,3}\s+`)
	stationCodeTail = regexp.MustCompile(`\s+[A-Z]{1,2}\s?\d{1,3}$`)
	stationSuffix   = regexp.MustCompile(`\s+(POLICE STATION|POLICE|PS|P S|STATION)$`)
	awpsPrefix      = regexp.MustCompile(`^(ALL WOMEN POLICE STATION|ALL WOMEN PS|AWPS)\s+`)
	nonAlnum        = regexp.MustCompile(`[^A-Z0-9 ]+`)
)

// StationKey normalises a station name for matching against the official
// lists: "B-2 R.S.Puram police station" and "R.S.PURAM" both → "RSPURAM";
// "Awps Jayamkondam" and "AWPS  JAYAMKONDAM" → "AWPS JAYAMKONDAM".
func StationKey(name string) string {
	u := strings.ToUpper(strings.TrimSpace(name))
	u = strings.ReplaceAll(u, ".", "")
	u = nonAlnum.ReplaceAllString(u, " ")
	u = strings.Join(strings.Fields(u), " ")
	u = stationCode.ReplaceAllString(u, "")
	for {
		t := stationCodeTail.ReplaceAllString(stationSuffix.ReplaceAllString(u, ""), "")
		if t == u {
			break
		}
		u = t
	}
	if m := awpsPrefix.FindString(u); m != "" {
		u = "AWPS " + strings.TrimSpace(strings.TrimPrefix(u, m))
	}
	return strings.TrimSpace(u)
}

// LooseStationKey folds common Tamil-to-English spelling variants on top of
// StationKey (PATTY/PATTI, OO/U, EE/I, TH/T, doubled letters, spaces), so
// "Hasthampatti" and "HASTHAMPATTY" or "Thevur" and "THEVOOR" meet. Only used
// as a second pass, and only when it yields a single official entry.
func LooseStationKey(name string) string {
	k := strings.ReplaceAll(StationKey(name), " ", "")
	k = strings.NewReplacer("OO", "U", "EE", "I", "Y", "I", "H", "").Replace(k)
	var b strings.Builder
	var prev rune
	for _, r := range k {
		if r != prev {
			b.WriteRune(r)
		}
		prev = r
	}
	return b.String()
}

// structurePublicSections links structure wings to the office the public
// Contact Us pages publish for them (police_units.name = the block's name).
// Their DigiGov organisation IDs named branch offices that are no longer
// police units: units are the public blocks only.
var structurePublicSections = map[string]string{
	"cb-cid":             "CB CID",
	"eow":                "Economic Offences Wing",
	"sb-cid":             "Security Branch CID",
	"civil-supplies-cid": "Civil Supplies CID",
	"csg":                "Coastal Security Group",
	"scrb":               "State Crime Records Bureau",
	"sjhr":               "Social Justice and Human Rights",
}

// StructurePublicSections returns slug → public Contact Us block name.
func StructurePublicSections() map[string]string { return structurePublicSections }
