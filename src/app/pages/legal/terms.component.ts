import { Component, ChangeDetectionStrategy } from '@angular/core';
import { NoticeComponent } from '../../ui/notice.component';
import type { TocItem } from '../../ui/layout/toc.component';
import { LegalLayoutComponent } from './legal-layout.component';

/** "On this page" — the section headings of the terms document (ids in the template). */
const TERMS_TOC: readonly TocItem[] = [
  { id: 's1-acceptance-of-these-terms', label: '1. Acceptance of these Terms' },
  { id: 's2-what-nammatn-is-and-is', label: '2. What NammaTN is — and is not' },
  { id: 's3-eligibility', label: '3. Eligibility' },
  { id: 's4-your-account', label: '4. Your account' },
  { id: 's5-your-content-and-the-licence', label: '5. Your content and the licence you grant' },
  { id: 's6-acceptable-use', label: '6. Acceptable use' },
  { id: 's6a-sharing-reports-on-x', label: '6A. Sharing reports on X (formerly Twitter)' },
  { id: 's7-bribery-corruption-and-other-sensitive', label: '7. Bribery, corruption, and other sensitive reports' },
  { id: 's8-moderation-and-takedown', label: '8. Moderation and takedown' },
  { id: 's9-government-and-third-party-information', label: '9. Government and third-party information' },
  { id: 's10-intellectual-property', label: '10. Intellectual property' },
  { id: 's11-disclaimer-of-warranties', label: '11. Disclaimer of warranties' },
  { id: 's12-limitation-of-liability', label: '12. Limitation of liability' },
  { id: 's13-indemnity', label: '13. Indemnity' },
  { id: 's14-suspension-termination-and-availability', label: '14. Suspension, termination, and availability' },
  { id: 's15-governing-law-and-jurisdiction', label: '15. Governing law and jurisdiction' },
  { id: 's16-grievance-officer-and-contact', label: '16. Grievance Officer and contact' },
  { id: 's17-changes-to-these-terms', label: '17. Changes to these Terms' },
  { id: 's18-severability-and-entire-agreement', label: '18. Severability and entire agreement' },
];

@Component({
  selector: 'app-terms',
  imports: [LegalLayoutComponent, NoticeComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  templateUrl: './terms.component.html',
})
export class TermsComponent {
  readonly toc = TERMS_TOC;
}
