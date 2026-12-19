import { Component, computed, inject, ChangeDetectionStrategy } from '@angular/core';
import { LucideGauge, LucideInbox, LucideLayoutDashboard, LucideMapPin, LucideMegaphone } from '@lucide/angular';

import { AuthService } from '../../core/auth/auth.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { RepresentativeService } from '../../core/representative/representative.service';
import { TenantService } from '../../core/tenant/tenant.service';
import {
  PortalBrand,
  PortalChip,
  PortalNavItem,
  PortalShellComponent,
} from '../../shared/portal-shell/portal-shell.component';
import { ScopeSwitcherComponent } from '../../shared/scope-switcher/scope-switcher.component';

/**
 * White-label chrome for a per-constituency portal (perambur.nammatn.in). Wraps
 * the shared PortalShellComponent, driving its brand / chips / nav from the
 * resolved TenantService constituency so every MLA gets a focused portal for
 * their seat off the shared backend. Public-facing: no "Citizen view" back-link,
 * sign-out only when a citizen happens to be signed in.
 */
@Component({
  selector: 'app-constituency-portal-shell',
  standalone: true,
  imports: [PortalShellComponent, ScopeSwitcherComponent],
  template: `
    <app-portal-shell
      accent="brand"
      [brand]="brand()"
      [chips]="chips()"
      [navItems]="navItems()"
      citizenLink="none"
      [brandHeading]="false"
      [showSignOut]="auth.isAuthenticated()"
      navLabel="Constituency portal navigation"
    >
      <app-scope-switcher portalScope />
      <a portalNav class="powered" href="https://nammatn.in" target="_blank" rel="noopener">
        {{ i18n.t('Powered by NammaTN') }}
      </a>
    </app-portal-shell>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      /* Pushed to the right edge of the sub-nav — a persistent, subtle white-label credit. */
      .powered {
        margin-left: auto;
        align-self: center;
        padding: 0 0.25rem;
        font-size: 0.72rem;
        font-weight: 600;
        color: var(--text-muted);
        text-decoration: none;
        white-space: nowrap;
      }
      .powered:hover {
        color: var(--text-secondary);
        text-decoration: underline;
      }
    `,
  ],
})
export class ConstituencyPortalShellComponent {
  protected readonly auth = inject(AuthService);
  protected readonly i18n = inject(I18nService);
  protected readonly rep = inject(RepresentativeService);
  private readonly tenant = inject(TenantService);

  private readonly ac = this.tenant.constituency;

  constructor() {
    // Load the signed-in representative's assignments once so the nav can offer
    // the command centre to the seat's own office. Harmless no-op otherwise.
    if (this.auth.isAuthenticated() && this.auth.hasRole('representative')) {
      this.rep.myAssignments().subscribe({ error: () => {} });
    }
  }

  protected readonly brand = computed<PortalBrand>(() => {
    const c = this.ac();
    const party = c?.mla?.party ? ` · ${c.mla.party}` : '';
    const subtitle = c?.mla?.name ? `${c.mla.name}${party}` : this.i18n.t('Assembly Constituency');
    return {
      title: c?.name ?? 'NammaTN',
      subtitle,
      // MLA headshot as the brand mark when available; a location pin otherwise.
      logoSrc: c?.mla?.photoUrl || undefined,
      icon: c?.mla?.photoUrl ? undefined : LucideMapPin,
    };
  });

  protected readonly chips = computed<PortalChip[]>(() => {
    const c = this.ac();
    if (!c) return [];
    const out: PortalChip[] = [];
    if (c.district) out.push({ label: c.district });
    if (c.reservation && c.reservation !== 'GEN') {
      out.push({ label: this.i18n.t(c.reservation === 'SC' ? 'Reserved (SC)' : 'Reserved (ST)'), tone: 'muted' });
    }
    return out;
  });

  protected readonly navItems = computed<PortalNavItem[]>(() => {
    const items: PortalNavItem[] = [
      { label: this.i18n.t('Home'), link: '/', icon: LucideLayoutDashboard, exact: true },
      { label: this.i18n.t('Issues'), link: '/issues', icon: LucideInbox },
      { label: this.i18n.t('Report'), link: '/report', icon: LucideMegaphone },
    ];
    // The seat's own MLA office gets its command centre in the portal nav —
    // invisible to everyone else (the route is guarded regardless).
    const acId = this.ac()?.id;
    if (acId && this.rep.assignments().some((a) => a.kind === 'mla' && a.acId === acId)) {
      items.push({ label: this.i18n.t('Command centre'), link: '/mla', icon: LucideGauge });
    }
    return items;
  });
}
