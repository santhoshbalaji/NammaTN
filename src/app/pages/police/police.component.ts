import { Component, ElementRef, computed, inject, signal, viewChild, ChangeDetectionStrategy } from '@angular/core';
import { DatePipe, DecimalPipe } from '@angular/common';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { LucideMapPin, LucidePhone, LucideTriangleAlert, LucideUser } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { PoliceService } from '../../core/police/police.service';
import { PoliceOrgUnit, PoliceUnit, PoliceWing } from '../../core/police/police.models';
import { PlaceContextService } from '../../core/place/place-context.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent } from '../../ui/directory-page.component';
import { injectDirectoryI18n } from '../../ui/directory/directory.i18n';
import { DisplayCasePipe, sameText } from '../../ui/display-text';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { FilterTagComponent } from '../../ui/filter-tag.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { matchesQuery, pageSlice, urlListState } from '../../ui/list-query';
import { NoticeComponent } from '../../ui/notice.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PagerComponent } from '../../ui/pager.component';
import { SelectDirective } from '../../ui/select.directive';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { injectPoliceStructureI18n } from './police-structure.i18n';

/** Friendly labels for wing categories whose units carry no displayName. */
const CATEGORY_LABELS: Record<string, string> = {
  crime_branch: 'Crime Branch CID',
  central_crime_branch: 'Central Crime Branch',
  cyber: 'Cyber Crime',
  economic_offences: 'Economic Offences Wing',
  coastal: 'Coastal Security',
  railway: 'Railway Police',
  armed: 'Armed / Special Police',
  intelligence: 'Intelligence — Q Branch',
  special_branch: 'Special Branch CID',
  civil_supplies: 'Civil Supplies CID',
  narcotics: 'Narcotics — NIB-CID',
  anti_terrorism: 'Anti-Terrorism Squad',
  organised_crime: 'Organised Crime Unit',
  prohibition: 'Prohibition Enforcement',
  city_crime: 'City Crime Branch',
  enforcement: 'Enforcement Bureau',
  idol_wing: 'Idol Wing',
  internal_security: 'Internal Security',
  sub_division: 'Sub-division offices',
  other: 'Other units',
};
/** Display order for wing sub-groups. */
const WING_ORDER = [
  'crime_branch', 'central_crime_branch', 'city_crime', 'cyber', 'economic_offences',
  'intelligence', 'special_branch', 'organised_crime', 'anti_terrorism', 'narcotics',
  'prohibition', 'enforcement', 'civil_supplies', 'coastal', 'railway', 'armed',
  'idol_wing', 'internal_security', 'sub_division', 'other',
];

/** Office-type chips (the URL's ?section=). */
const SECTIONS: { key: string; type: PoliceUnit['unitType']; label: string }[] = [
  { key: 'district', type: 'District', label: 'District police' },
  { key: 'city', type: 'City', label: 'City commissionerates' },
  { key: 'special', type: 'Special Unit', label: 'Special units & wings' },
];
const ZONES = ['North', 'West', 'Central', 'South'] as const;

/**
 * /government/police — the police directory tab of the Government hub, on
 * the directory pattern: offices (district police, city commissionerates,
 * special units) as a paged place grid with section chips, search and a zone
 * select — all in the URL (?section=&q=&zone=&page=). Stations live in their
 * own directory (/police/stations: search, district, Near me); the header's
 * primary action goes there. State leadership and the specialised wings
 * follow as sections. TN Police data is ALL CAPS at source; names are shown
 * in Title Case (display only).
 */
@Component({
  selector: 'app-police',
  imports: [
    RouterLink, DatePipe, DecimalPipe, DisplayCasePipe, LucideMapPin, LucidePhone, LucideUser,
    HlmBadge, HlmButton, SelectDirective,
    AsyncComponent, DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent, FilterChipsComponent,
    FilterTagComponent, ListCardComponent, NoticeComponent, PageHeaderComponent, PagerComponent, SourceNoteComponent, StatTileComponent,
  ],
  templateUrl: './police.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './police.component.css',
})
export class PoliceComponent {
  private readonly police = inject(PoliceService);
  readonly i18n = injectDirectoryI18n();
  private readonly structureI18n = injectPoliceStructureI18n();
  readonly placeCtx = inject(PlaceContextService);

  readonly loading = signal(true);
  readonly error = signal('');
  readonly units = signal<PoliceUnit[]>([]);
  readonly wings = signal<PoliceWing[]>([]);
  readonly pinIcon = LucideMapPin;
  readonly alertIcon = LucideTriangleAlert;
  readonly zones = ZONES;
  readonly sameText = sameText;

  /** ?q · ?section · ?zone · ?page · ?size — the URL is the source of truth. */
  readonly list = urlListState({ q: '', section: '', zone: '' }, { pageSize: 24, pageSizes: [24, 48, 96] });
  private readonly listTop = viewChild('listTop', { read: ElementRef<HTMLElement> });

  // ── KPI strip ──
  readonly officerTotal = computed(() => this.units().reduce((n, u) => n + (u.officerCount || 0), 0));
  readonly ipsTotal = computed(() => this.units().reduce((n, u) => n + (u.ipsCount || 0), 0));
  /**
   * Stations: the distinct stations on record (from the structure API — never a
   * sum over offices, which double counted stations in districts shared by a
   * district police and a city commissionerate) beside the official total
   * from the Police Policy Note, with its source.
   */
  readonly structureLoading = signal(true);
  readonly stationsInfo = signal<{ mapped: number; official: number; noteYear: string; url: string; page: string } | null>(null);

  /** Every office in display order: district police (by zone), cities, special units (by wing). */
  private readonly ordered = computed(() => {
    const rank = (u: PoliceUnit) => {
      const s = SECTIONS.findIndex((x) => x.type === u.unitType);
      const sub = u.unitType === 'District' ? ZONES.indexOf((u.zone ?? '') as (typeof ZONES)[number])
        : u.unitType === 'Special Unit' ? WING_ORDER.indexOf(u.category || 'other') : 0;
      return [s < 0 ? 9 : s, sub < 0 ? 99 : sub] as const;
    };
    return [...this.units()].sort((a, b) => {
      const [as, asub] = rank(a);
      const [bs, bsub] = rank(b);
      return as - bs || asub - bsub || a.name.localeCompare(b.name);
    });
  });

  /** Search + zone (the base for the section-chip counts). */
  private readonly scoped = computed(() => {
    const { q, zone } = this.list.filters();
    return this.ordered().filter((u) =>
      (!zone || u.zone === zone) &&
      matchesQuery(q, u.name, u.districtName, u.head?.name, u.abbreviation, u.zone, u.displayName));
  });
  private readonly filtered = computed(() => {
    const sec = SECTIONS.find((x) => x.key === this.list.get('section'));
    return sec ? this.scoped().filter((u) => u.unitType === sec.type) : this.scoped();
  });
  readonly view = computed(() => pageSlice(this.filtered(), this.list.page(), this.list.pageSize()));

  readonly sectionOptions = computed<FilterChipOption[]>(() => {
    const base = this.scoped();
    return [
      { value: 'all', label: this.i18n.t('All'), count: base.length },
      ...SECTIONS.map((x) => ({ value: x.key, label: this.i18n.t(x.label), count: base.filter((u) => u.unitType === x.type).length })),
    ];
  });
  readonly sectionLabel = computed(() => SECTIONS.find((x) => x.key === this.list.get('section'))?.label ?? '');
  readonly anyFilter = computed(() => {
    const f = this.list.filters();
    return !!(f.q || f.section || f.zone);
  });

  readonly officesState = computed<AsyncState>(() =>
    this.loading() ? 'loading' : this.error() ? 'ready' : this.filtered().length ? 'ready' : 'empty');

  /** The official structure (Police Policy Note), for the leadership posts. */
  readonly structure = signal<PoliceOrgUnit[]>([]);
  /**
   * State leadership, driven by the official structure: the DGP / Head of
   * Police Force, the DGP- and ADGP-headed wings and the four zone IGPs —
   * as posts (rank + title). A name shows only when the structure API found a
   * plausible holder in the official portal data; otherwise "officer not
   * published". Stray station rows can no longer surface here.
   */
  readonly leadership = computed<PoliceOrgUnit[]>(() => {
    const order = (n: PoliceOrgUnit) =>
      n.kind === 'state_hq' ? 0 : n.headRank === 'DGP' ? 1 : n.headRank?.startsWith('DGP/') ? 2 : n.headRank === 'ADGP' ? 3 : 4;
    return this.structure()
      .filter((n) => n.kind === 'state_hq' || n.kind === 'zone' ||
        (n.parent === 'tn-police' && ['wing', 'unit'].includes(n.kind) && /^(DGP|ADGP)/.test(n.headRank ?? '')))
      .sort((a, b) => order(a) - order(b) || a.sort - b.sort);
  });

  constructor() {
    this.placeCtx.ensureLoaded();
    // Old district deep links (/government/police?district=3&name=Tiruppur) pre-filled
    // the office search — carry ?name= over to the standard ?q=.
    const route = inject(ActivatedRoute);
    const name = route.snapshot.queryParamMap.get('name');
    if (name && !this.list.get('q')) {
      void inject(Router).navigate([], {
        relativeTo: route, queryParams: { q: name, name: null, district: null }, queryParamsHandling: 'merge', replaceUrl: true,
      });
    }

    this.police.list().subscribe({
      next: (u) => {
        this.units.set(u);
        this.loading.set(false);
      },
      error: () => {
        this.error.set(this.i18n.t('Could not load the police directory.'));
        this.loading.set(false);
      },
    });
    this.police.structure().subscribe({
      next: (st) => {
        this.structure.set(st.nodes);
        this.stationsInfo.set({
          mapped: st.stationsMapped, official: st.stationsTotal, noteYear: st.source.noteYear,
          url: st.source.url, page: st.stations[0]?.page ?? '',
        });
        this.structureLoading.set(false);
      },
      error: () => {
        this.structure.set([]);
        this.structureLoading.set(false);
      },
    });
    this.police.wings().subscribe({
      next: (w) => this.wings.set(w),
      error: () => this.wings.set([]),
    });
  }

  /** Chip click: "All", or the active chip again, clears the section. */
  setSection(v: string): void {
    const cur = this.list.get('section');
    this.list.setFilters({ section: v === 'all' || v === cur ? '' : v });
  }

  go(page: number): void {
    this.list.go(page);
    this.listTop()?.nativeElement.scrollIntoView?.({ block: 'start' });
  }

  /** The office's kind, for its badge: district / city / the wing's name. */
  unitKind(u: PoliceUnit): string {
    if (u.unitType === 'District') return 'District police';
    if (u.unitType === 'City') return 'City commissionerate';
    return u.displayName || CATEGORY_LABELS[u.category || 'other'] || 'Other units';
  }

  /** Translated head title, or the rank when the note gives none. */
  postTitle(n: PoliceOrgUnit): string {
    return this.i18n.t(n.headTitle || n.headRank || '');
  }
}
