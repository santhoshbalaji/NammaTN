import { ChangeDetectionStrategy, Component, computed, input, output, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideArrowUpRight } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmToggleGroup, HlmToggleGroupItem } from '@spartan-ng/helm/toggle-group';
import type { DistrictIndustry, IndustriesOverview, IndustryMapMetric } from '../../core/industries/industries.models';
import { DistrictChoroplethComponent } from '../../shared/portal-geo/district-choropleth.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SelectDirective } from '../../ui/select.directive';
import { formatCompareValue } from './industries-compare.component';
import { COMPARE_MEASURES, INDUSTRIES_COMPARE_TA, TN_HEADLINES, tnRank } from './industries-compare.data';
import { INDUSTRIES_DISTRICT_TA, INDUSTRY_SERVICES } from './industries-district.data';
import { INDUSTRIES_OVERVIEW_TA } from './industries-overview.i18n';

type MapMetric = Extract<IndustryMapMetric, 'udyamTotal' | 'manufacturingGvaCrore' | 'industrialAvailableAcres'>;

/** Short names for the rank scorecard (Compare states keeps the full labels). */
const RANK_LABELS: Record<string, [string, string]> = {
  growth: ['Economic growth', 'பொருளாதார வளர்ச்சி'],
  income: ['Income per person', 'நபர்வாரி வருமானம்'],
  manufacturing: ['Manufacturing share', 'உற்பத்தித் துறையின் பங்கு'],
  factories: ['Factories', 'தொழிற்சாலைகள்'],
  factoryJobs: ['People in factories', 'தொழிற்சாலைப் பணியாளர்கள்'],
  exports: ['Goods exports', 'பொருள் ஏற்றுமதி'],
  electronics: ['Electronics exports', 'மின்னணு ஏற்றுமதி'],
  workforce: ['Working or seeking work', 'வேலை செய்வோர் / தேடுவோர்'],
  unemployment: ['Unemployment (lower is better)', 'வேலையின்மை (குறைவு நல்லது)'],
};

/**
 * The Industries Overview (`/industries`): one screen that answers "how is
 * Tamil Nadu's industry doing?" and previews every subpage — at a glance
 * (three dated facts + a district finder), the latest official update, how
 * Tamil Nadu ranks among eight large states, investment announced vs in
 * production, a live district map, industrial land, who to approach and how
 * fresh the sources are. Every figure carries its period and source; all of
 * it is computed from the API payload and the verified comparison snapshot.
 *
 *   <app-industries-overview [data]="data" (openDistrict)="profileDistrict($event)" />
 */
@Component({
  selector: 'app-industries-overview',
  standalone: true,
  imports: [RouterLink, HlmButton, HlmCard, HlmToggleGroup, HlmToggleGroupItem, SelectDirective, DistrictChoroplethComponent, LucideArrowUpRight],
  changeDetection: ChangeDetectionStrategy.OnPush,
  templateUrl: './industries-overview.component.html',
  styleUrl: './industries-overview.component.css',
})
export class IndustriesOverviewComponent {
  readonly i18n = injectDashboardI18n();
  readonly data = input.required<IndustriesOverview>();
  /** Open a district's profile on the Districts tab. */
  readonly openDistrict = output<number>();

  readonly services = INDUSTRY_SERVICES;
  readonly mapMetric = signal<MapMetric>('udyamTotal');
  readonly mapDistrictLgd = signal(0);
  readonly pickedDistrictLgd = signal(0);

  constructor() {
    this.i18n.extend(INDUSTRIES_OVERVIEW_TA);
    this.i18n.extend(INDUSTRIES_COMPARE_TA);
    this.i18n.extend(INDUSTRIES_DISTRICT_TA);
  }

  pick(en: string, ta: string): string {
    return this.i18n.lang() === 'ta' ? ta : en;
  }

  private metric(key: string) {
    return this.data().stateMetrics.find((m) => m.key === key) ?? null;
  }

  // ── At a glance ──
  readonly facts = computed(() => {
    const mfg = COMPARE_MEASURES.find((m) => m.key === 'manufacturing')!;
    const jobs = this.metric('asi_persons_engaged');
    const jobsRank = this.metric('asi_rank_persons_engaged')?.value;
    return [
      {
        key: 'growth',
        label: this.i18n.t('Economic growth'),
        value: formatCompareValue(TN_HEADLINES.growth.value, 'pct'),
        period: this.i18n.tf('{period} estimate', { period: TN_HEADLINES.growth.period }),
        meaning: this.i18n.t('Growth over the year before, after removing price changes.'),
        source: 'MoSPI',
        measure: 'growth',
      },
      {
        key: 'manufacturing',
        label: this.i18n.t('Manufacturing’s share'),
        value: formatCompareValue(TN_HEADLINES.manufacturingShare.value, 'pct'),
        period: TN_HEADLINES.manufacturingShare.period,
        meaning: this.i18n.tf('About ₹{n} of every ₹100 of value added · {rank} of 8 states compared.', {
          n: Math.round(TN_HEADLINES.manufacturingShare.value),
          rank: this.ordinal(tnRank(mfg)),
        }),
        source: 'MoSPI',
        measure: 'manufacturing',
      },
      {
        key: 'factoryJobs',
        label: this.i18n.t('People working in factories'),
        value: formatCompareValue(this.data().headline.factoryPersonsEngaged, 'count', this.i18n.t('lakh')),
        period: jobs?.periodLabel ?? '',
        meaning: jobsRank === 1 ? this.i18n.t('In surveyed factories — the most of any state.') : this.i18n.t('In surveyed factories.'),
        source: 'ASI',
        measure: 'factoryJobs',
      },
    ];
  });

  readonly districtOptions = computed(() =>
    this.data()
      .districts.map((d) => ({ lgdCode: d.lgdCode, label: this.i18n.pick(d.name, d.nameLocal) }))
      .sort((a, b) => a.label.localeCompare(b.label, this.i18n.lang() === 'ta' ? 'ta' : 'en')),
  );

  // ── Latest update: the newest event with an official total ──
  readonly latest = computed(() => {
    const events = this.data().events.filter((e) => e.occurredOn && e.reportedSummary);
    const e = events.sort((a, b) => (b.occurredOn ?? '').localeCompare(a.occurredOn ?? ''))[0];
    if (!e?.reportedSummary) return null;
    const count = (needle: string) =>
      e.breakdowns.find((b) => b.scope === 'implementation' && b.category.toLowerCase().includes(needle))?.projectCount ?? 0;
    const s = e.reportedSummary;
    const parts = [this.i18n.tf('{n} agreements ({amount})', { n: this.num(s.companyMouCount), amount: this.crore(s.committedInvestmentCrore) })];
    const stones = count('foundation');
    const launched = count('launch');
    if (stones) parts.push(this.i18n.tf('{n} foundation stones', { n: stones }));
    if (launched) parts.push(this.i18n.tf('{n} projects opened', { n: launched }));
    return { date: this.date(e.occurredOn), name: this.i18n.t(e.name), text: parts.join(', ') };
  });

  // ── Compare states ──
  readonly growth = computed(() => {
    const m = COMPARE_MEASURES.find((x) => x.key === 'growth')!;
    const india = m.india ?? 0;
    return {
      period: m.period,
      rank: this.ordinal(tnRank(m)),
      tn: formatCompareValue(m.values.TN, 'pct'),
      india: formatCompareValue(india, 'pct'),
      indiaWidth: Math.round((india / m.values.TN) * 100),
    };
  });

  readonly ranks = computed(() =>
    [...COMPARE_MEASURES]
      .map((m) => ({ m, rank: tnRank(m) }))
      .sort((a, b) => a.rank - b.rank)
      .map(({ m, rank }) => ({
        key: m.key,
        label: this.pick(...(RANK_LABELS[m.key] ?? [m.label, m.labelTa])),
        value: this.shortValue(m.values.TN, m.format),
        period: m.period,
        rank,
        rankText: this.ordinal(rank),
        tone: rank === 1 ? 'first' : rank <= 3 ? 'top' : 'rest',
      })),
  );

  // ── Investment ──
  readonly announced = computed(() => this.data().officialAggregates.find((a) => a.headline && a.kind === 'commitments') ?? null);
  readonly includedEvents = computed(() =>
    this.data()
      .officialAggregates.filter((a) => a.kind === 'commitments' && a.eventSlug)
      .sort((a, b) => (a.asOf ?? '').localeCompare(b.asOf ?? '')),
  );
  readonly production = computed(() => {
    const a = this.data().officialAggregates.find((x) => x.kind === 'implementation' && x.baseMouCount);
    if (!a || !a.mouCount || !a.baseMouCount) return null;
    return { agg: a, pct: Math.round((a.mouCount / a.baseMouCount) * 100) };
  });

  // ── Districts + map ──
  readonly mapOptions: { key: MapMetric; label: string; labelTa: string }[] = [
    { key: 'udyamTotal', label: 'Businesses', labelTa: 'தொழில்கள்' },
    { key: 'manufacturingGvaCrore', label: 'Manufacturing', labelTa: 'உற்பத்தி' },
    { key: 'industrialAvailableAcres', label: 'Land on offer', labelTa: 'கிடைக்கும் நிலம்' },
  ];
  readonly mapMetricLabel = computed(() => {
    switch (this.mapMetric()) {
      case 'manufacturingGvaCrore':
        return this.i18n.t('Manufacturing output (GVA), 2023-24');
      case 'industrialAvailableAcres':
        return this.i18n.t('SIPCOT industrial land on offer (acres)');
      default:
        return this.i18n.t('Registered businesses (Udyam)');
    }
  });
  readonly mapMetrics = computed(() => {
    const k = this.mapMetric();
    return this.data().districts.map((d) => ({ lgdCode: String(d.lgdCode), value: Number(d[k]) || 0 }));
  });
  readonly topDistricts = computed(() => {
    const k = this.mapMetric();
    const rows = [...this.data().districts].sort((a, b) => (Number(b[k]) || 0) - (Number(a[k]) || 0)).slice(0, 5);
    const max = Number(rows[0]?.[k]) || 1;
    return rows.map((d, i) => ({
      lgdCode: d.lgdCode,
      rank: i + 1,
      name: this.i18n.pick(d.name, d.nameLocal),
      value: this.districtValue(d, k),
      width: Math.max(3, Math.round(((Number(d[k]) || 0) / max) * 100)),
    }));
  });
  readonly stateTotal = computed(() => {
    const k = this.mapMetric();
    const sum = this.data().districts.reduce((t, d) => t + (Number(d[k]) || 0), 0);
    return k === 'udyamTotal' ? this.num(sum) : k === 'manufacturingGvaCrore' ? this.crore(sum) : this.num(sum, 2) + ' ' + this.i18n.t('acres');
  });
  readonly mapDistrict = computed(() => this.data().districts.find((d) => d.lgdCode === this.mapDistrictLgd()) ?? null);
  readonly udyamAsOf = computed(() => {
    const m = this.metric('udyam_total');
    return m?.observedOn ? this.date(m.observedOn) : '';
  });

  // ── Land + freshness ──
  readonly sipcotChecked = computed(() => {
    const s = this.data().sources.find((x) => x.key === 'sipcot-land-availability');
    return s?.lastSuccessAt ? this.date(s.lastSuccessAt) : s?.dataAsOf ? this.date(s.dataAsOf) : '';
  });
  readonly lastChecked = computed(() => {
    const dates = this.data()
      .sources.filter((s) => (s.cadence ?? '').startsWith('daily'))
      .map((s) => s.lastSuccessAt ?? '')
      .filter(Boolean)
      .sort();
    return dates.length ? this.date(dates[dates.length - 1]) : '';
  });

  selectMapDistrict(e: { lgdCode: string }): void {
    const lgd = Number(e.lgdCode);
    if (Number.isFinite(lgd)) this.mapDistrictLgd.set(lgd);
  }

  setMapMetric(v: string | string[] | null | undefined): void {
    if (typeof v === 'string' && v) this.mapMetric.set(v as MapMetric);
  }

  openPicked(): void {
    const lgd = this.pickedDistrictLgd() || this.data().districts[0]?.lgdCode;
    if (lgd) this.openDistrict.emit(lgd);
  }

  // ── Formatting ──
  private districtValue(d: DistrictIndustry, k: MapMetric): string {
    if (k === 'manufacturingGvaCrore') return this.crore(d.manufacturingGvaCrore);
    if (k === 'industrialAvailableAcres') return this.num(d.industrialAvailableAcres, 1);
    return this.num(d.udyamTotal);
  }

  private shortValue(v: number, format: string): string {
    if (format === 'usdMillion') return `US$${(v / 1000).toLocaleString('en-IN', { maximumFractionDigits: 1 })} bn`;
    if (format === 'rupees') return `₹${(v / 100_000).toLocaleString('en-IN', { maximumFractionDigits: 2 })} ${this.i18n.t('lakh')}`;
    return formatCompareValue(v, format as 'pct' | 'count', this.i18n.t('lakh'));
  }

  num(v: number | null | undefined, digits = 0): string {
    return v == null || !Number.isFinite(v) ? '—' : v.toLocaleString('en-IN', { maximumFractionDigits: digits });
  }

  crore(v: number | null | undefined): string {
    if (v == null || !Number.isFinite(v)) return '—';
    if (v >= 100_000) return `₹${(v / 100_000).toLocaleString('en-IN', { maximumFractionDigits: 2 })} ${this.i18n.t('lakh crore')}`;
    return `₹${this.num(v)} ${this.i18n.t('crore')}`;
  }

  date(v?: string): string {
    if (!v) return '';
    return new Intl.DateTimeFormat(this.i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN', { dateStyle: 'medium', timeZone: 'Asia/Kolkata' }).format(new Date(v));
  }

  ordinal(n: number): string {
    if (this.i18n.lang() === 'ta') return `${n}-ஆவது`;
    const s = ['th', 'st', 'nd', 'rd'];
    const v = n % 100;
    return `${n}${s[(v - 20) % 10] || s[v] || s[0]}`;
  }
}
