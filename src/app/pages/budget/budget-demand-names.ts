import type { PageMeta } from '../../core/meta/meta.service';
import type { BudgetDemand } from '../../core/budget/budget-transparency.models';
import { clip, type MetaI18n } from '../../core/meta/page-meta';
import { formatCrore } from './budget-format';

/** The year of the demand books the demand pages show. */
export const DEMAND_YEAR = '2026-27';

/**
 * The 57 demands for grants of the 2026-27 books, by the name `demandName`
 * gives them. KEEP IN STEP with backend/internal/handler/seo_budget_names.go
 * (checked by seo_budget_test.go).
 */
export const DEMAND_TA: Readonly<Record<string, string>> = {
  'State Legislature': 'மாநிலச் சட்டமன்றம்',
  'Governor and Council of Ministers': 'ஆளுநர் மற்றும் அமைச்சரவை',
  'Administration of Justice': 'நீதி நிருவாகம்',
  'Social Justice': 'சமூக நீதி',
  'Agriculture and Farmer’s Welfare': 'வேளாண்மை மற்றும் உழவர் நலன்',
  'Animal Husbandry': 'கால்நடை பராமரிப்பு',
  'Fisheries and Fishermen Welfare': 'மீன்வளம் மற்றும் மீனவர் நலன்',
  'Dairy Development': 'பால்வளம்',
  'Backward Classes, Most Backward Classes and Minorities Welfare': 'பிற்படுத்தப்பட்டோர், மிகப்பிற்படுத்தப்பட்டோர் மற்றும் சிறுபான்மையினர் நலன்',
  'Commercial Taxes': 'வணிக வரிகள்',
  'Stamps and Registration': 'முத்திரைத்தாள்கள் மற்றும் பதிவு',
  'Co-operation': 'கூட்டுறவு',
  'Food and Consumer Protection': 'உணவு மற்றும் நுகர்வோர் பாதுகாப்பு',
  'Energy': 'எரிசக்தி',
  'Environment and Climate Change': 'சுற்றுச்சூழல் மற்றும் காலநிலை மாற்றம்',
  'Finance': 'நிதி',
  'Handlooms and Textiles': 'கைத்தறி மற்றும் துணிநூல்',
  'Khadi, Village Industries and Handicrafts': 'கதர், கிராமத் தொழில்கள் மற்றும் கைவினைப் பொருட்கள்',
  'Health and Family Welfare': 'மருத்துவம் மற்றும் மக்கள் நல்வாழ்வு',
  'Higher Education': 'உயர் கல்வி',
  'Highways and Minor Ports': 'நெடுஞ்சாலைகள் மற்றும் சிறு துறைமுகங்கள்',
  'Police': 'காவல்துறை',
  'Fire and Rescue Services': 'தீயணைப்பு மற்றும் மீட்புப் பணிகள்',
  'Prisons and Correctional Services': 'சிறைகள் மற்றும் சீர்திருத்தப் பணிகள்',
  'Motor Vehicles Acts-administration': 'மோட்டார் வாகனச் சட்டங்கள் – நிருவாகம்',
  'Housing and Urban Development': 'வீட்டுவசதி மற்றும் நகர்ப்புற வளர்ச்சி',
  'Industries, Investment Promotion and Commerce': 'தொழில், முதலீட்டு ஊக்குவிப்பு மற்றும் வர்த்தகம்',
  'Information and Publicity': 'செய்தி மற்றும் விளம்பரம்',
  'Tourism – Art and Culture': 'சுற்றுலா – கலை மற்றும் பண்பாடு',
  'Stationery and Printing': 'எழுதுபொருள் மற்றும் அச்சு',
  'Information Technology and Digital Services': 'தகவல் தொழில்நுட்பவியல் மற்றும் டிஜிட்டல் சேவைகள்',
  'Labour Welfare and Skill Development': 'தொழிலாளர் நலன் மற்றும் திறன் மேம்பாடு',
  'Law': 'சட்டம்',
  'Municipal Administration and Water Supply': 'நகராட்சி நிருவாகம் மற்றும் குடிநீர் வழங்கல்',
  'Human Resources Management': 'மனிதவள மேலாண்மை',
  'Planning and Development': 'திட்டம் மற்றும் வளர்ச்சி',
  'Prohibition and Excise': 'மதுவிலக்கு மற்றும் ஆயத்தீர்வை',
  'Public Department': 'பொதுத்துறை',
  'Buildings': 'கட்டிடங்கள்',
  'Water Resources': 'நீர்வளம்',
  'Revenue and Disaster Management': 'வருவாய் மற்றும் பேரிடர் மேலாண்மை',
  'Rural Development and Panchayat Raj': 'ஊரக வளர்ச்சி மற்றும் ஊராட்சி',
  'School Education': 'பள்ளிக் கல்வி',
  'Micro, Small and Medium Enterprises': 'குறு, சிறு மற்றும் நடுத்தரத் தொழில் நிறுவனங்கள்',
  'Social Welfare and Women Empowerment': 'சமூக நலன் மற்றும் மகளிர் உரிமை',
  'Tamil Development': 'தமிழ் வளர்ச்சி',
  'Hindu Religious and Charitable Endowments': 'இந்து சமய அறநிலையங்கள்',
  'Transport': 'போக்குவரத்து',
  'Youth Welfare and Sports Development': 'இளைஞர் நலன் மற்றும் விளையாட்டு மேம்பாடு',
  'Pension and Other Retirement Benefits': 'ஓய்வூதியம் மற்றும் இதர ஓய்வுக்காலப் பலன்கள்',
  'Relief on Account of Natural Calamities': 'இயற்கைப் பேரிடர் நிவாரணம்',
  'Welfare of Differently Abled Persons': 'மாற்றுத்திறனாளிகள் நலன்',
  'Special Programme Implementation': 'சிறப்புத் திட்டச் செயலாக்கம்',
  'Forests': 'வனம்',
  'Natural Resources': 'இயற்கை வளங்கள்',
  'Debt Charges': 'கடன் மீதான வட்டிச் செலவுகள்',
  'Public Debt-repayment': 'பொதுக் கடன் திருப்பிச் செலுத்துதல்',
};

const SMALL = new Set(['and', 'of', 'on', 'for', 'the', 'to', 'in', 'or', 'by']);

/**
 * A demand's short name. The books print "SCHOOL EDUCATION DEPARTMENT" and
 * "POLICE (Home, Prohibition and Excise Department)": this gives "School
 * Education" and "Police", or the Tamil name in Tamil.
 */
export function demandName(title: string, lang?: string): string {
  const paren = title.indexOf(' (');
  const name = (paren > 0 ? title.slice(0, paren) : title)
    .toLowerCase()
    .split(/\s+/)
    .map((w, i) => (i > 0 && SMALL.has(w) ? w : w.replace(/[a-z]/, (c) => c.toUpperCase())))
    .join(' ')
    .replace(/^Department (?:for the|of) /, '');
  // "Public" alone would say nothing.
  const short = name === 'Public Department' ? name : name.replace(/ Department$/, '');
  return (lang === 'ta' && DEMAND_TA[short]) || short;
}

/** Title and description of a demand page; the server writes the same (seo_budget.go). */
export function demandMeta(i18n: MetaI18n, d: BudgetDemand): PageMeta {
  const at = { name: demandName(d.demandTitle, i18n.lang?.()), year: DEMAND_YEAR, amount: formatCrore(d.bookTotal) };
  return {
    title: i18n.tf('{name} budget {year}, Tamil Nadu', at),
    description: clip(i18n.tf('{name} in the Tamil Nadu budget {year}: {amount} in the revised budget. Revenue, capital, who spends it and the change since 2024-25.', at)),
    url: `/budget/demands/${d.demandNo}`,
    type: 'article',
  };
}
