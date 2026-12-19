import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { LucideDynamicIcon, LucideFlame, type LucideIconInput } from '@lucide/angular';
import { HlmSkeleton } from '@spartan-ng/helm/skeleton';
import { HlmToggle } from '@spartan-ng/helm/toggle';

export interface RankRow {
  key: string;
  /** Display label (already translated / picked). */
  label: string;
  value: number;
}

/**
 * `ui-rank-panel` — the ranked companion panel under a map (the /issues
 * "Hotspots" card): a bounded leaderboard whose rows are helm toggles —
 * pressing one filters / focuses the page on it (pressed = the active row).
 *
 *   <ui-rank-panel mpRail [title]="i18n.t('Hotspots')" [subtitle]="i18n.t('Districts with the most open issues')"
 *     [rows]="rows()" [selected]="districtId" [loading]="loading()" (picked)="focusDistrict($event)" />
 *
 * Bars are relative to the largest row (min 8% so a 1 still shows).
 */
@Component({
  selector: 'ui-rank-panel',
  imports: [HlmSkeleton, HlmToggle, LucideDynamicIcon],
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { '[attr.aria-label]': 'title()', role: 'region' },
  template: `
    <div class="rk-head">
      <span class="rk-title"><svg [lucideIcon]="icon()" class="rk-ico" aria-hidden="true"></svg> {{ title() }}</span>
      @if (subtitle()) { <span class="rk-sub">{{ subtitle() }}</span> }
    </div>
    @if (loading()) {
      <ul class="rk-list">
        @for (i of [0, 1, 2, 3, 4]; track i) { <li hlmSkeleton class="rk-skel" aria-hidden="true"></li> }
      </ul>
    } @else if (shown().length === 0) {
      <p class="rk-empty">{{ emptyText() }}</p>
    } @else {
      <ul class="rk-list">
        @for (r of shown(); track r.key; let idx = $index) {
          <li>
            <button hlmToggle type="button" class="rk-row" [state]="selected() === r.key ? 'on' : 'off'" (click)="picked.emit(r.key)">
              <span class="rk-rank">{{ idx + 1 }}</span>
              <span class="rk-name">{{ r.label }}</span>
              <span class="rk-bar" aria-hidden="true"><i [style.width.%]="pct(r.value)"></i></span>
              <span class="rk-count">{{ r.value.toLocaleString() }}</span>
            </button>
          </li>
        }
      </ul>
    }
  `,
  styles: [`
    :host { display: block; flex: 0 0 auto; border-top: 1px solid var(--border-default); background: var(--surface-card); padding: 0.7rem 0.9rem 0.85rem; }
    .rk-head { display: flex; align-items: baseline; justify-content: space-between; gap: 0.5rem; margin-bottom: 0.5rem; }
    .rk-title { display: inline-flex; align-items: center; gap: 0.35rem; font-size: var(--ds-text-label); font-weight: 700; color: var(--text-primary); }
    .rk-ico { width: 1rem; height: 1rem; color: var(--brand); }
    .rk-sub { font-size: var(--ds-text-micro); font-weight: 400; color: var(--text-muted); text-align: right; }
    .rk-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 0.3rem; }
    .rk-row {
      display: grid; grid-template-columns: 1.1rem minmax(0, 1fr) 4.5rem auto; align-items: center; gap: 0.5rem;
      width: 100%; height: auto; min-width: 0; text-align: left; white-space: normal; font: inherit;
      padding: 0.3rem 0.45rem; border-radius: var(--ds-radius-sm);
    }
    .rk-rank { font-size: var(--ds-text-micro); font-weight: 800; color: var(--text-muted); text-align: center; }
    .rk-name { font-size: var(--ds-text-label); font-weight: 600; color: var(--text-primary); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
    .rk-bar { height: 6px; border-radius: var(--ds-radius-pill); background: var(--surface-muted); overflow: hidden; }
    .rk-bar i { display: block; height: 100%; border-radius: var(--ds-radius-pill); background: var(--brand); }
    .rk-count { font-size: var(--ds-text-label); font-weight: 700; color: var(--text-brand); text-align: right; min-width: 1.5rem; }
    .rk-empty { font-size: var(--ds-text-meta); color: var(--text-secondary); margin: 0.2rem 0; }
    .rk-skel { height: 1.7rem; border-radius: var(--ds-radius-sm); background: var(--surface-muted); }
  `],
})
export class RankPanelComponent {
  readonly title = input.required<string>();
  readonly subtitle = input('');
  readonly icon = input<LucideIconInput>(LucideFlame);
  readonly rows = input<readonly RankRow[]>([]);
  /** Key of the pressed row (the active filter), if any. */
  readonly selected = input<string | null>(null);
  readonly loading = input(false);
  readonly emptyText = input('');
  /** Rows shown (the panel stays bounded under the map). */
  readonly limit = input(6);
  readonly picked = output<string>();

  readonly shown = computed(() => this.rows().slice(0, this.limit()));
  private readonly max = computed(() => Math.max(1, ...this.shown().map((r) => r.value)));

  pct(v: number): number {
    return Math.max(8, Math.round((v / this.max()) * 100));
  }
}
