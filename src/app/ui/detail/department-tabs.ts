import type { I18nService } from '../../core/i18n/i18n.service';
import type { UiTab } from '../dashboard/tab-nav.component';

/**
 * The three pages of one department — the reference page (`/departments/:slug`:
 * leadership, workforce, commitments, reports), its public record
 * (`/departments/:slug/dashboard`: report trends) and its money
 * (`/departments/:slug/budget`: demands, offices, announcements, documents) —
 * share a header and these route tabs, so they read as one family. Use with
 * `[active]` = the page's key (`overview` · `record` · `budget`).
 */
export function departmentTabs(slug: string, i18n: I18nService): UiTab[] {
  return [
    { key: 'overview', label: i18n.t('Overview'), link: ['/departments', slug] },
    { key: 'record', label: i18n.t('Public record'), link: ['/departments', slug, 'dashboard'] },
    { key: 'budget', label: i18n.t('Budget & spending'), link: ['/departments', slug, 'budget'] },
  ];
}
