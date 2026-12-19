import { injectStaffI18n } from '../../ui/staff/staff.i18n';
import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import {
  LucideArrowLeft, LucideSave, LucidePlus, LucideTrash2, LucideUserPlus,
  LucideX, LucideBed, LucideStethoscope, LucideActivity, LucideMapPin,
} from '@lucide/angular';
import { HospitalDetail, HospitalFacilityGroup, HospitalManager, HospitalStaff } from '../../core/hospitals/hospital.models';
import { HospitalService } from '../../core/hospitals/hospital.service';
import { AuthService } from '../../core/auth/auth.service';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCheckbox } from '@spartan-ng/helm/checkbox';
import { HlmLabel } from '@spartan-ng/helm/label';
import { AsyncComponent } from '../../ui/async.component';
import { ConfirmService } from '../../ui/confirm.service';
import { InputDirective } from '../../ui/input.directive';
import { NoticeComponent } from '../../ui/notice.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { ToastService } from '../../ui/toast.service';
import { DisplayCasePipe } from '../../ui/display-text';
import { BreadcrumbComponent } from '../../ui/detail/breadcrumb.component';
import { LucideStar } from '@lucide/angular';
import { TabNavComponent, type UiTab } from '../../ui/dashboard/tab-nav.component';
import { ActivatedRoute as TabRoute } from '@angular/router';
import { takeUntilDestroyed as tabUntilDestroyed } from '@angular/core/rxjs-interop';

type Tab = 'overview' | 'doctors' | 'facilities' | 'access';
interface WardRow { ward: string; total: number; available: number; }
interface DoctorRow {
  name: string; designation: string; department: string;
  specialty: string; consultingHours: string; onDuty: boolean; presentToday: boolean;
}

@Component({
  selector: 'app-hospital-manage',
  imports: [TabNavComponent, DisplayCasePipe, BreadcrumbComponent, LucideStar, 
    FormsModule, RouterLink, HlmBadge, HlmButton, HlmCheckbox, HlmLabel, AsyncComponent, InputDirective, NoticeComponent,
    DashboardPageComponent, PageHeaderComponent, PanelComponent, StatTileComponent,
    LucideArrowLeft, LucideSave, LucidePlus, LucideTrash2, LucideUserPlus, LucideX, LucideMapPin,
  ],
  template: `
    <ui-dashboard-page>
      @if (inPortal) {
        <a hlmBtn variant="ghost" size="sm" class="hm-back" [routerLink]="backLink()">
          <svg lucideArrowLeft class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t(backLabel()) }}
        </a>
      } @else {
        <!-- Standalone record page: the detail-page breadcrumb (round 4 rule). -->
        <ui-breadcrumb [items]="[{ label: i18n.t('Hospitals'), link: '/hospitals' }, { label: detail()?.name ?? '', link: backLink() }, { label: i18n.t('Manage') }]" />
        @if (!detail()) { <h1 class="sr-only">{{ i18n.t('Manage hospital') }}</h1> }
      }

      <ui-async [state]="loading() ? 'loading' : error() ? 'error' : 'ready'" skeleton="cards" [skeletonRows]="3" [errorText]="error()">
        @if (detail(); as d) {
          <div class="hm">
            <ui-page-header class="db-head" [level]="headingLevel" [title]="d.name | displayCase">
              <div meta class="hm-meta">
                <span hlmBadge variant="outline">{{ d.hospitalType }}</span>
                @if (d.isDistrictHead) { <span hlmBadge variant="pending"><svg lucideStar class="h-3 w-3" aria-hidden="true"></svg>{{ i18n.t('District HQ') }}</span> }
                <span class="hm-loc"><svg lucideMapPin class="h-3.5 w-3.5" aria-hidden="true"></svg>{{ d.districtName }}@if (d.talukName) { · {{ d.talukName }} }</span>
              </div>
              <button actions hlmBtn size="sm" type="button" [disabled]="saving()" (click)="save()">
                <svg lucideSave class="h-4 w-4" aria-hidden="true"></svg>{{ saving() ? i18n.t('Saving…') : i18n.t('Save changes') }}
              </button>
            </ui-page-header>
            @if (saveError()) { <ui-notice tone="critical" live>{{ saveError() }}</ui-notice> }

            <!-- Live status strip -->
            <div class="hm-tiles" role="list" [attr.aria-label]="i18n.t('Overview')">
              <ui-stat-tile role="listitem" wrap [value]="bedsAvailableStr || '—'" [label]="i18n.t('of') + ' ' + (bedsTotal || '—') + ' ' + i18n.t('beds free')" />
              <ui-stat-tile role="listitem" wrap [value]="presentCount()" [label]="i18n.t('of') + ' ' + doctors.length + ' ' + i18n.t('doctors present')" />
              <ui-stat-tile role="listitem" wrap [value]="is24h ? '24×7' : (opdHours || '—')" [label]="isEmergency ? i18n.t('Emergency ready') : i18n.t('OPD hours')" />
            </div>

            <div class="ui-tab-panels">
              <ui-tab-nav class="db-tabs" [tabs]="tabNav()" [active]="tab()" queryParamsHandling="merge" [ariaLabel]="i18n.t('Manage hospital')" />

              <!-- OVERVIEW -->
              @if (tab() === 'overview') {
                <div class="hm-panel">
                @if (tab() === 'overview') {
                  <ui-panel [title]="i18n.t('Beds')">
                    <div class="hm-grid2">
                      <div class="hm-field"><label hlmLabel for="hm-beds">{{ i18n.t('Total beds') }}</label><input hlmInput id="hm-beds" type="number" min="0" [(ngModel)]="bedsTotal" /></div>
                      <div class="hm-field"><label hlmLabel for="hm-avail">{{ i18n.t('Available now') }}</label><input hlmInput id="hm-avail" type="number" min="0" [(ngModel)]="bedsAvailableStr" /></div>
                    </div>
                    <div class="hm-subhead">
                      <span>{{ i18n.t('Ward breakdown') }}</span>
                      <button hlmBtn variant="ghost" size="sm" type="button" (click)="addWard()"><svg lucidePlus class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Add ward') }}</button>
                    </div>
                    @for (w of bedWards; track $index) {
                      <div class="hm-ward">
                        <input hlmInput [placeholder]="i18n.t('Ward (e.g. ICU)')" [attr.aria-label]="i18n.t('Ward (e.g. ICU)')" [(ngModel)]="w.ward" />
                        <div class="hm-field"><label hlmLabel [for]="'hm-wt-' + $index">{{ i18n.t('Total') }}</label><input hlmInput [id]="'hm-wt-' + $index" type="number" min="0" [(ngModel)]="w.total" /></div>
                        <div class="hm-field"><label hlmLabel [for]="'hm-wf-' + $index">{{ i18n.t('Free') }}</label><input hlmInput [id]="'hm-wf-' + $index" type="number" min="0" [(ngModel)]="w.available" /></div>
                        <span class="hm-gauge" aria-hidden="true"><span [style.width.%]="gaugePct(w)"></span></span>
                        <button hlmBtn variant="ghost" size="icon-sm" type="button" class="hm-danger" (click)="removeWard($index)" [attr.aria-label]="i18n.t('Remove') + ' ' + (w.ward || i18n.t('ward'))"><svg lucideTrash2 class="h-4 w-4" aria-hidden="true"></svg></button>
                      </div>
                    } @empty { <p class="hm-muted">{{ i18n.t('No ward breakdown yet — add General / ICU / Maternity etc.') }}</p> }
                  </ui-panel>

                  <ui-panel [title]="i18n.t('Timings & status')">
                    <div class="hm-grid2">
                      <div class="hm-field"><label hlmLabel for="hm-opd">{{ i18n.t('OPD hours') }}</label><input hlmInput id="hm-opd" [(ngModel)]="opdHours" placeholder="Mon–Sat 8:00–13:00" /></div>
                      <div class="hm-field"><label hlmLabel for="hm-visit">{{ i18n.t('Visiting hours') }}</label><input hlmInput id="hm-visit" [(ngModel)]="visitingHours" placeholder="17:00–18:30" /></div>
                    </div>
                    <div class="hm-checks">
                      <span class="hm-check"><hlm-checkbox inputId="hm-24" [(ngModel)]="is24h" /><label hlmLabel for="hm-24">{{ i18n.t('Open 24×7') }}</label></span>
                      <span class="hm-check"><hlm-checkbox inputId="hm-er" [(ngModel)]="isEmergency" /><label hlmLabel for="hm-er">{{ i18n.t('Emergency services') }}</label></span>
                    </div>
                  </ui-panel>

                  <ui-panel [title]="i18n.t('Contact')">
                    <div class="hm-grid2">
                      <div class="hm-field"><label hlmLabel for="hm-phone">{{ i18n.t('Phone') }}</label><input hlmInput id="hm-phone" type="tel" [(ngModel)]="phone" /></div>
                      <div class="hm-field"><label hlmLabel for="hm-web">{{ i18n.t('Website') }}</label><input hlmInput id="hm-web" type="url" [(ngModel)]="website" /></div>
                    </div>
                    <div class="hm-field"><label hlmLabel for="hm-addr">{{ i18n.t('Address') }}</label><input hlmInput id="hm-addr" [(ngModel)]="address" /></div>
                  </ui-panel>
                }
              </div>
        }

              <!-- DOCTORS -->
              @if (tab() === 'doctors') {
                <div class="hm-panel">
                @if (tab() === 'doctors') {
                  <ui-panel [title]="i18n.t('Doctors & key staff — toggle who is present today')">
                    <button actions hlmBtn variant="outline" size="sm" type="button" (click)="addDoctor()"><svg lucidePlus class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Add doctor') }}</button>
                    @for (doc of doctors; track $index) {
                      <div class="hm-doc" [class.hm-doc--present]="doc.presentToday">
                        <div class="hm-doc-grid">
                          <input hlmInput [placeholder]="i18n.t('Name')" [attr.aria-label]="i18n.t('Name')" [(ngModel)]="doc.name" />
                          <input hlmInput [placeholder]="i18n.t('Designation')" [attr.aria-label]="i18n.t('Designation')" [(ngModel)]="doc.designation" />
                          <input hlmInput [placeholder]="i18n.t('Specialty / Dept')" [attr.aria-label]="i18n.t('Specialty / Dept')" [(ngModel)]="doc.specialty" />
                          <input hlmInput [placeholder]="i18n.t('Consulting hours')" [attr.aria-label]="i18n.t('Consulting hours')" [(ngModel)]="doc.consultingHours" />
                        </div>
                        <div class="hm-doc-actions">
                          <span class="hm-check"><hlm-checkbox [inputId]="'hm-duty-' + $index" [(ngModel)]="doc.onDuty" /><label hlmLabel [for]="'hm-duty-' + $index">{{ i18n.t('On duty') }}</label></span>
                          <span class="hm-check"><hlm-checkbox [inputId]="'hm-pres-' + $index" [(ngModel)]="doc.presentToday" /><label hlmLabel [for]="'hm-pres-' + $index">{{ i18n.t('Present') }}</label></span>
                          <button hlmBtn variant="ghost" size="icon-sm" type="button" class="hm-danger" (click)="removeDoctor($index)" [attr.aria-label]="i18n.t('Remove') + ' ' + (doc.name || i18n.t('doctor'))"><svg lucideTrash2 class="h-4 w-4" aria-hidden="true"></svg></button>
                        </div>
                      </div>
                    } @empty { <p class="hm-muted">{{ i18n.t('No doctors listed yet.') }}</p> }
                  </ui-panel>
                }
              </div>
        }

              <!-- FACILITIES & TREATMENTS -->
              @if (tab() === 'facilities') {
                <div class="hm-panel">
                @if (tab() === 'facilities') {
                  <ui-panel [title]="i18n.t('Specialties & accreditation')">
                    <div class="hm-field"><label hlmLabel for="hm-spec">{{ i18n.t('Specialties') }} <span class="hm-muted">({{ i18n.t('Comma-separated') }})</span></label><input hlmInput id="hm-spec" [(ngModel)]="specialtiesStr" placeholder="Cardiology, Nephrology, …" /></div>
                    <div class="hm-field"><label hlmLabel for="hm-treat">{{ i18n.t('Treatments / procedures') }} <span class="hm-muted">({{ i18n.t('Comma-separated') }})</span></label><input hlmInput id="hm-treat" [(ngModel)]="treatmentsStr" placeholder="Dialysis, Cardiac cath, …" /></div>
                    <div class="hm-field"><label hlmLabel for="hm-acc">{{ i18n.t('Accreditation') }} <span class="hm-muted">({{ i18n.t('Comma-separated') }})</span></label><input hlmInput id="hm-acc" [(ngModel)]="accreditationStr" placeholder="NABH, NABL" /></div>
                  </ui-panel>
                  <ui-panel [title]="i18n.t('Facility groups')">
                    <button actions hlmBtn variant="outline" size="sm" type="button" (click)="addFacilityGroup()"><svg lucidePlus class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Add group') }}</button>
                    @for (g of facilities; track $index) {
                      <div class="hm-fac">
                        <input hlmInput [placeholder]="i18n.t('Category (e.g. Critical Care)')" [attr.aria-label]="i18n.t('Category (e.g. Critical Care)')" [(ngModel)]="g.category" />
                        <input hlmInput [placeholder]="i18n.t('Items, comma-separated (ICU, NICU, …)')" [attr.aria-label]="i18n.t('Items, comma-separated (ICU, NICU, …)')" [(ngModel)]="g.itemsStr" />
                        <button hlmBtn variant="ghost" size="icon-sm" type="button" class="hm-danger" (click)="removeFacilityGroup($index)" [attr.aria-label]="i18n.t('Remove') + ' ' + (g.category || i18n.t('group'))"><svg lucideTrash2 class="h-4 w-4" aria-hidden="true"></svg></button>
                      </div>
                    } @empty { <p class="hm-muted">{{ i18n.t('No facility groups yet.') }}</p> }
                  </ui-panel>
                }
              </div>
        }

              <!-- ACCESS (admin / district) -->
              @if (canManageAccess()) {
                @if (tab() === 'access') {
                  <div class="hm-panel">
                  @if (tab() === 'access') {
                    <ui-panel [title]="i18n.t('Hospital managers')" [description]="managersHint()">
                      @if (managersError()) { <ui-notice tone="critical" live>{{ managersError() }}</ui-notice> }
                      <ul class="hm-mgrs">
                        @for (m of managers(); track m.id) {
                          <li>
                            <span><strong>{{ m.userName || m.userEmail }}</strong> <span class="hm-muted">{{ m.displayLabel }}</span></span>
                            <button hlmBtn variant="ghost" size="icon-sm" type="button" class="hm-danger" (click)="revokeManager(m)" [attr.aria-label]="i18n.t('Revoke') + ' ' + (m.userName || m.userEmail)"><svg lucideX class="h-4 w-4" aria-hidden="true"></svg></button>
                          </li>
                        } @empty { <li class="hm-muted">{{ i18n.t('No managers assigned.') }}</li> }
                      </ul>
                      <form class="hm-assign" (submit)="$event.preventDefault(); assignManager()">
                        <p class="hm-subhead"><span>{{ i18n.t('Add a manager') }}</span></p>
                        <p class="hm-muted">{{ i18n.t('Existing user? Enter their email. New staff? Add a name + initial password to create their login.') }}</p>
                        <div class="hm-grid4">
                          <input hlmInput name="email" type="email" [placeholder]="i18n.t('Email')" [attr.aria-label]="i18n.t('Email')" [(ngModel)]="assignEmail" />
                          <input hlmInput name="name" [placeholder]="i18n.t('Full name (new user)')" [attr.aria-label]="i18n.t('Full name (new user)')" [(ngModel)]="assignName" />
                          <input hlmInput name="pw" type="password" autocomplete="new-password" [placeholder]="i18n.t('Initial password (new user)')" [attr.aria-label]="i18n.t('Initial password (new user)')" [(ngModel)]="assignPassword" />
                          <input hlmInput name="label" [placeholder]="i18n.t('Label e.g. RMO (optional)')" [attr.aria-label]="i18n.t('Label e.g. RMO (optional)')" [(ngModel)]="assignLabel" />
                        </div>
                        @if (assignError()) { <ui-notice tone="critical" live>{{ assignError() }}</ui-notice> }
                        <div class="hm-end">
                          <button hlmBtn size="sm" type="submit" [disabled]="assignSaving()"><svg lucideUserPlus class="h-4 w-4" aria-hidden="true"></svg>{{ assignSaving() ? i18n.t('Adding…') : i18n.t('Add manager') }}</button>
                        </div>
                      </form>
                    </ui-panel>
                  }
                </div>
        }
              }
            </div>
          </div>
        }
      </ui-async>
    </ui-dashboard-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .hm-back { align-self: flex-start; padding-inline: var(--ds-space-xs); }
    .page-head { padding: 0 0 var(--ds-space-md); }
    .hm { display: flex; flex-direction: column; gap: var(--ds-space-md); }
    .hm-meta { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-2xs); margin-top: var(--ds-space-xs); }
    .hm-loc { display: inline-flex; align-items: center; gap: var(--ds-space-2xs); font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .hm-tiles { display: grid; gap: var(--ds-space-xs); grid-template-columns: repeat(auto-fit, minmax(min(10rem, 100%), 1fr)); }
    .hm-tabs { gap: var(--ds-space-md); }
    .hm-tab-list { width: 100%; justify-content: flex-start; border-bottom: 1px solid var(--border-default); border-radius: 0; overflow-x: auto; flex-wrap: nowrap; scrollbar-width: none; }
    .hm-tab { flex: none; padding-inline: var(--ds-space-md); }
    .hm-tab::after { bottom: -4px; }
    .hm-panel { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }
    .hm-field { display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: 0; }
    .hm-grid2 { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(13rem, 100%), 1fr)); gap: var(--ds-space-sm); }
    .hm-grid4 { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(11rem, 100%), 1fr)); gap: var(--ds-space-xs); }
    .hm-subhead { display: flex; justify-content: space-between; align-items: center; gap: var(--ds-space-xs); margin: 0; font-size: var(--ds-text-label); font-weight: 600; color: var(--text-secondary); }
    .hm-muted { margin: 0; color: var(--text-secondary); font-size: var(--ds-text-meta); font-weight: 400; }
    .hm-checks { display: flex; flex-wrap: wrap; gap: var(--ds-space-md); }
    .hm-check { display: inline-flex; align-items: center; gap: var(--ds-space-xs); }
    .hm-ward { display: grid; grid-template-columns: minmax(0, 1.5fr) minmax(0, 0.8fr) minmax(0, 0.8fr) minmax(4rem, 1fr) auto; gap: var(--ds-space-xs); align-items: end; }
    @media (max-width: 640px) { .hm-ward { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); } }
    .hm-gauge { align-self: center; display: block; height: 0.5rem; border-radius: var(--ds-radius-pill); background: var(--surface-muted); overflow: hidden; }
    .hm-gauge span { display: block; height: 100%; background: var(--status-resolved-fg); }
    .hm-doc { display: flex; flex-direction: column; gap: var(--ds-space-xs); padding: var(--ds-space-sm); border: 1px solid var(--border-default); border-radius: var(--ds-radius-md); }
    .hm-doc--present { border-color: var(--status-resolved-border); background: var(--status-resolved-bg); }
    .hm-doc-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(10rem, 100%), 1fr)); gap: var(--ds-space-xs); }
    .hm-doc-actions { display: flex; align-items: center; justify-content: flex-end; flex-wrap: wrap; gap: var(--ds-space-md); }
    .hm-fac { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 2fr) auto; gap: var(--ds-space-xs); align-items: center; }
    .hm-mgrs { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; }
    .hm-mgrs li { display: flex; align-items: center; justify-content: space-between; gap: var(--ds-space-xs); padding: var(--ds-space-xs) 0; border-top: 1px solid var(--border-soft); }
    .hm-mgrs li:first-child { border-top: 0; }
    .hm-assign { display: flex; flex-direction: column; gap: var(--ds-space-xs); padding-top: var(--ds-space-sm); border-top: 1px solid var(--border-soft); }
    .hm-end { display: flex; justify-content: flex-end; }
    .hm-danger { color: var(--status-critical-fg); }
  `],
})
export class HospitalManageComponent implements OnInit {
  private readonly service = inject(HospitalService);
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  readonly auth = inject(AuthService);
  readonly i18n = injectStaffI18n();
  private readonly confirm = inject(ConfirmService);
  private readonly toast = inject(ToastService);
  managersHint(): string { return this.i18n.t("Staff who keep this hospital's beds, doctors and timings up to date."); }
  readonly icons = { bed: LucideBed, doctor: LucideStethoscope, activity: LucideActivity };

  /** True when this workspace is opened from inside the health portal. */
  protected readonly inPortal = this.router.url.startsWith('/health-portal');
  /** Inside the Health portal the shell owns the <h1>; on /hospitals/:id/manage this page does. */
  readonly headingLevel: 1 | 2 = this.inPortal ? 2 : 1;

  backLink(): string | string[] {
    return this.inPortal ? '/health-portal/hospitals' : `/hospitals/${this.id}`;
  }

  backLabel(): string {
    return this.inPortal ? 'Back to hospitals' : 'Back to hospital';
  }

  id = 0;
  tab = signal<Tab>('overview');
  /** Eager component (plain `doctors` array): rebuilt per check. */
  tabNav(): UiTab[] {
    return [
      { key: 'overview', label: this.i18n.t('Overview'), queryParams: { tab: null } },
      { key: 'doctors', label: this.i18n.t('Doctors'), count: this.doctors.length, queryParams: { tab: 'doctors' } },
      { key: 'facilities', label: this.i18n.t('Facilities & Treatments'), queryParams: { tab: 'facilities' } },
      ...(this.canManageAccess() ? [{ key: 'access', label: this.i18n.t('Access'), queryParams: { tab: 'access' } }] : []),
    ];
  }
  /** Section tabs are links on `?tab=` (ui-tab-nav): Back / Forward and deep links switch them. */
  private readonly tabSync = inject(TabRoute).queryParamMap.pipe(tabUntilDestroyed()).subscribe((p) => {
    const t = p.get('tab') ?? 'overview';   // no ?tab= → the first tab (Back to the bare URL)
    if (['overview', 'doctors', 'facilities', 'access'].includes(t)) this.tab.set(t as never);
  });

  loading = signal(true);
  error = signal('');
  saving = signal(false);
  saveError = signal('');
  savedAt = signal<Date | null>(null);
  detail = signal<HospitalDetail | null>(null);

  // form fields
  phone = ''; website = ''; address = ''; talukName = '';
  bedsTotal = 0; bedsAvailableStr: number | string = '';
  is24h = false; isEmergency = false;
  opdHours = ''; visitingHours = '';
  specialtiesStr = ''; accreditationStr = ''; treatmentsStr = '';
  bedWards: WardRow[] = [];
  facilities: Array<{ category: string; itemsStr: string }> = [];
  doctors: DoctorRow[] = [];

  // managers panel (admin / ministry / district officer)
  managers = signal<HospitalManager[]>([]);
  managersError = signal('');
  assignEmail = ''; assignLabel = ''; assignName = ''; assignPassword = '';
  assignError = signal('');
  assignSaving = signal(false);

  presentCount = computed(() => this.detail() ? this.doctors.filter((d) => d.presentToday).length : 0);

  canManageAccess(): boolean {
    return this.auth.hasRole('admin') || this.auth.hasRole('health_dept') || this.auth.hasRole('health_district');
  }

  ngOnInit(): void {
    this.id = Number(this.route.snapshot.paramMap.get('id'));
    if (!this.id) { this.error.set(this.i18n.t('Invalid hospital ID.')); this.loading.set(false); return; }

    // Honour an optional ?tab= query param so callers can deep-link to a specific tab.
    const tabParam = this.route.snapshot.queryParamMap.get('tab') as Tab | null;
    if (tabParam && ['overview', 'doctors', 'facilities', 'access'].includes(tabParam)) {
      // 'access' is only allowed if the user can manage it; otherwise fall back to 'overview'.
      if (tabParam === 'access' && !this.canManageAccess()) {
        this.tab.set('overview');
      } else {
        this.tab.set(tabParam);
      }
    }

    this.service.get(this.id).subscribe({
      next: (d) => { this.detail.set(d); this.populate(d); this.loading.set(false); },
      error: () => { this.error.set(this.i18n.t('Could not load hospital details.')); this.loading.set(false); },
    });
    if (this.canManageAccess()) this.loadManagers();
  }

  private populate(d: HospitalDetail): void {
    this.phone = d.phone ?? ''; this.website = d.website ?? ''; this.address = d.address ?? ''; this.talukName = d.talukName ?? '';
    this.bedsTotal = d.bedsTotal ?? 0;
    this.bedsAvailableStr = d.bedsAvailable != null ? d.bedsAvailable : '';
    this.is24h = d.is24h; this.isEmergency = d.isEmergency;
    this.opdHours = d.opdHours ?? ''; this.visitingHours = d.visitingHours ?? '';
    this.specialtiesStr = (d.specialties ?? []).join(', ');
    this.accreditationStr = (d.accreditation ?? []).join(', ');
    this.treatmentsStr = (d.treatments ?? []).join(', ');
    this.bedWards = (d.bedWards ?? []).map((w) => ({ ...w }));
    this.facilities = (d.facilities ?? []).map((g) => ({ category: g.category, itemsStr: g.items.join(', ') }));
    this.doctors = (d.staff ?? []).map((s) => ({
      name: s.name, designation: s.designation, department: s.department,
      specialty: s.specialty ?? '', consultingHours: s.consultingHours ?? '',
      onDuty: !!s.onDuty, presentToday: !!s.presentToday,
    }));
  }

  private split(s: string): string[] { return s.split(',').map((x) => x.trim()).filter(Boolean); }
  gaugePct(w: WardRow): number { return w.total > 0 ? Math.round((Number(w.available) / Number(w.total)) * 100) : 0; }

  save(): void {
    if (this.saving()) return;
    this.saving.set(true); this.saveError.set('');
    const availRaw = this.bedsAvailableStr == null ? '' : String(this.bedsAvailableStr).trim();
    this.service.update(this.id, {
      phone: this.phone, website: this.website, address: this.address, talukName: this.talukName,
      bedsTotal: Number(this.bedsTotal) || 0,
      bedsAvailable: availRaw === '' ? null : Number(availRaw),
      is24h: this.is24h, isEmergency: this.isEmergency,
      opdHours: this.opdHours, visitingHours: this.visitingHours,
      specialties: this.split(this.specialtiesStr),
      accreditation: this.split(this.accreditationStr),
      treatments: this.split(this.treatmentsStr),
      bedWards: this.bedWards.map((w) => ({ ward: w.ward, total: Number(w.total) || 0, available: Number(w.available) || 0 })),
      facilities: this.facilities.map((g): HospitalFacilityGroup => ({ category: g.category, items: this.split(g.itemsStr) })),
      staff: this.doctors.map((d): HospitalStaff => ({ ...d })),
    }).subscribe({
      next: (updated) => { this.detail.set(updated); this.populate(updated); this.savedAt.set(new Date()); this.saving.set(false); this.toast.success(this.i18n.t('Changes saved successfully.')); },
      error: (err) => {
        const s = err?.status;
        this.saveError.set(s === 403 ? this.i18n.t('You are not allowed to edit this hospital.') : (s === 400 && err?.error?.error) ? err.error.error : this.i18n.t('Could not save changes.'));
        this.saving.set(false);
      },
    });
  }

  addWard(): void { this.bedWards = [...this.bedWards, { ward: '', total: 0, available: 0 }]; }
  removeWard(i: number): void { this.bedWards = this.bedWards.filter((_, idx) => idx !== i); }
  addDoctor(): void { this.doctors = [...this.doctors, { name: '', designation: '', department: '', specialty: '', consultingHours: '', onDuty: true, presentToday: false }]; }
  removeDoctor(i: number): void { this.doctors = this.doctors.filter((_, idx) => idx !== i); }
  addFacilityGroup(): void { this.facilities = [...this.facilities, { category: '', itemsStr: '' }]; }
  removeFacilityGroup(i: number): void { this.facilities = this.facilities.filter((_, idx) => idx !== i); }

  loadManagers(): void {
    this.service.listManagers(this.id).subscribe({
      next: (list) => this.managers.set(list),
      error: () => this.managersError.set(this.i18n.t('Could not load managers.')),
    });
  }
  assignManager(): void {
    if (this.assignSaving() || !this.assignEmail.trim()) return;
    this.assignSaving.set(true); this.assignError.set('');
    const body: { email: string; displayLabel?: string; displayName?: string; password?: string } = { email: this.assignEmail.trim() };
    if (this.assignLabel.trim()) body.displayLabel = this.assignLabel.trim();
    if (this.assignName.trim()) body.displayName = this.assignName.trim();
    if (this.assignPassword.trim()) body.password = this.assignPassword.trim();
    this.service.assignManager(this.id, body).subscribe({
      next: () => { this.assignEmail = ''; this.assignLabel = ''; this.assignName = ''; this.assignPassword = ''; this.assignSaving.set(false); this.toast.success(this.i18n.t('Manager added')); this.loadManagers(); },
      error: (err) => {
        const s = err?.status;
        this.assignError.set(
          s === 409 ? this.i18n.t('Already a manager (or email already registered).')
          : s === 404 ? (err?.error?.error || this.i18n.t('No user with that email — add a name + password to create their login.'))
          : s === 403 ? this.i18n.t('You cannot manage managers for this hospital.')
          : (err?.error?.error || this.i18n.t('Could not add manager.')));
        this.assignSaving.set(false);
      },
    });
  }
  async revokeManager(m: HospitalManager): Promise<void> {
    const ok = await this.confirm.ask({
      title: this.i18n.t('Revoke this assignment?'),
      message: `${m.userName || m.userEmail}${m.displayLabel ? ' — ' + m.displayLabel : ''}`,
      confirmLabel: this.i18n.t('Revoke'),
      destructive: true,
    });
    if (!ok) return;
    this.service.revokeManager(m.id).subscribe({
      next: () => { this.toast.success(this.i18n.t('Assignment revoked')); this.loadManagers(); },
      error: () => this.managersError.set(this.i18n.t('Could not revoke.')),
    });
  }
}
