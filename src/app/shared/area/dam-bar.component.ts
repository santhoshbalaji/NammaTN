import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { HlmProgress, HlmProgressIndicator } from '@spartan-ng/helm/progress';

/** How full a dam is, as a water-blue bar. The figure beside it says the same in words. */
@Component({
  selector: 'app-dam-bar',
  imports: [HlmProgress, HlmProgressIndicator],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `<hlm-progress [value]="shown()" [aria-label]="label()"><hlm-progress-indicator class="water" /></hlm-progress>`,
  styles: [`
    :host { display: block; }
    :host ::ng-deep .water { background: var(--status-reported-fg); }
  `],
})
export class DamBarComponent {
  readonly pct = input.required<number>();
  readonly label = input.required<string>();
  readonly shown = computed(() => Math.min(100, Math.max(0, this.pct())));
}
