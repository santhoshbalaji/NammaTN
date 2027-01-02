import type { I18nService } from '../../core/i18n/i18n.service';
import { injectBenefitsI18n } from '../benefits/benefits.i18n';
import { injectJobsI18n } from '../jobs/jobs.i18n';

const EXAMS_TA: Readonly<Record<string, string>> = {
  'Answer a few simple questions to see every government post you can aim for with your degree, and the big exams, whether open now or not.': 'சில எளிய கேள்விகளுக்குப் பதில் சொல்லுங்கள். உங்கள் படிப்புக்கு ஏற்ற அரசுப் பணிகள் அனைத்தையும் பெரிய தேர்வுகளையும், இப்போது திறந்திருந்தாலும் இல்லாவிட்டாலும், காணலாம்.',
  'Find the posts for you': 'உங்களுக்கான பணிகளைக் கண்டறியுங்கள்',
  'All posts': 'எல்லாப் பணிகளும்',
  'The posts could not be loaded. Please try again in a few minutes.': 'பணிகளை ஏற்ற முடியவில்லை. சில நிமிடங்களில் மீண்டும் முயலுங்கள்.',
  'Post, degree or office: MBBS, civil': 'பணி, படிப்பு அல்லது அலுவலகம்: MBBS, civil',
  'Search posts': 'பணிகளைத் தேடு',
  'Who recruits': 'யார் தேர்வு செய்கிறார்கள்',
  'State and Union': 'மாநிலம், ஒன்றியம்',
  'Tamil Nadu Government': 'தமிழ்நாடு அரசு',
  'Union Government': 'ஒன்றிய அரசு',
  'kinds of post': 'வகைப் பணிகள்',
  'Posts that name your degree or course, with something left for you to check in the notice: {n}. See “To check”.': 'உங்கள் பட்டம் அல்லது படிப்பைக் குறிப்பிடும், ஆனால் அறிவிப்பில் நீங்கள் சரிபார்க்க வேண்டியது உள்ள பணிகள்: {n}. “சரிபார்க்க” பிரிவைப் பாருங்கள்.',
  'No post matches. Try another word, or look under “To check”.': 'பொருத்தமான பணி இல்லை. வேறு சொல்லைத் தேடுங்கள், அல்லது “சரிபார்க்க” பிரிவில் பாருங்கள்.',
  'Open now': 'இப்போது திறந்துள்ளது',
  'Open to many': 'பலருக்கும் பொதுவானவை',
  'How people are chosen: {way}': 'தேர்வு முறை: {way}',
  'This rule is from {year} and may have changed.': 'இது {year}-ஆம் ஆண்டின் விதி; மாறியிருக்கலாம்.',
  'Official notice, {year}': 'அதிகாரப்பூர்வ அறிவிப்பு, {year}',
  'Posts for your own degree or course come first, then those open to many. Most are not open now: see what they ask for and follow the official site.': 'உங்கள் படிப்புக்கான பணிகள் முதலிலும், பலருக்கும் பொதுவானவை அடுத்தும் வரும். பெரும்பாலானவை இப்போது திறந்திருக்கவில்லை: தேவையான தகுதியைப் பார்த்து, அதிகாரப்பூர்வத் தளத்தைக் கவனித்து வாருங்கள்.',
  'These posts ask for your degree or course by name.': 'இந்தப் பணிகள் உங்கள் பட்டத்தையோ படிப்பையோ பெயர் குறிப்பிட்டுக் கேட்கின்றன.',
  'These posts take any degree, or ask for less than you have.': 'இந்தப் பணிகளுக்கு எந்தப் பட்டமும் போதும், அல்லது நீங்கள் படித்ததை விடக் குறைவான படிப்பே போதும்.',
  'You skipped a question, or the rule leaves something open. Read the official notice.': 'ஒரு கேள்வியைத் தவிர்த்துள்ளீர்கள், அல்லது விதியில் ஏதோ தெளிவாக இல்லை. அதிகாரப்பூர்வ அறிவிப்பைப் படியுங்கள்.',
  'The exams could not be loaded. Please try again in a few minutes.': 'தேர்வுகளை ஏற்ற முடியவில்லை. சில நிமிடங்களில் மீண்டும் முயலுங்கள்.',
  'You may write these': 'நீங்கள் எழுதக்கூடியவை',
  'Not for you, by your answers': 'உங்கள் பதில்களின்படி பொருந்தாதவை',
  'Your answers meet the rules we asked about. Read the other rules on each page.': 'நாங்கள் கேட்ட விதிகளுக்கு உங்கள் பதில்கள் பொருந்துகின்றன. மற்ற விதிகளை ஒவ்வொரு பக்கத்திலும் படியுங்கள்.',
  'You skipped a question, your age is near a limit or fits only some posts, or the last notice is old.': 'ஒரு கேள்வியைத் தவிர்த்துள்ளீர்கள், உங்கள் வயது வரம்புக்கு அருகில் உள்ளது அல்லது சில பதவிகளுக்கு மட்டும் பொருந்தும், அல்லது கடைசி அறிவிப்பு பழையது.',
  'The reason is on each. Age limits are higher for persons with a disability, ex-servicemen and destitute widows.': 'காரணம் ஒவ்வொன்றிலும் உள்ளது. மாற்றுத்திறனாளிகள், முன்னாள் ராணுவத்தினர், ஆதரவற்ற விதவைகளுக்கு வயது வரம்பு கூடுதல்.',
  'None of the exams listed here fits all your answers.': 'இங்குள்ள தேர்வுகளில் எதுவும் உங்கள் எல்லாப் பதில்களுக்கும் பொருந்தவில்லை.',
  'Exams and who can write them': 'தேர்வுகளும் யார் எழுதலாம் என்பதும்',
  'You can apply until {day}': '{day} வரை விண்ணப்பிக்கலாம்',
  'We list {n} big exams of the State, with the rules of the last official notice of each. NammaTN is not a government office and takes no applications.': 'மாநிலத்தின் {n} பெரிய தேர்வுகளை, ஒவ்வொன்றின் கடைசி அதிகாரப்பூர்வ அறிவிப்பின் விதிகளுடன் தருகிறோம். நம்ம TN அரசு அலுவலகம் அல்ல; விண்ணப்பம் பெறாது.',
  'Jobs open now': 'இப்போது திறந்திருக்கும் வேலைகள்',
  'Hear about new jobs': 'புதிய வேலைகளை அறியுங்கள்',
  'Follow your district to get an alert in the evening when its offices announce a new job.': 'உங்கள் மாவட்டத்தைப் பின்தொடருங்கள்; அதன் அலுவலகங்கள் புதிய வேலையை அறிவித்தால் மாலையில் அறிவிப்பு வரும்.',
  'Choose my district': 'என் மாவட்டத்தைத் தேர்ந்தெடு',
  // One exam
  'We have no exam at this address.': 'இந்த முகவரியில் தேர்வு எதுவும் இல்லை.',
  'See all exams': 'எல்லாத் தேர்வுகளையும் பார்',
  'Next dates': 'அடுத்த தேதிகள்',
  'No date is announced now. Look on the official website.': 'இப்போது தேதி எதுவும் அறிவிக்கப்படவில்லை. அதிகாரப்பூர்வ இணையதளத்தில் பாருங்கள்.',
  'By your answers, you may write this exam.': 'உங்கள் பதில்களின்படி, இந்தத் தேர்வை நீங்கள் எழுதலாம்.',
  'By your answers, this exam does not fit you.': 'உங்கள் பதில்களின்படி, இந்தத் தேர்வு உங்களுக்குப் பொருந்தாது.',
  'Can I write this?': 'இதை நான் எழுதலாமா?',
  'Ages count on 1 July of the year of the notice.': 'அறிவிப்பு வெளியான ஆண்டின் ஜூலை 1 அன்றுள்ள வயதே கணக்கிடப்படும்.',
  'These rules are from the notice of {day}. Read the newest notice before you apply.': 'இந்த விதிகள் {day} அன்று வெளியான அறிவிப்பில் உள்ளவை. விண்ணப்பிக்கும் முன் புதிய அறிவிப்பைப் படியுங்கள்.',
  'These rules are from the board’s own page. Read the newest notice before you apply.': 'இந்த விதிகள் வாரியத்தின் சொந்தப் பக்கத்தில் உள்ளவை. விண்ணப்பிக்கும் முன் புதிய அறிவிப்பைப் படியுங்கள்.',
  'The last date to apply has passed': 'விண்ணப்பிக்கும் கடைசி நாள் முடிந்துவிட்டது',
  'Exam on {day}; the last date to apply has passed': 'தேர்வு நாள்: {day}; விண்ணப்பிக்கும் கடைசி நாள் முடிந்துவிட்டது',
  'Other exams of this kind': 'இதே வகையில் பிற தேர்வுகள்',
};

export function injectExamsI18n(): I18nService {
  injectJobsI18n();
  const i18n = injectBenefitsI18n();
  i18n.extend(EXAMS_TA);
  return i18n;
}
