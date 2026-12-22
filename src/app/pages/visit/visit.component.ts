import { ChangeDetectionStrategy, Component, OnInit, computed, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideCalendarDays, LucideMapPin, LucideMoon, LucideRoute } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import type { VisitGuide } from '../../core/heritage/heritage.models';
import { HeritageService } from '../../core/heritage/heritage.service';
import { MetaService } from '../../core/meta/meta.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DirectoryPageComponent } from '../../ui/directory-page.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { calendarDates, fullMoonTimes } from './visit-format';
import { injectVisitI18n } from './visit.i18n';

/** Festival days shown before "Show all dates". */
const FIRST_DAYS = 6;

/** `/visit` — coming festival days, girivalam times, pilgrim circuits and day trips. */
@Component({
  selector: 'app-visit',
  imports: [
    RouterLink, AsyncComponent, DirectoryPageComponent, ListCardComponent, NoticeComponent, PageHeaderComponent, HlmButton,
    LucideCalendarDays, LucideMapPin, LucideMoon, LucideRoute,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-directory-page>
      <ui-page-header class="dp-head" [title]="i18n.t('Visit Tamil Nadu')"
        [subtitle]="i18n.lang() === 'ta' ? '' : 'தமிழ்நாட்டைக் காணுங்கள்'"
        [description]="i18n.t('Temple timings, pilgrim circuits, day trips and festival dates, with how to reach each place and what visitors say about it.')">
        <a actions hlmBtn variant="outline" size="sm" routerLink="/heritage">
          <svg lucideMapPin class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('All places on the map') }}
        </a>
      </ui-page-header>
      <ui-notice class="dp-notice" tone="muted">{{ i18n.t('NammaTN is independent and sells nothing. Opening hours come from official pages, with the date we checked them.') }}</ui-notice>

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="6" [errorText]="i18n.t('This guide could not be loaded. Please try again.')" (retry)="load()">
        @if (guide(); as g) {
          <section class="dp-section" aria-labelledby="visit-days">
            <h2 class="dp-section-title" id="visit-days">{{ i18n.t('Coming festival days') }}</h2>
            <p class="dp-section-note">{{ i18n.t('Holidays are from the government list for 2027. Star days we worked out ourselves say so.') }}</p>
            <ul class="dp-grid" data-grid="places">
              @for (d of days(); track d.from + d.name.en) {
                <li>
                  <ui-list-card dense fullDescription chevron [title]="text(d.name)" [description]="text(d.note)" [level]="3"
                    [link]="d.trip ? ['/visit', d.trip] : d.place ? ['/heritage', d.place] : null">
                    <span meta><svg lucideCalendarDays aria-hidden="true"></svg>{{ dates(d) }}</span>
                  </ui-list-card>
                </li>
              }
            </ul>
            @if (g.calendar.length > days().length) {
              <div><button hlmBtn variant="outline" size="sm" type="button" (click)="allDays.set(true)">{{ i18n.t('Show all dates') }}</button></div>
            }
          </section>

          @if (g.fullMoons.length) {
            <section class="dp-section" aria-labelledby="visit-moon">
              <h2 class="dp-section-title" id="visit-moon">{{ i18n.t('Girivalam at Tiruvannamalai') }}</h2>
              <p class="dp-section-note">{{ i18n.t('Full moon times, in Indian time') }}</p>
              <ul class="moons">
                @for (m of g.fullMoons.slice(0, 4); track m.start) {
                  <li><svg lucideMoon aria-hidden="true"></svg>{{ moon(m) }}</li>
                }
              </ul>
              <div><a hlmBtn variant="outline" size="sm" [routerLink]="['/visit', 'girivalam-tiruvannamalai']">{{ i18n.t('Route and advice') }}</a></div>
            </section>
          }

          @for (group of groups(); track group.title) {
            <section class="dp-section" [attr.aria-label]="i18n.t(group.title)">
              <h2 class="dp-section-title">{{ i18n.t(group.title) }}</h2>
              <ul class="dp-grid" data-grid="places">
                @for (t of group.trips; track t.slug) {
                  <li>
                    <ui-list-card chevron fullDescription [title]="text(t.title)" [description]="text(t.summary)" [link]="['/visit', t.slug]" [level]="3">
                      <ng-container meta>
                        @if (t.stops > 1) { <span><svg lucideRoute aria-hidden="true"></svg>{{ i18n.tf('{n} stops', { n: t.stops }) }}</span> }
                      </ng-container>
                    </ui-list-card>
                  </li>
                }
              </ul>
            </section>
          }

          <section class="dp-section" aria-labelledby="visit-find">
            <h2 class="dp-section-title" id="visit-find">{{ i18n.t('Find a place') }}</h2>
            <div class="kinds">
              @for (k of kinds; track k.id) {
                <a hlmBtn variant="outline" size="sm" routerLink="/heritage" [queryParams]="{ category: k.id }">{{ i18n.t(k.label) }}</a>
              }
            </div>
          </section>
        }
      </ui-async>
    </ui-directory-page>
  `,
  styles: [`
    :host { display: block; }
    .moons { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--ds-space-2xs); font-size: var(--ds-text-body); line-height: var(--ds-text-body-leading); color: var(--text-primary); }
    .moons li { display: flex; align-items: center; gap: var(--ds-space-xs); }
    .moons svg { width: 1rem; height: 1rem; flex-shrink: 0; color: var(--text-muted); }
    .kinds { display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); }
  `],
})
export class VisitComponent implements OnInit {
  private readonly service = inject(HeritageService);
  private readonly meta = inject(MetaService);
  readonly i18n = injectVisitI18n();

  readonly state = signal<AsyncState>('loading');
  readonly guide = signal<VisitGuide | null>(null);
  readonly allDays = signal(false);

  readonly days = computed(() => (this.guide()?.calendar ?? []).slice(0, this.allDays() ? undefined : FIRST_DAYS));
  readonly groups = computed(() => {
    const trips = this.guide()?.trips ?? [];
    return [
      { title: 'Pilgrim circuits', trips: trips.filter((t) => t.kind === 'pilgrim') },
      { title: 'One and two day trips', trips: trips.filter((t) => t.kind === 'day') },
    ];
  });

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

  ngOnInit(): void {
    this.meta.set({
      title: this.i18n.t('Visit Tamil Nadu: temple timings, trips and festival dates'),
      description: this.i18n.t('Opening hours, pilgrim circuits, day trips, festival dates and girivalam times for Tamil Nadu, with how to reach each place and what visitors say about it.'),
      url: '/visit',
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

  text(t: { en: string; ta: string }): string { return this.i18n.pick(t.en, t.ta); }
  dates(d: { from: string; to: string }): string { return calendarDates(d, this.i18n.lang()); }
  moon(m: { start: string; end: string }): string { return fullMoonTimes(m, this.i18n.lang()); }
}
