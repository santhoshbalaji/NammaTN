import { DecimalPipe } from '@angular/common';
import { Component, OnInit, computed, effect, inject, signal, untracked, ChangeDetectionStrategy } from '@angular/core';
import {
  LucideDynamicIcon, LucideIdCard, LucideInfo, LucideUser, LucideX,
  LucideBuilding, LucideGlobe, LucideHouse,
  LucideMapPin, LucideNavigation, LucideNetwork,
  LucidePencil, LucideSearch, LucideShield, LucideUserPlus,
  provideLucideIcons,
  type LucideIcon,
} from '@lucide/angular';
import { ActivatedRoute, NavigationEnd, Router } from '@angular/router';
import { DestroyRef } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmBreadcrumbImports } from '@spartan-ng/helm/breadcrumb';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmSkeleton } from '@spartan-ng/helm/skeleton';
import { HlmToggleGroup, HlmToggleGroupItem } from '@spartan-ng/helm/toggle-group';
import { InputDirective } from '../../ui/input.directive';
import { ListCardComponent } from '../../ui/list-card.component';
import { pageSlice } from '../../ui/list-query';
import { MapPageComponent } from '../../ui/map-page.component';
import { PagerComponent } from '../../ui/pager.component';
import { RankPanelComponent, type RankRow } from '../../ui/rank-panel.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { MetaService } from '../../core/meta/meta.service';
import { districtMapMeta } from '../../core/meta/page-meta';
import { normalizeDistrictKey } from '../../core/jurisdiction/district-name.util';
import {
  District,
  JurisdictionSummary,
  RevenueDivision,
  Taluk,
  Village
} from '../../core/jurisdiction/jurisdiction.models';
import { JurisdictionService } from '../../core/jurisdiction/jurisdiction.service';
import { DirectoryService } from '../../core/directory/directory.service';
import { DistrictCollector, DivisionOfficer } from '../../core/directory/directory.models';
import { OfficeService } from '../../core/offices/office.service';
import { DistrictOffices, Office } from '../../core/offices/office.models';
import { TngisService, VillageFeatureCollection } from '../../core/tngis/tngis.service';
import { AISOfficer } from '../../core/ais-officers/ais-officer.models';
import { AssignTargetType, OfficerAssignment } from '../../core/ais-officers/officer-assignment.models';
import { AISOfficerService } from '../../core/ais-officers/ais-officer.service';
import { AuthService } from '../../core/auth/auth.service';
import { OfficerPickerComponent } from '../../shared/officer-picker/officer-picker.component';
import { LiveContactSet, LiveContactsService } from '../../core/live-contacts/live-contacts.service';
import { LiveContactComponent, LiveSourceComponent } from '../../shared/live-contacts/live-contacts.component';
import { JurisdictionMapComponent } from './jurisdiction-map.component';
import { injectMapI18n } from '../../ui/map/map.i18n';

/** One row of the list column: a child area of the current drill level. */
interface AreaRow {
  kind: 'district' | 'division' | 'taluk' | 'village';
  id: number;
  title: string;
  meta: string;
  officer?: string;
  badge?: string;
  selected: boolean;
}

interface RevenueOfficer {
  designation: string;
  jurisdiction: string;
  level: string;
  name: string | null;
  /** Live contacts (fetched from the official source) to look this post up in. */
  live?: LiveContactSet | null;
  /** Official page to link to for contact details when no live source exists. */
  contactUrl?: string;
  icon: LucideIcon;
  /** When the post is mappable, the assignment target type + stable entity id. */
  assignType?: AssignTargetType;
  assignId?: number;
  /** Service of the mapped AIS officer (set when this post has a mapping). */
  service?: string;
  /** True when the displayed name comes from an AIS officer mapping. */
  mapped?: boolean;
  /** The physical office for this post (Collectorate / Taluk office), when known. */
  office?: Office | null;
  /** When the collector entry is linked to a specific AIS officer, their roster id. */
  officerId?: number;
}

@Component({
  selector: 'app-dashboard',
  imports: [DecimalPipe, JurisdictionMapComponent, OfficerPickerComponent, LiveContactComponent, LiveSourceComponent,
    PageHeaderComponent, StatTileComponent, NoticeComponent, InputDirective, MapPageComponent, RankPanelComponent, ListCardComponent, PagerComponent,
    HlmBadge, HlmBreadcrumbImports, HlmButton, HlmCard, HlmSkeleton, HlmToggleGroup, HlmToggleGroupItem,
    LucideDynamicIcon, LucideIdCard, LucideUser, LucideX,
    LucideBuilding, LucideGlobe,
    LucideMapPin, LucideNavigation, LucideNetwork,
    LucidePencil, LucideSearch, LucideShield, LucideUserPlus],
  // Kebab-case icons passed by name to ui-notice.
  providers: [provideLucideIcons(LucideInfo, LucideHouse)],
  templateUrl: './dashboard.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './dashboard.component.css'
})
export class DashboardComponent implements OnInit {
  private readonly jurisdiction = inject(JurisdictionService);
  private readonly directory = inject(DirectoryService);
  private readonly ais = inject(AISOfficerService);
  private readonly officeService = inject(OfficeService);
  private readonly tngis = inject(TngisService);
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly destroyRef = inject(DestroyRef);
  readonly icons = { network: LucideNetwork };
  private readonly auth = inject(AuthService);
  readonly i18n = injectMapI18n();

  /** Mapping AIS officers onto revenue posts is an admin-only edit. */
  readonly isAdmin = computed(() => this.auth.hasRole('admin'));

  collectors = signal<DistrictCollector[]>([]);
  divisionOfficers = signal<DivisionOfficer[]>([]);

  // Office locations for the selected district.
  districtOffices = signal<DistrictOffices | null>(null);
  officesLoading = signal(false);
  officesView = signal<'areas' | 'offices'>('areas');

  // All offices that carry coordinates (for map markers).
  officePoints = signal<Office[]>([]);

  // Village boundary polygons (GeoJSON) for the selected taluk, from TNGIS.
  villageBoundaries = signal<VillageFeatureCollection | null>(null);

  private hasCoords = (o: Office): boolean => !!(o.latitude && o.longitude);

  /** Markers to plot: the selected district's offices, else every Collectorate state-wide. */
  mapOffices = computed<Office[]>(() => {
    if (this.selectedDistrictId()) {
      const o = this.districtOffices();
      if (!o) {
        return [];
      }
      const pts: Office[] = [];
      if (o.collectorate && this.hasCoords(o.collectorate)) {
        pts.push(o.collectorate);
      }
      pts.push(...o.departments.filter(this.hasCoords));
      pts.push(...o.rdoOffices.filter(this.hasCoords));
      pts.push(...o.talukOffices.filter(this.hasCoords));
      return pts;
    }
    return this.officePoints().filter((o) => o.level === 'collectorate');
  });

  collectorateOffice = computed(() => this.districtOffices()?.collectorate ?? null);
  departmentOffices = computed<Office[]>(() => this.districtOffices()?.departments ?? []);
  rdoOfficesList = computed<Office[]>(() => this.districtOffices()?.rdoOffices ?? []);
  talukOfficesList = computed<Office[]>(() => this.districtOffices()?.talukOffices ?? []);
  vaoOfficeCount = computed(() => this.districtOffices()?.vaoOffices ?? 0);
  officeTotal = computed(() => {
    const o = this.districtOffices();
    if (!o) {
      return 0;
    }
    return (o.collectorate ? 1 : 0) + o.departments.length + o.rdoOffices.length + o.talukOffices.length;
  });

  /** From the offices view: select a taluk and switch back to the area drill-down (villages = VAO offices). */
  openTalukOffice(office: Office): void {
    if (office.talukId) {
      this.officesView.set('areas');
      this.selectTaluk(office.talukId);
    }
  }

  /** Google Maps link for an office, by coordinates when present, else by address text. */
  directionsUrl(office: Office): string {
    if (office.latitude && office.longitude) {
      return `https://www.google.com/maps/search/?api=1&query=${office.latitude},${office.longitude}`;
    }
    const q = [office.name, office.address, office.city, office.pincode].filter(Boolean).join(', ');
    return `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(q)}`;
  }

  setOfficesView(view: 'areas' | 'offices'): void {
    this.officesView.set(view);
  }

  // AIS officer mapping.
  officers = signal<AISOfficer[]>([]);
  assignments = signal<OfficerAssignment[]>([]);
  pickerTarget = signal<{ type: AssignTargetType; id: number; label: string } | null>(null);

  /** "type:id" → mapped officer assignment. */
  private assignmentMap = computed(() => {
    const map = new Map<string, OfficerAssignment>();
    for (const a of this.assignments()) {
      map.set(`${a.targetType}:${a.targetId}`, a);
    }
    return map;
  });

  pickerCurrentId = computed(() => {
    const t = this.pickerTarget();
    return t ? this.assignmentMap().get(`${t.type}:${t.id}`)?.officerId ?? null : null;
  });

  loading = signal(true);
  error = signal('');
  summary = signal<JurisdictionSummary | null>(null);
  districts = signal<District[]>([]);
  divisions = signal<RevenueDivision[]>([]);
  taluks = signal<Taluk[]>([]);
  villages = signal<Village[]>([]);
  villagesLoading = signal(false);

  selectedDistrictId = signal<number | null>(null);
  selectedDivisionId = signal<number | null>(null);
  selectedTalukId = signal<number | null>(null);
  maxVillages = signal(1);

  districtQuery = signal('');

  selectedDistrict = computed(
    () => this.districts().find((d) => d.id === this.selectedDistrictId()) ?? null
  );

  private readonly liveContacts = inject(LiveContactsService);
  private readonly meta = inject(MetaService);
  /** The selected district's Collector contact, fetched live from tn.gov.in. */
  readonly collectorContacts = signal<LiveContactSet | null>(null);
  private readonly collectorContactsLoader = effect(() => {
    const d = this.selectedDistrict();
    untracked(() => this.collectorContacts.set(d ? this.liveContacts.collector(d.id) : null));
  });

  /** An office's official contact page (phone/email are never stored). */
  officialPage(o: { source?: string; website?: string }): string | null {
    return [o.source, o.website].find((u) => !!u && /^https?:\/\//.test(u)) ?? null;
  }

  selectedCollector = computed(() => {
    const d = this.selectedDistrict();
    if (!d) {
      return null;
    }
    const key = normalizeDistrictKey(d.name);
    return this.collectors().find((c) => normalizeDistrictKey(c.district) === key) ?? null;
  });

  selectedDivision = computed(
    () => this.divisions().find((d) => d.id === this.selectedDivisionId()) ?? null
  );

  /** The chain of revenue officers responsible for the current drill selection. */
  officialsChain = computed<RevenueOfficer[]>(() => {
    const out: RevenueOfficer[] = [];
    const district = this.selectedDistrict();
    if (!district) {
      return out;
    }
    const map = this.assignmentMap();

    const collector = this.selectedCollector();
    const collectorMap = map.get(`district_collector:${district.id}`);
    out.push({
      designation: 'District Collector',
      jurisdiction: district.name,
      level: 'District',
      // A mapped AIS officer is authoritative; fall back to the synced name.
      name: collectorMap?.officerName ?? collector?.name ?? null,
      live: this.collectorContacts(),
      icon: LucideIdCard,
      assignType: 'district_collector',
      assignId: district.id,
      service: collectorMap?.officerService,
      mapped: !!collectorMap,
      office: this.collectorateOffice(),
      officerId: collector?.officerId
    });

    const division = this.selectedDivision();
    if (division) {
      const officer = this.divisionOfficers().find((o) => o.divisionId === division.id);
      const divisionMap = map.get(`division_officer:${division.id}`);
      out.push({
        designation: officer?.designation || 'Sub-Collector / Revenue Divisional Officer',
        jurisdiction: division.name,
        level: 'Revenue Division',
        name: divisionMap?.officerName ?? officer?.name ?? null,
        contactUrl: officer?.source && /^https?:\/\//.test(officer.source) ? officer.source : undefined,
        icon: LucideUser,
        assignType: 'division_officer',
        assignId: division.id,
        service: divisionMap?.officerService,
        mapped: !!divisionMap
      });
    }

    const taluk = this.selectedTaluk();
    if (taluk) {
      out.push({
        designation: 'Tahsildar',
        jurisdiction: taluk.name,
        level: 'Taluk',
        name: null,
        icon: LucideUser,
        office: this.talukOfficesList().find((o) => o.talukId === taluk.id) ?? null
      });
    }
    return out;
  });

  selectedTaluk = computed(
    () => this.taluks().find((t) => t.id === this.selectedTalukId()) ?? null
  );

  filteredDistricts = computed(() => {
    const query = this.districtQuery().trim().toLowerCase();
    const list = [...this.districts()].sort((a, b) => a.name.localeCompare(b.name));
    if (!query) {
      return list;
    }
    return list.filter((d) => d.name.toLowerCase().includes(query));
  });

  // ── List column: the current level's children (paged) ───────────────────────
  readonly areaPageSize = 20;
  readonly areaPage = signal(1);

  readonly areaRows = computed<AreaRow[]>(() => {
    const n = (v: number) => v.toLocaleString();
    const t = (k: string) => this.i18n.t(k);
    let rows: AreaRow[];
    if (this.selectedTaluk()) {
      rows = this.villages().map((v) => ({ kind: 'village' as const, id: v.id, title: v.name, meta: '', badge: t('VAO office'), selected: false }));
    } else if (this.selectedDivision() || (this.selectedDistrict() && !this.divisions().length)) {
      rows = this.filteredTaluks().map((tk) => ({
        kind: 'taluk' as const, id: tk.id, title: tk.name, meta: `${t('Tahsildar')} · ${n(tk.villages)} ${t('villages')}`,
        selected: tk.id === this.selectedTalukId(),
      }));
    } else if (this.selectedDistrict()) {
      rows = this.divisions().map((d) => ({
        kind: 'division' as const, id: d.id, title: d.name, meta: `${d.taluks} ${t('taluks')} · ${n(d.villages)} ${t('villages')}`,
        officer: this.subCollectorName(d.id) ?? t('Sub-Collector · not published'),
        selected: d.id === this.selectedDivisionId(),
      }));
    } else {
      rows = [...this.districts()].sort((a, b) => a.name.localeCompare(b.name)).map((d) => ({
        kind: 'district' as const, id: d.id, title: d.name,
        meta: `${d.revenueDivisions} ${t('divisions')} · ${d.taluks} ${t('taluks')} · ${n(d.villages)} ${t('villages')}`,
        selected: false,
      }));
    }
    const q = this.districtQuery().trim().toLowerCase();
    return q ? rows.filter((r) => r.title.toLowerCase().includes(q)) : rows;
  });

  readonly areaView = computed(() => pageSlice(this.areaRows(), this.areaPage(), this.areaPageSize));

  /** Search + page reset whenever the drill level changes. */
  private readonly levelReset = effect(() => {
    this.selectedDistrictId(); this.selectedDivisionId(); this.selectedTalukId();
    untracked(() => { this.areaPage.set(1); this.districtQuery.set(''); });
  });

  readonly areaHeading = computed(() => {
    if (this.selectedTaluk()) return `${this.i18n.t('Villages in')} ${this.selectedTaluk()!.name}`;
    if (this.selectedDivision()) return `${this.i18n.t('Taluks in')} ${this.selectedDivision()!.name}`;
    if (this.selectedDistrict()) return this.divisions().length ? this.i18n.t('Revenue divisions') : this.i18n.t('Taluks');
    return this.i18n.t('All districts');
  });

  readonly areaEmptyText = computed(() => {
    if (this.selectedTaluk()) return this.i18n.t('No villages found.');
    if (this.selectedDivision()) return this.i18n.t('No taluks listed for this division.');
    return this.i18n.t('No taluks listed.');
  });

  readonly searchPlaceholder = computed(() => {
    if (this.selectedTaluk()) return this.i18n.t('Search villages…');
    if (this.selectedDistrict()) return this.i18n.t('Search taluks & divisions…');
    return this.i18n.t('Search districts…');
  });

  pressArea(r: AreaRow): void {
    if (r.kind === 'district') this.selectDistrict(r.id);
    else if (r.kind === 'division') this.selectDivision(r.id);
    else if (r.kind === 'taluk') this.selectTaluk(r.id);
  }

  // ── Rail: the current level ranked by villages (press = drill in) ───────────
  readonly rankTitle = computed(() => {
    if (this.selectedDivision() || this.selectedTaluk()) return this.i18n.t('Taluks');
    if (this.selectedDistrict()) return this.divisions().length ? this.i18n.t('Revenue divisions') : this.i18n.t('Taluks');
    return this.i18n.t('Largest districts');
  });

  readonly rankRows = computed<RankRow[]>(() => {
    const by = (a: RankRow, b: RankRow) => b.value - a.value;
    if (this.selectedDivision() || this.selectedTaluk() || (this.selectedDistrict() && !this.divisions().length)) {
      return this.filteredTaluks().map((tk) => ({ key: `t${tk.id}`, label: tk.name, value: tk.villages })).sort(by);
    }
    if (this.selectedDistrict()) return this.divisions().map((d) => ({ key: `v${d.id}`, label: d.name, value: d.villages })).sort(by);
    return this.districts().map((d) => ({ key: `d${d.id}`, label: d.name, value: d.villages })).sort(by);
  });

  readonly rankSelected = computed(() => {
    if (this.selectedTalukId()) return `t${this.selectedTalukId()}`;
    if (this.selectedDivisionId()) return `v${this.selectedDivisionId()}`;
    return null;
  });

  pickRank(key: string): void {
    const id = Number(key.slice(1));
    if (key[0] === 'd') this.selectDistrict(id);
    else if (key[0] === 'v') this.selectDivision(id);
    else if (key[0] === 't') this.selectTaluk(id);
  }

  filteredTaluks = computed(() => {
    const divisionId = this.selectedDivisionId();
    if (!divisionId) {
      return this.taluks();
    }
    return this.taluks().filter((taluk) => taluk.revenueDivisionId === divisionId);
  });

  /** An open district is its own page (`?district=` is in the canonical address), so it gets its own title. */
  private readonly districtTitle = effect(() => {
    const d = this.selectedDistrict();
    this.i18n.lang();
    untracked(() => this.setDistrictTitle(d));
  });

  private setDistrictTitle(d = this.selectedDistrict()): void {
    if (d) {
      this.meta.set(districtMapMeta(d, this.i18n));
      return;
    }
    // Back to the whole State: only the query changed, so the route's own wording is not set again.
    const { title, data } = this.route.snapshot;
    if (title) this.meta.set({ title: this.i18n.t(title), description: this.i18n.t(data['description']) });
  }

  ngOnInit(): void {
    // The router writes the route's own title just after NavigationEnd: come after it.
    this.router.events.pipe(takeUntilDestroyed(this.destroyRef)).subscribe((e) => {
      if (e instanceof NavigationEnd) queueMicrotask(() => this.setDistrictTitle());
    });
    this.directory.collectors().subscribe({
      next: (collectors) => this.collectors.set(collectors),
      error: () => {}
    });
    this.directory.divisionOfficers().subscribe({
      next: (officers) => this.divisionOfficers.set(officers),
      error: () => {}
    });
    this.ais.list().subscribe({ next: (o) => this.officers.set(o), error: () => {} });
    this.ais.assignments().subscribe({ next: (a) => this.assignments.set(a), error: () => {} });
    this.officeService.points().subscribe({ next: (p) => this.officePoints.set(p), error: () => {} });

    this.jurisdiction.summary().subscribe({
      next: (summary) => {
        this.summary.set(summary);
        this.loading.set(false);
      },
      error: () => {
        this.error.set(this.i18n.t('Could not load jurisdiction summary. Run the database seed if this is a fresh setup.'));
        this.loading.set(false);
      }
    });

    this.jurisdiction.districts().subscribe({
      next: (districts) => {
        this.districts.set(districts);
        this.maxVillages.set(Math.max(1, ...districts.map((d) => d.villages)));
        this.applyDistrictDeepLink();
      },
      error: () => this.error.set(this.i18n.t('Could not load districts.'))
    });
  }

  /**
   * Pre-select a district when arrived at via a deep link such as
   * `/tamil-nadu/map?district=Madurai` (e.g. from a district profile page).
   * Matches on the normalised name so spelling variants still resolve.
   */
  private applyDistrictDeepLink(): void {
    // Follow ?district= for the page's lifetime, so back / forward walk the
    // district selection (the select / reset handlers below write it).
    this.route.queryParamMap.pipe(takeUntilDestroyed(this.destroyRef)).subscribe((qp) => {
      const wanted = qp.get('district');
      if (!wanted) {
        if (this.selectedDistrictId() !== null) this.resetSelection(false);
        return;
      }
      const key = normalizeDistrictKey(wanted);
      const match = this.districts().find((d) => normalizeDistrictKey(d.name) === key);
      if (match && match.id !== this.selectedDistrictId()) this.selectDistrict(match.id, false);
    });
  }

  /** Mirror the open district into the URL (`?district=Madurai`). */
  private syncDistrictUrl(name: string | null): void {
    void this.router.navigate([], { relativeTo: this.route, queryParams: { district: name }, queryParamsHandling: 'merge' });
  }

  setDistrictQuery(value: string): void {
    this.districtQuery.set(value);
  }

  /** Name of the Sub-Collector/RDO for a division — a mapped AIS officer wins over the synced name. */
  subCollectorName(divisionId: number): string | null {
    const mapped = this.assignmentMap().get(`division_officer:${divisionId}`);
    if (mapped) return mapped.officerName;
    return this.divisionOfficers().find((o) => o.divisionId === divisionId)?.name ?? null;
  }

  // ---- AIS officer mapping ----

  openPickerFor(officer: RevenueOfficer): void {
    if (!officer.assignType || officer.assignId == null) return;
    this.pickerTarget.set({
      type: officer.assignType,
      id: officer.assignId,
      label: `${officer.designation} · ${officer.jurisdiction}`
    });
  }

  closePicker(): void {
    this.pickerTarget.set(null);
  }

  onPick(officer: AISOfficer): void {
    const target = this.pickerTarget();
    if (!target) return;
    this.ais.assign(target.type, target.id, officer.id).subscribe({
      next: (assignment) => {
        const next = this.assignments().filter(
          (a) => !(a.targetType === target.type && a.targetId === target.id)
        );
        next.push(assignment);
        this.assignments.set(next);
        this.closePicker();
      },
      error: () => this.closePicker()
    });
  }

  onClear(): void {
    const target = this.pickerTarget();
    if (!target) return;
    this.ais.clearAssignment(target.type, target.id).subscribe({
      next: () => {
        this.assignments.set(
          this.assignments().filter((a) => !(a.targetType === target.type && a.targetId === target.id))
        );
        this.closePicker();
      },
      error: () => this.closePicker()
    });
  }

  selectDistrict(districtId: number, writeUrl = true): void {
    if (this.selectedDistrictId() === districtId) {
      return;
    }
    this.selectedDistrictId.set(districtId);
    if (writeUrl) this.syncDistrictUrl(this.districts().find((d) => d.id === districtId)?.name ?? null);
    this.selectedDivisionId.set(null);
    this.selectedTalukId.set(null);
    this.villageBoundaries.set(null);
    this.divisions.set([]);
    this.taluks.set([]);
    this.villages.set([]);

    this.districtOffices.set(null);
    this.officesLoading.set(true);
    this.officeService.byDistrict(districtId).subscribe({
      next: (offices) => {
        this.districtOffices.set(offices);
        this.officesLoading.set(false);
      },
      error: () => this.officesLoading.set(false)
    });

    this.jurisdiction.revenueDivisions(districtId).subscribe({
      next: (items) => this.divisions.set(items)
    });
    this.jurisdiction.taluks(districtId).subscribe({
      next: (items) => this.taluks.set(items)
    });
  }

  selectDivision(divisionId: number): void {
    this.selectedDivisionId.set(this.selectedDivisionId() === divisionId ? null : divisionId);
    this.selectedTalukId.set(null);
    this.villageBoundaries.set(null);
    this.villages.set([]);
  }

  selectTaluk(talukId: number): void {
    this.selectedTalukId.set(talukId);
    const taluk = this.taluks().find((t) => t.id === talukId);
    if (taluk?.revenueDivisionId) {
      this.selectedDivisionId.set(taluk.revenueDivisionId);
    }
    this.villages.set([]);
    this.villagesLoading.set(true);
    this.jurisdiction.villages(talukId, 200).subscribe({
      next: (items) => {
        this.villages.set(items);
        this.villagesLoading.set(false);
      },
      error: () => this.villagesLoading.set(false)
    });

    // Village boundary polygons (empty until this district's villages are synced from TNGIS).
    this.villageBoundaries.set(null);
    this.tngis.villageBoundaries(talukId).subscribe({
      next: (fc) => this.villageBoundaries.set(fc),
      error: () => this.villageBoundaries.set(null)
    });
  }

  /** Breadcrumb: keep the district, clear the levels below it. */
  backToDistrict(): void {
    this.selectedDivisionId.set(null);
    this.selectedTalukId.set(null);
    this.villageBoundaries.set(null);
    this.villages.set([]);
  }

  /** Breadcrumb: keep the division, clear the taluk below it. */
  backToDivision(): void {
    this.selectedTalukId.set(null);
    this.villageBoundaries.set(null);
    this.villages.set([]);
  }

  resetSelection(writeUrl = true): void {
    if (writeUrl && this.selectedDistrictId() !== null) this.syncDistrictUrl(null);
    this.selectedDistrictId.set(null);
    this.selectedDivisionId.set(null);
    this.selectedTalukId.set(null);
    this.villageBoundaries.set(null);
    this.divisions.set([]);
    this.taluks.set([]);
    this.villages.set([]);
    this.districtOffices.set(null);
    this.officesView.set('areas');
  }
}
