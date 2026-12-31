import { Component, OnInit, computed, inject, signal, viewChild, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { Observable, catchError, forkJoin, of } from 'rxjs';
import { AuthService } from '../../core/auth/auth.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { UploadService } from '../../core/upload/upload.service';
import {
  IssueDetail,
  IssuePoint,
  IssueUpdate,
  VERIFY_THRESHOLD,
  VoteGate,
  VoteValue,
  displayStatusMeta,
  severityMeta
} from '../../core/issues/issue.models';
import { IssueService } from '../../core/issues/issue.service';
import { MetaService } from '../../core/meta/meta.service';
import { issueMetaTitle, maskContactDetails } from '../../core/meta/page-meta';
import { OfficialService } from '../../core/official/official.service';
import { RepresentativeService } from '../../core/representative/representative.service';
import { DepartmentService } from '../../core/departments/department.service';
import { Department } from '../../core/departments/department.models';
import { PoliceService } from '../../core/police/police.service';
import { PoliceOfficer } from '../../core/police/police.models';
import { DirectoryService } from '../../core/directory/directory.service';
import { issueCategoryStyle } from '../../core/issues/issue-category-style';
import { findIssueAssembly, findIssuePortfolioMinisters } from '../../core/issues/issue-accountability';
import { PublicDashboardService } from '../../core/public-dashboards/public-dashboard.service';
import { PublicAssemblyRow, PublicMinisterRow } from '../../core/public-dashboards/public-dashboard.models';
import { FollowButtonComponent } from '../../shared/engagement/follow-button.component';
import { ShareButtonComponent } from '../../shared/engagement/share-button.component';
import { SafetyHelplineBannerComponent } from '../../shared/engagement/safety-helpline-banner.component';
import { DuplicateSuggestionsComponent } from '../../shared/issues/duplicate-suggestions.component';
import { ReportContentButtonComponent } from '../../shared/moderation/report-content-button.component';
import { ShareCardData } from '../../core/share/share-card.service';
import {
  LucideDynamicIcon,
  LucideArrowLeft, LucideUser, LucideBadgeCheck, LucideCheckCircle, LucideCircleX,
  LucideCheck, LucideFlag, LucideMapPin, LucideSend, LucideArrowUpRight, LucidePhone, LucideTag,
  LucideConstruction, LucideLightbulb, LucideDroplets, LucideZap, LucideWaves,
  LucideRoute, LucideTrafficCone, LucideDam, LucideCloudRain, LucideBuilding2, LucideAnchor,
  LucideTrash2, LucideHeartPulse, LucideBus, LucideShoppingCart, LucideBookOpen,
  LucideLandPlot, LucideLeaf, LucideTriangleAlert, LucideCircleEllipsis,
  LucideShieldAlert, LucideLandmark, LucideCamera,
  LucideDog, LucideFence, LucideSiren, LucideWrench,
  provideLucideIcons
} from '@lucide/angular';

import { EscalationInfo, ESCALATION } from '../../core/issues/escalation';

/** "incidentType" → "Incident type" for rendering category-specific attributes. */
function humanizeKey(key: string): string {
  const spaced = key.replace(/([A-Z])/g, ' $1').trim();
  return spaced.charAt(0).toUpperCase() + spaced.slice(1).toLowerCase();
}

/** Render an attribute value: booleans as Yes/No, everything else as text. */
function attrValueString(v: string | number | boolean): string {
  if (typeof v === 'boolean') return v ? 'Yes' : 'No';
  return String(v);
}
import { IssuesMapComponent } from './issues-map.component';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmSpinner } from '@spartan-ng/helm/spinner';
import { HlmTextarea } from '@spartan-ng/helm/textarea';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { BreadcrumbComponent } from '../../ui/detail/breadcrumb.component';
import { ConfirmService } from '../../ui/confirm.service';
import { InputDirective } from '../../ui/input.directive';
import { NoticeComponent } from '../../ui/notice.component';
import { SelectDirective } from '../../ui/select.directive';
import { IssueStatusBadgeComponent } from '../../shared/issues/issue-status-badge.component';

import { IssueXTrackerComponent } from '../../shared/issues/issue-x-tracker.component';
import { XHandleChipsComponent } from '../../shared/issues/x-handle-chips.component';
import { XRecipient } from '../../core/social/social.service';
import { LiveContactSet, LiveContactsService } from '../../core/live-contacts/live-contacts.service';
import { LiveContactComponent, LiveSourceComponent } from '../../shared/live-contacts/live-contacts.component';

@Component({
  selector: 'app-issue-detail',
  imports: [LiveContactComponent, LiveSourceComponent, IssueXTrackerComponent, XHandleChipsComponent, RouterLink, FormsModule, IssuesMapComponent, IssueStatusBadgeComponent, LucideDynamicIcon,
    LucideArrowLeft, LucideUser, LucideBadgeCheck, LucideCheckCircle, LucideCircleX,
    LucideCheck, LucideFlag, LucideMapPin, LucideSend, LucideArrowUpRight, LucidePhone,
    LucideTrash2, LucideShieldAlert, LucideLandmark, LucideCamera,
    LucideSiren, HlmBadge, HlmButton, HlmCard, HlmSpinner, HlmTextarea, AsyncComponent, BreadcrumbComponent, InputDirective, NoticeComponent, SelectDirective,
    FollowButtonComponent, ShareButtonComponent, SafetyHelplineBannerComponent, DuplicateSuggestionsComponent, ReportContentButtonComponent],
  providers: [provideLucideIcons(
    LucideConstruction, LucideLightbulb, LucideDroplets, LucideZap, LucideWaves,
    LucideRoute, LucideTrafficCone, LucideDam, LucideCloudRain, LucideBuilding2, LucideAnchor,
    LucideTrash2, LucideHeartPulse, LucideBus, LucideShoppingCart, LucideBookOpen,
    LucideLandPlot, LucideLeaf, LucideTriangleAlert, LucideCircleEllipsis, LucideTag,
    LucideShieldAlert, LucideDog, LucideFence, LucideSiren, LucideLandmark, LucideWrench
  )],
  template: `
    <div class="detail-page">
      @if (portalBase) {
        <a [routerLink]="backLink()" class="back"><svg lucideArrowLeft class="h-4 w-4"></svg> {{ backLabel() }}</a>
      } @else {
        <!-- Public record: the detail-page breadcrumb (ui-detail-page rules). -->
        <ui-breadcrumb [items]="[{ label: i18n.t('Citizen issues'), link: '/issues' }, { label: issue()?.title ?? '' }]" />
      }

      <!-- Loading / not-found go through ui-async; the report renders outside it so
           the embedded Leaflet map is created on an attached, sized element. -->
      @if (pageState() !== 'ready') {
        <!-- Loading / not found: the page still has its one h1. -->
        @if (portalBase) { <h2 class="sr-only">{{ i18n.t('Issue') }}</h2> } @else { <h1 class="sr-only">{{ i18n.t('Issue') }}</h1> }
        <ui-async [state]="pageState()" [skeletonRows]="4" [emptyText]="i18n.t('This issue could not be found.')" (retry)="loadIssue(issueId)" />
      } @else if (issue(); as i) {
        <article hlmCard class="detail panel">
          <header class="detail-head">
            <div class="badges">
              <app-issue-status-badge [status]="i.displayStatus" />
              <span hlmBadge variant="outline" class="badge sev" [style.--sev]="severityMeta(i.severity).color">{{ i18n.t(severityMeta(i.severity).label) }} {{ i18n.t('severity') }}</span>
              @if (i.isPublic === false) { <span hlmBadge class="badge hidden-badge">{{ i18n.t('Hidden from public') }}</span> }
              <span class="id">#{{ i.id }}</span>
            </div>
            <!-- Inside a staff portal the portal's brand title is the page's one
                 h1, so the record title is an h2 there (same look). -->
            @if (portalBase) { <h2 class="detail-title">{{ i.title }}</h2> } @else { <h1 class="detail-title">{{ i.title }}</h1> }
            <p class="sub">
              @if (i.isReporter) {
                <span hlmBadge variant="brand" class="you-chip"><svg lucideUser class="h-3.5 w-3.5" aria-hidden="true"></svg> {{ i18n.t('Reported by you') }}</span>
              } @else {
                {{ i18n.t('Reported by a citizen') }}
              }
              · {{ formatDate(i.createdAt) }}
            </p>
          </header>

          @if (i.duplicateOfId) {
            <ui-notice tone="muted" boxed>
              {{ i18n.t('This is the same problem as an earlier report.') }}
              <a [routerLink]="(portalBase || '') + '/issues/' + i.duplicateOfId">{{ i18n.t('Open the original report') }} (#{{ i.duplicateOfId }})</a>
            </ui-notice>
          } @else if (i.needsDetails) {
            <ui-notice tone="warn" boxed>
              {{ i.isReporter
                ? i18n.t('This report needs more details. Add the exact place, what is wrong or a photo as an update below.')
                : i18n.t('This report needs more details before anyone can act on it.') }}
            </ui-notice>
          }

          <!-- Possible-duplicates panel — portal-only (never on the public citizen detail). -->
          @if (portalBase) {
            <app-duplicate-suggestions [issueId]="i.id" [portalIssuesBase]="portalBase + '/issues'" />
          }

          <div class="engagement-bar">
            <app-follow-button [issueId]="i.id" [active]="!!i.isFollowing" (changed)="onEngagementChanged($event)" />
            <app-share-button [url]="'/issues/' + i.id" [title]="i.title" [text]="i18n.t('Civic issue on NammaTN:') + ' ' + i.title" [card]="buildShareCard(i)" />
            <!-- Public accountability on X: citizen-posted, official-tagged, escalating thread (opens a dialog). -->
            @if (!portalBase) {
              <app-issue-x-tracker [issueId]="i.id" [card]="buildShareCard(i)" (authorities)="xAuthorities.set($event)" />
            }
            @if (i.isReporter && i.visibilityLocked) {
              <span class="follower-count">{{ i18n.t('Kept private by NammaTN') }}</span>
            } @else if (i.isReporter) {
              <button hlmBtn variant="secondary" size="sm" type="button" class="vis-toggle" (click)="toggleVisibility(i)" [disabled]="busy()">
                {{ i.isPublic === false ? i18n.t('Make public') : i18n.t('Hide from public') }}
              </button>
            }
            <app-report-content-button targetType="issue" [targetId]="i.id" [returnUrl]="'/issues/' + i.id" />
            @if (i.followerCount) { <span class="follower-count"><svg lucideUser class="h-3.5 w-3.5"></svg> {{ i.followerCount }} {{ i18n.t('following') }}</span> }
          </div>

          <!-- Where this report stands in its life — the same citizen-led steps the
               success panel shows at submit time, now permanent. Hidden for
               confidential (women-safety) reports, which skip community voting. -->
          @if (i.categorySlug !== 'women-safety') {
            <ol class="stage-line">
              @for (st of STAGES; track st.n) {
                <li [class.done]="stageState(i, st.n) === 'done'" [class.now]="stageState(i, st.n) === 'now'">{{ i18n.t(st.label) }}</li>
              }
            </ol>
          }

          <div class="grid">
            <div class="main">
              @if (i.description) { <p class="body">{{ i.description }}</p> }
              @if (i.photoUrl) {
                <img class="photo" [src]="i.photoUrl" [alt]="i18n.t('Photo of the reported issue')" referrerpolicy="no-referrer" />
              }

              @if (i.categorySlug === 'women-safety') {
                <app-safety-helpline-banner />
                <section hlmCard class="verify panel">
                  <h2><svg lucideShieldAlert class="h-4 w-4"></svg> {{ i18n.t('Confidential report') }}</h2>
                  <p class="muted">{{ i18n.t('Community verification is disabled for safety reports — they are handled confidentially.') }} {{ i18n.t('In immediate danger, call') }} <a href="tel:112">112</a>.</p>
                </section>
              } @else {
              <section hlmCard class="verify panel">
                <h2><svg lucideBadgeCheck class="h-4 w-4"></svg> {{ i18n.t('Community verification') }}</h2>
                @if (error()) { <p class="err" role="alert">{{ error() }}</p> }

                <!-- Report gate -->
                <div class="gate">
                  <div class="gate-head">
                    <span class="gate-title">{{ i18n.t('Is this issue real?') }}</span>
                    <span class="gate-state" [style.color]="reportColor(i)">{{ i18n.t(reportLabel(i)) }}</span>
                  </div>
                  <div class="tally">
                    <span class="ok"><svg lucideCheckCircle class="h-4 w-4"></svg> {{ i.reportConfirms }} {{ i18n.t('confirmed') }}</span>
                    @if (i.reportDisputes) { <span class="no"><svg lucideCircleX class="h-4 w-4"></svg> {{ i.reportDisputes }} {{ i18n.t('disputed') }}</span> }
                    @if (i.reportStatus === 'verified') {
                      <span class="need done">{{ i18n.t('Verified by') }} {{ i.reportConfirms }} {{ i18n.t('citizens') }}</span>
                    } @else {
                      <span class="need">{{ threshold }} {{ i18n.t('needed') }}</span>
                    }
                  </div>
                  <div class="bar"><div class="fill" [style.width.%]="pct(i.reportConfirms)"></div></div>
                  <p class="gate-help">{{ i18n.t('3 confirmations verify it · 3 disputes contest it · tap your vote again to undo.') }}</p>

                  @if (i.isReporter) {
                    <p class="hint">{{ i18n.t('You reported this — other citizens confirm it.') }}</p>
                  } @else if (auth.isAuthenticated()) {
                    <div class="btns">
                      <button hlmBtn variant="secondary" size="sm" type="button" class="ghost" [class.on]="i.myReportVote === 'confirm'" [attr.aria-pressed]="i.myReportVote === 'confirm'" (click)="toggle('report', 'confirm')" [disabled]="busy()">
                        <svg lucideCheck class="h-4 w-4"></svg> {{ i18n.t('Confirm') }}
                      </button>
                      <button hlmBtn variant="secondary" size="sm" type="button" class="ghost danger" [class.on]="i.myReportVote === 'dispute'" [attr.aria-pressed]="i.myReportVote === 'dispute'" (click)="toggle('report', 'dispute')" [disabled]="busy()">
                        <svg lucideFlag class="h-4 w-4"></svg> {{ i18n.t('Dispute') }}
                      </button>
                    </div>
                    @if (i.myReportVote && i.isFollowing) {
                      <p class="hint" role="status">{{ i18n.t("Thanks — you're now following this issue and will hear when it's verified or fixed.") }}</p>
                    }
                  } @else {
                    <a routerLink="/login" [queryParams]="{ returnUrl: '/issues/' + i.id }" class="signin">{{ i18n.t('Sign in to confirm') }}</a>
                  }
                </div>

                <!-- Fix gate -->
                <div class="gate">
                  @if (i.fixStatus === 'none') {
                    @if (i.isReporter) {
                      <span class="gate-title">{{ i18n.t('Has it been fixed?') }}</span>
                      <p class="hint">{{ i18n.t('Resolved it? Mark it fixed and the community will verify.') }}</p>
                      <textarea hlmTextarea class="fx" [(ngModel)]="fixNote" rows="2" maxlength="2000" [placeholder]="i18n.t('What was done? (optional)')"></textarea>
                      @if (!fixPhoto) {
                        <button hlmBtn variant="secondary" size="sm" type="button" class="ghost photo-btn" (click)="fixPhotoInput.click()" [disabled]="fixUploading()">
                          @if (fixUploading()) { <hlm-spinner class="spin" /> } @else { <svg lucideCamera class="h-4 w-4" aria-hidden="true"></svg> }
                          {{ fixUploading() ? i18n.t('Uploading photo…') : i18n.t('Add a photo of the fix') }}
                        </button>
                      } @else {
                        <div class="photo-attached">
                          <img [src]="fixPhoto" alt="" class="photo-thumb" />
                          <button hlmBtn variant="link" size="xs" type="button" class="btn-link" (click)="fixPhoto = ''">{{ i18n.t('Remove') }}</button>
                        </div>
                      }
                      <input hlmInput #fixPhotoInput type="file" accept="image/jpeg,image/png,image/webp,image/gif" class="upload-hidden" (change)="onPhotoPicked($event, 'fix')" />
                      @if (photoError()) { <p class="err small">{{ photoError() }}</p> }
                      <button hlmBtn size="sm" type="button" class="solid" (click)="markFixed()" [disabled]="busy()">{{ i18n.t('Mark as fixed') }}</button>
                    } @else {
                      <div class="gate-head"><span class="gate-title">{{ i18n.t('Has it been fixed?') }}</span><span class="gate-state muted">{{ i18n.t('Not yet') }}</span></div>
                      <p class="hint">{{ i18n.t("The reporter hasn't marked this fixed yet.") }}</p>
                    }
                  } @else {
                    <div class="gate-head">
                      <span class="gate-title">{{ i18n.t('Has it been fixed?') }}</span>
                      <span class="gate-state" [style.color]="fixColor(i)">{{ i18n.t(fixLabel(i)) }}</span>
                    </div>
                    @if (i.fixedNote) { <p class="fix-note">“{{ i.fixedNote }}”</p> }
                    @if (i.fixedPhotoUrl) {
                      <img class="photo small" [src]="i.fixedPhotoUrl" [alt]="i18n.t('Photo of the reported fix')" referrerpolicy="no-referrer" />
                    }
                    <div class="tally">
                      <span class="ok"><svg lucideCheckCircle class="h-4 w-4"></svg> {{ i.fixConfirms }} {{ i18n.t('confirmed') }}</span>
                      @if (i.fixDisputes) { <span class="no"><svg lucideCircleX class="h-4 w-4"></svg> {{ i.fixDisputes }} {{ i18n.t('disputed') }}</span> }
                      @if (i.fixStatus === 'verified') {
                        <span class="need done">{{ i18n.t('Verified by') }} {{ i.fixConfirms }} {{ i18n.t('citizens') }}</span>
                      } @else {
                        <span class="need">{{ threshold }} {{ i18n.t('needed') }}</span>
                      }
                    </div>
                    <div class="bar"><div class="fill green" [style.width.%]="pct(i.fixConfirms)"></div></div>

                    @if (i.isReporter) {
                      <p class="hint">{{ i18n.t('You marked this fixed — other citizens verify it.') }}</p>
                      @if (i.fixStatus === 'disputed') {
                        <button hlmBtn size="sm" type="button" class="solid" (click)="markFixed()" [disabled]="busy()">{{ i18n.t('Re-mark as fixed') }}</button>
                      }
                    } @else if (auth.isAuthenticated()) {
                      <div class="btns">
                        <button hlmBtn variant="secondary" size="sm" type="button" class="ghost" [class.on]="i.myFixVote === 'confirm'" [attr.aria-pressed]="i.myFixVote === 'confirm'" (click)="toggle('fix', 'confirm')" [disabled]="busy()">
                          <svg lucideCheck class="h-4 w-4"></svg> {{ i18n.t('Confirm fix') }}
                        </button>
                        <button hlmBtn variant="secondary" size="sm" type="button" class="ghost danger" [class.on]="i.myFixVote === 'dispute'" [attr.aria-pressed]="i.myFixVote === 'dispute'" (click)="toggle('fix', 'dispute')" [disabled]="busy()">
                          <svg lucideFlag class="h-4 w-4"></svg> {{ i18n.t('Dispute fix') }}
                        </button>
                      </div>
                    } @else {
                      <a routerLink="/login" [queryParams]="{ returnUrl: '/issues/' + i.id }" class="signin">{{ i18n.t('Sign in to verify') }}</a>
                    }
                  }
                </div>
              </section>
              }

              <div class="block">
                <h2>{{ i18n.t('Location') }}</h2>
                <p class="loc">
                  @if (i.wardName) {
                    <span><svg lucideBuilding2 class="h-3.5 w-3.5"></svg> {{ i18n.pick(i.wardName, i.wardNameLocal) }}@if (i.wardZone) { · {{ i.wardZone }} }@if (i.wardBodyName) { · {{ i18n.pick(i.wardBodyName, i.wardBodyNameLocal) }} }</span>
                  }
                  @if (i.districtName) { <span><svg lucideMapPin class="h-3.5 w-3.5"></svg> @if (i.villageName && !i.wardName) { {{ i.villageName }}, } {{ i.districtName }}@if (i.talukName) { , {{ i.talukName }} }</span> }
                  @if (i.locationText) { <span class="ltext">{{ i.locationText }}</span> }
                  @if (!i.districtName && !i.locationText) { <span class="muted">{{ i18n.t('No location given.') }}</span> }
                </p>
                @if (mapPoints().length) {
                  <app-issues-map [points]="mapPoints()" [compact]="true" [focus]="true" />
                }
              </div>
            </div>

            <aside class="side">
              <div hlmCard class="route-card panel">
                <h2><svg lucideSend class="h-4 w-4"></svg> {{ i18n.t('Relevant public authority') }}</h2>
                <ui-notice class="route-disclosure">{{ i18n.t('This is a NammaTN classification for public reference. This report was not sent to or acknowledged by the department, Minister, MLA or their offices.') }}</ui-notice>
                @if (i.wingName) {
                  <p class="route-wing"><svg lucideShieldAlert class="h-3.5 w-3.5"></svg> {{ i18n.t('Specialised wing') }}: <strong>{{ i.wingName }}</strong>@if (i.wingHelpline) {  · <a [href]="'tel:' + i.wingHelpline">{{ i.wingHelpline }}</a> }</p>
                }
                @if (i.routedTo; as r) {
                  @if (r.departmentSlug) {
                    <a class="dept dept-link" [routerLink]="['/departments', r.departmentSlug]">
                      {{ r.departmentName || i.categoryName || i18n.t('Relevant department') }}
                      <svg lucideArrowUpRight class="h-4 w-4"></svg>
                    </a>
                  } @else {
                    <p class="dept">{{ r.departmentName || i.categoryName || i18n.t('Relevant department') }}</p>
                  }
                  @if (xInstitutions().dept.length) {
                    <p class="x-row"><app-x-handles [items]="xInstitutions().dept" /></p>
                  }
                  @if (r.localBodyName) {
                    <p class="route-body"><svg lucideBuilding2 class="h-3.5 w-3.5"></svg> {{ i18n.t('Local authority') }}: <strong>{{ r.localBodyName }}</strong>@if (i.wardName) { ({{ i18n.pick(i.wardName, i.wardNameLocal) }}) }</p>
                    @if (xInstitutions().local.length) { <p class="x-row"><app-x-handles [items]="xInstitutions().local" /></p> }
                  }
                  @if (r.responsibleName || r.responsibleLabel) {
                    <p class="route-body"><svg lucideUser class="h-3.5 w-3.5"></svg> {{ i18n.t('Responsible official') }}: <strong>{{ r.responsibleName || r.responsibleLabel }}</strong>@if (r.responsibleName && r.responsibleLabel) {  · {{ r.responsibleLabel }} }</p>
                  }
                  @if (r.deliveryAgencyName) {
                    <p class="route-body"><svg lucideWrench class="h-3.5 w-3.5"></svg> {{ i18n.t('Service agency') }}: <strong>{{ r.deliveryAgencyAbbr || r.deliveryAgencyName }}</strong>@if (r.deliveryAgencyHelpline) {  · <a [href]="'tel:' + r.deliveryAgencyHelpline">{{ r.deliveryAgencyHelpline }}</a> }</p>
                  }
                  @if (r.officeName) {
                    <div class="office">
                      <p class="oname">{{ r.officeName }}</p>
                      @if (collectorName()) {
                        <p class="oline collector"><svg lucideUser class="h-3.5 w-3.5"></svg> {{ i18n.t('District Collector') }} — {{ collectorName() }}</p>
                        @if (xRole('district').length) { <p class="x-row"><app-x-handles [items]="xRole('district')" /></p> }
                      }
                      @if (r.officeAddress) { <p class="oline">{{ r.officeAddress }}</p> }
                      @if (r.officeContactUrl) { <app-live-source class="oline" [href]="r.officeContactUrl" /> }
                    </div>
                  } @else {
                    <p class="muted small">{{ i18n.t('Specific office for this district is not yet on record.') }}</p>
                  }
                  @if (!collectorName() && xRole('district').length) {
                    <p class="route-body"><svg lucideLandmark class="h-3.5 w-3.5"></svg> {{ i18n.t('District administration') }}: <strong>{{ xRole('district')[0].label }}</strong></p>
                    <p class="x-row"><app-x-handles [items]="xRole('district')" /></p>
                  }
                } @else {
                  <p class="muted small">{{ i18n.t('Classification pending.') }}</p>
                }
                @if (canReassign(i)) {
                  @if (!reassigning()) {
                    <button hlmBtn variant="link" size="xs" type="button" class="reassign-toggle" (click)="startReassign(i)">{{ i18n.t('Change classification') }}</button>
                  } @else {
                    <div class="reassign-box">
                      <select hlmSelect [(ngModel)]="newDeptSlug" name="reassignDept" class="dept-override" [attr.aria-label]="i18n.t('Change classification')">
                        <option value="">{{ i18n.t('— Select department —') }}</option>
                        @for (d of departments(); track d.id) { <option [value]="d.id">{{ d.name }}</option> }
                      </select>
                      <div class="reassign-actions">
                        <button hlmBtn size="sm" type="button" class="solid" (click)="doReassign(i)" [disabled]="busy() || !newDeptSlug">{{ i18n.t('Save') }}</button>
                        <button hlmBtn variant="link" size="xs" type="button" class="btn-link" (click)="reassigning.set(false)">{{ i18n.t('Cancel') }}</button>
                      </div>
                      @if (reassignError()) { <p class="err small">{{ reassignError() }}</p> }
                    </div>
                  }
                }
                @if (i.categoryName) {
                  <p class="cat" [style.--cc]="catStyle(i.categorySlug).color"><svg [lucideIcon]="catStyle(i.categorySlug).icon" class="h-3.5 w-3.5"></svg> {{ i.categoryName }}</p>
                }
                @if (i.mlaName || i.mpName || xLeaders().length) {
                  <div class="reps-block">
                    <p class="reps-title"><svg lucideLandmark class="h-3.5 w-3.5"></svg> {{ i18n.t('Elected representatives') }}</p>
                    @if (i.mlaName) {
                      <div class="rep-line">
                        <span hlmBadge class="rep-tag mla">MLA</span>
                        @if (i.mlaPhotoUrl) {
                          <img class="rep-inline-photo" [src]="i.mlaPhotoUrl" [alt]="i.mlaName" loading="lazy" decoding="async" width="28" height="28" />
                        }
                        <span>{{ i.mlaName }}@if (i.mlaParty) { · {{ i.mlaParty }} }</span>
                      </div>
                      @if (xRole('mla').length) { <p class="x-row"><app-x-handles [items]="xRole('mla')" /></p> }
                    }
                    @if (i.mpName) { <p class="rep-line"><span hlmBadge class="rep-tag mp">MP</span> {{ i.mpName }}@if (i.mpParty) { · {{ i.mpParty }} }</p> }
                    @for (x of xLeaders(); track x.handle) {
                      <p class="rep-line"><span hlmBadge class="rep-tag" [class.min]="x.role === 'minister'" [class.cmo]="x.role === 'cm_office'">{{ x.role === 'cm_office' ? 'CMO' : i18n.t('Minister') }}</span> <span class="rep-name">{{ x.label }}</span></p>
                      <p class="x-row"><app-x-handles [items]="[x]" /></p>
                    }
                    @if (i.acId) {
                      <div class="rep-links">
                        <a [routerLink]="['/issues']" [queryParams]="{ acId: i.acId, context: i.acName || 'My constituency' }">
                          {{ i18n.t('All issues in') }} {{ i.acName || i18n.t('this constituency') }} <svg lucideArrowUpRight class="h-3 w-3"></svg>
                        </a>
                      </div>
                    }
                  </div>
                }

                @if (xAuthorities().length) {
                  <div class="x-note">
                    <p>{{ i18n.t('X accounts shown are verified from official sources.') }}</p>
                    @if (xTracker()?.state()?.draft) {
                      <button hlmBtn variant="link" size="xs" type="button" class="x-tag-btn" (click)="xTracker()?.openComposer()">{{ i18n.t('Tag them on X') }} <svg lucideArrowUpRight class="h-3.5 w-3.5"></svg></button>
                    }
                  </div>
                }

                @if (!portalBase && (i.acId || accountabilityDepartmentSlug(i))) {
                  <section class="accountability-trail" aria-labelledby="accountability-title">
                    <div class="accountability-head">
                      <p>{{ i18n.t('Public accountability') }}</p>
                      <h3 id="accountability-title">{{ i18n.t('Related public records') }}</h3>
                    </div>

                    <div class="record-links">
                      @if (assemblyRecord(); as assembly) {
                        <a hlmCard class="record-link" [routerLink]="['/assemblies', assembly.slug]">
                          <span class="record-icon" aria-hidden="true"><svg lucideMapPin class="h-4 w-4"></svg></span>
                          <span class="record-copy">
                            <small>{{ i18n.t('Assembly constituency') }}</small>
                            <strong><span class="ac-number">AC {{ assembly.acNumber }}</span> {{ i18n.pick(assembly.name, assembly.nameLocal) }}</strong>
                          </span>
                          <span class="record-open">{{ i18n.t('Open record') }} <svg lucideArrowUpRight class="h-3.5 w-3.5"></svg></span>
                        </a>
                      }

                      @if (accountabilityDepartmentSlug(i); as departmentSlug) {
                        <a hlmCard class="record-link" [routerLink]="['/departments', departmentSlug, 'dashboard']">
                          <span class="record-icon" aria-hidden="true"><svg lucideLandmark class="h-4 w-4"></svg></span>
                          <span class="record-copy">
                            <small>{{ i18n.t('Department public record') }}</small>
                            <strong>{{ accountabilityDepartmentName(i) }}</strong>
                          </span>
                          <span class="record-open">{{ i18n.t('Open record') }} <svg lucideArrowUpRight class="h-3.5 w-3.5"></svg></span>
                        </a>
                      }

                      @for (minister of portfolioMinisters(); track minister.id) {
                        <a hlmCard class="record-link" [routerLink]="['/government/ministers', minister.slug]">
                          <span class="record-icon minister-icon" aria-hidden="true"><svg lucideUser class="h-4 w-4"></svg></span>
                          <span class="record-copy">
                            <small>{{ i18n.t('Minister portfolio') }}</small>
                            <strong>{{ minister.name }}</strong>
                            <span>{{ i18n.t(minister.position) }}</span>
                          </span>
                          <span class="record-open">{{ i18n.t('Open record') }} <svg lucideArrowUpRight class="h-3.5 w-3.5"></svg></span>
                        </a>
                      }

                      @if (publicRecordsLoading()) {
                        <div class="record-loading" role="status">
                          <span class="record-icon" aria-hidden="true"></span>
                          <span>{{ i18n.t('Finding related public records…') }}</span>
                        </div>
                      }
                    </div>

                    <p class="accountability-note">
                      <strong>{{ i18n.t('Classification only') }}.</strong>
                      {{ i18n.t('These links show public records associated with this report’s location and department. They do not mean an MLA, Minister or department received, acknowledged or acted on the report.') }}
                    </p>
                  </section>
                }
              </div>

              <!-- Renders when the category has a curated helpline OR the district's
                   police leadership applies (safety categories without a helpline,
                   e.g. public-safety-hazards, still get the local contact). -->
              @if (escalation(i.categorySlug) || policeHead()) {
                <div hlmCard class="escalation-card panel" [class.escalation-dvac]="i.categorySlug === 'corruption-bribery'">
                  <h2><svg lucideShieldAlert class="h-4 w-4"></svg> {{ i18n.t('Official contacts') }}</h2>
                  @if (escalation(i.categorySlug); as esc) {
                    <p class="esc-title">{{ esc.title }}</p>
                    @if (esc.phones) {
                      @for (p of esc.phones; track p) {
                        <a [href]="'tel:' + p" class="esc-phone" hlmBadge variant="brand"><svg lucidePhone class="h-3.5 w-3.5"></svg> {{ p }}</a>
                      }
                    } @else if (esc.phone) {
                      <a [href]="'tel:' + esc.phone" class="esc-phone" hlmBadge variant="brand"><svg lucidePhone class="h-3.5 w-3.5"></svg> {{ esc.phone }}</a>
                    }
                    @if (esc.note) { <p class="esc-note">{{ esc.note }}</p> }
                  }
                  @if (policeHead(); as head) {
                    <div class="esc-local" [class.no-divider]="!escalation(i.categorySlug)">
                      <p class="esc-local-title">{{ i18n.t('District police leadership') }}@if (i.districtName) { — {{ i.districtName }} }</p>
                      <p class="esc-local-name">{{ head.designation }} · {{ head.name }}</p>
                      <app-live-contact [set]="policeContacts()" [name]="head.name" [designation]="head.designation" />
                      <app-live-source [set]="policeContacts()" />
                    </div>
                  }
                </div>
              }

              @if (i.policeStatus) {
                <div hlmCard class="action-track-card panel">
                  <h2><svg lucideSiren class="h-4 w-4"></svg> {{ i18n.t('Police status') }}</h2>
                  <p class="action-track-status">{{ i18n.t(policeStatusLabel(i.policeStatus)) }}</p>
                  @if (i.policeFirRef) {
                    <p class="action-track-fir">{{ i18n.t('FIR/CSR') }}: <strong>{{ i.policeFirRef }}</strong></p>
                  }
                  @if (i.policeStatusAt) {
                    <p class="action-track-time">{{ formatDate(i.policeStatusAt) }}</p>
                  }
                  <p class="action-track-note muted small">{{ i18n.t('Official track — recorded by TN Police, separate from community verification above.') }}</p>
                </div>
              }

              @if (i.bribeAmountDemanded || i.bribeAmountPaid || i.bribePaymentMethod) {
                <div hlmCard class="bribe-card panel">
                  <h2>{{ i18n.t('Reported bribe details') }}</h2>
                  @if (i.bribeAmountDemanded) {
                    <div class="bribe-row">
                      <span class="bribe-label">{{ i18n.t('Demanded') }}</span>
                      <span class="bribe-val demanded">₹{{ formatMoney(i.bribeAmountDemanded) }}</span>
                    </div>
                  }
                  @if (i.bribeAmountPaid) {
                    <div class="bribe-row">
                      <span class="bribe-label">{{ i18n.t('Paid') }}</span>
                      <span class="bribe-val paid">₹{{ formatMoney(i.bribeAmountPaid) }}</span>
                    </div>
                  }
                  @if (i.bribePaymentMethod) {
                    <div class="bribe-row">
                      <span class="bribe-label">{{ i18n.t('Method') }}</span>
                      <span class="bribe-val method">{{ i.bribePaymentMethod }}</span>
                    </div>
                  }
                </div>
              }

              @if (attributeRows(i).length) {
                <div hlmCard class="details-card panel">
                  <h2>{{ i18n.t('Reported details') }}</h2>
                  @for (row of attributeRows(i); track row.label) {
                    <div class="detail-row">
                      <span class="detail-label">{{ row.label }}</span>
                      <span class="detail-val">{{ row.value }}</span>
                    </div>
                  }
                </div>
              }
            </aside>
          </div>

          <!-- Related Commitments ─────────────────────────────────────── -->
          @if (i.relatedCommitments?.length) {
            <section class="commitments">
              <h2>{{ i18n.t('Government Commitments') }}</h2>
              <ul class="commitment-list">
                @for (c of i.relatedCommitments!; track c.id) {
                  <li hlmCard class="commitment-item panel">
                    <div class="commitment-row">
                      <span class="commitment-title">{{ c.title }}</span>
                      @if (c.status) {
                        <span hlmBadge variant="resolved" class="badge commitment-status">{{ c.status }}</span>
                      }
                    </div>
                    @if (c.departmentSlug) {
                      <a class="commitment-dept" [routerLink]="['/departments', c.departmentSlug]">
                        {{ deptName(c.departmentSlug) }} <svg lucideArrowUpRight class="h-3 w-3"></svg>
                      </a>
                    }
                    <p class="hint">{{ i18n.t('This government commitment addresses issues in this category.') }}</p>
                  </li>
                }
              </ul>
            </section>
          }

          <!-- Issue updates thread ────────────────────────────────────── -->
          <section hlmCard class="updates panel">
            <h2>{{ i18n.t('Updates') }}</h2>
            @if (updatesLoading()) {
              <ui-async state="loading" [skeletonRows]="2" />
            } @else if (updates().length === 0) {
              <p class="muted small">{{ i18n.t('No updates yet.') }}</p>
            } @else {
              <ul class="update-list">
                @for (u of updates(); track u.id) {
                  <li hlmCard class="update-item panel" [class.official]="u.isOfficial" [class.police-official]="u.updateType === 'police_action' || u.officialKind === 'police'">
                    <div class="update-meta">
                      <span class="update-author">{{ u.displayName }}</span>
                      @if (u.isOfficial && u.officialKind === 'platform') {
                        <span hlmBadge class="badge gov-badge">{{ i18n.t('NammaTN team') }}</span>
                      } @else if (u.isOfficial && u.officialKind === 'mla') {
                        <span hlmBadge class="badge mla-badge"><svg lucideLandmark class="h-3.5 w-3.5"></svg> MLA@if (u.officialLabel) { · {{ u.officialLabel }} }</span>
                      } @else if (u.isOfficial && u.officialKind === 'mp') {
                        <span hlmBadge class="badge mp-badge"><svg lucideLandmark class="h-3.5 w-3.5"></svg> MP@if (u.officialLabel) { · {{ u.officialLabel }} }</span>
                      } @else if (u.isOfficial && u.officialKind === 'police' || u.updateType === 'police_action') {
                        <span hlmBadge class="badge police-badge"><svg lucideSiren class="h-3.5 w-3.5"></svg> {{ i18n.t('TN Police') }}@if (u.officialLabel) { · {{ u.officialLabel }} }</span>
                      } @else if (u.isOfficial) {
                        <span hlmBadge class="badge gov-badge"><svg lucideLandmark class="h-3.5 w-3.5"></svg> {{ i18n.t('Government') }}@if (u.officialDept) { · {{ u.officialDept }} }</span>
                      } @else if (u.updateType === 'fix_evidence') {
                        <span hlmBadge class="badge fix-badge">{{ i18n.t('Fix evidence') }}</span>
                      }
                      <span class="update-time">{{ formatDate(u.createdAt) }}</span>
                    </div>
                    <p class="update-body">{{ u.body }}</p>
                    @if (u.photoUrl) {
                      <img class="photo small" [src]="u.photoUrl" [alt]="i18n.t('Update photo')" referrerpolicy="no-referrer" />
                    }
                  </li>
                }
              </ul>
            }

            @if (auth.hasRole('official')) {
              <div hlmCard class="official-reply panel">
                <h3><svg lucideLandmark class="h-4 w-4"></svg> {{ i18n.t('Respond as government') }}</h3>
                @if (officialReplyError()) { <p class="err">{{ officialReplyError() }}</p> }
                <textarea hlmTextarea class="fx" [(ngModel)]="officialReplyBody" rows="3" maxlength="5000" [placeholder]="i18n.t('Official response to this issue…')"></textarea>
                <button hlmBtn size="sm" type="button" class="solid gov" (click)="submitOfficialReply(i.id)" [disabled]="officialReplyBusy() || !officialReplyBody.trim()">
                  {{ officialReplyBusy() ? i18n.t('Posting…') : i18n.t('Post official reply') }}
                </button>
                <p class="hint">{{ i18n.t("Shown publicly, badged as a government response. Posting does not change the issue's verification status.") }}</p>
              </div>
            }

            @if (auth.hasRole('representative')) {
              <div hlmCard class="official-reply rep panel">
                <h3><svg lucideLandmark class="h-4 w-4"></svg> {{ i18n.t('Respond as the elected representative') }}</h3>
                @if (repReplyError()) { <p class="err">{{ repReplyError() }}</p> }
                <textarea hlmTextarea class="fx" [(ngModel)]="repReplyBody" rows="3" maxlength="5000" [placeholder]="i18n.t('Your response to your constituents…')"></textarea>
                <button hlmBtn size="sm" type="button" class="solid rep" (click)="submitRepReply(i.id)" [disabled]="repReplyBusy() || !repReplyBody.trim()">
                  {{ repReplyBusy() ? i18n.t('Posting…') : i18n.t('Post reply') }}
                </button>
                <p class="hint">{{ i18n.t('Shown publicly, badged as MLA / MP. Only works for issues in your constituency; does not change verification status.') }}</p>
              </div>
            }

            @if (auth.isAuthenticated()) {
              <div class="add-update">
                @if (updateError()) { <p class="err">{{ updateError() }}</p> }
                <textarea hlmTextarea class="fx" [(ngModel)]="updateBody" rows="3" maxlength="2000" [placeholder]="i18n.t('Add an update or note…')"></textarea>
                @if (!updatePhoto) {
                  <button hlmBtn variant="secondary" size="sm" type="button" class="ghost photo-btn" (click)="updPhotoInput.click()" [disabled]="updUploading()">
                    @if (updUploading()) { <hlm-spinner class="spin" /> } @else { <svg lucideCamera class="h-4 w-4" aria-hidden="true"></svg> }
                    {{ updUploading() ? i18n.t('Uploading photo…') : i18n.t('Add a photo') }}
                  </button>
                } @else {
                  <div class="photo-attached">
                    <img [src]="updatePhoto" alt="" class="photo-thumb" />
                    <button hlmBtn variant="link" size="xs" type="button" class="btn-link" (click)="updatePhoto = ''">{{ i18n.t('Remove') }}</button>
                  </div>
                }
                <input hlmInput #updPhotoInput type="file" accept="image/jpeg,image/png,image/webp,image/gif" class="upload-hidden" (change)="onPhotoPicked($event, 'update')" />
                @if (photoError()) { <p class="err small">{{ photoError() }}</p> }
                <button hlmBtn size="sm" type="button" class="solid" (click)="submitUpdate(i.id)" [disabled]="updateBusy() || !(updateBody.trim() || updatePhoto)">
                  {{ updateBusy() ? i18n.t('Posting…') : i18n.t('Post update') }}
                </button>
              </div>
            } @else {
              <a routerLink="/login" [queryParams]="{ returnUrl: '/issues/' + i.id }" class="signin">{{ i18n.t('Sign in to add an update') }}</a>
            }
          </section>

          <!-- Admin delete zone ──────────────────────────────────────────── -->
          @if (auth.hasRole('admin')) {
            <div class="admin-zone">
              <div hlmCard class="official-reply panel">
                <h3>{{ i18n.t('Reply as NammaTN') }}</h3>
                @if (platformReplyError()) { <p class="err">{{ platformReplyError() }}</p> }
                <textarea hlmTextarea class="fx" [(ngModel)]="platformReplyBody" rows="4" maxlength="5000" [placeholder]="i18n.t('Reply from the NammaTN team…')"></textarea>
                <button hlmBtn size="sm" type="button" class="solid gov" (click)="submitPlatformReply(i.id)" [disabled]="platformReplyBusy() || !platformReplyBody.trim()">
                  {{ platformReplyBusy() ? i18n.t('Posting…') : i18n.t('Post as NammaTN') }}
                </button>
                <p class="hint">{{ i18n.t('For questions about NammaTN itself, such as wrong details we showed. Shown as NammaTN, not as the government; the reporter is notified.') }}</p>
              </div>
              <button hlmBtn variant="outline" size="sm" type="button" (click)="adminVisibility(i)" [disabled]="busy()">
                {{ i.isPublic === false ? i18n.t('Make public and unlock') : i18n.t('Hide from public and lock') }}
              </button>
              @if (i.isPublic === false && i.visibilityLocked) { <p class="hint">{{ i18n.t('Only the reporter and admins can see this report; the reporter cannot make it public.') }}</p> }
              <button hlmBtn variant="outline" size="sm" type="button" class="btn-delete" (click)="confirmDelete(i.id)" [disabled]="deleting()">
                <svg lucideTrash2 class="h-4 w-4" aria-hidden="true"></svg>
                {{ deleting() ? i18n.t('Deleting…') : i18n.t('Delete issue') }}
              </button>
              @if (deleteError()) { <p class="delete-err" role="alert">{{ deleteError() }}</p> }
            </div>
          }
          <!-- ─────────────────────────────────────────────────────────── -->
        </article>
      }
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      /* Local token aliases — single-letter custom props mapping to the global
         design tokens. Kept terse on purpose: this sheet is budget-critical
         (anyComponentStyle 16kB), so the short names keep the emitted CSS small.
         See the :host block below for what each maps to. */
      :host {
        --b: var(--border-default);
        --d: var(--border-strong);
        --t: var(--text-primary);
        --s: var(--text-secondary);
        --m: var(--text-muted);
        --w: var(--text-muted-warm);
        --a: var(--brand);
        --k: var(--surface-card);
        --n: var(--surface-muted);
        --h: var(--surface-hover);
        --i: var(--text-inverse);
        --f: var(--brand-fill);
        --za: var(--brand-fill-hover);
        --o: var(--brand-soft);
        --y: var(--border-brand);
        --r: var(--status-reported-fg);
        --v: var(--status-verified-fg);
        --e: var(--status-resolved-fg);
        --zb: var(--status-resolved-bg);
        --zc: var(--status-resolved-border);
        --p: var(--status-pending-fg);
        --g: var(--status-disputed-fg);
        --z: var(--status-critical-fg);
        --zd: var(--status-critical-bg);
        --ze: var(--status-critical-border);
      }
      .detail-page { display: flex; flex-direction: column; gap: 1rem; }
      /* helm card / badge / button hosts keep this page's geometry (unlayered
         rules beat the helm utilities). */
      .panel { display: block; gap: 0; overflow: visible; font-size: inherit; line-height: inherit; color: inherit; box-shadow: none; }
      .badge { height: auto; overflow: visible; }
      .spin { font-size: 1rem; }
      .btn-link { height: auto; padding: 0; font-size: var(--ds-text-label); font-weight: 600; color: var(--a); }
      .route-disclosure { display: block; margin: 0 0 0.75rem; }
      .back { color: var(--a); text-decoration: none; font-weight: 500; display: inline-flex; align-items: center; gap: 0.4rem; }
      .detail.panel { background: var(--k); border: 1px solid var(--b); border-radius: var(--ds-radius-lg); padding: 1.5rem; box-shadow: var(--shadow-sm); }
      .badges { display: flex; flex-wrap: wrap; align-items: center; gap: 0.5rem; margin-bottom: 0.6rem; }
      .badge { font-size: var(--ds-text-tagline); font-weight: 600; padding: 0.2rem 0.6rem; border-radius: var(--ds-radius-pill); }
      .badge.status { color: var(--i); }
      .badge.sev { background: var(--k); border: 1px solid; color: color-mix(in srgb, var(--sev, currentColor), var(--stone-950) 25%); }
      .id { margin-left: auto; color: var(--m); font-size: var(--ds-text-body); }
      .detail-head .detail-title { font-size: var(--ds-text-headline); font-weight: 700; color: var(--t); margin: 0 0 0.3rem; }
      .sub { color: var(--s); font-size: var(--ds-text-body); margin: 0 0 1.25rem; }
      .you-chip { height: auto; border: 0; font-size: inherit; line-height: inherit; display: inline-flex; align-items: center; gap: 0.3rem; font-weight: 600; color: var(--a); background: var(--o); padding: 0.1rem 0.5rem; border-radius: var(--ds-radius-pill); }
            .engagement-bar { display: flex; align-items: center; gap: 0.6rem; flex-wrap: wrap; margin: 0 0 1.25rem; }
      .hidden-badge { background: var(--stone-700); color: var(--i); }
      .vis-toggle { height: auto; line-height: inherit; display: inline-flex; align-items: center; gap: 0.4rem; padding: 0.45rem 0.8rem; border: 1px solid var(--d); border-radius: var(--ds-radius-md); background: var(--k); color: var(--t); font: inherit; font-size: var(--ds-text-label); font-weight: 600; cursor: pointer; }
      .vis-toggle:hover:not(:disabled) { background: var(--h); }
      .vis-toggle:disabled { opacity: 0.6; cursor: default; }
      .follower-count { display: inline-flex; align-items: center; gap: 0.3rem; color: var(--s); font-size: var(--ds-text-label); }
      .gov-badge { display: inline-flex; align-items: center; gap: 0.3rem; background: var(--f); color: var(--i); font-size: var(--ds-text-micro); }
      .mla-badge { display: inline-flex; align-items: center; gap: 0.3rem; background: var(--civic); color: var(--civic-fg); font-size: var(--ds-text-micro); }
      .mp-badge { display: inline-flex; align-items: center; gap: 0.3rem; background: var(--v); color: var(--i); font-size: var(--ds-text-micro); }
      .update-item.official { background: var(--o); border-color: var(--y); }
      .official-reply { display: flex; flex-direction: column; gap: 0.5rem; margin: 0 0 1rem; padding: 0.9rem; border: 1px solid var(--y); background: var(--o); border-radius: var(--ds-radius-md); }
      .official-reply h3 { display: flex; align-items: center; gap: 0.4rem; font-size: var(--ds-text-body); font-weight: 700; color: var(--a); margin: 0; }
      .official-reply.rep { border-color: var(--civic-tint); background: var(--civic-soft); }
      .official-reply.rep h3 { color: var(--text-civic); }
      .solid.gov { background: var(--f); }
      .solid.rep { background: var(--civic); }
      .reps-block { border-top: 1px solid var(--b); margin-top: 0.7rem; padding-top: 0.6rem; }
      .reps-title { display: flex; align-items: center; gap: 0.35rem; font-size: var(--ds-text-meta); font-weight: 700; color: var(--s); text-transform: uppercase; letter-spacing: 0.03em; margin: 0 0 0.4rem; }
      .rep-line { font-size: var(--ds-text-body); color: var(--t); margin: 0.2rem 0; display: flex; align-items: center; gap: 0.4rem; }
      .rep-inline-photo { width: 1.75rem; height: 1.75rem; border-radius: var(--ds-radius-sm); object-fit: cover; object-position: top center; background: var(--surface-muted); border: 1px solid var(--border-soft); flex-shrink: 0; }
      .rep-tag { height: auto; border: 0; line-height: inherit; font-size: var(--ds-text-micro); font-weight: 800; color: var(--i); padding: 0.1rem 0.4rem; border-radius: calc(var(--ds-radius-sm) * 0.7); }
      .rep-tag.mla { background: var(--civic); }
      .rep-tag.mp { background: var(--v); }
      .rep-tag.min, .rep-tag.cmo { background: var(--text-secondary); }
      .x-row { display: flex; flex-wrap: wrap; gap: 0.3rem; margin: -0.2rem 0 0.55rem; }
      .reps-block .x-row { margin: 0.1rem 0 0.4rem; }
      .rep-name { min-width: 0; }
      .rep-tag { flex: none; }
      .x-note { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 0.4rem 0.8rem; margin-top: 0.7rem; padding-top: 0.6rem; border-top: 1px solid var(--b); }
      .x-note p { margin: 0; font-size: var(--ds-text-tagline); color: var(--s); }
      .x-tag-btn { height: auto; gap: 0.25rem; padding: 0; font-size: var(--ds-text-meta); font-weight: 650; color: var(--a); }
      .x-tag-btn:hover { text-decoration: underline; }
      .rep-links { display: flex; flex-direction: column; gap: 0.25rem; margin-top: 0.45rem; }
      .rep-links a {
        font-size: var(--ds-text-meta); font-weight: 600; color: var(--a); text-decoration: none;
        display: inline-flex; align-items: center; gap: 0.25rem;
      }
      .rep-links a:hover { text-decoration: underline; }
      .accountability-trail { border-top: 1px solid var(--b); margin-top: 0.8rem; padding-top: 0.75rem; }
      .accountability-head { margin-bottom: 0.55rem; }
      .accountability-head p {
        margin: 0 0 0.15rem; color: var(--a); font-size: var(--ds-text-micro); font-weight: 800;
        letter-spacing: 0.075em; text-transform: uppercase;
      }
      .accountability-head h3 { margin: 0; color: var(--t); font-size: var(--ds-text-body); font-weight: 750; }
      .record-links { display: flex; flex-direction: column; gap: 0.4rem; }
      .record-link {
        overflow: visible; font-size: inherit; line-height: inherit; box-shadow: none;
        min-height: 3.25rem; display: grid; grid-template-columns: 2rem minmax(0, 1fr);
        gap: 0 0.55rem; align-items: center; padding: 0.55rem 0.65rem;
        color: var(--t); text-decoration: none; background: var(--k);
        border: 1px solid var(--b); border-radius: var(--ds-radius-md);
        transition: border-color 0.12s ease, box-shadow 0.12s ease, transform 0.12s ease;
      }
      .record-link:hover { border-color: var(--d); box-shadow: var(--shadow-xs); transform: translateY(-1px); }
      .record-link:focus-visible { outline: none; border-color: var(--a); box-shadow: var(--focus-ring); }
      .record-icon {
        grid-row: 1 / span 2; width: 2rem; height: 2rem; display: grid; place-items: center;
        color: var(--a); background: var(--o); border: 1px solid var(--y); border-radius: var(--ds-radius-sm);
      }
      .record-icon.minister-icon { color: var(--text-civic); background: var(--civic-soft); border-color: var(--civic-tint); }
      .record-copy { min-width: 0; display: flex; flex-direction: column; gap: 0.08rem; }
      .record-copy small { color: var(--s); font-size: var(--ds-text-micro); font-weight: 650; }
      .record-copy strong { color: var(--t); font-size: var(--ds-text-meta); line-height: 1.3; overflow-wrap: anywhere; }
      .record-copy > span { color: var(--m); font-size: var(--ds-text-micro); }
      .record-copy .ac-number {
        display: inline-flex; margin-right: 0.2rem; padding: 0.06rem 0.28rem;
        border-radius: calc(var(--ds-radius-sm) * 0.6); background: var(--o); color: var(--a); font-size: var(--ds-text-micro);
      }
      .record-open {
        grid-column: 2; display: inline-flex; align-items: center; gap: 0.22rem; width: fit-content;
        color: var(--a); font-size: var(--ds-text-micro); font-weight: 750;
      }
      .record-link:hover .record-open { text-decoration: underline; }
      .record-loading {
        min-height: 2.7rem; display: grid; grid-template-columns: 2rem minmax(0, 1fr); gap: 0.55rem;
        align-items: center; padding: 0.45rem 0.65rem; color: var(--m); font-size: var(--ds-text-tagline);
      }
      .record-loading .record-icon { grid-row: auto; border: 0; background: var(--h); }
      .accountability-note {
        margin: 0.55rem 0 0; padding: 0.55rem 0.65rem; border-left: 2px solid var(--y);
        background: color-mix(in srgb, var(--o) 55%, transparent); color: var(--s);
        font-size: var(--ds-text-micro); line-height: 1.45;
      }
      .accountability-note strong { color: var(--t); }
      .grid { display: grid; grid-template-columns: minmax(0, 1.6fr) minmax(0, 1fr); gap: 1.5rem; }
      @media (max-width: 780px) { .grid { grid-template-columns: 1fr; } }
      @media (prefers-reduced-motion: reduce) {
        .record-link { transition: none; }
        .record-link:hover { transform: none; }
      }
      .body { color: var(--s); line-height: 1.6; margin: 0 0 1rem; white-space: pre-line; }
      .photo { width: 100%; border-radius: var(--ds-radius-lg); border: 1px solid var(--b); margin-bottom: 1rem; }
      .photo.small { max-width: 280px; }
      .block h2, .route-card h2, .verify h2 { font-size: var(--ds-text-section-title); font-weight: 700; color: var(--t); margin: 0 0 0.6rem; display: flex; align-items: center; gap: 0.4rem; }
      .loc { display: flex; flex-direction: column; gap: 0.25rem; color: var(--s); font-size: var(--ds-text-body); margin: 0 0 0.75rem; }
      .ltext { color: var(--s); }

      .verify { background: var(--n); border: 1px solid var(--b); border-radius: var(--ds-radius-lg); padding: 1.1rem; margin: 0 0 1.25rem; }
      .verify .err { color: var(--z); font-size: var(--ds-text-label); margin: 0 0 0.6rem; }
      .gate { padding: 0.85rem 0; border-top: 1px solid var(--b); }
      .gate:first-of-type { border-top: none; padding-top: 0; }
      .gate-head { display: flex; align-items: center; justify-content: space-between; gap: 0.5rem; }
      .gate-title { font-weight: 650; color: var(--t); font-size: var(--ds-text-body); }
      .gate-state { font-weight: 700; font-size: var(--ds-text-label); }
      .gate-state.muted { color: var(--w); }
      .tally { display: flex; gap: 0.9rem; align-items: center; font-size: var(--ds-text-label); margin: 0.5rem 0 0.4rem; }
      .tally .ok { color: var(--e); font-weight: 600; }
      .tally .no { color: var(--z); font-weight: 600; }
      .tally .need { margin-left: auto; color: var(--w); }
      .bar { height: 6px; background: var(--b); border-radius: var(--ds-radius-pill); overflow: hidden; }
      .fill { height: 100%; background: var(--r); transition: width 0.2s ease; }
      .fill.green { background: var(--e); }
      .btns { display: flex; gap: 0.5rem; margin-top: 0.7rem; }
      .ghost {
        height: auto; line-height: inherit; font-size: var(--ds-text-body); font-weight: 600; cursor: pointer;
        padding: 0.4rem 0.85rem; border-radius: var(--ds-radius-sm); border: 1px solid var(--d);
        background: var(--k); color: var(--t); display: inline-flex; align-items: center; gap: 0.35rem;
      }
      .ghost:hover:not(:disabled) { background: var(--h); }
      .ghost.on { background: var(--f); border-color: var(--f); color: var(--i); }
      .ghost.danger.on { background: var(--z); border-color: var(--z); }
      .ghost:disabled { opacity: 0.55; cursor: default; }
      .solid {
        height: auto; line-height: inherit; font-size: var(--ds-text-body); font-weight: 600; cursor: pointer; margin-top: 0.6rem;
        padding: 0.45rem 0.95rem; border-radius: var(--ds-radius-sm); border: none; background: var(--f); color: var(--i);
      }
      .solid:hover:not(:disabled) { background: var(--za); }
      .solid:disabled { opacity: 0.55; cursor: default; }
      .fx { font: inherit; min-height: 0; field-sizing: fixed; box-shadow: none; width: 100%; box-sizing: border-box; margin-top: 0.5rem; padding: 0.45rem 0.6rem; border: 1px solid var(--d); border-radius: var(--ds-radius-sm); background: var(--k); color: var(--t); }
      .fx:focus { outline: none; border-color: var(--border-focus); box-shadow: var(--focus-ring); }
      .fix-note { color: var(--s); font-style: italic; margin: 0.5rem 0; }
      .hint { color: var(--s); font-size: var(--ds-text-label); margin: 0.5rem 0 0; }
      .signin { display: inline-block; margin-top: 0.6rem; color: var(--a); font-weight: 600; font-size: var(--ds-text-body); text-decoration: none; }
      .signin:hover { text-decoration: underline; }

      .route-card { background: var(--n); border: 1px solid var(--b); border-radius: var(--ds-radius-lg); padding: 1.1rem; }
      .dept { font-weight: 650; color: var(--t); margin: 0 0 0.5rem; }
      .dept-link { color: var(--a); text-decoration: none; }
      .route-wing { display: inline-flex; align-items: center; gap: 0.3rem; margin: 0 0 0.5rem; font-size: var(--ds-text-body); color: var(--t); }
      .route-wing a { color: var(--a); text-decoration: none; }
      .route-wing a:hover { text-decoration: underline; }
      .route-body { display: block; margin: 0 0 0.5rem; font-size: var(--ds-text-body); line-height: 1.5; color: var(--text-civic); }
      .route-body svg { display: inline-block; vertical-align: -0.15em; margin-right: 0.2rem; }
      .route-body strong { color: var(--t); }
      .dept-link:hover { text-decoration: underline; }
            .office { border-top: 1px solid var(--b); padding-top: 0.6rem; }
      .oname { font-weight: 600; color: var(--t); margin: 0 0 0.25rem; font-size: var(--ds-text-body); }
      .oline { color: var(--s); font-size: var(--ds-text-label); margin: 0.1rem 0; }
      .oline.collector { color: var(--t); font-weight: 600; display: flex; align-items: center; gap: 0.3rem; }
      /* category text on the white detail card — mix 35% black so the raw
         category colour (esp. light earth tones) clears AA. */
      .cat { margin: 0.75rem 0 0; font-size: var(--ds-text-label); display: inline-flex; align-items: center; gap: 0.35rem; color: color-mix(in srgb, var(--cc, currentColor), var(--stone-950) 35%); }
      .cat-badge {
        display: inline-flex; align-items: center; gap: 0.3rem;
        font-size: var(--ds-text-meta); font-weight: 600;
        padding: 0.2rem 0.6rem; border-radius: var(--ds-radius-pill);
      }
      .muted { color: var(--w); }
      .small { font-size: var(--ds-text-label); }
      
      /* Department reassignment */
      .reassign-toggle { height: auto; margin-top: 0.6rem; color: var(--a); font-size: var(--ds-text-label); font-weight: 600; padding: 0; }
      .reassign-toggle:hover { text-decoration: underline; }
      .reassign-box { margin-top: 0.6rem; }
      .reassign-box .dept-override { font-size: var(--ds-text-body); }
      .reassign-actions { display: flex; align-items: center; gap: 0.75rem; margin-top: 0.5rem; }
      .err.small { color: var(--z); margin: 0.4rem 0 0; }

      /* Category-specific reported details */
      .details-card { background: var(--n); border: 1px solid var(--b); border-radius: var(--ds-radius-lg); padding: 1.1rem; }
      .details-card h2 { font-size: var(--ds-text-section-title); font-weight: 700; color: var(--t); margin: 0 0 0.6rem; }
      .detail-row { display: flex; justify-content: space-between; gap: 0.75rem; padding: 0.3rem 0; border-top: 1px solid var(--b); font-size: var(--ds-text-body); }
      .detail-row:first-of-type { border-top: none; }
      .detail-label { color: var(--s); }
      .detail-val { color: var(--t); font-weight: 600; text-align: right; }

      /* Related Commitments */
      .commitments { margin: 0 0 1.25rem; }
      .commitments h2 { font-size: var(--ds-text-section-title); font-weight: 700; color: var(--t); margin: 0 0 0.6rem; }
      .commitment-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 0.6rem; }
      .commitment-item { background: var(--zb); border: 1px solid var(--zc); border-radius: var(--ds-radius-md); padding: 0.75rem 0.9rem; }
      .commitment-row { display: flex; align-items: center; gap: 0.5rem; margin-bottom: 0.25rem; }
      .commitment-title { font-weight: 600; color: var(--t); font-size: var(--ds-text-body); flex: 1; }
      .commitment-status { background: var(--zb); color: var(--e); font-size: var(--ds-text-micro); }
      .commitment-dept {
        color: var(--a); font-size: var(--ds-text-label); margin: 0 0 0.25rem; font-weight: 600;
        text-decoration: none; display: inline-flex; align-items: center; gap: 0.25rem;
      }
      .commitment-dept:hover { text-decoration: underline; }

      /* Updates thread */
      .updates { background: var(--n); border: 1px solid var(--b); border-radius: var(--ds-radius-lg); padding: 1.1rem; margin: 0 0 1.25rem; }
      .updates h2 { font-size: var(--ds-text-section-title); font-weight: 700; color: var(--t); margin: 0 0 0.75rem; }
      .update-list { list-style: none; margin: 0 0 1rem; padding: 0; display: flex; flex-direction: column; gap: 0.75rem; }
      .update-item { background: var(--k); border: 1px solid var(--b); border-radius: var(--ds-radius-md); padding: 0.75rem 0.9rem; }
      .update-meta { display: flex; align-items: center; gap: 0.5rem; margin-bottom: 0.35rem; flex-wrap: wrap; }
      .update-author { font-weight: 600; color: var(--t); font-size: var(--ds-text-body); }
      .fix-badge { background: var(--o); color: var(--a); font-size: var(--ds-text-micro); }
      .update-time { color: var(--m); font-size: var(--ds-text-meta); margin-left: auto; }
      .update-body { color: var(--s); font-size: var(--ds-text-body); margin: 0; white-space: pre-line; }
      .add-update { display: flex; flex-direction: column; gap: 0.5rem; margin-top: 0.75rem; padding-top: 0.75rem; border-top: 1px solid var(--b); }
      .updates .err { color: var(--z); font-size: var(--ds-text-label); margin: 0; }

      /* Escalation card */
      .escalation-card {
        background: var(--n); border: 1px solid var(--b); border-radius: var(--ds-radius-lg);
        padding: 1rem; margin-top: 0.85rem; display: flex; flex-direction: column; gap: 0.4rem;
      }
      .escalation-card h2 { font-size: var(--ds-text-body); font-weight: 700; color: var(--t); margin: 0 0 0.4rem; display: flex; align-items: center; gap: 0.4rem; }
      .escalation-dvac { background: var(--zd); border-color: var(--ze); }
      .escalation-dvac h2 { color: var(--z); }
      .esc-title { font-size: var(--ds-text-label); font-weight: 600; color: var(--t); margin: 0; }
      .esc-phone {
        display: inline-flex; align-items: center; gap: 0.35rem;
        height: auto; border: 0; line-height: inherit;
        font-size: var(--ds-text-label); font-weight: 600; color: var(--a); text-decoration: none;
        background: var(--o); padding: 0.25rem 0.6rem; border-radius: var(--ds-radius-sm); width: fit-content;
      }
      .esc-phone:hover { text-decoration: underline; }
      .esc-note { font-size: var(--ds-text-meta); color: var(--s); margin: 0.25rem 0 0; line-height: 1.4; }
      .stage-line {
        list-style: none; display: flex; flex-wrap: wrap; gap: 0.25rem 0;
        margin: 0 0 1.1rem; padding: 0.65rem 0.9rem; background: var(--k);
        border: 1px solid var(--b); border-radius: var(--ds-radius-lg); font-size: var(--ds-text-meta); color: var(--m);
      }
      .stage-line li { display: flex; align-items: center; }
      .stage-line li:not(:last-child)::after { content: '›'; margin: 0 0.55rem; color: var(--d); }
      .stage-line li.done { color: var(--e); font-weight: 600; }
      .stage-line li.now { color: var(--a); font-weight: 700; }
      .gate-help { font-size: var(--ds-text-tagline); color: var(--w); margin: 0.4rem 0 0; }
      .need.done { color: var(--e); font-weight: 700; }
      .photo-btn { align-self: flex-start; }
      .upload-hidden { display: none; }
      .photo-attached { display: flex; align-items: center; gap: 0.6rem; }
      .photo-thumb { width: 64px; height: 64px; object-fit: cover; border-radius: var(--ds-radius-sm); border: 1px solid var(--b); }
      .esc-local { border-top: 1px dashed var(--d); margin-top: 0.55rem; padding-top: 0.5rem; }
      .esc-local.no-divider { border-top: none; margin-top: 0; padding-top: 0; }
      .esc-local-title { font-size: var(--ds-text-micro); font-weight: 700; text-transform: uppercase; letter-spacing: 0.04em; color: var(--s); margin: 0 0 0.2rem; }
      .esc-local-name { font-size: var(--ds-text-body); font-weight: 600; color: var(--t); margin: 0 0 0.2rem; }

      /* Bribe details card */
      .bribe-card {
        background: var(--status-disputed-bg); border: 1px solid var(--b); border-radius: var(--ds-radius-lg);
        padding: 1rem; margin-top: 0.85rem;
      }
      .bribe-card h2 { font-size: var(--ds-text-body); font-weight: 700; color: var(--g); margin: 0 0 0.6rem; }
      .bribe-row { display: flex; align-items: center; justify-content: space-between; padding: 0.25rem 0; border-bottom: 1px solid var(--b); }
      .bribe-row:last-child { border-bottom: none; }
      .bribe-label { font-size: var(--ds-text-meta); color: var(--s); }
      .bribe-val { font-size: var(--ds-text-body); font-weight: 700; }
      .bribe-val.demanded { color: var(--p); }
      .bribe-val.paid { color: var(--z); }
      .bribe-val.method { color: var(--s); font-weight: 500; text-transform: capitalize; }

      /* Admin delete zone */
      .admin-zone { border-top: 1px solid var(--ze); margin-top: 1.5rem; padding-top: 1.25rem; display: flex; flex-direction: column; align-items: flex-start; gap: 0.5rem; }
      .btn-delete {
        height: auto; line-height: inherit; display: inline-flex; align-items: center; gap: 0.4rem;
        background: none; border: 1px solid var(--ze); color: var(--z);
        padding: 0.45rem 0.9rem; border-radius: var(--ds-radius-sm); cursor: pointer;
        font-size: var(--ds-text-body); font-weight: 600;
        transition: var(--transition-colors);
      }
      .btn-delete:hover:not(:disabled) { background: var(--zd); border-color: var(--z); }
      .btn-delete:disabled { opacity: 0.5; cursor: default; }
      .delete-err { width: 100%; font-size: var(--ds-text-label); color: var(--z); margin: 0; }

      /* Citizen-facing official-action track card — in the sidebar, parallel to
         community verification. Shared by the police track and the department/
         health track; both are "an authority acted", just different authorities. */
      .action-track-card {
        background: var(--police-soft, color-mix(in srgb, var(--brand) 6%, var(--surface-muted)));
        border: 1px solid var(--police-border, color-mix(in srgb, var(--brand) 20%, var(--border-default)));
        border-radius: var(--ds-radius-lg);
        padding: 1rem; margin-top: 0.85rem;
        display: flex; flex-direction: column; gap: 0.3rem;
      }
      .action-track-card h2 { font-size: var(--ds-text-body); font-weight: 700; color: var(--police-fg, var(--brand)); margin: 0 0 0.35rem; display: flex; align-items: center; gap: 0.4rem; }
      .action-track-status { font-size: var(--ds-text-section-title); font-weight: 700; color: var(--text-primary); margin: 0; }
      .action-track-fir { font-size: var(--ds-text-label); color: var(--text-secondary); margin: 0; }
      .action-track-time { font-size: var(--ds-text-meta); color: var(--text-muted); margin: 0; }
      .action-track-note { margin: 0.35rem 0 0; }

      /* Police badge in the updates thread */
      .police-badge { display: inline-flex; align-items: center; gap: 0.3rem; background: var(--police-badge-bg, color-mix(in srgb, var(--brand) 15%, var(--surface-muted))); color: var(--police-badge-fg, var(--brand)); font-size: var(--ds-text-micro); border: 1px solid var(--police-border, color-mix(in srgb, var(--brand) 20%, var(--border-default))); }
      .update-item.police-official { background: var(--police-soft, color-mix(in srgb, var(--brand) 6%, var(--surface-muted))); border-color: var(--police-border, color-mix(in srgb, var(--brand) 20%, var(--border-default))); }
    `
  ]
})
export class IssueDetailComponent implements OnInit {
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly api = inject(IssueService);
  private readonly officialApi = inject(OfficialService);
  private readonly repApi = inject(RepresentativeService);
  private readonly departmentSvc = inject(DepartmentService);
  private readonly publicDashboardSvc = inject(PublicDashboardService);
  private readonly policeSvc = inject(PoliceService);
  private readonly directorySvc = inject(DirectoryService);
  private readonly meta = inject(MetaService);
  readonly auth = inject(AuthService);
  readonly i18n = inject(I18nService);
  private readonly confirm = inject(ConfirmService);

  /**
   * Portal context this detail view was opened from, derived from the current
   * URL — mirrors the pattern in hospital-manage.component.ts. When opened as
   * a child route of a staff portal (department/health/police), the back-link
   * and post-delete navigation stay inside that portal's own chrome instead of
   * bouncing into the citizen shell's `/issues` list.
   */
  protected readonly portalBase: '' | '/department-portal' | '/health-portal' | '/police-portal' = (() => {
    const url = this.router.url;
    if (url.startsWith('/department-portal')) return '/department-portal';
    if (url.startsWith('/health-portal')) return '/health-portal';
    if (url.startsWith('/police-portal')) return '/police-portal';
    return '';
  })();

  /** Back-link target: the portal's own issue queue when in a portal, else the citizen issues list. */
  backLink(): string {
    return this.portalBase ? `${this.portalBase}/issues` : '/issues';
  }

  /** Back-link label, adapted to context. */
  backLabel(): string {
    return this.portalBase ? this.i18n.t('Back to queue') : this.i18n.t('All issues');
  }

  /** Categories where the district's police leadership is the actionable local contact. */
  private static readonly POLICE_ESCALATION = new Set([
    'police', 'women-safety', 'public-safety-hazards', 'corruption-bribery',
  ]);

  /** District police head (SP/Commissioner) for safety-category issues. */
  readonly policeHead = signal<PoliceOfficer | null>(null);
  private readonly liveContacts = inject(LiveContactsService);
  /** The police head's phone, fetched live from the TN Police directory. */
  readonly policeContacts = signal<LiveContactSet | null>(null);
  /** District Collector's name when the routed office is the collectorate. */
  readonly collectorName = signal('');

  /** Verified official X accounts for this report (from the X tracker). */
  readonly xAuthorities = signal<XRecipient[]>([]);
  readonly xTracker = viewChild(IssueXTrackerComponent);
  readonly xLeaders = computed(() => [...this.xRole('minister'), ...this.xRole('cm_office')]);
  /** Institution accounts: the local body's own account sits next to it, the rest next to the department. */
  readonly xInstitutions = computed(() => {
    const inst = this.xAuthorities().filter((x) => x.role === 'institution');
    const lb = localBodyKey(this.issue()?.routedTo?.localBodyName ?? '');
    const isLocal = (x: XRecipient) => {
      const k = localBodyKey(x.label);
      return !!lb && !!k && (k === lb || (lb.length >= 4 && k.includes(lb)) || (k.length >= 4 && lb.includes(k)));
    };
    return { local: inst.filter(isLocal), dept: inst.filter((x) => !isLocal(x)) };
  });
  xRole(role: string): XRecipient[] { return this.xAuthorities().filter((x) => x.role === role); }

  private readonly uploadSvc = inject(UploadService);
  readonly fixUploading = signal(false);
  readonly updUploading = signal(false);
  readonly photoError = signal('');

  /** The report's citizen-led life stages — same wording as the post-submit panel. */
  readonly STAGES = [
    { n: 1, label: 'Reported' },
    { n: 2, label: 'Community verification' },
    { n: 3, label: 'Reporter marks it fixed' },
    { n: 4, label: 'Resolved (community-verified)' },
  ];

  /** done | now | '' for stage n, derived from the two verification gates. */
  stageState(i: IssueDetail, n: number): 'done' | 'now' | '' {
    const reportVerified = i.reportStatus === 'verified';
    const fixStarted = i.fixStatus !== 'none';
    const resolved = i.fixStatus === 'verified';
    switch (n) {
      case 1: return 'done';
      case 2: return reportVerified ? 'done' : 'now';
      case 3: return fixStarted || resolved ? 'done' : reportVerified ? 'now' : '';
      case 4: return resolved ? 'done' : fixStarted ? 'now' : '';
      default: return '';
    }
  }

  /** Upload a picked photo through the presign + EXIF-strip pipeline and
   *  attach the public URL to the fix or update form. */
  onPhotoPicked(event: Event, target: 'fix' | 'update'): void {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    input.value = '';
    if (!file) return;
    const invalid = this.uploadSvc.validate(file);
    if (invalid) {
      this.photoError.set(invalid);
      return;
    }
    this.photoError.set('');
    const busy = target === 'fix' ? this.fixUploading : this.updUploading;
    busy.set(true);
    this.uploadSvc.uploadPhoto(file).then(
      (url) => {
        if (target === 'fix') this.fixPhoto = url;
        else this.updatePhoto = url;
        busy.set(false);
      },
      () => {
        busy.set(false);
        this.photoError.set(this.i18n.t('Photo upload failed. Please try again.'));
      }
    );
  }

  // Official (government) reply — comment-only, badged.
  readonly platformReplyBusy = signal(false);
  readonly platformReplyError = signal('');
  platformReplyBody = '';
  readonly officialReplyBusy = signal(false);
  readonly officialReplyError = signal('');
  officialReplyBody = '';

  // Elected-representative (MLA/MP) reply — comment-only, badged.
  readonly repReplyBusy = signal(false);
  readonly repReplyError = signal('');
  repReplyBody = '';

  readonly issue = signal<IssueDetail | null>(null);
  readonly loading = signal(true);
  readonly notFound = signal(false);
  /** Loading failed for another reason than a missing or hidden report: retryable. */
  readonly failed = signal(false);
  /** The page region: skeleton while loading, the not-found box, else the report. */
  readonly pageState = computed<AsyncState>(() => (this.loading() ? 'loading' : this.failed() ? 'error' : this.notFound() || !this.issue() ? 'empty' : 'ready'));
  readonly busy = signal(false);
  readonly error = signal('');

  /** Canonical, view-only public records related to this report. */
  readonly assemblyRecord = signal<PublicAssemblyRow | null>(null);
  readonly portfolioMinisters = signal<PublicMinisterRow[]>([]);
  readonly publicRecordsLoading = signal(false);

  // Manual department re-routing (reporter or admin).
  readonly departments = signal<Department[]>([]);
  readonly reassigning = signal(false);
  readonly reassignError = signal('');
  newDeptSlug = '';

  // Admin delete
  readonly deleting = signal(false);
  readonly deleteError = signal('');

  // Updates thread
  readonly updates = signal<IssueUpdate[]>([]);
  readonly updatesLoading = signal(false);
  readonly updateBusy = signal(false);
  readonly updateError = signal('');
  updateBody = '';
  updatePhoto = '';

  readonly threshold = VERIFY_THRESHOLD;
  readonly displayStatusMeta = displayStatusMeta;
  readonly catStyle = issueCategoryStyle;
  readonly severityMeta = severityMeta;

  fixNote = '';
  fixPhoto = '';

  readonly mapPoints = computed<IssuePoint[]>(() => {
    const i = this.issue();
    // Plot the exact GPS pin when present, else fall back to the AC centroid
    // (mapLatitude/mapLongitude), flagged approximate so the map shows it as an estimate.
    if (!i || !i.mapLatitude || !i.mapLongitude) return [];
    return [
      {
        id: i.id,
        title: i.title,
        categorySlug: i.categorySlug,
        categoryName: i.categoryName,
        categoryIcon: i.categoryIcon,
        status: i.displayStatus,
        severity: i.severity,
        districtName: i.districtName,
        photoUrl: i.photoUrl,
        latitude: i.mapLatitude,
        longitude: i.mapLongitude,
        acId: i.acId,
        acName: i.acName,
        approximate: i.approximate
      }
    ];
  });

  ngOnInit(): void {
    const id = Number(this.route.snapshot.paramMap.get('id'));
    if (!id) {
      this.notFound.set(true);
      this.loading.set(false);
      this.meta.noindex();
      return;
    }
    this.departmentSvc.catalog().subscribe({ next: (d) => this.departments.set(d), error: () => {} });
    this.issueId = id;
    this.loadIssue(id);
  }

  issueId = 0;

  loadIssue(id: number): void {
    this.failed.set(false);
    this.loading.set(true);
    this.api.get(id).subscribe({
      next: (d) => {
        this.issue.set(d);
        this.loading.set(false);
        this.setMeta(d);
        this.loadUpdates(id);
        this.loadLocalContacts(d);
        if (!this.portalBase) this.loadPublicAccountability(d);
      },
      error: (e: { status?: number; error?: { code?: string; duplicateOfId?: number } }) => {
        // A linked duplicate is no longer public: its old links lead to the original.
        const original = e?.error?.code === 'issue_duplicate' ? e.error.duplicateOfId : undefined;
        if (original && original !== id) {
          this.issueId = original;
          this.loadIssue(original);
          void this.router.navigate(['../', original], { relativeTo: this.route, replaceUrl: true });
          return;
        }
        // Missing, hidden or non-public reports must not be indexed; a transient
        // error must never noindex a real report while Googlebot renders it.
        if (e?.status === 404 || e?.status === 403 || e?.status === 410) {
          this.notFound.set(true);
          this.meta.noindex();
        } else {
          this.failed.set(true);
        }
        this.loading.set(false);
      }
    });
  }

  accountabilityDepartmentSlug(i: IssueDetail): string {
    return i.routedTo?.departmentSlug || i.departmentSlug || '';
  }

  accountabilityDepartmentName(i: IssueDetail): string {
    return i.routedTo?.departmentName || i.departmentName || i.categoryName || this.i18n.t('Responsible department');
  }

  /**
   * Join the issue's exact AC id and canonical department slug to the new
   * aggregate public records. Each catalog request fails independently so an
   * unavailable Minister directory never removes a valid Assembly link (or
   * vice versa), and the issue itself remains fully usable.
   */
  private loadPublicAccountability(d: IssueDetail): void {
    const departmentSlug = this.accountabilityDepartmentSlug(d);
    if (!d.acId && !departmentSlug) return;

    this.publicRecordsLoading.set(true);
    forkJoin({
      assemblies: d.acId
        ? this.publicDashboardSvc.assemblies().pipe(catchError(() => of([] as PublicAssemblyRow[])))
        : of([] as PublicAssemblyRow[]),
      ministers: departmentSlug
        ? this.publicDashboardSvc.ministers().pipe(catchError(() => of([] as PublicMinisterRow[])))
        : of([] as PublicMinisterRow[]),
    }).subscribe({
      next: ({ assemblies, ministers }) => {
        this.assemblyRecord.set(findIssueAssembly(assemblies, d.acId));
        this.portfolioMinisters.set(findIssuePortfolioMinisters(ministers, departmentSlug));
        this.publicRecordsLoading.set(false);
      },
      error: () => this.publicRecordsLoading.set(false),
    });
  }

  /** Per-issue Open Graph/Twitter tags so a shared issue link unfurls richly. */
  private setMeta(d: IssueDetail): void {
    const where = [d.acName, d.districtName].filter(Boolean).join(', ');
    const status = displayStatusMeta(d.displayStatus).label;
    const descParts = [
      maskContactDetails(d.description?.trim() ?? '') || `${d.categoryName ?? 'Civic'} issue reported on NammaTN.`,
      where ? `Location: ${where}.` : '',
      `Status: ${status}.`,
    ].filter(Boolean);
    this.meta.set({
      title: issueMetaTitle(maskContactDetails(d.title), where, d.id),
      description: descParts.join(' '),
      // The reported photo makes the best share image; fall back to the brand.
      image: d.photoUrl || undefined,
      url: '/issues/' + d.id,
      type: 'article',
    });
    // Hidden and thin reports: the server decides (the same rule as the head
    // fragment and the sitemap).
    if (d.indexable === false) this.meta.noindex();
  }

  /**
   * Local accountable contacts for the sidebar: the district's police head on
   * safety/bribery issues, and the District Collector's name when the routed
   * office is the collectorate. Both datasets already exist — this only joins
   * them to the issue's district.
   */
  private loadLocalContacts(d: IssueDetail): void {
    if (d.districtId && d.categorySlug && IssueDetailComponent.POLICE_ESCALATION.has(d.categorySlug)) {
      this.policeSvc.byDistrict(d.districtId).subscribe({
        next: (units) => {
          const unit = units.find((u) => u.unitType === 'District' && u.head) ?? units.find((u) => !!u.head);
          this.policeHead.set(unit?.head ?? null);
          this.policeContacts.set(unit?.head ? this.liveContacts.policeUnit(unit.id) : null);
        },
        error: () => this.policeHead.set(null),
      });
    }
    if (d.routedTo?.officeName?.toLowerCase().includes('collectorate') && d.districtName) {
      this.directorySvc.collectors().subscribe({
        next: (list) => {
          const norm = (s: string) => s.toLowerCase().replace(/[^a-z]/g, '');
          const hit = list.find(
            (c) => (d.districtId != null && c.districtId === d.districtId) || norm(c.district) === norm(d.districtName!)
          );
          this.collectorName.set(hit?.name ?? '');
        },
        error: () => this.collectorName.set(''),
      });
    }
  }

  /** Department display name for a commitment's slug (falls back to the slug). */
  deptName(slug: string): string {
    return this.departments().find((d) => d.id === slug)?.name ?? slug;
  }

  loadUpdates(issueId: number): void {
    this.updatesLoading.set(true);
    this.api.getUpdates(issueId).subscribe({
      next: (list) => {
        this.updates.set(list);
        this.updatesLoading.set(false);
      },
      error: () => this.updatesLoading.set(false)
    });
  }

  /** Whether the viewer may reclassify this issue: the reporter, an admin, or —
   *  authorized server-side via ReassignAuthCheckers — an in-scope department
   *  official, police officer, or health-tier actor. The role check here is
   *  just UI gating; the backend re-verifies scope on every request and
   *  returns 403 for a role-holder who isn't actually assigned to this issue. */
  canReassign(i: IssueDetail): boolean {
    return (
      i.isReporter ||
      this.auth.hasRole('admin') ||
      this.auth.hasRole('official') ||
      this.auth.hasRole('police') ||
      this.auth.hasAnyRole(['health_dept', 'health_district', 'hospital_manager'])
    );
  }

  /** Open the department-reassignment picker, seeded with the current classification. */
  startReassign(i: IssueDetail): void {
    this.newDeptSlug = i.departmentSlug ?? '';
    this.reassignError.set('');
    this.reassigning.set(true);
  }

  /** Reclassify the issue under the chosen department (reporter, admin, or an
   *  in-scope official/police/health-tier actor — see canReassign). */
  doReassign(i: IssueDetail): void {
    if (!this.newDeptSlug || this.busy()) return;
    this.busy.set(true);
    this.reassignError.set('');
    this.api.reassign(i.id, this.newDeptSlug).subscribe({
      next: (detail) => {
        this.issue.set(detail);
        this.busy.set(false);
        this.reassigning.set(false);
        this.loadUpdates(i.id); // reflect the reassignment thread note
      },
      error: (e) => {
        this.busy.set(false);
        if (e?.status === 403) {
          this.reassignError.set(this.i18n.t('This issue is outside your assignment scope.'));
        } else {
          this.reassignError.set(e?.error?.error ?? this.i18n.t('Could not change the classification.'));
        }
      }
    });
  }

  /** Category-specific parameters as label/value rows for the detail card. */
  attributeRows(i: IssueDetail): { label: string; value: string }[] {
    const a = i.attributes;
    if (!a) return [];
    return Object.keys(a).map((k) => ({ label: humanizeKey(k), value: attrValueString(a[k]) }));
  }

  /** Build the branded share-card data for an issue. */
  buildShareCard(i: IssueDetail): ShareCardData {
    const status = displayStatusMeta(i.displayStatus);
    return {
      issueId: i.id,
      title: i.title,
      description: i.description,
      photoUrl: i.photoUrl,
      categoryName: i.categoryName,
      statusLabel: status.label,
      statusColor: status.color,
      district: i.districtName,
      constituency: i.acName,
      department: i.departmentName || i.routedTo?.departmentName,
      url: '/issues/' + i.id
    };
  }

  /** Engagement leaf components return the refreshed detail — adopt it wholesale. */
  onEngagementChanged(detail: IssueDetail): void {
    this.issue.set(detail);
  }

  /** Reporter toggles whether the issue is shown publicly. */
  toggleVisibility(i: IssueDetail): void {
    if (this.busy()) return;
    this.run(this.api.setVisibility(i.id, i.isPublic === false));
  }

  submitOfficialReply(issueId: number): void {
    const body = this.officialReplyBody.trim();
    if (!body || this.officialReplyBusy()) return;
    this.officialReplyBusy.set(true);
    this.officialReplyError.set('');
    this.officialApi.reply(issueId, body).subscribe({
      next: () => {
        this.officialReplyBody = '';
        this.officialReplyBusy.set(false);
        this.loadUpdates(issueId);
      },
      error: (e) => {
        this.officialReplyError.set(e?.error?.error ?? this.i18n.t('Could not post your reply. You may not be assigned to this issue.'));
        this.officialReplyBusy.set(false);
      }
    });
  }

  submitRepReply(issueId: number): void {
    const body = this.repReplyBody.trim();
    if (!body || this.repReplyBusy()) return;
    this.repReplyBusy.set(true);
    this.repReplyError.set('');
    this.repApi.reply(issueId, body).subscribe({
      next: () => {
        this.repReplyBody = '';
        this.repReplyBusy.set(false);
        this.loadUpdates(issueId);
      },
      error: (e) => {
        this.repReplyError.set(e?.error?.error ?? this.i18n.t('Could not post your reply. This issue may not be in your constituency.'));
        this.repReplyBusy.set(false);
      }
    });
  }

  /** Human-readable label for a police status value (citizen-visible read-only track). */
  policeStatusLabel(status: string): string {
    const labels: Record<string, string> = {
      acknowledged: 'Acknowledged',
      in_progress: 'Under investigation',
      action_taken: 'Action recorded',
      resolved: 'Resolved by police',
    };
    return labels[status] ?? status;
  }

  submitUpdate(issueId: number): void {
    const body = this.updateBody.trim();
    const photo = this.updatePhoto.trim();
    if (!(body || photo) || this.updateBusy()) return;
    this.updateBusy.set(true);
    this.updateError.set('');
    this.api.addUpdate(issueId, body, photo || undefined).subscribe({
      next: () => {
        this.updateBody = '';
        this.updatePhoto = '';
        this.updateBusy.set(false);
        // The reporter's answer can clear "needs details" and make the report public.
        if (this.issue()?.needsDetails) this.loadIssue(issueId);
        else this.loadUpdates(issueId);
      },
      error: (e) => {
        this.updateError.set(e?.error?.error ?? this.i18n.t('Could not post update. Please try again.'));
        this.updateBusy.set(false);
      }
    });
  }

  pct(n: number): number {
    return Math.min(100, Math.round((n / this.threshold) * 100));
  }

  reportLabel(i: IssueDetail): string {
    return { pending: 'Pending', verified: 'Verified', disputed: 'Disputed' }[i.reportStatus];
  }
  reportColor(i: IssueDetail): string {
    return {
      pending: 'var(--status-pending-fg)',
      verified: 'var(--status-reported-fg)',
      disputed: 'var(--status-critical-fg)'
    }[i.reportStatus];
  }
  fixLabel(i: IssueDetail): string {
    return { none: '', pending: 'Verifying', verified: 'Verified fixed', disputed: 'Fix disputed' }[i.fixStatus];
  }
  fixColor(i: IssueDetail): string {
    return {
      none: 'var(--text-muted)',
      pending: 'var(--status-pending-fg)',
      verified: 'var(--status-resolved-fg)',
      disputed: 'var(--status-disputed-fg)'
    }[i.fixStatus];
  }

  /** Confirm/dispute toggle: clicking your current vote withdraws it. */
  toggle(gate: VoteGate, value: VoteValue): void {
    const i = this.issue();
    if (!i || this.busy()) return;
    const current = gate === 'report' ? i.myReportVote : i.myFixVote;
    const req = current === value ? this.api.retractVote(i.id, gate) : this.api.vote(i.id, gate, value);
    this.run(req);
  }

  markFixed(): void {
    const i = this.issue();
    if (!i || this.busy()) return;
    this.run(this.api.markFixed(i.id, { note: this.fixNote.trim() || undefined, photoUrl: this.fixPhoto.trim() || undefined }));
  }

  private run(req: Observable<IssueDetail>): void {
    this.busy.set(true);
    this.error.set('');
    req.subscribe({
      next: (d) => {
        this.issue.set(d);
        this.fixNote = '';
        this.fixPhoto = '';
        this.busy.set(false);
      },
      error: (e) => {
        this.error.set(e?.error?.error ?? this.i18n.t('Could not record your action. Please try again.'));
        this.busy.set(false);
      }
    });
  }

  /** Admin: post the reply as NammaTN, then reload the thread. */
  submitPlatformReply(issueId: number): void {
    const body = this.platformReplyBody.trim();
    if (!body || this.platformReplyBusy()) return;
    this.platformReplyBusy.set(true);
    this.platformReplyError.set('');
    this.api.platformReply(issueId, body).subscribe({
      next: () => {
        this.platformReplyBody = '';
        this.platformReplyBusy.set(false);
        this.loadUpdates(issueId);
      },
      error: (e) => {
        this.platformReplyError.set(e?.error?.error ?? this.i18n.t('Could not post the reply. Please try again.'));
        this.platformReplyBusy.set(false);
      }
    });
  }

  /** Admin: hide + lock (after confirming), or make public + unlock. */
  async adminVisibility(i: IssueDetail): Promise<void> {
    if (this.busy()) return;
    const publish = i.isPublic === false;
    const ok = await this.confirm.ask({
      title: publish ? this.i18n.t('Make this report public?') : this.i18n.t('Hide this report from the public?'),
      message: publish
        ? this.i18n.t('Everyone will see it again, and the reporter can change its visibility.')
        : this.i18n.t('Only the reporter and admins will see it, and the reporter will not be able to make it public.'),
      confirmLabel: publish ? this.i18n.t('Make public') : this.i18n.t('Hide and lock'),
    });
    if (ok) this.run(this.api.adminSetVisibility(i.id, publish));
  }

  /** Admin delete: the destructive helm alert-dialog (ConfirmService), then delete. */
  async confirmDelete(id: number): Promise<void> {
    const ok = await this.confirm.ask({
      title: this.i18n.t('Delete issue'),
      message: `${this.i18n.t('Permanently delete')} #${id} ${this.i18n.t('and all its votes?')}`,
      confirmLabel: this.i18n.t('Yes, delete'),
      destructive: true,
    });
    if (ok) this.deleteIssue(id);
  }

  deleteIssue(id: number): void {
    this.deleting.set(true);
    this.deleteError.set('');
    this.api.delete(id).subscribe({
      next: () => void this.router.navigateByUrl(this.backLink()),
      error: (e) => {
        this.deleting.set(false);
        this.deleteError.set(e?.error?.error ?? this.i18n.t('Could not delete the issue. Please try again.'));
      }
    });
  }

  formatDate(iso?: string): string {
    if (!iso) return '';
    const d = new Date(iso);
    return isNaN(d.getTime()) ? '' : d.toLocaleString();
  }

  escalation(categorySlug?: string): EscalationInfo | null {
    if (!categorySlug) return null;
    return ESCALATION[categorySlug] ?? null;
  }

  formatMoney(amount: number): string {
    if (amount >= 10000000) return `${(amount / 10000000).toFixed(1)} Cr`;
    if (amount >= 100000) return `${(amount / 100000).toFixed(1)} L`;
    if (amount >= 1000) return `${(amount / 1000).toFixed(1)}K`;
    return amount.toLocaleString('en-IN');
  }
}

/** Local-body name without generic words, so "Chennai" matches "Greater Chennai Corporation". */
function localBodyKey(name: string): string {
  return name.toLowerCase()
    .replace(/\b(greater|city|municipal|corporation|municipality|town|panchayat|council|the|of)\b/g, '')
    .replace(/[^a-z0-9]/g, '');
}
