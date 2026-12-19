import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { NgTemplateOutlet } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import {
  LucideUserPlus, LucideShield, LucideTrash2, LucidePlus, LucideBed, LucideSearch,
} from '@lucide/angular';
import { Hospital, HospitalDistrictOfficer } from '../../core/hospitals/hospital.models';
import { HospitalService } from '../../core/hospitals/hospital.service';
import { JurisdictionService } from '../../core/jurisdiction/jurisdiction.service';
import { District } from '../../core/jurisdiction/jurisdiction.models';
import { HealthPortalService } from './health-portal.service';
import { PortalContext } from './health-portal.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { InputDirective } from '../../ui/input.directive';
import { SelectDirective } from '../../ui/select.directive';
import { HlmAvatar, HlmAvatarFallback } from '@spartan-ng/helm/avatar';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmLabel } from '@spartan-ng/helm/label';
import { AsyncComponent } from '../../ui/async.component';
import { ConfirmService } from '../../ui/confirm.service';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { ToastService } from '../../ui/toast.service';
import { TabNavComponent, type UiTab } from '../../ui/dashboard/tab-nav.component';
import { ActivatedRoute as TabRoute } from '@angular/router';
import { takeUntilDestroyed as tabUntilDestroyed } from '@angular/core/rxjs-interop';

type PeopleTab = 'officers' | 'managers';

@Component({
  selector: 'app-health-portal-people',
  imports: [
    TabNavComponent,
    NgTemplateOutlet, FormsModule, RouterLink, InputDirective, SelectDirective, HlmAvatar, HlmAvatarFallback, HlmBadge, HlmButton, HlmLabel,
    AsyncComponent, DataTableComponent, DataTableCellDirective, ListCardComponent, NoticeComponent,
    DashboardPageComponent, PageHeaderComponent, PanelComponent,
    LucideUserPlus, LucideTrash2, LucidePlus, LucideBed, LucideSearch,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [level]="2"
        [title]="tier() === 'ministry' ? i18n.t('Staff provisioning') : tier() === 'district' ? i18n.t('Hospital managers') : i18n.t('Access management')"
        [description]="headDescription()" />

      @if (contextLoading()) {
        <ui-async state="loading" skeleton="cards" [skeletonRows]="3" />
      } @else if (tier() === 'hospital') {
        <!-- Hospital tier: a pointer to the workspace Access tab -->
        <ui-notice [icon]="icons.shield" [title]="i18n.t('Access is managed per hospital.')">
          {{ i18n.t("Open your hospital's workspace and go to the") }} <strong>{{ i18n.t('Access') }}</strong> {{ i18n.t('tab to add or remove managers.') }}
        </ui-notice>
        @if (myHospitals().length > 0) {
          <ul class="hpp-links">
            @for (h of myHospitals(); track h.id) {
              <li>
                <a hlmBtn variant="outline" size="sm" [routerLink]="['/health-portal/hospitals', h.id]" [queryParams]="{ tab: 'access' }">
                  <svg lucideBed class="h-4 w-4" aria-hidden="true"></svg>{{ h.name }}
                </a>
              </li>
            }
          </ul>
        }
      } @else if (tier() === 'ministry') {
        <!-- Ministry tier: two tabs — District officers + Hospital managers -->
        <div class="ui-tab-panels">
          <ui-tab-nav class="db-tabs" [tabs]="tabNav()" [active]="activeTab()" queryParamsHandling="merge" [ariaLabel]="i18n.t('People & Access')" />

          @if (activeTab() === 'officers') {

            <div class="hpp-panel">
            @if (activeTab() === 'officers') {
              <ui-panel [title]="i18n.t('District health officers')"
                [description]="i18n.t('District officers (DDHS and equivalent) have access to all hospitals and health data in their district. Select a district to view and manage officers.')">
                <div class="hpp-field hpp-field--district">
                  <label hlmLabel for="hpp-district">{{ i18n.t('District') }}</label>
                  <select hlmSelect id="hpp-district" [ngModel]="offDistrict()" (ngModelChange)="offDistrict.set($event); loadOfficers()">
                    <option [ngValue]="null">{{ i18n.t('— select a district —') }}</option>
                    @for (d of districts(); track d.id) { <option [ngValue]="d.id">{{ d.name }}</option> }
                  </select>
                </div>

                @if (offDistrict() != null) {
                  <ui-async [state]="offLoading() ? 'loading' : (offError() && officers().length === 0) ? 'error' : officers().length ? 'ready' : 'empty'"
                    skeleton="cards" [skeletonRows]="2" [errorText]="offError()" (retry)="loadOfficers()"
                    [emptyText]="i18n.t('No officers for this district yet. Add one below.')">
                    <p class="hpp-label">{{ i18n.t('Current officers') }} — {{ officers().length }}</p>
                    <ul class="hpp-cards">
                      @for (o of officers(); track o.id) {
                        <li>
                          <ui-list-card dense asideCompact [title]="o.userName || o.userEmail || ''">
                            <hlm-avatar media class="hpp-avatar"><span hlmAvatarFallback>{{ initials(o.userName, o.userEmail) }}</span></hlm-avatar>
                            <ng-container badges>
                              @if (o.displayLabel) { <span hlmBadge variant="civic">{{ o.displayLabel }}</span> }
                            </ng-container>
                            <ng-container meta>
                              <span>{{ o.userEmail }}</span>
                              @if (o.createdAt) { <span>{{ i18n.t('Added') }} {{ formatDate(o.createdAt) }}</span> }
                            </ng-container>
                            <div aside>
                              <button hlmBtn variant="ghost" size="icon-sm" type="button" class="hpp-danger" (click)="promptRemoveOfficer(o)"
                                [title]="i18n.t('Revoke access')" [attr.aria-label]="i18n.t('Revoke') + ' ' + (o.userName || o.userEmail)">
                                <svg lucideTrash2 class="h-4 w-4" aria-hidden="true"></svg>
                              </button>
                            </div>
                          </ui-list-card>
                        </li>
                      }
                    </ul>
                  </ui-async>

                  <!-- Add officer form -->
                  @if (!offLoading()) {
                    <form class="hpp-add" (submit)="$event.preventDefault(); addOfficer()">
                      <p class="hpp-add-head"><svg lucidePlus class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Add / create a district officer') }}</p>
                      <p class="hpp-hint">
                        <strong>{{ i18n.t('Existing user?') }}</strong> {{ i18n.t("Enter their email — that's enough.") }}
                        <strong>{{ i18n.t('New officer?') }}</strong> {{ i18n.t('Add a full name and initial password to create their login.') }}
                      </p>
                      <div class="hpp-grid">
                        <div class="hpp-field">
                          <label hlmLabel for="hpp-email">{{ i18n.t('Email') }} <span class="hpp-req" aria-hidden="true">*</span></label>
                          <input hlmInput id="hpp-email" name="email" type="email" placeholder="officer@example.com"
                            [ngModel]="offEmail()" (ngModelChange)="offEmail.set($event)"
                            [attr.aria-invalid]="offFieldErrors().email ? 'true' : null" [attr.aria-describedby]="offFieldErrors().email ? 'hpp-email-err' : null" />
                          @if (offFieldErrors().email) { <span id="hpp-email-err" class="hpp-err">{{ offFieldErrors().email }}</span> }
                        </div>
                        <div class="hpp-field">
                          <label hlmLabel for="hpp-name">{{ i18n.t('Full name') }} <span class="hpp-opt">{{ i18n.t('(new account)') }}</span></label>
                          <input hlmInput id="hpp-name" name="name" [ngModel]="offName()" (ngModelChange)="offName.set($event)" placeholder="Dr. Priya Ramesh" />
                        </div>
                        <div class="hpp-field">
                          <label hlmLabel for="hpp-pw">{{ i18n.t('Initial password') }} <span class="hpp-opt">{{ i18n.t('(new account)') }}</span></label>
                          <input hlmInput id="hpp-pw" name="pw" type="password" autocomplete="new-password" [placeholder]="i18n.t('Min. 8 characters')"
                            [ngModel]="offPassword()" (ngModelChange)="offPassword.set($event)"
                            [attr.aria-invalid]="offFieldErrors().password ? 'true' : null" [attr.aria-describedby]="offFieldErrors().password ? 'hpp-pw-err' : null" />
                          @if (offFieldErrors().password) { <span id="hpp-pw-err" class="hpp-err">{{ offFieldErrors().password }}</span> }
                        </div>
                        <div class="hpp-field">
                          <label hlmLabel for="hpp-label">{{ i18n.t('Label') }} <span class="hpp-opt">{{ i18n.t('(optional)') }}</span></label>
                          <input hlmInput id="hpp-label" name="label" [ngModel]="offLabel()" (ngModelChange)="offLabel.set($event)" placeholder="DDHS" />
                        </div>
                      </div>
                      @if (offError() && officers().length > 0) { <ui-notice tone="critical" live>{{ offError() }}</ui-notice> }
                      <div>
                        <button hlmBtn type="submit" [disabled]="offSaving()">
                          <svg lucidePlus class="h-4 w-4" aria-hidden="true"></svg>{{ offSaving() ? i18n.t('Adding…') : i18n.t('Add officer') }}
                        </button>
                      </div>
                    </form>
                  }
                }
              </ui-panel>
            }
          </div>
        }

          @if (activeTab() === 'managers') {

            <div class="hpp-panel">
            @if (activeTab() === 'managers') {
              <ui-panel plain [title]="i18n.t('Hospital managers')"
                [description]="managersDescription()">
                <div class="hpp-searchbar">
                  <label class="hpp-search">
                    <span class="sr-only">{{ i18n.t('Search hospitals') }}</span>
                    <svg lucideSearch class="hpp-search-icon" aria-hidden="true"></svg>
                    <input hlmInput type="search" [ngModel]="hospSearch()" (ngModelChange)="hospSearch.set($event)" [placeholder]="i18n.t('Search by name, district…')" />
                  </label>
                  <span class="hpp-count" role="status">{{ filteredHospitals().length }} {{ i18n.t('hospitals') }}</span>
                </div>
                <ui-async [state]="hospLoading() ? 'loading' : 'ready'" [skeletonRows]="5">
                  <ui-data-table [columns]="managerColumns()" [rows]="filteredHospitals()" [rowKey]="hospKey" [pageSize]="25" [pageSizes]="[25, 50, 100]"
                    [caption]="i18n.t('Hospital managers')" [emptyText]="i18n.t('No hospitals match') + ' “' + hospSearch() + '”.'">
                    <ng-template uiCell="name" let-h><ng-container [ngTemplateOutlet]="hospName" [ngTemplateOutletContext]="{ $implicit: h }" /></ng-template>
                    <ng-template uiCell="type" let-h><span hlmBadge variant="outline">{{ i18n.t(h.hospitalType) }}</span></ng-template>
                    <ng-template uiCell="actions" let-h><ng-container [ngTemplateOutlet]="accessLink" [ngTemplateOutletContext]="{ $implicit: h, label: i18n.t('Open Access tab') }" /></ng-template>
                  </ui-data-table>
                </ui-async>
              </ui-panel>
            }
          </div>
        }
        </div>
      } @else if (tier() === 'district') {
        <!-- District tier: only the Hospital managers section -->
        <ui-panel plain [title]="i18n.t('Hospital managers')"
          [description]="i18n.t('Add or remove the staff who update operational data (beds, doctors, timings) for each of your hospitals. Click a hospital below to open its Access tab.')">
          <ui-async [state]="hospLoading() ? 'loading' : myHospitals().length ? 'ready' : 'empty'" [skeletonRows]="3"
            [emptyText]="i18n.t('No hospitals are assigned to you yet. Contact the ministry health team to get hospitals assigned to your district.')">
            <ui-data-table [columns]="districtColumns()" [rows]="myHospitals()" [rowKey]="hospKey" [pageSize]="25" [pageSizes]="[25, 50, 100]"
              [caption]="i18n.t('Hospital managers')">
              <ng-template uiCell="name" let-h><ng-container [ngTemplateOutlet]="hospName" [ngTemplateOutletContext]="{ $implicit: h }" /></ng-template>
              <ng-template uiCell="type" let-h><span hlmBadge variant="outline">{{ i18n.t(h.hospitalType) }}</span></ng-template>
              <ng-template uiCell="actions" let-h><ng-container [ngTemplateOutlet]="accessLink" [ngTemplateOutletContext]="{ $implicit: h, label: i18n.t('Manage access') }" /></ng-template>
            </ui-data-table>
          </ui-async>
        </ui-panel>
      }
    </ui-dashboard-page>

    <ng-template #hospName let-h>
      <span class="hpp-hname">{{ h.name }}</span>
      @if (h.nameLocal) { <span class="hpp-hlocal" lang="ta">{{ h.nameLocal }}</span> }
    </ng-template>
    <ng-template #accessLink let-h let-label="label">
      <a hlmBtn variant="outline" size="xs" [routerLink]="['/health-portal/hospitals', h.id]" [queryParams]="{ tab: 'access' }"
        [attr.aria-label]="label + ': ' + h.name">
        <svg lucideUserPlus class="h-3.5 w-3.5" aria-hidden="true"></svg>{{ label }}
      </a>
    </ng-template>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .page-head { padding: 0 0 var(--ds-space-md); }
    .hpp-tabs { gap: var(--ds-space-md); }
    .hpp-tab-list { width: 100%; justify-content: flex-start; border-bottom: 1px solid var(--border-default); border-radius: 0; overflow-x: auto; flex-wrap: nowrap; scrollbar-width: none; }
    .hpp-tab { flex: none; gap: var(--ds-space-xs); padding-inline: var(--ds-space-md); }
    .hpp-tab::after { bottom: -4px; }
    .hpp-panel { min-width: 0; }
    .hpp-links { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; align-items: flex-start; gap: var(--ds-space-xs); }
    .hpp-field { display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: 0; }
    .hpp-field--district { max-width: 20rem; }
    .hpp-label { margin: 0 0 var(--ds-space-xs); font-size: var(--ds-text-label); font-weight: 700; color: var(--text-muted); }
    .hpp-cards { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: repeat(auto-fill, minmax(min(19rem, 100%), 1fr)); gap: var(--ds-space-xs); }
    .hpp-avatar { width: 100%; height: 100%; border-radius: 0; }
    .hpp-danger { color: var(--status-critical-fg); }
    .hpp-add { display: flex; flex-direction: column; gap: var(--ds-space-sm); padding: var(--ds-space-md); background: var(--surface-muted); border: 1px solid var(--border-soft); border-radius: var(--ds-radius-md); }
    .hpp-add-head { display: inline-flex; align-items: center; gap: var(--ds-space-xs); margin: 0; font-weight: 700; color: var(--text-primary); }
    .hpp-hint { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .hpp-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(13rem, 100%), 1fr)); gap: var(--ds-space-sm); }
    .hpp-req { color: var(--status-critical-fg); }
    .hpp-opt { font-weight: 400; color: var(--text-muted); }
    .hpp-err { font-size: var(--ds-text-meta); color: var(--status-critical-fg); }
    .hpp-searchbar { display: flex; align-items: center; gap: var(--ds-space-sm); flex-wrap: wrap; }
    .hpp-search { position: relative; flex: 1 1 16rem; min-width: 0; max-width: 28rem; }
    .hpp-search input { padding-left: 2rem; }
    .hpp-search-icon { position: absolute; left: 0.65rem; top: 50%; translate: 0 -50%; width: 1rem; height: 1rem; color: var(--text-muted); pointer-events: none; }
    .hpp-count { font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .hpp-hname { color: var(--text-primary); font-weight: 600; }
    .hpp-hlocal { margin-left: var(--ds-space-2xs); color: var(--text-muted); font-family: var(--font-tamil); }
  `],
})
export class HealthPortalPeopleComponent implements OnInit {
  private readonly portalService = inject(HealthPortalService);
  private readonly hospitalService = inject(HospitalService);
  private readonly jurisdictionService = inject(JurisdictionService);
  private readonly confirm = inject(ConfirmService);
  private readonly toast = inject(ToastService);
  readonly i18n = inject(I18nService);

  readonly icons = { shield: LucideShield };
  readonly hospKey = (h: Hospital) => h.id;
  readonly managerColumns = computed<DataTableColumn<Hospital>[]>(() => [
    { key: 'name', header: this.i18n.t('Hospital'), sortable: true },
    { key: 'type', header: this.i18n.t('Type'), sortable: true, value: (h) => h.hospitalType },
    { key: 'district', header: this.i18n.t('District'), sortable: true, value: (h) => h.districtName },
    { key: 'actions', header: '', align: 'end' },
  ]);
  readonly districtColumns = computed<DataTableColumn<Hospital>[]>(() => [
    { key: 'name', header: this.i18n.t('Hospital'), sortable: true },
    { key: 'type', header: this.i18n.t('Type'), sortable: true, value: (h) => h.hospitalType },
    { key: 'actions', header: '', align: 'end' },
  ]);

  // context
  readonly contextLoading = signal(true);
  readonly tier = signal<PortalContext['tier'] | null>(null);

  // ministry tabs
  readonly activeTab = signal<PeopleTab>('officers');
  readonly tabNav = computed<UiTab[]>(() => [
    { key: 'officers', label: this.i18n.t('District officers'), queryParams: { tab: 'officers' } },
    { key: 'managers', label: this.i18n.t('Hospital managers'), queryParams: { tab: 'managers' } },
  ]);
  /** Section tabs are links on `?tab=` (ui-tab-nav): Back / Forward and deep links switch them. */
  private readonly tabSync = inject(TabRoute).queryParamMap.pipe(tabUntilDestroyed()).subscribe((p) => {
    const t = p.get('tab') ?? 'officers';   // no ?tab= → the first tab (Back to the bare URL)
    if (['officers', 'managers'].includes(t)) this.activeTab.set(t as never);
  });


  // district officers (ministry only)
  readonly districts = signal<District[]>([]);
  // Form fields are signals (not plain fields) so the validation and search
  // computed()s below actually re-run when the user types — a plain field read
  // inside computed() registers no dependency and freezes the memoized value.
  readonly offDistrict = signal<number | null>(null);
  readonly officers = signal<HospitalDistrictOfficer[]>([]);
  readonly offLoading = signal(false);
  readonly offEmail = signal('');
  readonly offName = signal('');
  readonly offPassword = signal('');
  readonly offLabel = signal('');
  readonly offError = signal('');
  readonly offSaving = signal(false);
  private readonly _offDirty = signal(false);

  // inline field validation
  readonly offFieldErrors = computed<{email?: string; password?: string}>(() => {
    if (!this._offDirty()) return {};
    const errs: {email?: string; password?: string} = {};
    const email = this.offEmail().trim();
    const password = this.offPassword().trim();
    if (!email) {
      errs['email'] = this.i18n.t('Email is required.');
    } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) {
      errs['email'] = this.i18n.t('Enter a valid email address.');
    }
    if (password && password.length < 8) {
      errs['password'] = this.i18n.t('Password must be at least 8 characters.');
    }
    return errs;
  });

  // hospital list (ministry: all; district: mine)
  readonly hospLoading = signal(false);
  readonly allHospitals = signal<Hospital[]>([]);
  readonly myHospitals = signal<Hospital[]>([]);
  readonly hospSearch = signal('');

  readonly filteredHospitals = computed(() => {
    const q = this.hospSearch().trim().toLowerCase();
    if (!q) return this.allHospitals();
    return this.allHospitals().filter((h) =>
      `${h.name} ${h.nameLocal} ${h.districtName} ${h.talukName}`.toLowerCase().includes(q)
    );
  });

  ngOnInit(): void {
    this.portalService.me().subscribe({
      next: (ctx) => {
        this.tier.set(ctx.tier);
        this.contextLoading.set(false);

        if (ctx.tier === 'ministry') {
          this.jurisdictionService.districts().subscribe({ next: (d) => this.districts.set(d), error: () => {} });
          this.loadAllHospitals();
        } else if (ctx.tier === 'district') {
          this.loadMyHospitals();
        } else {
          this.loadMyHospitals();
        }
      },
      error: () => {
        this.contextLoading.set(false);
      },
    });
  }

  // ---- Helpers ----

  headDescription(): string {
    switch (this.tier()) {
      case 'ministry': return this.i18n.t('Assign district officers and manage hospital manager access across Tamil Nadu.');
      case 'district': return this.i18n.t("Manage the staff who keep your hospitals' operational data up to date.");
      default: return this.i18n.t('Manage access for your hospital workspace.');
    }
  }

  managersDescription(): string {
    return [
      this.i18n.t("Hospital managers are provisioned per hospital. Open a hospital's workspace and use its"),
      this.i18n.t('Access'),
      this.i18n.t('tab to add or remove managers.'),
      this.i18n.t('Search below to find a hospital quickly.'),
    ].join(' ');
  }

  initials(name: string | undefined, email: string | undefined): string {
    if (name?.trim()) {
      return name.trim().split(/\s+/).slice(0, 2).map((w) => w[0]?.toUpperCase() ?? '').join('');
    }
    if (email) return email[0]?.toUpperCase() ?? '?';
    return '?';
  }

  formatDate(iso: string): string {
    if (!iso) return '';
    try {
      return new Date(iso).toLocaleDateString('en-IN', { day: 'numeric', month: 'short', year: 'numeric' });
    } catch {
      return iso;
    }
  }

  // ---- District officers ----

  loadOfficers(): void {
    const districtId = this.offDistrict();
    if (districtId == null) { this.officers.set([]); return; }
    this.offLoading.set(true);
    this.offError.set('');
    this.hospitalService.listDistrictOfficers(districtId).subscribe({
      next: (list) => { this.officers.set(list); this.offLoading.set(false); },
      error: () => { this.offError.set(this.i18n.t('Could not load officers — check connection and try again.')); this.offLoading.set(false); },
    });
  }

  addOfficer(): void {
    this._offDirty.set(true);
    const errors = this.offFieldErrors();
    if (Object.keys(errors).length > 0) return;
    const districtId = this.offDistrict();
    if (this.offSaving() || districtId == null) return;
    this.offSaving.set(true);
    this.offError.set('');
    const body: { email: string; displayLabel?: string; displayName?: string; password?: string } = {
      email: this.offEmail().trim(),
    };
    if (this.offLabel().trim()) body.displayLabel = this.offLabel().trim();
    if (this.offName().trim()) body.displayName = this.offName().trim();
    if (this.offPassword().trim()) body.password = this.offPassword().trim();
    this.hospitalService.assignDistrictOfficer(districtId, body).subscribe({
      next: () => {
        this.offEmail.set('');
        this.offName.set('');
        this.offPassword.set('');
        this.offLabel.set('');
        this._offDirty.set(false);
        this.offSaving.set(false);
        this.toast.success(this.i18n.t('Officer added successfully.'));
        this.loadOfficers();
      },
      error: (err) => {
        const s = err?.status;
        const msg =
          s === 409
            ? this.i18n.t('This person already covers this district, or that email is already registered with a different role.')
            : s === 404
            ? (err?.error?.error || this.i18n.t('No account found with that email. Add a full name and password to create their login.'))
            : (err?.error?.error || this.i18n.t('Could not add officer — please try again.'));
        this.offError.set(msg);
        this.offSaving.set(false);
      },
    });
  }

  async promptRemoveOfficer(o: HospitalDistrictOfficer): Promise<void> {
    const displayName = o.userName || o.userEmail;
    const ok = await this.confirm.ask({
      title: this.i18n.t('Confirm removal'),
      message: `${this.i18n.t('Remove')} ${displayName} ${this.i18n.t('as district officer for')} ${o.districtName}? ${this.i18n.t('They will lose access to all district health data.')}`,
      confirmLabel: this.i18n.t('Remove'),
      destructive: true,
    });
    if (ok) this.removeOfficer(o);
  }

  private removeOfficer(o: HospitalDistrictOfficer): void {
    this.hospitalService.revokeDistrictOfficer(o.id).subscribe({
      next: () => {
        this.toast.success(`${o.userName || o.userEmail} ${this.i18n.t('removed.')}`);
        this.loadOfficers();
      },
      error: () => {
        this.toast.error(this.i18n.t('Could not revoke officer — try again.'));
      },
    });
  }

  // ---- Hospitals ----

  private loadAllHospitals(): void {
    this.hospLoading.set(true);
    this.hospitalService.list().subscribe({
      next: (hs) => { this.allHospitals.set(hs); this.hospLoading.set(false); },
      error: () => { this.hospLoading.set(false); },
    });
  }

  private loadMyHospitals(): void {
    this.hospLoading.set(true);
    this.hospitalService.myHospitals().subscribe({
      next: (res) => { this.myHospitals.set(res.hospitals); this.hospLoading.set(false); },
      error: () => { this.hospLoading.set(false); },
    });
  }
}
