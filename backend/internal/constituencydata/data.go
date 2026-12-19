// Package constituencydata holds the curated STRUCTURE of Tamil Nadu's electoral
// constituencies: the 234 Legislative Assembly constituencies (ACs) and 39 Lok
// Sabha / parliamentary constituencies (PCs).
//
// Scope of what is curated here (deliberately conservative — see project_data_sources):
//   - AC: name + the district it belongs to + its official ECI number. The number
//     (acNumberFor) is the TNGIS assembly_constituency_code, so the boundary sync
//     joins geometry onto the right seat. It is not shown in the UI. Reservation
//     (SC/ST) is NOT curated here and is not displayed.
//   - PC: name + the districts it covers.
//
// The CURRENT MLA/MP names are NOT stored here — they are filled by the admin-only
// election sync (Wikipedia/ECI) and, for MLAs who are also ministers, prefilled from
// government_officials. ACs/PCs are matched to districts.id by store.NormalizeName,
// and the sync matches winners to seats by normalized constituency NAME.
//
// Source: ECI delimitation of constituencies; Wikipedia "List of constituencies of
// the Tamil Nadu Legislative Assembly".
package constituencydata

// Assembly is one Legislative Assembly constituency (structure only).
type Assembly struct {
	Number      int // official ECI assembly-constituency number (1–234); the TNGIS boundary sync joins geometry on it
	Name        string
	District    string // matched to districts.name at seed time
	Reservation string // not curated; left empty (defaults to GEN, not displayed)
}

// Parliamentary is one Lok Sabha constituency (structure only).
type Parliamentary struct {
	Number    int
	Name      string
	Districts []string
}

// AssemblyConstituencies returns the curated AC structure.
func AssemblyConstituencies() []Assembly { return assemblies }

// ParliamentaryConstituencies returns the curated PC structure.
func ParliamentaryConstituencies() []Parliamentary { return parliamentaries }

// assemblies lists the ACs grouped by their current district. Each AC carries its
// official ECI number (acNumberFor), which the TNGIS boundary sync joins geometry
// on — so the numbers MUST match the TNGIS assembly_constituency_code. Names/
// districts are matched to the WFS by acNumberFor; see that map for the derivation.
var assemblies = buildAssemblies()

func buildAssemblies() []Assembly {
	// district -> ordered AC names within that district.
	byDistrict := []struct {
		District string
		ACs      []string
	}{
		{"Tiruvallur", []string{"Gummidipoondi", "Ponneri", "Tiruttani", "Tiruvallur", "Poonamallee", "Avadi", "Maduravoyal", "Ambattur", "Madavaram"}},
		{"Chennai", []string{"Thiruvottiyur", "Dr. Radhakrishnan Nagar", "Perambur", "Kolathur", "Villivakkam", "Thiru-Vi-Ka Nagar", "Egmore", "Royapuram", "Harbour", "Chepauk-Thiruvallikeni", "Thousand Lights", "Anna Nagar", "Virugampakkam", "Saidapet", "Thiyagarayanagar", "Mylapore", "Velachery", "Sholinganallur"}},
		{"Kancheepuram", []string{"Sriperumbudur", "Alandur", "Kancheepuram", "Uthiramerur"}},
		{"Chengalpattu", []string{"Tambaram", "Pallavaram", "Chengalpattu", "Thiruporur", "Cheyyur", "Madurantakam"}},
		{"Ranipet", []string{"Arcot", "Ranipet", "Arakkonam", "Sholinghur", "Katpadi"}},
		{"Vellore", []string{"Vellore", "Anaicut", "Kilvaithinankuppam", "Gudiyatham"}},
		{"Tirupathur", []string{"Vaniyambadi", "Ambur", "Jolarpet", "Tirupattur"}},
		{"Tiruvannamalai", []string{"Chengam", "Tiruvannamalai", "Kilpennathur", "Kalasapakkam", "Polur", "Arani", "Cheyyar", "Vandavasi"}},
		{"Villupuram", []string{"Gingee", "Mailam", "Tindivanam", "Vanur", "Villupuram", "Vikravandi", "Tirukkoyilur"}},
		{"Kallakurichi", []string{"Ulundurpet", "Rishivandiyam", "Sankarapuram", "Kallakurichi"}},
		{"Cuddalore", []string{"Tittakudi", "Vriddhachalam", "Neyveli", "Panruti", "Cuddalore", "Kurinjipadi", "Bhuvanagiri", "Chidambaram", "Kattumannarkoil"}},
		{"Salem", []string{"Gangavalli", "Attur", "Yercaud", "Omalur", "Mettur", "Edappadi", "Sankari", "Salem West", "Salem North", "Salem South", "Veerapandi"}},
		{"Namakkal", []string{"Rasipuram", "Senthamangalam", "Namakkal", "Paramathi-Velur", "Tiruchengode", "Kumarapalayam"}},
		{"Dharmapuri", []string{"Palacode", "Pennagaram", "Dharmapuri", "Pappireddipatti", "Harur"}},
		{"Krishnagiri", []string{"Uthangarai", "Bargur", "Krishnagiri", "Veppanahalli", "Hosur", "Thalli"}},
		{"Erode", []string{"Anthiyur", "Gobichettipalayam", "Bhavani", "Perundurai", "Bhavanisagar", "Erode East", "Erode West", "Modakkurichi", "Kodumudi"}},
		{"Tiruppur", []string{"Dharapuram", "Kangayam", "Avanashi", "Tiruppur North", "Tiruppur South", "Palladam", "Udumalaipettai", "Madathukulam"}},
		{"Nilgiris", []string{"Udhagamandalam", "Gudalur", "Coonoor"}},
		{"Coimbatore", []string{"Mettuppalayam", "Sulur", "Kavundampalayam", "Coimbatore North", "Thondamuthur", "Coimbatore South", "Singanallur", "Kinathukadavu", "Pollachi", "Valparai"}},
		{"Karur", []string{"Aravakurichi", "Karur", "Krishnarayapuram", "Kulithalai"}},
		{"Tiruchirappalli", []string{"Manapparai", "Srirangam", "Tiruchirappalli West", "Tiruchirappalli East", "Thiruverumbur", "Lalgudi", "Manachanallur", "Musiri", "Thuraiyur"}},
		{"Perambalur", []string{"Kunnam", "Perambalur"}},
		{"Ariyalur", []string{"Ariyalur", "Jayankondam"}},
		{"Pudukkottai", []string{"Gandarvakkottai", "Viralimalai", "Pudukkottai", "Thirumayam", "Alangudi", "Aranthangi"}},
		{"Thanjavur", []string{"Thanjavur", "Orathanadu", "Pattukkottai", "Peravurani", "Thiruvidaimarudur", "Thiruvaiyaru", "Kumbakonam", "Papanasam"}},
		{"Tiruvarur", []string{"Mannargudi", "Thiruthuraipoondi", "Tiruvarur", "Nannilam"}},
		{"Nagapattinam", []string{"Kilvelur", "Nagapattinam", "Vedaranyam"}},
		{"Mayiladuthurai", []string{"Sirkazhi", "Mayiladuthurai", "Poompuhar"}},
		{"Madurai", []string{"Melur", "Madurai East", "Sholavandan", "Madurai North", "Madurai South", "Madurai Central", "Madurai West", "Thiruparankundram", "Thirumangalam", "Usilampatti"}},
		{"Theni", []string{"Andipatti", "Periyakulam", "Bodinayakanur", "Cumbum"}},
		{"Dindigul", []string{"Palani", "Oddanchatram", "Athoor", "Nilakkottai", "Natham", "Dindigul", "Vedasandur"}},
		{"Sivaganga", []string{"Karaikudi", "Tirupattur", "Sivaganga", "Manamadurai"}},
		{"Ramanathapuram", []string{"Tiruvadanai", "Ramanathapuram", "Mudhukulathur", "Paramakudi"}},
		{"Virudhunagar", []string{"Aruppukkottai", "Tiruchuli", "Virudhunagar", "Sattur", "Sivakasi", "Srivilliputhur", "Rajapalayam"}},
		{"Thoothukudi", []string{"Vilathikulam", "Thoothukkudi", "Tiruchendur", "Srivaikuntam", "Ottapidaram", "Kovilpatti"}},
		{"Tenkasi", []string{"Sankarankovil", "Vasudevanallur", "Kadayanallur", "Tenkasi", "Alangulam"}},
		{"Tirunelveli", []string{"Tirunelveli", "Ambasamudram", "Palayamkottai", "Nanguneri", "Radhapuram"}},
		{"Kanniyakumari", []string{"Kanniyakumari", "Nagercoil", "Colachal", "Padmanabhapuram", "Vilavancode", "Killiyoor"}},
	}

	out := make([]Assembly, 0, 235)
	for _, d := range byDistrict {
		for _, name := range d.ACs {
			out = append(out, Assembly{Number: acNumberFor(d.District, name), Name: name, District: d.District})
		}
	}
	return out
}

// acNumberFor returns the official ECI assembly-constituency number for an AC,
// keyed by name. Two ACs share the name "Tirupattur" (Tirupathur and Sivaganga
// districts) so they are disambiguated by district. The numbers are the TNGIS
// assembly_constituency_code values (derived by matching our curated names to the
// TNGIS WFS), so geometry, MLA and accountability all line up on join.
//
// Kodumudi is a legacy compatibility record, not one of the 234 current seats.
// Keep its out-of-band number for existing references and historical renumbering;
// public current-seat lists exclude numbers outside 1–234.
func acNumberFor(district, name string) int {
	if name == "Tirupattur" {
		if district == "Sivaganga" {
			return 185
		}
		return 50 // Tirupathur district
	}
	return acNumbers[name]
}

// acNumbers maps each AC name to its official ECI number (TNGIS
// assembly_constituency_code). "Tirupattur" is handled by acNumberFor (two
// districts share the name). Sourced from the TNGIS WFS assembly_constituency
// layer; do not renumber without re-running the boundary match.
var acNumbers = map[string]int{
	"Gummidipoondi":           1,
	"Ponneri":                 2,
	"Tiruttani":               3,
	"Tiruvallur":              4,
	"Poonamallee":             5,
	"Avadi":                   6,
	"Maduravoyal":             7,
	"Ambattur":                8,
	"Madavaram":               9,
	"Thiruvottiyur":           10,
	"Dr. Radhakrishnan Nagar": 11,
	"Perambur":                12,
	"Kolathur":                13,
	"Villivakkam":             14,
	"Thiru-Vi-Ka Nagar":       15,
	"Egmore":                  16,
	"Royapuram":               17,
	"Harbour":                 18,
	"Chepauk-Thiruvallikeni":  19,
	"Thousand Lights":         20,
	"Anna Nagar":              21,
	"Virugampakkam":           22,
	"Saidapet":                23,
	"Thiyagarayanagar":        24,
	"Mylapore":                25,
	"Velachery":               26,
	"Sholinganallur":          27,
	"Alandur":                 28,
	"Sriperumbudur":           29,
	"Pallavaram":              30,
	"Tambaram":                31,
	"Chengalpattu":            32,
	"Thiruporur":              33,
	"Cheyyur":                 34,
	"Madurantakam":            35,
	"Uthiramerur":             36,
	"Kancheepuram":            37,
	"Arakkonam":               38,
	"Sholinghur":              39,
	"Katpadi":                 40,
	"Ranipet":                 41,
	"Arcot":                   42,
	"Vellore":                 43,
	"Anaicut":                 44,
	"Kilvaithinankuppam":      45,
	"Gudiyatham":              46,
	"Vaniyambadi":             47,
	"Ambur":                   48,
	"Jolarpet":                49,
	"Uthangarai":              51,
	"Bargur":                  52,
	"Krishnagiri":             53,
	"Veppanahalli":            54,
	"Hosur":                   55,
	"Thalli":                  56,
	"Palacode":                57,
	"Pennagaram":              58,
	"Dharmapuri":              59,
	"Pappireddipatti":         60,
	"Harur":                   61,
	"Chengam":                 62,
	"Tiruvannamalai":          63,
	"Kilpennathur":            64,
	"Kalasapakkam":            65,
	"Polur":                   66,
	"Arani":                   67,
	"Cheyyar":                 68,
	"Vandavasi":               69,
	"Gingee":                  70,
	"Mailam":                  71,
	"Tindivanam":              72,
	"Vanur":                   73,
	"Villupuram":              74,
	"Vikravandi":              75,
	"Tirukkoyilur":            76,
	"Ulundurpet":              77,
	"Rishivandiyam":           78,
	"Sankarapuram":            79,
	"Kallakurichi":            80,
	"Gangavalli":              81,
	"Attur":                   82,
	"Yercaud":                 83,
	"Omalur":                  84,
	"Mettur":                  85,
	"Edappadi":                86,
	"Sankari":                 87,
	"Salem West":              88,
	"Salem North":             89,
	"Salem South":             90,
	"Veerapandi":              91,
	"Rasipuram":               92,
	"Senthamangalam":          93,
	"Namakkal":                94,
	"Paramathi-Velur":         95,
	"Tiruchengode":            96,
	"Kumarapalayam":           97,
	"Erode East":              98,
	"Erode West":              99,
	"Modakkurichi":            100,
	"Dharapuram":              101,
	"Kangayam":                102,
	"Perundurai":              103,
	"Bhavani":                 104,
	"Anthiyur":                105,
	"Gobichettipalayam":       106,
	"Bhavanisagar":            107,
	"Udhagamandalam":          108,
	"Gudalur":                 109,
	"Coonoor":                 110,
	"Mettuppalayam":           111,
	"Avanashi":                112,
	"Tiruppur North":          113,
	"Tiruppur South":          114,
	"Palladam":                115,
	"Sulur":                   116,
	"Kavundampalayam":         117,
	"Coimbatore North":        118,
	"Thondamuthur":            119,
	"Coimbatore South":        120,
	"Singanallur":             121,
	"Kinathukadavu":           122,
	"Pollachi":                123,
	"Valparai":                124,
	"Udumalaipettai":          125,
	"Madathukulam":            126,
	"Palani":                  127,
	"Oddanchatram":            128,
	"Athoor":                  129,
	"Nilakkottai":             130,
	"Natham":                  131,
	"Dindigul":                132,
	"Vedasandur":              133,
	"Aravakurichi":            134,
	"Karur":                   135,
	"Krishnarayapuram":        136,
	"Kulithalai":              137,
	"Manapparai":              138,
	"Srirangam":               139,
	"Tiruchirappalli West":    140,
	"Tiruchirappalli East":    141,
	"Thiruverumbur":           142,
	"Lalgudi":                 143,
	"Manachanallur":           144,
	"Musiri":                  145,
	"Thuraiyur":               146,
	"Perambalur":              147,
	"Kunnam":                  148,
	"Ariyalur":                149,
	"Jayankondam":             150,
	"Tittakudi":               151,
	"Vriddhachalam":           152,
	"Neyveli":                 153,
	"Panruti":                 154,
	"Cuddalore":               155,
	"Kurinjipadi":             156,
	"Bhuvanagiri":             157,
	"Chidambaram":             158,
	"Kattumannarkoil":         159,
	"Sirkazhi":                160,
	"Mayiladuthurai":          161,
	"Poompuhar":               162,
	"Nagapattinam":            163,
	"Kilvelur":                164,
	"Vedaranyam":              165,
	"Thiruthuraipoondi":       166,
	"Mannargudi":              167,
	"Tiruvarur":               168,
	"Nannilam":                169,
	"Thiruvidaimarudur":       170,
	"Kumbakonam":              171,
	"Papanasam":               172,
	"Thiruvaiyaru":            173,
	"Thanjavur":               174,
	"Orathanadu":              175,
	"Pattukkottai":            176,
	"Peravurani":              177,
	"Gandarvakkottai":         178,
	"Viralimalai":             179,
	"Pudukkottai":             180,
	"Thirumayam":              181,
	"Alangudi":                182,
	"Aranthangi":              183,
	"Karaikudi":               184,
	"Sivaganga":               186,
	"Manamadurai":             187,
	"Melur":                   188,
	"Madurai East":            189,
	"Sholavandan":             190,
	"Madurai North":           191,
	"Madurai South":           192,
	"Madurai Central":         193,
	"Madurai West":            194,
	"Thiruparankundram":       195,
	"Thirumangalam":           196,
	"Usilampatti":             197,
	"Andipatti":               198,
	"Periyakulam":             199,
	"Bodinayakanur":           200,
	"Cumbum":                  201,
	"Rajapalayam":             202,
	"Srivilliputhur":          203,
	"Sattur":                  204,
	"Sivakasi":                205,
	"Virudhunagar":            206,
	"Aruppukkottai":           207,
	"Tiruchuli":               208,
	"Paramakudi":              209,
	"Tiruvadanai":             210,
	"Ramanathapuram":          211,
	"Mudhukulathur":           212,
	"Vilathikulam":            213,
	"Thoothukkudi":            214,
	"Tiruchendur":             215,
	"Srivaikuntam":            216,
	"Ottapidaram":             217,
	"Kovilpatti":              218,
	"Sankarankovil":           219,
	"Vasudevanallur":          220,
	"Kadayanallur":            221,
	"Tenkasi":                 222,
	"Alangulam":               223,
	"Tirunelveli":             224,
	"Ambasamudram":            225,
	"Palayamkottai":           226,
	"Nanguneri":               227,
	"Radhapuram":              228,
	"Kanniyakumari":           229,
	"Nagercoil":               230,
	"Colachal":                231,
	"Padmanabhapuram":         232,
	"Vilavancode":             233,
	"Killiyoor":               234,
	"Kodumudi":                235, // legacy compatibility record, excluded from current-seat lists
}

// parliamentaries lists the 39 Lok Sabha seats and the districts each covers.
var parliamentaries = []Parliamentary{
	{Number: 1, Name: "Tiruvallur", Districts: []string{"Tiruvallur", "Chennai"}},
	{Number: 2, Name: "Chennai North", Districts: []string{"Chennai", "Tiruvallur"}},
	{Number: 3, Name: "Chennai South", Districts: []string{"Chennai"}},
	{Number: 4, Name: "Chennai Central", Districts: []string{"Chennai"}},
	{Number: 5, Name: "Sriperumbudur", Districts: []string{"Kancheepuram", "Chengalpattu", "Tiruvallur"}},
	{Number: 6, Name: "Kancheepuram", Districts: []string{"Chengalpattu", "Kancheepuram"}},
	{Number: 7, Name: "Arakkonam", Districts: []string{"Ranipet", "Vellore", "Tiruvallur"}},
	{Number: 8, Name: "Vellore", Districts: []string{"Vellore", "Ranipet", "Tirupathur"}},
	{Number: 9, Name: "Krishnagiri", Districts: []string{"Krishnagiri", "Dharmapuri"}},
	{Number: 10, Name: "Dharmapuri", Districts: []string{"Dharmapuri", "Tiruvannamalai"}},
	{Number: 11, Name: "Tiruvannamalai", Districts: []string{"Tiruvannamalai"}},
	{Number: 12, Name: "Arani", Districts: []string{"Tiruvannamalai", "Ranipet"}},
	{Number: 13, Name: "Villupuram", Districts: []string{"Villupuram", "Kallakurichi"}},
	{Number: 14, Name: "Kallakurichi", Districts: []string{"Kallakurichi", "Villupuram"}},
	{Number: 15, Name: "Salem", Districts: []string{"Salem"}},
	{Number: 16, Name: "Namakkal", Districts: []string{"Namakkal"}},
	{Number: 17, Name: "Erode", Districts: []string{"Erode"}},
	{Number: 18, Name: "Tiruppur", Districts: []string{"Tiruppur", "Coimbatore"}},
	{Number: 19, Name: "Nilgiris", Districts: []string{"Nilgiris", "Coimbatore", "Erode"}},
	{Number: 20, Name: "Coimbatore", Districts: []string{"Coimbatore"}},
	{Number: 21, Name: "Pollachi", Districts: []string{"Coimbatore", "Tiruppur"}},
	{Number: 22, Name: "Dindigul", Districts: []string{"Dindigul", "Tiruppur"}},
	{Number: 23, Name: "Karur", Districts: []string{"Karur", "Tiruchirappalli", "Namakkal"}},
	{Number: 24, Name: "Tiruchirappalli", Districts: []string{"Tiruchirappalli"}},
	{Number: 25, Name: "Perambalur", Districts: []string{"Perambalur", "Ariyalur", "Cuddalore"}},
	{Number: 26, Name: "Cuddalore", Districts: []string{"Cuddalore"}},
	{Number: 27, Name: "Chidambaram", Districts: []string{"Cuddalore", "Mayiladuthurai", "Nagapattinam"}},
	{Number: 28, Name: "Mayiladuthurai", Districts: []string{"Mayiladuthurai", "Nagapattinam", "Thanjavur"}},
	{Number: 29, Name: "Nagapattinam", Districts: []string{"Nagapattinam", "Tiruvarur"}},
	{Number: 30, Name: "Thanjavur", Districts: []string{"Thanjavur"}},
	{Number: 31, Name: "Sivaganga", Districts: []string{"Sivaganga", "Pudukkottai"}},
	{Number: 32, Name: "Madurai", Districts: []string{"Madurai"}},
	{Number: 33, Name: "Theni", Districts: []string{"Theni", "Dindigul"}},
	{Number: 34, Name: "Virudhunagar", Districts: []string{"Virudhunagar", "Ramanathapuram"}},
	{Number: 35, Name: "Ramanathapuram", Districts: []string{"Ramanathapuram", "Sivaganga"}},
	{Number: 36, Name: "Thoothukudi", Districts: []string{"Thoothukudi", "Tirunelveli"}},
	{Number: 37, Name: "Tenkasi", Districts: []string{"Tenkasi", "Tirunelveli"}},
	{Number: 38, Name: "Tirunelveli", Districts: []string{"Tirunelveli"}},
	{Number: 39, Name: "Kanniyakumari", Districts: []string{"Kanniyakumari", "Tirunelveli"}},
}
