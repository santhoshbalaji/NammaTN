import { ChangeDetectorRef, Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { Observable } from 'rxjs';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { LucideCircleCheck, LucideTriangleAlert } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmLabel } from '@spartan-ng/helm/label';
import { HlmSpinner } from '@spartan-ng/helm/spinner';
import { HlmToggleGroup, HlmToggleGroupItem } from '@spartan-ng/helm/toggle-group';

import { AdminUserService } from '../../core/admin/admin-user.service';
import { OfficialService } from '../../core/official/official.service';
import { RepresentativeService } from '../../core/representative/representative.service';
import { DepartmentService } from '../../core/departments/department.service';
import { Department } from '../../core/departments/department.models';
import { JurisdictionService } from '../../core/jurisdiction/jurisdiction.service';
import { District } from '../../core/jurisdiction/jurisdiction.models';
import { ProfileService } from '../../core/profile/profile.service';
import { AssemblyConstituency } from '../../core/profile/profile.models';
import { PCOption } from '../../core/representative/representative.models';
import { User } from '../../core/auth/auth.models';
import { HttpClient } from '@angular/common/http';
import { environment } from '../../../environments/environment';
import { injectAdminI18n } from './admin.i18n';
import { ConfirmService } from '../../ui/confirm.service';
import { InputDirective } from '../../ui/input.directive';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PasswordInputComponent } from '../../ui/password-input.component';
import { SelectDirective } from '../../ui/select.directive';
import { ToastService } from '../../ui/toast.service';
import { AdminNavComponent } from './admin-nav.component';

type UserType = 'official' | 'representative' | 'admin';
type Mode = 'create' | 'update';

/**
 * Unified admin user-provisioning page (/admin/users/new) — a dedicated page
 * within the admin console for creating and maintaining staff accounts.
 *
 * Create: pick a type (Official / Representative / Admin); we create the base
 * user with an admin-supplied password, then layer on the specialised role +
 * scoped assignment via the existing endpoints (OfficialService.promote /
 * RepresentativeService.assign / grant-admin).
 *
 * Update: pick an existing user; rename them, set a new password, and see their
 * current roles.
 */
@Component({
  selector: 'app-admin-user-provision',
  imports: [
    FormsModule, RouterLink, HlmBadge, HlmButton, HlmCard, HlmLabel, HlmSpinner, HlmToggleGroup, HlmToggleGroupItem,
    InputDirective, ListCardComponent, NoticeComponent, DashboardPageComponent, PageHeaderComponent, PasswordInputComponent,
    SelectDirective, AdminNavComponent,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [bordered]="false"
        [title]="i18n.t('User provisioning')"
        [description]="i18n.t('Create and maintain staff accounts — officials, elected representatives, and admins.')" />
      <app-admin-nav active="users" />

      <div hlmToggleGroup variant="segment" [spacing]="0" type="single" [nullable]="false" class="prov-mode"
        [value]="mode()" (valueChange)="setMode($any($event))" [attr.aria-label]="i18n.t('Mode')">
        <button hlmToggleGroupItem type="button" value="create">{{ i18n.t('Create user') }}</button>
        <button hlmToggleGroupItem type="button" value="update">{{ i18n.t('Update user') }}</button>
      </div>

      <!-- ─────────────── CREATE ─────────────── -->
      @if (mode() === 'create') {
        <section hlmCard class="prov-card" [attr.aria-label]="i18n.t('Create user')">
          <div class="fld">
            <span hlmLabel id="prov-type-label">{{ i18n.t('Account type') }}</span>
            <div hlmToggleGroup variant="segment" [spacing]="0" type="single" [nullable]="false" class="prov-type"
              [value]="userType()" (valueChange)="userType.set($any($event))"
              aria-labelledby="prov-type-label" aria-describedby="prov-type-hint">
              @for (t of types; track t.key) {
                <button hlmToggleGroupItem type="button" [value]="t.key">{{ t.label }}</button>
              }
            </div>
            <span class="hint" id="prov-type-hint">{{ typeHint() }}</span>
          </div>

          <div class="form-row">
            <div class="fld">
              <label hlmLabel for="prov-email">{{ i18n.t('Email') }}</label>
              <input hlmInput id="prov-email" type="email" [(ngModel)]="email" placeholder="person@example.com" autocomplete="off" />
            </div>
            <div class="fld">
              <label hlmLabel for="prov-name">{{ i18n.t('Display name') }} <span class="opt">{{ i18n.t('(optional)') }}</span></label>
              <input hlmInput id="prov-name" type="text" [(ngModel)]="displayName" [placeholder]="i18n.t('Defaults to the email name')" />
            </div>
          </div>

          <div class="form-row">
            <div class="fld">
              <label hlmLabel for="prov-pw">{{ i18n.t('Password') }}</label>
              <ui-password-input inputId="prov-pw" [(ngModel)]="password" autocomplete="new-password" />
            </div>
            <div class="fld">
              <label hlmLabel for="prov-pw2">{{ i18n.t('Confirm password') }}</label>
              <ui-password-input inputId="prov-pw2" [(ngModel)]="confirmPassword" autocomplete="new-password" />
            </div>
          </div>
          <span class="hint">{{ i18n.t('At least 8 characters') }} · {{ i18n.t("Set the account's initial password and share it with the user securely.") }}</span>

          <!-- Official-specific -->
          @if (userType() === 'official') {
            <div class="form-row">
              <div class="fld">
                <label hlmLabel for="prov-dept">{{ i18n.t('Department') }}</label>
                <select hlmSelect id="prov-dept" [(ngModel)]="deptSlug">
                  <option value="">{{ i18n.t('— Select department —') }}</option>
                  @for (d of departments(); track d.id) { <option [value]="d.id">{{ d.name }}</option> }
                </select>
              </div>
              <div class="fld">
                <label hlmLabel for="prov-district">{{ i18n.t('District') }} <span class="opt">{{ i18n.t('(optional — narrows scope)') }}</span></label>
                <select hlmSelect id="prov-district" [(ngModel)]="districtId">
                  <option [ngValue]="null">{{ i18n.t('Statewide') }}</option>
                  @for (d of districts(); track d.id) { <option [ngValue]="d.id">{{ d.name }}</option> }
                </select>
              </div>
              <div class="fld">
                <label hlmLabel for="prov-level">{{ i18n.t('Role level') }}</label>
                <select hlmSelect id="prov-level" [(ngModel)]="roleLevel">
                  <option value="staff">{{ i18n.t('Staff') }}</option>
                  <option value="lead">{{ i18n.t('Lead') }}</option>
                </select>
              </div>
            </div>
            @if (deptSlug === 'health') {
              <ui-notice tone="muted">{{ i18n.t('This is the Health department — the official also gets') }} <strong>{{ i18n.t('Health Portal') }}</strong> {{ i18n.t('access and can provision health staff (district officers & hospital managers).') }}</ui-notice>
            }
          }

          <!-- Representative-specific -->
          @if (userType() === 'representative') {
            <div class="form-row">
              <div class="fld">
                <label hlmLabel for="prov-kind">{{ i18n.t('Kind') }}</label>
                <select hlmSelect id="prov-kind" [(ngModel)]="repKind">
                  <option value="mla">{{ i18n.t('MLA (Assembly constituency)') }}</option>
                  <option value="mp">{{ i18n.t('MP (Parliamentary constituency)') }}</option>
                </select>
              </div>
              @if (repKind === 'mla') {
                <div class="fld grow">
                  <label hlmLabel for="prov-ac">{{ i18n.t('Assembly constituency') }}</label>
                  <select hlmSelect id="prov-ac" [(ngModel)]="acId">
                    <option [ngValue]="null">{{ i18n.t('— Select constituency —') }}</option>
                    @for (ac of acs(); track ac.id) { <option [ngValue]="ac.id">{{ ac.number }}. {{ ac.name }}</option> }
                  </select>
                </div>
              } @else {
                <div class="fld grow">
                  <label hlmLabel for="prov-pc">{{ i18n.t('Parliamentary constituency') }}</label>
                  <select hlmSelect id="prov-pc" [(ngModel)]="pcId">
                    <option [ngValue]="null">{{ i18n.t('— Select constituency —') }}</option>
                    @for (pc of pcs(); track pc.id) { <option [ngValue]="pc.id">{{ pc.number }}. {{ pc.name }}</option> }
                  </select>
                </div>
              }
            </div>
          }

          <!-- Admin-specific -->
          @if (userType() === 'admin') {
            <ui-notice tone="warn">{{ i18n.t('This account will have full admin access to the console. No further scoping applies.') }}</ui-notice>
          }

          @if (createError()) { <ui-notice tone="critical" boxed live>{{ createError() }}</ui-notice> }

          <div class="btn-row">
            <button hlmBtn type="button" (click)="submitCreate()" [disabled]="creating() || !canSubmitCreate()">
              @if (creating()) { <hlm-spinner class="spin" aria-hidden="true" /> }
              {{ creating() ? i18n.t('Creating…') : createButtonLabel() }}
            </button>
          </div>

          <!-- Result -->
          @if (result(); as res) {
            @if (res.warning) {
              <ui-notice tone="warn" boxed live [icon]="icons.warn" [title]="res.heading">
                <span class="res-user">{{ res.user.displayName }} · {{ res.user.email }}</span>
                {{ res.warning }}
              </ui-notice>
            } @else {
              <ui-notice tone="resolved" boxed live [icon]="icons.ok" [title]="res.heading">
                <span class="res-user">{{ res.user.displayName }} · {{ res.user.email }}</span>
                {{ i18n.t('They can sign in with the email and password you set.') }}
              </ui-notice>
            }
          }
        </section>
      }

      <!-- ─────────────── UPDATE ─────────────── -->
      @if (mode() === 'update') {
        <section hlmCard class="prov-card" [attr.aria-label]="i18n.t('Update user')">
          @if (!selectedUser()) {
            <div class="fld">
              <label hlmLabel for="prov-find">{{ i18n.t('Find a user') }}</label>
              <input hlmInput id="prov-find" type="search" [(ngModel)]="userFilter" [placeholder]="i18n.t('Search by name or email')" />
            </div>

            <ul class="user-list">
              @for (u of filteredUsers(); track u.id) {
                <li>
                  <ui-list-card dense asideCompact [title]="u.displayName" [level]="2">
                    <ng-container meta>
                      <span>{{ u.email }}</span>
                      @for (r of u.roles; track r) { <span hlmBadge variant="outline">{{ r }}</span> }
                    </ng-container>
                    <button aside hlmBtn variant="outline" size="sm" type="button" (click)="selectUser(u)"
                      [attr.aria-label]="i18n.t('Select') + ' ' + u.displayName">{{ i18n.t('Select') }}</button>
                  </ui-list-card>
                </li>
              } @empty {
                <li class="muted">{{ i18n.t('No matching users.') }}</li>
              }
            </ul>
          } @else {
            <div class="selected">
              <div class="selected__head">
                <div class="selected__who">
                  <h2 class="u-name">{{ selectedUser()!.displayName }}</h2>
                  <div class="u-email">{{ selectedUser()!.email }}</div>
                  @if (selectedUser()!.roles.length) {
                    <div class="u-roles">
                      <span>{{ i18n.t('Roles:') }}</span>
                      @for (r of selectedUser()!.roles; track r) { <span hlmBadge variant="outline">{{ r }}</span> }
                    </div>
                  }
                </div>
                <button hlmBtn variant="outline" size="sm" type="button" (click)="clearSelection()">{{ i18n.t('Choose another') }}</button>
              </div>

              <div class="fld">
                <label hlmLabel for="prov-edit-name">{{ i18n.t('Display name') }}</label>
                <input hlmInput id="prov-edit-name" type="text" [(ngModel)]="editName" />
              </div>
              @if (updateError()) { <ui-notice tone="critical" boxed live>{{ updateError() }}</ui-notice> }
              @if (updateOk()) { <ui-notice tone="resolved" boxed live>{{ i18n.t('Display name updated.') }}</ui-notice> }
              <div class="btn-row">
                <button hlmBtn type="button" (click)="saveName()" [disabled]="savingName() || !editName.trim()">
                  @if (savingName()) { <hlm-spinner class="spin" aria-hidden="true" /> }
                  {{ savingName() ? i18n.t('Saving…') : i18n.t('Save name') }}
                </button>
              </div>

              <fieldset class="pw-block">
                <legend class="pw-legend">{{ i18n.t('Set a new password') }}</legend>
                <div class="form-row">
                  <div class="fld">
                    <label hlmLabel for="prov-new-pw">{{ i18n.t('New password') }}</label>
                    <ui-password-input inputId="prov-new-pw" [(ngModel)]="newPassword" autocomplete="new-password" />
                  </div>
                  <div class="fld">
                    <label hlmLabel for="prov-new-pw2">{{ i18n.t('Confirm password') }}</label>
                    <ui-password-input inputId="prov-new-pw2" [(ngModel)]="confirmNewPassword" autocomplete="new-password" />
                  </div>
                </div>
                <span class="hint">{{ i18n.t('At least 8 characters') }}</span>
                @if (resetError()) { <ui-notice tone="critical" boxed live>{{ resetError() }}</ui-notice> }
                @if (resetOk()) { <ui-notice tone="resolved" boxed live>{{ i18n.t("Password updated. The user's previous sessions were signed out.") }}</ui-notice> }
                <div class="btn-row">
                  <button hlmBtn variant="outline" type="button" (click)="setPassword()" [disabled]="resetting() || !newPassword">
                    @if (resetting()) { <hlm-spinner class="spin" aria-hidden="true" /> }
                    {{ resetting() ? i18n.t('Saving…') : i18n.t('Set password') }}
                  </button>
                </div>
              </fieldset>

              <p class="roles-note">
                {{ i18n.t('To change roles or scoped assignments, use the') }}
                <a routerLink="/admin">{{ i18n.t('Officials / Representatives / Users tabs') }}</a> {{ i18n.t('in the admin console.') }}
              </p>
            </div>
          }
        </section>
      }
    </ui-dashboard-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .prov-head { padding: 0; }
    :host { display: block; }
    .prov-mode { width: fit-content; }
    .prov-type { width: fit-content; flex-wrap: wrap; }

    /* Unlayered: beats the helm card recipe. */
    .prov-card {
      gap: var(--ds-space-md); padding: var(--ds-space-lg);
      background: var(--surface-card); border: 1px solid var(--border-default);
      border-radius: var(--ds-radius-lg); box-shadow: var(--ds-shadow-xs);
    }
    .fld { display: flex; flex-direction: column; gap: var(--ds-space-xs); flex: 1; min-width: min(100%, 12.5rem); }
    .fld.grow { flex: 2; }
    .opt { font-weight: 400; color: var(--text-muted); }
    .hint { font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-muted); }
    .form-row { display: flex; gap: var(--ds-space-md); flex-wrap: wrap; }
    .btn-row { display: flex; gap: var(--ds-space-sm); flex-wrap: wrap; }
    .spin { width: 1rem; height: 1rem; }
    .res-user { display: block; font-weight: 600; color: var(--text-primary); }

    .pw-block {
      display: flex; flex-direction: column; gap: var(--ds-space-sm); margin: 0; min-width: 0;
      padding: var(--ds-space-md); border: 1px solid var(--border-soft); border-radius: var(--ds-radius-md);
      background: var(--surface-muted);
    }
    .pw-legend {
      padding: 0 var(--ds-space-2xs); font-size: var(--ds-text-label); font-weight: var(--ds-text-label-weight);
      line-height: var(--ds-text-label-leading); color: var(--text-primary);
    }

    .user-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-xs); max-height: 28rem; overflow-y: auto; }
    .user-list li.muted { color: var(--text-muted); font-size: var(--ds-text-meta); padding: var(--ds-space-sm); }

    .selected { display: flex; flex-direction: column; gap: var(--ds-space-md); }
    .selected__head { display: flex; justify-content: space-between; align-items: flex-start; flex-wrap: wrap; gap: var(--ds-space-md); }
    .selected__who { min-width: 0; }
    .u-name {
      margin: 0; font-size: var(--ds-text-card-title); font-weight: var(--ds-text-card-title-weight);
      line-height: var(--ds-text-card-title-leading); color: var(--text-primary); overflow-wrap: anywhere;
    }
    .u-email { color: var(--text-secondary); font-size: var(--ds-text-meta); overflow-wrap: anywhere; }
    .u-roles { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-2xs); margin-top: var(--ds-space-xs); color: var(--text-muted); font-size: var(--ds-text-meta); }
    .roles-note { font-size: var(--ds-text-meta); color: var(--text-muted); margin: 0; }
    .roles-note a { color: var(--text-brand); }
  `]
})
export class AdminUserProvisionComponent implements OnInit {
  private readonly adminUserApi = inject(AdminUserService);
  private readonly officialApi = inject(OfficialService);
  private readonly repApi = inject(RepresentativeService);
  private readonly departmentApi = inject(DepartmentService);
  private readonly jurisdictionApi = inject(JurisdictionService);
  private readonly profileApi = inject(ProfileService);
  private readonly route = inject(ActivatedRoute);
  private readonly http = inject(HttpClient);
  private readonly toast = inject(ToastService);
  private readonly confirm = inject(ConfirmService);
  private readonly cdr = inject(ChangeDetectorRef);
  readonly i18n = injectAdminI18n();

  protected readonly icons = { ok: LucideCircleCheck, warn: LucideTriangleAlert };

  readonly types: { key: UserType; label: string }[] = [
    { key: 'official', label: this.i18n.t('Official') },
    { key: 'representative', label: this.i18n.t('Representative') },
    { key: 'admin', label: this.i18n.t('Admin') },
  ];

  readonly mode = signal<Mode>('create');
  readonly userType = signal<UserType>('official');

  /** Minimum password length — mirrors the backend's store.ValidatePassword. */
  readonly minPasswordLength = 8;

  // Create form
  email = '';
  displayName = '';
  password = '';
  confirmPassword = '';
  deptSlug = '';
  districtId: number | null = null;
  roleLevel: 'lead' | 'staff' = 'staff';
  repKind: 'mla' | 'mp' = 'mla';
  acId: number | null = null;
  pcId: number | null = null;

  readonly departments = signal<Department[]>([]);
  readonly districts = signal<District[]>([]);
  readonly acs = signal<AssemblyConstituency[]>([]);
  readonly pcs = signal<PCOption[]>([]);

  readonly creating = signal(false);
  readonly createError = signal('');
  readonly result = signal<{ heading: string; user: User; warning?: string } | null>(null);

  // Update mode
  readonly allUsers = signal<User[]>([]);
  readonly userFilter = signal('');
  readonly selectedUser = signal<User | null>(null);
  editName = '';
  newPassword = '';
  confirmNewPassword = '';
  readonly savingName = signal(false);
  readonly updateError = signal('');
  readonly updateOk = signal(false);
  readonly resetting = signal(false);
  readonly resetError = signal('');
  readonly resetOk = signal(false);

  readonly filteredUsers = computed(() => {
    const q = this.userFilter().toLowerCase().trim();
    const list = this.allUsers();
    if (!q) return list.slice(0, 30);
    return list.filter((u) =>
      u.displayName.toLowerCase().includes(q) || u.email.toLowerCase().includes(q)
    ).slice(0, 30);
  });

  readonly typeHint = computed(() => {
    switch (this.userType()) {
      case 'official': return this.i18n.t('A department official — scoped queue, replies, status changes and reassignment for their department.');
      case 'representative': return this.i18n.t('An elected MLA/MP — a constituency-scoped queue with badged replies.');
      case 'admin': return this.i18n.t('Full access to the admin console.');
    }
  });

  ngOnInit(): void {
    // A failed option list used to leave its picker silently empty — say so once.
    const optionsFailed = () => this.optionsFailed();
    this.departmentApi.catalog().subscribe({ next: (d) => this.departments.set(d), error: optionsFailed });
    this.jurisdictionApi.districts().subscribe({ next: (d) => this.districts.set(d), error: optionsFailed });
    this.profileApi.allAssemblyConstituencies().subscribe({ next: (a) => this.acs.set(a), error: optionsFailed });
    this.repApi.allPCs().subscribe({ next: (p) => this.pcs.set(p), error: optionsFailed });
    this.loadUsers();

    // Pre-seed the account type from ?type= (from the admin tab buttons).
    const t = this.route.snapshot.queryParamMap.get('type');
    if (t === 'official' || t === 'representative' || t === 'admin') {
      this.userType.set(t);
    }
  }

  private optionsToastShown = false;
  private optionsFailed(): void {
    if (this.optionsToastShown) return;
    this.optionsToastShown = true;
    this.toast.error(this.i18n.t('Some lists could not be loaded'), {
      description: this.i18n.t('Reload the page to try again.'),
    });
  }

  private loadUsers(): void {
    this.http.get<User[]>(`${environment.apiUrl}/users`).subscribe({
      next: (u) => this.allUsers.set(u),
      error: () => this.toast.error(this.i18n.t('Could not load the user list.')),
    });
  }

  setMode(m: Mode): void {
    this.mode.set(m);
    this.createError.set('');
    this.updateError.set('');
  }

  createButtonLabel(): string {
    return {
      official: this.i18n.t('Create official'),
      representative: this.i18n.t('Create representative'),
      admin: this.i18n.t('Create admin'),
    }[this.userType()];
  }

  canSubmitCreate(): boolean {
    if (!this.email.trim()) return false;
    if (this.password.length < this.minPasswordLength || this.password !== this.confirmPassword) return false;
    switch (this.userType()) {
      case 'official': return !!this.deptSlug;
      case 'representative': return this.repKind === 'mla' ? this.acId != null : this.pcId != null;
      case 'admin': return true;
    }
  }

  submitCreate(): void {
    if (this.creating()) return;
    // Give a specific reason rather than a silently-disabled button.
    if (this.password.length < this.minPasswordLength) {
      this.createError.set(this.i18n.t('Password must be at least 8 characters.'));
      return;
    }
    if (this.password !== this.confirmPassword) {
      this.createError.set(this.i18n.t('The passwords do not match.'));
      return;
    }
    if (!this.canSubmitCreate()) return;
    this.creating.set(true);
    this.createError.set('');
    this.result.set(null);

    this.adminUserApi.create(this.email.trim(), this.displayName.trim(), this.password).subscribe({
      next: (user) => {
        // User exists now; layer on the role + scoped assignment.
        this.assignRole(user).subscribe({
          next: () => this.finishCreate(user),
          error: (e) => this.finishCreate(user,
            `${this.i18n.t('Account created, but the role could not be assigned')} (${e?.error?.error ?? this.i18n.t('unknown error')}). ` +
            this.i18n.t('Assign it from the admin console tabs.')),
        });
      },
      error: (e) => {
        this.creating.set(false);
        this.createError.set(e?.error?.error ?? this.i18n.t('Could not create the user.'));
      },
    });
  }

  private assignRole(user: User): Observable<unknown> {
    switch (this.userType()) {
      case 'official':
        return this.officialApi.promote({
          userId: user.id,
          departmentSlug: this.deptSlug,
          districtId: this.districtId ?? undefined,
          roleLevel: this.roleLevel,
        });
      case 'representative':
        return this.repApi.assign({
          userId: user.id,
          kind: this.repKind,
          acId: this.repKind === 'mla' ? (this.acId ?? undefined) : undefined,
          pcId: this.repKind === 'mp' ? (this.pcId ?? undefined) : undefined,
        });
      case 'admin':
        return this.adminUserApi.grantAdmin(user.id);
    }
  }

  private finishCreate(user: User, warning?: string): void {
    this.creating.set(false);
    const createdHeading = {
      official: this.i18n.t('Official account created'),
      representative: this.i18n.t('Representative account created'),
      admin: this.i18n.t('Admin account created'),
    }[this.userType()];
    const heading = warning ? this.i18n.t('User created — action needed') : createdHeading;
    this.result.set({ heading, user, warning });
    // Reset the entry fields for the next account; keep type + scope for batch entry.
    this.email = '';
    this.displayName = '';
    this.password = '';
    this.confirmPassword = '';
    this.cdr.markForCheck();
    this.loadUsers();
  }

  // ── Update mode ──
  selectUser(u: User): void {
    this.selectedUser.set(u);
    this.editName = u.displayName;
    this.newPassword = '';
    this.confirmNewPassword = '';
    this.updateError.set('');
    this.updateOk.set(false);
    this.resetError.set('');
    this.resetOk.set(false);
  }

  clearSelection(): void {
    this.selectedUser.set(null);
    this.newPassword = '';
    this.confirmNewPassword = '';
    this.resetError.set('');
    this.resetOk.set(false);
  }

  saveName(): void {
    const u = this.selectedUser();
    if (!u || this.savingName() || !this.editName.trim()) return;
    this.savingName.set(true);
    this.updateError.set('');
    this.updateOk.set(false);
    this.adminUserApi.updateName(u.id, this.editName.trim()).subscribe({
      next: (updated) => {
        this.savingName.set(false);
        this.updateOk.set(true);
        this.selectedUser.set(updated);
        this.allUsers.update((list) => list.map((x) => (x.id === updated.id ? updated : x)));
      },
      error: (e) => {
        this.savingName.set(false);
        this.updateError.set(e?.error?.error ?? this.i18n.t('Could not update the name.'));
      },
    });
  }

  async setPassword(): Promise<void> {
    const u = this.selectedUser();
    if (!u || this.resetting()) return;
    this.resetError.set('');
    this.resetOk.set(false);
    if (this.newPassword.length < this.minPasswordLength) {
      this.resetError.set(this.i18n.t('Password must be at least 8 characters.'));
      return;
    }
    if (this.newPassword !== this.confirmNewPassword) {
      this.resetError.set(this.i18n.t('The passwords do not match.'));
      return;
    }
    const ok = await this.confirm.ask({
      title: this.i18n.t('Reset password?'),
      message: `${this.i18n.t('Set a new password for')} ${u.displayName}? ${this.i18n.t('Their current sessions will be signed out.')}`,
      confirmLabel: this.i18n.t('Reset password'),
    });
    // The admin may have picked another user while the dialog was open.
    if (!ok || this.selectedUser()?.id !== u.id || this.resetting()) return;
    this.resetting.set(true);
    this.adminUserApi.resetPassword(u.id, this.newPassword).subscribe({
      next: () => {
        this.resetting.set(false);
        this.resetOk.set(true);
        this.newPassword = '';
        this.confirmNewPassword = '';
        this.cdr.markForCheck();
      },
      error: (e) => {
        this.resetting.set(false);
        this.resetError.set(e?.error?.error ?? this.i18n.t('Could not set the password.'));
      },
    });
  }
}
