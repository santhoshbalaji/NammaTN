import { NgTemplateOutlet } from '@angular/common';
import { Component, OnInit, computed, inject, signal, viewChild, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { Observable, catchError, forkJoin, of } from 'rxjs';
import { AuthService } from '../../core/auth/auth.service';
import { UploadService } from '../../core/upload/upload.service';
import {
  IssueDetail,
  IssuePoint,
  IssueUpdate,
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
  LucideArrowDown, LucideArrowLeft, LucideArrowUpRight, LucideUser, LucideMapPin, LucidePhone, LucideTag,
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
import { displayCase } from '../../ui/display-text';
import { InputDirective } from '../../ui/input.directive';
import { NoticeComponent } from '../../ui/notice.component';
import { SelectDirective } from '../../ui/select.directive';
import { IssueStatusBadgeComponent } from '../../shared/issues/issue-status-badge.component';

import { IssueXTrackerComponent } from '../../shared/issues/issue-x-tracker.component';
import { IssueAuthorityComponent } from '../../shared/issues/issue-authority.component';
import { injectIssueI18n } from '../../shared/issues/issue-report.i18n';
import { IssueVerificationComponent } from '../../shared/issues/issue-verification.component';
import { PanelComponent } from '../../ui/panel.component';
import { XRecipient } from '../../core/social/social.service';
import { LiveContactSet, LiveContactsService } from '../../core/live-contacts/live-contacts.service';
import { LiveContactComponent, LiveSourceComponent } from '../../shared/live-contacts/live-contacts.component';

@Component({
  selector: 'app-issue-detail',
  imports: [
    NgTemplateOutlet, RouterLink, FormsModule, LucideDynamicIcon,
    LucideArrowDown, LucideArrowLeft, LucideArrowUpRight, LucideCamera, LucideLandmark, LucideMapPin, LucidePhone, LucideSiren, LucideTrash2, LucideUser,
    HlmBadge, HlmButton, HlmCard, HlmSpinner, HlmTextarea, AsyncComponent, BreadcrumbComponent, InputDirective, NoticeComponent, PanelComponent, SelectDirective,
    IssuesMapComponent, IssueStatusBadgeComponent, IssueVerificationComponent, IssueAuthorityComponent, IssueXTrackerComponent, LiveContactComponent, LiveSourceComponent,
    FollowButtonComponent, ShareButtonComponent, SafetyHelplineBannerComponent, DuplicateSuggestionsComponent, ReportContentButtonComponent,
  ],
  providers: [provideLucideIcons(
    LucideConstruction, LucideLightbulb, LucideDroplets, LucideZap, LucideWaves,
    LucideRoute, LucideTrafficCone, LucideDam, LucideCloudRain, LucideBuilding2, LucideAnchor,
    LucideTrash2, LucideHeartPulse, LucideBus, LucideShoppingCart, LucideBookOpen,
    LucideLandPlot, LucideLeaf, LucideTriangleAlert, LucideCircleEllipsis, LucideTag,
    LucideShieldAlert, LucideDog, LucideFence, LucideSiren, LucideLandmark, LucideWrench
  )],
  template: `
    <div class="rp">
      @if (portalBase) {
        <a [routerLink]="backLink()" class="rp-back"><svg lucideArrowLeft class="h-4 w-4"></svg> {{ backLabel() }}</a>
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
        <article class="rp-grid">
          <!-- 1 · What and where -->
          <header class="rp-head">
            <div class="rp-badges">
              <app-issue-status-badge [status]="i.displayStatus" appearance="tint" />
              <span hlmBadge variant="outline" class="rp-sev">
                <span class="rp-bars" aria-hidden="true">@for (n of [1, 2, 3, 4]; track n) { <i [class.on]="n <= severityLevel(i.severity)"></i> }</span>
                {{ i18n.t(severityMeta(i.severity).label) }} {{ i18n.t('severity') }}</span>
              @if (i.isPublic === false) { <span hlmBadge class="rp-hidden">{{ i18n.t('Hidden from public') }}</span> }
              <span class="rp-id">#{{ i.id }}</span>
            </div>
            <!-- Inside a staff portal the portal's brand title is the page's one
                 h1, so the record title is an h2 there (same look). -->
            @if (portalBase) { <h2 class="rp-title">{{ i.title }}</h2> } @else { <h1 class="rp-title">{{ i.title }}</h1> }
            <p class="rp-place"><svg lucideMapPin aria-hidden="true"></svg><span>{{ placeLine(i) || i18n.t('No location given.') }}</span></p>
            <p class="rp-by">
              @if (i.isReporter) {
                <span hlmBadge variant="brand" class="rp-you"><svg lucideUser class="h-3.5 w-3.5" aria-hidden="true"></svg> {{ i18n.t('Reported by you') }}</span>
              } @else { {{ i18n.t('Reported by a citizen') }} }
              · <time [attr.datetime]="i.createdAt">{{ formatDate(i.createdAt) }}</time>
              @if (i.followerCount) { · {{ i.followerCount }} {{ i18n.t('following') }} }
            </p>
            @if (i.description) { <p class="rp-body">{{ i.description }}</p> }
            @if (i.photoUrl) { <img class="rp-photo" [src]="i.photoUrl" [alt]="i18n.t('Photo of the reported issue')" referrerpolicy="no-referrer" /> }

            <dl class="rp-facts">
              @if (i.categoryName) {
                <div><dt>{{ i18n.t('Category') }}</dt><dd><svg [lucideIcon]="catStyle(i.categorySlug).icon" aria-hidden="true"></svg>{{ i.categoryName }}</dd></div>
              }
              @for (row of attributeRows(i); track row.label) {
                <div [class.wide]="row.value.length > 40"><dt>{{ row.label }}</dt><dd>{{ row.value }}</dd></div>
              }
              @if (i.bribeAmountDemanded) { <div><dt>{{ i18n.t('Bribe demanded') }}</dt><dd class="rp-asked">₹{{ formatMoney(i.bribeAmountDemanded) }}</dd></div> }
              @if (i.bribeAmountPaid) { <div><dt>{{ i18n.t('Bribe paid') }}</dt><dd class="rp-paid">₹{{ formatMoney(i.bribeAmountPaid) }}</dd></div> }
              @if (i.bribePaymentMethod) { <div><dt>{{ i18n.t('Payment method') }}</dt><dd class="rp-method">{{ i.bribePaymentMethod }}</dd></div> }
              @if (accountabilityDepartmentSlug(i)) {
                <div class="wide">
                  <dt>{{ i18n.t('Relevant public authority') }} · {{ i18n.t('NammaTN classification') }}</dt>
                  <dd><a [routerLink]="[]" fragment="authority" queryParamsHandling="preserve" (click)="jumpToAuthority($event)">{{ accountabilityDepartmentName(i) }} <svg lucideArrowDown aria-hidden="true"></svg></a></dd>
                </div>
              }
            </dl>

            <div class="rp-actions">
              <app-follow-button [issueId]="i.id" [active]="!!i.isFollowing" (changed)="onEngagementChanged($event)" />
              <app-share-button [url]="'/issues/' + i.id" [title]="i.title" [text]="i18n.t('Civic issue on NammaTN:') + ' ' + i.title" [card]="buildShareCard(i)" />
              <!-- Public accountability on X: citizen-posted, official-tagged, escalating thread (opens a dialog). -->
              @if (!portalBase) {
                <app-issue-x-tracker [issueId]="i.id" [card]="buildShareCard(i)" (authorities)="xAuthorities.set($event)" />
              }
              <app-report-content-button targetType="issue" [targetId]="i.id" [returnUrl]="'/issues/' + i.id" />
            </div>
            @if (i.isReporter) {
              <div class="rp-own">
                @if (i.visibilityLocked) {
                  <span>{{ i18n.t('Kept private by NammaTN') }}</span>
                } @else {
                  <button hlmBtn variant="outline" type="button" (click)="toggleVisibility(i)" [disabled]="busy()">
                    {{ i.isPublic === false ? i18n.t('Make public') : i18n.t('Hide from public') }}
                  </button>
                }
              </div>
            }
            @if (error()) { <p class="rp-err" role="alert">{{ error() }}</p> }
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

          <!-- 2 · The two things that can change. Confidential (women-safety)
               reports skip community voting. -->
          @if (i.categorySlug === 'women-safety') {
            <app-safety-helpline-banner />
            <ui-panel [title]="i18n.t('Confidential report')" [level]="level">
              <p class="rp-muted">{{ i18n.t('Community verification is disabled for safety reports — they are handled confidentially.') }} {{ i18n.t('In immediate danger, call') }} <a class="rp-link" href="tel:112">112</a>.</p>
            </ui-panel>
          } @else {
            <app-issue-verification [issue]="i" [level]="level" (changed)="issue.set($event)" />
          }

          @if (i.policeStatus) {
            <ui-panel class="rp-police" [title]="i18n.t('Police status')" [level]="level" [description]="i18n.t('Official track — recorded by TN Police, separate from community verification above.')">
              <p class="rp-track">
                <strong>{{ i18n.t(policeStatusLabel(i.policeStatus)) }}</strong>
                @if (i.policeFirRef) { <span>{{ i18n.t('FIR/CSR') }}: <b>{{ i.policeFirRef }}</b></span> }
                @if (i.policeStatusAt) { <span>{{ formatDate(i.policeStatusAt) }}</span> }
              </p>
            </ui-panel>
          }

          <!-- Safety and bribery reports: who to call comes before everything else. -->
          @if (contactsFirst(i)) { <ng-container [ngTemplateOutlet]="contacts" /> }

          <!-- Location: beside the header when there is room, here on phones. -->
          <section hlmCard class="rp-loc" aria-labelledby="rp-loc-h">
            @if (mapPoints().length) {
              <div class="rp-map"><app-issues-map [points]="mapPoints()" [compact]="true" [focus]="true" /></div>
            }
            <div class="rp-locbody">
              @if (portalBase) { <h3 id="rp-loc-h">{{ i18n.t('Location') }}</h3> } @else { <h2 id="rp-loc-h">{{ i18n.t('Location') }}</h2> }
              <dl class="rp-spots">
                @if (i.wardName) { <div><dt>{{ i18n.t('Ward') }}</dt><dd>{{ wardLine(i) }}</dd></div> }
                @if (i.villageName && !i.wardName) { <div><dt>{{ i18n.t('Village') }}</dt><dd>{{ i.villageName }}</dd></div> }
                @if (i.talukName) { <div><dt>{{ i18n.t('Taluk') }}</dt><dd>{{ i.talukName }}</dd></div> }
                @if (i.districtName) { <div><dt>{{ i18n.t('District') }}</dt><dd>{{ i.districtName }}</dd></div> }
              </dl>
              @if (i.locationText) { <p>{{ i.locationText }}</p> }
              @if (!i.districtName && !i.locationText) { <p>{{ i18n.t('No location given.') }}</p> }
              @if (mapPoints().length && i.approximate) { <p class="rp-approx"><span aria-hidden="true">~</span>{{ i18n.t('Approximate: the pin marks the constituency only.') }}</p> }
            </div>
          </section>

          <!-- 3 · Who is responsible -->
          <app-issue-authority id="authority" tabindex="-1" class="rp-auth" [issue]="i" [level]="level" [x]="xAuthorities()" [collector]="collectorName()"
            [assembly]="assemblyRecord()" [ministers]="portfolioMinisters()" [loading]="publicRecordsLoading()" [records]="!portalBase"
            [canTag]="!!xTracker()?.state()?.draft" (tag)="xTracker()?.openComposer()">
            @if (canReassign(i)) {
              <div reassign class="rp-reassign">
                @if (!reassigning()) {
                  <button hlmBtn variant="link" size="sm" type="button" class="rp-linkbtn" (click)="startReassign(i)">{{ i18n.t('Change classification') }}</button>
                } @else {
                  <select hlmSelect [(ngModel)]="newDeptSlug" name="reassignDept" [attr.aria-label]="i18n.t('Change classification')">
                    <option value="">{{ i18n.t('— Select department —') }}</option>
                    @for (d of departments(); track d.id) { <option [value]="d.id">{{ d.name }}</option> }
                  </select>
                  <div class="rp-row">
                    <button hlmBtn size="sm" type="button" (click)="doReassign(i)" [disabled]="busy() || !newDeptSlug">{{ i18n.t('Save') }}</button>
                    <button hlmBtn variant="ghost" size="sm" type="button" (click)="reassigning.set(false)">{{ i18n.t('Cancel') }}</button>
                  </div>
                  @if (reassignError()) { <p class="rp-err" role="alert">{{ reassignError() }}</p> }
                }
              </div>
            }
          </app-issue-authority>

          <!-- 4 · What has happened since -->
          <ui-panel class="rp-updates" [title]="i18n.t('Updates')" [level]="level" [count]="updates().length || null"
            [description]="!updatesLoading() && !updates().length ? i18n.t('No updates yet.') : ''">
            <ng-container actions>
              @if (!auth.isAuthenticated()) {
                <a hlmBtn variant="outline" routerLink="/login" [queryParams]="{ returnUrl: '/issues/' + i.id }">{{ i18n.t('Sign in to add an update') }}</a>
              } @else if (!composerOpen(i)) {
                <button hlmBtn variant="outline" type="button" (click)="composing.set(true)">{{ i18n.t('Add an update') }}</button>
              }
            </ng-container>
            @if (updatesLoading()) {
              <ui-async state="loading" [skeletonRows]="2" />
            } @else if (updates().length) {
              <ul class="rp-thread">
                @for (u of updates(); track u.id) {
                  <li [class.official]="u.isOfficial" [class.police]="u.updateType === 'police_action' || u.officialKind === 'police'">
                    <div class="rp-meta">
                      <span class="rp-author">{{ u.displayName }}</span>
                      @if (u.isOfficial && u.officialKind === 'platform') {
                        <span hlmBadge class="rp-tagb gov">{{ i18n.t('NammaTN team') }}</span>
                      } @else if (u.isOfficial && u.officialKind === 'mla') {
                        <span hlmBadge class="rp-tagb mla"><svg lucideLandmark></svg> MLA@if (u.officialLabel) { · {{ u.officialLabel }} }</span>
                      } @else if (u.isOfficial && u.officialKind === 'mp') {
                        <span hlmBadge class="rp-tagb mp"><svg lucideLandmark></svg> MP@if (u.officialLabel) { · {{ u.officialLabel }} }</span>
                      } @else if (u.isOfficial && u.officialKind === 'police' || u.updateType === 'police_action') {
                        <span hlmBadge class="rp-tagb pol"><svg lucideSiren></svg> {{ i18n.t('TN Police') }}@if (u.officialLabel) { · {{ u.officialLabel }} }</span>
                      } @else if (u.isOfficial) {
                        <span hlmBadge class="rp-tagb gov"><svg lucideLandmark></svg> {{ i18n.t('Government') }}@if (u.officialDept) { · {{ u.officialDept }} }</span>
                      } @else if (u.updateType === 'fix_evidence') {
                        <span hlmBadge variant="brand" class="rp-tagb">{{ i18n.t('Fix evidence') }}</span>
                      }
                      <span class="rp-time">{{ formatDate(u.createdAt) }}</span>
                    </div>
                    <p class="rp-text">{{ u.body }}</p>
                    @if (u.photoUrl) { <img class="rp-photo small" [src]="u.photoUrl" [alt]="i18n.t('Update photo')" referrerpolicy="no-referrer" /> }
                  </li>
                }
              </ul>
            }

            @if (auth.isAuthenticated() && composerOpen(i)) {
              <div class="rp-form">
                @if (updateError()) { <p class="rp-err" role="alert">{{ updateError() }}</p> }
                <textarea hlmTextarea [(ngModel)]="updateBody" rows="3" maxlength="2000" [placeholder]="i18n.t('Add an update or note…')" [attr.aria-label]="i18n.t('Add an update or note…')"></textarea>
                @if (updatePhoto) {
                  <div class="rp-attached">
                    <img [src]="updatePhoto" alt="" />
                    <button hlmBtn variant="link" size="xs" type="button" (click)="updatePhoto = ''">{{ i18n.t('Remove') }}</button>
                  </div>
                }
                @if (photoError()) { <p class="rp-err" role="alert">{{ photoError() }}</p> }
                <div class="rp-row">
                  <button hlmBtn type="button" (click)="submitUpdate(i.id)" [disabled]="updateBusy() || !(updateBody.trim() || updatePhoto)">
                    {{ updateBusy() ? i18n.t('Posting…') : i18n.t('Post update') }}
                  </button>
                  @if (!updatePhoto) {
                    <button hlmBtn variant="outline" type="button" (click)="updPhotoInput.click()" [disabled]="updUploading()">
                      @if (updUploading()) { <hlm-spinner /> {{ i18n.t('Uploading photo…') }} } @else { <svg lucideCamera aria-hidden="true"></svg>{{ i18n.t('Add a photo') }} }
                    </button>
                  }
                </div>
                <input hlmInput #updPhotoInput type="file" accept="image/jpeg,image/png,image/webp,image/gif" class="rp-file" (change)="onPhotoPicked($event)" />
              </div>
            }

            @if (auth.hasRole('official')) {
              <div class="rp-form rp-form--gov">
                <p class="rp-formh"><svg lucideLandmark class="h-4 w-4" aria-hidden="true"></svg> {{ i18n.t('Respond as government') }}</p>
                @if (officialReplyError()) { <p class="rp-err" role="alert">{{ officialReplyError() }}</p> }
                <textarea hlmTextarea [(ngModel)]="officialReplyBody" rows="3" maxlength="5000" [placeholder]="i18n.t('Official response to this issue…')" [attr.aria-label]="i18n.t('Respond as government')"></textarea>
                <div class="rp-row"><button hlmBtn type="button" (click)="submitOfficialReply(i.id)" [disabled]="officialReplyBusy() || !officialReplyBody.trim()">
                  {{ officialReplyBusy() ? i18n.t('Posting…') : i18n.t('Post official reply') }}
                </button></div>
                <p class="rp-hint">{{ i18n.t("Shown publicly, badged as a government response. Posting does not change the issue's verification status.") }}</p>
              </div>
            }

            @if (auth.hasRole('representative')) {
              <div class="rp-form rp-form--rep">
                <p class="rp-formh"><svg lucideLandmark class="h-4 w-4" aria-hidden="true"></svg> {{ i18n.t('Respond as the elected representative') }}</p>
                @if (repReplyError()) { <p class="rp-err" role="alert">{{ repReplyError() }}</p> }
                <textarea hlmTextarea [(ngModel)]="repReplyBody" rows="3" maxlength="5000" [placeholder]="i18n.t('Your response to your constituents…')" [attr.aria-label]="i18n.t('Respond as the elected representative')"></textarea>
                <div class="rp-row"><button hlmBtn type="button" (click)="submitRepReply(i.id)" [disabled]="repReplyBusy() || !repReplyBody.trim()">
                  {{ repReplyBusy() ? i18n.t('Posting…') : i18n.t('Post reply') }}
                </button></div>
                <p class="rp-hint">{{ i18n.t('Shown publicly, badged as MLA / MP. Only works for issues in your constituency; does not change verification status.') }}</p>
              </div>
            }
          </ui-panel>

          <!-- 5 · Contacts and commitments -->
          @if (!contactsFirst(i)) { <ng-container [ngTemplateOutlet]="contacts" /> }

          @if (i.relatedCommitments?.length) {
            <ui-panel [title]="i18n.t('Government Commitments')" [level]="level" [description]="i18n.t('This government commitment addresses issues in this category.')">
              <ul class="rp-commits">
                @for (c of i.relatedCommitments!; track c.id) {
                  <li>
                    <p><strong>{{ c.title }}</strong> @if (c.status) { <span hlmBadge variant="outline" class="rp-civic">{{ i18n.t(c.status) }}</span> }</p>
                    @if (c.departmentSlug) {
                      <a class="rp-link" [routerLink]="['/departments', c.departmentSlug]">{{ deptName(c.departmentSlug) }} <svg lucideArrowUpRight aria-hidden="true"></svg></a>
                    }
                  </li>
                }
              </ul>
            </ui-panel>
          }

          <!-- 6 · Admin only -->
          @if (auth.hasRole('admin')) {
            <ui-panel [title]="i18n.t('Staff tools')" [level]="level">
              <div class="rp-form rp-form--gov">
                <p class="rp-formh">{{ i18n.t('Reply as NammaTN') }}</p>
                @if (platformReplyError()) { <p class="rp-err" role="alert">{{ platformReplyError() }}</p> }
                <textarea hlmTextarea [(ngModel)]="platformReplyBody" rows="4" maxlength="5000" [placeholder]="i18n.t('Reply from the NammaTN team…')" [attr.aria-label]="i18n.t('Reply as NammaTN')"></textarea>
                <div class="rp-row"><button hlmBtn type="button" (click)="submitPlatformReply(i.id)" [disabled]="platformReplyBusy() || !platformReplyBody.trim()">
                  {{ platformReplyBusy() ? i18n.t('Posting…') : i18n.t('Post as NammaTN') }}
                </button></div>
                <p class="rp-hint">{{ i18n.t('For questions about NammaTN itself, such as wrong details we showed. Shown as NammaTN, not as the government; the reporter is notified.') }}</p>
              </div>
              <div class="rp-row">
                <button hlmBtn variant="outline" type="button" (click)="adminVisibility(i)" [disabled]="busy()">
                  {{ i.isPublic === false ? i18n.t('Make public and unlock') : i18n.t('Hide from public and lock') }}
                </button>
                @if (i.photoUrl || i.photoHidden) {
                  <button hlmBtn variant="outline" type="button" (click)="adminPhoto(i)" [disabled]="busy()">
                    {{ i.photoHidden ? i18n.t('Put the photo back') : i18n.t('Hide only the photo') }}
                  </button>
                }
                <button hlmBtn variant="outline" type="button" class="rp-delete" (click)="confirmDelete(i.id)" [disabled]="deleting()">
                  <svg lucideTrash2 aria-hidden="true"></svg>{{ deleting() ? i18n.t('Deleting…') : i18n.t('Delete issue') }}
                </button>
              </div>
              @if (i.isPublic === false && i.visibilityLocked) { <p class="rp-hint">{{ i18n.t('Only the reporter and admins can see this report; the reporter cannot make it public.') }}</p> }
              @if (deleteError()) { <p class="rp-err" role="alert">{{ deleteError() }}</p> }
            </ui-panel>
          }

          <!-- The category's curated helpline and, for safety categories, the
               district's police leadership (with its live contact). -->
          <ng-template #contacts>
            @if (escalation(i.categorySlug) || policeHead()) {
              <ui-panel class="rp-contacts" [class.rp-dvac]="i.categorySlug === 'corruption-bribery'" [title]="i18n.t('Official contacts')" [level]="level">
                @if (escalation(i.categorySlug); as esc) {
                  <div class="rp-call">
                    <div><p class="rp-callt">{{ esc.title }}</p>@if (esc.note) { <p class="rp-hint">{{ esc.note }}</p> }</div>
                    <div class="rp-row">
                      @for (p of esc.phones ?? (esc.phone ? [esc.phone] : []); track p) {
                        <a hlmBtn variant="outline" class="rp-tel" [href]="'tel:' + p"><svg lucidePhone aria-hidden="true"></svg>{{ p }}</a>
                      }
                    </div>
                  </div>
                }
                @if (policeHead(); as head) {
                  <div class="rp-sp">
                    <p class="rp-hint">{{ i18n.t('District police leadership') }}@if (i.districtName) { — {{ i.districtName }} }</p>
                    <p class="rp-callt">{{ displayCase(head.designation) }} · {{ head.name }}</p>
                    <app-live-contact [set]="policeContacts()" [name]="head.name" [designation]="head.designation" />
                    <app-live-source [set]="policeContacts()" />
                  </div>
                }
              </ui-panel>
            }
          </ng-template>
        </article>
      }
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      :host { display: block; }
      .rp { container-type: inline-size; display: flex; flex-direction: column; gap: var(--ds-space-md); }
      p, dl, dd, ul { margin: 0; padding: 0; }
      ul { list-style: none; }
      .rp-back { display: inline-flex; align-items: center; gap: 0.4rem; color: var(--text-brand); font-weight: 500; text-decoration: none; }
      .rp-grid { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--ds-space-md); }
      .rp-grid > * { min-width: 0; }
      app-issue-authority { scroll-margin-top: 5rem; }
      app-issue-authority:focus { outline: none; }

      /* 1 · What and where */
      .rp-head { display: flex; flex-direction: column; }
      .rp-badges { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-xs); }
      .rp-sev { gap: 0.35rem; }
      .rp-bars { display: inline-flex; align-items: flex-end; gap: 2px; height: 0.7rem; }
      .rp-bars i { width: 2.5px; height: 30%; border-radius: 1px; background: currentColor; opacity: 0.22; }
      .rp-bars i:nth-child(2) { height: 53%; } .rp-bars i:nth-child(3) { height: 77%; } .rp-bars i:nth-child(4) { height: 100%; }
      .rp-bars i.on { opacity: 1; }
      .rp-hidden { background: var(--stone-700); color: var(--text-inverse); }
      .rp-id { margin-left: auto; font-size: var(--ds-text-meta); font-variant-numeric: tabular-nums; color: var(--text-secondary); }
      .rp-title { margin: var(--ds-space-sm) 0 0; font-size: var(--ds-text-page-title); font-weight: var(--ds-text-headline-weight); line-height: 1.3; letter-spacing: -0.01em; color: var(--text-primary); overflow-wrap: anywhere; text-wrap: pretty; }
      .rp-place { display: flex; align-items: flex-start; gap: var(--ds-space-xs); margin-top: var(--ds-space-xs); font-size: var(--ds-text-card-title); font-weight: 600; line-height: 1.4; color: var(--text-primary); overflow-wrap: anywhere; }
      .rp-place svg { width: 1rem; height: 1rem; flex-shrink: 0; margin-top: 0.2rem; color: var(--brand); }
      .rp-by { margin-top: var(--ds-space-2xs); font-size: var(--ds-text-body); color: var(--text-secondary); }
      .rp-you { vertical-align: middle; }
      .rp-body { margin-top: var(--ds-space-md); font-size: var(--ds-text-body); line-height: 1.6; white-space: pre-line; overflow-wrap: anywhere; color: var(--text-primary); max-width: 75ch; }
      .rp-photo { align-self: flex-start; max-width: 100%; max-height: 26rem; margin-top: var(--ds-space-md); border: 1px solid var(--border-default); border-radius: var(--ds-radius-lg); }
      .rp-photo.small { max-height: 14rem; margin-top: var(--ds-space-xs); border-radius: var(--ds-radius-md); }
      .rp-facts { display: grid; grid-template-columns: repeat(auto-fit, minmax(9rem, 1fr)); gap: var(--ds-space-sm) var(--ds-space-lg); margin-top: var(--ds-space-md); padding: var(--ds-space-sm) 0; border-block: 1px solid var(--border-default); }
      .rp-facts:empty { display: none; }
      .rp-facts .wide { grid-column: 1 / -1; }
      dt { font-size: var(--ds-text-micro); font-weight: 600; line-height: 1.5; color: var(--text-secondary); }
      dd { font-size: var(--ds-text-body); font-weight: 600; line-height: 1.45; color: var(--text-primary); overflow-wrap: anywhere; }
      .rp-facts dd svg { display: inline; width: 1rem; height: 1rem; margin-right: 0.35rem; vertical-align: -0.15em; color: var(--text-civic); }
      .rp-facts dd a { display: inline-block; color: var(--text-brand); text-decoration: none; }
      .rp-facts dd a:hover, .rp-link:hover { text-decoration: underline; }
      .rp-facts dd a svg { width: 0.875rem; height: 0.875rem; margin: 0; color: inherit; }
      .rp-asked { color: var(--status-pending-fg); }
      .rp-paid { color: var(--status-critical-fg); }
      .rp-method { text-transform: capitalize; }

      /* One four-part bar on phones, buttons in a row from 40rem. The buttons
         belong to their own components, hence ::ng-deep. */
      .rp-actions { display: grid; grid-auto-flow: column; grid-auto-columns: minmax(min-content, 1fr); margin-top: var(--ds-space-md); border: 1px solid var(--border-default); border-radius: var(--ds-radius-md); background: var(--surface-card); }
      .rp-actions > * { display: flex; align-items: center; justify-content: center; font-size: var(--ds-text-micro); text-align: center; }
      .rp-actions > * + * { border-left: 1px solid var(--border-soft); }
      .rp-actions > app-issue-x-tracker:not(:has(.x-btn)) { display: none; }
      .rp-actions ::ng-deep :is(.eng-btn, .share-btn, .x-btn, .rc-btn) {
        flex-direction: column; gap: 0.25rem; width: 100%; height: 100%; min-height: 3.75rem; padding: 0.5rem 0.2rem; border: 0; border-radius: var(--ds-radius-md);
        background: none; font-size: var(--ds-text-micro); line-height: 1.3; white-space: normal; color: var(--text-primary);
      }
      .rp-actions ::ng-deep .eng-btn.active { color: var(--text-brand); }
      .rp-own { display: flex; margin-top: var(--ds-space-xs); font-size: var(--ds-text-label); color: var(--text-secondary); }

      /* Location: the map is flush with the card's top. */
      .rp-loc { display: flex; flex-direction: column; gap: 0; padding: 0; overflow: hidden; border-radius: var(--ds-radius-lg); box-shadow: var(--ds-shadow-xs); }
      .rp-map { position: relative; flex: 1 1 15rem; min-height: 15rem; }
      .rp-map app-issues-map { position: absolute; inset: 0; }
      .rp-map ::ng-deep ui-map-frame[data-size='compact'] { height: 100%; min-height: 0; }
      .rp-map ::ng-deep .umap { border: 0; border-radius: 0; box-shadow: none; }
      .rp-locbody { display: flex; flex-wrap: wrap; justify-content: space-between; gap: var(--ds-space-2xs) var(--ds-space-lg); padding: var(--ds-space-sm) var(--ds-space-md) var(--ds-space-md); border-top: 1px solid var(--border-soft); font-size: var(--ds-text-meta); color: var(--text-secondary); }
      .rp-locbody :is(h2, h3) { margin: 0; font-size: var(--ds-text-card-title); font-weight: var(--ds-text-card-title-weight); color: var(--text-primary); }
      .rp-locbody > p { flex-basis: 100%; overflow-wrap: anywhere; }
      .rp-spots { display: flex; flex-wrap: wrap; gap: var(--ds-space-2xs) var(--ds-space-lg); }
      .rp-approx span { display: inline-grid; place-items: center; width: 1.05rem; height: 1.05rem; margin-right: 0.4rem; border: 1.5px dashed var(--text-secondary); border-radius: 4px; font-weight: 700; line-height: 1; }

      /* Panels */
      .rp-muted { font-size: var(--ds-text-body); color: var(--text-secondary); }
      .rp-hint { font-size: var(--ds-text-meta); line-height: 1.45; color: var(--text-secondary); }
      .rp-err { font-size: var(--ds-text-label); font-weight: 600; color: var(--status-critical-fg); }
      .rp-link { color: var(--text-brand); font-weight: 600; text-decoration: none; }
      .rp-link svg { display: inline; width: 0.8rem; height: 0.8rem; vertical-align: -0.1em; }
      .rp-row { display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); }
      .rp-row svg { width: 1rem; height: 1rem; }
      .rp-row [hlmBtn], .rp-updates a[hlmBtn], .rp-updates button[hlmBtn], .rp-own [hlmBtn] { min-height: 2.75rem; }
      .rp-track { display: flex; flex-wrap: wrap; align-items: baseline; gap: var(--ds-space-2xs) var(--ds-space-md); font-size: var(--ds-text-label); color: var(--text-secondary); }
      .rp-track strong { font-size: var(--ds-text-card-title); font-weight: 700; color: var(--text-primary); }
      .rp-track b { font-weight: 600; color: var(--text-primary); }
      .rp-call { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--ds-space-xs) var(--ds-space-lg); }
      .rp-call > :first-child { flex: 1 1 12rem; }
      .rp-callt { font-size: var(--ds-text-body); font-weight: 650; color: var(--text-primary); }
      .rp-tel { font-weight: 700; font-variant-numeric: tabular-nums; }
      .rp-tel svg { width: 1rem; height: 1rem; color: var(--brand); }
      .rp-sp { display: grid; justify-items: start; gap: var(--ds-space-2xs); }
      .rp-call + .rp-sp { padding-top: var(--ds-space-sm); border-top: 1px solid var(--border-soft); }
      .rp-dvac ::ng-deep .ui-pn { border-color: var(--status-critical-border); background: var(--status-critical-bg); }
      .rp-commits { display: grid; gap: var(--ds-space-sm); font-size: var(--ds-text-body); }
      .rp-commits li + li { padding-top: var(--ds-space-sm); border-top: 1px solid var(--border-soft); }
      .rp-commits strong { font-weight: 650; color: var(--text-primary); }
      .rp-commits a { font-size: var(--ds-text-label); }
      .rp-civic { margin-left: var(--ds-space-2xs); border-color: var(--civic-tint); background: var(--civic-soft); color: var(--text-civic); text-transform: capitalize; }

      /* Updates thread */
      .rp-thread { display: grid; gap: var(--ds-space-xs); }
      .rp-thread li { padding: var(--ds-space-sm) var(--ds-space-md); border: 1px solid var(--border-default); border-radius: var(--ds-radius-md); }
      .rp-thread li.official { border-color: var(--border-brand); background: var(--brand-soft); }
      .rp-thread li.police { border-color: var(--civic-tint); background: var(--civic-soft); }
      .rp-meta { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-2xs) var(--ds-space-xs); margin-bottom: var(--ds-space-2xs); }
      .rp-author { font-size: var(--ds-text-body); font-weight: 600; color: var(--text-primary); }
      .rp-time { margin-left: auto; font-size: var(--ds-text-meta); color: var(--text-secondary); }
      .rp-text { font-size: var(--ds-text-body); line-height: 1.55; white-space: pre-line; overflow-wrap: anywhere; color: var(--text-primary); }
      .rp-tagb { height: auto; white-space: normal; }
      .rp-tagb svg { width: 0.875rem; height: 0.875rem; flex-shrink: 0; }
      .rp-tagb.gov { background: var(--brand-fill); color: var(--brand-fg); }
      .rp-tagb.mla, .rp-tagb.pol { background: var(--civic); color: var(--civic-fg); }
      .rp-tagb.mp { background: var(--status-verified-fg); color: var(--text-inverse); }

      /* Forms */
      .rp-form { display: grid; gap: var(--ds-space-xs); }
      .rp-form--gov, .rp-form--rep { padding: var(--ds-space-sm) var(--ds-space-md); border: 1px solid var(--border-default); border-radius: var(--ds-radius-md); background: var(--surface-muted); }
      .rp-formh { display: flex; align-items: center; gap: 0.4rem; font-size: var(--ds-text-body); font-weight: 700; color: var(--text-primary); }
      .rp-form textarea { background: var(--surface-card); }
      .rp-attached { display: flex; align-items: center; gap: var(--ds-space-xs); }
      .rp-attached img { width: 4rem; height: 4rem; object-fit: cover; border: 1px solid var(--border-default); border-radius: var(--ds-radius-sm); }
      .rp-file { display: none; }
      .rp-reassign { display: grid; justify-items: start; gap: var(--ds-space-xs); margin-top: var(--ds-space-2xs); }
      .rp-linkbtn { height: auto; min-height: 2rem; padding: 0; }
      .rp-delete { border-color: var(--status-critical-border); color: var(--status-critical-fg); }

      /* Smallest phones: long Tamil labels need two by two. */
      @container (max-width: 19rem) {
        .rp-actions { grid-auto-flow: row; grid-template-columns: repeat(2, minmax(0, 1fr)); }
        .rp-actions > * + * { border-left: 0; }
      }
      @container (min-width: 40rem) {
        .rp-title { font-size: var(--ds-text-headline); }
        .rp-actions { display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); border: 0; background: none; }
        .rp-actions > * { font-size: var(--ds-text-label); }
        .rp-actions > * + * { border-left: 0; }
        .rp-actions ::ng-deep :is(.eng-btn, .share-btn, .x-btn, .rc-btn) {
          flex-direction: row; gap: var(--ds-space-xs); width: auto; height: auto; min-height: 2.5rem; padding: 0.45rem 0.95rem; border: 1px solid var(--border-strong);
          border-radius: var(--ds-radius-sm); background: var(--surface-card); font-size: var(--ds-text-label); white-space: nowrap;
        }
        .rp-actions ::ng-deep .rc-btn { border-color: transparent; background: none; color: var(--text-secondary); }
        .rp-actions ::ng-deep :is(.eng-btn, .share-btn, .x-btn, .rc-btn):hover { background: var(--surface-hover); color: var(--text-primary); }
      }
      /* Location moves beside the header; every other band spans the page. */
      @container (min-width: 52rem) {
        .rp-grid { grid-template-columns: minmax(0, 1fr) minmax(20rem, 0.55fr); column-gap: var(--ds-space-xl); }
        .rp-grid > * { grid-column: 1 / -1; }
        .rp-grid > .rp-head { grid-area: 1 / 1; }
        .rp-grid > .rp-loc { grid-area: 1 / 2; max-height: 34rem; }
        .rp-grid > .rp-loc:not(:has(.rp-map)) { align-self: start; }
        .rp-actions { margin-top: auto; padding-top: var(--ds-space-md); }
        .rp-facts { display: flex; flex-wrap: wrap; gap: var(--ds-space-sm) var(--ds-space-2xl); }
        .rp-facts .wide:not(:nth-child(-n + 2)) { flex-basis: 100%; }
      }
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
  readonly i18n = injectIssueI18n();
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

  /** Section headings: the portal shell owns the h1 and the report title is its h2. */
  protected readonly level: 2 | 3 = this.portalBase ? 3 : 2;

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
  private readonly uploadSvc = inject(UploadService);
  readonly updUploading = signal(false);
  readonly photoError = signal('');

  /** Upload a picked photo through the presign + EXIF-strip pipeline and
   *  attach the public URL to the update form. */
  onPhotoPicked(event: Event): void {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    input.value = '';
    if (!file) return;
    const invalid = this.uploadSvc.validate(file);
    this.photoError.set(invalid || '');
    if (invalid) return;
    this.updUploading.set(true);
    this.uploadSvc.uploadPhoto(file).then(
      (url) => {
        this.updatePhoto = url;
        this.updUploading.set(false);
      },
      () => {
        this.updUploading.set(false);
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
  /** The update form is open (it opens by itself when the reporter is asked for details). */
  readonly composing = signal(false);
  composerOpen(i: IssueDetail): boolean {
    return this.composing() || (i.isReporter && !!i.needsDetails);
  }

  readonly displayStatusMeta = displayStatusMeta;
  readonly catStyle = issueCategoryStyle;
  readonly severityMeta = severityMeta;
  readonly displayCase = displayCase;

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

  /** Bars shown beside the severity word (1–4). */
  severityLevel(s: string): number {
    return Math.max(1, ['low', 'medium', 'high', 'critical'].indexOf(s) + 1);
  }

  /** "Ward 12 · Zone 3 · Tiruppur Corporation" */
  wardLine(i: IssueDetail): string {
    return [this.i18n.pick(i.wardName ?? '', i.wardNameLocal), i.wardZone, this.i18n.pick(i.wardBodyName ?? '', i.wardBodyNameLocal)].filter(Boolean).join(' · ');
  }

  /** The one-line place under the title, smallest area first. */
  placeLine(i: IssueDetail): string {
    const area = i.wardName ? this.wardLine(i) : i.villageName;
    return [area, i.talukName, i.districtName].filter(Boolean).join(', ') || i.locationText || '';
  }

  /** Safety and bribery reports show who to call before anything else. */
  contactsFirst(i: IssueDetail): boolean {
    return IssueDetailComponent.POLICE_ESCALATION.has(i.categorySlug ?? '');
  }

  /** The department in the header leads to its panel further down. */
  jumpToAuthority(event: Event): void {
    event.preventDefault();
    const el = document.getElementById('authority');
    el?.scrollIntoView({ behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth' });
    el?.focus({ preventScroll: true });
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
        this.composing.set(false);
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

  private run(req: Observable<IssueDetail>, then?: () => void): void {
    this.busy.set(true);
    this.error.set('');
    req.subscribe({
      next: (d) => {
        this.issue.set(d);
        this.busy.set(false);
        then?.();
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

  /** Admin: a photo that shows private details leaves public view, the report stays. */
  async adminPhoto(i: IssueDetail): Promise<void> {
    if (this.busy()) return;
    const hide = !i.photoHidden;
    const ok = await this.confirm.ask({
      title: hide ? this.i18n.t('Hide this photo from the public?') : this.i18n.t('Put the photo back?'),
      message: hide
        ? this.i18n.t('The report stays public. A note says the photo was hidden because it shows private details.')
        : this.i18n.t('Everyone will see the photo again.'),
      confirmLabel: hide ? this.i18n.t('Hide only the photo') : this.i18n.t('Put the photo back'),
    });
    if (ok) this.run(this.api.adminSetPhotoHidden(i.id, hide), () => this.loadUpdates(i.id));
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
    if (isNaN(d.getTime())) return '';
    return new Intl.DateTimeFormat(this.i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN', { dateStyle: 'medium', timeStyle: 'short' }).format(d);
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

