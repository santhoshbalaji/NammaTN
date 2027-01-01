import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { LucideMapPin, LucideExternalLink, LucideMegaphone, LucideTriangleAlert } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { MetaService } from '../../core/meta/meta.service';
import { policeStationMeta } from '../../core/meta/page-meta';
import { PoliceService } from '../../core/police/police.service';
import { PoliceStationDetail, POLICE_STATION_TYPE_LABELS } from '../../core/police/police.models';
import { POLICE_ESERVICES, POLICE_HELPLINES, KAVALAN_SOS } from '../../core/police/police-services';
import { IssueService } from '../../core/issues/issue.service';
import { Issue } from '../../core/issues/issue.models';
import { IssueStatusBadgeComponent } from '../../shared/issues/issue-status-badge.component';
import { TimeAgoPipe } from '../../shared/format/time-ago.pipe';
import { LiveContactSet, LiveContactsService } from '../../core/live-contacts/live-contacts.service';
import { LiveContactComponent, LiveSourceComponent } from '../../shared/live-contacts/live-contacts.component';
import { AreaLinksComponent } from '../../shared/area/area-links.component';
import { NextStepsComponent } from '../../shared/area/next-steps.component';
import { FollowDistrictComponent, districtRef } from '../../shared/area/follow-district.component';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { BreadcrumbComponent } from '../../ui/detail/breadcrumb.component';
import { DetailMapComponent } from '../../ui/detail/detail-map.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { injectDetailI18n } from '../../ui/detail/detail.i18n';
import { DisplayCasePipe, distinctParts, nameInitials } from '../../ui/display-text';
import { PoliceChainComponent } from './police-chain.component';
import { StationCallComponent } from './station-call.component';

/**
 * /police/stations/:id — one station on `ui-detail-page`: breadcrumb, header
 * (the red "Report a problem" and "Follow" first, a place line that links its
 * police office, type badge), a large call button, the Zero-FIR notice, main panels (officers, linked
 * issues when there are any, what to do next, jobs and benefits, senior
 * officers with live numbers from the TN Police directory or a note that the
 * office is not confirmed, the district's
 * other pages, official e-services) and the right rail (location mini map +
 * address, helplines).
 */
@Component({
  selector: 'app-police-station-detail',
  imports: [
    AreaLinksComponent,
    FollowDistrictComponent,
    RouterLink,
    LucideMapPin,
    LucideExternalLink,
    LucideMegaphone,
    LiveContactComponent,
    LiveSourceComponent,
    IssueStatusBadgeComponent,
    TimeAgoPipe,
    HlmBadge,
    HlmButton,
    AsyncComponent,
    BreadcrumbComponent,
    DetailMapComponent,
    DetailPageComponent,
    DisplayCasePipe,
    ListCardComponent,
    NextStepsComponent,
    NoticeComponent,
    PageHeaderComponent,
    PanelComponent,
    PoliceChainComponent,
    StatTileComponent,
    StationCallComponent,
  ],
  template: `
    <ui-detail-page [fallbackTitle]="state() === 'ready' ? '' : i18n.t('Police station')">
      <ui-breadcrumb [items]="[
        { label: i18n.t('Police directory'), link: '/government/police' },
        { label: i18n.t('Police stations'), link: '/police/stations' },
        { label: detail() ? i18n.pick(detail()!.name, detail()!.nameLocal) : '' }]" />

      <ui-async class="dt-content" [state]="state()" [skeletonRows]="6" [errorText]="error()" (retry)="load()">
        @if (detail(); as d) {
          <ui-page-header class="dt-head" [title]="i18n.pick(d.name, d.nameLocal) | displayCase"
            [subtitle]="i18n.lang() === 'ta' ? '' : (d.nameLocal || '')">
            @if (placeLine(d)) {
              <p meta class="dt-meta"><span><svg lucideMapPin aria-hidden="true"></svg>{{ placeLine(d) }}</span>
                @if (d.unitId) { <a [routerLink]="['/police/offices', d.unitId]">{{ i18n.t('Police office') }}</a> }</p>
            }
            <div meta class="dt-badges">
              <span hlmBadge [variant]="d.stationType === 'all_women' ? 'critical' : 'secondary'">{{ i18n.t(typeLabel(d.stationType)) }}</span>
            </div>
            @if (d.districtName; as name) { <app-follow-district actions class="dt-link" [district]="districtRef(name)" /> }
            <a actions hlmBtn size="sm" class="dt-primary dt-primary--first" routerLink="/report"
              [queryParams]="{ policeStationId: d.id, station: d.name, facility: d.name, districtId: d.districtId, lat: d.latitude, lng: d.longitude, locationText: d.name }">
              <svg lucideMegaphone class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Report a problem') }}
            </a>
          </ui-page-header>

          <!-- What most visitors come for -->
          <app-station-call [station]="d" [set]="contacts()" />

          <!-- Zero-FIR / emergency note -->
          <ui-notice class="dt-notice" tone="warn" [icon]="alertIcon">
            {{ i18n.t('For a crime in progress, call 112. You can file a complaint at any/nearest station (Zero-FIR) — accurate station mapping is for guidance only.') }}
          </ui-notice>

          <div class="dt-body">
            <div class="dt-main">
              <!-- Officers reconciled to this specific station (the SHO / posted staff) -->
              <ui-panel [title]="i18n.t('Officers at this station')" [level]="2" [count]="d.officers.length || null">
                <ui-async [state]="d.officers.length ? 'ready' : 'empty'" [emptyText]="i18n.t('No officers on record for this station yet.')">
                  <ul class="dt-list">
                    @for (o of d.officers; track o.id) {
                      <li>
                        <ui-list-card dense [title]="o.name | displayCase" [description]="o.designation | displayCase" [initials]="initials(o.name)" [level]="3">
                          <ng-container badges>
                            @if (o.rankAbbr) { <span hlmBadge variant="secondary">{{ o.rankAbbr }}</span> }
                            @if (o.isIps) { <span hlmBadge variant="brand">IPS</span> }
                          </ng-container>
                          <ng-container meta><app-live-contact class="tel-whole" [set]="contacts()" [name]="o.name" [designation]="o.designation" [phoneOnly]="true" /></ng-container>
                        </ui-list-card>
                      </li>
                    }
                  </ul>
                </ui-async>
                <app-live-source foot [set]="contacts()" />
              </ui-panel>

              <!-- Reports about this station; no empty box when there are none -->
              @if (reportedIssues().length) {
                <ui-panel [title]="i18n.t('Issues at this station')" [level]="2" [count]="issueCountLabel()">
                  <ul class="dt-list">
                    @for (issue of reportedIssues(); track issue.id) {
                      <li>
                        <ui-list-card dense chevron [title]="issue.title" [link]="['/issues', issue.id]" [trailing]="'' + (issue.createdAt | timeAgo)" [level]="3">
                          <ng-container badges><app-issue-status-badge [status]="issue.displayStatus" /></ng-container>
                          <ng-container meta>@if (issue.categoryName) { <span>{{ issue.categoryName }}</span> }</ng-container>
                        </ui-list-card>
                      </li>
                    }
                  </ul>
                </ui-panel>
              }

              @if (d.districtName; as name) { <app-next-steps [district]="name" [districtId]="d.districtId" [place]="i18n.pick(d.name, d.nameLocal) | displayCase" servicesAnchor="police-services" /> }

              <!-- Escalation contacts (parent unit command officers) -->
              @if (d.contacts.length) {
                <ui-panel [title]="i18n.t('Senior officers')" [level]="2" [count]="d.contacts.length"
                  [description]="(d.unitName ?? '') | displayCase">
                  <ul class="dt-list">
                    @for (o of d.contacts; track o.id) {
                      <li>
                        <ui-list-card dense [title]="o.name | displayCase" [description]="o.designation | displayCase" [initials]="initials(o.name)" [level]="3">
                          <ng-container badges>
                            @if (o.rankAbbr) { <span hlmBadge variant="secondary">{{ o.rankAbbr }}</span> }
                            @if (o.isIps) { <span hlmBadge variant="brand">IPS</span> }
                          </ng-container>
                          <ng-container meta><app-live-contact class="tel-whole" [set]="contacts()" [name]="o.name" [designation]="o.designation" [phoneOnly]="true" /></ng-container>
                        </ui-list-card>
                      </li>
                    }
                  </ul>
                  <app-live-source foot [set]="contacts()" />
                </ui-panel>
              } @else if (!d.orgUnitSlug) {
                <ui-notice boxed [title]="i18n.t('Office not confirmed')">
                  {{ i18n.t('The official police lists do not say which office runs this place, so we do not name its senior officers.') }}
                  <a actions hlmBtn variant="outline" size="sm" routerLink="/government/police">{{ i18n.t('Police directory') }}</a>
                </ui-notice>
              }

              @if (d.districtName; as name) { <app-area-links [district]="name" [districtId]="d.districtId" /> }

              <!-- Official TN Police e-services -->
              <ui-panel id="police-services" class="ps-anchor" [title]="i18n.t('Official TN Police services')" [level]="2"
                [description]="i18n.t('Register/track an FIR or complaint on the official portal.')">
                <ul class="dt-list">
                  @for (s of eservices; track s.url) {
                    <li>
                      <a class="ps-svc" [href]="s.url" target="_blank" rel="noopener noreferrer">
                        <span class="ps-svc-label">{{ i18n.t(s.label) }} <svg lucideExternalLink class="h-3 w-3" aria-hidden="true"></svg></span>
                        <span class="ps-svc-desc">{{ i18n.t(s.desc) }}</span>
                      </a>
                    </li>
                  }
                </ul>
              </ui-panel>
            </div>

            <aside class="dt-rail" [attr.aria-label]="i18n.t('Location and contact')">
              <ui-panel [title]="i18n.t('Location')" [level]="2">
                <ui-detail-map [lat]="d.latitude" [lng]="d.longitude" [title]="d.name" [district]="d.districtName" [address]="d.address"
                  [emptyText]="i18n.t('Address not yet on record for this station.')" />
              </ui-panel>

              <ui-panel [title]="i18n.t('Helplines')" [level]="2">
                <ul class="ps-helplines">
                  @for (h of helplines; track h.number) {
                    <li>
                      <ui-stat-tile wrap [value]="h.number" [label]="i18n.t(h.label)" [href]="'tel:' + h.number"
                        [ariaLabel]="i18n.t('Call') + ' ' + h.number + ' — ' + i18n.t(h.label)" />
                    </li>
                  }
                </ul>
                <a class="ps-svc ps-svc--boxed" [href]="kavalan.android" target="_blank" rel="noopener noreferrer">
                  <span class="ps-svc-label">{{ i18n.t(kavalan.label) }} <svg lucideExternalLink class="h-3 w-3" aria-hidden="true"></svg></span>
                  <span class="ps-svc-desc">{{ i18n.t(kavalan.desc) }}</span>
                </a>
              </ui-panel>

              <app-police-chain [slug]="d.orgUnitSlug" [leaf]="i18n.pick(d.name, d.nameLocal)" [subDivision]="d.subDivision" />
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
      .ps-anchor { scroll-margin-top: 5rem; }
      /* Restyle only (the component fetches the number): keep every number whole. */
      .tel-whole ::ng-deep .lc-link { white-space: nowrap; overflow-wrap: normal; font-weight: 600; }
      .ps-helplines { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: 1fr 1fr; gap: var(--ds-space-xs); }
      .ps-helplines > li { display: flex; min-width: 0; }
      .ps-helplines ui-stat-tile { flex: 1 1 0; min-width: 0; }
      .ps-svc {
        display: flex; flex-direction: column; gap: 0.1rem; padding: var(--ds-space-xs) var(--ds-space-sm);
        border-radius: var(--ds-radius-md); text-decoration: none;
      }
      .ps-svc--boxed { border: 1px solid var(--border-default); }
      .ps-svc:hover { background: var(--surface-hover); }
      .ps-svc:focus-visible { outline: none; box-shadow: var(--focus-ring); }
      .ps-svc-label { display: inline-flex; align-items: center; gap: 0.35rem; font-size: var(--ds-text-body); font-weight: 650; color: var(--text-brand); }
      .ps-svc-desc { font-size: var(--ds-text-meta); color: var(--text-secondary); }
    `,
  ],
})
export class PoliceStationDetailComponent implements OnInit {
  readonly districtRef = districtRef;
  private readonly police = inject(PoliceService);
  private readonly issues = inject(IssueService);
  private readonly route = inject(ActivatedRoute);
  readonly i18n = injectDetailI18n();
  private readonly meta = inject(MetaService);

  readonly loading = signal(true);
  readonly error = signal('');
  readonly detail = signal<PoliceStationDetail | null>(null);
  private readonly liveContacts = inject(LiveContactsService);
  /** Station officers' phones, fetched live from the TN Police directory via the parent unit. */
  readonly contacts = signal<LiveContactSet | null>(null);
  readonly reportedIssues = signal<Issue[]>([]);

  readonly alertIcon = LucideTriangleAlert;
  readonly state = computed<AsyncState>(() => (this.loading() ? 'loading' : this.error() ? 'error' : 'ready'));

  readonly eservices = POLICE_ESERVICES;
  readonly helplines = POLICE_HELPLINES;
  readonly kavalan = KAVALAN_SOS;

  typeLabel(t: string): string {
    return POLICE_STATION_TYPE_LABELS[t] ?? t.replace(/_/g, ' ');
  }

  /** "Taluk · District" under the title. */
  placeLine(d: PoliceStationDetail): string {
    return distinctParts([d.talukName, d.districtName]).join(' · ');
  }

  readonly initials = nameInitials;

  /** Linked-issue count; the list is capped at 10, so a full page reads "10+". */
  issueCountLabel(): string {
    const n = this.reportedIssues().length;
    return n >= 10 ? '10+' : String(n);
  }

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    const id = Number(this.route.snapshot.paramMap.get('id'));
    this.error.set('');
    if (!id) {
      this.error.set(this.i18n.t('Invalid station.'));
      this.loading.set(false);
      this.meta.noindex();
      return;
    }
    this.loading.set(true);
    this.police.station(id).subscribe({
      next: (d) => {
        this.detail.set(d);
        this.contacts.set(this.liveContacts.policeUnit(d.unitId));
        this.loading.set(false);
        this.meta.set(policeStationMeta(d, this.i18n));
      },
      error: (e: { status?: number }) => {
        this.error.set(this.i18n.t('Could not load this police station.'));
        this.loading.set(false);
        // A definite 404 de-indexes the URL; transient errors never do.
        if (e?.status === 404) this.meta.noindex();
      },
    });
    this.issues.list({ policeStationId: id, sort: 'recent', limit: 10 }).subscribe({
      next: (list) => this.reportedIssues.set(list),
      error: () => undefined, // the page is whole without them
    });
  }
}
