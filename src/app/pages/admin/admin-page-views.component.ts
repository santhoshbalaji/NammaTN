import { HttpClient } from '@angular/common/http';
import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { HlmButton } from '@spartan-ng/helm/button';
import { environment } from '../../../environments/environment';
import type { PageCount, PageDay, PageReport, VisitCount } from '../../core/api/generated/models';
import { BarListComponent, type BarListRow } from '../../shared/charts/bar-list.component';
import { MonthTrendComponent, type MonthTrendSeries } from '../../shared/charts/month-trend.component';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { injectAdminI18n } from './admin.i18n';

/** Sections by first path segment. An unlisted one shows its address. */
const SECTIONS: Readonly<Record<string, string>> = {
  '/': 'Home', '/welcome': 'Welcome page', '/police': 'Police', '/issues': 'Citizen issues', '/report': 'Report an issue',
  '/districts': 'Districts', '/tamil-nadu': 'District list and map', '/departments': 'Departments', '/government': 'Government',
  '/assemblies': 'Assembly constituencies', '/hospitals': 'Hospitals', '/heritage': 'Heritage', '/visit': 'Visit Tamil Nadu',
  '/my-ward': 'Who runs my ward', '/my-area': 'My Area', '/dams': 'Dam levels', '/jobs': 'Government jobs', '/exams': 'Which jobs suit me', '/benefits': 'Benefits finder', '/budget': 'Budget',
  '/announcements': 'Commitments & delivery', '/makkal-arangam': 'Makkal Arangam', '/water-resources': 'Water bodies & dams',
  '/roads': 'Roads & highways', '/natural-resources': 'Mines & minerals', '/energy': 'Power & energy',
  '/industries': 'Industries', '/workforce': 'Government workforce', '/explore': 'Explore', '/open-data': 'Open Data',
  '/about': 'About', '/privacy': 'Privacy', '/profile': 'Profile', '/login': 'Sign in', '/feedback': 'Feedback',
  '/notifications': 'Notifications', '/contributions': 'My contributions',
};

const SOURCES: Readonly<Record<string, string>> = {
  search: 'Search engines', ai: 'AI assistants', social: 'Social media and chat apps', other: 'Other websites',
  direct: 'Typed in, saved or not known',
};
const DEVICES: Readonly<Record<string, string>> = { phone: 'Mobile phone', tablet: 'Tablet', computer: 'Computer' };

/** A whole-number percentage, or null when there is nothing to divide by. */
export const percent = (part: number, all: number): number | null => (all ? Math.round((part / all) * 100) : null);

/** What visitors look at: totals by page, section, source and device. */
@Component({
  selector: 'app-admin-page-views',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [RouterLink, HlmButton, AsyncComponent, BarListComponent, DataTableCellDirective, DataTableComponent, FilterChipsComponent, MonthTrendComponent, PanelComponent, StatTileComponent],
  host: { class: 'db-body' },
  template: `
    <ui-filter-chips [options]="periods()" [value]="days()" (valueChange)="pick($event)" [ariaLabel]="i18n.t('Period')" />
    <ui-async [state]="state()" [skeletonRows]="6" [errorText]="i18n.t('Could not load the page views.')"
      [emptyText]="i18n.t('No page views counted yet.')" (retry)="load()">
      @if (report(); as r) {
        <div class="db-body">
          <div class="db-kpis">
            <ui-stat-tile wrap [value]="num(r.weekUnique)" [label]="i18n.t('Different visitors this week')" [hint]="i18n.t('Since Monday')" />
            <ui-stat-tile wrap [value]="num(r.monthUnique)" [label]="i18n.t('Different visitors this month')" [hint]="i18n.t('Since the 1st')" />
            <ui-stat-tile wrap [value]="num(r.views)" [label]="i18n.t('Page views')" />
            <ui-stat-tile wrap [value]="share(notPolice(), r.views)" [label]="i18n.t('Views outside the police pages')" />
            <ui-stat-tile wrap [value]="share(r.tamil, r.views)" [label]="i18n.t('Views in Tamil')" />
            @if (follows(); as f) {
              <ui-stat-tile wrap [value]="num(f.people)" [label]="i18n.t('People following a district')"
                [hint]="i18n.t('{n} with alerts on').replace('{n}', num(f.alerts))" />
            }
          </div>
          @if (trend()[0].points.length > 1) {
            <ui-panel [level]="2" [title]="i18n.t('Day by day')" [description]="i18n.t('Up to yesterday')">
              <app-month-trend [series]="trend()" [label]="i18n.t('Day by day')" />
            </ui-panel>
          }
          <ui-panel [level]="2" [title]="i18n.t('Public and signed-in visitors')"
            [description]="i18n.t('Signed in means they were already signed in when a visit began that day. Who they were is not recorded.')">
            <ui-data-table [columns]="accountColumns()" [rows]="accountDays()" [rowKey]="byDay" [pageSize]="10" [pageSizes]="[10, 25, 50]"
              [caption]="i18n.t('Public and signed-in visitors')" [emptyText]="i18n.t('Counted from 24 December 2026.')" />
          </ui-panel>
          <div class="db-grid">
            <ui-panel [level]="2" [title]="i18n.t('Where visits came from')"><app-bar-list [rows]="sources()" /></ui-panel>
            <ui-panel [level]="2" [title]="i18n.t('Devices')"><app-bar-list [rows]="devices()" /></ui-panel>
          </div>
          <ui-panel [level]="2" [title]="i18n.t('By section')">
            <ui-data-table [columns]="sectionColumns()" [rows]="r.sections" [rowKey]="byPath" [pageSize]="10" [pageSizes]="[10, 25, 50]" [caption]="i18n.t('By section')" />
          </ui-panel>
          <ui-panel [level]="2" [title]="i18n.t('Most viewed pages')" [description]="i18n.t('Visitors are counted once a day for each page. Visits started here means it was the first page they opened.')">
            <ui-data-table [columns]="pageColumns()" [rows]="r.pages" [rowKey]="byPath" [pageSize]="25" [pageSizes]="[25, 50, 100]" [caption]="i18n.t('Most viewed pages')">
              <ng-template uiCell="path" let-row><a hlmBtn variant="link" size="sm" class="h-auto p-0" [routerLink]="row.path">{{ row.path }}</a></ng-template>
            </ui-data-table>
          </ui-panel>
        </div>
      }
    </ui-async>
  `,
})
export class AdminPageViewsComponent {
  readonly i18n = injectAdminI18n();
  private readonly http = inject(HttpClient);

  readonly days = signal('28');
  readonly report = signal<PageReport | null>(null);
  readonly follows = signal<{ people: number; alerts: number } | null>(null);
  readonly state = signal<AsyncState>('loading');
  readonly byDay = (d: PageDay): string => d.day;
  readonly byPath = (p: PageCount): string => p.path;

  readonly periods = computed<FilterChipOption[]>(() => [
    { value: '7', label: this.i18n.t('7 days') },
    { value: '28', label: this.i18n.t('28 days') },
    { value: '90', label: this.i18n.t('90 days') },
    { value: '365', label: this.i18n.t('A year') },
  ]);
  readonly notPolice = computed(() => {
    const r = this.report();
    return r ? r.views - (r.sections.find((s) => s.path === '/police')?.views ?? 0) : 0;
  });
  /** Without today, whose count is not finished and would look like a fall. */
  private readonly fullDays = computed(() => {
    const today = this.today();
    return (this.report()?.daily ?? []).filter((d) => d.day < today);
  });
  readonly trend = computed<MonthTrendSeries[]>(() => {
    const daily = this.fullDays();
    const line = (label: string, colorVar: string, count: (d: PageReport['daily'][number]) => number) =>
      ({ label, colorVar, points: daily.map((d) => ({ month: this.day(d.day), count: count(d) })) });
    return [
      line(this.i18n.t('Page views'), '--brand', (d) => d.views),
      line(this.i18n.t('Visitors'), '--text-secondary', (d) => d.visitors),
    ];
  });
  /** Days that say who was signed in, newest first; today is not finished. */
  readonly accountDays = computed(() => (this.report()?.daily ?? []).filter((d) => d.signedIn != null).reverse());
  readonly accountColumns = computed<DataTableColumn<PageDay>[]>(() => [
    { key: 'day', header: this.i18n.t('Day'), value: (d) => (d.day === this.today() ? this.i18n.t('Today so far') : this.day(d.day)) },
    { key: 'public', header: this.i18n.t('Public visitors'), align: 'end', value: (d) => this.num(Math.max(0, d.visitors - (d.signedIn ?? 0))) },
    { key: 'signedIn', header: this.i18n.t('Signed-in visitors'), align: 'end', value: (d) => this.num(d.signedIn ?? 0) },
    { key: 'share', header: this.i18n.t('Signed-in share'), align: 'end', value: (d) => this.share(d.signedIn ?? 0, d.visitors) },
  ]);
  readonly sources = computed(() => this.bars(this.report()?.sources, SOURCES));
  readonly devices = computed(() => this.bars(this.report()?.devices, DEVICES));

  private readonly counts = computed<DataTableColumn<PageCount>[]>(() => [
    { key: 'views', header: this.i18n.t('Views'), align: 'end', sortable: true },
    { key: 'visitors', header: this.i18n.t('Visitors'), align: 'end', sortable: true },
    { key: 'entries', header: this.i18n.t('Visits started here'), align: 'end', sortable: true },
    { key: 'tamil', header: this.i18n.t('In Tamil'), align: 'end', value: (p) => this.share(p.tamil, p.views) },
  ]);
  readonly sectionColumns = computed<DataTableColumn<PageCount>[]>(() => [
    { key: 'path', header: this.i18n.t('Section'), value: (p) => (SECTIONS[p.path] ? this.i18n.t(SECTIONS[p.path]) : p.path) },
    { key: 'share', header: this.i18n.t('Share of views'), align: 'end', value: (p) => this.share(p.views, this.report()?.views ?? 0) },
    ...this.counts(),
  ]);
  readonly pageColumns = computed<DataTableColumn<PageCount>[]>(() => [{ key: 'path', header: this.i18n.t('Page') }, ...this.counts()]);

  constructor() {
    this.load();
    this.http.get<{ people: number; alerts: number }>(`${environment.apiUrl}/admin/area-follows`)
      .subscribe({ next: (f) => this.follows.set(f), error: () => {} });
  }

  pick(days: string | string[] | null): void {
    if (typeof days !== 'string' || days === this.days()) return;
    this.days.set(days);
    this.load();
  }

  load(): void {
    const days = this.days();
    this.state.set('loading');
    this.http.get<PageReport>(`${environment.apiUrl}/admin/page-views`, { params: { days } }).subscribe({
      next: (r) => {
        if (days !== this.days()) return; // another period was picked meanwhile
        this.report.set(r);
        this.state.set(r.views ? 'ready' : 'empty');
      },
      error: () => { if (days === this.days()) this.state.set('error'); },
    });
  }

  num(n: number): string {
    return new Intl.NumberFormat('en-IN').format(n);
  }

  share(part: number, all: number): string {
    const p = percent(part, all);
    return p === null ? '—' : `${p}%`;
  }

  private today(): string {
    return new Date().toLocaleDateString('en-CA', { timeZone: 'Asia/Kolkata' });
  }

  private day(iso: string): string {
    return new Date(`${iso}T00:00:00Z`).toLocaleDateString(this.i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN', { day: 'numeric', month: 'short', timeZone: 'UTC' });
  }

  private bars(rows: VisitCount[] | undefined, names: Readonly<Record<string, string>>): BarListRow[] {
    return (rows ?? []).map((r) => ({ label: this.i18n.t(names[r.name] ?? r.name), count: r.visits }));
  }
}
