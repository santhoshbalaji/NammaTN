import { Component, ChangeDetectionStrategy } from '@angular/core';
import { NoticeComponent } from '../../ui/notice.component';
import type { TocItem } from '../../ui/layout/toc.component';
import { LegalLayoutComponent } from './legal-layout.component';

/** "On this page" — the section headings of the disclaimer document (ids in the template). */
const DISCLAIMER_TOC: readonly TocItem[] = [
  { id: 's1-independent-platform-no-government-affiliation', label: '1. Independent platform — no government affiliation' },
  { id: 's2-not-a-legal-complaint-or', label: '2. Not a legal complaint or grievance-redressal mechanism' },
  { id: 's3-not-for-emergencies', label: '3. Not for emergencies' },
  { id: 's4-not-legal-financial-or-professional', label: '4. Not legal, financial, or professional advice' },
  { id: 's5-accuracy-of-information-provided-as', label: '5. Accuracy of information — provided “as is”' },
  { id: 's6-user-generated-content-and-community', label: '6. User-generated content and “community verification”' },
  { id: 's7-reporting-objectionable-content', label: '7. Reporting objectionable content' },
  { id: 's8-third-party-links', label: '8. Third-party links' },
  { id: 's9-no-guaranteed-outcome', label: '9. No guaranteed outcome' },
  { id: 's10-limitation-of-liability', label: '10. Limitation of liability' },
  { id: 's11-changes-to-this-disclaimer', label: '11. Changes to this Disclaimer' },
];

@Component({
  selector: 'app-disclaimer',
  imports: [LegalLayoutComponent, NoticeComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  templateUrl: './disclaimer.component.html',
})
export class DisclaimerComponent {
  readonly toc = DISCLAIMER_TOC;
}
