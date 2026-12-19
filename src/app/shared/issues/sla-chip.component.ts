import { ChangeDetectionStrategy, Component, computed, inject, input } from '@angular/core';
import { I18nService } from '../../core/i18n/i18n.service';

const DAY_MS = 24 * 60 * 60 * 1000;
/** "Due soon" window — matches the backend's due-soon threshold used elsewhere
 *  (service-status.component.ts / official SLA summary). */
const DUE_SOON_WINDOW_MS = 3 * DAY_MS;

interface SlaChipState {
  label: string;
  color: string;
}

/**
 * Compact Right-to-Service SLA pill — one glance at whether an issue is on
 * time, due soon, or breached its department deadline.
 *
 * Renders nothing when there's no service-track data at all (serviceStatus
 * falsy), so mounting it on a queue/table that hasn't opted into the
 * official SLA track (e.g. a citizen-facing list) is a harmless no-op.
 */
@Component({
  selector: 'app-sla-chip',
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @if (state(); as s) {
      <span class="sla-chip" [style.color]="s.color" [style.borderColor]="s.color">{{ s.label }}</span>
    }
  `,
  styles: [
    `
      .sla-chip {
        display: inline-flex;
        align-items: center;
        font-size: 0.72rem;
        font-weight: 600;
        padding: 0.15rem 0.55rem;
        border-radius: 999px;
        border: 1px solid;
        background: var(--surface-card);
        white-space: nowrap;
      }
    `
  ]
})
export class SlaChipComponent {
  private readonly i18n = inject(I18nService);
  /** Translated label with `{n}` filled in (Tamil lives in the lazy STAFF_TA dictionary). */
  private t(key: string, n?: number): string {
    return this.i18n.t(key).replace('{n}', String(n ?? ''));
  }

  /** The issue's official service_status ('' | received | acknowledged | in_progress | action_taken | resolved | rejected). */
  readonly serviceStatus = input<string | undefined>();
  /** The issue's SLA deadline (ISO), if any. */
  readonly slaDueAt = input<string | undefined>();

  readonly state = computed<SlaChipState | null>(() => {
    const status = this.serviceStatus();
    if (!status) return null;

    if (status === 'resolved') return { label: this.t('Resolved'), color: 'var(--status-resolved-fg)' };
    if (status === 'rejected') return { label: this.t('Closed'), color: 'var(--text-muted)' };

    const dueAt = this.slaDueAt();
    if (!dueAt) return { label: this.t('No deadline'), color: 'var(--text-muted)' };

    const due = new Date(dueAt).getTime();
    if (!due) return { label: this.t('No deadline'), color: 'var(--text-muted)' };

    const remainingMs = due - Date.now();
    if (remainingMs < 0) {
      const daysOver = Math.ceil(Math.abs(remainingMs) / DAY_MS);
      return { label: this.t('Breached · {n}d over', daysOver), color: 'var(--status-critical-fg)' };
    }

    const daysLeft = Math.ceil(remainingMs / DAY_MS);
    if (remainingMs < DUE_SOON_WINDOW_MS) {
      return { label: this.t('Due in {n}d', daysLeft), color: 'var(--status-pending-fg)' };
    }
    return { label: this.t('On time ({n}d)', daysLeft), color: 'var(--status-resolved-fg)' };
  });
}
