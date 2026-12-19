import { injectStaffI18n } from '../../ui/staff/staff.i18n';
import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { LucideMapPin } from '@lucide/angular';
import { HlmAvatar, HlmAvatarFallback, HlmAvatarImage } from '@spartan-ng/helm/avatar';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmLabel } from '@spartan-ng/helm/label';
import { HlmSpinner } from '@spartan-ng/helm/spinner';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { InputDirective } from '../../ui/input.directive';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { TabNavComponent, type UiTab } from '../../ui/dashboard/tab-nav.component';
import { PanelComponent } from '../../ui/panel.component';
import { SelectDirective } from '../../ui/select.directive';
import { ToastService } from '../../ui/toast.service';
import { ContributionsComponent } from '../contributions/contributions.component';
import { AuthService } from '../../core/auth/auth.service';
import { JurisdictionService } from '../../core/jurisdiction/jurisdiction.service';
import { District, Taluk, Village } from '../../core/jurisdiction/jurisdiction.models';
import { ProfileService } from '../../core/profile/profile.service';
import { AssemblyConstituency, UserProfile } from '../../core/profile/profile.models';
import { ReputationService } from '../../core/reputation/reputation.service';
import { Reputation } from '../../core/reputation/reputation.models';
import { ReputationBadgeComponent } from '../../shared/badges/reputation-badge.component';
import { PrivacyControlsComponent } from '../../shared/privacy/privacy-controls.component';
import { BlockedAccountsComponent } from '../../shared/moderation/blocked-accounts.component';

@Component({
  selector: 'app-profile',
  imports: [
    FormsModule, RouterLink, ReputationBadgeComponent, PrivacyControlsComponent, BlockedAccountsComponent, ContributionsComponent,
    DashboardPageComponent, TabNavComponent, PanelComponent, PageHeaderComponent, NoticeComponent, AsyncComponent, InputDirective, SelectDirective,
    HlmButton, HlmBadge, HlmLabel, HlmSpinner, HlmAvatar, HlmAvatarImage, HlmAvatarFallback,
    LucideMapPin,
  ],
  template: `
    <ui-dashboard-page class="pf-page">
      <ui-page-header class="db-head" [title]="i18n.t('My Profile')"
        [description]="i18n.t('Your account details and location — used to surface nearby issues to verify.')" />

      <!-- Route tabs (ui-tab-nav): /profile ⇄ /contributions are real links,
           so Back / Forward and deep links switch the section. -->
      <ui-tab-nav class="db-tabs" [tabs]="tabs()" [ariaLabel]="i18n.t('Profile sections')" />

      @if (tab() === 'contributions') {
        <app-contributions embedded />
      } @else {
        <div class="pf-panel">
            <ui-async [state]="state()" skeleton="cards" [skeletonRows]="3"
              [errorText]="i18n.t('Could not load your profile.')" (retry)="loadProfile()">
              @if (profile(); as p) {
                <!-- Identity -->
                <ui-panel [level]="2" class="pf-card" [title]="i18n.t('Identity')">
                  <div class="avatar-row">
                    <hlm-avatar class="pf-avatar">
                      @if (p.avatarUrl) { <img hlmAvatarImage [src]="p.avatarUrl" [alt]="p.displayName" referrerpolicy="no-referrer" /> }
                      <span hlmAvatarFallback class="pf-avatar-fallback">{{ initials() }}</span>
                    </hlm-avatar>
                    <div class="avatar-meta">
                      <p class="user-name">{{ p.displayName }}</p>
                      <p class="user-email">{{ p.email }}</p>
                      <span hlmBadge variant="brand">{{ p.authProvider === 'google' ? i18n.t('Google account') : i18n.t('Email account') }}</span>
                    </div>
                  </div>
                </ui-panel>

                <!-- Reputation & badges -->
                @if (rep(); as r) {
                  <ui-panel [level]="2" class="pf-card" [title]="i18n.t('Reputation & Badges')">
                    <app-reputation-badge [reputation]="r" />
                    <a hlmBtn variant="link" size="sm" class="pf-more" routerLink="/contributions">{{ i18n.t('View my contributions →') }}</a>
                  </ui-panel>
                }

                <!-- Location -->
                <ui-panel [level]="2" class="pf-card" [title]="i18n.t('My Location')">
                  <p class="section-hint">
                    {{ i18n.t('Set your Assembly Constituency so NammaTN can surface nearby issues for you to verify.') }}
                  </p>

                  <div class="detect-row">
                    <button hlmBtn variant="outline" type="button" (click)="detectLocation()" [disabled]="detecting()">
                      @if (detecting()) {
                        <hlm-spinner class="h-4 w-4" aria-hidden="true" />
                        {{ i18n.t('Detecting…') }}
                      } @else {
                        <svg lucideMapPin class="h-4 w-4" aria-hidden="true"></svg>
                        {{ i18n.t('Detect my location') }}
                      }
                    </button>
                  </div>
                  @if (detectNote()) { <ui-notice tone="resolved" live>{{ detectNote() }}</ui-notice> }
                  @if (detectError()) { <ui-notice tone="critical" live>{{ detectError() }}</ui-notice> }
                  <p class="privacy-note">{{ i18n.t('Your GPS coordinates are used only to identify your district and constituency — they are') }} <strong>{{ i18n.t('not stored') }}</strong>.</p>

                  <div class="field-grid">
                    <div class="field">
                      <label hlmLabel for="district">{{ i18n.t('District') }}</label>
                      <select hlmSelect id="district" [(ngModel)]="districtId" (ngModelChange)="onDistrictChange()">
                        <option [ngValue]="null">{{ i18n.t('— Select district —') }}</option>
                        @for (d of districts(); track d.id) {
                          <option [ngValue]="d.id">{{ d.name }}</option>
                        }
                      </select>
                    </div>
                    <div class="field">
                      <label hlmLabel for="taluk">{{ i18n.t('Taluk') }}</label>
                      <select hlmSelect id="taluk" [(ngModel)]="talukId" (ngModelChange)="onTalukChange()" [disabled]="!districtId || !taluks().length">
                        <option [ngValue]="null">{{ i18n.t('— Select taluk —') }}</option>
                        @for (t of taluks(); track t.id) {
                          <option [ngValue]="t.id">{{ t.name }}</option>
                        }
                      </select>
                    </div>
                    <div class="field">
                      <label hlmLabel for="village">{{ i18n.t('Village') }} <span class="label-hint">{{ i18n.t('optional') }}</span></label>
                      <select hlmSelect id="village" [(ngModel)]="villageId" [disabled]="!talukId || !villages().length">
                        <option [ngValue]="null">{{ i18n.t('— Select village —') }}</option>
                        @for (v of villages(); track v.id) {
                          <option [ngValue]="v.id">{{ v.name }}</option>
                        }
                      </select>
                    </div>
                    <div class="field">
                      <label hlmLabel for="ac">{{ i18n.t('Assembly Constituency') }} <span class="label-hint">{{ i18n.t('optional') }}</span></label>
                      <select hlmSelect id="ac" [(ngModel)]="assemblyConstituencyId" [disabled]="!districtId || !constituencies().length">
                        <option [ngValue]="null">{{ i18n.t('— Select constituency —') }}</option>
                        @for (ac of constituencies(); track ac.id) {
                          <option [ngValue]="ac.id">{{ ac.number }}. {{ ac.name }}</option>
                        }
                      </select>
                    </div>
                  </div>
                </ui-panel>

                <!-- Contact -->
                <ui-panel [level]="2" class="pf-card" [title]="i18n.t('Contact')" [description]="i18n.t('optional')">
                  <p class="section-hint">{{ i18n.t('These details are visible only to you — they are never shared publicly.') }}</p>

                  <div class="field">
                    <label hlmLabel for="address">{{ i18n.t('Address') }}</label>
                    <textarea hlmInput id="address" [(ngModel)]="address" rows="3"
                      [placeholder]="i18n.t('Door no., street, area…')"></textarea>
                  </div>

                  <div class="field field--phone">
                    <label hlmLabel for="phone">{{ i18n.t('Phone number') }}</label>
                    <input hlmInput id="phone" type="tel" autocomplete="tel" [(ngModel)]="phone"
                      placeholder="+91 98765 43210" />
                  </div>
                </ui-panel>

                <!-- Save -->
                <div class="form-actions">
                  @if (saveError()) { <ui-notice class="save-error" tone="critical" boxed live>{{ saveError() }}</ui-notice> }
                  <a hlmBtn variant="ghost" routerLink="/">{{ i18n.t('Cancel') }}</a>
                  <button hlmBtn type="button" (click)="save()" [disabled]="saving()">
                    @if (saving()) { <hlm-spinner class="h-4 w-4" aria-hidden="true" /> }
                    {{ saving() ? i18n.t('Saving…') : i18n.t('Save profile') }}
                  </button>
                </div>

                <!-- DPDP data rights: download / delete (item D1) -->
                <div id="privacy" class="privacy-anchor">
                  <app-privacy-controls />
                </div>

                <!-- UGC moderation: manage blocked accounts (Apple 1.2 / Play UGC) -->
                <div id="blocked" class="privacy-anchor">
                  <app-blocked-accounts />
                </div>
              }
            </ui-async>
        </div>
      }
    </ui-dashboard-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .page-head { padding: 0 0 var(--ds-space-md); }
    .pf-page { max-width: 60rem; margin-inline: auto; }
    .pf-panel ui-async > * + * { margin-top: var(--ds-space-md); }
    .privacy-anchor { scroll-margin-top: var(--ds-space-lg); }

    .section-hint { margin: 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .pf-more { align-self: flex-start; padding-inline: 0; }

    .avatar-row { display: flex; align-items: center; gap: var(--ds-space-md); }
    .pf-avatar { width: 4rem; height: 4rem; flex-shrink: 0; }
    .pf-avatar-fallback { background: var(--brand-fill); color: var(--text-inverse); font-size: var(--ds-text-section-title); font-weight: 700; }
    .avatar-meta { min-width: 0; }
    .user-name { margin: 0 0 0.15rem; font-weight: 700; color: var(--text-primary); }
    .user-email { margin: 0 0 var(--ds-space-xs); font-size: var(--ds-text-label); color: var(--text-secondary); overflow-wrap: anywhere; }

    .detect-row { display: flex; align-items: center; gap: var(--ds-space-sm); flex-wrap: wrap; }
    .privacy-note { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }

    .field-grid { display: grid; gap: var(--ds-space-sm) var(--ds-space-md); grid-template-columns: repeat(2, minmax(0, 1fr)); }
    @media (max-width: 560px) { .field-grid { grid-template-columns: minmax(0, 1fr); } }
    .field { display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: 0; }
    .field--phone { max-width: 20rem; }
    .label-hint { margin-left: var(--ds-space-2xs); font-size: var(--ds-text-meta); font-weight: 400; color: var(--text-muted); }

    .form-actions { display: flex; align-items: center; justify-content: flex-end; flex-wrap: wrap; gap: var(--ds-space-xs); }
    .save-error { flex: 1 1 100%; }
  `]
})
export class ProfileComponent implements OnInit {
  private readonly profileSvc = inject(ProfileService);
  private readonly jurisdiction = inject(JurisdictionService);
  private readonly auth = inject(AuthService);
  private readonly reputationSvc = inject(ReputationService);
  private readonly route = inject(ActivatedRoute);
  readonly i18n = injectStaffI18n();
  private readonly toast = inject(ToastService);

  /** Active section. Defaults to 'profile', but the /contributions deep-link
   *  (route data) or a ?tab=contributions query param opens that section. */
  readonly tabs = computed<UiTab[]>(() => [
    { key: 'profile', label: this.i18n.t('Profile'), link: '/profile' },
    { key: 'contributions', label: this.i18n.t('Contributions'), link: '/contributions' },
  ]);

  readonly tab = signal<'profile' | 'contributions'>(
    this.route.snapshot.data['tab'] === 'contributions' ||
      this.route.snapshot.queryParamMap.get('tab') === 'contributions'
      ? 'contributions'
      : 'profile'
  );

  readonly rep = signal<Reputation | null>(null);
  readonly profile = signal<UserProfile | null>(null);
  readonly loading = signal(true);
  readonly saving = signal(false);
  readonly detecting = signal(false);
  readonly saveError = signal('');
  readonly detectError = signal('');
  readonly detectNote = signal('');

  readonly districts = signal<District[]>([]);
  readonly taluks = signal<Taluk[]>([]);
  readonly villages = signal<Village[]>([]);
  readonly constituencies = signal<AssemblyConstituency[]>([]);

  // Form fields
  phone = '';
  address = '';
  districtId: number | null = null;
  talukId: number | null = null;
  villageId: number | null = null;
  assemblyConstituencyId: number | null = null;

  readonly state = computed<AsyncState>(() => this.loading() ? 'loading' : this.profile() ? 'ready' : 'error');

  readonly initials = computed(() => {
    const p = this.profile();
    const source = (p?.displayName || p?.email || '?').trim();
    const parts = source.split(/[\s@.]+/).filter(Boolean);
    const letters = parts.length > 1 ? parts[0][0] + parts[1][0] : source.slice(0, 2);
    return letters.toUpperCase();
  });

  ngOnInit(): void {
    this.jurisdiction.districts().subscribe({ next: (d) => this.districts.set(d), error: () => {} });
    this.reputationSvc.loadMine().subscribe({ next: (r) => this.rep.set(r), error: () => {} });
    this.loadProfile();
  }

  loadProfile(): void {
    this.loading.set(true);
    this.profileSvc.get().subscribe({
      next: (p) => {
        this.profile.set(p);
        this.loading.set(false);
        this.phone = p.phone ?? '';
        this.address = p.address ?? '';
        this.districtId = p.districtId;
        this.talukId = p.talukId;
        this.villageId = p.villageId;
        this.assemblyConstituencyId = p.assemblyConstituencyId;
        if (p.districtId) {
          this.loadTaluks(p.districtId);
          this.loadConstituencies(p.districtId);
        }
        if (p.talukId) {
          this.loadVillages(p.talukId);
        }
      },
      error: () => this.loading.set(false)
    });
  }

  onDistrictChange(): void {
    this.talukId = null;
    this.villageId = null;
    this.assemblyConstituencyId = null;
    this.taluks.set([]);
    this.villages.set([]);
    this.constituencies.set([]);
    if (this.districtId) {
      this.loadTaluks(this.districtId);
      this.loadConstituencies(this.districtId);
    }
  }

  onTalukChange(): void {
    this.villageId = null;
    this.villages.set([]);
    if (this.talukId) {
      this.loadVillages(this.talukId);
    }
  }

  detectLocation(): void {
    if (!navigator.geolocation) {
      this.detectError.set(this.i18n.t('Geolocation is not available in this browser.'));
      return;
    }
    this.detecting.set(true);
    this.detectError.set('');
    this.detectNote.set('');
    navigator.geolocation.getCurrentPosition(
      (pos) => {
        const lat = pos.coords.latitude;
        const lon = pos.coords.longitude;
        this.profileSvc.resolveLocation(lat, lon).subscribe({
          next: (res) => {
            this.detecting.set(false);
            if (res.districtId) {
              this.districtId = res.districtId;
              this.talukId = res.talukId;
              this.villageId = res.villageId;
              this.assemblyConstituencyId = res.assemblyConstituencyId ?? null;
              this.taluks.set([]);
              this.villages.set([]);
              this.constituencies.set([]);
              this.loadTaluks(res.districtId);
              this.loadConstituencies(res.districtId);
              if (res.talukId) this.loadVillages(res.talukId);
              const parts = [res.districtName, res.talukName, res.villageName, res.assemblyConstituencyName].filter(Boolean);
              this.detectNote.set(this.i18n.t('Detected:') + ' ' + parts.join(' › '));
            } else {
              this.detectError.set(this.i18n.t('Could not match your location to a known jurisdiction. Please select manually.'));
            }
          },
          error: () => {
            this.detecting.set(false);
            this.detectError.set(this.i18n.t('Location detection failed. Please select your district manually.'));
          }
        });
      },
      (err) => {
        this.detecting.set(false);
        this.detectError.set(
          err.code === 1
            ? this.i18n.t('Location permission denied. Please allow location access and try again.')
            : this.i18n.t('Could not get your location. Please select your district manually.')
        );
      },
      { timeout: 10000 }
    );
  }

  save(): void {
    this.saving.set(true);
    this.saveError.set('');
    this.profileSvc.update({
      phone: this.phone,
      address: this.address,
      districtId: this.districtId,
      talukId: this.talukId,
      villageId: this.villageId,
      assemblyConstituencyId: this.assemblyConstituencyId
    }).subscribe({
      next: (p) => {
        this.saving.set(false);
        this.profile.set(p);
        this.toast.success(this.i18n.t('Saved'));
        // Refresh the auth user so report-issue pre-fill picks up the new values.
        this.auth.fetchMe().subscribe({ error: () => {} });
      },
      error: () => {
        this.saving.set(false);
        this.saveError.set(this.i18n.t('Could not save profile. Please try again.'));
      }
    });
  }

  private loadTaluks(districtId: number): void {
    this.jurisdiction.taluks(districtId).subscribe({
      next: (t) => {
        this.taluks.set(t);
        if (this.talukId && !t.find(x => x.id === this.talukId)) {
          this.talukId = null;
          this.villageId = null;
          this.villages.set([]);
        }
      },
      error: () => {}
    });
  }

  private loadVillages(talukId: number): void {
    this.jurisdiction.villages(talukId).subscribe({
      next: (v) => {
        this.villages.set(v);
        if (this.villageId && !v.find(x => x.id === this.villageId)) {
          this.villageId = null;
        }
      },
      error: () => {}
    });
  }

  private loadConstituencies(districtId: number): void {
    this.profileSvc.assemblyConstituencies(districtId).subscribe({
      next: (acs) => {
        this.constituencies.set(acs);
        if (this.assemblyConstituencyId && !acs.find(x => x.id === this.assemblyConstituencyId)) {
          this.assemblyConstituencyId = null;
        }
      },
      error: () => {}
    });
  }
}
