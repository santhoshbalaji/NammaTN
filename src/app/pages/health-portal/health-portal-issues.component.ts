import { Component, OnInit, inject, signal, computed, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import {
  LucideInbox,
  LucideMessageCircle,
  LucideMapPin,
  LucideClock,
  LucideSend,
  LucideShield,
  LucideCircleCheck,
  LucideHospital,
  LucideSearch,
  LucideX,
  LucideArrowLeft,
} from '@lucide/angular';
import { HealthPortalService } from './health-portal.service';
import { PortalIssue, PortalIssueUpdate } from './health-portal.models';
import { IssuesMapComponent } from '../issues/issues-map.component';
import { IssuePoint } from '../../core/issues/issue.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { SelectDirective } from '../../ui/select.directive';
import { ServiceStatusComponent } from '../issues/service-status.component';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCheckbox } from '@spartan-ng/helm/checkbox';
import { HlmLabel } from '@spartan-ng/helm/label';
import { IssueStatusBadgeComponent } from '../../shared/issues/issue-status-badge.component';
import { SeverityBadgeComponent } from '../../shared/issues/severity-badge.component';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { EmptyStateComponent } from '../../ui/empty-state.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { FilterTagComponent } from '../../ui/filter-tag.component';
import { InputDirective } from '../../ui/input.directive';
import { NoticeComponent } from '../../ui/notice.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { DisplayCasePipe } from '../../ui/display-text';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PagerComponent } from '../../ui/pager.component';
import { ToastService } from '../../ui/toast.service';

type SortMode = 'newest' | 'oldest' | 'severity' | 'updated';

const SEV_ORDER: Record<string, number> = { critical: 0, high: 1, medium: 2, low: 3 };
const PAGE_SIZE = 20;

@Component({
  selector: 'app-health-portal-issues',
  imports: [
    FormsModule, RouterLink, SelectDirective, ServiceStatusComponent, IssuesMapComponent, HlmBadge, HlmButton, HlmCheckbox, HlmLabel,
    IssueStatusBadgeComponent, SeverityBadgeComponent, AsyncComponent, EmptyStateComponent, FilterChipsComponent, FilterTagComponent,
    InputDirective, NoticeComponent, DashboardPageComponent, PageHeaderComponent, PagerComponent, StatTileComponent, DisplayCasePipe,
    LucideInbox, LucideMessageCircle, LucideMapPin, LucideClock, LucideSend, LucideShield, LucideCircleCheck, LucideHospital,
    LucideSearch, LucideArrowLeft,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [level]="2" [title]="i18n.t('Health Issues')"
        [description]="i18n.t('Citizen-reported health issues in your scope — triage, respond and track to resolution.')">
      </ui-page-header>

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="4" [errorText]="error() ?? ''" (retry)="setFilter(statusFilter())">
        @if (allIssues().length === 0) {
          <ui-empty-state
            [title]="statusFilter() === 'open' ? 'All caught up' : 'No issues yet'"
            [message]="statusFilter() === 'open' ? 'No open health issues in your scope — nothing needs attention right now.' : 'Health issues reported by citizens will appear here.'">
            <svg lucideInbox aria-hidden="true"></svg>
          </ui-empty-state>
        } @else {
          <!-- Summary (computed from the full fetched set) -->
          <!-- KPI strip (whole fetched set; status tones only), then the status chips. -->
          <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('Health Issues')">
            @for (pill of summaryPills(); track pill.label) {
              <ui-stat-tile role="listitem" wrap [value]="pill.count" [label]="i18n.t(pill.label)"
                [tone]="pill.kind === 'open' ? 'pending' : pill.kind === 'high' ? 'critical' : pill.kind === 'resolved' ? 'resolved' : 'default'" />
            }
          </div>
          <ui-filter-chips class="hpi-status" [options]="scopeOptions()" [value]="statusFilter()" controlled (picked)="setFilter($any($event))"
            [ariaLabel]="i18n.t('Status')" />

          <div class="hpi-panes">
            <!-- ── LEFT PANE ── -->
            <section class="hpi-left" [class.hpi-hidden]="selectedId() !== null && isMobileView()" [attr.aria-label]="i18n.t('Issues')">
              <div class="hpi-map">
                <app-issues-map [points]="mapPoints()" [fluid]="true" [compact]="true" (selectPoint)="onMapSelect($event)" />
              </div>

              <div class="hpi-toolbar">
                <label class="hpi-search">
                  <span class="sr-only">{{ i18n.t('Search issues…') }}</span>
                  <svg lucideSearch class="hpi-search-icon" aria-hidden="true"></svg>
                  <input hlmInput type="search" [placeholder]="i18n.t('Search issues…')" [ngModel]="searchQuery()" (ngModelChange)="setSearchQuery($event)" />
                </label>
                <ui-filter-chips multiple [options]="severityChips()" [value]="severityFilter().length ? severityFilter() : ['all']" controlled
                  (picked)="toggleSeverity($event)" [ariaLabel]="i18n.t('Severity')" />
                <div class="hpi-selects">
                  <label class="hpi-sel">
                    <span class="sr-only">{{ i18n.t('District') }}</span>
                    <select hlmSelect [ngModel]="districtFilter()" (ngModelChange)="setDistrictFilter($event)">
                      <option value="">{{ i18n.t('All districts') }}</option>
                      @for (d of districtOptions(); track d) { <option [value]="d">{{ d }}</option> }
                    </select>
                  </label>
                  <label class="hpi-sel">
                    <span class="sr-only">{{ i18n.t('Category') }}</span>
                    <select hlmSelect [ngModel]="categoryFilter()" (ngModelChange)="setCategoryFilter($event)">
                      <option value="">{{ i18n.t('All categories') }}</option>
                      @for (c of categoryOptions(); track c) { <option [value]="c">{{ c }}</option> }
                    </select>
                  </label>
                  <!-- Sort last (the toolbar rule). -->
                  <label class="hpi-sel">
                    <span class="sr-only">{{ i18n.t('Sort by') }}</span>
                    <select hlmSelect [ngModel]="sortMode()" (ngModelChange)="setSortMode($event)">
                      <option value="newest">{{ i18n.t('Newest first') }}</option>
                      <option value="oldest">{{ i18n.t('Oldest first') }}</option>
                      <option value="severity">{{ i18n.t('Severity (high→low)') }}</option>
                      <option value="updated">{{ i18n.t('Recently updated') }}</option>
                    </select>
                  </label>
                </div>
                <div class="hpi-toggles">
                  <span class="hpi-check">
                    <hlm-checkbox inputId="hpi-hosp" [checked]="hospitalLinkedOnly()" (checkedChange)="setHospitalLinkedOnly($event)" />
                    <label hlmLabel for="hpi-hosp">{{ i18n.t('Hospital-linked only') }}</label>
                  </span>
                  <span class="hpi-check">
                    <hlm-checkbox inputId="hpi-reply" [checked]="repliedOnly()" (checkedChange)="setRepliedOnly($event)" />
                    <label hlmLabel for="hpi-reply">{{ i18n.t('Has official reply') }}</label>
                  </span>
                </div>
                @if (hasActiveFilters()) {
                  <div class="hpi-active">
                    @if (searchQuery()) { <ui-filter-tag (remove)="setSearchQuery('')">“{{ searchQuery() }}”</ui-filter-tag> }
                    @if (severityFilter().length > 0) { <ui-filter-tag (remove)="toggleSeverity('all')">{{ i18n.t('Sev:') }} {{ severityFilter().join(', ') }}</ui-filter-tag> }
                    @if (districtFilter()) { <ui-filter-tag (remove)="setDistrictFilter('')">{{ districtFilter() }}</ui-filter-tag> }
                    @if (categoryFilter()) { <ui-filter-tag (remove)="setCategoryFilter('')">{{ categoryFilter() }}</ui-filter-tag> }
                    @if (hospitalLinkedOnly()) { <ui-filter-tag (remove)="setHospitalLinkedOnly(false)">{{ i18n.t('Hospital-linked') }}</ui-filter-tag> }
                    @if (repliedOnly()) { <ui-filter-tag (remove)="setRepliedOnly(false)">{{ i18n.t('Has reply') }}</ui-filter-tag> }
                    <button hlmBtn variant="link" size="xs" type="button" (click)="clearAllFilters()">{{ i18n.t('Clear all') }}</button>
                  </div>
                }
              </div>

              @if (sortedIssues().length === 0) {
                <ui-async state="empty" [emptyText]="i18n.t('No issues match your filters.')">
                  <button emptyActions hlmBtn variant="outline" size="sm" type="button" (click)="clearAllFilters()">{{ i18n.t('Clear all filters') }}</button>
                </ui-async>
              } @else {
                <p class="hpi-count" role="status"><strong>{{ filteredIssues().length }}</strong> {{ i18n.t('of') }} <strong>{{ allIssues().length }}</strong> {{ i18n.t('issues') }}</p>
                <ul class="hpi-list">
                  @for (issue of pagedIssues(); track issue.id) {
                    <li>
                      <button hlmBtn variant="ghost" type="button" class="hpi-item" [class.hpi-item--on]="selectedId() === issue.id"
                        [attr.aria-pressed]="selectedId() === issue.id" (click)="select(issue.id)">
                        <span class="hpi-item-badges">
                          <app-severity-badge [severity]="issue.severity" />
                          <app-issue-status-badge [status]="issue.displayStatus" appearance="tint" />
                          @if (hasReplies(issue)) {
                            <span hlmBadge variant="resolved" [title]="i18n.t('Has official reply')"><svg lucideCircleCheck class="h-3 w-3" aria-hidden="true"></svg>{{ i18n.t('Has reply') }}</span>
                          }
                        </span>
                        <span class="hpi-item-title">{{ issue.title }}</span>
                        <span class="hpi-item-meta">
                          @if (issue.hospitalName) {
                            <span><svg lucideHospital aria-hidden="true"></svg>{{ issue.hospitalName | displayCase }}</span>
                          } @else if (issue.districtName) {
                            <span><svg lucideMapPin aria-hidden="true"></svg>{{ issue.districtName }}@if (issue.talukName) { · {{ issue.talukName }} }</span>
                          }
                          <span><svg lucideClock aria-hidden="true"></svg>{{ age(issue.createdAt) }}</span>
                        </span>
                      </button>
                    </li>
                  }
                </ul>
                @if (totalPages() > 1) {
                  <ui-pager class="hpi-pager" [page]="page()" [lastPage]="totalPages()" [hasMore]="page() < totalPages()"
                    (first)="page.set(1)" (prev)="prevPage()" (next)="nextPage()" (last)="page.set(totalPages())" />
                }
              }
            </section>

            <!-- ── RIGHT PANE ── -->
            <section class="hpi-right" [class.hpi-hidden]="selectedId() === null && isMobileView()" [attr.aria-label]="i18n.t('Issue details')">
              @if (selectedIssue(); as sel) {
                <button hlmBtn variant="ghost" size="sm" type="button" class="hpi-back" (click)="selectedId.set(null)">
                  <svg lucideArrowLeft class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Back to list') }}
                </button>
                <article class="hpi-detail">
                  <div class="hpi-detail-badges">
                    <app-severity-badge [severity]="sel.severity" />
                    <app-issue-status-badge [status]="sel.displayStatus" />
                    @if (sel.categoryName) {
                      <span hlmBadge variant="outline">{{ sel.categoryName }}</span>
                    }
                  </div>
                  <h3 class="hpi-detail-title">{{ sel.title }}</h3>
                  <div class="hpi-detail-meta">
                    <span><svg lucideClock aria-hidden="true"></svg>{{ i18n.t('Reported') }} {{ age(sel.createdAt) }}</span>
                    @if (sel.hospitalId && sel.hospitalName) {
                      <a [routerLink]="['/health-portal/hospitals', sel.hospitalId]"><svg lucideHospital aria-hidden="true"></svg>{{ sel.hospitalName | displayCase }}</a>
                    }
                    @if (sel.districtName || sel.talukName) {
                      <span><svg lucideMapPin aria-hidden="true"></svg>{{ joinLocation(sel.districtName, sel.talukName) }}</span>
                    }
                    @if (sel.departmentName) { <span>{{ sel.departmentName }}</span> }
                  </div>
                  @if (sel.description) { <p class="hpi-desc">{{ sel.description }}</p> }
                  @if (sel.locationText) { <p class="hpi-loc"><svg lucideMapPin aria-hidden="true"></svg>{{ sel.locationText }}</p> }
                  @if (sel.photoUrl) { <img [src]="sel.photoUrl" [alt]="i18n.t('Issue photo')" class="hpi-photo" loading="lazy" /> }

                  <!-- Case management: Right-to-Service lifecycle (acknowledge →
                       in progress → resolve/reject), SLA & escalation. Backend
                       re-verifies health-tier scope on every action. -->
                  <app-service-status [issueId]="sel.id" [isReporter]="false" />

                  @if (timelineLoading(sel.id)) {
                    <p class="hpi-muted" role="status">{{ i18n.t('Loading responses…') }}</p>
                  } @else if (timeline(sel.id).length > 0) {
                    <h4 class="hpi-label">{{ i18n.t('Conversation') }}</h4>
                    <ol class="hpi-timeline">
                      @for (upd of timeline(sel.id); track upd.id) {
                        <li class="hpi-upd" [class.hpi-upd--official]="upd.isOfficial">
                          <div class="hpi-upd-head">
                            @if (upd.isOfficial) {
                              <span hlmBadge variant="brand"><svg lucideShield class="h-3 w-3" aria-hidden="true"></svg>{{ upd.officialLabel || upd.officialDept || i18n.t('Health Dept') }}</span>
                            } @else {
                              <span class="hpi-avatar" aria-hidden="true">{{ initials(upd.displayName) }}</span>
                            }
                            <span class="hpi-upd-who">{{ upd.displayName }}</span>
                            <span class="hpi-upd-time">{{ age(upd.createdAt) }}</span>
                          </div>
                          <p class="hpi-upd-body">{{ upd.body }}</p>
                          @if (upd.photoUrl) { <img [src]="upd.photoUrl" [alt]="i18n.t('Update photo')" class="hpi-upd-photo" loading="lazy" /> }
                        </li>
                      }
                    </ol>
                  }

                  <!-- Reply composer -->
                  <form class="hpi-reply" (submit)="$event.preventDefault(); submitReply(sel.id)">
                    <label hlmLabel for="hpi-reply-area" class="hpi-label">{{ i18n.t('Post official response') }}</label>
                    <textarea hlmInput id="hpi-reply-area" name="reply" rows="3" aria-describedby="hpi-reply-hint"
                      [ngModel]="replyDraft()" (ngModelChange)="replyDraft.set($event)" [disabled]="replying()"
                      [placeholder]="i18n.t('Write your official response here… (e.g. action taken, referral, update on resolution)')"></textarea>
                    <p id="hpi-reply-hint" class="hpi-muted">{{ i18n.t('Your reply will appear as an official Health Department response, visible to the citizen and the public.') }}</p>
                    @if (replyError()) { <ui-notice tone="critical" live>{{ replyError() }}</ui-notice> }
                    <div class="hpi-reply-row">
                      <button hlmBtn type="submit" [disabled]="replying() || !replyDraft().trim()">
                        <svg lucideSend class="h-4 w-4" aria-hidden="true"></svg>{{ replying() ? i18n.t('Posting…') : i18n.t('Post response') }}
                      </button>
                    </div>
                  </form>
                </article>
              } @else {
                <ui-empty-state title="Select an issue to view details" message="Choose an issue from the list on the left.">
                  <svg lucideMessageCircle aria-hidden="true"></svg>
                </ui-empty-state>
              }
            </section>
          </div>
        }
      </ui-async>
    </ui-dashboard-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .page-head { padding: 0 0 var(--ds-space-md); }
    .hpi-count { margin: var(--ds-space-xs) 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .hpi-count strong { color: var(--text-primary); }
    .hpi-status { display: block; margin: var(--ds-space-sm) 0 var(--ds-space-md); }
    .hpi-panes { display: grid; grid-template-columns: minmax(0, 5fr) minmax(0, 6fr); gap: var(--ds-space-lg); align-items: start; }
    @media (max-width: 900px) { .hpi-panes { grid-template-columns: minmax(0, 1fr); } .hpi-hidden { display: none; } }
    @media (min-width: 901px) { .hpi-back { display: none; } .hpi-right { position: sticky; top: 0; } }
    .hpi-left, .hpi-right { display: flex; flex-direction: column; gap: var(--ds-space-sm); min-width: 0; }
    .hpi-map { height: 16rem; border-radius: var(--ds-radius-lg); overflow: hidden; border: 1px solid var(--border-default); }
    .hpi-toolbar { display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    .hpi-search { position: relative; }
    .hpi-search input { padding-left: 2rem; }
    .hpi-search-icon { position: absolute; left: 0.65rem; top: 50%; translate: 0 -50%; width: 1rem; height: 1rem; color: var(--text-muted); pointer-events: none; }
    .hpi-selects { display: grid; grid-template-columns: 1fr 1fr; gap: var(--ds-space-xs); }
    .hpi-sel { min-width: 0; }
    .hpi-toggles { display: flex; flex-wrap: wrap; gap: var(--ds-space-md); }
    .hpi-check { display: inline-flex; align-items: center; gap: var(--ds-space-xs); }
    .hpi-active { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-2xs); }
    .hpi-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    /* The list item is a helm ghost button; unlayered CSS re-lays it out as a card row. */
    .hpi-item {
      display: flex; flex-direction: column; align-items: stretch; gap: var(--ds-space-2xs);
      width: 100%; height: auto; padding: var(--ds-space-sm) var(--ds-space-md); text-align: left; white-space: normal;
      background: var(--surface-card); border: 1px solid var(--border-default); border-radius: var(--ds-radius-lg);
      box-shadow: var(--ds-shadow-xs); color: inherit; font-weight: 400;
    }
    .hpi-item:hover { border-color: var(--border-strong); background: var(--surface-card); box-shadow: var(--ds-shadow-md); }
    .hpi-item--on { border-color: var(--border-brand); background: var(--surface-selected); }
    .hpi-item--on:hover { background: var(--surface-selected); }
    .hpi-item-badges { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-2xs); }
    .hpi-item-title { font-size: var(--ds-text-card-title); font-weight: var(--ds-text-card-title-weight); line-height: var(--ds-text-card-title-leading); color: var(--text-primary); }
    .hpi-item-meta, .hpi-detail-meta { display: flex; flex-wrap: wrap; gap: var(--ds-space-2xs) var(--ds-space-sm); font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .hpi-item-meta span, .hpi-detail-meta > * { display: inline-flex; align-items: center; gap: 0.3rem; }
    .hpi-item-meta svg, .hpi-detail-meta svg, .hpi-loc svg { width: 0.875rem; height: 0.875rem; color: var(--text-muted); flex-shrink: 0; }
    .hpi-detail-meta a { color: var(--text-brand); text-decoration: none; font-weight: 600; }
    .hpi-detail-meta a:hover { text-decoration: underline; }
    .hpi-pager { margin-top: var(--ds-space-sm); }
    .hpi-detail {
      display: flex; flex-direction: column; gap: var(--ds-space-sm); padding: var(--ds-space-md) var(--ds-space-lg);
      background: var(--surface-card); border: 1px solid var(--border-default); border-radius: var(--ds-radius-lg); box-shadow: var(--ds-shadow-xs);
    }
    .hpi-back { align-self: flex-start; }
    .hpi-detail-badges { display: flex; flex-wrap: wrap; gap: var(--ds-space-2xs); }
    .hpi-detail-title { margin: 0; font-size: var(--ds-text-section-title); font-weight: var(--ds-text-section-title-weight); line-height: var(--ds-text-section-title-leading); color: var(--text-primary); }
    .hpi-desc { margin: 0; font-size: var(--ds-text-body); line-height: var(--ds-text-body-leading); color: var(--text-primary); white-space: pre-line; }
    .hpi-loc { display: inline-flex; align-items: center; gap: 0.3rem; margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .hpi-photo { max-width: 100%; max-height: 18rem; object-fit: cover; border-radius: var(--ds-radius-md); border: 1px solid var(--border-soft); }
    .hpi-muted { margin: 0; font-size: var(--ds-text-meta); color: var(--text-muted); }
    .hpi-label { margin: var(--ds-space-xs) 0 0; font-size: var(--ds-text-label); font-weight: 700; color: var(--text-muted); }
    .hpi-timeline { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    .hpi-upd { padding: var(--ds-space-sm); border: 1px solid var(--border-soft); border-radius: var(--ds-radius-md); background: var(--surface-muted); }
    .hpi-upd--official { background: var(--brand-soft); border-color: var(--border-brand); }
    .hpi-upd-head { display: flex; align-items: center; gap: var(--ds-space-xs); flex-wrap: wrap; font-size: var(--ds-text-meta); }
    .hpi-avatar { display: inline-grid; place-items: center; width: 1.6rem; height: 1.6rem; border-radius: var(--ds-radius-pill); background: var(--surface-card); border: 1px solid var(--border-default); font-size: var(--ds-text-micro); font-weight: 700; color: var(--text-secondary); }
    .hpi-upd-who { font-weight: 600; color: var(--text-primary); }
    .hpi-upd-time { margin-left: auto; color: var(--text-muted); }
    .hpi-upd-body { margin: var(--ds-space-2xs) 0 0; font-size: var(--ds-text-body); color: var(--text-primary); white-space: pre-line; }
    .hpi-upd-photo { margin-top: var(--ds-space-xs); max-width: 100%; max-height: 12rem; border-radius: var(--ds-radius-sm); }
    .hpi-reply { display: flex; flex-direction: column; gap: var(--ds-space-xs); padding-top: var(--ds-space-sm); border-top: 1px solid var(--border-soft); }
    .hpi-reply-row { display: flex; justify-content: flex-end; }
  `],
})
export class HealthPortalIssuesComponent implements OnInit {
  private readonly service = inject(HealthPortalService);
  private readonly toast = inject(ToastService);
  readonly i18n = inject(I18nService);

  readonly state = computed<AsyncState>(() => (this.loading() ? 'loading' : this.error() ? 'error' : 'ready'));
  readonly scopeOptions = computed<FilterChipOption[]>(() => [
    { value: 'open', label: this.i18n.t('Open') },
    { value: 'all', label: this.i18n.t('All') },
  ]);
  readonly severityChips = computed<FilterChipOption[]>(() =>
    this.severityOptions.map((o) => ({ value: o.value, label: this.i18n.t(o.label) }))
  );

  pillVariant(kind: string): 'outline' | 'pending' | 'critical' | 'resolved' {
    return kind === 'open' ? 'pending' : kind === 'high' ? 'critical' : kind === 'resolved' ? 'resolved' : 'outline';
  }

  readonly loading = signal(true);
  readonly error = signal<string | null>(null);

  /** Raw fetched list (tier-scoped by server). */
  readonly allIssues = signal<PortalIssue[]>([]);

  readonly statusFilter = signal<'open' | 'all'>('open');
  readonly sortMode = signal<SortMode>('newest');

  /** ID of the currently selected issue (two-pane selection). */
  readonly selectedId = signal<number | null>(null);

  /** Whether we're in mobile collapsed mode (approximated by a signal set on load). */
  readonly isMobileView = signal(false);

  // ── Client-side filter signals ──
  readonly searchQuery = signal('');
  readonly severityFilter = signal<string[]>([]);
  readonly districtFilter = signal('');
  readonly categoryFilter = signal('');
  readonly hospitalLinkedOnly = signal(false);
  readonly repliedOnly = signal(false);

  /** Severity filter options. */
  readonly severityOptions = [
    { value: 'all', label: 'All' },
    { value: 'low', label: 'Low' },
    { value: 'medium', label: 'Med' },
    { value: 'high', label: 'High' },
    { value: 'critical', label: 'Critical' },
  ];

  /** Derived distinct district names from fetched list. */
  readonly districtOptions = computed(() =>
    [...new Set(this.allIssues().map(i => i.districtName).filter((d): d is string => !!d))].sort()
  );

  /** Derived distinct category names from fetched list. */
  readonly categoryOptions = computed(() =>
    [...new Set(this.allIssues().map(i => i.categoryName).filter((c): c is string => !!c))].sort()
  );

  /** Whether any client-side filter is active. */
  readonly hasActiveFilters = computed(() =>
    !!this.searchQuery() ||
    this.severityFilter().length > 0 ||
    !!this.districtFilter() ||
    !!this.categoryFilter() ||
    this.hospitalLinkedOnly() ||
    this.repliedOnly()
  );

  /** Filtered issues (client-side). */
  readonly filteredIssues = computed(() => {
    const q = this.searchQuery().toLowerCase();
    const sevs = this.severityFilter();
    const dist = this.districtFilter();
    const cat = this.categoryFilter();
    const hospOnly = this.hospitalLinkedOnly();
    const replOnly = this.repliedOnly();

    return this.allIssues().filter(i => {
      if (q) {
        const haystack = [
          i.title,
          i.description,
          i.districtName,
          i.talukName,
          i.hospitalName,
          i.categoryName,
          i.locationText,
        ].filter(Boolean).join(' ').toLowerCase();
        if (!haystack.includes(q)) return false;
      }
      if (sevs.length > 0 && !sevs.includes(i.severity)) return false;
      if (dist && i.districtName !== dist) return false;
      if (cat && i.categoryName !== cat) return false;
      if (hospOnly && !i.hospitalId) return false;
      if (replOnly && !this.hasReplies(i)) return false;
      return true;
    });
  });

  /** Map markers for the currently-filtered issues (same list the left pane renders). */
  readonly mapPoints = computed<IssuePoint[]>(() =>
    this.filteredIssues()
      .filter(i => i.mapLatitude && i.mapLongitude)
      .map(i => ({
        id: i.id,
        title: i.title,
        categorySlug: i.categorySlug,
        categoryName: i.categoryName,
        categoryIcon: i.categoryIcon,
        status: i.displayStatus as IssuePoint['status'],
        severity: i.severity as IssuePoint['severity'],
        districtName: i.districtName,
        photoUrl: i.photoUrl,
        latitude: i.mapLatitude as number,
        longitude: i.mapLongitude as number,
        acId: i.acId,
        acName: i.acName,
        approximate: i.approximate
      }))
  );

  /** Sorted view of filtered issues. */
  readonly sortedIssues = computed(() => {
    const list = [...this.filteredIssues()];
    const mode = this.sortMode();
    if (mode === 'newest') {
      return list.sort((a, b) => new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime());
    }
    if (mode === 'oldest') {
      return list.sort((a, b) => new Date(a.createdAt).getTime() - new Date(b.createdAt).getTime());
    }
    if (mode === 'updated') {
      return list.sort((a, b) => new Date(b.updatedAt).getTime() - new Date(a.updatedAt).getTime());
    }
    // severity: critical > high > medium > low
    return list.sort((a, b) => (SEV_ORDER[a.severity] ?? 9) - (SEV_ORDER[b.severity] ?? 9));
  });

  // ── Pagination ──
  readonly pageSize = PAGE_SIZE;
  readonly page = signal(1);

  /** Slice of sortedIssues for the current page. */
  readonly pagedIssues = computed(() => {
    const p = this.page();
    return this.sortedIssues().slice((p - 1) * PAGE_SIZE, p * PAGE_SIZE);
  });

  /** Total number of pages. */
  readonly totalPages = computed(() =>
    Math.max(1, Math.ceil(this.sortedIssues().length / PAGE_SIZE))
  );


  /** The currently selected issue object. */
  readonly selectedIssue = computed(() => {
    const id = this.selectedId();
    if (id === null) return null;
    return this.allIssues().find(i => i.id === id) ?? null;
  });

  /** Summary pills — computed from the full fetched set. */
  readonly summaryPills = computed(() => {
    const all = this.allIssues();
    const total = all.length;
    if (total === 0) return [];
    const open = all.filter(i => i.displayStatus !== 'resolved').length;
    const highCount = all.filter(i => i.severity === 'high' || i.severity === 'critical').length;
    const resolved = all.filter(i => i.displayStatus === 'resolved').length;
    const pills: { label: string; count: number; kind: string }[] = [];
    pills.push({ label: 'Total', count: total, kind: 'default' });
    pills.push({ label: 'Open', count: open, kind: 'open' });
    pills.push({ label: 'High severity', count: highCount, kind: 'high' });
    pills.push({ label: 'Resolved', count: resolved, kind: 'resolved' });
    return pills;
  });

  /** Per-issue timeline (populated on selection). */
  private readonly timelineMap = signal<Record<number, PortalIssueUpdate[]>>({});

  /** Per-issue timeline loading state. */
  private readonly timelineLoadingMap = signal<Record<number, boolean>>({});

  /** Read timeline for a given issue id. */
  timeline(id: number): PortalIssueUpdate[] {
    return this.timelineMap()[id] ?? [];
  }

  timelineLoading(id: number): boolean {
    return this.timelineLoadingMap()[id] ?? false;
  }

  /** Whether this issue has an official reply. Trusts the server-computed
   *  `hasOfficialReply` flag (reliable on first load, before any timeline is
   *  fetched), and also honours a reply added in-session via the loaded
   *  timeline. */
  hasReplies(issue: PortalIssue): boolean {
    if (issue.hasOfficialReply) return true;
    return (this.timelineMap()[issue.id] ?? []).some(u => u.isOfficial);
  }

  /** Flip the in-memory `hasOfficialReply` flag after posting a reply, so the
   *  list badge and "Has official reply" filter update without a full reload. */
  private markIssueReplied(id: number): void {
    this.allIssues.update(list =>
      list.map(i => (i.id === id ? { ...i, hasOfficialReply: true } : i)),
    );
  }

  readonly replyDraft = signal('');
  readonly replying = signal(false);
  readonly replyError = signal<string | null>(null);
  readonly replySuccess = signal(false);

  ngOnInit(): void {
    // Detect mobile on init (rough check, no resize observer needed for this)
    this.isMobileView.set(typeof window !== 'undefined' && window.innerWidth <= 900);
    this.load();
  }

  setFilter(f: 'open' | 'all'): void {
    if (f === this.statusFilter()) return;
    this.statusFilter.set(f);
    this.page.set(1);
    this.selectedId.set(null);
    this.load();
  }

  setSortMode(m: SortMode): void {
    this.sortMode.set(m);
    this.page.set(1);
  }

  setSearchQuery(q: string): void {
    this.searchQuery.set(q);
    this.page.set(1);
  }

  setDistrictFilter(d: string): void {
    this.districtFilter.set(d);
    this.page.set(1);
  }

  setCategoryFilter(c: string): void {
    this.categoryFilter.set(c);
    this.page.set(1);
  }

  setHospitalLinkedOnly(v: boolean): void {
    this.hospitalLinkedOnly.set(v);
    this.page.set(1);
  }

  setRepliedOnly(v: boolean): void {
    this.repliedOnly.set(v);
    this.page.set(1);
  }

  isSevSelected(value: string): boolean {
    if (value === 'all') return this.severityFilter().length === 0;
    return this.severityFilter().includes(value);
  }

  toggleSeverity(value: string): void {
    if (value === 'all') {
      this.severityFilter.set([]);
      this.page.set(1);
      return;
    }
    const cur = this.severityFilter();
    if (cur.includes(value)) {
      this.severityFilter.set(cur.filter(v => v !== value));
    } else {
      this.severityFilter.set([...cur, value]);
    }
    this.page.set(1);
  }

  clearAllFilters(): void {
    this.searchQuery.set('');
    this.severityFilter.set([]);
    this.districtFilter.set('');
    this.categoryFilter.set('');
    this.hospitalLinkedOnly.set(false);
    this.repliedOnly.set(false);
    this.page.set(1);
  }

  prevPage(): void {
    if (this.page() > 1) this.page.update(p => p - 1);
  }

  nextPage(): void {
    if (this.page() < this.totalPages()) this.page.update(p => p + 1);
  }

  private load(): void {
    this.loading.set(true);
    this.error.set(null);
    this.service.issues(this.statusFilter()).subscribe({
      next: (list) => {
        this.allIssues.set(list);
        this.loading.set(false);
        // Auto-select first issue after load (desktop only — mobile should show the list)
        if (list.length > 0 && this.selectedId() === null && !this.isMobileView()) {
          this.select(list[0].id);
        }
      },
      error: () => {
        this.error.set(this.i18n.t('Could not load issues. Please try again.'));
        this.loading.set(false);
      }
    });
  }

  /** Select an issue row (two-pane). */
  select(id: number): void {
    if (this.selectedId() === id) return;
    this.selectedId.set(id);
    this.replyDraft.set('');
    this.replyError.set(null);
    this.replySuccess.set(false);
    if (!this.timelineMap()[id]) {
      this.loadTimeline(id);
    }
  }

  /** Select an issue from a map marker click — jumps to whichever page it's on
   *  (sorted/filtered order), so selection stays correct even off-screen. */
  onMapSelect(id: number): void {
    const idx = this.sortedIssues().findIndex(i => i.id === id);
    if (idx !== -1) {
      this.page.set(Math.floor(idx / PAGE_SIZE) + 1);
    }
    this.select(id);
  }

  /** Fetch the issue's existing update/reply timeline from the server. */
  loadTimeline(id: number): void {
    this.timelineLoadingMap.update(m => ({ ...m, [id]: true }));
    this.service.issueUpdates(id).subscribe({
      next: (updates) => {
        this.timelineMap.update((m) => ({ ...m, [id]: updates }));
        this.timelineLoadingMap.update(m => ({ ...m, [id]: false }));
      },
      error: () => {
        this.timelineLoadingMap.update(m => ({ ...m, [id]: false }));
        /* timeline is best-effort; reply box still works */
      },
    });
  }

  submitReply(issueId: number): void {
    const body = this.replyDraft().trim();
    if (!body) return;
    this.replying.set(true);
    this.replyError.set(null);
    this.replySuccess.set(false);
    this.service.replyToIssue(issueId, body).subscribe({
      next: () => {
        this.replyDraft.set('');
        this.replying.set(false);
        this.replySuccess.set(true);
        this.toast.success(this.i18n.t('Response posted'));
        // Reflect the new reply immediately: flip the server-computed flag on the
        // in-memory issue so the list badge/filter stay correct without a reload.
        this.markIssueReplied(issueId);
        // Invalidate cache and re-fetch so timeline reflects canonical server state.
        this.timelineMap.update(m => { const copy = { ...m }; delete copy[issueId]; return copy; });
        this.loadTimeline(issueId);
      },
      error: (err) => {
        const msg = err?.error?.error || this.i18n.t('Could not post reply. Please try again.');
        this.replyError.set(msg);
        this.replying.set(false);
      }
    });
  }

  displayLabel(status: string): string {
    switch (status) {
      case 'unverified':   return this.i18n.t('Unverified');
      case 'verified':     return this.i18n.t('Verified');
      case 'disputed':     return this.i18n.t('Disputed');
      case 'fix_pending':  return this.i18n.t('Fix pending');
      case 'fix_disputed': return this.i18n.t('Fix disputed');
      case 'resolved':     return this.i18n.t('Resolved');
      default:             return status;
    }
  }

  age(iso: string): string {
    const ms = Date.now() - new Date(iso).getTime();
    const mins = Math.floor(ms / 60000);
    if (mins < 1) return this.i18n.t('just now');
    if (mins < 60) return `${mins}${this.i18n.t('m ago')}`;
    const hrs = Math.floor(mins / 60);
    if (hrs < 24) return `${hrs}${this.i18n.t('h ago')}`;
    const days = Math.floor(hrs / 24);
    if (days < 30) return `${days}${this.i18n.t('d ago')}`;
    const months = Math.floor(days / 30);
    return `${months}${this.i18n.t('mo ago')}`;
  }

  /** Join non-empty location parts with a separator. */
  joinLocation(...parts: (string | null | undefined)[]): string {
    return parts.filter(p => !!p).join(' · ');
  }

  /** Extract 1–2 letter initials from a display name. */
  initials(name: string): string {
    if (!name) return '?';
    const parts = name.trim().split(/\s+/);
    if (parts.length === 1) return parts[0].charAt(0).toUpperCase();
    return (parts[0].charAt(0) + parts[parts.length - 1].charAt(0)).toUpperCase();
  }
}
