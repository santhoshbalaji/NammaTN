import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { DecimalPipe } from '@angular/common';
import { PoliceService } from '../../core/police/police.service';
import { AuthService } from '../../core/auth/auth.service';
import { PoliceAssignment, PoliceBreakdownRow, PoliceInsights } from '../../core/police/police.models';
import { IssueSummary } from '../../core/issues/issue.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { BarListComponent, BarListRow } from '../../shared/charts/bar-list.component';

/** Format minutes → "Xh Ym" or "X min" (null → "—"). */
function fmtMinutes(mins: number | null | undefined): string {
  if (mins == null) return '—';
  const m = Math.round(mins);
  if (m < 60) return `${m} min`;
  const h = Math.floor(m / 60);
  const rem = m % 60;
  return rem === 0 ? `${h}h` : `${h}h ${rem}m`;
}

/** Format hours → human-readable string (null → "—"). */
function fmtHours(hours: number | null | undefined): string {
  if (hours == null) return '—';
  const h = Math.round(hours * 10) / 10;
  if (h < 24) return `${h}h`;
  const days = Math.round((h / 24) * 10) / 10;
  return `${days}d`;
}

/**
 * Scope-adaptive home dashboard for the Police Operations Portal.
 *
 * Grid-dense layout — same data, far less scrolling:
 *   1. Greeting (compact, less padding)
 *   2. Headline KPIs (5 stat-tiles in a row)
 *   3. Breakdowns grid — 4 cards side-by-side:
 *        Police action status · Community verification · Severity · By category
 *   4. Performance grid — Wing + District tables side-by-side
 */
@Component({
  selector: 'app-police-portal-home',
  imports: [
    DecimalPipe, BarListComponent, DataTableComponent, DataTableCellDirective, DashboardPageComponent, PageHeaderComponent,
    PanelComponent, StatTileComponent,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [level]="2" [title]="greetingHeading()" [description]="greetingSub()" />

      <!-- ── Headline KPIs ── -->
      <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('Key performance indicators')">
        @if (insights(); as ins) {
          <ui-stat-tile role="listitem" wrap [value]="ins.total" [label]="i18n.t('Total routed')" />
          <ui-stat-tile role="listitem" wrap [value]="ins.open" [label]="i18n.t('Open')" tone="pending" />
          <ui-stat-tile role="listitem" wrap [value]="(ins.resolvedRate | number: '1.1-1') + '%'" [label]="i18n.t('Resolution rate')" />
          <ui-stat-tile role="listitem" wrap [value]="fmtMinutes(ins.avgResponseMinutes)" [label]="i18n.t('Avg response')" />
          <ui-stat-tile role="listitem" wrap [value]="fmtHours(ins.avgResolutionHours)" [label]="i18n.t('Avg resolution')" />
        } @else if (insightsLoading()) {
          @for (_ of [1, 2, 3, 4, 5]; track $index) { <ui-stat-tile wrap role="listitem" loading /> }
        }
      </div>

      @if (insights(); as ins) {
        <!-- ── Breakdowns ── -->
        <div class="ph-grid">
          <ui-panel [title]="i18n.t('Police action status')" [description]="i18n.t('Police desk track — separate from community verification.')">
            <dl class="ph-kv">
              <div><dt data-tone="reported">{{ i18n.t('New') }}</dt><dd>{{ ins.byStatus.new }}</dd></div>
              <div><dt data-tone="pending">{{ i18n.t('Acknowledged') }}</dt><dd>{{ ins.byStatus.acknowledged }}</dd></div>
              <div><dt data-tone="fix">{{ i18n.t('In progress') }}</dt><dd>{{ ins.byStatus.inProgress }}</dd></div>
              <div><dt data-tone="verified">{{ i18n.t('Action taken') }}</dt><dd>{{ ins.byStatus.actionTaken }}</dd></div>
              <div><dt data-tone="resolved">{{ i18n.t('Resolved') }}</dt><dd>{{ ins.byStatus.resolved }}</dd></div>
            </dl>
          </ui-panel>

          @if (summary(); as s) {
            <ui-panel [title]="i18n.t('Community verification')" [description]="i18n.t('Resolved here = community-confirmed fix, not police action.')">
              <dl class="ph-kv">
                <div><dt data-tone="pending">{{ i18n.t('Unverified') }}</dt><dd>{{ s.unverified }}</dd></div>
                <div><dt data-tone="verified">{{ i18n.t('Verified') }}</dt><dd>{{ s.verified }}</dd></div>
                <div><dt data-tone="fix">{{ i18n.t('Fix reported') }}</dt><dd>{{ s.fixPending }}</dd></div>
                <div><dt data-tone="resolved">{{ i18n.t('Resolved') }}</dt><dd>{{ s.resolved }}</dd></div>
                <div><dt data-tone="disputed">{{ i18n.t('Disputed') }}</dt><dd>{{ s.disputed }}</dd></div>
              </dl>
            </ui-panel>
          }

          <ui-panel [title]="i18n.t('Severity')">
            <dl class="ph-kv">
              <div><dt data-tone="critical">{{ i18n.t('Critical') }}</dt><dd>{{ ins.bySeverity.critical ?? 0 }}</dd></div>
              <div><dt data-tone="disputed">{{ i18n.t('High') }}</dt><dd>{{ ins.bySeverity.high ?? 0 }}</dd></div>
              <div><dt data-tone="pending">{{ i18n.t('Medium') }}</dt><dd>{{ ins.bySeverity.medium ?? 0 }}</dd></div>
              <div><dt data-tone="resolved">{{ i18n.t('Low') }}</dt><dd>{{ ins.bySeverity.low ?? 0 }}</dd></div>
            </dl>
          </ui-panel>

          @if (ins.byCategory.length) {
            <ui-panel class="ph-wide" [title]="i18n.t('By category')">
              <app-bar-list [rows]="categoryBars()" colorVar="--brand" />
            </ui-panel>
          }
        </div>

        <!-- ── Performance (Wing + District) ── -->
        <div class="ph-perf">
          @if (ins.byWing.length) {
            <ui-panel plain [title]="i18n.t('Wing performance')">
              <ui-data-table [columns]="wingColumns()" [rows]="ins.byWing" [rowKey]="rowKey" [pageSize]="10" [pageSizes]="[10, 25, 50]"
                [caption]="i18n.t('Wing performance')" [sort]="{ key: 'total', dir: 'desc' }">
                <ng-template uiCell="name" let-r><span class="ph-strong">{{ r.name }}</span></ng-template>
                <ng-template uiCell="resolvedRate" let-r>
                  <span class="ph-rate"><strong>{{ r.resolvedRate | number: '1.1-1' }}%</strong>
                    <span class="ph-track" aria-hidden="true"><span class="ph-fill" [style.width.%]="r.resolvedRate"></span></span></span>
                </ng-template>
              </ui-data-table>
            </ui-panel>
          }
          @if (ins.byDistrict.length) {
            <ui-panel plain [title]="i18n.t('District performance')">
              <ui-data-table [columns]="districtColumns()" [rows]="ins.byDistrict" [rowKey]="rowKey" [pageSize]="10" [pageSizes]="[10, 25, 50]"
                [caption]="i18n.t('District performance')" [sort]="{ key: 'total', dir: 'desc' }">
                <ng-template uiCell="name" let-r><span class="ph-strong">{{ r.name }}</span></ng-template>
                <ng-template uiCell="resolvedRate" let-r>
                  <span class="ph-rate"><strong>{{ r.resolvedRate | number: '1.1-1' }}%</strong>
                    <span class="ph-track" aria-hidden="true"><span class="ph-fill" [style.width.%]="r.resolvedRate"></span></span></span>
                </ng-template>
              </ui-data-table>
            </ui-panel>
          }
        </div>
      }
    </ui-dashboard-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .page-head { padding: 0 0 var(--ds-space-md); }
      .ph-tiles { display: grid; gap: var(--ds-space-xs); grid-template-columns: repeat(auto-fit, minmax(min(9rem, 100%), 1fr)); }
      @media (max-width: 30rem) { .ph-tiles { grid-template-columns: 1fr 1fr; } }
      .ph-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(15rem, 100%), 1fr)); gap: var(--ds-space-md); align-items: stretch; }
      .ph-wide { grid-column: span 2; }
      @media (max-width: 720px) { .ph-wide { grid-column: auto; } }
      .ph-kv { display: flex; flex-direction: column; margin: 0; }
      .ph-kv > div { display: flex; align-items: center; justify-content: space-between; gap: var(--ds-space-sm); padding: var(--ds-space-2xs) 0; border-top: 1px solid var(--border-soft); }
      .ph-kv > div:first-child { border-top: 0; }
      .ph-kv dt { display: inline-flex; align-items: center; gap: var(--ds-space-xs); margin: 0; font-size: var(--ds-text-label); color: var(--text-secondary); }
      .ph-kv dt::before { content: ''; width: 0.5rem; height: 0.5rem; border-radius: var(--ds-radius-pill); background: var(--text-muted); }
      .ph-kv dt[data-tone='reported']::before { background: var(--status-reported-fg); }
      .ph-kv dt[data-tone='pending']::before { background: var(--status-pending-fg); }
      .ph-kv dt[data-tone='fix']::before { background: var(--earth-plum); }
      .ph-kv dt[data-tone='verified']::before { background: var(--status-verified-fg); }
      .ph-kv dt[data-tone='resolved']::before { background: var(--status-resolved-fg); }
      .ph-kv dt[data-tone='disputed']::before { background: var(--status-disputed-fg); }
      .ph-kv dt[data-tone='critical']::before { background: var(--status-critical-fg); }
      .ph-kv dd { margin: 0; font-weight: 700; color: var(--text-primary); font-variant-numeric: tabular-nums; }
      .ph-perf { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(26rem, 100%), 1fr)); gap: var(--ds-space-md); align-items: start; }
      .ph-strong { color: var(--text-primary); font-weight: 600; }
      .ph-rate { display: inline-flex; align-items: center; gap: var(--ds-space-xs); }
      .ph-track { display: inline-block; position: relative; width: 4.5rem; height: 0.45rem; background: var(--border-soft); border-radius: var(--ds-radius-pill); overflow: hidden; }
      .ph-fill { position: absolute; inset: 0 auto 0 0; background: var(--status-resolved-fg); border-radius: var(--ds-radius-pill); }
      @media (max-width: 640px) { .ph-track { display: none; } }
    `
  ]
})
export class PolicePortalHomeComponent implements OnInit {
  private readonly policeService = inject(PoliceService);
  private readonly auth = inject(AuthService);
  readonly i18n = inject(I18nService);

  readonly assignments = signal<PoliceAssignment[]>([]);
  readonly summary = signal<IssueSummary | null>(null);
  readonly insights = signal<PoliceInsights | null>(null);
  readonly insightsLoading = signal(true);

  /** Expose for template. */
  readonly fmtMinutes = fmtMinutes;
  readonly fmtHours = fmtHours;

  readonly isStateAdmin = computed(() =>
    this.assignments().some((a) => a.active && a.scope === 'state')
  );

  readonly greetingHeading = computed(() => {
    const name = this.auth.user()?.displayName ?? this.auth.user()?.email ?? '';
    return name
      ? `${this.i18n.t('Welcome back')}, ${name}`
      : this.i18n.t('Police Operations Portal');
  });

  readonly greetingSub = computed(() => {
    const active = this.assignments().filter((a) => a.active);
    if (!active.length) return this.i18n.t('Loading your assignments…');
    if (active.some((a) => a.scope === 'state')) {
      return this.i18n.t('You have statewide command access.');
    }
    const labels = active.map((a) => this._scopeShortLabel(a));
    return labels.join(' · ');
  });

  readonly rowKey = (r: PoliceBreakdownRow) => r.slug;
  private perfColumns(first: 'Wing' | 'District'): DataTableColumn<PoliceBreakdownRow>[] {
    return [
      { key: 'name', header: this.i18n.t(first), sortable: true },
      { key: 'total', header: this.i18n.t('Total'), sortable: true, align: 'end' },
      { key: 'resolved', header: this.i18n.t('Resolved'), sortable: true, align: 'end' },
      { key: 'resolvedRate', header: this.i18n.t('Rate'), sortable: true },
    ];
  }
  readonly wingColumns = computed(() => this.perfColumns('Wing'));
  readonly districtColumns = computed(() => this.perfColumns('District'));

  /** Category breakdown mapped to bar-list rows. */
  readonly categoryBars = computed<BarListRow[]>(() =>
    (this.insights()?.byCategory ?? []).map((c) => ({ label: c.name, count: c.count }))
  );

  ngOnInit(): void {
    this.policeService.policeAssignments().subscribe({
      next: (r) => this.assignments.set(r.assignments ?? []),
      error: () => {},
    });
    this.policeService.summary().subscribe({
      next: (s) => this.summary.set(s),
      error: () => {},
    });
    this.policeService.insights().subscribe({
      next: (ins) => { this.insights.set(ins); this.insightsLoading.set(false); },
      error: () => this.insightsLoading.set(false),
    });
  }

  private _scopeShortLabel(a: PoliceAssignment): string {
    if (a.displayLabel) return a.displayLabel;
    switch (a.scope) {
      case 'state': return this.i18n.t('State command');
      case 'station': return a.stationName ?? this.i18n.t('Station');
      case 'unit': return a.unitName ?? this.i18n.t('Unit');
      case 'wing': return a.wingSlug ? a.wingSlug.toUpperCase() : this.i18n.t('Wing');
      default: return a.scope;
    }
  }
}
