import { ChangeDetectionStrategy, Component, DestroyRef, OnInit, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed, toObservable, toSignal } from '@angular/core/rxjs-interop';
import { RouterLink } from '@angular/router';
import { LucideHouse } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { catchError, of, switchMap } from 'rxjs';
import { MetaService } from '../../core/meta/meta.service';
import type { WardDirectoryPlace, WardHit, WardOverview } from '../../core/wards/ward.models';
import { WardService } from '../../core/wards/ward.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent } from '../../ui/directory-page.component';
import { FilterChipsComponent } from '../../ui/filter-chips.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { pageSlice, urlListState } from '../../ui/list-query';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PagerComponent } from '../../ui/pager.component';
import { SelectDirective } from '../../ui/select.directive';
import { WardLocateComponent } from './ward-locate.component';
import { chargeLine, daysLeft, hitParams, hitTitle, kindLabel, longDate } from './ward-text';
import { injectWardI18n } from './wards.i18n';

/** `/my-ward` — find your ward or village, and who is in charge of it now. */
@Component({
  selector: 'app-my-ward',
  imports: [
    RouterLink, AsyncComponent, SourceNoteComponent, DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent, FilterChipsComponent, ListCardComponent,
    NoticeComponent, PageHeaderComponent, PagerComponent, SelectDirective, WardLocateComponent, HlmButton, HlmCard, LucideHouse,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-directory-page>
      <ui-page-header class="dp-head" [title]="i18n.t('Who runs my ward now?')"
        [subtitle]="i18n.lang() === 'ta' ? '' : 'என் வார்டு இப்போது யார் பொறுப்பில்?'"
        [description]="i18n.t('Find your councillor, or the officer in charge, for any town or village in Tamil Nadu.')" />

      <section hlmCard class="find" aria-labelledby="ward-find">
        <h2 class="dp-section-title" id="ward-find">{{ i18n.t('Find your place') }}</h2>
        @if (wards.saved(); as s) {
          <ui-notice tone="brand" [title]="savedTitle()">
            {{ i18n.t('Saved on this device.') }}
            <a actions hlmBtn size="sm" [routerLink]="['/my-ward', s.slug]" [queryParams]="savedParams()"><svg lucideHouse class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('See my ward') }}</a>
          </ui-notice>
        }
        <ui-directory-toolbar [query]="list.get('q')" (queryChange)="list.setFilters({ q: $event }, { replace: true })"
          [placeholder]="i18n.t('Town, village or ward: Madurai 52')" [searchLabel]="i18n.t('Search towns, villages and wards')">
          <app-ward-locate />
        </ui-directory-toolbar>
        @if (list.get('q').trim().length > 1) {
          <div aria-live="polite">
            @if (hits(); as found) {
              <ul class="dp-grid" data-grid="places">
                @for (h of found; track h.slug + (h.village ?? h.name)) {
                  <li><ui-list-card dense chevron [title]="hitTitle(h, i18n)" [link]="['/my-ward', h.slug]" [queryParams]="hitParams(h)">
                    <ng-container meta><span>{{ hitWhere(h) }}</span></ng-container>
                  </ui-list-card></li>
                } @empty {
                  <li class="none">{{ i18n.t('No town or village has this name. Try a shorter spelling, or pick your district below.') }}</li>
                }
              </ul>
            }
          </div>
        }
      </section>

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="6" (retry)="load()">
        @if (data(); as d) {
          <section class="dp-section" aria-labelledby="ward-now">
            <h2 class="dp-section-title" id="ward-now">{{ i18n.t('Who is in charge now') }}</h2>
            <div class="now">
              <article hlmCard class="who">
                <h3>{{ i18n.t('Cities and towns') }}</h3>
                <p class="answer">{{ chargeLine(d.urban.charge, true, i18n) }}</p>
                <p class="until">{{ until(d.urban.until) }}@if (left(d.urban.until); as l) { <strong>{{ l }}</strong> }</p>
                <p>{{ i18n.t(d.urban.charge === 'council' ? 'Councillors took office on 2 March 2022 for five years. If no election is held by then, the law lets the Government put an officer in charge.' : 'The law lets the Government put the Commissioner or another officer in charge until new councillors take office.') }}</p>
              </article>
              <article hlmCard class="who">
                <h3>{{ i18n.t('Villages') }}</h3>
                <p class="answer">{{ chargeLine(d.rural.charge, false, i18n) }}</p>
                <p class="until">{{ until(d.rural.until) }}@if (left(d.rural.until); as l) { <strong>{{ l }}</strong> }</p>
                <p>{{ i18n.t('The terms of all village presidents, panchayat union and district panchayat members are over. A Deputy Block Development Officer now runs each village panchayat.') }}</p>
              </article>
            </div>
          </section>

          <section class="dp-section" aria-labelledby="ward-all">
            <h2 class="dp-section-title" id="ward-all">{{ i18n.t('Every town and panchayat union') }}</h2>
            <ui-filter-chips controlled [options]="kinds()" [value]="list.get('kind') || 'all'" [ariaLabel]="i18n.t('Kind of place')"
              (picked)="list.setFilters({ kind: $event === 'all' ? '' : $event })" />
            <div class="pick">
              <label for="ward-district">{{ i18n.t('District') }}</label>
              <select hlmSelect id="ward-district" [value]="list.get('in')" (change)="list.setFilters({ in: $any($event.target).value })">
                <option value="">{{ i18n.t('All districts') }}</option>
                @for (x of districts(); track x.name) { <option [value]="x.name" [selected]="x.name === list.get('in')">{{ x.label }}</option> }
              </select>
            </div>
            <ui-result-count [start]="view().start" [end]="view().end" [total]="view().total" [noun]="i18n.t('places')" />
            <ul class="dp-grid" data-grid="places">
              @for (p of view().items; track p.slug) {
                <li><ui-list-card dense chevron [title]="i18n.pick(p.name, p.nameLocal)" [link]="['/my-ward', p.slug]">
                  <ng-container meta><span>{{ kindLabel(p.kind, i18n) }}</span><span>{{ size(p) }}</span></ng-container>
                </ui-list-card></li>
              }
            </ul>
            <ui-pager class="dp-pager" [page]="view().page" [hasMore]="view().page < view().pageCount" [lastPage]="view().pageCount"
              [pageSize]="list.pageSize()" [pageSizes]="sizes" (first)="go(1)" (prev)="go(view().page - 1)" (next)="go(view().page + 1)"
              (last)="go(view().pageCount)" (pageSizeChange)="list.setPageSize($event)" />
          </section>

          <ui-source-note class="note" [asOf]="d.checkedOn" [asOfLabel]="i18n.t('Checked on')" [sources]="sources()"
            [coverage]="i18n.t('NammaTN is independent of the Government. We worked out the end of the councillors’ terms from the day they took office.')" />
        }
      </ui-async>
    </ui-directory-page>
  `,
  styles: [`
    :host { display: block; }
    /* Unlayered: beats the helm card recipe. */
    .find, .who { display: flex; flex-direction: column; gap: var(--ds-space-sm); padding: var(--ds-space-md) var(--ds-space-lg); border-radius: var(--ds-radius-lg); box-shadow: var(--ds-shadow-xs); overflow: visible; }
    @media (max-width: 560px) { .find, .who { padding: var(--ds-space-md); } }
    .find { margin-top: var(--ds-space-md); }
    #ward-all { scroll-margin-top: 4.5rem; }
    .none { grid-column: 1 / -1; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .now { display: grid; gap: var(--ds-space-sm); grid-template-columns: repeat(auto-fit, minmax(min(100%, 20rem), 1fr)); }
    .who { gap: var(--ds-space-2xs); }
    .who h3 { margin: 0; font-size: var(--ds-text-label); font-weight: var(--ds-text-label-weight); color: var(--text-secondary); }
    .who p { margin: 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .who .answer { font-size: var(--ds-text-section-title); font-weight: 700; line-height: 1.3; color: var(--text-primary); }
    .who .until { color: var(--text-primary); }
    .until strong { margin-left: 0.4rem; color: var(--text-brand); }
    .pick { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-xs); font-size: var(--ds-text-label); font-weight: var(--ds-text-label-weight); }
    .pick select { width: auto; min-width: 12rem; }
    .note { margin-top: var(--ds-space-xl); }
  `],
})
export class MyWardComponent implements OnInit {
  readonly wards = inject(WardService);
  private readonly meta = inject(MetaService);
  private readonly destroyRef = inject(DestroyRef);
  readonly i18n = injectWardI18n();
  readonly chargeLine = chargeLine;
  readonly hitTitle = hitTitle;
  readonly hitParams = hitParams;
  readonly kindLabel = kindLabel;
  readonly sizes = [24, 48, 96] as const;

  readonly state = signal<AsyncState>('loading');
  readonly data = signal<WardOverview | null>(null);
  readonly list = urlListState({ q: '', in: '', kind: '' }, { pageSize: 24, pageSizes: this.sizes, keepScroll: true });

  private readonly query = computed(() => this.list.get('q').trim());
  readonly hits = toSignal(
    toObservable(this.query).pipe(switchMap((q) => (q.length > 1 ? this.wards.search(q).pipe(catchError(() => of<WardHit[]>([]))) : of(null)))),
    { initialValue: null },
  );

  readonly districts = computed(() =>
    (this.data()?.districts ?? []).map((d) => ({ name: d.name, label: this.i18n.pick(d.name, d.nameLocal) })).sort((a, b) => a.label.localeCompare(b.label, this.i18n.lang())),
  );
  private readonly inDistrict = computed<WardDirectoryPlace[]>(() => {
    const d = this.list.get('in');
    return (this.data()?.districts ?? []).filter((x) => !d || x.name === d).flatMap((x) => x.places);
  });
  private readonly shown = computed(() => {
    const kind = this.list.get('kind');
    const rank = { corporation: 0, municipality: 1, town_panchayat: 2, panchayat_union: 3 };
    return this.inDistrict().filter((p) => !kind || p.kind === kind).sort((a, b) => rank[a.kind] - rank[b.kind] || a.name.localeCompare(b.name));
  });
  readonly view = computed(() => pageSlice(this.shown(), this.list.page(), this.list.pageSize()));
  readonly kinds = computed(() => {
    const all = this.inDistrict();
    const n = (k: string) => all.filter((p) => p.kind === k).length;
    return [
      { value: 'all', label: this.i18n.t('All'), count: all.length },
      { value: 'corporation', label: this.i18n.t('City corporations'), count: n('corporation') },
      { value: 'municipality', label: this.i18n.t('Municipalities'), count: n('municipality') },
      { value: 'town_panchayat', label: this.i18n.t('Town panchayats'), count: n('town_panchayat') },
      { value: 'panchayat_union', label: this.i18n.t('Panchayat unions'), count: n('panchayat_union') },
    ];
  });

  readonly savedTitle = computed(() => {
    const s = this.wards.saved();
    if (!s) return '';
    const place = this.i18n.pick(s.name, s.nameLocal);
    return s.ward ? this.i18n.tf('{place}, ward {n}', { place, n: s.ward }) : s.villageName ? `${s.villageName}, ${place}` : place;
  });
  readonly savedParams = computed(() => {
    const s = this.wards.saved();
    return s?.ward ? { ward: s.ward } : s?.village ? { village: s.village } : null;
  });

  readonly sources = computed(() => {
    const d = this.data();
    return d ? [
      { label: this.i18n.t('State Election Commission results, 2022'), href: d.urban.resultsUrl },
      { label: d.rural.order.number, href: d.rural.order.url },
      { label: this.i18n.t('Urban Local Bodies Act, 1998'), href: d.urban.actUrl },
    ] : [];
  });

  ngOnInit(): void {
    this.meta.set({
      title: this.i18n.t('Who runs my ward now? Councillors of every town in Tamil Nadu'),
      description: this.i18n.t('Find your ward councillor, or the officer in charge, in 650 towns and 12,500 village panchayats of Tamil Nadu, and see until when they are in charge.'),
      url: '/my-ward',
    });
    this.load();
  }

  load(): void {
    this.state.set('loading');
    this.wards.overview().pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: (d) => { this.data.set(d); this.state.set('ready'); },
      error: () => this.state.set('error'),
    });
  }

  /** Another page of the list starts at its heading. */
  go(page: number): void {
    this.list.go(page);
    document.getElementById('ward-all')?.scrollIntoView({ behavior: 'smooth' });
  }

  until(day: string): string { return this.i18n.tf('Until {date}.', { date: longDate(day, this.i18n) }); }

  left(day: string): string { return daysLeft(this.data()?.today ?? '', day, this.i18n); }

  size(p: WardDirectoryPlace): string {
    if (p.kind === 'panchayat_union') return this.i18n.tf('{n} village panchayats', { n: p.count });
    return p.count ? this.i18n.tf('{n} wards', { n: p.count }) : this.i18n.t('No wards yet');
  }

  hitWhere(h: WardHit): string {
    const d = this.data()?.districts.find((x) => x.name === h.district);
    const kind = kindLabel(h.kind, this.i18n);
    const parent = h.parent ? this.i18n.tf('{union} union', { union: this.i18n.pick(h.parent, h.parentLocal) }) : '';
    return [kind, parent, this.i18n.pick(h.district, d?.nameLocal)].filter(Boolean).join(' · ');
  }
}
