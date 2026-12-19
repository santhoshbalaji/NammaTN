import { ChangeDetectionStrategy, Component, input } from '@angular/core';

export interface ChartLegendItem {
  /** Translated series / slice label. */
  label: string;
  /** CSS custom property (without `var()`) of the series colour — a token. */
  colorVar: string;
  /** Formatted value ("₹1.74 L cr", "12.4 GW"); omitted in a key. */
  value?: string | number | null;
  /** Share of the whole, 0–100 (shown as " · 33%"). */
  share?: number | null;
  /** Optional muted second line (what the series means). */
  note?: string;
}

/**
 * `ui-chart-legend` — the one legend for every donut, bar, split-bar and list
 * chart (`app-svg-donut` renders it; pages use it for split bars and figure-type
 * keys). Square token-coloured swatch · label · value (bold, tabular) · share
 * (muted). `layout="inline"` is a wrapping key row (swatch + label [+ value]).
 *
 *   <ui-chart-legend [items]="[{ label: i18n.t('Transmission'), colorVar: '--brand-fill', value: '24.1 GVA', share: 58 }]" />
 *   <ui-chart-legend layout="inline" [items]="figureTypes" />
 */
@Component({
  selector: 'ui-chart-legend',
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { '[attr.data-layout]': 'layout()' },
  template: `
    <ul class="ui-lg" [attr.aria-label]="ariaLabel() || null">
      @for (it of items(); track it.label) {
        <li class="ui-lg-row">
          <span class="ui-lg-sw" [style.background]="'var(' + it.colorVar + ')'" aria-hidden="true"></span>
          <span class="ui-lg-l">{{ it.label }}@if (it.note) { <span class="ui-lg-note">{{ it.note }}</span> }</span>
          @if (hasValue(it)) {
            <span class="ui-lg-v">{{ it.value }}@if (it.share !== undefined && it.share !== null) {<span class="ui-lg-p"> · {{ it.share }}%</span>}</span>
          }
        </li>
      }
    </ul>
  `,
  styles: [`
    :host { display: block; min-width: 0; }
    .ui-lg { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: 0; }
    .ui-lg-row {
      display: grid; grid-template-columns: 0.65rem minmax(0, 1fr) auto; align-items: baseline; gap: var(--ds-space-xs);
      font-size: var(--ds-text-label); line-height: 1.35;
    }
    .ui-lg-sw { width: 0.65rem; height: 0.65rem; border-radius: var(--ds-radius-sm); align-self: center; }
    .ui-lg-l { color: var(--text-secondary); overflow-wrap: anywhere; min-width: 0; }
    .ui-lg-note { display: block; font-size: var(--ds-text-meta); color: var(--text-muted); }
    .ui-lg-v { color: var(--text-primary); font-weight: 700; font-variant-numeric: tabular-nums; white-space: nowrap; }
    .ui-lg-p { color: var(--text-muted); font-weight: 400; }
    /* inline: a wrapping key row. */
    :host([data-layout='inline']) .ui-lg { flex-direction: row; flex-wrap: wrap; gap: var(--ds-space-2xs) var(--ds-space-md); }
    :host([data-layout='inline']) .ui-lg-row { display: inline-flex; align-items: center; gap: var(--ds-space-2xs); }
    :host([data-layout='inline']) .ui-lg-v { margin-left: 0.15rem; }
  `],
})
export class ChartLegendComponent {
  readonly items = input.required<readonly ChartLegendItem[]>();
  readonly layout = input<'list' | 'inline'>('list');
  readonly ariaLabel = input('');

  protected hasValue(it: ChartLegendItem): boolean {
    return it.value !== undefined && it.value !== null && it.value !== '';
  }
}
