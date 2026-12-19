import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { PanelComponent } from '../../ui/panel.component';
import { COMPARE_MEASURES, INDUSTRIES_COMPARE_TA, STATES, type CompareFormat, type CompareMeasure } from './industries-compare.data';

/** Display formatting shared by the compare view and the Overview headline cards. */
export function formatCompareValue(value: number, format: CompareFormat, lakhWord = 'lakh', usdMillion = (n: string) => `US$${n} million`): string {
  switch (format) {
    case 'pct':
      return `${value.toLocaleString('en-IN', { minimumFractionDigits: 1, maximumFractionDigits: 1 })}%`;
    case 'rupees':
      return `₹${Math.round(value).toLocaleString('en-IN')}`;
    case 'usdMillion':
      return usdMillion(Math.round(value).toLocaleString('en-IN'));
    case 'count':
      return value >= 100_000
        ? `${(value / 100_000).toLocaleString('en-IN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })} ${lakhWord}`
        : Math.round(value).toLocaleString('en-IN');
  }
}

interface CompareRow {
  key: string;
  name: string;
  value: number;
  display: string;
  rank: number;
  isTN: boolean;
  /** Bar length, % of the largest value shown. */
  width: number;
}

/**
 * "Compare states" (`/industries?view=compare&measure=`) — Tamil Nadu against
 * seven large states, one measure at a time: a plain sentence for what it
 * measures, ranked bars (Tamil Nadu highlighted, the All-India value as a
 * written reference — a national total as a bar would dwarf the states), the
 * method and the sources. Data: `industries-compare.data.ts`.
 *
 *   <app-industries-compare [measure]="list.get('measure')" (measureChange)="setMeasure($event)" />
 */
@Component({
  selector: 'app-industries-compare',
  standalone: true,
  imports: [FilterChipsComponent, PanelComponent, SourceNoteComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-panel [level]="2" [title]="i18n.t('Compare states')"
      [description]="i18n.t('Tamil Nadu and seven other large states, from national official statistics.')">
      <ui-filter-chips controlled wrap [options]="options()" [value]="current().key" [ariaLabel]="i18n.t('Choose a measure')"
        (picked)="measureChange.emit($event)" />

      @let m = current();
      <section class="cmp-measure" [attr.aria-labelledby]="'cmp-h-' + m.key">
        <div class="cmp-head">
          <h3 class="cmp-title" [id]="'cmp-h-' + m.key">{{ pick(m.label, m.labelTa) }}</h3>
          <span class="cmp-period">{{ m.period }}</span>
        </div>
        <p class="cmp-means"><strong>{{ i18n.t('What this shows') }}:</strong> {{ pick(m.means, m.meansTa) }}</p>
        <p class="cmp-answer">{{ answer() }}</p>

        <ol class="cmp-bars" [attr.aria-label]="i18n.t(m.better === 'low' ? 'Bar chart, lowest first' : 'Bar chart, highest first')">
          @for (row of rows(); track row.key) {
            <li class="cmp-row" [class.is-tn]="row.isTN">
              <span class="cmp-rank">{{ row.rank }}</span>
              <span class="cmp-name">{{ row.name }}</span>
              <span class="cmp-track" aria-hidden="true"><i [style.width.%]="row.width"></i></span>
              <span class="cmp-value">{{ row.display }}</span>
            </li>
          }
        </ol>
        @if (m.india != null) {
          <p class="cmp-india">{{ pick(m.indiaLabel ?? 'All-India', m.indiaLabelTa ?? i18n.t('All-India')) }}: <strong>{{ format(m.india, m) }}</strong></p>
        }
        <p class="cmp-meta">{{ i18n.t('Ranked among the 8 states shown, not all states.') }}</p>
        <p class="cmp-meta"><strong>{{ i18n.t('How it was read') }}:</strong> {{ pick(m.note, m.noteTa) }}</p>
      </section>

      <ui-source-note foot compact [sources]="sources()"
        [coverage]="i18n.t('States were compared on the same year and the same definition. Values were checked against each publisher’s table on 26 Nov 2026.')" />
    </ui-panel>
  `,
  styles: [`
    :host { display: block; }
    .cmp-measure { display: flex; flex-direction: column; gap: var(--ds-space-xs); margin-top: var(--ds-space-md); }
    .cmp-head { display: flex; align-items: baseline; flex-wrap: wrap; gap: var(--ds-space-xs); }
    .cmp-title { margin: 0; font-size: var(--ds-text-section-title); font-weight: var(--ds-text-section-title-weight); color: var(--text-primary); }
    .cmp-period { font-size: var(--ds-text-meta); font-weight: 700; color: var(--text-secondary); }
    .cmp-means, .cmp-meta, .cmp-india { margin: 0; font-size: var(--ds-text-meta); line-height: 1.5; color: var(--text-secondary); }
    .cmp-means strong, .cmp-meta strong, .cmp-india strong { color: var(--text-primary); }
    .cmp-answer { margin: 0; font-size: var(--ds-text-body); font-weight: 700; color: var(--text-primary); }
    .cmp-bars { list-style: none; margin: var(--ds-space-xs) 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-2xs); }
    .cmp-row {
      display: grid; grid-template-columns: 1.4rem minmax(6.5rem, 10rem) minmax(0, 1fr) auto; align-items: center;
      gap: var(--ds-space-xs); padding: 0.3rem 0.45rem; border-radius: var(--ds-radius-sm);
    }
    .cmp-row.is-tn { background: var(--brand-soft); }
    .cmp-rank { font-size: var(--ds-text-micro); font-weight: 800; color: var(--text-muted); text-align: center; }
    .cmp-name { font-size: var(--ds-text-label); font-weight: 600; color: var(--text-primary); overflow-wrap: anywhere; }
    .cmp-row.is-tn .cmp-name, .cmp-row.is-tn .cmp-value { color: var(--text-brand); font-weight: 800; }
    .cmp-track { height: 0.6rem; border-radius: var(--ds-radius-pill); background: var(--surface-muted); overflow: hidden; }
    .cmp-track i { display: block; height: 100%; border-radius: var(--ds-radius-pill); background: var(--text-muted); }
    .cmp-row.is-tn .cmp-track i { background: var(--brand-fill); }
    .cmp-value { font-size: var(--ds-text-label); font-weight: 700; color: var(--text-primary); text-align: right; white-space: nowrap; font-variant-numeric: tabular-nums; }
    @media (max-width: 40rem) {
      .cmp-row { grid-template-columns: 1.2rem minmax(0, 1fr) auto; row-gap: 0.2rem; }
      .cmp-track { grid-column: 2 / -1; grid-row: 2; }
    }
  `],
})
export class IndustriesCompareComponent {
  readonly i18n = injectDashboardI18n();
  /** Measure key from the URL; unknown or empty falls back to the first. */
  readonly measure = input('');
  readonly measureChange = output<string>();

  constructor() {
    this.i18n.extend(INDUSTRIES_COMPARE_TA);
  }

  readonly current = computed<CompareMeasure>(() => COMPARE_MEASURES.find((m) => m.key === this.measure()) ?? COMPARE_MEASURES[0]);

  readonly options = computed<FilterChipOption[]>(() =>
    COMPARE_MEASURES.map((m) => ({ value: m.key, label: this.pick(m.label, m.labelTa) })),
  );

  readonly rows = computed<CompareRow[]>(() => {
    const m = this.current();
    const max = Math.max(...STATES.map((s) => m.values[s.key]));
    const sorted = STATES.map((s) => ({ s, value: m.values[s.key] })).sort((a, b) => (m.better === 'low' ? a.value - b.value : b.value - a.value));
    return sorted.map(({ s, value }, i) => ({
      key: s.key,
      name: this.pick(s.name, s.nameTa),
      value,
      display: this.format(value, m),
      // Ties share a rank.
      rank: sorted.findIndex((x) => x.value === value) + 1,
      isTN: s.key === 'TN',
      width: max > 0 ? Math.max(2, (value / max) * 100) : 0,
    }));
  });

  readonly answer = computed(() => {
    const tn = this.rows().find((r) => r.isTN)!;
    return this.i18n.tf('{state}: {value} — {rank} of the 8 states shown.', {
      state: this.pick('Tamil Nadu', 'தமிழ்நாடு'),
      value: tn.display,
      rank: this.ordinal(tn.rank),
    });
  });

  readonly sources = computed(() => this.current().sources.map((s) => ({ label: s.label, href: s.href })));

  format(value: number, m: CompareMeasure): string {
    return formatCompareValue(value, m.format, this.i18n.t('lakh'), (n) => this.i18n.tf('US${n} million', { n }));
  }

  pick(en: string, ta: string): string {
    return this.i18n.lang() === 'ta' ? ta : en;
  }

  private ordinal(n: number): string {
    if (this.i18n.lang() === 'ta') return `${n}-ஆவது`;
    const s = ['th', 'st', 'nd', 'rd'];
    const v = n % 100;
    return `${n}${s[(v - 20) % 10] || s[v] || s[0]}`;
  }
}
