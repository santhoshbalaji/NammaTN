import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { LucideExternalLink, LucideMapPin, LucideSearch, LucideUserRound } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';

import { AdminPortalItem, ConstituencyPortalAdminService } from '../../core/admin/constituency-portal-admin.service';
import { injectAdminI18n } from './admin.i18n';
import { MetaService } from '../../core/meta/meta.service';
import { TenantService } from '../../core/tenant/tenant.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { InputDirective } from '../../ui/input.directive';
import { ListCardComponent } from '../../ui/list-card.component';
import { matchesQuery, pageSlice, urlListState } from '../../ui/list-query';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PagerComponent } from '../../ui/pager.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { SwitchComponent } from '../../ui/switch.component';
import { ToastService } from '../../ui/toast.service';
import { AdminNavComponent } from './admin-nav.component';

const PAGE_SIZES = [20, 50, 100] as const;

/**
 * Admin page: enable/disable each of the 234 constituency subdomain portals for a
 * staged MLA rollout. Portals are opt-in (off by default); flipping a switch calls
 * PUT /admin/constituency-portals/{acNumber}. Admin-role gated at the route.
 * Search, the Live/Off filter and the page live in the URL.
 */
@Component({
  selector: 'app-admin-constituency-portals',
  standalone: true,
  imports: [
    DashboardPageComponent, PageHeaderComponent, AdminNavComponent, AsyncComponent, ListCardComponent, PagerComponent,
    StatTileComponent, FilterChipsComponent, InputDirective, SwitchComponent, HlmBadge,
    LucideExternalLink, LucideMapPin, LucideSearch, LucideUserRound,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [bordered]="false" [title]="i18n.t('Constituency portals')"
        [description]="i18n.t('Turn on a constituency’s MLA portal (perambur.nammatn.in). Off by default — enable the seats you’re rolling out.')" />
      <app-admin-nav active="portals" />

      <div class="acp-tiles">
        <ui-stat-tile [value]="enabledCount()" [label]="i18n.t('Live portals')" [loading]="loading()" />
        <ui-stat-tile [value]="items().length - enabledCount()" [label]="i18n.t('Off')" [loading]="loading()" />
        <ui-stat-tile [value]="items().length" [label]="i18n.t('Constituencies')" [loading]="loading()" />
      </div>

      <div class="acp-tools">
        <label class="acp-search">
          <span class="sr-only">{{ i18n.t('Search constituencies') }}</span>
          <svg lucideSearch class="acp-search-ico" aria-hidden="true"></svg>
          <input hlmInput type="search" class="acp-search-input" [value]="list.get('q')"
            (input)="list.setFilters({ q: $any($event.target).value }, { replace: true })"
            [placeholder]="i18n.t('Search constituency, district or MLA…')" />
        </label>
        <ui-filter-chips controlled [options]="stateChips()" [value]="list.get('state') || 'all'"
          [ariaLabel]="i18n.t('Filter by portal state')" (picked)="list.setFilters({ state: $event === 'all' ? '' : $event })" />
      </div>

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="5"
        [emptyText]="i18n.t('No constituencies match your search.')"
        [errorText]="i18n.t('Could not load constituency portals.')" (retry)="load()">
        <ul class="acp-list">
          @for (p of view().items; track p.acNumber) {
            <li>
              <ui-list-card dense asideCompact [title]="p.name" [highlight]="p.enabled">
                <ng-container badges>
                  @if (p.enabled) { <span hlmBadge variant="resolved">{{ i18n.t('Live') }}</span> }
                  @else { <span hlmBadge variant="outline">{{ i18n.t('Off') }}</span> }
                  <span hlmBadge variant="outline">AC {{ p.acNumber }}</span>
                </ng-container>
                <ng-container meta>
                  <a class="acp-link" [href]="portalUrl(p.slug)" target="_blank" rel="noopener"
                    [attr.aria-label]="i18n.t('Open portal') + ' ' + p.name">
                    {{ p.slug }}.nammatn.in <svg lucideExternalLink aria-hidden="true"></svg>
                  </a>
                  @if (p.district) { <span><svg lucideMapPin aria-hidden="true"></svg>{{ p.district }}</span> }
                  @if (p.mlaName) { <span><svg lucideUserRound aria-hidden="true"></svg>{{ p.mlaName }}@if (p.mlaParty) { · {{ p.mlaParty }} }</span> }
                  <span>{{ p.issueTotal }} {{ p.issueTotal === 1 ? i18n.t('report') : i18n.t('reports') }}</span>
                </ng-container>
                <div aside>
                  <ui-switch [checked]="p.enabled" [disabled]="busy().has(p.acNumber)"
                    (checkedChange)="setEnabled(p, $event)" [ariaLabel]="i18n.t('Portal for') + ' ' + p.name" />
                </div>
              </ui-list-card>
            </li>
          }
        </ul>
      </ui-async>

      @if (state() === 'ready' && view().pageCount > 1) {
        <ui-pager [page]="view().page" [lastPage]="view().pageCount" [hasMore]="view().page < view().pageCount"
          [pageSize]="list.pageSize()" [pageSizes]="pageSizes" [sizeLabel]="i18n.t('Constituencies per page')"
          (first)="list.go(1)" (prev)="list.go(view().page - 1)" (next)="list.go(view().page + 1)"
          (last)="list.go(view().pageCount)" (pageSizeChange)="list.setPageSize($event)" />
      }
    </ui-dashboard-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .page-head { padding: 0; }
      .acp-tiles { display: flex; gap: var(--ds-space-xs); flex-wrap: wrap; }
      .acp-tools { display: flex; flex-direction: column; gap: var(--ds-space-sm); min-width: 0; }
      .acp-search { position: relative; display: block; }
      .acp-search-ico {
        position: absolute; left: var(--ds-space-sm); top: 50%; transform: translateY(-50%);
        width: 1rem; height: 1rem; color: var(--text-muted); pointer-events: none;
      }
      .acp-search-input { padding-left: calc(var(--ds-space-sm) * 2 + 1rem); }
      .acp-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-xs); }
      .acp-link { position: relative; z-index: 2; color: var(--text-brand); font-weight: 600; text-decoration: none; }
      .acp-link:hover { text-decoration: underline; }
      .acp-link:focus-visible { outline: 2px solid var(--brand); outline-offset: 2px; border-radius: var(--ds-radius-sm); }
    `,
  ],
})
export class AdminConstituencyPortalsComponent implements OnInit {
  readonly i18n = injectAdminI18n();
  private readonly api = inject(ConstituencyPortalAdminService);
  private readonly tenant = inject(TenantService);
  private readonly meta = inject(MetaService);
  private readonly toast = inject(ToastService);

  readonly items = signal<AdminPortalItem[]>([]);
  readonly loading = signal(true);
  readonly failed = signal(false);
  readonly busy = signal<Set<number>>(new Set());
  readonly pageSizes = PAGE_SIZES;
  readonly list = urlListState({ q: '', state: '' }, { pageSize: 20, pageSizes: PAGE_SIZES });

  readonly enabledCount = computed(() => this.items().filter((p) => p.enabled).length);

  readonly stateChips = computed<FilterChipOption[]>(() => [
    { value: 'all', label: this.i18n.t('All'), count: this.items().length },
    { value: 'live', label: this.i18n.t('Live'), count: this.enabledCount() },
    { value: 'off', label: this.i18n.t('Off'), count: this.items().length - this.enabledCount() },
  ]);

  readonly filtered = computed(() => {
    const { q, state } = this.list.filters();
    return this.items().filter(
      (p) =>
        (!state || (state === 'live') === p.enabled) &&
        matchesQuery(q, p.name, p.district, p.mlaName, String(p.acNumber)),
    );
  });
  readonly view = computed(() => pageSlice(this.filtered(), this.list.page(), this.list.pageSize()));

  readonly state = computed<AsyncState>(() =>
    this.loading() ? 'loading' : this.failed() ? 'error' : this.view().total === 0 ? 'empty' : 'ready',
  );

  ngOnInit(): void {
    this.meta.set({ title: 'Constituency portals', description: 'Admin — enable/disable constituency portals.', url: '/admin/constituency-portals' });
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.failed.set(false);
    this.api.list().subscribe({
      next: (list) => {
        this.items.set(list);
        this.loading.set(false);
      },
      error: () => {
        this.failed.set(true);
        this.loading.set(false);
      },
    });
  }

  portalUrl(slug: string): string {
    return this.tenant.portalUrl(slug);
  }

  setEnabled(p: AdminPortalItem, enabled: boolean): void {
    this.busy.update((s) => new Set(s).add(p.acNumber));
    this.api.setEnabled(p.acNumber, enabled).subscribe({
      next: () => {
        this.items.update((list) => list.map((it) => (it.acNumber === p.acNumber ? { ...it, enabled } : it)));
        this.clearBusy(p.acNumber);
        this.toast.success(`${p.name}: ${enabled ? this.i18n.t('portal is live') : this.i18n.t('portal turned off')}`);
      },
      error: () => {
        this.clearBusy(p.acNumber);
        this.toast.error(this.i18n.t('Could not update this portal. Please try again.'));
      },
    });
  }

  private clearBusy(acNumber: number): void {
    this.busy.update((s) => {
      const n = new Set(s);
      n.delete(acNumber);
      return n;
    });
  }
}
