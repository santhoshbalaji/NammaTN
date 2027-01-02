package examdata

import (
	"regexp"

	bd "nammatn/backend/internal/benefitdata"
)

var (
	class10 = need("passed", t("Class 10 (SSLC) passed", "10-ஆம் வகுப்பு (SSLC) தேர்ச்சி"), "10", "12", "iti", "diploma", "degree", "pg", "phd")
	degree  = need("passed", t("A degree", "இளநிலைப் பட்டம்"), "degree", "pg", "phd")
	pgOnly  = need("passed", t("A postgraduate degree with 50% marks, in the same subject as the degree", "இளநிலைப் பட்டத்தின் அதே பாடத்தில் 50% மதிப்பெண்ணுடன் முதுநிலைப் பட்டம்"), "pg", "phd")

	otr       = link("Apply on the TNPSC website", "TNPSC இணையதளத்தில் விண்ணப்பிக்க", "https://apply.tnpscexams.in/")
	applyTNU  = link("Police recruitment board (TNUSRB)", "சீருடைப் பணியாளர் தேர்வு வாரியம் (TNUSRB)", "https://tnusrb.tn.gov.in/")
	applyTRB  = link("Teachers Recruitment Board (TRB)", "ஆசிரியர் தேர்வு வாரியம் (TRB)", "https://www.trb.tn.gov.in/")
	applyMRB  = link("Medical recruitment board (MRB)", "மருத்துவப் பணியாளர் தேர்வு வாரியம் (MRB)", "https://mrb.tn.gov.in/")
	ruleTNU   = link("TNUSRB: who can apply", "TNUSRB: யார் விண்ணப்பிக்கலாம்", "https://tnusrb.tn.gov.in/eligibilitycriteria-tnusrb.php")
	tamil10   = t("Know Tamil: the exam has a Tamil test of class 10 level.", "தமிழ் தெரிந்திருக்க வேண்டும்: 10-ஆம் வகுப்புத் தரத்தில் தமிழ்த் தேர்வு உண்டு.")
	stCheck   = t("Certificate check", "சான்றிதழ் சரிபார்ப்பு")
	stTamil   = t("Tamil test: only a pass is needed (40%)", "தமிழ்த் தகுதித் தேர்வு: தேர்ச்சி (40%) மட்டும் தேவை")
	marks50   = t("At least 50% marks in the degree. The notice accepts 45% in some older cases.", "பட்டப்படிப்பில் குறைந்தது 50% மதிப்பெண். பழைய சில நேர்வுகளில் 45% ஏற்கப்படும்.")
	tallMen   = t("Height: men 170 cm, women 159 cm. SC and ST: men 167 cm, women 157 cm.", "உயரம்: ஆண்கள் 170 செ.மீ., பெண்கள் 159 செ.மீ. SC, ST: ஆண்கள் 167 செ.மீ., பெண்கள் 157 செ.மீ.")
	chestMen  = t("Men: chest at least 81 cm, and 5 cm more when filled.", "ஆண்கள்: மார்பளவு குறைந்தது 81 செ.மீ., மூச்சை இழுக்கும்போது 5 செ.மீ. கூடுதல்.")
	stPhysTNU = t("Height and chest measurement, a run, and physical tests", "உயரம், மார்பளவு அளவிடல், ஓட்டம், உடல்திறன் தேர்வுகள்")
)

var exams = []Exam{
	{
		Slug: "tnpsc-group-4", Kind: "state", Name: t("TNPSC Group IV", "TNPSC குரூப் IV"),
		Posts: t("Village administrative officer, junior assistant, typist, bill collector, forest watcher", "கிராம நிர்வாக அலுவலர், இளநிலை உதவியாளர், தட்டச்சர், வரி வசூலிப்பவர், வனக் காவலர்"),
		Age: Age{Min: 18, Others: 35, BC: 37, SC: 40, NoLimitAbove10: true, SomeOthers: 40, SomeOwn: 45, Text: t("18 or above, and under 35. BC and MBC: under 37. SC and ST: under 40. BC, MBC, SC and ST who passed more than class 10: no limit below 60.",
			"18 வயது நிறைந்து, 35-க்குக் கீழ். BC, MBC: 37-க்குக் கீழ். SC, ST: 40-க்குக் கீழ். 10-ஆம் வகுப்புக்கு மேல் படித்த BC, MBC, SC, ST: 60 வயது வரை வரம்பு இல்லை.")},
		Needs: []bd.Need{class10},
		Also: []bd.Text{
			t("Village administrative officer: 21 or above, and under 45 for BC, MBC, SC and ST.", "கிராம நிர்வாக அலுவலர்: 21 வயது நிறைந்திருக்க வேண்டும்; BC, MBC, SC, ST என்றால் 45-க்குக் கீழ்."),
			t("Temple executive officer (Grade IV): 25 or above, and under 40. BC and MBC: under 42. SC and ST: under 45.", "கோயில் செயல் அலுவலர் (நிலை IV): 25 வயது நிறைந்து, 40-க்குக் கீழ். BC, MBC: 42-க்குக் கீழ். SC, ST: 45-க்குக் கீழ்."),
			t("These are the limits of the amendment of 4 November 2026, higher than in the first notice.", "இவை 2026 நவம்பர் 4 திருத்தத்தின் வரம்புகள்; முதல் அறிவிப்பை விடக் கூடுதல்."),
			t("Typist and steno-typist: typing or shorthand certificates too. A few posts need a degree.", "தட்டச்சர், சுருக்கெழுத்தர்: தட்டச்சு அல்லது சுருக்கெழுத்துச் சான்றிதழும் தேவை. சில பதவிகளுக்குப் பட்டம் தேவை."),
		},
		Stages: []bd.Text{t("One written exam. Its Tamil part needs 40%, and its marks count.", "ஒரே எழுத்துத் தேர்வு. தமிழ்ப் பகுதியில் 40% தேவை; அந்த மதிப்பெண்ணும் சேரும்."), stCheck, t("Counselling, by rank", "தரவரிசைப்படி கலந்தாய்வு")},
		Apply:  otr, NoticeDay: "2026-10-06", Notice: link("TNPSC notice No. 11/2026", "TNPSC அறிவிப்பு எண் 11/2026", "https://tnpsc.gov.in/document/english/group_english.pdf"),
		match: regexp.MustCompile(`(?i)\(group[- ]*iv services\)`),
	},
	{
		Slug: "tnpsc-group-2", Kind: "state", Name: t("TNPSC Group II and IIA", "TNPSC குரூப் II, IIA"),
		Posts: t("Sub registrar, deputy commercial tax officer, jailor, senior revenue inspector, assistant, accountant", "சார் பதிவாளர், துணை வணிகவரி அலுவலர், சிறை அலுவலர், முதுநிலை வருவாய் ஆய்வாளர், உதவியாளர், கணக்காளர்"),
		Age: Age{Min: 18, Others: 32, SomeOthers: 42, Text: t("18 or above, and under 32. BC, MBC, SC and ST: no limit below 60 for most posts.",
			"18 வயது நிறைந்து, 32-க்குக் கீழ். BC, MBC, SC, ST: பெரும்பாலான பதவிகளுக்கு 60 வயது வரை வரம்பு இல்லை.")},
		Needs: []bd.Need{degree},
		Also: []bd.Text{
			t("Sub registrar: 20 or above. Probation officer: 22 or 26 or above. Temple executive officer (Grade III): 25 or above.", "சார் பதிவாளர்: 20 வயது. நன்னடத்தை அலுவலர்: 22 அல்லது 26 வயது. கோயில் செயல் அலுவலர் (நிலை III): 25 வயது நிறைந்திருக்க வேண்டும்."),
			t("Probation officer in the children’s welfare department: under 42. Temple executive officer (Grade III): under 37.", "குழந்தைகள் நலத் துறை நன்னடத்தை அலுவலர்: 42-க்குக் கீழ். கோயில் செயல் அலுவலர் (நிலை III): 37-க்குக் கீழ்."),
			t("Deputy commercial tax officer: under 37 for BC, MBC, SC and ST. Two years more with a law degree.", "துணை வணிகவரி அலுவலர்: BC, MBC, SC, ST என்றால் 37-க்குக் கீழ். சட்டப் பட்டம் இருந்தால் 2 ஆண்டுகள் கூடுதல்."),
			t("Some posts need a law, commerce, economics, statistics or computer degree, or typing certificates.", "சில பதவிகளுக்குச் சட்டம், வணிகவியல், பொருளியல், புள்ளியியல் அல்லது கணினிப் பட்டம், அல்லது தட்டச்சுச் சான்றிதழ் தேவை."),
			t("The degree was earned after class 12 or a diploma.", "12-ஆம் வகுப்பு அல்லது டிப்ளோமாவுக்குப் பின் பட்டம் பெற்றிருக்க வேண்டும்."),
		},
		Stages: []bd.Text{t("Preliminary exam: only decides who goes on", "முதல்நிலைத் தேர்வு: அடுத்த நிலைக்குத் தேர்ந்தெடுக்க மட்டும்"), t("Main exam: separate for Group II and Group IIA", "முதன்மைத் தேர்வு: குரூப் II, IIA-க்குத் தனித்தனி"), stCheck, t("Counselling, by rank", "தரவரிசைப்படி கலந்தாய்வு")},
		Apply:  otr, NoticeDay: "2026-08-11", Notice: link("TNPSC notice No. 07/2026", "TNPSC அறிவிப்பு எண் 07/2026", "https://tnpsc.gov.in/document/english/07_2026%20Dated_11.08.2026%20English%20version.pdf"),
		match: regexp.MustCompile(`(?i)\(group[- ]*ii\b`),
	},
	{
		Slug: "tnpsc-group-1", Kind: "state", Name: t("TNPSC Group I", "TNPSC குரூப் I"),
		Posts: t("Deputy collector, assistant commissioner of commercial taxes, district registrar, assistant director of rural development, district employment officer", "துணை ஆட்சியர், வணிகவரி உதவி ஆணையர், மாவட்டப் பதிவாளர், ஊரக வளர்ச்சி உதவி இயக்குநர், மாவட்ட வேலைவாய்ப்பு அலுவலர்"),
		Age: Age{Min: 21, Others: 34, BC: 39, SC: 39, Text: t("21 or above, and under 34. BC, MBC, SC and ST: under 39.",
			"21 வயது நிறைந்து, 34-க்குக் கீழ். BC, MBC, SC, ST: 39-க்குக் கீழ்.")},
		Needs: []bd.Need{degree},
		Also: []bd.Text{
			t("With a law degree, one year more for assistant commissioner of commercial taxes.", "சட்டப் பட்டம் இருந்தால், வணிகவரி உதவி ஆணையர் பதவிக்கு ஓராண்டு கூடுதல்."),
			t("The posts change from year to year. The 2026 notice has no deputy superintendent of police.", "பதவிகள் ஆண்டுக்கு ஆண்டு மாறும். 2026 அறிவிப்பில் காவல் துணைக் கண்காணிப்பாளர் பதவி இல்லை."),
		},
		Stages: []bd.Text{t("Preliminary exam: only decides who goes on", "முதல்நிலைத் தேர்வு: அடுத்த நிலைக்குத் தேர்ந்தெடுக்க மட்டும்"), t("Main exam", "முதன்மைத் தேர்வு"), t("Interview: 100 marks", "நேர்காணல்: 100 மதிப்பெண்")},
		Apply:  otr, NoticeDay: "2026-06-23", Notice: link("TNPSC notice No. 05/2026", "TNPSC அறிவிப்பு எண் 05/2026", "https://tnpsc.gov.in/document/english/Group%20I%20Notification%202026_E.pdf"),
		match: regexp.MustCompile(`(?i)\(group[- ]*i services\)`),
	},
	{
		Slug: "police-constable", Kind: "police", Name: t("Police constable, jail warder and fireman", "காவலர், சிறைக் காவலர், தீயணைப்பாளர்"),
		Posts: t("Grade II police constable, Grade II jail warder and fireman", "இரண்டாம் நிலைக் காவலர், இரண்டாம் நிலைச் சிறைக் காவலர், தீயணைப்பாளர்"),
		Age: Age{Min: 18, Others: 26, BC: 28, SC: 31, Text: t("18 or above, up to 26. BC and MBC: up to 28. SC and ST: up to 31. Destitute widows: up to 37. Ex-servicemen: up to 47.",
			"18 முதல் 26 வரை. BC, MBC: 28 வரை. SC, ST: 31 வரை. ஆதரவற்ற விதவை: 37 வரை. முன்னாள் ராணுவத்தினர்: 47 வரை.")},
		Needs:  []bd.Need{class10},
		Also:   []bd.Text{tallMen, chestMen},
		Stages: []bd.Text{stTamil, t("Written exam: general knowledge and psychology, 70 marks", "எழுத்துத் தேர்வு: பொது அறிவு, உளவியல், 70 மதிப்பெண்"), stPhysTNU, stCheck},
		Apply:  applyTNU, Notice: ruleTNU,
	},
	{
		Slug: "police-sub-inspector", Kind: "police", Name: t("Police sub-inspector", "காவல் உதவி ஆய்வாளர்"),
		Posts: t("Sub-inspector of police (taluk, armed reserve, special police) and fire station officer", "காவல் உதவி ஆய்வாளர் (தாலுகா, ஆயுதப் படை, சிறப்புக் காவல்), தீயணைப்பு நிலைய அலுவலர்"),
		Age: Age{Min: 20, Others: 30, BC: 32, SC: 35, Text: t("20 or above, and under 30. BC and MBC: up to 32. SC, ST and transgender persons: up to 35. Destitute widows: up to 37. Ex-servicemen: up to 47.",
			"20 வயது நிறைந்து, 30-க்குக் கீழ். BC, MBC: 32 வரை. SC, ST, திருநர்: 35 வரை. ஆதரவற்ற விதவை: 37 வரை. முன்னாள் ராணுவத்தினர்: 47 வரை.")},
		Needs:  []bd.Need{degree},
		Also:   []bd.Text{t("A degree taken after class 10 and class 12, diploma or ITI. An open university degree without these is not accepted.", "10-ஆம் வகுப்புக்குப் பின் 12-ஆம் வகுப்பு, டிப்ளோமா அல்லது ITI முடித்துப் பெற்ற பட்டம். இவை இல்லாமல் திறந்தநிலைப் பல்கலைக்கழகத்தில் பெற்ற பட்டம் ஏற்கப்படாது."), tallMen, chestMen},
		Stages: []bd.Text{stTamil, t("Written exam: 70 marks", "எழுத்துத் தேர்வு: 70 மதிப்பெண்"), stCheck, stPhysTNU, t("Interview (viva voce): 10 marks", "நேர்முகத் தேர்வு: 10 மதிப்பெண்")},
		Apply:  applyTNU, NoticeDay: "2025-04-04", Notice: link("TNUSRB notice No. 01/2025", "TNUSRB அறிவிப்பு எண் 01/2025", "https://tnusrb.tn.gov.in/pdfs/SI(TK,%20AR)%202025%20Notification_n.pdf"),
	},
	{
		Slug: "secondary-grade-teacher", Kind: "teaching", Name: t("Secondary grade teacher (classes 1 to 5)", "இடைநிலை ஆசிரியர் (1 முதல் 5-ஆம் வகுப்பு)"),
		Posts: t("Teacher in government primary schools", "அரசு தொடக்கப் பள்ளி ஆசிரியர்"),
		Age:   ageTRB,
		Needs: []bd.Need{
			{Q: "passed", Any: []string{"12", "degree", "pg", "phd"}, Maybe: []string{"diploma", "iti"}, Text: t("Class 12 with at least 50% marks", "12-ஆம் வகுப்பில் குறைந்தது 50% மதிப்பெண்")},
			need("training", t("Diploma in Elementary Education", "தொடக்கக் கல்வி டிப்ளோமா"), "deled"),
			need("training", t("Passed the teacher eligibility test, TNTET Paper I", "ஆசிரியர் தகுதித் தேர்வு TNTET தாள் I தேர்ச்சி"), "tet1"),
		},
		Also:   []bd.Text{t("B.El.Ed. or the special education diploma also counts in place of the elementary diploma.", "தொடக்கக் கல்வி டிப்ளோமாவுக்குப் பதில் B.El.Ed. அல்லது சிறப்புக் கல்வி டிப்ளோமாவும் ஏற்கப்படும்."), tamil10},
		Stages: []bd.Text{stTamil, t("Written exam. Marks are added for the years since TNTET.", "எழுத்துத் தேர்வு. TNTET தேர்ச்சிக்குப் பின் ஆன ஆண்டுகளுக்குக் கூடுதல் மதிப்பெண்."), stCheck},
		Apply:  applyTRB, NoticeDay: "2024-02-09", Notice: link("TRB notice No. 01/2024", "TRB அறிவிப்பு எண் 01/2024", "https://www.trb.tn.gov.in/morenotification.php?id=01/2024&language=LG-1"),
		match: regexp.MustCompile(`(?i)secondary grade teacher`),
	},
	{
		Slug: "graduate-teacher", Kind: "teaching", Name: t("Graduate teacher (classes 6 to 10)", "பட்டதாரி ஆசிரியர் (6 முதல் 10-ஆம் வகுப்பு)"),
		Posts:  t("Graduate teacher (BT assistant) and block resource teacher educator", "பட்டதாரி ஆசிரியர் (BT உதவியாளர்), வட்டார வளமையப் பயிற்றுநர்"),
		Age:    ageTRB,
		Needs:  []bd.Need{degree, {Q: "training", Any: []string{"bed"}, Maybe: []string{"deled"}, Text: t("B.Ed.", "B.Ed.")}, need("training", t("Passed the teacher eligibility test, TNTET Paper II", "ஆசிரியர் தகுதித் தேர்வு TNTET தாள் II தேர்ச்சி"), "tet2")},
		Also:   []bd.Text{marks50, t("The degree and TNTET must be in the subject of the post.", "பட்டமும் TNTET தேர்ச்சியும் பதவிக்குரிய பாடத்தில் இருக்க வேண்டும்."), t("With a degree and the elementary diploma: classes 6 to 8 only.", "பட்டத்துடன் தொடக்கக் கல்வி டிப்ளோமா மட்டும் இருந்தால்: 6 முதல் 8-ஆம் வகுப்பு வரை மட்டும்."), tamil10},
		Stages: []bd.Text{stTamil, t("Written exam. Marks are added for the years since TNTET.", "எழுத்துத் தேர்வு. TNTET தேர்ச்சிக்குப் பின் ஆன ஆண்டுகளுக்குக் கூடுதல் மதிப்பெண்."), stCheck},
		Apply:  applyTRB, NoticeDay: "2023-10-25", Notice: link("TRB notice No. 03/2023", "TRB அறிவிப்பு எண் 03/2023", "https://www.trb.tn.gov.in/morenotification.php?id=03/2023&language=LG-1"),
		match: regexp.MustCompile(`(?i)(^|[^-\s])\s*graduate\s*teacher|\bBT assistant`),
	},
	{
		Slug: "postgraduate-teacher", Kind: "teaching", Name: t("Postgraduate teacher (classes 11 and 12)", "முதுநிலைப் பட்டதாரி ஆசிரியர் (11, 12-ஆம் வகுப்பு)"),
		Posts:  t("Postgraduate assistant in government higher secondary schools", "அரசு மேல்நிலைப் பள்ளி முதுநிலைப் பட்டதாரி ஆசிரியர்"),
		Age:    ageTRB,
		Needs:  []bd.Need{pgOnly, need("training", t("B.Ed.", "B.Ed."), "bed")},
		Also:   []bd.Text{t("Physical director and computer instructor posts have other rules.", "உடற்கல்வி இயக்குநர், கணினிப் பயிற்றுநர் பதவிகளுக்கு வேறு விதிகள் உண்டு."), tamil10},
		Stages: []bd.Text{stTamil, t("Written exam in your subject", "உங்கள் பாடத்தில் எழுத்துத் தேர்வு"), stCheck},
		Apply:  applyTRB, NoticeDay: "2025-07-10", Notice: link("TRB notice No. 02/2025", "TRB அறிவிப்பு எண் 02/2025", "https://www.trb.tn.gov.in/morenotification.php?id=02/2025&language=LG-1"),
		match: regexp.MustCompile(`(?i)post\s*graduate assistant`),
	},
	{
		Slug: "nurse", Kind: "health", Name: t("Nurse in government hospitals", "அரசு மருத்துவமனைச் செவிலியர்"),
		Posts: t("Nurse, on contract at first", "செவிலியர், தொடக்கத்தில் ஒப்பந்த அடிப்படையில்"),
		Age: Age{Min: 18, Others: 32, BC: 57, SC: 57, Text: t("18 or above, up to 32. BC, MBC, SC and ST: up to 57. Persons with a disability: up to 42, or 57.",
			"18 முதல் 32 வரை. BC, MBC, SC, ST: 57 வரை. மாற்றுத்திறனாளிகள்: 42 வரை, அல்லது 57 வரை.")},
		Needs:   []bd.Need{need("training", t("Nursing diploma or degree, and registration with the Tamil Nadu Nurses and Midwives Council", "செவிலியர் டிப்ளோமா அல்லது பட்டம், தமிழ்நாடு செவிலியர் மன்றப் பதிவு"), "nurse")},
		Unclear: ptr(t("The last notice for nurses that we found is from 2019. The next one may have other rules.", "நாங்கள் கண்ட கடைசிச் செவிலியர் அறிவிப்பு 2019-ஆம் ஆண்டுடையது. அடுத்த அறிவிப்பின் விதிகள் மாறலாம்.")),
		Stages:  []bd.Text{t("One exam of diploma level: 200 questions", "டிப்ளோமா தரத்தில் ஒரே தேர்வு: 200 கேள்விகள்"), stCheck},
		Apply:   applyMRB, NoticeDay: "2019-02-07", Notice: link("MRB notice No. 02/2019", "MRB அறிவிப்பு எண் 02/2019", "https://mrb.tn.gov.in/departments_cms/uploads/tami_800/content_pdf/Nurses_Notification_07022019.pdf"),
	},
	{
		Slug: "village-health-nurse", Kind: "health", Name: t("Village health nurse", "கிராம சுகாதாரச் செவிலியர்"),
		Posts: t("Auxiliary nurse midwife or village health nurse. Only women can apply.", "துணைச் செவிலியர், கிராம சுகாதாரச் செவிலியர். பெண்கள் மட்டும் விண்ணப்பிக்கலாம்."),
		Age: Age{Min: 18, Others: 42, Text: t("18 or above, up to 42. BC, MBC, SC and ST: no limit below 60. Persons with a disability: up to 52. Destitute widows: up to 59.",
			"18 முதல் 42 வரை. BC, MBC, SC, ST: 60 வயது வரை வரம்பு இல்லை. மாற்றுத்திறனாளிகள்: 52 வரை. ஆதரவற்ற விதவை: 59 வரை.")},
		Needs: []bd.Need{
			{Q: "gender", Any: []string{"woman"}, Maybe: []string{"trans"}, Text: t("For women", "பெண்களுக்கு")},
			{Q: "passed", Any: []string{"12", "degree", "pg", "phd"}, Maybe: []string{"10", "iti", "diploma"}, Text: t("Class 12 passed", "12-ஆம் வகுப்புத் தேர்ச்சி")},
			need("training", t("Two-year health worker (female) or ANM course, and registration with the Tamil Nadu Nurses and Midwives Council", "இரண்டு ஆண்டு சுகாதாரப் பணியாளர் (பெண்) அல்லது ANM பயிற்சி, தமிழ்நாடு செவிலியர் மன்றப் பதிவு"), "anm"),
		},
		Also:   []bd.Text{t("Class 10 is enough with the 18-month course, if class 10 was passed before 15 November 2012.", "18 மாதப் பயிற்சி பெற்று, 15 நவம்பர் 2012-க்கு முன் 10-ஆம் வகுப்பு தேர்ச்சி பெற்றிருந்தால் அதுவே போதும்.")},
		Stages: []bd.Text{t("No written exam or interview: chosen by the marks of the course (50%), class 12 (30%) and class 10 (20%)", "எழுத்துத் தேர்வும் நேர்காணலும் இல்லை: பயிற்சி (50%), 12-ஆம் வகுப்பு (30%), 10-ஆம் வகுப்பு (20%) மதிப்பெண்களால் தேர்வு"), stCheck},
		Apply:  applyMRB, NoticeDay: "2023-10-11", Notice: link("MRB notice No. 10/2023", "MRB அறிவிப்பு எண் 10/2023", "https://mrb.tn.gov.in/uploads/tami_800/content_pdf/VHN_Notification_2023.pdf"),
	},
	{
		Slug: "pharmacist", Kind: "health", Name: t("Pharmacist in government hospitals", "அரசு மருத்துவமனை மருந்தாளுநர்"),
		Posts: t("Pharmacist", "மருந்தாளுநர்"),
		Age: Age{Min: 18, Others: 32, BC: 59, SC: 59, Text: t("18 or above, up to 32. BC, MBC, SC and ST: up to 59. Persons with a disability: up to 42, or 59. Ex-servicemen: up to 50, or 59.",
			"18 முதல் 32 வரை. BC, MBC, SC, ST: 59 வரை. மாற்றுத்திறனாளிகள்: 42 வரை, அல்லது 59 வரை. முன்னாள் ராணுவத்தினர்: 50 வரை, அல்லது 59 வரை.")},
		Needs:  []bd.Need{need("training", t("Pharmacy diploma or degree, and registration with the Tamil Nadu Pharmacy Council", "மருந்தியல் டிப்ளோமா அல்லது பட்டம், தமிழ்நாடு மருந்தியல் மன்றப் பதிவு"), "pharmacy")},
		Stages: []bd.Text{t("Tamil test: a pass is needed", "தமிழ்த் தகுதித் தேர்வு: தேர்ச்சி தேவை"), t("Computer-based exam: 100 questions in 2 hours", "கணினி வழித் தேர்வு: 2 மணி நேரத்தில் 100 கேள்விகள்"), stCheck},
		Apply:  applyMRB, NoticeDay: "2025-02-17", Notice: link("MRB notice No. 04/2025", "MRB அறிவிப்பு எண் 04/2025", "https://mrb.tn.gov.in/departments_cms/uploads/tami_800/content_pdf/Pharmacist_Notification_2025.pdf"),
	},
}

var ageTRB = Age{Others: 53, BC: 58, SC: 58, Text: t("Up to 53. BC, MBC, SC, ST and destitute widows: up to 58.", "53 வயது வரை. BC, MBC, SC, ST, ஆதரவற்ற விதவை: 58 வரை.")}
