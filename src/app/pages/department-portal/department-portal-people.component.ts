import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { AuthService } from '../../core/auth/auth.service';
import { OfficialService } from '../../core/official/official.service';
import { OfficialAssignment } from '../../core/official/official.models';
import { DepartmentService } from '../../core/departments/department.service';
import { Department } from '../../core/departments/department.models';
import { JurisdictionService } from '../../core/jurisdiction/jurisdiction.service';
import { District } from '../../core/jurisdiction/jurisdiction.models';
import { I18nService } from '../../core/i18n/i18n.service';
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

/**
 * Staff provisioning for the Department Portal, in two modes:
 *
 *  • ADMIN — full control via the admin endpoints (any department, statewide or
 *    district, staff or lead; target by user UUID). Same behaviour as before.
 *  • STATE-LEAD — a department lead (state-scope, role_level='lead') provisions
 *    DISTRICT-scoped staff for their OWN department(s), via the delegated
 *    /department/officers endpoints, targeting users by email. This is the
 *    "each department manages its own district users" delegation.
 *
 * The mode is chosen from the caller's role; the backend re-authorizes either way.
 */
@Component({
  selector: 'app-department-portal-people',
  imports: [
    FormsModule, HlmButton, HlmLabel, AsyncComponent, DataTableComponent, DataTableCellDirective, InputDirective, NoticeComponent,
    DashboardPageComponent, PageHeaderComponent, PanelComponent, SelectDirective,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [level]="2" [title]="i18n.t('Staff provisioning')"
        [description]="isAdmin()
          ? i18n.t('Assign users as department officials, scoped to a department and (optionally) a district.')
          : i18n.t('Add district staff for the department(s) you lead. A user must sign in once before you can add them by email.')" />

      @if (!isAdmin() && !canProvision() && !loading()) {
        <ui-notice tone="muted">
          {{ i18n.t("You don't have a state-level department lead assignment, so you can't provision staff here. Ask a platform admin to grant one.") }}
        </ui-notice>
      } @else {
        <ui-panel [title]="isAdmin() ? i18n.t('Assign an official') : i18n.t('Add district staff')">
          <form class="pp-form" (submit)="$event.preventDefault(); provision()">
            @if (promoteError()) { <ui-notice tone="critical" live>{{ promoteError() }}</ui-notice> }
            <div class="pp-row">
              @if (isAdmin()) {
                <div class="pp-field">
                  <label hlmLabel for="pp-user">{{ i18n.t('User ID') }}</label>
                  <input hlmInput id="pp-user" name="user" type="text" [(ngModel)]="promoteUserId" [placeholder]="i18n.t('User UUID (from Admin Console → Users)')" />
                </div>
              } @else {
                <div class="pp-field">
                  <label hlmLabel for="pp-email">{{ i18n.t('User email') }}</label>
                  <input hlmInput id="pp-email" name="email" type="email" [(ngModel)]="promoteEmail" [placeholder]="i18n.t('staff@example.com — they must have signed in once')" />
                </div>
              }
              <div class="pp-field">
                <label hlmLabel for="pp-dept">{{ i18n.t('Department') }}</label>
                <select hlmSelect id="pp-dept" name="dept" [(ngModel)]="promoteDept">
                  <option value="">{{ i18n.t('— Select department —') }}</option>
                  @for (d of departments(); track d.id) { <option [value]="d.id">{{ d.name }}</option> }
                </select>
              </div>
            </div>
            <div class="pp-row">
              <div class="pp-field">
                <label hlmLabel for="pp-district">
                  @if (isAdmin()) { {{ i18n.t('District (optional — narrows scope to this district only)') }} }
                  @else { {{ i18n.t('District') }} <span class="pp-req">{{ i18n.t('(required)') }}</span> }
                </label>
                <select hlmSelect id="pp-district" name="district" [(ngModel)]="promoteDistrictId">
                  @if (isAdmin()) {
                    <option [ngValue]="null">{{ i18n.t('Statewide') }}</option>
                  } @else {
                    <option [ngValue]="null">{{ i18n.t('— Select district —') }}</option>
                  }
                  @for (d of districts(); track d.id) { <option [ngValue]="d.id">{{ d.name }}</option> }
                </select>
              </div>
              @if (isAdmin()) {
                <div class="pp-field">
                  <label hlmLabel for="pp-level">{{ i18n.t('Role level') }}</label>
                  <select hlmSelect id="pp-level" name="level" [(ngModel)]="promoteLevel">
                    <option value="staff">{{ i18n.t('Staff') }}</option>
                    <option value="lead">{{ i18n.t('Lead') }}</option>
                  </select>
                </div>
              }
            </div>
            <div>
              <button hlmBtn type="submit"
                [disabled]="promoting() || !promoteDept || (isAdmin() ? !promoteUserId : (!promoteEmail || !promoteDistrictId))">
                {{ promoting() ? i18n.t('Assigning…') : (isAdmin() ? i18n.t('Assign official') : i18n.t('Add staff')) }}
              </button>
            </div>
          </form>
        </ui-panel>

        <ui-panel plain [title]="isAdmin() ? i18n.t('Current officials') : i18n.t('District staff')" [count]="officials().length">
          <ui-async [state]="loading() ? 'loading' : officials().length ? 'ready' : 'empty'" [emptyText]="i18n.t('No officials assigned yet.')">
            <ui-data-table [columns]="columns()" [rows]="officials()" [rowKey]="officialKey" [pageSize]="25" [pageSizes]="[25, 50, 100]"
              [caption]="isAdmin() ? i18n.t('Current officials') : i18n.t('District staff')">
              <ng-template uiCell="user" let-a>
                <div class="pp-user">{{ a.userName || a.userEmail || a.userId }}</div>
                @if (a.userName && a.userEmail) { <div class="pp-email">{{ a.userEmail }}</div> }
              </ng-template>
              <ng-template uiCell="actions" let-a>
                <button hlmBtn variant="ghost" size="xs" type="button" class="pp-revoke" (click)="revoke(a)">{{ i18n.t('Revoke') }}</button>
              </ng-template>
            </ui-data-table>
          </ui-async>
        </ui-panel>
      }
    </ui-dashboard-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .page-head { padding: 0 0 var(--ds-space-md); }
      .pp-form { display: flex; flex-direction: column; gap: var(--ds-space-sm); }
      .pp-row { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(14rem, 100%), 1fr)); gap: var(--ds-space-sm); }
      .pp-field { display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: 0; }
      .pp-req { color: var(--status-critical-fg); font-weight: 700; }
      .pp-user { color: var(--text-primary); font-weight: 600; }
      .pp-email { font-size: var(--ds-text-meta); color: var(--text-muted); }
      .pp-revoke { color: var(--status-critical-fg); }
    `
  ]
})
export class DepartmentPortalPeopleComponent implements OnInit {
  private readonly auth = inject(AuthService);
  private readonly officialApi = inject(OfficialService);
  private readonly departmentSvc = inject(DepartmentService);
  private readonly jurisdictionApi = inject(JurisdictionService);
  private readonly confirm = inject(ConfirmService);
  private readonly toast = inject(ToastService);
  readonly i18n = inject(I18nService);

  readonly officialKey = (a: OfficialAssignment) => a.id;
  readonly columns = computed<DataTableColumn<OfficialAssignment>[]>(() => [
    { key: 'user', header: this.i18n.t('User'), sortable: true, value: (a) => a.userName || a.userEmail || a.userId },
    { key: 'department', header: this.i18n.t('Department'), sortable: true, value: (a) => a.departmentName || a.departmentSlug || '' },
    { key: 'scope', header: this.i18n.t('Scope'), sortable: true, value: (a) => a.districtName || this.i18n.t('Statewide') },
    { key: 'actions', header: '', align: 'end' },
  ]);

  readonly isAdmin = computed(() => this.auth.hasRole('admin'));

  readonly officials = signal<OfficialAssignment[]>([]);
  readonly departments = signal<Department[]>([]);
  readonly districts = signal<District[]>([]);
  readonly loading = signal(true);
  /** Department slugs a non-admin state-lead may provision into. */
  readonly ledDepartments = signal<string[]>([]);
  readonly canProvision = computed(() => this.isAdmin() || this.ledDepartments().length > 0);

  readonly promoting = signal(false);
  readonly promoteError = signal('');
  promoteUserId = '';
  promoteEmail = '';
  promoteDept = '';
  promoteDistrictId: number | null = null;
  promoteLevel: 'lead' | 'staff' = 'staff';

  ngOnInit(): void {
    this.jurisdictionApi.districts().subscribe({ next: (d) => this.districts.set(d), error: () => {} });
    if (this.isAdmin()) {
      this.departmentSvc.catalog().subscribe({ next: (d) => this.departments.set(d), error: () => {} });
      this.reload();
    } else {
      this.resolveLedDepartments();
      this.reload();
    }
  }

  /** For a state-lead: find which departments they lead and offer only those. */
  private resolveLedDepartments(): void {
    this.officialApi.myAssignments().subscribe({
      next: (r) => {
        const led = Array.from(
          new Set(
            (r.assignments ?? [])
              .filter((a) => a.roleLevel === 'lead' && !a.districtId && a.departmentSlug)
              .map((a) => a.departmentSlug as string)
          )
        );
        this.ledDepartments.set(led);
        if (led.length && !this.promoteDept) this.promoteDept = led[0];
        this.departmentSvc.catalog().subscribe({
          next: (all) => this.departments.set(all.filter((d) => led.includes(d.id))),
          error: () => {},
        });
      },
      error: () => {},
    });
  }

  private reload(): void {
    this.loading.set(true);
    if (this.isAdmin()) {
      this.officialApi.listAll().subscribe({
        next: (a) => { this.officials.set(a); this.loading.set(false); },
        error: () => this.loading.set(false),
      });
    } else {
      this.officialApi.listDepartmentOfficers().subscribe({
        next: (r) => { this.officials.set(r.assignments ?? []); this.loading.set(false); },
        error: () => this.loading.set(false),
      });
    }
  }

  provision(): void {
    if (this.promoting() || !this.promoteDept) return;
    this.promoting.set(true);
    this.promoteError.set('');

    const done = () => {
      this.toast.success(this.isAdmin() ? this.i18n.t('Official assigned') : this.i18n.t('Staff added'));
      this.promoting.set(false);
      this.promoteUserId = '';
      this.promoteEmail = '';
      this.promoteDistrictId = null;
      this.reload();
    };
    const fail = (e: any) => {
      this.promoteError.set(e?.error?.error ?? this.i18n.t('Could not assign official.'));
      this.promoting.set(false);
    };

    if (this.isAdmin()) {
      if (!this.promoteUserId) { this.promoting.set(false); return; }
      this.officialApi.promote({
        userId: this.promoteUserId.trim(),
        departmentSlug: this.promoteDept,
        districtId: this.promoteDistrictId ?? undefined,
        roleLevel: this.promoteLevel,
      }).subscribe({ next: done, error: fail });
    } else {
      if (!this.promoteEmail.trim() || !this.promoteDistrictId) { this.promoting.set(false); return; }
      this.officialApi.provisionDistrictOfficer({
        email: this.promoteEmail.trim(),
        departmentSlug: this.promoteDept,
        districtId: this.promoteDistrictId,
      }).subscribe({ next: done, error: fail });
    }
  }

  async revoke(a: OfficialAssignment): Promise<void> {
    const who = a.userName || a.userEmail || a.userId;
    const ok = await this.confirm.ask({
      title: this.i18n.t('Revoke this assignment?'),
      message: `${who} — ${a.displayLabel}`,
      confirmLabel: this.i18n.t('Revoke'),
      destructive: true,
    });
    if (!ok) return;
    const obs = this.isAdmin()
      ? this.officialApi.revoke(a.id)
      : this.officialApi.revokeDistrictOfficer(a.id);
    obs.subscribe({
      next: () => { this.toast.success(this.i18n.t('Assignment revoked')); this.reload(); },
      error: (e) => this.toast.error(e?.error?.error ?? this.i18n.t('Could not revoke.')),
    });
  }
}
