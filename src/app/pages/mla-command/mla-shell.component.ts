import { injectStaffI18n } from '../../ui/staff/staff.i18n';
import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { RouterLink, RouterOutlet } from '@angular/router';

import { RepresentativeService } from '../../core/representative/representative.service';
import { TenantService } from '../../core/tenant/tenant.service';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { TabNavComponent, type UiTab } from '../../ui/dashboard/tab-nav.component';
import { AsyncComponent } from '../../ui/async.component';
import { EmptyStateComponent } from '../../ui/empty-state.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';

/**
 * MLA Command Centre shell — the authenticated, seat-scoped cockpit mounted at
 * /mla on a constituency portal host. Route guards enforce sign-in + the
 * 'representative' role; this shell additionally checks that the caller's
 * active MLA assignment matches THIS portal's seat (UX only — every /rep/*
 * endpoint independently derives its scope from the assignment server-side).
 */
@Component({
  selector: 'app-mla-shell',
  imports: [
    RouterLink, RouterOutlet, HlmBadge, HlmButton, TabNavComponent, AsyncComponent, EmptyStateComponent,
    DashboardPageComponent, PageHeaderComponent,
  ],
  template: `
    <ui-dashboard-page>
      @if (state() === 'loading') {
        <ui-async state="loading" skeleton="cards" [skeletonRows]="2" />
      } @else if (state() === 'wrong-seat') {
        <ui-empty-state [titleLevel]="1" title="This is not your constituency’s portal"
          [message]="i18n.t('Your MLA workspace is scoped to') + ' ' + mySeatName() + '. ' + i18n.t('This portal serves') + ' ' + tenantName() + '.'">
          <a actions hlmBtn size="sm" href="/rep">{{ i18n.t('Open your workspace on the statewide app') }}</a>
        </ui-empty-state>
      } @else if (state() === 'no-seat') {
        <ui-empty-state [titleLevel]="1" title="MLA access required"
          message="The command centre is available to the seat’s verified MLA office. Sign in with your representative account to continue.">
          <a actions hlmBtn variant="outline" size="sm" routerLink="/">{{ i18n.t('Back to the portal') }}</a>
        </ui-empty-state>
      } @else {
        <ui-page-header class="db-head" [title]="tenantName()">
          <span actions hlmBadge variant="brand">{{ i18n.t('Office view') }}</span>
        </ui-page-header>
        <ui-tab-nav class="db-tabs" [tabs]="tabs()" [ariaLabel]="i18n.t('Command centre navigation')" />
        <router-outlet />
      }
    </ui-dashboard-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .cc-head { padding: 0 0 var(--ds-space-sm); border-bottom: 0; }
    `,
  ],
})
export class MlaShellComponent implements OnInit {
  readonly i18n = injectStaffI18n();
  private readonly rep = inject(RepresentativeService);
  private readonly tenant = inject(TenantService);

  readonly state = signal<'loading' | 'ok' | 'wrong-seat' | 'no-seat'>('loading');
  readonly mySeatName = signal('');

  readonly tabs = computed<UiTab[]>(() => [
    { key: 'overview', label: this.i18n.t('Overview'), link: '/mla', exact: true },
    { key: 'inbox', label: this.i18n.t('Inbox'), link: '/mla/inbox' },
    { key: 'map', label: this.i18n.t('Map'), link: '/mla/map' },
    { key: 'analytics', label: this.i18n.t('Analytics'), link: '/mla/analytics' },
  ]);

  readonly tenantName = computed(() => this.tenant.constituency()?.name ?? '');

  ngOnInit(): void {
    const tenantAcId = this.tenant.constituency()?.id ?? 0;
    this.rep.myAssignments().subscribe({
      next: (r) => {
        const mla = (r.assignments ?? []).filter((a) => a.kind === 'mla');
        if (mla.length === 0) {
          this.state.set('no-seat');
          return;
        }
        const here = mla.find((a) => a.acId === tenantAcId);
        if (!here) {
          this.mySeatName.set(mla[0].acName ?? '');
          this.state.set('wrong-seat');
          return;
        }
        this.state.set('ok');
      },
      error: () => this.state.set('no-seat'),
    });
  }
}
