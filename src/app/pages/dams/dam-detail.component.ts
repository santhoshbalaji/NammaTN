import { ChangeDetectionStrategy, Component, DestroyRef, OnInit, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { LucideMapPin, LucideMessageCircle, LucideWaves } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import type { EChartsOption } from 'echarts';
import type { DamDetail } from '../../core/areas/area.models';
import { AreaService } from '../../core/areas/area.service';
import { MetaService } from '../../core/meta/meta.service';
import { damMeta } from '../../core/meta/page-meta';
import { ThemeService } from '../../core/theme/theme.service';
import { clearTokenColorCache, tokenColor } from '../../core/theme/token-color';
import { DamBarComponent } from '../../shared/area/dam-bar.component';
import { FollowDistrictComponent } from '../../shared/area/follow-district.component';
import { injectAreaI18n } from '../../shared/area/area.i18n';
import { byStorage, changeText, dayText, levelText, localText, mcft, pctText, readsZero } from '../../shared/area/dam-text';
import { EchartComponent } from '../../shared/charts/echart.component';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { BreadcrumbComponent } from '../../ui/detail/breadcrumb.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { whatsappUrl } from '../visit/visit-format';
import { yearSeries } from './dam-years';

/** `/dams/:slug` — one dam: its level today, a year of readings, and the other dams of its district. */
@Component({
  selector: 'app-dam-detail',
  imports: [
    RouterLink, AsyncComponent, SourceNoteComponent, BreadcrumbComponent, DetailPageComponent, ListCardComponent, NoticeComponent, PageHeaderComponent, PanelComponent,
    DamBarComponent, FollowDistrictComponent, EchartComponent, HlmButton, HlmCard, LucideMapPin, LucideMessageCircle, LucideWaves,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-detail-page [fallbackTitle]="state() === 'ready' ? '' : i18n.t('Dam levels today')">
      <ui-breadcrumb [items]="[{ label: i18n.t('Dam levels today'), link: '/dams' }, { label: name() }]" />
      <ui-async class="dt-content" [state]="state()" skeleton="cards" [skeletonRows]="3" [emptyText]="i18n.t('We have no dam at this address.')" (retry)="load(slug)">
        <a emptyActions hlmBtn variant="outline" size="sm" routerLink="/dams">{{ i18n.t('See all dams') }}</a>
        @if (data(); as d) {
          <ui-page-header class="dt-head" [title]="i18n.tf('{dam} water level today', { dam: name() })" [subtitle]="i18n.lang() === 'ta' ? '' : d.dam.name.ta">
            <p meta class="dt-meta">
              <span><svg lucideMapPin aria-hidden="true"></svg><a [routerLink]="['/districts', d.dam.districtSlug]">{{ i18n.tf('{name} district', { name: text(d.dam.district) }) }}</a></span>
              <span><svg lucideWaves aria-hidden="true"></svg>{{ i18n.tf('{river} basin', { river: text(d.dam.riverName) }) }}</span>
            </p>
            <a actions hlmBtn variant="outline" size="sm" class="dt-link" [href]="share()" target="_blank" rel="noopener noreferrer">
              <svg lucideMessageCircle class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Send on WhatsApp') }}
            </a>
            <app-follow-district actions class="dt-link" [district]="{ slug: d.dam.districtSlug, name: d.dam.district.en }" />
          </ui-page-header>

          <div class="dt-body">
            <div class="dt-main">
              <section hlmCard class="lead" aria-labelledby="dam-now">
                @if (d.dam.level; as l) {
                  <h2 id="dam-now">{{ i18n.tf('Level on {day}', { day: dayText(l.day, i18n) }) }}</h2>
                  <p class="answer">{{ levelText(d.dam, i18n) }}</p>
                  @if (changeText(d.dam, i18n); as c) { <p>{{ c }}</p> }
                  <div class="fill"><app-dam-bar [pct]="l.pct" [label]="name() + ' ' + pctText(l.pct)" /><strong>{{ i18n.tf('{pct} full', { pct: pctText(l.pct) }) }}</strong></div>
                  <dl>
                    <div><dt>{{ i18n.t('Water held') }}</dt><dd>{{ mcft(l.storageMcft, i18n) }}</dd></div>
                    <div><dt>{{ i18n.t('Capacity') }}</dt><dd>{{ mcft(l.capacityMcft, i18n) }}</dd></div>
                    @if (l.lastYear !== undefined) { <div><dt>{{ i18n.t('Same day last year') }}</dt><dd>{{ i18n.tf('{pct} full', { pct: pctText(l.lastYear) }) }}</dd></div> }
                  </dl>
                  @if (zero()) { <ui-notice tone="muted">{{ i18n.t('The report gives zero. The dam may be dry, or its level may not have been sent.') }}</ui-notice> }
                  @if (l.day !== d.today) { <ui-notice tone="muted">{{ i18n.tf('This is the newest reading we have, from {day}.', { day: dayText(l.day, i18n) }) }}</ui-notice> }
                } @else {
                  <h2 id="dam-now">{{ i18n.t('No reading this week') }}</h2>
                  <p>{{ i18n.t('The daily report has left this dam out for a week or more.') }}</p>
                }
                @if (d.dam.kerala) { <p>{{ i18n.t('This dam stands in Kerala and is run by Tamil Nadu.') }}</p> }
              </section>

              @if (d.history.length > 1) {
                <ui-panel [title]="i18n.t('How full it was, year by year')" [level]="2" [description]="i18n.t('Percent of the capacity on each day the Government published a report.')">
                  <app-echart [option]="chart()" height="18rem" [ariaLabel]="chartLabel()" />
                </ui-panel>
              }
            </div>

            <aside class="dt-rail">
              @if (nearby().length) {
                <ui-panel [title]="i18n.tf('Other dams in {name}', { name: text(d.dam.district) })" [level]="2">
                  <ul class="dt-list">
                    @for (x of nearby(); track x.slug) {
                      <li><ui-list-card dense chevron [title]="text(x.name)" [link]="['/dams', x.slug]" [level]="3">
                        <ng-container meta><span>{{ levelText(x, i18n) }}</span>@if (x.level; as l) { <span>{{ i18n.tf('{pct} full', { pct: pctText(l.pct) }) }}</span> }</ng-container>
                      </ui-list-card></li>
                    }
                  </ul>
                </ui-panel>
              }
              <ui-panel [title]="i18n.t('Where this comes from')" [level]="2">
                <ui-source-note compact [asOf]="d.dam.level?.day" [asOfLabel]="i18n.t('Dam report of')" [sources]="sources()"
                  [coverage]="i18n.t('NammaTN is independent of the Government and gives no flood warnings. Follow the Collector and the disaster helpline 1070.')" />
              </ui-panel>
            </aside>
          </div>
        }
      </ui-async>
    </ui-detail-page>
  `,
  styles: [`
    :host { display: block; }
    /* Unlayered: beats the helm card recipe. */
    .lead { display: flex; flex-direction: column; gap: var(--ds-space-xs); padding: var(--ds-space-md) var(--ds-space-lg); border-radius: var(--ds-radius-lg); box-shadow: var(--ds-shadow-xs); overflow: visible; }
    @media (max-width: 560px) { .lead { padding: var(--ds-space-md); } }
    .lead h2 { margin: 0; font-size: var(--ds-text-label); font-weight: var(--ds-text-label-weight); color: var(--text-secondary); }
    .lead p { margin: 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .lead .answer { font-size: var(--ds-text-page-title); font-weight: 750; line-height: 1.2; color: var(--text-primary); }
    .fill { display: flex; align-items: center; gap: var(--ds-space-sm); margin: var(--ds-space-2xs) 0; }
    .fill app-dam-bar { flex: 1; }
    .fill strong { font-size: var(--ds-text-body); color: var(--text-primary); }
    dl { margin: 0; display: grid; gap: 0.3rem; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); }
    dl div { display: grid; grid-template-columns: minmax(0, min(45%, 12rem)) minmax(0, 1fr); gap: var(--ds-space-sm); }
    dt { color: var(--text-secondary); }
    dd { margin: 0; font-weight: 600; color: var(--text-primary); }
    .dt-meta a { color: inherit; }
  `],
})
export class DamDetailComponent implements OnInit {
  private readonly areas = inject(AreaService);
  private readonly meta = inject(MetaService);
  private readonly theme = inject(ThemeService);
  private readonly route = inject(ActivatedRoute);
  private readonly destroyRef = inject(DestroyRef);
  readonly i18n = injectAreaI18n();
  readonly levelText = levelText;
  readonly changeText = changeText;
  readonly pctText = pctText;
  readonly dayText = dayText;
  readonly mcft = mcft;
  readonly text = (t: { en: string; ta: string }) => localText(t, this.i18n);

  slug = '';
  readonly state = signal<AsyncState>('loading');
  readonly data = signal<DamDetail | null>(null);
  readonly name = computed(() => { const d = this.data(); return d ? this.text(d.dam.name) : ''; });
  readonly zero = computed(() => { const d = this.data(); return !!d && readsZero(d.dam); });
  readonly nearby = computed(() => [...(this.data()?.nearby ?? [])].sort(byStorage).slice(0, 8));
  readonly sources = computed(() => {
    const url = this.data()?.sourceUrl;
    return url ? [{ label: this.i18n.t('Daily dam report, TN-SMART, Government of Tamil Nadu'), href: url }] : [];
  });
  readonly share = computed(() => {
    const d = this.data()?.dam;
    if (!d) return '';
    const l = d.level;
    const lines = l
      ? [`${this.name()}: ${levelText(d, this.i18n)} (${this.i18n.tf('{pct} full', { pct: pctText(l.pct) })})`, `${dayText(l.day, this.i18n)}. ${changeText(d, this.i18n)}`.trim()]
      : [this.name()];
    return whatsappUrl(lines, `/dams/${d.slug}`, this.i18n.lang());
  });

  private readonly years = computed(() => yearSeries(this.data()?.history ?? [], this.data()?.dam.level?.capacityMcft ?? 0));
  readonly chartLabel = computed(() => {
    const l = this.data()?.dam.level;
    return this.i18n.tf('Line chart of how full {dam} was on each day of {years}. Now {pct}.', {
      dam: this.name(), years: this.years().map((y) => y.year).join(', '), pct: l ? pctText(l.pct) : '—',
    });
  });
  readonly chart = computed<EChartsOption>(() => {
    this.theme.resolved(); // redraw in the other theme's colours
    clearTokenColorCache();
    const muted = tokenColor('--text-muted');
    const line = tokenColor('--border-default');
    const years = this.years();
    const locale = this.i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN';
    const day = (v: number, o: Intl.DateTimeFormatOptions) => new Intl.DateTimeFormat(locale, { ...o, timeZone: 'UTC' }).format(v);
    return {
      tooltip: {
        trigger: 'axis',
        axisPointer: { label: { formatter: (p) => day(Number(p.value), { day: 'numeric', month: 'long' }) } },
        valueFormatter: (v) => (typeof v === 'number' ? `${v.toFixed(1)}%` : '—'),
      },
      legend: { top: 0, right: 0, textStyle: { color: muted, fontSize: 12 }, itemWidth: 14, itemHeight: 8 },
      grid: { left: 8, right: 16, top: 32, bottom: 8, outerBoundsMode: 'same', outerBoundsContain: 'axisLabel' },
      xAxis: {
        type: 'time', min: Date.UTC(2024, 0, 1), max: Date.UTC(2024, 11, 31),
        axisLine: { lineStyle: { color: line } }, axisTick: { show: false }, splitLine: { show: false },
        axisLabel: { color: muted, fontSize: 11, hideOverlap: true, formatter: (v: number) => day(v, { month: 'short' }) },
      },
      yAxis: {
        type: 'value', min: 0, max: (v) => Math.max(100, Math.ceil(v.max)),
        splitLine: { lineStyle: { color: line, type: 'dashed' } }, axisLabel: { color: muted, fontSize: 11, formatter: '{value}%' },
      },
      series: years.map((y, i) => {
        const now = i === years.length - 1;
        const color = now ? tokenColor('--status-reported-fg') : i === years.length - 2 ? tokenColor('--text-secondary') : tokenColor('--text-muted');
        return {
          type: 'line' as const, name: String(y.year), data: y.points, showSymbol: false, connectNulls: false,
          lineStyle: { color, width: now ? 3 : 1.5, type: now ? ('solid' as const) : ('dashed' as const) }, itemStyle: { color },
        };
      }),
    };
  });

  ngOnInit(): void {
    this.route.paramMap.pipe(takeUntilDestroyed(this.destroyRef)).subscribe((p) => this.load(p.get('slug') ?? ''));
  }

  load(slug: string): void {
    this.slug = slug;
    this.state.set('loading');
    this.areas.dam(slug).pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: (d) => { this.data.set(d); this.state.set('ready'); this.meta.set(damMeta(d.dam, this.i18n)); },
      error: (e) => {
        if (e?.status === 404) { this.state.set('empty'); this.meta.noindex(); }
        else this.state.set('error');
      },
    });
  }
}
