import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { LucideChevronRight, LucideMapPin, LucideMegaphone, LucideUsers } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { MetaService } from '../../core/meta/meta.service';
import { policeOfficeMeta } from '../../core/meta/page-meta';
import { PoliceService } from '../../core/police/police.service';
import { PoliceOfficer, PoliceStationRecord, PoliceUnit } from '../../core/police/police.models';
import { LiveContactSet, LiveContactsService } from '../../core/live-contacts/live-contacts.service';
import { LiveContactComponent, LiveSourceComponent } from '../../shared/live-contacts/live-contacts.component';
import { AreaLinksComponent } from '../../shared/area/area-links.component';
import { NextStepsComponent } from '../../shared/area/next-steps.component';
import { FollowDistrictComponent, districtRef } from '../../shared/area/follow-district.component';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DirectoryToolbarComponent } from '../../ui/directory-page.component';
import { BreadcrumbComponent } from '../../ui/detail/breadcrumb.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { injectDetailI18n } from '../../ui/detail/detail.i18n';
import { DisplayCasePipe, nameInitials } from '../../ui/display-text';
import { ListCardComponent } from '../../ui/list-card.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { NoticeComponent } from '../../ui/notice.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { injectPoliceStructureI18n } from './police-structure.i18n';
import { PoliceChainComponent } from './police-chain.component';
import { PoliceHierarchyComponent } from './police-hierarchy.component';

/**
 * /police/offices/:id — one police office (district / city / special unit) on
 * `ui-detail-page`: breadcrumb, header (coverage meta line, abbreviation + type
 * badges, the red "Report a problem" for its district first, its stations), the
 * KPI strip, the officer roster as person cards by rank, with a search box and
 * jump links (numbers fetched live from the TN Police directory), the full structure of posts (filled and vacant, with
 * sub-divisions and their stations) and the right rail (head of office, its stations).
 */
@Component({
  selector: 'app-police-office-detail',
  imports: [
    AreaLinksComponent,
    FollowDistrictComponent,
    RouterLink, LucideChevronRight, LucideMapPin, LucideMegaphone, LucideUsers, LiveContactComponent, LiveSourceComponent,
    HlmBadge, HlmButton, AsyncComponent, BreadcrumbComponent, DetailPageComponent, DirectoryToolbarComponent, DisplayCasePipe, ListCardComponent,
    NextStepsComponent, NoticeComponent, PageHeaderComponent, PanelComponent, StatTileComponent, PoliceChainComponent, PoliceHierarchyComponent,
  ],
  template: `
    <ui-detail-page [fallbackTitle]="state() === 'ready' ? '' : i18n.t('Police office')">
      <ui-breadcrumb [items]="[{ label: i18n.t('Police directory'), link: '/government/police' }, { label: unit()?.name ?? '' }]" />

      <ui-async class="dt-content" [state]="state()" [skeletonRows]="6" [errorText]="error()" (retry)="load()">
        @if (unit(); as u) {
          <ui-page-header class="dt-head" [title]="u.name | displayCase">
            @if (placeLine(u)) {
              <p meta class="dt-meta"><span><svg lucideMapPin aria-hidden="true"></svg>{{ placeLine(u) }}</span></p>
            }
            <div meta class="dt-badges">
              @if (u.abbreviation) { <span hlmBadge variant="brand">{{ u.abbreviation }}</span> }
              <span hlmBadge variant="secondary">{{ unitLabel(u) }}</span>
            </div>
            @if (u.revenueDistrictId) {
              <ng-container actions>
                @if (u.districtName; as name) { <app-follow-district class="dt-link" [district]="districtRef(name)" /> }
                <a hlmBtn variant="outline" size="sm" class="dt-link" routerLink="/police/stations" [queryParams]="{ districtId: u.revenueDistrictId }">{{ i18n.t('Police stations') }}</a>
                <a hlmBtn size="sm" class="dt-primary dt-primary--first" routerLink="/report" [queryParams]="{ districtId: u.revenueDistrictId }">
                  <svg lucideMegaphone class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Report a problem') }}
                </a>
              </ng-container>
            }
          </ui-page-header>

          @if (u.duplicateOf) {
            <ui-notice class="dt-dup" tone="muted">
              {{ i18n.t('police.tn.gov.in lists this office twice. This second entry has almost no officers and no stations, so NammaTN shows the main office instead.') }}
              <a [routerLink]="['/police/offices', u.duplicateOf]">{{ i18n.t('Open the main office') }}</a>
            </ui-notice>
          }

          <div class="dt-kpis" role="group" [attr.aria-label]="i18n.t('Police office')">
            <ui-stat-tile wrap [value]="u.officerCount" [label]="i18n.t('officers')" />
            <ui-stat-tile wrap [value]="u.commandCount" [label]="i18n.t('command')" />
            <ui-stat-tile wrap [value]="u.ipsCount" [label]="i18n.t('IPS')" />
            <ui-stat-tile wrap [value]="u.stationCount" [label]="i18n.t('stations mapped')" />
          </div>

          <div class="dt-body">
            <div class="dt-main">
              <!-- Officer roster: the whole of it, by rank, searchable by name or place -->
              <ui-panel [title]="i18n.t('Officers')" [level]="2" [count]="u.officers.length || null">
                @if (u.officers.length > searchFrom) {
                  <ui-directory-toolbar [query]="query()" (queryChange)="query.set($event)" [debounce]="120" [placeholder]="i18n.t('Search by name, rank or place')" />
                }
                <!-- By rank (SP, Addl. SP, DSPs … / CP, DCPs, ACPs …): what people search for is "<district> DSP list". -->
                @if (rankGroups().length > 1) {
                  <nav class="po-ranks" [attr.aria-label]="i18n.t('Officers by rank')">
                    @for (g of rankGroups(); track g.key) {
                      <a hlmBtn variant="outline" size="sm" [routerLink]="[]" [fragment]="g.anchor" queryParamsHandling="preserve">
                        {{ g.abbr || (g.title | displayCase) }} <span class="po-n">{{ g.officers.length }}</span>
                      </a>
                    }
                  </nav>
                }
                @if (query().trim()) {
                  <p class="po-found" role="status">{{ found() === 1 ? i18n.t('1 officer found') : i18n.t('{n} officers found').replace('{n}', '' + found()) }}</p>
                }
                <ui-async [state]="u.officers.length ? 'ready' : 'empty'" [emptyText]="i18n.t('police.tn.gov.in does not publish an officer list for this office. NammaTN lists officers only from the official Contact Us pages.')">
                  @for (g of rankGroups(); track g.key) {
                    <section class="po-group" [id]="g.anchor" [attr.aria-labelledby]="g.anchor + '-h'">
                      <h3 class="po-group-h" [id]="g.anchor + '-h'">{{ g.title | displayCase }}@if (g.abbr && g.abbr !== g.title) { <span class="po-abbr"> ({{ g.abbr }})</span> } · {{ g.officers.length }}</h3>
                      <ul class="dt-list">
                        @for (o of isOpen(g) ? g.officers : g.officers.slice(0, groupPreview); track o.id) {
                          <li>
                            <ui-list-card dense [title]="o.name | displayCase"
                              [description]="(o.designation | displayCase) + (o.station ? ' · ' + o.station : '')" [initials]="initials(o.name)" [level]="4">
                              <ng-container badges>
                                @if (o.rankAbbr) { <span hlmBadge variant="secondary">{{ o.rankAbbr }}</span> }
                                @if (o.isIps) { <span hlmBadge variant="brand">IPS</span> }
                              </ng-container>
                              <ng-container meta><app-live-contact class="tel-whole" [set]="contacts()" [name]="o.name" [designation]="o.designation" [phoneOnly]="true" /></ng-container>
                            </ui-list-card>
                          </li>
                        }
                      </ul>
                      @if (!isOpen(g)) {
                        <button hlmBtn variant="outline" size="sm" type="button" class="po-toggle" (click)="open(g.key)">
                          <svg lucideUsers class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Show all {n}').replace('{n}', '' + g.officers.length) }}
                        </button>
                      }
                    </section>
                  }
                </ui-async>
                <app-live-source foot [set]="contacts()" />
              </ui-panel>

              @if (u.districtName; as name) { <app-next-steps [district]="name" [districtId]="u.revenueDistrictId" /> }

              @if (u.districtName; as name) { <app-area-links [district]="name" [districtId]="u.revenueDistrictId" /> }

              <!-- Every post its contact page lists, vacant ones too -->
              @if (u.hierarchy; as h) { <app-police-hierarchy [data]="h" /> }
            </div>

            <aside class="dt-rail" [attr.aria-label]="i18n.t('Head of office')">
              @if (u.head; as head) {
                <ui-panel [title]="i18n.t('Head of office')" [level]="2">
                  <ui-list-card dense [title]="head.name | displayCase" [description]="head.designation | displayCase" [initials]="initials(head.name)" [level]="3">
                    <ng-container badges>
                      @if (head.rankAbbr) { <span hlmBadge variant="secondary">{{ head.rankAbbr }}</span> }
                      @if (head.isIps) { <span hlmBadge variant="brand">IPS</span> }
                    </ng-container>
                    <ng-container meta><app-live-contact class="tel-whole" [set]="contacts()" [name]="head.name" [designation]="head.designation" [phoneOnly]="true" /></ng-container>
                  </ui-list-card>
                </ui-panel>
              }

              <!-- Stations under this office -->
              @if (u.revenueDistrictId) {
                <ui-panel [title]="i18n.t('Police stations')" [level]="2">
                  <a actions hlmBtn variant="link" size="sm" class="po-more" routerLink="/police/stations" [queryParams]="{ districtId: u.revenueDistrictId }">
                    {{ i18n.t('View all') }} <svg lucideChevronRight class="h-3.5 w-3.5" aria-hidden="true"></svg>
                  </a>
                  <ui-async [state]="stationsLoading() ? 'loading' : stations().length ? 'ready' : 'empty'" skeleton="cards" [skeletonRows]="2"
                    [emptyText]="i18n.t('No stations on record yet.')">
                    <ul class="dt-list">
                      @for (s of stations(); track s.id) {
                        <li>
                          <ui-list-card dense chevron [title]="i18n.pick(s.name, s.nameLocal) | displayCase" [link]="['/police/stations', s.id]" [level]="3">
                            <ng-container meta>
                              @if (s.talukName) { <span><svg lucideMapPin aria-hidden="true"></svg>{{ s.talukName }}</span> }
                              @if (s.openIssues > 0) { <span>{{ s.openIssues }} {{ i18n.t('open issues') }}</span> }
                            </ng-container>
                          </ui-list-card>
                        </li>
                      }
                    </ul>
                  </ui-async>
                </ui-panel>
              }

              <app-police-chain [slug]="u.orgUnitSlug"
                [emptyText]="'This office is a specialised or sub-unit office that the policy note does not place in the structure.'" />
            </aside>
          </div>
        }
      </ui-async>
    </ui-detail-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      :host { display: block; }
      .po-more { padding-inline: 0; height: auto; font-weight: 600; }
      .po-toggle { margin-top: var(--ds-space-xs); min-height: 2.75rem; }
      .po-ranks { display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); }
      .po-found { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
      .po-n { font-weight: 700; color: var(--text-secondary); }
      .po-group { scroll-margin-top: 5rem; }
      .po-group + .po-group { margin-top: var(--ds-space-md); }
      .po-group-h { margin: 0 0 var(--ds-space-xs); font-size: var(--ds-text-label); font-weight: 700; color: var(--text-primary); }
      .po-abbr { font-weight: 600; color: var(--text-secondary); }
      /* Restyle only (the component fetches the number): keep every number whole. */
      .tel-whole ::ng-deep .lc-link { white-space: nowrap; overflow-wrap: normal; font-weight: 600; }
    `,
  ],
})
export class PoliceOfficeDetailComponent implements OnInit {
  readonly districtRef = districtRef;
  private readonly police = inject(PoliceService);
  private readonly route = inject(ActivatedRoute);
  readonly i18n = injectDetailI18n();
  private readonly structureI18n = injectPoliceStructureI18n();
  private readonly meta = inject(MetaService);

  readonly loading = signal(true);
  readonly error = signal('');
  readonly unit = signal<PoliceUnit | null>(null);
  readonly stations = signal<PoliceStationRecord[]>([]);
  readonly stationsLoading = signal(false);
  readonly initials = nameInitials;
  private readonly liveContacts = inject(LiveContactsService);
  /** Officers' phones/emails, fetched live from the TN Police directory. */
  readonly contacts = signal<LiveContactSet | null>(null);

  readonly state = computed<AsyncState>(() => (this.loading() ? 'loading' : this.error() ? 'error' : 'ready'));

  /** A roster longer than this gets a search box. */
  readonly searchFrom = 8;
  /** A rank opens on its first names; "Show all" and a search show the rest. */
  readonly groupPreview = 12;
  readonly query = signal('');
  private readonly opened = signal<ReadonlySet<string>>(new Set());
  readonly found = computed(() => this.rankGroups().reduce((n, g) => n + g.officers.length, 0));

  /**
   * The officers that match the search, grouped by rank in rank order: SP,
   * Addl. SP, DSPs, then station house officers (district); CP, Jt./Addl. CPs,
   * DCPs, ACPs (city). The page's search demand is "<district> DSP list" /
   * "ACP list", so each rank gets its own heading and a jump link.
   */
  readonly rankGroups = computed<RankGroup[]>(() => {
    const groups = new Map<string, RankGroup>();
    const sorted = [...(this.unit()?.officers ?? [])].sort((a, b) => (a.rankOrder ?? 99) - (b.rankOrder ?? 99));
    const words = this.query().toLowerCase().split(/\s+/).filter(Boolean);
    for (const o of sorted) {
      const key = (o.rankAbbr || o.designation || '').trim().toUpperCase();
      const title = RANK_TITLES[key] ?? (o.designation || o.rankAbbr || '');
      // The official lists say "Station House Officer"; people look for the SHO or the inspector.
      const also = /station house/i.test(o.designation ?? '') ? 'sho inspector' : '';
      const text = [o.name, o.designation, o.rankAbbr, title, o.station, also].join(' ').toLowerCase();
      if (!words.every((w) => text.includes(w))) continue;
      let g = groups.get(key);
      if (!g) {
        g = { key, abbr: o.rankAbbr ?? '', title, anchor: rankAnchor(key), officers: [] };
        groups.set(key, g);
      }
      g.officers.push(o);
    }
    return [...groups.values()];
  });

  isOpen(g: RankGroup): boolean {
    return g.officers.length <= this.groupPreview || !!this.query().trim() || this.opened().has(g.key);
  }

  open(key: string): void {
    this.opened.update((s) => new Set(s).add(key));
  }

  unitLabel(u: PoliceUnit): string {
    if (u.unitType === 'District') return this.i18n.t('District police');
    if (u.unitType === 'City') return this.i18n.t('City commissionerate');
    return u.displayName || this.i18n.t('Special unit');
  }

  /** "North Zone · Covers Ariyalur district" under the title. */
  placeLine(u: PoliceUnit): string {
    const parts: string[] = [];
    if (u.zone) parts.push(`${u.zone} ${this.i18n.t('Zone')}`);
    if (u.districtName) parts.push(`${this.i18n.t('Covers')} ${u.districtName} ${this.i18n.t('district')}`);
    return parts.join(' · ');
  }

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    const id = Number(this.route.snapshot.paramMap.get('id'));
    this.error.set('');
    if (!id) {
      this.error.set(this.i18n.t('Invalid office.'));
      this.loading.set(false);
      this.meta.noindex();
      return;
    }
    this.loading.set(true);
    this.police.unit(id).subscribe({
      next: (u) => {
        this.unit.set(u);
        this.contacts.set(this.liveContacts.policeUnit(u.id));
        this.loading.set(false);
        this.meta.set(policeOfficeMeta(u, this.i18n));
        // A hidden second portal entry: keep it reachable, but out of search.
        if (u.duplicateOf) this.meta.noindex();
        if (u.revenueDistrictId) {
          this.stationsLoading.set(true);
          // The stations mapped to this office's structure node (police district /
          // commissionerate) — the same count as its stat tile, so a district
          // police and a city commissionerate never both list a district's stations.
          const byNode = !!u.orgUnitSlug && u.stationCount > 0;
          if (!byNode) {
            this.stations.set([]);
            this.stationsLoading.set(false);
            return;
          }
          this.police.stations({ orgUnit: u.orgUnitSlug, limit: 8 }).subscribe({
            next: (s) => { this.stations.set(s); this.stationsLoading.set(false); },
            error: () => { this.stations.set([]); this.stationsLoading.set(false); },
          });
        }
      },
      error: (e: { status?: number }) => {
        this.error.set(this.i18n.t('Could not load this police office.'));
        this.loading.set(false);
        // A definite 404 de-indexes the URL; transient errors never do.
        if (e?.status === 404) this.meta.noindex();
      },
    });
  }
}

/** One rank's officers on an office page. */
interface RankGroup {
  key: string;
  abbr: string;
  title: string;
  anchor: string;
  officers: PoliceOfficer[];
}

/**
 * Group headings for ranks whose officers hold differently worded posts
 * ("IGP Admin", "IGP Welfare" → one group). Keyed by RankGroup.key.
 */
const RANK_TITLES: Record<string, string> = {
  DGP: 'Director General of Police',
  ADGP: 'Additional Director General of Police',
  IGP: 'Inspector General of Police',
  DIG: 'Deputy Inspector General of Police',
  AIG: 'Assistant Inspector General of Police',
  SP: 'Superintendent of Police',
  'ADDL. SP': 'Additional Superintendent of Police',
  DSP: 'Deputy Superintendent of Police',
  DCP: 'Deputy Commissioner of Police',
  ACP: 'Assistant Commissioner of Police',
};

/** "ADDL. SP" → "rank-addl-sp": a stable in-page anchor for a rank. */
function rankAnchor(key: string): string {
  return 'rank-' + (key.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '') || 'other');
}
