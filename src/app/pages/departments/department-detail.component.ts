import { DepartmentDeliveryComponent } from './department-delivery.component';
import { CM_HELPLINE_DEPARTMENT } from '../../core/departments/cm-helpline';
import { CmHelplineGuideComponent } from './cm-helpline-guide.component';
import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { switchMap } from 'rxjs';
import {
  LucideArrowLeft, LucideArrowRight, LucideCalendar, LucideCheck,
  LucideCheckCircle, LucideExternalLink, LucideFlag,
  LucideLink, LucideMapPin, LucideMegaphone,
  LucidePencil, LucidePlus, LucideTrash2,
  LucideDynamicIcon, LucideBuilding, LucideWallet, LucideHeart,
  LucideBookOpen, LucideSun, LucideZap, LucideSettings, LucideUsers, LucideCompass,
  provideLucideIcons
} from '@lucide/angular';
import { AuthService } from '../../core/auth/auth.service';
import { categoryStyle } from '../../core/departments/category-style';
import { Department, DepartmentWorkforce, OrgMember, ORG_LEVELS } from '../../core/departments/department.models';
import { DepartmentService } from '../../core/departments/department.service';
import { DepartmentOrgService, OrgMemberInput } from '../../core/departments/department-org.service';
import { DepartmentWorkforceComponent } from '../../shared/department-workforce/department-workforce.component';
import { MetaService } from '../../core/meta/meta.service';
import { cmHelplineMeta } from '../../core/meta/page-meta';
import { Issue, displayStatusMeta, severityMeta } from '../../core/issues/issue.models';
import { IssueService } from '../../core/issues/issue.service';
import {
  Achievement,
  Commitment,
  CommitmentStatus,
  COMMITMENT_KINDS,
  COMMITMENT_STATUSES,
  commitmentStatusMeta,
  DepartmentProgress
} from '../../core/progress/progress.models';
import { ProgressService } from '../../core/progress/progress.service';
import { AISOfficerService } from '../../core/ais-officers/ais-officer.service';
import { AISOfficer } from '../../core/ais-officers/ais-officer.models';
import { OfficerAssignment } from '../../core/ais-officers/officer-assignment.models';
import { OfficerPickerComponent } from '../../shared/officer-picker/officer-picker.component';
import { GovernmentService } from '../../core/government/government.service';
import { OrgTreeComponent, MapOfficerRequest, AddPostRequest } from '../../shared/org-tree/org-tree.component';
import { LiveContactSet, LiveContactsService } from '../../core/live-contacts/live-contacts.service';
import { LiveContactComponent } from '../../shared/live-contacts/live-contacts.component';
import { OfficialService } from '../../core/official/official.service';
import { OfficialAssignment } from '../../core/official/official.models';
import { HlmAvatarImports } from '@spartan-ng/helm/avatar';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmProgressImports } from '@spartan-ng/helm/progress';
import { HlmTextarea } from '@spartan-ng/helm/textarea';
import { IssueStatusBadgeComponent } from '../../shared/issues/issue-status-badge.component';
import { AsyncComponent } from '../../ui/async.component';
import { ComboboxComponent, ComboboxOption } from '../../ui/combobox.component';
import { ConfirmService } from '../../ui/confirm.service';
import { InputDirective } from '../../ui/input.directive';
import { ButtonComponent } from '../../ui/button.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { TabNavComponent } from '../../ui/dashboard/tab-nav.component';
import { BreadcrumbComponent } from '../../ui/detail/breadcrumb.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { departmentTabs } from '../../ui/detail/department-tabs';
import { injectDetailI18n } from '../../ui/detail/detail.i18n';
import { PanelComponent } from '../../ui/panel.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { SelectDirective } from '../../ui/select.directive';

interface OrgEditorForm {
  designation: string;
  level: string;
  name: string;
  email: string;
  phone: string;
  office: string;
}

const emptyOrgForm = (): OrgEditorForm => ({ designation: '', level: '', name: '', email: '', phone: '', office: '' });

interface EditorForm {
  title: string;
  description: string;
  kind: string;
  status: CommitmentStatus;
  target: string;
  achievedOn: string;
  commitmentId: number | null;
  sourceUrl: string;
  /** Comma-separated issue category slugs, e.g. "public-health, water-supply" */
  relatedCategorySlugs: string;
}

const emptyForm = (): EditorForm => ({
  title: '',
  description: '',
  kind: 'scheme',
  status: 'promised',
  target: '',
  achievedOn: '',
  commitmentId: null,
  sourceUrl: '',
  relatedCategorySlugs: ''
});

/**
 * Public department page: PII-safe info, citizen issues associated with the department,
 * and a "Promises vs Achievements" progress section. Admins can add/edit/delete
 * promises and achievements inline (each requires a source citation).
 */
@Component({
  selector: 'app-department-detail',
  imports: [DepartmentDeliveryComponent, RouterLink, FormsModule, LucideDynamicIcon, OrgTreeComponent, LiveContactComponent, OfficerPickerComponent,
    DepartmentWorkforceComponent, ComboboxComponent, InputDirective, ButtonComponent, SelectDirective, HlmTextarea,
    HlmAvatarImports, HlmBadge, HlmButton, HlmProgressImports, IssueStatusBadgeComponent,
    AsyncComponent, BreadcrumbComponent, CmHelplineGuideComponent, DetailPageComponent, ListCardComponent, NoticeComponent, PageHeaderComponent, PanelComponent, TabNavComponent,
    LucideArrowRight, LucideCalendar, LucideCheck,
    LucideCheckCircle, LucideExternalLink, LucideFlag,
    LucideLink, LucideMapPin, LucideMegaphone,
    LucidePencil, LucidePlus, LucideTrash2],
  providers: [provideLucideIcons(LucideBuilding, LucideWallet, LucideHeart,
    LucideBookOpen, LucideSun, LucideZap, LucideSettings, LucideUsers, LucideCompass)],
  template: `
    <ui-detail-page [fallbackTitle]="dept() && !loading() && !notFound() ? '' : i18n.t('Department')">
      <ui-breadcrumb [items]="[
        { label: i18n.t('Government'), link: '/government' },
        { label: i18n.t('Departments'), link: '/government/departments' },
        { label: dept()?.name ?? '' }]" />

      @if (loading() || notFound() || !dept()) {
        <ui-async [state]="loading() ? 'loading' : failed() ? 'error' : 'empty'" [skeletonRows]="4"
          [emptyText]="i18n.t('This department could not be found.')" (retry)="retryLoad()">
          <a emptyActions hlmBtn variant="outline" size="sm" routerLink="/government/departments">{{ i18n.t('Departments') }}</a>
        </ui-async>
      } @else if (dept(); as d) {
       <div class="dt-content">
        <!-- Same header as /departments/:slug/dashboard — the two pages are one family (tabs below). -->
        <ui-page-header class="dt-head" [title]="d.name" [description]="d.description || ''">
          @if (d.headquarters) {
            <p meta class="dt-meta"><span><svg lucideMapPin aria-hidden="true"></svg>{{ d.headquarters }}</span></p>
          }
          <div meta class="dt-badges">
            <span hlmBadge variant="secondary" class="cat" [style.--cat]="catStyle(d.category).color">
              <svg [lucideIcon]="catStyle(d.category).icon" class="cat-icon" aria-hidden="true"></svg>{{ i18n.t(d.category) }}
            </span>
          </div>
          @if (websiteUrl()) {
            <a actions hlmBtn variant="outline" size="sm" class="dt-link" [href]="websiteUrl()" target="_blank" rel="noopener noreferrer">{{ i18n.t('Official website') }} <svg lucideExternalLink class="h-3.5 w-3.5" aria-hidden="true"></svg></a>
          }
          <a actions hlmBtn size="sm" class="dt-primary" routerLink="/report">
            <svg lucideMegaphone class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Report an issue here') }}
          </a>
        </ui-page-header>

        <ui-tab-nav class="dt-tabs" [tabs]="tabs()" active="overview" [ariaLabel]="i18n.t('Department sections')" />

        <!-- The Chief Minister's grievance cell: what searchers come for is how to petition. -->
        @if (d.id === cmHelplineDept) { <app-cm-helpline-guide /> }

        <!-- ===== Leadership & officers (minister + officers + head, from the org tree) ===== -->
        <ui-panel [title]="i18n.t('Leadership & officers')" [level]="2">
          @if (d.id === 'home' || d.id === 'agriculture') {
            <ui-notice tone="warn">{{ i18n.t('The central directory checked on 13 October 2026 does not yet resolve the recently reported Home and Agriculture secretary transfers. Treat the incumbent shown here as awaiting verification.') }} <a routerLink="/open-data" fragment="reference-sources">{{ i18n.t('Source dates and coverage') }}</a></ui-notice>
          }
          @if (d.head) {
            <div class="hod-card">
              <hlm-avatar size="lg" class="hod-avatar"><span hlmAvatarFallback class="hod-fb">{{ initials(d.head.name) }}</span></hlm-avatar>
              <div class="hod-body">
                <span class="eyebrow">{{ i18n.t('Head of Department') }}</span>
                <span class="hod-name">{{ d.head.name }}</span>
                @if (d.head.designation) { <span class="hod-meta">{{ d.head.designation }}</span> }
                <app-live-contact [set]="contacts()" [name]="d.head.name" [designation]="d.head.designation" />
              </div>
            </div>
          }
          @if (d.org?.length) {
            <app-org-tree [org]="d.org!" [contacts]="contacts()" [assignments]="assignments()" [editable]="canEditStructure()" [photosByName]="ministerPhotos()" [constituenciesByName]="ministerConstituencies()"
              (mapOfficer)="onMapOfficer($event)" (addPost)="onAddPost($event)" (editPost)="onEditPost($event)" (deletePost)="onDeletePost($event)" />
          } @else if (canEditStructure()) {
            <p class="muted">{{ i18n.t("The organisation structure for this department hasn't been added yet.") }}</p>
            <div class="struct-toolbar">
              <button hlmBtn variant="outline" size="sm" type="button" (click)="onAddPost({ parentId: null, parentLabel: '' })">
                <svg lucidePlus class="h-4 w-4" aria-hidden="true"></svg> {{ i18n.t('Add top-level post') }}
              </button>
            </div>
          } @else {
            <p class="muted">{{ i18n.t("The organisation structure for this department hasn't been added yet.") }}</p>
          }

          @if (orgEditorOpen()) {
            <div class="editor">
              <h3 class="editor-title">{{ orgEditingId() ? i18n.t('Edit post') : i18n.t('Add post') }}{{ orgParentLabel() ? ' — ' + i18n.t('under') + ' ' + orgParentLabel() : '' }}</h3>
              <div class="field-row">
                <div class="field"><label for="orgDesignation">{{ i18n.t('Designation') }} <span class="req">*</span></label>
                  <input id="orgDesignation" type="text" hlmInput name="orgDesignation" [(ngModel)]="orgForm.designation" [placeholder]="i18n.t('e.g. Director of Rural Development')" /></div>
                <div class="field"><label for="orgLevel">{{ i18n.t('Level') }} <span class="req">*</span></label>
                  <ui-combobox inputId="orgLevel" name="orgLevel" [options]="levelOptions" [value]="orgForm.level" (valueChange)="orgForm.level = $event" [placeholder]="i18n.t('Pick a level')" />
                </div>
              </div>
              <div class="field"><label for="orgName">{{ i18n.t('Incumbent name (optional)') }}</label>
                <input id="orgName" type="text" hlmInput name="orgName" [(ngModel)]="orgForm.name" [placeholder]="i18n.t('Leave blank if the post is currently vacant')" /></div>
              <!-- Phone / email are not stored: they are fetched live from the official source. -->
              <div class="field-row">
                <div class="field"><label for="orgOffice">{{ i18n.t('Office') }}</label>
                  <input id="orgOffice" type="text" hlmInput name="orgOffice" [(ngModel)]="orgForm.office" /></div>
              </div>
              @if (orgFormError()) { <p class="form-error" role="alert">{{ orgFormError() }}</p> }
              <div class="editor-actions">
                <button hlmBtn variant="ghost" size="sm" type="button" (click)="closeOrgEditor()">{{ i18n.t('Cancel') }}</button>
                <ui-button type="button" [loading]="orgSaving()" [disabled]="orgSaving()" (click)="saveOrgPost()">{{ orgSaving() ? i18n.t('Saving…') : i18n.t('Save') }}</ui-button>
              </div>
            </div>
          }
        </ui-panel>

        <!-- ===== Staff strength + key-post eligibility (X2/X3 workforce ownership) ===== -->
        <app-department-workforce [workforce]="workforce()" />

        <!-- One public tracker; department-scoped editing remains here. -->
        <ui-panel [title]="i18n.t('Commitments & delivery')" [level]="2">
          <a actions hlmBtn variant="link" size="sm" class="see-all" routerLink="/announcements" [queryParams]="{ department: d.id }">{{ i18n.t('Open consolidated tracker') }} <svg lucideArrowRight class="h-4 w-4" aria-hidden="true"></svg></a>
          @if (isAdmin()) {
            <ng-container actions>
              <button hlmBtn variant="outline" size="sm" type="button" (click)="openAddCommitment()"><svg lucidePlus class="h-4 w-4" aria-hidden="true"></svg> {{ i18n.t('Promise') }}</button>
              <button hlmBtn variant="outline" size="sm" type="button" (click)="openAddAchievement()"><svg lucidePlus class="h-4 w-4" aria-hidden="true"></svg> {{ i18n.t('Achievement') }}</button>
            </ng-container>
          }

          <app-department-delivery [slug]="d.id" />

          @if (isAdmin() && progress(); as p) {
            <div class="summary">
              <hlm-progress class="summary-bar" [value]="achievedPct()" [attr.aria-label]="i18n.t('achieved')"><hlm-progress-indicator class="summary-fill" /></hlm-progress>
              <div class="summary-stats">
                <span class="s-achieved">{{ p.summary.achieved }} {{ i18n.t('achieved') }}</span>
                <span class="s-prog">{{ p.summary.inProgress }} {{ i18n.t('in progress') }}</span>
                <span class="s-prom">{{ p.summary.promised }} {{ i18n.t('promised') }}</span>
                <span class="s-total">{{ i18n.t('of') }} {{ p.summary.totalCommitments }} {{ p.summary.totalCommitments === 1 ? i18n.t('promise') : i18n.t('promises') }}</span>
              </div>
            </div>

            @if (editorOpen()) {
              <div class="editor">
                <h3 class="editor-title">{{ editingId() ? i18n.t('Edit') : i18n.t('Add') }} {{ editorMode() === 'promise' ? i18n.t('promise') : i18n.t('achievement') }}</h3>
                <div class="field"><label for="eTitle">{{ i18n.t('Title') }} <span class="req">*</span></label>
                  <input hlmInput id="eTitle" type="text" name="eTitle" [(ngModel)]="form.title" [placeholder]="i18n.t('Short, specific title')" /></div>
                <div class="field"><label for="eDesc">{{ i18n.t('Description') }}</label>
                  <textarea hlmTextarea id="eDesc" name="eDesc" rows="2" [(ngModel)]="form.description"></textarea></div>
                @if (editorMode() === 'promise') {
                  <div class="field-row">
                    <div class="field"><label for="eKind">{{ i18n.t('Type') }}</label>
                      <select hlmSelect id="eKind" name="eKind" [(ngModel)]="form.kind">
                        @for (k of kinds; track k) { <option [value]="k">{{ k }}</option> }
                      </select></div>
                    <div class="field"><label for="eStatus">{{ i18n.t('Status') }}</label>
                      <select hlmSelect id="eStatus" name="eStatus" [(ngModel)]="form.status">
                        @for (s of statuses; track s) { <option [value]="s">{{ statusMetaFn(s).label }}</option> }
                      </select></div>
                    <div class="field"><label for="eTarget">{{ i18n.t('Target') }}</label>
                      <input hlmInput id="eTarget" type="text" name="eTarget" [(ngModel)]="form.target" [placeholder]="i18n.t('e.g. By 2026')" /></div>
                  </div>
                  <div class="field"><label for="eRelCats">{{ i18n.t('Related issue categories') }} <span class="hint-inline">{{ i18n.t('(comma-separated slugs, e.g. public-health, water-supply)') }}</span></label>
                    <input hlmInput id="eRelCats" type="text" name="eRelCats" [(ngModel)]="form.relatedCategorySlugs" placeholder="public-health, water-supply" /></div>
                } @else {
                  <div class="field-row">
                    <div class="field"><label for="eOn">{{ i18n.t('Date') }}</label>
                      <input hlmInput id="eOn" type="text" name="eOn" [(ngModel)]="form.achievedOn" [placeholder]="i18n.t('e.g. March 2025')" /></div>
                    <div class="field"><label for="eCommit">{{ i18n.t('Fulfils promise') }}</label>
                      <select hlmSelect id="eCommit" name="eCommit" [(ngModel)]="form.commitmentId">
                        <option [ngValue]="null">{{ i18n.t('— none —') }}</option>
                        @for (c of p.commitments; track c.id) { <option [ngValue]="c.id">{{ c.title }}</option> }
                      </select></div>
                  </div>
                }
                <div class="field"><label for="eSrc">{{ i18n.t('Source URL') }} <span class="req">*</span></label>
                  <input hlmInput id="eSrc" type="url" name="eSrc" [(ngModel)]="form.sourceUrl" [placeholder]="i18n.t('https://… official citation')" /></div>
                @if (formError()) { <p class="form-error" role="alert">{{ formError() }}</p> }
                <div class="editor-actions">
                  <button hlmBtn variant="ghost" size="sm" type="button" (click)="closeEditor()">{{ i18n.t('Cancel') }}</button>
                  <button hlmBtn size="sm" type="button" (click)="save()" [disabled]="saving()">{{ saving() ? i18n.t('Saving…') : i18n.t('Save') }}</button>
                </div>
              </div>
            }

            @if (convertTarget(); as ct) {
              <div class="editor">
                <h3 class="editor-title"><svg lucideCheckCircle class="h-4 w-4 resolved-ink" aria-hidden="true"></svg> {{ i18n.t('Mark achieved') }} — {{ ct.title }}</h3>
                <ui-notice tone="resolved">{{ i18n.t('Record how this commitment was delivered. A distinct official or independently verifiable delivery-evidence URL is required; the original pledge source is not delivery evidence.') }}</ui-notice>
                <div class="field"><label for="cvComment">{{ i18n.t('Comment') }}</label>
                  <textarea hlmTextarea id="cvComment" name="cvComment" rows="2" [(ngModel)]="convertForm.comment" [placeholder]="i18n.t('What was delivered, and how…')"></textarea></div>
                <div class="field"><label for="cvUrl">{{ i18n.t('News article / source link') }}</label>
                  <input hlmInput id="cvUrl" type="url" name="cvUrl" [(ngModel)]="convertForm.url" [placeholder]="i18n.t('https://… article reporting the achievement')" /></div>
                @if (convertError()) { <p class="form-error" role="alert">{{ convertError() }}</p> }
                <div class="editor-actions">
                  <button hlmBtn variant="ghost" size="sm" type="button" (click)="closeConvert()" [disabled]="converting() !== null">{{ i18n.t('Cancel') }}</button>
                  <button hlmBtn size="sm" type="button" (click)="confirmConvert()" [disabled]="converting() !== null">{{ converting() === ct.id ? i18n.t('Marking…') : i18n.t('Mark achieved') }}</button>
                </div>
              </div>
            }

            <div class="two-col">
              <div class="col">
                <h3 class="col-title">{{ i18n.t('Promises') }} <span hlmBadge variant="brand">{{ p.commitments.length }}</span></h3>
                @if (p.commitments.length === 0) {
                  <p class="muted">{{ i18n.t('No promises recorded yet.') }}</p>
                } @else {
                  @for (c of p.commitments; track c.id) {
                    <div class="item">
                      <div class="item-top">
                        <span hlmBadge [variant]="commitmentVariant(c.status)">{{ i18n.t(statusMetaFn(c.status).label) }}</span>
                        @if (c.kind) { <span hlmBadge variant="secondary" class="kind">{{ c.kind }}</span> }
                        @if (isAdmin()) {
                          <span class="row-admin">
                            <button hlmBtn variant="ghost" size="icon-xs" type="button" (click)="openEditCommitment(c)" [attr.aria-label]="i18n.t('Edit promise: ') + c.title" [attr.title]="i18n.t('Edit promise')"><svg lucidePencil class="h-4 w-4" aria-hidden="true"></svg></button>
                            <button hlmBtn variant="ghost" size="icon-xs" type="button" (click)="removeCommitment(c)" [attr.aria-label]="i18n.t('Delete promise: ') + c.title" [attr.title]="i18n.t('Delete promise')"><svg lucideTrash2 class="h-4 w-4" aria-hidden="true"></svg></button>
                          </span>
                        }
                      </div>
                      <p class="item-title">{{ c.title }}</p>
                      @if (c.description) { <p class="item-desc">{{ c.description }}</p> }
                      <div class="item-foot">
                        @if (c.target) { <span><svg lucideCalendar class="h-4 w-4" aria-hidden="true"></svg> {{ c.target }}</span> }
                        @if (c.openIssueCount && c.openIssueCount > 0) {
                          <span hlmBadge variant="secondary"><svg lucideMegaphone class="h-3 w-3" aria-hidden="true"></svg> {{ c.openIssueCount }} {{ c.openIssueCount === 1 ? i18n.t('open issue') : i18n.t('open issues') }}</span>
                        }
                        @if (c.sourceUrl) { <a [href]="c.sourceUrl" target="_blank" rel="noopener noreferrer"><svg lucideLink class="h-4 w-4" aria-hidden="true"></svg> {{ i18n.t('source') }}</a> }
                        @if (isAdmin() && canConvert(c)) {
                          <button hlmBtn variant="outline" size="xs" type="button" class="convert-btn" (click)="openConvert(c)"
                            [disabled]="converting() !== null || convertTarget()?.id === c.id"
                            [title]="i18n.t('Mark this promise as achieved')">
                            <svg lucideCheckCircle class="h-4 w-4" aria-hidden="true"></svg>
                            {{ converting() === c.id ? i18n.t('Marking…') : i18n.t('Mark achieved') }}
                          </button>
                        }
                      </div>
                    </div>
                  }
                }
              </div>

              <div class="col">
                <h3 class="col-title">{{ i18n.t('Achievements') }} <span hlmBadge variant="brand">{{ p.achievements.length }}</span></h3>
                @if (p.achievements.length === 0) {
                  <p class="muted">{{ i18n.t('No achievements recorded yet.') }}</p>
                } @else {
                  @for (a of p.achievements; track a.id) {
                    <div class="item">
                      <div class="item-top">
                        <span hlmBadge variant="resolved"><svg lucideCheck class="h-3 w-3" aria-hidden="true"></svg> {{ i18n.t('Delivered') }}</span>
                        @if (a.achievedDate || a.achievedOn) {
                          <span hlmBadge variant="secondary" class="kind">{{ formatAchievedDate(a.achievedDate, a.achievedOn) }}</span>
                        }
                        @if (isAdmin()) {
                          <span class="row-admin">
                            <button hlmBtn variant="ghost" size="icon-xs" type="button" (click)="openEditAchievement(a)" [attr.aria-label]="i18n.t('Edit achievement: ') + a.title" [attr.title]="i18n.t('Edit achievement')"><svg lucidePencil class="h-4 w-4" aria-hidden="true"></svg></button>
                            <button hlmBtn variant="ghost" size="icon-xs" type="button" (click)="removeAchievement(a)" [attr.aria-label]="i18n.t('Delete achievement: ') + a.title" [attr.title]="i18n.t('Delete achievement')"><svg lucideTrash2 class="h-4 w-4" aria-hidden="true"></svg></button>
                          </span>
                        }
                      </div>
                      <p class="item-title">{{ a.title }}</p>
                      @if (a.description) { <p class="item-desc">{{ a.description }}</p> }
                      <div class="item-foot">
                        @if (linkedTitle(a.commitmentId); as lt) { <span><svg lucideFlag class="h-4 w-4" aria-hidden="true"></svg> {{ lt }}</span> }
                        @if (a.sourceUrl) { <a [href]="a.sourceUrl" target="_blank" rel="noopener noreferrer"><svg lucideLink class="h-4 w-4" aria-hidden="true"></svg> {{ i18n.t('source') }}</a> }
                      </div>
                    </div>
                  }
                }
              </div>
            </div>
          } @else if (isAdmin()) {
            <p class="muted">{{ i18n.t('Progress data is not available right now.') }}</p>
          }
        </ui-panel>

        <!-- ===== Issues ===== -->
        <ui-panel [title]="i18n.t('Public reports associated with this department')" [count]="issues().length" [level]="2"
          [description]="i18n.t('Classification only — this does not mean the department received or acknowledged these reports.')">
          @if (issues().length > 0) {
            <a actions hlmBtn variant="link" size="sm" class="see-all" routerLink="/issues" [queryParams]="{ department: d.id, context: d.name }">{{ i18n.t('View on the issues map') }} <svg lucideArrowRight class="h-4 w-4" aria-hidden="true"></svg></a>
          }
          <ui-async [state]="issues().length ? 'ready' : 'empty'" [emptyText]="i18n.t('No issues reported here yet.')">
            <a emptyActions hlmBtn variant="link" size="sm" routerLink="/report">{{ i18n.t('Be the first to report one →') }}</a>
            <ul class="issue-grid">
              @for (i of issues(); track i.id) {
                <li>
                  <ui-list-card dense chevron [title]="i.title" [link]="['/issues', i.id]" [level]="3">
                    <ng-container badges>
                      <app-issue-status-badge [status]="i.displayStatus" />
                      <span hlmBadge variant="outline" class="sev" [style.--sev]="issueSeverityMeta(i.severity).color">{{ i18n.t(issueSeverityMeta(i.severity).label) }}</span>
                    </ng-container>
                    <ng-container meta>
                      @if (i.districtName) { <span><svg lucideMapPin aria-hidden="true"></svg> {{ i.districtName }}</span> }
                    </ng-container>
                  </ui-list-card>
                </li>
              }
            </ul>
          </ui-async>
        </ui-panel>

        <!-- Police directory cross-link (Home department oversees the Police force). -->
        @if (showPolice()) {
          <ui-panel [title]="i18n.t('Police force')" [level]="2">
            <ui-list-card dense chevron [title]="i18n.t('Tamil Nadu Police directory')" link="/government/police" [level]="3"
              [description]="i18n.t('Officers in charge across police districts, city commissionerates and special units, synced from the official citizen portal.')" />
            <p class="police-note">{{ i18n.t('IPS officers also appear in the') }} <a routerLink="/government/officers">{{ i18n.t('IAS · IPS · IFS roster') }}</a>.</p>
          </ui-panel>
        }

        <app-officer-picker
          [open]="!!pickerTarget()"
          [officers]="officers()"
          [targetLabel]="pickerTarget()?.label || ''"
          [currentOfficerId]="pickerTarget()?.currentOfficerId ?? null"
          (picked)="onPick($event)"
          (cleared)="onClear()"
          (closed)="closePicker()"
        />
       </div>
      }
    </ui-detail-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      :host { display: block; }
      .cat { height: auto; padding: 0.15rem 0.6rem; gap: 0.3rem; }
      .cat-icon { width: 0.8rem; height: 0.8rem; color: var(--cat); }

      .see-all { padding-inline: 0; height: auto; font-weight: 600; }
      .eyebrow { font-size: var(--ds-text-micro); font-weight: 700; text-transform: uppercase; letter-spacing: 0.04em; color: var(--text-muted); }
      .muted { margin: 0; font-size: var(--ds-text-body); color: var(--text-muted-warm); }

      .hod-card {
        display: flex; align-items: center; gap: var(--ds-space-md); padding: var(--ds-space-sm) var(--ds-space-md);
        background: var(--surface-muted); border: 1px solid var(--border-soft); border-radius: var(--ds-radius-md);
      }
      .hod-fb { background: var(--brand-soft); color: var(--text-brand); font-size: var(--ds-text-meta); font-weight: 700; }
      .hod-body { display: flex; flex-direction: column; gap: 0.1rem; min-width: 0; }
      .hod-name { font-size: var(--ds-text-card-title); font-weight: 700; color: var(--text-primary); }
      .hod-meta { font-size: var(--ds-text-meta); color: var(--text-secondary); }
      .struct-toolbar { display: flex; justify-content: flex-end; }

      .summary { display: flex; flex-direction: column; gap: var(--ds-space-xs); }
      .summary-fill { background: var(--status-resolved-fg); }
      .summary-stats { display: flex; flex-wrap: wrap; gap: var(--ds-space-md); font-size: var(--ds-text-meta); font-weight: 600; }
      .s-achieved { color: var(--status-resolved-fg); }
      .s-prog { color: var(--status-reported-fg); }
      .s-prom { color: var(--status-pending-fg); }
      .s-total { color: var(--text-muted); font-weight: 400; }

      .editor {
        display: flex; flex-direction: column; gap: var(--ds-space-sm); padding: var(--ds-space-md);
        background: var(--surface-muted); border: 1px solid var(--border-default); border-radius: var(--ds-radius-md);
      }
      .editor-title { display: flex; align-items: center; gap: var(--ds-space-xs); margin: 0; font-size: var(--ds-text-section-title); font-weight: 700; color: var(--text-primary); }
      .resolved-ink { color: var(--status-resolved-fg); }
      .field { display: flex; flex-direction: column; gap: var(--ds-space-2xs); flex: 1 1 12rem; min-width: 0; }
      .field-row { display: flex; gap: var(--ds-space-sm); flex-wrap: wrap; }
      .field label { font-size: var(--ds-text-meta); font-weight: 600; color: var(--text-secondary); }
      .req { color: var(--status-critical-fg); }
      .hint-inline { font-size: var(--ds-text-meta); color: var(--text-muted); font-weight: 400; }
      .editor-actions { display: flex; justify-content: flex-end; align-items: center; gap: var(--ds-space-xs); }
      .form-error { margin: 0; font-size: var(--ds-text-body); color: var(--status-critical-fg); }

      .two-col { display: grid; grid-template-columns: 1fr 1fr; gap: var(--ds-space-lg); }
      @media (max-width: 720px) { .two-col { grid-template-columns: 1fr; } }
      .col { min-width: 0; }
      .col-title { display: flex; align-items: center; gap: var(--ds-space-xs); margin: 0 0 var(--ds-space-sm); font-size: var(--ds-text-label); font-weight: 700; color: var(--text-secondary); }
      .item { padding: var(--ds-space-sm) var(--ds-space-md); margin-bottom: var(--ds-space-xs); border: 1px solid var(--border-default); border-radius: var(--ds-radius-md); background: var(--surface-card); }
      .item-top { display: flex; align-items: center; flex-wrap: wrap; gap: var(--ds-space-xs); margin-bottom: var(--ds-space-xs); }
      .kind { text-transform: capitalize; }
      .row-admin { margin-left: auto; display: flex; gap: var(--ds-space-2xs); }
      .item-title { margin: 0 0 0.2rem; font-size: var(--ds-text-body); font-weight: 600; color: var(--text-primary); }
      .item-desc { margin: 0 0 var(--ds-space-xs); font-size: var(--ds-text-meta); color: var(--text-secondary); }
      .item-foot { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-xs) var(--ds-space-md); font-size: var(--ds-text-meta); color: var(--text-secondary); }
      .item-foot > span { display: inline-flex; align-items: center; gap: 0.3rem; }
      .item-foot a { display: inline-flex; align-items: center; gap: 0.3rem; color: var(--text-brand); text-decoration: none; }
      .item-foot a:hover { text-decoration: underline; }
      .convert-btn { margin-left: auto; color: var(--status-resolved-fg); border-color: var(--status-resolved-border); background: var(--status-resolved-bg); }
      .convert-btn:hover:not(:disabled) { background: var(--surface-hover); }

      .issue-grid { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: repeat(auto-fill, minmax(17rem, 1fr)); gap: var(--ds-space-sm); }
      .sev { height: auto; padding: 0.15rem 0.55rem; background: var(--surface-card); border-color: var(--sev); color: color-mix(in srgb, var(--sev, currentColor), var(--stone-950) 25%); }

      .police-note { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
      .police-note a { color: var(--text-brand); text-decoration: none; }
      .police-note a:hover { text-decoration: underline; }
    `
  ]
})
export class DepartmentDetailComponent implements OnInit {
  private readonly route = inject(ActivatedRoute);
  private readonly deptService = inject(DepartmentService);
  private readonly issueService = inject(IssueService);
  private readonly progressService = inject(ProgressService);
  private readonly ais = inject(AISOfficerService);
  private readonly auth = inject(AuthService);
  private readonly govt = inject(GovernmentService);
  private readonly meta = inject(MetaService);
  readonly cmHelplineDept = CM_HELPLINE_DEPARTMENT;
  private readonly officialApi = inject(OfficialService);
  private readonly orgService = inject(DepartmentOrgService);
  private readonly confirm = inject(ConfirmService);
  readonly i18n = injectDetailI18n();
  /** Overview · Public record — the tabs shared with /departments/:slug/dashboard. */
  readonly tabs = computed(() => departmentTabs(this.dept()?.id ?? '', this.i18n));

  readonly dept = signal<Department | null>(null);
  readonly ministerPhotos = signal<Record<string, string>>({});
  readonly ministerConstituencies = signal<Record<string, string>>({});
  readonly issues = signal<Issue[]>([]);
  readonly progress = signal<DepartmentProgress | null>(null);
  readonly assignments = signal<OfficerAssignment[]>([]);
  readonly officers = signal<AISOfficer[]>([]);
  readonly pickerTarget = signal<MapOfficerRequest | null>(null);
  readonly loading = signal(true);
  readonly notFound = signal(false);
  /** Loading failed for another reason than a missing department (offline, busy server): retryable. */
  readonly failed = signal(false);
  /** X2 workforce ownership: AIS (derived) + curated cadre strength for this department. */
  readonly workforce = signal<DepartmentWorkforce | null>(null);

  readonly catStyle = categoryStyle;
  readonly issueStatusMeta = displayStatusMeta;
  readonly issueSeverityMeta = severityMeta;
  readonly statusMetaFn = commitmentStatusMeta;
  readonly kinds = COMMITMENT_KINDS;
  readonly statuses = COMMITMENT_STATUSES;

  readonly isAdmin = computed(() => {
    this.auth.user();
    return this.auth.hasRole('admin');
  });

  /** The Home department oversees the police force — surface a directory link. */
  readonly showPolice = computed(() => this.dept()?.id === 'home');

  // ---- org-structure editing (docs/nrd-hrm-departmental-portals.md §6.2) ----
  /** The signed-in official's own assignment scope, fetched once for non-admins. */
  readonly myAssignments = signal<OfficialAssignment[]>([]);
  /** Admin, OR an active LEAD assignment to THIS department, OR an active
   *  hr-management assignment (any level) — mirrors the backend's
   *  DepartmentOrgHandler.authorizeStructure exactly. This only decides
   *  whether the edit affordances render; the server re-checks on every write. */
  readonly canEditStructure = computed(() => {
    if (this.isAdmin()) return true;
    const slug = this.dept()?.id;
    return this.myAssignments().some(
      (a) => a.departmentSlug === 'hr-management' || (!!slug && a.departmentSlug === slug && a.roleLevel === 'lead')
    );
  });

  readonly levelOptions: ComboboxOption[] = ORG_LEVELS.map((l) => ({ value: l }));
  readonly orgEditorOpen = signal(false);
  readonly orgEditingId = signal<number | null>(null);
  readonly orgParentId = signal<number | null>(null);
  readonly orgParentLabel = signal('');
  readonly orgSaving = signal(false);
  readonly orgFormError = signal('');
  orgForm: OrgEditorForm = emptyOrgForm();

  // ---- admin editor state ----
  readonly editorOpen = signal(false);
  readonly editorMode = signal<'promise' | 'achievement'>('promise');
  readonly editingId = signal<number | null>(null);
  readonly saving = signal(false);
  readonly formError = signal('');
  form: EditorForm = emptyForm();

  /** id of the promise currently being converted to an achievement (for the row spinner). */
  readonly converting = signal<number | null>(null);

  // "Mark achieved" dialog state: the promise being converted, plus the admin's
  // comment and/or a news-article link evidencing the delivery (at least one required).
  readonly convertTarget = signal<Commitment | null>(null);
  readonly convertError = signal('');
  convertForm: { comment: string; url: string } = { comment: '', url: '' };

  private slug = '';
  private readonly liveContacts = inject(LiveContactsService);
  /** Secretary / directorate officers' phones & emails, fetched live from tn.gov.in. */
  readonly contacts = signal<LiveContactSet | null>(null);

  ngOnInit(): void {
    this.slug = this.route.snapshot.paramMap.get('slug') ?? '';
    if (!this.slug) {
      this.notFound.set(true);
      this.loading.set(false);
      return;
    }
    this.contacts.set(this.liveContacts.department(this.slug));
    this.loadDept();
    // Only signed-in officials can hold a department-lead or hr-management
    // assignment — skip the call entirely for anonymous citizens and for
    // admins (already fully authorized) browsing the public page.
    if (this.auth.isAuthenticated() && !this.isAdmin()) {
      this.officialApi.myAssignments().subscribe({
        next: (r) => this.myAssignments.set(r.assignments ?? []),
        error: () => {}
      });
    }
    // Officer→post assignments (public) so any mapped AIS officer shows in the tree.
    this.ais.assignments().subscribe({
      next: (a) => this.assignments.set(a),
      error: () => {}
    });
    // The AIS roster powers the admin officer-mapping picker on this page.
    this.ais.list().subscribe({
      next: (o) => this.officers.set(o),
      error: () => {}
    });
    this.issueService.list({ department: this.slug, limit: 50 }).subscribe({
      next: (i) => this.issues.set(i),
      error: () => {}
    });
    this.govt.officials().subscribe({
      next: (officials) => {
        const photos: Record<string, string> = {};
        const constituencies: Record<string, string> = {};
        for (const o of officials) {
          if (o.photoUrl) photos[o.name] = o.photoUrl;
          if (o.constituency) constituencies[o.name] = o.constituency;
        }
        this.ministerPhotos.set(photos);
        this.ministerConstituencies.set(constituencies);
      },
      error: () => {}
    });
    // X2 workforce ownership: derived AIS counts + curated cadre strength (public).
    this.deptService.workforce(this.slug).subscribe({
      next: (w) => this.workforce.set(w),
      error: () => {}
    });
    this.reloadProgress();
  }

  /**
   * The full department list is public and carries each department's org tree
   * (the minister + the officers in post), so we pick this department out of it
   * to render leadership inline. Fall back to PII-safe catalog metadata if the
   * fuller call ever fails. Also re-run after an org-structure edit so the
   * tree reflects the write immediately.
   */
  private loadDept(): void {
    this.deptService.departments().subscribe({
      next: (list) => {
        const d = list.find((x) => x.id === this.slug) ?? null;
        this.dept.set(d);
        this.notFound.set(!d);
        this.loading.set(false);
        if (d) this.setMeta(d);
        else this.meta.noindex(); // the full list loaded and has no such slug
      },
      error: () => {
        this.deptService.catalogItem(this.slug).subscribe({
          next: (d) => { this.dept.set(d); this.loading.set(false); this.setMeta(d); },
          error: (e: { status?: number }) => {
            if (e?.status === 404) this.notFound.set(true);
            else this.failed.set(true);
            this.loading.set(false);
            if (e?.status === 404) this.meta.noindex();
          }
        });
      }
    });
  }

  retryLoad(): void {
    this.failed.set(false);
    this.loading.set(true);
    this.loadDept();
  }

  /** Per-department Open Graph/Twitter tags for shared department links. */
  private setMeta(d: Department): void {
    if (d.id === CM_HELPLINE_DEPARTMENT) {
      this.meta.set(cmHelplineMeta(this.i18n));
      return;
    }
    this.meta.set({
      // Department names are English-only data: the Tamil page gets a Tamil
      // title of its own rather than a copy of the English one.
      title: this.i18n.lang() === 'ta' ? this.i18n.tf('{name} — department profile', { name: d.name }) : d.name,
      // The description is English-only data; Tamil pages get the Tamil template.
      description:
        (this.i18n.lang() === 'en' ? d.description?.trim() : '') ||
        this.i18n.tf('{name}, Government of Tamil Nadu on NammaTN — leadership, promises, delivery and related citizen issues.', { name: d.name }),
      url: '/departments/' + d.id,
      type: 'article',
    });
  }

  private reloadProgress(): void {
    this.progressService.departmentProgress(this.slug).subscribe({
      next: (p) => this.progress.set(p),
      error: () => {}
    });
  }

  websiteUrl(): string {
    const d = this.dept();
    return d?.website || d?.sourceUrl || '';
  }

  /** Two-letter initials for the Head-of-Department avatar. */
  initials(name?: string): string {
    const cleaned = (name ?? '').replace(/\b(IAS|IPS|IFS|Dr\.?|Thiru\.?|Tmt\.?|Selvi\.?|Hon'ble)\b/gi, '').trim();
    // Titles and post-nominals (", I.A.S.", ", Ph.D.") follow the first comma.
    const parts = cleaned.split(",")[0].split(/[^\p{L}]+/u).filter(Boolean);
    if (!parts.length) return '?';
    return (parts.length > 1 ? parts[0][0] + parts[parts.length - 1][0] : parts[0].slice(0, 2)).toUpperCase();
  }

  // ---- Admin officer ↔ post mapping (the org tree's edit affordance opens this) ----
  onMapOfficer(req: MapOfficerRequest): void {
    this.pickerTarget.set(req);
  }

  onPick(officer: AISOfficer): void {
    const target = this.pickerTarget();
    if (!target) return;
    this.ais.assign('org_member', target.memberId, officer.id).subscribe({
      next: (assignment) => {
        const next = this.assignments().filter(
          (a) => !(a.targetType === 'org_member' && a.targetId === target.memberId)
        );
        next.push(assignment);
        this.assignments.set(next);
        this.closePicker();
      },
      error: () => this.closePicker()
    });
  }

  onClear(): void {
    const target = this.pickerTarget();
    if (!target) return;
    this.ais.clearAssignment('org_member', target.memberId).subscribe({
      next: () => {
        this.assignments.set(
          this.assignments().filter((a) => !(a.targetType === 'org_member' && a.targetId === target.memberId))
        );
        this.closePicker();
      },
      error: () => this.closePicker()
    });
  }

  closePicker(): void {
    this.pickerTarget.set(null);
  }

  // ---- Org-structure editing: add / edit / delete a post ----
  // (docs/nrd-hrm-departmental-portals.md §6.2). Reparent (drag-and-drop
  // "move under…") is deliberately deferred here — the backend endpoint
  // (PUT /org-members/{id}/parent) is implemented and tested, but this page
  // does not yet surface a move UI (see the task's noted deviation).

  onAddPost(req: AddPostRequest): void {
    this.orgEditingId.set(null);
    this.orgParentId.set(req.parentId);
    this.orgParentLabel.set(req.parentLabel);
    this.orgForm = emptyOrgForm();
    this.orgFormError.set('');
    this.orgEditorOpen.set(true);
  }

  onEditPost(node: OrgMember): void {
    this.orgEditingId.set(node.id);
    this.orgParentId.set(null);
    this.orgParentLabel.set('');
    this.orgForm = {
      designation: node.designation,
      level: node.level,
      name: node.name ?? '',
      email: node.email ?? '',
      phone: node.phone ?? '',
      office: node.office ?? ''
    };
    this.orgFormError.set('');
    this.orgEditorOpen.set(true);
  }

  closeOrgEditor(): void {
    this.orgEditorOpen.set(false);
  }

  saveOrgPost(): void {
    if (!this.orgForm.designation.trim()) {
      this.orgFormError.set(this.i18n.t('Designation is required.'));
      return;
    }
    if (!this.orgForm.level.trim()) {
      this.orgFormError.set(this.i18n.t('Pick a level.'));
      return;
    }
    this.orgSaving.set(true);
    const input: OrgMemberInput = {
      designation: this.orgForm.designation.trim(),
      level: this.orgForm.level.trim(),
      name: this.orgForm.name.trim(),
      email: this.orgForm.email.trim(),
      phone: this.orgForm.phone.trim(),
      office: this.orgForm.office.trim()
    };
    const editingId = this.orgEditingId();
    const done = {
      next: () => {
        this.orgSaving.set(false);
        this.closeOrgEditor();
        this.loadDept();
      },
      error: (err: { error?: { error?: string } }) => {
        this.orgSaving.set(false);
        this.orgFormError.set(err?.error?.error ?? this.i18n.t('Could not save. Please try again.'));
      }
    };
    if (editingId) {
      this.orgService.update(editingId, input).subscribe(done);
    } else {
      input.parentId = this.orgParentId();
      this.orgService.add(this.slug, input).subscribe(done);
    }
  }

  async onDeletePost(node: OrgMember): Promise<void> {
    const warning = (node.reports?.length ?? 0) > 0
      ? this.i18n.t('Delete this post and all of its sub-posts? This cannot be undone.')
      : this.i18n.t('Delete this post? This cannot be undone.');
    if (!(await this.confirm.ask({ title: warning, message: node.designation, destructive: true, confirmLabel: this.i18n.t('Delete') }))) return;
    this.orgService.delete(node.id).subscribe({
      next: () => this.loadDept(),
      error: () => {}
    });
  }

  /** Commitment status → the helm badge's status-tone variant. */
  commitmentVariant(status: string): BadgeVariants['variant'] {
    switch (status) {
      case 'achieved': return 'resolved';
      case 'in_progress': return 'reported';
      case 'promised': return 'pending';
      case 'stalled': return 'critical';
      default: return 'secondary';
    }
  }

  achievedPct(): number {
    const p = this.progress();
    if (!p || p.summary.totalCommitments === 0) return 0;
    return Math.round((p.summary.achieved / p.summary.totalCommitments) * 100);
  }

  linkedTitle(id?: number): string {
    if (!id) return '';
    return this.progress()?.commitments.find((c) => c.id === id)?.title ?? '';
  }

  /** Formats an ISO date (YYYY-MM-DD) as "15 Mar 2026". Falls back to raw achievedOn text. */
  formatAchievedDate(achievedDate?: string | null, achievedOn?: string): string {
    if (achievedDate) {
      const d = new Date(achievedDate + 'T00:00:00');
      return d.toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' });
    }
    return achievedOn ?? '';
  }

  /** True once an achievement already records the delivery of this promise. */
  hasLinkedAchievement(commitmentId: number): boolean {
    return this.progress()?.achievements.some((a) => a.commitmentId === commitmentId) ?? false;
  }

  /** A promise can be marked achieved if it isn't already and has no delivery on record. */
  canConvert(c: Commitment): boolean {
    return c.status !== 'achieved' && !this.hasLinkedAchievement(c.id);
  }

  /** Open the "mark achieved" dialog for a promise. */
  openConvert(c: Commitment): void {
    if (!this.canConvert(c)) {
      return;
    }
    this.convertForm = { comment: '', url: '' };
    this.convertError.set('');
    this.editorOpen.set(false);
    this.convertTarget.set(c);
  }

  closeConvert(): void {
    if (this.converting() !== null) {
      return;
    }
    this.convertTarget.set(null);
  }

  /**
   * "Promise kept" — flip the commitment's status to achieved AND log a linked
   * achievement (dated today, tied by commitmentId) carrying the admin's comment
   * (→ description) and/or news-article link (→ source). At least one is required.
   * Reuses the existing update + create endpoints.
   */
  confirmConvert(): void {
    const c = this.convertTarget();
    if (!c || this.converting() !== null) {
      return;
    }
    const comment = this.convertForm.comment.trim();
    const url = this.convertForm.url.trim();
    if (!url) {
      this.convertError.set(this.i18n.t('Add a distinct official or independently verifiable delivery-evidence URL.'));
      return;
    }
    if (url && !/^https?:\/\//i.test(url)) {
      this.convertError.set(this.i18n.t('Enter a valid link starting with http:// or https://'));
      return;
    }
    this.convertError.set('');
    this.converting.set(c.id);

    const achievedOn = new Date().toISOString().slice(0, 10);
    const commitmentInput = {
      departmentSlug: this.slug,
      title: c.title,
      description: c.description ?? '',
      kind: c.kind ?? '',
      status: 'achieved' as CommitmentStatus,
      target: c.target ?? '',
      sourceUrl: c.sourceUrl ?? ''
    };
    const achievementInput = {
      departmentSlug: this.slug,
      title: c.title,
      description: comment || (c.description ?? ''),
      achievedOn,
      commitmentId: c.id,
      sourceUrl: url
    };

    this.progressService
      .updateCommitment(c.id, commitmentInput)
      .pipe(switchMap(() => this.progressService.createAchievement(achievementInput)))
      .subscribe({
        next: () => {
          this.converting.set(null);
          this.convertTarget.set(null);
          this.reloadProgress();
        },
        error: () => {
          this.converting.set(null);
          this.convertError.set(this.i18n.t('Could not save. Please try again.'));
        }
      });
  }

  // ---- editor ----
  openAddCommitment(): void {
    this.form = emptyForm();
    this.editorMode.set('promise');
    this.editingId.set(null);
    this.formError.set('');
    this.convertTarget.set(null);
    this.editorOpen.set(true);
  }

  openEditCommitment(c: Commitment): void {
    this.form = {
      ...emptyForm(),
      title: c.title,
      description: c.description ?? '',
      kind: c.kind ?? 'other',
      status: c.status,
      target: c.target ?? '',
      sourceUrl: c.sourceUrl ?? '',
      relatedCategorySlugs: (c.relatedCategorySlugs ?? []).join(', ')
    };
    this.editorMode.set('promise');
    this.editingId.set(c.id);
    this.formError.set('');
    this.convertTarget.set(null);
    this.editorOpen.set(true);
  }

  openAddAchievement(): void {
    this.form = emptyForm();
    this.editorMode.set('achievement');
    this.editingId.set(null);
    this.formError.set('');
    this.convertTarget.set(null);
    this.editorOpen.set(true);
  }

  openEditAchievement(a: Achievement): void {
    this.form = {
      ...emptyForm(),
      title: a.title,
      description: a.description ?? '',
      achievedOn: a.achievedOn ?? '',
      commitmentId: a.commitmentId ?? null,
      sourceUrl: a.sourceUrl ?? ''
    };
    this.editorMode.set('achievement');
    this.editingId.set(a.id);
    this.formError.set('');
    this.convertTarget.set(null);
    this.editorOpen.set(true);
  }

  closeEditor(): void {
    this.editorOpen.set(false);
  }

  save(): void {
    if (!this.form.title.trim()) {
      this.formError.set(this.i18n.t('Title is required.'));
      return;
    }
    if (!this.form.sourceUrl.trim()) {
      this.formError.set(this.i18n.t('A source citation (URL) is required.'));
      return;
    }
    this.saving.set(true);
    const id = this.editingId();
    const done = {
      next: () => {
        this.saving.set(false);
        this.closeEditor();
        this.reloadProgress();
      },
      error: (err: { error?: { error?: string } }) => {
        this.saving.set(false);
        this.formError.set(err?.error?.error ?? this.i18n.t('Could not save. Please try again.'));
      }
    };

    if (this.editorMode() === 'promise') {
      const input = {
        departmentSlug: this.slug,
        title: this.form.title.trim(),
        description: this.form.description.trim(),
        kind: this.form.kind,
        status: this.form.status,
        target: this.form.target.trim(),
        sourceUrl: this.form.sourceUrl.trim(),
        relatedCategorySlugs: this.form.relatedCategorySlugs
          .split(',')
          .map(s => s.trim())
          .filter(Boolean)
      };
      (id ? this.progressService.updateCommitment(id, input) : this.progressService.createCommitment(input)).subscribe(done);
    } else {
      const input = {
        departmentSlug: this.slug,
        title: this.form.title.trim(),
        description: this.form.description.trim(),
        achievedOn: this.form.achievedOn.trim(),
        commitmentId: this.form.commitmentId,
        sourceUrl: this.form.sourceUrl.trim()
      };
      (id ? this.progressService.updateAchievement(id, input) : this.progressService.createAchievement(input)).subscribe(done);
    }
  }

  async removeCommitment(c: Commitment): Promise<void> {
    if (!(await this.confirm.ask({ title: this.i18n.t('Delete promise') + '?', message: c.title, destructive: true, confirmLabel: this.i18n.t('Delete') }))) return;
    this.progressService.deleteCommitment(c.id).subscribe({ next: () => this.reloadProgress(), error: () => {} });
  }

  async removeAchievement(a: Achievement): Promise<void> {
    if (!(await this.confirm.ask({ title: this.i18n.t('Delete achievement') + '?', message: a.title, destructive: true, confirmLabel: this.i18n.t('Delete') }))) return;
    this.progressService.deleteAchievement(a.id).subscribe({ next: () => this.reloadProgress(), error: () => {} });
  }
}
