import { ChangeDetectionStrategy, Component, OnInit, computed, inject, signal } from '@angular/core';
import { LucideExternalLink, LucideShieldCheck } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import type { TourFares, TourList, TourOperator } from '../../core/heritage/heritage.models';
import { HeritageService } from '../../core/heritage/heritage.service';
import { MetaService } from '../../core/meta/meta.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { TabNavComponent } from '../../ui/dashboard/tab-nav.component';
import { DirectoryPageComponent, ResultCountComponent } from '../../ui/directory-page.component';
import { FilterChipsComponent } from '../../ui/filter-chips.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { pageSlice, urlListState } from '../../ui/list-query';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PagerComponent } from '../../ui/pager.component';
import { PanelComponent } from '../../ui/panel.component';
import { SelectDirective } from '../../ui/select.directive';
import { GovTourCardComponent } from './gov-tour-card.component';
import { TripFiltersComponent } from './trip-filters.component';
import { fits } from './trip-finder';
import { readAt } from './visit-format';
import { injectVisitI18n, visitTabs } from './visit.i18n';

const OPERATORS: readonly { id: TourOperator; name: string; site: string }[] = [
  { id: 'ttdc', name: 'TTDC (Tamil Nadu tourism)', site: 'https://www.ttdcbooking.com' },
  { id: 'tnstc', name: 'TNSTC (state buses)', site: 'https://www.tnstc.in' },
  { id: 'irctc', name: 'IRCTC (Indian Railways)', site: 'https://www.irctctourism.com' },
];

/** `/visit/tours` — tours within Tamil Nadu sold by government operators, with today's fares. */
@Component({
  selector: 'app-tours',
  imports: [
    AsyncComponent, DirectoryPageComponent, ResultCountComponent, FilterChipsComponent, ListCardComponent, NoticeComponent, PageHeaderComponent, PagerComponent, PanelComponent,
    SourceNoteComponent, TabNavComponent, SelectDirective, GovTourCardComponent, TripFiltersComponent, HlmButton, LucideExternalLink,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-directory-page>
      <ui-page-header class="dp-head" [title]="i18n.t('Government tours in Tamil Nadu')"
        [subtitle]="i18n.lang() === 'ta' ? '' : 'தமிழ்நாட்டில் அரசு சுற்றுலாக்கள்'"
        [description]="i18n.t('Tours sold by the Tamil Nadu and Indian governments. Pick what you like, then book on the official page.')" />
      <ui-tab-nav active="tours" [tabs]="tabs()" [ariaLabel]="i18n.t('Ways to travel')" />

      <div class="ask">
        <app-trip-filters [interest]="list.get('for')" [length]="list.get('days')"
          (interestChange)="list.setFilters({ for: $event })" (lengthChange)="list.setFilters({ days: $event })" />
        <div class="by">
          <p aria-hidden="true">{{ i18n.t('Run by') }}</p>
          <ui-filter-chips controlled [options]="runBy()" [value]="list.get('by') || 'all'" [ariaLabel]="i18n.t('Run by')"
            (picked)="list.setFilters({ by: $event === 'all' || $event === list.get('by') ? '' : $event })" />
        </div>
        <div class="picks">
          <label for="tour-from">{{ i18n.t('Starting from') }}</label>
          <select hlmSelect id="tour-from" [value]="from()" (change)="list.setFilters({ from: $any($event.target).value })">
            <option value="">{{ i18n.t('Anywhere') }}</option>
            @for (c of cities(); track c.id) { <option [value]="c.id" [selected]="c.id === from()">{{ i18n.pick(c.en, c.ta) }}</option> }
          </select>
        </div>
      </div>

      <ui-async [state]="shownState()" skeleton="cards" [skeletonRows]="6" [errorText]="i18n.t('The tours could not be loaded. Please try again.')"
        [emptyText]="i18n.t('No government tour fits this.')" (retry)="load()">
        <button emptyActions hlmBtn variant="outline" size="sm" type="button" (click)="list.clear()">{{ i18n.t('Clear all') }}</button>
        @let v = view();
        <ui-result-count class="dp-count" id="tour-list" [start]="v.start" [end]="v.end" [total]="v.total" [noun]="i18n.t(v.total === 1 ? 'tour' : 'tours')" />
        <ul class="dp-grid" data-grid="people">
          @for (t of v.items; track t.id) {
            <li><app-gov-tour-card [tour]="t" [fare]="fares() ? (fares()!.fares[t.id] ?? null) : undefined" /></li>
          }
        </ul>
        @if (v.pageCount > 1) {
          <ui-pager class="dp-pager" [page]="v.page" [lastPage]="v.pageCount" [hasMore]="v.page < v.pageCount" [pageSizes]="[]"
            (first)="go(1)" (prev)="go(v.page - 1)" (next)="go(v.page + 1)" (last)="go(v.pageCount)" />
        }
        <ui-source-note class="source" [asOfLabel]="i18n.t('Tour list read on')" [asOf]="data()?.checkedOn ?? ''" [sources]="sources()" [coverage]="fareNote()" />
      </ui-async>

      <ui-notice class="dp-notice" tone="warn" [icon]="shield">
        {{ i18n.t('Book only on the official sites linked here. TTDC warns that fake sites copy its name; its real booking site is www.ttdcbooking.com. NammaTN sells nothing and takes no commission.') }}
      </ui-notice>

      <section class="dp-section">
        <ui-panel [title]="i18n.t('Free pilgrimage tour for senior citizens')" [level]="2" [description]="i18n.t('Announced. Dates to apply are not out yet.')">
          <a actions hlmBtn variant="outline" size="sm" href="https://www.ttdcbooking.com" target="_blank" rel="noopener noreferrer">
            {{ i18n.t('Watch the TTDC site') }}<svg lucideExternalLink class="h-4 w-4" aria-hidden="true"></svg>
          </a>
          <ul class="facts">
            <li>{{ i18n.t('For Tamil Nadu residents aged 60 to 75, once in a lifetime. A husband or wife of any age can come along.') }}</li>
            <li>{{ i18n.t('Two days and one night by AC bus, with stay, food, a guide, a medical assistant and insurance, all free.') }}</li>
            <li>{{ i18n.t('From Chennai, Salem, Tiruchirappalli, Madurai and Coimbatore, to Hindu, Christian and Muslim places of worship.') }}</li>
            <li>{{ i18n.t('Apply through TTDC, the Collectorate, the district tourism office or an e-Sevai centre once it opens. A draw decides if too many apply.') }}</li>
          </ul>
          <ui-source-note foot compact [asOfLabel]="i18n.t('Checked')" asOf="2026-12-22"
            [sources]="[{ label: 'LiveChennai', href: 'https://www.livechennai.com/detailnews.asp?catid=171&newsid=85575' }, { label: 'TN8', href: 'https://tn8.in/tamil-nadu-senior-citizens-free-pilgrimage-tours-20-crore-ttdc-how-to-apply-2026-27' }]"
            [coverage]="i18n.t('From news reports of the order of 18 November 2026. We have not seen the order itself.')" />
        </ui-panel>
      </section>

      <section class="dp-section" aria-labelledby="tour-more">
        <h2 class="dp-section-title" id="tour-more">{{ i18n.t('More from the two governments') }}</h2>
        <ul class="dp-grid" data-grid="places">
          @for (m of more; track m.url) {
            <li>
              <ui-list-card dense fullDescription asideCompact [title]="i18n.t(m.title)" [description]="i18n.t(m.text)" [level]="3">
                <a aside hlmBtn variant="outline" size="icon" [href]="m.url" target="_blank" rel="noopener noreferrer"
                  [attr.aria-label]="i18n.t(m.title) + ' (' + i18n.t('opens in a new tab') + ')'">
                  <svg lucideExternalLink class="h-4 w-4" aria-hidden="true"></svg>
                </a>
              </ui-list-card>
            </li>
          }
        </ul>
      </section>
    </ui-directory-page>
  `,
  styles: [`
    :host { display: block; }
    .ask { display: grid; gap: var(--ds-space-sm); margin: var(--ds-space-md) 0 0; min-width: 0; }
    .by { display: grid; gap: var(--ds-space-2xs); min-width: 0; }
    .by p { margin: 0; }
    .picks { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-xs); }
    .by p, .picks label { font-size: var(--ds-text-label); font-weight: var(--ds-text-label-weight); color: var(--text-secondary); }
    .picks select { width: auto; min-width: 10rem; margin-right: var(--ds-space-sm); }
    .source { margin-top: var(--ds-space-md); }
    .facts { margin: 0; padding-left: 1.1rem; list-style: disc; display: grid; gap: var(--ds-space-2xs); font-size: var(--ds-text-body); line-height: var(--ds-text-body-leading); color: var(--text-secondary); }
    @media (max-width: 480px) {
      .picks { display: grid; grid-template-columns: auto minmax(0, 1fr); }
      .picks select { width: 100%; margin: 0; }
    }
  `],
})
export class ToursComponent implements OnInit {
  private readonly service = inject(HeritageService);
  private readonly meta = inject(MetaService);
  readonly i18n = injectVisitI18n();
  readonly operators = OPERATORS;
  readonly shield = LucideShieldCheck;

  readonly state = signal<AsyncState>('loading');
  readonly data = signal<TourList | null>(null);
  readonly fares = signal<TourFares | null>(null);
  readonly list = urlListState({ for: '', days: '', from: '', by: '' }, { pageSize: 12, keepScroll: true });
  readonly tabs = computed(() => visitTabs(this.i18n, this.list.filters()));

  readonly cities = computed(() => {
    const seen = new Map((this.data()?.tours ?? []).flatMap((t) => t.from).map((c) => [c.id, c]));
    return [...seen.values()];
  });
  /** The chosen city; one that no tour starts from (carried over from the trip finder) counts as anywhere. */
  readonly from = computed(() => (this.cities().some((c) => c.id === this.list.filters().from) ? this.list.filters().from : ''));

  /** Tours that fit, whoever runs them. */
  private readonly fitting = computed(() => {
    const f = this.list.filters();
    const gone = this.fares()?.gone ?? [];
    return (this.data()?.tours ?? []).filter((t) => !gone.includes(t.id) && fits(t, f.for, f.days) && (!this.from() || t.from.some((c) => c.id === this.from())));
  });
  readonly runBy = computed(() => [
    { value: 'all', label: this.i18n.t('Any of them'), count: this.fitting().length },
    ...OPERATORS.map((o) => ({ value: o.id, label: this.i18n.t(o.name), count: this.fitting().filter((t) => t.operator === o.id).length })),
  ]);
  /** One operator's tours, or all of them taken in turn so that each is on the first page. */
  readonly found = computed(() => {
    const by = this.list.filters().by;
    const lists = OPERATORS.filter((o) => !by || o.id === by).map((o) => this.fitting().filter((t) => t.operator === o.id));
    return Array.from({ length: Math.max(0, ...lists.map((l) => l.length)) }, (_, i) => lists.flatMap((l) => l[i] ?? [])).flat();
  });
  readonly view = computed(() => pageSlice(this.found(), this.list.page(), this.list.pageSize()));
  readonly shownState = computed<AsyncState>(() => (this.state() === 'ready' && !this.found().length ? 'empty' : this.state()));

  readonly sources = computed(() => OPERATORS.map((o) => ({ label: o.id.toUpperCase(), href: o.site })));
  readonly fareNote = computed(() => {
    const f = this.fares();
    if (!f) return this.i18n.t('Reading today’s fares from the operators’ sites…');
    const times = Object.values(f.checkedAt).sort();
    return times.length
      ? this.i18n.tf('Fares were read from the operators’ own sites at {when}. The final fare depends on the date, room and seats.', { when: readAt(times[0]!, this.i18n.lang()) })
      : this.i18n.t('The operators’ sites did not answer just now, so fares are on their pages.');
  });

  readonly more = [
    { title: 'Trek Tamil Nadu', text: 'Forest Department treks with a trained guide; pick a trail and book online.', url: 'https://trektamilnadu.com/trail' },
    { title: 'TTDC boat houses', text: 'Boating at Ooty, Kodaikanal, Mudaliarkuppam, Pichavaram and other places.', url: 'https://www.ttdcbooking.com/boats' },
    { title: 'TTDC hotels', text: 'Hotel Tamil Nadu rooms at the main tourist and temple towns.', url: 'https://www.ttdcbooking.com/hotels' },
    { title: 'Bharat Gaurav trains', text: 'Indian Railways tourist trains; see whether one stops in Tamil Nadu this season.', url: 'https://www.irctctourism.com/bharatgaurav' },
    { title: 'Tamil Nadu Tourism', text: 'The tourism department’s own guide to places, events and tourist offices.', url: 'https://www.tamilnadutourism.tn.gov.in' },
    { title: 'Incredible India', text: 'The Government of India’s travel guide to Tamil Nadu.', url: 'https://www.incredibleindia.gov.in/en/tamil-nadu' },
  ];

  ngOnInit(): void {
    this.meta.set({
      title: this.i18n.t('Government tours in Tamil Nadu: TTDC, TNSTC and IRCTC'),
      description: this.i18n.t('Tour packages within Tamil Nadu sold by TTDC, TNSTC and IRCTC, with today’s fares, days and starting city, and the official page to book each one.'),
      url: '/visit/tours',
    });
    this.load();
  }

  load(): void {
    this.state.set('loading');
    this.service.tours().subscribe({
      next: (d) => { this.data.set(d); this.state.set('ready'); },
      error: () => this.state.set('error'),
    });
    this.service.tourFares().subscribe({ next: (f) => this.fares.set(f), error: () => this.fares.set({ fares: {}, gone: [], checkedAt: {} }) });
  }

  go(page: number): void {
    this.list.go(page);
    document.getElementById('tour-list')?.scrollIntoView({ block: 'start' });
  }
}
