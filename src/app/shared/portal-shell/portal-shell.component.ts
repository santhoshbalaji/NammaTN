import { injectStaffI18n } from '../../ui/staff/staff.i18n';
import { Component, Input, computed, effect, inject, ChangeDetectionStrategy } from '@angular/core';
import { RouterLink, RouterOutlet } from '@angular/router';
import {
  LucideDynamicIcon,
  LucideArrowLeft,
  LucideLogOut,
  type LucideIcon,
} from '@lucide/angular';
import { AuthService } from '../../core/auth/auth.service';
import { NotificationService } from '../../core/notifications/notification.service';
import { NotificationBellComponent } from '../notifications/notification-bell.component';
import { ThemeToggleComponent } from '../theme/theme-toggle.component';
import { TabNavComponent, type UiTab } from '../../ui/dashboard/tab-nav.component';
import { I18nService } from '../../core/i18n/i18n.service';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';

/** Brand mark shown top-left of a staff portal. Supply either a Lucide icon
 *  (most portals) or a logo image src (Finance). */
export interface PortalBrand {
  title: string;
  subtitle: string;
  icon?: LucideIcon;
  logoSrc?: string;
}

/** Colour tone for a scope chip when the header is on the default (light)
 *  surface. Ignored on the crimson `brand` accent, where all chips use the
 *  translucent header-overlay treatment. */
export type PortalChipTone = 'brand' | 'caution' | 'good' | 'muted' | 'civic';

export interface PortalChip {
  label: string;
  tone?: PortalChipTone;
  /** Optional router link — renders the chip as a link (e.g. the admin
   *  "acting as" scope's "Change department" chip, back to `/portal`). */
  link?: string;
}

/** A secondary-nav entry. `visible: false` hides it (role/tier gating stays in
 *  the owning portal). `exact` matches the router-link exactly (Finance uses
 *  this because its Home link is the portal root). */
export interface PortalNavItem {
  label: string;
  link: string;
  icon: LucideIcon;
  visible?: boolean;
  exact?: boolean;
}

/**
 * Shared chrome for every standalone staff portal (Department · Health ·
 * Finance · Police). Owns the sticky app-bar, sticky secondary nav, and the
 * scrolling `<main>` with the routed outlet — the frame that all four portals
 * used to hand-roll near-identically.
 *
 * Everything that varies is driven by structured inputs (`brand`, `chips`,
 * `navItems`, `accent`, …) so the shell styles them under its own view
 * encapsulation; the one genuinely bespoke region — Finance's FY selector,
 * Police's theme toggle — is projected via `[portalExtras]`.
 *
 * Two accents: `default` (surface-card header, dark text) and `brand` (crimson
 * `--brand` header, white-on-brand via remapped `--header-*` tokens). Standard
 * controls — Citizen-view link, user name, Sign-out — are built in and gated by
 * `citizenLink` / `showSignOut`.
 */
@Component({
  selector: 'app-portal-shell',
  imports: [RouterOutlet, RouterLink, LucideDynamicIcon, NotificationBellComponent, ThemeToggleComponent, TabNavComponent, HlmButton, HlmBadge],
  template: `
    <div class="ps" [class.ps--brand]="accent === 'brand'">
      <!-- ── Top app-bar ── -->
      <header class="ps__header">
        <div class="ps__brand">
          @if (brand.logoSrc) {
            <img [src]="brand.logoSrc" alt="" aria-hidden="true" width="28" height="28" class="ps__logo" />
          } @else if (brand.icon) {
            <svg [lucideIcon]="brand.icon" class="ps__brand-icon" aria-hidden="true"></svg>
          }
          <div class="ps__brand-text">
            @if (brandHeading) {
              <h1 class="ps__brand-title">{{ brand.title }}</h1>
            } @else {
              <span class="ps__brand-title">{{ brand.title }}</span>
            }
            <span class="ps__brand-sub">{{ brand.subtitle }}</span>
          </div>
        </div>

        <div class="ps__meta">
          @for (c of chips; track $index) {
            @if (c.link) {
              <a hlmBadge [variant]="chipVariant(c)" [routerLink]="c.link" class="ps__chip ps__chip--link">{{ c.label }}</a>
            } @else {
              <span hlmBadge [variant]="chipVariant(c)" class="ps__chip">{{ c.label }}</span>
            }
          }
          <ng-content select="[portalScope]" />
        </div>

        <!-- Header actions, always in this order (every portal):
             context control (projected: Finance FY) · language · theme ·
             notifications · Citizen view · account (name + Sign out). -->
        <div class="ps__actions">
          <span class="ps__extras"><ng-content select="[portalExtras]" /></span>

          <!-- English ⇄ Tamil, persisted by I18nService. Deliberately not routed
               through i18n.t(): each label must stay readable in the *other*
               language so the switch is always findable. -->
          <button hlmBtn variant="outline" size="sm" type="button" class="ps__btn ps__lang"
            (click)="i18n.toggle()" [disabled]="i18n.loading()" [attr.aria-busy]="i18n.loading() || null"
            [title]="i18n.lang() === 'en' ? 'Switch to Tamil' : 'Switch to English'"
            [attr.aria-label]="i18n.lang() === 'en' ? 'Switch to Tamil' : 'Switch to English'">
            <span class="ps__lang-opt" [class.is-on]="i18n.lang() === 'en'">EN</span>
            <span class="ps__lang-dot" aria-hidden="true">·</span>
            <span class="ps__lang-opt" lang="ta" [class.is-on]="i18n.lang() === 'ta'">தமிழ்</span>
          </button>

          <app-theme-toggle class="ps__theme" variant="nav" [showLabel]="false" />

          @if (auth.isAuthenticated()) {
            <!-- The same helm-popover bell as the citizen shell (Escape,
                 outside click and focus return come from the popover). -->
            <app-notification-bell class="ps__bell" iconClass="h-4 w-4" />
          }

          @if (showCitizen()) {
            <a hlmBtn variant="outline" size="sm" routerLink="/" class="ps__btn ps__citizen" [attr.aria-label]="i18n.t('Citizen view')">
              <svg [lucideIcon]="arrowLeftIcon" class="ps__ico-sm" aria-hidden="true"></svg>
              <span class="ps__btn-text">{{ i18n.t('Citizen view') }}</span>
            </a>
          }
          @if (userName()) {
            <span class="ps__user">{{ userName() }}</span>
          }
          @if (showSignOut) {
            <button hlmBtn variant="outline" size="sm" type="button" class="ps__btn ps__logout" (click)="logout()"
              [title]="i18n.t('Sign out')" [attr.aria-label]="i18n.t('Sign out')">
              <svg [lucideIcon]="logoutIcon" class="ps__ico" aria-hidden="true"></svg>
              <span class="ps__btn-text">{{ i18n.t('Sign out') }}</span>
            </button>
          }
        </div>
      </header>

      <!-- ── Section tabs: the one tab style (ui-tab-nav — link tabs, no icons) ── -->
      <div class="ps__nav">
        <ui-tab-nav class="ps__tabs" [tabs]="tabs()" queryParamsHandling="preserve" [ariaLabel]="i18n.t(navLabel)" />
        <ng-content select="[portalNav]" />
      </div>

      <!-- ── Page content — scrolls within this container; the header + sub-nav stay fixed ── -->
      <main class="ps__scroll">
        <div class="ps__content" [class.ps__content--flush]="contentFlush">
          <router-outlet />
        </div>
      </main>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    :host { display: block; height: 100dvh; }

    /* Fixed app-frame: the shell fills the viewport and never scrolls; only the
       .ps__scroll region below the header + sub-nav scrolls. */
    .ps { display: flex; flex-direction: column; height: 100dvh; overflow: hidden; background: var(--surface-page); color: var(--text-primary); }

    /* ---- Header ---- */
    .ps__header {
      display: flex; align-items: center; gap: var(--ds-space-md);
      padding: 0 var(--ds-space-lg); height: 3.5rem; flex-shrink: 0;
      background: var(--surface-card); border-bottom: 1px solid var(--border-default);
      box-shadow: var(--ds-shadow-xs); position: sticky; top: 0; z-index: 40;
    }
    /* Crimson accent (Police): white-on-brand, via a header-foreground token set. */
    .ps--brand .ps__header {
      --header-fg: var(--text-inverse);
      --header-fg-muted: color-mix(in srgb, var(--text-inverse) 78%, transparent);
      --header-overlay: color-mix(in srgb, var(--text-inverse) 18%, transparent);
      --header-border: color-mix(in srgb, var(--text-inverse) 38%, transparent);
      --header-border-hover: color-mix(in srgb, var(--text-inverse) 68%, transparent);
      background: var(--brand); color: var(--header-fg); border-bottom-color: transparent;
    }

    .ps__brand { display: flex; align-items: center; gap: var(--ds-space-xs); flex-shrink: 0; }
    .ps__brand::after { content: ''; display: block; width: 1px; height: 1.75rem; margin-left: var(--ds-space-sm); background: var(--border-default); }
    .ps--brand .ps__brand::after { background: var(--header-border); }
    .ps__logo { display: block; }
    .ps__brand-icon { width: 1.25rem; height: 1.25rem; color: var(--text-brand); }
    .ps--brand .ps__brand-icon { color: var(--header-fg); }
    .ps__brand-text { display: flex; flex-direction: column; line-height: 1.15; }
    /* The portal's one <h1>; routed pages head their view with an <h2>. */
    .ps__brand-title { margin: 0; font-size: var(--ds-text-body); font-weight: 700; color: var(--text-primary); letter-spacing: -0.01em; }
    .ps--brand .ps__brand-title { color: var(--header-fg); }
    .ps__brand-sub { font-size: var(--ds-text-micro); font-weight: 600; color: var(--text-brand); text-transform: uppercase; letter-spacing: 0.06em; }
    .ps--brand .ps__brand-sub { color: var(--header-fg-muted); }

    /* ---- Header meta (scope chips = helm badges) ---- */
    .ps__meta { display: flex; align-items: center; gap: var(--ds-space-2xs); flex: 1; min-width: 0; overflow: hidden; margin-right: auto; }
    .ps__chip { max-width: 100%; flex-shrink: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; display: inline-block; }
    .ps__chip--link { cursor: pointer; text-decoration: none; }
    .ps__chip--link:hover, .ps__chip--link:focus-visible { filter: brightness(0.96); }
    /* On crimson, every chip uses the translucent overlay treatment. */
    .ps--brand .ps__chip { background: var(--header-overlay); border-color: var(--header-border); color: var(--header-fg); }

    /* ---- Header actions (helm outline buttons) ---- */
    .ps__actions { display: flex; align-items: center; gap: var(--ds-space-xs); flex-shrink: 0; }
    /* Projected extras (Police theme toggle / Finance FY select) inherit the
       header-foreground tokens on the crimson accent so they stay legible. */
    .ps__extras { display: inline-flex; align-items: center; }
    .ps__extras:empty { display: none; }
    .ps--brand .ps__extras {
      --text-secondary: var(--header-fg); --text-primary: var(--header-fg);
      --border-strong: var(--header-border); --surface-hover: var(--header-overlay);
    }
    .ps__btn { flex-shrink: 0; text-decoration: none; }
    .ps--brand .ps__btn { background: transparent; border-color: var(--header-border); color: var(--header-fg); }
    .ps--brand .ps__btn:hover { background: var(--header-overlay); border-color: var(--header-border-hover); color: var(--header-fg); }
    .ps__logout:hover { border-color: var(--status-critical-border); color: var(--status-critical-fg); }

    .ps__user { font-size: var(--ds-text-label); font-weight: 500; color: var(--text-secondary); max-width: 11rem; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
    .ps--brand .ps__user { color: var(--header-fg-muted); }

    .ps__lang { gap: var(--ds-space-2xs); }
    .ps__lang-opt { color: var(--text-muted); }
    .ps__lang-opt.is-on { color: var(--text-brand); font-weight: 800; }
    .ps__lang-dot { opacity: 0.6; }
    .ps--brand .ps__lang-opt { color: var(--header-fg-muted); }
    .ps--brand .ps__lang-opt.is-on { color: var(--header-fg); }

    .ps__ico { width: 1rem; height: 1rem; flex-shrink: 0; }
    .ps__ico-sm { width: 0.875rem; height: 0.875rem; flex-shrink: 0; }

    /* Theme toggle + bell: same 2rem outline icon buttons as the rest of the bar. */
    .ps__theme, .ps__bell { display: inline-flex; flex-shrink: 0; }
    .ps__theme ::ng-deep button, .ps__bell ::ng-deep button { width: 2rem; height: 2rem; min-height: 2rem; }
    .ps--brand .ps__theme ::ng-deep button, .ps--brand .ps__bell ::ng-deep button {
      background: transparent; border-color: var(--header-border); color: var(--header-fg);
    }
    .ps--brand .ps__theme ::ng-deep button:hover, .ps--brand .ps__bell ::ng-deep button:hover { background: var(--header-overlay); }

    /* ---- Section tabs (ui-tab-nav) ---- */
    .ps__nav {
      display: flex; align-items: center; gap: var(--ds-space-sm); width: 100%; flex-shrink: 0;
      padding: 0 var(--ds-space-lg); background: var(--surface-card);
      position: sticky; top: 3.5rem; z-index: 39; box-shadow: inset 0 -1px 0 var(--border-default);
    }
    .ps__tabs { flex: 1 1 auto; min-width: 0; }

    /* ---- Content ---- */
    /* The single scroll container below the fixed header + sub-nav. */
    .ps__scroll { flex: 1; min-height: 0; overflow-y: auto; -webkit-overflow-scrolling: touch; }
    .ps__content { min-width: 0; width: 100%; max-width: 72rem; margin: 0 auto; padding: var(--ds-space-lg); box-sizing: border-box; }
    /* Pages that manage their own centring/scroll (e.g. Health) opt out. */
    .ps__content--flush { padding: 0; max-width: none; }

    /* ---- Responsive ---- */
    @media (max-width: 640px) {
      .ps__header { padding: 0 var(--ds-space-md); gap: var(--ds-space-xs); }
      .ps__brand::after { display: none; }
      .ps__brand-sub { display: none; }
      .ps__user { display: none; }
      .ps__btn-text { display: none; }
      .ps__nav { padding: 0 var(--ds-space-md); }
      .ps__content { padding: var(--ds-space-md); }
    }
    /* Phones: the controls need the width — keep the brand text for screen
       readers only (it is still the portal's <h1>). */
    @media (max-width: 440px) {
      .ps__brand-text { position: absolute; width: 1px; height: 1px; overflow: hidden; clip: rect(0 0 0 0); white-space: nowrap; }
      .ps__actions { gap: var(--ds-space-2xs); }
      .ps__theme { display: none; }
    }
  `],
})
export class PortalShellComponent {
  protected readonly auth = inject(AuthService);
  protected readonly notifications = inject(NotificationService);
  protected readonly i18n = injectStaffI18n();

  /** Header treatment: `default` (surface-card) or `brand` (crimson). */
  @Input() accent: 'default' | 'brand' = 'default';
  @Input() brand: PortalBrand = { title: '', subtitle: '' };
  @Input() chips: PortalChip[] = [];
  @Input() navItems: PortalNavItem[] = [];
  /** When to show the "Citizen view" back-link. */
  @Input() citizenLink: 'always' | 'admin' | 'none' = 'always';
  @Input() showSignOut = true;
  /** Health pages centre themselves — set true to drop the padded max-width column. */
  @Input() contentFlush = false;
  @Input() navLabel = 'Portal navigation';
  /**
   * The brand title is the portal's one `<h1>` (staff pages head their view
   * with `ui-page-header level=2`). Set false where routed pages carry their
   * own `<h1>` (the public constituency portal reuses /issues and friends).
   */
  @Input() brandHeading = true;

  protected readonly arrowLeftIcon = LucideArrowLeft;
  protected readonly logoutIcon = LucideLogOut;

  /** The visible nav entries as link tabs (role / tier gating stays in each portal). */
  protected tabs(): UiTab[] {
    return this.navItems
      .filter((n) => n.visible !== false)
      .map((n) => ({ key: n.link, label: n.label, link: n.link, exact: !!n.exact }));
  }

  protected readonly userName = computed(() => {
    const u = this.auth.user();
    return u?.displayName || u?.email || '';
  });

  protected readonly showCitizen = computed(() => {
    if (this.citizenLink === 'none') return false;
    if (this.citizenLink === 'admin') return this.auth.hasRole('admin');
    return true;
  });

  constructor() {
    // Every staff portal gets the same inbox as the citizen shell — poll the
    // unread count only while signed in; reset on sign-out.
    effect(() => {
      if (this.auth.isAuthenticated()) {
        this.notifications.startPolling();
      } else {
        this.notifications.stopPolling();
      }
    });
  }

  /** Scope chip tone → helm badge variant. */
  protected chipVariant(c: PortalChip): BadgeVariants['variant'] {
    switch (c.tone) {
      case 'caution': return 'pending';
      case 'good': return 'resolved';
      case 'muted': return 'outline';
      case 'civic': return 'civic';
      default: return 'brand';
    }
  }

  protected logout(): void {
    this.auth.logout().subscribe();
  }
}
