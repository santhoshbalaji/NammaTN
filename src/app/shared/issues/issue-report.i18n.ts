import { inject } from '@angular/core';
import { I18nService } from '../../core/i18n/i18n.service';

/** Tamil used only by the report page, kept out of the initial bundle's dictionary. */
export const ISSUE_REPORT_TA: Readonly<Record<string, string>> = {
  'How this works': 'இது எப்படிச் செயல்படுகிறது',
  'Citizens update this status, not a department.': 'இந்த நிலையைக் குடிமக்களே புதுப்பிக்கிறார்கள், எந்தத் துறையும் அல்ல.',
  'Department and district': 'துறையும் மாவட்டமும்',
  'District office': 'மாவட்ட அலுவலகம்',
  'NammaTN classification': 'நம்ம TN வகைப்படுத்தல்',
  'Approximate: the pin marks the constituency only.': 'தோராயமானது: குறி தொகுதியை மட்டுமே காட்டுகிறது.',
  'Add an update': 'புதுப்பிப்பு சேர்',
  'Staff tools': 'பணியாளர் கருவிகள்',
  'Bribe demanded': 'கேட்கப்பட்ட லஞ்சம்',
  'Bribe paid': 'கொடுக்கப்பட்ட லஞ்சம்',
  'Department': 'துறை',
  'Minister': 'அமைச்சர்',
  'Category': 'வகை',
};

/** `inject(I18nService)` that also registers the report-page strings. */
export function injectIssueI18n(): I18nService {
  const i18n = inject(I18nService);
  i18n.extend(ISSUE_REPORT_TA);
  return i18n;
}
