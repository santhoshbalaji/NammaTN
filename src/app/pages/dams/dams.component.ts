import { ChangeDetectionStrategy, Component, DestroyRef, OnInit, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { LucideMapPin } from '@lucide/angular';
import type { DamList, DamRow } from '../../core/areas/area.models';
import { AreaService } from '../../core/areas/area.service';
import { MetaService } from '../../core/meta/meta.service';
import { DamBarComponent } from '../../shared/area/dam-bar.component';
import { injectAreaI18n } from '../../shared/area/area.i18n';
import { byStorage, changeText, dayText, levelText, localText, mcft, pctText } from '../../shared/area/dam-text';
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
import { StatTileComponent } from '../../ui/stat-tile.component';

const pct = (d: DamRow) => d.level?.pct ?? -1;

/** `/dams` — the water level of every dam in the Government's daily report. */
@Component({
  selector: 'app-dams',
  imports: [
    AsyncComponent, SourceNoteComponent, DamBarComponent, DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent, FilterChipsComponent, ListCardComponent,
    NoticeComponent, PageHeaderComponent, PagerComponent, SelectDirective, StatTileComponent, LucideMapPin,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-directory-page>
      <ui-page-header class="dp-head" [title]="i18n.t('Dam levels today')" [subtitle]="i18n.lang() === 'ta' ? '' : 'இன்றைய அணை நீர்மட்டம்'"
        [description]="i18n.t('Water level and storage of 89 dams and lakes in Tamil Nadu, from the Government’s daily report.')" />

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="6" [errorText]="i18n.t('The dam levels could not be loaded. Please try again in a few minutes.')" (retry)="load()">
        @if (data(); as d) {
          @if (d.day !== d.today) {
            <ui-notice class="dp-notice" tone="muted">{{ i18n.tf('Today’s report is not out yet. These are the levels of {day}.', { day: dayText(d.day, i18n) }) }}</ui-notice>
          }
          @if (d.total; as t) {
            <div class="dp-kpis" role="group" [attr.aria-label]="i18n.t('All dams together')">
              <ui-stat-tile wrap [value]="pctText(t.pct)" [label]="i18n.t('Full, all dams together')" />
              <ui-stat-tile wrap [value]="t.lastYear === undefined ? '—' : pctText(t.lastYear)" [label]="i18n.t('Same day last year')" />
              <ui-stat-tile wrap [value]="mcft(t.storageMcft, i18n)" [label]="i18n.tf('Water held, of {n}', { n: mcft(t.capacityMcft, i18n) })" />
              <ui-stat-tile wrap [value]="nearlyFull()" [label]="i18n.t('Dams 90% full or more')" />
            </div>
          }
          <ui-filter-chips class="dp-chips" controlled [options]="rivers()" [value]="list.get('river') || 'all'" [ariaLabel]="i18n.t('River basin')"
            (picked)="list.setFilters({ river: $event === 'all' ? '' : $event })" />
          <ui-directory-toolbar class="dp-toolbar" [query]="list.get('q')" (queryChange)="list.setFilters({ q: $event }, { replace: true })"
            [placeholder]="i18n.t('Dam name: Mettur')" [searchLabel]="i18n.t('Search dams')">
            <select hlmSelect [attr.aria-label]="i18n.t('District')" (change)="list.setFilters({ in: $any($event.target).value })">
              <option value="">{{ i18n.t('All districts') }}</option>
              @for (x of districts(); track x.slug) { <option [value]="x.slug" [selected]="x.slug === list.get('in')">{{ x.label }}</option> }
            </select>
            <select hlmSelect [attr.aria-label]="i18n.t('Sort by')" (change)="list.setFilters({ sort: $any($event.target).value })">
              @for (s of sorts; track s.value) { <option [value]="s.value" [selected]="s.value === list.get('sort')">{{ i18n.t(s.label) }}</option> }
            </select>
          </ui-directory-toolbar>
          <ui-result-count class="dp-count" [start]="view().start" [end]="view().end" [total]="view().total" [noun]="i18n.t('dams')" />
          <ul class="dp-grid" data-grid="places">
            @for (x of view().items; track x.slug) {
              <li><ui-list-card dense chevron [title]="text(x.name)" [link]="['/dams', x.slug]">
                <ng-container meta><span><svg lucideMapPin aria-hidden="true"></svg>{{ text(x.district) }}</span><span>{{ levelText(x, i18n) }}</span></ng-container>
                @if (x.level; as l) {
                  <div class="fill"><app-dam-bar [pct]="l.pct" [label]="text(x.name) + ' ' + pctText(l.pct)" /><strong>{{ pctText(l.pct) }}</strong></div>
                  @if (changeText(x, i18n); as c) { <p class="change">{{ c }}</p> }
                }
              </ui-list-card></li>
            }
          </ul>
          <ui-pager class="dp-pager" [page]="view().page" [hasMore]="view().page < view().pageCount" [lastPage]="view().pageCount"
            [pageSize]="list.pageSize()" [pageSizes]="sizes" (first)="list.go(1)" (prev)="list.go(view().page - 1)" (next)="list.go(view().page + 1)"
            (last)="list.go(view().pageCount)" (pageSizeChange)="list.setPageSize($event)" />
          <ui-source-note class="note" [asOf]="d.day" [asOfLabel]="i18n.t('Dam report of')" [sources]="sources()"
            [coverage]="i18n.t('The report does not list every dam, for example Papanasam and Servalar. NammaTN gives no flood warnings: follow the Collector and the disaster helpline 1070.')" />
        }
      </ui-async>
    </ui-directory-page>
  `,
  styles: [`
    :host { display: block; }
    .fill { display: flex; align-items: center; gap: var(--ds-space-sm); margin-top: var(--ds-space-xs); }
    .fill app-dam-bar { flex: 1; }
    .fill strong { font-size: var(--ds-text-meta); font-weight: 700; color: var(--text-primary); }
    .change { margin: 0.2rem 0 0; font-size: var(--ds-text-tagline); color: var(--text-secondary); }
    .note { margin-top: var(--ds-space-lg); }
  `],
})
export class DamsComponent implements OnInit {
  private readonly areas = inject(AreaService);
  private readonly meta = inject(MetaService);
  private readonly destroyRef = inject(DestroyRef);
  readonly i18n = injectAreaI18n();
  readonly levelText = levelText;
  readonly changeText = changeText;
  readonly pctText = pctText;
  readonly dayText = dayText;
  readonly mcft = mcft;
  readonly text = (t: { en: string; ta: string }) => localText(t, this.i18n);
  readonly sizes = [24, 48, 96] as const;
  readonly sorts = [
    { value: '', label: 'Largest storage first' },
    { value: 'full', label: 'Fullest first' },
    { value: 'low', label: 'Emptiest first' },
    { value: 'name', label: 'Name' },
  ] as const;

  readonly state = signal<AsyncState>('loading');
  readonly data = signal<DamList | null>(null);
  readonly list = urlListState({ q: '', in: '', river: '', sort: '' }, { pageSize: 24, pageSizes: this.sizes, keepScroll: true });

  private readonly searched = computed(() => {
    const q = this.list.get('q').trim().toLowerCase();
    const place = this.list.get('in');
    return (this.data()?.dams ?? []).filter((d) =>
      (!place || d.districtSlug === place) && (!q || [d.name.en, d.name.ta, d.district.en, d.district.ta].some((x) => x.toLowerCase().includes(q))));
  });
  readonly rivers = computed(() => {
    const all = this.searched();
    return [
      { value: 'all', label: this.i18n.t('All rivers'), count: all.length },
      ...(this.data()?.rivers ?? []).map((r) => ({ value: r.key, label: this.text(r.name), count: all.filter((d) => d.river === r.key).length })).filter((r) => r.count || r.value === this.list.get('river')),
    ];
  });
  private readonly shown = computed(() => {
    const river = this.list.get('river');
    const out = this.searched().filter((d) => !river || d.river === river);
    const by: Record<string, (a: DamRow, b: DamRow) => number> = {
      full: (a, b) => pct(b) - pct(a),
      // Without a reading there is nothing to call empty: last.
      low: (a, b) => Number(!a.level) - Number(!b.level) || pct(a) - pct(b),
      name: (a, b) => this.text(a.name).localeCompare(this.text(b.name), this.i18n.lang()),
    };
    return out.sort(by[this.list.get('sort')] ?? byStorage);
  });
  readonly view = computed(() => pageSlice(this.shown(), this.list.page(), this.list.pageSize()));
  readonly districts = computed(() => {
    const seen = new Map((this.data()?.dams ?? []).map((d) => [d.districtSlug, this.text(d.district)]));
    return [...seen].map(([slug, label]) => ({ slug, label })).sort((a, b) => a.label.localeCompare(b.label, this.i18n.lang()));
  });
  readonly nearlyFull = computed(() => (this.data()?.dams ?? []).filter((d) => pct(d) >= 90).length);
  readonly sources = computed(() => {
    const d = this.data();
    return d ? [{ label: this.i18n.t('Daily dam report, TN-SMART, Government of Tamil Nadu'), href: d.sourceUrl }] : [];
  });

  ngOnInit(): void {
    this.meta.set({
      title: this.i18n.t('Dam water levels in Tamil Nadu today: Mettur, Vaigai and 87 more'),
      description: this.i18n.t('Today’s water level and storage in 89 dams and lakes of Tamil Nadu, from the Government’s daily report, with the change since yesterday and last year.'),
      url: '/dams',
    });
    this.load();
  }

  load(): void {
    this.state.set('loading');
    this.areas.dams().pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: (d) => { this.data.set(d); this.state.set('ready'); },
      error: () => this.state.set('error'),
    });
  }
}
