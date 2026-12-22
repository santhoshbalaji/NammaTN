import { ChangeDetectionStrategy, Component, ElementRef, OnInit, PLATFORM_ID, computed, effect, inject, linkedSignal, signal, viewChild } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';
import { RouterLink } from '@angular/router';
import { LucideListChecks, LucideLocateFixed, LucideMapPin } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import type { LocalText, VisitGuide } from '../../core/heritage/heritage.models';
import { HeritageService } from '../../core/heritage/heritage.service';
import { TripPlanService } from '../../core/heritage/trip-plan.service';
import { MetaService } from '../../core/meta/meta.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { TabNavComponent } from '../../ui/dashboard/tab-nav.component';
import { DirectoryPageComponent } from '../../ui/directory-page.component';
import { urlListState } from '../../ui/list-query';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { SelectDirective } from '../../ui/select.directive';
import { ToastService } from '../../ui/toast.service';
import { RouteMapComponent } from './route-map.component';
import { TripCardComponent } from './trip-card.component';
import { TripFiltersComponent } from './trip-filters.component';
import { CITIES, fits, isCloseTogether, nearestKm, type LatLng } from './trip-finder';
import { TRIP_PHOTOS } from './trip-photos';
import { calendarDates, dayTile, daysAway, fullMoonTimes } from './visit-format';
import { injectVisitI18n, visitTabs } from './visit.i18n';

/** Dates shown before "Show all dates". */
const FIRST_DAYS = 4;

interface DateCard {
  from: string;
  title: string;
  dates: string;
  link: string[] | null;
}

/** `/visit` — coming dates, and a trip finder with the routes on a map. */
@Component({
  selector: 'app-visit',
  imports: [
    RouterLink, AsyncComponent, DirectoryPageComponent, NoticeComponent, PageHeaderComponent, TabNavComponent, SelectDirective,
    TripCardComponent, TripFiltersComponent, RouteMapComponent, HlmButton, HlmCard, LucideListChecks, LucideLocateFixed, LucideMapPin,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-directory-page>
      <ui-page-header class="dp-head" [title]="i18n.t('Visit Tamil Nadu')"
        [subtitle]="i18n.lang() === 'ta' ? '' : 'தமிழ்நாட்டைக் காணுங்கள்'"
        [description]="i18n.t('Tell us what you like and how long you have. See the route, the timings and what visitors say, then go on your own or with a government tour.')">
        <a actions hlmBtn variant="outline" size="sm" routerLink="/visit/plan">
          <svg lucideListChecks class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('My plan') }}@if (plan.plan().length) { ({{ plan.plan().length }}) }
        </a>
        <a actions hlmBtn variant="outline" size="sm" routerLink="/heritage">
          <svg lucideMapPin class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('All places on the map') }}
        </a>
      </ui-page-header>
      <ui-tab-nav active="own" [tabs]="tabs()" [ariaLabel]="i18n.t('Ways to travel')" />

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="6" [errorText]="i18n.t('This guide could not be loaded. Please try again.')" (retry)="load()">
        @if (guide(); as g) {
          <section class="dp-section coming" aria-labelledby="visit-days">
            <h2 class="dp-section-title" id="visit-days">{{ i18n.t('Coming up') }}</h2>
            <ul class="dates" [class.all]="allDays()">
              @for (d of days(); track d.from + d.title) {
                @let tile = dayTile(d.from, i18n.lang());
                <li hlmCard class="date">
                  <span class="tile" aria-hidden="true"><strong>{{ tile.day }}</strong>{{ tile.month }}</span>
                  <div>
                    <h3>@if (d.link) { <a [routerLink]="d.link">{{ d.title }}</a> } @else { {{ d.title }} }</h3>
                    <p>{{ d.dates }} · <strong>{{ away(d.from) }}</strong></p>
                  </div>
                </li>
              }
            </ul>
            <p class="dp-section-note">
              {{ i18n.t('Holidays are from the government list for 2027. Star days we worked out ourselves say so.') }}
              @if (dates().length > days().length) {
                <button hlmBtn variant="link" size="xs" type="button" (click)="allDays.set(true)">{{ i18n.t('Show all dates') }}</button>
              }
            </p>
          </section>

          <section class="dp-section" aria-labelledby="visit-find">
            <h2 class="dp-section-title" id="visit-find">{{ i18n.t('Find your trip') }}</h2>
            <app-trip-filters [interest]="list.get('for')" [length]="list.get('days')"
              (interestChange)="list.setFilters({ for: $event })" (lengthChange)="list.setFilters({ days: $event })" />
            <div class="start">
              <label for="visit-from">{{ i18n.t('Starting from') }}</label>
              <select hlmSelect id="visit-from" [value]="here() ? 'here' : list.get('from')" (change)="startFrom($any($event.target).value)">
                <option value="">{{ i18n.t('Anywhere') }}</option>
                @if (here()) { <option value="here" selected>{{ i18n.t('My location') }}</option> }
                @for (c of cities; track c.id) { <option [value]="c.id" [selected]="!here() && c.id === list.get('from')">{{ text(c.name) }}</option> }
              </select>
              <button hlmBtn variant="outline" size="sm" type="button" [disabled]="locating()" (click)="locate()">
                <svg lucideLocateFixed class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t(locating() ? 'Finding you…' : 'Near me') }}
              </button>
              <span class="count" aria-live="polite">{{ trips().length === 1 ? i18n.t('1 trip') : i18n.tf('{n} trips', { n: trips().length }) }}</span>
            </div>

            <div class="finder">
              <ul class="cards" #cards (scroll)="swiped()">
                @for (t of trips(); track t.trip.slug) {
                  <li (mouseenter)="peek(t.trip.slug)"><app-trip-card [trip]="t.trip" [km]="t.km" [active]="shown()?.slug === t.trip.slug" (show)="showRoute(t.trip.slug)" /></li>
                } @empty {
                  <li class="none">
                    <ui-notice tone="muted">
                      {{ i18n.t('None of our trips fit this. A government tour may.') }}
                      <a actions hlmBtn variant="outline" size="sm" routerLink="/visit/tours" queryParamsHandling="preserve">{{ i18n.t('See government tours') }}</a>
                      <button actions hlmBtn variant="link" size="sm" type="button" (click)="list.setFilters({ for: '', days: '' })">{{ i18n.t('Clear all') }}</button>
                    </ui-notice>
                  </li>
                }
              </ul>
              <div class="map" id="visit-map">
                @if (shown(); as s) { <p class="map-title" aria-live="polite">{{ text(s.title) }}</p> }
                <div class="map-box">
                  @defer (on viewport) {
                    <app-route-map [stops]="stops()" [dots]="dots()" [zoom]="close()" [count]="stopCount()" [ariaLabel]="i18n.t('Map of the trips; the chosen route is numbered')" (picked)="choose($event)" />
                  } @placeholder { <div class="map-wait" aria-hidden="true"></div> }
                </div>
              </div>
            </div>
          </section>

          <section class="dp-section" aria-labelledby="visit-kind">
            <h2 class="dp-section-title" id="visit-kind">{{ i18n.t('Find a place') }}</h2>
            <div class="kinds">
              @for (k of kinds; track k.id) {
                <a hlmBtn variant="outline" size="sm" routerLink="/heritage" [queryParams]="{ category: k.id }">{{ i18n.t(k.label) }}</a>
              }
            </div>
          </section>

          <footer class="credits">
            <p>{{ i18n.t('NammaTN is independent and sells nothing. Opening hours come from official pages, with the date we checked them.') }}</p>
            <p>{{ i18n.t('Photos, cropped:') }}
              @for (p of photos; track p.source; let last = $last) {<a [href]="p.source" target="_blank" rel="noopener noreferrer">{{ p.author }}</a> ({{ p.license }}){{ last ? '.' : ', ' }}}
            </p>
          </footer>
        }
      </ui-async>
    </ui-directory-page>
  `,
  styles: [`
    :host { display: block; }
    .coming { margin-top: var(--ds-space-md); }
    .dates { list-style: none; margin: 0; padding: 0 0 2px; display: grid; gap: var(--ds-space-xs); grid-auto-flow: column; grid-auto-columns: minmax(16.5rem, 1fr); overflow-x: auto; scrollbar-width: thin; scroll-snap-type: x proximity; }
    .dates.all { grid-auto-flow: row; grid-template-columns: repeat(auto-fill, minmax(min(100%, 16.5rem), 1fr)); }
    .date {
      position: relative; display: flex; flex-direction: row; align-items: center; gap: var(--ds-space-sm); min-width: 0; padding: var(--ds-space-sm);
      scroll-snap-align: start; border: 1px solid var(--border-default); border-radius: var(--ds-radius-lg); box-shadow: var(--ds-shadow-xs);
    }
    .date:has(a:hover) { border-color: var(--border-strong); box-shadow: var(--ds-shadow-md); }
    .date:has(a:focus-visible) { border-color: var(--brand); box-shadow: var(--focus-ring); }
    .date > div { min-width: 0; }
    .date h3 { margin: 0; font-size: var(--ds-text-body); font-weight: 650; line-height: 1.35; color: var(--text-primary); }
    .date a { color: inherit; text-decoration: none; outline: none; }
    .date a::after { content: ''; position: absolute; inset: 0; }
    .date p { margin: 0.15rem 0 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .tile { flex: 0 0 3.25rem; height: 3.25rem; border-radius: var(--ds-radius-md); display: grid; place-content: center; justify-items: center; background: var(--brand-soft); color: var(--text-brand); font-size: var(--ds-text-micro); font-weight: 600; line-height: 1.2; }
    .tile strong { font-size: var(--ds-text-section-title); line-height: 1.1; }
    .start { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-xs); font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .start label { font-size: var(--ds-text-label); font-weight: var(--ds-text-label-weight); }
    .start select { width: auto; min-width: 10rem; }
    .count { margin-left: auto; font-weight: 600; color: var(--text-primary); }
    .finder { display: grid; gap: var(--ds-space-md); align-items: start; }
    .cards { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--ds-space-sm); grid-template-columns: repeat(auto-fill, minmax(min(100%, 17rem), 1fr)); }
    .cards > li { display: flex; min-width: 0; }
    .cards app-trip-card { flex: 1; }
    .cards .none { grid-column: 1 / -1; display: block; }
    /* Phones: swipe through the trips; the map below follows. */
    @media (max-width: 699.98px) {
      .cards { grid-auto-flow: column; grid-template-columns: none; grid-auto-columns: min(19rem, 84%); overflow-x: auto; scroll-snap-type: x mandatory; scrollbar-width: none; margin-inline: -2px; padding: 2px; }
      .cards > li { scroll-snap-align: center; }
      .cards .none { grid-column: auto; width: calc(100vw - 2.5rem); }
    }
    .map { min-width: 0; scroll-margin-top: 4.5rem; }
    .map-title { margin: 0 0 var(--ds-space-2xs); font-size: var(--ds-text-meta); font-weight: 600; color: var(--text-primary); }
    .map-box { height: 24rem; isolation: isolate; }
    .map-wait { height: 100%; border-radius: var(--ds-radius-lg); background: var(--surface-muted); }
    @media (min-width: 1100px) {
      .finder { grid-template-columns: minmax(0, 1fr) minmax(20rem, 26rem); }
      .map { position: sticky; top: var(--ds-space-md); }
      .map-box { height: min(38rem, calc(100vh - 6rem)); }
    }
    .kinds { display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); }
    .credits { margin-top: var(--ds-space-xl); display: grid; gap: var(--ds-space-2xs); font-size: var(--ds-text-tagline); line-height: 1.6; color: var(--text-muted); }
    .credits p { margin: 0; overflow-wrap: anywhere; }
    .credits a { color: inherit; }
  `],
})
export class VisitComponent implements OnInit {
  private readonly service = inject(HeritageService);
  private readonly meta = inject(MetaService);
  private readonly toast = inject(ToastService);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  readonly plan = inject(TripPlanService);
  readonly i18n = injectVisitI18n();
  private readonly cards = viewChild<ElementRef<HTMLElement>>('cards');
  readonly dayTile = dayTile;

  readonly state = signal<AsyncState>('loading');
  readonly guide = signal<VisitGuide | null>(null);
  readonly allDays = signal(false);
  readonly list = urlListState({ for: '', days: '', from: '' }, { keepScroll: true });
  readonly here = signal<LatLng | null>(null);
  readonly locating = signal(false);

  readonly tabs = computed(() => visitTabs(this.i18n, this.list.filters()));
  readonly cities = Object.entries(CITIES).map(([id, c]) => ({ id, name: c.name }));
  readonly photos = Object.values(TRIP_PHOTOS);

  /** Festival days with the next full moon among them. */
  readonly dates = computed<DateCard[]>(() => {
    const g = this.guide();
    const lang = this.i18n.lang();
    if (!g) return [];
    const out: DateCard[] = g.calendar.map((d) => ({
      from: d.from, title: this.text(d.name), dates: calendarDates(d, lang),
      link: d.trip ? ['/visit', d.trip] : d.place ? ['/heritage', d.place] : null,
    }));
    const moon = g.fullMoons[0];
    if (moon) out.push({ from: moon.start, title: this.i18n.t('Full moon girivalam, Tiruvannamalai'), dates: fullMoonTimes(moon, lang), link: ['/visit', 'girivalam-tiruvannamalai'] });
    return out.sort((a, b) => a.from.localeCompare(b.from));
  });
  readonly days = computed(() => this.dates().slice(0, this.allDays() ? undefined : FIRST_DAYS));

  /** Trips that fit, nearest first once a starting place is chosen. */
  readonly trips = computed(() => {
    const { for: interest, days, from } = this.list.filters();
    const start = this.here() ?? CITIES[from] ?? null;
    const out = (this.guide()?.trips ?? [])
      .filter((t) => fits(t, interest, days))
      .map((trip) => ({ trip, km: start && trip.points.length ? Math.round(nearestKm(trip.points, start)) : null }));
    return start ? out.sort((a, b) => (a.km ?? Infinity) - (b.km ?? Infinity)) : out;
  });

  private readonly chosen = linkedSignal<string, string | null>({ source: () => this.trips().map((t) => t.trip.slug).join(), computation: () => null });
  /** The trip drawn on the map: the chosen one, else the first of the list. */
  readonly shown = computed(() => {
    const list = this.trips();
    return (list.find((t) => t.trip.slug === this.chosen()) ?? list[0])?.trip ?? null;
  });
  readonly stops = computed(() => {
    const t = this.shown();
    return (t?.points ?? []).map(([lat, lng], i) => ({ id: `${t!.slug}-${i}`, lat, lng, title: this.text(t!.title) }));
  });
  /** Stops too near each other to tell apart on the map of the whole state. */
  readonly close = computed(() => isCloseTogether(this.stops()));
  readonly stopCount = computed(() => {
    const n = this.shown()?.stops ?? 0;
    return n === 1 ? this.i18n.t('1 stop') : this.i18n.tf('{n} stops', { n });
  });
  readonly dots = computed(() =>
    this.trips().filter((t) => t.trip !== this.shown()).flatMap(({ trip }) => trip.points.map(([lat, lng]) => ({ id: trip.slug, lat, lng, title: this.text(trip.title) }))),
  );

  readonly kinds = [
    { id: 'temple', label: 'Temples' },
    { id: 'church', label: 'Churches' },
    { id: 'mosque', label: 'Mosques & dargahs' },
    { id: 'jain', label: 'Jain sites' },
    { id: 'natural', label: 'Natural' },
    { id: 'beach', label: 'Beaches' },
    { id: 'fort', label: 'Forts' },
    { id: 'museum', label: 'Museums' },
  ];

  constructor() {
    // Another list starts at its first card.
    effect(() => {
      this.trips();
      const el = this.cards()?.nativeElement;
      if (el?.scrollLeft) el.scrollLeft = 0;
    });
  }

  ngOnInit(): void {
    this.meta.set({
      title: this.i18n.t('Visit Tamil Nadu: temple timings, trips and festival dates'),
      description: this.i18n.t('Opening hours, pilgrim circuits, day trips, festival dates and girivalam times for Tamil Nadu, with how to reach each place and what visitors say about it.'),
      url: '/visit',
      image: '/visit-photos/navagraha-temples.jpg',
    });
    this.load();
  }

  load(): void {
    this.state.set('loading');
    this.service.trips().subscribe({
      next: (g) => { this.guide.set(g); this.state.set('ready'); },
      error: () => this.state.set('error'),
    });
  }

  choose(slug: string): void {
    if (this.trips().some((t) => t.trip.slug === slug)) this.chosen.set(slug);
  }

  /** Pointing at a card draws its route where the map is beside the list. */
  peek(slug: string): void {
    if (this.isBrowser && matchMedia('(min-width: 1100px) and (hover: hover)').matches) this.choose(slug);
  }

  /** Phones: the card in the middle of the row is the trip on the map. */
  swiped(): void {
    const el = this.cards()?.nativeElement;
    if (!el || el.scrollWidth <= el.clientWidth) return;
    const middle = el.getBoundingClientRect().left + el.clientWidth / 2;
    const off = [...el.children].map((c) => { const r = c.getBoundingClientRect(); return Math.abs(r.left + r.width / 2 - middle); });
    const slug = this.trips()[off.indexOf(Math.min(...off))]?.trip.slug;
    if (slug && slug !== this.shown()?.slug) this.choose(slug);
  }

  showRoute(slug: string): void {
    this.choose(slug);
    if (this.isBrowser && !matchMedia('(min-width: 1100px)').matches) document.getElementById('visit-map')?.scrollIntoView({ behavior: 'smooth' });
  }

  startFrom(value: string): void {
    if (value === 'here') return;
    this.here.set(null);
    this.list.setFilters({ from: value });
  }

  locate(): void {
    if (!this.isBrowser || !navigator.geolocation) {
      this.toast.error(this.i18n.t('Location is not available on this device.'));
      return;
    }
    this.locating.set(true);
    navigator.geolocation.getCurrentPosition(
      (p) => { this.locating.set(false); this.here.set({ lat: p.coords.latitude, lng: p.coords.longitude }); },
      () => { this.locating.set(false); this.toast.error(this.i18n.t('Could not get your location. Choose a city instead.')); },
      { timeout: 8000, maximumAge: 60000 },
    );
  }

  text(t: LocalText): string { return this.i18n.pick(t.en, t.ta); }

  away(from: string): string {
    const n = daysAway(from);
    return n < 0 ? this.i18n.t('Now') : n === 0 ? this.i18n.t('Today') : n === 1 ? this.i18n.t('Tomorrow') : this.i18n.tf('in {n} days', { n });
  }
}
