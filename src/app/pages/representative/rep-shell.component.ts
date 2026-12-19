import { injectStaffI18n } from '../../ui/staff/staff.i18n';
import { computed, Component, OnInit, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { RouterLink, RouterOutlet } from '@angular/router';
import { LucideHouse } from '@lucide/angular';
import { RepresentativeService } from '../../core/representative/representative.service';
import { RepAssignment } from '../../core/representative/representative.models';
import { TenantService } from '../../core/tenant/tenant.service';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { TabNavComponent, type UiTab } from '../../ui/dashboard/tab-nav.component';
import { NoticeComponent } from '../../ui/notice.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';

/** Tabbed workspace for an elected representative (MLA / MP). */
@Component({
  selector: 'app-rep-shell',
  imports: [
    RouterLink, RouterOutlet, LucideHouse, HlmBadge, HlmButton, TabNavComponent, NoticeComponent, DashboardPageComponent,
    PageHeaderComponent,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [title]="i18n.t('My Constituency')"
        [description]="i18n.t('Issues your constituents have reported — and where you can respond.')">
        @if (assignments().length) {
          <div meta class="rep-seats">
            @for (a of assignments(); track a.id) {
              <span hlmBadge variant="civic">{{ a.kind === 'mla' ? 'MLA' : 'MP' }} · {{ a.kind === 'mla' ? a.acName : a.pcName }}</span>
            }
          </div>
        }
        <a actions hlmBtn variant="outline" size="sm" class="db-link" routerLink="/">
          <svg lucideHouse class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Citizen view') }}
        </a>
      </ui-page-header>


      <ui-tab-nav class="db-tabs" [tabs]="tabs()" [ariaLabel]="i18n.t('My Constituency')" />

      @if (commandCentreUrl(); as ccUrl) {
        <ui-notice class="db-notice" tone="brand" [title]="i18n.t('Your constituency portal is live.')">
          {{ i18n.t('Open your MLA Command Centre on your seat’s own portal') }}
          <a actions hlmBtn size="sm" [href]="ccUrl">{{ i18n.t('Open command centre') }} →</a>
        </ui-notice>
      }

      <router-outlet />
    </ui-dashboard-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .rep-head { padding: 0 0 var(--ds-space-sm); border-bottom: 0; }
      .rep-seats { display: flex; gap: var(--ds-space-2xs); flex-wrap: wrap; margin-top: var(--ds-space-xs); }
    `
  ]
})
export class RepShellComponent implements OnInit {
  private readonly rep = inject(RepresentativeService);
  private readonly tenant = inject(TenantService);
  readonly i18n = injectStaffI18n();
  readonly assignments = signal<RepAssignment[]>([]);
  readonly tabs = computed<UiTab[]>(() => [
    { key: 'queue', label: this.i18n.t('Issues'), link: '/rep/queue' },
    { key: 'overview', label: this.i18n.t('Overview'), link: '/rep/overview' },
  ]);

  /** Absolute /mla URL on the rep's own live portal host, '' when none is live. */
  readonly commandCentreUrl = signal('');

  ngOnInit(): void {
    this.rep.myAssignments().subscribe({
      next: (r) => {
        const assignments = r.assignments ?? [];
        this.assignments.set(assignments);
        const mla = assignments.find((a) => a.kind === 'mla');
        if (!mla?.acName) return;
        // Offer the branded cockpit when the seat's public portal is enabled.
        this.tenant.listEnabledPortals().subscribe({
          next: (portals) => {
            const mine = portals.find((p) => p.name === mla.acName);
            if (!mine) return;
            const u = new URL(this.tenant.portalUrl(mine.slug));
            u.pathname = '/mla';
            this.commandCentreUrl.set(u.toString());
          },
          error: () => {},
        });
      },
      error: () => {}
    });
  }
}
