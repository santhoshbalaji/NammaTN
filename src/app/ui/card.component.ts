import { Component, input } from '@angular/core';
import { HlmCard, HlmCardContent } from '@spartan-ng/helm/card';

/**
 * `ui-card` — spartan's helm card (`hlmCard` / `hlmCardContent`) carrying the
 * platform card recipe: hairline border-default, surface-card, shadow-sm,
 * 20px body padding, inherited type size. The static classes below win over
 * the helm recipe in helm's class merge (block layout, no ring, no
 * --card-spacing gaps), so existing pages render exactly as before.
 */
@Component({
  selector: 'ui-card',
  imports: [HlmCard, HlmCardContent],
  template: `
    <div
      hlmCard
      class="block gap-0 overflow-visible rounded-xl border border-(--border-default) bg-(--surface-card) py-0 text-[length:inherit] text-inherit shadow-(--shadow-sm) ring-0"
    >
      @if (header()) {
        <div class="border-b border-(--border-default) px-5 py-4">
          <h2 class="m-0 text-base font-semibold text-(--text-primary)">{{ header() }}</h2>
        </div>
      }
      <ng-content select="[uiCardHeader]" />
      <div hlmCardContent class="p-5">
        <ng-content />
      </div>
    </div>
  `,
})
export class CardComponent {
  header = input('');
}
