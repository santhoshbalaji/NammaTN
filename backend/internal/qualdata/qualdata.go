// Package qualdata is the one list of qualifications that the jobs, the exams
// and the schemes share: how far someone studied, in which subject, and the
// courses, certificates and licences that official notices ask for. A rule
// names its codes; the questions offer the same codes as answers.
//
// Codes are stored with the job readings in the database: one may be added,
// never renamed or reused.
package qualdata

import (
	bd "nammatn/backend/internal/benefitdata"
)

// Levels, the lowest first. They are the answers to benefitdata.Passed.
var Levels = []string{"below8", "8", "10", "iti", "12", "diploma", "degree", "pg", "phd"}

// Question keys.
const (
	QPassed = "passed"
	QUG     = "ug"
	QPG     = "pg"
	QPhD    = "phd"
	// QSpeciality is asked of doctors: what an MD, MS, DNB or diploma is in.
	QSpeciality = "speciality"
	QTraining   = "training"
	QYears      = "years"
)

// Field groups subjects, and courses, in a long list.
type Field struct {
	Key  string  `json:"key"`
	Name bd.Text `json:"name"`
}

// Subject is what a degree was in.
type Subject struct {
	Code  string
	Field string
	Name  bd.Text
	UG    bool // offered as a first degree
	PG    bool // offered as a postgraduate degree, and as the subject of a doctorate
	// Gives are the courses that someone with this degree also has.
	Gives []string
}

// Course is a diploma, certificate or licence besides the degree.
type Course struct {
	Code  string
	Field string
	Name  bd.Text
}

func t(en, ta string) bd.Text { return bd.Text{En: en, Ta: ta} }

var fields = []Field{
	{"computer", t("Computers", "கணினி")},
	{"engineering", t("Engineering", "பொறியியல்")},
	{"commerce", t("Commerce and business", "வணிகவியல், மேலாண்மை")},
	{"arts", t("Arts and languages", "கலை, மொழி")},
	{"social", t("Society and law", "சமூகம், சட்டம்")},
	{"science", t("Science", "அறிவியல்")},
	{"medical", t("Medicine and health", "மருத்துவம், சுகாதாரம்")},
	{"land", t("Farming, animals, forest and fish", "வேளாண்மை, கால்நடை, வனம், மீன்வளம்")},
	{"teaching", t("Teaching and libraries", "ஆசிரியர், நூலகம்")},
	{"office", t("Office and driving", "அலுவலகம், ஓட்டுநர்")},
	{"trade", t("ITI trades", "ITI தொழிற்பிரிவுகள்")},
	{"other", t("Other", "பிற")},
}

func both(code, field, en, ta string, gives ...string) Subject {
	return Subject{Code: code, Field: field, Name: t(en, ta), UG: true, PG: true, Gives: gives}
}
func first(code, field, en, ta string, gives ...string) Subject {
	return Subject{Code: code, Field: field, Name: t(en, ta), UG: true, Gives: gives}
}
func post(code, field, en, ta string) Subject {
	return Subject{Code: code, Field: field, Name: t(en, ta), PG: true}
}

var subjects = []Subject{
	both("computer", "computer", "Computer science, IT or applications (B.Sc., BCA, M.Sc., MCA)", "கணினி அறிவியல், IT, கணினிப் பயன்பாடு (B.Sc., BCA, M.Sc., MCA)"),
	both("cse", "computer", "Computer, IT, AI or data science engineering (B.E., B.Tech, M.E.)", "கணினி, IT, AI, தரவு அறிவியல் பொறியியல் (B.E., B.Tech, M.E.)"),

	both("civil", "engineering", "Civil engineering", "கட்டடப் பொறியியல் (Civil)"),
	both("mechanical", "engineering", "Mechanical engineering", "இயந்திரப் பொறியியல் (Mechanical)"),
	both("eee", "engineering", "Electrical or electrical and electronics engineering (EEE)", "மின், மின்னணுப் பொறியியல் (EEE)"),
	both("ece", "engineering", "Electronics and communication engineering (ECE)", "மின்னணு, தகவல் தொடர்புப் பொறியியல் (ECE)"),
	both("instrumentation", "engineering", "Instrumentation and control engineering (EIE, ICE)", "கருவியியல், கட்டுப்பாட்டுப் பொறியியல் (EIE, ICE)"),
	both("production", "engineering", "Production, manufacturing or industrial engineering", "உற்பத்தி, தொழிலகப் பொறியியல்"),
	both("mechatronics", "engineering", "Mechatronics, robotics or automation", "மெக்கட்ரானிக்ஸ், ரோபாட்டிக்ஸ், தானியங்கித் தொழில்நுட்பம்"),
	both("architecture", "engineering", "Architecture (B.Arch, M.Arch)", "கட்டடக்கலை (B.Arch, M.Arch)"),
	both("planning", "engineering", "Town or regional planning (B.Plan, M.Plan)", "நகர், மண்டலத் திட்டமிடல் (B.Plan, M.Plan)"),
	both("automobile", "engineering", "Automobile engineering", "தானியங்கிப் பொறியியல் (Automobile)"),
	both("chemical-eng", "engineering", "Chemical or petrochemical engineering", "வேதி, பெட்ரோ வேதிப் பொறியியல் (Chemical)"),
	both("biomedical", "engineering", "Biomedical engineering", "உயிர்மருத்துவப் பொறியியல்"),
	both("environmental-eng", "engineering", "Environmental or public health engineering", "சுற்றுச்சூழல், பொதுச் சுகாதாரப் பொறியியல்"),
	both("textile", "engineering", "Textile, apparel or fashion technology, handloom", "ஜவுளி, ஆடை, ஃபேஷன் தொழில்நுட்பம், கைத்தறி"),
	both("mining", "engineering", "Mining engineering", "சுரங்கப் பொறியியல்"),
	both("metallurgy", "engineering", "Metallurgy or materials engineering", "உலோகவியல், பொருளறிவியல் பொறியியல்"),
	both("fire-safety", "engineering", "Fire or industrial safety engineering", "தீயணைப்பு, தொழிலகப் பாதுகாப்புப் பொறியியல்"),
	both("aeronautical", "engineering", "Aeronautical or aerospace engineering", "வானூர்திப் பொறியியல்"),
	both("marine-eng", "engineering", "Marine engineering or nautical science", "கப்பல் பொறியியல், கடல்சார் அறிவியல்"),
	both("printing", "engineering", "Printing technology", "அச்சுத் தொழில்நுட்பம்"),
	both("agri-eng", "engineering", "Agricultural or irrigation engineering", "வேளாண், நீர்ப்பாசனப் பொறியியல்"),
	both("other-eng", "engineering", "Another engineering degree", "பிற பொறியியல் பட்டம்"),

	both("commerce", "commerce", "Commerce (B.Com., M.Com.)", "வணிகவியல் (B.Com., M.Com.)"),
	both("business", "commerce", "Business administration (BBA, MBA)", "வணிக மேலாண்மை (BBA, MBA)"),
	both("cooperation", "commerce", "Co-operation", "கூட்டுறவு"),
	post("hr", "commerce", "Personnel management or labour studies", "பணியாளர் மேலாண்மை, தொழிலாளர் கல்வி"),
	both("economics", "commerce", "Economics", "பொருளியல்"),
	both("statistics", "commerce", "Statistics, pure or applied", "புள்ளியியல்"),
	both("operations-research", "commerce", "Operations research or econometrics", "செயல்முறை ஆராய்ச்சி, பொருளாதார அளவையியல்"),
	both("tourism", "commerce", "Tourism or hotel management", "சுற்றுலா, விடுதி மேலாண்மை"),

	both("tamil", "arts", "Tamil", "தமிழ்"),
	both("english", "arts", "English", "ஆங்கிலம்"),
	both("history", "arts", "History", "வரலாறு"),
	both("archaeology", "arts", "Archaeology or epigraphy", "தொல்லியல், கல்வெட்டியல்"),
	both("hindi", "arts", "Hindi", "இந்தி"),
	both("sanskrit", "arts", "Sanskrit", "சமஸ்கிருதம்"),
	both("telugu", "arts", "Telugu", "தெலுங்கு"),
	both("malayalam", "arts", "Malayalam", "மலையாளம்"),
	both("kannada", "arts", "Kannada", "கன்னடம்"),
	both("urdu-arabic", "arts", "Urdu, Arabic or Persian", "உருது, அரபு, பாரசீகம்"),
	both("linguistics", "arts", "Linguistics or translation", "மொழியியல், மொழிபெயர்ப்பு"),
	both("journalism", "arts", "Journalism, mass communication or visual communication", "இதழியல், மக்கள் தொடர்பு, காட்சித் தொடர்பியல்"),
	both("fine-arts", "arts", "Drawing, painting, sculpture or design", "ஓவியம், சிற்பம், வடிவமைப்பு"),
	both("music", "arts", "Music or dance", "இசை, நடனம்"),
	both("other-arts", "arts", "Another arts degree", "பிற கலைப் பட்டம்"),

	both("social-work", "social", "Social work (BSW, MSW)", "சமூகப்பணி (BSW, MSW)"),
	both("sociology", "social", "Sociology", "சமூகவியல்"),
	both("psychology", "social", "Psychology or counselling", "உளவியல், ஆற்றுப்படுத்தல்"),
	both("criminology", "social", "Criminology", "குற்றவியல்"),
	both("public-admin", "social", "Public administration", "பொது நிர்வாகம்"),
	both("political-science", "social", "Political science or international relations", "அரசியல் அறிவியல், பன்னாட்டு உறவுகள்"),
	both("anthropology", "social", "Anthropology", "மானிடவியல்"),
	both("philosophy", "social", "Philosophy", "மெய்யியல்"),
	both("defence-studies", "social", "Defence or strategic studies", "பாதுகாப்பு, உத்திசார் கல்வி"),
	both("population", "social", "Population studies or demography", "மக்கள்தொகைக் கல்வி"),
	both("rural-development", "social", "Rural development or extension", "ஊரக வளர்ச்சி, விரிவாக்கக் கல்வி"),
	both("law", "social", "Law (LL.B., B.L., LL.M.)", "சட்டம் (LL.B., B.L., LL.M.)"),

	both("mathematics", "science", "Mathematics", "கணிதம்"),
	both("physics", "science", "Physics", "இயற்பியல்"),
	both("chemistry", "science", "Chemistry", "வேதியியல்"),
	both("electronics", "science", "Electronics (B.Sc., M.Sc.)", "மின்னணுவியல் (B.Sc., M.Sc.)"),
	both("botany", "science", "Botany or plant biology", "தாவரவியல்"),
	both("zoology", "science", "Zoology", "விலங்கியல்"),
	both("microbiology", "science", "Microbiology", "நுண்ணுயிரியல்"),
	both("biochemistry", "science", "Biochemistry", "உயிர்வேதியியல்"),
	both("biotechnology", "science", "Biotechnology or life sciences", "உயிரித் தொழில்நுட்பம், உயிர் அறிவியல்"),
	both("environment", "science", "Environmental science", "சுற்றுச்சூழல் அறிவியல்"),
	post("wildlife", "science", "Wildlife biology, ecology or biodiversity", "வனவிலங்கு உயிரியல், சூழலியல், பல்லுயிர்"),
	post("marine", "science", "Marine biology or oceanography", "கடல் உயிரியல், கடலியல்"),
	both("geology", "science", "Geology", "நிலவியல்"),
	both("geography", "science", "Geography or GIS", "புவியியல், GIS"),
	both("home-science", "science", "Home science, nutrition or dietetics", "மனையியல், உணவு, ஊட்டச்சத்து"),
	both("child-development", "science", "Child or human development", "குழந்தை வளர்ச்சி, மனித மேம்பாடு"),
	both("other-science", "science", "Another science degree", "பிற அறிவியல் பட்டம்"),

	first("mbbs", "medical", "MBBS", "MBBS"),
	post("medicine-pg", "medical", "MD, MS or DNB (modern medicine)", "MD, MS, DNB (நவீன மருத்துவம்)"),
	post("medicine-super", "medical", "DM or M.Ch. (super speciality)", "DM, M.Ch. (உயர் சிறப்பு மருத்துவம்)"),
	both("dental", "medical", "Dental surgery (BDS, MDS)", "பல் மருத்துவம் (BDS, MDS)"),
	both("siddha", "medical", "Siddha (BSMS, MD Siddha)", "சித்த மருத்துவம் (BSMS, MD சித்தா)"),
	both("ayurveda", "medical", "Ayurveda (BAMS)", "ஆயுர்வேதம் (BAMS)"),
	both("unani", "medical", "Unani (BUMS)", "யுனானி (BUMS)"),
	both("homoeopathy", "medical", "Homoeopathy (BHMS)", "ஓமியோபதி (BHMS)"),
	both("naturopathy", "medical", "Yoga and naturopathy (BNYS)", "யோகா, இயற்கை மருத்துவம் (BNYS)"),
	both("nursing", "medical", "Nursing (B.Sc., M.Sc.)", "செவிலியம் (B.Sc., M.Sc.)", "nurse"),
	both("pharmacy", "medical", "Pharmacy (B.Pharm., Pharm.D.)", "மருந்தியல் (B.Pharm., Pharm.D.)", "pharmacy"),
	both("physiotherapy", "medical", "Physiotherapy (BPT, MPT)", "இயன்முறை சிகிச்சை (BPT, MPT)"),
	both("occupational-therapy", "medical", "Occupational therapy (BOT, MOT)", "தொழில்முறை சிகிச்சை (BOT, MOT)"),
	both("lab-technology", "medical", "Medical laboratory technology (B.Sc. MLT)", "மருத்துவ ஆய்வக நுட்பம் (B.Sc. MLT)", "dmlt"),
	both("radiology", "medical", "Radiology or imaging (B.Sc.)", "கதிரியக்கம் (B.Sc.)", "radiology"),
	post("medical-physics", "medical", "Medical or radiological physics", "மருத்துவ இயற்பியல், கதிரியக்க இயற்பியல்"),
	both("physician-assistant", "medical", "Physician assistant (B.Sc.)", "மருத்துவர் உதவியாளர் (B.Sc. Physician Assistant)"),
	both("optometry", "medical", "Optometry", "பார்வை அளவியல் (Optometry)", "ophthalmic"),
	both("speech", "medical", "Audiology and speech therapy (BASLP)", "செவித்திறன், பேச்சுப் பயிற்சி (BASLP)"),
	post("public-health", "medical", "Public health or hospital administration", "பொதுச் சுகாதாரம், மருத்துவமனை நிர்வாகம்"),
	both("other-medical", "medical", "Another health degree", "பிற சுகாதாரப் பட்டம்"),

	both("agriculture", "land", "Agriculture", "வேளாண்மை"),
	both("horticulture", "land", "Horticulture", "தோட்டக்கலை"),
	both("forestry", "land", "Forestry", "வனவியல்"),
	both("veterinary", "land", "Veterinary science", "கால்நடை மருத்துவம்"),
	both("fisheries", "land", "Fisheries science", "மீன்வள அறிவியல்"),
	both("food", "land", "Food or dairy technology", "உணவு, பால்வளத் தொழில்நுட்பம்"),

	both("physical-education", "teaching", "Physical education (B.P.Ed., M.P.Ed.)", "உடற்கல்வி (B.P.Ed., M.P.Ed.)"),
	post("education", "teaching", "Education (M.Ed., M.A. Education)", "கல்வியியல் (M.Ed., M.A. Education)"),
	both("library", "teaching", "Library science", "நூலக அறிவியல்"),
	both("special-education", "teaching", "Special education", "சிறப்புக் கல்வி"),

	both("other", "other", "Another degree", "பிற பட்டம்"),
}

var courses = []Course{
	{"dmlt", "medical", t("Medical laboratory technology, 2 year diploma (DMLT)", "மருத்துவ ஆய்வக நுட்பம், 2 ஆண்டு டிப்ளோமா (DMLT)")},
	{"cmlt", "medical", t("Medical laboratory technology, 1 year certificate (CMLT)", "மருத்துவ ஆய்வக நுட்பம், 1 ஆண்டு சான்றிதழ் (CMLT)")},
	{"nurse", "medical", t("Nursing diploma or degree (GNM, B.Sc.)", "செவிலியர் டிப்ளோமா அல்லது பட்டம் (GNM, B.Sc.)")},
	{"anm", "medical", t("Health worker (female) or ANM course", "சுகாதாரப் பணியாளர் (பெண்) அல்லது ANM பயிற்சி")},
	{"health-inspector", "medical", t("Health worker (male), health inspector or sanitary inspector course", "சுகாதாரப் பணியாளர் (ஆண்), சுகாதார ஆய்வாளர், துப்புரவு ஆய்வாளர் பயிற்சி")},
	{"pharmacy", "medical", t("Pharmacy diploma or degree (D.Pharm., B.Pharm.)", "மருந்தியல் டிப்ளோமா அல்லது பட்டம் (D.Pharm., B.Pharm.)")},
	{"ism-pharmacy", "medical", t("Integrated pharmacy diploma (Siddha, AYUSH)", "ஒருங்கிணைந்த மருந்தியல் டிப்ளோமா (சித்தா, ஆயுஷ்)")},
	{"homoeo-pharmacy", "medical", t("Homoeopathy pharmacy diploma", "ஓமியோபதி மருந்தியல் டிப்ளோமா")},
	{"ism-nursing", "medical", t("Nursing therapy diploma (Siddha, AYUSH)", "செவிலியர் சிகிச்சை டிப்ளோமா (சித்தா, ஆயுஷ்)")},
	{"radiology", "medical", t("Radiology or radiography diploma (DRDT)", "கதிரியக்க டிப்ளோமா (DRDT)")},
	{"ophthalmic", "medical", t("Ophthalmic assistant diploma", "கண் மருத்துவ உதவியாளர் டிப்ளோமா")},
	{"theatre", "medical", t("Operation theatre or anaesthesia technician course", "அறுவை அரங்கு, மயக்கவியல் நுட்பநர் பயிற்சி")},
	{"radiotherapy-course", "medical", t("Radiotherapy technology diploma", "கதிரியக்க சிகிச்சை நுட்ப டிப்ளோமா")},
	{"dialysis", "medical", t("Dialysis technician course", "டயாலிசிஸ் நுட்பநர் பயிற்சி")},
	{"eeg", "medical", t("EEG or EMG technician course", "EEG, EMG நுட்பநர் பயிற்சி")},
	{"plaster", "medical", t("Plaster technician or orthopaedic technician course", "மாவுக்கட்டு, எலும்பியல் நுட்பநர் பயிற்சி")},
	{"audiometry", "medical", t("Audiometry, hearing or speech course", "செவித்திறன், பேச்சுப் பயிற்சிப் படிப்பு")},
	{"cardiac", "medical", t("ECG or echo technician course", "ECG, எக்கோ நுட்பநர் பயிற்சி")},
	{"medical-diploma", "medical", t("Postgraduate diploma of a doctor (DGO, DCH, DA, D.Ortho)", "மருத்துவரின் முதுநிலை டிப்ளோமா (DGO, DCH, DA, D.Ortho)")},
	{"dental-course", "medical", t("Dental hygienist course", "பல் சுகாதாரப் பயிற்சி")},
	{"dental-mechanic", "medical", t("Dental mechanic course", "பல் நுட்பநர் (Dental Mechanic) பயிற்சி")},
	{"nursing-assistant", "medical", t("Nursing assistant or first aid course", "செவிலிய உதவியாளர், முதலுதவிப் பயிற்சி")},

	{"dip-civil", "engineering", t("Diploma in civil engineering", "கட்டடப் பொறியியல் டிப்ளோமா")},
	{"dip-mechanical", "engineering", t("Diploma in mechanical engineering", "இயந்திரப் பொறியியல் டிப்ளோமா")},
	{"dip-automobile", "engineering", t("Diploma in automobile engineering", "தானியங்கிப் பொறியியல் டிப்ளோமா")},
	{"dip-production", "engineering", t("Diploma in production, manufacturing or industrial engineering", "உற்பத்தி, தொழிலகப் பொறியியல் டிப்ளோமா")},
	{"dip-mechatronics", "engineering", t("Diploma in mechatronics, robotics or automation", "மெக்கட்ரானிக்ஸ், ரோபாட்டிக்ஸ் டிப்ளோமா")},
	{"dip-electrical", "engineering", t("Diploma in electrical engineering (EEE)", "மின் பொறியியல் டிப்ளோமா (EEE)")},
	{"dip-electronics", "engineering", t("Diploma in electronics, communication or telecom (ECE)", "மின்னணு, தகவல் தொடர்புப் பொறியியல் டிப்ளோமா (ECE)")},
	{"dip-instrumentation", "engineering", t("Diploma in instrumentation or process control", "கருவியியல், கட்டுப்பாட்டுப் பொறியியல் டிப்ளோமா")},
	{"dip-computer", "engineering", t("Diploma in computer engineering or IT", "கணினிப் பொறியியல், IT டிப்ளோமா")},
	{"dip-architecture", "engineering", t("Diploma in architecture or town planning", "கட்டடக்கலை, நகர்த் திட்டமிடல் டிப்ளோமா")},
	{"dip-chemical", "engineering", t("Diploma in chemical engineering or technology", "வேதிப் பொறியியல் டிப்ளோமா")},
	{"dip-textile", "engineering", t("Diploma in textile, garment or fashion technology", "ஜவுளி, ஆடை, ஃபேஷன் தொழில்நுட்ப டிப்ளோமா")},
	{"dip-agri-eng", "engineering", t("Diploma in agricultural engineering or farm equipment", "வேளாண் பொறியியல், பண்ணை இயந்திர டிப்ளோமா")},
	{"dip-mining", "engineering", t("Diploma in mining", "சுரங்கப் பொறியியல் டிப்ளோமா")},
	{"dip-safety", "engineering", t("Diploma in fire, industrial safety or health and environment", "தீயணைப்பு, தொழிலகப் பாதுகாப்பு டிப்ளோமா")},
	{"dip-aeronautical", "engineering", t("Diploma in aeronautical engineering", "வானூர்திப் பொறியியல் டிப்ளோமா")},
	{"dip-marine", "engineering", t("Diploma in marine engineering", "கப்பல் பொறியியல் டிப்ளோமா")},
	{"dip-printing", "engineering", t("Diploma in printing technology", "அச்சுத் தொழில்நுட்ப டிப்ளோமா")},
	{"dip-refrigeration", "engineering", t("Diploma in refrigeration and air conditioning", "குளிர்சாதனத் தொழில்நுட்ப டிப்ளோமா")},
	{"dip-other", "engineering", t("Another engineering diploma", "பிற பொறியியல் டிப்ளோமா")},

	{"deled", "teaching", t("Diploma in Elementary Education (D.El.Ed., D.T.Ed.)", "தொடக்கக் கல்வி டிப்ளோமா (D.El.Ed., D.T.Ed.)")},
	{"bed", "teaching", t("B.Ed. (also B.A.Ed., B.Sc.Ed., B.El.Ed.)", "B.Ed. (B.A.Ed., B.Sc.Ed., B.El.Ed. உட்பட)")},
	{"bed-special", "teaching", t("B.Ed. in special education", "சிறப்புக் கல்வியில் B.Ed.")},
	{"ded-special", "teaching", t("Diploma in special education", "சிறப்புக் கல்வி டிப்ளோமா")},
	{"tet1", "teaching", t("Passed TNTET Paper I", "TNTET தாள் I தேர்ச்சி")},
	{"tet2", "teaching", t("Passed TNTET Paper II", "TNTET தாள் II தேர்ச்சி")},

	{"ctet", "teaching", t("Passed CTET", "CTET தேர்ச்சி")},
	{"net", "teaching", t("Passed NET, SET or SLET", "NET, SET, SLET தேர்ச்சி")},
	{"gate", "teaching", t("A valid GATE score", "செல்லுபடியாகும் GATE மதிப்பெண்")},

	{"dca", "computer", t("Computer course: DCA, PGDCA or Office Automation (COA)", "கணினிப் பயிற்சி: DCA, PGDCA, Office Automation (COA)")},
	{"tally", "computer", t("Tally or accounting software", "Tally, கணக்கு மென்பொருள்")},
	{"typing-tamil", "office", t("Typing in Tamil", "தமிழ்த் தட்டச்சு")},
	{"typing-english", "office", t("Typing in English", "ஆங்கிலத் தட்டச்சு")},
	{"shorthand", "office", t("Shorthand", "சுருக்கெழுத்து")},
	{"ca", "office", t("Chartered or cost accountant (CA, CMA)", "பட்டயக் கணக்காளர், செலவுக் கணக்காளர் (CA, CMA)")},
	{"company-secretary", "office", t("Company secretary (ACS)", "நிறுவனச் செயலர் (ACS)")},
	{"advocate", "office", t("Enrolled as an advocate (Bar Council)", "வழக்கறிஞராகப் பதிவு (Bar Council)")},
	{"cooperative", "office", t("Co-operative training or management diploma", "கூட்டுறவுப் பயிற்சி, மேலாண்மை டிப்ளோமா")},
	{"licence-light", "office", t("Driving licence: car or jeep (LMV)", "ஓட்டுநர் உரிமம்: கார், ஜீப் (LMV)")},
	{"licence-heavy", "office", t("Driving licence: heavy vehicle", "ஓட்டுநர் உரிமம்: கனரக வாகனம்")},
	{"catering", "office", t("Hotel management or catering course", "விடுதி மேலாண்மை, உணவு தயாரிப்புப் பயிற்சி")},
	{"conductor", "office", t("Conductor licence", "நடத்துநர் உரிமம்")},

	{"iti-electrician", "trade", t("Electrician", "மின்பணியாளர் (Electrician)")},
	{"iti-wireman", "trade", t("Wireman or lineman", "வயர்மேன், மின்கம்பியாளர் (Wireman, Lineman)")},
	{"iti-electronics", "trade", t("Electronics or instrument mechanic", "மின்னணு, கருவி மெக்கானிக்")},
	{"iti-fitter", "trade", t("Fitter", "ஃபிட்டர் (Fitter)")},
	{"iti-marine", "trade", t("Marine fitter", "கப்பல் ஃபிட்டர் (Marine Fitter)")},
	{"iti-machinist", "trade", t("Turner or machinist", "டர்னர், மெஷினிஸ்ட் (Turner, Machinist)")},
	{"iti-welder", "trade", t("Welder or sheet metal worker", "வெல்டர், தகடு வேலை (Welder)")},
	{"iti-tool", "trade", t("Tool and die maker, or machine tool mechanic", "டூல் அண்ட் டை தயாரிப்பாளர், இயந்திரக் கருவி மெக்கானிக்")},
	{"iti-motor", "trade", t("Motor or diesel mechanic", "மோட்டார், டீசல் மெக்கானிக்")},
	{"iti-farm-machine", "trade", t("Tractor or farm machinery mechanic", "டிராக்டர், பண்ணை இயந்திர மெக்கானிக்")},
	{"iti-refrigeration", "trade", t("Refrigeration and air conditioning", "குளிர்சாதன மெக்கானிக்")},
	{"iti-automation", "trade", t("Robotics, mechatronics or industrial automation", "ரோபாட்டிக்ஸ், மெக்கட்ரானிக்ஸ், தானியங்கித் தொழில்நுட்பம்")},
	{"iti-chemical", "trade", t("Chemical plant, plastic or textile processing", "வேதித் தொழிற்சாலை, பிளாஸ்டிக், ஜவுளிப் பதப்படுத்தல்")},
	{"iti-civil", "trade", t("Draughtsman (civil) or surveyor", "வரைவாளர் (சிவில்), நில அளவர்")},
	{"iti-draughtsman-mech", "trade", t("Draughtsman (mechanical)", "வரைவாளர் (மெக்கானிக்கல்)")},
	{"iti-plumber", "trade", t("Plumber or pump operator", "பிளம்பர், பம்ப் இயக்குநர்")},
	{"iti-carpenter", "trade", t("Carpenter or mason", "தச்சர், கொத்தனார்")},
	{"iti-painter", "trade", t("Painter", "வண்ணம் பூசுநர் (Painter)")},
	{"iti-computer", "trade", t("Computer operator (COPA) or IT", "கணினி இயக்குநர் (COPA), IT")},
	{"iti-textile", "trade", t("Spinning, weaving or sewing", "நூற்பு, நெசவு, தையல்")},
	{"iti-other", "trade", t("Another ITI trade", "பிற ITI தொழிற்பிரிவு")},

	{"other-course", "other", t("Another course, certificate or licence", "பிற படிப்பு, சான்றிதழ் அல்லது உரிமம்")},
}

// Specialities of modern medicine, by the kind of work.
var specialities = []Course{
	{"general-medicine", "medical", t("General medicine", "பொது மருத்துவம்")},
	{"general-surgery", "medical", t("General surgery", "பொது அறுவை சிகிச்சை")},
	{"obg", "medical", t("Obstetrics and gynaecology", "மகப்பேறு, மகளிர் நலம்")},
	{"paediatrics", "medical", t("Paediatrics", "குழந்தைகள் நலம்")},
	{"anaesthesia", "medical", t("Anaesthesia", "மயக்கவியல்")},
	{"orthopaedics", "medical", t("Orthopaedics", "எலும்பு மருத்துவம்")},
	{"ent", "medical", t("Ear, nose and throat (ENT)", "காது, மூக்கு, தொண்டை (ENT)")},
	{"ophthalmology", "medical", t("Eye (ophthalmology)", "கண் மருத்துவம்")},
	{"dermatology", "medical", t("Skin and venereology (dermatology)", "தோல், பால்வினை நோய்")},
	{"psychiatry", "medical", t("Psychiatry", "மனநலம்")},
	{"radiodiagnosis", "medical", t("Radiology (radiodiagnosis)", "கதிரியக்க நோயறிதல்")},
	{"radiotherapy", "medical", t("Radiotherapy (radiation oncology)", "கதிரியக்க சிகிச்சை")},
	{"pulmonology", "medical", t("Chest and tuberculosis (respiratory medicine)", "நெஞ்சக நோய், காசநோய்")},
	{"emergency", "medical", t("Emergency medicine", "அவசர மருத்துவம்")},
	{"geriatrics", "medical", t("Geriatrics", "முதியோர் மருத்துவம்")},
	{"family-medicine", "medical", t("Family medicine", "குடும்ப மருத்துவம்")},
	{"physical-medicine", "medical", t("Physical medicine and rehabilitation", "உடலியக்க மருத்துவம், மறுவாழ்வு")},
	{"community-medicine", "medical", t("Community medicine or public health", "சமூக மருத்துவம், பொதுச் சுகாதாரம்")},
	{"forensic-medicine", "medical", t("Forensic medicine", "தடயவியல் மருத்துவம்")},
	{"transfusion-medicine", "medical", t("Transfusion medicine", "குருதியேற்ற மருத்துவம்")},
	{"pathology", "medical", t("Pathology", "நோயியல்")},
	{"medical-microbiology", "medical", t("Microbiology", "நுண்ணுயிரியல்")},
	{"medical-biochemistry", "medical", t("Biochemistry", "உயிர்வேதியியல்")},
	{"anatomy", "medical", t("Anatomy", "உடற்கூறியல்")},
	{"physiology", "medical", t("Physiology", "உடலியங்கியல்")},
	{"pharmacology", "medical", t("Pharmacology", "மருந்தியல்")},
	{"cardiology", "medical", t("Cardiology", "இதய மருத்துவம்")},
	{"cardiothoracic", "medical", t("Heart and chest surgery", "இதயம், நெஞ்சக அறுவை சிகிச்சை")},
	{"neurology", "medical", t("Neurology", "நரம்பியல்")},
	{"neurosurgery", "medical", t("Neurosurgery", "நரம்பு அறுவை சிகிச்சை")},
	{"nephrology", "medical", t("Nephrology", "சிறுநீரக மருத்துவம்")},
	{"urology", "medical", t("Urology", "சிறுநீரக அறுவை சிகிச்சை")},
	{"gastroenterology", "medical", t("Gastroenterology, medical or surgical", "இரைப்பை, குடல் மருத்துவம் அல்லது அறுவை சிகிச்சை")},
	{"oncology", "medical", t("Oncology, medical or surgical", "புற்றுநோய் மருத்துவம் அல்லது அறுவை சிகிச்சை")},
	{"plastic-surgery", "medical", t("Plastic surgery", "ஒட்டுறுப்பு அறுவை சிகிச்சை")},
	{"paediatric-surgery", "medical", t("Paediatric surgery", "குழந்தைகள் அறுவை சிகிச்சை")},
	{"other-speciality", "medical", t("Another speciality", "பிற சிறப்புத் துறை")},
}

// Fields, Subjects, Courses and Specialities are read-only.
func Fields() []Field        { return fields }
func Subjects() []Subject    { return subjects }
func Courses() []Course      { return courses }
func Specialities() []Course { return specialities }

// SubjectByCode returns a subject; nil when there is none.
func SubjectByCode(code string) *Subject {
	for i := range subjects {
		if subjects[i].Code == code {
			return &subjects[i]
		}
	}
	return nil
}

// SpecialityByCode returns a speciality; nil when there is none.
func SpecialityByCode(code string) *Course {
	for i := range specialities {
		if specialities[i].Code == code {
			return &specialities[i]
		}
	}
	return nil
}

// CourseByCode returns a course; nil when there is none.
func CourseByCode(code string) *Course {
	for i := range courses {
		if courses[i].Code == code {
			return &courses[i]
		}
	}
	return nil
}
