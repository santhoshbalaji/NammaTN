package deptdata

// Official Tamil names of the departments, as the Government of Tamil Nadu
// writes them; the URL on each line is where the name was read (16 December
// 2026). Most are the title on the cover of the department's own Tamil Policy
// Note. A name that no government source gives stays out of this map, and the
// app then shows the English name. Never translate one here.
var tamilNames = map[string]struct{ name, source string }{
	"revenue-disaster-management": {"வருவாய் மற்றும் பேரிடர் மேலாண்மைத் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/revenue_t_pn_2026_27.pdf"},
	"public":                      {"பொதுத்துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/public_t_pn_2026_27.pdf"},
	"rural-development":           {"ஊரக வளர்ச்சி மற்றும் ஊராட்சித் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/rd_t_pn_2026_27.pdf"},
	"municipal-admin":             {"நகராட்சி நிருவாகம் மற்றும் குடிநீர் வழங்கல் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/maws_t_pn_2026_27.pdf"},
	"finance":                     {"நிதித்துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/finance_t_pn_2026_27.pdf"},
	"commercial-taxes":            {"வணிகவரி மற்றும் பதிவுத்துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/ctax_t_pn_2025_26.pdf"},
	"planning":                    {"திட்டம் மற்றும் வளர்ச்சித் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/pd_t_pn_2026_27.pdf"},
	"cooperation-food":            {"கூட்டுறவு, உணவு மற்றும் நுகர்வோர் பாதுகாப்புத் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/coop_t_pn_2026_27.pdf"},
	"home":                        {"உள், மதுவிலக்கு மற்றும் ஆயத்தீர்வைத் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/prohexc_t_pn_2026_27.pdf"},
	"law":                         {"சட்டத் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/law_t_pn_2026_27.pdf"},
	"school-education":            {"பள்ளிக் கல்வித் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/sedu_t_pn_2026_27.pdf"},
	"higher-education":            {"உயர் கல்வித் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/hedu_t_pn_2026_27.pdf"},
	"tamil-development":           {"தமிழ் வளர்ச்சி மற்றும் செய்தித் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/tamildev_t_pn_2026_27.pdf"},
	"health":                      {"மருத்துவம் மற்றும் மக்கள் நல்வாழ்வுத் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/hfw_t_pn_2026_27.pdf"},
	"differently-abled":           {"மாற்றுத்திறனாளிகள் நலத்துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/wdap_t_pn_2026_27.pdf"},
	"social-welfare":              {"சமூக நலன் மற்றும் மகளிர் உரிமைத் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/swwe_t_pn_2026_27.pdf"},
	"adi-dravidar":                {"ஆதி திராவிடர் மற்றும் பழங்குடியினர் நலத்துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/adtw_t_pn_2025_26.pdf"},
	"bc-mbc":                      {"பிற்படுத்தப்பட்டோர், மிகப்பிற்படுத்தப்பட்டோர் மற்றும் சிறுபான்மையினர் நலத்துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/bcmbc_t_pn_2026_27.pdf"},
	"labour":                      {"தொழிலாளர் நலன் மற்றும் திறன் மேம்பாட்டுத் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/lwsd_t_pn_2026_27.pdf"},
	"public-works":                {"பொதுப்பணித் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/pwd_t_pn_2026_27.pdf"},
	"highways":                    {"நெடுஞ்சாலைகள் மற்றும் சிறு துறைமுகங்கள் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/hw_t_pn_2026_27.pdf"},
	"energy":                      {"எரிசக்தித் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/energy_t_pn_2026_27.pdf"},
	"housing-urban":               {"வீட்டுவசதி மற்றும் நகர்ப்புற வளர்ச்சித் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/hud_t_pn_2026_27.pdf"},
	"transport":                   {"போக்குவரத்துத் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/transport_t_pn_2026_27.pdf"},
	"agriculture":                 {"வேளாண்மை–உழவர் நலத்துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/agri_t_pn_2026_27.pdf"},
	"animal-husbandry":            {"கால்நடை பராமரிப்பு, பால்வளம், மீன்வளம் மற்றும் மீனவர் நலத்துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/ah_t_pn_2026_27.pdf"},
	"environment-forests":         {"சுற்றுச்சூழல், காலநிலை மாற்றம் மற்றும் வனத்துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/ecc_t_pn_2026_27.pdf"},
	"industries":                  {"தொழில், முதலீட்டு ஊக்குவிப்பு மற்றும் வர்த்தகத் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/ind_t_pn_2026_27.pdf"},
	"msme":                        {"குறு, சிறு மற்றும் நடுத்தரத் தொழில் நிறுவனங்கள் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/msme_t_pn_2026_27.pdf"},
	"it":                          {"செயற்கை நுண்ணறிவு, தகவல் தொழில்நுட்பவியல் மற்றும் டிஜிட்டல் சேவைகள் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/it_t_pn_2026_27.pdf"},
	"handlooms":                   {"கைத்தறி, கைத்திறன், துணிநூல் மற்றும் கதர்த் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/hhtk_t_pn_2026_27.pdf"},
	"tourism-culture":             {"சுற்றுலா, பண்பாடு மற்றும் சிறப்பு முயற்சிகள் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/tourism_t_pn_2026_27.pdf"},
	"hr-ce":                       {"இந்து சமய அறநிலையத்துறை", "https://hrce.tn.gov.in/hrcehome/index.php"},
	"youth-sports":                {"இளைஞர் நலன் மற்றும் விளையாட்டு மேம்பாட்டுத் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/ywsd_t_pn_2026_27.pdf"},
	"water-resources":             {"நீர்வளத்துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/wrd_t_pn_2026_27.pdf"},
	"fisheries":                   {"மீன்வளம் மற்றும் மீனவர் நலத்துறை", "https://fisheries.tn.gov.in/pages/language/TA"},
	"hr-management":               {"மனிதவள மேலாண்மைத் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/hrm_t_pn_2026_27.pdf"},
	"special-programme":           {"சிறப்புத் திட்டச் செயலாக்கத் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/spi_t_pn_2026_27.pdf"},
	"natural-resources":           {"இயற்கை வளங்கள் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/nrd_t_pn_2026_27.pdf"},
	"social-justice":              {"சமூக நீதித்துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/sj_t_pn_2026_27.pdf"},
	"social-reforms":              {"சமூக சீர்திருத்தத் துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/Telephone_Directory_2025.pdf"},
	"mudhalvarin-mugavari":        {"முதல்வரின் முகவரி துறை", "https://cms.tn.gov.in/cms_migrated/document/docfiles/Telephone_Directory_2025.pdf"},
	"legislative-assembly":        {"சட்டமன்றப் பேரவைச் செயலகம்", "https://assembly.tn.gov.in/tamil/office/t_contact.php"},
}

func init() {
	for i := range departments {
		t := tamilNames[departments[i].Slug]
		departments[i].NameLocal, departments[i].NameLocalSource = t.name, t.source
	}
}
