import type { I18nService } from '../../core/i18n/i18n.service';
import { injectAreaI18n } from '../../shared/area/area.i18n';

/** Tamil strings of the government jobs page; loaded with it only. */
const JOBS_TA: Readonly<Record<string, string>> = {
  'Last dates and official notices from 38 districts, TNPSC and TRB, checked every day.': '38 மாவட்டங்கள், TNPSC, TRB வேலைகளின் கடைசி நாள், அதிகாரப்பூர்வ அறிவிப்பு. தினமும் சரிபார்க்கப்படுகிறது.',
  'Jobs from the district administration, and the exams open to everyone in Tamil Nadu.': 'மாவட்ட நிர்வாகத்தின் வேலைகளும், தமிழ்நாட்டில் அனைவரும் எழுதக்கூடிய தேர்வுகளும்.',
  'We have no district at this address.': 'இந்த முகவரியில் மாவட்டம் எதுவும் இல்லை.',
  'Which jobs suit me?': 'எனக்கு ஏற்ற வேலைகள் எவை?',
  'See all jobs': 'எல்லா வேலைகளையும் பார்',
  'Government jobs are never sold': 'அரசு வேலை விற்பனைக்கு அல்ல',
  'Do not pay anyone for a post. Apply only to the office named in the official notice. If someone asks for money, call the cybercrime helpline 1930.': 'வேலைக்காக யாருக்கும் பணம் கொடுக்காதீர்கள். அதிகாரப்பூர்வ அறிவிப்பில் உள்ள அலுவலகத்துக்கு மட்டும் விண்ணப்பியுங்கள். யாராவது பணம் கேட்டால், சைபர் குற்ற உதவி எண் 1930-ஐ அழையுங்கள்.',
  'Jobs at a glance': 'வேலைகள் ஒரு பார்வையில்',
  'You can apply now': 'இப்போது விண்ணப்பிக்கலாம்',
  'Last date within 7 days': '7 நாட்களுக்குள் கடைசி நாள்',
  'New in the last 3 days': 'கடந்த 3 நாட்களில் புதியவை',
  'Exams coming up': 'வரவிருக்கும் தேர்வுகள்',
  'Coming up': 'வரவிருப்பவை',
  'What to show': 'எதைக் காட்ட வேண்டும்',
  'All kinds': 'எல்லா வகைகளும்',
  'Kind of work': 'வேலை வகை',
  'Job or place: nurse, driver': 'வேலை அல்லது இடம்: செவிலியர், ஓட்டுநர்',
  'Search jobs': 'வேலைகளைத் தேடு',
  'Last date first': 'கடைசி நாள் வரிசையில்',
  'Newest first': 'புதியவை முதலில்',
  'jobs': 'வேலைகள்',
  'No job matches. Try another word or see all kinds.': 'பொருத்தமான வேலை இல்லை. வேறு சொல்லைத் தேடுங்கள் அல்லது எல்லா வகைகளையும் பாருங்கள்.',
  'The jobs could not be loaded. Please try again in a few minutes.': 'வேலைகளை ஏற்ற முடியவில்லை. சில நிமிடங்களில் மீண்டும் முயலுங்கள்.',
  'The district administration lists no open job now. The exams below are open to everyone in Tamil Nadu.': 'மாவட்ட நிர்வாகத்தில் இப்போது விண்ணப்பிக்கக்கூடிய வேலை எதுவும் பட்டியலில் இல்லை. கீழே உள்ள தேர்வுகளை அனைவரும் எழுதலாம்.',
  '{names} and {n} more': '{names}, மேலும் {n}',
  'See the notice': 'அறிவிப்பைப் பார்க்கவும்',
  'Last day today': 'இன்றே கடைசி நாள்',
  'Ends tomorrow': 'நாளை கடைசி நாள்',
  '{n} days left': 'இன்னும் {n} நாட்கள்',
  'All of Tamil Nadu': 'தமிழ்நாடு முழுவதும்',
  'Notice planned for {day}': 'அறிவிப்பு எதிர்பார்க்கப்படும் நாள்: {day}',
  'Exam on {day}': 'தேர்வு நாள்: {day}',
  'Exam planned for {day}': 'தேர்வு எதிர்பார்க்கப்படும் நாள்: {day}',
  'Last date: {day}': 'கடைசி நாள்: {day}',
  'Contract or temporary': 'ஒப்பந்தம் / தற்காலிகம்',
  'Applications closed': 'விண்ணப்பம் முடிந்தது',
  'Official notice': 'அதிகாரப்பூர்வ அறிவிப்பு',
  'Application form': 'விண்ணப்பப் படிவம்',
  'Yearly planner': 'ஆண்டுத் திட்டம்',
  'Dates in the yearly planner can change. Check the official notice when it comes.': 'ஆண்டுத் திட்டத்தில் உள்ள நாட்கள் மாறலாம். அறிவிப்பு வெளியானதும் சரிபாருங்கள்.',
  'Other official job sites': 'பிற அதிகாரப்பூர்வ வேலைவாய்ப்புத் தளங்கள்',
  'We cannot list these jobs yet. Look on the official sites.': 'இந்த வேலைகளை இங்கே இன்னும் பட்டியலிட முடியவில்லை. அதிகாரப்பூர்வ தளங்களில் பாருங்கள்.',
  'We could not read these official pages for a day or more, so something new may be missing: {names}': 'இந்த அதிகாரப்பூர்வ பக்கங்களை ஒரு நாளுக்கும் மேலாகப் படிக்க முடியவில்லை; புதிய வேலை விடுபட்டிருக்கலாம்: {names}',
  'Checked': 'சரிபார்த்தது',
  'We list the dates and links from the official pages. NammaTN is not a government office and takes no applications. The official notice decides the age, qualification, reservation and last date.': 'அதிகாரப்பூர்வ பக்கங்களில் உள்ள நாட்களையும் இணைப்புகளையும் மட்டும் தருகிறோம். நம்ம TN அரசு அலுவலகம் அல்ல; விண்ணப்பம் பெறாது. வயது, கல்வித் தகுதி, இட ஒதுக்கீடு, கடைசி நாள் ஆகியவற்றுக்கு அதிகாரப்பூர்வ அறிவிப்பே இறுதியானது.',
};

export function injectJobsI18n(): I18nService {
  const i18n = injectAreaI18n();
  i18n.extend(JOBS_TA);
  return i18n;
}
