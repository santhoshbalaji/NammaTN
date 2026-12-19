import { Component, computed, effect, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import {
  LucideDynamicIcon,
  LucideHouse,
  LucideMessageCircle,
  LucideMegaphone,
  LucideCompass,
  LucideSettings,
  LucideLogOut,
  LucideMenu,
  LucideEye,
  LucideBell,
  LucideInbox,
  LucideGauge,
  LucideDatabase,
  LucideRefreshCw,
  LucideX,
  LucideShield,
  LucideChartArea,
  LucideMapPin,
  LucideFactory,
  type LucideIcon,
} from '@lucide/angular';
import { CIVIC_MODULES } from '../core/modules/civic-modules';
import { AuthService } from '../core/auth/auth.service';
import { I18nService } from '../core/i18n/i18n.service';
import { VisitorsService } from '../core/visitors/visitors.service';
import { NotificationService } from '../core/notifications/notification.service';
import { NotificationBellComponent } from '../shared/notifications/notification-bell.component';
import { AppConfigService } from '../core/config/app-config.service';
import { ThemeToggleComponent } from '../shared/theme/theme-toggle.component';
import { UiBtn } from '../ui/ui-btn.directive';

type NavAuth = 'public' | 'authed' | 'admin' | 'representative' | 'crime_insights' | 'staff';

interface NavItem {
  label: string;
  icon: LucideIcon;
  link: string;
  description: string;
  auth: NavAuth;
  exact?: boolean;
  queryParams?: Record<string, string | number | boolean>;
  /** Feature-flag key that must be on for this item to render (mirrors the
   *  registry's `flag`, so the sidebar and the /explore hub stay consistent). */
  flag?: string;
}

interface NavSection {
  title: string;
  items: NavItem[];
  /** Compact = single-line items (icon + label, no description). Used for the
   *  longer reference/workspace sections so the sidebar doesn't overflow; the
   *  primary "For you" actions keep their descriptions. */
  compact?: boolean;
}

@Component({
  selector: 'app-shell',
  imports: [RouterOutlet, RouterLink, RouterLinkActive, LucideDynamicIcon, LucideMegaphone, NotificationBellComponent, ThemeToggleComponent, UiBtn],
  templateUrl: './shell.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './shell.component.css'
})
export class ShellComponent {
  readonly auth = inject(AuthService);
  readonly i18n = inject(I18nService);
  readonly visitors = inject(VisitorsService);
  readonly notifications = inject(NotificationService);
  readonly appConfig = inject(AppConfigService);
  private readonly router = inject(Router);
  readonly sidebarOpen = signal(false);
  /** Which bell placeholder was clicked before the deferred bell loaded (it
   *  then opens straight away); null = load on idle, closed. */
  readonly bellRequested = signal<'sidebar' | 'topbar' | null>(null);
  /** Placeholder text — mirrors NotificationBellComponent's label/badge. */
  readonly bellLabel = computed(() => {
    const n = this.notifications.unreadCount();
    return this.i18n.t('Notifications') + (n ? ' (' + n + ')' : '');
  });
  readonly bellBadge = computed(() => {
    const n = this.notifications.unreadCount();
    return n > 9 ? '9+' : n > 0 ? String(n) : '';
  });
  readonly langSwitchLabel = computed(() =>
    this.i18n.lang() === 'en' ? this.i18n.t('Switch to Tamil') : this.i18n.t('Switch to English'),
  );

  /** Open-data hub link — gated on the `openData` feature flag (defaults on,
   *  so it shows if the config never loaded). Real example of flag-gated UI. */
  readonly showOpenData = computed(() => {
    this.appConfig.config(); // re-evaluate when the config arrives
    return this.appConfig.featureFlag('openData', true);
  });

  /** The listening-desk entry stays subtle and fail-closed until launch QA. */
  readonly showProductFeedback = computed(() => {
    this.appConfig.config();
    return this.appConfig.featureFlag('productFeedback', false);
  });

  readonly icons = {
    logOut: LucideLogOut,
    menu: LucideMenu,
    eye: LucideEye,
    database: LucideDatabase,
    refreshCw: LucideRefreshCw,
    x: LucideX,
    bell: LucideBell,
  };

  constructor() {
    // Poll the unread count only while signed in; reset on logout.
    effect(() => {
      if (this.auth.isAuthenticated()) {
        this.notifications.startPolling();
      } else {
        this.notifications.stopPolling();
      }
    });
  }

  /** Carry only the current route path into the private feedback form. */
  feedbackContext(): { from: string } {
    const path = this.router.url.split(/[?#]/, 1)[0];
    return { from: path && path !== '/feedback' ? path : '/' };
  }

  // Three stable buckets for citizens — "For you" (act on issues + your stuff)
  // and "Explore" (understand who governs & your state) — so the nav never grows
  // as modules multiply: every Explore entry comes from the civic-module registry,
  // and a new department is one registry line, not a new sidebar root. Role
  // workspaces and admin stay gated below and only render for those roles.
  private readonly navSections: NavSection[] = [
    {
      title: 'For you',
      items: [
        { label: 'Home', icon: LucideHouse, link: '/', description: 'Your civic dashboard', auth: 'public', exact: true },
        { label: 'Report an issue', icon: LucideMegaphone, link: '/report', description: 'Raise a civic complaint', auth: 'public' },
        // Your own reports aren't a separate nav row — the Issues board has a
        // built-in "My reports" filter, and Home surfaces them with a view-all
        // link, so a dedicated item here just duplicated the same /issues page.
        { label: 'Issues board & map', icon: LucideMessageCircle, link: '/issues', description: 'Browse & track citizen issues', auth: 'public' }
      ]
    },
    {
      title: 'Explore',
      compact: true,
      items: [
        { label: 'Overview', icon: LucideCompass, link: '/explore', description: 'All civic modules in one place', auth: 'public' },
        // Government / Hospitals / Announcements / Districts & map / … all flow
        // from the registry, so this list grows by editing civic-modules.ts.
        ...CIVIC_MODULES.map((m): NavItem => ({
          label: m.label,
          icon: m.icon,
          link: m.route,
          description: m.blurb,
          auth: 'public',
          flag: m.flag
        }))
      ]
    },
    {
      // One "front door" for every staff role — health/police/finance/official/
      // admin all land on /portal, which routes them to their specialized portal
      // shell (or, for admin, a directory of every department). See
      // portal-landing.guard.ts + core/portal/portal-modules.ts.
      title: 'Government Workspace',
      compact: true,
      items: [
        { label: 'Department Portal', icon: LucideInbox, link: '/portal', description: 'Your scoped issues, status & reassignment', auth: 'staff' }
      ]
    },
    {
      title: 'My Constituency',
      compact: true,
      items: [
        { label: 'Constituency Issues', icon: LucideInbox, link: '/rep/queue', description: 'What your constituents report', auth: 'representative' },
        { label: 'Constituency Overview', icon: LucideGauge, link: '/rep/overview', description: 'Your resolution scorecard', auth: 'representative' }
      ]
    },
    {
      title: 'Administration',
      compact: true,
      items: [
        { label: 'Crime & Safety Insights', icon: LucideShield, link: '/police-portal/crime-insights', description: 'Aggregate crime & safety patterns', auth: 'crime_insights' },
        { label: 'Finance Portal', icon: LucideChartArea, link: '/finance-portal', description: 'State budget editing & fiscal oversight', auth: 'admin' },
        { label: 'Industries Data Desk', icon: LucideFactory, link: '/admin/industries', description: 'MoU intake, evidence review & source sync', auth: 'admin' },
        { label: 'Constituency Portals', icon: LucideMapPin, link: '/admin/constituency-portals', description: 'Enable/disable MLA subdomain portals', auth: 'admin' },
        { label: 'Public Feedback', icon: LucideMessageCircle, link: '/admin/feedback', description: 'Read and respond to product feedback', auth: 'admin' },
        { label: 'Admin Console', icon: LucideSettings, link: '/admin', description: 'Users, data sync & tools', auth: 'admin' }
      ]
    }
  ];

  // Role-aware nav: public items show for everyone; authed-only items (Notifications,
  // Profile) hide for anonymous; admin + official sections gate on their role.
  readonly visibleSections = computed<NavSection[]>(() => {
    this.auth.user();
    this.appConfig.config(); // re-evaluate flag-gated items when config arrives
    const isAdmin = this.auth.hasRole('admin');
    const isRepresentative = this.auth.hasRole('representative');
    // Crime & Safety Insights standalone link (Administration section) — this is
    // just a tab inside the Police Portal, but crime_insights-role viewers who
    // aren't police/admin have no other way into it, so give them a direct link.
    const isPolice = this.auth.hasRole('police') || isAdmin;
    const canCrimeInsights = (this.auth.hasRole('crime_insights') || isAdmin) && !isPolice;
    const isAuthed = this.auth.isAuthenticated();
    // Single Government Workspace entry — any staff role (or admin) sees it;
    // /portal (portal-landing.guard.ts) routes them to their correct portal.
    const isStaff = this.auth.hasAnyRole([
      'official', 'health_dept', 'health_district', 'hospital_manager', 'police', 'crime_insights', 'finance'
    ]) || isAdmin;
    return this.navSections
      .map((section) => ({
        title: section.title,
        compact: section.compact,
        items: section.items.filter((item) => {
          // Hide flag-gated items (e.g. Open data) when their flag is off, so the
          // sidebar matches the /explore hub.
          if (item.flag && !this.appConfig.featureFlag(item.flag, true)) return false;
          switch (item.auth) {
            case 'admin':
              return isAdmin;
            case 'representative':
              return isRepresentative;
            case 'crime_insights':
              return canCrimeInsights;
            case 'staff':
              return isStaff;
            case 'authed':
              return isAuthed;
            default:
              return true;
          }
        })
      }))
      .filter((section) => section.items.length > 0);
  });

  initials(): string {
    const user = this.auth.user();
    const source = (user?.displayName || user?.email || '?').trim();
    const parts = source.split(/[\s@.]+/).filter(Boolean);
    const letters = parts.length > 1 ? parts[0][0] + parts[1][0] : source.slice(0, 2);
    return letters.toUpperCase();
  }

  toggleSidebar(): void {
    this.sidebarOpen.update((open) => !open);
  }

  closeSidebar(): void {
    this.sidebarOpen.set(false);
  }

  logout(): void {
    this.auth.logout().subscribe();
  }

  /** Hard-reload to pick up the latest evergreen web build. */
  reloadForUpdate(): void {
    if (typeof location !== 'undefined') location.reload();
  }
}
