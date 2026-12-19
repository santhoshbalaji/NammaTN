import { inject } from '@angular/core';
import { I18nService } from '../../core/i18n/i18n.service';
import { DASHBOARD_TA } from '../dashboard/dashboard.i18n';

/**
 * Tamil strings added by round 5 (staff portals, admin console and the
 * signed-in citizen pages on the shared page patterns). Kept out of the main
 * `core/i18n/translations.ts` dictionary so the initial bundle does not grow;
 * every portal shell and staff page registers it via `injectStaffI18n()` (a
 * field initialiser, before its first render). It also registers the
 * dashboard dictionary (`ui-source-note`, `ui-chart-legend`). English text is
 * the key, as in `TA`; the main `TA` wins on overlap.
 */
export const STAFF_TA: Readonly<Record<string, string>> = {
  'issues': 'புகார்கள்',
  'Choose a district to open its queue.': 'அதன் புகார் வரிசையைத் திறக்க ஒரு மாவட்டத்தைத் தேர்ந்தெடுக்கவும்.',
  'Choose one to open its queue': 'அதன் புகார் வரிசையைத் திறக்க ஒன்றைத் தேர்ந்தெடுக்கவும்',
  'Districts by open issues': 'திறந்த புகார்களின் அடிப்படையில் மாவட்டங்கள்',
  'Conversation': 'உரையாடல்',
  'Post official response': 'அதிகாரப்பூர்வ பதிலை இடு',
  'Current officers': 'தற்போதைய அதிகாரிகள்',
  'How quickly issues in your scope are acknowledged and resolved, and where the backlog is.':
    'உங்கள் வரம்பில் உள்ள புகார்கள் எவ்வளவு விரைவாக ஏற்கப்பட்டுத் தீர்க்கப்படுகின்றன, நிலுவை எங்கே உள்ளது.',
  'Open the issue queue': 'புகார் வரிசையைத் திற',
  'Manage': 'நிர்வகி',
  'No issues are currently routed to your office.': 'தற்போது உங்கள் அலுவலகத்துக்கு எந்தப் புகாரும் அனுப்பப்படவில்லை.',
  'Breached · {n}d over': 'மீறப்பட்டது · {n} நாள் கடந்தது',
  'Due in {n}d': '{n} நாளில் கெடு',
  'On time ({n}d)': 'நேரத்தில் ({n} நாள்)',
  'No deadline': 'கெடு இல்லை',
  'staff work queue': 'பணியாளர் பணி வரிசை',
  'Staff portals and the admin console use the same patterns as the public pages. The portal shell keeps its role and scope chips and owns the one h1; its header actions are always context control, language, theme, notifications, Citizen view, then the account. Section navigation is link tabs without icons. A view has a level-2 header; dashboards use the dashboard page, lists the directory page, records the detail page, and work queues and maps the /issues board contained in the portal column (map rail on the right, a ranked panel under it).':
    'பணியாளர் போர்டல்களும் நிர்வாகக் கட்டுப்பாட்டகமும் பொதுப் பக்கங்களின் அதே வடிவங்களைப் பயன்படுத்துகின்றன. போர்டல் கட்டமைப்பு அதன் பங்கு மற்றும் வரம்புச் சில்லுகளை வைத்திருக்கிறது, ஒரே h1 அதனுடையது; அதன் தலைப்புச் செயல்கள் எப்போதும் இந்த வரிசையில்: சூழல் கட்டுப்பாடு, மொழி, தோற்றம், அறிவிப்புகள், குடிமக்கள் பார்வை, பின்னர் கணக்கு. பிரிவு வழிசெலுத்தல் சின்னங்கள் இல்லாத இணைப்புத் தாவல்கள். ஒவ்வொரு பார்வைக்கும் நிலை-2 தலைப்பு; டாஷ்போர்டுகள் டாஷ்போர்டு பக்கத்தையும், பட்டியல்கள் அடைவுப் பக்கத்தையும், பதிவுகள் விவரப் பக்கத்தையும், பணி வரிசைகளும் வரைபடங்களும் போர்டல் நெடுவரிசைக்குள் /issues பலகையையும் (வலதில் வரைபடம், அதன் கீழ் தரவரிசைப் பலகம்) பயன்படுத்துகின்றன.',
  // Energy portal — Data sources (E4).
  "Data sources": "தரவு மூலங்கள்",
  "Whether each official source behind the public Power and energy page is up to date. Automatic sources are checked every 6 hours; the others are added by hand after each new edition is checked.": "பொது மின்சாரம் மற்றும் ஆற்றல் பக்கத்தின் பின்னுள்ள ஒவ்வொரு அதிகாரப்பூர்வ மூலமும் புதுப்பித்த நிலையில் உள்ளதா என்பது. தானியங்கி மூலங்கள் 6 மணி நேரத்துக்கு ஒருமுறை சரிபார்க்கப்படுகின்றன; மற்றவை ஒவ்வொரு புதிய பதிப்பும் சரிபார்க்கப்பட்ட பின் கைமுறையாகச் சேர்க்கப்படுகின்றன.",
  "Could not load the data sources.": "தரவு மூலங்களை ஏற்ற முடியவில்லை.",
  "Up to date": "புதுப்பித்த நிலையில்",
  "Need attention": "கவனம் தேவை",
  "New edition to check": "சரிபார்க்க புதிய பதிப்பு",
  "The public page keeps showing the last good figures, with their date, until a refresh succeeds.": "புதுப்பிப்பு வெற்றிபெறும் வரை, பொதுப் பக்கம் கடைசியாகச் சரியாக இருந்த எண்ணிக்கைகளை அவற்றின் தேதியுடன் காட்டிக்கொண்டே இருக்கும்.",
  "Updated automatically": "தானாகப் புதுப்பிக்கப்படுபவை",
  "Downloaded from the publisher and checked before anything is stored.": "வெளியீட்டாளரிடமிருந்து பதிவிறக்கப்பட்டு, சேமிப்பதற்கு முன் சரிபார்க்கப்படுகின்றன.",
  "Figures up to": "எண்ணிக்கைகள் இந்தத் தேதி வரை",
  "Expected by now": "இதுவரை எதிர்பார்க்கப்படுவது",
  "Last checked": "கடைசியாகச் சரிபார்த்தது",
  "Not checked yet": "இன்னும் சரிபார்க்கப்படவில்லை",
  "Last successful refresh": "கடைசி வெற்றிகரமான புதுப்பிப்பு",
  "Next automatic check": "அடுத்த தானியங்கிச் சரிபார்ப்பு",
  "What went wrong": "என்ன தவறு நடந்தது",
  "Technical detail": "தொழில்நுட்ப விவரம்",
  "The refresh ran without errors but the newest figures are not stored yet. The publisher may be late; try Refresh now later.": "புதுப்பிப்பு பிழையின்றி இயங்கியது, ஆனால் புதிய எண்ணிக்கைகள் இன்னும் சேமிக்கப்படவில்லை. வெளியீட்டாளர் தாமதமாக இருக்கலாம்; பின்னர் ‘இப்போது புதுப்பி’ என்பதை முயலவும்.",
  "{n} figures stored": "{n} எண்ணிக்கைகள் சேமிக்கப்பட்டுள்ளன",
  "Publisher's page": "வெளியீட்டாளரின் பக்கம்",
  "Refreshing…": "புதுப்பிக்கிறது…",
  "Refresh now": "இப்போது புதுப்பி",
  "Reviewed by hand": "கைமுறையாகச் சரிபார்க்கப்படுபவை",
  "Published as reports or answers in Parliament. Each new edition is checked against the document before it is added.": "அறிக்கைகளாகவோ நாடாளுமன்றப் பதில்களாகவோ வெளியிடப்படுபவை. ஒவ்வொரு புதிய பதிப்பும் சேர்க்கப்படுவதற்கு முன் ஆவணத்துடன் ஒப்பிட்டுச் சரிபார்க்கப்படுகிறது.",
  "Figures for": "எண்ணிக்கைகள் இந்தக் காலத்துக்கு",
  "Look for the next edition from": "அடுத்த பதிப்பை இந்தத் தேதி முதல் பார்க்கவும்",
  "Figures last changed": "எண்ணிக்கைகள் கடைசியாக மாறியது",
  "A newer edition may be out. Check the source; if it is, send the document to the site admin so the new figures can be checked and added.": "புதிய பதிப்பு வெளிவந்திருக்கலாம். மூலத்தைப் பார்க்கவும்; வெளிவந்திருந்தால், புதிய எண்ணிக்கைகளைச் சரிபார்த்துச் சேர்க்க ஆவணத்தைத் தள நிர்வாகிக்கு அனுப்பவும்.",
  "Source document": "மூல ஆவணம்",
  "Status as of {when}": "{when} நிலவரப்படி",
  "Behind": "பின்தங்கியுள்ளது",
  "Last refresh failed": "கடைசி புதுப்பிப்பு தோல்வியடைந்தது",
  "No figures yet": "இன்னும் எண்ணிக்கைகள் இல்லை",
  "The publisher's website did not answer in time. This is usually temporary.": "வெளியீட்டாளரின் இணையதளம் நேரத்துக்குள் பதிலளிக்கவில்லை. இது பொதுவாகத் தற்காலிகமானது.",
  "We could not connect to the publisher's website. It may be down.": "வெளியீட்டாளரின் இணையதளத்துடன் இணைக்க முடியவில்லை. அது செயலிழந்திருக்கலாம்.",
  "The report for the newest period is not on the website yet, or its address changed.": "சமீபத்திய காலத்துக்கான அறிக்கை இன்னும் இணையதளத்தில் இல்லை, அல்லது அதன் முகவரி மாறியுள்ளது.",
  "The website sent back a web page instead of the report. The site may be down or the report moved.": "இணையதளம் அறிக்கைக்குப் பதிலாக ஒரு வலைப்பக்கத்தை அனுப்பியது. தளம் செயலிழந்திருக்கலாம் அல்லது அறிக்கை இடம் மாறியிருக்கலாம்.",
  "The report was downloaded but its layout has changed, so the figures could not be read. A developer needs to look at it.": "அறிக்கை பதிவிறக்கப்பட்டது, ஆனால் அதன் அமைப்பு மாறியுள்ளதால் எண்ணிக்கைகளைப் படிக்க முடியவில்லை. ஒரு டெவலப்பர் இதைப் பார்க்க வேண்டும்.",
  "The publisher's website reported an error on its side.": "வெளியீட்டாளரின் இணையதளம் தன் பக்கத்தில் ஒரு பிழையைத் தெரிவித்தது.",
  "The refresh failed for an unexpected reason.": "எதிர்பாராத காரணத்தால் புதுப்பிப்பு தோல்வியடைந்தது.",
  "Refreshed. The figures are up to date with the publisher.": "புதுப்பிக்கப்பட்டது. எண்ணிக்கைகள் வெளியீட்டாளருடன் ஒத்திசைந்துள்ளன.",
  "The refresh failed. See what went wrong on the card.": "புதுப்பிப்பு தோல்வியடைந்தது. என்ன தவறு நடந்தது என்பதை அட்டையில் பார்க்கவும்.",
  "This source was checked less than two minutes ago. Try again shortly.": "இந்த மூலம் இரண்டு நிமிடங்களுக்குள் சரிபார்க்கப்பட்டது. சிறிது நேரத்தில் மீண்டும் முயலவும்.",
  "A refresh is already running. Try again in a minute.": "ஒரு புதுப்பிப்பு ஏற்கெனவே இயங்குகிறது. ஒரு நிமிடத்தில் மீண்டும் முயலவும்.",
  "Only the ministry tier can refresh sources.": "அமைச்சக நிலையினர் மட்டுமே மூலங்களைப் புதுப்பிக்க முடியும்.",
  "Could not refresh this source.": "இந்த மூலத்தைப் புதுப்பிக்க முடியவில்லை.",
  "Data sources need attention": "தரவு மூலங்களுக்குக் கவனம் தேவை",
  "{n} of the official sources behind the public Power and energy page did not refresh or are behind.": "பொது மின்சாரம் மற்றும் ஆற்றல் பக்கத்தின் பின்னுள்ள அதிகாரப்பூர்வ மூலங்களில் {n} புதுப்பிக்கப்படவில்லை அல்லது பின்தங்கியுள்ளன.",
  "Open Data sources": "தரவு மூலங்களைத் திற",
  "Every day": "தினமும்",
  "Every month": "மாதந்தோறும்",
  "Every year": "ஆண்டுதோறும்",
  "When published": "வெளியிடப்படும்போது",
};

/** `inject(I18nService)` that also registers the staff + dashboard dictionaries. */
export function injectStaffI18n(): I18nService {
  const i18n = inject(I18nService);
  i18n.extend(DASHBOARD_TA);
  i18n.extend(STAFF_TA);
  return i18n;
}
