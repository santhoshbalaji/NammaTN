import { ChangeDetectorRef, Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { forkJoin } from 'rxjs';
import {
  LucideGauge, LucideTrendingDown, LucideLeaf, LucideActivity, LucideRadioTower, LucidePencil, LucideInbox,
} from '@lucide/angular';
import { EnergyPortalService } from './energy-portal.service';
import { EnergyOverview, EnergyPortalContext } from './energy-portal.models';
import { SvgDonutComponent, DonutSegment } from '../../shared/charts/svg-donut.component';
import { I18nService } from '../../core/i18n/i18n.service';
import { InputDirective } from '../../ui/input.directive';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmLabel } from '@spartan-ng/helm/label';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { NoticeComponent } from '../../ui/notice.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { ToastService } from '../../ui/toast.service';
import { fuelLabel, fuelColorVar } from './energy-fuel';

/** Energy portal home — the operations cockpit: statewide grid KPIs, the
 *  generation mix, and asset/complaint counts. Ministry-tier officials get an
 *  inline editor to record a new KPI snapshot (the only tier that maintains the
 *  statewide grid figures). */
@Component({
  selector: 'app-energy-portal-home',
  imports: [
    RouterLink, FormsModule, InputDirective, SvgDonutComponent, HlmBadge, HlmButton, HlmLabel, AsyncComponent, NoticeComponent,
    DashboardPageComponent, PageHeaderComponent, PanelComponent, StatTileComponent, LucidePencil,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [level]="2" [title]="i18n.t('TN Energy Operations')" [description]="ctx()?.scopeLabel || i18n.t('Statewide grid')">
        @if (ctx(); as c) { <span actions hlmBadge [variant]="tierVariant(c.tier)">{{ tierLabel(c.tier) }}</span> }
      </ui-page-header>

      @if (sourcesAttention() > 0) {
        <ui-notice tone="critical" [title]="i18n.t('Data sources need attention')">
          {{ i18n.tf('{n} of the official sources behind the public Power and energy page did not refresh or are behind.', { n: sourcesAttention() }) }}
          <a actions hlmBtn variant="outline" size="sm" routerLink="/energy-portal/sources">{{ i18n.t('Open Data sources') }}</a>
        </ui-notice>
      }
      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="3" [errorText]="error()" (retry)="reload()">
        @if (data(); as d) {
          <div class="enp">
            <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('TN Energy Operations')">
              <ui-stat-tile role="listitem" wrap [value]="fmtMw(d.kpis?.peakDemandMetMw)" [label]="i18n.t('Peak demand met')" />
              <ui-stat-tile role="listitem" wrap [tone]="(d.kpis?.energyShortfallPct ?? 0) > 0 ? 'pending' : 'default'" [value]="fmtPct(d.kpis?.energyShortfallPct)" [label]="i18n.t('Energy shortfall')" />
              <ui-stat-tile role="listitem" wrap [value]="fmtPct(d.kpis?.renewableSharePct)" [label]="i18n.t('Renewable share')" />
              <ui-stat-tile role="listitem" wrap [value]="fmtPct(d.kpis?.atcLossesPct)" [label]="i18n.t('AT&C losses')" />
              <ui-stat-tile role="listitem" wrap [tone]="d.openComplaints > 0 ? 'pending' : 'default'" [value]="d.openComplaints" [label]="i18n.t('Open complaints')" link="/energy-portal/issues" />
              <ui-stat-tile role="listitem" wrap [value]="d.substations" [label]="i18n.t('Substations')" link="/energy-portal/substations" />
            </div>

            <div class="enp-grid">
              <ui-panel [title]="i18n.t('Installed capacity by source')" [description]="fmtGw(d.totalInstalledMw) + ' · ' + d.generationSites + ' ' + i18n.t('sites')">
                @if (mixSegments().length) {
                  <app-svg-donut [segments]="mixSegments()" />
                  <a hlmBtn variant="link" size="sm" class="enp-link" routerLink="/energy-portal/generation">{{ i18n.t('View all stations') }} →</a>
                } @else {
                  <p class="enp-muted">{{ i18n.t('No generation data yet.') }}</p>
                }
              </ui-panel>

              <ui-panel [title]="i18n.t('Grid KPI snapshot')">
                @if (ctx()?.canEditKpis && !editing()) {
                  <button actions hlmBtn variant="outline" size="sm" type="button" (click)="openEditor(d)">
                    <svg lucidePencil class="h-3.5 w-3.5" aria-hidden="true"></svg>{{ i18n.t('Record a snapshot') }}
                  </button>
                }
                @if (!editing()) {
                  @if (d.kpis; as k) {
                    <dl class="enp-kv">
                      <div><dt>{{ i18n.t('Peak demand') }}</dt><dd>{{ fmtMw(k.peakDemandMw) }}</dd></div>
                      <div><dt>{{ i18n.t('Collection efficiency') }}</dt><dd>{{ fmtPct(k.collectionEfficiencyPct) }}</dd></div>
                      <div><dt>{{ i18n.t('As of') }}</dt><dd>{{ k.asOf }}</dd></div>
                    </dl>
                    @if (k.source) { <p class="enp-muted">{{ i18n.t('Source') }}: {{ k.source }}</p> }
                    @if (k.note) { <ui-notice tone="muted">{{ k.note }}</ui-notice> }
                  } @else {
                    <p class="enp-muted">{{ i18n.t('No grid KPI snapshot recorded yet.') }}</p>
                  }
                } @else {
                  <!-- Ministry editor -->
                  <form class="enp-form" (ngSubmit)="save()">
                    <div class="enp-field">
                      <label hlmLabel for="enp-asof">{{ i18n.t('As of date') }}</label>
                      <input hlmInput id="enp-asof" type="date" [(ngModel)]="form.asOf" name="asOf" required />
                    </div>
                    <div class="enp-grid2">
                      <div class="enp-field"><label hlmLabel for="enp-pdm">{{ i18n.t('Peak demand met (MW)') }}</label>
                        <input hlmInput id="enp-pdm" type="number" [(ngModel)]="form.peakDemandMetMw" name="pdm" /></div>
                      <div class="enp-field"><label hlmLabel for="enp-pd">{{ i18n.t('Peak demand (MW)') }}</label>
                        <input hlmInput id="enp-pd" type="number" [(ngModel)]="form.peakDemandMw" name="pd" /></div>
                      <div class="enp-field"><label hlmLabel for="enp-sf">{{ i18n.t('Shortfall (%)') }}</label>
                        <input hlmInput id="enp-sf" type="number" step="0.01" [(ngModel)]="form.energyShortfallPct" name="sf" /></div>
                      <div class="enp-field"><label hlmLabel for="enp-rs">{{ i18n.t('Renewable share (%)') }}</label>
                        <input hlmInput id="enp-rs" type="number" step="0.01" [(ngModel)]="form.renewableSharePct" name="rs" /></div>
                      <div class="enp-field"><label hlmLabel for="enp-atc">{{ i18n.t('AT&C losses (%)') }}</label>
                        <input hlmInput id="enp-atc" type="number" step="0.01" [(ngModel)]="form.atcLossesPct" name="atc" /></div>
                      <div class="enp-field"><label hlmLabel for="enp-ce">{{ i18n.t('Collection efficiency (%)') }}</label>
                        <input hlmInput id="enp-ce" type="number" step="0.01" [(ngModel)]="form.collectionEfficiencyPct" name="ce" /></div>
                    </div>
                    <div class="enp-field"><label hlmLabel for="enp-src">{{ i18n.t('Source') }}</label>
                      <input hlmInput id="enp-src" type="text" [(ngModel)]="form.source" name="src" [placeholder]="i18n.t('e.g. TANGEDCO daily bulletin')" /></div>
                    @if (formError()) { <ui-notice tone="critical" live>{{ formError() }}</ui-notice> }
                    <div class="enp-actions">
                      <button hlmBtn type="submit" [disabled]="saving()">{{ saving() ? i18n.t('Saving…') : i18n.t('Save snapshot') }}</button>
                      <button hlmBtn variant="ghost" type="button" [disabled]="saving()" (click)="cancel()">{{ i18n.t('Cancel') }}</button>
                    </div>
                  </form>
                }
              </ui-panel>
            </div>
          </div>
        }
      </ui-async>
    </ui-dashboard-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .page-head { padding: 0 0 var(--ds-space-md); }
    .enp { display: flex; flex-direction: column; gap: var(--ds-space-lg); }
    .enp-tiles { display: grid; gap: var(--ds-space-xs); grid-template-columns: repeat(auto-fit, minmax(min(9rem, 100%), 1fr)); }
    @media (max-width: 30rem) { .enp-tiles { grid-template-columns: 1fr 1fr; } }
    .enp-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(20rem, 100%), 1fr)); gap: var(--ds-space-md); align-items: start; }
    .enp-link { align-self: flex-start; padding-inline: 0; }
    .enp-muted { margin: 0; color: var(--text-secondary); font-size: var(--ds-text-meta); }
    .enp-kv { display: flex; flex-direction: column; margin: 0; }
    .enp-kv > div { display: flex; justify-content: space-between; gap: var(--ds-space-sm); padding: var(--ds-space-xs) 0; border-top: 1px solid var(--border-soft); }
    .enp-kv > div:first-child { border-top: 0; }
    .enp-kv dt { margin: 0; color: var(--text-secondary); font-size: var(--ds-text-label); }
    .enp-kv dd { margin: 0; color: var(--text-primary); font-weight: 700; font-variant-numeric: tabular-nums; }
    .enp-form { display: flex; flex-direction: column; gap: var(--ds-space-sm); }
    .enp-grid2 { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(11rem, 100%), 1fr)); gap: var(--ds-space-sm); }
    .enp-field { display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: 0; }
    .enp-actions { display: flex; gap: var(--ds-space-xs); }
  `],
})
export class EnergyPortalHomeComponent implements OnInit {
  private readonly energy = inject(EnergyPortalService);
  private readonly cdr = inject(ChangeDetectorRef);
  readonly i18n = inject(I18nService);
  private readonly toast = inject(ToastService);

  readonly icons = { gauge: LucideGauge, down: LucideTrendingDown, leaf: LucideLeaf, activity: LucideActivity, inbox: LucideInbox, tower: LucideRadioTower };

  readonly data = signal<EnergyOverview | null>(null);
  readonly ctx = signal<EnergyPortalContext | null>(null);
  readonly loading = signal(true);
  readonly error = signal('');

  /** Sources behind /energy that failed to refresh or are behind (0 hides the alert). */
  readonly sourcesAttention = signal(0);
  readonly editing = signal(false);
  readonly saving = signal(false);
  readonly formError = signal('');
  readonly state = computed<AsyncState>(() => (this.loading() ? 'loading' : this.error() ? 'error' : 'ready'));
  form: {
    asOf: string; peakDemandMetMw?: number; peakDemandMw?: number;
    energyShortfallPct?: number; renewableSharePct?: number;
    atcLossesPct?: number; collectionEfficiencyPct?: number; source?: string;
  } = { asOf: '' };

  ngOnInit(): void {
    this.load();
    // Best effort: the alert simply stays hidden if this read fails.
    this.energy.sources().subscribe({
      next: (r) => {
        this.sourcesAttention.set(r.sources.filter((x) => x.status === 'failing' || x.status === 'late' || x.status === 'nodata').length);
        this.cdr.markForCheck();
      },
      error: () => {},
    });
  }

  load(): void {
    this.loading.set(true);
    this.error.set('');
    forkJoin({ overview: this.energy.overview(), ctx: this.energy.me() }).subscribe({
      next: ({ overview, ctx }) => {
        this.data.set(overview);
        this.ctx.set(ctx);
        this.loading.set(false);
        this.cdr.markForCheck();
      },
      error: () => {
        this.error.set(this.i18n.t('Could not load the energy overview. Please try again.'));
        this.loading.set(false);
        this.cdr.markForCheck();
      },
    });
  }

  reload(): void { this.load(); }

  readonly mixSegments = computed<DonutSegment[]>(() =>
    (this.data()?.generationMix ?? [])
      .filter((m) => m.installedMw > 0)
      .map((m) => ({ label: fuelLabel(m.fuelType, this.i18n), value: m.installedMw, colorVar: fuelColorVar(m.fuelType) }))
  );

  tierVariant(tier: string): BadgeVariants['variant'] {
    return tier === 'ministry' ? 'brand' : tier === 'circle' || tier === 'district' ? 'pending' : 'resolved';
  }

  tierLabel(tier: string): string {
    switch (tier) {
      case 'ministry': return this.i18n.t('Ministry');
      case 'circle': return this.i18n.t('Circle');
      case 'substation': return this.i18n.t('Substation');
      default: return '—';
    }
  }

  fmtMw(v: number | undefined | null): string {
    if (v == null) return '—';
    if (v >= 1000) return (v / 1000).toFixed(1) + ' GW';
    return Math.round(v) + ' MW';
  }
  fmtGw(v: number | undefined | null): string {
    if (v == null) return '—';
    return (v / 1000).toFixed(1) + ' GW';
  }
  fmtPct(v: number | undefined | null): string {
    return v == null ? '—' : v.toFixed(1) + '%';
  }

  openEditor(d: EnergyOverview): void {
    const k = d.kpis;
    this.form = {
      asOf: k?.asOf ?? '',
      peakDemandMetMw: k?.peakDemandMetMw,
      peakDemandMw: k?.peakDemandMw,
      energyShortfallPct: k?.energyShortfallPct,
      renewableSharePct: k?.renewableSharePct,
      atcLossesPct: k?.atcLossesPct,
      collectionEfficiencyPct: k?.collectionEfficiencyPct,
      source: k?.source,
    };
    this.formError.set('');
    this.editing.set(true);
  }

  cancel(): void { this.editing.set(false); }

  save(): void {
    if (!this.form.asOf) {
      this.formError.set(this.i18n.t('An as-of date is required.'));
      return;
    }
    this.saving.set(true);
    this.formError.set('');
    this.energy.upsertKpis({ ...this.form }).subscribe({
      next: () => { this.saving.set(false); this.editing.set(false); this.toast.success(this.i18n.t('Snapshot saved')); this.load(); },
      error: () => {
        this.saving.set(false);
        this.formError.set(this.i18n.t('Could not save. Please try again.'));
        this.cdr.markForCheck();
      },
    });
  }
}
