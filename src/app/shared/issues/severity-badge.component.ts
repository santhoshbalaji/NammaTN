import { ChangeDetectionStrategy, Component, computed, inject, input } from '@angular/core';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { I18nService } from '../../core/i18n/i18n.service';
import { severityMeta } from '../../core/issues/issue.models';

/**
 * An issue's severity as the /issues board shows it: a helm outline badge with
 * the severity colour (token, from `SEVERITY_META`) on the border and a darkened
 * ink — one component for the staff queues instead of per-table `.sev-*` CSS.
 */
@Component({
  selector: 'app-severity-badge',
  imports: [HlmBadge],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `<span hlmBadge variant="outline" class="sevb" [style.--sev]="meta().color">{{ i18n.t(meta().label) }}</span>`,
  styles: [`
    :host { display: inline-flex; }
    .sevb { background: var(--surface-card); border-color: var(--sev); color: color-mix(in srgb, var(--sev, currentColor), var(--stone-950) 25%); }
  `],
})
export class SeverityBadgeComponent {
  protected readonly i18n = inject(I18nService);
  readonly severity = input.required<string>();
  protected readonly meta = computed(() => severityMeta(this.severity()));
}
