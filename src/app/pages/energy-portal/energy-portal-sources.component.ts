import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { HttpErrorResponse } from '@angular/common/http';
import { LucideArrowUpRight, LucideRefreshCw } from '@lucide/angular';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { injectStaffI18n } from '../../ui/staff/staff.i18n';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { ToastService } from '../../ui/toast.service';
import { EnergyPortalService } from './energy-portal.service';
import type { EnergySourceErrorKind, EnergySourceHealth, EnergySourceHealthReport, EnergySourceHealthStatus } from './energy-portal.models';

const STATUS: Record<EnergySourceHealthStatus, { label: string; variant: BadgeVariants['variant'] }> = {
  ok: { label: 'Up to date', variant: 'resolved' },
  late: { label: 'Behind', variant: 'pending' },
  failing: { label: 'Last refresh failed', variant: 'critical' },
  due: { label: 'New edition to check', variant: 'pending' },
  nodata: { label: 'No figures yet', variant: 'outline' },
};

/** What went wrong, in plain words (the technical text is shown below it). */
const ERROR_TEXT: Record<EnergySourceErrorKind, string> = {
  timeout: "The publisher's website did not answer in time. This is usually temporary.",
  unreachable: "We could not connect to the publisher's website. It may be down.",
  not_published: 'The report for the newest period is not on the website yet, or its address changed.',
  not_report: 'The website sent back a web page instead of the report. The site may be down or the report moved.',
  layout: 'The report was downloaded but its layout has changed, so the figures could not be read. A developer needs to look at it.',
  site_error: "The publisher's website reported an error on its side.",
  other: 'The refresh failed for an unexpected reason.',
};

/**
 * Energy portal — Data sources (`/energy-portal/sources`): whether each
 * official source behind the public Power & energy page is up to date. The
 * automatic feeds (Grid-India daily supply, CEA capacity) show their last
 * refresh, any error in plain words and a "Refresh now" button (ministry
 * tier). Figures reviewed by hand show when to look for the next edition.
 */
@Component({
  selector: 'app-energy-portal-sources',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    DashboardPageComponent, PageHeaderComponent, AsyncComponent, PanelComponent, ListCardComponent, NoticeComponent, StatTileComponent,
    HlmBadge, HlmButton, LucideArrowUpRight, LucideRefreshCw,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [level]="2" [title]="i18n.t('Data sources')"
        [description]="i18n.t('Whether each official source behind the public Power and energy page is up to date. Automatic sources are checked every 6 hours; the others are added by hand after each new edition is checked.')" />

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="3" [errorText]="i18n.t('Could not load the data sources.')" (retry)="load()">
        @if (report(); as r) {
          <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('Data sources')">
            <ui-stat-tile role="listitem" wrap tone="resolved" [value]="counts().ok" [label]="i18n.t('Up to date')" />
            <ui-stat-tile role="listitem" wrap [tone]="counts().attention ? 'critical' : 'default'" [value]="counts().attention" [label]="i18n.t('Need attention')" />
            <ui-stat-tile role="listitem" wrap [tone]="counts().due ? 'pending' : 'default'" [value]="counts().due" [label]="i18n.t('New edition to check')" />
          </div>

          @if (counts().attention) {
            <ui-notice tone="critical">{{ i18n.t('The public page keeps showing the last good figures, with their date, until a refresh succeeds.') }}</ui-notice>
          }

          <ui-panel [title]="i18n.t('Updated automatically')" [count]="automatic().length"
            [description]="i18n.t('Downloaded from the publisher and checked before anything is stored.')">
            <ul class="eps-list">
              @for (s of automatic(); track s.key) {
                <li>
                  <ui-list-card [level]="3" [title]="s.name">
                    <ng-container badges>
                      <span hlmBadge [variant]="statusVariant(s.status)">{{ i18n.t(statusLabel(s.status)) }}</span>
                      <span hlmBadge variant="outline">{{ i18n.t(cadenceLabel(s.cadence)) }}</span>
                    </ng-container>
                    <p class="eps-muted">{{ s.publisher }}</p>
                    <dl class="eps-facts">
                      <div><dt>{{ i18n.t('Figures up to') }}</dt><dd>{{ s.dataAsOf ? day(s.dataAsOf) : '—' }}</dd></div>
                      @if (s.expectedAsOf) { <div><dt>{{ i18n.t('Expected by now') }}</dt><dd>{{ day(s.expectedAsOf) }}</dd></div> }
                      <div><dt>{{ i18n.t('Last checked') }}</dt><dd>{{ s.lastAttemptAt ? when(s.lastAttemptAt) : i18n.t('Not checked yet') }}</dd></div>
                      <div><dt>{{ i18n.t('Last successful refresh') }}</dt><dd>{{ s.lastSuccessAt ? when(s.lastSuccessAt) : '—' }}</dd></div>
                      @if (s.nextRefreshAt) { <div><dt>{{ i18n.t('Next automatic check') }}</dt><dd>{{ when(s.nextRefreshAt) }}</dd></div> }
                    </dl>
                    @if (s.errorKind) {
                      <ui-notice tone="critical" [title]="i18n.t('What went wrong')">
                        {{ i18n.t(errorText(s.errorKind)) }}
                        @if (s.errorDetail) { <span class="eps-detail">{{ i18n.t('Technical detail') }}: {{ s.errorDetail }}</span> }
                      </ui-notice>
                    } @else if (s.status === 'late') {
                      <ui-notice tone="warn">{{ i18n.t('The refresh ran without errors but the newest figures are not stored yet. The publisher may be late; try Refresh now later.') }}</ui-notice>
                    }
                    <ng-container meta>
                      <span>{{ i18n.tf('{n} figures stored', { n: s.values }) }}</span>
                      <a class="eps-link" [href]="s.url" target="_blank" rel="noopener">{{ i18n.t("Publisher's page") }} <svg lucideArrowUpRight class="h-3 w-3" aria-hidden="true"></svg></a>
                    </ng-container>
                    @if (r.canRefresh) {
                      <div class="eps-actions">
                        <button hlmBtn variant="outline" size="sm" type="button" (click)="refresh(s)" [disabled]="refreshing() !== null">
                          <svg lucideRefreshCw class="h-4 w-4" aria-hidden="true"></svg>
                          {{ refreshing() === s.key ? i18n.t('Refreshing…') : i18n.t('Refresh now') }}
                        </button>
                      </div>
                    }
                  </ui-list-card>
                </li>
              }
            </ul>
          </ui-panel>

          <ui-panel [title]="i18n.t('Reviewed by hand')" [count]="reviewed().length"
            [description]="i18n.t('Published as reports or answers in Parliament. Each new edition is checked against the document before it is added.')">
            <ul class="eps-list">
              @for (s of reviewed(); track s.key) {
                <li>
                  <ui-list-card [level]="3" [title]="s.name">
                    <ng-container badges>
                      <span hlmBadge [variant]="statusVariant(s.status)">{{ i18n.t(statusLabel(s.status)) }}</span>
                      <span hlmBadge variant="outline">{{ i18n.t(cadenceLabel(s.cadence)) }}</span>
                    </ng-container>
                    <p class="eps-muted">{{ s.publisher }}</p>
                    <dl class="eps-facts">
                      <div><dt>{{ i18n.t('Figures for') }}</dt><dd>{{ s.dataAsOf ? day(s.dataAsOf) : '—' }}</dd></div>
                      @if (s.nextCheck) { <div><dt>{{ i18n.t('Look for the next edition from') }}</dt><dd>{{ day(s.nextCheck) }}</dd></div> }
                      @if (s.lastChangedAt) { <div><dt>{{ i18n.t('Figures last changed') }}</dt><dd>{{ when(s.lastChangedAt) }}</dd></div> }
                    </dl>
                    @if (s.status === 'due') {
                      <ui-notice tone="warn">{{ i18n.t('A newer edition may be out. Check the source; if it is, send the document to the site admin so the new figures can be checked and added.') }}</ui-notice>
                    }
                    <ng-container meta>
                      <span>{{ i18n.tf('{n} figures stored', { n: s.values }) }}</span>
                      <a class="eps-link" [href]="s.url" target="_blank" rel="noopener">{{ i18n.t('Source document') }} <svg lucideArrowUpRight class="h-3 w-3" aria-hidden="true"></svg></a>
                    </ng-container>
                  </ui-list-card>
                </li>
              }
            </ul>
          </ui-panel>
          <p class="eps-muted">{{ i18n.tf('Status as of {when}', { when: when(r.checkedAt) }) }}</p>
        }
      </ui-async>
    </ui-dashboard-page>
  `,
  styles: `
    .eps-list { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--ds-space-sm, 0.75rem); }
    .eps-muted { margin: 0; color: var(--text-muted); font-size: var(--ds-text-meta, 0.8125rem); }
    .eps-facts { display: grid; grid-template-columns: repeat(auto-fit, minmax(11rem, 1fr)); gap: 0.5rem 1rem; margin: 0.5rem 0; }
    .eps-facts div { display: grid; gap: 0.125rem; }
    .eps-facts dt { color: var(--text-muted); font-size: var(--ds-text-micro, 0.75rem); }
    .eps-facts dd { margin: 0; font-weight: 600; font-variant-numeric: tabular-nums; }
    .eps-detail { display: block; margin-top: 0.25rem; color: var(--text-muted); font-size: var(--ds-text-micro, 0.75rem); overflow-wrap: anywhere; }
    .eps-link { color: var(--text-brand); display: inline-flex; align-items: center; gap: 0.25rem; }
    .eps-actions { margin-top: 0.5rem; }
  `,
})
export class EnergyPortalSourcesComponent {
  readonly i18n = injectStaffI18n();
  private readonly service = inject(EnergyPortalService);
  private readonly toast = inject(ToastService);

  readonly report = signal<EnergySourceHealthReport | null>(null);
  readonly state = signal<AsyncState>('loading');
  readonly refreshing = signal<string | null>(null);

  readonly automatic = computed(() => (this.report()?.sources ?? []).filter((s) => s.automatic));
  readonly reviewed = computed(() => (this.report()?.sources ?? []).filter((s) => !s.automatic));
  readonly counts = computed(() => {
    const all = this.report()?.sources ?? [];
    return {
      ok: all.filter((s) => s.status === 'ok').length,
      attention: all.filter((s) => s.status === 'failing' || s.status === 'late' || s.status === 'nodata').length,
      due: all.filter((s) => s.status === 'due').length,
    };
  });

  constructor() {
    this.load();
  }

  load(): void {
    this.state.set('loading');
    this.service.sources().subscribe({
      next: (r) => {
        this.report.set(r);
        this.state.set(r.sources.length ? 'ready' : 'empty');
      },
      error: () => this.state.set('error'),
    });
  }

  refresh(s: EnergySourceHealth): void {
    this.refreshing.set(s.key);
    this.service.refreshSource(s.key).subscribe({
      next: (res) => {
        this.refreshing.set(null);
        this.replace(res.source);
        if (res.ok) this.toast.success(this.i18n.t('Refreshed. The figures are up to date with the publisher.'));
        else this.toast.error(this.i18n.t('The refresh failed. See what went wrong on the card.'));
      },
      error: (e: HttpErrorResponse) => {
        this.refreshing.set(null);
        const msg = e.status === 429 ? 'This source was checked less than two minutes ago. Try again shortly.'
          : e.status === 409 ? 'A refresh is already running. Try again in a minute.'
          : e.status === 403 ? 'Only the ministry tier can refresh sources.'
          : 'Could not refresh this source.';
        this.toast.error(this.i18n.t(msg));
      },
    });
  }

  private replace(updated: EnergySourceHealth): void {
    const r = this.report();
    if (!r) return;
    this.report.set({ ...r, sources: r.sources.map((s) => (s.key === updated.key ? updated : s)) });
  }

  statusLabel(s: EnergySourceHealthStatus): string {
    return STATUS[s]?.label ?? s;
  }

  statusVariant(s: EnergySourceHealthStatus): BadgeVariants['variant'] {
    return STATUS[s]?.variant ?? 'outline';
  }

  errorText(k: EnergySourceErrorKind): string {
    return ERROR_TEXT[k] ?? ERROR_TEXT.other;
  }

  /** "annual (reviewed)" → "Every year", for the badge. */
  cadenceLabel(c: string): string {
    if (c.startsWith('daily')) return 'Every day';
    if (c.startsWith('monthly')) return 'Every month';
    if (c.startsWith('annual')) return 'Every year';
    return 'When published';
  }

  private locale(): string {
    return this.i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN';
  }

  day(iso: string): string {
    return new Intl.DateTimeFormat(this.locale(), { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' }).format(new Date(iso));
  }

  when(iso: string): string {
    return new Intl.DateTimeFormat(this.locale(), { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' }).format(new Date(iso));
  }
}
