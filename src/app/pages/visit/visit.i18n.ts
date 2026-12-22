import type { I18nService } from '../../core/i18n/i18n.service';
import { injectDetailI18n } from '../../ui/detail/detail.i18n';

/** Tamil strings of the visit hub, the trip pages and the visit panels of a place page; loaded with those pages only. */
const VISIT_TA: Readonly<Record<string, string>> = {
  // Hub
  'Temple timings, pilgrim circuits, day trips and festival dates, with how to reach each place and what visitors say about it.': 'கோயில் நேரம், புனிதப் பயணங்கள், ஒருநாள் சுற்றுலா, விழா நாட்கள் — ஒவ்வோர் இடத்துக்கும் செல்லும் வழியும் பார்வையாளர் கருத்தும்.',
  'All places on the map': 'வரைபடத்தில் எல்லா இடங்களும்',
  'NammaTN is independent and sells nothing. Opening hours come from official pages, with the date we checked them.': 'நம்ம TN சுயாதீனமானது; எதையும் விற்பதில்லை. திறக்கும் நேரங்கள் அதிகாரப்பூர்வப் பக்கங்களிலிருந்து, நாங்கள் சரிபார்த்த தேதியுடன் தரப்படுகின்றன.',
  'Coming festival days': 'வரவிருக்கும் விழா நாட்கள்',
  'Holidays are from the government list for 2027. Star days we worked out ourselves say so.': 'விடுமுறைகள் 2027 அரசுப் பட்டியலிலிருந்து. நட்சத்திர நாட்களை நாங்களே கணக்கிட்டிருந்தால் அங்கே குறிப்பிட்டுள்ளோம்.',
  'Show all dates': 'எல்லா நாட்களையும் காட்டு',
  'Girivalam at Tiruvannamalai': 'திருவண்ணாமலை கிரிவலம்',
  'Full moon times, in Indian time': 'பௌர்ணமி நேரம் (இந்திய நேரம்)',
  'Route and advice': 'பாதையும் குறிப்புகளும்',
  'Pilgrim circuits': 'புனிதப் பயணங்கள்',
  'One and two day trips': 'ஒன்று, இரண்டு நாள் சுற்றுலா',
  '{n} stops': '{n} இடங்கள்',
  'Find a place': 'ஓர் இடத்தைத் தேடுங்கள்',
  'See the trip': 'பயணத்தைக் காண்க',
  'See the place': 'இடத்தைக் காண்க',
  'This guide could not be loaded. Please try again.': 'இந்த வழிகாட்டியை ஏற்ற முடியவில்லை. மீண்டும் முயலவும்.',
  // Trip
  'Trip': 'பயணம்',
  'This trip could not be found.': 'இந்தப் பயணம் கிடைக்கவில்லை.',
  'See all trips': 'எல்லாப் பயணங்களையும் காண்க',
  'Stops in order': 'வரிசைப்படி இடங்கள்',
  'Where to start': 'தொடங்கும் இடம்',
  '{km} km from the last stop': 'முந்தைய இடத்திலிருந்து {km} கி.மீ.',
  'Distances are straight lines on the map. The road is longer.': 'தூரம் வரைபடத்தில் நேர்க்கோட்டு அளவு. சாலை வழி இதைவிட அதிகம்.',
  'Before you go': 'செல்லும் முன்',
  'Coming full moons': 'வரவிருக்கும் பௌர்ணமி நாட்கள்',
  'Opening hours not confirmed': 'திறக்கும் நேரம் உறுதி செய்யப்படவில்லை',
  'Station': 'இரயில் நிலையம்',
  // Place page
  'We have not found the opening hours on an official page. Ask the place before you travel.': 'அதிகாரப்பூர்வப் பக்கம் எதிலும் திறக்கும் நேரம் கிடைக்கவில்லை. புறப்படும் முன் அங்கே கேட்டு உறுதி செய்யவும்.',
  'Airport': 'விமான நிலையம்',
  'Government hospital': 'அரசு மருத்துவமனை',
  'Good to know': 'தெரிந்துகொள்ள',
  '{km} km': '{km} கி.மீ.',
  'Get directions': 'வழி காட்டு',
  'Site reference checked. Historical text remains curated; current access and closures require confirmation with the site.': 'இடத்தின் ஆதாரம் சரிபார்க்கப்பட்டது. வரலாற்றுக் குறிப்பு தொகுக்கப்பட்டது; தற்போதைய அனுமதி, மூடல் விவரங்களை அங்கேயே உறுதி செய்யவும்.',
  'Send on WhatsApp': 'வாட்ஸ்அப்பில் அனுப்பு',
  'Straight-line distances. Station and airport positions: © OpenStreetMap contributors.': 'நேர்க்கோட்டுத் தூரம். இரயில், விமான நிலைய இருப்பிடம்: © OpenStreetMap பங்களிப்பாளர்கள்.',
  'Official page': 'அதிகாரப்பூர்வப் பக்கம்',
  // Condition
  'How is it there now?': 'அங்கே இப்போது எப்படி உள்ளது?',
  'Been here lately? One tap helps the next visitor. No login needed.': 'சமீபத்தில் சென்றீர்களா? ஒரு தொடுதல் அடுத்து வருபவருக்கு உதவும். உள்நுழையத் தேவையில்லை.',
  'Toilets': 'கழிப்பறைகள்',
  'Drinking water': 'குடிநீர்',
  'Cleanliness': 'தூய்மை',
  'Access for elders and wheelchairs': 'முதியோர், சக்கர நாற்காலி வசதி',
  'Lights at night': 'இரவு விளக்குகள்',
  'No answers in the last {days} days': 'கடந்த {days} நாட்களில் பதில் இல்லை',
  '{good} good, {poor} poor in the last {days} days': 'கடந்த {days} நாட்களில்: நன்று {good}, மோசம் {poor}',
  'Poor': 'மோசம்',
  'Thank you. Your answer is counted.': 'நன்றி. உங்கள் பதில் சேர்க்கப்பட்டது.',
  'You have already answered this today.': 'இதற்கு இன்று ஏற்கெனவே பதிலளித்துவிட்டீர்கள்.',
  'Your answer was not saved. Please try again.': 'உங்கள் பதில் சேமிக்கப்படவில்லை. மீண்டும் முயலவும்.',
  'Report it with a photo': 'படத்துடன் புகாரளிக்கவும்',
  'Citizen reports within 1 km: {open} open, {fixed} confirmed fixed.': '1 கி.மீ. சுற்றளவில் குடிமக்கள் புகார்கள்: நிலுவையில் {open}, சரிசெய்யப்பட்டது உறுதி {fixed}.',
};

/** `inject(I18nService)` with the visit, detail and dashboard dictionaries registered. */
export function injectVisitI18n(): I18nService {
  const i18n = injectDetailI18n();
  i18n.extend(VISIT_TA);
  return i18n;
}
