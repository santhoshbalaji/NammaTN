import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { NgTemplateOutlet } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import type { EChartsOption } from 'echarts';
import {
  LucideGauge,
  LucideBed,
  LucideStethoscope,
  LucideActivity,
  LucideClock,
  LucideTriangleAlert,
  LucideStar,
  LucideCheck,
  LucidePencil,
  LucideChevronRight,
} from '@lucide/angular';
import { HealthPortalService } from './health-portal.service';
import {
  HealthInsights,
  HospitalLite,
} from './health-portal.models';
import { EchartComponent } from '../../shared/charts/echart.component';
import { BarListComponent } from '../../shared/charts/bar-list.component';
import { SvgDonutComponent, DonutSegment } from '../../shared/charts/svg-donut.component';
import { ThemeService } from '../../core/theme/theme.service';
import { clearTokenColorCache, tokenColor } from '../../core/theme/token-color';
import { I18nService } from '../../core/i18n/i18n.service';
import { InputDirective } from '../../ui/input.directive';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmLabel } from '@spartan-ng/helm/label';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { EmptyStateComponent } from '../../ui/empty-state.component';
import { NoticeComponent } from '../../ui/notice.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent, type StatTone } from '../../ui/stat-tile.component';
import { ToastService } from '../../ui/toast.service';

@Component({
  selector: 'app-health-portal-home',
  imports: [
    NgTemplateOutlet, RouterLink, FormsModule, InputDirective, EchartComponent, BarListComponent, SvgDonutComponent,
    HlmBadge, HlmButton, HlmLabel, AsyncComponent, DataTableComponent, DataTableCellDirective, EmptyStateComponent,
    NoticeComponent, DashboardPageComponent, PageHeaderComponent, PanelComponent, StatTileComponent,
    LucideStar, LucideCheck, LucidePencil, LucideClock, LucideBed,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [level]="2" [title]="i18n.t('TN Health Operations')" [description]="d()?.scopeLabel ?? ''">
        @if (d(); as data) { <span actions hlmBadge [variant]="tierVariant()">{{ tierLabel() }}</span> }
      </ui-page-header>

      <ui-async [state]="state()" [errorText]="error()" skeleton="cards" [skeletonRows]="3" (retry)="reload()">
        @if (d(); as data) {
          <div class="hph">
            <!-- ── KPI strip ── -->
            <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('TN Health Operations')">
              <ui-stat-tile role="listitem" wrap [value]="data.hospitals" [label]="i18n.t('Hospitals')" />
              <ui-stat-tile role="listitem" wrap [tone]="occTone()"
                [value]="data.occupancyKnown ? data.occupancyPct + '%' : '—'" [label]="i18n.t('Bed occupancy')"
                [hint]="!data.occupancyKnown ? i18n.t('Availability not reported')
                  : (data.tier !== 'hospital' && data.bedsReportedHospitals < data.hospitals)
                    ? data.bedsAvailable + ' ' + i18n.t('free') + ' · ' + data.bedsReportedHospitals + ' ' + i18n.t('of') + ' ' + data.hospitals + ' ' + i18n.t('reporting')
                    : data.bedsAvailable + ' ' + i18n.t('of') + ' ' + data.bedsTotal + ' ' + i18n.t('free')" />
              <ui-stat-tile role="listitem" wrap [value]="data.doctorsPresent" [label]="i18n.t('Doctors present')"
                [hint]="i18n.t('of') + ' ' + data.doctorsTotal + ' ' + i18n.t('total')" />
              <ui-stat-tile role="listitem" wrap [tone]="data.issues.open > 0 ? 'pending' : 'default'" [value]="data.issues.open"
                [label]="i18n.t('Open issues')" [hint]="i18n.t('of') + ' ' + data.issues.total + ' ' + i18n.t('total')" link="/health-portal/issues" />
              <ui-stat-tile role="listitem" wrap [tone]="data.staleCount > 0 ? 'pending' : 'default'" [value]="data.staleCount"
                [label]="i18n.t('Stale records')" [hint]="i18n.t('no update in') + ' ' + data.staleDays + 'd'" />
            </div>

            <!-- ── Needs attention ── -->
            @if (hasAttentionItems()) {
              <ui-notice tone="warn" [icon]="icons.alert" [title]="i18n.t('Needs Attention')">
                <ul class="hph-attn">
                  @if (data.dataQuality.noBeds > 0) {
                    <li><a routerLink="/health-portal/hospitals" [queryParams]="{ attention: 'no-beds' }"><strong>{{ data.dataQuality.noBeds }}</strong> {{ i18n.t('hospitals with no bed data recorded') }} →</a></li>
                  }
                  @if (data.dataQuality.noDoctors > 0) {
                    <li><a routerLink="/health-portal/hospitals" [queryParams]="{ attention: 'no-doctors' }"><strong>{{ data.dataQuality.noDoctors }}</strong> {{ i18n.t('hospitals with no doctors marked present today') }} →</a></li>
                  }
                  @if (data.dataQuality.stale > 0) {
                    <li><a routerLink="/health-portal/hospitals" [queryParams]="{ attention: 'stale' }"><strong>{{ data.dataQuality.stale }}</strong> {{ i18n.t('records not updated in') }} {{ data.staleDays }} {{ i18n.t('days') }} →</a></li>
                  }
                </ul>
              </ui-notice>
            }

            <!-- ══ MINISTRY TIER ══ -->
            @if (data.tier === 'ministry') {
              <div class="hph-grid">
                @if (data.districtLeague.length > 0) {
                  <ui-panel class="hph-span2" [title]="i18n.t('District League')" [description]="i18n.t('ranked by hospital count')">
                    <app-echart [option]="districtLeagueOption()" height="260px" [ariaLabel]="i18n.t('District league: hospital count by district')" />
                  </ui-panel>
                }
                @if (data.issuesByStatus.length > 0) {
                  <ui-panel [title]="i18n.t('Issues by Status')"><app-svg-donut [segments]="issuesByStatusSegments()" /></ui-panel>
                }
                @if (data.byType.length > 0) {
                  <ui-panel [title]="i18n.t('By Hospital Type')"><app-bar-list [rows]="data.byType" colorVar="--brand" /></ui-panel>
                }
              </div>
              @if (data.recentlyUpdated.length > 0) {
                <ng-container *ngTemplateOutlet="recent; context: { $implicit: data.recentlyUpdated, withDistrict: true }" />
              }
            }

            <!-- ══ DISTRICT TIER ══ -->
            @if (data.tier === 'district') {
              @if (data.hospitalsDetail.length > 0) {
                <ui-panel plain [title]="i18n.t('Hospital Monitor')" [count]="data.hospitalsDetail.length">
                  <ui-data-table [columns]="monitorColumns()" [rows]="sortedHospitals()" [rowKey]="hospKey" [pageSize]="10" [pageSizes]="[10, 25, 50]"
                    [caption]="i18n.t('Hospital Monitor')">
                    <ng-template uiCell="name" let-h>
                      <span class="hph-hname">
                        @if (h.isDistrictHead) { <svg lucideStar class="hph-hq" aria-hidden="true"></svg><span class="sr-only">{{ i18n.t('District HQ') }}:</span> }
                        {{ h.name }}
                      </span>
                    </ng-template>
                    <ng-template uiCell="occupancy" let-h>
                      @if (h.occupancyPct >= 0) {
                        <span class="hph-occ">
                          <span class="hph-bar" aria-hidden="true"><span class="hph-bar-fill" [attr.data-band]="band(h.occupancyPct)" [style.width.%]="h.occupancyPct"></span></span>
                          <span class="hph-pct" [attr.data-band]="band(h.occupancyPct)">{{ h.occupancyPct }}%</span>
                        </span>
                      } @else {
                        <span class="hph-muted" [title]="i18n.t('Bed availability not reported')">—</span>
                      }
                    </ng-template>
                    <ng-template uiCell="doctors" let-h>{{ h.doctorsPresent }}/{{ h.doctorsTotal }}</ng-template>
                    <ng-template uiCell="issues" let-h>
                      @if (h.openIssues > 0) {
                        <span hlmBadge variant="critical">{{ h.openIssues }}</span>
                      } @else {
                        <svg lucideCheck class="hph-ok" [attr.aria-label]="i18n.t('No open issues')"></svg>
                      }
                    </ng-template>
                  </ui-data-table>
                </ui-panel>
              }
              <div class="hph-grid">
                @if (data.taluks.length > 0) {
                  <ui-panel [title]="i18n.t('By Taluk')"><app-bar-list [rows]="data.taluks" colorVar="--status-pending-fg" /></ui-panel>
                }
                @if (data.issuesByStatus.length > 0) {
                  <ui-panel [title]="i18n.t('Issues by Status')"><app-svg-donut [segments]="issuesByStatusSegments()" /></ui-panel>
                }
              </div>
              @if (data.recentlyUpdated.length > 0) {
                <ng-container *ngTemplateOutlet="recent; context: { $implicit: data.recentlyUpdated, withDistrict: false }" />
              }
            }

            <!-- ══ HOSPITAL TIER ══ -->
            @if (data.tier === 'hospital') {
              @if (data.facility; as f) {
                <ui-panel [title]="f.name">
                  <a actions hlmBtn size="sm" [routerLink]="['/health-portal/hospitals', f.id]">
                    <svg lucidePencil class="h-3.5 w-3.5" aria-hidden="true"></svg>{{ i18n.t('Manage hospital') }}
                  </a>
                  <div class="hph-chips">
                    @if (f.is24h) { <span hlmBadge variant="resolved">24 × 7</span> }
                    @if (f.isEmergency) { <span hlmBadge variant="critical">{{ i18n.t('Emergency') }}</span> }
                    @if (f.opdHours) { <span hlmBadge variant="outline">{{ i18n.t('OPD:') }} {{ f.opdHours }}</span> }
                  </div>
                </ui-panel>

                <div class="hph-grid">
                  <!-- Bed occupancy + check-in -->
                  <ui-panel [title]="i18n.t('Bed Occupancy')">
                    @if (f.occupancyKnown) {
                      <div class="hph-ring">
                        <app-echart [option]="occupancyGauge()" height="130px" [ariaLabel]="i18n.t('Bed occupancy') + ': ' + f.occupancyPct + '% ' + i18n.t('occupied')" />
                        <ul class="hph-legend">
                          <li><span class="hph-dot" data-k="occ" aria-hidden="true"></span>{{ f.bedsTotal - f.bedsAvailable }} {{ i18n.t('occupied') }}</li>
                          <li><span class="hph-dot" data-k="free" aria-hidden="true"></span>{{ f.bedsAvailable }} {{ i18n.t('free') }}</li>
                          <li class="hph-legend-total">{{ f.bedsTotal }} {{ i18n.t('total beds') }}</li>
                        </ul>
                      </div>
                    } @else {
                      <ui-notice tone="muted" [title]="i18n.t('Bed availability not reported')">{{ f.bedsTotal }} {{ i18n.t('total beds') }}</ui-notice>
                    }

                    @if (!bedReportOpen()) {
                      <div class="hph-bedrow">
                        <span hlmBadge [variant]="bedsStale(f.bedsUpdatedAt) ? 'pending' : 'outline'">
                          <svg lucideClock class="h-3 w-3" aria-hidden="true"></svg>{{ i18n.t('Beds reported') }} {{ bedsFreshness(f.bedsUpdatedAt) }}
                        </span>
                        <button hlmBtn variant="outline" size="sm" type="button" (click)="openBedReport()">
                          <svg lucideBed class="h-3.5 w-3.5" aria-hidden="true"></svg>{{ i18n.t('Report beds') }}
                        </button>
                      </div>
                    } @else {
                      <form class="hph-bedform" (submit)="$event.preventDefault(); submitBedReport()">
                        <div class="hph-field">
                          <label hlmLabel for="hph-beds">{{ i18n.t('Available beds now') }}</label>
                          <div class="hph-bedin">
                            <input hlmInput id="hph-beds" name="beds" type="number" min="0" [max]="f.bedsTotal"
                              [ngModel]="bedReportValue()" (ngModelChange)="bedReportValue.set($event)" />
                            <span class="hph-muted">/ {{ f.bedsTotal }} {{ i18n.t('total') }}</span>
                          </div>
                        </div>
                        <div class="hph-bedacts">
                          <button hlmBtn size="sm" type="submit" [disabled]="bedReportSaving()">{{ bedReportSaving() ? i18n.t('Saving…') : i18n.t('Save') }}</button>
                          <button hlmBtn variant="ghost" size="sm" type="button" [disabled]="bedReportSaving()" (click)="cancelBedReport()">{{ i18n.t('Cancel') }}</button>
                        </div>
                        @if (bedReportError()) { <ui-notice tone="critical" live>{{ bedReportError() }}</ui-notice> }
                      </form>
                    }

                    @if (f.wards.length > 0) {
                      <div class="hph-wards">
                        <p class="hph-sub">{{ i18n.t('By ward') }}</p>
                        @for (w of f.wards; track w.ward) {
                          <div class="hph-ward">
                            <span class="hph-ward-name">{{ w.ward }}</span>
                            <span class="hph-bar" aria-hidden="true"><span class="hph-bar-fill" [attr.data-band]="band(wardOcc(w))" [style.width.%]="wardOcc(w)"></span></span>
                            <span class="hph-ward-n">{{ w.available }}/{{ w.total }}</span>
                          </div>
                        }
                      </div>
                    }
                  </ui-panel>

                  <ui-panel [title]="i18n.t('Doctors Present')">
                    <div class="hph-big"><strong>{{ f.doctorsPresent }}</strong><span>/ {{ f.doctorsTotal }}</span></div>
                    <span class="hph-bar hph-bar--wide" aria-hidden="true"><span class="hph-bar-fill" data-band="ok" [style.width.%]="presencePct()"></span></span>
                    <p class="hph-muted">{{ presencePct() }}% {{ i18n.t('present today') }}</p>
                  </ui-panel>

                  <ui-panel [title]="i18n.t('Open Issues')">
                    <div class="hph-big" [class.hph-big--crit]="f.openIssues > 0"><strong>{{ f.openIssues }}</strong></div>
                    <p class="hph-muted">{{ i18n.t('citizen-reported health issues') }}</p>
                    <a hlmBtn variant="outline" size="sm" class="hph-self-start" routerLink="/health-portal/issues">{{ i18n.t('View all issues') }}</a>
                  </ui-panel>

                  @if (data.issuesByStatus.length > 0) {
                    <ui-panel [title]="i18n.t('Issues by Status')"><app-svg-donut [segments]="issuesByStatusSegments()" /></ui-panel>
                  }

                  <ui-panel [title]="i18n.t('Record Status')">
                    <p class="hph-muted">{{ i18n.t('Last updated') }} <strong>{{ formatDate(f.updatedAt) }}</strong>
                      @if (f.updatedByName) { {{ i18n.t('by') }} {{ f.updatedByName }} }
                    </p>
                  </ui-panel>
                </div>
              } @else {
                @if (data.issuesByStatus.length > 0) {
                  <div class="hph-grid">
                    <ui-panel [title]="i18n.t('Issues by Status')"><app-svg-donut [segments]="issuesByStatusSegments()" /></ui-panel>
                  </div>
                }
              }
            }

            @if (data.hospitals === 0) {
              <ui-empty-state title="No hospitals" message="No hospitals found in your scope." />
            }
          </div>
        }
      </ui-async>
    </ui-dashboard-page>

    <ng-template #recent let-rows let-withDistrict="withDistrict">
      <ui-panel [title]="i18n.t('Recently Updated')">
        <ul class="hph-recent">
          @for (h of rows; track h.name + h.updatedAt) {
            <li>
              <span class="hph-recent-main">
                <span class="hph-recent-name">{{ h.name }}</span>
                @if (withDistrict && h.districtName) { <span class="hph-muted">{{ h.districtName }}</span> }
              </span>
              <span class="hph-recent-meta">
                @if (h.updatedByName) { <span>{{ i18n.t('by') }} {{ h.updatedByName }}</span> }
                <span>{{ formatDate(h.updatedAt) }}</span>
              </span>
            </li>
          }
        </ul>
      </ui-panel>
    </ng-template>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .page-head { padding: 0 0 var(--ds-space-md); }
    .hph { display: flex; flex-direction: column; gap: var(--ds-space-lg); }
    .hph-tiles { display: grid; gap: var(--ds-space-xs); grid-template-columns: repeat(auto-fit, minmax(min(9.5rem, 100%), 1fr)); }
    @media (max-width: 30rem) { .hph-tiles { grid-template-columns: 1fr 1fr; } }
    .hph-attn { margin: var(--ds-space-2xs) 0 0; padding-left: 1.1rem; display: flex; flex-direction: column; gap: var(--ds-space-2xs); }
    .hph-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(18rem, 100%), 1fr)); gap: var(--ds-space-md); align-items: start; }
    .hph-span2 { grid-column: 1 / -1; }
    .hph-muted { margin: 0; color: var(--text-secondary); font-size: var(--ds-text-meta); }
    .hph-sub { margin: 0 0 var(--ds-space-2xs); font-size: var(--ds-text-label); font-weight: 700; color: var(--text-muted); }
    .hph-hname { display: inline-flex; align-items: center; gap: var(--ds-space-2xs); color: var(--text-primary); font-weight: 600; }
    .hph-hq { width: 0.85rem; height: 0.85rem; color: var(--status-pending-fg); fill: currentColor; }
    .hph-ok { width: 1rem; height: 1rem; color: var(--status-resolved-fg); }
    .hph-occ { display: inline-flex; align-items: center; gap: var(--ds-space-xs); }
    .hph-bar { display: inline-block; position: relative; width: 4.5rem; height: 0.45rem; border-radius: var(--ds-radius-pill); background: var(--border-soft); overflow: hidden; flex-shrink: 0; }
    .hph-bar--wide { width: 100%; }
    .hph-bar-fill { position: absolute; inset: 0 auto 0 0; border-radius: var(--ds-radius-pill); background: var(--status-resolved-fg); }
    .hph-bar-fill[data-band='warn'] { background: var(--status-pending-fg); }
    .hph-bar-fill[data-band='crit'] { background: var(--status-critical-fg); }
    .hph-pct { font-weight: 700; color: var(--status-resolved-fg); }
    .hph-pct[data-band='warn'] { color: var(--status-pending-fg); }
    .hph-pct[data-band='crit'] { color: var(--status-critical-fg); }
    .hph-chips { display: flex; flex-wrap: wrap; gap: var(--ds-space-2xs); }
    .hph-ring { display: flex; align-items: center; gap: var(--ds-space-md); flex-wrap: wrap; }
    .hph-ring app-echart { width: 8.5rem; flex-shrink: 0; }
    .hph-legend { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-2xs); font-size: var(--ds-text-label); color: var(--text-secondary); }
    .hph-legend li { display: inline-flex; align-items: center; gap: var(--ds-space-xs); }
    .hph-legend-total { font-weight: 700; color: var(--text-primary); }
    .hph-dot { width: 0.6rem; height: 0.6rem; border-radius: var(--ds-radius-pill); background: var(--border-default); }
    .hph-dot[data-k='occ'] { background: var(--status-pending-fg); }
    .hph-bedrow { display: flex; align-items: center; justify-content: space-between; gap: var(--ds-space-xs); flex-wrap: wrap; }
    .hph-bedform { display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    .hph-field { display: flex; flex-direction: column; gap: var(--ds-space-2xs); }
    .hph-bedin { display: flex; align-items: center; gap: var(--ds-space-xs); }
    .hph-bedin input { width: 7rem; }
    .hph-bedacts { display: flex; gap: var(--ds-space-xs); }
    .hph-wards { display: flex; flex-direction: column; gap: var(--ds-space-2xs); border-top: 1px solid var(--border-soft); padding-top: var(--ds-space-sm); }
    .hph-ward { display: grid; grid-template-columns: minmax(0, 1fr) 4.5rem auto; align-items: center; gap: var(--ds-space-xs); font-size: var(--ds-text-label); }
    .hph-ward-name { color: var(--text-primary); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
    .hph-ward-n { color: var(--text-secondary); font-variant-numeric: tabular-nums; }
    .hph-big { display: flex; align-items: baseline; gap: var(--ds-space-2xs); color: var(--text-secondary); }
    .hph-big strong { font-size: var(--ds-text-headline); font-weight: var(--ds-text-headline-weight); line-height: 1; color: var(--text-primary); }
    .hph-big--crit strong { color: var(--status-critical-fg); }
    .hph-self-start { align-self: flex-start; }
    .hph-recent { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; }
    .hph-recent li { display: flex; justify-content: space-between; gap: var(--ds-space-sm); flex-wrap: wrap; padding: var(--ds-space-xs) 0; border-top: 1px solid var(--border-soft); font-size: var(--ds-text-label); }
    .hph-recent li:first-child { border-top: 0; }
    .hph-recent-main { display: flex; flex-direction: column; min-width: 0; }
    .hph-recent-name { color: var(--text-primary); font-weight: 600; }
    .hph-recent-meta { display: flex; gap: var(--ds-space-xs); color: var(--text-muted); font-size: var(--ds-text-meta); }
  `]
})
export class HealthPortalHomeComponent implements OnInit {
  private readonly portalService = inject(HealthPortalService);
  private readonly theme = inject(ThemeService);
  readonly i18n = inject(I18nService);
  private readonly toast = inject(ToastService);

  readonly icons = { gauge: LucideGauge, bed: LucideBed, doctor: LucideStethoscope, activity: LucideActivity, clock: LucideClock, alert: LucideTriangleAlert };

  readonly data    = signal<HealthInsights | null>(null);
  readonly loading = signal(true);
  readonly error   = signal('');

  readonly state = computed<AsyncState>(() => (this.loading() ? 'loading' : this.error() ? 'error' : 'ready'));

  /** Shorthand accessor so the template isn't littered with data()! */
  readonly d = this.data;

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.error.set('');
    this.portalService.insights().subscribe({
      next: (d) => { this.data.set(d); this.loading.set(false); },
      error: () => { this.error.set(this.i18n.t('Could not load insights. Please try again.')); this.loading.set(false); }
    });
  }

  reload(): void { this.load(); }

  // ── Operational bed-status check-in (hospital tier) ──────────────────────
  readonly bedReportOpen = signal(false);
  readonly bedReportValue = signal<number | null>(null);
  readonly bedReportSaving = signal(false);
  readonly bedReportError = signal('');

  openBedReport(): void {
    const f = this.d()?.facility;
    this.bedReportValue.set(f?.bedsReported ? f.bedsAvailable : null);
    this.bedReportError.set('');
    this.bedReportOpen.set(true);
  }

  cancelBedReport(): void { this.bedReportOpen.set(false); }

  submitBedReport(): void {
    const f = this.d()?.facility;
    const val = this.bedReportValue();
    if (!f) return;
    if (val == null || val < 0) {
      this.bedReportError.set(this.i18n.t('Enter a valid number of available beds.'));
      return;
    }
    if (f.bedsTotal > 0 && val > f.bedsTotal) {
      this.bedReportError.set(this.i18n.t('Available beds cannot exceed total beds.'));
      return;
    }
    this.bedReportSaving.set(true);
    this.bedReportError.set('');
    this.portalService.reportBedStatus(f.id, val).subscribe({
      next: () => { this.bedReportSaving.set(false); this.bedReportOpen.set(false); this.toast.success(this.i18n.t('Bed availability reported')); this.load(); },
      error: () => { this.bedReportSaving.set(false); this.bedReportError.set(this.i18n.t('Could not save. Please try again.')); },
    });
  }

  /** Fine-grained "reported X ago" for bed availability (minutes/hours/days). */
  bedsFreshness(iso: string | null | undefined): string {
    if (!iso) return this.i18n.t('not reported yet');
    const mins = Math.floor((Date.now() - new Date(iso).getTime()) / 60000);
    if (mins < 2) return this.i18n.t('just now');
    if (mins < 60) return `${mins}${this.i18n.t('m ago')}`;
    const hrs = Math.floor(mins / 60);
    if (hrs < 24) return `${hrs}${this.i18n.t('h ago')}`;
    return this.formatDate(iso);
  }

  /** True when a reported bed figure is older than 12h (nudge to re-report). */
  bedsStale(iso: string | null | undefined): boolean {
    if (!iso) return false;
    return (Date.now() - new Date(iso).getTime()) > 12 * 3600_000;
  }

  tierLabel(): string {
    switch (this.d()?.tier) {
      case 'ministry': return this.i18n.t('Ministry');
      case 'district': return this.i18n.t('District');
      case 'hospital': return this.i18n.t('Hospital');
      default: return '—';
    }
  }

  hasAttentionItems(): boolean {
    const dq = this.d()?.dataQuality;
    return !!dq && (dq.noBeds > 0 || dq.noDoctors > 0 || dq.stale > 0);
  }

  tierVariant(): BadgeVariants['variant'] {
    switch (this.d()?.tier) {
      case 'ministry': return 'brand';
      case 'district': return 'pending';
      default: return 'resolved';
    }
  }

  /** Occupancy tone for the KPI tile (unknown = neutral). */
  occTone(): StatTone {
    const d = this.d();
    if (!d?.occupancyKnown) return 'default';
    return d.occupancyPct >= 90 ? 'critical' : d.occupancyPct >= 70 ? 'pending' : 'resolved';
  }

  /** Occupancy band for bars and figures. */
  band(pct: number): 'ok' | 'warn' | 'crit' {
    return pct >= 90 ? 'crit' : pct >= 70 ? 'warn' : 'ok';
  }

  // ── Donut (issues by status) ──────────────────────────────────────────────

  /** Raw API status value (`submitted`, `in_progress`, …) → translated legend label. */
  private statusDisplay(status: string): string {
    const words = status.replace(/_/g, ' ').trim().toLowerCase();
    const titled = words === 'in progress' ? 'In Progress' : words.charAt(0).toUpperCase() + words.slice(1);
    return this.i18n.t(titled);
  }

  /** Maps a status label to a design-token color-var for the donut/legend. */
  private statusColorVar(status: string): string {
    const s = status.toLowerCase();
    if (s === 'resolved' || s === 'closed') return '--status-resolved-fg';
    if (s === 'rejected') return '--text-secondary';
    if (s === 'in_progress' || s === 'in progress') return '--text-brand';
    if (s === 'pending' || s === 'submitted') return '--status-pending-fg';
    return '--status-critical-fg';
  }

  readonly issuesByStatusSegments = computed<DonutSegment[]>(() =>
    (this.d()?.issuesByStatus ?? []).map((s) => ({
      label: this.statusDisplay(s.label),
      value: s.count,
      colorVar: this.statusColorVar(s.label)
    }))
  );

  // ── Hospital tier helpers ─────────────────────────────────────────────────

  /** Theme-reactive gauge option for the single-facility bed-occupancy %. */
  readonly occupancyGauge = computed<EChartsOption>(() => {
    this.theme.resolved(); // establish a reactive dependency on theme changes
    clearTokenColorCache();

    const pct = this.d()?.facility?.occupancyPct ?? 0;
    const color = pct >= 90
      ? tokenColor('--status-critical-fg')
      : pct >= 70
        ? tokenColor('--status-pending-fg')
        : tokenColor('--status-resolved-fg');
    const trackColor = tokenColor('--border-default');
    const textPrimary = tokenColor('--text-primary');
    const textSecondary = tokenColor('--text-secondary');

    return {
      series: [
        {
          type: 'gauge',
          startAngle: 90,
          endAngle: -270,
          radius: '90%',
          min: 0,
          max: 100,
          progress: { show: true, width: 14, itemStyle: { color } },
          axisLine: { lineStyle: { width: 14, color: [[1, trackColor]] } },
          axisTick: { show: false },
          splitLine: { show: false },
          axisLabel: { show: false },
          pointer: { show: false },
          anchor: { show: false },
          detail: {
            valueAnimation: true,
            formatter: '{value}%',
            fontSize: 18,
            fontWeight: 800,
            color: textPrimary,
            offsetCenter: [0, '-4%']
          },
          title: {
            show: true,
            offsetCenter: [0, '18%'],
            fontSize: 10,
            color: textSecondary
          },
          data: [{ value: pct, name: this.i18n.t('occupied') }]
        }
      ]
    };
  });

  presencePct(): number {
    const f = this.d()?.facility;
    if (!f || f.doctorsTotal === 0) return 0;
    return Math.round((f.doctorsPresent / f.doctorsTotal) * 100);
  }

  wardOcc(w: { total: number; available: number }): number {
    if (w.total === 0) return 0;
    return Math.round(((w.total - w.available) / w.total) * 100);
  }

  // ── District tier: sortable hospital table ────────────────────────────────

  /** District-tier monitor rows: HQ first, then by name (the table re-sorts on a header click). */
  readonly sortedHospitals = computed<HospitalLite[]>(() =>
    [...(this.d()?.hospitalsDetail ?? [])].sort((a, b) => {
      if (a.isDistrictHead !== b.isDistrictHead) return a.isDistrictHead ? -1 : 1;
      return a.name.localeCompare(b.name);
    })
  );
  readonly hospKey = (h: HospitalLite) => h.id;
  readonly monitorColumns = computed<DataTableColumn<HospitalLite>[]>(() => [
    { key: 'name', header: this.i18n.t('Hospital'), sortable: true },
    { key: 'type', header: this.i18n.t('Type'), sortable: true, value: (h) => h.hospitalType },
    { key: 'occupancy', header: this.i18n.t('Occupancy'), sortable: true, value: (h) => h.occupancyPct },
    { key: 'doctors', header: this.i18n.t('Doctors'), sortable: true, align: 'end', value: (h) => h.doctorsPresent },
    { key: 'issues', header: this.i18n.t('Issues'), sortable: true, align: 'end', value: (h) => h.openIssues },
  ]);

  // ── District league column chart ──────────────────────────────────────────

  /** Theme-reactive column-bar option for the ministry-tier district league,
   *  ranked by hospital count; tooltip surfaces occupancy % and open issues. */
  readonly districtLeagueOption = computed<EChartsOption>(() => {
    this.theme.resolved(); // establish a reactive dependency on theme changes
    clearTokenColorCache();

    const rows = this.d()?.districtLeague ?? [];
    const barColor = tokenColor('--brand');
    const textSecondary = tokenColor('--text-secondary');
    const borderDefault = tokenColor('--border-default');

    return {
      grid: { left: 8, right: 8, top: 16, bottom: 8, containLabel: true },
      tooltip: {
        trigger: 'axis',
        axisPointer: { type: 'shadow' },
        formatter: (params: any) => {
          const p = Array.isArray(params) ? params[0] : params;
          const row = rows[p.dataIndex];
          if (!row) return '';
          const occ = row.occupancyPct >= 0 ? `${row.occupancyPct}%` : this.i18n.t('not reported');
          return `${row.name}<br/>${this.i18n.t('Hospitals')}: <b>${row.hospitals}</b><br/>${this.i18n.t('Occupancy')}: ${occ}<br/>${this.i18n.t('Open issues')}: ${row.openIssues}`;
        }
      },
      xAxis: {
        type: 'category',
        data: rows.map((r) => r.name),
        axisLine: { lineStyle: { color: borderDefault } },
        axisTick: { show: false },
        axisLabel: { color: textSecondary, fontSize: 10, interval: 0, rotate: 40, hideOverlap: true }
      },
      yAxis: {
        type: 'value',
        show: false,
        splitLine: { show: false }
      },
      series: [
        {
          type: 'bar',
          data: rows.map((r) => r.hospitals),
          barMaxWidth: 22,
          itemStyle: { color: barColor, borderRadius: [4, 4, 0, 0] },
          label: {
            show: true,
            position: 'top',
            color: textSecondary,
            fontWeight: 700,
            fontSize: 11
          }
        }
      ]
    };
  });

  /** Format an ISO date string to a short human-readable relative label. */
  formatDate(iso: string | undefined): string {
    if (!iso) return '—';
    const date = new Date(iso);
    const now = new Date();
    const diffDays = Math.floor((now.getTime() - date.getTime()) / 86_400_000);
    if (diffDays === 0) return this.i18n.t('today');
    if (diffDays === 1) return this.i18n.t('yesterday');
    if (diffDays < 30)  return `${diffDays}${this.i18n.t('d ago')}`;
    const diffMonths = Math.floor(diffDays / 30);
    if (diffMonths < 12) return `${diffMonths}${this.i18n.t('mo ago')}`;
    return date.toLocaleDateString('en-IN', { day: 'numeric', month: 'short', year: 'numeric' });
  }
}
