import { Component, computed, input } from '@angular/core';
import { LucideCircleX, LucideTriangleAlert, LucideCircleCheck, LucideInfo } from '@lucide/angular';
import { HlmAlert, HlmAlertDescription } from '@spartan-ng/helm/alert';

type AlertSeverity = 'error' | 'warn' | 'success' | 'info';

const CLASSES: Record<AlertSeverity, string> = {
  error:   'bg-(--status-critical-bg) border border-(--status-critical-border) text-(--status-critical-fg)',
  warn:    'bg-(--status-pending-bg) border border-(--status-pending-border) text-(--status-pending-fg)',
  success: 'bg-(--status-resolved-bg) border border-(--status-resolved-border) text-(--status-resolved-fg)',
  info:    'bg-(--status-reported-bg) border border-(--status-reported-border) text-(--status-reported-fg)',
};

/**
 * `ui-alert` — spartan's helm alert (`hlmAlert`, role="alert") in the
 * platform's status-token tones. The severity classes are passed as the
 * element's own classes so they win helm's merge (flex row instead of the
 * helm grid, status fill/border/ink instead of the card default).
 */
@Component({
  selector: 'ui-alert',
  imports: [HlmAlert, HlmAlertDescription, LucideCircleX, LucideTriangleAlert, LucideCircleCheck, LucideInfo],
  template: `
    <div hlmAlert [class]="cls()">
      @switch (severity()) {
        @case ('error') {
          <svg lucideCircleX class="h-4 w-4 mt-px shrink-0"></svg>
        }
        @case ('warn') {
          <svg lucideTriangleAlert class="h-4 w-4 mt-px shrink-0"></svg>
        }
        @case ('success') {
          <svg lucideCircleCheck class="h-4 w-4 mt-px shrink-0"></svg>
        }
        @default {
          <svg lucideInfo class="h-4 w-4 mt-px shrink-0"></svg>
        }
      }
      <span hlmAlertDescription class="text-inherit text-[length:inherit] text-wrap md:text-wrap">{{ text() }}</span>
    </div>
  `,
})
export class AlertComponent {
  severity = input<AlertSeverity>('info');
  text = input('');

  protected readonly cls = computed(
    () => `flex items-start gap-2.5 rounded-lg px-4 py-3 text-sm font-medium ${CLASSES[this.severity()]}`,
  );
}
