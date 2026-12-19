import { ChangeDetectionStrategy, ChangeDetectorRef, Component, OnInit, computed, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { catchError, forkJoin, of } from 'rxjs';
import { LucideChevronRight, LucideTriangleAlert } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { EnergyPortalService } from '../energy-portal/energy-portal.service';
import type { EnergyOverview, EnergyStats, GenerationStation, SubstationPoint } from '../energy-portal/energy-portal.models';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { TabNavComponent, type UiTab } from '../../ui/dashboard/tab-nav.component';
import { urlListState } from '../../ui/list-query';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import {
  EnergyAreaComponent, EnergyCapacityComponent, EnergyCompareComponent, EnergyOverviewComponent,
  EnergyServicesComponent, EnergySourcesComponent, EnergySupplyComponent,
} from './energy-sections.component';
import { ENERGY_TA } from './energy.i18n';

type EnergyTab = 'overview' | 'supply' | 'capacity' | 'compare' | 'area' | 'services' | 'sources';
const TABS: readonly EnergyTab[] = ['overview', 'supply', 'capacity', 'compare', 'area', 'services', 'sources'];

/**
 * Public power-sector page (/energy) on `ui-dashboard-page`: official,
 * self-refreshing statistics (Grid-India daily supply, CEA monthly capacity,
 * MNRE renewables, PFC utility performance) explained in plain words, the
 * TNPDCL services a citizen actually needs, the power map, and the route to
 * report a power problem. One URL state: `?view=&measure=&district=`.
 */
@Component({
  selector: 'app-energy',
  imports: [
    RouterLink, HlmButton, LucideTriangleAlert, LucideChevronRight, DashboardPageComponent, PageHeaderComponent, SourceNoteComponent,
    TabNavComponent, AsyncComponent, NoticeComponent, EnergyOverviewComponent, EnergySupplyComponent, EnergyCapacityComponent,
    EnergyCompareComponent, EnergyAreaComponent, EnergyServicesComponent, EnergySourcesComponent,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head"
        [title]="i18n.t('Power & energy')"
        [subtitle]="i18n.lang() === 'ta' ? '' : 'மின்சாரம் & ஆற்றல்'"
        [description]="i18n.t('How much power Tamil Nadu uses and makes, where it comes from, and where to get help. Every figure shows its date and links to its official source.')">
        @if (freshness(); as f) {
          <ui-source-note meta [asOf]="f" [asOfLabel]="i18n.t('Grid figures as of')" [sources]="[{ label: i18n.t('Grid-India · CEA · MNRE · PFC') }]" />
        }
        <a actions hlmBtn size="sm" class="db-primary" routerLink="/report" [queryParams]="{ category: 'electricity' }">
          <svg lucideTriangleAlert class="h-4 w-4" aria-hidden="true"></svg>
          {{ i18n.t('Report a power problem') }}
        </a>
      </ui-page-header>

      <ui-tab-nav class="db-tabs" [tabs]="tabNav()" [active]="tab()" queryParamsHandling="merge" [ariaLabel]="i18n.t('Power & energy sections')" />

      <!-- ui-async only for loading/error: projected content would be created
           before ui-async attaches it, and Leaflet would measure a 0×0 map. -->
      @if (state() !== 'ready') {
        <ui-async [state]="state()" skeleton="cards" [skeletonRows]="4" [errorText]="error()" (retry)="load()" />
      } @else if (stats(); as s) {
        <div class="db-body">
          @switch (tab()) {
            @case ('supply') { <app-energy-supply [stats]="s" /> }
            @case ('capacity') { <app-energy-capacity [stats]="s" [stations]="stations()" /> }
            @case ('compare') { <app-energy-compare [stats]="s" [measure]="list.get('measure')" (measureChange)="list.setFilters({ measure: $event })" /> }
            @case ('area') {
              <app-energy-area [stations]="stations()" [substations]="substations()" [district]="list.get('district')" (districtChange)="list.setFilters({ district: $event })" />
            }
            @case ('services') { <app-energy-services /> }
            @case ('sources') { <app-energy-sources [stats]="s" /> }
            @default { <app-energy-overview [stats]="s" /> }
          }

          @if (tab() === 'overview' || tab() === 'area') {
            <ui-notice tone="brand" [title]="i18n.t('Track power & streetlight complaints')">
              {{ i18n.tf('{n} open reports on NammaTN are with the Energy Department.', { n: overview()?.openComplaints ?? 0 }) }}
              <a actions hlmBtn variant="outline" size="sm" routerLink="/issues" [queryParams]="{ department: 'energy' }">{{ i18n.t('View the feed') }}</a>
              <a actions hlmBtn size="sm" routerLink="/report" [queryParams]="{ category: 'electricity' }">{{ i18n.t('Report a problem') }}</a>
            </ui-notice>
          }

          <nav class="db-related" [attr.aria-label]="i18n.t('Related')">
            <a hlmBtn variant="link" size="sm" routerLink="/departments/energy">{{ i18n.t('Leadership & officers') }} <svg lucideChevronRight class="h-4 w-4" aria-hidden="true"></svg></a>
            <a hlmBtn variant="link" size="sm" routerLink="/budget/departments">{{ i18n.t('Budget & allocations') }} <svg lucideChevronRight class="h-4 w-4" aria-hidden="true"></svg></a>
          </nav>
        </div>
      }
    </ui-dashboard-page>
  `,
})
export class EnergyComponent implements OnInit {
  private readonly energy = inject(EnergyPortalService);
  private readonly cdr = inject(ChangeDetectorRef);
  readonly i18n = injectDashboardI18n();

  readonly list = urlListState({ view: 'overview', measure: '', district: '' });
  readonly stats = signal<EnergyStats | null>(null);
  readonly overview = signal<EnergyOverview | null>(null);
  readonly stations = signal<GenerationStation[]>([]);
  readonly substations = signal<SubstationPoint[]>([]);
  readonly loading = signal(true);
  readonly error = signal('');

  readonly state = computed<AsyncState>(() => (this.loading() ? 'loading' : this.error() ? 'error' : 'ready'));
  readonly tab = computed<EnergyTab>(() => {
    const v = this.list.get('view') as EnergyTab;
    return TABS.includes(v) ? v : 'overview';
  });

  private readonly tabLabels: Record<EnergyTab, [string, string]> = {
    overview: ['Overview', 'கண்ணோட்டம்'],
    supply: ['Supply & demand', 'வழங்கல் & தேவை'],
    capacity: ['Capacity', 'நிறுவு திறன்'],
    compare: ['Compare states', 'மாநில ஒப்பீடு'],
    area: ['Your area', 'உங்கள் பகுதி'],
    services: ['Services & help', 'சேவைகள் & உதவி'],
    sources: ['Sources', 'ஆதாரங்கள்'],
  };
  readonly tabNav = computed<UiTab[]>(() => TABS.map((key) => ({
    key,
    label: this.tabLabels[key][this.i18n.lang() === 'ta' ? 1 : 0],
    // `measure` belongs to Compare and `district` to Your area; keep each only there.
    queryParams: {
      view: key === 'overview' ? null : key,
      measure: key === 'compare' ? this.list.get('measure') || null : null,
      district: key === 'area' ? this.list.get('district') || null : null,
    },
  })));

  /** The newest daily date (or the capacity date), for the header note. */
  readonly freshness = computed(() => this.stats()?.daily.points.at(-1)?.date ?? this.stats()?.capacity?.asOf ?? null);

  constructor() {
    this.i18n.extend(ENERGY_TA);
  }

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.error.set('');
    forkJoin({
      stats: this.energy.stats(),
      overview: this.energy.overview().pipe(catchError(() => of(null))),
      stations: this.energy.generation().pipe(catchError(() => of([] as GenerationStation[]))),
      subs: this.energy.substationPoints().pipe(catchError(() => of([] as SubstationPoint[]))),
    }).subscribe({
      next: ({ stats, overview, stations, subs }) => {
        this.stats.set(stats);
        this.overview.set(overview);
        this.stations.set([...stations].sort((a, b) => (b.installedMw ?? 0) - (a.installedMw ?? 0)));
        this.substations.set(subs);
        this.loading.set(false);
        this.cdr.markForCheck();
      },
      error: () => {
        this.error.set(this.i18n.t('Could not load the energy overview. Please try again.'));
        this.loading.set(false);
        this.cdr.markForCheck();
      },
    });
  }
}
