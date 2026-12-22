import { ChangeDetectionStrategy, Component, Injector, OnInit, afterNextRender, computed, inject, signal } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { LucideArrowDown, LucideArrowUp, LucideClock, LucideMapPin, LucideMessageCircle, LucideNavigation, LucideRoute, LucideShuffle, LucideX } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import type { HeritageSite } from '../../core/heritage/heritage.models';
import { HeritageService } from '../../core/heritage/heritage.service';
import { PLAN_MAX, TripPlanService } from '../../core/heritage/trip-plan.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { ComboboxComponent, type ComboboxOption } from '../../ui/combobox.component';
import { ConfirmService } from '../../ui/confirm.service';
import { BreadcrumbComponent } from '../../ui/detail/breadcrumb.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { ToastService } from '../../ui/toast.service';
import { RouteMapComponent } from './route-map.component';
import { distanceKm, pathKm, shorterOrder } from './trip-finder';
import { routeUrl, shownKm, whatsappUrl } from './visit-format';
import { injectVisitI18n } from './visit.i18n';

const ADD_ID = 'plan-add';

/** `/visit/plan` — the reader's own route, kept on this device; `?p=slug,slug` shows one somebody shared. */
@Component({
  selector: 'app-visit-plan',
  imports: [
    RouterLink, AsyncComponent, ComboboxComponent, BreadcrumbComponent, DetailPageComponent, ListCardComponent, NoticeComponent, PageHeaderComponent, PanelComponent,
    RouteMapComponent, HlmButton, LucideArrowDown, LucideArrowUp, LucideClock, LucideMapPin, LucideMessageCircle, LucideNavigation, LucideRoute, LucideShuffle, LucideX,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-detail-page>
      <ui-breadcrumb [items]="[{ label: i18n.t('Visit Tamil Nadu'), link: '/visit' }, { label: i18n.t('My plan') }]" />
      <ui-page-header class="dt-head" [title]="shared() ? i18n.t('A trip shared with you') : i18n.t('My plan')"
        [description]="shared() ? i18n.t('Save it to change the places or their order.') : i18n.t('Choose up to 10 places, put them in order and take the route with you. Your plan stays on this device.')">
        @if (stops().length && shared()) {
          <button actions hlmBtn size="sm" class="dt-primary" type="button" (click)="save()">{{ i18n.t('Save as my plan') }}</button>
        }
        @if (stops().length) {
          <a actions hlmBtn variant="outline" size="sm" class="dt-link" [href]="maps()" target="_blank" rel="noopener noreferrer">
            <svg lucideNavigation class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Open in Google Maps') }}
          </a>
        }
        @if (stops().length) {
          <a actions hlmBtn variant="outline" size="sm" class="dt-link" [href]="share()" target="_blank" rel="noopener noreferrer">
            <svg lucideMessageCircle class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Send on WhatsApp') }}
          </a>
        }
      </ui-page-header>

      <ui-async class="dt-content" [state]="state()" skeleton="cards" [skeletonRows]="4" [errorText]="i18n.t('The places could not be loaded. Please try again.')" (retry)="load()">
        <div class="dt-body route-body">
          <div class="dt-main">
            <ui-panel [title]="i18n.t('Places in order')" [level]="2" [count]="stops().length || null">
              @if (!shared() && stops().length > 2) {
                <button actions hlmBtn variant="outline" size="sm" type="button" (click)="shorten()">
                  <svg lucideShuffle class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Shorten the route') }}
                </button>
              }
              @if (!shared()) {
                <div class="add">
                  <label [attr.for]="addId">{{ i18n.t('Add a place') }}</label>
                  @for (k of [addKey()]; track k) {
                    <ui-combobox [inputId]="addId" [options]="options()" [placeholder]="i18n.t('Type a temple, beach, hill or town')" (picked)="add($event)" />
                  }
                </div>
              }
              @if (stops().length) {
                <ol class="dt-list stops">
                  @for (s of stops(); track s.slug; let i = $index, last = $last) {
                    <li (mouseenter)="active.set(s.slug)" (mouseleave)="active.set(null)">
                      <span class="num" aria-hidden="true">{{ i + 1 }}</span>
                      <ui-list-card dense asideCompact [title]="name(s)" [link]="['/heritage', s.slug]" [level]="3">
                        <ng-container meta>
                          @if (s.district) { <span><svg lucideMapPin aria-hidden="true"></svg>{{ s.district }}</span> }
                          <span><svg lucideClock aria-hidden="true"></svg>{{ i18n.pick(s.visitHours ?? '', s.visitHoursLocal) || i18n.t('Opening hours not confirmed') }}</span>
                          @if (i) { <span><svg lucideRoute aria-hidden="true"></svg>{{ i18n.tf('{km} km from the last stop', { km: leg(i) }) }}</span> }
                        </ng-container>
                        @if (!shared()) {
                          <div aside class="moves">
                            <button hlmBtn variant="ghost" size="icon-sm" type="button" [disabled]="!i" (click)="plan.move(s.slug, -1)" [attr.aria-label]="i18n.t('Move up') + ': ' + name(s)"><svg lucideArrowUp class="h-4 w-4" aria-hidden="true"></svg></button>
                            <button hlmBtn variant="ghost" size="icon-sm" type="button" [disabled]="last" (click)="plan.move(s.slug, 1)" [attr.aria-label]="i18n.t('Move down') + ': ' + name(s)"><svg lucideArrowDown class="h-4 w-4" aria-hidden="true"></svg></button>
                            <button hlmBtn variant="ghost" size="icon-sm" type="button" (click)="plan.remove(s.slug)" [attr.aria-label]="i18n.t('Remove') + ': ' + name(s)"><svg lucideX class="h-4 w-4" aria-hidden="true"></svg></button>
                          </div>
                        }
                      </ui-list-card>
                    </li>
                  }
                </ol>
                @if (stops().length > 1) {
                  <p class="note">{{ i18n.tf('About {km} km in all.', { km: total() }) }} {{ i18n.t('Distances are straight lines on the map. The road is longer.') }}</p>
                }
              } @else {
                <ui-notice tone="muted">
                  {{ i18n.t('No places yet. Add one above, or start from one of our trips.') }}
                  <a actions hlmBtn variant="outline" size="sm" routerLink="/visit">{{ i18n.t('See all trips') }}</a>
                </ui-notice>
              }
            </ui-panel>
          </div>
          @if (points().length) {
            <aside class="dt-rail">
              <div class="route-map">
                @defer (on viewport) {
                  <app-route-map [stops]="points()" [activeId]="active()" [ariaLabel]="i18n.t('Map of the stops')" (picked)="active.set($event)" />
                } @placeholder { <div class="map-wait" aria-hidden="true"></div> }
              </div>
            </aside>
          }
        </div>
      </ui-async>
    </ui-detail-page>
  `,
  styles: [`
    :host { display: block; }
    .add { display: grid; gap: var(--ds-space-2xs); max-width: 32rem; }
    .add label { font-size: var(--ds-text-label); font-weight: var(--ds-text-label-weight); color: var(--text-secondary); }
    /* The stops as a line of numbered points beside their cards. */
    .stops > li { position: relative; padding-left: 2.4rem; }
    .stops > li::before { content: ''; position: absolute; left: 0.8rem; top: 0; bottom: calc(-1 * var(--ds-space-xs)); border-left: 2px dashed var(--border-brand); }
    .stops > li:first-child::before { top: 1.4rem; }
    .stops > li:last-child::before { bottom: auto; height: 1.4rem; }
    .stops > li:only-child::before { display: none; }
    .num { position: absolute; left: 0; top: 0.7rem; width: 1.7rem; height: 1.7rem; display: grid; place-content: center; border-radius: var(--ds-radius-pill); background: var(--brand-fill); color: var(--text-inverse); font-size: var(--ds-text-meta); font-weight: 700; }
    .moves { display: flex; }
    .note { margin: 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .route-map { height: 20rem; isolation: isolate; }
    .map-wait { height: 100%; border-radius: var(--ds-radius-lg); background: var(--surface-muted); }
    @media (min-width: 1024px) {
      .route-body { grid-auto-columns: minmax(20rem, 28rem); }
      .dt-rail { position: sticky; top: var(--ds-space-md); }
      .route-map { height: min(34rem, calc(100vh - 4rem)); }
    }
  `],
})
export class PlanComponent implements OnInit {
  private readonly service = inject(HeritageService);
  private readonly toast = inject(ToastService);
  private readonly confirm = inject(ConfirmService);
  private readonly router = inject(Router);
  private readonly injector = inject(Injector);
  private readonly query = toSignal(inject(ActivatedRoute).queryParamMap);
  readonly plan = inject(TripPlanService);
  readonly i18n = injectVisitI18n();
  readonly addId = ADD_ID;

  readonly state = signal<AsyncState>('loading');
  readonly sites = signal<ReadonlyMap<string, HeritageSite>>(new Map());
  readonly active = signal<string | null>(null);
  /** A new key draws an empty search box after each added place. */
  readonly addKey = signal(0);

  readonly shared = computed(() => !!this.query()?.get('p'));
  private readonly slugs = computed(() => (this.shared() ? [...new Set(this.query()!.get('p')!.split(','))].slice(0, PLAN_MAX) : this.plan.plan()));
  readonly stops = computed(() => this.slugs().flatMap((s) => this.sites().get(s) ?? []));
  readonly points = computed(() => this.stops().map((s) => ({ id: s.slug, lat: s.latitude, lng: s.longitude, title: this.name(s) })));
  readonly total = computed(() => Math.round(pathKm(this.points())));
  readonly maps = computed(() => routeUrl(this.points()));
  readonly share = computed(() =>
    whatsappUrl([this.i18n.t('My trip in Tamil Nadu'), ...this.stops().map((s, i) => `${i + 1}. ${this.name(s)}`)], `/visit/plan?p=${this.stops().map((s) => s.slug).join(',')}`, this.i18n.lang()),
  );
  readonly options = computed<ComboboxOption[]>(() =>
    [...this.sites().values()].filter((s) => !this.plan.plan().includes(s.slug)).map((s) => ({ value: this.name(s), hint: s.district })),
  );

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.state.set('loading');
    this.service.list().subscribe({
      next: (list) => { this.sites.set(new Map(list.map((s) => [s.slug, s]))); this.state.set('ready'); },
      error: () => this.state.set('error'),
    });
  }

  name(s: HeritageSite): string { return this.i18n.pick(s.name, s.nameLocal); }

  /** Kilometres from the stop before. */
  leg(i: number): number {
    const p = this.points();
    return shownKm(Math.round(distanceKm(p[i - 1], p[i]) * 10) / 10);
  }

  add(o: ComboboxOption): void {
    const site = [...this.sites().values()].find((s) => this.name(s) === o.value && s.district === o.hint);
    if (!site) return;
    if (!this.plan.add(site.slug)) this.toast.info(this.i18n.t('A plan holds 10 places. Remove one first.'));
    this.addKey.update((k) => k + 1);
    afterNextRender(() => document.getElementById(ADD_ID)?.focus({ preventScroll: true }), { injector: this.injector });
  }

  shorten(): void {
    const before = this.total();
    this.plan.set(shorterOrder(this.points()).map((p) => p.id));
    const saved = before - this.total();
    if (saved > 0) this.toast.success(this.i18n.tf('The route is about {km} km shorter.', { km: saved }));
    else this.toast.info(this.i18n.t('This order is already the shortest we can find.'));
  }

  async save(): Promise<void> {
    const mine = this.plan.plan();
    const slugs = this.stops().map((s) => s.slug);
    if (mine.length && mine.join() !== slugs.join()) {
      const ok = await this.confirm.ask({
        title: this.i18n.t('Replace your plan?'),
        message: this.i18n.tf('Your own plan with {n} places will be replaced by this one.', { n: mine.length }),
        confirmLabel: this.i18n.t('Replace'), destructive: true,
      });
      if (!ok) return;
    }
    this.plan.set(slugs);
    this.toast.success(this.i18n.t('Saved as your plan'));
    void this.router.navigate(['/visit/plan']);
  }
}
