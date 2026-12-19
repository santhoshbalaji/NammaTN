import { ChangeDetectionStrategy, Component, inject, input, output } from '@angular/core';
import { LucideCircleX, LucideInbox, LucideRotateCw } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmEmpty, HlmEmptyDescription, HlmEmptyMedia, HlmEmptyTitle } from '@spartan-ng/helm/empty';
import { HlmSkeleton } from '@spartan-ng/helm/skeleton';
import { I18nService } from '../core/i18n/i18n.service';

export type AsyncState = 'loading' | 'empty' | 'error' | 'ready';

/**
 * `ui-async` — one switch for a data region's four states, on helm skeleton /
 * empty / button:
 *
 *   <ui-async [state]="state()" [emptyText]="i18n.t('No hospitals match these filters.')"
 *             [errorText]="i18n.t('Could not load hospitals.')" (retry)="reload()">
 *     …the loaded content (rendered only when state = 'ready')…
 *   </ui-async>
 *
 * - `loading` → `skeletonRows` skeleton bars (`skeleton="cards"` for list-card
 *   shaped placeholders); `aria-busy` is set on the region.
 * - `empty` → dashed /issues empty box with `emptyText` (+ `[emptyActions]` slot).
 * - `error` → `role="alert"` box with `errorText` and a Retry button that emits `retry`.
 * Defaults are translated ("Nothing to show yet.", "Something went wrong.", "Retry").
 */
@Component({
  selector: 'ui-async',
  imports: [HlmSkeleton, HlmEmpty, HlmEmptyMedia, HlmEmptyTitle, HlmEmptyDescription, HlmButton, LucideInbox, LucideCircleX, LucideRotateCw],
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { '[attr.aria-busy]': "state() === 'loading' ? 'true' : null" },
  template: `
    @switch (state()) {
      @case ('loading') {
        <div class="ui-as-skel" [attr.data-shape]="skeleton()">
          <span class="sr-only">{{ i18n.t('Loading…') }}</span>
          @for (r of rows(); track $index) { <div hlmSkeleton class="ui-as-bar" aria-hidden="true"></div> }
        </div>
      }
      @case ('empty') {
        <div hlmEmpty class="ui-as-box">
          <span hlmEmptyMedia class="ui-as-media"><svg lucideInbox aria-hidden="true"></svg></span>
          <p hlmEmptyDescription class="ui-as-text">{{ emptyText() || i18n.t('Nothing to show yet.') }}</p>
          <ng-content select="[emptyActions]" />
        </div>
      }
      @case ('error') {
        <div hlmEmpty class="ui-as-box ui-as-box--error" role="alert">
          <span hlmEmptyMedia class="ui-as-media"><svg lucideCircleX aria-hidden="true"></svg></span>
          <p hlmEmptyTitle class="ui-as-text">{{ errorText() || i18n.t('Something went wrong.') }}</p>
          <button hlmBtn variant="outline" size="sm" type="button" (click)="retry.emit()">
            <svg lucideRotateCw class="h-3.5 w-3.5" aria-hidden="true"></svg>{{ i18n.t('Retry') }}
          </button>
        </div>
      }
      @default { <ng-content /> }
    }
  `,
  styles: [`
    :host { display: block; }
    .ui-as-skel { display: flex; flex-direction: column; gap: var(--ds-space-sm); }
    .ui-as-bar { height: 1rem; border-radius: var(--ds-radius-sm); background: var(--surface-muted); }
    .ui-as-bar:nth-child(3n + 2) { width: 85%; }
    .ui-as-bar:nth-child(3n + 3) { width: 65%; }
    .ui-as-skel[data-shape='cards'] .ui-as-bar { height: 6.5rem; width: 100%; border-radius: var(--ds-radius-lg); }
    /* Unlayered: beats the helm empty recipe. */
    .ui-as-box {
      display: flex; flex-direction: column; align-items: center; gap: var(--ds-space-xs);
      padding: var(--ds-space-2xl); text-align: center; color: var(--text-secondary);
      background: var(--surface-card); border: 1px dashed var(--border-strong); border-radius: var(--ds-radius-lg);
      min-width: 0;
    }
    .ui-as-box--error { border-style: solid; border-color: var(--status-critical-border); background: var(--status-critical-bg); }
    .ui-as-media { margin: 0; color: var(--text-muted); }
    .ui-as-box--error .ui-as-media { color: var(--status-critical-fg); }
    .ui-as-media svg { width: 1.75rem; height: 1.75rem; }
    .ui-as-text { margin: 0; font-size: var(--ds-text-body); font-weight: 500; color: inherit; max-width: 40ch; letter-spacing: normal; }
    .ui-as-box--error .ui-as-text { color: var(--status-critical-fg); font-weight: 600; }
  `],
})
export class AsyncComponent {
  protected readonly i18n = inject(I18nService);
  readonly state = input.required<AsyncState>();
  readonly emptyText = input('');
  readonly errorText = input('');
  /** Skeleton shape while loading: text lines or list-card blocks. */
  readonly skeleton = input<'lines' | 'cards'>('lines');
  readonly skeletonRows = input(3);
  readonly retry = output<void>();

  protected rows(): number[] {
    return Array.from({ length: Math.max(1, this.skeletonRows()) }, (_, i) => i);
  }
}
