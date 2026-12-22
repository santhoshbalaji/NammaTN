package policedata

import "strings"

// PublicPosts says which officers of a public Contact Us block on
// police.tn.gov.in belong to a structure node. The blocks word posts as
// abbreviations ("ADGP Admin", "DIGP Vellore"), and one block can cover many
// nodes (Police Headquarters lists the HQ branches, zones and ranges), so the
// posts are matched by their exact published designation.
type PublicPosts struct {
	Section string   // the block's name (police_units.name)
	Head    string   // designation of the node's head, "" when the block names none
	Others  []string // other designations of the node; ignored when Whole
	Whole   bool     // every officer in the block belongs to the node
	Place   string   // only the posts with this charge ("Avadi": the DCP of that name)
}

const hqBlock = "Police Headquarters"

// structurePublicPosts: head = the post that heads the unit, or for a wing
// whose published head rank has no holder listed, the senior-most post in its
// block. A designation the portal stops listing simply yields no officer.
var structurePublicPosts = map[string]PublicPosts{
	"police-headquarters": {Section: hqBlock, Others: []string{"ADGP Law and Order", "IGP General", "IGP Establishment", "AIG Law and Order", "AIG Establishment"}},
	"phq-administration":  {Section: hqBlock, Head: "ADGP Admin", Others: []string{"IGP Admin", "DIGP Admin", "AIG Admin"}},
	"phq-headquarters":    {Section: hqBlock, Head: "ADGP Hqrs", Others: []string{"DIGP Hqrs", "AIG Hqrs"}},
	"phq-welfare":         {Section: hqBlock, Head: "ADGP Welfare", Others: []string{"IGP Welfare", "AIG Welfare"}},
	"phq-modernisation":   {Section: hqBlock, Head: "IGP Modernisation", Others: []string{"AIG Modernization"}},
	"hc-cases-cell":       {Section: hqBlock, Head: "AIG High Court MCC"},

	"zone-north":   {Section: hqBlock, Head: "IGP North Zone"},
	"zone-central": {Section: hqBlock, Head: "IGP Central Zone"},
	"zone-west":    {Section: hqBlock, Head: "IGP West Zone"},
	"zone-south":   {Section: hqBlock, Head: "IGP South Zone"},

	"range-kanchipuram":     {Section: hqBlock, Head: "DIGP Kancheepuram"},
	"range-vellore":         {Section: hqBlock, Head: "DIGP Vellore"},
	"range-villupuram":      {Section: hqBlock, Head: "DIGP Villupuram"},
	"range-tiruchirappalli": {Section: hqBlock, Head: "DIGP Trichy"},
	"range-thanjavur":       {Section: hqBlock, Head: "DIGP Thanjavur"},
	"range-coimbatore":      {Section: hqBlock, Head: "DIGP Coimbatore"},
	"range-salem":           {Section: hqBlock, Head: "DIGP Salem"},
	"range-madurai":         {Section: hqBlock, Head: "DIGP Madurai"},
	"range-dindigul":        {Section: hqBlock, Head: "DIGP Dindigul"},
	"range-ramanathapuram":  {Section: hqBlock, Head: "DIGP Ramnad"},
	"range-tirunelveli":     {Section: hqBlock, Head: "DIGP Tirunelveli"},

	"cb-cid":                  {Section: "CB CID", Head: "DGP CB CID", Whole: true},
	"eow":                     {Section: "Economic Offences Wing", Head: "ADGP", Whole: true},
	"security-branch-cid":     {Section: "Security Branch CID", Head: "DIG", Whole: true},
	"special-division":        {Section: "Special Division", Head: "SP", Whole: true},
	"civil-supplies-cid":      {Section: "Civil Supplies CID", Head: "IGP", Whole: true},
	"csg":                     {Section: "Coastal Security Group", Head: "IGP", Whole: true},
	"scrb":                    {Section: "State Crime Records Bureau", Head: "DGP", Whole: true},
	"sjhr":                    {Section: "Social Justice and Human Rights", Head: "IGP", Whole: true},
	"armed-police":            {Section: "Armed Police", Head: "ADGP", Whole: true},
	"home-guards":             {Section: "Civil Defence Training / Home Guards", Head: "IGP", Whole: true},
	"caw-wing":                {Section: "Crime against Women and Children", Head: "ADGP", Whole: true},
	"cyber-crime-wing":        {Section: "Cyber Crime Wing", Head: "ADGP", Whole: true},
	"idol-wing-cid":           {Section: "IDOL WING CID", Head: "ADGP", Whole: true},
	"nri-cell":                {Section: "Non Resident Indians Cell", Head: "SP Incharge", Whole: true},
	"operations":              {Section: "Operations", Head: "ADGP Operations", Whole: true},
	"tnphc":                   {Section: "Police Housing Corporation", Head: "DGP / Managing Director", Whole: true},
	"ptc-hq":                  {Section: "Police Training College", Head: "IGP Training", Whole: true},
	"prohibition-enforcement": {Section: "Prohibition Enforcement", Head: "DIG", Whole: true},
	"grp":                     {Section: "Railways", Head: "DGP", Whole: true},
	"stf":                     {Section: "STF Camp", Head: "DIG", Whole: true},
	"tnpa":                    {Section: "Tamil Nadu Police Academy", Head: "ADGP", Whole: true},
	"tnusrb":                  {Section: "Tamil Nadu Uniformed Service Recruitment", Head: "DGP", Whole: true},
	"technical-services":      {Section: "Technical Services", Head: "ADGP", Whole: true},
	"traffic-road-safety":     {Section: "Traffic and Road Safety Cell", Head: "IGP", Whole: true},

	// Units listed inside another wing's block.
	"nib-cid":           {Section: "Crime", Head: "SP NIB"},
	"iprec":             {Section: "Crime", Head: "SP IPRE CELL"},
	"tncf":              {Section: "Operations", Head: "SP, TN Commando Force"},
	"tncs":              {Section: "Operations", Head: "SP, TN Commando School"},
	"statistical-cell":  {Section: "State Crime Records Bureau", Head: "SP SCRB"},
	"eb-cid":            {Section: "Crime", Others: []string{"ADGP Crime", "IGP Crime"}},
	"ccw-cyber-arangam": {Section: "Cyber Crime Wing", Head: "SP Cyber Arangam"},
	"pcw":               {Section: "State Crime Records Bureau", Head: "DSP, PCW"},
	"mob":               {Section: "State Crime Records Bureau", Head: "DSP, MOB"},
	"tsp-battalions": {Section: "Armed Police", Others: []string{
		"Commandant, I Battalion", "Commandant II Battalion", "Commandant, III Battalion", "Commandant, IV Battalion",
		"Commandant, V Battalion", "Commandant, VI Battalion", "Commandant, VII Battalion", "Commandant, VIII Battalion",
		"Commandant, IX Battalion", "Commandant, X Battalion", "Commandant, XI Battalion", "Commandant, XII Battalion",
		"Commandant, XIII Battalion", "Commandant, XIV Battalion", "Commandant, XV Battalion",
	}},
	"tsp-training-centre": {Section: "Armed Police", Head: "DIG, Small Arms"},

	// Avadi's two Law and Order districts are its two territorial DCPs.
	"cp-avadi-ld-avadi":     {Section: "AVADI CITY", Head: "DEPUTY COMMISSIONER OF POLICE", Place: "Avadi"},
	"cp-avadi-ld-red-hills": {Section: "AVADI CITY", Head: "DEPUTY COMMISSIONER OF POLICE", Place: "Redhills"},
}

// StructurePublicPosts returns slug → the public officers of that node.
func StructurePublicPosts() map[string]PublicPosts { return structurePublicPosts }

// PublicPostKey folds a designation or block name for exact matching.
func PublicPostKey(s string) string { return strings.ToUpper(strings.Join(strings.Fields(s), " ")) }

// StructurePublicSections returns slug → public Contact Us block name for the
// nodes a whole block belongs to (police_units.org_unit_id). DigiGov
// organisation IDs named branch offices that are no longer police units: units
// are the public blocks only.
func StructurePublicSections() map[string]string {
	m := map[string]string{"police-headquarters": hqBlock}
	for slug, p := range structurePublicPosts {
		if p.Whole {
			m[slug] = p.Section
		}
	}
	return m
}
