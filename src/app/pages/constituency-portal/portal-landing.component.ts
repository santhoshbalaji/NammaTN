import { Component, OnInit, PLATFORM_ID, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { Router, RouterLink } from '@angular/router';
import { ListCardComponent } from '../../ui/list-card.component';
import { LucideArrowRight, LucideCircleCheckBig, LucideCircleDot, LucideMapPin } from '@lucide/angular';

import { environment } from '../../../environments/environment';
import { AuthService } from '../../core/auth/auth.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { IssueService } from '../../core/issues/issue.service';
import { Issue, IssuePoint } from '../../core/issues/issue.models';
import { MetaService } from '../../core/meta/meta.service';
import { TenantService } from '../../core/tenant/tenant.service';
import { HospitalService } from '../../core/hospitals/hospital.service';
import { PoliceService } from '../../core/police/police.service';
import { OfficeService } from '../../core/offices/office.service';
import { MapOverlay, MapOverlayPoint } from '../../shared/portal-geo/portal-geo.models';
import { pointInFeatureCollection } from '../../shared/location/point-in-polygon';
import { RevealDirective } from '../landing/reveal.directive';
import { IssuesMapComponent } from '../issues/issues-map.component';
import { ReportCtaComponent } from '../../shared/issues/report-cta.component';
import { IssueStatusBadgeComponent } from '../../shared/issues/issue-status-badge.component';
import { TimeAgoPipe } from '../../shared/format/time-ago.pipe';

/**
 * The home page of a live constituency portal — a personalized hero for the seat:
 * a welcome, the seat's street map framed with its reported issues, live KPI tiles,
 * clear CTAs (report / view all) and the latest reports. Mirrors the statewide
 * `/welcome` landing (same `appReveal`/`appCountUp` polish) but scoped to one AC
 * via `TenantService`.
 */
@Component({
  selector: 'app-portal-landing',
  standalone: true,
  imports: [
    RouterLink,
    IssuesMapComponent,
    RevealDirective,
    ReportCtaComponent,
    IssueStatusBadgeComponent,
    ListCardComponent,
    TimeAgoPipe,
    LucideArrowRight,
    LucideCircleDot,
    LucideCircleCheckBig,
    LucideMapPin,
  ],
  template: `
    @if (ac(); as c) {
      <div class="pl">
        <!-- Hero -->
        <header class="pl__hero" appReveal>
          <div class="pl__hero-copy">
            @if (signedIn() || isHome()) {
              <div class="pl__eyebrows">
                @if (signedIn()) {
                  <span class="pl__hi">{{ i18n.t('Welcome back') }}, {{ firstName() }} 👋</span>
                }
                @if (isHome()) {
                  <span class="pl__badge"><svg lucideMapPin class="h-3.5 w-3.5"></svg> {{ i18n.t('Your constituency') }}</span>
                }
              </div>
            }
            <h1 class="pl__title">
              {{ i18n.t('Welcome to') }} {{ c.name }}
              @if (c.nameLocal && c.nameLocal !== c.name) { <span class="pl__title-ta">{{ c.nameLocal }}</span> }
            </h1>
            <p class="pl__sub">{{ i18n.t('Report civic issues, track them to a fix, and see what’s happening across your constituency.') }}</p>
            <div class="pl__chips">
              @if (c.district) { <span class="pl__chip">{{ c.district }}</span> }
              @if (c.reservation && c.reservation !== 'GEN') {
                <span class="pl__chip">{{ i18n.t(c.reservation === 'SC' ? 'Reserved (SC)' : 'Reserved (ST)') }}</span>
              }
            </div>
            <div class="pl__cta">
              <app-report-cta [label]="i18n.t('Report an issue')" />
              <a routerLink="/issues" class="pl__ghost">{{ i18n.t('View all issues') }} <svg lucideArrowRight class="h-4 w-4"></svg></a>
            </div>
          </div>

          <!-- KPI tiles -->
          <div class="pl__kpis">
            <div class="kpi">
              <span class="kpi__n">{{ c.stats.total }}</span>
              <span class="kpi__l">{{ i18n.t('Total reports') }}</span>
            </div>
            <div class="kpi kpi--open">
              <span class="kpi__n"><svg lucideCircleDot class="h-4 w-4"></svg><b>{{ c.stats.open }}</b></span>
              <span class="kpi__l">{{ i18n.t('Open') }}</span>
            </div>
            <div class="kpi kpi--resolved">
              <span class="kpi__n"><svg lucideCircleCheckBig class="h-4 w-4"></svg><b>{{ c.stats.resolved }}</b></span>
              <span class="kpi__l">{{ i18n.t('Resolved') }}</span>
            </div>
          </div>
        </header>

        <!-- Your reports here (signed-in only) -->
        @if (signedIn()) {
          <section class="pl__mine" appReveal [appRevealDelay]="40">
            <div class="pl__recent-head">
              <h2>{{ i18n.t('Your reports here') }}</h2>
              @if (myReports().length) {
                <a routerLink="/issues" [queryParams]="{ mine: 'true' }" class="pl__all">{{ i18n.t('See all my reports') }} <svg lucideArrowRight class="h-3.5 w-3.5"></svg></a>
              }
            </div>
            @if (myLoading()) {
              <p class="muted">{{ i18n.t('Loading…') }}</p>
            } @else if (myReports().length === 0) {
              <div class="pl__mine-empty">
                <span class="muted">{{ i18n.t('You haven’t reported anything in this constituency yet.') }}</span>
                <app-report-cta [label]="i18n.t('Report an issue')" />
              </div>
            } @else {
              <ul class="cards">
                @for (i of myReports(); track i.id) {
                  <li>
                    <ui-list-card dense [title]="i.title" [link]="['/issues', i.id]" [trailing]="(i.createdAt | timeAgo) ?? ''" highlight>
                      <ng-container badges><app-issue-status-badge [status]="i.displayStatus" /></ng-container>
                      @if (i.categoryName) { <span meta>{{ i.categoryName }}</span> }
                    </ui-list-card>
                  </li>
                }
              </ul>
            }
          </section>
        }

        <!-- The constituency map — issue pins + tappable govt-facility overlays -->
        <section class="pl__map" appReveal [appRevealDelay]="80">
          <app-issues-map
            [focusAcNumber]="c.acNumber" [fluid]="true" [points]="points()"
            [overlays]="facilityOverlays()" [initialOverlayKeys]="['offices', 'police', 'hospitals']" [overlayReportable]="true"
            (reportOverlayPoint)="reportAtFacility($event)" (selectPoint)="open($event)" />
        </section>

        <!-- Latest reports -->
        <section class="pl__recent" appReveal [appRevealDelay]="120">
          <div class="pl__recent-head">
            <h2>{{ i18n.t('Latest reports') }}</h2>
            <a routerLink="/issues" class="pl__all">{{ i18n.t('View all issues') }} <svg lucideArrowRight class="h-3.5 w-3.5"></svg></a>
          </div>
          @if (loading()) {
            <p class="muted">{{ i18n.t('Loading…') }}</p>
          } @else if (recent().length === 0) {
            <p class="muted">{{ i18n.t('No reports yet. Be the first to report an issue here.') }}</p>
          } @else {
            <ul class="cards">
              @for (i of recent(); track i.id) {
                <li>
                  <ui-list-card dense [title]="i.title" [link]="['/issues', i.id]" [trailing]="(i.createdAt | timeAgo) ?? ''">
                    <ng-container badges><app-issue-status-badge [status]="i.displayStatus" /></ng-container>
                    @if (i.categoryName) { <span meta>{{ i.categoryName }}</span> }
                  </ui-list-card>
                </li>
              }
            </ul>
          }
        </section>
      </div>
    }
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .pl { display: flex; flex-direction: column; gap: 1.5rem; }
      .pl__hero {
        display: grid; grid-template-columns: 1.4fr 1fr; gap: 1.5rem; align-items: center;
        padding: 1.25rem 1.4rem; border: 1px solid var(--border-default); border-radius: 1rem;
        background: linear-gradient(135deg, var(--brand-soft), var(--surface-card) 65%);
      }
      .pl__badge { display: inline-flex; align-items: center; gap: 0.3rem; font-size: 0.72rem; font-weight: 800; text-transform: uppercase; letter-spacing: 0.05em; color: var(--brand); }
      .pl__title { margin: 0.3rem 0 0; font-size: 1.9rem; font-weight: 800; line-height: 1.1; color: var(--text-primary); letter-spacing: -0.01em; }
      .pl__title-ta { display: block; font-size: 1.1rem; font-weight: 600; color: var(--text-secondary); margin-top: 0.15rem; }
      .pl__sub { margin: 0.6rem 0 0; color: var(--text-secondary); font-size: 0.95rem; max-width: 34rem; }
      .pl__chips { display: flex; flex-wrap: wrap; gap: 0.4rem; margin-top: 0.7rem; }
      .pl__chip { font-size: 0.74rem; font-weight: 700; padding: 0.2rem 0.6rem; border-radius: 999px; background: var(--surface-muted); border: 1px solid var(--border-default); color: var(--text-secondary); }
      .pl__cta { display: flex; flex-wrap: wrap; align-items: center; gap: 0.6rem; margin-top: 1rem; }
      .pl__ghost { display: inline-flex; align-items: center; gap: 0.35rem; font-weight: 600; font-size: 0.9rem; color: var(--text-primary); text-decoration: none; padding: 0.55rem 0.9rem; border: 1px solid var(--border-strong); border-radius: 0.7rem; }
      .pl__ghost:hover { background: var(--surface-hover); }

      .pl__kpis { display: grid; grid-template-columns: 1fr; gap: 0.6rem; }
      .kpi { display: flex; flex-direction: column; gap: 0.1rem; padding: 0.7rem 0.9rem; border: 1px solid var(--border-default); border-radius: 0.75rem; background: var(--surface-card); }
      .kpi__n { display: inline-flex; align-items: center; gap: 0.35rem; font-size: 1.5rem; font-weight: 800; line-height: 1; color: var(--text-primary); }
      .kpi__l { font-size: 0.72rem; font-weight: 600; text-transform: uppercase; letter-spacing: 0.05em; color: var(--text-secondary); }
      .kpi--open .kpi__n { color: var(--brand); }
      .kpi--resolved .kpi__n { color: var(--status-resolved-fg); }

      .pl__map { height: clamp(340px, 44vw, 520px); }
      .pl__map app-issues-map { display: block; height: 100%; }

      .pl__recent-head { display: flex; align-items: baseline; justify-content: space-between; gap: 1rem; margin-bottom: 0.6rem; }
      .pl__recent-head h2 { margin: 0; font-size: 1.1rem; font-weight: 700; color: var(--text-primary); }
      .pl__all { display: inline-flex; align-items: center; gap: 0.25rem; font-size: 0.82rem; font-weight: 600; color: var(--brand); text-decoration: none; }
      .pl__all:hover { text-decoration: underline; }
      .cards { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: repeat(auto-fill, minmax(15rem, 1fr)); gap: 0.6rem; }
      .muted { color: var(--text-secondary); font-size: 0.88rem; }

      .pl__eyebrows { display: flex; flex-wrap: wrap; align-items: center; gap: 0.4rem 0.8rem; }
      .pl__hi { font-size: 0.82rem; font-weight: 800; color: var(--text-secondary); }
      .pl__mine-empty { display: flex; flex-wrap: wrap; align-items: center; gap: 0.8rem; padding: 0.85rem 1rem; border: 1px dashed var(--border-strong); border-radius: 0.75rem; background: var(--surface-muted); }

      @media (max-width: 760px) {
        .pl__hero { grid-template-columns: 1fr; }
        .pl__kpis { grid-template-columns: repeat(3, 1fr); }
        .kpi__n { font-size: 1.25rem; }
      }
      @media (max-width: 460px) { .pl__kpis { grid-template-columns: 1fr; } }
    `,
  ],
})
export class PortalLandingComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly issuesApi = inject(IssueService);
  private readonly tenant = inject(TenantService);
  private readonly auth = inject(AuthService);
  private readonly router = inject(Router);
  private readonly meta = inject(MetaService);
  private readonly http = inject(HttpClient);
  private readonly hospitalApi = inject(HospitalService);
  private readonly policeApi = inject(PoliceService);
  private readonly officeApi = inject(OfficeService);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));

  readonly ac = this.tenant.constituency;
  readonly points = signal<IssuePoint[]>([]);
  readonly recent = signal<Issue[]>([]);
  readonly loading = signal(true);
  /** Govt-facility overlays (offices / police / hospitals) clipped to this seat —
   *  each a togglable layer; tapping a marker opens a pre-filled report. */
  readonly facilityOverlays = signal<MapOverlay[] | null>(null);
  /** The signed-in citizen's own reports in this constituency. */
  readonly myReports = signal<Issue[]>([]);
  readonly myLoading = signal(true);

  /** A citizen is signed in (drives the personalized greeting + "your reports"). */
  readonly signedIn = computed(() => !!this.auth.user());
  /** First name for the greeting; falls back to the whole display name. */
  readonly firstName = computed(() => this.auth.user()?.displayName?.trim().split(/\s+/)[0] ?? '');

  /** True when the signed-in user's home seat is this constituency. */
  readonly isHome = computed(() => {
    const c = this.ac();
    return !!c && this.auth.user()?.assemblyConstituencyId === c.id;
  });

  ngOnInit(): void {
    const c = this.ac();
    if (c) {
      this.meta.set({
        title: this.i18n.pick(c.name, c.nameLocal),
        description: this.i18n.tf('{name} — report and track civic issues in your constituency on NammaTN.', { name: this.i18n.pick(c.name, c.nameLocal) }),
        url: '/',
      });
    }
    if (!this.isBrowser || !c) {
      this.loading.set(false);
      return;
    }
    this.issuesApi.points({ acId: c.id }).subscribe({ next: (p) => this.points.set(p), error: () => {} });
    this.issuesApi.list({ acId: c.id, sort: 'recent', limit: 6 }).subscribe({
      next: (list) => { this.recent.set(list); this.loading.set(false); },
      error: () => this.loading.set(false),
    });

    // Personalized: the signed-in citizen's own reports in this constituency.
    if (this.auth.user()) {
      this.issuesApi.list({ mine: true, acId: c.id, sort: 'recent', limit: 4 }).subscribe({
        next: (list) => { this.myReports.set(list); this.myLoading.set(false); },
        error: () => this.myLoading.set(false),
      });
    } else {
      this.myLoading.set(false);
    }

    this.loadFacilityOverlays(c.acNumber);
  }

  /** Fetch the seat boundary, then the statewide facility point sets, and clip
   *  each to the seat client-side (point-in-polygon) into map overlays. Every
   *  layer loads independently so a slow/empty source never blocks the others. */
  private loadFacilityOverlays(acNumber: number): void {
    this.http
      .get<GeoJSON.FeatureCollection>(`${environment.apiUrl}/assembly-constituency-boundaries?acNumber=${acNumber}`)
      .subscribe({
        next: (fc) => {
          if (!fc?.features?.length) return;
          const inside = <T extends { latitude?: number | null; longitude?: number | null; id: number; name: string }>(rows: T[]): MapOverlayPoint[] =>
            rows
              .filter((r) => r.latitude && r.longitude && pointInFeatureCollection(fc, r.longitude!, r.latitude!))
              .map((r) => ({ id: r.id, name: r.name, latitude: r.latitude!, longitude: r.longitude! }));
          const add = (o: MapOverlay) => {
            if (!o.points.length) return;
            this.facilityOverlays.update((list) => [...(list ?? []).filter((x) => x.key !== o.key), o]);
          };
          this.officeApi.points().subscribe({ next: (pts) => add({ key: 'offices', label: 'Govt. offices', colorVar: '--map-marker-department', points: inside(pts) }), error: () => {} });
          this.policeApi.stationsPoints().subscribe({ next: (pts) => add({ key: 'police', label: 'Police stations', colorVar: '--map-marker-police', points: inside(pts) }), error: () => {} });
          this.hospitalApi.points().subscribe({ next: (pts) => add({ key: 'hospitals', label: 'Hospitals', colorVar: '--map-marker-hospital', points: inside(pts) }), error: () => {} });
        },
        error: () => {},
      });
  }

  /** Tap a facility marker → the report form, pre-filled with the spot, the
   *  facility link (where the type maps to one) and a sensible category. The AC
   *  is already locked by the portal. */
  reportAtFacility(e: { key: string; point: MapOverlayPoint }): void {
    const { id, name, latitude, longitude } = e.point;
    const qp: Record<string, string | number> = { lat: latitude, lng: longitude, locationText: name };
    if (e.key === 'offices') {
      qp['category'] = 'govt-buildings';
    } else if (e.key === 'police') {
      qp['category'] = 'crime-reporting';
      qp['policeStationId'] = id;
      qp['station'] = name;
    } else if (e.key === 'hospitals') {
      qp['category'] = 'public-health';
      qp['hospitalId'] = id;
      qp['facility'] = name;
    }
    void this.router.navigate(['/report'], { queryParams: qp });
  }

  open(id: number): void {
    void this.router.navigate(['/issues', id]);
  }
}
