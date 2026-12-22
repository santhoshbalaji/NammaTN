import { ChangeDetectionStrategy, Component, DestroyRef, OnInit, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { LucideClock, LucideMapPin, LucideMessageCircle, LucideMoon, LucideNavigation, LucideRoute, LucideTrainFront } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import type { Trip } from '../../core/heritage/heritage.models';
import { HeritageService } from '../../core/heritage/heritage.service';
import { MetaService } from '../../core/meta/meta.service';
import { tripMeta } from '../../core/meta/page-meta';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { BreadcrumbComponent, type Crumb } from '../../ui/detail/breadcrumb.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { directionsUrl, fullMoonTimes, shownKm, whatsappUrl } from './visit-format';
import { injectVisitI18n } from './visit.i18n';

/** `/visit/:slug` — one pilgrim circuit or day trip: the stops in order, with hours and station. */
@Component({
  selector: 'app-trip',
  imports: [
    RouterLink, AsyncComponent, BreadcrumbComponent, DetailPageComponent, ListCardComponent, PageHeaderComponent, PanelComponent, HlmButton,
    LucideClock, LucideMapPin, LucideMessageCircle, LucideMoon, LucideNavigation, LucideRoute, LucideTrainFront,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-detail-page [fallbackTitle]="state() === 'ready' ? '' : i18n.t('Trip')">
      <ui-breadcrumb [items]="crumbs()" />
      <ui-async class="dt-content" [state]="state()" skeleton="cards" [skeletonRows]="4" [emptyText]="i18n.t('This trip could not be found.')" (retry)="load(slug)">
        <a emptyActions hlmBtn variant="outline" size="sm" routerLink="/visit">{{ i18n.t('See all trips') }}</a>
        @if (trip(); as t) {
          <ui-page-header class="dt-head" [title]="text(t.title)" [subtitle]="i18n.lang() === 'ta' ? '' : t.title.ta" [description]="text(t.summary)">
            <a actions hlmBtn variant="outline" size="sm" class="dt-link" [href]="share()" target="_blank" rel="noopener noreferrer">
              <svg lucideMessageCircle class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Send on WhatsApp') }}
            </a>
          </ui-page-header>

          <div class="dt-body">
            <div class="dt-main">
              @if (t.fullMoons?.length) {
                <ui-panel [title]="i18n.t('Coming full moons')" [description]="i18n.t('Full moon times, in Indian time')" [level]="2">
                  <ul class="lines">
                    @for (m of t.fullMoons; track m.start) { <li><svg lucideMoon aria-hidden="true"></svg>{{ moon(m) }}</li> }
                  </ul>
                </ui-panel>
              }
              <ui-panel [title]="i18n.t(t.stops.length > 1 ? 'Stops in order' : 'Where to start')" [level]="2" [count]="t.stops.length > 1 ? t.stops.length : null">
                <ol class="dt-list">
                  @for (s of t.stops; track $index) {
                    <li>
                      <ui-list-card dense fullDescription asideCompact [title]="(t.stops.length > 1 ? $index + 1 + '. ' : '') + text(s.name)" [description]="text(s.note)"
                        [link]="s.slug ? ['/heritage', s.slug] : null" [level]="3">
                        <ng-container meta>
                          @if (s.district) { <span><svg lucideMapPin aria-hidden="true"></svg>{{ s.district }}</span> }
                          @if (s.slug) {
                            <span><svg lucideClock aria-hidden="true"></svg>{{ text(s.hours) || i18n.t('Opening hours not confirmed') }}</span>
                          }
                          @if (s.station; as st) { <span><svg lucideTrainFront aria-hidden="true"></svg>{{ text(st) }}</span> }
                          @if (s.kmFromPrevious; as km) { <span><svg lucideRoute aria-hidden="true"></svg>{{ i18n.tf('{km} km from the last stop', { km: shownKm(km) }) }}</span> }
                        </ng-container>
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
            </div>

            <aside class="dt-rail" [attr.aria-label]="i18n.t('Before you go')">
              <ui-panel [title]="i18n.t('Before you go')" [level]="2">
                <ul class="lines">
                  @for (tip of t.tips; track tip.en) { <li>{{ text(tip) }}</li> }
                  <li>{{ i18n.t('Timings can change — please verify before you travel.') }}</li>
                </ul>
              </ui-panel>
            </aside>
          </div>

          <nav class="dt-related" [attr.aria-label]="i18n.t('Related')">
            <a hlmBtn variant="link" size="sm" routerLink="/visit">{{ i18n.t('See all trips') }}</a>
          </nav>
        }
      </ui-async>
    </ui-detail-page>
  `,
  styles: [`
    :host { display: block; }
    .note { margin: var(--ds-space-sm) 0 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .lines { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--ds-space-xs); font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .lines li:has(> svg) { display: flex; gap: var(--ds-space-xs); }
    .lines svg { width: 1rem; height: 1rem; flex-shrink: 0; color: var(--text-muted); }
  `],
})
export class TripComponent implements OnInit {
  private readonly service = inject(HeritageService);
  private readonly meta = inject(MetaService);
  private readonly route = inject(ActivatedRoute);
  private readonly destroyRef = inject(DestroyRef);
  readonly i18n = injectVisitI18n();
  readonly directions = directionsUrl;
  readonly shownKm = shownKm;

  slug = '';
  readonly state = signal<AsyncState>('loading');
  readonly trip = signal<Trip | null>(null);

  readonly crumbs = computed<Crumb[]>(() => {
    const t = this.trip();
    return [{ label: this.i18n.t('Visit Tamil Nadu'), link: '/visit' }, ...(t ? [{ label: this.text(t.title) }] : [])];
  });
  readonly share = computed(() => {
    const t = this.trip();
    return t ? whatsappUrl([this.text(t.title), this.text(t.summary)], `/visit/${t.slug}`, this.i18n.lang()) : '';
  });

  ngOnInit(): void {
    this.route.paramMap.pipe(takeUntilDestroyed(this.destroyRef)).subscribe((p) => this.load(p.get('slug') ?? ''));
  }

  load(slug: string): void {
    this.slug = slug;
    this.trip.set(null);
    this.state.set('loading');
    this.service.trip(slug).subscribe({
      next: (t) => {
        if (slug !== this.slug) return;
        this.trip.set(t);
        this.state.set('ready');
        this.meta.set(tripMeta(t, this.i18n));
      },
      error: (e: { status?: number }) => {
        if (slug !== this.slug) return;
        this.state.set(e?.status === 404 ? 'empty' : 'error');
        if (e?.status === 404) this.meta.noindex();
      },
    });
  }

  text(t: { en: string; ta: string }): string { return this.i18n.pick(t.en, t.ta); }
  moon(m: { start: string; end: string }): string { return fullMoonTimes(m, this.i18n.lang()); }
}
