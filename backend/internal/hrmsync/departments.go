package hrmsync

import "strings"

// aliasFragment maps one lowercased substring found in a posting's department/
// portfolio text to the owning department's slug. Order matters: the FIRST
// fragment (scanning top to bottom) whose text appears in the posting wins,
// so more specific fragments (e.g. "revenue administration and disaster")
// are listed before shorter fragments they contain (e.g. "revenue
// administration") — see docs/nrd-hrm-departmental-portals.md §3.2/§10.2 and
// deptdata.All() for the canonical 43 secretariat department slugs.
type aliasFragment struct {
	fragment string
	slug     string
}

// departmentAliases is the department-resolution table, ported verbatim from
// the department-mapping rules already used to resolve the committed
// hrmdata/ais_officers.json seed (departmentSlug field). Extend it — never
// reorder existing entries — if a live sync surfaces a posting text this list
// doesn't yet recognise.
var departmentAliases = []aliasFragment{
	{"revenue administration and disaster", "revenue-disaster-management"},
	{"commissionerate of revenue", "revenue-disaster-management"},
	{"revenue administration", "revenue-disaster-management"},
	{"land reforms", "revenue-disaster-management"},
	{"youth welfare", "youth-sports"},
	{"sports development", "youth-sports"},
	{"indian medicine", "health"},
	{"homeopathy", "health"},
	{"public health", "health"},
	{"family welfare", "health"},
	{"food safety and drug", "health"},
	{"rural development", "rural-development"},
	{"panchayat raj", "rural-development"},
	{"municipal administration", "municipal-admin"},
	{"water supply", "municipal-admin"},
	{"greater chennai corporation", "municipal-admin"},
	{"co-operation", "cooperation-food"},
	{"cooperation", "cooperation-food"},
	{"co-operative societies", "cooperation-food"},
	{"consumer protection", "cooperation-food"},
	{"civil supplies", "cooperation-food"},
	{"home, prohibition", "home"},
	{"prohibition and excise", "home"},
	{"school education", "school-education"},
	{"higher education", "higher-education"},
	{"collegiate education", "higher-education"},
	{"technical education", "higher-education"},
	{"commercial taxes", "commercial-taxes"},
	{"adi dravidar", "adi-dravidar"},
	{"tribal welfare", "adi-dravidar"},
	{"backward classes", "bc-mbc"},
	{"most backward", "bc-mbc"},
	{"minorities welfare", "bc-mbc"},
	{"bc, mbc", "bc-mbc"},
	{"differently abled", "differently-abled"},
	{"social welfare", "social-welfare"},
	{"women empowerment", "social-welfare"},
	{"labour welfare", "labour"},
	{"skill development", "labour"},
	{"employment and training", "labour"},
	{"public works", "public-works"},
	{"highways", "highways"},
	{"minor ports", "highways"},
	{"maritime board", "highways"},
	{"energy", "energy"},
	{"electricity", "energy"},
	{"housing and urban", "housing-urban"},
	{"urban development", "housing-urban"},
	{"slum clearance", "housing-urban"},
	{"urban habitat", "housing-urban"},
	{"transport", "transport"},
	{"agriculture", "agriculture"},
	{"farmers welfare", "agriculture"},
	{"horticulture", "agriculture"},
	{"animal husbandry", "animal-husbandry"},
	{"dairying", "animal-husbandry"},
	{"environment", "environment-forests"},
	{"climate change", "environment-forests"},
	{"forest", "environment-forests"},
	{"micro, small", "msme"},
	{"micro small", "msme"},
	{"msme", "msme"},
	{"information technology", "it"},
	{"digital services", "it"},
	{"handloom", "handlooms"},
	{"textiles", "handlooms"},
	{"khadi", "handlooms"},
	{"tourism", "tourism-culture"},
	{"religious endowments", "tourism-culture"},
	{"art and culture", "tourism-culture"},
	{"archaeology", "tourism-culture"},
	{"hindu religious", "hr-ce"},
	{"water resources", "water-resources"},
	{"fisheries", "fisheries"},
	{"human resources management", "hr-management"},
	{"personnel and administrative", "hr-management"},
	{"special programme", "special-programme"},
	{"natural resources", "natural-resources"},
	{"geology and mining", "natural-resources"},
	{"social justice", "social-justice"},
	{"finance", "finance"},
	{"treasuries", "finance"},
	{"small savings", "finance"},
	{"planning", "planning"},
	{"economics and statistics", "planning"},
	{"industries", "industries"},
	{"investment promotion", "industries"},
	{"commerce department", "industries"},
	{"tamil development", "tamil-development"},
	{"law department", "law"},
	{"legislative assembly", "legislative-assembly"},
	{"chief minister", "mudhalvarin-mugavari"},
	{"public and rehabilitation", "public"},
	{"public (elections", "public"},
	{"public department", "public"},
}

// unmapFragments are substrings that identify a posting as OUTSIDE the 43
// secretariat departments (a PSU, a Government-of-India office, an autonomous
// board/corporation, etc.) — resolveDepartmentSlug forces "" for these when no
// alias fragment matched first, so a citizen never sees a made-up department
// for e.g. a Managing Director on deputation to a PSU.
var unmapFragments = []string{
	"corporation", "ltd", "limited", "newsprint", "m/o", "d/o", "new delhi",
	"government of india", "(goi)", "development authority", "staff college",
	"institute", "commission", "ttdc", "tangedco", "tnstc", "metro rail",
	"embassy", "warehousing", "tamil nadu house", "tansidco", "tidco", "tiic",
	"tamin", "tasmac", "salt corporation", "cmda",
}

// ResolveDepartmentSlug maps a scraped posting/portfolio string (e.g. a
// current_posting cell from the IAS/IPS/IFS current-postings table) onto one
// of the platform's department slugs, or "" when the posting sits outside the
// 43 secretariat departments (§7 — never guess). Matching is case-insensitive
// substring search: the first matching alias fragment (in departmentAliases
// order) wins; failing that, an unmapFragments hit confirms "" is correct
// (rather than an unmapped fragment nobody has looked at yet); anything
// matching neither list also resolves to "" — an unrecognised posting is
// exactly as unmapped as a known non-department one.
func ResolveDepartmentSlug(posting string) string {
	p := strings.ToLower(posting)
	for _, a := range departmentAliases {
		if strings.Contains(p, a.fragment) {
			return a.slug
		}
	}
	for _, frag := range unmapFragments {
		if strings.Contains(p, frag) {
			return ""
		}
	}
	return ""
}
