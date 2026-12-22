import { MetaService } from '../../core/meta/meta.service';
import { districtMeta } from '../../core/meta/page-meta';
import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { NgTemplateOutlet } from '@angular/common';
import { HlmAvatarImports } from '@spartan-ng/helm/avatar';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { BreadcrumbComponent } from '../../ui/detail/breadcrumb.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { injectDetailI18n } from '../../ui/detail/detail.i18n';
import { DisplayCasePipe } from '../../ui/display-text';
import { PanelComponent } from '../../ui/panel.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import {
  LucideDynamicIcon, LucideMapPin, LucideCalendar,
  LucideUsers, LucideTrendingUp, LucideIndianRupee, LucideExternalLink,
  LucideMegaphone, LucideBookmark, LucideFlag, LucideInfo,
  LucideArrowRight, LucideIdCard, LucideUser, LucideShield,
  LucideChevronRight, LucideCompass, LucideNavigation, LucideTrainFront,
  LucidePlane, LucideAnchor, LucideStar, LucideTag, LucideBuilding2,
  // Dynamic issue-category icons ([lucideIcon]="c.icon" / "i.categoryIcon") —
  // must mirror the set registered by the issues-list/issue-detail components.
  LucideConstruction, LucideLightbulb, LucideDroplets, LucideZap, LucideWaves,
  LucideRoute, LucideTrafficCone, LucideDam, LucideCloudRain,
  LucideTrash2, LucideHeartPulse, LucideBus, LucideShoppingCart, LucideBookOpen,
  LucideLandPlot, LucideLeaf, LucideTriangleAlert, LucideCircleEllipsis,
  LucideShieldAlert, LucideDog, LucideFence, LucideSiren,
  // Dynamic landmark/geography icons (categoryIcon()).
  LucideSun, LucideCloud, LucideImage, LucideLandmark, LucideDatabase,
  provideLucideIcons
} from '@lucide/angular';
import { DistrictProfile } from '../../core/districts/district.models';
import { DistrictRepresentatives } from '../../core/districts/representatives.models';
import { DistrictsService } from '../../core/districts/districts.service';
import { IssueService } from '../../core/issues/issue.service';
import { Issue, IssuePoint, IssueSummary, displayStatusMeta } from '../../core/issues/issue.models';
import { IssuesMapComponent } from '../issues/issues-map.component';
import { IssueStatusBadgeComponent } from '../../shared/issues/issue-status-badge.component';
import { OfficeService } from '../../core/offices/office.service';
import { DistrictOffices } from '../../core/offices/office.models';
import { DirectoryService } from '../../core/directory/directory.service';
import { DistrictCollector } from '../../core/directory/directory.models';
import { PoliceService } from '../../core/police/police.service';
import { PoliceUnit } from '../../core/police/police.models';
import { AreaTodayComponent } from '../../shared/area/area-today.component';
import { FollowDistrictComponent } from '../../shared/area/follow-district.component';
import { PoliceChainComponent } from '../police/police-chain.component';
import { LiveContactSet, LiveContactsService } from '../../core/live-contacts/live-contacts.service';
import { LiveContactComponent, LiveSourceComponent } from '../../shared/live-contacts/live-contacts.component';
import { HeritageService } from '../../core/heritage/heritage.service';
import { HeritageDistrictIdentity, HeritageSite, eraMeta } from '../../core/heritage/heritage.models';

@Component({
  selector: 'app-district-detail',
  imports: [RouterLink, NgTemplateOutlet, IssuesMapComponent, IssueStatusBadgeComponent, LucideDynamicIcon,
    HlmAvatarImports, HlmBadge, HlmButton,
    AsyncComponent, BreadcrumbComponent, DetailPageComponent, DisplayCasePipe, ListCardComponent, NoticeComponent,
    PageHeaderComponent, PanelComponent, SourceNoteComponent, StatTileComponent,
    LucideMapPin, LucideCalendar, LucideExternalLink, LucideMegaphone,
    LucideBookmark, LucideFlag, LucideArrowRight,
    LucideIdCard, LucideUser, LucideShield, LiveContactComponent, LiveSourceComponent,
    LucideChevronRight, LucideCompass, LucideNavigation, LucideTrainFront,
    LucidePlane, LucideAnchor, PoliceChainComponent, AreaTodayComponent, FollowDistrictComponent],
  providers: [provideLucideIcons(LucideTag, LucideMegaphone, LucideMapPin, LucideUsers,
    LucideTrendingUp, LucideBuilding2, LucideShield,
    // Issue-category icons resolved dynamically via [lucideIcon].
    LucideConstruction, LucideLightbulb, LucideDroplets, LucideZap, LucideWaves,
    LucideRoute, LucideTrafficCone, LucideDam, LucideCloudRain, LucideAnchor,
    LucideTrash2, LucideHeartPulse, LucideBus, LucideShoppingCart, LucideBookOpen,
    LucideLandPlot, LucideLeaf, LucideTriangleAlert, LucideCircleEllipsis,
    LucideShieldAlert, LucideDog, LucideFence, LucideSiren,
    // Landmark/geography icons returned by categoryIcon().
    LucideStar, LucideCompass, LucideSun, LucideCloud, LucideImage,
    LucideLandmark, LucideDatabase)],
  templateUrl: './district-detail.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './district-detail.component.css'
})
export class DistrictDetailComponent implements OnInit {
  private readonly route = inject(ActivatedRoute);
  readonly i18n = injectDetailI18n();
  private readonly router = inject(Router);
  private readonly meta = inject(MetaService);
  private readonly service = inject(DistrictsService);
  private readonly issueService = inject(IssueService);
  private readonly officeService = inject(OfficeService);
  private readonly directoryService = inject(DirectoryService);
  private readonly policeService = inject(PoliceService);
  private readonly heritageService = inject(HeritageService);

  loading = signal(true);
  notFound = signal(false);
  error = signal('');
  district = signal<DistrictProfile | null>(null);
  representatives = signal<DistrictRepresentatives | null>(null);
  issueSummary = signal<IssueSummary | null>(null);
  recentIssues = signal<Issue[]>([]);
  /** Located issues for this district, plotted on the embedded mini-map. */
  mapPoints = signal<IssuePoint[]>([]);
  offices = signal<DistrictOffices | null>(null);
  collector = signal<DistrictCollector | null>(null);
  policeUnits = signal<PoliceUnit[]>([]);
  /** The district's police district node (or, for Chennai, its commissionerate) in the official structure. */
  readonly policeOrgSlug = computed(() => {
    const us = this.policeUnits();
    return (us.find((u) => u.unitType === 'District' && u.orgUnitSlug) ?? us.find((u) => u.orgUnitSlug))?.orgUnitSlug ?? null;
  });
  private readonly liveContacts = inject(LiveContactsService);
  readonly collectorContacts = signal<LiveContactSet | null>(null);
  readonly policeContacts = signal<Map<number, LiveContactSet>>(new Map());
  readonly policeSource = computed(() => this.policeContacts().values().next().value ?? null);
  /** Heritage identity: GI-registered products + geocoded heritage sites. */
  heritageIdentity = signal<HeritageDistrictIdentity | null>(null);
  heritageSites = signal<HeritageSite[]>([]);

  readonly displayStatusMeta = displayStatusMeta;
  readonly eraMeta = eraMeta;

  /** Icons handed to patterns (ui-stat-tile / ui-notice take icon classes). */
  readonly icons = { users: LucideUsers, rupee: LucideIndianRupee, info: LucideInfo, idCard: LucideIdCard, mapPin: LucideMapPin };

  private slug = '';

  /** One state for the whole page body: skeleton → not found / error → profile. */
  readonly state = computed<AsyncState>(() =>
    this.loading() ? 'loading' : this.notFound() ? 'empty' : this.error() ? 'error' : 'ready');

  ngOnInit(): void {
    // Reload on param change so navigating between districts works without re-init.
    this.route.paramMap.subscribe((params) => this.load(params.get('slug') ?? ''));
  }

  /** Retry after a load error. */
  reload(): void {
    this.load(this.slug);
  }

  private load(slug: string): void {
    this.slug = slug;
    this.loading.set(true);
    this.notFound.set(false);
    this.error.set('');
    this.district.set(null);
    this.representatives.set(null);
    this.issueSummary.set(null);
    this.recentIssues.set([]);
    this.mapPoints.set([]);
    this.offices.set(null);
    this.collector.set(null);
    this.collectorContacts.set(null);
    this.policeUnits.set([]);
    this.policeContacts.set(new Map());
    this.heritageIdentity.set(null);
    this.heritageSites.set([]);
    if (!slug) {
      this.loading.set(false);
      this.notFound.set(true);
      this.meta.noindex();
      return;
    }
    this.service.get(slug).subscribe({
      next: (d) => {
        this.district.set(d);
        this.loading.set(false);
        // Some districts' name_local holds the English name in capitals; only
        // use it when it really is Tamil script.
        const local = /[\u0B80-\u0BFF]/.test(d.nameLocal ?? '') ? d.nameLocal : '';
        const name = this.i18n.pick(d.name, local);
        this.meta.set(districtMeta(d, name, this.i18n));
        this.loadExtras(slug, d);
      },
      error: (e) => {
        this.loading.set(false);
        if (e?.status === 404) {
          this.notFound.set(true);
          this.meta.noindex();
        } else {
          this.error.set('Could not load this district. Please try again.');
        }
      }
    });
  }

  /** Load the supplementary per-district sections once the profile is known. */
  private loadExtras(slug: string, d: DistrictProfile): void {
    // Heritage identity — GI products + geocoded sites (both degrade quietly).
    this.heritageService.districtIdentity(d.id).subscribe({
      next: (h) => this.heritageIdentity.set(h),
      error: () => {}
    });
    this.heritageService.list({ district: d.id }).subscribe({
      next: (sites) => this.heritageSites.set(sites),
      error: () => {}
    });
    this.service.representatives(slug).subscribe({
      next: (r) => this.representatives.set(r),
      error: () => this.representatives.set({ assembly: [], parliamentary: [] })
    });

    this.issueService.summary(d.id).subscribe({
      next: (s) => this.issueSummary.set(s),
      error: () =>
        this.issueSummary.set({ total: 0, unverified: 0, verified: 0, fixPending: 0, resolved: 0, disputed: 0, byCategory: [], corruption: { total: 0, totalDemanded: 0, totalPaid: 0 } })
    });

    this.issueService.list({ districtId: d.id, limit: 5 }).subscribe({
      next: (issues) => this.recentIssues.set(issues),
      error: () => this.recentIssues.set([])
    });

    // Located issues for the embedded mini-map (real GPS or AC-centroid fallback).
    this.issueService.points({ districtId: d.id }).subscribe({
      next: (pts) => this.mapPoints.set(pts),
      error: () => this.mapPoints.set([])
    });

    this.officeService.byDistrict(d.id).subscribe({
      next: (o) => this.offices.set(o),
      error: () => this.offices.set(null)
    });

    // District Collector (from the tn.gov.in directory) is matched by district name.
    this.directoryService.collectors().subscribe({
      next: (cs) => {
        const norm = (x: string) => x.toLowerCase().replace(/[^a-z0-9]/g, '');
        this.collector.set(cs.find((c) => norm(c.district) === norm(d.name)) ?? null);
      },
      error: () => this.collector.set(null)
    });
    // The Collector's phone/email are fetched live from tn.gov.in (never stored).
    this.collectorContacts.set(this.liveContacts.collector(d.id));

    // Police leadership (district head shown prominently; full roster on the police page).
    this.policeService.byDistrict(d.id).subscribe({
      next: (units) => {
        this.policeUnits.set(units);
        this.policeContacts.set(new Map(units.filter((u) => u.head).map((u) => [u.id, this.liveContacts.policeUnit(u.id)] as const)));
      },
      error: () => this.policeUnits.set([])
    });
  }

  /** The office's official contact page (phone/email are never stored). */
  officialPage(o: { source?: string; website?: string }): string | null {
    return [o.source, o.website].find((u) => !!u && /^https?:\/\//.test(u)) ?? null;
  }

  /** Open an issue picked from the embedded mini-map. */
  openIssue(id: number): void {
    void this.router.navigate(['/issues', id]);
  }

  /** Trim the boilerplate tail ("…, TAMILNADU, INDIA - pin") from an office address. */
  tidyAddress(addr: string): string {
    return addr
      .replace(/,?\s*(TAMIL\s*NADU|TAMILNADU)\b/gi, '')
      .replace(/,?\s*INDIA\b/gi, '')
      .replace(/\s*-\s*\d{6}\b/g, '')
      .replace(/\s*,\s*,/g, ',')
      .replace(/[,\s]+$/g, '')
      .replace(/^[,\s]+/g, '')
      .trim();
  }

  showLocal(d: DistrictProfile): boolean {
    return !!d.nameLocal && d.nameLocal.toLowerCase() !== d.name.toLowerCase();
  }

  /** `lang` for the local name: Tamil only when it really is Tamil script
   *  (some rows hold the English name in capitals). */
  localLang(name?: string): string | null {
    return /[\u0B80-\u0BFF]/.test(name ?? '') ? 'ta' : null;
  }

  fmt(n?: number): string {
    if (!n) return '—';
    return new Intl.NumberFormat('en-IN').format(Math.round(n));
  }

  /** Compose a one-line office address from its parts. */
  addressLine(o: { address?: string; city?: string; pincode?: string }): string {
    const base = [o.address, o.city].filter(Boolean).join(', ');
    return o.pincode ? `${base} - ${o.pincode}` : base;
  }

  categoryIcon(category?: string): string {
    switch ((category || '').toLowerCase()) {
      case 'temple': return 'star';
      case 'pilgrimage': return 'star';
      case 'fort': return 'shield';
      case 'beach': return 'sun';
      case 'hill station': return 'cloud';
      case 'museum': return 'image';
      case 'heritage': return 'landmark';
      case 'wildlife': return 'compass';
      case 'dam': return 'database';
      default: return 'map-pin';
    }
  }

  /** Strip the protocol for a compact source label. */
  sourceLabel(url?: string): string {
    if (!url) return '';
    return url.replace(/^https?:\/\//, '').replace(/\/$/, '');
  }
}
