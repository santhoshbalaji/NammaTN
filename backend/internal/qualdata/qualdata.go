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
var Levels = []string{"below8", "8", "10", "iti", "12", "diploma", "degree", "pg"}

// Question keys.
const (
	QPassed   = "passed"
	QUG       = "ug"
	QPG       = "pg"
	QTraining = "training"
	QYears    = "years"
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
	PG    bool // offered as a postgraduate degree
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
	both("cse", "computer", "Computer science or IT engineering (B.E., B.Tech, M.E.)", "கணினிப் பொறியியல், IT (B.E., B.Tech, M.E.)"),

	both("civil", "engineering", "Civil engineering", "கட்டடப் பொறியியல் (Civil)"),
	both("mechanical", "engineering", "Mechanical engineering", "இயந்திரப் பொறியியல் (Mechanical)"),
	both("eee", "engineering", "Electrical engineering (EEE)", "மின் பொறியியல் (EEE)"),
	both("ece", "engineering", "Electronics and communication (ECE, EIE)", "மின்னணுப் பொறியியல் (ECE, EIE)"),
	both("architecture", "engineering", "Architecture or planning (B.Arch, M.Plan)", "கட்டடக்கலை, திட்டமிடல் (B.Arch, M.Plan)"),
	both("automobile", "engineering", "Automobile engineering", "தானியங்கிப் பொறியியல் (Automobile)"),
	both("chemical-eng", "engineering", "Chemical engineering", "வேதிப் பொறியியல் (Chemical)"),
	both("biomedical", "engineering", "Biomedical engineering", "உயிர்மருத்துவப் பொறியியல்"),
	both("environmental-eng", "engineering", "Environmental or public health engineering", "சுற்றுச்சூழல், பொதுச் சுகாதாரப் பொறியியல்"),
	both("textile", "engineering", "Textile technology or handloom", "ஜவுளித் தொழில்நுட்பம், கைத்தறி"),
	both("agri-eng", "engineering", "Agricultural engineering", "வேளாண் பொறியியல்"),
	both("other-eng", "engineering", "Another engineering degree", "பிற பொறியியல் பட்டம்"),

	both("commerce", "commerce", "Commerce (B.Com., M.Com.)", "வணிகவியல் (B.Com., M.Com.)"),
	both("business", "commerce", "Business administration (BBA, MBA)", "வணிக மேலாண்மை (BBA, MBA)"),
	both("cooperation", "commerce", "Co-operation", "கூட்டுறவு"),
	post("hr", "commerce", "Personnel management or labour studies", "பணியாளர் மேலாண்மை, தொழிலாளர் கல்வி"),
	both("economics", "commerce", "Economics", "பொருளியல்"),
	both("statistics", "commerce", "Statistics", "புள்ளியியல்"),
	both("tourism", "commerce", "Tourism or hotel management", "சுற்றுலா, விடுதி மேலாண்மை"),

	both("tamil", "arts", "Tamil", "தமிழ்"),
	both("english", "arts", "English", "ஆங்கிலம்"),
	both("history", "arts", "History or archaeology", "வரலாறு, தொல்லியல்"),
	both("journalism", "arts", "Journalism, mass communication or visual communication", "இதழியல், மக்கள் தொடர்பு, காட்சித் தொடர்பியல்"),
	both("fine-arts", "arts", "Music, dance or fine arts", "இசை, நடனம், நுண்கலை"),
	both("other-arts", "arts", "Another arts degree", "பிற கலைப் பட்டம்"),

	both("social-work", "social", "Social work (BSW, MSW)", "சமூகப்பணி (BSW, MSW)"),
	both("sociology", "social", "Sociology", "சமூகவியல்"),
	both("psychology", "social", "Psychology or counselling", "உளவியல், ஆற்றுப்படுத்தல்"),
	both("criminology", "social", "Criminology", "குற்றவியல்"),
	both("public-admin", "social", "Public administration or political science", "பொது நிர்வாகம், அரசியல் அறிவியல்"),
	both("rural-development", "social", "Rural development or extension", "ஊரக வளர்ச்சி, விரிவாக்கக் கல்வி"),
	both("law", "social", "Law (LL.B., B.L., LL.M.)", "சட்டம் (LL.B., B.L., LL.M.)"),

	both("mathematics", "science", "Mathematics", "கணிதம்"),
	both("physics", "science", "Physics", "இயற்பியல்"),
	both("chemistry", "science", "Chemistry", "வேதியியல்"),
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
	both("library", "teaching", "Library science", "நூலக அறிவியல்"),
	both("special-education", "teaching", "Special education", "சிறப்புக் கல்வி"),

	both("other", "other", "Another degree", "பிற பட்டம்"),
}

var courses = []Course{
	{"dmlt", "medical", t("Medical laboratory technology (DMLT, CMLT)", "மருத்துவ ஆய்வக நுட்பம் (DMLT, CMLT)")},
	{"nurse", "medical", t("Nursing diploma or degree (GNM, B.Sc.)", "செவிலியர் டிப்ளோமா அல்லது பட்டம் (GNM, B.Sc.)")},
	{"anm", "medical", t("Health worker (female) or ANM course", "சுகாதாரப் பணியாளர் (பெண்) அல்லது ANM பயிற்சி")},
	{"health-inspector", "medical", t("Health worker (male), health inspector or sanitary inspector course", "சுகாதாரப் பணியாளர் (ஆண்), சுகாதார ஆய்வாளர், துப்புரவு ஆய்வாளர் பயிற்சி")},
	{"pharmacy", "medical", t("Pharmacy diploma or degree (D.Pharm., B.Pharm.)", "மருந்தியல் டிப்ளோமா அல்லது பட்டம் (D.Pharm., B.Pharm.)")},
	{"ism-pharmacy", "medical", t("Integrated pharmacy diploma (Siddha, AYUSH)", "ஒருங்கிணைந்த மருந்தியல் டிப்ளோமா (சித்தா, ஆயுஷ்)")},
	{"ism-nursing", "medical", t("Nursing therapy diploma (Siddha, AYUSH)", "செவிலியர் சிகிச்சை டிப்ளோமா (சித்தா, ஆயுஷ்)")},
	{"radiology", "medical", t("Radiology or radiography diploma (DRDT)", "கதிரியக்க டிப்ளோமா (DRDT)")},
	{"ophthalmic", "medical", t("Ophthalmic assistant diploma", "கண் மருத்துவ உதவியாளர் டிப்ளோமா")},
	{"theatre", "medical", t("Operation theatre or anaesthesia technician course", "அறுவை அரங்கு, மயக்கவியல் நுட்பநர் பயிற்சி")},
	{"cardiac", "medical", t("ECG or echo technician course", "ECG, எக்கோ நுட்பநர் பயிற்சி")},
	{"dental-course", "medical", t("Dental hygienist, mechanic or assistant course", "பல் சுகாதாரம், பல் நுட்பநர், உதவியாளர் பயிற்சி")},

	{"dip-civil", "engineering", t("Diploma in civil engineering", "கட்டடப் பொறியியல் டிப்ளோமா")},
	{"dip-mechanical", "engineering", t("Diploma in mechanical or automobile engineering", "இயந்திர, தானியங்கிப் பொறியியல் டிப்ளோமா")},
	{"dip-electrical", "engineering", t("Diploma in electrical or electronics engineering", "மின், மின்னணுப் பொறியியல் டிப்ளோமா")},
	{"dip-other", "engineering", t("Another engineering diploma", "பிற பொறியியல் டிப்ளோமா")},

	{"deled", "teaching", t("Diploma in Elementary Education (D.El.Ed., D.T.Ed.)", "தொடக்கக் கல்வி டிப்ளோமா (D.El.Ed., D.T.Ed.)")},
	{"bed", "teaching", t("B.Ed.", "B.Ed.")},
	{"tet1", "teaching", t("Passed TNTET Paper I", "TNTET தாள் I தேர்ச்சி")},
	{"tet2", "teaching", t("Passed TNTET Paper II", "TNTET தாள் II தேர்ச்சி")},

	{"dca", "computer", t("Computer course: DCA, PGDCA or Office Automation (COA)", "கணினிப் பயிற்சி: DCA, PGDCA, Office Automation (COA)")},
	{"tally", "computer", t("Tally or accounting software", "Tally, கணக்கு மென்பொருள்")},
	{"typing-tamil", "office", t("Typing in Tamil", "தமிழ்த் தட்டச்சு")},
	{"typing-english", "office", t("Typing in English", "ஆங்கிலத் தட்டச்சு")},
	{"shorthand", "office", t("Shorthand", "சுருக்கெழுத்து")},
	{"ca", "office", t("Chartered or cost accountant (CA, CMA)", "பட்டயக் கணக்காளர், செலவுக் கணக்காளர் (CA, CMA)")},
	{"licence-light", "office", t("Driving licence: car or jeep (LMV)", "ஓட்டுநர் உரிமம்: கார், ஜீப் (LMV)")},
	{"licence-heavy", "office", t("Driving licence: heavy vehicle", "ஓட்டுநர் உரிமம்: கனரக வாகனம்")},

	{"iti-electrician", "trade", t("Electrician or wireman", "மின்பணியாளர் (Electrician, Wireman)")},
	{"iti-fitter", "trade", t("Fitter, turner, machinist or welder", "ஃபிட்டர், டர்னர், மெஷினிஸ்ட், வெல்டர்")},
	{"iti-motor", "trade", t("Motor or diesel mechanic", "மோட்டார், டீசல் மெக்கானிக்")},
	{"iti-civil", "trade", t("Draughtsman, surveyor, plumber or mason", "வரைவாளர், நில அளவர், பிளம்பர், கொத்தனார்")},
	{"iti-computer", "trade", t("Computer operator (COPA)", "கணினி இயக்குநர் (COPA)")},
	{"iti-other", "trade", t("Another ITI trade", "பிற ITI தொழிற்பிரிவு")},
}

// Fields, Subjects and Courses are read-only.
func Fields() []Field     { return fields }
func Subjects() []Subject { return subjects }
func Courses() []Course   { return courses }

// SubjectByCode returns a subject; nil when there is none.
func SubjectByCode(code string) *Subject {
	for i := range subjects {
		if subjects[i].Code == code {
			return &subjects[i]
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
