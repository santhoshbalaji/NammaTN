import { injectStaffI18n } from '../../ui/staff/staff.i18n';
import { Component, OnInit, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { RouterLink } from '@angular/router';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { CmService, CMOverview } from '../../core/cm/cm.service';
import { AsyncComponent } from '../../ui/async.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';

@Component({
  selector: 'app-cm-dashboard',
  imports: [HlmBadge, AsyncComponent, ListCardComponent, DashboardPageComponent, PageHeaderComponent, PanelComponent, StatTileComponent],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [title]="i18n.t('Governance dashboard')"
        [description]="i18n.t('Deeper budget variance, fiscal ratios and service health. Not shown on the public dashboard.')" />

      <ui-async [state]="loading() ? 'loading' : error() ? 'error' : 'ready'" skeleton="cards" [skeletonRows]="3" [errorText]="error()" (retry)="load()">
        @if (data(); as d) {
          <div class="cm-stack">
            <ui-panel plain [title]="i18n.t('Fiscal position')" [level]="2">
              <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('Fiscal position')">
                <ui-stat-tile role="listitem" wrap [value]="formatCr(d.fiscal.fiscalDeficit)" [label]="i18n.t('Fiscal deficit')"
                  [hint]="d.fiscal.fiscalDeficitToGsdpPct.toFixed(1) + '% ' + i18n.t('of GSDP')" />
                <ui-stat-tile role="listitem" wrap [value]="formatCr(d.fiscal.revenueDeficit)" [label]="i18n.t('Revenue deficit')" />
                <ui-stat-tile role="listitem" wrap [value]="formatCr(d.fiscal.outstandingDebt)" [label]="i18n.t('Outstanding debt')"
                  [hint]="d.fiscal.debtToGsdpPct.toFixed(1) + '% ' + i18n.t('of GSDP')" />
                <ui-stat-tile role="listitem" wrap [value]="d.fiscal.utilisation.toFixed(0) + '%'" [label]="i18n.t('Budget utilisation')"
                  [hint]="formatCr(d.fiscal.consolidatedSpent) + ' ' + i18n.t('spent')" />
              </div>
            </ui-panel>

            <ui-panel plain [title]="i18n.t('Right-to-Service health')" [level]="2">
              <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('Right-to-Service health')">
                <ui-stat-tile role="listitem" wrap [value]="d.sla.total" [label]="i18n.t('Total grievances')" />
                <ui-stat-tile role="listitem" wrap tone="critical" [value]="d.sla.breached" [label]="i18n.t('SLA breached')" />
                <ui-stat-tile role="listitem" wrap tone="resolved" [value]="d.sla.resolved" [label]="i18n.t('Resolved')" />
                <ui-stat-tile role="listitem" wrap [value]="d.sla.avgRating ? d.sla.avgRating.toFixed(1) : '—'" [label]="i18n.t('Avg citizen rating')" />
              </div>
            </ui-panel>

            <ui-panel plain [title]="i18n.t('Budget laggards · lowest utilisation')" [level]="2">
              <ul class="cm-list">
                @for (l of d.laggards; track l.departmentSlug) {
                  <li>
                    <ui-list-card dense asideCompact [title]="l.departmentName" link="/announcements" [queryParams]="{ department: l.departmentSlug }">
                      <ng-container meta><span>{{ formatCr(l.spentToDate) }} / {{ formatCr(l.allocated) }}</span></ng-container>
                      <div aside><span hlmBadge [variant]="flagVariant(l.flag)">{{ l.utilisation.toFixed(0) }}%</span></div>
                    </ui-list-card>
                  </li>
                }
              </ul>
            </ui-panel>
          </div>
        }
      </ui-async>
    </ui-dashboard-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .page-head { padding: 0 0 var(--ds-space-md); }
    .cm-stack { display: flex; flex-direction: column; gap: var(--ds-space-lg); }
    .cm-tiles { display: grid; gap: var(--ds-space-xs); grid-template-columns: repeat(auto-fit, minmax(min(10rem, 100%), 1fr)); }
    @media (max-width: 30rem) { .cm-tiles { grid-template-columns: 1fr 1fr; } }
    .cm-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-xs); }
  `],
})
export class CmDashboardComponent implements OnInit {
  readonly i18n = injectStaffI18n();
  private readonly service = inject(CmService);

  loading = signal(true);
  error = signal('');
  data = signal<CMOverview | null>(null);

  ngOnInit(): void {
    this.load();
  }

  flagVariant(flag: string): BadgeVariants['variant'] {
    return flag === 'overspend' ? 'critical' : flag === 'underspend' ? 'pending' : 'resolved';
  }

  load(): void {
    this.loading.set(true);
    this.error.set('');
    this.service.overview().subscribe({
      next: (d) => {
        this.data.set(d);
        this.loading.set(false);
      },
      error: () => {
        this.error.set(this.i18n.t('Could not load the CM dashboard.'));
        this.loading.set(false);
      },
    });
  }

  formatCr(v: number | null | undefined): string {
    if (v == null) return '—';
    if (Math.abs(v) >= 100000) return '₹' + (v / 100000).toFixed(2) + ' L cr';
    return '₹' + Math.round(v).toLocaleString('en-IN') + ' cr';
  }
}
