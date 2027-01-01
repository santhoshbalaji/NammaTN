import { ChangeDetectionStrategy, Component, DestroyRef, OnInit, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { ActivatedRoute, RouterLink } from '@angular/router';
import {
  LucideCalendarDays, LucideCheck, LucideClock, LucideListChecks, LucideListPlus, LucideMapPin, LucideMessageCircle, LucideMoon, LucideNavigation, LucideRoute, LucideTrainFront,
} from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmProgress, HlmProgressIndicator } from '@spartan-ng/helm/progress';
import type { Trip } from '../../core/heritage/heritage.models';
import { HeritageService } from '../../core/heritage/heritage.service';
import { TripPlanService } from '../../core/heritage/trip-plan.service';
import { MetaService } from '../../core/meta/meta.service';
import { tripMeta } from '../../core/meta/page-meta';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { BreadcrumbComponent, type Crumb } from '../../ui/detail/breadcrumb.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { ToastService } from '../../ui/toast.service';
import { GovToursComponent } from './gov-tours.component';
import { RouteMapComponent } from './route-map.component';
import { pathKm } from './trip-finder';
import { TRIP_PHOTOS } from './trip-photos';
import { directionsUrl, fullMoonTimes, nextMoon, routeUrl, shownKm, whatsappUrl } from './visit-format';
import { injectVisitI18n } from './visit.i18n';

/** `/visit/:slug` — one pilgrim circuit or day trip: the stops in order beside the route map, to tick off on the way. */
@Component({
  selector: 'app-trip',
  imports: [
    RouterLink, AsyncComponent, BreadcrumbComponent, DetailPageComponent, ListCardComponent, NoticeComponent, PageHeaderComponent, PanelComponent, GovToursComponent, RouteMapComponent,
    HlmButton, HlmProgress, HlmProgressIndicator,
    LucideCalendarDays, LucideCheck, LucideClock, LucideListChecks, LucideListPlus, LucideMapPin, LucideMessageCircle, LucideMoon, LucideNavigation, LucideRoute, LucideTrainFront,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-detail-page [fallbackTitle]="state() === 'ready' ? '' : i18n.t('Trip')">
      <ui-breadcrumb [items]="crumbs()" />
      <ui-async class="dt-content" [state]="state()" skeleton="cards" [skeletonRows]="4" [emptyText]="i18n.t('This trip could not be found.')" (retry)="load(slug)">
        <a emptyActions hlmBtn variant="outline" size="sm" routerLink="/visit">{{ i18n.t('See all trips') }}</a>
        @if (trip(); as t) {
          <ui-page-header class="dt-head" [title]="text(t.title)" [subtitle]="i18n.lang() === 'ta' ? '' : t.title.ta" [description]="text(t.summary)">
            <p meta class="dt-meta">
              <span><svg lucideCalendarDays aria-hidden="true"></svg>{{ t.days === 1 ? i18n.t('1 day') : i18n.tf('{n} days', { n: t.days }) }}</span>
              @if (t.stops.length > 1) {
                <span><svg lucideMapPin aria-hidden="true"></svg>{{ i18n.tf('{n} stops', { n: t.stops.length }) }}</span>
                <span><svg lucideRoute aria-hidden="true"></svg>{{ i18n.tf('About {km} km in all.', { km: total() }) }}</span>
              }
            </p>
            <a actions hlmBtn variant="outline" size="sm" class="dt-link" [href]="maps()" target="_blank" rel="noopener noreferrer">
              <svg lucideNavigation class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Open in Google Maps') }}
            </a>
            <a actions hlmBtn variant="outline" size="sm" class="dt-link" [href]="share()" target="_blank" rel="noopener noreferrer">
              <svg lucideMessageCircle class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Send on WhatsApp') }}
            </a>
            @if (planned()) {
              <a actions hlmBtn size="sm" class="dt-primary" routerLink="/visit/plan"><svg lucideListChecks class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('See my plan') }}</a>
            } @else {
              <button actions hlmBtn size="sm" class="dt-primary" type="button" (click)="addAll()"><svg lucideListPlus class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Add to my plan') }}</button>
            }
          </ui-page-header>

          @if (moonLine(); as line) {
            <ui-notice class="moon" tone="brand" boxed [icon]="moonIcon">{{ line }}</ui-notice>
          }

          @if (photo(); as p) {
            <figure class="hero">
              <img [src]="'/visit-photos/' + t.slug + '.jpg'" [alt]="text(p.alt)" width="1200" height="630" fetchpriority="high" decoding="async" />
              <figcaption>
                {{ text(p.alt) }}. {{ i18n.t('Photo, cropped:') }} <a [href]="p.source" target="_blank" rel="noopener noreferrer">{{ p.author }}</a>,
                @if (p.licenseUrl) { <a [href]="p.licenseUrl" target="_blank" rel="noopener noreferrer">{{ p.license }}</a> } @else { {{ p.license }} }
              </figcaption>
            </figure>
          }

          <div class="dt-body route-body">
            <div class="dt-main">
              @if (t.fullMoons?.length) {
                <ui-panel [title]="i18n.t('Coming full moons')" [description]="i18n.t('Full moon times, in Indian time')" [level]="2">
                  <ul class="lines">
                    @for (m of t.fullMoons; track m.start) { <li><svg lucideMoon aria-hidden="true"></svg>{{ moon(m) }}</li> }
                  </ul>
                </ui-panel>
              }
              <ui-panel [title]="i18n.t(t.stops.length > 1 ? 'Stops in order' : 'Where to start')" [level]="2">
                @if (places().length > 1) {
                  <div class="progress">
                    <p aria-live="polite">{{ seen() ? i18n.tf('{n} of {total} visited', { n: seen(), total: places().length }) : i18n.t('Tick each place as you visit it. It is saved on this device.') }}</p>
                    <hlm-progress [value]="(seen() / places().length) * 100" [attr.aria-label]="i18n.t('Places visited')"><hlm-progress-indicator /></hlm-progress>
                  </div>
                }
                <ol class="dt-list" [class.stops]="t.stops.length > 1">
                  @for (s of t.stops; track $index) {
                    <li [id]="s.slug ? 'stop-' + s.slug : null" (mouseenter)="active.set(s.slug ?? null)" (mouseleave)="active.set(null)">
                      @if (t.stops.length > 1) { <span class="num" [class.done]="!!s.slug && plan.been().has(s.slug)" aria-hidden="true">{{ $index + 1 }}</span> }
                      <ui-list-card dense fullDescription asideCompact [highlight]="!!s.slug && picked() === s.slug" [title]="text(s.name)" [description]="text(s.note)"
                        [link]="s.slug ? ['/heritage', s.slug] : null" [level]="3">
                        <ng-container meta>
                          @if (s.district) { <span><svg lucideMapPin aria-hidden="true"></svg>{{ s.district }}</span> }
                          @if (s.slug) {
                            <span><svg lucideClock aria-hidden="true"></svg>{{ text(s.hours) || i18n.t('Opening hours not confirmed') }}</span>
                          }
                          @if (s.station; as st) { <span><svg lucideTrainFront aria-hidden="true"></svg>{{ text(st) }}</span> }
                          @if (s.kmFromPrevious; as km) { <span><svg lucideRoute aria-hidden="true"></svg>{{ i18n.tf('{km} km from the last stop', { km: shownKm(km) }) }}</span> }
                        </ng-container>
                        @if (s.slug; as id) {
                          <button hlmBtn [variant]="plan.been().has(id) ? 'secondary' : 'outline'" size="xs" type="button" class="been" [attr.aria-pressed]="plan.been().has(id)"
                            [attr.aria-label]="i18n.t('Visited') + ': ' + text(s.name)" (click)="plan.toggleBeen(id)">
                            @if (plan.been().has(id)) { <svg lucideCheck class="h-3.5 w-3.5" aria-hidden="true"></svg>{{ i18n.t('Visited') }} } @else { {{ i18n.t('Mark as visited') }} }
                          </button>
                        }
                        @if (s.latitude && s.longitude) {
                          <a aside hlmBtn variant="outline" size="icon" [href]="directions(s.latitude, s.longitude)" target="_blank" rel="noopener noreferrer"
                            [attr.aria-label]="i18n.t('Get directions') + ': ' + text(s.name)" [title]="i18n.t('Get directions')">
                            <svg lucideNavigation class="h-4 w-4" aria-hidden="true"></svg>
                          </a>
                        }
                      </ui-list-card>
                    </li>
                  }
                </ol>
                @if (t.stops.length > 1) { <p class="note">{{ i18n.t('Distances are straight lines on the map. The road is longer.') }}</p> }
              </ui-panel>
              <app-gov-tours [heading]="i18n.t('Government tours on this route')" [tours]="t.tours" />
              <ui-panel [title]="i18n.t('Before you go')" [level]="2">
                <ul class="lines tips">
                  @for (tip of t.tips; track $index) { <li>{{ text(tip) }}</li> }
                  <li>{{ i18n.t('Timings can change — please verify before you travel.') }}</li>
                </ul>
              </ui-panel>
            </div>
            @if (stops().length) {
              <aside class="dt-rail" [class.late]="moonLine()">
                <div class="route-map">
                  @defer (on viewport) {
                    <app-route-map [stops]="stops()" [activeId]="active() ?? picked()" [ariaLabel]="i18n.t('Map of the stops')" (picked)="pick($event)" />
                  } @placeholder { <div class="map-wait" aria-hidden="true"></div> }
                </div>
              </aside>
            }
          </div>

          <nav class="dt-related" [attr.aria-label]="i18n.t('Related')">
            <a hlmBtn variant="link" size="sm" routerLink="/visit">{{ i18n.t('See all trips') }}</a>
            <a hlmBtn variant="link" size="sm" routerLink="/visit/tours">{{ i18n.t('All government tours') }}</a>
          </nav>
        }
      </ui-async>
    </ui-detail-page>
  `,
  styles: [`
    :host { display: block; }
    .hero { margin: 0; }
    .hero img { width: 100%; height: clamp(11rem, 26vw, 22rem); object-fit: cover; border-radius: var(--ds-radius-lg); background: var(--surface-muted); }
    .hero figcaption { margin-top: var(--ds-space-2xs); font-size: var(--ds-text-tagline); color: var(--text-muted); overflow-wrap: anywhere; }
    .hero a { color: inherit; }
    .moon { --nt-size: var(--ds-text-card-title); --nt-pad: var(--ds-space-sm) var(--ds-space-md); font-weight: 600; }
    .progress { display: grid; gap: var(--ds-space-2xs); }
    .progress p { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    /* The stops as a line of numbered points beside their cards. */
    .stops > li { position: relative; padding-left: 2.4rem; }
    .stops > li::before { content: ''; position: absolute; left: 0.8rem; top: 0; bottom: calc(-1 * var(--ds-space-xs)); border-left: 2px dashed var(--border-brand); }
    .stops > li:first-child::before { top: 1.4rem; }
    .stops > li:last-child::before { bottom: auto; height: 1.4rem; }
    .stops > li:only-child::before { display: none; }
    .num { position: absolute; left: 0; top: 0.7rem; width: 1.7rem; height: 1.7rem; display: grid; place-content: center; border-radius: var(--ds-radius-pill); background: var(--brand-fill); color: var(--text-inverse); font-size: var(--ds-text-meta); font-weight: 700; }
    .num.done { background: var(--status-resolved-fg); }
    .dt-list > li { scroll-margin-top: 5rem; }
    /* Above the card's stretched link. */
    .been { position: relative; z-index: 2; align-self: flex-start; margin-top: var(--ds-space-xs); }
    .note { margin: 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .lines { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--ds-space-xs); font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .lines li:has(> svg) { display: flex; gap: var(--ds-space-xs); }
    .lines svg { width: 1rem; height: 1rem; flex-shrink: 0; color: var(--text-muted); }
    .tips { list-style: disc; padding-left: 1.1rem; }
    .route-map { height: 20rem; isolation: isolate; }
    .map-wait { height: 100%; border-radius: var(--ds-radius-lg); background: var(--surface-muted); }
    /* Phones: the map comes before the stops, but after the full moon dates. */
    @media (max-width: 1023.98px) { .dt-rail:not(.late) { order: -1; } }
    @media (min-width: 1024px) {
      .route-body { grid-auto-columns: minmax(20rem, 28rem); }
      .dt-rail { position: sticky; top: var(--ds-space-md); }
      .route-map { height: min(36rem, calc(100vh - 4rem)); }
    }
  `],
})
export class TripComponent implements OnInit {
  private readonly service = inject(HeritageService);
  private readonly meta = inject(MetaService);
  private readonly route = inject(ActivatedRoute);
  private readonly destroyRef = inject(DestroyRef);
  private readonly toast = inject(ToastService);
  readonly plan = inject(TripPlanService);
  readonly i18n = injectVisitI18n();
  readonly directions = directionsUrl;
  readonly shownKm = shownKm;
  readonly moonIcon = LucideMoon;

  slug = '';
  readonly state = signal<AsyncState>('loading');
  readonly trip = signal<Trip | null>(null);

  /** The stop under the pointer, and the one picked on the map. */
  readonly active = signal<string | null>(null);
  readonly picked = signal<string | null>(null);

  /** The girivalam page opens with its next date. */
  readonly moonLine = computed(() => {
    const m = this.trip()?.fullMoons?.[0];
    return m ? nextMoon(m, this.i18n) : '';
  });

  readonly photo = computed(() => TRIP_PHOTOS[this.trip()?.slug ?? '']);
  /** Slugs of the stops that have a page of their own. */
  readonly places = computed(() => (this.trip()?.stops ?? []).flatMap((s) => s.slug ?? []));
  readonly seen = computed(() => this.places().filter((s) => this.plan.been().has(s)).length);
  readonly planned = computed(() => !!this.places().length && this.places().every((s) => this.plan.plan().includes(s)));
  readonly stops = computed(() =>
    (this.trip()?.stops ?? []).flatMap((s, i) => (s.slug && s.latitude && s.longitude ? { id: s.slug, n: i + 1, lat: s.latitude, lng: s.longitude, title: this.text(s.name) } : [])),
  );
  readonly total = computed(() => Math.round(pathKm(this.stops())));
  readonly maps = computed(() => routeUrl(this.stops()));

  readonly crumbs = computed<Crumb[]>(() => {
    const t = this.trip();
    return [{ label: this.i18n.t('Visit Tamil Nadu'), link: '/visit' }, ...(t ? [{ label: this.text(t.title) }] : [])];
  });
  readonly share = computed(() => {
    const t = this.trip();
    return t ? whatsappUrl([this.text(t.title), this.moonLine() || this.text(t.summary)], `/visit/${t.slug}`, this.i18n.lang()) : '';
  });

  ngOnInit(): void {
    this.route.paramMap.pipe(takeUntilDestroyed(this.destroyRef)).subscribe((p) => this.load(p.get('slug') ?? ''));
  }

  load(slug: string): void {
    this.slug = slug;
    this.trip.set(null);
    this.picked.set(null);
    this.state.set('loading');
    this.service.trip(slug).subscribe({
      next: (t) => {
        if (slug !== this.slug) return;
        this.trip.set(t);
        this.state.set('ready');
        this.meta.set(tripMeta(t, this.i18n, this.moonLine()));
      },
      error: (e: { status?: number }) => {
        if (slug !== this.slug) return;
        this.state.set(e?.status === 404 ? 'empty' : 'error');
        if (e?.status === 404) this.meta.noindex();
      },
    });
  }

  pick(slug: string): void {
    this.picked.set(slug);
    document.getElementById(`stop-${slug}`)?.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
  }

  addAll(): void {
    const wanted = this.places().filter((s) => !this.plan.plan().includes(s));
    const added = this.plan.add(...wanted);
    if (added === wanted.length) this.toast.success(this.i18n.t('Added to your plan'));
    else this.toast.info(this.i18n.tf('{n} added. A plan holds 10 places.', { n: added }));
  }

  text(t: { en: string; ta: string }): string { return this.i18n.pick(t.en, t.ta); }
  moon(m: { start: string; end: string }): string { return fullMoonTimes(m, this.i18n.lang()); }
}
