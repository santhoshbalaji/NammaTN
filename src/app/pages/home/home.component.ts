import { injectStaffI18n } from '../../ui/staff/staff.i18n';
import { Component, OnInit, PLATFORM_ID, computed, effect, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';
import { RouterLink } from '@angular/router';
import {
  LucideMapPin, LucideChevronRight, LucideShieldAlert,
  LucideHeartPulse,
  LucideInbox, LucideGauge, LucideShield, LucideChartArea, LucideArrowRight,
  LucideMegaphone, LucideAlertTriangle, LucideCheckCheck,
  LucideClock, LucideShieldCheck, LucideFlame, LucideAward
} from '@lucide/angular';
import { AuthService } from '../../core/auth/auth.service';
import { IssueService } from '../../core/issues/issue.service';
import { Issue, IssueSummary, VERIFY_THRESHOLD } from '../../core/issues/issue.models';
import { ReputationService } from '../../core/reputation/reputation.service';
import { Reputation } from '../../core/reputation/reputation.models';
import { PlaceContextService, CitizenPlace } from '../../core/place/place-context.service';
import { DistrictsService } from '../../core/districts/districts.service';
import { HospitalService } from '../../core/hospitals/hospital.service';
import { Hospital } from '../../core/hospitals/hospital.models';
import { IssueStatusBadgeComponent } from '../../shared/issues/issue-status-badge.component';
import { ReportCtaComponent } from '../../shared/issues/report-cta.component';
import { MiningWatchCardComponent } from '../../shared/mining-watch/mining-watch-card.component';
import { TimeAgoPipe } from '../../shared/format/time-ago.pipe';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmAvatar, HlmAvatarFallback, HlmAvatarImage } from '@spartan-ng/helm/avatar';
import { HlmProgress, HlmProgressIndicator } from '@spartan-ng/helm/progress';
import { PageComponent } from '../../ui/page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { NoticeComponent } from '../../ui/notice.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DisplayCasePipe } from '../../ui/display-text';

const CAT_COLORS = [
  'var(--map-cat-1)', 'var(--map-cat-2)', 'var(--map-cat-3)',
  'var(--map-cat-4)', 'var(--map-cat-5)', 'var(--map-cat-6)'
];

/** A representative resolved for the citizen's area, ready to render. */
interface RepCard {
  name: string;
  party?: string;
  constituency: string;
  photoUrl?: string;
}

/** The workspace a staff viewer also belongs to (drives the "back to portal"
 *  strip). Null for a pure citizen or an admin (whose tools live in the sidebar). */
type WorkspaceRole = 'official' | 'representative' | 'health' | 'police' | 'finance' | null;

interface WorkspaceMeta {
  label: string;
  desc: string;
  route: string;
}

/** One "needs your attention" row, derived from the status of the viewer's own
 *  reports — a to-do, not a passive list. */
interface AttentionItem {
  id: number;
  title: string;
  tone: 'danger' | 'warning' | 'info';
  reason: string;
  action: string;
}

@Component({
  selector: 'app-home',
  imports: [DisplayCasePipe, 
    RouterLink,
    LucideMapPin, LucideChevronRight, LucideShieldAlert,
    LucideHeartPulse,
    LucideArrowRight, LucideMegaphone, LucideAlertTriangle, LucideCheckCheck,
    LucideClock, LucideShieldCheck, LucideFlame, LucideAward, LucideShield,
    IssueStatusBadgeComponent, ReportCtaComponent, TimeAgoPipe, MiningWatchCardComponent,
    HlmButton, HlmBadge, HlmCard, HlmAvatar, HlmAvatarImage, HlmAvatarFallback, HlmProgress, HlmProgressIndicator,
    PageComponent, PageHeaderComponent, StatTileComponent, NoticeComponent, ListCardComponent, AsyncComponent,
  ],
  template: `
    <ui-page class="home">

      <!-- ── HEADER — greeting, place, primary action, then a snapshot of the
           citizen's OWN numbers (reported / verified / resolved) with a focal
           "needs attention" tile. Personal metrics lead; state-wide comes last. ── -->
      <section class="hero">
        <ui-page-header [title]="'வணக்கம், ' + firstName()" [description]="headSub()" [bordered]="myTotal() > 0">
          @if (place(); as p) {
            <a actions hlmBtn variant="outline" size="sm" class="place-chip" routerLink="/profile" [title]="i18n.t('Change your area')">
              <svg lucideMapPin aria-hidden="true"></svg>
              <span>{{ p.acName || p.districtName }}</span>
            </a>
          }
          <app-report-cta actions />
        </ui-page-header>

        @if (myTotal() > 0) {
          <div class="snapshot">
            <ui-stat-tile wrap [value]="myTotal()" [label]="i18n.t('Reported by you')" [link]="['/issues']" [queryParams]="{ mine: true }" />
            <ui-stat-tile wrap [value]="myVerified()" [label]="i18n.t('Community verified')" tone="verified"
                          [link]="['/issues']" [queryParams]="{ mine: true, status: 'verified' }" />
            <ui-stat-tile wrap [value]="myResolved()" [label]="i18n.t('Resolved')" tone="resolved"
                          [link]="['/issues']" [queryParams]="{ mine: true, status: 'resolved' }" />
            @if (attnCount() > 0) {
              <ui-stat-tile class="snap-focal" wrap [icon]="icons.alert" [value]="attnCount()"
                            [label]="i18n.t('Need your attention')" [hint]="attnPhrase()" [link]="focalLink()" />
            } @else {
              <ui-stat-tile class="snap-focal" wrap tone="resolved" [icon]="icons.checkCheck" [value]="i18n.t('All clear')"
                            [label]="i18n.t('No reports need your action')" [link]="['/issues']" [queryParams]="{ mine: true }" />
            }
          </div>
        }
      </section>

      <!-- Role-aware strip — staff who also browse as citizens get a calm door
           back to their workspace. The body below stays citizen-centric. -->
      @if (workspaceMeta(); as w) {
        <ui-notice tone="brand" [icon]="workspaceIcon()" [title]="i18n.t(viewingKey)">
          {{ i18n.t(w.label) }} — {{ i18n.t(w.desc) }}
          <a actions hlmBtn size="sm" [routerLink]="w.route">{{ i18n.t('Go to portal') }} <svg lucideArrowRight aria-hidden="true"></svg></a>
        </ui-notice>
      }

      <!-- Returning citizen — a calm "what moved while you were away" recap. -->
      @if (isReturning() && recap(); as r) {
        <section class="recap" aria-labelledby="home-recap">
          <h2 class="section-title" id="home-recap">{{ i18n.t('Since you were away') }} <span hlmBadge variant="civic">{{ r.days }} {{ i18n.t('days') }}</span></h2>
          <div class="tiles">
            <ui-stat-tile [value]="r.updated" [label]="i18n.t('reports updated')" />
            <ui-stat-tile [value]="r.resolved" [label]="i18n.t('now resolved')" tone="resolved" />
            <ui-stat-tile wrap [value]="myTotal()" [label]="i18n.t('your reports')" />
          </div>
        </section>
      }

      <!-- New citizen — onboarding-first: two clear steps, then how it works. -->
      @if (isNew()) {
        <section class="onboard" aria-labelledby="home-start">
          <h2 class="section-title" id="home-start">{{ i18n.t('Get started') }}</h2>
          <div class="card-grid">
            @if (!place()) {
              <ui-list-card dense [title]="i18n.t('Set your area')" [description]="i18n.t('See issues, reps and hospitals near you')" [link]="'/profile'">
                <span badges hlmBadge variant="brand"><svg lucideMapPin aria-hidden="true"></svg>{{ i18n.t('Your area') }}</span>
              </ui-list-card>
            }
            <ui-list-card dense [title]="i18n.t('Report your first issue')" [description]="i18n.t('Potholes, water, power, safety — in about two minutes')" [link]="'/report'">
              <span badges hlmBadge variant="brand"><svg lucideMegaphone aria-hidden="true"></svg>{{ i18n.t('Report') }}</span>
            </ui-list-card>
          </div>
          <ol class="steps">
            <li><span hlmBadge variant="outline">1</span>{{ i18n.t('Snap & describe') }}</li>
            <li><span hlmBadge variant="outline">2</span>{{ i18n.t('Neighbours verify') }}</li>
            <li><span hlmBadge variant="outline">3</span>{{ i18n.t('Department acts, you track') }}</li>
          </ol>
        </section>
      }

      <!-- No saved area yet — invite the citizen to set one so the rest localises. -->
      @if (!place() && placeCtx.loaded()) {
        <ui-notice tone="brand" [icon]="icons.mapPin" [title]="i18n.t('Set your area to personalise this page')">
          {{ i18n.t('See the issues, representatives and hospitals near you.') }}
          <a actions hlmBtn variant="outline" size="sm" routerLink="/profile">{{ i18n.t('Set area') }} <svg lucideArrowRight aria-hidden="true"></svg></a>
        </ui-notice>
      }

      <!-- Needs you today — a to-do built from the status of your reports. -->
      @if (attentionItems().length > 0) {
        <section class="attention" aria-labelledby="home-attn">
          <h2 class="section-title" id="home-attn">{{ i18n.t('Needs you today') }} <span hlmBadge variant="brand">{{ attentionItems().length }}</span></h2>
          <div class="att-list">
            @for (a of attentionItems(); track a.id) {
              <ui-list-card dense [title]="a.title" [description]="a.reason" [link]="['/issues', a.id]">
                <span badges hlmBadge [variant]="toneBadge[a.tone]">
                  @switch (a.tone) {
                    @case ('danger') { <svg lucideAlertTriangle aria-hidden="true"></svg> }
                    @case ('warning') { <svg lucideCheckCheck aria-hidden="true"></svg> }
                    @case ('info') { <svg lucideClock aria-hidden="true"></svg> }
                  }
                  {{ a.action }}
                </span>
              </ui-list-card>
            }
          </div>
        </section>
      }

      <!-- ── BENTO — your activity (wide, left) beside your area (rail, right).
           On mobile the two columns flatten so cards interleave by priority. ── -->
      <div class="bento">

        <!-- LEFT — your civic activity -->
        <div class="col col--main">

          @if (!isNew()) {
            <section hlmCard class="panel m-myreports" aria-labelledby="home-mine">
              <div class="panel-hd">
                <h2 id="home-mine">{{ i18n.t('My reports') }}</h2>
                <a hlmBtn variant="link" size="sm" class="panel-link" routerLink="/issues" [queryParams]="{ mine: true }">
                  {{ i18n.t('View all') }} <svg lucideChevronRight aria-hidden="true"></svg>
                </a>
              </div>

              @if (!myIssuesLoading() && myTotal() > 0) {
                <div class="impact-strip">
                  <span hlmBadge variant="secondary">{{ myTotal() }} {{ i18n.t('reported') }}</span>
                  @if (myVerified() > 0) { <span hlmBadge variant="verified">{{ myVerified() }} {{ i18n.t('verified') }}</span> }
                  @if (myResolved() > 0) { <span hlmBadge variant="resolved">{{ myResolved() }} {{ i18n.t('resolved') }}</span> }
                </div>
              }

              <ui-async [state]="myState()" [skeletonRows]="3" [emptyText]="i18n.t('No issues reported yet.')">
                <ul class="issue-list">
                  @for (issue of myIssues().slice(0, 5); track issue.id) {
                    <li>
                      <a [routerLink]="['/issues', issue.id]" class="issue-row">
                        <span class="issue-body">
                          <span class="issue-title">{{ issue.title }}</span>
                          <span class="issue-meta">
                            @if (issue.districtName) {
                              <svg lucideMapPin aria-hidden="true"></svg>{{ issue.districtName }} ·&nbsp;
                            }{{ issue.createdAt | timeAgo }}
                          </span>
                        </span>
                        <app-issue-status-badge [status]="issue.displayStatus" />
                      </a>
                    </li>
                  }
                </ul>
              </ui-async>
            </section>
          }

          <!-- Local issue feed — the citizen's AC when set, else state-wide recent. -->
          <section hlmCard class="panel m-near" aria-labelledby="home-near">
            <div class="panel-hd">
              <h2 id="home-near">{{ place() ? i18n.t('Near you') : i18n.t('Recent in Tamil Nadu') }}</h2>
              <a hlmBtn variant="link" size="sm" class="panel-link" routerLink="/issues" [queryParams]="place() ? { districtId: place()!.districtId } : {}">
                {{ i18n.t('View all') }} <svg lucideChevronRight aria-hidden="true"></svg>
              </a>
            </div>
            <ui-async [state]="feedState()" [skeletonRows]="3"
                      [emptyText]="place() ? i18n.t('No recent issues in your area.') : i18n.t('No issues reported yet.')">
              <a emptyActions hlmBtn variant="outline" size="sm" routerLink="/report">{{ i18n.t('Report one') }} <svg lucideArrowRight aria-hidden="true"></svg></a>
              <ul class="issue-list">
                @for (issue of feedIssues(); track issue.id) {
                  <li>
                    <a [routerLink]="['/issues', issue.id]" class="issue-row">
                      <span class="issue-body">
                        <span class="issue-title">{{ issue.title }}</span>
                        <span class="issue-meta">
                          @if (feedPlaceLabel(issue); as label) {
                            <svg lucideMapPin aria-hidden="true"></svg>{{ label }} ·&nbsp;
                          }{{ issue.createdAt | timeAgo }}
                        </span>
                      </span>
                      <app-issue-status-badge [status]="issue.displayStatus" />
                    </a>
                  </li>
                }
              </ul>
            </ui-async>
          </section>
        </div>

        <!-- RIGHT — your area -->
        <div class="col col--rail">

          @if (mla() || mp()) {
            <section hlmCard class="panel m-reps" aria-labelledby="home-reps">
              <h3 class="rail-title" id="home-reps">{{ i18n.t('Your representatives') }}</h3>
              @if (mla(); as m) {
                <a class="rep" [routerLink]="place()?.districtSlug ? ['/districts', place()!.districtSlug] : ['/issues']">
                  <hlm-avatar class="rep-av">
                    @if (m.photoUrl) { <img hlmAvatarImage [src]="m.photoUrl" [alt]="m.name" loading="lazy" /> }
                    <span hlmAvatarFallback>{{ repInitials(m.name) }}</span>
                  </hlm-avatar>
                  <span class="rep-meta">
                    <span class="rep-role">{{ i18n.t('Your MLA') }}</span>
                    <span class="rep-nm">{{ m.name | displayCase }}</span>
                    <span class="rep-sub">@if (m.party) { {{ m.party }} · }{{ m.constituency }}</span>
                  </span>
                  @if (acRate() !== null) {
                    <span class="rep-rate">{{ acRate() }}%<small>{{ i18n.t('resolved') }}</small></span>
                  }
                </a>
              }
              @if (mp(); as p) {
                <a class="rep" [routerLink]="place()?.districtSlug ? ['/districts', place()!.districtSlug] : ['/government']">
                  <hlm-avatar class="rep-av"><span hlmAvatarFallback>{{ repInitials(p.name) }}</span></hlm-avatar>
                  <span class="rep-meta">
                    <span class="rep-role">{{ i18n.t('Your MP') }}</span>
                    <span class="rep-nm">{{ p.name | displayCase }}</span>
                    <span class="rep-sub">@if (p.party) { {{ p.party }} · }{{ p.constituency }}</span>
                  </span>
                </a>
              }
            </section>
          }

          @if (place() && verifyCount() > 0) {
            <ui-list-card dense class="m-verify"
              [title]="verifyCount() + ' ' + (verifyCount() === 1 ? i18n.t('report near you needs verification') : i18n.t('reports near you need verification'))"
              [description]="verifyThreshold + ' ' + i18n.t('confirms marks an issue verified')"
              [link]="['/issues']" [queryParams]="{ districtId: place()!.districtId, status: 'unverified' }">
              <span badges hlmBadge variant="verified"><svg lucideShieldCheck aria-hidden="true"></svg>{{ i18n.t('Verify') }}</span>
            </ui-list-card>
          }

          @if (place(); as p) {
            <div class="services m-services">
              @if (hospital(); as h) {
                <ui-list-card dense [title]="h.name" [description]="h.hospitalType + (h.bedsTotal ? ' · ' + h.bedsTotal + ' ' + i18n.t('beds') : '')" [link]="['/hospitals', h.id]">
                  <span badges hlmBadge variant="secondary"><svg lucideHeartPulse aria-hidden="true"></svg>{{ i18n.t('Top hospital') }}</span>
                </ui-list-card>
              }
              <ui-list-card dense [title]="i18n.t('Police stations')" [description]="i18n.t('Find the station for your area')"
                            [link]="'/police/stations'" [queryParams]="{ districtId: p.districtId }">
                <span badges hlmBadge variant="secondary"><svg lucideShield aria-hidden="true"></svg>{{ i18n.t('Safety') }}</span>
              </ui-list-card>
            </div>
          }

          @if (place() && districtSummary(); as s) {
            <section hlmCard class="panel m-dist" aria-labelledby="home-dist">
              <div class="panel-hd">
                <h3 class="rail-title" id="home-dist">{{ i18n.t('Issues in') }} {{ place()!.districtName }}</h3>
                <a hlmBtn variant="link" size="sm" class="panel-link" routerLink="/issues" [queryParams]="{ districtId: place()!.districtId }">{{ i18n.t('View') }} <svg lucideChevronRight aria-hidden="true"></svg></a>
              </div>
              <p class="dc-line"><b>{{ districtOpen(s) }} {{ i18n.t('open') }}</b> {{ i18n.t('of') }} {{ s.total }} · {{ s.resolved }} {{ i18n.t('resolved') }}</p>
              @if (districtCatView().length > 0) {
                <div class="pulse-bar" aria-hidden="true">
                  @for (c of districtCatView(); track c.name) {
                    <span class="pulse-seg" [style.width.%]="c.pct" [style.background]="c.color"></span>
                  }
                </div>
                <ul class="pulse-legend">
                  @for (c of districtCatView(); track c.name) {
                    <li><span class="pl-dot" [style.background]="c.color"></span>{{ c.name }} {{ c.pct }}%</li>
                  }
                </ul>
              }
            </section>
          }

          @if (impactView(); as m) {
            <section hlmCard class="panel m-impact" [attr.aria-label]="i18n.t('Your standing')">
              <div class="im-top">
                <span class="im-level"><svg lucideShieldCheck aria-hidden="true"></svg>
                  <span><span class="im-lvl">{{ m.level }}</span><span class="im-pts">{{ m.points }} {{ i18n.t('points') }}</span></span>
                </span>
                @if (m.streak > 0) {
                  <span hlmBadge variant="civic"><svg lucideFlame aria-hidden="true"></svg>{{ m.streak }}-{{ i18n.t('day streak') }}</span>
                }
              </div>
              @if (m.nextLevel && m.toNext > 0) {
                <hlm-progress [value]="m.pct" [attr.aria-label]="m.toNext + ' ' + i18n.t('points to') + ' ' + m.nextLevel"><hlm-progress-indicator /></hlm-progress>
                <p class="im-next">{{ m.toNext }} {{ i18n.t('points to') }} {{ m.nextLevel }}</p>
              }
              @if (m.badges.length > 0) {
                <div class="im-badges">
                  @for (b of m.badges; track b.slug) {
                    <span hlmBadge variant="civic"><svg lucideAward aria-hidden="true"></svg>{{ b.label }}</span>
                  }
                </div>
              }
            </section>
          }

          <!-- Cross-surface: mines & minerals accountability snapshot -> the map. -->
          <app-mining-watch-card />
        </div>
      </div>

      <!-- ── ACROSS TAMIL NADU — state-wide totals, top types and corruption,
           demoted to one compact band that feeds the "Explore" pillar. ── -->
      <section class="tn" aria-labelledby="home-tn">
        <div class="panel-hd">
          <h2 class="section-title" id="home-tn">{{ i18n.t('Across Tamil Nadu') }}</h2>
          <a hlmBtn variant="link" size="sm" class="panel-link" routerLink="/explore">{{ i18n.t('Open Explore') }} <svg lucideChevronRight aria-hidden="true"></svg></a>
        </div>

        <div class="tn-grid">
          @if (summary(); as s) {
            <ui-stat-tile [value]="s.total" [label]="i18n.t('Reported')" [link]="['/issues']" />
            <ui-stat-tile [value]="s.verified" [label]="i18n.t('Verified')" tone="verified" [link]="['/issues']" [queryParams]="{ status: 'verified' }" />
            <ui-stat-tile [value]="s.resolved" [label]="i18n.t('Resolved')" tone="resolved" [link]="['/issues']" [queryParams]="{ status: 'resolved' }" />
            <ui-stat-tile [value]="s.fixPending" [label]="i18n.t('Fix pending')" tone="pending" [link]="['/issues']" [queryParams]="{ status: 'fix_pending' }" />
            <ui-list-card dense class="explore-door" [title]="i18n.t('Explore Tamil Nadu')" [description]="i18n.t('Government · hospitals · budget · districts')" [link]="'/explore'" />
          } @else {
            @for (i of [1, 2, 3, 4]; track i) { <ui-stat-tile loading /> }
          }
        </div>

        @if (stateCatView().length > 0) {
          <div class="tn-cats">
            <p class="tn-cats-k">{{ i18n.t('Most reported') }}</p>
            <div class="pulse-bar" aria-hidden="true">
              @for (c of stateCatView(); track c.name) {
                <span class="pulse-seg" [style.width.%]="c.pct" [style.background]="c.color"></span>
              }
            </div>
            <ul class="pulse-legend">
              @for (c of stateCatView(); track c.name) {
                <li><span class="pl-dot" [style.background]="c.color"></span>{{ c.name }} {{ c.pct }}%</li>
              }
            </ul>
          </div>
        }

        @if (summary()?.corruption?.total) {
          <ui-list-card dense
            [title]="summary()!.corruption.total + ' ' + i18n.t('reported') + (summary()!.corruption.totalDemanded > 0 ? ' · ₹' + formatMoney(summary()!.corruption.totalDemanded) + ' ' + i18n.t('demanded') : '')"
            [description]="summary()!.corruption.topDistrict ? i18n.t('Most reports') + ': ' + summary()!.corruption.topDistrict : ''"
            [link]="['/issues']" [queryParams]="{ category: 'corruption-bribery' }">
            <span badges hlmBadge variant="critical"><svg lucideShieldAlert aria-hidden="true"></svg>{{ i18n.t('Corruption reports') }}</span>
          </ui-list-card>
        }
      </section>

    </ui-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    /* Composed from ui-page / ui-page-header / ui-stat-tile / ui-list-card /
       ui-notice / ui-async + helm card · badge · button · avatar · progress.
       This block only lays them out on the ds scale (step 3b). */
    :host { display: block; }
    svg { width: 1rem; height: 1rem; flex-shrink: 0; }
    [hlmBadge] svg { width: 0.75rem; height: 0.75rem; }
    ul, ol { list-style: none; margin: 0; padding: 0; }
    p { margin: 0; }

    .section-title {
      display: flex; align-items: center; gap: var(--ds-space-xs); margin: 0;
      font-size: var(--ds-text-section-title); font-weight: var(--ds-text-section-title-weight);
      line-height: var(--ds-text-section-title-leading); color: var(--text-primary);
    }
    .section-title > svg { color: var(--text-secondary); }

    /* ── Header card ─────────────────────────────────────────────────────── */
    .hero {
      border: 1px solid var(--border-default); border-radius: var(--ds-radius-lg);
      background: var(--surface-card); box-shadow: var(--ds-shadow-xs); overflow: hidden;
    }
    .hero ui-page-header { font-family: var(--font-sans), var(--font-tamil); }
    .place-chip { max-width: 16rem; }
    .place-chip span { overflow: hidden; text-overflow: ellipsis; }
    .snapshot { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)) minmax(0, 1.5fr); gap: var(--ds-space-xs); padding: var(--ds-space-md) var(--ds-space-lg); }


    .recap, .onboard, .attention { display: flex; flex-direction: column; gap: var(--ds-space-sm); }
    .tiles { display: flex; gap: var(--ds-space-xs); flex-wrap: wrap; }
    .card-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(16rem, 1fr)); gap: var(--ds-space-xs); }
    .steps { display: grid; grid-template-columns: repeat(auto-fit, minmax(11rem, 1fr)); gap: var(--ds-space-xs); }
    .steps li { display: flex; align-items: center; gap: var(--ds-space-xs); font-size: var(--ds-text-label); font-weight: 500; color: var(--text-secondary); }
    .att-list { display: flex; flex-direction: column; gap: var(--ds-space-xs); }

    /* ── BENTO — masonry columns ──────────────────────────────────────────────
       Cards pack by height and auto-balance across two equal columns, so the
       page never leaves a dead vertical gap under the shorter side however many
       reports the viewer has. \`.col\` collapses to \`display:contents\` so its
       cards join the parent's column flow directly. ─────────────────────────── */
    .bento { columns: 2; column-gap: var(--ds-space-md); }
    .col { display: contents; }
    .bento > .col > * { display: block; break-inside: avoid; margin-bottom: var(--ds-space-md); }
    .bento > .col > .panel { display: flex; }

    /* helm card: tighter than its default --card-spacing. */
    .panel { gap: var(--ds-space-sm); padding: var(--ds-space-md) var(--ds-space-lg); min-width: 0; font-size: var(--ds-text-body); }
    .panel-hd { display: flex; align-items: center; justify-content: space-between; gap: var(--ds-space-xs); }
    .panel-hd h2 { margin: 0; font-size: var(--ds-text-section-title); font-weight: var(--ds-text-section-title-weight); color: var(--text-primary); }
    .panel-link { padding-inline: 0; gap: 0.1rem; }
    .rail-title { display: flex; align-items: center; gap: var(--ds-space-2xs); margin: 0; font-size: var(--ds-text-label); font-weight: 700; color: var(--text-primary); }
    .rail-title > svg { color: var(--text-brand); }

    .impact-strip { display: flex; flex-wrap: wrap; gap: var(--ds-space-2xs); }

    .issue-list { display: flex; flex-direction: column; }
    .issue-row {
      display: flex; align-items: center; justify-content: space-between; gap: var(--ds-space-sm);
      padding: var(--ds-space-xs) var(--ds-space-2xs); border-radius: var(--ds-radius-sm); text-decoration: none;
      transition: background 0.1s;
    }
    .issue-row:hover { background: var(--surface-hover); }
    .issue-row:focus-visible { outline: none; box-shadow: var(--focus-ring); }
    .issue-body { display: flex; flex-direction: column; gap: 0.15rem; flex: 1; min-width: 0; }
    .issue-title { font-size: var(--ds-text-body); font-weight: 600; color: var(--text-primary); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
    .issue-meta { font-size: var(--ds-text-meta); color: var(--text-muted); display: inline-flex; align-items: center; gap: 0.25rem; }
    .issue-meta svg { width: 0.75rem; height: 0.75rem; }

    /* Representatives */
    .rep {
      display: flex; align-items: center; gap: var(--ds-space-xs); padding: var(--ds-space-xs);
      border: 1px solid var(--border-default); border-radius: var(--ds-radius-md); text-decoration: none;
      transition: border-color 0.12s, background 0.12s;
    }
    .rep:hover { border-color: var(--border-strong); background: var(--surface-hover); }
    .rep:focus-visible { outline: none; border-color: var(--brand); box-shadow: var(--focus-ring); }
    .rep-av { width: 2.25rem; height: 2.25rem; font-size: var(--ds-text-micro); font-weight: 700; }
    .rep-av img { object-position: top center; }
    .rep-meta { display: flex; flex-direction: column; min-width: 0; flex: 1; }
    .rep-role { font-size: var(--ds-text-label); font-weight: 700; color: var(--text-muted); }
    .rep-nm { font-size: var(--ds-text-label); font-weight: 700; color: var(--text-primary); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
    .rep-sub { font-size: var(--ds-text-meta); color: var(--text-secondary); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
    .rep-rate { flex-shrink: 0; display: flex; flex-direction: column; align-items: flex-end; font-size: var(--ds-text-stat); font-weight: 700; color: var(--status-resolved-fg); line-height: 1; }
    .rep-rate small { font-size: var(--ds-text-micro); font-weight: 600; color: var(--text-muted); }

    .services { display: grid; gap: var(--ds-space-xs); }

    .dc-line { font-size: var(--ds-text-meta); color: var(--text-secondary); font-variant-numeric: tabular-nums; }
    .dc-line b { color: var(--text-primary); font-size: var(--ds-text-body); font-weight: 700; }
    .pulse-bar { display: flex; height: 8px; border-radius: var(--ds-radius-pill); overflow: hidden; background: var(--surface-muted); }
    .pulse-seg { display: block; height: 100%; }
    .pulse-legend { display: flex; flex-wrap: wrap; gap: var(--ds-space-2xs) var(--ds-space-sm); }
    .pulse-legend li { display: inline-flex; align-items: center; gap: 0.3rem; font-size: var(--ds-text-micro); font-weight: 500; color: var(--text-secondary); }
    .pl-dot { width: 9px; height: 9px; border-radius: 2px; display: inline-block; }

    /* Impact & standing */
    .im-top { display: flex; align-items: center; justify-content: space-between; gap: var(--ds-space-xs); flex-wrap: wrap; }
    .im-level { display: inline-flex; align-items: center; gap: var(--ds-space-xs); }
    .im-level > svg { width: 1.25rem; height: 1.25rem; color: var(--text-civic); }
    .im-level > span { display: flex; flex-direction: column; }
    .im-lvl { font-size: var(--ds-text-card-title); font-weight: 700; color: var(--text-primary); line-height: 1.2; }
    .im-pts, .im-next { font-size: var(--ds-text-meta); color: var(--text-secondary); font-variant-numeric: tabular-nums; }
    .im-badges { display: flex; flex-wrap: wrap; gap: var(--ds-space-2xs); }

    /* ── ACROSS TAMIL NADU (demoted band) ─────────────────────────────────── */
    .tn {
      display: flex; flex-direction: column; gap: var(--ds-space-sm); padding: var(--ds-space-md) var(--ds-space-lg);
      border: 1px solid var(--border-default); border-radius: var(--ds-radius-lg); background: var(--surface-muted);
    }
    .tn-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)) minmax(0, 1.4fr); gap: var(--ds-space-xs); }
    .tn-cats { display: flex; flex-direction: column; gap: var(--ds-space-2xs); }
    .tn-cats-k { font-size: var(--ds-text-label); font-weight: 700; color: var(--text-muted); }

    /* ── Responsive ───────────────────────────────────────────────────────── */
    @media (max-width: 900px) {
      .bento { display: flex; flex-direction: column; }
      /* Interleave by priority: reps + your to-do rise above the report list. */
      .m-reps { order: 1; } .m-myreports { order: 2; } .m-verify { order: 3; }
      .m-near { order: 4; } .m-services { order: 5; } .m-dist { order: 6; } .m-impact { order: 7; }
      app-mining-watch-card { order: 8; }
    }
    @media (max-width: 640px) {
      /* 2 × 2: long (Tamil) labels need the width. */
      .snapshot { grid-template-columns: repeat(2, minmax(0, 1fr)); padding: var(--ds-space-sm) var(--ds-space-md); }
      .panel, .tn { padding: var(--ds-space-md); }
      .tn-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
      .tn-grid .explore-door { grid-column: 1 / -1; }
    }
  `]
})
export class HomeComponent implements OnInit {
  private readonly auth = inject(AuthService);
  private readonly issueService = inject(IssueService);
  private readonly districts = inject(DistrictsService);
  private readonly hospitalService = inject(HospitalService);
  private readonly reputationService = inject(ReputationService);
  readonly i18n = injectStaffI18n();
  readonly placeCtx = inject(PlaceContextService);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));

  readonly place = this.placeCtx.place;

  readonly summary = signal<IssueSummary | null>(null);
  readonly reputation = signal<Reputation | null>(null);
  private readonly lastVisit = signal<number | null>(null);
  private readonly LAST_SEEN_KEY = 'tn_home_last_seen';
  readonly myIssues = signal<Issue[]>([]);
  readonly recentIssues = signal<Issue[]>([]);
  readonly myIssuesLoading = signal(true);
  readonly recentLoading = signal(true);

  // Location-aware blend state.
  readonly nearIssues = signal<Issue[]>([]);
  readonly nearLoading = signal(true);
  readonly mla = signal<RepCard | null>(null);
  readonly mp = signal<RepCard | null>(null);
  readonly acRate = signal<number | null>(null);
  readonly hospital = signal<Hospital | null>(null);
  readonly districtSummary = signal<IssueSummary | null>(null);

  /** Guard so the place-scoped fetch runs once per area — keyed on district AND
   *  AC, so changing only the constituency still refreshes the AC-scoped data. */
  private placeLoadedFor: string | null = null;

  readonly catColors = CAT_COLORS;

  readonly icons = { alert: LucideAlertTriangle, checkCheck: LucideCheckCheck, mapPin: LucideMapPin };

  /** i18n key with an apostrophe — kept out of the inline template. */
  readonly viewingKey = "You're viewing as a citizen";

  /** Attention tone → helm badge variant. */
  readonly toneBadge = { danger: 'critical', warning: 'pending', info: 'verified' } as const;

  /** Icon for the "back to your portal" notice. */
  readonly workspaceIcon = computed(() => {
    switch (this.workspaceRole()) {
      case 'official': return LucideInbox;
      case 'representative': return LucideGauge;
      case 'health': return LucideHeartPulse;
      case 'police': return LucideShield;
      case 'finance': return LucideChartArea;
      default: return null;
    }
  });

  /** ui-async state of "My reports". */
  readonly myState = computed<AsyncState>(() =>
    this.myIssuesLoading() ? 'loading' : this.myIssues().length ? 'ready' : 'empty');
  /** ui-async state of the local / state-wide feed. */
  readonly feedState = computed<AsyncState>(() =>
    this.feedLoading() ? 'loading' : this.feedIssues().length ? 'ready' : 'empty');

  readonly firstName = computed(() => {
    const name = this.auth.user()?.displayName ?? '';
    return name.split(' ')[0] || name;
  });

  readonly headSub = computed(() => {
    const t = (s: string) => this.i18n.t(s);
    if (this.isNew()) {
      return this.place()
        ? t(`You're all set — report your first issue to start tracking it.`)
        : t(`Welcome to NammaTN — let's get you set up.`);
    }
    const p = this.place();
    if (this.isReturning()) {
      return p ? `${t(`Welcome back — here's what changed in`)} ${p.districtName}.` : t(`Welcome back to NammaTN.`);
    }
    return p ? `${t(`Here's what's happening in`)} ${p.districtName}.` : t(`Here's what's happening across Tamil Nadu.`);
  });

  // ── Persona layer ──────────────────────────────────────────────────────────
  readonly workspaceRole = computed<WorkspaceRole>(() => {
    this.auth.user();
    if (this.auth.hasAnyRole(['health_dept', 'health_district', 'hospital_manager'])) return 'health';
    if (this.auth.hasRole('official')) return 'official';
    if (this.auth.hasRole('representative')) return 'representative';
    if (this.auth.hasRole('finance')) return 'finance';
    if (this.auth.hasRole('police')) return 'police';
    return null;
  });

  readonly workspaceMeta = computed<WorkspaceMeta | null>(() => {
    switch (this.workspaceRole()) {
      case 'health': return { label: 'Health Portal', desc: 'Hospital operations workspace', route: '/health-portal' };
      case 'official': return { label: 'Department Portal', desc: 'Issues routed to your department', route: '/department-portal' };
      case 'representative': return { label: 'Constituency workspace', desc: 'What your constituents report', route: '/rep' };
      case 'finance': return { label: 'Finance Portal', desc: 'State budget & fiscal oversight', route: '/finance-portal' };
      case 'police': return { label: 'Police Portal', desc: 'Issues routed to your unit', route: '/police-portal/home' };
      default: return null;
    }
  });

  // Citizen lifecycle. New = no reports yet. Returning = has reports but away a while.
  readonly isNew = computed(() =>
    this.placeCtx.loaded() && !this.myIssuesLoading() && this.myIssues().length === 0
  );

  readonly isReturning = computed(() => {
    const lv = this.lastVisit();
    if (lv === null || this.myIssues().length === 0) return false;
    return (Date.now() - lv) / 86_400_000 >= 21;
  });

  readonly recap = computed(() => {
    const lv = this.lastVisit();
    if (lv === null) return null;
    const since = (iso: string) => new Date(iso).getTime() > lv;
    const mine = this.myIssues();
    return {
      days: Math.round((Date.now() - lv) / 86_400_000),
      updated: mine.filter(i => since(i.updatedAt)).length,
      resolved: mine.filter(i => i.displayStatus === 'resolved' && since(i.updatedAt)).length
    };
  });

  /** A to-do built from the status of the viewer's own reports. */
  readonly attentionItems = computed<AttentionItem[]>(() => {
    const items: AttentionItem[] = [];
    const mine = this.myIssues();
    for (const i of mine) {
      if (i.displayStatus === 'disputed') items.push({ id: i.id, title: i.title, tone: 'danger', reason: this.i18n.t('Your report was disputed — add evidence'), action: this.i18n.t('Review') });
      else if (i.displayStatus === 'fix_disputed') items.push({ id: i.id, title: i.title, tone: 'danger', reason: this.i18n.t('The reported fix is disputed'), action: this.i18n.t('Review') });
      else if (i.displayStatus === 'fix_pending') items.push({ id: i.id, title: i.title, tone: 'warning', reason: this.i18n.t('A fix was reported — check it'), action: this.i18n.t('View') });
    }
    if (items.length < 3) {
      const now = Date.now();
      for (const i of mine) {
        if (items.length >= 3) break;
        if (i.displayStatus === 'unverified' && (now - new Date(i.updatedAt).getTime()) / 86_400_000 >= 7) {
          const need = Math.max(VERIFY_THRESHOLD - i.reportConfirms, 1);
          const reason = need > 1
            ? `${this.i18n.t('Needs')} ${need} ${this.i18n.t('more confirmations — share it')}`
            : `${this.i18n.t('Needs')} ${need} ${this.i18n.t('more confirmation — share it')}`;
          items.push({ id: i.id, title: i.title, tone: 'info', reason, action: this.i18n.t('Share') });
        }
      }
    }
    return items.slice(0, 3);
  });

  /** Focal snapshot tile — how many of my reports need action, and where to go. */
  readonly attnCount = computed(() => this.attentionItems().length);
  readonly focalLink = computed<(string | number)[]>(() => {
    const a = this.attentionItems();
    return a.length ? ['/issues', a[0].id] : ['/issues'];
  });
  readonly attnPhrase = computed(() => {
    const n = this.attnCount();
    if (n === 0) return '';
    return n === 1 ? this.i18n.t('One report needs your action') : `${n} ${this.i18n.t('reports need your action')}`;
  });

  /** Impact & standing — reshapes the reputation the app already tracks. */
  readonly impactView = computed(() => {
    const r = this.reputation();
    // Guard a reputation payload without points (rendered a bare "points" card).
    if (!r || !(r.points > 0)) return null;
    const next = r.nextLevelPoints ?? 0;
    return {
      level: r.level,
      points: r.points,
      nextLevel: r.nextLevel ?? '',
      toNext: next > 0 ? Math.max(next - r.points, 0) : 0,
      pct: next > 0 ? Math.min(Math.round((r.points / next) * 100), 100) : 100,
      streak: r.stats?.currentStreak ?? 0,
      badges: (r.badges ?? []).slice(0, 4)
    };
  });

  /** Unverified reports in the citizen's district — the community-moderation nudge. */
  readonly verifyCount = computed(() => this.districtSummary()?.unverified ?? 0);
  readonly verifyThreshold = VERIFY_THRESHOLD;

  /** Top categories reported in the citizen's district, as stacked-bar segments. */
  readonly districtCatView = computed(() => this.catSegments(this.districtSummary()));

  /** Top categories reported state-wide — the demoted "Across Tamil Nadu" pulse. */
  readonly stateCatView = computed(() => this.catSegments(this.summary()));

  /** The local issue feed — AC-scoped when a place is set, else state-wide recent. */
  readonly feedIssues = computed(() => this.place() ? this.nearIssues() : this.recentIssues());
  readonly feedLoading = computed(() => this.place() ? this.nearLoading() : this.recentLoading());

  readonly myTotal = computed(() => this.myIssues().length);

  // Exact-bucket count: reports currently at the "verified" badge. Kept exact
  // (not "verified-or-beyond") so the snapshot tile's number equals the list its
  // deep-link opens (/issues?mine&status=verified) and the visible row badges.
  readonly myVerified = computed(() =>
    this.myIssues().filter(i => i.displayStatus === 'verified').length
  );

  readonly myResolved = computed(() =>
    this.myIssues().filter(i => i.displayStatus === 'resolved').length
  );

  constructor() {
    effect(() => {
      const p = this.place();
      if (!p) return;
      const key = `${p.districtId}:${p.acId ?? ''}`;
      if (this.placeLoadedFor !== key) {
        this.placeLoadedFor = key;
        this.loadPlaceData(p);
      }
    });
  }

  ngOnInit(): void {
    this.placeCtx.ensureLoaded();

    this.reputationService.loadMine().subscribe({
      next: r => this.reputation.set(r),
      error: () => {}
    });

    if (this.isBrowser) {
      const prev = Number(localStorage.getItem(this.LAST_SEEN_KEY));
      if (prev > 0) this.lastVisit.set(prev);
      localStorage.setItem(this.LAST_SEEN_KEY, String(Date.now()));
    }

    this.issueService.summary().subscribe({
      next: s => this.summary.set(s),
      error: () => {}
    });

    this.issueService.list({ mine: true }).subscribe({
      next: issues => { this.myIssues.set(issues); this.myIssuesLoading.set(false); },
      error: () => this.myIssuesLoading.set(false)
    });

    this.issueService.list({ limit: 5 }).subscribe({
      next: issues => { this.recentIssues.set(issues); this.recentLoading.set(false); },
      error: () => this.recentLoading.set(false)
    });
  }

  private loadPlaceData(place: CitizenPlace): void {
    this.nearLoading.set(true);
    this.issueService.list({
      acId: place.acId ?? undefined,
      districtId: place.acId ? undefined : place.districtId,
      sort: 'recent',
      limit: 5
    }).subscribe({
      next: issues => { this.nearIssues.set(issues); this.nearLoading.set(false); },
      error: () => this.nearLoading.set(false)
    });

    if (place.districtSlug) {
      this.districts.representatives(place.districtSlug).subscribe({
        next: reps => {
          const ac = reps.assembly.find(a => a.number === place.acNumber);
          if (ac?.mlaName) {
            this.mla.set({ name: ac.mlaName, party: ac.mlaParty, constituency: ac.name, photoUrl: ac.mlaPhotoUrl });
          }
          const pc = reps.parliamentary.find(p => p.mpName) ?? reps.parliamentary[0];
          if (pc?.mpName) {
            this.mp.set({ name: pc.mpName, party: pc.mpParty, constituency: pc.name });
          }
        },
        error: () => {}
      });
    }

    if (place.acNumber) {
      this.issueService.leaderboard('ac', 'total', 1).subscribe({
        next: rows => {
          const row = rows.find(r => r.acNumber === place.acNumber);
          if (row) this.acRate.set(Math.round(row.resolutionRate));
        },
        error: () => {}
      });
    }

    this.hospitalService.list({ districtId: place.districtId }).subscribe({
      next: list => this.hospital.set(this.pickHospital(list)),
      error: () => {}
    });

    this.issueService.summary(place.districtId).subscribe({
      next: s => this.districtSummary.set(s),
      error: () => {}
    });
  }

  /** The most significant facility to surface — biggest tier first. */
  private pickHospital(list: Hospital[]): Hospital | null {
    if (!list.length) return null;
    const order = ['Medical College', 'District', 'ESI', 'CHC', 'Taluk', 'PHC', 'AYUSH'];
    const rank = (t: string) => { const i = order.indexOf(t); return i < 0 ? 99 : i; };
    return [...list].sort((a, b) => rank(a.hospitalType) - rank(b.hospitalType))[0];
  }

  /** Top-4 categories of a summary as stacked-bar segments (shared by district + state). */
  private catSegments(s: IssueSummary | null): { name: string; pct: number; color: string }[] {
    if (!s || s.total <= 0) return [];
    return [...s.byCategory]
      .sort((a, b) => b.count - a.count)
      .slice(0, 4)
      .map((c, i) => ({ name: c.name, pct: Math.max(Math.round((c.count / s.total) * 100), 1), color: CAT_COLORS[i % CAT_COLORS.length] }));
  }

  /** Place label for a feed row — AC in the local feed, district in the state feed. */
  feedPlaceLabel(issue: Issue): string | undefined {
    return this.place() ? issue.acName : issue.districtName;
  }

  repInitials(name: string): string {
    const parts = (name || '?').trim().split(/\s+/).filter(Boolean);
    const letters = parts.length > 1 ? parts[0][0] + parts[1][0] : name.slice(0, 2);
    return letters.toUpperCase();
  }

  districtOpen(s: IssueSummary): number {
    return Math.max(s.total - s.resolved, 0);
  }

  formatMoney(amount: number): string {
    if (amount >= 10000000) return `${(amount / 10000000).toFixed(1)} Cr`;
    if (amount >= 100000) return `${(amount / 100000).toFixed(1)} L`;
    if (amount >= 1000) return `${(amount / 1000).toFixed(1)}K`;
    return amount.toLocaleString('en-IN');
  }

}
