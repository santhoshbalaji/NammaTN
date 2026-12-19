import { Component, ChangeDetectionStrategy } from '@angular/core';
import { RouterLink } from '@angular/router';
import { NoticeComponent } from '../../ui/notice.component';
import type { TocItem } from '../../ui/layout/toc.component';
import { LegalLayoutComponent } from './legal-layout.component';

/** "On this page" — the section headings of the privacy document (ids in the template). */
const PRIVACY_TOC: readonly TocItem[] = [
  { id: 's1-our-approach-privacy-by-minimisation', label: '1. Our approach: privacy by minimisation' },
  { id: 's2-who-is-responsible-for-your', label: '2. Who is responsible for your data' },
  { id: 's3-what-we-collect-and-why', label: '3. What we collect, and why' },
  { id: 's4-anonymous-reporting', label: '4. Anonymous reporting' },
  { id: 's5-what-we-do-not-do', label: '5. What we do not do' },
  { id: 's6-how-information-is-shared', label: '6. How information is shared' },
  { id: 's7-data-retention', label: '7. Data retention' },
  { id: 's8-your-rights', label: '8. Your rights' },
  { id: 's9-children', label: '9. Children' },
  { id: 's10-security', label: '10. Security' },
  { id: 's11-international-transfers', label: '11. International transfers' },
  { id: 's12-grievances-and-contact', label: '12. Grievances and contact' },
  { id: 's13-changes-to-this-policy', label: '13. Changes to this Policy' },
];

@Component({
  selector: 'app-privacy',
  imports: [LegalLayoutComponent, NoticeComponent, RouterLink],
  changeDetection: ChangeDetectionStrategy.OnPush,
  templateUrl: './privacy.component.html',
})
export class PrivacyComponent {
  readonly toc = PRIVACY_TOC;
}
