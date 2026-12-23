import { isPlatformBrowser } from '@angular/common';
import { ChangeDetectionStrategy, Component, PLATFORM_ID, computed, inject, signal } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { LucideHouse, LucideLocateFixed } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { catchError, map, of } from 'rxjs';
import { AreaService } from '../../core/areas/area.service';
import { BrowserPushService } from '../../core/push/browser-push.service';
import type { FollowedDistrict } from '../../core/areas/area.models';
import { DistrictsService } from '../../core/districts/districts.service';
import { MetaService } from '../../core/meta/meta.service';
import { WardService } from '../../core/wards/ward.service';
import { AreaTodayComponent } from '../../shared/area/area-today.component';
import { FollowDistrictComponent } from '../../shared/area/follow-district.component';
import { injectAreaI18n } from '../../shared/area/area.i18n';
import { FilterChipsComponent } from '../../ui/filter-chips.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PageComponent } from '../../ui/page.component';
import { SelectDirective } from '../../ui/select.directive';
import { SwitchComponent } from '../../ui/switch.component';
import { ToastService } from '../../ui/toast.service';

/** `/my-area` — the news of the districts the reader follows, and the alerts on this phone. */
@Component({
  selector: 'app-my-area',
  imports: [
    RouterLink, AreaTodayComponent, FollowDistrictComponent, FilterChipsComponent, NoticeComponent, PageHeaderComponent, PageComponent,
    SelectDirective, SwitchComponent, HlmButton, HlmCard, LucideHouse, LucideLocateFixed,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-page>
      <ui-page-header class="ma-head" [title]="i18n.t('My Area')" [subtitle]="i18n.lang() === 'ta' ? '' : 'என் பகுதி'"
        [description]="i18n.t('Dam levels, holidays, new officers, petitions and reports of your district, in one place.')" />

      <section hlmCard class="pick" aria-labelledby="ma-pick">
        <h2 id="ma-pick">{{ i18n.t(areas.following().length ? 'Your districts' : 'Choose your district') }}</h2>
        @if (areas.following().length) {
          <ui-filter-chips controlled wrap [options]="chips()" [value]="slug()" [ariaLabel]="i18n.t('Your districts')" (picked)="open($event)" />
        }
        <div class="controls">
          <label class="sr-only" for="ma-district">{{ i18n.t('District') }}</label>
          <select hlmSelect id="ma-district" (change)="open($any($event.target).value)">
            <option value="">{{ i18n.t(areas.following().length ? 'See another district' : 'Select a district') }}</option>
            @for (d of districts(); track d.slug) { <option [value]="d.slug" [selected]="d.slug === slug()">{{ label(d) }}</option> }
          </select>
          <button hlmBtn variant="outline" type="button" [disabled]="finding()" (click)="locate()">
            <svg lucideLocateFixed class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t(finding() ? 'Finding you…' : 'Use my location') }}
          </button>
          @if (current(); as d) { <app-follow-district size="default" [district]="d" [variant]="areas.following().length ? 'outline' : 'default'" /> }
        </div>
        @if (areas.following().length) {
          <div class="alerts">
            @switch (areas.alerts()) {
              @case ('on') {
                <ui-switch [checked]="true" [disabled]="busy()" [ariaLabel]="i18n.t('Alerts on this phone')" (checkedChange)="setAlerts(false)" />
                <p><strong>{{ i18n.t('Alerts are on.') }}</strong> {{ i18n.t('At most one a day, at about 6 in the evening, when something is new.') }}</p>
              }
              @case ('off') {
                <ui-switch [checked]="false" [disabled]="busy() || areas.turningOn()" [ariaLabel]="i18n.t('Alerts on this phone')" (checkedChange)="setAlerts(true)" />
                @if (areas.turningOn()) { <p role="status"><strong>{{ i18n.t('Turning alerts on…') }}</strong> {{ i18n.t('This can take a few seconds.') }}</p> }
                @else { <p><strong>{{ i18n.t('Alerts are off.') }}</strong> {{ i18n.t('Turn them on to hear about holidays, filling dams, new officers and petitions. At most one a day.') }}</p> }
              }
              @case ('blocked') { <p>{{ i18n.t(iphone ? 'Alerts are blocked. If NammaTN is listed in your iPhone Settings under Notifications, allow it there. If not, remove NammaTN from the Home Screen, add it again from Safari, and tap Allow when asked.' : 'Alerts are blocked for this site. Allow notifications for nammatn.in in your browser settings to turn them on.') }}</p> }
              @case ('install') { <p>{{ i18n.t('To get alerts on an iPhone, tap Share, then Add to Home Screen with Open as Web App on, and open NammaTN from its new icon.') }}</p> }
              @default { <p>{{ i18n.t('This browser cannot show alerts. Your districts are still saved here.') }}</p> }
            }
          </div>
        }
      </section>

      @if (slug(); as s) {
        <app-area-today [slug]="s" />
        <nav class="links" [attr.aria-label]="i18n.t('More about this district')">
          <a hlmBtn variant="outline" size="sm" [routerLink]="['/districts', s]">{{ i18n.t('Full district page') }}</a>
          <a hlmBtn variant="outline" size="sm" routerLink="/my-ward" [queryParams]="current() ? { in: current()!.name } : null">{{ i18n.t('Who runs my ward now?') }}</a>
          <a hlmBtn variant="outline" size="sm" routerLink="/report" [queryParams]="current() ? { districtId: current()!.id } : null">{{ i18n.t('Report an issue') }}</a>
        </nav>
      }
      @if (wards.saved(); as w) {
        <ui-notice tone="brand" [title]="i18n.pick(w.name, w.nameLocal) + (w.ward ? ' · ' + i18n.t('Ward') + ' ' + w.ward : w.villageName ? ' · ' + w.villageName : '')">
          {{ i18n.t('Your saved ward or village.') }}
          <a actions hlmBtn size="sm" variant="outline" [routerLink]="['/my-ward', w.slug]" [queryParams]="w.ward ? { ward: w.ward } : w.village ? { village: w.village } : null"><svg lucideHouse class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('See who is in charge') }}</a>
        </ui-notice>
      }
      <p class="fine">{{ i18n.t('No account is needed. We keep the districts you follow under a random number made by this browser, and forget them when you unfollow.') }} <a routerLink="/privacy">{{ i18n.t('Privacy') }}</a></p>
    </ui-page>
  `,
  styles: [`
    :host { display: block; }
    ui-page-header.ma-head { padding: 0 0 0.85rem; }
    /* Unlayered: beats the helm card recipe. */
    .pick { display: flex; flex-direction: column; gap: var(--ds-space-sm); padding: var(--ds-space-md) var(--ds-space-lg); border-radius: var(--ds-radius-lg); box-shadow: var(--ds-shadow-xs); overflow: visible; }
    @media (max-width: 560px) { .pick { padding: var(--ds-space-md); } }
    .pick h2 { margin: 0; font-size: var(--ds-text-card-title); font-weight: var(--ds-text-card-title-weight); line-height: var(--ds-text-card-title-leading); }
    .controls { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-xs); }
    .controls select { width: auto; flex: 0 1 18rem; min-width: 12rem; }
    .alerts { display: flex; align-items: flex-start; gap: var(--ds-space-sm); padding-top: var(--ds-space-sm); border-top: 1px solid var(--border-soft); }
    .alerts p { margin: 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .alerts strong { color: var(--text-primary); }
    .links { display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); }
    .fine { margin: 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-muted); }
    .fine a { color: var(--text-brand); }
  `],
})
export class MyAreaComponent {
  readonly areas = inject(AreaService);
  readonly iphone = inject(BrowserPushService).iphone;
  readonly wards = inject(WardService);
  private readonly router = inject(Router);
  private readonly route = inject(ActivatedRoute);
  private readonly toast = inject(ToastService);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  readonly i18n = injectAreaI18n();

  readonly finding = signal(false);
  readonly busy = signal(false);
  private readonly picked = toSignal(this.route.queryParamMap.pipe(map((q) => q.get('district') ?? '')), { initialValue: '' });
  private readonly all = toSignal(inject(DistrictsService).list().pipe(catchError(() => of([]))), { initialValue: [] });
  readonly districts = computed(() =>
    this.all().map((d) => ({ id: d.id, slug: d.slug, name: d.name }))
      .sort((a, b) => this.label(a).localeCompare(this.label(b), this.i18n.lang())),
  );
  /** The district in the address, else the first one followed. */
  readonly slug = computed(() => this.picked() || this.areas.following()[0]?.slug || '');
  readonly current = computed(() => this.districts().find((d) => d.slug === this.slug()) ?? null);
  readonly chips = computed(() => this.areas.following().map((d) => ({ value: d.slug, label: this.label(d) })));

  constructor() {
    inject(MetaService).set({
      title: this.i18n.t('My Area: dam levels, holidays and news of your district'),
      description: this.i18n.t('Follow your district in Tamil Nadu: dam levels, government holidays, new officers, petitions and citizen reports, with an alert when something is new.'),
      url: '/my-area',
    });
    void this.areas.refreshAlerts();
  }

  label(d: FollowedDistrict): string {
    return this.i18n.t(d.name);
  }

  open(slug: string): void {
    if (slug) void this.router.navigate([], { relativeTo: this.route, queryParams: { district: slug }, scroll: 'manual' });
  }

  async setAlerts(on: boolean): Promise<void> {
    this.busy.set(true);
    try {
      if (!on) await this.areas.alertsOff();
      else if (!(await this.areas.alertsOn()) && this.areas.alerts() === 'off') this.toast.info(this.i18n.t('Alerts stay off. Your phone did not allow them.'));
    } catch {
      this.toast.error(this.i18n.t(on ? 'Alerts could not be turned on. Please try again.' : 'Something went wrong. Please try again.'));
    } finally {
      this.busy.set(false);
    }
  }

  locate(): void {
    const fail = (text: string) => { this.finding.set(false); this.toast.error(this.i18n.t(text)); };
    if (!this.isBrowser || !navigator.geolocation) {
      fail('Location is not available on this device.');
      return;
    }
    this.finding.set(true);
    navigator.geolocation.getCurrentPosition(
      (p) => this.wards.locate(p.coords.latitude, p.coords.longitude).subscribe({
        next: (hit) => {
          const d = hit && this.districts().find((x) => x.name === hit.district);
          if (!d) { fail('We could not tell your district from this spot. Pick it from the list.'); return; }
          this.finding.set(false);
          this.open(d.slug);
        },
        error: () => fail('Something went wrong. Please try again.'),
      }),
      () => fail('Could not get your location. Pick your district from the list.'),
      { timeout: 10000, maximumAge: 60000 },
    );
  }
}
