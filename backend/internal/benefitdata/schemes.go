package benefitdata

func note(en, ta, code string) Link {
	return Link{t(en+" Policy Note 2026-27", ta+" கொள்கை விளக்கக் குறிப்பு 2026-27"), "https://cms.tn.gov.in/cms_migrated/document/docfiles/" + code + "_e_pn_2026_27.pdf"}
}

// Official sources.
var (
	srcRevenue    = note("Revenue Department", "வருவாய்த் துறை", "revenue")
	srcWomen      = note("Social Welfare Department", "சமூக நலத் துறை", "swwe")
	srcDisability = note("Differently Abled Welfare Department", "மாற்றுத்திறனாளிகள் நலத் துறை", "wdap")
	srcSC         = note("Social Justice Department", "சமூக நீதித் துறை", "sj")
	srcBC         = note("BC and MBC Welfare", "BC, MBC நலத் துறை", "bcmbc")
	srcLabour     = note("Labour Department", "தொழிலாளர் நலத் துறை", "lwsd")
	srcFarm       = note("Agriculture Department", "வேளாண்மைத் துறை", "agri")
	srcHealth     = note("Health Department", "மக்கள் நல்வாழ்வுத் துறை", "hfw")
	srcMSME       = note("MSME Department", "குறு, சிறு, நடுத்தரத் தொழில் துறை", "msme")
	srcCollege    = note("Higher Education Department", "உயர்கல்வித் துறை", "hedu")
	srcWeavers    = note("Handlooms Department", "கைத்தறித் துறை", "hhtk")
	srcFish       = note("Fisheries Department", "மீன்வளத் துறை", "fisheries")
	srcRural      = note("Rural Development Department", "ஊரக வளர்ச்சித் துறை", "rd")
	srcEnergy     = note("Energy Department", "எரிசக்தித் துறை", "energy")

	srcFarmers  = Link{t("Revenue Administration: farmers’ security scheme", "வருவாய் நிர்வாகம்: உழவர் பாதுகாப்புத் திட்டம்"), "https://cra.tn.gov.in/CM_UPT_t.php"}
	srcBCPage   = Link{t("BC, MBC and Minorities Welfare: schemes", "BC, MBC, சிறுபான்மையினர் நலம்: திட்டங்கள்"), "https://bcmbcmw.tn.gov.in/welfschemes.htm"}
	srcDAPage   = Link{t("Differently Abled Welfare: social security schemes", "மாற்றுத்திறனாளிகள் நலம்: சமூகப் பாதுகாப்புத் திட்டங்கள்"), "https://scd.tn.gov.in/social_sec_schemes.php"}
	srcKMUT     = Link{t("Magalir Urimai scheme website (its security certificate has expired, so your browser may warn you)", "மகளிர் உரிமைத் திட்ட இணையதளம் (அதன் பாதுகாப்புச் சான்றிதழ் காலாவதியாகிவிட்டது; உலாவி எச்சரிக்கலாம்)"), "https://kmut.tn.gov.in/about-kmut.html"}
	srcPMKisan  = Link{t("PM-KISAN website", "PM-KISAN இணையதளம்"), "https://pmkisan.gov.in"}
	srcBuilding = Link{t("Labour Department: Construction Workers Welfare Board", "தொழிலாளர் துறை: கட்டுமானத் தொழிலாளர் நல வாரியம்"), "https://labour.tn.gov.in/tncons"}
	srcSWPage   = Link{t("Social Welfare Department website", "சமூக நலத் துறை இணையதளம்"), "https://tnsocialwelfare.tn.gov.in/en"}
)

// Where to apply.
var (
	apESevai  = &Link{t("e-Sevai website", "இ-சேவை இணையதளம்"), "https://www.tnesevai.tn.gov.in"}
	apMSME    = &Link{t("MSME schemes portal", "MSME திட்ட இணையதளம்"), "https://msmeonline.tn.gov.in"}
	apBoards  = &Link{t("Workers’ welfare boards: new registration", "தொழிலாளர் நல வாரியம்: புதிய பதிவு"), "https://tnuwwb.tn.gov.in/applications/register"}
	apVetri   = &Link{t("TAHDCO: Vetri Thozhil Munaivor", "தாட்கோ: வெற்றித் தொழில் முனைவோர்"), "https://tahdco.com/schemes-and-services/vetri-thozhil-munaivor/"}
	apMannin  = &Link{t("TAHDCO: land for women", "தாட்கோ: பெண்களுக்கு நிலம்"), "https://tahdco.com/schemes-and-services/nanilam-magalir-nila-udami-thittam/"}
	apScholar = &Link{t("Tamil Nadu scholarship portal", "தமிழ்நாடு கல்வி உதவித்தொகை இணையதளம்"), "https://umisssp.tnega.org"}
	apUMIS    = &Link{t("UMIS student portal", "UMIS மாணவர் இணையதளம்"), "https://umis.tn.gov.in"}
	apJobs    = &Link{t("Employment exchange website", "வேலைவாய்ப்பு அலுவலக இணையதளம்"), "https://www.tnvelaivaaippu.gov.in"}
	apUDID    = &Link{t("Disability card (UDID) website", "மாற்றுத்திறனாளி அட்டை (UDID) இணையதளம்"), "https://swavlambancard.gov.in"}
)

// Offices.
var (
	ofTaluk    = t("Taluk office: Special Tahsildar (Social Security Scheme)", "வட்ட அலுவலகம்: தனி வட்டாட்சியர் (சமூகப் பாதுகாப்புத் திட்டம்)")
	ofWomen    = t("District Social Welfare Office", "மாவட்ட சமூக நல அலுவலகம்")
	ofDisabled = t("District Differently Abled Welfare Office", "மாவட்ட மாற்றுத்திறனாளிகள் நல அலுவலகம்")
	ofBC       = t("District Backward Classes and Minorities Welfare Office, in the Collectorate", "மாவட்ட பிற்படுத்தப்பட்டோர் மற்றும் சிறுபான்மையினர் நல அலுவலகம், மாவட்ட ஆட்சியர் வளாகம்")
	ofSC       = t("District Adi Dravidar and Tribal Welfare Office, in the Collectorate", "மாவட்ட ஆதிதிராவிடர் மற்றும் பழங்குடியினர் நல அலுவலகம், மாவட்ட ஆட்சியர் வளாகம்")
	ofTahdco   = t("TAHDCO district office", "தாட்கோ மாவட்ட அலுவலகம்")
	ofDIC      = t("District Industries Centre", "மாவட்டத் தொழில் மையம்")
	ofLabour   = t("Assistant Commissioner of Labour (Social Security Scheme) of your district", "உங்கள் மாவட்டத் தொழிலாளர் உதவி ஆணையர் (சமூகப் பாதுகாப்புத் திட்டம்)")
	ofFarm     = t("Block Agricultural Extension Centre", "வட்டார வேளாண்மை விரிவாக்க மையம்")
	ofChild    = t("District Child Protection Unit, or Child Helpline 1098", "மாவட்ட குழந்தைகள் பாதுகாப்பு அலகு, அல்லது குழந்தைகள் உதவி எண் 1098")
	ofCollege  = t("Your college or school", "உங்கள் கல்லூரி அல்லது பள்ளி")
	ofExchange = t("District Employment Office", "மாவட்ட வேலைவாய்ப்பு அலுவலகம்")
	ofFish     = t("District Fisheries Office", "மாவட்ட மீன்வள அலுவலகம்")
	ofWeavers  = t("Your Handloom Weavers’ Cooperative Society", "உங்கள் கைத்தறி நெசவாளர் கூட்டுறவுச் சங்கம்")
	ofPHC      = t("Government health centre or hospital near you", "அருகிலுள்ள அரசு சுகாதார நிலையம் அல்லது மருத்துவமனை")
)

// Papers.
var (
	dAadhaar   = t("Aadhaar card", "ஆதார் அட்டை")
	dRation    = t("Family ration card", "குடும்ப அட்டை")
	dBank      = t("Bank passbook", "வங்கிக் கணக்குப் புத்தகம்")
	dIncome    = t("Income certificate", "வருமானச் சான்றிதழ்")
	dCommunity = t("Community certificate", "சாதிச் சான்றிதழ்")
	dAge       = t("Proof of age", "வயதுச் சான்று")
	dWidow     = t("Widow certificate, or destitute widow certificate", "விதவைச் சான்றிதழ், அல்லது ஆதரவற்ற விதவைச் சான்றிதழ்")
	dDeserted  = t("Deserted woman certificate, or the court order", "கணவரால் கைவிடப்பட்டவர் சான்றிதழ், அல்லது நீதிமன்ற ஆணை")
	dDeath     = t("Death certificate", "இறப்புச் சான்றிதழ்")
	dUDID      = t("Disability identity card (UDID) and certificate", "மாற்றுத்திறனாளி அடையாள அட்டை (UDID), சான்றிதழ்")
	dMarks     = t("Mark sheets", "மதிப்பெண் சான்றிதழ்கள்")
	dLand      = t("Land papers (patta, chitta)", "நில ஆவணங்கள் (பட்டா, சிட்டா)")
	dProject   = t("Project report and price quotations", "திட்ட அறிக்கை, விலைப்புள்ளிகள்")
	dWedding   = t("Wedding invitation or marriage certificate", "திருமண அழைப்பிதழ் அல்லது திருமணச் சான்றிதழ்")
	dFirst     = t("First graduate certificate, if you are the first in your family", "குடும்பத்தின் முதல் பட்டதாரி என்றால், முதல் பட்டதாரிச் சான்றிதழ்")
)

// Steps and rules used by several schemes.
var (
	stESevai   = t("Apply on the e-Sevai website, or go to an e-Sevai centre.", "இ-சேவை இணையதளத்தில் விண்ணப்பியுங்கள், அல்லது இ-சேவை மையத்துக்குச் செல்லுங்கள்.")
	stVerify   = t("Revenue officers check the details. A decision is due within 30 days.", "வருவாய் அலுவலர்கள் விவரங்களைச் சரிபார்ப்பார்கள். 30 நாட்களுக்குள் முடிவு செய்ய வேண்டும்.")
	stSeniors  = t("If all pensions of the area are taken, you wait your turn on the list.", "உங்கள் பகுதிக்கான ஓய்வூதியங்கள் நிரம்பியிருந்தால், பட்டியலில் உங்கள் முறைக்குக் காத்திருக்க வேண்டும்.")
	stAskWomen = t("Ask the District Social Welfare Office for the form and the last date before the wedding.", "படிவத்தையும் கடைசி நாளையும் திருமணத்துக்கு முன்பே மாவட்ட சமூக நல அலுவலகத்தில் கேளுங்கள்.")
	stAskSC    = t("Ask your school, college or the district welfare office how and by when to apply this year.", "இந்த ஆண்டு எப்படி, எந்த நாளுக்குள் விண்ணப்பிக்க வேண்டும் என்று உங்கள் பள்ளி, கல்லூரி அல்லது மாவட்ட நல அலுவலகத்தில் கேளுங்கள்.")
	stUDID     = t("Get the disability identity card (UDID) first; a government hospital examines you for it.", "முதலில் மாற்றுத்திறனாளி அடையாள அட்டையைப் (UDID) பெறுங்கள்; அரசு மருத்துவமனையில் பரிசோதனை செய்வார்கள்.")
	stDisabled = t("Give the application at the District Differently Abled Welfare Office.", "மாவட்ட மாற்றுத்திறனாளிகள் நல அலுவலகத்தில் விண்ணப்பத்தைக் கொடுங்கள்.")
	stMSME     = t("Apply on the MSME schemes portal. The District Industries Centre can help.", "MSME திட்ட இணையதளத்தில் விண்ணப்பியுங்கள். மாவட்டத் தொழில் மையம் உதவும்.")
	stBank     = t("A bank checks the project and gives the loan. The subsidy comes after that.", "வங்கி திட்டத்தைச் சரிபார்த்துக் கடன் தரும். அதன் பிறகு மானியம் கிடைக்கும்.")
	stBCDist   = t("Send the application to the District Backward Classes and Minorities Welfare Office.", "விண்ணப்பத்தை மாவட்ட பிற்படுத்தப்பட்டோர் மற்றும் சிறுபான்மையினர் நல அலுவலகத்துக்கு அனுப்புங்கள்.")

	alAssets    = t("Your land, house and other fixed assets are worth ₹1 lakh or less. A free government house is not counted.", "நிலம், வீடு போன்ற அசையாச் சொத்துகளின் மதிப்பு ₹1 லட்சத்துக்குள் இருக்க வேண்டும். அரசு தந்த இலவச வீடு கணக்கில் வராது.")
	alDestitute = t("You have no one to support you.", "ஆதரிக்க யாரும் இல்லாதவராக இருக்க வேண்டும்.")
	alPoor      = t("Your family is on the below-poverty-line (BPL) list.", "உங்கள் குடும்பம் வறுமைக் கோட்டுக்குக் கீழ் (BPL) பட்டியலில் இருக்க வேண்டும்.")
	alGold      = t("₹50,000 instead of ₹25,000 for a graduate or diploma holder.", "பட்டதாரி அல்லது டிப்ளமோ முடித்தவருக்கு ₹25,000-க்குப் பதில் ₹50,000.")
	alRice      = t("Also free rice every month, and a dhoti or saree twice a year.", "மாதம்தோறும் இலவச அரிசி; ஆண்டுக்கு இருமுறை வேட்டி அல்லது சேலை.")
	alFirst     = t("It is your first course after school.", "பள்ளிக்குப் பின் படிக்கும் முதல் படிப்பாக இருக்க வேண்டும்.")
	alRecog     = t("The college and course are recognised.", "அங்கீகரிக்கப்பட்ட கல்லூரி, படிப்பாக இருக்க வேண்டும்.")
	alMedium    = t("If the school was government-aided, you studied in Tamil medium.", "அரசு உதவி பெறும் பள்ளி என்றால், தமிழ் வழியில் படித்திருக்க வேண்டும்.")
	alSpecial   = t("Age 45 is the limit in general. Up to 55 is for the special category, such as women, SC, ST, BC, MBC, minorities, disabled persons and transgender persons.", "பொதுப் பிரிவுக்கு 45 வயது வரை. பெண்கள், SC, ST, BC, MBC, சிறுபான்மையினர், மாற்றுத்திறனாளிகள், திருநர் போன்ற சிறப்புப் பிரிவினருக்கு 55 வயது வரை.")
	gold25      = t("8 gram gold coin and ₹25,000", "8 கிராம் தங்க நாணயம், ₹25,000")
)

func ask(office Text) Text {
	return t("Ask at this office how to apply: "+office.En+". The official page does not say.", "எப்படி விண்ணப்பிப்பது என்று இந்த அலுவலகத்தில் கேளுங்கள்: "+office.Ta+". அதிகாரப்பூர்வ பக்கத்தில் அது இல்லை.")
}

var pensionSteps = []Text{stESevai, stVerify, stSeniors}

var schemes = []Scheme{
	// ── Monthly help ──
	{
		Slug: "old-age-pension", Kind: "monthly", Name: t("Old age pension", "முதியோர் ஓய்வூதியம்"),
		Get: t("₹1,200 a month", "மாதம் ₹1,200"), More: []Text{alRice},
		Needs: []Need{age(60, 0)}, Also: []Text{alDestitute, alPoor},
		Docs: []Text{dAadhaar, dRation, dAge, dBank}, Steps: pensionSteps, Office: ofTaluk, Apply: apESevai, Sources: []Link{srcRevenue},
	},
	{
		Slug: "farm-workers-old-age-pension", Kind: "monthly", Name: t("Old age pension for farm workers", "விவசாயத் தொழிலாளர் முதியோர் ஓய்வூதியம்"),
		Get: t("₹1,200 a month", "மாதம் ₹1,200"), More: []Text{alRice, t("Part of the Chief Minister’s Uzhavar Pathukappu Thittam.", "முதலமைச்சரின் உழவர் பாதுகாப்புத் திட்டத்தின் ஒரு பகுதி.")},
		Needs: []Need{age(60, 0), anyOf("doing", "farmwork")}, Also: []Text{t("You own no land.", "சொந்த நிலம் இல்லாதவராக இருக்க வேண்டும்."), alDestitute, alAssets},
		Docs: []Text{dAadhaar, dRation, dAge, dBank}, Steps: pensionSteps, Office: ofTaluk, Apply: apESevai, Sources: []Link{srcRevenue},
	},
	{
		Slug: "widow-pension", Kind: "monthly", Name: t("Widow pension", "விதவை ஓய்வூதியம்"),
		Get:   t("₹1,200 a month", "மாதம் ₹1,200"),
		More:  []Text{t("There are two pensions with the same amount: the State’s from age 18, and the Indira Gandhi pension from age 40 for families below the poverty line. You get one.", "ஒரே தொகையில் இரண்டு ஓய்வூதியங்கள் உள்ளன: 18 வயது முதல் மாநில ஓய்வூதியம்; வறுமைக் கோட்டுக்குக் கீழ் உள்ளோருக்கு 40 வயது முதல் இந்திரா காந்தி ஓய்வூதியம். ஒன்று மட்டுமே கிடைக்கும்."), alRice},
		Needs: []Need{anyOf("gender", "woman"), anyOf("life", "widow"), age(18, 0)}, Also: []Text{alDestitute, alAssets},
		Docs: []Text{dWidow, dAadhaar, dRation, dBank}, Steps: pensionSteps, Office: ofTaluk, Apply: apESevai, Sources: []Link{srcRevenue},
	},
	{
		Slug: "deserted-wife-pension", Kind: "monthly", Name: t("Pension for deserted or divorced wives", "கணவரால் கைவிடப்பட்டோர், விவாகரத்து பெற்றோர் ஓய்வூதியம்"),
		Get: t("₹1,200 a month", "மாதம் ₹1,200"), More: []Text{alRice},
		Needs: []Need{anyOf("gender", "woman"), anyOf("life", "separated"), age(30, 0)},
		Also:  []Text{t("You are legally divorced, or have a court order of separation, or were left at least 5 years ago.", "சட்டப்படி விவாகரத்து, அல்லது நீதிமன்றப் பிரிவு ஆணை, அல்லது கைவிடப்பட்டு 5 ஆண்டுகள் ஆகியிருக்க வேண்டும்."), alAssets},
		Docs:  []Text{dDeserted, dAadhaar, dRation, dBank}, Steps: pensionSteps, Office: ofTaluk, Apply: apESevai, Sources: []Link{srcRevenue},
	},
	{
		Slug: "unmarried-women-pension", Kind: "monthly", Name: t("Pension for unmarried women", "திருமணமாகாத பெண்கள் ஓய்வூதியம்"),
		Get: t("₹1,200 a month", "மாதம் ₹1,200"), More: []Text{alRice},
		Needs: []Need{anyOf("gender", "woman"), anyOf("life", "single"), age(50, 0)}, Also: []Text{alAssets, alDestitute},
		Docs: []Text{t("Unmarried certificate", "திருமணமாகாதவர் சான்றிதழ்"), dAadhaar, dRation, dAge, dBank}, Steps: pensionSteps, Office: ofTaluk, Apply: apESevai, Sources: []Link{srcRevenue},
	},
	{
		Slug: "transgender-pension", Kind: "monthly", Name: t("Pension for transgender persons", "திருநர் ஓய்வூதியம்"),
		Get:   t("₹1,000 a month", "மாதம் ₹1,000"),
		Needs: []Need{anyOf("gender", "trans"), age(40, 0)}, Also: []Text{alDestitute},
		Docs: []Text{t("Transgender identity card (Thirunangaikal app)", "திருநர் அடையாள அட்டை (திருநங்கைகள் செயலி)"), dAadhaar, dRation, dBank}, Steps: []Text{ask(ofWomen)}, Office: ofWomen, Sources: []Link{srcWomen, srcSWPage},
	},
	{
		Slug: "magalir-urimai", Kind: "monthly", Name: t("Magalir Urimai: monthly aid for women", "மகளிர் உரிமைத் தொகை"),
		Get:     t("₹1,000 a month", "மாதம் ₹1,000"),
		Needs:   []Need{anyOf("gender", "woman", "trans"), age(21, 0), income(250000)},
		Also:    []Text{t("You are the woman who heads the family on the ration card. One person per card.", "குடும்ப அட்டையின்படி குடும்பத் தலைவியாக இருக்க வேண்டும். ஓர் அட்டைக்கு ஒருவர் மட்டும்."), t("The family has less than 5 acres of wet land or 10 acres of dry land, and uses less than 3,600 units of electricity a year.", "குடும்பத்துக்கு 5 ஏக்கருக்குக் குறைவான நன்செய் அல்லது 10 ஏக்கருக்குக் குறைவான புன்செய் நிலம்; ஆண்டுக்கு 3,600 யூனிட்டுக்குக் குறைவான மின்சாரப் பயன்பாடு."), t("No one in the family is a government employee or pensioner, pays income tax, or owns a car, jeep or tractor.", "குடும்பத்தில் யாரும் அரசு ஊழியர், ஓய்வூதியர், வருமான வரி செலுத்துபவர் அல்லது கார், ஜீப், டிராக்டர் வைத்திருப்பவராக இருக்கக் கூடாது.")},
		Unclear: help("The official website does not say whether new applications are taken now. Ask at an e-Sevai centre.", "புதிய விண்ணப்பங்கள் இப்போது ஏற்கப்படுகின்றனவா என்று அதிகாரப்பூர்வ இணையதளத்தில் இல்லை. இ-சேவை மையத்தில் கேளுங்கள்."),
		Docs:    []Text{dAadhaar, dRation, dBank, t("Electricity bill", "மின் கட்டண ரசீது")}, Steps: []Text{t("Ask at an e-Sevai centre whether you can apply now.", "இப்போது விண்ணப்பிக்க முடியுமா என்று இ-சேவை மையத்தில் கேளுங்கள்."), t("If you applied and were refused, appeal through an e-Sevai centre within 30 days of the message.", "விண்ணப்பம் நிராகரிக்கப்பட்டிருந்தால், குறுஞ்செய்தி வந்த 30 நாட்களுக்குள் இ-சேவை மையம் வழியாக மேல்முறையீடு செய்யுங்கள்.")},
		Office: t("e-Sevai centre; appeals go to the Revenue Divisional Officer", "இ-சேவை மையம்; மேல்முறையீடு வருவாய் கோட்டாட்சியருக்கு"), Sources: []Link{srcKMUT},
	},
	{
		Slug: "family-benefit", Kind: "monthly", Name: t("Help when the main earner dies", "வருவாய் ஈட்டுபவர் இறந்தால் உதவி"),
		Get:   t("₹20,000 once", "ஒருமுறை ₹20,000"),
		More:  []Text{t("The same amount is given for a death by accident in one of 44 listed jobs; injuries get ₹7,500 to ₹15,000.", "பட்டியலில் உள்ள 44 தொழில்களில் விபத்தில் இறந்தாலும் இதே தொகை; காயங்களுக்கு ₹7,500 முதல் ₹15,000.")},
		Needs: []Need{anyOf("life", "earner")}, Also: []Text{t("The person who died was 18 to 59 years old and the main earner.", "இறந்தவர் 18 முதல் 59 வயதுக்குள், முக்கிய வருவாய் ஈட்டுபவராக இருந்திருக்க வேண்டும்."), alPoor},
		Docs: []Text{dDeath, t("Legal heir certificate", "வாரிசுச் சான்றிதழ்"), dAadhaar, dRation, dBank}, Steps: []Text{stESevai, stVerify}, Office: ofTaluk, Apply: apESevai, Sources: []Link{srcRevenue},
	},
	{
		Slug: "child-sponsorship", Kind: "monthly", Name: t("Sponsorship for children (Mission Vatsalya)", "குழந்தைகளுக்கான நிதி ஆதரவு (மிஷன் வத்சல்யா)"),
		Get:   t("₹4,000 a month until age 18", "18 வயது வரை மாதம் ₹4,000"),
		Needs: []Need{age(0, 17), anyOf("life", "orphan")}, Also: []Text{t("Also for children of a divorced or abandoned mother, or of parents who are seriously ill or cannot care for them.", "விவாகரத்து பெற்ற, கைவிடப்பட்ட தாயின் குழந்தைகளுக்கும், கடும் நோயால் அல்லது வேறு காரணத்தால் பெற்றோர் பராமரிக்க முடியாத குழந்தைகளுக்கும் உண்டு."), t("Family income up to ₹72,000 a year in villages, ₹96,000 in towns.", "குடும்ப ஆண்டு வருமானம் கிராமத்தில் ₹72,000, நகரத்தில் ₹96,000 வரை.")},
		Docs: []Text{t("Child’s birth certificate and Aadhaar card", "குழந்தையின் பிறப்புச் சான்றிதழ், ஆதார் அட்டை"), dDeath, dIncome, dRation, dBank}, Steps: []Text{ask(ofChild)}, Office: ofChild, Sources: []Link{srcWomen},
	},
	{
		Slug: "anbu-karangal", Kind: "monthly", Name: t("Anbu Karangal: help for children without parents", "அன்புக் கரங்கள்: பெற்றோரை இழந்த குழந்தைகளுக்கு உதவி"),
		Get:   t("₹2,000 a month until age 18", "18 வயது வரை மாதம் ₹2,000"),
		Needs: []Need{age(0, 17), anyOf("life", "orphan")}, Also: []Text{t("Both parents have died, or one died and the other left, is disabled, terminally ill or in prison.", "பெற்றோர் இருவரும் இறந்திருக்க வேண்டும்; அல்லது ஒருவர் இறந்து மற்றவர் கைவிட்டவர், மாற்றுத்திறனாளி, தீரா நோயாளி அல்லது சிறையில் இருப்பவராக இருக்க வேண்டும்."), t("A relative or another caregiver looks after the child.", "உறவினர் அல்லது வேறு பராமரிப்பாளர் குழந்தையைப் பார்த்துக்கொள்ள வேண்டும்.")},
		Docs: []Text{t("Child’s birth certificate and Aadhaar card", "குழந்தையின் பிறப்புச் சான்றிதழ், ஆதார் அட்டை"), dDeath, dRation, dBank}, Steps: []Text{ask(ofChild)}, Office: ofChild, Sources: []Link{srcWomen},
	},

	// ── Studies ──
	{
		Slug: "pudhumai-penn", Kind: "study", Name: t("Pudhumai Penn: monthly aid for college girls", "புதுமைப் பெண்: கல்லூரி மாணவிகளுக்கு மாத உதவி"),
		Get: t("₹1,000 a month until the course ends", "படிப்பு முடியும் வரை மாதம் ₹1,000"), More: []Text{t("You can get it along with other scholarships. There is no income limit.", "மற்ற உதவித்தொகைகளுடன் சேர்த்துப் பெறலாம். வருமான வரம்பு இல்லை.")},
		Needs: []Need{anyOf("gender", "woman"), anyOf("doing", "study"), anyOf("study", "iti", "degree"), anyOf("school", "gov", "aided")},
		Also:  []Text{t("You studied there from class 6 to 12.", "6 முதல் 12-ஆம் வகுப்பு வரை அங்கே படித்திருக்க வேண்டும்."), alMedium, alFirst, alRecog},
		Docs:  []Text{dAadhaar, dBank, dMarks, t("School transfer certificate", "பள்ளி மாற்றுச் சான்றிதழ்")}, Steps: []Text{t("Your college helps you apply online and confirms twice a year that you still study.", "இணையவழியில் விண்ணப்பிக்க உங்கள் கல்லூரி உதவும்; நீங்கள் படிப்பதை ஆண்டுக்கு இருமுறை உறுதி செய்யும்.")}, Office: ofCollege, Apply: apUMIS, Sources: []Link{srcWomen, srcSWPage},
	},
	{
		Slug: "tamil-pudhalvan", Kind: "study", Name: t("Tamil Pudhalvan: monthly aid for college boys", "தமிழ்ப் புதல்வன்: கல்லூரி மாணவர்களுக்கு மாத உதவி"),
		Get: t("₹1,000 a month until the course ends", "படிப்பு முடியும் வரை மாதம் ₹1,000"), More: []Text{t("You can get it along with other scholarships. There is no income limit.", "மற்ற உதவித்தொகைகளுடன் சேர்த்துப் பெறலாம். வருமான வரம்பு இல்லை.")},
		Needs: []Need{anyOf("gender", "man"), anyOf("doing", "study"), anyOf("study", "iti", "degree"), anyOf("school", "gov", "aided")},
		Also:  []Text{t("You studied there from class 6 to 12.", "6 முதல் 12-ஆம் வகுப்பு வரை அங்கே படித்திருக்க வேண்டும்."), alMedium, alFirst, alRecog},
		Docs:  []Text{dAadhaar, dBank, dMarks, t("School transfer certificate", "பள்ளி மாற்றுச் சான்றிதழ்")}, Steps: []Text{t("Apply on the UMIS portal through your college. It confirms twice a year that you still study.", "உங்கள் கல்லூரி வழியாக UMIS இணையதளத்தில் விண்ணப்பியுங்கள். நீங்கள் படிப்பதை ஆண்டுக்கு இருமுறை கல்லூரி உறுதி செய்யும்.")}, Office: ofCollege, Apply: apUMIS, Sources: []Link{srcWomen, srcSWPage},
	},
	{
		Slug: "transgender-students", Kind: "study", Name: t("Monthly aid for transgender students", "திருநர் மாணவர்களுக்கு மாத உதவி"),
		Get: t("₹1,000 a month for college", "கல்லூரிப் படிப்புக்கு மாதம் ₹1,000"), More: []Text{t("Private school and non-Tamil medium students can get it too.", "தனியார் பள்ளியிலும், தமிழ் அல்லாத வழியிலும் படித்தவர்களும் பெறலாம்.")},
		Needs: []Need{anyOf("gender", "trans"), anyOf("doing", "study"), anyOf("study", "iti", "degree")}, Also: []Text{alFirst, alRecog},
		Docs: []Text{t("Transgender identity card (Thirunangaikal app)", "திருநர் அடையாள அட்டை (திருநங்கைகள் செயலி)"), dAadhaar, dBank, dMarks}, Steps: []Text{ask(ofWomen)}, Office: ofWomen, Sources: []Link{srcWomen},
	},
	{
		Slug: "sc-st-scholarship", Kind: "study", Name: t("Scholarship after class 10 for SC and ST students", "SC, ST மாணவர்களுக்கு 10-ஆம் வகுப்புக்குப் பின் கல்வி உதவித்தொகை"),
		Get: t("College fees, and ₹2,500 to ₹13,500 a year", "கல்விக் கட்டணம், ஆண்டுக்கு ₹2,500 முதல் ₹13,500"), More: []Text{t("The yearly amount depends on the course and on whether you stay in a hostel. ITI students get fees and allowance together: ₹15,500 to ₹20,800.", "ஆண்டுத் தொகை படிப்பையும், விடுதியில் தங்குவதையும் பொறுத்தது. ITI மாணவர்களுக்குக் கட்டணமும் உதவியும் சேர்த்து ₹15,500 முதல் ₹20,800.")},
		Needs: []Need{anyOf("community", "sc", "scc", "st"), anyOf("doing", "study"), anyOf("study", "11-12", "iti", "degree", "pg"), income(250000)},
		Docs:  []Text{dCommunity, dIncome, dAadhaar, dBank, dMarks}, Steps: []Text{stAskSC, t("The money goes to your bank account, so link it with your Aadhaar.", "பணம் வங்கிக் கணக்குக்கு வரும்; கணக்கை ஆதாருடன் இணையுங்கள்.")}, Office: ofSC, Apply: apScholar, Sources: []Link{srcSC},
	},
	{
		Slug: "sc-st-school-scholarship", Kind: "study", Name: t("Scholarship in class 9 and 10 for SC and ST students", "SC, ST மாணவர்களுக்கு 9, 10-ஆம் வகுப்பு கல்வி உதவித்தொகை"),
		Get: t("₹3,000 to ₹7,000 a year", "ஆண்டுக்கு ₹3,000 முதல் ₹7,000"), More: []Text{t("SC: ₹3,500, or ₹7,000 in a hostel. ST: ₹3,000, or ₹6,250 in a hostel, books included.", "SC: ₹3,500; விடுதியில் ₹7,000. ST: ₹3,000; விடுதியில் ₹6,250 (புத்தகம் சேர்த்து).")},
		Needs: []Need{anyOf("community", "sc", "st").maybe("scc"), anyOf("doing", "study"), anyOf("study", "9-10"), income(250000)},
		Docs:  []Text{dCommunity, dIncome, dAadhaar, dBank}, Steps: []Text{stAskSC}, Office: ofCollege, Apply: apScholar, Sources: []Link{srcSC},
	},
	{
		Slug: "sc-st-girls-incentive", Kind: "study", Name: t("Yearly incentive for SC and ST school girls", "SC, ST பள்ளி மாணவிகளுக்கு ஆண்டு ஊக்கத்தொகை"),
		Get: t("₹500 to ₹1,500 a year", "ஆண்டுக்கு ₹500 முதல் ₹1,500"), More: []Text{t("Class 3 to 5: ₹500. Class 6: ₹1,000. Class 7 and 8: ₹1,500. There is no income limit.", "3 முதல் 5-ஆம் வகுப்பு: ₹500. 6-ஆம் வகுப்பு: ₹1,000. 7, 8-ஆம் வகுப்பு: ₹1,500. வருமான வரம்பு இல்லை.")},
		Needs: []Need{anyOf("gender", "woman"), anyOf("community", "sc", "scc", "st"), anyOf("doing", "study"), anyOf("study", "1-5", "6-8"), anyOf("school", "gov", "aided")}, Also: []Text{t("She is in class 3 or above.", "3-ஆம் வகுப்பு அல்லது அதற்கு மேல் படிக்க வேண்டும்.")},
		Docs: []Text{dCommunity, dAadhaar, dBank}, Steps: []Text{t("The school sends the list. Check with the headteacher that her name and bank account are correct.", "பள்ளியே பட்டியலை அனுப்பும். மாணவியின் பெயரும் வங்கிக் கணக்கும் சரியாக உள்ளதா என்று தலைமையாசிரியரிடம் கேளுங்கள்.")}, Office: ofCollege, Sources: []Link{srcSC},
	},
	{
		Slug: "sc-st-free-fees", Kind: "study", Name: t("No fees for SC and ST students in government colleges", "அரசுக் கல்லூரிகளில் SC, ST மாணவர்களுக்குக் கட்டணம் இல்லை"),
		Get: t("Tuition, special and exam fees paid", "கற்பிப்பு, சிறப்பு, தேர்வுக் கட்டணங்கள் இலவசம்"), More: []Text{t("There is no income limit. Women in postgraduate courses get special and exam fees.", "வருமான வரம்பு இல்லை. முதுநிலை படிக்கும் பெண்களுக்குச் சிறப்பு, தேர்வுக் கட்டணங்கள் இலவசம்.")},
		Needs: []Need{anyOf("community", "sc", "scc", "st"), anyOf("doing", "study"), anyOf("study", "1-5", "6-8", "9-10", "11-12", "iti", "degree").maybe("pg")}, Also: []Text{t("You study in a government or government-aided school or college.", "அரசு அல்லது அரசு உதவி பெறும் பள்ளி, கல்லூரியில் படிக்க வேண்டும்.")},
		Docs: []Text{dCommunity, dAadhaar}, Steps: []Text{stAskSC}, Office: ofCollege, Sources: []Link{srcSC},
	},
	{
		Slug: "sc-phd-scholarship", Kind: "study", Name: t("PhD scholarship for Adi Dravidar students", "ஆதிதிராவிடர் மாணவர்களுக்கு PhD உதவித்தொகை"),
		Get: t("₹1 lakh a year", "ஆண்டுக்கு ₹1 லட்சம்"), More: []Text{t("2,000 students are chosen every year.", "ஆண்டுதோறும் 2,000 மாணவர்கள் தேர்ந்தெடுக்கப்படுகிறார்கள்.")},
		Needs: []Need{anyOf("community", "sc").maybe("scc", "st"), anyOf("doing", "study"), anyOf("study", "phd"), income(800000)}, Also: []Text{t("You are a full-time PhD student.", "முழுநேர PhD மாணவராக இருக்க வேண்டும்.")},
		Docs: []Text{dCommunity, dIncome, dAadhaar, dBank}, Steps: []Text{stAskSC}, Office: ofSC, Sources: []Link{srcSC},
	},
	{
		Slug: "overseas-scholarship", Kind: "study", Name: t("Annal Ambedkar scholarship to study abroad", "அண்ணல் அம்பேத்கர் அயல்நாட்டு உயர்கல்வி உதவித்தொகை"),
		Get: t("Up to ₹36 lakh a year", "ஆண்டுக்கு ₹36 லட்சம் வரை"), More: []Text{t("Up to ₹36 lakh if the family earns up to ₹8 lakh a year, and up to ₹24 lakh if it earns up to ₹12 lakh.", "குடும்ப வருமானம் ₹8 லட்சம் வரை என்றால் ₹36 லட்சம் வரை; ₹12 லட்சம் வரை என்றால் ₹24 லட்சம் வரை.")},
		Needs: []Need{anyOf("community", "sc", "scc", "st"), anyOf("doing", "study"), anyOf("study", "degree", "pg", "phd"), income(1200000)}, Also: []Text{t("You have a place for a postgraduate or PhD course in a university among the first 1,000 of the QS world ranking.", "QS உலகத் தரவரிசையில் முதல் 1,000 இடங்களுக்குள் உள்ள பல்கலைக்கழகத்தில் முதுநிலை அல்லது PhD இடம் கிடைத்திருக்க வேண்டும்.")},
		Docs: []Text{dCommunity, dIncome, t("Admission letter of the university", "பல்கலைக்கழகச் சேர்க்கைக் கடிதம்"), t("Passport", "கடவுச்சீட்டு"), dMarks}, Steps: []Text{ask(ofSC)}, Office: ofSC, Sources: []Link{srcSC},
	},
	{
		Slug: "bc-mbc-scholarship", Kind: "study", Name: t("College scholarship for BC, MBC and DNC students", "BC, MBC, DNC மாணவர்களுக்குக் கல்லூரிக் கல்வி உதவித்தொகை"),
		Get: t("Tuition, book, special and exam fees", "கற்பிப்பு, புத்தகம், சிறப்பு, தேர்வுக் கட்டணங்கள்"), More: []Text{t("College hostel students also get ₹4,000 a year.", "கல்லூரி விடுதியில் தங்குவோருக்கு ஆண்டுக்குக் கூடுதலாக ₹4,000.")},
		Needs: []Need{anyOf("community", "bc", "mbc"), anyOf("doing", "study"), anyOf("study", "iti", "degree", "pg", "phd"), income(250000)}, Also: []Text{t("In a private college, you were admitted under the government quota.", "தனியார் கல்லூரி என்றால், அரசு ஒதுக்கீட்டில் சேர்ந்திருக்க வேண்டும்.")},
		Docs: []Text{dCommunity, dIncome, dFirst, dAadhaar, dBank, dMarks}, Steps: []Text{t("Get the form from your college and give it back there with the papers.", "படிவத்தை உங்கள் கல்லூரியில் வாங்கி, ஆவணங்களுடன் அங்கேயே கொடுங்கள்."), t("For doubts, ask the District Backward Classes and Minorities Welfare Office.", "சந்தேகங்களுக்கு மாவட்ட பிற்படுத்தப்பட்டோர் மற்றும் சிறுபான்மையினர் நல அலுவலகத்தைக் கேளுங்கள்.")}, Office: ofCollege, Apply: apScholar, Sources: []Link{srcBC, srcBCPage},
	},
	{
		Slug: "iit-iim-scholarship", Kind: "study", Name: t("Scholarship at IIT, IIM, NIT and central universities", "IIT, IIM, NIT, மத்திய பல்கலைக்கழக மாணவர்களுக்கு உதவித்தொகை"),
		Get:   t("Up to ₹2 lakh a year", "ஆண்டுக்கு ₹2 லட்சம் வரை"),
		Needs: []Need{anyOf("community", "bc", "mbc"), anyOf("doing", "study"), anyOf("study", "degree", "pg"), income(250000)}, Also: []Text{t("You are from Tamil Nadu and study in an IIT, IIM, NIT, IIIT or central university.", "தமிழ்நாட்டைச் சேர்ந்தவராக, IIT, IIM, NIT, IIIT அல்லது மத்தியப் பல்கலைக்கழகத்தில் படிக்க வேண்டும்.")},
		Docs: []Text{dCommunity, dIncome, dMarks, dAadhaar, dBank}, Steps: []Text{t("Fill in the form from the department’s page and give it to your institution.", "துறையின் பக்கத்தில் உள்ள படிவத்தை நிரப்பி உங்கள் கல்வி நிறுவனத்தில் கொடுங்கள்."), t("Your institution agrees and sends it to the Commissioner of Backward Classes Welfare, Chepauk, Chennai.", "நிறுவனம் ஒப்புதல் தந்து, சென்னை சேப்பாக்கம் பிற்படுத்தப்பட்டோர் நல ஆணையருக்கு அனுப்பும்.")}, Office: ofBC, Apply: &srcBCPage, Sources: []Link{srcBC, srcBCPage},
	},
	{
		Slug: "mbc-girls-incentive", Kind: "study", Name: t("Yearly incentive for village girls of MBC and DNC", "MBC, DNC கிராமப்புற மாணவிகளுக்கு ஆண்டு ஊக்கத்தொகை"),
		Get: t("₹500 to ₹1,000 a year", "ஆண்டுக்கு ₹500 முதல் ₹1,000"), More: []Text{t("Class 3 to 5: ₹500. Class 6: ₹1,000.", "3 முதல் 5-ஆம் வகுப்பு: ₹500. 6-ஆம் வகுப்பு: ₹1,000.")},
		Needs: []Need{anyOf("gender", "woman"), anyOf("community", "mbc"), anyOf("doing", "study"), anyOf("study", "1-5", "6-8"), anyOf("school", "gov", "aided"), income(100000)}, Also: []Text{t("The school is in a village, and she is in class 3 to 6.", "கிராமப்புறப் பள்ளியில் 3 முதல் 6-ஆம் வகுப்புக்குள் படிக்க வேண்டும்.")},
		Docs: []Text{dCommunity, dIncome, dAadhaar, dBank}, Steps: []Text{t("Ask the headteacher to add her name.", "பெயரைச் சேர்க்கத் தலைமையாசிரியரிடம் கேளுங்கள்.")}, Office: ofCollege, Apply: apScholar, Sources: []Link{srcBC},
	},
	{
		Slug: "free-bicycle", Kind: "study", Name: t("Free bicycle in class 11", "11-ஆம் வகுப்பில் இலவச மிதிவண்டி"),
		Get:   t("A bicycle, helmet and water bottle", "மிதிவண்டி, தலைக்கவசம், தண்ணீர் பாட்டில்"),
		Needs: []Need{anyOf("doing", "study"), anyOf("study", "11-12"), anyOf("school", "gov", "aided")}, Also: []Text{t("You are in class 11 and do not live in a residential school.", "11-ஆம் வகுப்பில் படிக்க வேண்டும்; உண்டு உறைவிடப் பள்ளியில் தங்கக் கூடாது.")},
		Steps: []Text{t("You need not apply. The school gives it.", "விண்ணப்பிக்கத் தேவையில்லை. பள்ளியே வழங்கும்.")}, Office: ofCollege, Sources: []Link{srcBC, srcBCPage},
	},
	{
		Slug: "bc-mbc-hostel", Kind: "study", Name: t("Free hostel for BC, MBC and DNC students", "BC, MBC, DNC மாணவர்களுக்கு இலவச விடுதி"),
		Get:   t("Free stay and food", "இலவசத் தங்குமிடம், உணவு"),
		Needs: []Need{anyOf("community", "bc", "mbc"), anyOf("doing", "study"), income(200000)}, Also: []Text{t("For boys, home is more than 8 km from the school or college.", "மாணவர்களுக்கு: வீடு பள்ளி அல்லது கல்லூரியிலிருந்து 8 கி.மீ.க்கு மேல் இருக்க வேண்டும்.")},
		Docs: []Text{dCommunity, dIncome, dMarks, dAadhaar}, Steps: []Text{t("Get the printed form from the hostel warden or the district office, and give it back there.", "அச்சிட்ட படிவத்தை விடுதிக் காப்பாளர் அல்லது மாவட்ட அலுவலகத்தில் பெற்று, அங்கேயே கொடுங்கள்.")}, Office: ofBC, Sources: []Link{srcBC, srcBCPage},
	},
	{
		Slug: "first-graduate-fees", Kind: "study", Name: t("First graduate: tuition fee concession", "முதல் பட்டதாரி: கற்பிப்புக் கட்டணச் சலுகை"),
		Get: t("Tuition fee concession in engineering colleges", "பொறியியல் கல்லூரிகளில் கற்பிப்புக் கட்டணச் சலுகை"), More: []Text{t("For students of all communities.", "எல்லாப் பிரிவு மாணவர்களுக்கும் உண்டு.")},
		Needs: []Need{anyOf("doing", "study"), anyOf("study", "degree")}, Also: []Text{t("No one in your family has a degree.", "குடும்பத்தில் யாரும் பட்டம் பெற்றிருக்கக் கூடாது."), t("You joined an engineering college through the State’s counselling.", "மாநிலக் கலந்தாய்வு மூலம் பொறியியல் கல்லூரியில் சேர்ந்திருக்க வேண்டும்.")},
		Docs: []Text{t("First graduate certificate", "முதல் பட்டதாரிச் சான்றிதழ்"), dAadhaar}, Steps: []Text{t("Get the first graduate certificate through e-Sevai before counselling.", "கலந்தாய்வுக்கு முன்பே இ-சேவை மூலம் முதல் பட்டதாரிச் சான்றிதழ் பெறுங்கள்."), t("Ask for the concession when you register for counselling.", "கலந்தாய்வுக்குப் பதிவு செய்யும்போது சலுகையைக் கேளுங்கள்.")}, Office: ofCollege, Apply: apESevai, Sources: []Link{srcCollege},
	},

	// ── Family and marriage ──
	{
		Slug: "maternity-aid", Kind: "family", Name: t("Dr. Muthulakshmi Reddy maternity aid", "டாக்டர் முத்துலட்சுமி ரெட்டி மகப்பேறு நிதியுதவி"),
		Get: t("Up to ₹18,000 and two nutrition kits", "₹18,000 வரை, இரண்டு ஊட்டச்சத்துப் பெட்டகங்கள்"), More: []Text{t("It is paid in parts, from the 4th month of pregnancy to the 9th month of the baby.", "கர்ப்பத்தின் 4-ஆம் மாதம் முதல் குழந்தையின் 9-ஆம் மாதம் வரை தவணைகளாகக் கிடைக்கும்."), t("The third and later births get ₹8,000.", "மூன்றாவது மற்றும் அதற்கு மேற்பட்ட குழந்தைகளுக்கு ₹8,000.")},
		Needs: []Need{anyOf("life", "pregnant")}, Also: []Text{t("You belong to a listed group: SC, ST, below the poverty line, disabled, or holding a food security ration card, e-Shram card or PM-JAY cover.", "பட்டியலில் உள்ள பிரிவினராக இருக்க வேண்டும்: SC, ST, வறுமைக் கோட்டுக்குக் கீழ், மாற்றுத்திறனாளி, உணவுப் பாதுகாப்பு குடும்ப அட்டை, e-Shram அட்டை அல்லது PM-JAY காப்பீடு உள்ளவர்."), t("You go for the check-ups, and the baby gets the vaccines on time.", "பரிசோதனைகளுக்குச் செல்ல வேண்டும்; குழந்தைக்கு உரிய காலத்தில் தடுப்பூசி போட வேண்டும்.")},
		Docs: []Text{dAadhaar, dBank, dRation, t("Pregnancy registration (PICME) number", "கர்ப்பப் பதிவு (PICME) எண்")}, Steps: []Text{t("Register the pregnancy early with the village or urban health nurse.", "கிராம அல்லது நகர்ப்புற சுகாதாரச் செவிலியரிடம் கர்ப்பத்தை விரைவில் பதிவு செய்யுங்கள்."), t("Give her your bank account number for the payments.", "தொகை பெற வங்கிக் கணக்கு எண்ணைக் கொடுங்கள்.")}, Office: ofPHC, Sources: []Link{srcHealth},
	},
	{
		Slug: "gold-ring-newborn", Kind: "family", Name: t("Thaimaaman gold ring for a newborn", "தாய்மாமன் தங்க மோதிரம்"),
		Get:   t("A 1 gram gold ring for the baby", "குழந்தைக்கு 1 கிராம் தங்க மோதிரம்"),
		Needs: []Need{anyOf("life", "pregnant")}, Also: []Text{t("The baby is born in a government hospital or health centre. It does not matter which child it is.", "அரசு மருத்துவமனை அல்லது சுகாதார நிலையத்தில் பிறக்க வேண்டும். எத்தனையாவது குழந்தை என்பது பொருட்டல்ல.")},
		Steps: []Text{t("Ask at the hospital where the baby is born.", "குழந்தை பிறக்கும் மருத்துவமனையில் கேளுங்கள்.")}, Office: ofPHC, Sources: []Link{srcHealth},
	},
	{
		Slug: "girl-child-protection", Kind: "family", Name: t("Chief Minister’s Girl Child Protection Scheme", "முதலமைச்சரின் பெண் குழந்தைப் பாதுகாப்புத் திட்டம்"),
		Get: t("₹50,000 deposit for one girl, ₹25,000 each for two", "ஒரு பெண் குழந்தைக்கு ₹50,000; இருவருக்கு தலா ₹25,000 வைப்பு"), More: []Text{t("She gets the money with interest at 18, if she wrote the class 10 public exam.", "10-ஆம் வகுப்புப் பொதுத்தேர்வு எழுதியிருந்தால், 18 வயதில் வட்டியுடன் தொகை கிடைக்கும்."), t("From the 6th year she also gets ₹1,800 a year for studies.", "6-ஆம் ஆண்டு முதல் படிப்புக்கு ஆண்டுக்கு ₹1,800.")},
		Needs: []Need{anyOf("life", "daughters"), income(120000)}, Also: []Text{t("One parent had a family planning operation before age 40.", "பெற்றோரில் ஒருவர் 40 வயதுக்குள் குடும்பக் கட்டுப்பாடு அறுவை சிகிச்சை செய்திருக்க வேண்டும்."), t("Ask by what age of the child you must apply; the official page does not say.", "குழந்தையின் எந்த வயதுக்குள் விண்ணப்பிக்க வேண்டும் என்று கேளுங்கள்; அதிகாரப்பூர்வ பக்கத்தில் இல்லை.")},
		Docs: []Text{t("Birth certificates of the children", "குழந்தைகளின் பிறப்புச் சான்றிதழ்கள்"), t("Family planning operation certificate", "குடும்பக் கட்டுப்பாடு அறுவை சிகிச்சைச் சான்றிதழ்"), t("No male child certificate", "ஆண் குழந்தை இல்லை என்ற சான்றிதழ்"), dIncome, dRation}, Steps: []Text{ask(ofWomen)}, Office: ofWomen, Sources: []Link{srcWomen, srcSWPage},
	},
	{
		Slug: "inter-caste-marriage", Kind: "family", Name: t("Help for inter-caste marriages", "சாதி மறுப்புத் திருமண உதவி"),
		Get: gold25, More: []Text{alGold, t("There is no income limit.", "வருமான வரம்பு இல்லை.")},
		Needs: []Need{anyOf("life", "marrying")}, Also: []Text{t("One of you is SC or ST and the other is not, or one is from a forward community and the other BC or MBC.", "ஒருவர் SC அல்லது ST, மற்றவர் வேறு பிரிவு; அல்லது ஒருவர் முற்பட்ட பிரிவு, மற்றவர் BC அல்லது MBC."), t("The bride has passed class 10. Ask the office, since the official page is not consistent about this.", "மணமகள் 10-ஆம் வகுப்பு தேர்ச்சி. இது குறித்து அதிகாரப்பூர்வ பக்கம் ஒரே மாதிரி சொல்லவில்லை; அலுவலகத்தில் கேளுங்கள்.")},
		Docs: []Text{t("Community certificates of both", "இருவரின் சாதிச் சான்றிதழ்கள்"), t("Inter-caste marriage certificate", "கலப்புத் திருமணச் சான்றிதழ்"), dMarks, dAadhaar, dBank}, Steps: []Text{t("Ask the District Social Welfare Office for the form and the last date, soon after the wedding.", "திருமணம் முடிந்த உடனே, படிவத்தையும் கடைசி நாளையும் மாவட்ட சமூக நல அலுவலகத்தில் கேளுங்கள்.")}, Office: ofWomen, Sources: []Link{srcWomen, srcSWPage},
	},
	{
		Slug: "widow-remarriage", Kind: "family", Name: t("Help when a widow marries again", "விதவை மறுமண உதவி"),
		Get: gold25, More: []Text{alGold, t("There is no income limit.", "வருமான வரம்பு இல்லை.")},
		Needs: []Need{anyOf("gender", "woman"), anyOf("life", "widow"), anyOf("life", "marrying")},
		Docs:  []Text{dWidow, t("Death certificate of the first husband", "முதல் கணவரின் இறப்புச் சான்றிதழ்"), dWedding, dAadhaar, dBank}, Steps: []Text{stAskWomen}, Office: ofWomen, Sources: []Link{srcWomen, srcSWPage},
	},
	{
		Slug: "widows-daughter-marriage", Kind: "family", Name: t("Help for the marriage of a widow’s daughter", "விதவையின் மகள் திருமண உதவி"),
		Get: gold25, More: []Text{alGold},
		Needs: []Need{anyOf("gender", "woman"), anyOf("life", "marrying"), income(120000)}, Also: []Text{t("The bride’s mother is a widow.", "மணமகளின் தாய் கைம்பெண்ணாக இருக்க வேண்டும்.")},
		Docs: []Text{t("The mother’s widow certificate", "தாயின் விதவைச் சான்றிதழ்"), dIncome, dWedding, dAge, dAadhaar, dBank}, Steps: []Text{stAskWomen}, Office: ofWomen, Sources: []Link{srcWomen, srcSWPage},
	},
	{
		Slug: "orphan-girl-marriage", Kind: "family", Name: t("Help for the marriage of an orphan girl", "பெற்றோர் இல்லாத பெண் திருமண உதவி"),
		Get: gold25, More: []Text{alGold, t("There is no income limit.", "வருமான வரம்பு இல்லை.")},
		Needs: []Need{anyOf("gender", "woman"), anyOf("life", "orphan"), anyOf("life", "marrying")}, Also: []Text{t("Both parents have died.", "பெற்றோர் இருவரும் இறந்திருக்க வேண்டும்.")},
		Docs: []Text{t("Death certificates of both parents", "பெற்றோர் இருவரின் இறப்புச் சான்றிதழ்கள்"), dWedding, dAge, dAadhaar, dBank}, Steps: []Text{stAskWomen}, Office: ofWomen, Sources: []Link{srcWomen, srcSWPage},
	},
	{
		Slug: "disability-marriage", Kind: "family", Name: t("Marriage help for persons with disabilities", "மாற்றுத்திறனாளி திருமண உதவி"),
		Get: gold25, More: []Text{t("₹50,000 instead of ₹25,000 if either of you has a degree or diploma.", "இருவரில் ஒருவர் பட்டம் அல்லது டிப்ளமோ முடித்திருந்தால் ₹25,000-க்குப் பதில் ₹50,000.")},
		Needs: []Need{anyOf("life", "marrying"), {Q: "disability", Min: 40, Maybe: []string{"0"}, Text: t("You, or the person you marry, has a disability", "நீங்கள் அல்லது நீங்கள் மணப்பவர் மாற்றுத்திறனாளியாக இருக்க வேண்டும்")}},
		Docs:  []Text{dUDID, dWedding, dMarks, dAadhaar, dBank}, Steps: []Text{stUDID, stDisabled}, Office: ofDisabled, Sources: []Link{srcDisability},
	},
	{
		Slug: "annan-seer", Kind: "family", Name: t("Annan Seer: gold and saree for brides", "அண்ணன் சீர்: மணப்பெண்ணுக்குத் தங்கமும் சேலையும்"),
		Get:   t("8 gram gold coin and a silk saree", "8 கிராம் தங்க நாணயம், ஒரு பட்டுச் சேலை"),
		Needs: []Need{anyOf("gender", "woman"), anyOf("life", "marrying")}, Also: []Text{t("Meant for poor and middle-income families.", "ஏழை, நடுத்தர வருமானக் குடும்பங்களுக்கானது.")},
		Unclear: help("This scheme is new in 2026-27. We found no official rules yet on income, age or how to apply.", "இது 2026-27-இல் புதிய திட்டம். வருமானம், வயது, விண்ணப்பிக்கும் முறை பற்றிய அதிகாரப்பூர்வ விதிகள் எங்களுக்கு இன்னும் கிடைக்கவில்லை."),
		Steps:   []Text{t("Ask the District Social Welfare Office whether it has started.", "திட்டம் தொடங்கிவிட்டதா என்று மாவட்ட சமூக நல அலுவலகத்தில் கேளுங்கள்.")}, Office: ofWomen, Sources: []Link{srcWomen},
	},

	// ── Work and farming ──
	{
		Slug: "workers-welfare-board", Kind: "work", Name: t("Workers’ welfare board membership", "தொழிலாளர் நல வாரிய உறுப்பினர் பதிவு"),
		Get:   t("Help for studies, marriage, childbirth, accident and old age", "கல்வி, திருமணம், மகப்பேறு, விபத்து, முதுமைக்கு உதவி"),
		More:  []Text{t("₹1,200 a month at age 60.", "60 வயதில் மாதம் ₹1,200 ஓய்வூதியம்."), t("Accident death: ₹1.25 lakh, or ₹2 lakh for building workers and drivers; ₹8 lakh for a building worker who dies at the work site.", "விபத்து மரணம்: ₹1.25 லட்சம்; கட்டுமானத் தொழிலாளர், ஓட்டுநருக்கு ₹2 லட்சம்; பணியிடத்தில் இறக்கும் கட்டுமானத் தொழிலாளருக்கு ₹8 லட்சம்."), t("Childbirth: ₹6,000, or ₹18,000 for building workers and drivers.", "மகப்பேறு: ₹6,000; கட்டுமானத் தொழிலாளர், ஓட்டுநருக்கு ₹18,000."), t("Children’s studies: from ₹1,000 a year; ₹50,000 a year for a building worker’s child in IIT, IIM or MBBS.", "பிள்ளைகளின் படிப்பு: ஆண்டுக்கு ₹1,000 முதல்; கட்டுமானத் தொழிலாளரின் பிள்ளை IIT, IIM, MBBS படித்தால் ஆண்டுக்கு ₹50,000.")},
		Needs: []Need{anyOf("doing", "worker"), age(15, 59)}, Also: []Text{t("Your work is one of the 125 kinds covered: 54 in building and 71 others.", "உங்கள் வேலை பட்டியலில் உள்ள 125 வகைகளில் ஒன்றாக இருக்க வேண்டும்: கட்டுமானத்தில் 54, மற்றவை 71.")},
		Docs: []Text{dAadhaar, dRation, dBank, dAge, t("Mobile number", "கைபேசி எண்")}, Steps: []Text{t("Register on the website or at an e-Sevai centre. It is free.", "இணையதளத்தில் அல்லது இ-சேவை மையத்தில் பதிவு செய்யுங்கள். கட்டணம் இல்லை."), t("The labour officer checks it, and you download the identity card.", "தொழிலாளர் அலுவலர் சரிபார்த்த பின், அடையாள அட்டையைப் பதிவிறக்கம் செய்யலாம்."), t("Claim each benefit on the same website, and renew your registration on time.", "ஒவ்வோர் உதவியையும் அதே இணையதளத்தில் கோருங்கள்; பதிவை உரிய காலத்தில் புதுப்பியுங்கள்.")}, Office: ofLabour, Apply: apBoards, Sources: []Link{srcLabour, srcBuilding},
	},
	{
		Slug: "farmers-security-scheme", Kind: "work", Name: t("Uzhavar Pathukappu: farmers’ security scheme", "உழவர் பாதுகாப்புத் திட்டம்"),
		Get:   t("Help for studies, marriage, illness, accident and death", "கல்வி, திருமணம், நோய், விபத்து, மரணத்துக்கு உதவி"),
		More:  []Text{t("Marriage: ₹10,000 for women, ₹8,000 for men.", "திருமணம்: பெண்களுக்கு ₹10,000; ஆண்களுக்கு ₹8,000."), t("Children’s studies: ₹1,250 to ₹6,750 a year.", "பிள்ளைகளின் படிப்பு: ஆண்டுக்கு ₹1,250 முதல் ₹6,750."), t("Accident death: ₹1 lakh. Natural death: ₹20,000, and ₹2,500 for the funeral.", "விபத்து மரணம்: ₹1 லட்சம். இயற்கை மரணம்: ₹20,000; ஈமச்சடங்குக்கு ₹2,500.")},
		Needs: []Need{anyOf("doing", "farmer", "farmwork"), age(18, 65)}, Also: []Text{t("You own up to 2.5 acres of wet land or 5 acres of dry land and farm it yourself, or you are a tenant or farm worker.", "2.5 ஏக்கர் நன்செய் அல்லது 5 ஏக்கர் புன்செய் வரை வைத்து நேரடியாகப் பயிரிட வேண்டும்; அல்லது குத்தகைதாரர், விவசாயத் தொழிலாளராக இருக்க வேண்டும்.")},
		Docs: []Text{dAadhaar, dRation, dLand, dBank, dAge}, Steps: []Text{t("Ask at the taluk office to be registered as a member with your family.", "குடும்பத்துடன் உறுப்பினராகப் பதிவு செய்ய வட்ட அலுவலகத்தில் கேளுங்கள்."), t("Claim each benefit at the same office.", "ஒவ்வோர் உதவியையும் அதே அலுவலகத்தில் கோருங்கள்.")}, Office: ofTaluk, Apply: &srcFarmers, Sources: []Link{srcFarmers},
	},
	{
		Slug: "pm-kisan", Kind: "work", Name: t("PM-KISAN: yearly support for farmers", "PM-KISAN: விவசாயிகளுக்கு ஆண்டு உதவி"),
		Get:   t("₹6,000 a year, in three parts", "ஆண்டுக்கு ₹6,000, மூன்று தவணைகளில்"),
		Needs: []Need{anyOf("doing", "farmer")}, Also: []Text{t("Your family owns farm land.", "குடும்பத்தின் பெயரில் விவசாய நிலம் இருக்க வேண்டும்."), t("No one in the family paid income tax last year, holds or held a government job (except Group D), gets a pension of ₹10,000 or more, or practises as a doctor, engineer, lawyer, accountant or architect.", "குடும்பத்தில் யாரும் கடந்த ஆண்டு வருமான வரி செலுத்தியவர், அரசு ஊழியர் (குரூப் D தவிர), ₹10,000 அல்லது அதற்கு மேல் ஓய்வூதியம் பெறுபவர், அல்லது மருத்துவர், பொறியாளர், வழக்கறிஞர், கணக்காளர், கட்டடக் கலைஞராகத் தொழில் செய்பவராக இருக்கக் கூடாது.")},
		Docs: []Text{dAadhaar, dLand, dBank}, Steps: []Text{t("Register as a new farmer on the PM-KISAN website, or at a common service centre.", "PM-KISAN இணையதளத்தில் அல்லது பொதுச் சேவை மையத்தில் புதிய விவசாயியாகப் பதிவு செய்யுங்கள்.")}, Office: ofFarm, Apply: &srcPMKisan, Sources: []Link{srcPMKisan, srcFarm},
	},
	{
		Slug: "crop-insurance", Kind: "work", Name: t("Crop insurance (PMFBY)", "பயிர்க் காப்பீடு (PMFBY)"),
		Get:   t("Payment when the crop is lost", "பயிர் இழப்புக்கு இழப்பீடு"),
		Needs: []Need{anyOf("doing", "farmer")}, Also: []Text{t("You grow a listed crop in a listed area. Tenants and sharecroppers can join too, with or without a loan.", "அறிவிக்கப்பட்ட பகுதியில் அறிவிக்கப்பட்ட பயிரைப் பயிரிட வேண்டும். குத்தகைதாரர், பங்குச் சாகுபடியாளரும் சேரலாம்; கடன் இருக்க வேண்டியதில்லை."), t("You pay a part of the premium before the last date of the season.", "பருவத்தின் கடைசி நாளுக்குள் பிரீமியத்தில் ஒரு பகுதியைச் செலுத்த வேண்டும்.")},
		Docs: []Text{dAadhaar, dLand, dBank, t("Sowing certificate from the village officer", "கிராம நிர்வாக அலுவலரின் விதைப்புச் சான்று")}, Steps: []Text{t("Ask the agriculture office for this season’s last date.", "இந்தப் பருவத்தின் கடைசி நாளை வேளாண்மை அலுவலகத்தில் கேளுங்கள்."), t("Insure through your bank, a common service centre or the PMFBY website.", "வங்கி, பொதுச் சேவை மையம் அல்லது PMFBY இணையதளம் மூலம் காப்பீடு செய்யுங்கள்.")}, Office: ofFarm, Apply: &Link{t("PMFBY website", "PMFBY இணையதளம்"), "https://pmfby.gov.in"}, Sources: []Link{srcFarm},
	},
	{
		Slug: "solar-pump", Kind: "work", Name: t("Subsidy for a solar pump", "சூரிய மின்சக்திப் பம்புசெட் மானியம்"),
		Get: t("60% to 80% of the cost", "விலையில் 60% முதல் 80%"), More: []Text{t("80% for small and marginal SC and ST farmers, 70% for other SC and ST farmers and for all small and marginal farmers, 60% for others.", "SC, ST சிறு, குறு விவசாயிகளுக்கு 80%; பிற SC, ST விவசாயிகளுக்கும் எல்லாச் சிறு, குறு விவசாயிகளுக்கும் 70%; மற்றவர்களுக்கு 60%.")},
		Needs: []Need{anyOf("doing", "farmer")}, Also: []Text{t("10,000 pumps are planned for 2026-27, so not everyone may get one this year.", "2026-27-இல் 10,000 பம்புகள் மட்டும்; இந்த ஆண்டு எல்லோருக்கும் கிடைக்காமல் போகலாம்.")},
		Docs: []Text{dAadhaar, dLand, t("Small or marginal farmer certificate", "சிறு, குறு விவசாயி சான்றிதழ்"), dCommunity, dBank}, Steps: []Text{ask(t("Assistant Executive Engineer, Agricultural Engineering Department", "உதவிச் செயற்பொறியாளர், வேளாண் பொறியியல் துறை"))}, Office: t("Assistant Executive Engineer, Agricultural Engineering Department", "உதவிச் செயற்பொறியாளர், வேளாண் பொறியியல் துறை"), Apply: &Link{t("Agricultural Engineering Department", "வேளாண் பொறியியல் துறை"), "https://aed.tn.gov.in"}, Sources: []Link{srcFarm},
	},
	{
		Slug: "fishing-season-relief", Kind: "work", Name: t("Relief for sea fishers in the ban and lean seasons", "மீன்பிடித் தடைக்காலம், குறைந்த மீன்பிடிப்புக் கால உதவி"),
		Get: t("₹8,000 in the ban period and ₹7,000 in the lean season, per family", "ஒரு குடும்பத்துக்குத் தடைக்காலத்தில் ₹8,000, குறைந்த மீன்பிடிப்புக் காலத்தில் ₹7,000"), More: []Text{t("The ban is 15 April to 14 June on the east coast and 1 June to 31 July on the west coast.", "தடைக்காலம்: கிழக்குக் கடற்கரையில் ஏப்ரல் 15 முதல் ஜூன் 14; மேற்குக் கடற்கரையில் ஜூன் 1 முதல் ஜூலை 31."), t("With the savings scheme you pay ₹1,500 and get ₹4,500.", "சேமிப்புத் திட்டத்தில் ₹1,500 செலுத்தினால் ₹4,500 கிடைக்கும்."), t("Accident cover: ₹5 lakh for death or total disability.", "விபத்துக் காப்பீடு: மரணம் அல்லது முழு ஊனத்துக்கு ₹5 லட்சம்.")},
		Needs: []Need{anyOf("doing", "fisher")}, Also: []Text{t("You belong to a sea fishing family.", "கடல் மீனவர் குடும்பமாக இருக்க வேண்டும்.")},
		Docs: []Text{dAadhaar, dRation, dBank, t("Fishers’ cooperative society or welfare board card", "மீனவர் கூட்டுறவுச் சங்க அல்லது நல வாரிய அட்டை")}, Steps: []Text{ask(ofFish)}, Office: ofFish, Sources: []Link{srcFish},
	},
	{
		Slug: "handloom-weavers-pension", Kind: "work", Name: t("Handloom weavers’ pension", "கைத்தறி நெசவாளர் ஓய்வூதியம்"),
		Get: t("₹1,200 a month", "மாதம் ₹1,200"), More: []Text{t("If a member dies before 60, the family gets ₹1,200 a month for 10 years, or up to the year the member would have turned 60, whichever is better for it.", "உறுப்பினர் 60 வயதுக்கு முன் இறந்தால், 10 ஆண்டுகள் அல்லது அவருக்கு 60 வயது ஆகும் நாள் வரை, எது குடும்பத்துக்கு நல்லதோ, மாதம் ₹1,200.")},
		Needs: []Need{anyOf("doing", "weaver"), age(60, 0)}, Also: []Text{t("You are a member of a Handloom Weavers’ Cooperative Society and of its savings and security scheme.", "கைத்தறி நெசவாளர் கூட்டுறவுச் சங்கத்திலும் அதன் சேமிப்பு, பாதுகாப்புத் திட்டத்திலும் உறுப்பினராக இருக்க வேண்டும்.")},
		Docs: []Text{t("Society membership card", "சங்க உறுப்பினர் அட்டை"), dAge, dAadhaar, dBank}, Steps: []Text{ask(ofWeavers)}, Office: ofWeavers, Sources: []Link{srcWeavers},
	},
	{
		Slug: "weavers-free-electricity", Kind: "work", Name: t("Free electricity for weavers", "நெசவாளர்களுக்கு இலவச மின்சாரம்"),
		Get:   t("Every two months: 300 units for handlooms, 1,000 units for powerlooms", "இரு மாதங்களுக்கு: கைத்தறிக்கு 300 யூனிட், விசைத்தறிக்கு 1,000 யூனிட்"),
		Needs: []Need{anyOf("doing", "weaver")},
		Docs:  []Text{t("Electricity bill", "மின் கட்டண ரசீது"), t("Weaver identity card", "நெசவாளர் அடையாள அட்டை"), dAadhaar}, Steps: []Text{ask(t("Assistant Director of Handlooms and Textiles", "கைத்தறி மற்றும் துணிநூல் உதவி இயக்குநர்"))}, Office: t("Assistant Director of Handlooms and Textiles", "கைத்தறி மற்றும் துணிநூல் உதவி இயக்குநர்"), Sources: []Link{srcWeavers},
	},
	{
		Slug: "unemployment-assistance", Kind: "work", Name: t("Monthly aid for unemployed youth", "வேலையில்லா இளைஞர்களுக்கு மாத உதவித்தொகை"),
		Get: t("₹200 to ₹600 a month, for up to 3 years", "மாதம் ₹200 முதல் ₹600, 3 ஆண்டுகள் வரை"), More: []Text{t("The amount depends on your education.", "தொகை உங்கள் கல்வித் தகுதியைப் பொறுத்தது.")},
		Needs: []Need{anyOf("doing", "jobless")}, Also: []Text{t("Your name has been on the employment exchange register for 5 years or more.", "வேலைவாய்ப்பு அலுவலகப் பதிவேட்டில் 5 ஆண்டுகள் அல்லது அதற்கு மேல் பெயர் இருக்க வேண்டும்.")},
		Unclear: help("There are limits on age and income, but the Policy Note does not give them. Ask the employment office.", "வயது, வருமான வரம்புகள் உண்டு; ஆனால் கொள்கைக் குறிப்பில் அவை இல்லை. வேலைவாய்ப்பு அலுவலகத்தில் கேளுங்கள்."),
		Docs:    []Text{t("Employment exchange registration card", "வேலைவாய்ப்பு அலுவலகப் பதிவு அட்டை"), dMarks, dIncome, dBank, dAadhaar}, Steps: []Text{t("Get the form at the District Employment Office and give it back there.", "மாவட்ட வேலைவாய்ப்பு அலுவலகத்தில் படிவம் பெற்று, அங்கேயே கொடுங்கள்.")}, Office: ofExchange, Apply: apJobs, Sources: []Link{srcLabour},
	},
	{
		Slug: "free-sewing-machine", Kind: "work", Name: t("Free sewing machine", "இலவசத் தையல் இயந்திரம்"),
		Get:   t("A sewing machine with a motor", "மோட்டார் பொருத்திய தையல் இயந்திரம்"),
		Needs: []Need{anyOf("gender", "woman").maybe("man", "trans"), age(20, 40), income(120000)}, Also: []Text{t("Meant for widows, deserted or destitute women, women of poorer families, and disabled women and men.", "கைம்பெண்கள், கைவிடப்பட்ட, ஆதரவற்ற பெண்கள், ஏழைக் குடும்பப் பெண்கள், மாற்றுத்திறனாளிப் பெண்கள், ஆண்களுக்கானது."), t("You know tailoring.", "தையல் தெரிந்திருக்க வேண்டும்.")},
		Docs: []Text{dIncome, dAge, t("Tailoring certificate", "தையல் பயிற்சிச் சான்றிதழ்"), t("Widow, deserted woman or disability certificate, if you have one", "விதவை, கைவிடப்பட்டவர் அல்லது மாற்றுத்திறனாளி சான்றிதழ் இருந்தால்"), dAadhaar}, Steps: []Text{ask(ofWomen)}, Office: ofWomen, Sources: []Link{srcWomen, srcSWPage},
	},

	// ── Start a business ──
	{
		Slug: "uyegp", Kind: "business", Name: t("UYEGP: loan subsidy for unemployed youth", "UYEGP: வேலையில்லா இளைஞர்களுக்குக் கடன் மானியம்"),
		Get:   t("25% subsidy, up to ₹3.75 lakh", "25% மானியம், ₹3.75 லட்சம் வரை"),
		More:  []Text{t("For a trading business that costs up to ₹15 lakh. You put in 10%, or 5% in the special category.", "₹15 லட்சம் வரையிலான வணிகத்துக்கு. நீங்கள் 10% போட வேண்டும்; சிறப்புப் பிரிவுக்கு 5%.")},
		Needs: []Need{anyOf("doing", "jobless", "business"), age(18, 55), income(800000)}, Also: []Text{alSpecial, t("You have passed class 8.", "8-ஆம் வகுப்பு தேர்ச்சி பெற்றிருக்க வேண்டும்."), t("The business is trading, not making things or a service.", "பொருள் உற்பத்தியோ சேவையோ அல்லாத வணிகமாக இருக்க வேண்டும்.")},
		Docs: []Text{dAadhaar, dRation, dMarks, dCommunity, dProject}, Steps: []Text{stMSME, stBank}, Office: ofDIC, Apply: apMSME, Sources: []Link{srcMSME},
	},
	{
		Slug: "pmegp", Kind: "business", Name: t("PMEGP: subsidy for a small unit or service", "PMEGP: சிறு தொழில் அல்லது சேவைக்கு மானியம்"),
		Get:   t("15% to 35% of the project cost", "திட்டச் செலவில் 15% முதல் 35%"),
		More:  []Text{t("For making things up to ₹50 lakh, or a service up to ₹20 lakh.", "உற்பத்திக்கு ₹50 லட்சம் வரை; சேவைக்கு ₹20 லட்சம் வரை."), t("General category: 15% in towns, 25% in villages. Special category: 25% and 35%.", "பொதுப் பிரிவு: நகரத்தில் 15%, கிராமத்தில் 25%. சிறப்புப் பிரிவு: 25%, 35%.")},
		Needs: []Need{anyOf("doing", "jobless", "business"), age(18, 0)}, Also: []Text{t("You have passed class 8, if the project is above ₹10 lakh for making things or ₹5 lakh for a service.", "உற்பத்தி ₹10 லட்சத்துக்கு மேல் அல்லது சேவை ₹5 லட்சத்துக்கு மேல் என்றால் 8-ஆம் வகுப்பு தேர்ச்சி வேண்டும்.")},
		Docs: []Text{dAadhaar, dMarks, dCommunity, dProject}, Steps: []Text{t("Apply on the PMEGP website. The District Industries Centre helps.", "PMEGP இணையதளத்தில் விண்ணப்பியுங்கள். மாவட்டத் தொழில் மையம் உதவும்."), stBank}, Office: ofDIC, Apply: &Link{t("PMEGP website", "PMEGP இணையதளம்"), "https://pmegp.msme.gov.in"}, Sources: []Link{srcMSME},
	},
	{
		Slug: "needs", Kind: "business", Name: t("NEEDS: subsidy for first-time entrepreneurs", "NEEDS: முதல் தலைமுறைத் தொழில்முனைவோர் மானியம்"),
		Get:   t("25% subsidy, up to ₹75 lakh, and 3% off the interest", "25% மானியம், ₹75 லட்சம் வரை; வட்டியில் 3% குறைப்பு"),
		More:  []Text{t("For a project of ₹10 lakh to ₹5 crore. SC, ST and disabled persons get 10% more.", "₹10 லட்சம் முதல் ₹5 கோடி வரையிலான திட்டத்துக்கு. SC, ST, மாற்றுத்திறனாளிகளுக்குக் கூடுதலாக 10%.")},
		Needs: []Need{anyOf("doing", "jobless", "business"), age(21, 55)}, Also: []Text{alSpecial, t("You have passed class 12, or have an ITI, diploma or vocational certificate.", "12-ஆம் வகுப்பு தேர்ச்சி, அல்லது ITI, டிப்ளமோ, தொழிற்பயிற்சிச் சான்றிதழ் வேண்டும்."), t("No one in your family ran a business before.", "குடும்பத்தில் யாரும் முன்பு தொழில் நடத்தியிருக்கக் கூடாது.")},
		Docs: []Text{dAadhaar, dMarks, dCommunity, dProject}, Steps: []Text{stMSME, stBank}, Office: ofDIC, Apply: apMSME, Sources: []Link{srcMSME},
	},
	{
		Slug: "women-entrepreneurs", Kind: "business", Name: t("TWEES: subsidy for women in business", "TWEES: பெண் தொழில்முனைவோர் மானியம்"),
		Get:   t("25% subsidy, up to ₹2 lakh", "25% மானியம், ₹2 லட்சம் வரை"),
		More:  []Text{t("For a new or running business that costs up to ₹10 lakh. You put in 5%. No education rule.", "₹10 லட்சம் வரையிலான புதிய அல்லது நடந்துவரும் தொழிலுக்கு. நீங்கள் 5% போட வேண்டும். கல்வித் தகுதி தேவையில்லை.")},
		Needs: []Need{anyOf("gender", "woman", "trans"), anyOf("doing", "jobless", "business"), age(18, 54)},
		Docs:  []Text{dAadhaar, dRation, dCommunity, dProject}, Steps: []Text{stMSME, stBank}, Office: ofDIC, Apply: apMSME, Sources: []Link{srcMSME},
	},
	{
		Slug: "aabcs", Kind: "business", Name: t("Annal Ambedkar Business Champions (AABCS)", "அண்ணல் அம்பேத்கர் தொழில் முன்னோடிகள் திட்டம் (AABCS)"),
		Get:   t("35% subsidy, up to ₹1 crore, and 6% off the interest", "35% மானியம், ₹1 கோடி வரை; வட்டியில் 6% குறைப்பு"),
		More:  []Text{t("For new and running businesses of any size. No education rule.", "எந்த அளவிலான புதிய அல்லது நடந்துவரும் தொழிலுக்கும். கல்வித் தகுதி தேவையில்லை.")},
		Needs: []Need{anyOf("community", "sc", "st"), anyOf("doing", "jobless", "business"), age(0, 55)},
		Docs:  []Text{dCommunity, dAadhaar, dProject}, Steps: []Text{stMSME, stBank}, Office: ofDIC, Apply: apMSME, Sources: []Link{srcMSME},
	},
	{
		Slug: "vetri-thozhil-munaivor", Kind: "business", Name: t("Vetri Thozhil Munaivor: TAHDCO business help", "வெற்றித் தொழில் முனைவோர்: தாட்கோ தொழில் உதவி"),
		Get:   t("Subsidy on the project cost and the interest", "திட்டச் செலவிலும் வட்டியிலும் மானியம்"),
		More:  []Text{t("The project subsidy is 35%, up to ₹3.5 lakh.", "திட்டச் செலவில் 35% மானியம், ₹3.5 லட்சம் வரை.")},
		Needs: []Need{anyOf("community", "sc", "st"), anyOf("doing", "jobless", "business"), age(18, 55), income(300000)}, Also: []Text{t("You are the first in your family to start a business.", "குடும்பத்தில் முதலில் தொழில் தொடங்குபவராக இருக்க வேண்டும்.")},
		Docs: []Text{dCommunity, dIncome, dAadhaar, dRation, dProject}, Steps: []Text{t("Apply on the TAHDCO website, or ask at its district office.", "தாட்கோ இணையதளத்தில் விண்ணப்பியுங்கள், அல்லது மாவட்ட அலுவலகத்தில் கேளுங்கள்."), stBank}, Office: ofTahdco, Apply: apVetri, Sources: []Link{srcSC, *apVetri},
	},
	{
		Slug: "mannin-magal", Kind: "business", Name: t("Mannin Magal: farm land for SC and ST women", "மண்ணின் மகள்: SC, ST பெண்களுக்கு விவசாய நிலம்"),
		Get: t("Half the price of the land, up to ₹5 lakh", "நிலத்தின் விலையில் பாதி, ₹5 லட்சம் வரை"), More: []Text{t("No stamp duty or registration fee.", "முத்திரைத் தீர்வை, பதிவுக் கட்டணம் இல்லை.")},
		Needs: []Need{anyOf("gender", "woman").maybe("man"), anyOf("community", "sc", "st"), anyOf("doing", "farmwork"), age(18, 55), income(300000)}, Also: []Text{t("Your family owns no land.", "உங்கள் குடும்பத்துக்குச் சொந்த நிலம் இருக்கக் கூடாது."), t("The husband or a son can apply only if there is no woman in the family.", "குடும்பத்தில் பெண் இல்லை என்றால் மட்டும் கணவர் அல்லது மகன் விண்ணப்பிக்கலாம்."), t("The seller is not from an SC or ST community.", "நிலத்தை விற்பவர் SC, ST பிரிவைச் சேர்ந்தவராக இருக்கக் கூடாது.")},
		Docs: []Text{dCommunity, dIncome, dAadhaar, dRation, t("Certificate that you own no land", "நிலமற்றவர் சான்றிதழ்"), t("Sale agreement, and the land papers: patta, chitta, adangal and FMB", "விற்பனை ஒப்பந்தம்; நிலத்தின் பட்டா, சிட்டா, அடங்கல், FMB"), t("Community certificate of the seller", "நிலம் விற்பவரின் சாதிச் சான்றிதழ்")}, DocsListed: true, Steps: []Text{t("Apply on the TAHDCO website, or ask at its district office.", "தாட்கோ இணையதளத்தில் விண்ணப்பியுங்கள், அல்லது மாவட்ட அலுவலகத்தில் கேளுங்கள்.")}, Office: ofTahdco, Apply: apMannin, Sources: []Link{srcSC, *apMannin},
	},
	{
		Slug: "kaivinai-thittam", Kind: "business", Name: t("Kaivinai Thittam: loans for artisans", "கைவினைத் திட்டம்: கைவினைஞர்களுக்குக் கடன்"),
		Get:   t("Loan up to ₹3 lakh with a subsidy up to ₹50,000", "₹3 லட்சம் வரை கடன், ₹50,000 வரை மானியம்"),
		More:  []Text{t("The interest is lower too: by 2% at TAICO Bank and 5% at others.", "வட்டியும் குறைவு: TAICO வங்கியில் 2%, மற்ற வங்கிகளில் 5% மானியம்.")},
		Needs: []Need{anyOf("doing", "artisan"), age(35, 0)}, Also: []Text{t("Your craft is one of the 25 trades covered.", "உங்கள் கைத்தொழில் பட்டியலில் உள்ள 25 தொழில்களில் ஒன்றாக இருக்க வேண்டும்.")},
		Docs: []Text{dAadhaar, dRation, dProject}, Steps: []Text{stMSME, stBank}, Office: ofDIC, Apply: apMSME, Sources: []Link{srcMSME},
	},
	{
		Slug: "bc-mbc-business-loan", Kind: "business", Name: t("Low-interest loans for BC, MBC and DNC", "BC, MBC, DNC பிரிவினருக்குக் குறைந்த வட்டிக் கடன்"),
		Get:   t("Up to ₹25 lakh at 7% to 8% interest", "₹25 லட்சம் வரை, 7% முதல் 8% வட்டியில்"),
		More:  []Text{t("7% for loans up to ₹1.25 lakh, 8% above that. Milch cows: up to ₹1.2 lakh at 7%.", "₹1.25 லட்சம் வரை 7%; அதற்கு மேல் 8%. கறவை மாடுகளுக்கு ₹1.2 லட்சம் வரை, 7%.")},
		Needs: []Need{anyOf("community", "bc", "mbc"), anyOf("doing", "business", "jobless", "farmer", "artisan"), income(500000)},
		Docs:  []Text{dCommunity, dIncome, dAadhaar, dRation, dProject}, Steps: []Text{t("Get the form at the District Central Cooperative Bank or the district office below.", "மாவட்ட மத்தியக் கூட்டுறவு வங்கியில் அல்லது கீழே உள்ள மாவட்ட அலுவலகத்தில் படிவம் பெறுங்கள்."), t("A district committee chooses who gets the loan.", "மாவட்டக் குழு கடன் பெறுவோரைத் தேர்ந்தெடுக்கும்.")}, Office: ofBC, Apply: &Link{t("TABCEDCO website", "TABCEDCO இணையதளம்"), "https://tabcedco.tn.gov.in"}, Sources: []Link{srcBC},
	},

	// ── Disability ──
	{
		Slug: "disability-pension", Kind: "disability", Name: t("Disability pension", "மாற்றுத்திறனாளி ஓய்வூதியம்"),
		Get: t("₹1,500 a month", "மாதம் ₹1,500"), More: []Text{alRice, t("From 80% disability, families below the poverty line get the Indira Gandhi pension of the same amount.", "80% அல்லது அதற்கு மேல் மாற்றுத்திறன் உள்ள, வறுமைக் கோட்டுக்குக் கீழ் உள்ளோருக்கு அதே தொகையில் இந்திரா காந்தி ஓய்வூதியம்.")},
		Needs: []Need{disabled(40), age(18, 0)}, Also: []Text{t("You have no job, or earn up to ₹3 lakh a year from private work or your own.", "வேலை இல்லாதவர், அல்லது தனியார் வேலை, சொந்தத் தொழிலில் ஆண்டுக்கு ₹3 லட்சம் வரை வருமானம் உள்ளவராக இருக்க வேண்டும்.")},
		Docs: []Text{dUDID, dAadhaar, dRation, dBank}, Steps: pensionSteps, Office: ofTaluk, Apply: apESevai, Sources: []Link{srcRevenue},
	},
	{
		Slug: "disability-maintenance-grant", Kind: "disability", Name: t("Monthly maintenance grant for severe disability", "கடும் மாற்றுத்திறனுக்கு மாதப் பராமரிப்பு உதவி"),
		Get:   t("₹2,000 a month", "மாதம் ₹2,000"),
		More:  []Text{t("There is no income limit.", "வருமான வரம்பு இல்லை."), t("If a medical board certifies high support needs, ₹1,000 more a month for a caregiver.", "அதிக உதவி தேவை என்று மருத்துவக் குழு சான்றளித்தால், பராமரிப்பாளருக்குக் கூடுதலாக மாதம் ₹1,000.")},
		Needs: []Need{disabled(40)}, Also: []Text{t("The disability is intellectual disability, autism, muscular dystrophy, Parkinson’s disease, multiple sclerosis, spinal cord injury or cured leprosy; or a severe disability of the limbs of 75% or more.", "அறிவுசார் குறைபாடு, ஆட்டிசம், தசைச்சிதைவு, பார்க்கின்சன், மல்டிபிள் ஸ்கிளிரோசிஸ், தண்டுவடக் காயம், குணமான தொழுநோய் ஆகியவற்றில் ஒன்று; அல்லது 75% அல்லது அதற்கு மேல் கடுமையான கை, கால் குறைபாடு.")},
		Docs: []Text{dUDID, dAadhaar, dRation, dBank}, Steps: []Text{stUDID, stDisabled}, Office: ofDisabled, Apply: apUDID, Sources: []Link{srcDisability, srcDAPage},
	},
	{
		Slug: "disability-scholarship", Kind: "disability", Name: t("Scholarship for students with disabilities", "மாற்றுத்திறனாளி மாணவர்களுக்குக் கல்வி உதவித்தொகை"),
		Get:   t("₹2,000 to ₹14,000 a year", "ஆண்டுக்கு ₹2,000 முதல் ₹14,000"),
		More:  []Text{t("Class 1 to 5: ₹2,000. Class 6 to 8: ₹6,000. Class 9 to 12: ₹8,000. Degree: ₹12,000. Postgraduate: ₹14,000.", "1 முதல் 5-ஆம் வகுப்பு: ₹2,000. 6 முதல் 8: ₹6,000. 9 முதல் 12: ₹8,000. இளநிலைப் பட்டம்: ₹12,000. முதுநிலை: ₹14,000."), t("Students who cannot see get ₹3,000 to ₹6,000 more for a reader, from class 9.", "பார்வையற்ற மாணவர்களுக்கு 9-ஆம் வகுப்பு முதல் வாசிப்பாளருக்காகக் கூடுதலாக ₹3,000 முதல் ₹6,000.")},
		Needs: []Need{disabled(40), anyOf("doing", "study"), anyOf("study", "1-5", "6-8", "9-10", "11-12", "degree", "pg").maybe("iti", "phd")},
		Docs:  []Text{dUDID, t("Certificate from the school or college", "பள்ளி அல்லது கல்லூரிச் சான்று"), dAadhaar, dBank}, Steps: []Text{stUDID, stDisabled}, Office: ofDisabled, Sources: []Link{srcDisability},
	},
	{
		Slug: "disability-unemployment-aid", Kind: "disability", Name: t("Monthly aid for jobless persons with disabilities", "வேலையில்லா மாற்றுத்திறனாளிகளுக்கு மாத உதவித்தொகை"),
		Get:   t("₹600 to ₹1,000 a month, for up to 10 years", "மாதம் ₹600 முதல் ₹1,000, 10 ஆண்டுகள் வரை"),
		More:  []Text{t("Class 10: ₹600. Class 12: ₹750. Degree: ₹1,000. There is no income or age limit.", "10-ஆம் வகுப்பு: ₹600. 12-ஆம் வகுப்பு: ₹750. பட்டம்: ₹1,000. வருமான, வயது வரம்பு இல்லை.")},
		Needs: []Need{disabled(40), anyOf("doing", "jobless")}, Also: []Text{t("You have passed class 10, and your name has been on the employment exchange register for a year.", "10-ஆம் வகுப்பு முடித்திருக்க வேண்டும்; வேலைவாய்ப்பு அலுவலகப் பதிவேட்டில் ஓராண்டு பெயர் இருக்க வேண்டும்.")},
		Docs: []Text{t("Employment registration card", "வேலைவாய்ப்புப் பதிவு அட்டை"), t("Disability identity card", "மாற்றுத்திறனாளி அடையாள அட்டை")}, DocsListed: true, Steps: []Text{t("Get the form at the District Employment Office and give it back there.", "மாவட்ட வேலைவாய்ப்பு அலுவலகத்தில் படிவம் பெற்று, அங்கேயே கொடுங்கள்.")}, Office: ofExchange, Apply: apJobs, Sources: []Link{srcDisability, srcDAPage, srcLabour},
	},
	{
		Slug: "disability-bus-pass", Kind: "disability", Name: t("Free and cheaper bus travel for persons with disabilities", "மாற்றுத்திறனாளிகளுக்கு இலவச, சலுகைப் பேருந்துப் பயணம்"),
		Get:   t("Free on town buses, 75% off on other government buses", "நகரப் பேருந்தில் இலவசம்; மற்ற அரசுப் பேருந்தில் 75% சலுகை"),
		More:  []Text{t("One escort travels on the same terms if you cannot travel alone.", "தனியாகப் பயணிக்க முடியாவிட்டால், உடன் வரும் ஒருவருக்கும் அதே சலுகை."), t("With 90% or more visual disability, up to 100 km in mofussil buses is free. Air-conditioned buses are not covered.", "90% அல்லது அதற்கு மேல் பார்வைக் குறைபாடு இருந்தால் புறநகர்ப் பேருந்தில் 100 கி.மீ. வரை இலவசம். குளிர்சாதனப் பேருந்துக்குச் சலுகை இல்லை.")},
		Needs: []Need{disabled(40)},
		Docs:  []Text{t("Disability identity card", "மாற்றுத்திறனாளி அடையாள அட்டை"), t("Certificate from the school, employer or hospital you travel to", "நீங்கள் செல்லும் பள்ளி, பணியிடம் அல்லது மருத்துவமனையின் சான்று"), t("For an escort: a certificate from a government doctor", "உடன் வருபவருக்கு: அரசு மருத்துவரின் சான்று")}, DocsListed: true, Steps: []Text{t("Get the form at the district office below and give it back there.", "கீழே உள்ள மாவட்ட அலுவலகத்தில் படிவம் பெற்று, அங்கேயே கொடுங்கள்."), t("For the 75% concession, give the conductor a copy of the card and show the original.", "75% சலுகைக்கு, நடத்துநரிடம் அட்டை நகலைக் கொடுத்து அசலைக் காட்டுங்கள்.")}, Office: ofDisabled, Sources: []Link{srcDisability, srcDAPage},
	},
	{
		Slug: "assistive-devices", Kind: "disability", Name: t("Free wheelchairs, hearing aids and other devices", "இலவசச் சக்கர நாற்காலி, காது கேட்கும் கருவி உள்ளிட்ட உபகரணங்கள்"),
		Get:   t("A device that suits the disability", "குறைபாட்டுக்கு ஏற்ற உபகரணம்"),
		More:  []Text{t("Among them: wheelchairs, tricycles, artificial limbs, calipers, hearing aids, folding sticks, and smartphones for persons who cannot see or hear.", "சக்கர நாற்காலி, மூன்று சக்கர வண்டி, செயற்கைக் கால், காலிப்பர், காது கேட்கும் கருவி, மடக்குக் குச்சி; பார்வை, செவித்திறன் குறைந்தோருக்குத் திறன்பேசி.")},
		Needs: []Need{disabled(40)}, Also: []Text{t("Each device has its own rules. Ask which one you can get.", "ஒவ்வோர் உபகரணத்துக்கும் தனி விதிகள் உண்டு. எது கிடைக்கும் என்று கேளுங்கள்.")},
		Docs: []Text{dUDID, dAadhaar, dRation}, Steps: []Text{stUDID, stDisabled}, Office: ofDisabled, Sources: []Link{srcDisability},
	},

	// ── Health, home and travel ──
	{
		Slug: "health-insurance", Kind: "health", Name: t("Chief Minister’s health insurance", "முதலமைச்சரின் மருத்துவக் காப்பீடு"),
		Get:   t("Hospital treatment up to ₹5 lakh a year per family", "குடும்பத்துக்கு ஆண்டுக்கு ₹5 லட்சம் வரை மருத்துவமனைச் சிகிச்சை"),
		More:  []Text{t("In listed government and private hospitals, without paying.", "பட்டியலில் உள்ள அரசு, தனியார் மருத்துவமனைகளில், பணம் செலுத்தாமல்."), t("If a family member has a disability, there is no income limit.", "குடும்பத்தில் மாற்றுத்திறனாளி இருந்தால் வருமான வரம்பு இல்லை.")},
		Needs: []Need{{Q: "income", Max: 120000, Maybe: []string{"200000", "250000", "300000", "500000", "800000", "1200000", "99999999"}, Text: t("Family income up to ₹1.2 lakh a year, or a family member with a disability", "குடும்ப ஆண்டு வருமானம் ₹1.2 லட்சம் வரை, அல்லது குடும்பத்தில் ஒரு மாற்றுத்திறனாளி")}},
		Docs:  []Text{dIncome, dRation, dAadhaar}, Steps: []Text{t("Ask at the insurance desk of the Collectorate or a government hospital to enrol your family.", "குடும்பத்தைச் சேர்க்க, மாவட்ட ஆட்சியர் அலுவலகம் அல்லது அரசு மருத்துவமனையின் காப்பீட்டுப் பிரிவில் கேளுங்கள்."), t("For treatment, show the insurance card or ration card at a listed hospital.", "சிகிச்சைக்குப் பட்டியலில் உள்ள மருத்துவமனையில் காப்பீட்டு அட்டை அல்லது குடும்ப அட்டையைக் காட்டுங்கள்."), t("For questions, call 104.", "கேள்விகளுக்கு 104-ஐ அழையுங்கள்.")}, Office: t("Insurance desk at the Collectorate or a government hospital", "மாவட்ட ஆட்சியர் அலுவலகம் அல்லது அரசு மருத்துவமனையின் காப்பீட்டுப் பிரிவு"), Apply: &Link{t("Health insurance website", "மருத்துவக் காப்பீட்டு இணையதளம்"), "https://www.cmchistn.com"}, Sources: []Link{srcHealth, srcDisability},
	},
	{
		Slug: "vetri-veedu", Kind: "health", Name: t("Vetri Veedu: a house instead of a hut", "வெற்றி வீடு: குடிசைக்குப் பதில் வீடு"),
		Get:   t("₹5 lakh to build a house", "வீடு கட்ட ₹5 லட்சம்"),
		Needs: []Need{anyOf("life", "nohouse")}, Also: []Text{t("You live in a hut in a village area. The first phase replaces 70,000 huts in 2026-27.", "கிராமப்புறத்தில் குடிசையில் வசிக்க வேண்டும். முதல் கட்டமாக 2026-27-இல் 70,000 குடிசைகள் மாற்றப்படும்.")},
		Docs: []Text{dRation, dAadhaar, t("Patta of the house site", "வீட்டுமனைப் பட்டா"), dBank}, Steps: []Text{t("Ask at your village panchayat or block office whether your hut is on the list.", "உங்கள் குடிசை பட்டியலில் உள்ளதா என்று கிராம ஊராட்சி அல்லது ஊராட்சி ஒன்றிய அலுவலகத்தில் கேளுங்கள்.")}, Office: t("Block Development Office", "ஊராட்சி ஒன்றிய அலுவலகம்"), Sources: []Link{srcRural},
	},
	{
		Slug: "house-site-patta", Kind: "health", Name: t("Free house site patta", "இலவச வீட்டுமனைப் பட்டா"),
		Get: t("Up to 3 cents of land in a village, 1.5 in a municipality, 1 in a city", "கிராமத்தில் 3 சென்ட், நகராட்சியில் 1.5, மாநகராட்சியில் 1 சென்ட் வரை நிலம்"), More: []Text{t("The patta is given in the name of a woman of the family. Chennai and the area around it are not covered.", "பட்டா குடும்பப் பெண்ணின் பெயரில் வழங்கப்படும். சென்னை, அதைச் சுற்றிய பகுதிகளுக்கு இல்லை.")},
		Needs: []Need{anyOf("life", "nohouse")}, Also: []Text{t("Your family is poor and has no house or house site.", "ஏழைக் குடும்பமாக, வீடோ வீட்டுமனையோ இல்லாமல் இருக்க வேண்டும்."), t("Government land for houses is free in your area.", "உங்கள் பகுதியில் வீட்டுமனைக்கு அரசு நிலம் இருக்க வேண்டும்.")},
		Docs: []Text{dRation, dAadhaar, dIncome}, Steps: []Text{ask(t("Taluk office (Tahsildar)", "வட்ட அலுவலகம் (வட்டாட்சியர்)"))}, Office: t("Taluk office (Tahsildar)", "வட்ட அலுவலகம் (வட்டாட்சியர்)"), Sources: []Link{srcRevenue},
	},
	{
		Slug: "women-free-bus", Kind: "health", Name: t("Free town bus travel for women", "பெண்களுக்கு நகரப் பேருந்தில் இலவசப் பயணம்"),
		Get:   t("Free travel on government town buses", "அரசு நகரப் பேருந்துகளில் இலவசப் பயணம்"),
		Needs: []Need{anyOf("gender", "woman", "trans")},
		Steps: []Text{t("You need not apply. Just board the bus.", "விண்ணப்பிக்கத் தேவையில்லை. பேருந்தில் ஏறினால் போதும்.")}, Office: t("Government transport corporation", "அரசுப் போக்குவரத்துக் கழகம்"), Sources: []Link{srcWomen},
	},
	{
		Slug: "free-electricity", Kind: "health", Name: t("Free electricity at home", "வீட்டுக்கு இலவச மின்சாரம்"),
		Get: t("200 units free every two months", "இரு மாதங்களுக்கு 200 யூனிட் இலவசம்"), More: []Text{t("For homes that use up to 500 units in two months. Homes that use more get 100 units free.", "இரு மாதங்களில் 500 யூனிட் வரை பயன்படுத்தும் வீடுகளுக்கு. அதற்கு மேல் பயன்படுத்தினால் 100 யூனிட் இலவசம்.")},
		Needs: []Need{}, Also: []Text{t("You have a home electricity connection.", "வீட்டு மின் இணைப்பு இருக்க வேண்டும்.")},
		Steps: []Text{t("You need not apply. It is taken off the bill.", "விண்ணப்பிக்கத் தேவையில்லை. கட்டணத்தில் கழிக்கப்படும்.")}, Office: t("Electricity section office", "மின்வாரியப் பிரிவு அலுவலகம்"), Sources: []Link{srcEnergy},
	},
}
