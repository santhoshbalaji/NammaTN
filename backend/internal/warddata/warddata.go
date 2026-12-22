// Package warddata says who runs each local body of Tamil Nadu: the 650 towns
// and cities with the councillor elected in every ward in 2022, and the 388
// panchayat unions with their village panchayats and the officers the
// Government put in charge of them.
//
// Sources (see scripts/ward-data/README.md): the State Election Commission's
// 2022 results, the town and municipality lists of the two directorates, the
// orders of the Rural Development Department, and TNGIS boundaries.
package warddata

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

// Kinds of place.
const (
	Corporation   = "corporation"
	Municipality  = "municipality"
	TownPanchayat = "town_panchayat"
	Union         = "panchayat_union"
)

// Dates are days in India. A councillor's term is five years from the day the
// Election Commission notified for taking office (Tamil Nadu Urban Local Bodies
// Act, 1998, section 37), which was 2 March 2022.
const (
	UrbanTermStart = "2022-03-02"
	UrbanTermEnd   = "2027-03-01"
	RuralOrderFrom = "2026-10-20"
	RuralOrderTo   = "2027-04-19"
	// The order for new panchayats runs six months from its own date.
	NewPanchayatOrderTo = "2027-01-26"
	CheckedOn           = "2026-12-22"
)

// Order is a government order naming who is in charge.
type Order struct {
	Number string `json:"number"`
	Date   string `json:"date"`
	URL    string `json:"url"`
}

var (
	RuralOrder        = Order{"G.O. (Ms) No. 166", "2026-10-19", "https://tnrd.tn.gov.in/project/go_files/1_59_2026_166_en.pdf"}
	NewPanchayatOrder = Order{"G.O. (Ms) No. 131", "2026-07-27", "https://tnrd.tn.gov.in/project/go_files/1_59_2026_131_en.pdf"}
)

const (
	ResultsURL       = "https://tnsec.tn.gov.in/tnsec_static/election_results/ulbe2022/ulbe2022.php"
	ActURL           = "https://tnsfc.tn.gov.in/assets/pdf/TN-ULB-Act-1998.pdf"
	MunicipalMailURL = "https://www.tnurbantree.tn.gov.in/municipal-e-mail-ids/"
)

// Ward is one ward and the councillor elected in 2022. Name is as the Election
// Commission printed it, in Tamil; "" means nobody was elected.
type Ward struct {
	No          int
	Name        string
	Party       string // DMK, AIADMK, IND …
	Reservation string // "" open, W women, SC, SCW, ST, STW
}

// UnmarshalJSON reads [no, name, party, reservation].
func (w *Ward) UnmarshalJSON(b []byte) error {
	return json.Unmarshal(b, &[]any{&w.No, &w.Name, &w.Party, &w.Reservation})
}

// Body is a corporation, municipality or town panchayat.
type Body struct {
	LGD      int    `json:"lgd"` // 0 when TNGIS has no outline for it
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	NameTa   string `json:"ta"`
	Kind     string `json:"kind"`
	District string `json:"district"` // districts.name
	Email    string `json:"email"`    // the Commissioner's office
	Site     string `json:"site"`
	Officer  string `json:"eo"`  // Executive Officer on CheckedOn
	Source   string `json:"src"` // "District|Town" in the Directorate's officer list
	Wards    []Ward `json:"wards"`
}

// Village is a village panchayat with an outline on TNGIS.
type Village struct {
	LGD  int
	Name string
}

// UnmarshalJSON reads [lgd, name].
func (v *Village) UnmarshalJSON(b []byte) error { return json.Unmarshal(b, &[]any{&v.LGD, &v.Name}) }

// PanchayatUnion is a block. Its Special Officer is the Assistant Director
// (Panchayats and Audit) of Division.
type PanchayatUnion struct {
	LGD        int       `json:"lgd"`
	Slug       string    `json:"slug"`
	Name       string    `json:"name"`
	NameTa     string    `json:"ta"`
	District   string    `json:"district"`
	Division   string    `json:"division"`
	New        []string  `json:"new"` // panchayats formed in 2026, not on TNGIS yet
	Panchayats []Village `json:"panchayats"`
}

//go:embed bodies.json
var bodiesJSON []byte

//go:embed unions.json
var unionsJSON []byte

//go:embed panchayat_shapes.tsv.gz
var shapesGZ []byte

type index struct {
	bodies  []Body
	unions  []PanchayatUnion
	body    map[string]*Body
	bodyLGD map[int]*Body
	union   map[string]*PanchayatUnion
	village map[int]*PanchayatUnion
	entries []entry
}

var load = sync.OnceValue(func() *index {
	ix := &index{body: map[string]*Body{}, bodyLGD: map[int]*Body{}, union: map[string]*PanchayatUnion{}, village: map[int]*PanchayatUnion{}}
	must := func(err error) {
		if err != nil {
			panic("warddata: " + err.Error())
		}
	}
	must(json.Unmarshal(bodiesJSON, &ix.bodies))
	must(json.Unmarshal(unionsJSON, &ix.unions))
	for i := range ix.bodies {
		b := &ix.bodies[i]
		ix.body[b.Slug] = b
		if b.LGD > 0 {
			ix.bodyLGD[b.LGD] = b
		}
		ix.entries = append(ix.entries, newEntry(Hit{Kind: b.Kind, Slug: b.Slug, Name: b.Name, NameTa: b.NameTa, District: b.District}))
	}
	for i := range ix.unions {
		u := &ix.unions[i]
		ix.union[u.Slug] = u
		ix.entries = append(ix.entries, newEntry(Hit{Kind: Union, Slug: u.Slug, Name: u.Name, NameTa: u.NameTa, District: u.District}))
		for _, v := range u.Panchayats {
			ix.village[v.LGD] = u
			ix.entries = append(ix.entries, newEntry(Hit{Kind: "village", Slug: u.Slug, Name: v.Name, District: u.District, Parent: u.Name, ParentTa: u.NameTa, Village: v.LGD}))
		}
		for _, n := range u.New {
			ix.entries = append(ix.entries, newEntry(Hit{Kind: "village", Slug: u.Slug, Name: n, District: u.District, Parent: u.Name, ParentTa: u.NameTa}))
		}
	}
	return ix
})

// Bodies lists the towns and cities by district.
func Bodies() []Body { return load().bodies }

// Unions lists the panchayat unions by district.
func Unions() []PanchayatUnion { return load().unions }

// BodyBySlug finds a town or city.
func BodyBySlug(slug string) (*Body, bool) { b, ok := load().body[slug]; return b, ok }

// BodyByLGD finds a town or city by its Local Government Directory code.
func BodyByLGD(lgd int) (*Body, bool) { b, ok := load().bodyLGD[lgd]; return b, ok }

// UnionBySlug finds a panchayat union.
func UnionBySlug(slug string) (*PanchayatUnion, bool) { u, ok := load().union[slug]; return u, ok }

// UnionOfVillage finds the union a village panchayat belongs to.
func UnionOfVillage(lgd int) (*PanchayatUnion, bool) { u, ok := load().village[lgd]; return u, ok }

// EachVillageShape calls f with the code and WKT outline of every village panchayat.
func EachVillageShape(f func(lgd int, wkt string) error) error {
	z, err := gzip.NewReader(bytes.NewReader(shapesGZ))
	if err != nil {
		return err
	}
	defer z.Close()
	sc := bufio.NewScanner(z)
	sc.Buffer(nil, 4<<20)
	for sc.Scan() {
		code, shape, ok := strings.Cut(sc.Text(), "\t")
		lgd, err := strconv.Atoi(code)
		if !ok || err != nil {
			return fmt.Errorf("warddata: bad outline line %.40q", sc.Text())
		}
		if err := f(lgd, "MULTIPOLYGON "+shape); err != nil {
			return err
		}
	}
	return sc.Err()
}

// NewUnions are the panchayat unions formed in July 2026, by district. They are
// not on TNGIS yet, so their villages are still listed under the old unions.
var NewUnions = map[string][]string{
	"The Nilgiris": {"Kundha", "Pandalur"}, "Thiruvallur": {"Madharpakkam"}, "Kanchipuram": {"Saalavakkam"},
	"Villupuram": {"Kiliyanur", "Kanjanur"}, "Tiruvannamalai": {"Mazhaiyur"}, "Krishnagiri": {"Anchetty"}, "Kallakurichi": {"Vanapuram"},
}

// DistrictTa maps districts.name to its Tamil name.
var DistrictTa = map[string]string{
	"Ariyalur": "அரியலூர்", "Chengalpattu": "செங்கல்பட்டு", "Chennai": "சென்னை", "Coimbatore": "கோயம்புத்தூர்", "Cuddalore": "கடலூர்",
	"Dharmapuri": "தர்மபுரி", "Dindigul": "திண்டுக்கல்", "Erode": "ஈரோடு", "Kallakurichi": "கள்ளக்குறிச்சி", "Kanchipuram": "காஞ்சிபுரம்",
	"Kanniyakumari": "கன்னியாகுமரி", "Karur": "கரூர்", "Krishnagiri": "கிருஷ்ணகிரி", "Madurai": "மதுரை", "Mayiladuthurai": "மயிலாடுதுறை",
	"Nagapattinam": "நாகப்பட்டினம்", "Namakkal": "நாமக்கல்", "Perambalur": "பெரம்பலூர்", "Pudukkottai": "புதுக்கோட்டை", "Ramanathapuram": "ராமநாதபுரம்",
	"Ranipet": "இராணிப்பேட்டை", "Salem": "சேலம்", "Sivaganga": "சிவகங்கை", "Tenkasi": "தென்காசி", "Thanjavur": "தஞ்சாவூர்",
	"Theni": "தேனி", "The Nilgiris": "நீலகிரி", "Thiruvallur": "திருவள்ளூர்", "Thiruvarur": "திருவாரூர்", "Tiruchirappalli": "திருச்சிராப்பள்ளி",
	"Tirunelveli": "திருநெல்வேலி", "Tirupathur": "திருப்பத்தூர்", "Tiruppur": "திருப்பூர்", "Tiruvannamalai": "திருவண்ணாமலை", "Tuticorin": "தூத்துக்குடி",
	"Vellore": "வேலூர்", "Villupuram": "விழுப்புரம்", "Virudhunagar": "விருதுநகர்",
}

// DistrictSlug is the district's page, /districts/{slug}.
func DistrictSlug(name string) string {
	return strings.ReplaceAll(strings.ToLower(name), " ", "-")
}

// UrbanTermOver reports whether the councils elected in 2022 are out of office on day (YYYY-MM-DD).
func UrbanTermOver(day string) bool { return day > UrbanTermEnd }

// RuralOrderOver reports whether the rural order has run out on day.
func RuralOrderOver(day string) bool { return day > RuralOrderTo }

// Today is the date in India.
func Today(now time.Time) string {
	return now.In(time.FixedZone("IST", 19800)).Format(time.DateOnly)
}

// Hit is one search result.
type Hit struct {
	Kind     string `json:"kind"` // a body kind, panchayat_union or village
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	NameTa   string `json:"nameLocal,omitempty"`
	District string `json:"district"`
	Parent   string `json:"parent,omitempty"`
	ParentTa string `json:"parentLocal,omitempty"`
	Village  int    `json:"village,omitempty"`
	Ward     int    `json:"ward,omitempty"`
}

type entry struct {
	Hit
	key, rest string // the name, and what else may be typed to narrow it
}

func newEntry(h Hit) entry {
	return entry{h, fold(strings.TrimPrefix(h.Name, "Greater ")), fold(h.District + h.Parent)}
}

// alias maps the everyday names of cities to the official ones.
var alias = map[string]string{
	"trichy": "tiruchirappalli", "tiruchi": "tiruchirappalli", "tuticorin": "thoothukudi", "kovai": "coimbatore",
	"ooty": "udhagamandalam", "nellai": "tirunelveli", "tanjore": "thanjavur", "madras": "chennai", "kanchi": "kancheepuram",
	"nagarkovil": "nagercoil", "திருச்சி": "tiruchirappalli", "கோவை": "coimbatore", "நெல்லை": "tirunelveli", "ஊட்டி": "udhagamandalam",
}

// fold makes the common spellings of a Tamil place name the same:
// Thiruvallur/Tiruvallur, Idappadi/Edappadi are close enough to find.
func fold(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
	s = foldSpelling.Replace(s)
	var b strings.Builder
	var last rune
	for _, r := range s {
		if r != last {
			b.WriteRune(r)
		}
		last = r
	}
	return b.String()
}

var foldSpelling = strings.NewReplacer(
	"zh", "l", "sh", "s", "ch", "s", "th", "t", "dh", "t", "bh", "p", "kh", "k", "gh", "k", "ph", "p", "ck", "k",
	"oo", "u", "ee", "i", "ey", "ai", "d", "t", "b", "p", "g", "k", "c", "k", "j", "s", "w", "v", "z", "l", "h", "",
)

// Search finds towns, unions and village panchayats by name in English or
// Tamil. A number picks a ward: "madurai 52". Best matches come first.
func Search(q string, limit int) []Hit {
	ward := 0
	var words []string
	for _, w := range strings.FieldsFunc(strings.ToLower(q), func(r rune) bool { return unicode.IsSpace(r) || r == ',' }) {
		if n, err := strconv.Atoi(w); err == nil && n > 0 && n < 1000 {
			ward = n
		} else if a := alias[w]; a != "" {
			words = append(words, a)
		} else if !skipWords[w] {
			words = append(words, w)
		}
	}
	name := fold(strings.Join(words, ""))
	if len([]rune(name)) < 2 {
		return []Hit{}
	}
	first := ""
	if len(words) > 1 {
		first = fold(words[0])
	}
	var ranks [4][]Hit
	for _, e := range load().entries {
		ta := fold(e.NameTa)
		rank := -1
		switch {
		case e.key == name || ta == name:
			rank = 0
		case strings.HasPrefix(e.key, name) || ta != "" && strings.HasPrefix(ta, name):
			rank = 1
		case first != "" && strings.HasPrefix(e.key, first) && narrows(e.key+e.rest, words[1:]):
			rank = 2
		case strings.Contains(e.key, name):
			rank = 3
		}
		if rank < 0 {
			continue
		}
		h := e.Hit
		if ward > 0 {
			if b, ok := BodyBySlug(h.Slug); ok && b.hasWard(ward) {
				h.Ward = ward
			}
		}
		ranks[rank] = append(ranks[rank], h)
	}
	out := []Hit{}
	for _, r := range ranks {
		// Towns and unions are entered before the villages, so they lead each rank.
		for _, h := range r {
			if h.Kind != "village" {
				out = append(out, h)
			}
		}
		for _, h := range r {
			if h.Kind == "village" {
				out = append(out, h)
			}
		}
	}
	return out[:min(len(out), limit)]
}

var skipWords = map[string]bool{"ward": true, "corporation": true, "municipality": true, "town": true, "panchayat": true, "union": true, "village": true, "block": true, "no": true, "greater": true, "வார்டு": true, "மாநகராட்சி": true, "நகராட்சி": true, "பேரூராட்சி": true, "ஊராட்சி": true, "ஒன்றியம்": true}

func narrows(text string, words []string) bool {
	for _, w := range words {
		if !strings.Contains(text, fold(w)) {
			return false
		}
	}
	return true
}

func (b *Body) hasWard(no int) bool { return b.Ward(no) != nil }

// Ward returns a ward by number, or nil.
func (b *Body) Ward(no int) *Ward {
	for i := range b.Wards {
		if b.Wards[i].No == no {
			return &b.Wards[i]
		}
	}
	return nil
}
