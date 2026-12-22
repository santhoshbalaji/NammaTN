import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { DatePipe, DecimalPipe, NgTemplateOutlet } from '@angular/common';
import { toSignal } from '@angular/core/rxjs-interop';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { map } from 'rxjs';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { MetaService } from '../../core/meta/meta.service';
import { policeStructureMeta } from '../../core/meta/page-meta';
import type { PoliceOrgSubDivision, PoliceOrgUnit, PoliceRankStrength, PoliceStructure } from '../../core/police/police.models';
import { PoliceService } from '../../core/police/police.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { TabNavComponent, type UiTab } from '../../ui/dashboard/tab-nav.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { DisplayCasePipe, displayCase } from '../../ui/display-text';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { TreeComponent, TreeRowDirective, type UiTreeNode } from '../../ui/tree.component';
import { injectPoliceStructureI18n, policeGroupLabel, policeKindLabel } from './police-structure.i18n';

/** A tree row: a unit, or one sub-division of a district (`sub`, with the district's own fields). */
type TreeUnit = PoliceOrgUnit & { sub?: PoliceOrgSubDivision };

type View = 'territorial' | 'commissionerates' | 'wings' | 'ranks';
const VIEWS: readonly View[] = ['territorial', 'commissionerates', 'wings', 'ranks'];

/**
 * /police/structure — how Tamil Nadu Police is organised, from the Home
 * Department's Police Policy Note 2026-27 (data to 31 Jul 2026), on
 * `ui-dashboard-page`: header + source note, KPI strip, URL tabs (?view=):
 * Territorial (State HQ → 4 zones → 11 ranges → 37 police districts →
 * sub-divisions, a disclosure tree), Commissionerates (9, with the published internals of
 * Greater Chennai, Tambaram and Avadi), Wings & specialised units (Chart II
 * groups) and Ranks & strength (sanctioned posts by rank). Every node links to
 * its page (/police/structure/:slug); the current head shows only when the
 * official portal data has a plausible holder, with its as-of date.
 */
@Component({
  selector: 'app-police-structure',
  imports: [
    RouterLink, DatePipe, DecimalPipe, NgTemplateOutlet, HlmBadge, HlmButton, DisplayCasePipe, AsyncComponent, DashboardPageComponent,
    SourceNoteComponent, TabNavComponent, DataTableComponent, DataTableCellDirective, PageHeaderComponent, PanelComponent,
    StatTileComponent, TreeComponent, TreeRowDirective,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [title]="i18n.t('How Tamil Nadu Police is organised')"
        [description]="i18n.t('The official structure of Tamil Nadu Police: who heads what, from the State headquarters down to each police district, with the sanctioned strength by rank.')">
        <ui-source-note meta [asOfLabel]="i18n.t('Data to')" [asOf]="data()?.source?.dataTo ?? '2026-07-31'"
          [sources]="[{ label: i18n.t('Police Policy Note 2026-27, Home Department'), href: data()?.source?.url ?? sourceUrl }]"
          [coverage]="i18n.t('Structure, ranks and counts as published in the note. Officer names come from police.tn.gov.in and show only where the portal lists a plausible holder.')" />
        <a actions hlmBtn variant="outline" size="sm" class="db-link" routerLink="/government/police">{{ i18n.t('Police directory') }}</a>
        <a actions hlmBtn variant="outline" size="sm" class="db-link" routerLink="/police/stations">{{ i18n.t('Find your police station') }}</a>
      </ui-page-header>

      <ui-tab-nav class="db-tabs" [tabs]="tabs()" [active]="view()" [ariaLabel]="i18n.t('Police structure views')" />

      <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('Police structure in numbers')">
        <ui-stat-tile role="listitem" wrap [loading]="!data()" [value]="data()?.strengthTotal | number" [label]="i18n.t('Sanctioned strength')" />
        <ui-stat-tile role="listitem" wrap [loading]="!data()" [value]="count('zones')" [label]="i18n.t('Zones (IGP)')" />
        <ui-stat-tile role="listitem" wrap [loading]="!data()" [value]="count('ranges')" [label]="i18n.t('Ranges (DIG)')" />
        <ui-stat-tile role="listitem" wrap [loading]="!data()" [value]="count('police_districts')" [label]="i18n.t('Police districts (SP)')" />
        <ui-stat-tile role="listitem" wrap [loading]="!data()" [value]="count('commissionerates')" [label]="i18n.t('Commissionerates')" />
        <ui-stat-tile role="listitem" wrap [loading]="!data()" [value]="data()?.stationsTotal | number" [label]="i18n.t('Police stations')" />
      </div>

      <ui-async [state]="state()" [skeletonRows]="6" [errorText]="i18n.t('Could not load the police structure.')">
        @if (data(); as d) {
          @switch (view()) {
            @case ('territorial') {
              <p class="db-lead"><strong>{{ i18n.t('Territorial command.') }}</strong>
                {{ i18n.t('The State is divided into 4 zones under Inspectors General, 11 ranges under Deputy Inspectors General and 37 police districts under Superintendents of Police; 277 police sub-divisions (ASP/DSP) sit between districts and stations.') }}</p>

              <ui-panel [level]="2" [title]="i18n.t('Police stations by type')">
                <div class="db-kpis ps-types" role="list">
                  @for (s of d.stations; track s.key) {
                    <ui-stat-tile role="listitem" wrap [value]="s.count | number" [label]="i18n.t(s.label)" />
                  }
                </div>
                <ui-source-note foot compact [sources]="[{ label: i18n.t('Police Policy Note 2026-27') + ', ' + i18n.t('page') + ' 8 / 150', href: d.source.url }]"
                  [coverage]="i18n.t(d.stationsTotalNote)" />
              </ui-panel>

              <ui-panel [level]="2" [title]="i18n.t('Zones, ranges and police districts')"
                [description]="i18n.t('Open a zone to see its ranges, a range to see its districts, and a district to see its sub-divisions. Station counts are the stations on NammaTN mapped to each district.')">
                <button actions hlmBtn variant="outline" size="sm" type="button" (click)="terrTree.expandAll()">{{ i18n.t('Expand all') }}</button>
                <button actions hlmBtn variant="outline" size="sm" type="button" (click)="terrTree.collapseAll()">{{ i18n.t('Collapse all') }}</button>
                <ui-tree #terrTree [nodes]="territorialTree()" [expanded]="openZones" [ariaLabel]="i18n.t('Zones, ranges and police districts')">
                  <ng-template uiTreeRow let-n>
                    @if (n.sub; as s) {
                      <div class="ps-row">
                        <div class="ps-row-main">
                          <a class="ps-name" [routerLink]="['/police/structure', n.slug]">{{ s.name | displayCase }}</a>
                          @if (s.rankAbbr) { <span hlmBadge variant="secondary">{{ s.rankAbbr }}</span> }
                        </div>
                        <p class="ps-meta">
                          <span>{{ i18n.t('Sub-division') }}</span>
                          @if (s.officer) { <span>{{ s.officer | displayCase }}</span> } @else { <span>{{ i18n.t(s.vacant ? 'Vacant' : 'Not named') }}</span> }
                          @if (s.stationCount) { <span>{{ i18n.tf('{n} police stations', { n: s.stationCount }) }}</span> }
                        </p>
                      </div>
                    } @else {
                      <ng-container [ngTemplateOutlet]="nodeRow" [ngTemplateOutletContext]="{ $implicit: n }" />
                    }
                  </ng-template>
                </ui-tree>
                <ui-source-note foot compact [sources]="[{ label: i18n.t('Police Policy Note 2026-27') + ', ' + i18n.t('pages') + ' 5–8, ' + i18n.t('Chart I') + ' (222)', href: d.source.url }, { label: 'police.tn.gov.in', href: d.source.liveSource }]"
                  [coverage]="i18n.t('Sub-divisions, their officers and vacancies are as each district’s contact page on police.tn.gov.in lists them, so their number can differ from the note’s 277.')" />
              </ui-panel>
            }
            @case ('commissionerates') {
              <p class="db-lead"><strong>{{ i18n.t('Police commissionerates.') }}</strong>
                {{ i18n.t('Nine cities are policed by a Commissioner of Police instead of a district SP. Greater Chennai, Tambaram and Avadi are led at DGP/ADGP level; the other six at IGP/DIG level.') }}</p>
              <div class="db-grid">
                @for (c of commissionerates(); track c.slug) {
                  <ui-panel [level]="2" [title]="c.name">
                    <span actions hlmBadge variant="secondary">{{ c.headRank }}</span>
                    <ng-container [ngTemplateOutlet]="headLine" [ngTemplateOutletContext]="{ $implicit: c }" />
                    @if (c.facts.length) {
                      <dl class="ps-facts">
                        @for (f of c.facts; track f.label) {
                          <div><dt>{{ i18n.t(f.label) }}</dt><dd>{{ factValue(f.value) }}</dd></div>
                        }
                      </dl>
                    }
                    @if (postsFor(c.slug); as posts) {
                      @if (posts.length) {
                        <ul class="ps-posts" [attr.aria-label]="i18n.t('Sanctioned posts')">
                          @for (p of posts; track p.title) { <li><strong>{{ p.sanctioned }}</strong> {{ i18n.t(p.title) }}</li> }
                        </ul>
                      }
                    }
                    @if (childrenOf(c.slug); as kids) {
                      @if (kids.length) {
                        <p class="ps-sub">{{ i18n.t('Law and Order districts') }}: {{ joinNames(kids) }}</p>
                      }
                    }
                    @if (c.subDivisions?.length) {
                      <p class="ps-sub">{{ i18n.t('Sub-divisions') }} ({{ c.subDivisions.length }}): {{ subDivisionNames(c) }}</p>
                    }
                    <div class="ps-links">
                      <a hlmBtn variant="link" size="sm" [routerLink]="['/police/structure', c.slug]">{{ i18n.t('Details') }}</a>
                      @if (c.officeId) { <a hlmBtn variant="link" size="sm" [routerLink]="['/police/offices', c.officeId]">{{ i18n.t('Officers') }}</a> }
                    </div>
                    <ui-source-note foot compact [sources]="[{ label: i18n.t('Police Policy Note 2026-27') + ', ' + i18n.t('page') + ' ' + c.sourcePage, href: d.source.url }, { label: 'police.tn.gov.in', href: d.source.liveSource }]" />
                  </ui-panel>
                }
              </div>
            }
            @case ('wings') {
              <p class="db-lead"><strong>{{ i18n.t('Wings and specialised units.') }}</strong>
                {{ i18n.t('Grouped as in Chart II of the note (Units in the Police Force). Each wing shows the rank of its head as published.') }}</p>
              <div class="db-grid">
                @for (g of wingGroups(); track g.key) {
                  <ui-panel [level]="2" [title]="i18n.t(groupLabel(g.key))" [count]="g.nodes.length">
                    <ui-tree [nodes]="g.nodes" [ariaLabel]="i18n.t(groupLabel(g.key))">
                      <ng-template uiTreeRow let-n>
                        <ng-container [ngTemplateOutlet]="nodeRow" [ngTemplateOutletContext]="{ $implicit: n }" />
                      </ng-template>
                    </ui-tree>
                    <ui-source-note foot compact [sources]="[{ label: i18n.t('Police Policy Note 2026-27') + ', ' + i18n.t(g.key === 'police_hq' ? 'Chart I' : 'Chart II') + ' (' + g.page + ')', href: d.source.url }]" />
                  </ui-panel>
                }
              </div>
            }
            @case ('ranks') {
              <p class="db-lead"><strong>{{ i18n.t('Ranks and sanctioned strength.') }}</strong>
                {{ i18n.t('Sanctioned posts by rank, most senior first. The department also has 9,807 ministerial staff.') }}</p>
              <ui-panel [level]="2" [title]="i18n.t('Sanctioned strength by rank')" [count]="d.strength.length">
                <ui-data-table [columns]="rankColumns()" [rows]="d.strength" [rowKey]="rankKey" [caption]="i18n.t('Sanctioned strength by rank')" [paginate]="false">
                  <ng-template uiCell="rank" let-row>{{ i18n.t(row.rank) }}</ng-template>
                  <ng-template uiCell="sanctioned" let-row><span class="ps-num">{{ row.sanctioned | number }}</span></ng-template>
                </ui-data-table>
                <p class="ps-total"><span>{{ i18n.t('Total') }}</span><strong class="ps-num">{{ d.strengthTotal | number }}</strong></p>
                <ui-source-note foot compact [sources]="[{ label: i18n.t('Police Policy Note 2026-27') + ', ' + i18n.t('pages') + ' ' + d.strengthPage, href: d.source.url }]"
                  [coverage]="i18n.t('The note gives no as-on date for this table. Abbreviations are the usual official ones.')" />
              </ui-panel>
            }
          }
        }
      </ui-async>

      <nav class="db-related" [attr.aria-label]="i18n.t('Related pages')">
        <a hlmBtn variant="link" size="sm" routerLink="/government/police">{{ i18n.t('Police directory') }}</a>
        <a hlmBtn variant="link" size="sm" routerLink="/police/stations">{{ i18n.t('Police stations') }}</a>
      </nav>
    </ui-dashboard-page>

    <!-- One node row: name (link) · head-rank badge · kind; head or "officer not published"; counts and links. -->
    <ng-template #nodeRow let-n>
      <div class="ps-row">
        <div class="ps-row-main">
          <a class="ps-name" [routerLink]="n.slug === 'tn-police' ? '/police/structure' : ['/police/structure', n.slug]">{{ n.name }}</a>
          @if (n.abbr) { <span hlmBadge variant="outline">{{ n.abbr }}</span> }
          @if (n.headRank) { <span hlmBadge variant="secondary">{{ n.headRank }}</span> }
        </div>
        <ng-container [ngTemplateOutlet]="headLine" [ngTemplateOutletContext]="{ $implicit: n }" />
        <p class="ps-meta">
          <span>{{ i18n.t(kindLabel(n.kind)) }}</span>
          @if (n.childCount && n.kind !== 'state_hq') { <span>{{ i18n.tf(childNoun(n), { n: n.childCount }) }}</span> }
          @if (n.stationCount) { <span>{{ i18n.tf('{n} mapped stations', { n: (n.stationCount | number) ?? '' }) }}</span> }
          @if (n.subDivisions?.length) { <span>{{ i18n.tf('{n} sub-divisions', { n: n.subDivisions.length }) }}</span> }
          @if (n.officeId) { <a [routerLink]="['/police/offices', n.officeId]">{{ i18n.t('Office') }}</a> }
          @if (n.kind === 'district' && n.districtId) {
            <a routerLink="/police/stations" [queryParams]="{ districtId: n.districtId }">{{ i18n.t('Stations') }}</a>
          }
        </p>
      </div>
    </ng-template>

    <!-- Head line: the live holder when known, else the published head title. -->
    <ng-template #headLine let-n>
      @if (n.head; as h) {
        <p class="ps-head">{{ i18n.t(n.headTitle || h.designation) }}: <strong>{{ h.name | displayCase }}</strong>
          <span class="ps-muted">&#32;(@if (h.dateNotPublished) { {{ i18n.t('posting date not published') }} · {{ i18n.t('read on') }} } @else { {{ i18n.t('as of') }} } {{ h.asOf | date: 'd MMM y' }} ·
            @if (h.curated) { <a class="ps-src" [href]="h.source" target="_blank" rel="noopener">{{ h.sourceLabel || 'police.tn.gov.in' }}</a> } @else { police.tn.gov.in })</span></p>
      } @else if (n.headTitle) {
        <p class="ps-head">{{ i18n.t(n.headTitle) }} · <span class="ps-muted">{{ i18n.t(n.headVacant ? 'Vacant' : 'officer not published') }}</span></p>
      }
    </ng-template>
  `,
  styles: [`
    :host { display: block; min-width: 0; }
    .ps-types { grid-template-columns: repeat(auto-fit, minmax(min(8.5rem, 100%), 1fr)); }
    .ps-row { display: flex; flex-direction: column; gap: 0.15rem; min-width: 0; padding-top: 0.55rem; }
    .ps-row-main { display: flex; flex-wrap: wrap; align-items: center; gap: 0.25rem var(--ds-space-xs); min-width: 0; }
    .ps-name { font-weight: 650; color: var(--text-primary); text-decoration: none; overflow-wrap: anywhere; }
    .ps-name:hover { color: var(--text-brand); text-decoration: underline; }
    .ps-name:focus-visible, .ps-meta a:focus-visible { outline: none; border-radius: var(--ds-radius-sm); box-shadow: var(--focus-ring); }
    .ps-head { margin: 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); overflow-wrap: anywhere; }
    .ps-head strong { color: var(--text-primary); font-weight: 600; }
    .ps-src { color: inherit; text-decoration: underline; }
    .ps-muted { color: var(--text-muted); }
    .ps-meta { margin: 0; display: flex; flex-wrap: wrap; gap: 0 var(--ds-space-sm); font-size: var(--ds-text-meta); color: var(--text-muted); }
    .ps-meta a { color: var(--text-brand); font-weight: 600; text-decoration: none; display: inline-flex; align-items: center; min-height: 1.75rem; }
    .ps-meta a:hover { text-decoration: underline; }
    .ps-facts { margin: 0; display: grid; grid-template-columns: repeat(auto-fit, minmax(min(11rem, 100%), 1fr)); gap: var(--ds-space-xs) var(--ds-space-md); }
    .ps-facts div { min-width: 0; }
    .ps-facts dt { font-size: var(--ds-text-meta); color: var(--text-muted); }
    .ps-facts dd { margin: 0; font-weight: 650; color: var(--text-primary); font-variant-numeric: tabular-nums; }
    .ps-posts { list-style: none; margin: 0; padding: 0; display: flex; flex-wrap: wrap; gap: 0.25rem var(--ds-space-md); font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .ps-posts strong { color: var(--text-primary); font-variant-numeric: tabular-nums; }
    .ps-sub { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .ps-links { display: flex; flex-wrap: wrap; gap: var(--ds-space-sm); }
    .ps-links [hlmBtn] { padding-inline: 0; min-height: 2.75rem; }
    .ps-num { font-variant-numeric: tabular-nums; }
    .ps-total { margin: 0; display: flex; justify-content: space-between; gap: var(--ds-space-md); padding: var(--ds-space-xs) var(--ds-space-sm); border-top: 1px solid var(--border-default); font-weight: 650; color: var(--text-primary); }
  `],
})
export class PoliceStructureComponent {
  protected readonly i18n = injectPoliceStructureI18n();
  private readonly police = inject(PoliceService);
  private readonly meta = inject(MetaService);
  /** The State HQ and its four zones start open, so the 11 ranges show. */
  protected readonly openZones = ['tn-police', 'zone-north', 'zone-central', 'zone-west', 'zone-south'];
  protected readonly sourceUrl = 'https://cms.tn.gov.in/cms_migrated/document/docfiles/police_e_pn_2026_27.pdf';

  protected readonly data = signal<PoliceStructure | null>(null);
  private readonly error = signal(false);
  protected readonly state = computed<AsyncState>(() => (this.error() ? 'error' : this.data() ? 'ready' : 'loading'));

  protected readonly view = toSignal(
    inject(ActivatedRoute).queryParamMap.pipe(map((q) => {
      const v = q.get('view') as View;
      return VIEWS.includes(v) ? v : 'territorial';
    })),
    { initialValue: 'territorial' as View },
  );

  protected readonly tabs = computed<UiTab[]>(() => [
    { key: 'territorial', label: this.i18n.t('Territorial'), queryParams: { view: null } },
    { key: 'commissionerates', label: this.i18n.t('Commissionerates'), queryParams: { view: 'commissionerates' } },
    { key: 'wings', label: this.i18n.t('Wings & specialised units'), queryParams: { view: 'wings' } },
    { key: 'ranks', label: this.i18n.t('Ranks & strength'), queryParams: { view: 'ranks' } },
  ]);

  private readonly nodes = computed(() => this.data()?.nodes ?? []);
  private readonly childMap = computed(() => {
    const m = new Map<string, PoliceOrgUnit[]>();
    for (const n of this.nodes()) {
      const k = n.parent ?? '';
      m.set(k, [...(m.get(k) ?? []), n]);
    }
    return m;
  });
  private readonly postsBySlug = signal(new Map<string, { title: string; sanctioned?: number }[]>());

  /** State HQ → zones → ranges → districts → sub-divisions. */
  protected readonly territorialTree = computed<UiTreeNode<TreeUnit>[]>(() => {
    const root = this.nodes().find((n) => n.kind === 'state_hq');
    if (!root) return [];
    const build = (n: PoliceOrgUnit): UiTreeNode<TreeUnit> => {
      const kids = (this.childMap().get(n.slug) ?? []).filter((c) => ['zone', 'range', 'district'].includes(c.kind)).map(build);
      const subs = (n.subDivisions ?? []).map((sub): UiTreeNode<TreeUnit> => (
        { id: `${n.slug}/${sub.name}`, label: displayCase(sub.name), data: { ...n, sub }, children: [] }));
      return { id: n.slug, label: n.name, data: n, children: [...kids, ...subs] };
    };
    return [build(root)];
  });

  protected readonly commissionerates = computed(() => this.nodes().filter((n) => n.kind === 'commissionerate'));

  /** Chart II groups (plus Police Head Quarters from Chart I), each a forest of wings → sub-units. */
  protected readonly wingGroups = computed(() => {
    const d = this.data();
    if (!d) return [];
    const top = (this.childMap().get('tn-police') ?? []).filter((n) => !['zone', 'commissionerate'].includes(n.kind));
    const build = (n: PoliceOrgUnit): UiTreeNode<PoliceOrgUnit> => ({
      id: n.slug, label: n.name, data: n, children: (this.childMap().get(n.slug) ?? []).map(build),
    });
    return d.groups
      .map((g) => ({ key: g.key, page: g.page, nodes: top.filter((n) => (n.group || '') === g.key).map(build) }))
      .filter((g) => g.nodes.length);
  });

  protected readonly rankColumns = computed<DataTableColumn<PoliceRankStrength>[]>(() => [
    { key: 'rank', header: this.i18n.t('Rank') },
    { key: 'abbr', header: this.i18n.t('Abbreviation') },
    { key: 'sanctioned', header: this.i18n.t('Sanctioned posts'), align: 'end' },
  ]);
  protected readonly rankKey = (r: PoliceRankStrength) => r.rank;

  constructor() {
    this.meta.set(policeStructureMeta(this.i18n));
    this.police.structure().subscribe({
      next: (d) => this.data.set(d),
      error: () => this.error.set(true),
    });
    // Posts for the three commissionerates the note details (one request each, cached).
    for (const slug of ['cp-greater-chennai', 'cp-tambaram', 'cp-avadi']) {
      this.police.structureNode(slug).subscribe({
        next: (n) => this.postsBySlug.update((m) => new Map(m).set(slug, n.posts)),
        error: () => {},
      });
    }
  }

  protected count(key: string): number | null {
    return this.data()?.counts[key] ?? null;
  }
  protected postsFor(slug: string) {
    return this.postsBySlug().get(slug) ?? [];
  }
  protected childrenOf(slug: string): PoliceOrgUnit[] {
    return this.childMap().get(slug) ?? [];
  }
  protected joinNames(ns: PoliceOrgUnit[]): string {
    return ns.map((n) => n.name.replace(/ Law and Order District$/, '')).join(', ');
  }
  protected subDivisionNames(n: PoliceOrgUnit): string {
    return (n.subDivisions ?? []).map((s) => displayCase(s.name)).join(', ');
  }
  protected factValue(v: unknown): string {
    return typeof v === 'number' ? v.toLocaleString('en-US') : this.i18n.t(String(v));
  }
  protected kindLabel(kind: string): string {
    return policeKindLabel(kind);
  }
  protected groupLabel(key: string): string {
    return policeGroupLabel(key);
  }
  protected childNoun(n: PoliceOrgUnit): string {
    switch (n.kind) {
      case 'zone': return '{n} ranges';
      case 'range': return '{n} districts';
      default: return '{n} sub-units';
    }
  }
}
