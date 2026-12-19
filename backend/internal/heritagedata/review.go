package heritagedata

// ReferenceReview records what was checked; a source retrieval is not a live
// closure, weather or ticket-availability check.
type ReferenceReview struct{ SourceURL, CheckedOn, Scope string }

func ReviewFor(slug string) ReferenceReview {
	if url, ok := reviewedSiteSources[slug]; ok {
		return ReferenceReview{url, "2026-10-13", "Site reference checked. Historical text remains curated; current access and closures require confirmation with the site."}
	}
	return ReferenceReview{}
}

var reviewedSiteSources = map[string]string{
	"shore-temple-mamallapuram":           "https://www.tamilnadutourism.tn.gov.in/destinations/mamallapuram-shore-temple",
	"arjunas-penance-mamallapuram":        "https://www.tamilnadutourism.tn.gov.in/destinations/arjunas-penance",
	"kailasanathar-temple-kanchipuram":    "https://www.tamilnadutourism.tn.gov.in/destinations/kailasanathar-temple",
	"ekambareswarar-temple-kanchipuram":   "https://www.tamilnadutourism.tn.gov.in/destinations/sri-ekambareswarar-temple",
	"rockfort-tiruchirappalli":            "https://www.tamilnadutourism.tn.gov.in/destinations/tiruchirappalli-rockfort-temple",
	"brihadisvara-temple-thanjavur":       "https://whc.unesco.org/en/list/250/",
	"gangaikonda-cholapuram":              "https://www.tamilnadutourism.tn.gov.in/destinations/gangaikonda-cholapuram",
	"airavatesvara-temple-darasuram":      "https://www.tamilnadutourism.tn.gov.in/destinations/airavatesvara-temple",
	"meenakshi-amman-temple-madurai":      "https://www.tamilnadutourism.tn.gov.in/destinations/meenakshi-amman-temple",
	"ramanathaswamy-temple-rameswaram":    "https://www.tamilnadutourism.tn.gov.in/destinations/rameswaram-temple",
	"vettuvan-koil-kazhugumalai":          "https://www.tamilnadutourism.tn.gov.in/destinations/kalugumalai",
	"srivilliputhur-andal-temple":         "https://www.tamilnadutourism.tn.gov.in/destinations/srivilliputhur-andal-temple",
	"alagar-koyil":                        "https://www.tamilnadutourism.tn.gov.in/destinations/alagar-kovil-madurai",
	"chitharal-jain-monuments":            "https://www.tamilnadutourism.tn.gov.in/destinations/chitharal-jain-rock-cut-temple",
	"thirumalai-nayakkar-mahal":           "https://www.tamilnadutourism.tn.gov.in/destinations/thirumalai-nayakar-mahal",
	"gingee-fort":                         "https://whc.unesco.org/en/list/1739/",
	"vellore-fort":                        "https://www.tamilnadutourism.tn.gov.in/destinations/vellore-fort",
	"sankagiri-fort":                      "https://www.tamilnadutourism.tn.gov.in/destinations/sankagiri-fort",
	"padmanabhapuram-palace":              "https://www.tamilnadutourism.tn.gov.in/destinations/padmanabhapuram-palace",
	"palani-murugan-temple":               "https://www.tamilnadutourism.tn.gov.in/destinations/arulmigu-dhandayuthapani-swamy-temple-palani",
	"fort-st-george-chennai":              "https://www.tamilnadutourism.tn.gov.in/destinations/fort-st-george",
	"government-museum-egmore":            "https://www.tamilnadutourism.tn.gov.in/destinations/government-museum-chennai",
	"santhome-basilica":                   "https://www.tamilnadutourism.tn.gov.in/destinations/santhome-cathedral-and-basilica",
	"nilgiri-mountain-railway":            "https://www.tamilnadutourism.tn.gov.in/destinations/the-nilgiri-mountain-railway",
	"velankanni-basilica":                 "https://www.tamilnadutourism.tn.gov.in/destinations/velankanni",
	"nagore-dargah":                       "https://www.tamilnadutourism.tn.gov.in/destinations/nagore",
	"our-lady-of-snows-thoothukudi":       "https://www.tamilnadutourism.tn.gov.in/destinations/our-lady-of-snows-shrine-basilica",
	"pamban-bridge":                       "https://www.pib.gov.in/PressReleasePage.aspx?PRID=2119551&lang=2&reg=48",
	"vedanthangal-bird-sanctuary":         "https://www.tamilnadutourism.tn.gov.in/destinations/vedanthangal-bird-sanctuary",
	"vivekananda-rock-memorial":           "https://www.tamilnadutourism.tn.gov.in/destinations/vivekananda-rock-memorial",
	"gandhi-memorial-museum-madurai":      "https://www.tamilnadutourism.tn.gov.in/destinations/gandhi-memorial-museum",
	"marina-beach-chennai":                "https://www.tamilnadutourism.tn.gov.in/destinations/marina-beach",
	"mukurthi-national-park":              "https://www.tamilnadutourism.tn.gov.in/destinations/mukurthi-national-park",
	"doddabetta-peak":                     "https://www.tamilnadutourism.tn.gov.in/destinations/doddabetta-ooty",
	"kalakkad-mundanthurai-tiger-reserve": "https://www.tamilnadutourism.tn.gov.in/destinations/kalakad-mundanthurai-tiger-reserve",
	"anamalai-tiger-reserve":              "https://www.tamilnadutourism.tn.gov.in/destinations/anamalai-tiger-reserve",
	"point-calimere-sanctuary":            "https://www.tamilnadutourism.tn.gov.in/destinations/point-calimere-sanctuary",
	"gulf-of-mannar-marine-park":          "https://www.tamilnadutourism.tn.gov.in/destinations/gulf-of-mannar-marine-national-park",
	"courtallam-falls":                    "https://www.tamilnadutourism.tn.gov.in/destinations/coutrallam-waterfalls",
	"hogenakkal-falls":                    "https://www.tamilnadutourism.tn.gov.in/destinations/hogenakkal-waterfalls",
	"kolli-hills":                         "https://www.tamilnadutourism.tn.gov.in/destinations/kolli-hills",
	"kalvarayan-hills":                    "https://www.tamilnadutourism.tn.gov.in/destinations/kalvarayan-hills",
	"keeladi-excavation-site":             "https://www.keeladimuseum.tn.gov.in/about-us",
	"vainu-bappu-observatory":             "https://www.iiap.res.in/outreach/visit-us/visiting-vbo/",
}
