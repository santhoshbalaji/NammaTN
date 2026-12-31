import { inject } from '@angular/core';
import { I18nService } from '../../core/i18n/i18n.service';
import { DASHBOARD_TA } from '../dashboard/dashboard.i18n';

/**
 * Tamil strings used only by the detail-page pattern (`ui-detail-page`,
 * `ui-breadcrumb`, `ui-detail-map`) and the public detail pages built on it
 * (hospital, police station / office, Assembly seat, Minister, district,
 * department, waterbody, substation, quarry, heritage). Kept out of the main
 * `core/i18n/translations.ts` dictionary so the initial bundle does not grow;
 * each page registers it via `injectDetailI18n()` (a field initialiser, before
 * its first render). English text is the key, as in `TA`; the main `TA` wins
 * on overlap. Also registers the dashboard dictionary (`ui-source-note`).
 */
export const DETAIL_TA: Readonly<Record<string, string>> = {
  "From the Policy Note": "கொள்கைக் குறிப்பிலிருந்து",
  "Tables from the department’s own Policy Note, copied exactly as printed. Each one was checked against the PDF page by NammaTN staff before it was shown here.": "துறையின் சொந்தக் கொள்கைக் குறிப்பிலிருந்து, அச்சிட்டபடியே எடுத்த அட்டவணைகள். இங்கு காட்டும் முன் ஒவ்வொன்றையும் நம்ம TN பணியாளர்கள் PDF பக்கத்துடன் சரிபார்த்தனர்.",
  "Checked against the PDF on {date}": "{date} அன்று PDF உடன் சரிபார்க்கப்பட்டது",
  'Fetched': 'பெறப்பட்டது',
  'Map showing where this is': 'இது அமைந்துள்ள இடத்தைக் காட்டும் வரைபடம்',
  // Detail pages
  'About this site': 'இந்தத் தலம் பற்றி',
  'Address not yet on record for this hospital.': 'இந்த மருத்துவமனையின் முகவரி இன்னும் பதிவில் இல்லை.',
  'Beds, timings and emergency services are not published for this hospital': 'இந்த மருத்துவமனையின் படுக்கைகள், நேரம், அவசர சேவை விவரங்கள் வெளியிடப்படவில்லை',
  'The official facility list gives only its name, type and location. In an emergency, call 108.': 'அதிகாரப்பூர்வ மருத்துவமனைப் பட்டியல் பெயர், வகை, இருப்பிடத்தை மட்டுமே தருகிறது. அவசரத்தில் 108 ஐ அழையுங்கள்.',
  'Demographics from the Census of India 2011.': 'மக்கள்தொகை விவரங்கள்: இந்திய மக்கள்தொகைக் கணக்கெடுப்பு 2011.',
  'Department sections': 'துறைப் பகுதிகள்',
  'Incoming lines are not published for this substation.': 'இந்தத் துணை மின்நிலையத்தின் உள்வரும் இணைப்புகள் வெளியிடப்படவில்லை.',
  'Location and contact': 'இருப்பிடமும் தொடர்பும்',
  'Location not yet on record.': 'இருப்பிடம் இன்னும் பதிவில் இல்லை.',
  'Minister portfolio public record': 'அமைச்சர் துறைப் பொதுப் பதிவு',
  'No officers on record for this station yet.': 'இந்த நிலையத்துக்கு இன்னும் அதிகாரிகள் பதிவில் இல்லை.',
  'No stations on record yet.': 'இன்னும் காவல் நிலையங்கள் பதிவில் இல்லை.',
  'Office not confirmed': 'அலுவலகம் உறுதிசெய்யப்படவில்லை',
  'The official police lists do not say which office runs this place, so we do not name its senior officers.': 'இந்த இடத்தை எந்த அலுவலகம் நிர்வகிக்கிறது என்று அதிகாரப்பூர்வ காவல் பட்டியல்களில் இல்லை. அதனால் இதன் மூத்த அதிகாரிகளின் பெயர்களைக் காட்டவில்லை.',
  'Peak demand or capacity is not published for this substation.': 'இந்தத் துணை மின்நிலையத்தின் உச்சத் தேவை அல்லது திறன் வெளியிடப்படவில்லை.',
  'Public record': 'பொதுப் பதிவு',
  'Quarry / lease': 'குவாரி / குத்தகை',
  'Senior officers': 'மூத்த அதிகாரிகள்',
  'Responsible authority': 'பொறுப்பான அதிகார அமைப்பு',
  // Department budget page (/departments/:slug/budget)
  'All department budgets': 'அனைத்துத் துறைகளின் நிதிநிலை',
  'No demand for grants of its own': 'சொந்த மானியக் கோரிக்கை இல்லை',
  'This department has no demand for grants of its own in the 2026-27 budget. Its spending is recorded under another department’s demand.': 'இத்துறைக்கு 2026-27 நிதிநிலையில் சொந்த மானியக் கோரிக்கை இல்லை. இதன் செலவு வேறொரு துறையின் மானியக் கோரிக்கையின் கீழ் பதிவு செய்யப்படுகிறது.',
  'Demand 4 is now administered by the Social Justice Department, following the 6 July 2026 rename, and keeps its number.': 'மானியக் கோரிக்கை 4 இப்போது சமூக நீதித் துறையால் நிர்வகிக்கப்படுகிறது — 6 ஜூலை 2026 பெயர் மாற்றத்தைத் தொடர்ந்து; அதன் எண் மாறவில்லை.',
  'No standalone demand. Its expenditure is recorded under Social Welfare and Women Empowerment, Demand 45.': 'தனி மானியக் கோரிக்கை இல்லை. இதன் செலவு சமூக நலன் மற்றும் மகளிர் உரிமைத் துறையின் மானியக் கோரிக்கை 45-இன் கீழ் பதிவு செய்யப்படுகிறது.',
  'No standalone demand. Its helpline expenditure is recorded under Public Department, Demand 38.': 'தனி மானியக் கோரிக்கை இல்லை. இதன் உதவி மையச் செலவு பொதுத் துறையின் மானியக் கோரிக்கை 38-இன் கீழ் பதிவு செய்யப்படுகிறது.',
  'Pension, interest and debt repayment are statewide charges this department administers for the whole government. They are listed in the four-stage table but are not part of its budget or of the figures here.': 'ஓய்வூதியம், வட்டி, கடன் திருப்பிச் செலுத்துதல் ஆகியவை முழு அரசுக்காக இத்துறை நிர்வகிக்கும் மாநில அளவிலான பொறுப்புச் செலவுகள். அவை நான்கு கட்ட அட்டவணையில் பட்டியலிடப்பட்டுள்ளன; ஆனால் இத்துறையின் நிதிநிலையிலோ இங்குள்ள எண்ணிக்கைகளிலோ சேர்க்கப்படவில்லை.',
  'Could not load this department budget.': 'இத்துறையின் நிதிநிலையை ஏற்ற முடியவில்லை.',
  'Budget 2026-27': 'நிதிநிலை 2026-27',
  'Revised Budget Estimates, net': 'திருத்திய நிதிநிலை மதிப்பீடுகள், நிகரம்',
  'Change vs RE 2025-26': 'திருத்திய மதிப்பீடு 2025-26 உடன் ஒப்பிடுகையில் மாற்றம்',
  'Revised Estimates 2025-26': 'திருத்திய மதிப்பீடுகள் 2025-26',
  '{pct} vs Revised Estimates 2025-26': 'திருத்திய மதிப்பீடுகள் 2025-26 உடன் ஒப்பிடுகையில் {pct}',
  'Share of the state’s departmental budget': 'மாநிலத் துறைகளின் நிதிநிலையில் பங்கு',
  'of {total} across all departments': 'அனைத்துத் துறைகளின் {total}-இல்',
  'Capital share': 'மூலதனப் பங்கு',
  'of the gross amount in the demand books': 'மானியக் கோரிக்கை நூல்களின் மொத்தத் தொகையில்',
  'Budget across four stages': 'நான்கு கட்டங்களில் நிதிநிலை',
  'Net expenditure (after recoveries) per demand, ₹ crore. These are four budget stages — accounts, revised estimate, interim and revised budget — not four years of spending.': 'ஒவ்வொரு மானியக் கோரிக்கையின் நிகரச் செலவு (வசூல்களைக் கழித்த பின்), ₹ கோடியில். இவை நான்கு நிதிநிலைக் கட்டங்கள் — கணக்குகள், திருத்திய மதிப்பீடு, இடைக்கால நிதிநிலை, திருத்திய நிதிநிலை — நான்கு ஆண்டுகளின் செலவு அல்ல.',
  'Department total': 'துறையின் மொத்தம்',
  'Interim BE 2026-27': 'இடைக்கால நிதிநிலை மதிப்பீடு 2026-27',
  'Where the money goes': 'பணம் எங்கே செல்கிறது',
  'Offices (heads of department) by their gross RBE 2026-27 amount, ₹ crore. Top ten shown; the full list is below.': 'அலுவலகங்கள் (துறைத் தலைமைகள்) — 2026-27 திருத்திய நிதிநிலையின் மொத்தத் தொகைப்படி, ₹ கோடியில். முதல் பத்து காட்டப்பட்டுள்ளன; முழுப் பட்டியல் கீழே.',
  'Offices (heads of department)': 'அலுவலகங்கள் (துறைத் தலைமைகள்)',
  'pp.': 'பக்.',
  'The demand books’ net expenditure by major head of account, ₹ crore.': 'மானியக் கோரிக்கை நூல்களின் முதன்மைக் கணக்குத் தலைப்பு வாரியான நிகரச் செலவு, ₹ கோடியில்.',
  'Announced in the 2026-27 budget speech, with how each is funded and how far it has got.': '2026-27 நிதிநிலை உரையில் அறிவிக்கப்பட்டவை — ஒவ்வொன்றுக்கும் நிதி எவ்வாறு வழங்கப்படுகிறது, அது எந்த நிலையை எட்டியுள்ளது.',
  'Track these announcements': 'இந்த அறிவிப்புகளைக் கண்காணிக்க',
  'Announcement': 'அறிவிப்பு',
  'Amount': 'தொகை',
  'as stated': 'அறிவித்தபடி',
  'Funding': 'நிதி',
  'No budget announcements are recorded for this department.': 'இத்துறைக்கு நிதிநிலை அறிவிப்புகள் எதுவும் பதிவில் இல்லை.',
  'Funding confirmed': 'நிதி உறுதிசெய்யப்பட்டது',
  'Order issued': 'ஆணை வெளியிடப்பட்டது',
  'Programme estimate': 'திட்ட மதிப்பீடு',
  'Programme envelope': 'திட்டத்துக்கான மொத்த ஒதுக்கீடு',
  'Phased programme': 'கட்டம் கட்டமாகச் செயல்படும் திட்டம்',
  'Mixed funding': 'கலப்பு நிதி',
  'Central funding sought': 'ஒன்றிய அரசின் நிதி கோரப்பட்டுள்ளது',
  'Proposal submitted': 'முன்மொழிவு சமர்ப்பிக்கப்பட்டது',
  'Being reconciled': 'கணக்கு ஒப்பீட்டில் உள்ளது',
  'Target, not in the state budget': 'இலக்கு மட்டும், மாநில நிதிநிலையில் இல்லை',
  'Amount not stated': 'தொகை குறிப்பிடப்படவில்லை',
  'Major schemes with their 2026-27 allocation, ₹ crore.': 'முக்கியத் திட்டங்களும் அவற்றின் 2026-27 ஒதுக்கீடும், ₹ கோடியில்.',
  'No schemes are recorded for this department.': 'இத்துறைக்குத் திட்டங்கள் எதுவும் பதிவில் இல்லை.',
  'Ongoing': 'நடைமுறையில் உள்ளது',
  'Official documents': 'அதிகாரப்பூர்வ ஆவணங்கள்',
  'Each document opens on the official site in a new tab. NammaTN links them; it does not summarise them.': 'ஒவ்வொரு ஆவணமும் அதிகாரப்பூர்வ இணையதளத்தில் புதிய தாவலில் திறக்கும். நம்ம TN இணைப்புகளை மட்டுமே தருகிறது; அவற்றைச் சுருக்கித் தருவதில்லை.',
  'Policy Note': 'கொள்கை விளக்கக் குறிப்பு',
  '{n} pages': '{n} பக்கங்கள்',
  'No Policy Note is listed for this department.': 'இத்துறைக்குக் கொள்கை விளக்கக் குறிப்பு எதுவும் பட்டியலிடப்படவில்லை.',
  'Demand books (RBE 2026-27)': 'மானியக் கோரிக்கை நூல்கள் (திருத்திய நிதிநிலை 2026-27)',
  'No demand book of its own.': 'சொந்த மானியக் கோரிக்கை நூல் இல்லை.',
  'CAG Appropriation Accounts': 'CAG ஒதுக்கீட்டுக் கணக்குகள்',
  'Grant No. {n} in the CAG Appropriation Accounts': 'CAG ஒதுக்கீட்டுக் கணக்குகளில் மானிய எண் {n}',
  'Grant Nos. {n} in the CAG Appropriation Accounts': 'CAG ஒதுக்கீட்டுக் கணக்குகளில் மானிய எண்கள் {n}',
  'No grant of its own in the CAG Appropriation Accounts.': 'CAG ஒதுக்கீட்டுக் கணக்குகளில் சொந்த மானியம் இல்லை.',
  'Earlier years': 'முந்தைய ஆண்டுகள்',
  'Grant-by-grant actual spending, audited by the CAG. Grant numbers as in 2024-25.': 'மானிய வாரியான உண்மைச் செலவு, CAG தணிக்கை செய்தது. மானிய எண்கள் 2024-25 கணக்குகளின்படி.',
  'CAG audit reports covering this department': 'இத்துறை தொடர்பான CAG தணிக்கை அறிக்கைகள்',
  'Reports of the Comptroller and Auditor General tabled in the Assembly since 2020, newest first.': '2020 முதல் சட்டமன்றத்தில் வைக்கப்பட்ட இந்தியத் தலைமைக் கணக்குத் தணிக்கையாளரின் (CAG) அறிக்கைகள், புதியவை முதலில்.',
  'Report no.': 'அறிக்கை எண்',
  'Tabled': 'சட்டமன்றத்தில் வைக்கப்பட்டது',
  'Report page': 'அறிக்கைப் பக்கம்',
  'No CAG audit report tabled since 2020 is mapped to this department.': '2020 முதல் சட்டமன்றத்தில் வைக்கப்பட்ட CAG தணிக்கை அறிக்கை எதுவும் இத்துறையுடன் இணைக்கப்படவில்லை.',
  'Documents checked': 'ஆவணங்கள் சரிபார்க்கப்பட்டது',
  'Revised Budget Estimates 2026-27 demand books, Finance Department': 'திருத்திய நிதிநிலை மதிப்பீடுகள் 2026-27 மானியக் கோரிக்கை நூல்கள், நிதித் துறை',
  'Figures are from the Revised Budget Estimates 2026-27 demand books. Policy Notes and CAG reports are linked, not summarised.': 'எண்ணிக்கைகள் 2026-27 திருத்திய நிதிநிலை மதிப்பீடுகளின் மானியக் கோரிக்கை நூல்களிலிருந்து எடுக்கப்பட்டவை. கொள்கை விளக்கக் குறிப்புகளும் CAG அறிக்கைகளும் இணைப்புகளாக மட்டுமே தரப்பட்டுள்ளன, சுருக்கப்படவில்லை.',
  // Design-system demo
  'The single-record page (the issue detail is the reference): a breadcrumb, always; a header with the record name (display-cased), Tamil name, a meta line with icons, a badge row and actions in order — secondary links, then one red “Report an issue here” that pre-fills the report; an optional notice or source note; a KPI strip; main-column panels; and a right rail for location (mini map), responsible authority, contact and representatives, which drops below the main column under 1024px.':
    'ஒற்றைப் பதிவுப் பக்கம் (புகார் விவரப் பக்கமே மாதிரி): எப்போதும் ஒரு வழித்தடம்; பதிவின் பெயர், தமிழ்ப் பெயர், சின்னங்களுடன் ஒரு விவர வரி, ஒரு பட்டை வரிசை மற்றும் வரிசைப்படி செயல்கள் — இரண்டாம் நிலை இணைப்புகள், பின்னர் புகாரை முன்நிரப்பும் ஒரே சிவப்பு “இங்கே புகார் தெரிவிக்கவும்” பொத்தான் — கொண்ட தலைப்பு; விருப்பமான அறிவிப்பு அல்லது ஆதாரக் குறிப்பு; KPI வரிசை; முதன்மைப் பத்திப் பகுதிகள்; இருப்பிடம் (சிறு வரைபடம்), பொறுப்பான அதிகார அமைப்பு, தொடர்பு, பிரதிநிதிகளுக்கான வலது பக்கப் பட்டை — 1024px-க்குக் கீழ் அது முதன்மைப் பத்திக்குக் கீழே இறங்கும்.',
  "Download this department’s data": "இந்தத் துறையின் தரவைப் பதிவிறக்குங்கள்",
  "The rows behind this page as CSV files. Every row links the official page it was read from.": "இந்தப் பக்கத்தின் பின்னாலுள்ள வரிசைகள் CSV கோப்புகளாக. ஒவ்வொரு வரிசையும் அது படிக்கப்பட்ட அதிகாரப்பூர்வப் பக்கத்தை இணைக்கிறது.",
};

/** `inject(I18nService)` that also registers the detail (and dashboard) dictionaries. */
export function injectDetailI18n(): I18nService {
  const i18n = inject(I18nService);
  i18n.extend(DASHBOARD_TA);
  i18n.extend(DETAIL_TA);
  return i18n;
}
