import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import {
  LucideArrowRight,
  LucideCircleCheck,
  LucideLandmark,
  LucideMapPin,
  LucideMegaphone,
  provideLucideIcons,
} from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HeritageService } from '../../core/heritage/heritage.service';
import { HERITAGE_ERAS, HeritageDistrictIdentity, HeritageSite, eraMeta } from '../../core/heritage/heritage.models';
import { Issue } from '../../core/issues/issue.models';
import { MetaService } from '../../core/meta/meta.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { SourceNoteComponent, type SourceLink } from '../../ui/dashboard/source-note.component';
import { BreadcrumbComponent, type Crumb } from '../../ui/detail/breadcrumb.component';
import { DetailMapComponent } from '../../ui/detail/detail-map.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { injectDetailI18n } from '../../ui/detail/detail.i18n';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';

@Component({
  selector: 'app-heritage-site-detail',
  standalone: true,
  imports: [
    RouterLink, PageHeaderComponent, PanelComponent, NoticeComponent, ListCardComponent, AsyncComponent, BreadcrumbComponent,
    DetailMapComponent, DetailPageComponent, SourceNoteComponent, HlmBadge, HlmButton,
    LucideArrowRight, LucideLandmark, LucideMapPin, LucideMegaphone,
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
  readonly i18n = injectDetailI18n();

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

  /** Page state for ui-async: a missing site is the empty state (with a way back); any other failure can be retried. */
  readonly state = computed<AsyncState>(() => (this.loading() ? 'loading' : this.failed() ? 'error' : this.notFound() || !this.site() ? 'empty' : 'ready'));

  /** True when any "plan your visit" row is curated for this site. */
  readonly hasVisitInfo = computed(() => {
    const s = this.site();
    return !!(s && (s.visitHours || s.visitEntry || s.visitAccess));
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
    this.service.get(slug).subscribe({
      next: (site) => {
        this.site.set(site);
        this.loading.set(false);
        this.meta.set({
          title: this.i18n.pick(site.name, site.nameLocal),
          description: this.i18n.pick(site.summary, site.summaryLocal),
          type: 'article',
          url: `/heritage/${site.slug}`,
        });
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
