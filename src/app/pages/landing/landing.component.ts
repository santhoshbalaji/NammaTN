import { Component, OnInit, PLATFORM_ID, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { DOCUMENT, isPlatformBrowser } from '@angular/common';
import { RouterLink } from '@angular/router';
import {
  LucideDynamicIcon,
  LucideMegaphone,
  LucideBuilding,
  LucideMap,
  LucideUsers,
  LucideSend,
  LucideCircleCheck,
  LucideArrowRight,
  LucideLockOpen,
  LucideEye,
  LucideTag,
  LucideWallet, LucideShield, LucideHandCoins, LucideMessagesSquare,
  LucideSearch, LucideMapPin, LucideScale,
  LucideConstruction, LucideLightbulb, LucideDroplets, LucideZap, LucideWaves,
  LucideRoute, LucideTrafficCone, LucideDam, LucideCloudRain, LucideBuilding2, LucideAnchor,
  LucideTrash2, LucideHeartPulse, LucideBus, LucideShoppingCart, LucideBookOpen,
  LucideLandPlot, LucideLeaf, LucideTriangleAlert, LucideCircleEllipsis,
  LucideShieldAlert, LucideDog, LucideFence, LucideSiren,
  LucideShieldCheck, LucideBell, LucideAward, LucideLandmark,
  LucideCheckCheck, LucideCamera,
  provideLucideIcons,
  type LucideIcon,
} from '@lucide/angular';
import type { EChartsOption } from 'echarts';
import { DepartmentService } from '../../core/departments/department.service';
import { Department } from '../../core/departments/department.models';
import { DistrictsService } from '../../core/districts/districts.service';
import { DistrictCard } from '../../core/districts/district.models';
import { SchemeService } from '../../core/schemes/scheme.service';
import { HospitalService } from '../../core/hospitals/hospital.service';
import { Issue, IssueCategory, IssueSummary } from '../../core/issues/issue.models';
import { issueCategoryStyle } from '../../core/issues/issue-category-style';
import { IssueService } from '../../core/issues/issue.service';
import { WelcomeMapComponent } from './welcome-map.component';
import { HeritageService } from '../../core/heritage/heritage.service';
import { HERITAGE_ERAS, HeritageSummary, eraMeta } from '../../core/heritage/heritage.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { VisitorsService } from '../../core/visitors/visitors.service';
import { MetaService } from '../../core/meta/meta.service';
import { AppConfigService } from '../../core/config/app-config.service';
import { ThemeService } from '../../core/theme/theme.service';
import { tokenColor, clearTokenColorCache } from '../../core/theme/token-color';
import { ThemeToggleComponent } from '../../shared/theme/theme-toggle.component';
import { EchartComponent } from '../../shared/charts/echart.component';
import { AnnouncementsService } from '../../core/announcements/announcements.service';
import { GovernmentScorecard } from '../../core/announcements/announcements.models';
import { DELIVERY_STAGES } from '../../core/announcements/delivery-stages';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmProgress, HlmProgressIndicator } from '@spartan-ng/helm/progress';
import { HlmToggleGroup, HlmToggleGroupItem } from '@spartan-ng/helm/toggle-group';
import { StatTileComponent, type StatTone } from '../../ui/stat-tile.component';
import { NoticeComponent } from '../../ui/notice.component';
import { CountUpDirective } from './count-up.directive';
import { RevealDirective } from './reveal.directive';

/** A tappable report-category quick-start chip in the hero starter. */
interface CategoryChip {
  slug: string;
  label: string;
  labelTa: string;
  icon: LucideIcon;
}

/** One tile in the secondary "Beyond issues" module grid. */
interface BeyondModule {
  icon: LucideIcon;
  label: string;
  labelTa: string;
  desc: string;
  descTa: string;
  link: string;
  /** Token reference tinting the icon square, e.g. `var(--earth-blue)`. */
  accent: string;
}

/** A canonical step in the "how a report moves" tracker explainer. */
interface TrackerStep {
  name: string;
  nameTa: string;
  desc: string;
  descTa: string;
  colorVar: string;
  verified?: boolean;
}

/** Funnel stage display metadata (counts are computed from the live summary). */
interface FunnelMeta {
  key: 'reported' | 'verified' | 'fixing' | 'resolved';
  label: string;
  labelTa: string;
  icon: LucideIcon;
  tone: StatTone;
}

/**
 * Public landing page — the anonymous front door to NammaTN. The page is
 * issue-first: reporting and tracking a civic grievance is the primary job,
 * made tactile in the hero (category quick-start) and proven in the "tracked in
 * the open" section. The portal's growing breadth (departments, hospitals,
 * schemes, heritage…) is surfaced subtly — a quiet live-numbers ribbon and a
 * secondary "Beyond issues" section — so the page scales as modules multiply
 * without ever crowding the primary flow. Logged-in users never see this.
 */
@Component({
  selector: 'app-landing',
  imports: [
    RouterLink, WelcomeMapComponent, LucideDynamicIcon, ThemeToggleComponent,
    CountUpDirective, RevealDirective, EchartComponent,
    HlmButton, HlmBadge, HlmCard, HlmProgress, HlmProgressIndicator, HlmToggleGroup, HlmToggleGroupItem,
    StatTileComponent, NoticeComponent,
  ],
  providers: [provideLucideIcons(
    LucideConstruction, LucideLightbulb, LucideDroplets, LucideZap, LucideWaves,
    LucideRoute, LucideTrafficCone, LucideDam, LucideCloudRain, LucideBuilding2, LucideAnchor,
    LucideTrash2, LucideHeartPulse, LucideBus, LucideShoppingCart, LucideBookOpen,
    LucideLandPlot, LucideLeaf, LucideTriangleAlert, LucideCircleEllipsis, LucideTag,
    LucideShieldAlert, LucideDog, LucideFence, LucideSiren, LucideLandmark,
    LucideShieldCheck, LucideBell, LucideAward,
  )],
  templateUrl: './landing.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './landing.component.css',
})
export class LandingComponent implements OnInit {
  private readonly issues = inject(IssueService);
  private readonly departmentsApi = inject(DepartmentService);
  private readonly districtsApi = inject(DistrictsService);
  private readonly schemes = inject(SchemeService);
  private readonly hospitals = inject(HospitalService);
  private readonly heritageApi = inject(HeritageService);
  private readonly announcements = inject(AnnouncementsService);
  private readonly meta = inject(MetaService);
  private readonly appConfig = inject(AppConfigService);
  private readonly theme = inject(ThemeService);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  private readonly doc = inject(DOCUMENT);
  readonly i18n = inject(I18nService);
  readonly visitors = inject(VisitorsService);

  /** Open-data footer link — gated on the `openData` flag (defaults on). */
  readonly showOpenData = computed(() => {
    this.appConfig.config();
    return this.appConfig.featureFlag('openData', true);
  });

  /** Quiet footer-only entry; intentionally absent from the welcome hero. */
  readonly showProductFeedback = computed(() => {
    this.appConfig.config();
    return this.appConfig.featureFlag('productFeedback', false);
  });

  readonly catStyle = issueCategoryStyle;

  // ── Live platform data (all public, fetched client-only) ──────────────────
  readonly summary = signal<IssueSummary | null>(null);
  readonly departments = signal<Department[]>([]);
  readonly deptCount = computed(() => this.departments().length || null);
  readonly districts = signal<DistrictCard[]>([]);
  readonly districtCount = computed(() => this.districts().length || null);
  readonly schemeCount = signal<number | null>(null);
  readonly hospitalCount = signal<number | null>(null);
  readonly heritageSummary = signal<HeritageSummary | null>(null);
  readonly scorecard = signal<GovernmentScorecard | null>(null);
  /** Category taxonomy → resolves a report category to its responsible department. */
  readonly issueCategories = signal<IssueCategory[]>([]);
  /** Newest public issues — the source for the hero's live-activity feed. */
  readonly recentIssues = signal<Issue[]>([]);
  /** Rotating window offset for the 3-row live feed. */
  readonly feedOffset = signal(0);

  // ── Hero map layer (live issues / heritage) ───────────────────────────────
  readonly heroLayer = signal<'issues' | 'heritage'>('issues');
  readonly heritageEras = HERITAGE_ERAS;
  readonly eraMeta = eraMeta;

  readonly icons = {
    megaphone: LucideMegaphone,
    search: LucideSearch,
    map: LucideMap,
    lockOpen: LucideLockOpen,
    arrowRight: LucideArrowRight,
    tag: LucideTag,
    eye: LucideEye,
    building: LucideBuilding2,
    wallet: LucideWallet,
    heartPulse: LucideHeartPulse,
    shield: LucideShield,
    handCoins: LucideHandCoins,
    messages: LucideMessagesSquare,
    mapPin: LucideMapPin,
    scale: LucideScale,
    users: LucideUsers,
    send: LucideSend,
    circleCheck: LucideCircleCheck,
    checkCheck: LucideCheckCheck,
    camera: LucideCamera,
    landmark: LucideLandmark,
    award: LucideAward,
    droplets: LucideDroplets,
    zap: LucideZap,
    trash: LucideTrash2,
    construction: LucideConstruction,
    route: LucideRoute,
    shieldAlert: LucideShieldAlert,
    building1: LucideBuilding,
  };

  // ── Hero: report-category quick-start ─────────────────────────────────────
  readonly categoryChips: CategoryChip[] = [
    { slug: 'roads-potholes', label: 'Roads', labelTa: 'சாலைகள்', icon: LucideConstruction },
    { slug: 'water-supply', label: 'Water', labelTa: 'தண்ணீர்', icon: LucideDroplets },
    { slug: 'electricity', label: 'Power', labelTa: 'மின்சாரம்', icon: LucideZap },
    { slug: 'garbage-sanitation', label: 'Garbage', labelTa: 'குப்பை', icon: LucideTrash2 },
    { slug: 'women-safety', label: 'Safety', labelTa: 'பாதுகாப்பு', icon: LucideShieldAlert },
    { slug: 'corruption-bribery', label: 'Bribery', labelTa: 'லஞ்சம்', icon: LucideHandCoins },
  ];

  // ── Funnel — the issue lifecycle, counts from the live summary ────────────
  private readonly funnelMeta: FunnelMeta[] = [
    { key: 'reported', label: 'Reported', labelTa: 'புகாரளிக்கப்பட்டது', icon: LucideMegaphone, tone: 'reported' },
    { key: 'verified', label: 'Community-verified', labelTa: 'சமூகத்தால் சரிபார்க்கப்பட்டது', icon: LucideUsers, tone: 'verified' },
    { key: 'fixing', label: 'Fix reported', labelTa: 'சரிசெய்ததாக அறிவிப்பு', icon: LucideSend, tone: 'pending' },
    { key: 'resolved', label: 'Resolved & verified', labelTa: 'தீர்க்கப்பட்டு சரிபார்க்கப்பட்டது', icon: LucideCircleCheck, tone: 'resolved' },
  ];
  /** Cumulative funnel: total ≥ reached-verified ≥ reached-fix ≥ resolved. */
  readonly funnelStages = computed(() => {
    const s = this.summary();
    const total = s?.total ?? null;
    const counts: Record<FunnelMeta['key'], number | null> = {
      reported: total,
      verified: s ? s.verified + s.fixPending + s.resolved : null,
      fixing: s ? s.fixPending + s.resolved : null,
      resolved: s?.resolved ?? null,
    };
    return this.funnelMeta.map((m) => {
      const count = counts[m.key];
      const pct = total && count != null && total > 0 ? Math.round((count / total) * 100) : 0;
      return { ...m, count, pct };
    });
  });

  /** Top five reported categories with their associated department classification. */
  readonly topCats = computed(() => {
    const s = this.summary();
    if (!s?.byCategory?.length) return [];
    const top = [...s.byCategory].sort((a, b) => b.count - a.count).slice(0, 5);
    const max = top.reduce((m, c) => Math.max(m, c.count), 0) || 1;
    return top.map((c) => ({
      ...c,
      pct: Math.round((c.count / max) * 100),
      style: this.catStyle(c.slug),
      dept: this.catDept(c.slug),
    }));
  });

  /** Resolve a category slug → responsible department name (public join). */
  private catDept(slug: string): string {
    const cat = this.issueCategories().find((c) => c.slug === slug);
    if (!cat?.departmentSlug) return '';
    const dep = this.departments().find((d) => d.id === cat.departmentSlug);
    return dep?.shortName || dep?.name || '';
  }

  /** Overall resolution rate (resolved / total), as a whole percent. */
  readonly resolutionPct = computed(() => {
    const s = this.summary();
    return s && s.total > 0 ? Math.round((s.resolved / s.total) * 100) : null;
  });

  // ── Status breakdown (donut + legend), from the live summary ──────────────
  private readonly statusMeta: { key: 'resolved' | 'fixPending' | 'verified' | 'unverified' | 'disputed'; label: string; labelTa: string; colorVar: string }[] = [
    { key: 'resolved', label: 'Resolved', labelTa: 'தீர்க்கப்பட்டது', colorVar: '--status-resolved-fg' },
    { key: 'fixPending', label: 'Fix reported', labelTa: 'சரிசெய்ததாக அறிவிப்பு', colorVar: '--status-pending-fg' },
    { key: 'verified', label: 'Verified', labelTa: 'சரிபார்க்கப்பட்டது', colorVar: '--status-verified-fg' },
    { key: 'unverified', label: 'Awaiting verification', labelTa: 'சரிபார்ப்புக்கு காத்திருக்கிறது', colorVar: '--text-muted' },
    { key: 'disputed', label: 'Disputed', labelTa: 'மறுக்கப்பட்டது', colorVar: '--status-critical-fg' },
  ];
  readonly statusBuckets = computed(() => {
    const s = this.summary();
    if (!s) return [];
    return this.statusMeta
      .map((m) => ({ ...m, value: (s[m.key] as number) ?? 0 }))
      .filter((b) => b.value > 0);
  });
  readonly statusDonutOption = computed<EChartsOption | null>(() => {
    this.theme.resolved();
    clearTokenColorCache();
    const buckets = this.statusBuckets();
    const lang = this.i18n.lang();
    if (!buckets.length) return null;
    return {
      tooltip: { trigger: 'item', formatter: '{b}: {c}' },
      series: [{
        type: 'pie',
        radius: ['60%', '86%'],
        center: ['50%', '50%'],
        avoidLabelOverlap: false,
        label: { show: false },
        labelLine: { show: false },
        itemStyle: { borderColor: tokenColor('--surface-card'), borderWidth: 2 },
        data: buckets.map((b) => ({
          name: lang === 'ta' ? b.labelTa : b.label,
          value: b.value,
          itemStyle: { color: tokenColor(b.colorVar) },
        })),
      }],
    };
  });

  // ── Commitments by delivery stage (no grade: a stage is what an official document proves) ──
  readonly stageBar = computed(() => {
    const sc = this.scorecard();
    if (!sc?.overall.total) return [];
    return DELIVERY_STAGES.map((s) => {
      const n = sc.overall.stages?.[s.key] ?? 0;
      return { ...s, n, pct: (n * 100) / sc.overall.total };
    });
  });

  // ── Sample tracker — an illustrative "how a report moves" explainer ───────
  // (Per-step timestamps aren't exposed publicly yet, so this teaches the
  // citizen-led flow rather than replaying one live issue.)
  readonly trackerSteps: TrackerStep[] = [
    { name: 'Reported', nameTa: 'புகாரளிக்கப்பட்டது', desc: 'Filed with a photo and GPS location by a citizen.', descTa: 'புகைப்படம் மற்றும் இட விவரத்துடன் ஒரு குடிமகனால் பதிவு செய்யப்பட்டது.', colorVar: 'var(--status-reported-fg)' },
    { name: 'Verified by 3 neighbours', nameTa: '3 அண்டை வீட்டாரால் சரிபார்க்கப்பட்டது', desc: "Nearby citizens confirmed it — the report is now trusted.", descTa: 'அருகிலுள்ள குடிமக்கள் உறுதிப்படுத்தினர் — புகார் இப்போது நம்பகமானது.', colorVar: 'var(--status-verified-fg)', verified: true },
    { name: 'Mapped for public reference', nameTa: 'பொதுக் குறிப்புக்காக வகைப்படுத்தப்பட்டது', desc: 'NammaTN identifies the relevant authority; the report is not sent to that office.', descTa: 'நம்ம TN தொடர்புடைய அதிகார அமைப்பை அடையாளப்படுத்துகிறது; புகார் அந்த அலுவலகத்திற்கு அனுப்பப்படுவதில்லை.', colorVar: 'var(--status-pending-fg)' },
    { name: 'Reporter marks it fixed', nameTa: 'புகார்தாரர் சரிசெய்யப்பட்டதாகக் குறிப்பிடுகிறார்', desc: 'The reporter says the problem was fixed and shares what changed.', descTa: 'பிரச்சனை சரிசெய்யப்பட்டதாக புகார்தாரர் தெரிவித்து, என்ன மாறியது என்பதைப் பகிர்கிறார்.', colorVar: 'var(--status-disputed-fg)' },
    { name: 'Fix verified by the community', nameTa: 'சரிசெய்தல் சமூகத்தால் சரிபார்க்கப்பட்டது', desc: 'Neighbours confirm the fix in the open.', descTa: 'அக்கம்பக்கத்தினர் சரிசெய்ததை வெளிப்படையாக உறுதிப்படுத்துகிறார்கள்.', colorVar: 'var(--status-resolved-fg)' },
  ];

  // ── Subtle live-data ribbon — the portal's breadth in one quiet line ──────
  readonly ribbonItems = computed(() => [
    { icon: this.icons.building, value: this.deptCount(), label: 'departments', labelTa: 'துறைகள்', link: '/government', query: null },
    { icon: this.icons.mapPin, value: this.districtCount(), label: 'districts', labelTa: 'மாவட்டங்கள்', link: '/tamil-nadu', query: null },
    { icon: this.icons.scale, value: 234, label: 'constituencies', labelTa: 'தொகுதிகள்', link: '/tamil-nadu', query: null },
    { icon: this.icons.heartPulse, value: this.hospitalCount(), label: 'hospitals', labelTa: 'மருத்துவமனைகள்', link: '/hospitals', query: null },
    { icon: this.icons.handCoins, value: this.schemeCount(), label: 'schemes', labelTa: 'திட்டங்கள்', link: '/announcements', query: { type: 'scheme' } },
    { icon: this.icons.landmark, value: this.heritageSummary()?.total ?? null, label: 'heritage sites', labelTa: 'மரபுத் தளங்கள்', link: '/heritage', query: null },
  ]);

  // ── Secondary "Beyond issues" module grid ─────────────────────────────────
  readonly beyondModules: BeyondModule[] = [
    { icon: LucideWallet, label: 'Budget & spending', labelTa: 'நிதி & செலவினம்', desc: 'Where the money goes', descTa: 'பணம் எங்கு செல்கிறது', link: '/budget', accent: 'var(--earth-blue)' },
    { icon: LucideHeartPulse, label: 'Health', labelTa: 'சுகாதாரம்', desc: 'Government hospitals', descTa: 'அரசு மருத்துவமனைகள்', link: '/hospitals', accent: 'var(--earth-clay)' },
    { icon: LucideShield, label: 'Police & safety', labelTa: 'காவல் & பாதுகாப்பு', desc: 'Stations & services', descTa: 'நிலையங்கள் & சேவைகள்', link: '/police/stations', accent: 'var(--blue-600)' },
    { icon: LucideHandCoins, label: 'Commitments & delivery', labelTa: 'வாக்குறுதிகள் & செயலாக்கம்', desc: 'Promises, budget announcements & schemes', descTa: 'வாக்குறுதிகள், நிதிநிலை அறிவிப்புகள் & திட்டங்கள்', link: '/announcements', accent: 'var(--earth-plum)' },
    { icon: LucideDroplets, label: 'Water & dams', labelTa: 'நீர்நிலைகள் & அணைகள்', desc: 'Bodies & storage', descTa: 'நீர்நிலைகள் & சேமிப்பு', link: '/water-resources', accent: 'var(--earth-teal)' },
    { icon: LucideRoute, label: 'Roads & highways', labelTa: 'சாலைகள் & நெடுஞ்சாலைகள்', desc: 'Network & scorecard', descTa: 'வலையமைப்பு & மதிப்பீடு', link: '/roads', accent: 'var(--earth-ochre)' },
    { icon: LucideMessagesSquare, label: 'NammaTN Makkal Arangam', labelTa: 'நம்ம TN மக்கள் அரங்கம்', desc: 'Petitions & consultations', descTa: 'மனுக்கள் & ஆலோசனைகள்', link: '/makkal-arangam', accent: 'var(--earth-green)' },
    { icon: LucideLandmark, label: 'Heritage', labelTa: 'மரபு', desc: 'Monuments & history', descTa: 'நினைவுச்சின்னங்கள் & வரலாறு', link: '/heritage', accent: 'var(--earth-brown)' },
  ];

  // ── Live activity ticker — one recent report at a time, subtly rotating ───
  readonly tickerIssue = computed(() => {
    const list = this.recentIssues();
    return list.length ? list[this.feedOffset() % list.length] : null;
  });

  /** Compact relative time from an ISO timestamp ("now", "5m", "3h", "2d"). */
  relTime(iso: string | null | undefined): string {
    if (!iso) return '';
    const then = Date.parse(iso);
    if (Number.isNaN(then)) return '';
    const secs = Math.max(0, Math.floor((Date.now() - then) / 1000));
    if (secs < 60) return this.i18n.t('now');
    const mins = Math.floor(secs / 60);
    if (mins < 60) return `${mins}m`;
    const hrs = Math.floor(mins / 60);
    if (hrs < 24) return `${hrs}h`;
    const days = Math.floor(hrs / 24);
    if (days < 7) return `${days}d`;
    return `${Math.floor(days / 7)}w`;
  }

  fmt(n: number | null | undefined): string {
    if (n === null || n === undefined) return '—';
    return n.toLocaleString('en-IN');
  }

  /**
   * Written into the prerendered page only: the hero picture is a CSS
   * background, which the browser would otherwise find after the stylesheet.
   * The phone art (tn-bg-m) and the wider art as in landing.component.css;
   * `type` leaves browsers without AVIF to the stylesheet's own fallback.
   */
  private preloadHero(): void {
    for (const [file, media] of [['tn-bg-m', '(max-width: 560px)'], ['tn-heritage-bg', '(min-width: 561px)']]) {
      const link = this.doc.createElement('link');
      const attrs = { rel: 'preload', as: 'image', href: `assets/illustrations/${file}.avif`, type: 'image/avif', media, fetchpriority: 'high' };
      for (const [k, v] of Object.entries(attrs)) link.setAttribute(k, v);
      this.doc.head.appendChild(link);
    }
  }

  ngOnInit(): void {
    this.meta.set({
      title: this.i18n.t('Report civic issues · Track your government'),
      description: this.i18n.t(
        'NammaTN is an independent civic platform for Tamil Nadu — publish and track citizen reports, verify fixes with the community, and explore public records district by district.',
      ),
      url: '/welcome',
    });

    // Live data needs the backend (absent during prerender) — fetch client-only.
    // Every endpoint here is public; failures degrade quietly to "—" placeholders.
    if (!this.isBrowser) {
      this.preloadHero();
      return;
    }
    this.issues.summary().subscribe({ next: (s) => this.summary.set(s), error: () => {} });
    this.issues.list({ limit: 8 }).subscribe({ next: (r) => this.recentIssues.set(r), error: () => {} });
    this.issues.categories().subscribe({ next: (c) => this.issueCategories.set(c), error: () => {} });
    this.departmentsApi.catalog().subscribe({ next: (d) => this.departments.set(d), error: () => {} });
    this.districtsApi.list().subscribe({ next: (d) => this.districts.set(d), error: () => {} });
    this.schemes.list().subscribe({ next: (s) => this.schemeCount.set(s.length), error: () => {} });
    this.hospitals.stats().subscribe({ next: (h) => this.hospitalCount.set(h.total), error: () => {} });
    this.heritageApi.summary().subscribe({ next: (s) => this.heritageSummary.set(s), error: () => {} });
    this.announcements.scorecard().subscribe({ next: (s) => this.scorecard.set(s), error: () => {} });

    // Rotate the live-activity ticker every few seconds (signals drive CD;
    // zoneless). Respect reduced-motion — hold on the latest report instead.
    const reduce = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches;
    if (!reduce) {
      setInterval(() => {
        const len = this.recentIssues().length;
        if (len > 1) this.feedOffset.update((o) => (o + 1) % len);
      }, 3500);
    }
  }

  setHeroLayer(layer: 'issues' | 'heritage'): void {
    this.heroLayer.set(layer);
  }
}
