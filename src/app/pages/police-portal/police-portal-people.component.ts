import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { LucideLoaderCircle, LucideTrash2, LucideUserPlus } from '@lucide/angular';
import { I18nService } from '../../core/i18n/i18n.service';
import { PoliceService } from '../../core/police/police.service';
import {
  PoliceAssignment,
  PoliceStationRecord,
  PoliceUnit,
  PoliceWing,
  ProvisionPoliceOfficerRequest,
} from '../../core/police/police.models';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmLabel } from '@spartan-ng/helm/label';
import { AsyncComponent } from '../../ui/async.component';
import { ConfirmService } from '../../ui/confirm.service';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { InputDirective } from '../../ui/input.directive';
import { NoticeComponent } from '../../ui/notice.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { SelectDirective } from '../../ui/select.directive';
import { ToastService } from '../../ui/toast.service';

/** The four user-type options offered in the enrol form. */
type UserTypeOption = 'station' | 'unit' | 'wing' | 'directorate';

/**
 * People provisioning screen for the Police Operations Portal (/police-portal/people).
 *
 * State-admin gated (403 if the signed-in officer lacks an active scope='state' assignment).
 *
 * Enrol form:
 *   - Officer email (user must have signed in at least once)
 *   - User type: Station | Unit | Wing | Directorate
 *     Station   → scope:'station' + stationId
 *     Unit      → scope:'unit' + unitId
 *     Wing      → scope:'wing' + wingSlug (kind==='police_wing')
 *     Directorate → scope:'wing' + wingSlug (kind==='directorate')
 *   - Optional rank label + display label
 *
 * List: shows all active assignments with human-readable scope labels.
 * Directorate vs wing is distinguished by matching wingSlug against wings() kind.
 */
@Component({
  selector: 'app-police-portal-people',
  imports: [
    FormsModule, HlmBadge, HlmButton, HlmLabel, AsyncComponent, DataTableComponent, DataTableCellDirective, InputDirective,
    NoticeComponent, DashboardPageComponent, PageHeaderComponent, PanelComponent, SelectDirective,
    LucideLoaderCircle, LucideTrash2, LucideUserPlus,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [level]="2" [title]="i18n.t('People')"
        [description]="i18n.t('Enrol and manage station, wing and directorate officers. Each sees only the issues routed to their scope.')" />

      <!-- ── Enrol form ── -->
      <ui-panel [title]="i18n.t('Enrol officer')">
        <form class="pp-form" (submit)="$event.preventDefault(); enrol()">
          <div class="pp-grid">
            <div class="pp-field pp-full">
              <label hlmLabel for="pp-email">{{ i18n.t("Officer's email") }}</label>
              <input hlmInput id="pp-email" name="email" type="email" autocomplete="off" aria-describedby="pp-email-hint"
                [(ngModel)]="email" [disabled]="submitting()" placeholder="officer@police.tn.gov.in" />
              <span id="pp-email-hint" class="pp-hint">{{ i18n.t('They must have signed in once') }}</span>
            </div>

            <div class="pp-field">
              <label hlmLabel for="pp-type">{{ i18n.t('User type') }}</label>
              <select hlmSelect id="pp-type" name="type" [(ngModel)]="userType" [disabled]="submitting()">
                <option value="station">{{ i18n.t('Station') }}</option>
                <option value="unit">{{ i18n.t('Unit (office)') }}</option>
                <option value="wing">{{ i18n.t('Wing') }}</option>
                <option value="directorate">{{ i18n.t('Directorate') }}</option>
              </select>
            </div>

            @if (userType === 'station') {
              <div class="pp-field pp-wide">
                <label hlmLabel for="pp-station">{{ i18n.t('Police station') }}</label>
                <select hlmSelect id="pp-station" name="station" [(ngModel)]="stationId" [disabled]="submitting() || stations().length === 0">
                  <option [ngValue]="null">{{ stations().length === 0 ? i18n.t('Loading…') : i18n.t('— Select station —') }}</option>
                  @for (s of stations(); track s.id) {
                    <option [ngValue]="s.id">{{ s.name }}@if (s.districtName) { — {{ s.districtName }} }</option>
                  }
                </select>
              </div>
            }
            @if (userType === 'unit') {
              <div class="pp-field pp-wide">
                <label hlmLabel for="pp-unit">{{ i18n.t('Police unit') }}</label>
                <select hlmSelect id="pp-unit" name="unit" [(ngModel)]="unitId" [disabled]="submitting() || units().length === 0">
                  <option [ngValue]="null">{{ units().length === 0 ? i18n.t('Loading…') : i18n.t('— Select unit —') }}</option>
                  @for (u of units(); track u.id) {
                    <option [ngValue]="u.id">{{ u.name }}@if (u.abbreviation) { ({{ u.abbreviation }}) }</option>
                  }
                </select>
              </div>
            }
            @if (userType === 'wing') {
              <div class="pp-field pp-wide">
                <label hlmLabel for="pp-wing">{{ i18n.t('Wing') }}</label>
                <select hlmSelect id="pp-wing" name="wing" [(ngModel)]="wingSlug" [disabled]="submitting() || policeWings().length === 0">
                  <option value="">{{ policeWings().length === 0 ? i18n.t('Loading…') : i18n.t('— Select wing —') }}</option>
                  @for (w of policeWings(); track w.slug) {
                    <option [value]="w.slug">{{ w.name }}@if (w.abbr) { ({{ w.abbr }}) }</option>
                  }
                </select>
              </div>
            }
            @if (userType === 'directorate') {
              <div class="pp-field pp-wide">
                <label hlmLabel for="pp-dir">{{ i18n.t('Directorate') }}</label>
                <select hlmSelect id="pp-dir" name="dir" [(ngModel)]="wingSlug" [disabled]="submitting() || directorates().length === 0">
                  <option value="">{{ directorates().length === 0 ? i18n.t('Loading…') : i18n.t('— Select directorate —') }}</option>
                  @for (d of directorates(); track d.slug) {
                    <option [value]="d.slug">{{ d.name }}@if (d.abbr) { ({{ d.abbr }}) }</option>
                  }
                </select>
              </div>
            }

            <div class="pp-field">
              <label hlmLabel for="pp-rank">{{ i18n.t('Rank') }} <span class="pp-opt">({{ i18n.t('optional') }})</span></label>
              <input hlmInput id="pp-rank" name="rank" type="text" [(ngModel)]="rankLabel" [disabled]="submitting()" [placeholder]="i18n.t('e.g. SI, DSP, SP')" />
            </div>
            <div class="pp-field">
              <label hlmLabel for="pp-label">{{ i18n.t('Display label') }} <span class="pp-opt">({{ i18n.t('optional') }})</span></label>
              <input hlmInput id="pp-label" name="label" type="text" [(ngModel)]="displayLabel" [disabled]="submitting()" [placeholder]="i18n.t('e.g. Station House Officer')" />
            </div>
          </div>

          @if (formError()) { <ui-notice tone="critical" live>{{ formError() }}</ui-notice> }

          <div>
            <button hlmBtn type="submit" [disabled]="submitting()">
              @if (submitting()) {
                <svg lucideLoaderCircle class="h-4 w-4 animate-spin" aria-hidden="true"></svg>{{ i18n.t('Enrolling…') }}
              } @else {
                <svg lucideUserPlus class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Enrol officer') }}
              }
            </button>
          </div>
        </form>
      </ui-panel>

      <!-- ── Officers list ── -->
      <ui-panel plain [title]="i18n.t('Enrolled officers')" [count]="assignments().length || null">
        <ui-async [state]="listLoading() ? 'loading' : assignments().length ? 'ready' : 'empty'" [skeletonRows]="4"
          [emptyText]="i18n.t('No officers enrolled yet.')">
          <ui-data-table [columns]="columns()" [rows]="assignments()" [rowKey]="rowKey" [pageSize]="25" [pageSizes]="[25, 50, 100]"
            [caption]="i18n.t('Enrolled officers')">
            <ng-template uiCell="officer" let-a>
              <span class="pp-name">{{ a.userName || a.userEmail || i18n.t('Unknown') }}</span>
              @if (a.userName && a.userEmail) { <span class="pp-email">{{ a.userEmail }}</span> }
            </ng-template>
            <ng-template uiCell="scope" let-a><span hlmBadge variant="brand">{{ scopeLabel(a) }}</span></ng-template>
            <ng-template uiCell="rank" let-a>
              @if (a.rankLabel) { <span hlmBadge variant="outline">{{ a.rankLabel }}</span> }
              @if (a.displayLabel) { <span class="pp-display">{{ a.displayLabel }}</span> }
            </ng-template>
            <ng-template uiCell="actions" let-a>
              <button hlmBtn variant="ghost" size="xs" type="button" class="pp-revoke" (click)="revoke(a)" [disabled]="revokingId() === a.id"
                [attr.aria-label]="i18n.t('Revoke') + ' ' + (a.userName || a.userEmail)">
                @if (revokingId() === a.id) {
                  <svg lucideLoaderCircle class="h-3.5 w-3.5 animate-spin" aria-hidden="true"></svg>
                } @else {
                  <svg lucideTrash2 class="h-3.5 w-3.5" aria-hidden="true"></svg>
                }
                {{ i18n.t('Revoke') }}
              </button>
            </ng-template>
          </ui-data-table>
        </ui-async>
      </ui-panel>
    </ui-dashboard-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .page-head { padding: 0 0 var(--ds-space-md); }
      .pp-form { display: flex; flex-direction: column; gap: var(--ds-space-sm); }
      .pp-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(14rem, 100%), 1fr)); gap: var(--ds-space-sm); }
      .pp-field { display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: 0; }
      .pp-full { grid-column: 1 / -1; }
      .pp-wide { grid-column: span 2; }
      @media (max-width: 640px) { .pp-wide { grid-column: auto; } }
      .pp-hint { font-size: var(--ds-text-meta); color: var(--text-muted); }
      .pp-opt { font-weight: 400; color: var(--text-muted); }
      .pp-name { display: block; color: var(--text-primary); font-weight: 600; }
      .pp-email, .pp-display { display: block; font-size: var(--ds-text-meta); color: var(--text-muted); }
      .pp-display { margin-top: var(--ds-space-2xs); }
      .pp-revoke { color: var(--status-critical-fg); }
    `,
  ],
})
export class PolicePortalPeopleComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly police = inject(PoliceService);
  private readonly confirm = inject(ConfirmService);
  private readonly toast = inject(ToastService);

  readonly rowKey = (a: PoliceAssignment) => a.id;
  readonly columns = computed<DataTableColumn<PoliceAssignment>[]>(() => [
    { key: 'officer', header: this.i18n.t('Officer'), sortable: true, value: (a) => a.userName || a.userEmail || '' },
    { key: 'scope', header: this.i18n.t('Scope'), sortable: true, value: (a) => this.scopeLabel(a) },
    { key: 'rank', header: this.i18n.t('Rank') },
    { key: 'actions', header: '', align: 'end' },
  ]);

  // ── Reference data ─────────────────────────────────────────────────────────
  readonly stations = signal<PoliceStationRecord[]>([]);
  readonly units = signal<PoliceUnit[]>([]);
  private readonly allWings = signal<PoliceWing[]>([]);

  /** Wings with kind === 'police_wing' */
  readonly policeWings = computed(() => this.allWings().filter((w) => w.kind === 'police_wing'));

  /** Wings with kind === 'directorate' */
  readonly directorates = computed(() => this.allWings().filter((w) => w.kind === 'directorate'));

  // ── Form state ─────────────────────────────────────────────────────────────
  email = '';
  userType: UserTypeOption = 'station';
  stationId: number | null = null;
  unitId: number | null = null;
  wingSlug = '';
  rankLabel = '';
  displayLabel = '';

  readonly submitting = signal(false);
  readonly formError = signal('');

  // ── List state ─────────────────────────────────────────────────────────────
  readonly assignments = signal<PoliceAssignment[]>([]);
  readonly listLoading = signal(true);
  readonly revokingId = signal<number | null>(null);

  ngOnInit(): void {
    this.police.stations({ limit: 500 }).subscribe({ next: (s) => this.stations.set(s), error: () => {} });
    this.police.list().subscribe({ next: (u) => this.units.set(u), error: () => {} });
    this.police.wings().subscribe({ next: (w) => this.allWings.set(w), error: () => {} });
    this.loadList();
  }

  private loadList(): void {
    this.listLoading.set(true);
    this.police.listPortalOfficers().subscribe({
      next: (r) => {
        this.assignments.set(r.assignments ?? []);
        this.listLoading.set(false);
      },
      error: () => {
        this.listLoading.set(false);
      },
    });
  }

  /** Map the form's four user-type options to the API scope + target. */
  enrol(): void {
    const emailTrimmed = this.email.trim();
    if (!emailTrimmed) {
      this.formError.set(this.i18n.t("Enter the officer's email address."));
      return;
    }
    if (this.userType === 'station' && !this.stationId) {
      this.formError.set(this.i18n.t('Select a police station.'));
      return;
    }
    if (this.userType === 'unit' && !this.unitId) {
      this.formError.set(this.i18n.t('Select a police unit.'));
      return;
    }
    if ((this.userType === 'wing' || this.userType === 'directorate') && !this.wingSlug) {
      this.formError.set(
        this.userType === 'directorate'
          ? this.i18n.t('Select a directorate.')
          : this.i18n.t('Select a wing.')
      );
      return;
    }

    // Both 'wing' and 'directorate' map to API scope='wing' + wingSlug.
    const req: ProvisionPoliceOfficerRequest = {
      email: emailTrimmed,
      scope: this.userType === 'station' ? 'station' : this.userType === 'unit' ? 'unit' : 'wing',
      stationId: this.userType === 'station' ? (this.stationId ?? undefined) : undefined,
      unitId: this.userType === 'unit' ? (this.unitId ?? undefined) : undefined,
      wingSlug: (this.userType === 'wing' || this.userType === 'directorate') ? this.wingSlug : undefined,
      rankLabel: this.rankLabel.trim() || undefined,
      displayLabel: this.displayLabel.trim() || undefined,
    };

    this.submitting.set(true);
    this.formError.set('');

    this.police.provisionOfficer(req).subscribe({
      next: (assignment) => {
        // Prepend the new assignment to the list.
        this.assignments.update((list) => [assignment, ...list]);
        this.toast.success(this.i18n.t('Officer enrolled'));
        this.resetForm();
        this.submitting.set(false);
      },
      error: (e) => {
        const status: number = e?.status ?? 0;
        if (status === 404) {
          this.formError.set(
            this.i18n.t('No user with that email — ask them to sign in once first.')
          );
        } else if (status === 403) {
          this.formError.set(this.i18n.t('Only state admins can enrol officers.'));
        } else {
          this.formError.set(e?.error?.error ?? this.i18n.t('Could not enrol officer.'));
        }
        this.submitting.set(false);
      },
    });
  }

  async revoke(a: PoliceAssignment): Promise<void> {
    const name = a.userName || a.userEmail || this.i18n.t('this officer');
    const ok = await this.confirm.ask({
      title: this.i18n.t('Revoke this assignment?'),
      message: `${this.i18n.t('Revoke')} ${name} — ${this.i18n.t('police portal assignment?')}`,
      confirmLabel: this.i18n.t('Revoke'),
      destructive: true,
    });
    if (!ok) return;
    this.revokingId.set(a.id);
    this.police.revokePortalOfficer(a.id).subscribe({
      next: () => {
        this.assignments.update((list) => list.filter((x) => x.id !== a.id));
        this.revokingId.set(null);
        this.toast.success(this.i18n.t('Assignment revoked'));
      },
      error: (e) => {
        this.toast.error(e?.error?.error ?? this.i18n.t('Could not revoke assignment.'));
        this.revokingId.set(null);
      },
    });
  }

  /**
   * Human-readable scope label for the list.
   * Directorate vs wing is determined by matching wingSlug against the wings() list kind.
   */
  scopeLabel(a: PoliceAssignment): string {
    switch (a.scope) {
      case 'state':
        return this.i18n.t('State command');
      case 'station':
        return `${this.i18n.t('Station')} — ${a.stationName ?? a.stationId ?? '—'}`;
      case 'unit':
        return `${this.i18n.t('Unit')} — ${a.unitName ?? a.unitId ?? '—'}`;
      case 'wing': {
        if (!a.wingSlug) return this.i18n.t('Wing');
        const wing = this.allWings().find((w) => w.slug === a.wingSlug);
        const kindLabel =
          wing?.kind === 'directorate'
            ? this.i18n.t('Directorate')
            : this.i18n.t('Wing');
        const name = wing?.name ?? a.wingSlug.toUpperCase();
        return `${kindLabel} — ${name}`;
      }
      default:
        return a.scope;
    }
  }

  private resetForm(): void {
    this.email = '';
    this.userType = 'station';
    this.stationId = null;
    this.unitId = null;
    this.wingSlug = '';
    this.rankLabel = '';
    this.displayLabel = '';
    this.formError.set('');
  }
}
