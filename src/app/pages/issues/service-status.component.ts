import { Component, computed, effect, inject, input, signal, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmInput } from '@spartan-ng/helm/input';
import { HlmToggleGroup, HlmToggleGroupItem } from '@spartan-ng/helm/toggle-group';
import { AuthService } from '../../core/auth/auth.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { ServiceStatusService } from '../../core/service/service.service';
import { ServiceState, ServiceStatus } from '../../core/service/service.models';

@Component({
  selector: 'app-service-status',
  imports: [FormsModule, HlmBadge, HlmButton, HlmCard, HlmInput, HlmToggleGroup, HlmToggleGroupItem],
  template: `
    @if (state(); as s) {
      <section hlmCard class="svc">
        <div class="svc__head">
          <span class="svc__title">{{ i18n.t('Department service') }}</span>
          <span hlmBadge class="svc__pill svc__status" [variant]="statusTone(s.serviceStatus)">{{ i18n.t(statusLabel(s.serviceStatus)) }}</span>
        </div>

        <div class="svc__sla">
          <span hlmBadge class="svc__pill" [variant]="slaTone(s.slaState)">{{ slaLabel(s) }}</span>
          @if (s.serviceUpdatedBy) {
            <span class="svc__by">{{ i18n.t('Updated by') }} {{ s.serviceUpdatedBy }}</span>
          }
        </div>

        @if (s.escalatedAt) {
          <p class="svc__escalated">{{ i18n.t('Escalated to the department lead for breaching the service deadline.') }}</p>
        }

        <!-- Official / admin / police actions -->
        @if (canAct()) {
          @if (isPolice()) {
            <input hlmInput class="svc__fir" type="text" [(ngModel)]="firRef" maxlength="120"
                   [placeholder]="i18n.t('FIR / CSR reference number (optional)')"
                   [attr.aria-label]="i18n.t('FIR / CSR reference number (optional)')" [disabled]="saving()" />
          }
          <div class="svc__actions">
            @for (a of actions(); track a.status) {
              <button hlmBtn variant="outline" size="sm" type="button" class="svc__btn" [disabled]="saving() || s.serviceStatus === a.status" (click)="setStatus(a.status)">
                {{ i18n.t(a.label) }}
              </button>
            }
          </div>
          @if (error()) { <p class="svc__err" role="alert">{{ error() }}</p> }
        }

        <!-- Reporter feedback after resolution -->
        @if (isReporter() && s.serviceStatus === 'resolved') {
          @if (s.citizenRating) {
            <p class="svc__rated">{{ i18n.t('You rated this service') }} {{ s.citizenRating }}/5. {{ i18n.t('Thank you.') }}</p>
          } @else {
            <div class="svc__rate">
              <span id="svc-rate-label">{{ i18n.t('Rate this service:') }}</span>
              <div hlmToggleGroup variant="outline" [spacing]="1" type="single" aria-labelledby="svc-rate-label"
                (valueChange)="$event && rate(+$event)">
                @for (n of [1, 2, 3, 4, 5]; track n) {
                  <button hlmToggleGroupItem type="button" class="svc__star" [value]="'' + n">{{ n }}</button>
                }
              </div>
            </div>
          }
        }
      </section>
    }
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    /* helm card / badge / button / input / toggle-group — local geometry only. */
    .svc { display: block; gap: 0; padding: 0.85rem 1rem; margin: 0 0 1rem; font-size: inherit; line-height: inherit; box-shadow: none; }
    .svc__head { display: flex; align-items: center; gap: 0.5rem; }
    .svc__title { font-size: var(--ds-text-meta); font-weight: 700; text-transform: uppercase; letter-spacing: 0.04em; color: var(--text-brand); }
    .svc__status { margin-left: auto; }
    .svc__pill { height: auto; padding: 0.15rem 0.6rem; }
    .svc__sla { display: flex; align-items: center; gap: 0.6rem; margin-top: 0.55rem; }
    .svc__by { font-size: var(--ds-text-tagline); font-weight: 400; color: var(--text-muted); }
    .svc__escalated, .svc__err { margin: 0.5rem 0 0; font-size: var(--ds-text-meta); color: var(--status-critical-fg); }
    .svc__actions { display: flex; flex-wrap: wrap; gap: 0.4rem; margin-top: 0.7rem; }
    .svc__btn { border-radius: var(--ds-radius-pill); color: var(--text-primary); }
    .svc__fir { margin-top: 0.7rem; }
    .svc__rate { display: flex; align-items: center; gap: 0.35rem; margin-top: 0.7rem; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .svc__star { width: 1.7rem; height: 1.7rem; min-width: 0; padding: 0; border-radius: var(--ds-radius-pill); font-weight: 600; }
    .svc__rated { margin: 0.6rem 0 0; font-size: var(--ds-text-meta); color: var(--status-resolved-fg); }
  `],
})
export class ServiceStatusComponent {
  private readonly api = inject(ServiceStatusService);
  private readonly auth = inject(AuthService);
  readonly i18n = inject(I18nService);

  readonly issueId = input.required<number>();
  readonly isReporter = input(false);

  state = signal<ServiceState | null>(null);
  saving = signal(false);
  error = signal('');
  firRef = '';

  constructor() {
    // Refetch whenever issueId changes — so a two-pane queue (health portal)
    // that swaps the selected issue in place still loads the right state.
    effect(() => {
      const id = this.issueId();
      this.api.getStatus(id).subscribe({
        next: (s) => this.state.set(s),
        error: () => this.state.set(null),
      });
    });
  }

  // The backend re-verifies department/health/police scope on every request
  // (403s an out-of-scope caller); this is just UI gating for who sees the
  // buttons at all. Police now act through this single unified panel too —
  // the backend applies FIR/audit/women-safety extensions automatically.
  readonly canAct = computed(() =>
    this.auth.hasRole('official') ||
    this.auth.hasRole('admin') ||
    this.auth.hasRole('police') ||
    this.auth.hasAnyRole(['health_dept', 'health_district', 'hospital_manager'])
  );

  readonly isPolice = computed(() => this.auth.hasRole('police'));

  // Police get an "Action taken" step (no Reject — police close a case as
  // resolved, they don't reject a report); everyone else keeps the original
  // four-step lifecycle.
  private static readonly BASE_ACTIONS: { status: ServiceStatus; label: string }[] = [
    { status: 'acknowledged', label: 'Acknowledge' },
    { status: 'in_progress', label: 'Mark in progress' },
    { status: 'resolved', label: 'Resolve' },
    { status: 'rejected', label: 'Reject' },
  ];

  private static readonly POLICE_ACTIONS: { status: ServiceStatus; label: string }[] = [
    { status: 'acknowledged', label: 'Acknowledge' },
    { status: 'in_progress', label: 'Mark in progress' },
    { status: 'action_taken', label: 'Action taken' },
    { status: 'resolved', label: 'Resolve' },
  ];

  readonly actions = computed(() =>
    this.isPolice() ? ServiceStatusComponent.POLICE_ACTIONS : ServiceStatusComponent.BASE_ACTIONS
  );

  setStatus(status: ServiceStatus): void {
    this.saving.set(true);
    this.error.set('');
    const firRef = this.isPolice() ? this.firRef.trim() || undefined : undefined;
    this.api.setStatus(this.issueId(), status, undefined, firRef).subscribe({
      next: (s) => {
        this.state.set(s);
        this.saving.set(false);
      },
      error: (err) => {
        this.saving.set(false);
        this.error.set(err?.error?.error ?? this.i18n.t('Could not update status.'));
      },
    });
  }

  rate(n: number): void {
    this.api.feedback(this.issueId(), n).subscribe({
      next: (s) => this.state.set(s),
      error: () => {},
    });
  }

  /** Helm badge tone for the service status (status tokens, no hex). */
  statusTone(s: ServiceStatus): BadgeVariants['variant'] {
    if (s === 'resolved') return 'resolved';
    if (s === 'in_progress' || s === 'action_taken') return 'pending';
    return 'secondary';
  }

  /** Helm badge tone for the SLA state. */
  slaTone(sla: string): BadgeVariants['variant'] {
    switch (sla) {
      case 'on_time': case 'resolved': return 'resolved';
      case 'due_soon': return 'pending';
      case 'breached': return 'critical';
      default: return 'secondary';
    }
  }

  statusLabel(s: ServiceStatus): string {
    return { received: 'Received', acknowledged: 'Acknowledged', in_progress: 'In progress', action_taken: 'Action taken', resolved: 'Resolved', rejected: 'Closed' }[s] ?? s;
  }

  slaLabel(s: ServiceState): string {
    switch (s.slaState) {
      case 'on_time': return s.daysLeft != null ? `${this.i18n.t('On track')} · ${s.daysLeft} ${this.i18n.t('days left')}` : this.i18n.t('On track');
      case 'due_soon': return s.daysLeft != null ? `${this.i18n.t('Due in')} ${s.daysLeft} ${this.i18n.t('days')}` : this.i18n.t('Due soon');
      case 'breached': return s.daysLeft != null ? `${this.i18n.t('Breached')} · ${Math.abs(s.daysLeft)} ${this.i18n.t('days over')}` : this.i18n.t('SLA breached');
      case 'resolved': return this.i18n.t('Resolved');
      case 'rejected': return this.i18n.t('Closed');
      default: return this.i18n.t('Awaiting acknowledgement');
    }
  }
}
