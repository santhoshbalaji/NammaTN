import { inject } from '@angular/core';
import { I18nService } from '../../core/i18n/i18n.service';

/**
 * Tamil strings used only by the Makkal Arangam pages, kept out of the main
 * `core/i18n/translations.ts` dictionary so it loads with these pages alone;
 * each component registers it via `injectPetitionsI18n()` (a field
 * initialiser, before its first render). English text is the key, as in `TA`;
 * the main `TA` wins on overlap. The page-title strings the server's head
 * fragment will mirror live in `translations.ts`.
 */
export const PETITIONS_TA: Readonly<Record<string, string>> = {
  // List
  'Start a public petition, sign others, and see replies recorded from departments.':
    'பொது மனுவைத் தொடங்குங்கள், பிற மனுக்களில் கையெழுத்திடுங்கள், துறைகளிடமிருந்து பதிவான பதில்களைப் பாருங்கள்.',
  'NammaTN is independent of the Government. A petition here is public, but it is not an official complaint, and a reply is not guaranteed.':
    'நம்ம TN அரசைச் சாராத சுயாதீனத் தளம். இங்குள்ள மனு அனைவரும் பார்க்கக்கூடியது; ஆனால் அது அதிகாரப்பூர்வப் புகார் அல்ல, பதில் கிடைக்கும் என்ற உறுதியும் இல்லை.',
  'Independent — not the Government’s Makkal Arangam portal.': 'சுயாதீனத் தளம் — அரசின் மக்கள் அரங்கம் இணையதளம் அல்ல.',
  'Open the Government’s Makkal Arangam portal': 'அரசின் மக்கள் அரங்கம் இணையதளத்தைத் திறக்கவும்',
  '(opens in a new tab)': '(புதிய தாவலில் திறக்கும்)',
  'Summary': 'சுருக்கம்',
  'Petitions': 'மனுக்கள்',
  'petitions': 'மனுக்கள்',
  'Signatures': 'கையெழுத்துகள்',
  'Community goal reached': 'சமூக இலக்கு எட்டப்பட்டது',
  'Replies recorded': 'பதிவான பதில்கள்',
  'Collecting signatures': 'கையெழுத்து திரட்டப்படுகிறது',
  'Reply recorded': 'பதில் பதிவாகியுள்ளது',
  'My petitions': 'என் மனுக்கள்',
  'Search petitions…': 'மனுக்களைத் தேடுங்கள்…',
  'All Tamil Nadu': 'தமிழ்நாடு முழுவதும்',
  'Statewide petitions': 'மாநிலம் முழுவதற்குமான மனுக்கள்',
  'Most signatures': 'அதிகக் கையெழுத்துகள்',
  'Close to a community goal': 'சமூக இலக்கை நெருங்குபவை',
  'No petitions yet — be the first.': 'இன்னும் மனுக்கள் இல்லை — முதல் மனுவைத் தொடங்குங்கள்.',
  'No petitions match these filters.': 'இந்த வடிப்பான்களுக்குப் பொருந்தும் மனுக்கள் இல்லை.',
  'Could not load petitions.': 'மனுக்களை ஏற்ற முடியவில்லை.',
  'Petitions per page': 'ஒரு பக்கத்துக்கு மனுக்கள்',
  // Status and signing
  'Not public': 'பொதுவில் இல்லை',
  'Merged': 'இணைக்கப்பட்டது',
  'Citizen': 'குடிமக்களில் ஒருவர்',
  'signature': 'கையெழுத்து',
  'signatures': 'கையெழுத்துகள்',
  'Next NammaTN community goal: {n}': 'அடுத்த நம்ம TN சமூக இலக்கு: {n}',
  'All community goals reached': 'அனைத்து சமூக இலக்குகளும் எட்டப்பட்டன',
  '{count} of {next} signatures to the next community goal': 'அடுத்த சமூக இலக்கான {next} கையெழுத்துகளில் {count}',
  'Sign': 'கையெழுத்திடு',
  'Signed': 'கையெழுத்திட்டீர்கள்',
  'Signing closed': 'கையெழுத்து பெறுவது முடிந்தது',
  'Withdraw your signature?': 'உங்கள் கையெழுத்தைத் திரும்பப் பெறவா?',
  'Withdraw': 'திரும்பப் பெறு',
  'This petition is closed for signatures.': 'இந்த மனுவில் இனி கையெழுத்திட முடியாது.',
  'Could not update your signature.': 'உங்கள் கையெழுத்தைப் புதுப்பிக்க முடியவில்லை.',
  'Your signature reached a community goal.': 'உங்கள் கையெழுத்துடன் ஒரு சமூக இலக்கு எட்டப்பட்டது.',
  // Per-account limits (429 petition_quota); {time} is a local time
  'You have started as many petitions as you can for now. You can post again after {time}. Your draft is kept.':
    'இப்போதைக்குத் தொடங்கக்கூடிய அளவு மனுக்களைத் தொடங்கிவிட்டீர்கள். {time}-க்குப் பிறகு மீண்டும் வெளியிடலாம். உங்கள் வரைவு சேமிக்கப்பட்டுள்ளது.',
  'You have signed many petitions in a short time. You can sign again after {time}.':
    'குறுகிய நேரத்தில் பல மனுக்களில் கையெழுத்திட்டுவிட்டீர்கள். {time}-க்குப் பிறகு மீண்டும் கையெழுத்திடலாம்.',
  // Petition page
  'Petition': 'மனு',
  'All petitions': 'அனைத்து மனுக்கள்',
  'Petition not found.': 'மனு கிடைக்கவில்லை.',
  'Could not load this petition.': 'இந்த மனுவை ஏற்ற முடியவில்லை.',
  'No further details were added.': 'கூடுதல் விவரம் எதுவும் சேர்க்கப்படவில்லை.',
  'Recorded by NammaTN': 'நம்ம TN பதிவு செய்தது',
  '{department} official': '{department} அலுவலர்',
  'Department official': 'துறை அலுவலர்',
  'How this works': 'இது எப்படி இயங்குகிறது',
  'Anyone who is signed in can sign, and can withdraw the signature later.':
    'உள்நுழைந்த எவரும் கையெழுத்திடலாம்; பின்னர் கையெழுத்தைத் திரும்பப் பெறவும் முடியும்.',
  'At each NammaTN community goal the signers are told. Nothing is sent to the Government.':
    'நம்ம TN-இன் ஒவ்வொரு சமூக இலக்கிலும் கையெழுத்திட்டவர்களுக்குத் தெரிவிக்கப்படும். அரசுக்கு எதுவும் அனுப்பப்படுவதில்லை.',
  'A department’s reply is recorded on this page.': 'துறையின் பதில் இந்தப் பக்கத்தில் பதிவு செய்யப்படும்.',
  // The Government order's numbers, shown as a reference only
  'Numbers in the Government order': 'அரசாணையில் உள்ள எண்ணிக்கைகள்',
  'Taken up for Government consideration': 'அரசின் பரிசீலனைக்கு எடுக்கப்படும்',
  'A one-day Assembly discussion': 'சட்டமன்றத்தில் ஒருநாள் விவாதம்',
  'Reached on NammaTN': 'நம்ம TN-இல் எட்டப்பட்டது',
  '{n} to go': 'இன்னும் {n}',
  'G.O.(Ms) No.31, 24.11.2026': 'அரசாணை (நிலை) எண் 31, 24.11.2026',
  '10,000 / 5,00,000 — the numbers in G.O.(Ms) No.31 (24.11.2026) for the Government’s own Makkal Arangam portal. Signing on NammaTN files nothing with the Government and guarantees no reply.':
    '10,000 / 5,00,000 — அரசின் சொந்த மக்கள் அரங்கம் இணையதளத்துக்காக அரசாணை (நிலை) எண் 31 (24.11.2026)-இல் உள்ள எண்ணிக்கைகள். நம்ம TN-இல் கையெழுத்திடுவதால் அரசிடம் எதுவும் பதிவு செய்யப்படுவதில்லை; பதில் கிடைக்கும் என்ற உறுதியும் இல்லை.',
  'This petition was combined with a matching one.': 'இந்த மனு இதையொத்த மற்றொரு மனுவுடன் இணைக்கப்பட்டது.',
  // Hidden petitions (author and admins)
  'Only its author and NammaTN staff can see this petition.': 'இந்த மனுவை மனுதாரரும் நம்ம TN பணியாளர்களும் மட்டுமே பார்க்க முடியும்.',
  'It did not say what should change, or where. You can start a new petition with more detail.':
    'என்ன மாற வேண்டும், எங்கே என்று இதில் குறிப்பிடப்படவில்லை. கூடுதல் விவரத்துடன் புதிய மனுவைத் தொடங்கலாம்.',
  'Start a new petition': 'புதிய மனுவைத் தொடங்கு',
  'It is about a problem at a place. Report it with a photo and location so neighbours can confirm it.':
    'இது ஓர் இடத்தில் உள்ள பிரச்சினை பற்றியது. அக்கம்பக்கத்தினர் உறுதிப்படுத்த, புகைப்படம் மற்றும் இருப்பிடத்துடன் அதைப் புகார் செய்யுங்கள்.',
  'Report a problem': 'சிக்கலைப் புகாரளி',
  'It is about a problem at a place, so NammaTN moved it to Report an issue, where the department that fixes it can see it.': 'இது ஓர் இடத்தில் உள்ள பிரச்சினை பற்றியது; எனவே அதைச் சரிசெய்யும் துறை பார்க்கும் வகையில் நம்ம TN இதை “புகார் செய்” பகுதிக்கு மாற்றியுள்ளது.',
  'Open the report': 'புகாரைத் திற',
  'It is about a personal application or benefit, which a public petition cannot decide. File it on the official CM Helpline, or call 1100.':
    'இது தனிப்பட்ட விண்ணப்பம் அல்லது பயன் பற்றியது; பொது மனுவால் அதைத் தீர்க்க முடியாது. அதிகாரப்பூர்வ முதல்வர் உதவி மையத்தில் பதிவு செய்யுங்கள், அல்லது 1100-ஐ அழையுங்கள்.',
  'CM Helpline guide': 'முதல்வர் உதவி மைய வழிகாட்டி',
  'It was taken down in moderation. If you think this is a mistake, tell us.':
    'மதிப்பாய்வில் இது நீக்கப்பட்டது. இது தவறு என்று நினைத்தால் எங்களிடம் தெரிவியுங்கள்.',
  // Held for review
  'Being checked before it goes public': 'பொதுவில் வெளியிடும் முன் சரிபார்க்கப்படுகிறது',
  'NammaTN checks some new petitions before they go public, for example a first post from a new account or one very close to an existing petition. Nobody edits your words. You will be told when it is public, or why not.':
    'சில புதிய மனுக்களை, எடுத்துக்காட்டாகப் புதிய கணக்கின் முதல் பதிவையோ ஏற்கெனவே உள்ள மனுவை மிகவும் ஒத்த மனுவையோ, பொதுவில் வெளியிடும் முன் நம்ம TN சரிபார்க்கிறது. உங்கள் சொற்களை யாரும் திருத்துவதில்லை. அது பொதுவில் வெளியானதும், அல்லது வெளியாகாவிட்டால் ஏன் என்றும், உங்களுக்குத் தெரிவிக்கப்படும்.',
  'Petition saved. NammaTN will check it before it goes public; you will be told.':
    'மனு சேமிக்கப்பட்டது. பொதுவில் வெளியிடும் முன் நம்ம TN அதைச் சரிபார்க்கும்; உங்களுக்குத் தெரிவிக்கப்படும்.',
  // Consultations
  'Weigh in on open consultations with support or oppose.': 'திறந்த ஆலோசனைகளில் ஆதரவு அல்லது எதிர்ப்புடன் உங்கள் கருத்தைத் தெரிவியுங்கள்.',
  'Consultations per page': 'ஒரு பக்கத்துக்கு ஆலோசனைகள்',
  'Could not record your response.': 'உங்கள் பதிலைப் பதிவு செய்ய முடியவில்லை.',
  // Start: the suggestions after the check
  'Say why it matters': 'ஏன் முக்கியம் என்று எழுதுங்கள்',
  'A reason helps people decide to sign: who it would help, and what happens now without it.':
    'காரணம் இருந்தால் மக்கள் கையெழுத்திட முடிவு செய்வது எளிது: இது யாருக்கு உதவும், இப்போது இது இல்லாமல் என்ன நடக்கிறது என்று எழுதுங்கள்.',
  'Add a reason': 'காரணத்தைச் சேர்க்கவும்',
  'Publish as it is': 'இப்படியே வெளியிடவும்',
  'Remove personal details': 'தனிப்பட்ட விவரங்களை நீக்குங்கள்',
  'Your petition is public. It seems to have a home address, a family member’s details or someone’s age. Remove them unless the petition needs them.':
    'உங்கள் மனு அனைவருக்கும் தெரியும். அதில் வீட்டு முகவரி, குடும்ப உறுப்பினரின் விவரம் அல்லது ஒருவரின் வயது இருப்பதாகத் தெரிகிறது. மனுவுக்குத் தேவையில்லை என்றால் அவற்றை நீக்குங்கள்.',
  'Edit the petition': 'மனுவைத் திருத்தவும்',
  'Nothing personal in it — continue': 'தனிப்பட்ட விவரம் இல்லை — தொடரவும்',
  // A petition across several districts
  '{count} districts': '{count} மாவட்டங்கள்',
  // The dashboard list: numbers, filters and the card's progress
  'Reached a community goal': 'சமூக இலக்கை எட்டியவை',
  'Answered': 'பதில் அல்லது முடிவு பதிவானவை',
  'Applied filters': 'பயன்படுத்திய வடிப்பான்கள்',
  'Remove filter: {name}': 'வடிப்பானை நீக்கு: {name}',
  'Place': 'இடம்',
  'Topic': 'தலைப்பு',
  'All topics': 'அனைத்துத் தலைப்புகளும்',
  'Stage': 'நிலை',
  'Any stage': 'எந்த நிலையும்',
  'Below the first community goal': 'முதல் சமூக இலக்குக்குக் கீழே',
  '10,000 or more (G.O. number)': '10,000 அல்லது அதற்கு மேல் (அரசாணை எண்ணிக்கை)',
  '5,00,000 or more (G.O. number)': '5,00,000 அல்லது அதற்கு மேல் (அரசாணை எண்ணிக்கை)',
  'Filters ({n} applied)': 'வடிகட்டிகள் ({n} பயன்பாட்டில்)',
  'Apply': 'பயன்படுத்து',
  '{count} of {target} · {remaining} to the community goal': '{target} கையெழுத்துகளில் {count} · சமூக இலக்குக்கு இன்னும் {remaining}',
  '{count} of {target} · {remaining} to the next community goal': '{target} கையெழுத்துகளில் {count} · அடுத்த சமூக இலக்குக்கு இன்னும் {remaining}',
  // The information page under a petition (petition-context.component.ts)
  'Who decides': 'யார் முடிவு செய்கிறார்கள்',
  'The offices that can act on what this petition asks, from official directories.':
    'இந்த மனு கேட்பதன் மீது நடவடிக்கை எடுக்கக்கூடிய அலுவலகங்கள், அதிகாரப்பூர்வ அடைவுகளிலிருந்து.',
  'Official information': 'அதிகாரப்பூர்வத் தகவல்',
  'Counts from official government records for the place of this petition.':
    'இந்த மனுவின் இடத்துக்கான அதிகாரப்பூர்வ அரசுப் பதிவுகளிலிருந்து எண்ணிக்கைகள்.',
  'Related petitions': 'தொடர்புடைய மனுக்கள்',
  'Petitions on the same topic or department, from the same place first.':
    'அதே தலைப்பு அல்லது துறை சார்ந்த மனுக்கள்; அதே இடத்தவை முதலில்.',
  'The newest public reports for this department in this place.':
    'இந்த இடத்தில் இந்தத் துறைக்கான அண்மைய பொதுப் புகார்கள்.',
  'No official record linked yet': 'அதிகாரப்பூர்வப் பதிவு எதுவும் இன்னும் இணைக்கப்படவில்லை',
  'No related petitions yet.': 'தொடர்புடைய மனுக்கள் இன்னும் இல்லை.',
  'No public reports here yet.': 'இங்கு பொதுப் புகார்கள் இன்னும் இல்லை.',
  'Could not load the official information.': 'அதிகாரப்பூர்வத் தகவலை ஏற்ற முடியவில்லை.',
  'MLAs': 'சட்டமன்ற உறுப்பினர்கள்',
  'MLAs of {district} district': '{district} மாவட்டச் சட்டமன்ற உறுப்பினர்கள்',
  'MLAs of all of Tamil Nadu': 'தமிழ்நாடு முழுவதுமான சட்டமன்ற உறுப்பினர்கள்',
  '{count} constituencies': '{count} தொகுதிகள்',
  'District Collector, {district}': 'மாவட்ட ஆட்சியர், {district}',
  'As of {date}': '{date} நிலவரப்படி',
  'Department directory': 'துறை அடைவு',
  'Council of Ministers': 'அமைச்சரவை',
  'District Collectors': 'மாவட்ட ஆட்சியர்கள்',
  'Legislative Assembly': 'சட்டப்பேரவை',
  'TNGIS, Government of Tamil Nadu': 'TNGIS, தமிழ்நாடு அரசு',
  'Full directory': 'முழு அடைவு',
  'Showing the first {n} records. The full directory has the rest.':
    'முதல் {n} பதிவுகள் மட்டும். மற்றவை முழு அடைவில் உள்ளன.',
  // Official links an admin approved (petition-links.ts)
  'Official links': 'அதிகாரப்பூர்வ இணைப்புகள்',
  'Records and pages a NammaTN admin checked and linked to this petition.':
    'நம்ம TN நிர்வாகி ஒருவர் சரிபார்த்து இந்த மனுவுடன் இணைத்த பதிவுகளும் பக்கங்களும்.',
  'Target: {target}': 'இலக்கு: {target}',
  'Page {page}': 'பக்கம் {page}',
  'Open the document': 'ஆவணத்தைத் திறக்கவும்',
  'Health facility': 'மருத்துவ நிலையம்',
  'Police station': 'காவல் நிலையம்',
  'Local body': 'உள்ளாட்சி அமைப்பு',
  'Government scheme': 'அரசுத் திட்டம்',
  'Government commitment': 'அரசின் வாக்குறுதி',
  'Policy Note table': 'கொள்கை விளக்கக் குறிப்பு அட்டவணை',
  'Official page': 'அதிகாரப்பூர்வப் பக்கம்',
  'Serves this area': 'இப்பகுதிக்குச் சேவை செய்கிறது',
  'Related programme': 'தொடர்புடைய திட்டம்',
  'Official statement': 'அதிகாரப்பூர்வ அறிக்கை',
  'Promised': 'வாக்களிக்கப்பட்டது',
  'In progress': 'நடைபெற்று வருகிறது',
  'Achieved': 'நிறைவேற்றப்பட்டது',
  'Stalled': 'தேக்கமடைந்துள்ளது',
  'Dropped': 'கைவிடப்பட்டது',
  'Ongoing': 'நடப்பில் உள்ளது',
  'Municipal corporation': 'மாநகராட்சி',
  'Municipality': 'நகராட்சி',
  'Town panchayat': 'பேரூராட்சி',
  'Panchayat union': 'ஊராட்சி ஒன்றியம்',
  'Village panchayat': 'கிராம ஊராட்சி',
  'Official source': 'அதிகாரப்பூர்வ ஆதாரம்',
};

/** `inject(I18nService)` that also registers the Makkal Arangam dictionary. */
export function injectPetitionsI18n(): I18nService {
  const i18n = inject(I18nService);
  i18n.extend(PETITIONS_TA);
  return i18n;
}
