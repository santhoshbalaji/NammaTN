import { ChangeDetectionStrategy, Component, Directive, computed, input, output } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideArrowUpRight, LucidePhone } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmCard } from '@spartan-ng/helm/card';
import type { EnergyStats, GenerationStation, SubstationPoint } from '../energy-portal/energy-portal.models';
import { fuelLabel } from '../energy-portal/energy-fuel';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { SelectDirective } from '../../ui/select.directive';
import { EnergyPowerMapComponent } from './energy-power-map.component';
import { PEER_STATES, POWER_AGENCIES, POWER_SERVICES, STATE_TA, capacityMix, fmtDate, fmtNum, ordinal, peerRanks } from './energy-data';

/** Shared bits for the /energy sections. */
@Directive()
abstract class EnergySection {
  readonly i18n = injectDashboardI18n();
  readonly stats = input.required<EnergyStats>();
  readonly services = POWER_SERVICES;
  ta = () => this.i18n.lang() === 'ta';
  pick = (en: string, ta: string) => (this.ta() ? ta : en);
  n = (v: number | null | undefined, d = 0) => fmtNum(v, d);
  date = (v?: string) => fmtDate(v, this.ta());
  ord = (r: number) => ordinal(r, this.ta());
  state = (s: string) => (this.ta() ? STATE_TA[s] ?? s : s);
  gw = (mw: number) => `${fmtNum(mw / 1000, 1)} GW`;

  readonly tn = computed(() => this.stats().capacity?.states.find((s) => s.state === 'Tamil Nadu') ?? null);
  readonly india = computed(() => this.stats().capacity?.states.find((s) => s.state === 'All India') ?? null);
  readonly latest = computed(() => this.stats().daily.points.at(-1) ?? null);
  readonly mix = computed(() => {
    const tn = this.tn();
    if (!tn) return [];
    return capacityMix(tn, this.stats().renewables).map((m) => ({ ...m, pct: (m.mw * 100) / tn.totalMw, name: this.pick(m.label, m.labelTa) }));
  });
  /** Last 30 days of daily peak demand met, as bar heights against a rounded top. */
  readonly bars = computed(() => {
    const pts = this.stats().daily.points.slice(-30);
    const top = Math.ceil(Math.max(1, ...pts.map((p) => p.demandMetMw)) / 2000) * 2000;
    const peak = Math.max(0, ...pts.map((p) => p.demandMetMw));
    return {
      top,
      peak: pts.find((p) => p.demandMetMw === peak) ?? null,
      shortDays: pts.filter((p) => p.peakShortageMw > 0 || p.energyShortageMu > 0).length,
      first: pts[0]?.date,
      last: pts.at(-1)?.date,
      items: pts.map((p, i) => ({ ...p, h: (p.demandMetMw * 100) / top, latest: i === pts.length - 1, isPeak: p.demandMetMw === peak })),
    };
  });
  readonly ranks = computed(() => peerRanks(this.stats()));
  rankValue(r: { key: string; value: number }): string {
    switch (r.key) {
      case 'capacity': return this.gw(r.value);
      case 'renewable': return `${fmtNum(r.value, 1)}%`;
      case 'peak': return `${fmtNum(r.value)} MW`;
      case 'atc': return `${fmtNum(r.value, 2)}%`;
      case 'perCapita': return `${fmtNum(r.value)} kWh`;
      default: return `${fmtNum(r.value, 1)} MU`;
    }
  }
}


/** "Need help with your power supply?" — official TNPDCL services first. */
@Component({
  selector: 'app-energy-help',
  imports: [RouterLink, HlmCard, LucidePhone],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrl: './energy-sections.css',
  template: `
    <section hlmCard class="en-card en-help" aria-labelledby="en-help-h">
      <div class="en-head">
        <h2 id="en-help-h" class="en-h2">{{ i18n.t('Need help with your power supply?') }}</h2>
        <span class="en-note">{{ i18n.t('Official TNPDCL services · they open on TNPDCL’s site') }}</span>
      </div>
      <div class="en-help-grid">
        <a class="en-help-primary" [href]="services.minnagamTel">
          <strong><svg lucidePhone aria-hidden="true"></svg> {{ i18n.t('Report a power cut') }}</strong>
          <span>{{ i18n.tf('Call Minnagam {n}, any time', { n: services.minnagam }) }}</span>
        </a>
        <a class="en-help-link" [href]="services.complaint" target="_blank" rel="noopener"><strong>{{ i18n.t('Complain online') }}</strong><span>{{ i18n.t('TNPDCL complaint system') }}</span></a>
        <a class="en-help-link" [href]="services.shutdowns" target="_blank" rel="noopener"><strong>{{ i18n.t('Planned shutdowns') }}</strong><span>{{ i18n.t('By circle and date') }}</span></a>
        <a class="en-help-link" [href]="services.onlineServices" target="_blank" rel="noopener"><strong>{{ i18n.t('Pay a bill') }}</strong><span>{{ i18n.t('Bill status · tariff calculator') }}</span></a>
        <a class="en-help-link" [href]="services.newConnection" target="_blank" rel="noopener"><strong>{{ i18n.t('New connection') }}</strong><span>{{ i18n.t('Apply online') }}</span></a>
        <a class="en-help-link" [href]="services.rooftopSolar" target="_blank" rel="noopener"><strong>{{ i18n.t('Rooftop solar') }}</strong><span>{{ i18n.t('PM Surya Ghar subsidy') }}</span></a>
      </div>
      <p class="en-note">{{ i18n.t('Not resolved? Take it to the Consumer Grievance Redressal Forum, then the Electricity Ombudsman (TNERC).') }}
        <a [routerLink]="[]" [queryParams]="{ view: 'services' }" queryParamsHandling="merge">{{ i18n.t('How to escalate') }} →</a></p>
    </section>
  `,
})
export class EnergyHelpComponent {
  readonly i18n = injectDashboardI18n();
  readonly services = POWER_SERVICES;
}

/** Overview: at a glance, 30-day demand, capacity mix, ranks, the utility, sources. */
@Component({
  selector: 'app-energy-overview',
  imports: [RouterLink, HlmCard, LucideArrowUpRight, EnergyHelpComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrl: './energy-sections.css',
  template: `
    <div class="en">
      <app-energy-help />

      <section class="en-glance" aria-labelledby="en-glance-h">
        <h2 id="en-glance-h" class="en-h2">{{ i18n.t('Tamil Nadu’s power at a glance') }}</h2>
        <div class="en-glance-grid">
          @if (latest(); as d) {
            <a hlmCard class="en-card en-fact" [routerLink]="[]" [queryParams]="{ view: 'supply' }" queryParamsHandling="merge">
              <span class="en-label">{{ i18n.t('Peak demand met') }}</span>
              <span class="en-row"><span class="en-fig">{{ n(d.demandMetMw) }} MW</span><span class="en-period">{{ date(d.date) }}</span></span>
              <span class="en-meaning">{{ i18n.t('The most power drawn at one moment that day.') }} {{ d.peakShortageMw > 0 ? i18n.tf('Shortage: {n} MW.', { n: n(d.peakShortageMw) }) : i18n.t('No shortage.') }}</span>
              <span class="en-src">{{ i18n.t('Grid-India daily report') }}</span>
            </a>
          }
          @if (tn(); as t) {
            <a hlmCard class="en-card en-fact" [routerLink]="[]" [queryParams]="{ view: 'capacity' }" queryParamsHandling="merge">
              <span class="en-label">{{ i18n.t('Installed capacity') }}</span>
              <span class="en-row"><span class="en-fig">{{ gw(t.totalMw) }}</span><span class="en-period">{{ date(stats().capacity?.asOf) }}</span></span>
              <span class="en-meaning">{{ i18n.t('Power stations located in Tamil Nadu.') }} @if (capRank(); as r) { {{ i18n.tf('{rank} of 8 large states.', { rank: ord(r) }) }} }</span>
              <span class="en-src">CEA</span>
            </a>
            <a hlmCard class="en-card en-fact" [routerLink]="[]" [queryParams]="{ view: 'capacity' }" queryParamsHandling="merge">
              <span class="en-label">{{ i18n.t('Renewable share of capacity') }}</span>
              <span class="en-row"><span class="en-fig">{{ n(t.renewableSharePct, 1) }}%</span><span class="en-period">{{ date(stats().capacity?.asOf) }}</span></span>
              <span class="en-meaning">{{ i18n.t('Wind, solar, hydro and bio-power.') }} @if (india(); as ind) { {{ i18n.tf('India: {n}%.', { n: n(ind.renewableSharePct, 1) }) }} }</span>
              <span class="en-src">CEA</span>
            </a>
          }
          @if (stats().utility; as u) {
            <a hlmCard class="en-card en-fact" [routerLink]="[]" [queryParams]="{ view: 'compare' }" queryParamsHandling="merge">
              <span class="en-label">{{ i18n.t('Power lost or not paid for') }}</span>
              <span class="en-row"><span class="en-fig">{{ n(u.atcLossPct, 2) }}%</span><span class="en-period">{{ u.year }}</span></span>
              <span class="en-meaning">{{ i18n.t('AT&C loss at TNPDCL, the distribution company. Lower is better.') }}</span>
              <span class="en-src">PFC</span>
            </a>
          }
        </div>
      </section>

      <div class="en-pair">
        @if (bars().items.length) {
          <section hlmCard class="en-card" aria-labelledby="en-demand-h">
            <div class="en-head">
              <div>
                <h2 id="en-demand-h" class="en-h2">{{ i18n.tf('Daily peak demand met · last {n} days', { n: bars().items.length }) }}</h2>
                <p class="en-meaning">{{ i18n.t('The most power drawn at one moment each day, in megawatts (MW).') }}</p>
              </div>
              <span class="en-ok">{{ bars().shortDays ? i18n.tf('Shortage on {n} days', { n: bars().shortDays }) : i18n.t('No shortage on any day') }}</span>
            </div>
            <div class="en-bars" role="img" [attr.aria-label]="barsLabel()">
              @for (b of bars().items; track b.date) {
                <span class="en-bar" [class.is-latest]="b.latest" [class.is-peak]="b.isPeak" [style.height.%]="b.h" [attr.title]="date(b.date) + ': ' + n(b.demandMetMw) + ' MW'"></span>
              }
            </div>
            <div class="en-axis"><span>{{ date(bars().first) }}</span>
              @if (bars().peak; as p) { <span>{{ i18n.tf('Highest: {n} MW on {date}', { n: n(p.demandMetMw), date: date(p.date) }) }}</span> }
              <span>{{ date(bars().last) }}</span></div>
            <span class="en-src">{{ i18n.t('Grid-India daily power supply position · refreshed every day') }}</span>
          </section>
        }
        @if (mix().length) {
          <section hlmCard class="en-card" aria-labelledby="en-mix-h">
            <h2 id="en-mix-h" class="en-h2">{{ i18n.t('Where the capacity comes from') }}</h2>
            <p class="en-meaning">{{ i18n.tf('{mw} MW of power stations located in Tamil Nadu · {date}', { mw: n(tn()?.totalMw), date: date(stats().capacity?.asOf) }) }}</p>
            <div class="en-stack" role="img" [attr.aria-label]="i18n.t('Capacity by source')">
              @for (m of mix(); track m.key) { <span [style.width.%]="m.pct" [style.background]="'var(' + m.color + ')'"></span> }
            </div>
            <ul class="en-legend">
              @for (m of mix(); track m.key) {
                <li><span class="en-sw" [style.background]="'var(' + m.color + ')'" aria-hidden="true"></span><span>{{ m.name }}</span><strong>{{ n(m.mw) }} MW</strong><span class="en-pct">{{ n(m.pct, 1) }}%</span></li>
              }
            </ul>
            <span class="en-src">{{ i18n.t('CEA installed capacity (monthly) · renewables split by MNRE') }}</span>
          </section>
        }
      </div>

      @if (ranks().length) {
        <section hlmCard class="en-card" aria-labelledby="en-cmp-h">
          <div class="en-head">
            <div>
              <h2 id="en-cmp-h" class="en-h2">{{ i18n.t('How Tamil Nadu compares') }}</h2>
              <p class="en-meaning">{{ i18n.t('Among Maharashtra, Gujarat, Karnataka, Uttar Pradesh, Telangana, Andhra Pradesh and Kerala') }}</p>
            </div>
            <a class="en-link" [routerLink]="[]" [queryParams]="{ view: 'compare' }" queryParamsHandling="merge">{{ i18n.t('See all comparisons') }} →</a>
          </div>
          <ol class="en-ranks">
            @for (r of ranks(); track r.key) {
              <li class="en-rank">
                <span class="en-rank-badge" [attr.data-tone]="r.rank === 1 ? 'first' : r.rank <= 3 ? 'top' : 'rest'">{{ i18n.tf('{rank} of 8', { rank: ord(r.rank) }) }}</span>
                <span class="en-label">{{ pick(r.label, r.labelTa) }}@if (r.better === 'low') { <span class="en-note"> · {{ i18n.t('lowest is 1st') }}</span> }</span>
                <strong class="en-rank-val">{{ rankValue(r) }}</strong>
                <span class="en-src">{{ r.periodLabel || date(r.period) }}</span>
              </li>
            }
          </ol>
        </section>
      }

      @if (stats().utility; as u) {
        <section hlmCard class="en-card" aria-labelledby="en-util-h">
          <h2 id="en-util-h" class="en-h2">{{ i18n.t('How the power company is doing') }}</h2>
          <p class="en-meaning">{{ i18n.tf('{utility}, the distribution company · {year}', { utility: u.utility, year: u.year }) }}</p>
          <dl class="en-dl">
            <div><dt>{{ i18n.t('Power lost or not paid for (AT&C loss)') }}</dt><dd>{{ n(u.atcLossPct, 2) }}%</dd></div>
            <div><dt>{{ i18n.t('Bills collected') }}</dt><dd>{{ n(u.collectionEfficiencyPct, 2) }}%</dd></div>
            <div><dt>{{ i18n.t('Units billed of units supplied') }}</dt><dd>{{ n(u.billingEfficiencyPct, 2) }}%</dd></div>
          </dl>
          <a class="en-src en-ext" [href]="u.sourceUrl" target="_blank" rel="noopener">PFC · {{ i18n.t('Performance of Power Utilities') }} {{ u.year }}{{ u.sourcePage ? ', ' + u.sourcePage : '' }} <svg lucideArrowUpRight aria-hidden="true"></svg></a>
        </section>
      }
    </div>
  `,
})
export class EnergyOverviewComponent extends EnergySection {
  readonly capRank = computed(() => this.ranks().find((r) => r.key === 'capacity')?.rank ?? null);
  readonly barsLabel = computed(() => {
    const b = this.bars();
    return this.i18n.tf('Daily peak demand met in Tamil Nadu from {from} to {to}', { from: this.date(b.first), to: this.date(b.last) });
  });
}

/** Supply & demand: the 60-day series, a table, and the peers on the latest day. */
@Component({
  selector: 'app-energy-supply',
  imports: [HlmCard, LucideArrowUpRight, DataTableComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrl: './energy-sections.css',
  template: `
    <div class="en">
      <p class="en-lead"><strong>{{ i18n.t('Supply and demand') }}</strong> — {{ i18n.t('MW is power at one moment; MU (million units = million kWh) is electricity over a day. Figures are from the national grid operator’s daily report for the previous day.') }}</p>
      <section hlmCard class="en-card" aria-labelledby="en-sup-h">
        <h2 id="en-sup-h" class="en-h2">{{ i18n.t('Peak demand met and shortages') }}</h2>
        <ui-data-table [columns]="cols()" [rows]="rows()" [rowKey]="key" [pageSize]="15" [pageSizes]="[15, 30, 60]" [caption]="i18n.t('Daily supply position, Tamil Nadu')" />
        <a class="en-src en-ext" [href]="stats().daily.sourceUrl || sourceIndex" target="_blank" rel="noopener">{{ i18n.t('Grid-India daily power supply position') }} <svg lucideArrowUpRight aria-hidden="true"></svg></a>
      </section>
      @if (peers().length) {
        <section hlmCard class="en-card" aria-labelledby="en-peer-h">
          <h2 id="en-peer-h" class="en-h2">{{ i18n.tf('Peak demand met across states · {date}', { date: date(peers()[0].date) }) }}</h2>
          <ol class="en-hbars">
            @for (p of peers(); track p.state) {
              <li [class.is-tn]="p.state === 'Tamil Nadu'"><span>{{ state(p.state) }}</span><span class="en-hbar" aria-hidden="true"><i [style.width.%]="p.w"></i></span><strong>{{ n(p.demandMetMw) }} MW</strong></li>
            }
          </ol>
        </section>
      }
    </div>
  `,
})
export class EnergySupplyComponent extends EnergySection {
  readonly sourceIndex = 'https://grid-india.in/en/reports/daily-psp-report';
  readonly key = (r: { date: string }) => r.date;
  readonly rows = computed(() => [...this.stats().daily.points].reverse());
  readonly cols = computed<DataTableColumn<{ date: string; demandMetMw: number; peakShortageMw: number; energyMetMu: number; energyShortageMu: number }>[]>(() => [
    { key: 'date', header: this.i18n.t('Date'), sortable: true, value: (r) => this.date(r.date) },
    { key: 'demandMetMw', header: this.i18n.t('Peak demand met (MW)'), sortable: true, align: 'end', value: (r) => this.n(r.demandMetMw) },
    { key: 'peakShortageMw', header: this.i18n.t('Shortage at peak (MW)'), sortable: true, align: 'end', value: (r) => this.n(r.peakShortageMw) },
    { key: 'energyMetMu', header: this.i18n.t('Electricity supplied (MU)'), sortable: true, align: 'end', value: (r) => this.n(r.energyMetMu, 1) },
    { key: 'energyShortageMu', header: this.i18n.t('Not supplied (MU)'), sortable: true, align: 'end', value: (r) => this.n(r.energyShortageMu, 2) },
  ]);
  readonly peers = computed(() => {
    const ps = [...this.stats().daily.peers].sort((a, b) => b.demandMetMw - a.demandMetMw);
    const max = Math.max(1, ...ps.map((p) => p.demandMetMw));
    return ps.map((p) => ({ ...p, w: (p.demandMetMw * 100) / max }));
  });
}

/** Capacity: mix, ownership, renewables by source, the station directory. */
@Component({
  selector: 'app-energy-capacity',
  imports: [HlmCard, LucideArrowUpRight, DataTableComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrl: './energy-sections.css',
  template: `
    <div class="en">
      @if (tn(); as t) {
        <section hlmCard class="en-card" aria-labelledby="en-cap-h">
          <h2 id="en-cap-h" class="en-h2">{{ i18n.tf('Installed capacity: {gw}', { gw: gw(t.totalMw) }) }}</h2>
          <p class="en-meaning">{{ i18n.tf('Power stations physically located in Tamil Nadu on {date}, by source. {pct}% is renewable including hydro.', { date: date(stats().capacity?.asOf), pct: n(t.renewableSharePct, 1) }) }}</p>
          <div class="en-stack en-stack--tall" role="img" [attr.aria-label]="i18n.t('Capacity by source')">
            @for (m of mix(); track m.key) { <span [style.width.%]="m.pct" [style.background]="'var(' + m.color + ')'"></span> }
          </div>
          <ul class="en-legend en-legend--cols">
            @for (m of mix(); track m.key) {
              <li><span class="en-sw" [style.background]="'var(' + m.color + ')'" aria-hidden="true"></span><span>{{ m.name }}</span><strong>{{ n(m.mw) }} MW</strong><span class="en-pct">{{ n(m.pct, 1) }}%</span></li>
            }
          </ul>
          @if (stats().capacity; as c) {
            <h3 class="en-h3">{{ i18n.t('Who owns it') }}</h3>
            <dl class="en-dl en-dl--3">
              <div><dt>{{ i18n.t('State government') }}</dt><dd>{{ n(c.stateSectorMw) }} MW</dd></div>
              <div><dt>{{ i18n.t('Private companies') }}</dt><dd>{{ n(c.privateSectorMw) }} MW</dd></div>
              <div><dt>{{ i18n.t('Central government') }}</dt><dd>{{ n(c.centralSectorMw) }} MW</dd></div>
            </dl>
            <a class="en-src en-ext" [href]="c.sourceUrl" target="_blank" rel="noopener">CEA · {{ i18n.t('location-wise installed capacity') }} <svg lucideArrowUpRight aria-hidden="true"></svg></a>
          }
        </section>
      }
      @if (stats().renewables; as r) {
        <section hlmCard class="en-card" aria-labelledby="en-re-h">
          <h2 id="en-re-h" class="en-h2">{{ i18n.t('Renewable energy by source') }}</h2>
          <dl class="en-dl en-dl--3">
            <div><dt>{{ i18n.t('Wind') }}</dt><dd>{{ n(r.windMw) }} MW</dd></div>
            <div><dt>{{ i18n.t('Solar (ground-mounted)') }}</dt><dd>{{ n(r.solarGroundMw) }} MW</dd></div>
            <div><dt>{{ i18n.t('Rooftop solar') }}</dt><dd>{{ n(r.solarRooftopMw) }} MW</dd></div>
            <div><dt>{{ i18n.t('Off-grid solar & solar pumps') }}</dt><dd>{{ n(r.solarOffgridMw) }} MW</dd></div>
            <div><dt>{{ i18n.t('Bio-power') }}</dt><dd>{{ n(r.bioMw) }} MW</dd></div>
            <div><dt>{{ i18n.t('Small hydro') }}</dt><dd>{{ n(r.smallHydroMw) }} MW</dd></div>
          </dl>
          <a class="en-src en-ext" [href]="r.sourceUrl" target="_blank" rel="noopener">MNRE · {{ date(r.asOf) }} <svg lucideArrowUpRight aria-hidden="true"></svg></a>
        </section>
      }
      @if (stations().length) {
        <section hlmCard class="en-card" aria-labelledby="en-st-h">
          <h2 id="en-st-h" class="en-h2">{{ i18n.t('Major power stations') }}</h2>
          <p class="en-meaning">{{ i18n.t('A directory of large stations, not the full statewide capacity above.') }}</p>
          <ui-data-table [columns]="stCols()" [rows]="stations()" [rowKey]="stKey" [pageSize]="10" [pageSizes]="[10, 25, 50]" [caption]="i18n.t('Major power stations')" />
        </section>
      }
    </div>
  `,
})
export class EnergyCapacityComponent extends EnergySection {
  readonly stations = input<GenerationStation[]>([]);
  readonly stKey = (s: GenerationStation) => s.id;
  readonly stCols = computed<DataTableColumn<GenerationStation>[]>(() => [
    { key: 'name', header: this.i18n.t('Station'), sortable: true, value: (s) => s.name },
    { key: 'fuel', header: this.i18n.t('Fuel'), sortable: true, value: (s) => fuelLabel(s.fuelType, this.i18n) },
    { key: 'utility', header: this.i18n.t('Operator'), sortable: true, value: (s) => s.utility || '—' },
    { key: 'district', header: this.i18n.t('District'), sortable: true, value: (s) => s.districtName || '—' },
    { key: 'mw', header: this.i18n.t('Capacity (MW)'), sortable: true, align: 'end', value: (s) => s.installedMw ?? 0 },
  ]);
}

/** Compare states: one measure at a time, ranked, from the official series. */
@Component({
  selector: 'app-energy-compare',
  imports: [HlmCard, LucideArrowUpRight, FilterChipsComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrl: './energy-sections.css',
  template: `
    <div class="en">
      <section hlmCard class="en-card" aria-labelledby="en-cmpx-h">
        <h2 id="en-cmpx-h" class="en-h2">{{ i18n.t('Compare states') }}</h2>
        <p class="en-meaning">{{ i18n.t('Tamil Nadu and seven other large states. Within each measure, every state uses the same date and definition.') }}</p>
        <ui-filter-chips controlled wrap [options]="options()" [value]="current().key" [ariaLabel]="i18n.t('Choose a measure')" (picked)="measureChange.emit($event)" />
        <h3 class="en-h3">{{ current().label }} · {{ current().period }}</h3>
        <p class="en-meaning">{{ current().means }}</p>
        <ol class="en-hbars">
          @for (r of current().rows; track r.state; let i = $index) {
            <li [class.is-tn]="r.state === 'Tamil Nadu'"><span>{{ i + 1 }}. {{ state(r.state) }}</span><span class="en-hbar" aria-hidden="true"><i [style.width.%]="r.w"></i></span><strong>{{ r.text }}</strong></li>
          }
        </ol>
        @if (current().india) { <p class="en-note">{{ i18n.t('India') }}: <strong>{{ current().india }}</strong></p> }
        <a class="en-src en-ext" [href]="current().url" target="_blank" rel="noopener">{{ current().source }} <svg lucideArrowUpRight aria-hidden="true"></svg></a>
      </section>

      @if (grades(); as g) {
        <section hlmCard class="en-card" aria-labelledby="en-grades-h">
          <h2 id="en-grades-h" class="en-h2">{{ i18n.t('How the power utilities are rated') }} · {{ g.year }}</h2>
          <p class="en-meaning">{{ i18n.tf('Every year the Power Finance Corporation grades each electricity distribution company from A+ (best) to D on its finances, operations and governance. {n} companies were rated. These are the state-owned companies of the eight states.', { n: g.of }) }}</p>
          <ul class="en-grades">
            @for (s of g.states; track s.state) {
              <li [class.is-tn]="s.state === 'Tamil Nadu'">
                <span class="en-label">{{ state(s.state) }}</span>
                <span class="en-grade-list">
                  @for (u of s.utilities; track u.utility) {
                    <span class="en-grade" [attr.data-band]="band(u.grade)" [title]="i18n.tf('Score {score} · rank {rank} of {n}', { score: u.score, rank: u.rank, n: g.of })">
                      <b>{{ u.grade }}</b> {{ u.utility }}
                    </span>
                  }
                </span>
              </li>
            }
          </ul>
          @if (g.tn; as tn) {
            <p class="en-note">{{ i18n.tf('TNPDCL scored {score} and ranked {rank} of {n}, up from grade C the year before.', { score: tn.score, rank: tn.rank, n: g.of }) }}</p>
          }
          <a class="en-src en-ext" [href]="g.url" target="_blank" rel="noopener">{{ i18n.t('PFC 14th Integrated Rating') }} · {{ g.pages }} <svg lucideArrowUpRight aria-hidden="true"></svg></a>
        </section>
      }
    </div>
  `,
})
export class EnergyCompareComponent extends EnergySection {
  readonly measure = input('');
  readonly measureChange = output<string>();

  private readonly measures = computed(() => {
    const st = this.stats();
    const caps = (st.capacity?.states ?? []).filter((s) => (PEER_STATES as readonly string[]).includes(s.state));
    const india = st.capacity?.states.find((s) => s.state === 'All India');
    const asOf = this.date(st.capacity?.asOf);
    const day = st.daily.peers[0]?.date;
    const build = (vals: { state: string; v: number }[], fmt: (v: number) => string, better: 'high' | 'low' = 'high') => {
      const sorted = [...vals].sort((a, b) => (better === 'high' ? b.v - a.v : a.v - b.v));
      const max = Math.max(1, ...sorted.map((x) => x.v));
      return sorted.map((x) => ({ state: x.state, w: (x.v * 100) / max, text: fmt(x.v) }));
    };
    const annual = (key: string) => st.annual?.measures.find((m) => m.key === key);
    const peerVals = (key: string) => (annual(key)?.values ?? [])
      .filter((v) => (PEER_STATES as readonly string[]).includes(v.state)).map((v) => ({ state: v.state, v: v.value }));
    const src = (key: string, name: string) => {
      const m = annual(key);
      return { period: m?.periodLabel ?? '', source: m?.sourcePage ? `${name} · ${m.sourcePage}` : name, url: m?.sourceUrl ?? '' };
    };
    const hours = (v: number) => this.i18n.tf('{h} h', { h: fmtNum(v, 1) });
    return [
      { key: 'capacity', label: this.i18n.t('Installed capacity'), period: asOf, means: this.i18n.t('Power stations physically located in each state.'),
        rows: build(caps.map((s) => ({ state: s.state, v: s.totalMw })), (v) => this.gw(v)), india: india ? this.gw(india.totalMw) : '',
        source: 'CEA', url: st.capacity?.sourceUrl ?? '' },
      { key: 'renewable', label: this.i18n.t('Renewable share of capacity'), period: asOf, means: this.i18n.t('Hydro, wind, solar and bio-power as a share of installed capacity.'),
        rows: build(caps.map((s) => ({ state: s.state, v: s.renewableSharePct })), (v) => `${fmtNum(v, 1)}%`), india: india ? `${fmtNum(india.renewableSharePct, 1)}%` : '',
        source: 'CEA', url: st.capacity?.sourceUrl ?? '' },
      { key: 'peak', label: this.i18n.t('Peak demand met'), period: this.date(day), means: this.i18n.t('The most power each state drew at one moment that day.'),
        rows: build(st.daily.peers.map((p) => ({ state: p.state, v: p.demandMetMw })), (v) => `${fmtNum(v)} MW`), india: '',
        source: this.i18n.t('Grid-India daily report'), url: st.daily.sourceUrl },
      { key: 'energy', label: this.i18n.t('Electricity supplied in a day'), period: this.date(day), means: this.i18n.t('Million units (MU, million kWh) supplied in each state that day.'),
        rows: build(st.daily.peers.map((p) => ({ state: p.state, v: p.energyMetMu })), (v) => `${fmtNum(v, 1)} MU`), india: '',
        source: this.i18n.t('Grid-India daily report'), url: st.daily.sourceUrl },
      { key: 'atc', label: this.i18n.t('Power lost or unpaid (AT&C)'), ...src('atc', 'PFC'),
        means: this.i18n.t('Of every 100 units bought by the state-owned power companies, how many were lost in the wires, stolen or never paid for. Lower is better, so the lowest is listed first.'),
        rows: build(peerVals('atc'), (v) => `${fmtNum(v, 2)}%`, 'low'), india: annual('atc')?.india != null ? `${fmtNum(annual('atc')!.india!, 2)}%` : '' },
      { key: 'hoursRural', label: this.i18n.t('Hours of supply in villages'), ...src('hoursRural', this.i18n.t('Ministry of Power')),
        means: this.i18n.t('Average hours of power a day in rural areas, as reported to Parliament.'),
        rows: build(peerVals('hoursRural'), hours), india: annual('hoursRural')?.india != null ? hours(annual('hoursRural')!.india!) : '' },
      { key: 'hoursUrban', label: this.i18n.t('Hours of supply in towns'), ...src('hoursUrban', this.i18n.t('Ministry of Power')),
        means: this.i18n.t('Average hours of power a day in urban areas, as reported to Parliament.'),
        rows: build(peerVals('hoursUrban'), hours), india: annual('hoursUrban')?.india != null ? hours(annual('hoursUrban')!.india!) : '' },
      { key: 'perCapita', label: this.i18n.t('Electricity use per person'), ...src('perCapita', 'CEA'),
        means: this.i18n.t('All electricity used in the state in a year, including by industry, divided by its population.'),
        rows: build(peerVals('perCapita'), (v) => `${fmtNum(v)} kWh`), india: annual('perCapita')?.india != null ? `${fmtNum(annual('perCapita')!.india!)} kWh` : '' },
      { key: 'rooftop', label: this.i18n.t('Rooftop solar on homes'), ...src('rooftop', 'MNRE'),
        means: this.i18n.t('Home rooftop solar systems installed under PM Surya Ghar since February 2024. A count, so bigger states have more.'),
        rows: build(peerVals('rooftop'), (v) => fmtNum(v)), india: annual('rooftop')?.india != null ? fmtNum(annual('rooftop')!.india!) : '' },
    ].filter((m) => m.rows.length);
  });
  /** Utility grades grouped by state, Tamil Nadu first, then by best grade. */
  readonly grades = computed(() => {
    const a = this.stats().annual;
    if (!a?.grades.length) return null;
    const byState = new Map<string, typeof a.grades>();
    for (const g of a.grades) byState.set(g.state, [...(byState.get(g.state) ?? []), g]);
    const states = [...byState].map(([state, utilities]) => ({ state, utilities: [...utilities].sort((x, y) => x.rank - y.rank) }))
      .sort((x, y) => (x.state === 'Tamil Nadu' ? -1 : y.state === 'Tamil Nadu' ? 1 : x.utilities[0].rank - y.utilities[0].rank));
    return { year: a.gradesYear, of: a.gradesOf, url: a.gradesUrl, pages: a.gradesPages, states, tn: a.grades.find((g) => g.utility === 'TNPDCL') ?? null };
  });
  band(grade: string): string {
    if (grade.startsWith('A')) return 'a';
    if (grade.startsWith('B')) return 'b';
    return 'c';
  }
  readonly current = computed(() => this.measures().find((m) => m.key === this.measure()) ?? this.measures()[0]);
  readonly options = computed<FilterChipOption[]>(() => this.measures().map((m) => ({ value: m.key, label: m.label })));
}

/** Your area: the map plus the district's stations and substations. */
@Component({
  selector: 'app-energy-area',
  imports: [RouterLink, HlmCard, SelectDirective, EnergyPowerMapComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrl: './energy-sections.css',
  template: `
    <div class="en">
      <section hlmCard class="en-card" aria-labelledby="en-area-h">
        <div class="en-head">
          <div>
            <h2 id="en-area-h" class="en-h2">{{ i18n.t('Power in your area') }}</h2>
            <p class="en-meaning">{{ i18n.t('Major power stations by source, and substations from the state GIS. Pick a district to zoom in.') }}</p>
          </div>
          <label class="en-field"><span>{{ i18n.t('District') }}</span>
            <select hlmSelect (change)="districtChange.emit($any($event.target).value)">
              <option value="" [selected]="!district()">{{ i18n.t('All districts') }}</option>
              @for (d of districts(); track d) { <option [value]="d" [selected]="d === district()">{{ d }}</option> }
            </select>
          </label>
        </div>
        <div class="en-map"><app-energy-power-map [stations]="stations()" [substations]="substations()" [district]="district()" /></div>
      </section>
      @if (district()) {
        <div class="en-pair">
          <section hlmCard class="en-card" aria-labelledby="en-ast-h">
            <h2 id="en-ast-h" class="en-h2">{{ i18n.tf('Power stations in {d}', { d: district() }) }}</h2>
            @if (areaStations().length) {
              <ul class="en-list">
                @for (s of areaStations(); track s.id) { <li><span>{{ s.name }}</span><span class="en-note">{{ fuel(s.fuelType) }} · {{ n(s.installedMw) }} MW</span></li> }
              </ul>
            } @else { <p class="en-meaning">{{ i18n.t('No major power station is listed in this district.') }}</p> }
          </section>
          <section hlmCard class="en-card" aria-labelledby="en-asub-h">
            <h2 id="en-asub-h" class="en-h2">{{ i18n.tf('{n} substations in {d}', { n: areaSubs().length, d: district() }) }}</h2>
            <ul class="en-list">
              @for (s of areaSubs().slice(0, 12); track s.id) {
                <li><a [routerLink]="['/energy/substations', s.id]">{{ s.name }}</a><span class="en-note">{{ s.voltageKv ? s.voltageKv + ' kV' : '' }}{{ s.openIssues ? ' · ' + i18n.tf('{n} open reports', { n: s.openIssues }) : '' }}</span></li>
              }
            </ul>
            @if (areaSubs().length > 12) { <p class="en-note">{{ i18n.tf('Showing the 12 highest-voltage of {n}.', { n: areaSubs().length }) }}</p> }
          </section>
        </div>
      }
    </div>
  `,
})
export class EnergyAreaComponent {
  readonly i18n = injectDashboardI18n();
  readonly stations = input<GenerationStation[]>([]);
  readonly substations = input<SubstationPoint[]>([]);
  /** District name from the URL; anything not in the data reads as "all districts". */
  readonly districtParam = input('', { alias: 'district' });
  readonly districtChange = output<string>();
  readonly district = computed(() => (this.districts().includes(this.districtParam()) ? this.districtParam() : ''));
  n = (v: number | null | undefined) => fmtNum(v);
  fuel = (f: string) => fuelLabel(f, this.i18n);
  readonly districts = computed(() =>
    [...new Set([...this.substations().map((s) => s.districtName), ...this.stations().map((s) => s.districtName)].filter((d): d is string => !!d))].sort(),
  );
  readonly areaStations = computed(() => this.stations().filter((s) => s.districtName === this.district()).sort((a, b) => (b.installedMw ?? 0) - (a.installedMw ?? 0)));
  readonly areaSubs = computed(() => this.substations().filter((s) => s.districtName === this.district()).sort((a, b) => (b.voltageKv ?? 0) - (a.voltageKv ?? 0)));
}

/** Services: every official route, and who runs what. */
@Component({
  selector: 'app-energy-services',
  imports: [HlmCard, EnergyHelpComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrl: './energy-sections.css',
  template: `
    <div class="en">
      <app-energy-help />
      <section hlmCard class="en-card" aria-labelledby="en-esc-h">
        <h2 id="en-esc-h" class="en-h2">{{ i18n.t('If your complaint is not resolved') }}</h2>
        <ol class="en-steps">
          <li><strong>{{ i18n.t('Complain to TNPDCL') }}</strong> — {{ i18n.tf('call Minnagam {n} or use the online complaint system, and note the complaint number.', { n: services.minnagam }) }}</li>
          <li><strong>{{ i18n.t('Consumer Grievance Redressal Forum') }}</strong> — <a [href]="services.cgrf" target="_blank" rel="noopener">{{ i18n.t('file with the forum online') }}</a>.</li>
          <li><strong>{{ i18n.t('Electricity Ombudsman') }}</strong> — {{ i18n.t('appeal a forum order within 30 days, through') }} <a [href]="services.tnerc" target="_blank" rel="noopener">TNERC</a>.</li>
        </ol>
        <p class="en-note">{{ i18n.t('Rooftop solar:') }} <a [href]="services.rooftopGuide" target="_blank" rel="noopener">{{ i18n.t('TNPDCL’s guide to PM Surya Ghar') }}</a>.</p>
      </section>
      <section hlmCard class="en-card" aria-labelledby="en-who-h">
        <h2 id="en-who-h" class="en-h2">{{ i18n.t('Who runs what') }}</h2>
        <ul class="en-orgs">
          @for (o of agencies; track o.name) { <li><strong>{{ o.name }}</strong><span>{{ pick(o.role, o.roleTa) }}</span></li> }
        </ul>
        <p class="en-note">{{ i18n.t('TANGEDCO was restructured in 2024: TNPDCL now handles distribution and consumers; TNPGCL and TNGECL run the State’s power stations.') }}</p>
      </section>
    </div>
  `,
})
export class EnergyServicesComponent {
  readonly i18n = injectDashboardI18n();
  readonly services = POWER_SERVICES;
  readonly agencies = POWER_AGENCIES;
  pick = (en: string, ta: string) => (this.i18n.lang() === 'ta' ? ta : en);
}

/** Sources: every feed with its cadence and latest data. */
@Component({
  selector: 'app-energy-sources',
  imports: [HlmCard, HlmBadge, LucideArrowUpRight],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrl: './energy-sections.css',
  template: `
    <div class="en">
      <p class="en-lead"><strong>{{ i18n.t('Where every figure comes from') }}</strong> — {{ i18n.t('Official publications only. Daily and monthly sources refresh themselves; annual ones are updated when the next edition is published.') }}</p>
      <ul class="en-sources">
        @for (s of stats().sources; track s.key) {
          <li hlmCard class="en-card">
            <div class="en-head"><span hlmBadge variant="outline">{{ cadence(s.cadence) }}</span>@if (s.dataAsOf) { <span class="en-note">{{ i18n.t('Data as of') }} {{ date(s.dataAsOf) }}</span> }</div>
            <h3 class="en-h3">{{ s.name }}</h3>
            @if (s.methodology) { <p class="en-meaning">{{ s.methodology }}</p> }
            <a class="en-src en-ext" [href]="s.url" target="_blank" rel="noopener">{{ s.publisher }} <svg lucideArrowUpRight aria-hidden="true"></svg></a>
          </li>
        }
      </ul>
      <p class="en-note">{{ i18n.t('NammaTN is independent and not affiliated with the Government of Tamil Nadu. Verify important decisions against the linked official source.') }}</p>
    </div>
  `,
})
export class EnergySourcesComponent extends EnergySection {
  cadence(c: string): string {
    if (c.startsWith('daily')) return this.i18n.t('Every day');
    if (c.startsWith('monthly')) return this.i18n.t('Every month');
    if (c.startsWith('annual')) return this.i18n.t('Once a year');
    return c;
  }
}
