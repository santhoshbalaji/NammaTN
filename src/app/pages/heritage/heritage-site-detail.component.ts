import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import {
  LucideArrowRight,
  LucideCircleCheck,
  LucideLandmark,
  LucideListChecks,
  LucideListPlus,
  LucideMapPin,
  LucideMegaphone,
  LucideMessageCircle,
  LucideNavigation,
  provideLucideIcons,
} from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HeritageService } from '../../core/heritage/heritage.service';
import { TripPlanService } from '../../core/heritage/trip-plan.service';
import { GovTour, HERITAGE_ERAS, HeritageDistrictIdentity, HeritageSite, PlaceVisit, eraMeta } from '../../core/heritage/heritage.models';
import { Issue } from '../../core/issues/issue.models';
import { MetaService } from '../../core/meta/meta.service';
import { heritageMeta } from '../../core/meta/page-meta';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { SourceNoteComponent, type SourceLink } from '../../ui/dashboard/source-note.component';
import { BreadcrumbComponent, type Crumb } from '../../ui/detail/breadcrumb.component';
import { DetailMapComponent } from '../../ui/detail/detail-map.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { displayCase } from '../../ui/display-text';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { ToastService } from '../../ui/toast.service';
import { GovToursComponent } from '../visit/gov-tours.component';
import { PlaceConditionComponent } from '../visit/place-condition.component';
import { directionsUrl, shownKm, whatsappUrl } from '../visit/visit-format';
import { injectVisitI18n } from '../visit/visit.i18n';

@Component({
  selector: 'app-heritage-site-detail',
  standalone: true,
  imports: [
    RouterLink, PageHeaderComponent, PanelComponent, NoticeComponent, ListCardComponent, AsyncComponent, BreadcrumbComponent,
    DetailMapComponent, DetailPageComponent, SourceNoteComponent, GovToursComponent, PlaceConditionComponent, HlmBadge, HlmButton,
    LucideArrowRight, LucideLandmark, LucideListChecks, LucideListPlus, LucideMapPin, LucideMegaphone, LucideMessageCircle, LucideNavigation,
  ],
  // Kebab-case icons passed by name to ui-notice.
  providers: [provideLucideIcons(LucideCircleCheck)],
  templateUrl: './heritage-site-detail.component.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrl: './heritage-site-detail.component.css',
})
export class HeritageSiteDetailComponent implements OnInit {
  private readonly service = inject(HeritageService);
  private readonly route = inject(ActivatedRoute);
  private readonly meta = inject(MetaService);
  private readonly toast = inject(ToastService);
  readonly plan = inject(TripPlanService);
  readonly i18n = injectVisitI18n();

  readonly eras = HERITAGE_ERAS;
  readonly eraMeta = eraMeta;

  loading = signal(true);
  notFound = signal(false);
  /** The request failed for another reason than a missing site (offline, busy server): retryable. */
  readonly failed = signal(false);
  site = signal<HeritageSite | null>(null);
  nearby = signal<Issue[]>([]);
  nearbyLoaded = signal(false);
  related = signal<HeritageSite[]>([]);
  /** District identity (GI-registered products) for the "from this district" card. */
  identity = signal<HeritageDistrictIdentity | null>(null);

  /** Station, airport, help close by and visitors' answers. */
  readonly visit = signal<PlaceVisit | null>(null);
  /** Government tours that stop here. */
  readonly tours = signal<GovTour[]>([]);

  /** Page state for ui-async: a missing site is the empty state (with a way back); any other failure can be retried. */
  readonly state = computed<AsyncState>(() => (this.loading() ? 'loading' : this.failed() ? 'error' : this.notFound() || !this.site() ? 'empty' : 'ready'));

  /** Official opening hours in the reader's language; empty when none were found. */
  readonly hours = computed(() => {
    const s = this.site();
    return s ? this.i18n.pick(s.visitHours ?? '', s.visitHoursLocal) : '';
  });

  readonly directions = computed(() => {
    const s = this.site();
    return s ? directionsUrl(s.latitude, s.longitude) : '';
  });

  readonly share = computed(() => {
    const s = this.site();
    return s ? whatsappUrl([this.siteName(s), this.hours()], `/heritage/${s.slug}`, this.i18n.lang()) : '';
  });

  /** Nearby issues grouped as "Roads (2) · Water (1)" for the civic lead line. */
  readonly nearbyByCategory = computed(() => {
    const counts = new Map<string, number>();
    for (const i of this.nearby()) {
      const name = i.categoryName || this.i18n.t('Other');
      counts.set(name, (counts.get(name) ?? 0) + 1);
    }
    return [...counts.entries()].map(([name, n]) => `${name} (${n})`).join(' · ');
  });

  /** Heritage › (district ›) site — the district crumb opens the map filtered to it. */
  readonly crumbs = computed<Crumb[]>(() => {
    const s = this.site();
    const out: Crumb[] = [{ label: this.i18n.t('Heritage'), link: '/heritage' }];
    if (s?.districtId && s.district) out.push({ label: s.district, link: '/heritage', queryParams: { district: s.districtId } });
    if (s) out.push({ label: this.siteName(s) });
    return out;
  });

  /** Header source note: the official reference, then the site's own source. */
  readonly sources = computed<SourceLink[]>(() => {
    const s = this.site();
    if (!s) return [];
    const out: SourceLink[] = [];
    if (s.referenceCheckedOn && s.referenceSourceUrl) out.push({ label: this.i18n.t('Official reference'), href: s.referenceSourceUrl });
    if (s.sourceUrl) out.push({ label: hostOf(s.sourceUrl), href: s.sourceUrl });
    return out;
  });

  /** Prefilled report deep-link: pin + place name land in the report form. */
  readonly reportParams = computed(() => {
    const s = this.site();
    if (!s) return {};
    const place = s.location && !s.name.includes(s.location) ? `, ${s.location}` : '';
    return {
      lat: s.latitude,
      lng: s.longitude,
      locationText: `${this.i18n.t('Near')} ${s.name}${place}`,
      // Routes the report to the Tourism & Culture department via the
      // heritage-monuments category (citizen can still change it) and names
      // the site in the category's "site" field.
      category: 'heritage-monuments',
      site: s.name,
    };
  });

  ngOnInit(): void {
    this.route.paramMap.subscribe((pm) => {
      const slug = pm.get('slug') ?? '';
      this.load(slug);
    });
  }

  reload(): void {
    this.load(this.route.snapshot.paramMap.get('slug') ?? '');
  }

  private load(slug: string): void {
    this.failed.set(false);
    this.loading.set(true);
    this.notFound.set(false);
    this.nearbyLoaded.set(false);
    this.identity.set(null);
    this.visit.set(null);
    this.tours.set([]);
    this.service.get(slug).subscribe({
      next: (site) => {
        this.site.set(site);
        this.loading.set(false);
        this.meta.set(heritageMeta(site, this.i18n));
        this.service.visit(slug).subscribe({ next: (v) => this.visit.set(v), error: () => {} });
        this.service.tours(slug).subscribe({ next: (t) => this.tours.set(t.tours), error: () => {} });
        this.loadNearby(slug);
        this.loadRelated(site);
        if (site.districtId) {
          this.service.districtIdentity(site.districtId).subscribe({
            next: (identity) => this.identity.set(identity),
            error: () => {},
          });
        }
      },
      error: (e: { status?: number }) => {
        if (e?.status === 404) this.notFound.set(true);
        else this.failed.set(true);
        this.loading.set(false);
        if (e?.status === 404) this.meta.noindex();
      },
    });
  }

  private loadNearby(slug: string): void {
    this.service.nearbyIssues(slug).subscribe({
      next: (issues) => {
        this.nearby.set(issues);
        this.nearbyLoaded.set(true);
      },
      error: () => this.nearbyLoaded.set(true),
    });
  }

  addToPlan(slug: string): void {
    if (this.plan.add(slug)) this.toast.success(this.i18n.t('Added to your plan'));
    else this.toast.info(this.i18n.t('A plan holds 10 places. Remove one first.'));
  }

  /** Up to 4 other sites of the same era (the "more from this era" strip). */
  private loadRelated(site: HeritageSite): void {
    this.service.list({ era: site.era }).subscribe({
      next: (sites) => this.related.set(sites.filter((s) => s.slug !== site.slug).slice(0, 4)),
      error: () => {},
    });
  }

  eraLabel(id: string): string {
    const e = eraMeta(id);
    return this.i18n.lang() === 'ta' ? e.labelTa : e.label;
  }

  siteName(s: HeritageSite): string {
    return this.i18n.lang() === 'ta' && s.nameLocal ? s.nameLocal : s.name;
  }

  /** "Katpadi Junction · 12 km"; the distance is left out where hills make it misleading. */
  stop(p: { name: string; nameLocal?: string; km?: number }): string {
    const name = this.i18n.pick(displayCase(p.name), p.nameLocal);
    return p.km ? `${name} · ${this.i18n.tf('{km} km', { km: shownKm(p.km) })}` : name;
  }

  displaySummary(s: HeritageSite): string {
    return this.i18n.lang() === 'ta' && s.summaryLocal ? s.summaryLocal : s.summary;
  }
}

/** "https://www.tn.gov.in/x" → "www.tn.gov.in" (the source-note link text). */
function hostOf(url: string): string {
  try {
    return new URL(url).host;
  } catch {
    return url;
  }
}
