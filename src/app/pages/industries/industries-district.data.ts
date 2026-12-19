/**
 * District facts that come from one official national list and change rarely,
 * kept as a static snapshot next to the page (like the state comparison).
 *
 * Export strengths: the products and services the Government of India
 * identified for each Tamil Nadu district under DGFT's "Districts as Export
 * Hubs" initiative — Lok Sabha Unstarred Question 241, answered 4 Feb 2025,
 * Annexure 1 (PDF p.3). Items are copied as printed, spelling included, and
 * keyed by LGD district code. This is an export-potential list, not a ranking
 * of the largest industries.
 */

export const DISTRICT_EXPORTS_SOURCE = {
  label: 'Lok Sabha Unstarred Question 241 (4 Feb 2025), Annexure 1 · Districts as Export Hubs (DGFT)',
  href: 'https://sansad.in/getFile/loksabhaquestions/annex/184/AU241_JFxMBW.pdf?source=pqals',
  answeredOn: '2025-02-04',
} as const;

/** LGD code → identified products and services, as printed in Annexure 1. */
export const DISTRICT_EXPORT_STRENGTHS: Readonly<Record<number, readonly string[]>> = {
  610: ['Readymade Garments', 'Corrugated Sheets & Boxes', 'Cashew'], // Ariyalur
  730: ['Leather goods', 'Shrimp', 'Automobile products', 'Granite'], // Chengalpattu
  568: ['Biotechnology', 'Food processing', 'Marine products', 'Jewellery products', 'Apparels', 'Software services'], // Chennai
  569: ['Automobile & Engineering Products', 'Poultry Products', 'Coconut & Coir Products', 'Kovai Kora Cotton Sarees', 'Coimbatore Wet Grinder'], // Coimbatore (Pollachi)
  570: ['Chemical', 'Marine', 'Cashew Nuts'], // Cuddalore
  571: ['Auto Components', 'Engineering', 'Horticulture', 'Agro Products', 'Plastics'], // Dharmapuri
  572: ['East India Leather', 'Dindigul Locks', 'Sirumalai Hill Banana', 'Virupakshi Hill Banana', 'Kodaikanal Malai Poonducts'], // Dindigul
  573: ['Handloom & Powerloom Products', 'Egg Powder', 'Motor Vehicle Parts', 'Tapioca & Starch', 'Erode Manjal (Erode Turmeric)'], // Erode
  729: ['Rice', 'Sago', 'Turmeric', 'Jaggery powder', 'Cattle feed'], // Kallakurichi
  574: ['Engineering and Auto components', 'Software Food Processing', 'Tourism', 'Kancheepuram Silk'], // Kanchipuram
  575: ['Cashew', 'Fish Nets', 'Sea Shells', 'Temple Jewellery of Nagarcoil', 'Eathomozhy tall coconut'], // Kanyakumari
  576: ['Home Textiles', 'HDPE Products', 'Gems'], // Karur
  577: ['Food Processing', 'Cut flowers', 'Diamond Jewellery'], // Krishnagiri
  578: ['Madurai Sungudi', 'Madurai Malli', 'Granite'], // Madurai
  735: ['Coconut', 'Mango pulp', 'Coir'], // Mayiladuthurai
  579: ['Food Processing', 'Coir', 'Artificial Jewellery'], // Nagapattinam
  580: ['Poultry Products', 'Cotton Yarn & Fabric', 'Granite'], // Namakkal
  581: ['Agriculture Products', 'Cashew'], // Perambalur
  582: ['Food Processing', 'Coir', 'Cashew', 'Granite'], // Pudukkottai
  583: ['Dry Fish'], // Ramanathapuram
  731: ['Leather products', 'Pharmaceuticals', 'Automobile components'], // Ranipet
  584: ['Salem Venpattu', 'Engineering', 'Food Processing', 'Diamond Jewellery', 'Poultry Products'], // Salem
  585: ['Gherjubs (Miniature Cucumber)', 'Chettubad Jittab'], // Sivaganga
  733: ['Coir pith block'], // Tenkasi
  586: ['Thanjavur Paintings', 'Thanjavur Art Plate', 'Thanjavur Doll', 'Thanjavur Veenai', 'Thanjavur Pith Works', 'Coir', 'Silk', 'Brass Works'], // Thanjavur
  588: ['Banana', 'Spices', 'Made ups'], // Theni
  587: ['Horticulture Crops', 'Tea', 'Floriculture products'], // Nilgiris
  589: ['Garments', 'Engineering', 'Chemicals'], // Tiruvallur
  590: ['Coir Industries', 'Agriculture Products', 'Marine Products'], // Tiruvarur
  591: ['Agro Food Processing', 'Defence Equipments', 'Artificial Jewellery', 'Windmill Components', 'Banana'], // Tiruchirappalli
  592: ['Tirunelveli Halwa', 'Pattamadai Pai', 'Readymade garments'], // Tirunelveli
  732: ['Leather products', 'Coir products', 'Sandalwood products'], // Tirupathur
  634: ['Hosiery Garments & Apparels'], // Tiruppur
  593: ['Silk', 'Manufacturing Products', 'Automobile Products', 'Edible oil'], // Tiruvannamalai
  594: ['Marine Products'], // Thoothukudi (Tuticorin)
  595: ['Leather Industry', 'Readymade Garments', 'Chemicals'], // Vellore
  596: ['Agriculture Products', 'Marine Products'], // Viluppuram
  597: ['Spices', 'Yarn', 'Coir pith', 'Crackers', 'Printed books'], // Virudhunagar
};

/** Official places to act on what the page shows ("Who does what"). */
export const INDUSTRY_SERVICES = [
  {
    key: 'register',
    title: 'Register a business',
    titleTa: 'தொழிலைப் பதிவு செய்ய',
    body: 'Udyam registration for micro, small and medium enterprises is free and online.',
    bodyTa: 'குறு, சிறு, நடுத்தர நிறுவனங்களுக்கான உத்யம் பதிவு இலவசம், இணையவழியில் செய்யலாம்.',
    agency: 'Ministry of MSME, Government of India',
    agencyTa: 'குறு, சிறு, நடுத்தர நிறுவனங்கள் அமைச்சகம், இந்திய அரசு',
    href: 'https://udyamregistration.gov.in/',
  },
  {
    key: 'dic',
    title: 'Find your District Industries Centre',
    titleTa: 'உங்கள் மாவட்டத் தொழில் மையத்தைக் கண்டறிய',
    body: 'Each district’s centre helps with State schemes, subsidies and starting a unit.',
    bodyTa: 'ஒவ்வொரு மாவட்ட மையமும் மாநிலத் திட்டங்கள், மானியங்கள், தொழில் தொடங்குவதற்கு உதவுகிறது.',
    agency: 'MSME Department, Government of Tamil Nadu',
    agencyTa: 'குறு, சிறு, நடுத்தர நிறுவனங்கள் துறை, தமிழ்நாடு அரசு',
    href: 'https://msmeonline.tn.gov.in/indexdic.php',
  },
  {
    key: 'land',
    title: 'Find industrial land',
    titleTa: 'தொழில் நிலம் கண்டறிய',
    body: 'SIPCOT lists the land still on offer in its parks, with the cost per acre.',
    bodyTa: 'SIPCOT தனது பூங்காக்களில் இன்னும் கிடைக்கும் நிலத்தை, ஏக்கருக்கான விலையுடன் பட்டியலிடுகிறது.',
    agency: 'SIPCOT, Government of Tamil Nadu',
    agencyTa: 'சிப்காட், தமிழ்நாடு அரசு',
    href: 'https://sipcot.tn.gov.in/portal/reports/landdetails',
  },
  {
    key: 'approvals',
    title: 'Apply for investment approvals',
    titleTa: 'முதலீட்டு ஒப்புதல்களுக்கு விண்ணப்பிக்க',
    body: 'The Single Window Portal takes applications for State clearances in one place.',
    bodyTa: 'மாநில அனுமதிகளுக்கான விண்ணப்பங்களை ஒற்றைச் சாளர இணையதளம் ஒரே இடத்தில் பெறுகிறது.',
    agency: 'Guidance Tamil Nadu, Government of Tamil Nadu',
    agencyTa: 'கைடன்ஸ் தமிழ்நாடு, தமிழ்நாடு அரசு',
    href: 'https://tnswp.com/',
  },
] as const;

export const INDUSTRIES_DISTRICT_TA: Readonly<Record<string, string>> = {
  'District profile': 'மாவட்ட விவரம்',
  'Choose a district': 'மாவட்டத்தைத் தேர்ந்தெடுக்கவும்',
  'Registered businesses (Udyam)': 'பதிவு செய்த தொழில்கள் (உத்யம்)',
  'Micro {micro} · small {small} · medium {medium}': 'குறு {micro} · சிறு {small} · நடுத்தர {medium}',
  'Manufacturing activity': 'உற்பத்திச் செயல்பாடு',
  'Services activity': 'சேவைச் செயல்பாடு',
  'Udyam registrations by activity': 'செயல்பாடு வாரியான உத்யம் பதிவுகள்',
  'District economy (GDDP)': 'மாவட்டப் பொருளாதாரம் (GDDP)',
  'Manufacturing output (GVA)': 'உற்பத்தித் துறை வெளியீடு (GVA)',
  'Income per person': 'நபர்வாரி வருமானம்',
  '2023-24 provisional · current prices': '2023-24 தற்காலிகம் · நடப்பு விலை',
  'SIPCOT land on offer': 'SIPCOT-இல் கிடைக்கும் நிலம்',
  'in {n} listed parks': '{n} பட்டியலிட்ட பூங்காக்களில்',
  'No SIPCOT land listed': 'SIPCOT நிலம் பட்டியலில் இல்லை',
  'Company MoUs with official figures': 'அதிகாரப்பூர்வ விவரங்களுடன் நிறுவன ஒப்பந்தங்கள்',
  'naming this district': 'இந்த மாவட்டத்தைக் குறிப்பிடுபவை',
  'See the land': 'நிலத்தைப் பார்க்க',
  'See the MoUs': 'ஒப்பந்தங்களைப் பார்க்க',
  'Government-identified export strengths': 'அரசு அடையாளம் கண்ட ஏற்றுமதி வலிமைகள்',
  'Products and services the Government of India identified for this district under “Districts as Export Hubs”. Listed as printed (in English) in the official answer; an export-potential list, not a ranking of the largest industries.': '“ஏற்றுமதி மையங்களாக மாவட்டங்கள்” திட்டத்தின் கீழ் இந்திய அரசு இந்த மாவட்டத்துக்கு அடையாளம் கண்ட பொருட்களும் சேவைகளும். அதிகாரப்பூர்வ பதிலில் அச்சிடப்பட்டபடி (ஆங்கிலத்தில்); இது ஏற்றுமதி வாய்ப்புப் பட்டியல், பெரிய தொழில்களின் தரவரிசை அல்ல.',
  'Who does what': 'யார் என்ன செய்கிறார்கள்',
  'What do you want to do?': 'நீங்கள் என்ன செய்ய விரும்புகிறீர்கள்?',
  'Official places to start. Each opens the agency’s own site.': 'தொடங்குவதற்கான அதிகாரப்பூர்வ இடங்கள். ஒவ்வொன்றும் அந்த அமைப்பின் சொந்தத் தளத்தைத் திறக்கும்.',
  'Only parks with land on offer': 'நிலம் கிடைக்கும் பூங்காக்கள் மட்டும்',
  'District': 'மாவட்டம்',
  'All districts': 'அனைத்து மாவட்டங்கள்',
  'crore': 'கோடி',
  // Investment totals (DIPR 1118, Nov 2026)
  '{n} MoUs · {amount} · {jobs} potential jobs — the Government’s reported total; no company-wise list is published.': '{n} புரிந்துணர்வு ஒப்பந்தங்கள் · {amount} · {jobs} சாத்தியமான வேலைவாய்ப்புகள் — அரசு வெளியிட்ட மொத்தம்; நிறுவனவாரிப் பட்டியல் வெளியிடப்படவில்லை.',
  'Reported by the Government in its Policy Notes 2026-27 and DIPR press releases': 'அரசு தனது 2026-27 கொள்கைக் குறிப்புகளிலும் செய்தி-மக்கள் தொடர்புத் துறை (DIPR) செய்தி வெளியீடுகளிலும் வெளியிட்டவை',
  '{n} MoUs · {period} · Government total': '{n} ஒப்பந்தங்கள் · {period} · அரசு மொத்தம்',
  'The Government reports {n} MoUs ({amount}, {period}) only as a total. A record appears here only when an official source gives that agreement’s own amount; companies it names without amounts are listed on the overview.': 'அரசு {n} புரிந்துணர்வு ஒப்பந்தங்களை ({amount}, {period}) மொத்தமாக மட்டுமே தருகிறது. ஒரு அதிகாரப்பூர்வ ஆதாரம் அந்த ஒப்பந்தத்தின் சொந்தத் தொகையைத் தரும்போது மட்டுமே பதிவு இங்கே தோன்றும்; தொகையின்றிப் பெயரிடப்பட்ட நிறுவனங்கள் கண்ணோட்டப் பக்கத்தில் உள்ளன.',
  'Since 10 May 2026 · to 25 Nov 2026': '10 மே 2026 முதல் · 25 நவம்பர் 2026 வரை',
  '25 November 2026': '25 நவம்பர் 2026',
  'Investment commitments since 10 May 2026 — Policy Note snapshot': '10 மே 2026 முதல் முதலீட்டு உறுதிமொழிகள் — கொள்கைக் குறிப்புப் பதிவு',
  'Vettri Tamil Nadu Investment and Conversion Conclave 2026': 'வெற்றித் தமிழ்நாடு முதலீடு மற்றும் செயலாக்க மாநாடு 2026',
  'Where every figure comes from': 'ஒவ்வொரு எண்ணும் எங்கிருந்து வருகிறது',
  'Each source below is an official government publication or register. The date is the latest data each one holds on NammaTN; daily sources refresh themselves.': 'கீழே உள்ள ஒவ்வொரு ஆதாரமும் அதிகாரப்பூர்வ அரசு வெளியீடு அல்லது பதிவேடு. தேதி என்பது NammaTN-இல் அந்த ஆதாரத்தின் சமீபத்திய தரவு; தினசரி ஆதாரங்கள் தானாகப் புதுப்பிக்கப்படுகின்றன.',
  'Refreshed daily': 'தினமும் புதுப்பிக்கப்படுகிறது',
  'Published once a year': 'ஆண்டுக்கு ஒருமுறை வெளியிடப்படுகிறது',
  'Updated when the Government publishes': 'அரசு வெளியிடும்போது புதுப்பிக்கப்படுகிறது',
  'Registers and reports NammaTN reads': 'NammaTN படிக்கும் பதிவேடுகளும் அறிக்கைகளும்',
  'National tables used for comparisons': 'ஒப்பீடுகளுக்குப் பயன்படுத்திய தேசிய அட்டவணைகள்',
  'Fixed snapshots checked against each publisher on 26 Nov 2026; updated when a new year is published.': '26 நவம்பர் 2026 அன்று ஒவ்வொரு வெளியீட்டாளருடனும் சரிபார்த்த நிலையான பதிவுகள்; புதிய ஆண்டு வெளியானதும் புதுப்பிக்கப்படும்.',
  'District profiles': 'மாவட்ட விவரங்கள்',
  'Open the source': 'ஆதாரத்தைத் திறக்க',
  'lakh crore': 'லட்சம் கோடி',
};
