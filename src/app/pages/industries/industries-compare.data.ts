/**
 * Tamil Nadu against seven large states, from national official statistics
 * only (MoSPI, Commerce, the Economic Survey). Every value below was checked
 * on 26 Nov 2026 against the publisher's own table or API (the source each
 * measure links to); derived values say how they were calculated. Values
 * keep the publisher's precision; the page rounds for display.
 *
 * A static snapshot on purpose: these tables change once a year, and a
 * comparison is only fair when every state comes from the same release.
 * Update a measure as a whole when its source publishes a new year.
 */

export type CompareFormat = 'pct' | 'rupees' | 'count' | 'usdMillion';

export interface CompareSource {
  label: string;
  href: string;
}

export interface CompareMeasure {
  key: string;
  label: string;
  labelTa: string;
  /** Period of the comparison (financial or calendar year), e.g. "2024-25". */
  period: string;
  format: CompareFormat;
  /** 'high': a bigger value ranks first. 'low': a smaller value ranks first (unemployment). */
  better: 'high' | 'low';
  /** One plain sentence: what the number measures. */
  means: string;
  meansTa: string;
  /** All-India value on the same definition, when the publisher has one. */
  india?: number;
  /** Label for the India line when it is a different but matching measure. */
  indiaLabel?: string;
  indiaLabelTa?: string;
  /** state key → value. */
  values: Record<StateKey, number>;
  sources: readonly CompareSource[];
  /** How the value was read or calculated, and what it does not show. */
  note: string;
  noteTa: string;
}

export const STATES = [
  { key: 'TN', name: 'Tamil Nadu', nameTa: 'தமிழ்நாடு' },
  { key: 'MH', name: 'Maharashtra', nameTa: 'மகாராஷ்டிரா' },
  { key: 'GJ', name: 'Gujarat', nameTa: 'குஜராத்' },
  { key: 'KA', name: 'Karnataka', nameTa: 'கர்நாடகா' },
  { key: 'UP', name: 'Uttar Pradesh', nameTa: 'உத்தரப் பிரதேசம்' },
  { key: 'TG', name: 'Telangana', nameTa: 'தெலங்கானா' },
  { key: 'AP', name: 'Andhra Pradesh', nameTa: 'ஆந்திரப் பிரதேசம்' },
  { key: 'KL', name: 'Kerala', nameTa: 'கேரளா' },
] as const;

export type StateKey = (typeof STATES)[number]['key'];

const MOSPI_STATE_ACCOUNTS: CompareSource = {
  label: 'MoSPI eSankhyiki · State accounts (base 2011-12)',
  href: 'https://esankhyiki.mospi.gov.in/macroindicators?product=nas',
};
const ASI_2024_25: CompareSource = {
  label: 'MoSPI · Annual Survey of Industries 2024-25, Volume I',
  href: 'https://www.mospi.gov.in/uploads/publications_reports/publications_reports1793774409703_2696ef1b-028b-4dbf-b247-41484d2473d2_Volume-I_ASI_2024-25.pdf',
};
const COMMERCE_STATES: CompareSource = {
  label: 'Department of Commerce · Trade Intelligence & Analytics, exports by state',
  href: 'https://trade-analytics.commerce.gov.in/',
};
const PLFS_2025: CompareSource = {
  label: 'MoSPI · Periodic Labour Force Survey, Annual Report 2025',
  href: 'https://mospi.gov.in/uploads/publications_reports/publications_reports1780040415321_0624fb13-fb47-40bc-b470-7c7e9635c3ef_PLFS_2025_F_REV_29052026.pdf',
};

export const COMPARE_MEASURES: readonly CompareMeasure[] = [
  {
    key: 'growth',
    label: 'Economic growth',
    labelTa: 'பொருளாதார வளர்ச்சி',
    period: '2024-25',
    format: 'pct',
    better: 'high',
    means: 'How much bigger the state economy (GSDP) got than the year before, after removing price rises.',
    meansTa: 'விலை உயர்வை நீக்கிய பின், முந்தைய ஆண்டை விட மாநிலப் பொருளாதாரம் (GSDP) எவ்வளவு வளர்ந்தது.',
    india: 6.4948,
    values: { TN: 11.1931, MH: 7.3457, GJ: 7.4139, KA: 7.33, UP: 10.8329, TG: 6.4643, AP: 8.2728, KL: 6.1944 },
    sources: [MOSPI_STATE_ACCOUNTS],
    note: 'Calculated from GSDP at constant 2011-12 prices, 2024-25 over 2023-24. 2024-25 is the latest year every state shown has reported; Tamil Nadu’s 2025-26 estimate is 10.83%. States revise these estimates.',
    noteTa: '2011-12 நிலையான விலையில் GSDP, 2023-24-இலிருந்து 2024-25 வரை கணக்கிடப்பட்டது. காட்டப்படும் எல்லா மாநிலங்களும் அறிவித்த சமீபத்திய ஆண்டு 2024-25; தமிழ்நாட்டின் 2025-26 மதிப்பீடு 10.83%. மாநிலங்கள் இம்மதிப்பீடுகளைத் திருத்துகின்றன.',
  },
  {
    key: 'income',
    label: 'Income per person',
    labelTa: 'நபர்வாரி வருமானம்',
    period: '2024-25',
    format: 'rupees',
    better: 'high',
    means: 'The state’s net domestic product divided by its population, at current prices — an average, not what a household earns.',
    meansTa: 'மாநிலத்தின் நிகர உள்நாட்டு உற்பத்தியை மக்கள்தொகையால் வகுத்தது (நடப்பு விலை) — இது சராசரி; ஒரு குடும்பத்தின் வருமானம் அல்ல.',
    india: 205324,
    indiaLabel: 'India (per-capita net national income)',
    indiaLabelTa: 'இந்தியா (நபர்வாரி நிகர தேசிய வருமானம்)',
    values: { TN: 361619, MH: 317801, GJ: 327195, KA: 386156, UP: 109844, TG: 380031, AP: 266699, KL: 308338 },
    sources: [
      MOSPI_STATE_ACCOUNTS,
      { label: 'Economic Survey 2025-26 · Statistical Appendix, Table 1.1', href: 'https://www.indiabudget.gov.in/economicsurvey/doc/stat/tab1.1.pdf' },
    ],
    note: 'Per-capita NSDP at current prices as published. The India line is per-capita net national income (provisional), the closest national measure.',
    noteTa: 'நடப்பு விலையில் நபர்வாரி NSDP, வெளியிடப்பட்டபடி. இந்தியாவுக்கான வரி நபர்வாரி நிகர தேசிய வருமானம் (தற்காலிகம்) — அதற்கு நெருக்கமான தேசிய அளவீடு.',
  },
  {
    key: 'manufacturing',
    label: 'Manufacturing’s share of the economy',
    labelTa: 'பொருளாதாரத்தில் உற்பத்தித் துறையின் பங்கு',
    period: '2024-25',
    format: 'pct',
    better: 'high',
    means: 'Out of every ₹100 of value added in the state, how much came from manufacturing.',
    meansTa: 'மாநிலத்தில் உருவான ஒவ்வொரு ₹100 மதிப்புக் கூட்டலில் உற்பத்தித் துறையிலிருந்து வந்தது எவ்வளவு.',
    india: 13.8879,
    values: { TN: 18.2284, MH: 15.0809, GJ: 32.8384, KA: 11.7189, UP: 11.6966, TG: 8.5657, AP: 10.9586, KL: 9.1627 },
    sources: [MOSPI_STATE_ACCOUNTS],
    note: 'Calculated: manufacturing GSVA ÷ total GSVA at current prices, where total GSVA = GSDP − taxes on products + subsidies on products, all from the same MoSPI tables.',
    noteTa: 'கணக்கீடு: நடப்பு விலையில் உற்பத்தித் துறை GSVA ÷ மொத்த GSVA; மொத்த GSVA = GSDP − பொருள் வரிகள் + பொருள் மானியங்கள், அனைத்தும் அதே MoSPI அட்டவணைகளிலிருந்து.',
  },
  {
    key: 'factories',
    label: 'Factories',
    labelTa: 'தொழிற்சாலைகள்',
    period: '2024-25',
    format: 'count',
    better: 'high',
    means: 'Registered factories counted by the Annual Survey of Industries.',
    meansTa: 'தொழில்களின் ஆண்டு ஆய்வு (ASI) கணக்கிட்ட பதிவு செய்யப்பட்ட தொழிற்சாலைகள்.',
    india: 266931,
    values: { TN: 41221, MH: 27379, GJ: 33084, KA: 15629, UP: 24964, TG: 13937, AP: 15602, KL: 7497 },
    sources: [ASI_2024_25],
    note: 'Estimated number of factories in each State table. Of Tamil Nadu’s 41,221 factories, 32,482 were in operation during the year.',
    noteTa: 'ஒவ்வொரு மாநில அட்டவணையிலும் உள்ள தொழிற்சாலைகளின் மதிப்பிடப்பட்ட எண்ணிக்கை. தமிழ்நாட்டின் 41,221 தொழிற்சாலைகளில் 32,482 ஆண்டில் இயங்கின.',
  },
  {
    key: 'factoryJobs',
    label: 'People working in factories',
    labelTa: 'தொழிற்சாலைகளில் பணிபுரிவோர்',
    period: '2024-25',
    format: 'count',
    better: 'high',
    means: 'Everyone working in surveyed factories: workers, contract staff, supervisors and other employees.',
    meansTa: 'ஆய்வில் உள்ள தொழிற்சாலைகளில் பணிபுரியும் அனைவரும்: தொழிலாளர்கள், ஒப்பந்தப் பணியாளர்கள், மேற்பார்வையாளர்கள், பிற ஊழியர்கள்.',
    india: 20996913,
    values: { TN: 3147520, MH: 2747179, GJ: 2726813, KA: 1314946, UP: 1831165, TG: 987217, AP: 824154, KL: 334279 },
    sources: [ASI_2024_25],
    note: '“Total persons engaged” in the ASI State tables. It covers registered factories only, not all jobs in the state. Tamil Nadu: 26,05,996 of them are workers.',
    noteTa: 'ASI மாநில அட்டவணைகளில் “மொத்தம் ஈடுபட்ட நபர்கள்”. பதிவு செய்யப்பட்ட தொழிற்சாலைகள் மட்டும்; மாநிலத்தின் எல்லா வேலைகளும் அல்ல. தமிழ்நாடு: இவர்களில் 26,05,996 பேர் தொழிலாளர்கள்.',
  },
  {
    key: 'exports',
    label: 'Goods exports',
    labelTa: 'பொருள் ஏற்றுமதி',
    period: '2025-26',
    format: 'usdMillion',
    better: 'high',
    means: 'The value of goods shipped abroad that were produced in the state.',
    meansTa: 'மாநிலத்தில் உற்பத்தியாகி வெளிநாடுகளுக்கு அனுப்பப்பட்ட பொருட்களின் மதிப்பு.',
    values: { TN: 59287.27, MH: 69905.4, GJ: 110634.15, KA: 34397.91, UP: 22771.42, TG: 13874.4, AP: 19979.71, KL: 5155.11 },
    sources: [COMMERCE_STATES],
    note: 'Financial year April–March, by the state of origin on shipping bills. Tamil Nadu’s share of exports with a recorded state of origin: 13.56%, up 13.64% on 2024-25. Latest half-year (April–September 2026): US$27,988 million, still 3rd.',
    noteTa: 'நிதியாண்டு ஏப்ரல்–மார்ச், கப்பல் ரசீதுகளில் உள்ள உற்பத்தி மாநிலப்படி. உற்பத்தி மாநிலம் பதிவான ஏற்றுமதியில் தமிழ்நாட்டின் பங்கு: 13.56%; 2024-25-ஐ விட 13.64% அதிகம். சமீபத்திய அரையாண்டு (ஏப்ரல்–செப்டம்பர் 2026): US$27,988 மில்லியன், தொடர்ந்து 3-ஆவது இடம்.',
  },
  {
    key: 'electronics',
    label: 'Electronics exports',
    labelTa: 'மின்னணு ஏற்றுமதி',
    period: '2025-26',
    format: 'usdMillion',
    better: 'high',
    means: 'The value of electronic goods (phones, components and other electronics) exported from the state.',
    meansTa: 'மாநிலத்திலிருந்து ஏற்றுமதியான மின்னணுப் பொருட்களின் (கைபேசிகள், உதிரிபாகங்கள், பிற மின்னணு) மதிப்பு.',
    values: { TN: 19966.7, MH: 4313.57, GJ: 2189.56, KA: 9476.2, UP: 5299.42, TG: 762.76, AP: 333.1, KL: 193.34 },
    sources: [COMMERCE_STATES],
    note: 'Commerce’s “Electronic goods” group, by state of origin. Tamil Nadu’s share of state-tagged electronics exports: 41.63%, up 36.27% on 2024-25. Latest half-year (April–September 2026): US$10,655 million, still 1st.',
    noteTa: 'வர்த்தகத் துறையின் “மின்னணுப் பொருட்கள்” தொகுப்பு, உற்பத்தி மாநிலப்படி. மாநிலம் பதிவான மின்னணு ஏற்றுமதியில் தமிழ்நாட்டின் பங்கு: 41.63%; 2024-25-ஐ விட 36.27% அதிகம். சமீபத்திய அரையாண்டு (ஏப்ரல்–செப்டம்பர் 2026): US$10,655 மில்லியன், தொடர்ந்து 1-ஆவது இடம்.',
  },
  {
    key: 'workforce',
    label: 'People working or looking for work',
    labelTa: 'வேலை செய்வோர் அல்லது வேலை தேடுவோர்',
    period: '2025',
    format: 'pct',
    better: 'high',
    means: 'Of people aged 15 and over, the share who are working or looking for work (labour force participation).',
    meansTa: '15 வயதும் அதற்கு மேற்பட்டவர்களில், வேலை செய்வோர் அல்லது வேலை தேடுவோரின் பங்கு (தொழிலாளர் பங்கேற்பு விகிதம்).',
    india: 59.3,
    values: { TN: 62.3, MH: 59.5, GJ: 65.2, KA: 59.4, UP: 55.2, TG: 61.4, AP: 60.9, KL: 57.4 },
    sources: [PLFS_2025],
    note: 'Calendar year 2025, usual status (ps+ss), rural and urban together (Appendix Table 16.0). Women in Tamil Nadu: 47.3%, India 40.0%. The survey design changed in 2025, so earlier years are not directly comparable.',
    noteTa: 'நாட்காட்டி ஆண்டு 2025, வழக்கமான நிலை (ps+ss), கிராமம் மற்றும் நகரம் சேர்த்து (பின்னிணைப்பு அட்டவணை 16.0). தமிழ்நாட்டுப் பெண்கள்: 47.3%, இந்தியா 40.0%. 2025-இல் ஆய்வு முறை மாறியதால் முந்தைய ஆண்டுகளுடன் நேரடியாக ஒப்பிட இயலாது.',
  },
  {
    key: 'unemployment',
    label: 'Unemployment',
    labelTa: 'வேலையின்மை',
    period: '2025',
    format: 'pct',
    better: 'low',
    means: 'Of people working or looking for work, the share who had no work. Lower is better.',
    meansTa: 'வேலை செய்வோர் அல்லது தேடுவோரில், வேலை இல்லாதவர்களின் பங்கு. குறைவாக இருப்பது நல்லது.',
    india: 3.1,
    values: { TN: 3.4, MH: 2.4, GJ: 0.9, KA: 2.3, UP: 2.7, TG: 5.0, AP: 4.2, KL: 4.4 },
    sources: [PLFS_2025],
    note: 'Calendar year 2025, age 15 and over, usual status (ps+ss), rural and urban together (Appendix Table 18.0). Read it with participation: a state where fewer people seek work can show a lower rate.',
    noteTa: 'நாட்காட்டி ஆண்டு 2025, 15 வயதும் மேலும், வழக்கமான நிலை (ps+ss), கிராமம் மற்றும் நகரம் சேர்த்து (பின்னிணைப்பு அட்டவணை 18.0). பங்கேற்பு விகிதத்துடன் சேர்த்துப் படிக்கவும்: குறைவானோர் வேலை தேடும் மாநிலத்தில் விகிதம் குறைவாகத் தோன்றலாம்.',
  },
];

/** The three Tamil Nadu headline answers on the Overview. */
export const TN_HEADLINES = {
  growth: { value: 10.83, period: '2025-26', source: MOSPI_STATE_ACCOUNTS },
  manufacturingShare: { value: 18.2284, period: '2024-25', source: MOSPI_STATE_ACCOUNTS },
  factoryJobs: { value: 3147520, period: '2024-25', rank: 1, source: ASI_2024_25 },
} as const;

/** Tamil for the compare view and headline cards (page-local; keeps the main dictionary out of it). */
export const INDUSTRIES_COMPARE_TA: Readonly<Record<string, string>> = {
  'Compare states': 'மாநில ஒப்பீடு',
  'Tamil Nadu and seven other large states, from national official statistics.': 'தமிழ்நாடும் ஏழு பெரிய மாநிலங்களும், தேசிய அதிகாரப்பூர்வப் புள்ளிவிவரங்களிலிருந்து.',
  'Choose a measure': 'அளவீட்டைத் தேர்ந்தெடுக்கவும்',
  'What this shows': 'இது காட்டுவது',
  'All-India': 'அகில இந்தியா',
  'India': 'இந்தியா',
  'How it was read': 'எப்படிப் பெறப்பட்டது',
  'Ranked among the 8 states shown, not all states.': 'காட்டப்படும் 8 மாநிலங்களுக்குள் மட்டும் தரவரிசை; எல்லா மாநிலங்களிலும் அல்ல.',
  '{state}: {value} — {rank} of the 8 states shown.': '{state}: {value} — காட்டப்படும் 8 மாநிலங்களில் {rank}.',
  'Tamil Nadu at a glance': 'ஒரு பார்வையில் தமிழ்நாடு',
  'Three answers from national official statistics. Tap one to compare it with other states.': 'தேசிய அதிகாரப்பூர்வப் புள்ளிவிவரங்களிலிருந்து மூன்று பதில்கள். பிற மாநிலங்களுடன் ஒப்பிட ஒன்றைத் தொடவும்.',
  'Economic growth': 'பொருளாதார வளர்ச்சி',
  'Manufacturing’s share of the economy': 'பொருளாதாரத்தில் உற்பத்தித் துறையின் பங்கு',
  'People working in factories': 'தொழிற்சாலைகளில் பணிபுரிவோர்',
  '{period} · growth after removing price rises': '{period} · விலை உயர்வை நீக்கிய பின் வளர்ச்சி',
  '{period} · about ₹{n} of every ₹100 of value added': '{period} · ஒவ்வொரு ₹100 மதிப்புக் கூட்டலில் சுமார் ₹{n}',
  '{period} · the most of any state': '{period} · எல்லா மாநிலங்களிலும் அதிகம்',
  'lakh': 'லட்சம்',
  'US${n} million': 'US${n} மில்லியன்',
  'Sources': 'ஆதாரங்கள்',
  'States were compared on the same year and the same definition. Values were checked against each publisher’s table on 26 Nov 2026.': 'மாநிலங்கள் ஒரே ஆண்டு, ஒரே வரையறையில் ஒப்பிடப்பட்டன. மதிப்புகள் 26 நவம்பர் 2026 அன்று ஒவ்வொரு வெளியீட்டாளரின் அட்டவணையுடன் சரிபார்க்கப்பட்டன.',
  'Compare with other states': 'பிற மாநிலங்களுடன் ஒப்பிடுக',
  'Bar chart, highest first': 'பட்டை வரைபடம், அதிகம் முதலில்',
  'Bar chart, lowest first': 'பட்டை வரைபடம், குறைவு முதலில்',
  // ASI note on the Overview
  'ASI 2024-25 Volume I gives the State’s absolute figures: {w} workers, {p} persons engaged and ₹{g} crore GVA.': 'ASI 2024-25 தொகுதி I மாநிலத்தின் முழு எண்ணிக்கைகளைத் தருகிறது: {w} தொழிலாளர்கள், {p} ஈடுபட்ட நபர்கள், ₹{g} கோடி GVA.',
};

/** Tamil Nadu's rank among the states shown (1 = best; ties share a rank). */
export function tnRank(m: CompareMeasure): number {
  const tn = m.values.TN;
  return 1 + STATES.filter((s) => (m.better === 'low' ? m.values[s.key] < tn : m.values[s.key] > tn)).length;
}
