import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import type { DistrictIndustry } from '../../core/industries/industries.models';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { PanelComponent } from '../../ui/panel.component';
import { SelectDirective } from '../../ui/select.directive';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { DISTRICT_EXPORTS_SOURCE, DISTRICT_EXPORT_STRENGTHS, INDUSTRIES_DISTRICT_TA } from './industries-district.data';

/**
 * One district on one card (`/industries?view=districts`): registered
 * businesses (Udyam), the district economy (DES), SIPCOT land on offer and
 * company MoUs with official figures — each with its source — then the
 * products and services the Government of India identified for the district's
 * exports. Links hand off to the land and MoU tabs filtered to the district.
 *
 *   <app-industries-district-profile [districts]="data.districts" [lgd]="selectedDistrictLgd()"
 *     [udyamAsOf]="udyamAsOf()" (lgdChange)="…" (openLand)="…" (openMous)="…" />
 */
@Component({
  selector: 'app-industries-district-profile',
  standalone: true,
  imports: [HlmBadge, HlmButton, PanelComponent, SelectDirective, SourceNoteComponent, StatTileComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @if (district(); as d) {
      <ui-panel [level]="2" [title]="i18n.pick(d.name, d.nameLocal)" [description]="i18n.t('District profile')">
        <label actions class="dp-field">
          <span>{{ i18n.t('Choose a district') }}</span>
          <select hlmSelect class="dp-select" (change)="lgdChange.emit(+$any($event.target).value)">
            @for (o of options(); track o.lgdCode) {
              <option [value]="o.lgdCode" [selected]="o.lgdCode === d.lgdCode">{{ o.label }}</option>
            }
          </select>
        </label>

        <div class="dp-tiles" role="list">
          <ui-stat-tile role="listitem" wrap [value]="n(d.udyamTotal)" [label]="i18n.t('Registered businesses (Udyam)')"
            [hint]="i18n.tf('Micro {micro} · small {small} · medium {medium}', { micro: n(d.udyamMicro), small: n(d.udyamSmall), medium: n(d.udyamMedium) }) + (udyamAsOf() ? ' · ' + udyamAsOf() : '')" />
          <ui-stat-tile role="listitem" wrap [value]="n(d.udyamManufacturing) + ' / ' + n(d.udyamServices)"
            [label]="i18n.t('Manufacturing activity') + ' / ' + i18n.t('Services activity')" [hint]="i18n.t('Udyam registrations by activity')" />
          <ui-stat-tile role="listitem" wrap [value]="crore(d.gddpCrore)" [label]="i18n.t('District economy (GDDP)')" [hint]="i18n.t('2023-24 provisional · current prices')" />
          <ui-stat-tile role="listitem" wrap [value]="crore(d.manufacturingGvaCrore)" [label]="i18n.t('Manufacturing output (GVA)')" [hint]="i18n.t('2023-24 provisional · current prices')" />
          <ui-stat-tile role="listitem" wrap [value]="d.perCapitaIncomeRupees ? '₹' + n(d.perCapitaIncomeRupees) : '—'" [label]="i18n.t('Income per person')" [hint]="i18n.t('2023-24 provisional · current prices')" />
          <ui-stat-tile role="listitem" wrap [value]="d.industrialSites ? n(d.industrialAvailableAcres, 2) + ' ' + i18n.t('acres') : i18n.t('No SIPCOT land listed')"
            [label]="i18n.t('SIPCOT land on offer')" [hint]="d.industrialSites ? i18n.tf('in {n} listed parks', { n: d.industrialSites }) : ''" />
        </div>

        <div class="dp-actions">
          @if (d.industrialSites) {
            <button hlmBtn variant="outline" size="sm" type="button" (click)="openLand.emit(d.lgdCode)">{{ i18n.t('See the land') }} →</button>
          }
          @if (d.mouCount) {
            <button hlmBtn variant="outline" size="sm" type="button" (click)="openMous.emit(d.lgdCode)">
              {{ i18n.t('See the MoUs') }} ({{ d.mouCount }}) →
            </button>
          }
        </div>

        @if (exports().length) {
          <section class="dp-exports" [attr.aria-labelledby]="'dp-exp-' + d.lgdCode">
            <h3 class="dp-h" [id]="'dp-exp-' + d.lgdCode">{{ i18n.t('Government-identified export strengths') }}</h3>
            <ul class="dp-chips">
              @for (item of exports(); track item) { <li><span hlmBadge variant="outline">{{ item }}</span></li> }
            </ul>
            <p class="dp-meta">{{ i18n.t('Products and services the Government of India identified for this district under “Districts as Export Hubs”. Listed as printed (in English) in the official answer; an export-potential list, not a ranking of the largest industries.') }}</p>
          </section>
        }

        <ui-source-note foot compact [sources]="sources" />
      </ui-panel>
    }
  `,
  styles: [`
    :host { display: block; }
    .dp-field { display: flex; align-items: center; gap: var(--ds-space-xs); font-size: var(--ds-text-meta); font-weight: 600; color: var(--text-secondary); }
    .dp-field > span { white-space: nowrap; }
    .dp-select { width: auto; max-width: 100%; }
    .dp-tiles { display: grid; gap: var(--ds-space-xs); grid-template-columns: repeat(3, minmax(0, 1fr)); }
    .dp-tiles > ui-stat-tile { min-width: 0; }
    .dp-actions { display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); margin-top: var(--ds-space-sm); }
    .dp-exports { margin-top: var(--ds-space-md); display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    .dp-h { margin: 0; font-size: var(--ds-text-card-title); font-weight: 700; color: var(--text-primary); }
    .dp-chips { list-style: none; margin: 0; padding: 0; display: flex; flex-wrap: wrap; gap: var(--ds-space-2xs); }
    .dp-meta { margin: 0; font-size: var(--ds-text-meta); line-height: 1.5; color: var(--text-secondary); }
    @media (max-width: 48rem) {
      .dp-tiles { grid-template-columns: repeat(2, minmax(0, 1fr)); }
      .dp-field { flex-wrap: wrap; }
    }
  `],
})
export class IndustriesDistrictProfileComponent {
  readonly i18n = injectDashboardI18n();
  readonly districts = input<readonly DistrictIndustry[]>([]);
  /** Selected district (LGD); 0 or unknown shows the first district. */
  readonly lgd = input(0);
  readonly udyamAsOf = input('');
  readonly lgdChange = output<number>();
  readonly openLand = output<number>();
  readonly openMous = output<number>();

  constructor() {
    this.i18n.extend(INDUSTRIES_DISTRICT_TA);
  }

  readonly district = computed(() => this.districts().find((d) => d.lgdCode === this.lgd()) ?? this.districts()[0] ?? null);

  /** Alphabetical, in the UI language. */
  readonly options = computed(() =>
    this.districts()
      .map((d) => ({ lgdCode: d.lgdCode, label: this.i18n.pick(d.name, d.nameLocal) }))
      .sort((a, b) => a.label.localeCompare(b.label, this.i18n.lang() === 'ta' ? 'ta' : 'en')),
  );

  readonly exports = computed(() => {
    const d = this.district();
    return d ? (DISTRICT_EXPORT_STRENGTHS[d.lgdCode] ?? []) : [];
  });

  readonly sources = [
    { label: 'data.gov.in · Udyam district registrations', href: 'https://www.data.gov.in/resource/district-wise-total-msme-registered-enterprises-under-udyam-registration-till-last-date' },
    { label: 'DES Tamil Nadu · District Income 2023-24 (P)', href: 'https://www.des.tn.gov.in/en/node/346' },
    { label: 'SIPCOT · Land details', href: 'https://sipcot.tn.gov.in/portal/reports/landdetails' },
    { label: DISTRICT_EXPORTS_SOURCE.label, href: DISTRICT_EXPORTS_SOURCE.href },
  ];

  n(value: number | null | undefined, digits = 0): string {
    if (value == null || !Number.isFinite(value)) return '—';
    return value.toLocaleString('en-IN', { maximumFractionDigits: digits });
  }

  /** ₹ crore in Indian grouping; lakh crore spelled out (no "L Cr"). */
  crore(value: number | null | undefined): string {
    if (!value) return '—';
    if (value >= 100_000) return `₹${(value / 100_000).toLocaleString('en-IN', { maximumFractionDigits: 2 })} ${this.i18n.t('lakh crore')}`;
    return `₹${this.n(value)} ${this.i18n.t('crore')}`;
  }
}
