package industrysync

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"nammatn/backend/internal/store"
)

// SIPCOT's land-details report (sipcot.tn.gov.in/portal/reports/landdetails)
// is one server-rendered table: SL No | park (an anchor carrying
// data-complex-id) | district | district category | industrial acres
// available | industrial cost (Rs lakh/acre) | commercial acres available |
// commercial cost. Its body rows have no opening <tr> (`<tbody><td>1</td>…
// </tr><td>2</td>…</tr>`), so rows are cut at each `</tr>` instead of matched
// as <tr>…</tr> pairs.

var (
	sipcotTableRE   = regexp.MustCompile(`(?is)<table[^>]*class=['"]data-table['"][^>]*>(.*?)</table>`)
	sipcotTbodyRE   = regexp.MustCompile(`(?is)<tbody[^>]*>(.*)`)
	sipcotComplexRE = regexp.MustCompile(`(?is)data-complex-id\s*=\s*['"](\d+)['"]`)
	letterRE        = regexp.MustCompile(`[^a-z]`)
)

// sipcotDistrictLGD maps the district labels SIPCOT prints (normalised to
// lowercase letters) to LGD district codes, covering all 38 districts and
// their common spellings. A label missing here fails the sync instead of
// silently dropping the park.
var sipcotDistrictLGD = map[string]int{
	"ariyalur": 610, "chengalpattu": 730, "chengalpet": 730, "chennai": 568,
	"coimbatore": 569, "cuddalore": 570, "dharmapuri": 571, "dindigul": 572,
	"erode": 573, "kallakurichi": 729, "kancheepuram": 574, "kanchipuram": 574,
	"kanyakumari": 575, "kanniyakumari": 575, "karur": 576, "krishnagiri": 577,
	"madurai": 578, "mayiladudurai": 735, "mayiladuthurai": 735, "nagapattinam": 579,
	"namakkal": 580, "nilgiris": 587, "thenilgiris": 587, "perambalur": 581,
	"pudukkottai": 582, "pudukottai": 582, "ramanathapuram": 583, "ranipet": 731,
	"salem": 584, "sivagangai": 585, "sivaganga": 585, "tenkasi": 733,
	"thanjavur": 586, "theni": 588, "thoothukudi": 594, "tuticorin": 594,
	"thiruchirappalli": 591, "tiruchirappalli": 591, "tiruchirapalli": 591, "trichy": 591,
	"tirunelveli": 592, "tirupattur": 732, "tirupathur": 732, "tiruppur": 634,
	"tirupur": 634, "tiruvallur": 589, "thiruvallur": 589, "tiruvannamalai": 593,
	"thiruvannamalai": 593, "thiruvarur": 590, "tiruvarur": 590, "vellore": 595,
	"villupuram": 596, "viluppuram": 596, "virudhunagar": 597,
}

// sipcotParkLGD places parks SIPCOT still files under a pre-2019 district:
// Siruseri is in Chengalpattu (carved from Kancheepuram) and the Ranipet and
// Panapakkam parks are in Ranipet (carved from Vellore). Evidence: IIP&C Policy
// Note 2026-27 park register, PDF pp. 63-65, and SIPCOT's park directory.
// Matched by complex ID, or by name if SIPCOT renumbers.
var sipcotParkLGD = map[string]int{"11": 730, "64": 730, "1": 731, "27": 731, "76": 731, "79": 731, "80": 731}
var sipcotParkNameLGD = []struct {
	contains string
	lgd      int
}{{"siruseri", 730}, {"ranipet", 731}, {"panapakkam", 731}, {"panappakkam", 731}}

// SIPCOTDistrictLGD resolves a park's current district: park override first,
// then the printed district label.
func SIPCOTDistrictLGD(complexID, name, district string) int {
	if lgd, ok := sipcotParkLGD[complexID]; ok {
		return lgd
	}
	lower := strings.ToLower(name)
	for _, o := range sipcotParkNameLGD {
		if strings.Contains(lower, o.contains) {
			return o.lgd
		}
	}
	return sipcotDistrictLGD[letterRE.ReplaceAllString(strings.ToLower(district), "")]
}

// minSIPCOTRows guards against a partial page replacing the register: the
// report has listed 62-63 parks; far fewer means the layout changed.
const minSIPCOTRows = 40

// parseSIPCOTHTML reads every park row of the land-details report. It fails
// (rather than publishing a partial register) when the table is missing,
// rows are too few, serials repeat, or a district label is unknown.
func parseSIPCOTHTML(raw []byte) ([]store.IndustrialSiteInput, error) {
	tm := sipcotTableRE.FindSubmatch(raw)
	if tm == nil {
		return nil, fmt.Errorf("SIPCOT land table not found; upstream layout may have changed")
	}
	body := tm[1]
	if bm := sipcotTbodyRE.FindSubmatch(body); bm != nil {
		body = bm[1]
	}
	out := []store.IndustrialSiteInput{}
	serials := map[int]bool{}
	unknown := map[string]bool{}
	for _, chunk := range strings.Split(string(body), "</tr>") {
		cellsRaw := cellRE.FindAllStringSubmatch(chunk, -1)
		if len(cellsRaw) < 8 {
			continue
		}
		cells := make([]string, len(cellsRaw))
		for i, c := range cellsRaw {
			cells[i] = cleanCell(c[1])
		}
		serial, err := strconv.Atoi(cells[0])
		if err != nil {
			continue // header or note row
		}
		if serials[serial] {
			return nil, fmt.Errorf("SIPCOT row %d appears twice; upstream layout may have changed", serial)
		}
		serials[serial] = true
		complexID := ""
		if m := sipcotComplexRE.FindStringSubmatch(cellsRaw[1][1]); m != nil {
			complexID = m[1]
		}
		name, district := cells[1], cells[2]
		lgd := SIPCOTDistrictLGD(complexID, name, district)
		if lgd == 0 {
			unknown[district] = true
			continue
		}
		out = append(out, store.IndustrialSiteInput{
			SourceRef: strings.ToLower(strings.Join(strings.Fields(name), "-")), Name: name, LGDCode: lgd,
			SourceDistrict: district, DistrictCategory: cells[3],
			IndustrialAvailableAcres: parseFloatCell(cells[4]), IndustrialCostLakhPerAcre: parseFloatCell(cells[5]),
			CommercialAvailableAcres: parseFloatCell(cells[6]), CommercialCostLakhPerAcre: parseFloatCell(cells[7]),
		})
	}
	if len(unknown) > 0 {
		labels := make([]string, 0, len(unknown))
		for l := range unknown {
			labels = append(labels, l)
		}
		sort.Strings(labels)
		return nil, fmt.Errorf("SIPCOT lists parks under unknown district label(s) %s; add them to sipcotDistrictLGD", strings.Join(labels, ", "))
	}
	if len(out) < minSIPCOTRows {
		return nil, fmt.Errorf("SIPCOT parser found only %d park rows; upstream layout may have changed", len(out))
	}
	return out, nil
}
