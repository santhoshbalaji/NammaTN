import { inject } from '@angular/core';
import { I18nService } from '../../core/i18n/i18n.service';

/**
 * Tamil strings used only by the directory pattern (`ui-directory-page`,
 * `ui-result-count`) and the directory pages built on it (/hospitals,
 * /police/stations, /government/police, /assemblies, /government/ministers,
 * /government/departments, /government/officers, /tamil-nadu/districts,
 * /design-system). Kept out of the main `core/i18n/translations.ts`
 * dictionary so the initial bundle does not grow; each page registers it via
 * `injectDirectoryI18n()` (a field initialiser, before its first render).
 * English text is the key, as in `TA`; the main `TA` wins on overlap.
 */
export const DIRECTORY_TA: Readonly<Record<string, string>> = {
  '{range} of {total} {noun}': 'மொத்தம் {total} {noun} · {range}',
  'specialties': 'சிறப்புப் பிரிவுகள்',
  'Stations': 'நிலையங்கள்',
  'away': 'தொலைவில்',
  'IPS officers': 'IPS அதிகாரிகள்',
  'Office type': 'அலுவலக வகை',
  'All zones': 'அனைத்து மண்டலங்களும்',
  'offices': 'அலுவலகங்கள்',
  'Offices per page': 'ஒரு பக்கத்துக்கான அலுவலகங்கள்',
  'Police wing': 'காவல் பிரிவு',
  'Sort constituencies': 'தொகுதிகளை வரிசைப்படுத்து',
  'Sort districts': 'மாவட்டங்களை வரிசைப்படுத்து',
  'Name (A–Z)': 'பெயர் (அ–ஃ)',
  'AC number': 'தொகுதி எண்',
  'ministers': 'அமைச்சர்கள்',
  'Ministers per page': 'ஒரு பக்கத்துக்கான அமைச்சர்கள்',
  'Districts per page': 'ஒரு பக்கத்துக்கான மாவட்டங்கள்',
  'Every department with its Minister and senior officers. Open a department for its full structure, commitments and reported issues.':
    'ஒவ்வொரு துறையும் அதன் அமைச்சர் மற்றும் மூத்த அதிகாரிகளுடன். முழு அமைப்பு, வாக்குறுதிகள் மற்றும் புகாரளிக்கப்பட்ட பிரச்சனைகளைக் காண ஒரு துறையைத் திறக்கவும்.',
  'people': 'மக்கள்',
  'literacy': 'எழுத்தறிவு',
  'Example': 'எடுத்துக்காட்டு',
  'The /issues list column for directory pages: header, notice, KPI strip (no icons; colour only for a status), chips, toolbar (search left, selects right, Near me or sort last), count, card grid, pager. Inside a hub the header is level 2 with no eyebrow. Places use the 3-column grid, people and records the 2-column grid.':
    'அடைவுப் பக்கங்களுக்கான /issues பட்டியல் நெடுவரிசை: தலைப்பு, அறிவிப்பு, KPI வரிசை (சின்னங்கள் இல்லை; நிலைக்கு மட்டுமே வண்ணம்), வடிகட்டிகள், கருவிப்பட்டை (இடதில் தேடல், வலதில் தேர்வுகள், கடைசியில் அருகில் / வரிசை), எண்ணிக்கை, அட்டைக் கட்டம், பக்கமாற்றி. மையப் பக்கத்துக்குள் தலைப்பு நிலை 2, மேல்தலைப்பு இல்லை. இடங்களுக்கு 3 நெடுவரிசைக் கட்டம், நபர்கள் மற்றும் பதிவுகளுக்கு 2 நெடுவரிசைக் கட்டம்.',
};

/** `inject(I18nService)` that also registers the directory dictionary. */
export function injectDirectoryI18n(): I18nService {
  const i18n = inject(I18nService);
  i18n.extend(DIRECTORY_TA);
  return i18n;
}
