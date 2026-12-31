import { inject } from '@angular/core';
import { I18nService } from '../../core/i18n/i18n.service';

/**
 * Tamil strings used only by the form-page and prose-page patterns
 * (`ui-form-page`, `ui-prose-page`, `ui-toc`) and the pages built on them
 * (/report, /feedback, /about, the legal pages). Kept out of
 * the main `core/i18n/translations.ts` dictionary so the initial bundle does
 * not grow; each page registers it via `injectLayoutI18n()` (a field
 * initialiser, before its first render). English text is the key, as in
 * `TA`; the main `TA` wins on overlap.
 */
export const LAYOUT_TA: Readonly<Record<string, string>> = {
  'On this page': 'இந்தப் பக்கத்தில்',
  'Legal documents': 'சட்ட ஆவணங்கள்',
  // /report rail
  'Where your report goes': 'உங்கள் புகார் எங்கே செல்கிறது',
  'How community verification works': 'சமூகச் சரிபார்ப்பு எவ்வாறு செயல்படுகிறது',
  'Neighbours who see the same problem confirm it. Once it is fixed, you mark it fixed and neighbours confirm the fix.':
    'அதே பிரச்சினையைக் காணும் அக்கம்பக்கத்தினர் அதை உறுதிப்படுத்துவர். சரிசெய்யப்பட்டதும், நீங்கள் அதைச் சரிசெய்யப்பட்டதாகக் குறிப்பிடுவீர்கள்; அக்கம்பக்கத்தினர் அந்தச் சரிசெய்தலை உறுதிப்படுத்துவர்.',
  'Pick a category to see how this report will be classified.': 'இந்தப் புகார் எவ்வாறு வகைப்படுத்தப்படும் என்பதைக் காண ஒரு வகையைத் தேர்ந்தெடுக்கவும்.',
  // About rail
  'At a glance': 'சுருக்கமாக',
  // Design-system demo
  'Form page': 'படிவப் பக்கம்',
  'Prose page': 'உரைப் பக்கம்',
  'One office or person with everything known about them on one row: a mark (photo or icon), what they are, the name, sub lines and links. Used for “Relevant public authority” on a report page.':
    'ஒரு அலுவலகம் அல்லது ஒருவர் பற்றிய அனைத்தும் ஒரே வரிசையில்: படம் அல்லது சின்னம், பொறுப்பு, பெயர், விவரங்கள், இணைப்புகள். புகார் பக்கத்தின் “தொடர்புடைய பொது அதிகார அமைப்பு” பகுதியில் பயன்படுகிறது.',
  'A full-width form page (/report, /feedback): the header, the form in the main column with fields at a comfortable width, and a right rail of context panels that drops below the form under 1024px.':
    'முழு அகலப் படிவப் பக்கம் (/report, /feedback): தலைப்பு, வசதியான அகலத்தில் புலங்களுடன் முதன்மைப் பத்தியில் படிவம், 1024px-க்குக் கீழ் படிவத்தின் கீழே இறங்கும் சூழல் பகுதிகளின் வலது பக்கப் பட்டை.',
  'A long-read page (/about, the legal pages): the header aligned left, a readable prose column of about 72 characters aligned left, and a right rail with a sticky “On this page” list; on phones the list becomes a collapsible block at the top.':
    'நீண்ட வாசிப்புப் பக்கம் (/about, சட்டப் பக்கங்கள்): இடப்புறம் சீரமைந்த தலைப்பு, இடப்புறம் சீரமைந்த சுமார் 72 எழுத்து அகல வாசிப்புப் பத்தி, ஒட்டும் “இந்தப் பக்கத்தில்” பட்டியலுடன் வலது பக்கப் பட்டை; கைபேசிகளில் அந்தப் பட்டியல் மேலே மடிக்கக்கூடிய பகுதியாக மாறும்.',
  'The form': 'படிவம்',
  'Context panel': 'சூழல் பகுதி',
  'Section one': 'பகுதி ஒன்று',
  'Section two': 'பகுதி இரண்டு',
};

/** `inject(I18nService)` that also registers the form/prose-page dictionary. */
export function injectLayoutI18n(): I18nService {
  const i18n = inject(I18nService);
  i18n.extend(LAYOUT_TA);
  return i18n;
}
