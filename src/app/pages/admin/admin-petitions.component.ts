import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed, toObservable, toSignal } from '@angular/core/rxjs-interop';
import { RouterLink } from '@angular/router';
import { LucideEllipsis } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmDropdownMenuImports } from '@spartan-ng/helm/dropdown-menu';
import { HlmLabel } from '@spartan-ng/helm/label';
import { HlmTextarea } from '@spartan-ng/helm/textarea';
import { Subject, catchError, debounce, map, of, switchMap, timer } from 'rxjs';
import type {
  Petition, PetitionLink, PetitionLinkInput, PetitionPage, PetitionPlaceUpdate, PetitionTopic,
} from '../../core/api/generated/models';
import { DepartmentService } from '../../core/departments/department.service';
import { IssueService } from '../../core/issues/issue.service';
import { JurisdictionService } from '../../core/jurisdiction/jurisdiction.service';
import { PetitionService } from '../../core/petitions/petition.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { ComboboxComponent, type ComboboxOption } from '../../ui/combobox.component';
import { ConfirmService } from '../../ui/confirm.service';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { DialogComponent } from '../../ui/dialog.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { FilterTagComponent } from '../../ui/filter-tag.component';
import { InputDirective } from '../../ui/input.directive';
import { ListCardComponent } from '../../ui/list-card.component';
import { urlListState } from '../../ui/list-query';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { SelectDirective } from '../../ui/select.directive';
import { ToastService } from '../../ui/toast.service';
import {
  LINK_KINDS, LINK_RELATIONS, linkKindLabel, linkRelationLabel, mentionsMoney, officialSourceUrl,
} from '../makkal-arangam/petition-links';
import { injectPetitionsI18n } from '../makkal-arangam/petitions.i18n';
import { dateLabel, placeInFull, placeLabel, statusPill } from '../makkal-arangam/petition-view';
import { AdminNavComponent } from './admin-nav.component';
import { AdminPetitionsService, type AdminPetitionView } from './admin-petitions.service';
import { injectAdminI18n } from './admin.i18n';

const VIEWS: readonly { value: AdminPetitionView; label: string }[] = [
  { value: 'all', label: 'All' },
  { value: 'held', label: 'Held for review' },
  { value: 'links', label: 'Links to review' },
  { value: 'needs', label: 'Needs a reply' },
  { value: 'flagged', label: 'Flagged' },
  { value: 'hidden', label: 'Hidden' },
  { value: 'merged', label: 'Merged' },
  { value: 'unplaced', label: 'No place or department' },
];

/** Why a petition is hidden; the server tells the author in matching words. */
const HIDE_REASONS: readonly { value: string; label: string }[] = [
  { value: 'vague', label: 'Too vague: no clear change or place' },
  { value: 'place_problem', label: 'A problem at a place (should be a report)' },
  { value: 'personal_request', label: 'A personal application or benefit' },
  { value: 'moderation', label: 'Moderator decision' },
];

/** Why the review gate held a post when it was created (never chosen here). */
const REVIEW_REASONS: Readonly<Record<string, string>> = {
  personal: 'Reads like a personal request',
  privacy: 'Has personal details',
  near_duplicate: 'Close to a public petition',
  new_account: 'First post of a new account',
  burst: 'One of several similar posts this hour',
};

/** A post held for review: hidden since it was created, until an admin decides. */
export function isHeld(p: Petition): boolean {
  return p.displayStatus === 'hidden' && p.hiddenReason === 'review';
}

const OUTCOMES: readonly { value: string; label: string }[] = [
  { value: 'replied', label: 'Reply recorded' },
  { value: 'accepted', label: 'Accepted' },
  { value: 'implemented', label: 'Implemented' },
  { value: 'declined', label: 'Declined' },
];

type DialogKind = 'hide' | 'merge' | 'place' | 'reply' | 'move' | 'links';

/** The badge colour of a link's status. */
const LINK_STATUS_VARIANT: Record<string, 'pending' | 'resolved' | 'outline'> = {
  proposed: 'pending', approved: 'resolved', rejected: 'outline',
};
const LINK_STATUS_LABEL: Record<string, string> = {
  proposed: 'Proposed', approved: 'Approved', rejected: 'Rejected',
};

/** The server's rule for a reply's source: https, a host, no user info. */
export function validSourceUrl(raw: string): boolean {
  if (raw.length > 500) return false;
  try {
    const u = new URL(raw);
    return u.protocol === 'https:' && !!u.hostname && !u.username && !u.password;
  } catch {
    return false;
  }
}

/**
 * Petitions (`/admin/petitions`): Makkal Arangam moderation. An admin decides
 * on posts held for review (publish, merge, or do not publish with a reason;
 * nothing is ever released by a timer), hides or republishes a petition, merges duplicates (and undoes it), corrects the
 * department, place (one district, statewide, or 2 to 10 districts; a scope
 * change is confirmed with the signature count) and topic, records a reply
 * given elsewhere, with its source, and
 * moves a post about a problem at one place to Report an issue (a report under
 * the author's account; the petition is hidden with a link to it).
 * Official links: the daily review proposes links to official records
 * ("Links to review"); an admin approves or rejects each, or adds one (public
 * at once). Only approved links of a published petition are public.
 * The citizen's words are never edited and nothing here deletes a petition.
 */
@Component({
  selector: 'app-admin-petitions',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    RouterLink, DashboardPageComponent, PageHeaderComponent, AdminNavComponent, AsyncComponent, DataTableComponent,
    DataTableCellDirective, FilterChipsComponent, FilterTagComponent, DialogComponent, ComboboxComponent, NoticeComponent,
    HlmBadge, HlmButton, HlmDropdownMenuImports, HlmLabel, HlmTextarea, InputDirective, SelectDirective, LucideEllipsis,
    ListCardComponent,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [bordered]="false" [title]="i18n.t('Petitions')"
        [description]="i18n.t('Moderate Makkal Arangam petitions: hide or merge them, set the department and place, and record replies. A petition’s words are never edited.')" />
      <app-admin-nav active="petitions" />

      <ui-filter-chips controlled [options]="viewChips()" [value]="view()" [ariaLabel]="i18n.t('Filter petitions')" (picked)="pickView($event)" />

      <ui-async [state]="state()" [skeletonRows]="4" [errorText]="i18n.t('Could not load petitions.')" (retry)="reload()">
        <ui-data-table mode="server" [columns]="columns()" [rows]="rows()" [rowKey]="byId" [total]="total()"
          [page]="list.page()" (pageChange)="list.go($event)" [pageSize]="list.pageSize()" (pageSizeChange)="list.setPageSize($event)"
          [pageSizes]="list.pageSizes" [loading]="loading()" [caption]="i18n.t('Petitions')"
          [emptyText]="i18n.t('No petitions match these filters.')">
          <ng-template uiCell="petition" let-p>
            <div class="ap-cell">
              <a class="ap-title" [routerLink]="['/makkal-arangam', p.id]">{{ p.title }}</a>
              <div class="ap-badges">
                <span hlmBadge [variant]="pill(p).variant">{{ i18n.t(pill(p).label) }}</span>
                @if (p.openFlags) {
                  <span hlmBadge variant="critical">{{ p.openFlags }} {{ p.openFlags === 1 ? i18n.t('flag') : i18n.t('flags') }}</span>
                }
                @if (held(p)) {
                  <span hlmBadge variant="pending">{{ i18n.t('Held for review') }}</span>
                  @for (r of p.reviewReasons ?? []; track r) {
                    <span hlmBadge variant="outline">{{ reviewReasonLabel(r) }}</span>
                  }
                } @else if (p.displayStatus === 'hidden' && p.hiddenReason) {
                  <span hlmBadge variant="outline">{{ reasonLabel(p.hiddenReason) }}</span>
                }
                @if (p.proposedLinks) {
                  <span hlmBadge variant="pending">{{ i18n.tf(p.proposedLinks === 1 ? '{n} link to review' : '{n} links to review', { n: p.proposedLinks }) }}</span>
                }
                @if (p.movedIssueId) {
                  <a hlmBadge variant="outline" [routerLink]="['/issues', p.movedIssueId]">{{ i18n.tf('Moved to report #{id}', { id: p.movedIssueId }) }}</a>
                }
                @if (p.mergedIntoId) {
                  <a hlmBadge variant="outline" [routerLink]="['/makkal-arangam', p.mergedIntoId]">{{ i18n.tf('Merged into #{id}', { id: p.mergedIntoId }) }}</a>
                }
              </div>
              <p class="ap-meta">
                #{{ p.id }} · {{ author(p) }} ·
                <span [class.ap-missing]="!place(p)">{{ place(p) || i18n.t('No place set') }}</span> ·
                <span [class.ap-missing]="!p.departmentName">{{ i18n.pick(p.departmentName ?? '', p.departmentNameLocal) || i18n.t('No department set') }}</span> ·
                @if (p.topicName) { {{ i18n.pick(p.topicName, p.topicNameLocal) }} · }
                {{ p.signatureCount }} {{ i18n.t(p.signatureCount === 1 ? 'signature' : 'signatures') }} ·
                {{ date(p.createdAt) }}
              </p>
            </div>
          </ng-template>
          <ng-template uiCell="actions" let-p>
            <button hlmBtn variant="outline" size="icon-sm" type="button" [hlmDropdownMenuTrigger]="rowMenu"
              [hlmDropdownMenuTriggerData]="{ $implicit: p }" [disabled]="busy()"
              [attr.aria-label]="i18n.tf('Actions for petition #{id}', { id: p.id })">
              <svg lucideEllipsis class="h-4 w-4" aria-hidden="true"></svg>
            </button>
          </ng-template>
        </ui-data-table>
      </ui-async>
    </ui-dashboard-page>

    <ng-template #rowMenu let-p>
      <hlm-dropdown-menu class="ap-menu">
        @if (held(p)) {
          <button hlmDropdownMenuItem (triggered)="publishHeld(p)">{{ i18n.t('Publish') }}</button>
          <button hlmDropdownMenuItem (triggered)="open('merge', p)">{{ i18n.t('Merge into…') }}</button>
          <button hlmDropdownMenuItem (triggered)="open('place', p)">{{ i18n.t('Set place and department') }}</button>
          <button hlmDropdownMenuItem (triggered)="open('move', p)">{{ i18n.t('Move to report…') }}</button>
          <button hlmDropdownMenuItem (triggered)="open('links', p)">{{ i18n.t('Official links…') }}</button>
          <button hlmDropdownMenuItem (triggered)="open('hide', p)">{{ i18n.t('Do not publish…') }}</button>
        } @else {
        @switch (p.displayStatus) {
          @case ('hidden') {
            <button hlmDropdownMenuItem (triggered)="publishAgain(p)">{{ i18n.t('Publish again') }}</button>
            <button hlmDropdownMenuItem (triggered)="open('place', p)">{{ i18n.t('Set place and department') }}</button>
            @if (!p.movedIssueId) {
              <button hlmDropdownMenuItem (triggered)="open('move', p)">{{ i18n.t('Move to report…') }}</button>
            }
            <button hlmDropdownMenuItem (triggered)="open('links', p)">{{ i18n.t('Official links…') }}</button>
          }
          @case ('merged') {
            <button hlmDropdownMenuItem (triggered)="publishAgain(p)">{{ i18n.t('Undo merge') }}</button>
          }
          @default {
            <button hlmDropdownMenuItem (triggered)="open('reply', p)">{{ i18n.t('Record a reply') }}</button>
            <button hlmDropdownMenuItem (triggered)="open('place', p)">{{ i18n.t('Set place and department') }}</button>
            <button hlmDropdownMenuItem (triggered)="open('merge', p)">{{ i18n.t('Merge into…') }}</button>
            <button hlmDropdownMenuItem (triggered)="open('move', p)">{{ i18n.t('Move to report…') }}</button>
            <button hlmDropdownMenuItem (triggered)="open('links', p)">{{ i18n.t('Official links…') }}</button>
            <button hlmDropdownMenuItem (triggered)="open('hide', p)">{{ i18n.t('Hide') }}</button>
          }
        }
        }
      </hlm-dropdown-menu>
    </ng-template>

    <!-- Hide -->
    <ui-dialog [open]="dialog() === 'hide'" (closed)="close()" [title]="i18n.t('Hide petition')"
      [description]="targetLine()" [closeLabel]="i18n.t('Close')">
      @if (dialog() === 'hide') {
        <div class="ap-field">
          <label hlmLabel for="ap-reason">{{ i18n.t('Reason') }}</label>
          <select hlmSelect id="ap-reason" (change)="reason.set($any($event.target).value)">
            @for (r of reasons; track r.value) {
              <option [value]="r.value" [selected]="reason() === r.value">{{ i18n.t(r.label) }}</option>
            }
          </select>
          <p class="ap-hint">{{ i18n.t('The author is told this reason. Hiding can be undone.') }}</p>
        </div>
      }
      <div uiDialogFooter>
        <button hlmBtn variant="outline" type="button" (click)="close()">{{ i18n.t('Cancel') }}</button>
        <button hlmBtn type="button" (click)="submitHide()" [disabled]="busy()">{{ i18n.t('Hide petition') }}</button>
      </div>
    </ui-dialog>

    <!-- Merge -->
    <ui-dialog [open]="dialog() === 'merge'" (closed)="close()" [title]="i18n.t('Merge into another petition')"
      [description]="targetLine()" [closeLabel]="i18n.t('Close')">
      @if (dialog() === 'merge') {
        <div class="ap-field">
          <label hlmLabel for="ap-merge">{{ i18n.t('Petition to keep') }}</label>
          <ui-combobox inputId="ap-merge" [options]="mergeOptions()" [value]="mergeText()"
            [placeholder]="i18n.t('Search petitions…')" (valueChange)="onMergeText($event)" />
          <p class="ap-hint">{{ i18n.t('Only public petitions are listed. One person counts once, and a merge can be undone.') }}</p>
        </div>
      }
      <div uiDialogFooter>
        <button hlmBtn variant="outline" type="button" (click)="close()">{{ i18n.t('Cancel') }}</button>
        <button hlmBtn type="button" (click)="submitMerge()" [disabled]="busy() || !mergeTarget()">{{ i18n.t('Merge') }}</button>
      </div>
    </ui-dialog>

    <!-- Move to report -->
    <ui-dialog [open]="dialog() === 'move'" (closed)="close()" [title]="i18n.t('Move to Report an issue')"
      [description]="targetLine()" [closeLabel]="i18n.t('Close')">
      @if (dialog() === 'move') {
        <p class="ap-hint ap-field">{{ i18n.t('For a problem at one place, such as a pothole, a broken streetlight or a blocked drain. The report is filed under the author’s account with their words, the petition is hidden with a link to it, and the author is told.') }}</p>
        <div class="ap-field">
          <label hlmLabel for="ap-move-cat">{{ i18n.t('Report category') }}</label>
          <select hlmSelect id="ap-move-cat" required (change)="moveCategory.set($any($event.target).value)">
            <option value="" [selected]="!moveCategory()" disabled>{{ i18n.t('Choose a category') }}</option>
            @for (c of categories(); track c.slug) {
              <option [value]="c.slug" [selected]="moveCategory() === c.slug">{{ i18n.pick(c.name, c.nameLocal) }}</option>
            }
          </select>
          @if (moveSensitive()) {
            <p class="ap-hint">{{ i18n.t('This category is confidential: the report will be private to the author and staff.') }}</p>
          }
        </div>
        <div class="ap-field">
          <label hlmLabel for="ap-move-district">{{ i18n.t('District') }}</label>
          <select hlmSelect id="ap-move-district" (change)="moveDistrict.set($any($event.target).value)">
            <option value="" [selected]="!moveDistrict()">{{ i18n.t('No district') }}</option>
            @for (d of districts(); track d.id) {
              <option [value]="'' + d.id" [selected]="moveDistrict() === '' + d.id">{{ i18n.pick(d.name, d.nameLocal) }}</option>
            }
          </select>
        </div>
        <div class="ap-field">
          <label hlmLabel for="ap-move-where">{{ i18n.t('Where is the problem?') }}</label>
          <input hlmInput id="ap-move-where" maxlength="300" [value]="moveLocation()" (input)="moveLocation.set($any($event.target).value)" />
        </div>
        <div class="ap-field">
          <label hlmLabel for="ap-move-title">{{ i18n.t('Report title') }}</label>
          <input hlmInput id="ap-move-title" maxlength="200" [value]="moveTitle()" (input)="moveTitle.set($any($event.target).value)" />
          <p class="ap-hint">{{ i18n.t('Publishing the petition again undoes the hide; the report stays with the author.') }}</p>
        </div>
      }
      <div uiDialogFooter>
        <button hlmBtn variant="outline" type="button" (click)="close()">{{ i18n.t('Cancel') }}</button>
        <button hlmBtn type="button" (click)="submitMove()" [disabled]="busy() || !moveValid()">{{ i18n.t('Move to report') }}</button>
      </div>
    </ui-dialog>

    <!-- Place and department -->
    <ui-dialog [open]="dialog() === 'place'" (closed)="close()" [title]="i18n.t('Set place and department')"
      [description]="targetLine()" [closeLabel]="i18n.t('Close')">
      @if (dialog() === 'place') {
        <div class="ap-field">
          <label hlmLabel for="ap-dept">{{ i18n.t('Department') }}</label>
          <select hlmSelect id="ap-dept" (change)="department.set($any($event.target).value)">
            <option value="" [selected]="!department()">{{ i18n.t('No department set') }}</option>
            @for (d of departments(); track d.id) {
              <option [value]="d.id" [selected]="department() === d.id">{{ i18n.pick(d.name, d.nameLocal) }}</option>
            }
          </select>
        </div>
        <div class="ap-field">
          <label hlmLabel for="ap-place">{{ i18n.t('District') }}</label>
          <select hlmSelect id="ap-place" (change)="placeValue.set($any($event.target).value)">
            <option value="" [selected]="!placeValue()">{{ i18n.t('No place set') }}</option>
            <option value="statewide" [selected]="placeValue() === 'statewide'">{{ i18n.t('Statewide') }}</option>
            <option value="several" [selected]="placeValue() === 'several'">{{ i18n.t('Several districts') }}</option>
            @for (d of districts(); track d.id) {
              <option [value]="'' + d.id" [selected]="placeValue() === '' + d.id">{{ i18n.pick(d.name, d.nameLocal) }}</option>
            }
          </select>
        </div>
        @if (placeValue() === 'several') {
          <div class="ap-field">
            <label hlmLabel for="ap-several">{{ i18n.t('Districts') }}</label>
            <select hlmSelect id="ap-several" aria-describedby="ap-several-hint" [disabled]="placeDistricts().length >= maxDistricts"
              (change)="addDistrict($any($event.target))">
              <option value="" selected>{{ i18n.t('Add a district…') }}</option>
              @for (d of districtsLeft(); track d.id) {
                <option [value]="'' + d.id">{{ i18n.pick(d.name, d.nameLocal) }}</option>
              }
            </select>
            @if (chosenDistricts().length) {
              <div class="ap-tags">
                @for (d of chosenDistricts(); track d.id) {
                  <ui-filter-tag [removeLabel]="i18n.tf('Remove {name}', { name: d.label })" (remove)="removeDistrict(d.id)">{{ d.label }}</ui-filter-tag>
                }
              </div>
            }
            <p class="ap-hint" id="ap-several-hint" [class.ap-error]="!severalOk()">
              {{ i18n.t('Choose 2 to 10 districts. The petition then counts as statewide and uses the statewide community goals.') }}
            </p>
          </div>
        }
        <div class="ap-field">
          <label hlmLabel for="ap-area">{{ i18n.t('Area (optional)') }}</label>
          <input hlmInput id="ap-area" maxlength="80" [value]="area()" (input)="area.set($any($event.target).value)" />
        </div>
        <div class="ap-field">
          <label hlmLabel for="ap-topic">{{ i18n.t('Topic') }}</label>
          <select hlmSelect id="ap-topic" (change)="topic.set($any($event.target).value)">
            <option value="" [selected]="!topic()">{{ i18n.t('No topic set') }}</option>
            @for (t of topics(); track t.slug) {
              <option [value]="t.slug" [selected]="topic() === t.slug">{{ i18n.pick(t.name, t.nameLocal) }}</option>
            }
          </select>
        </div>
      }
      <div uiDialogFooter>
        <button hlmBtn variant="outline" type="button" (click)="close()">{{ i18n.t('Cancel') }}</button>
        <button hlmBtn type="button" (click)="submitPlace()" [disabled]="busy() || !placeChanges()">{{ i18n.t('Save') }}</button>
      </div>
    </ui-dialog>

    <!-- Official links -->
    <ui-dialog [open]="dialog() === 'links'" (closed)="close()" size="lg" [title]="i18n.t('Official links')"
      [description]="targetLine()" [closeLabel]="i18n.t('Close')">
      @if (dialog() === 'links') {
        <p class="ap-hint ap-field">{{ i18n.t('Approved links are public on the petition’s information page while it is published. Links proposed by the daily review wait for you here. Never link a page for a sum of money.') }}</p>
        <ui-async [state]="linksState()" [skeletonRows]="2" [errorText]="i18n.t('Could not load the links.')"
          [emptyText]="i18n.t('No links yet.')" (retry)="loadLinks()">
          <ul class="ap-links" [attr.aria-label]="i18n.t('Official links')">
            @for (l of links(); track l.id) {
              <li>
                <ui-list-card dense [level]="3" [title]="l.label || linkFallback(l)" [description]="l.problem ? i18n.tf('Cannot be shown: {why}', { why: l.problem }) : ''" asideCompact>
                  <ng-container badges>
                    <span hlmBadge [variant]="linkVariant(l.status)">{{ i18n.t(linkStatus(l.status)) }}</span>
                    <span hlmBadge variant="outline">{{ i18n.t(kindLabel(l.targetType)) }}</span>
                  </ng-container>
                  <ng-container meta>
                    <span>{{ i18n.t(relationLabel(l.relation)) }}</span>
                    <span>{{ i18n.t(l.origin === 'admin' ? 'Added by an admin' : 'Proposed by the daily review') }}</span>
                    <a class="ap-source" [href]="l.sourceUrl" target="_blank" rel="noopener noreferrer">{{ l.sourceTitle || hostOf(l.sourceUrl) }}</a>
                    @if (l.sourceDate) { <span>{{ l.sourceDate }}</span> }
                    @if (l.sourcePage) { <span>{{ i18n.tf('Page {page}', { page: l.sourcePage }) }}</span> }
                  </ng-container>
                  <div aside class="ap-link-actions">
                    @if (l.status !== 'approved') {
                      <button hlmBtn size="sm" type="button" [disabled]="busy() || !!l.problem" (click)="reviewLink(l, 'approved')">{{ i18n.t('Approve') }}</button>
                    }
                    @if (l.status !== 'rejected') {
                      <button hlmBtn size="sm" variant="outline" type="button" [disabled]="busy()" (click)="reviewLink(l, 'rejected')">
                        {{ i18n.t(l.status === 'approved' ? 'Withdraw' : 'Reject') }}
                      </button>
                    }
                  </div>
                </ui-list-card>
              </li>
            }
          </ul>
        </ui-async>

        <section class="ap-add" [attr.aria-label]="i18n.t('Add a link')">
          <h3 class="ap-add-title">{{ i18n.t('Add a link') }}</h3>
          <div class="ap-grid">
            <div class="ap-field">
              <label hlmLabel for="ap-link-type">{{ i18n.t('Links to') }}</label>
              <select hlmSelect id="ap-link-type" (change)="linkType.set($any($event.target).value)">
                @for (k of linkKinds; track k.value) {
                  <option [value]="k.value" [selected]="linkType() === k.value">{{ i18n.t(k.label) }}</option>
                }
              </select>
            </div>
            @if (linkType() !== 'source') {
              <div class="ap-field">
                <label hlmLabel for="ap-link-id">{{ i18n.t('Record id') }}</label>
                <input hlmInput id="ap-link-id" inputmode="numeric" maxlength="10" [value]="linkTargetId()"
                  aria-describedby="ap-link-id-hint" (input)="linkTargetId.set($any($event.target).value)" />
                <p class="ap-hint" id="ap-link-id-hint">{{ i18n.t('The number in the record’s NammaTN address, e.g. /hospitals/123.') }}</p>
              </div>
            }
            <div class="ap-field">
              <label hlmLabel for="ap-link-rel">{{ i18n.t('Relation') }}</label>
              <select hlmSelect id="ap-link-rel" (change)="linkRelation.set($any($event.target).value)">
                @for (r of linkRelations; track r.value) {
                  <option [value]="r.value" [selected]="linkRelation() === r.value">{{ i18n.t(r.label) }}</option>
                }
              </select>
            </div>
          </div>
          <div class="ap-field">
            <label hlmLabel for="ap-link-url">{{ i18n.t('Official source link') }}</label>
            <input hlmInput id="ap-link-url" type="url" maxlength="1000" required placeholder="https://" [value]="linkUrl()"
              aria-describedby="ap-link-url-hint" [attr.aria-invalid]="linkUrl() && !linkUrlOk() ? true : null"
              (input)="linkUrl.set($any($event.target).value)" />
            <p class="ap-hint" id="ap-link-url-hint" [class.ap-error]="linkUrl() && !linkUrlOk()">
              {{ i18n.t('Required. An https link on a .tn.gov.in, .gov.in or .nic.in site.') }}
            </p>
          </div>
          <div class="ap-field">
            <label hlmLabel for="ap-link-title">{{ i18n.t(linkType() === 'source' ? 'Source title' : 'Source title (optional)') }}</label>
            <input hlmInput id="ap-link-title" maxlength="300" [value]="linkTitle()" (input)="linkTitle.set($any($event.target).value)"
              [attr.aria-invalid]="linkMoney() ? true : null" aria-describedby="ap-link-money" />
          </div>
          <div class="ap-grid">
            <div class="ap-field">
              <label hlmLabel for="ap-link-date">{{ i18n.t('Source date (optional)') }}</label>
              <input hlmInput id="ap-link-date" type="date" [value]="linkDate()" (input)="linkDate.set($any($event.target).value)" />
            </div>
            <div class="ap-field">
              <label hlmLabel for="ap-link-page">{{ i18n.t('Page (optional)') }}</label>
              <input hlmInput id="ap-link-page" maxlength="40" [value]="linkPage()" (input)="linkPage.set($any($event.target).value)" />
            </div>
          </div>
          <p class="ap-hint" id="ap-link-money" [class.ap-error]="linkMoney()">
            {{ i18n.t('No money: a title or page that mentions an amount is refused, and so is a record whose name does.') }}
          </p>
          <div class="ap-add-actions">
            <button hlmBtn type="button" (click)="addLink()" [disabled]="busy() || !linkValid()">{{ i18n.t('Add link') }}</button>
          </div>
        </section>
      }
      <div uiDialogFooter>
        <button hlmBtn variant="outline" type="button" (click)="close()">{{ i18n.t('Close') }}</button>
      </div>
    </ui-dialog>

    <!-- Reply -->
    <ui-dialog [open]="dialog() === 'reply'" (closed)="close()" [title]="i18n.t('Record a reply')"
      [description]="targetLine()" [closeLabel]="i18n.t('Close')">
      @if (dialog() === 'reply') {
        @if (target()?.response) {
          <ui-notice class="ap-field" tone="warn" [title]="i18n.tf('This petition already has a reply ({who}). Saving replaces it.', { who: target()?.responderName ?? '' })" />
        }
        <div class="ap-field">
          <label hlmLabel for="ap-outcome">{{ i18n.t('Outcome') }}</label>
          <select hlmSelect id="ap-outcome" (change)="outcome.set($any($event.target).value)">
            @for (o of outcomes; track o.value) {
              <option [value]="o.value" [selected]="outcome() === o.value">{{ i18n.t(o.label) }}</option>
            }
          </select>
        </div>
        <div class="ap-field">
          <label hlmLabel for="ap-response">{{ i18n.t('What the department said') }}</label>
          <textarea hlmTextarea id="ap-response" rows="4" maxlength="4000" required [value]="response()"
            aria-describedby="ap-response-hint" (input)="response.set($any($event.target).value)"></textarea>
          <p class="ap-hint" id="ap-response-hint">{{ i18n.t('10 to 4,000 characters.') }}</p>
        </div>
        <div class="ap-field">
          <label hlmLabel for="ap-source">{{ i18n.t('Source link') }}</label>
          <input hlmInput id="ap-source" type="url" maxlength="500" required placeholder="https://" [value]="sourceUrl()"
            aria-describedby="ap-source-hint" [attr.aria-invalid]="sourceUrl() && !sourceOk() ? true : null"
            (input)="sourceUrl.set($any($event.target).value)" />
          <p class="ap-hint" id="ap-source-hint" [class.ap-error]="sourceUrl() && !sourceOk()">
            {{ i18n.t('Required. An https link to where the department said this.') }}
          </p>
        </div>
        <section class="ap-preview" [attr.aria-label]="i18n.t('Preview on the petition page')">
          <p class="ap-preview-label">{{ i18n.t('Preview on the petition page') }}</p>
          <p class="ap-preview-by">
            <span hlmBadge [variant]="outcomePill().variant">{{ i18n.t(outcomePill().label) }}</span>
            <strong>{{ i18n.t('Recorded by NammaTN') }}</strong>
          </p>
          <p class="ap-preview-body">{{ response().trim() || '—' }}</p>
          @if (sourceOk()) { <p class="ap-preview-source">{{ sourceUrl().trim() }}</p> }
        </section>
      }
      <div uiDialogFooter>
        <button hlmBtn variant="outline" type="button" (click)="close()">{{ i18n.t('Cancel') }}</button>
        <button hlmBtn type="button" (click)="submitReply()" [disabled]="busy() || !replyValid()">{{ i18n.t('Record reply') }}</button>
      </div>
    </ui-dialog>
  `,
  styles: [`
    ui-filter-chips { display: block; min-width: 0; }
    /* The table cell is nowrap by default; titles must wrap, Tamil ones included. */
    .ap-cell { min-width: 0; white-space: normal; overflow-wrap: anywhere; }
    .ap-title { font-weight: 650; color: var(--text-primary); text-decoration: none; }
    .ap-title:hover { text-decoration: underline; }
    .ap-badges { display: flex; flex-wrap: wrap; gap: var(--ds-space-2xs); margin-top: var(--ds-space-2xs); }
    .ap-badges [hlmBadge] { white-space: normal; height: auto; }
    .ap-meta { margin: var(--ds-space-2xs) 0 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .ap-missing { color: var(--status-critical-text); }
    .ap-field { display: flex; flex-direction: column; gap: var(--ds-space-2xs); margin-bottom: var(--ds-space-sm); }
    .ap-field:last-child { margin-bottom: 0; }
    .ap-hint { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .ap-error { color: var(--status-critical-text); }
    .ap-tags { display: flex; flex-wrap: wrap; gap: var(--ds-space-2xs); }
    .ap-preview { border: 1px solid var(--border-default); border-radius: var(--ds-radius-md); padding: var(--ds-space-sm) var(--ds-space-md); overflow-wrap: anywhere; }
    .ap-preview p { margin: 0; }
    .ap-preview-label { font-size: var(--ds-text-micro); font-weight: 700; color: var(--text-muted); }
    .ap-preview-by { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-xs); margin-block: var(--ds-space-2xs) !important; }
    .ap-preview-body { white-space: pre-line; }
    .ap-links { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    .ap-source { color: inherit; text-decoration: underline; overflow-wrap: anywhere; position: relative; z-index: 1; }
    .ap-link-actions { display: flex; flex-wrap: wrap; gap: var(--ds-space-2xs); }
    .ap-add { margin-top: var(--ds-space-md); padding-top: var(--ds-space-md); border-top: 1px solid var(--border-default); }
    .ap-add-title { margin: 0 0 var(--ds-space-sm); font-size: var(--ds-text-card-title); font-weight: var(--ds-text-card-title-weight); line-height: var(--ds-text-card-title-leading); }
    .ap-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(12rem, 1fr)); gap: 0 var(--ds-space-sm); }
    .ap-add-actions { display: flex; justify-content: flex-end; margin-top: var(--ds-space-sm); }
    .ap-preview-source { margin-top: var(--ds-space-2xs) !important; font-size: var(--ds-text-meta); color: var(--text-secondary); }
  `],
})
export class AdminPetitionsComponent {
  readonly i18n = injectAdminI18n();
  private readonly api = inject(AdminPetitionsService);
  private readonly publicApi = inject(PetitionService);
  private readonly confirm = inject(ConfirmService);
  private readonly toast = inject(ToastService);

  readonly reasons = HIDE_REASONS;
  readonly outcomes = OUTCOMES;
  readonly byId = (p: Petition): number => p.id;

  // ── the list ──
  readonly list = urlListState({ view: 'all' }, { pageSize: 12, pageSizes: [12, 24, 48] });
  readonly view = computed<AdminPetitionView>(() => {
    const v = this.list.filters().view;
    return VIEWS.some((x) => x.value === v) ? (v as AdminPetitionView) : 'all';
  });
  private readonly version = signal(0);
  private readonly result = signal<PetitionPage | null>(null);
  readonly loading = signal(true);
  private readonly failed = signal(false);
  readonly rows = computed(() => this.result()?.items ?? []);
  readonly total = computed(() => this.result()?.total ?? 0);
  readonly state = computed<AsyncState>(() =>
    this.failed() ? 'error' : this.result() ? 'ready' : 'loading');
  /** Posts waiting for review, from the last page loaded (the server counts them). */
  readonly heldCount = computed(() => this.result()?.held ?? null);
  /** Petitions with links the daily review proposed, likewise counted by the server. */
  readonly linksCount = computed(() => this.result()?.linksToReview ?? null);
  readonly viewChips = computed<FilterChipOption[]>(() => VIEWS.map((v) => ({
    value: v.value, label: this.i18n.t(v.label),
    count: v.value === 'held' ? this.heldCount() : v.value === 'links' ? this.linksCount() : null,
  })));
  readonly columns = computed<DataTableColumn<Petition>[]>(() => [
    { key: 'petition', header: this.i18n.t('Petition') },
    { key: 'actions', header: this.i18n.t('Actions'), align: 'end' },
  ]);

  // ── the open dialog and its form ──
  readonly dialog = signal<DialogKind | null>(null);
  readonly target = signal<Petition | null>(null);
  readonly busy = signal(false);
  readonly targetLine = computed(() => {
    const p = this.target();
    return p ? `#${p.id} · ${p.title}` : '';
  });
  readonly reason = signal('vague');
  readonly department = signal('');
  readonly placeValue = signal('');
  /** The districts of a petition across several ("several" in the place select). */
  readonly placeDistricts = signal<number[]>([]);
  readonly maxDistricts = 10;
  readonly severalOk = computed(() => this.placeDistricts().length >= 2 && this.placeDistricts().length <= this.maxDistricts);
  readonly area = signal('');
  readonly topic = signal('');
  readonly outcome = signal('replied');
  readonly response = signal('');
  readonly sourceUrl = signal('');
  readonly sourceOk = computed(() => validSourceUrl(this.sourceUrl().trim()));
  readonly replyValid = computed(() => {
    const n = [...this.response().trim()].length;
    return n >= 10 && n <= 4000 && this.sourceOk();
  });
  readonly outcomePill = computed(() => statusPill(this.outcome()));

  // ── move to report ──
  readonly moveCategory = signal('');
  readonly moveDistrict = signal('');
  readonly moveLocation = signal('');
  readonly moveTitle = signal('');
  readonly moveSensitive = computed(() => !!this.categories().find((c) => c.slug === this.moveCategory())?.confidential);
  readonly moveValid = computed(() =>
    !!this.moveCategory() && !!this.moveTitle().trim() && (!!this.moveDistrict() || !!this.moveLocation().trim()));

  /** Only the fields the admin changed; null when nothing did, or the district list is incomplete. */
  readonly placeChanges = computed<PetitionPlaceUpdate | null>(() => {
    const p = this.target();
    if (!p) return null;
    const out: PetitionPlaceUpdate = {};
    if (this.department() !== (p.departmentSlug ?? '')) out.departmentSlug = this.department();
    const place = this.placeValue();
    if (place === 'several') {
      if (!this.severalOk()) return null;
      const ids = [...this.placeDistricts()].sort((a, b) => a - b);
      const had = (p.districts ?? []).map((d) => d.id).sort((a, b) => a - b);
      if (ids.join() !== had.join()) out.districtIds = ids;
    } else if (place !== placeOf(p)) {
      if (place === 'statewide') {
        out.statewide = true;
        // From several districts: plain statewide drops the list.
        if (p.districts?.length) out.districtIds = [];
      } else {
        out.statewide = false;
        out.districtId = Number(place);
      }
    }
    if (this.topic() !== (p.topic ?? '')) out.topic = this.topic();
    // The listed area has contact details masked, so it is only sent when edited.
    if (this.area().trim() !== (p.area ?? '')) out.area = this.area().trim();
    return Object.keys(out).length ? out : null;
  });

  // ── official links ──
  readonly linkKinds = LINK_KINDS;
  readonly linkRelations = LINK_RELATIONS;
  readonly links = signal<PetitionLink[]>([]);
  readonly linksState = signal<AsyncState>('loading');
  readonly linkType = signal('hospital');
  readonly linkTargetId = signal('');
  readonly linkRelation = signal('serves_area');
  readonly linkUrl = signal('');
  readonly linkTitle = signal('');
  readonly linkDate = signal('');
  readonly linkPage = signal('');
  readonly linkUrlOk = computed(() => officialSourceUrl(this.linkUrl().trim()));
  readonly linkMoney = computed(() => mentionsMoney(this.linkTitle()) || mentionsMoney(this.linkPage()));
  readonly linkValid = computed(() => {
    const source = this.linkType() === 'source';
    return this.linkUrlOk() && !this.linkMoney()
      && (source ? !!this.linkTitle().trim() : /^[1-9][0-9]{0,9}$/.test(this.linkTargetId().trim()));
  });

  // ── merge search ──
  readonly mergeText = signal('');
  private readonly mergeFound = signal<Petition[]>([]);
  private readonly mergeSearch = new Subject<{ q: string; wait: number }>();
  readonly mergeOptions = computed<ComboboxOption[]>(() =>
    this.mergeFound().filter((p) => p.id !== this.target()?.id).map((p) => ({ value: mergeLabel(p) })));
  readonly mergeTarget = computed(() =>
    this.mergeFound().find((p) => p.id !== this.target()?.id && mergeLabel(p) === this.mergeText()) ?? null);

  private readonly departmentsApi = inject(DepartmentService);
  private readonly jurisdiction = inject(JurisdictionService);
  readonly departments = toSignal(this.departmentsApi.catalog().pipe(catchError(() => of([]))), { initialValue: [] });
  readonly districts = toSignal(this.jurisdiction.districts().pipe(catchError(() => of([]))), { initialValue: [] });
  readonly topics = toSignal(this.publicApi.topics().pipe(catchError(() => of([] as PetitionTopic[]))), { initialValue: [] });
  /** The districts not yet in the list, for "Add a district…". */
  readonly districtsLeft = computed(() => this.districts().filter((d) => !this.placeDistricts().includes(d.id)));
  readonly chosenDistricts = computed(() => this.placeDistricts().map((id) => {
    const d = this.districts().find((x) => x.id === id) ?? this.target()?.districts?.find((x) => x.id === id);
    return { id, label: d ? this.i18n.pick(d.name, d.nameLocal) : `#${id}` };
  }));
  private readonly issuesApi = inject(IssueService);
  readonly categories = toSignal(this.issuesApi.categories().pipe(catchError(() => of([]))), { initialValue: [] });

  constructor() {
    // Status pills, place and author wording are shared with the public pages.
    injectPetitionsI18n();
    const query = computed(() => ({ view: this.view(), page: this.list.page(), size: this.list.pageSize(), version: this.version() }));
    toObservable(query).pipe(
      switchMap((q) => {
        this.loading.set(true);
        this.failed.set(false);
        return this.api.list(q.view, q.page, q.size).pipe(catchError(() => of(null)));
      }),
      takeUntilDestroyed(),
    ).subscribe((page) => {
      this.loading.set(false);
      if (!page) {
        this.failed.set(true);
        return;
      }
      this.result.set(page);
      // An action can empty the last page; step back to the new last one.
      if (!page.items.length && page.total && page.page > 1) this.list.go(Math.ceil(page.total / page.pageSize));
    });

    this.mergeSearch.pipe(
      debounce((s) => timer(s.wait)),
      switchMap((s) => this.publicApi.list({ q: s.q, pageSize: 48 }).pipe(map((r) => r.items), catchError(() => of([] as Petition[])))),
      takeUntilDestroyed(),
    ).subscribe((items) => this.mergeFound.set(items));
  }

  reload(): void {
    this.version.update((v) => v + 1);
  }

  pickView(view: string): void {
    // Re-picking the current chip fetches nothing, so keep its rows.
    if (view === this.view()) return;
    this.result.set(null);
    this.list.setFilters({ view });
  }

  pill(p: Petition) {
    return statusPill(p.displayStatus);
  }

  /** First name only: the district beside it is the petition's, not the author's. */
  author(p: Petition): string {
    return p.authorFirstName && p.authorFirstName !== 'Citizen' ? p.authorFirstName : this.i18n.t('Citizen');
  }

  place(p: Petition): string {
    return placeLabel(p, this.i18n);
  }

  date(iso: string): string {
    return dateLabel(iso, this.i18n);
  }

  reasonLabel(reason: string): string {
    return this.i18n.t(HIDE_REASONS.find((r) => r.value === reason)?.label ?? reason);
  }

  reviewReasonLabel(reason: string): string {
    return this.i18n.t(REVIEW_REASONS[reason] ?? reason);
  }

  held(p: Petition): boolean {
    return isHeld(p);
  }

  open(kind: DialogKind, p: Petition): void {
    this.target.set(p);
    this.reason.set('vague');
    this.department.set(p.departmentSlug ?? '');
    this.placeValue.set(placeOf(p));
    this.placeDistricts.set((p.districts ?? []).map((d) => d.id));
    this.area.set(p.area ?? '');
    this.topic.set(p.topic ?? '');
    this.outcome.set('replied');
    this.response.set('');
    this.sourceUrl.set('');
    this.mergeText.set('');
    this.mergeFound.set([]);
    this.moveCategory.set('');
    this.moveDistrict.set(p.districtId ? String(p.districtId) : '');
    this.moveLocation.set(p.area ?? '');
    this.moveTitle.set(p.title);
    this.resetLinkForm();
    this.dialog.set(kind);
    if (kind === 'links') this.loadLinks();
    if (kind === 'merge') this.mergeSearch.next({ q: '', wait: 0 });
  }

  close(): void {
    // Approving or adding a link changes the list's counts.
    const reloadList = this.dialog() === 'links' && this.linksChanged;
    this.linksChanged = false;
    this.dialog.set(null);
    if (reloadList) this.reload();
  }

  // ── official links ──
  private linksChanged = false;

  loadLinks(): void {
    const p = this.target();
    if (!p) return;
    this.linksState.set('loading');
    this.api.links(p.id).subscribe({
      next: (r) => {
        if (this.target()?.id !== p.id) return;
        this.links.set(r.items);
        this.linksState.set(r.items.length ? 'ready' : 'empty');
      },
      error: () => this.linksState.set('error'),
    });
  }

  kindLabel(kind: string): string {
    return linkKindLabel(kind);
  }

  relationLabel(relation: string): string {
    return linkRelationLabel(relation);
  }

  linkStatus(status: string): string {
    return LINK_STATUS_LABEL[status] ?? status;
  }

  linkVariant(status: string): 'pending' | 'resolved' | 'outline' {
    return LINK_STATUS_VARIANT[status] ?? 'outline';
  }

  /** A link whose record no longer resolves still needs a name in the list. */
  linkFallback(l: PetitionLink): string {
    return l.targetId ? `${this.i18n.t(linkKindLabel(l.targetType))} #${l.targetId}` : l.sourceTitle || this.hostOf(l.sourceUrl);
  }

  hostOf(raw: string): string {
    try {
      return new URL(raw).hostname;
    } catch {
      return raw;
    }
  }

  /** Approves a link, or rejects one (a confirmation first: an approved link leaves public view). */
  async reviewLink(l: PetitionLink, status: 'approved' | 'rejected'): Promise<void> {
    if (this.busy()) return;
    if (status === 'rejected') {
      const name = l.label || this.linkFallback(l);
      const ok = await this.confirm.ask(l.status === 'approved' ? {
        title: this.i18n.t('Withdraw this link?'),
        message: this.i18n.tf('“{name}” leaves the information page of petition #{id}.', { name, id: l.petitionId }),
        confirmLabel: this.i18n.t('Withdraw'),
        destructive: true,
      } : {
        title: this.i18n.t('Reject this link?'),
        message: this.i18n.tf('“{name}” will not be shown on petition #{id}, and the daily review will not propose it again.', { name, id: l.petitionId }),
        confirmLabel: this.i18n.t('Reject'),
        destructive: true,
      });
      if (!ok) return;
    }
    this.busy.set(true);
    this.api.reviewLink(l.id, status).subscribe({
      next: () => {
        this.busy.set(false);
        this.linksChanged = true;
        this.toast.success(this.i18n.t(status === 'approved' ? 'Link approved. It is public while the petition is.' : 'Link rejected.'));
        this.loadLinks();
      },
      error: (e) => this.linkFail(e),
    });
  }

  addLink(): void {
    const p = this.target();
    if (!p || !this.linkValid() || this.busy()) return;
    const source = this.linkType() === 'source';
    const body: PetitionLinkInput = {
      targetType: this.linkType(),
      targetId: source ? '' : this.linkTargetId().trim(),
      relation: this.linkRelation(),
      sourceUrl: this.linkUrl().trim(),
      sourceTitle: this.linkTitle().trim(),
      sourceDate: this.linkDate(),
      sourcePage: this.linkPage().trim(),
      origin: 'admin',
    };
    this.busy.set(true);
    this.api.addLink(p.id, body).subscribe({
      next: () => {
        this.busy.set(false);
        this.linksChanged = true;
        this.resetLinkForm();
        this.toast.success(this.i18n.t('Link added. It is public while the petition is.'));
        this.loadLinks();
      },
      error: (e) => this.linkFail(e),
    });
  }

  private resetLinkForm(): void {
    this.linkType.set('hospital');
    this.linkTargetId.set('');
    this.linkRelation.set('serves_area');
    this.linkUrl.set('');
    this.linkTitle.set('');
    this.linkDate.set('');
    this.linkPage.set('');
  }

  /** A failed link action keeps the dialog open and says why. */
  private linkFail(e: unknown): void {
    this.busy.set(false);
    const detail = (e as { error?: { error?: unknown } } | null)?.error?.error;
    this.toast.error(this.i18n.t('Action failed — please try again.'),
      { description: typeof detail === 'string' ? detail : undefined });
    this.loadLinks();
  }

  onMergeText(text: string): void {
    this.mergeText.set(text);
    // A picked option arrives as its own label: keep the results it came from.
    if (!this.mergeTarget()) this.mergeSearch.next({ q: text, wait: 250 });
  }

  async submitHide(): Promise<void> {
    const p = this.target();
    if (!p || this.busy()) return;
    // A held post was never public: it is simply not published.
    const ok = await this.confirm.ask(isHeld(p) ? {
      title: this.i18n.t('Do not publish this petition?'),
      message: this.i18n.tf('“{title}” stays private to its author. The author will be told why.', { title: p.title }),
      confirmLabel: this.i18n.t('Do not publish'),
    } : {
      title: this.i18n.t('Hide this petition?'),
      message: this.i18n.tf('“{title}” leaves public view. The author will be told why.', { title: p.title }),
      confirmLabel: this.i18n.t('Hide'),
    });
    if (!ok) return;
    this.run(this.api.setVisibility(p.id, { visibility: 'hidden', reason: this.reason() }),
      () => this.i18n.t('Petition hidden. The author is being told.'));
  }

  async submitMerge(): Promise<void> {
    const p = this.target();
    const into = this.mergeTarget();
    if (!p || !into || this.busy()) return;
    const ok = await this.confirm.ask({
      title: this.i18n.t('Merge these petitions?'),
      message: this.i18n.tf(
        '“{title}” stops being public and its signatures are added to “{target}”. The author and the signers whose signatures move will be told.',
        { title: p.title, target: into.title }),
      confirmLabel: this.i18n.t('Merge'),
    });
    if (!ok) return;
    this.run(this.api.merge(p.id, into.id),
      (t) => this.i18n.tf('Merged. #{id} now has {count} signatures.', { id: t.id, count: t.signatureCount }));
  }

  /** Republishes a hidden petition, or undoes a merge (after a confirmation). */
  async publishAgain(p: Petition): Promise<void> {
    if (this.busy()) return;
    const into = p.mergedIntoId;
    if (p.displayStatus === 'merged') {
      const ok = await this.confirm.ask({
        title: this.i18n.t('Undo this merge?'),
        message: this.i18n.tf(
          '“{title}” becomes public again and its signatures are taken back from petition #{id}. The author will be told.',
          { title: p.title, id: into ?? '' }),
        confirmLabel: this.i18n.t('Undo merge'),
      });
      if (!ok) return;
    }
    this.busy.set(true);
    this.api.setVisibility(p.id, { visibility: 'published' }).subscribe({
      next: (restored) => {
        this.busy.set(false);
        this.reload();
        const done = this.i18n.tf('#{id} is public again with {count} signatures.', { id: restored.id, count: restored.signatureCount });
        if (!into) {
          this.toast.success(done);
          return;
        }
        // Say what the other petition went back to, too.
        this.publicApi.get(into).subscribe({
          next: (t) => this.toast.success(
            `${done} ${this.i18n.tf('#{id} now has {count} signatures.', { id: t.id, count: t.signatureCount })}`),
          error: () => this.toast.success(done),
        });
      },
      error: (e) => this.fail(e),
    });
  }

  /**
   * Publishes a post held for review. The server refuses (409) when a public
   * petition already asks the same in the same place; then say which, so the
   * admin can merge into it.
   */
  async publishHeld(p: Petition): Promise<void> {
    if (this.busy()) return;
    const ok = await this.confirm.ask({
      title: this.i18n.t('Publish this petition?'),
      message: this.i18n.tf('“{title}” becomes public and open for signatures. The author will be told.', { title: p.title }),
      confirmLabel: this.i18n.t('Publish'),
    });
    if (!ok) return;
    this.busy.set(true);
    this.api.setVisibility(p.id, { visibility: 'published' }).subscribe({
      next: (published) => {
        this.busy.set(false);
        this.toast.success(this.i18n.tf('#{id} is now public.', { id: published.id }));
        this.reload();
      },
      error: (e) => {
        const dup = duplicateOf(e);
        if (!dup) return this.fail(e);
        this.busy.set(false);
        this.toast.error(this.i18n.tf('Petition #{id} already asks this for the same place. Merge into it instead.', { id: dup }));
        this.reload();
      },
    });
  }

  async submitMove(): Promise<void> {
    const p = this.target();
    if (!p || !this.moveValid() || this.busy()) return;
    const ok = await this.confirm.ask({
      title: this.i18n.t('Move this petition to a report?'),
      message: this.i18n.tf('“{title}” becomes a report under its author’s account and leaves Makkal Arangam. The author will be told.', { title: p.title }),
      confirmLabel: this.i18n.t('Move to report'),
    });
    if (!ok) return;
    const district = this.moveDistrict();
    // The listed title and area have contact details masked: send them only when
    // edited, so the report keeps the author's own words otherwise.
    const title = this.moveTitle().trim();
    const location = this.moveLocation().trim();
    this.busy.set(true);
    this.api.moveToReport(p.id, {
      categorySlug: this.moveCategory(),
      districtId: district ? Number(district) : null,
      ...(location !== (p.area ?? '') ? { locationText: location } : {}),
      ...(title !== p.title ? { title } : {}),
    }).subscribe({
      next: (r) => {
        this.busy.set(false);
        this.close();
        this.toast.success(this.i18n.tf('Moved. Report #{id} was created and the author is being told.', { id: r.issueId }));
        this.reload();
      },
      error: (e) => this.fail(e),
    });
  }

  addDistrict(select: HTMLSelectElement): void {
    const id = Number(select.value);
    select.value = '';
    if (id && !this.placeDistricts().includes(id) && this.placeDistricts().length < this.maxDistricts) {
      this.placeDistricts.update((ids) => [...ids, id]);
    }
  }

  removeDistrict(id: number): void {
    this.placeDistricts.update((ids) => ids.filter((x) => x !== id));
  }

  /**
   * Saves the changed fields. A change of where the petition applies first
   * names the signatures already given for the old place: they stay, and the
   * community goal reached is worked out again for the new place.
   */
  async submitPlace(): Promise<void> {
    const p = this.target();
    const changes = this.placeChanges();
    if (!p || !changes || this.busy()) return;
    if (changes.statewide !== undefined || changes.districtId !== undefined || changes.districtIds !== undefined) {
      const ok = await this.confirm.ask({
        title: this.i18n.t('Change where this petition applies?'),
        message: this.i18n.tf(
          '#{id} has {count} signatures, given for {from}. It will apply to {to}. The signatures stay, and the community goal it has reached is worked out again for the new place.',
          { id: p.id, count: p.signatureCount, from: placeInFull(p, this.i18n) || this.i18n.t('No place set'), to: this.placeTo() }),
        confirmLabel: this.i18n.t('Change place'),
      });
      if (!ok) return;
    }
    this.run(this.api.updatePlace(p.id, changes), () => this.i18n.t('Place and department saved.'));
  }

  /** The place the dialog would set, in words. */
  private placeTo(): string {
    const place = this.placeValue();
    if (place === 'several') return this.chosenDistricts().map((d) => d.label).join(', ');
    if (place === 'statewide') return this.i18n.t('Statewide');
    const d = this.districts().find((x) => String(x.id) === place);
    return d ? this.i18n.pick(d.name, d.nameLocal) : this.i18n.t('No place set');
  }

  submitReply(): void {
    const p = this.target();
    if (!p || !this.replyValid() || this.busy()) return;
    this.run(
      this.api.reply(p.id, { outcome: this.outcome(), response: this.response().trim(), sourceUrl: this.sourceUrl().trim() }),
      () => this.i18n.t('Reply recorded. The author and signers are being told.'));
  }

  private run(request: ReturnType<AdminPetitionsService['merge']>, done: (p: Petition) => string): void {
    this.busy.set(true);
    request.subscribe({
      next: (p) => {
        this.busy.set(false);
        this.close();
        this.toast.success(done(p));
        this.reload();
      },
      error: (e) => this.fail(e),
    });
  }

  private fail(e: unknown): void {
    this.busy.set(false);
    const detail = (e as { error?: { error?: unknown } } | null)?.error?.error;
    this.toast.error(this.i18n.t('Action failed — please try again.'),
      { description: typeof detail === 'string' ? detail : undefined });
    // Someone else may have changed it: show the list as it is now.
    this.reload();
  }
}

/** The district id, "several", "statewide" or "" (no place), as the place select holds it. */
function placeOf(p: Petition): string {
  if (p.districts?.length) return 'several';
  return p.statewide ? 'statewide' : p.districtId ? String(p.districtId) : '';
}

/** The petition a 409 on publishing names as the same ask, or 0. */
export function duplicateOf(e: unknown): number {
  const err = e as { status?: number; error?: { problems?: { code?: string; petitionId?: number }[] } } | null;
  if (err?.status !== 409) return 0;
  return err.error?.problems?.find((p) => p.code === 'duplicate')?.petitionId ?? 0;
}

/** Unique even when two petitions share a title. */
function mergeLabel(p: Petition): string {
  return `#${p.id} · ${p.title}`;
}
