import { ChangeDetectionStrategy, Component, inject, input } from '@angular/core';
import { RouterLink } from '@angular/router';
import { HlmTabsLink, HlmTabsNav } from '@spartan-ng/helm/tabs';
import { injectAdminI18n } from './admin.i18n';

/** Every admin destination. Console sections are `/admin?tab=…`; the rest are routes. */
export type AdminSection =
  | 'users' | 'moderation' | 'officials' | 'representatives' | 'police' | 'categories' | 'sync'
  | 'feedback' | 'x-directory' | 'x-officials' | 'x-feedback' | 'industries' | 'portals' | 'commitments' | 'policy-notes' | 'officer-updates' | 'budget-announcements' | 'budget-rollover' | 'petitions' | 'visits';

/** The admin-console tabs that live on `/admin` itself (selected by `?tab=`). */
export const CONSOLE_TABS = ['users', 'moderation', 'officials', 'representatives', 'police', 'categories', 'sync'] as const;
export type ConsoleTab = (typeof CONSOLE_TABS)[number];

interface AdminNavItem {
  key: AdminSection;
  /** English label; translated at render. */
  label: string;
  link: string;
  tab?: ConsoleTab;
  group: 'console' | 'content' | 'desks';
}

const ITEMS: AdminNavItem[] = [
  { key: 'users', label: 'Users', link: '/admin', group: 'console' },
  { key: 'moderation', label: 'Flagged content', link: '/admin', tab: 'moderation', group: 'console' },
  { key: 'officials', label: 'Officials', link: '/admin', tab: 'officials', group: 'console' },
  { key: 'representatives', label: 'Representatives', link: '/admin', tab: 'representatives', group: 'console' },
  { key: 'police', label: 'Police officers', link: '/admin', tab: 'police', group: 'console' },
  { key: 'categories', label: 'Issue Categories', link: '/admin', tab: 'categories', group: 'console' },
  { key: 'sync', label: 'Data & Sync', link: '/admin', tab: 'sync', group: 'console' },
  { key: 'visits', label: 'Visitors', link: '/admin/visits', group: 'console' },
  { key: 'petitions', label: 'Petitions', link: '/admin/petitions', group: 'content' },
  { key: 'feedback', label: 'Public feedback', link: '/admin/feedback', group: 'content' },
  { key: 'x-directory', label: 'Government X directory', link: '/admin/social/directory', group: 'content' },
  { key: 'x-officials', label: 'Office-holder X handles', link: '/admin/social/officials', group: 'content' },
  { key: 'x-feedback', label: 'Citizen feedback on X tags', link: '/admin/social/feedback', group: 'content' },
  { key: 'industries', label: 'Industries Data Desk', link: '/admin/industries', group: 'desks' },
  { key: 'commitments', label: 'Commitment evidence', link: '/admin/commitments', group: 'desks' },
  { key: 'policy-notes', label: 'Policy Note review', link: '/admin/policy-notes', group: 'desks' },
  { key: 'budget-announcements', label: 'Budget announcement review', link: '/admin/budget-announcements', group: 'desks' },
  { key: 'officer-updates', label: 'Officer updates', link: '/admin/officer-updates', group: 'desks' },
  { key: 'budget-rollover', label: 'Budget rollover', link: '/admin/budget-rollover', group: 'desks' },
  { key: 'portals', label: 'Constituency portals', link: '/admin/constituency-portals', group: 'desks' },
];

/**
 * `app-admin-nav` — the one tab bar shared by every admin page (helm link
 * tabs: real links, `aria-current="page"` on the active one, a divider between
 * the console sections, the content desks and the data desks). Each admin
 * page renders it directly under its `ui-page-header` and passes `active`.
 */
@Component({
  selector: 'app-admin-nav',
  imports: [RouterLink, HlmTabsNav, HlmTabsLink],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <nav hlmTabsNav variant="line" class="adm-tabs" [attr.aria-label]="i18n.t('Admin sections')">
      @for (t of items; track t.key; let i = $index) {
        @if (i > 0 && t.group !== items[i - 1].group) {
          <span class="adm-sep" aria-hidden="true"></span>
        }
        <a hlmTabsLink class="adm-tab" [routerLink]="t.link" [queryParams]="t.tab ? { tab: t.tab } : null"
          [active]="active() === t.key" [attr.aria-current]="active() === t.key ? 'page' : null">
          <span>{{ i18n.t(t.label) }}</span>
        </a>
      }
    </nav>
  `,
  styles: [`
    :host { display: block; min-width: 0; }
    /* One scrolling row (never wraps at 390px); the hairline is an inset
       shadow so the active bar is not clipped by the scroll container. */
    .adm-tabs {
      width: 100%; gap: var(--ds-space-2xs); padding: 0; flex-wrap: nowrap;
      overflow-x: auto; scrollbar-width: none; box-shadow: inset 0 -1px 0 var(--border-default);
    }
    .adm-tabs::-webkit-scrollbar { display: none; }
    .adm-tab {
      flex-shrink: 0; gap: var(--ds-space-xs); padding: var(--ds-space-sm) var(--ds-space-md);
      color: var(--text-secondary); text-decoration: none;
    }
    .adm-tab:hover { color: var(--text-primary); background: var(--surface-hover); }
    .adm-tab::after { bottom: 0; }
    .adm-sep { width: 1px; height: 1.25rem; margin: 0 var(--ds-space-2xs); background: var(--border-default); flex-shrink: 0; align-self: center; }
  `],
})
export class AdminNavComponent {
  protected readonly i18n = injectAdminI18n();
  readonly active = input.required<AdminSection>();
  protected readonly items = ITEMS;
}
