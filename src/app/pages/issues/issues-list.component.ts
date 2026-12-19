import { Component, ElementRef, OnInit, PLATFORM_ID, computed, inject, signal, viewChild, ChangeDetectionStrategy } from '@angular/core';
import { NgTemplateOutlet, isPlatformBrowser } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, ParamMap, Router, RouterLink } from '@angular/router';
import { AuthService } from '../../core/auth/auth.service';
import { MetaService } from '../../core/meta/meta.service';
import { District } from '../../core/jurisdiction/jurisdiction.models';
import { JurisdictionService } from '../../core/jurisdiction/jurisdiction.service';
import {
  CategoryCount,
  Issue,
  IssuePoint,
  IssueSeverity,
  IssueSort,
  IssueSummary,
  LeaderboardRow,
  SORT_META,
  VERIFY_THRESHOLD,
  displayStatusMeta,
  severityMeta
} from '../../core/issues/issue.models';
import { IssueService } from '../../core/issues/issue.service';
import { TenantService } from '../../core/tenant/tenant.service';
import { issueCategoryStyle } from '../../core/issues/issue-category-style';
import {
  LucideDynamicIcon,
  LucideMegaphone, LucideFilter, LucideX, LucideTag, LucideBuilding2, LucideMapPin,
  LucideLayoutGrid, LucideTrendingUp, LucideCheck, LucideArrowRight,
  LucideConstruction, LucideLightbulb, LucideDroplets, LucideZap, LucideWaves,
  LucideRoute, LucideTrafficCone, LucideDam, LucideCloudRain, LucideAnchor,
  LucideTrash2, LucideHeartPulse, LucideBus, LucideShoppingCart, LucideBookOpen,
  LucideLandPlot, LucideLeaf, LucideTriangleAlert, LucideCircleEllipsis,
  LucideShieldAlert, LucideDog, LucideFence, LucideSiren, LucideLandmark,
  provideLucideIcons
} from '@lucide/angular';
import { IssuesMapComponent } from './issues-map.component';
import { IssueStatusBadgeComponent } from '../../shared/issues/issue-status-badge.component';
import { ReportCtaComponent } from '../../shared/issues/report-cta.component';
import { TimeAgoPipe } from '../../shared/format/time-ago.pipe';
import { InputDirective } from '../../ui/input.directive';
import { SelectDirective } from '../../ui/select.directive';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCheckbox } from '@spartan-ng/helm/checkbox';
import { HlmSeparator } from '@spartan-ng/helm/separator';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { FilterTagComponent } from '../../ui/filter-tag.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PagerComponent } from '../../ui/pager.component';
import { StatTileComponent, type StatTone } from '../../ui/stat-tile.component';
import { MapPageComponent } from '../../ui/map-page.component';
import { RankPanelComponent, type RankRow } from '../../ui/rank-panel.component';
import { injectMapI18n } from '../../ui/map/map.i18n';

@Component({
  selector: 'app-issues-list',
  imports: [FormsModule, NgTemplateOutlet, RouterLink, IssuesMapComponent, IssueStatusBadgeComponent, ReportCtaComponent, TimeAgoPipe, InputDirective, SelectDirective, LucideDynamicIcon,
    HlmBadge, HlmButton, HlmCheckbox, HlmSeparator,
    AsyncComponent, FilterChipsComponent, FilterTagComponent, ListCardComponent, NoticeComponent, PageHeaderComponent, PagerComponent, StatTileComponent,
    MapPageComponent, RankPanelComponent,
    LucideFilter, LucideX, LucideBuilding2, LucideMapPin,
    LucideCheck, LucideArrowRight],
  providers: [provideLucideIcons(
    LucideConstruction, LucideLightbulb, LucideDroplets, LucideZap, LucideWaves,
    LucideRoute, LucideTrafficCone, LucideDam, LucideCloudRain, LucideBuilding2, LucideAnchor,
    LucideTrash2, LucideHeartPulse, LucideBus, LucideShoppingCart, LucideBookOpen,
    LucideLandPlot, LucideLeaf, LucideTriangleAlert, LucideCircleEllipsis, LucideTag,
    LucideShieldAlert, LucideDog, LucideFence, LucideSiren, LucideLandmark,
    LucideLayoutGrid, LucideTrendingUp, LucideMapPin
  )],
  template: `
    <!-- The shared map-page layout (ui-map-page): list column + full-height map
         rail; below 1024px a List | Map toggle shows one at a time. -->
    <ui-map-page [listLabel]="i18n.t('Citizen issues')" [mapLabel]="i18n.t('Map of reported issues across Tamil Nadu')" [(view)]="mobileView">
          <div #listCol class="list-anchor"></div>
          <ui-page-header class="mp-head" [title]="i18n.t('Citizen issues')" subtitle="குரல் கொடுங்கள் · ஊரை மாற்றுங்கள்">
            <app-report-cta actions />
          </ui-page-header>

          <ui-notice class="mp-notice">{{ i18n.t('NammaTN is an independent civic platform, not a government grievance portal. Reports are classified for public tracking and are not sent to or acknowledged by any department, Minister, MLA or their offices.') }}</ui-notice>

          @if (!auth.isAuthenticated()) {
            <ui-notice tone="muted" class="mp-notice">{{ i18n.t('No account needed — you can report anonymously.') }} <a routerLink="/login" [queryParams]="{ returnUrl: '/report' }">{{ i18n.t('Sign in to track and follow up on your report.') }}</a></ui-notice>
          }

          <!-- KPI tiles double as one-click status filters for the board + map.
               The row is ALWAYS rendered (skeleton tiles until stats load) so it
               reserves its height and never pushes the map down (CLS). -->
          <div class="mp-kpis">
          @if (stats(); as s) {
            @for (k of kpiTiles; track k.status) {
              <ui-stat-tile selectable controlled [value]="s[k.field]" [label]="k.label ? i18n.t(k.label) : scopeLabel()" [tone]="k.tone"
                [selected]="status === k.status" (press)="setStatus(k.status)" />
            }
            <ui-stat-tile [value]="resolutionRate() + '%'" [label]="i18n.t('Resolved rate')" tone="brand" [icon]="'trending-up'"
              [attr.title]="i18n.t('Share of all reports verified as resolved')" />
          } @else {
            @for (i of [0, 1, 2, 3, 4, 5, 6]; track i) { <ui-stat-tile loading aria-hidden="true" /> }
          }
          </div>

          <!-- Category rail — the full reporting taxonomy, click to filter.
               Wrapped in a fixed-height slot so its async chips don't shift the map. -->
          <div class="mp-chips">
          @if (categoryChips().length) {
            <ui-filter-chips controlled [options]="categoryOptions()" [value]="category || 'all'"
              [ariaLabel]="i18n.t('Category')" (picked)="setCategory($event === 'all' ? '' : $event)" />
          }
          </div>

          <!-- Applied filters — each removable, plus clear-all -->
          @if (hasActiveFilters()) {
            <div class="mp-applied">
              <svg lucideFilter class="mp-applied-ico" aria-hidden="true"></svg>
              @if (contextLabel()) {
                @if (tenantAc()) {
                  <!-- Constituency portal: scope is fixed to this seat — not removable. -->
                  <ui-filter-tag tone="locked" [icon]="'map-pin'"><strong>{{ contextLabel() }}</strong></ui-filter-tag>
                } @else {
                  <ui-filter-tag (remove)="clearContext()"><strong>{{ contextLabel() }}</strong></ui-filter-tag>
                }
              }
              @if (department && !contextLabel()) {
                <ui-filter-tag [icon]="'building-2'" (remove)="clearDepartment()">{{ department }}</ui-filter-tag>
              }
              @if (status) {
                <ui-filter-tag [accent]="displayStatusMeta(status).color" (remove)="setStatus('')">{{ i18n.t(displayStatusMeta(status).label) }}</ui-filter-tag>
              }
              @if (category) {
                <ui-filter-tag [icon]="catStyle(category).icon" (remove)="setCategory('')">{{ categoryName(category) }}</ui-filter-tag>
              }
              @if (severity) {
                <ui-filter-tag [accent]="severityMeta(severity).color" (remove)="clearSeverity()">{{ i18n.t(severityMeta(severity).label) }} {{ i18n.t('severity') }}</ui-filter-tag>
              }
              @if (districtId !== null && !contextLabel()) {
                <ui-filter-tag [icon]="'map-pin'" (remove)="clearDistrict()">{{ districtName(districtId) }}</ui-filter-tag>
              }
              @if (acId !== null && !contextLabel()) {
                <ui-filter-tag [icon]="'map-pin'" (remove)="clearAc()">{{ i18n.t('Constituency') }}</ui-filter-tag>
              }
              @if (mine) {
                <ui-filter-tag (remove)="clearMine()">{{ i18n.t('My reports') }}</ui-filter-tag>
              }
              @if (q) {
                <ui-filter-tag (remove)="clearSearch()">"{{ q }}"</ui-filter-tag>
              }
              @if (searchIssueId(); as sid) {
                <ui-filter-tag tone="link" [link]="['/issues', sid]">{{ i18n.t('Open report') }} #{{ sid }} →</ui-filter-tag>
              }
              <button hlmBtn variant="link" size="xs" type="button" class="clear-all" (click)="clearAll()">{{ i18n.t('Clear all') }}</button>
            </div>
          }

          @if (nearbyLabel()) {
            <div class="nearby">
              <div class="nearby-head">
                <span><svg lucideMapPin class="h-4 w-4" aria-hidden="true"></svg> {{ nearbyLabel() }}</span>
                <button hlmBtn variant="link" size="xs" type="button" class="nearby-all" (click)="seeAllNearby()">{{ i18n.t('See all') }} →</button>
              </div>
              <p class="nearby-sub">{{ i18n.t('Unverified issues nearby — confirm or dispute what you know.') }}</p>
              <ui-async [state]="nearbyState()" [skeletonRows]="1" [emptyText]="i18n.t('No unverified issues near you right now.')">
                <ul class="mp-cards">
                  @for (i of nearbyIssues(); track i.id) {
                    <li><ng-container [ngTemplateOutlet]="issueCard" [ngTemplateOutletContext]="{ $implicit: i }" /></li>
                  }
                </ul>
              </ui-async>
            </div>
            <hr hlmSeparator class="nearby-sep" />
          }
          <div class="mp-filters">
            <div class="mp-search">
              <svg lucideFilter class="mp-search-ico" aria-hidden="true"></svg>
              <input hlmInput type="search" [(ngModel)]="q" (ngModelChange)="onSearchChange()"
                [placeholder]="i18n.t('Search issues…')" [attr.aria-label]="i18n.t('Search issues…')" />
            </div>
            @if (!tenantAc()) {
              <select hlmSelect [(ngModel)]="districtId" (ngModelChange)="reload()" [attr.aria-label]="i18n.t('Filter by district')">
                <option [ngValue]="null">{{ i18n.t('All districts') }}</option>
                @for (d of districts(); track d.id) {
                  <option [ngValue]="d.id">{{ d.name }}</option>
                }
              </select>
            }
            <select hlmSelect [(ngModel)]="severity" (ngModelChange)="reload()" [attr.aria-label]="i18n.t('Filter by severity')">
              <option value="">{{ i18n.t('All severity') }}</option>
              <option value="critical">{{ i18n.t('Critical') }}</option>
              <option value="high">{{ i18n.t('High') }}</option>
              <option value="medium">{{ i18n.t('Medium') }}</option>
              <option value="low">{{ i18n.t('Low') }}</option>
            </select>
            <select hlmSelect [(ngModel)]="sort" (ngModelChange)="reload()" [attr.aria-label]="i18n.t('Sort issues')">
              @for (s of sortOptions; track s.key) {
                <option [value]="s.key">{{ i18n.t(s.label) }}</option>
              }
            </select>
            @if (auth.isAuthenticated()) {
              <label class="mine-toggle">
                <hlm-checkbox [(ngModel)]="mine" (ngModelChange)="reload()" />
                {{ i18n.t('My reports') }}
              </label>
            }
          </div>

          <ui-async class="list-async" [state]="listState()" skeleton="cards" [emptyText]="i18n.t('No issues match your filters yet.')">
            <div class="mp-count">
              <span>
                <strong>{{ rangeStart() }}–{{ rangeEnd() }}</strong>
                @if (authoritativeTotal(); as t) { {{ i18n.t('of') }} <strong>{{ t }}</strong> {{ i18n.t('issues') }} }
                @else { {{ i18n.t('issues shown') }} }
              </span>
            </div>
            <ul class="mp-cards">
              @for (i of issues(); track i.id) {
                <li><ng-container [ngTemplateOutlet]="issueCard" [ngTemplateOutletContext]="{ $implicit: i }" /></li>
              }
            </ul>
            @if (page() > 1 || hasMore()) {
              <ui-pager class="mp-pager" [page]="page()" [hasMore]="hasMore()" [lastPage]="lastPage()"
                [pageSize]="pageSize" [pageSizes]="pageSizeOptions" [sizeLabel]="i18n.t('Issues per page')"
                (first)="firstPage()" (prev)="prevPage()" (next)="nextPage()" (last)="lastPageJump()"
                (pageSizeChange)="setPageSize($event)" />
            }
          </ui-async>

        <!-- One issue card (board + "near you" strip): helm card via ui-list-card,
             the whole card links to the report; the verify panel shows on wide cards. -->
        <ng-template #issueCard let-i>
          @let vp = verifyPanel(i);
          <ui-list-card [title]="i.title" [description]="i.description || ''" [link]="['/issues', i.id]"
            [trailing]="i.createdAt | timeAgo" [level]="2" asideWide>
            <!-- Thumbnail ONLY when the report has a photo — a photo-less issue
                 reads as a clean text row, no placeholder tile. -->
            @if (i.photoUrl) {
              <span media class="thumb" [style.--cc]="catStyle(i.categorySlug).color">
                <svg class="thumb-ph" [lucideIcon]="catStyle(i.categorySlug).icon" aria-hidden="true"></svg>
                <img [src]="i.photoUrl" [alt]="i.title" loading="lazy" (error)="$any($event.target).remove()" />
              </span>
            }
            <ng-container badges>
              <app-issue-status-badge [status]="i.displayStatus" />
              <span hlmBadge variant="outline" class="sev" [style.--sev]="severityMeta(i.severity).color">{{ i18n.t(severityMeta(i.severity).label) }}</span>
              @if (i.isPublic === false) { <span hlmBadge class="hidden-card">{{ i18n.t('Hidden') }}</span> }
            </ng-container>
            <ng-container meta>
              @if (i.categoryName) {
                <span hlmBadge variant="outline" class="cat-badge" [style.--cc]="catStyle(i.categorySlug).color" [style.--ccbg]="catStyle(i.categorySlug).bg">
                  <svg [lucideIcon]="catStyle(i.categorySlug).icon" aria-hidden="true"></svg> {{ i.categoryName }}
                </span>
              }
              @if (i.departmentName) { <span class="m-dept"><svg lucideBuilding2 aria-hidden="true"></svg> {{ i.departmentName }}</span> }
              @if (placeLabel(i); as place) { <span class="m-place"><svg lucideMapPin aria-hidden="true"></svg> {{ place }}</span> }
            </ng-container>
            <!-- Right rail (wide cards only): community-verification state —
                 the board's core call-to-action, and it fills the dead space. -->
            <div aside class="vp" [attr.data-tone]="vp.tone">
              <span class="vp-label">{{ i18n.t(vp.label) }}</span>
              @if (!vp.settled) {
                <div class="vp-bar" role="img" [attr.aria-label]="vp.confirms + ' / ' + vp.total">
                  @for (seg of [0, 1, 2]; track seg) { <span class="vp-seg" [class.on]="seg < vp.current"></span> }
                </div>
                <span class="vp-count">{{ vp.confirms }}/{{ vp.total }} {{ i18n.t('confirmations') }}</span>
              }
              <div class="vp-votes">
                <span class="vp-vote up"><svg lucideCheck class="h-3.5 w-3.5" aria-hidden="true"></svg>{{ vp.confirms }}</span>
                <span class="vp-vote down"><svg lucideX class="h-3.5 w-3.5" aria-hidden="true"></svg>{{ vp.disputes }}</span>
              </div>
              <span class="vp-cta">{{ i18n.t(vp.cta) }} <svg lucideArrowRight class="h-3.5 w-3.5" aria-hidden="true"></svg></span>
            </div>
          </ui-list-card>
        </ng-template>

        <!-- RAIL: the TN heatmap on top, hotspots below (ui-rank-panel). -->
        <ng-container mpMap>
          <!-- Leaflet isn't SSR-safe — defer so it only loads on the client. -->
          @defer (when isBrowser) {
            <!-- Constituency portal: a REAL street basemap (not bare) framed to the
                 tenant seat, with the authentic AC boundary drawn as a bold dashed
                 crimson outline. The statewide board keeps the bare TN heatmap. -->
            <app-issues-map [points]="mapPoints()" [fluid]="true" [bare]="!tenantAc()"
              [focusAcNumber]="tenantAcNumber()"
              [shade]="tenantAc() ? 'none' : 'open'"
              (selectPoint)="open($event)" />
          } @placeholder {
            <div class="mp-map-defer" aria-hidden="true"></div>
          }
        </ng-container>

        <!-- Statewide "top districts" ranking — hidden on a constituency portal
             (there is only one seat to rank), which also lets the AC map fill the rail. -->
        @if (!tenantAc()) {
          <ui-rank-panel mpRail [title]="i18n.t('Hotspots')" [subtitle]="i18n.t('Districts with the most open issues')"
            [rows]="hotspotRows()" [selected]="districtId === null ? null : '' + districtId" [loading]="hotspotsLoading()"
            [emptyText]="i18n.t('No open issues to rank yet.')" (picked)="pickHotspot($event)" />
        }
    </ui-map-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      /* Layout, list-column spacing, the sticky filter bar and the rail come
         from ui-map-page; every widget is a helm component or a src/app/ui
         pattern. Only the issue-card details live here. */
      .list-anchor { height: 0; }
      .clear-all, .nearby-all { height: auto; padding: 0.2rem 0.4rem; font-size: var(--ds-text-meta); font-weight: 700; color: var(--text-brand); }
      .mine-toggle { display: inline-flex; align-items: center; gap: 0.4rem; font-size: var(--ds-text-body); color: var(--text-secondary); white-space: nowrap; }
      .list-async { display: block; }

      /* ── Cards (ui-list-card) ────────────────────────────────────────────── */
      /* The shared status badge sizes its own pill; its host keeps the board's
         1rem line box so the badge row keeps its height. */
      ui-list-card app-issue-status-badge { font-size: 1rem; }
      .thumb { position: absolute; inset: 0; display: grid; place-items: center; }
      .thumb-ph { width: 1.5rem; height: 1.5rem; color: var(--cc, var(--text-muted)); opacity: 0.6; }
      /* Badges (helm badge): severity = outline in the severity colour, label
         mixed 25% toward the darkest stone so it clears AA on the white card. */
      .sev, .hidden-card { height: auto; padding: 0.15rem 0.55rem; }
      .sev { background: var(--surface-card); border-color: var(--sev); color: color-mix(in srgb, var(--sev, currentColor), var(--stone-950) 25%); }
      .hidden-card { background: var(--stone-700); color: var(--text-inverse); }
      /* Department names are long — cap + ellipsis so they never dominate the row. */
      .m-dept { max-width: 15rem; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
      .m-place { white-space: nowrap; }
      /* Category pill: tinted fill; label mixed 35% toward the darkest stone so
         the lightest hue (earth-ochre on amber-50) still clears AA. */
      .cat-badge {
        height: auto; gap: 0.3rem; padding: 0.18rem 0.55rem; border: 0;
        font-size: var(--ds-text-tagline); line-height: 1.5; background: var(--ccbg);
        color: color-mix(in srgb, var(--cc, currentColor), var(--stone-950) 35%);
      }
      .cat-badge svg { width: 0.875rem; height: 0.875rem; color: var(--cc); }
      @media (max-width: 420px) { .m-dept { max-width: 9rem; } }

      /* Card aside — community-verification panel (wide cards only, see asideWide). */
      .vp { display: contents; --tone: var(--text-secondary); }
      .vp[data-tone='pending'] { --tone: var(--status-pending-fg); }
      .vp[data-tone='good']    { --tone: var(--status-resolved-fg); }
      .vp[data-tone='bad']     { --tone: var(--status-critical-fg); }
      .vp[data-tone='fix']     { --tone: var(--earth-plum); }
      .vp-label { font-size: var(--ds-text-micro); font-weight: 700; text-transform: uppercase; letter-spacing: 0.03em; color: var(--tone); line-height: 1.2; }
      .vp-bar { display: flex; gap: 3px; }
      .vp-seg { width: 1.4rem; height: 4px; border-radius: var(--ds-radius-pill); background: var(--surface-muted); }
      .vp-seg.on { background: var(--tone); }
      .vp-count { font-size: var(--ds-text-micro); font-weight: 400; color: var(--text-muted); }
      .vp-votes { display: flex; gap: 0.65rem; margin-top: 0.05rem; }
      .vp-vote { display: inline-flex; align-items: center; gap: 0.22rem; font-size: var(--ds-text-meta); font-weight: 700; }
      .vp-vote svg { flex-shrink: 0; }
      .vp-vote.up { color: var(--status-resolved-fg); }
      .vp-vote.down { color: var(--text-muted); }
      .vp-cta { display: inline-flex; align-items: center; gap: 0.22rem; margin-top: 0.2rem; font-size: var(--ds-text-meta); font-weight: 700; color: var(--brand); }
      ui-list-card:hover .vp-cta { text-decoration: underline; }

      /* ── Near you ────────────────────────────────────────────────────────── */
      .nearby { margin-bottom: 0.5rem; }
      .nearby-head { display: flex; align-items: center; justify-content: space-between; gap: 0.5rem; margin-bottom: 0.2rem; }
      .nearby-head > span { display: flex; align-items: center; gap: 0.4rem; font-size: var(--ds-text-body); font-weight: 700; color: var(--text-primary); }
      .nearby-all { padding: 0; font-weight: 600; }
      .nearby-sub { font-size: var(--ds-text-meta); color: var(--text-secondary); margin: 0 0 0.6rem; }
      .nearby-sep { margin: 0.85rem 0; background: var(--border-default); }
    `
  ]
})

export class IssuesListComponent implements OnInit {
  private readonly issuesApi = inject(IssueService);
  private readonly jurisdiction = inject(JurisdictionService);
  private readonly router = inject(Router);
  private readonly route = inject(ActivatedRoute);
  private readonly meta = inject(MetaService);
  readonly auth = inject(AuthService);
  readonly i18n = injectMapI18n();
  private readonly tenant = inject(TenantService);
  /** On a constituency-portal host the board is permanently scoped to the tenant
   *  AC — filters can't widen past it, and the map frames that seat. Null on the
   *  statewide app. */
  readonly tenantAc = this.tenant.constituency;
  readonly tenantAcNumber = computed(() => this.tenantAc()?.acNumber ?? null);

  /** Leaflet isn't SSR-safe — the map subtree is created on the client only. */
  readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));

  /** Mobile-only view picker — desktop always shows the split board. */
  readonly mobileView = signal<'list' | 'map'>('list');
  setMobileView(v: unknown): void {
    if (v === 'list' || v === 'map') this.mobileView.set(v);
  }

  /** The status-filter KPI tiles (label '' = the scope label: Total / Matching). */
  readonly kpiTiles: { status: string; field: 'total' | 'unverified' | 'verified' | 'fixPending' | 'resolved' | 'disputed'; label: string; tone: StatTone }[] = [
    { status: '', field: 'total', label: '', tone: 'default' },
    { status: 'unverified', field: 'unverified', label: 'Unverified', tone: 'pending' },
    { status: 'verified', field: 'verified', label: 'Verified', tone: 'reported' },
    { status: 'fix_pending', field: 'fixPending', label: 'Fix reported', tone: 'fix' },
    { status: 'resolved', field: 'resolved', label: 'Resolved', tone: 'resolved' },
    { status: 'disputed', field: 'disputed', label: 'Disputed', tone: 'critical' },
  ];

  // ── Hotspots rail (top districts by open issues) ─────────────────────────────
  // A bounded (≤6 rows) leaderboard that fills the map rail's spare height and
  // doubles as one-click district navigation. Loaded once — it's a state-wide
  // orientation aid, independent of the board's active filters.
  readonly hotspots = signal<LeaderboardRow[]>([]);
  readonly hotspotsLoading = signal(true);


  /** Free-text search over title/description ("pothole near Anna Salai"). */
  q = '';
  private searchTimer: ReturnType<typeof setTimeout> | null = null;

  /** Debounced reload — text input fires per keystroke, the API shouldn't. */
  onSearchChange(): void {
    if (this.searchTimer) clearTimeout(this.searchTimer);
    this.searchTimer = setTimeout(() => this.reload(), 350);
  }

  clearSearch(): void {
    this.q = '';
    this.reload();
  }

  /** "#42" or "42" in the search box → direct jump to that report id —
   *  the anonymous reporter's way back when the link wasn't saved. */
  searchIssueId(): number | null {
    const m = this.q.trim().match(/^#?(\d{1,9})$/);
    return m ? Number(m[1]) : null;
  }

  readonly summary = signal<IssueSummary | null>(null);
  readonly districts = signal<District[]>([]);
  readonly issues = signal<Issue[]>([]);
  readonly loading = signal(true);
  // A label for the active deep-link context (e.g. "Highways Dept"), shown as a
  // clearable banner when the board is opened pre-filtered from another page.
  readonly contextLabel = signal('');

  // Near-you section: signed-in users with a location anchor get a pre-filtered
  // strip of unverified issues to drive peer-verification.
  readonly nearbyIssues = signal<Issue[]>([]);
  readonly nearbyLoading = signal(false);
  // "Near you" when the user has an AC; "Issues in your district" as fallback.
  readonly nearbyLabel = computed<string | null>(() => {
    const u = this.auth.user();
    if (!u) return null;
    if (u.assemblyConstituencyId) return this.i18n.t('Near you');
    if (u.districtId) return this.i18n.t('Issues in your district');
    return null;
  });

  status = '';
  category = '';
  department = '';
  severity: IssueSeverity | '' = '';
  districtId: number | null = null;
  acId: number | null = null;
  /** Deep-linked water asset (reservoir/tank) filter — /issues?waterAssetId=. */
  waterAssetId: number | null = null;
  mine = false;
  sort: IssueSort = 'recent';

  readonly sortOptions = (Object.entries(SORT_META) as [IssueSort, string][]).map(([key, label]) => ({ key, label }));

  // Pagination — each page replaces the list (the map is fed separately by the
  // unpaginated points endpoint, so it always shows every matching issue).
  // Offset/limit keyset paging is scale-safe: no COUNT(*) over the whole table,
  // so it stays fast whether there are 50 reports or 5,00,000.
  readonly pageSizeOptions = [25, 50, 100] as const;
  pageSize = 25;
  readonly page = signal(1);
  readonly hasMore = signal(false);
  /** Bumped whenever a plain-field filter or the page size changes, so the
   *  computeds below that read those fields re-evaluate. */
  private readonly filterRev = signal(0);
  private readonly listCol = viewChild<ElementRef<HTMLElement>>('listCol');
  /** 1-based index of the first / last issue shown on the current page. */
  readonly rangeStart = computed(() => (this.issues().length ? (this.page() - 1) * this.pageSize + 1 : 0));
  readonly rangeEnd = computed(() => (this.page() - 1) * this.pageSize + this.issues().length);
  /** The scope total when the server summary is authoritative (no content filter
   *  narrows it) — lets the pager show "of 12,340" without an expensive count. */
  readonly authoritativeTotal = computed<number | null>(() => {
    // The filters are plain fields, so depend on `filterRev` (bumped on every
    // reload) — otherwise, once a filter returned null here without reading a
    // signal, the computed never re-ran and the » jump stayed hidden.
    this.filterRev();
    const total = this.summary()?.total ?? null;
    if (this.department || this.category || this.status || this.severity || this.mine) return null;
    return total;
  });
  /** Highest page reachable from an authoritative total (for the "last page" jump). */
  readonly lastPage = computed<number | null>(() => {
    this.filterRev(); // pageSize is a plain field too
    const t = this.authoritativeTotal();
    return t != null && t > 0 ? Math.max(1, Math.ceil(t / this.pageSize)) : null;
  });
  // Snapshot of "now" used by timeAgo — captured per load so the relative-time
  // text is stable within a change-detection cycle (avoids NG0100).

  // The map shows ALL public issues matching the current filter (via the points
  // endpoint) — independent of the list's pagination, so every issue is plotted.
  readonly mapPoints = signal<IssuePoint[]>([]);

  readonly displayStatusMeta = displayStatusMeta;
  readonly severityMeta = severityMeta;

  // Stat tiles that always agree with what's on screen. District-only / unfiltered
  // views use the accurate server summary; when a content filter (department /
  // category / status / severity / mine) is active the summary can't scope to it,
  // so the tiles are derived from the loaded list — keeping the "Matching" total
  // consistent with the visible cards (the map's "N on the map" counts only the
  // locatable subset, which is a separate, expected figure).
  readonly stats = computed<{ total: number; unverified: number; verified: number; fixPending: number; resolved: number; disputed: number } | null>(() => {
    this.filterRev();
    if (this.department || this.category || this.status || this.severity || this.mine) {
      const items = this.issues();
      const by = (...s: string[]): number => items.filter((i) => s.includes(i.displayStatus)).length;
      return { total: items.length, unverified: by('unverified'), verified: by('verified'), fixPending: by('fix_pending'), resolved: by('resolved'), disputed: by('disputed', 'fix_disputed') };
    }
    const s = this.summary();
    return s ? { total: s.total, unverified: s.unverified, verified: s.verified, fixPending: s.fixPending, resolved: s.resolved, disputed: s.disputed } : null;
  });

  /** Resolved share of all reports in the current scope (0 when none). */
  readonly resolutionRate = computed(() => {
    const s = this.stats();
    return s && s.total > 0 ? Math.round((s.resolved / s.total) * 100) : 0;
  });

  /** Category rail chips: "All" (value 'all') + one per category, tinted by its style. */
  readonly categoryOptions = computed<FilterChipOption[]>(() => [
    { value: 'all', label: this.i18n.t('All'), icon: 'layout-grid', count: this.stats()?.total ?? 0 },
    ...this.categoryChips().map((c) => {
      const st = this.catStyle(c.slug);
      return { value: c.slug, label: this.i18n.pick(c.name, c.nameLocal), icon: st.icon, count: c.count, accent: st.color, accentBg: st.bg };
    }),
  ]);

  readonly listState = computed<AsyncState>(() => (this.loading() ? 'loading' : this.issues().length ? 'ready' : 'empty'));
  readonly nearbyState = computed<AsyncState>(() => (this.nearbyLoading() ? 'loading' : this.nearbyIssues().length ? 'ready' : 'empty'));

  /** Category breakdown for the rail — only categories with reports, with a real slug. */
  readonly categoryChips = computed<CategoryCount[]>(() =>
    (this.summary()?.byCategory ?? []).filter((c) => !!c.slug)
  );

  // hasActiveFilters / scopeLabel read plain filter fields (not signals), so they
  // are plain methods — re-evaluated every change-detection pass, which reload()'s
  // signal writes always trigger.
  hasActiveFilters(): boolean {
    return !!(this.status || this.category || this.severity || this.mine || this.q.trim() || this.contextLabel() || this.department || this.districtId !== null || this.acId !== null || this.waterAssetId !== null);
  }

  scopeLabel(): string {
    // On a constituency portal the seat scope is the baseline (not a "match") — so
    // the total tile reads "Total" until an actual content filter narrows it.
    if (this.tenantAc()) {
      const narrowed = !!(this.status || this.category || this.severity || this.mine || this.q.trim() || this.department);
      return narrowed ? this.i18n.t('Matching') : this.i18n.t('Total');
    }
    return this.hasActiveFilters() ? this.i18n.t('Matching') : this.i18n.t('Total');
  }

  categoryName(slug: string): string {
    const c = this.categoryChips().find((x) => x.slug === slug);
    return c ? this.i18n.pick(c.name, c.nameLocal) : slug;
  }

  districtName(id: number | null): string {
    if (id === null) return '';
    return this.districts().find((d) => d.id === id)?.name ?? 'District';
  }

  readonly verifyThreshold = VERIFY_THRESHOLD;

  /** Community-verification summary for a card's right rail. Reads the report gate
   *  for report-phase statuses and the fix gate for fix-phase ones, so the panel
   *  always reflects the confirmations that currently matter. */
  verifyPanel(i: Issue): { tone: string; label: string; cta: string; settled: boolean; confirms: number; disputes: number; current: number; total: number } {
    const t = VERIFY_THRESHOLD;
    const fixPhase = i.displayStatus === 'fix_pending' || i.displayStatus === 'fix_disputed' || i.displayStatus === 'resolved';
    const confirms = fixPhase ? i.fixConfirms : i.reportConfirms;
    const disputes = fixPhase ? i.fixDisputes : i.reportDisputes;
    const meta: Record<string, { tone: string; label: string; cta: string; settled: boolean }> = {
      unverified:   { tone: 'pending', label: 'Needs verification', cta: 'Help verify', settled: false },
      verified:     { tone: 'good',    label: 'Community verified',  cta: 'View report', settled: true },
      disputed:     { tone: 'bad',     label: 'Disputed',            cta: 'Review',      settled: true },
      fix_pending:  { tone: 'fix',     label: 'Fix reported',        cta: 'Confirm fix', settled: false },
      fix_disputed: { tone: 'bad',     label: 'Fix disputed',        cta: 'Review',      settled: true },
      resolved:     { tone: 'good',    label: 'Resolved',            cta: 'View report', settled: true },
    };
    const m = meta[i.displayStatus] ?? { tone: 'pending', label: 'Open report', cta: 'View report', settled: false };
    return { ...m, confirms, disputes, current: Math.min(confirms, t), total: t };
  }

  /** A clean place label for a card: ward (urban) or village (rural) → taluk →
   *  district, dropping exact duplicates (the taluk is often named after its
   *  district, so "Chengalpattu, Chengalpattu" collapses to just
   *  "Chengalpattu"). An urban issue leads with its ULB ward — "Ward 52,
   *  Madurai Corporation" — the finest jurisdiction unit we resolve. */
  placeLabel(i: Issue): string {
    const seen = new Set<string>();
    const parts: string[] = [];
    const ward = i.wardName ? this.i18n.pick(i.wardName, i.wardNameLocal) : '';
    const wardBody = i.wardName && i.wardBodyName ? this.i18n.pick(i.wardBodyName, i.wardBodyNameLocal) : '';
    for (const raw of [ward, wardBody, i.wardName ? '' : i.villageName, i.talukName, i.districtName]) {
      const v = (raw ?? '').trim();
      if (!v) continue;
      const k = v.toLowerCase();
      if (seen.has(k)) continue;
      seen.add(k);
      parts.push(v);
    }
    return parts.join(', ');
  }

  /** Serialized query params of the last applied navigation — dedupes the
   *  subscription against clear-actions that already reloaded locally. */
  private lastQueryKey: string | null = null;

  ngOnInit(): void {
    const ac = this.tenantAc();
    this.meta.set(
      ac
        ? {
            title: this.i18n.tf('Citizen issues · {name}', { name: this.i18n.pick(ac.name, ac.nameLocal) }),
            description: this.i18n.tf('Report and track civic issues in {name}, Tamil Nadu on NammaTN.', { name: this.i18n.pick(ac.name, ac.nameLocal) }),
          }
        : {
            title: this.i18n.t('Citizen issues'),
            description: this.i18n.t(
              'Browse and track citizen-reported civic issues across Tamil Nadu on NammaTN — independently published, community-verified and classified for public reference.',
            ),
            url: '/issues',
          }
    );

    // No backend during prerender — render the static shell and let the list,
    // map and filters hydrate on the client. (Also avoids instantiating the
    // non-SSR-safe Leaflet map server-side.)
    if (!this.isBrowser) return;

    // Deep-link context: other pages link here pre-filtered (e.g.
    // /issues?department=highways or /issues?acId=152&context=Ariyalur) — and
    // the embedded map's AC click-through navigates with new params while this
    // page is already active, so subscribe rather than read the snapshot once.
    this.route.queryParamMap.subscribe((qp) => {
      const key = qp.keys.sort().map((k) => `${k}=${qp.getAll(k).join(',')}`).join('&');
      if (key === this.lastQueryKey) return;
      this.lastQueryKey = key;
      this.applyQueryParams(qp);
    });

    // Districts are public reference data — load for all users so the filter works without login.
    this.jurisdiction.districts().subscribe({ next: (d) => this.districts.set(d), error: () => {} });
    this.loadNearby();
    // The statewide top-districts rail is hidden on a constituency portal — skip its fetch too.
    if (!this.tenantAc()) this.loadHotspots();
  }

  /** Top districts by open-issue count for the rail (bounded ≤6 rows). */
  private loadHotspots(): void {
    this.hotspotsLoading.set(true);
    this.issuesApi.leaderboard('district', 'open', 1).subscribe({
      next: (rows) => {
        const ranked = rows
          .filter((r) => r.districtId != null && r.open > 0)
          .sort((a, b) => b.open - a.open)
          .slice(0, 6);
        this.hotspots.set(ranked);
        this.hotspotsLoading.set(false);
      },
      error: () => { this.hotspots.set([]); this.hotspotsLoading.set(false); }
    });
  }

  /** Hotspot rows for the rail's ui-rank-panel. */
  readonly hotspotRows = computed<RankRow[]>(() =>
    this.hotspots().filter((h) => h.districtId != null)
      .map((h) => ({ key: String(h.districtId), label: h.districtName ?? '', value: h.open })));

  pickHotspot(key: string): void {
    const h = this.hotspots().find((x) => String(x.districtId) === key);
    if (h) this.focusDistrict(h.districtId ?? null, h.districtName ?? '');
  }

  /** Click a hotspot → scope the board to that district (toggles off if re-clicked). */
  focusDistrict(id: number | null, name: string): void {
    if (id === null) return;
    this.districtId = this.districtId === id ? null : id;
    this.contextLabel.set(this.districtId ? name : '');
    this.reload();
  }

  private applyQueryParams(qp: ParamMap): void {
    this.status = qp.get('status') ?? '';
    this.category = qp.get('category') ?? '';
    this.department = qp.get('department') ?? '';
    const sev = qp.get('severity') ?? '';
    this.severity = (['low', 'medium', 'high', 'critical'] as const).includes(sev as IssueSeverity) ? (sev as IssueSeverity) : '';
    const d = qp.get('districtId');
    this.districtId = d ? Number(d) : null;
    const ac = qp.get('acId');
    this.acId = ac ? Number(ac) : null;
    const wa = qp.get('waterAssetId');
    this.waterAssetId = wa ? Number(wa) : null;
    this.q = qp.get('q') ?? '';
    this.contextLabel.set(qp.get('context') ?? '');
    // "My reports" deep-link (the View-all links on home/contributions). Auth-gated
    // like the checkbox — for anonymous visitors it falls back to the public board.
    this.mine = this.auth.isAuthenticated() && qp.get('mine') === 'true';
    this.reload();
  }

  readonly catStyle = issueCategoryStyle;

  // ── Filter actions ──────────────────────────────────────────────────────────
  // KPI tiles and category chips toggle a single facet; clicking an active one
  // clears it. Each reloads the list + map + summary.

  setStatus(s: string): void {
    this.status = this.status === s ? '' : s;
    this.reload();
  }

  setCategory(slug: string): void {
    this.category = this.category === slug ? '' : slug;
    this.reload();
  }

  clearSeverity(): void { this.severity = ''; this.reload(); }
  clearMine(): void { this.mine = false; this.reload(); }
  clearDistrict(): void { this.districtId = null; this.reload(); }
  clearAc(): void { this.acId = null; this.reload(); }

  clearDepartment(): void {
    this.department = '';
    this.syncClearedUrl();
    this.reload();
  }

  clearContext(): void {
    this.department = '';
    this.districtId = null;
    this.acId = null;
    this.waterAssetId = null;
    this.contextLabel.set('');
    this.syncClearedUrl();
    this.reload();
  }

  clearAll(): void {
    // "Clear all" means every applied filter, the search text included.
    if (this.searchTimer) clearTimeout(this.searchTimer);
    this.q = '';
    this.status = '';
    this.category = '';
    this.severity = '';
    this.department = '';
    this.districtId = null;
    this.acId = null;
    this.waterAssetId = null;
    this.mine = false;
    this.contextLabel.set('');
    this.syncClearedUrl();
    this.reload();
  }

  /** Drop deep-link params from the URL without re-triggering the param
   *  subscription — the caller has already updated state and reloads itself. */
  private syncClearedUrl(): void {
    this.lastQueryKey = '';
    void this.router.navigate(['/issues']);
  }

  private currentFilter(offset: number) {
    return {
      status: this.status || undefined,
      q: this.q.trim() || undefined,
      category: this.category || undefined,
      department: this.department || undefined,
      severity: this.severity || undefined,
      districtId: this.districtId ?? undefined,
      acId: this.acId ?? undefined,
      waterAssetId: this.waterAssetId ?? undefined,
      mine: this.mine || undefined,
      sort: this.sort,
      limit: this.pageSize,
      offset
    };
  }

  // A filter change refreshes everything and resets to page 1; the (district-
  // scoped) server summary stays fresh for the unfiltered/district stat tiles,
  // and the map gets ALL matching issues (not just the current page).
  reload(): void {
    this.filterRev.update((n) => n + 1);
    // Single choke point: on a constituency-portal host, re-assert the tenant
    // scope before every fetch so no filter/clear path can widen past the seat.
    this.applyTenantScope();
    this.issuesApi.summary(this.districtId ?? undefined, this.acId ?? undefined).subscribe({ next: (s) => this.summary.set(s), error: () => {} });
    this.issuesApi.points(this.currentFilter(0)).subscribe({
      next: (p) => this.mapPoints.set(p),
      error: () => this.mapPoints.set([])
    });
    this.fetchPage(1);
  }

  /** Pin the board to the tenant constituency (constituency-portal host): scope to
   *  the AC row id, drop any district scope, and label the context with the seat
   *  name. No-op on the statewide app. */
  private applyTenantScope(): void {
    const ac = this.tenantAc();
    if (!ac) return;
    this.acId = ac.id;
    this.districtId = null;
    this.waterAssetId = null;
    this.contextLabel.set(ac.name);
  }

  /** Load one page of the list, replacing the current page. */
  private fetchPage(p: number): void {
    this.loading.set(true);
    this.issuesApi.list(this.currentFilter((p - 1) * this.pageSize)).subscribe({
      next: (items) => {
        this.issues.set(items);
        this.page.set(p);
        this.hasMore.set(items.length === this.pageSize);
        this.loading.set(false);
        this.listCol()?.nativeElement.closest('.mp-list')?.scrollTo({ top: 0 });
      },
      error: () => {
        this.issues.set([]);
        this.hasMore.set(false);
        this.loading.set(false);
      }
    });
  }

  nextPage(): void {
    if (this.hasMore() && !this.loading()) this.fetchPage(this.page() + 1);
  }

  prevPage(): void {
    if (this.page() > 1 && !this.loading()) this.fetchPage(this.page() - 1);
  }

  firstPage(): void {
    if (this.page() > 1 && !this.loading()) this.fetchPage(1);
  }

  /** Jump to the last page — only offered when an authoritative total is known. */
  lastPageJump(): void {
    const last = this.lastPage();
    if (last && last !== this.page() && !this.loading()) this.fetchPage(last);
  }

  /** Change page size and restart from page 1 (offset shifts, so the old page
   *  index would point at a different slice). */
  setPageSize(size: number): void {
    const n = Number(size);
    if (!n || n === this.pageSize) return;
    this.pageSize = n;
    this.filterRev.update((v) => v + 1);
    this.fetchPage(1);
  }

  private loadNearby(): void {
    const u = this.auth.user();
    if (!u) return;
    const f: { acId?: number; districtId?: number; status: string; limit: number } = {
      status: 'unverified',
      limit: 5
    };
    if (u.assemblyConstituencyId) {
      f.acId = u.assemblyConstituencyId;
    } else if (u.districtId) {
      f.districtId = u.districtId;
    } else {
      return;
    }
    this.nearbyLoading.set(true);
    this.issuesApi.list(f).subscribe({
      next: (items) => { this.nearbyIssues.set(items); this.nearbyLoading.set(false); },
      error: () => { this.nearbyIssues.set([]); this.nearbyLoading.set(false); }
    });
  }

  seeAllNearby(): void {
    const u = this.auth.user();
    if (!u) return;
    if (u.assemblyConstituencyId) {
      this.acId = u.assemblyConstituencyId;
      this.districtId = null;
    } else if (u.districtId) {
      this.districtId = u.districtId;
      this.acId = null;
    }
    this.status = '';
    this.reload();
  }

  open(id: number): void {
    void this.router.navigate(['/issues', id]);
  }

}
