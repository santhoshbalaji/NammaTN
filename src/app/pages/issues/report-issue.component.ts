import { ChangeDetectorRef, Component, OnDestroy, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { FormsModule } from '@angular/forms';
import { environment } from '../../../environments/environment';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { District, Taluk, Village } from '../../core/jurisdiction/jurisdiction.models';
import { JurisdictionService } from '../../core/jurisdiction/jurisdiction.service';
import { Issue, IssueCategory, IssueDetail, IssueSeverity, VERIFY_THRESHOLD, displayStatusMeta } from '../../core/issues/issue.models';
import { escalationFor, escalationPhone } from '../../core/issues/escalation';
import { ShareCardData } from '../../core/share/share-card.service';
import { IssueService } from '../../core/issues/issue.service';
import { UploadService } from '../../core/upload/upload.service';
import { AuthService } from '../../core/auth/auth.service';
import { TenantService } from '../../core/tenant/tenant.service';
import { ProfileService } from '../../core/profile/profile.service';
import { AssemblyConstituency } from '../../core/profile/profile.models';
import { DepartmentService } from '../../core/departments/department.service';
import { Department } from '../../core/departments/department.models';
import { DuplicatePromptComponent } from '../../shared/issues/duplicate-prompt.component';
import { MapPickerComponent } from '../../shared/location/map-picker.component';
import { pointInFeatureCollection } from '../../shared/location/point-in-polygon';
import { SafetyHelplineBannerComponent } from '../../shared/engagement/safety-helpline-banner.component';
import { MiningSafetyBannerComponent } from '../../shared/engagement/mining-safety-banner.component';
import { ShareButtonComponent } from '../../shared/engagement/share-button.component';
import { issueCategoryStyle } from '../../core/issues/issue-category-style';
import { HeritageService } from '../../core/heritage/heritage.service';
import { WaterAssetService } from '../../core/water-assets/water-asset.service';
import { PortalAssetsService } from '../../core/portal/portal-assets.service';
import { HeritagePoint } from '../../core/heritage/heritage.models';
import { HospitalService } from '../../core/hospitals/hospital.service';
import { Hospital } from '../../core/hospitals/hospital.models';
import { ComboboxComponent, ComboboxOption } from '../../ui/combobox.component';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmCheckbox } from '@spartan-ng/helm/checkbox';
import { HlmSpinner } from '@spartan-ng/helm/spinner';
import { HlmTextarea } from '@spartan-ng/helm/textarea';
import { HlmToggleGroup, HlmToggleGroupItem } from '@spartan-ng/helm/toggle-group';
import { InputDirective } from '../../ui/input.directive';
import { FormPageComponent } from '../../ui/layout/form-page.component';
import { injectLayoutI18n } from '../../ui/layout/layout.i18n';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { SelectDirective } from '../../ui/select.directive';
import {
  LucideDynamicIcon,
  LucideSend, LucideMapPin, LucideUpload, LucideX, LucideShieldAlert, LucideUserX, LucideLandmark, LucideCheckCircle,
  LucideConstruction, LucideLightbulb, LucideDroplets, LucideZap, LucideWaves,
  LucideRoute, LucideTrafficCone, LucideDam, LucideCloudRain, LucideBuilding2, LucideAnchor,
  LucideTrash2, LucideHeartPulse, LucideBus, LucideShoppingCart, LucideBookOpen,
  LucideLandPlot, LucideLeaf, LucideTriangleAlert, LucideCircleEllipsis, LucideTag,
  LucideDog, LucideFence, LucideSiren, LucidePickaxe,
  provideLucideIcons
} from '@lucide/angular';

const BRIBE_PAYMENT_METHODS = [
  { value: 'cash', label: 'Cash' },
  { value: 'online', label: 'Online / UPI' },
  { value: 'cheque', label: 'Cheque / DD' },
  { value: 'kind', label: 'In kind (goods/services)' },
  { value: 'other', label: 'Other' },
];

const DVAC_PHONES = ['044-2231 0989', '044-2232 1090', '044-2232 1085'];

const LEGACY_ROAD_ROUTING_HELP =
  'Helps route the report — highways go to the Highways department, town streets to the municipality.';
const ROAD_CLASSIFICATION_HELP =
  'Helps classify the report for public reference — highways are associated with the Highways department; town streets with the municipality. NammaTN does not send it to either office.';

/** Confidential categories never prepared for X (server enforces the same). */
const REPORT_X_EXCLUDED = new Set(['women-safety', 'crime-reporting', 'corruption-bribery', 'mining-quarrying']);

import { LiveSourceComponent } from '../../shared/live-contacts/live-contacts.component';

@Component({
  selector: 'app-report-issue',
  imports: [LiveSourceComponent, FormsModule, RouterLink, DuplicatePromptComponent, MapPickerComponent, SafetyHelplineBannerComponent, MiningSafetyBannerComponent, ShareButtonComponent, ComboboxComponent,
    HlmBadge, HlmButton, HlmCard, HlmCheckbox, HlmSpinner, HlmTextarea, HlmToggleGroup, HlmToggleGroupItem, InputDirective, NoticeComponent, SelectDirective, FormPageComponent, PageHeaderComponent, PanelComponent,
    LucideDynamicIcon, LucideSend, LucideMapPin, LucideUpload, LucideX, LucideLandmark, LucideCheckCircle, LucideHeartPulse, LucideDroplets, LucidePickaxe],
  providers: [provideLucideIcons(
    LucideConstruction, LucideLightbulb, LucideDroplets, LucideZap, LucideWaves,
    LucideRoute, LucideTrafficCone, LucideDam, LucideCloudRain, LucideBuilding2, LucideAnchor,
    LucideTrash2, LucideHeartPulse, LucideBus, LucideShoppingCart, LucideBookOpen,
    LucideLandPlot, LucideLeaf, LucideTriangleAlert, LucideCircleEllipsis, LucideTag,
    LucideShieldAlert, LucideDog, LucideFence, LucideSiren, LucideLandmark, LucideUserX
  )],
  template: `
    <ui-form-page class="report-page">
      <ui-page-header class="fp-head" [title]="i18n.t('Report an issue')"
        [description]="i18n.t('Choose what is wrong, add a photo and publish it for community verification.')" />

      <div class="fp-body">
      <div class="fp-main">
      @if (submitted(); as s) {
        <div hlmCard class="success-panel panel" role="status" aria-live="polite">
          <div class="success-head">
            <svg lucideCheckCircle class="h-7 w-7"></svg>
            <div>
              <h2>{{ i18n.t('Report') }} #{{ s.id }} {{ i18n.t('filed') }}</h2>
              <p>{{ i18n.t('Classified under') }} <strong>{{ s.departmentName || i18n.t('the relevant department') }}</strong>@if (s.acName) {  · {{ s.acName }} }.</p>
              @if (s.wingName) {
                <p class="routed-wing"><svg lucideShieldAlert class="h-4 w-4"></svg> {{ i18n.t('Specialised wing') }}: <strong>{{ s.wingName }}</strong>@if (s.wingHelpline) {  · <a [href]="'tel:' + s.wingHelpline">{{ s.wingHelpline }}</a> }</p>
              }
            </div>
          </div>

          <ui-notice class="routing-disclosure success-disclosure" [icon]="'shield-alert'">{{ i18n.t('This is a NammaTN classification for public reference. This report was not sent to or acknowledged by the department, Minister, MLA or their offices.') }}</ui-notice>

          @if (isWomenSafety) {
            <ui-notice tone="critical" boxed class="success-confidential" [icon]="'shield-alert'">
              <span><strong>{{ i18n.t('Your report is kept confidential') }}</strong> — {{ i18n.t('it is not opened for public community voting.') }} {{ i18n.t('In immediate danger, call') }} <a href="tel:112">112</a>.</span>
            </ui-notice>
          } @else {
            <ol class="status-timeline">
              <li class="done">{{ i18n.t('Reported') }}</li>
              <li class="now">{{ i18n.t('Community verification') }} — {{ VERIFY_THRESHOLD }} {{ i18n.t('confirmations needed') }}</li>
              <li>{{ i18n.t('Reporter marks it fixed') }}</li>
              <li>{{ i18n.t('Resolved (community-verified)') }}</li>
            </ol>
            <p class="share-nudge">{{ i18n.t('Get neighbours to confirm it — sharing your report helps it get verified faster.') }}</p>
            <app-share-button [url]="'/issues/' + s.id" [title]="s.title" [text]="i18n.t('Civic issue on NammaTN:') + ' ' + s.title" [card]="buildShareCard(s)" />

            <!-- Public contact details for citizens who choose to follow up through
                 a separate official channel; NammaTN does not contact these offices. -->
            @if (s.routedTo?.officeName || s.mlaName || helpline(s)) {
              <div hlmCard class="success-followup panel">
                <p class="sf-title">{{ i18n.t('Contact the authority directly') }}</p>
                <p class="sf-guidance">{{ i18n.t('For official action, use the relevant authority’s official channel yourself.') }}</p>
                @if (s.routedTo; as r) {
                  @if (r.officeName) {
                    <p class="sf-office">{{ r.officeName }}</p>
                    @if (r.officeAddress) { <p class="sf-line">{{ r.officeAddress }}</p> }
                    @if (r.officeContactUrl) { <app-live-source [href]="r.officeContactUrl" /> }
                  }
                }
                @if (helpline(s); as esc) {
                  <p class="sf-line">{{ esc.title }}
                    @if (helplinePhone(esc); as ph) {
                      — <a class="sf-tel inline" [href]="'tel:' + ph">{{ ph }}</a>
                    }
                  </p>
                }
                @if (s.mlaName) {
                  <p class="sf-line">{{ i18n.t('On the public record for') }} <strong>{{ s.acName || i18n.t('your constituency') }}</strong> — MLA {{ s.mlaName }}@if (s.mlaParty) { ({{ s.mlaParty }}) }.</p>
                }
              </div>
            }
          }

          @if (!auth.isAuthenticated()) {
            <!-- Anonymous reports can't be found again via an account — the URL
                 IS the receipt. Say so explicitly and make copying one tap. -->
            <ui-notice tone="warn" boxed class="save-link">
              <div class="save-link-row">
                <p>{{ i18n.t('Save this link — without an account it is your only way back to this report.') }}</p>
                <button hlmBtn variant="secondary" type="button" class="btn-ghost" (click)="copyReportLink(s.id)">
                  {{ linkCopied() ? i18n.t('Copied!') : i18n.t('Copy link') }}
                </button>
              </div>
            </ui-notice>
          }

          <!-- Officials rarely use NammaTN but are active on X: invite the reporter
               to post it, tagged, from their own account (eligible reports only). -->
          @if (xShareable(s)) {
            <div hlmCard class="success-x panel">
              <span class="success-x-mark" aria-hidden="true">𝕏</span>
              <div class="success-x-body">
                <strong>{{ i18n.t('Make the officials see it') }}</strong>
                <p>{{ i18n.t('Post it on X from your own account with the responsible officials tagged. NammaTN tracks the thread and reminds you to escalate if it stays unresolved.') }}</p>
                <a [routerLink]="['/issues', s.id]" fragment="x" class="btn-primary" hlmBtn>{{ i18n.t('Share on X to tag the officials') }}</a>
              </div>
            </div>
          }

          <div class="success-actions">
            <a [routerLink]="['/issues', s.id]" class="btn-primary" hlmBtn>{{ i18n.t('View my report') }}</a>
            <button hlmBtn variant="link" type="button" class="btn-link" (click)="reportAnother()">{{ i18n.t('Report another issue') }}</button>
          </div>
        </div>
      } @else {

      @if (!auth.isAuthenticated()) {
        <ui-notice tone="warn" boxed class="anon-banner" [icon]="'user-x'">
          <div>
            <strong>{{ i18n.t("You're not signed in — your report will be anonymous.") }}</strong>
            <span>{{ i18n.t("Anonymous reports count but can't be followed up.") }} <a routerLink="/login" [queryParams]="{ returnUrl: '/report' }">{{ i18n.t('Sign in to track your report.') }}</a></span>
          </div>
        </ui-notice>
      }

      <form hlmCard class="report-card panel" (ngSubmit)="submit()">
        <!-- Phones / tablets: the classification disclosure stays above the form (the rail drops below it). -->
        <ui-notice class="routing-disclosure fp-only-narrow" [icon]="'shield-alert'">{{ i18n.t('NammaTN is an independent civic platform, not a government grievance portal. Reports are classified for public tracking and are not sent to or acknowledged by any department, Minister, MLA or their offices.') }}</ui-notice>
        @if (hospitalId) {
          <ui-notice tone="brand" boxed class="hospital-banner">
            <div class="hb">
            <svg lucideHeartPulse class="h-4 w-4 hb-icon" aria-hidden="true"></svg>
            <span class="hb-text">
              <span class="hb-label">{{ i18n.t('Reporting about this hospital') }}</span>
              <span class="hb-name">{{ hospitalName }}</span>
            </span>
            <button hlmBtn variant="ghost" size="icon-sm" type="button" class="hb-clear" (click)="clearHospital()" [attr.aria-label]="i18n.t('Not about this hospital')">
              <svg lucideX class="h-4 w-4" aria-hidden="true"></svg>
            </button></div>
          </ui-notice>
        }
        @if (policeStationId) {
          <ui-notice tone="brand" boxed class="hospital-banner">
            <div class="hb">
            <svg lucideLandmark class="h-4 w-4 hb-icon" aria-hidden="true"></svg>
            <span class="hb-text">
              <span class="hb-label">{{ i18n.t('Reporting about this police station') }}</span>
              <span class="hb-name">{{ policeStationName }}</span>
            </span>
            <button hlmBtn variant="ghost" size="icon-sm" type="button" class="hb-clear" (click)="clearPoliceStation()" [attr.aria-label]="i18n.t('Not about this station')">
              <svg lucideX class="h-4 w-4" aria-hidden="true"></svg>
            </button></div>
          </ui-notice>
        }
        @if (waterAssetId) {
          <ui-notice tone="brand" boxed class="hospital-banner">
            <div class="hb">
            <svg lucideDroplets class="h-4 w-4 hb-icon" aria-hidden="true"></svg>
            <span class="hb-text">
              <span class="hb-label">{{ i18n.t('Reporting about this waterbody') }}</span>
              <span class="hb-name">{{ waterAssetName }}</span>
            </span>
            <button hlmBtn variant="ghost" size="icon-sm" type="button" class="hb-clear" (click)="clearWaterAsset()" [attr.aria-label]="i18n.t('Not about this waterbody')">
              <svg lucideX class="h-4 w-4" aria-hidden="true"></svg>
            </button></div>
          </ui-notice>
        }
        @if (mineralAssetId) {
          <ui-notice tone="brand" boxed class="hospital-banner">
            <div class="hb">
            <svg lucidePickaxe class="h-4 w-4 hb-icon" aria-hidden="true"></svg>
            <span class="hb-text">
              <span class="hb-label">{{ i18n.t('Reporting about this quarry / lease') }}</span>
              <span class="hb-name">{{ mineralAssetName }}</span>
            </span>
            <button hlmBtn variant="ghost" size="icon-sm" type="button" class="hb-clear" (click)="clearMineralAsset()" [attr.aria-label]="i18n.t('Not about this quarry / lease')">
              <svg lucideX class="h-4 w-4" aria-hidden="true"></svg>
            </button></div>
          </ui-notice>
        }
        <div class="field fp-wide">
          <label id="cat-label">{{ i18n.t("What's the problem?") }} <span class="req">*</span></label>
          <!-- Category picker: helm toggle-group (one choice, pressed state). -->
          <div hlmToggleGroup class="cat-chips" variant="outline" [spacing]="2" type="single" [nullable]="false"
            [value]="category" (valueChange)="selectCategory($any($event))" aria-labelledby="cat-label">
            @for (c of categories(); track c.slug) {
              <button hlmToggleGroupItem type="button" class="cat-chip" [value]="c.slug"
                [style.borderColor]="category === c.slug ? catStyle(c.slug).color : null">
                <svg [lucideIcon]="catStyle(c.slug).icon" class="h-5 w-5" [style.color]="catStyle(c.slug).color" aria-hidden="true"></svg>
                <span>{{ i18n.pick(c.name, c.nameLocal) }}</span>
              </button>
            }
          </div>
          @if (selectedCategory(); as sc) {
            <p class="hint"><svg lucideSend class="h-4 w-4"></svg> {{ sc.description || sc.name }}</p>
            <div class="routed-line">
              <span>{{ i18n.t('Public classification') }}: <strong>{{ routedDeptName() || i18n.t('the relevant department') }}</strong>@if (departmentSlug) { <span class="routed-manual">{{ i18n.t('manual') }}</span> }</span>
              <button hlmBtn variant="link" type="button" class="btn-link" (click)="changingDept.set(!changingDept())">{{ changingDept() ? i18n.t('Cancel') : i18n.t('Change') }}</button>
            </div>
            @if (changingDept()) {
              <select hlmSelect class="dept-override" name="deptOverride" [(ngModel)]="departmentSlug" [attr.aria-label]="i18n.t('Public classification')">
                <option value="">{{ i18n.t('Auto') }} — {{ autoDeptName() || i18n.t('recommended') }}</option>
                @for (d of departments(); track d.id) { <option [value]="d.id">{{ d.name }}</option> }
              </select>
            }
          }
        </div>

        @if (showsSafetyBanner) {
          <app-safety-helpline-banner />
        }

        @if (isMining) {
          <app-mining-safety-banner />
        }

        @if (isCorruption) {
          <div hlmCard class="corruption-panel panel">
            <div class="corruption-header">
              <svg lucideShieldAlert class="h-4 w-4"></svg>
              <strong>{{ i18n.t('Bribery / Corruption report') }}</strong>
            </div>
            <p class="corruption-note">
              {{ i18n.t('Reports are published anonymously. For official legal action, contact') }}
              <strong>DVAC</strong> ({{ i18n.t('Directorate of Vigilance and Anti-Corruption') }}):
              @for (p of dvacPhones; track p) { <a [href]="'tel:' + p" class="dvac-link">{{ p }}</a> }
            </p>

            <div class="field-row">
              <div class="field">
                <label for="bribeAmtDemanded">{{ i18n.t('Amount demanded (₹)') }} <span class="label-hint">{{ i18n.t('optional') }}</span></label>
                <input hlmInput id="bribeAmtDemanded" name="bribeAmtDemanded" type="number" min="0" step="1"
                  [(ngModel)]="bribeAmountDemanded" [placeholder]="i18n.t('e.g. 5000')" />
              </div>
              <div class="field">
                <label for="bribeAmtPaid">{{ i18n.t('Amount paid (₹)') }} <span class="label-hint">{{ i18n.t('optional') }}</span></label>
                <input hlmInput id="bribeAmtPaid" name="bribeAmtPaid" type="number" min="0" step="1"
                  [(ngModel)]="bribeAmountPaid" [placeholder]="i18n.t('e.g. 2000')" />
              </div>
            </div>

            <div class="field">
              <label for="bribePayment">{{ i18n.t('Payment method') }} <span class="label-hint">{{ i18n.t('optional') }}</span></label>
              <select hlmSelect id="bribePayment" name="bribePayment" [(ngModel)]="bribePaymentMethod">
                <option value="">{{ i18n.t('— Select if applicable —') }}</option>
                @for (m of paymentMethods; track m.value) {
                  <option [value]="m.value">{{ i18n.t(m.label) }}</option>
                }
              </select>
            </div>
          </div>
        }

        <!-- Category-specific parameters (declared per category by the backend) -->
        @if (!isCorruption && selectedCategory()?.fields?.length) {
          <div class="cat-fields">
            @for (f of selectedCategory()!.fields!; track f.key) {
              @if (f.type === 'checkbox') {
                <label class="check-row">
                  <hlm-checkbox [name]="f.key" [(ngModel)]="attributes[f.key]" />
                  <span><strong>{{ i18n.pick(f.label, f.labelLocal) }}</strong>@if (f.help) { <span class="vis-hint">{{ i18n.t(publicFieldHelp(f.help)) }}</span> }</span>
                </label>
              } @else {
                <div class="field">
                  <label [for]="'attr_' + f.key">{{ i18n.pick(f.label, f.labelLocal) }} @if (!f.required) { <span class="label-hint">{{ i18n.t('optional') }}</span> }</label>
                  @if (f.type === 'select') {
                    <select hlmSelect [id]="'attr_' + f.key" [name]="f.key" [(ngModel)]="attributes[f.key]" [required]="!!f.required">
                      <option value="">{{ i18n.t('— Select —') }}</option>
                      @for (o of f.options || []; track o) { <option [value]="o">{{ o }}</option> }
                    </select>
                  } @else if (f.type === 'textarea') {
                    <textarea hlmTextarea [id]="'attr_' + f.key" [name]="f.key" [(ngModel)]="attributes[f.key]" rows="3" [placeholder]="f.placeholder || ''"></textarea>
                  } @else if (f.key === 'site' && category === 'heritage-monuments') {
                    <!-- Design-system combobox (src/app/ui): our curated heritage
                         catalog as suggestions, free text allowed for sites not in
                         the list. Picking a known site also drops the map pin. -->
                    <ui-combobox
                      [inputId]="'attr_' + f.key"
                      [name]="f.key"
                      [options]="heritageSiteOptions()"
                      [value]="siteAttr()"
                      [placeholder]="f.placeholder || ''"
                      [required]="!!f.required"
                      (valueChange)="onHeritageSiteInput($event)"
                      (picked)="onHeritageSitePicked($event.value)"
                    />
                  } @else if (f.key === 'facility') {
                    <!-- Government-hospital directory as type-ahead suggestions;
                         free text still allowed for facilities not in the list.
                         Picking a hospital links the report to it (hospitalId) and
                         drops the map pin. -->
                    <ui-combobox
                      [inputId]="'attr_' + f.key"
                      [name]="f.key"
                      [options]="hospitalOptions()"
                      [value]="facilityAttr()"
                      [placeholder]="f.placeholder || ''"
                      [required]="!!f.required"
                      (valueChange)="onFacilityInput($event)"
                      (picked)="onFacilityPicked($event.value)"
                    />
                  } @else {
                    <input hlmInput [id]="'attr_' + f.key" [name]="f.key"
                      [type]="f.type === 'number' ? 'number' : (f.type === 'tel' ? 'tel' : (f.type === 'date' ? 'date' : 'text'))"
                      [(ngModel)]="attributes[f.key]" [placeholder]="f.placeholder || ''" [required]="!!f.required" />
                  }
                  @if (f.help) { <p class="vis-hint">{{ i18n.t(publicFieldHelp(f.help)) }}</p> }
                </div>
              }
            }
          </div>
        }

        <div class="field">
          <label for="title">{{ i18n.t('What is wrong?') }} <span class="label-hint">{{ selectedCategory()?.confidential ? i18n.t('optional') : i18n.t('one line, or add a photo below') }}</span></label>
          <input hlmInput id="title" name="title" type="text" [(ngModel)]="title" maxlength="160"
            [placeholder]="isCorruption ? i18n.t('e.g. Bribe demanded at RTO for vehicle registration') : i18n.t('e.g. Large pothole on Anna Salai near bus stop')" />
        </div>

        <button hlmBtn variant="link" type="button" class="details-toggle" [attr.aria-expanded]="showDetails()" (click)="showDetails.set(!showDetails())">
          {{ showDetails() ? '▾ ' + i18n.t('Hide extra details') : '▸ ' + i18n.t('Add more details — description, area, severity') }}
        </button>

        @if (showDetails()) {
        <div class="field">
          <label for="description">{{ i18n.t('Description') }}</label>
          <textarea hlmTextarea id="description" name="description" [(ngModel)]="description" rows="4"
            [placeholder]="isCorruption ? i18n.t('Describe what happened — office, official role, what service you were seeking, and the demand made.') : i18n.t('Describe the problem, how long it has existed, and who is affected.')"></textarea>
        </div>

        <div class="field-row">
          <div class="field">
            <label for="district">{{ i18n.t('District') }}</label>
            <select hlmSelect id="district" name="district" [(ngModel)]="districtId" (ngModelChange)="onDistrictChange()">
              <option [ngValue]="null">{{ i18n.t('— Select district —') }}</option>
              @for (d of districts(); track d.id) {
                <option [ngValue]="d.id">{{ d.name }}</option>
              }
            </select>
          </div>
          <div class="field">
            <label for="taluk">{{ i18n.t('Taluk') }}</label>
            <select hlmSelect id="taluk" name="taluk" [(ngModel)]="talukId" (ngModelChange)="onTalukChange()" [disabled]="!districtId || !taluks().length">
              <option [ngValue]="null">{{ i18n.t('— Select taluk —') }}</option>
              @for (t of taluks(); track t.id) {
                <option [ngValue]="t.id">{{ t.name }}</option>
              }
            </select>
          </div>
        </div>

        <div class="field">
          <label for="village">{{ i18n.t('Village') }} <span class="label-hint">{{ i18n.t('optional') }}</span></label>
          <select hlmSelect id="village" name="village" [(ngModel)]="villageId" [disabled]="!talukId || !villages().length">
            <option [ngValue]="null">{{ i18n.t('— Select village —') }}</option>
            @for (v of villages(); track v.id) {
              <option [ngValue]="v.id">{{ v.name }}</option>
            }
          </select>
        </div>

        <div class="field">
          <label for="location">{{ i18n.t('Location / landmark') }}</label>
          <input hlmInput id="location" name="location" type="text" [(ngModel)]="locationText"
            [placeholder]="isCorruption ? i18n.t('Office name, building, or area') : i18n.t('Street, area or nearby landmark')" />
        </div>

        <div class="field">
          <label for="severity">{{ i18n.t('Severity') }}</label>
          <select hlmSelect id="severity" name="severity" [(ngModel)]="severity" class="severity-select">
            <option value="">{{ i18n.t('Auto (from category)') }}</option>
            <option value="low">{{ i18n.t('Low') }}</option>
            <option value="medium">{{ i18n.t('Medium') }}</option>
            <option value="high">{{ i18n.t('High') }}</option>
            <option value="critical">{{ i18n.t('Critical') }}</option>
          </select>
        </div>
        }

        <!-- Location & constituency — mandatory so every issue is mappable -->
        <div class="field">
          <label>{{ i18n.t('Where is it?') }} <span class="req">*</span></label>
          <p class="loc-notice">{{ i18n.t('Share your location to auto-detect your district & constituency, or pick your constituency below.') }}</p>
          <div class="geo-row">
            <button hlmBtn variant="secondary" type="button" class="btn-ghost" (click)="useMyLocation()" [disabled]="locating()">
              @if (locating()) { <hlm-spinner class="spin" /> } @else { <svg lucideMapPin class="h-4 w-4" aria-hidden="true"></svg> }
              {{ locating() ? i18n.t('Locating…') : i18n.t('Use my current location') }}
            </button>
            <button hlmBtn variant="link" type="button" class="btn-link" (click)="showMap.set(!showMap())">
              {{ showMap() ? i18n.t('Hide map') : '📍 ' + i18n.t('Pick / adjust on map') }}
            </button>
            @if (latitude !== null && longitude !== null) {
              <span hlmBadge variant="resolved" class="geo-coords">{{ i18n.t('Location pinned') }}</span>
              <button hlmBtn variant="link" type="button" class="btn-link" (click)="clearLocation()">{{ i18n.t('clear') }}</button>
            }
          </div>
          @if (locationError()) { <p class="hint err">{{ locationError() }}</p> }
          @if (resolvedJur(); as j) {
            <ui-notice tone="resolved" boxed class="resolved-jur"><div class="resolved-jur-row">
              <span><strong>{{ i18n.t('District') }}</strong> {{ j.district || '—' }}</span>
              <span><strong>{{ i18n.t('Constituency') }}</strong> {{ j.ac || '—' }}</span>
              @if (j.localBody) { <span><strong>{{ i18n.t('Local body') }}</strong> {{ j.localBody }}</span> }
              @if (j.ward) { <span><strong>{{ i18n.t('Ward') }}</strong> {{ j.ward }}</span> }
              @if (j.taluk) { <span><strong>{{ i18n.t('Taluk') }}</strong> {{ j.taluk }}</span> }
              @if (j.village && !j.ward) { <span><strong>{{ i18n.t('Village') }}</strong> {{ j.village }}</span> }
            </div></ui-notice>
          }
          @if (showMap()) {
            <app-map-picker [lat]="latitude" [lng]="longitude" [boundary]="portalBoundary()" (picked)="onMapPicked($event)" />
          }
        </div>

        <div class="field">
          <label for="ac">{{ i18n.t('Assembly constituency') }} <span class="req">*</span></label>
          @if (portalAc(); as pac) {
            <!-- Constituency portal: the AC is fixed to this portal's seat. -->
            <ui-notice tone="muted" boxed class="ac-locked"><p class="ac-locked-row">
              <svg lucideLandmark class="h-4 w-4" aria-hidden="true"></svg>
              <span>{{ pac.name }}@if (pac.district) {  — {{ pac.district }} }</span>
              <span class="ac-locked-tag">{{ i18n.t('This constituency') }}</span>
            </p></ui-notice>
          } @else {
            <select hlmSelect id="ac" name="ac" [(ngModel)]="acId" (ngModelChange)="onAcChange()" required>
              <option [ngValue]="null">{{ i18n.t('— Select your constituency —') }}</option>
              @for (a of allAcs(); track a.id) {
                <option [ngValue]="a.id">{{ a.number }}. {{ a.name }}@if (a.districtName) {  — {{ a.districtName }} }</option>
              }
            </select>
            @if (selectedRep(); as rep) {
              <ui-notice tone="brand" boxed class="rep-banner" [icon]="'landmark'">{{ rep }}</ui-notice>
            }
          }
        </div>

        @if (similarIssues().length && !dismissedSimilar()) {
          <!-- Phones / tablets: next to the location fields (desktop: in the rail). -->
          <app-duplicate-prompt class="fp-only-narrow" [issues]="similarIssues()" (dismiss)="dismissedSimilar.set(true)" />
        }

        <!-- Photo upload -->
        <div class="field">
          <label>
            {{ i18n.t('Photo') }}
            <span class="label-hint">{{ i18n.t('optional') }} · JPEG / PNG / WebP / GIF · {{ i18n.t('max 10 MB') }}</span>
          </label>

          <input hlmInput #photoInput type="file"
                 accept="image/jpeg,image/png,image/webp,image/gif"
                 class="upload-hidden"
                 (change)="onFileSelected($event, photoInput)" />

          @if (!previewUrl() && !uploading()) {
            <button hlmBtn variant="outline" type="button" class="upload-btn" (click)="photoInput.click()">
              <svg lucideUpload class="h-4 w-4"></svg>
              {{ i18n.t('Choose a photo') }}
            </button>
            @if (uploadError()) {
              <p class="hint err">{{ uploadError() }}</p>
            }
          }

          @if (uploading()) {
            <div class="upload-status">
              <hlm-spinner class="spin" />
              {{ i18n.t('Uploading photo…') }}
            </div>
          }

          @if (previewUrl() && !uploading()) {
            <div class="photo-preview">
              <img [src]="previewUrl()" [alt]="i18n.t('Issue photo preview')" class="preview-thumb" />
              <button hlmBtn variant="outline" size="sm" type="button" class="btn-remove-photo"
                      (click)="clearPhoto(photoInput)">
                <svg lucideX class="h-3 w-3"></svg>
                {{ i18n.t('Remove') }}
              </button>
            </div>
          }
        </div>

        @if (auth.isAuthenticated()) {
          <label class="visibility-row">
            <hlm-checkbox [(ngModel)]="isPublic" name="isPublic" />
            <span>
              <strong>{{ i18n.t('Show this issue publicly') }}</strong>
              <span class="vis-hint">{{ isPublic ? i18n.t('Visible to everyone on the map and lists.') : i18n.t('Hidden — only you will see it. You can make it public anytime.') }}</span>
            </span>
          </label>
        }

        @if (error()) { <p class="form-error" role="alert">{{ error() }}</p> }

        <div class="actions">
          <a hlmBtn variant="link" routerLink="/issues" class="btn-link">{{ i18n.t('View all issues') }}</a>
          <button hlmBtn type="submit" class="btn-primary fp-submit" [disabled]="submitting() || uploading() || !category || !acId">
            {{ submitting() ? i18n.t('Submitting…') : (auth.isAuthenticated() ? i18n.t('Submit report') : i18n.t('Submit anonymously')) }}
          </button>
        </div>
      </form>
      }
      </div>

      <aside class="fp-rail">
        @if (!submitted() && similarIssues().length && !dismissedSimilar()) {
          <app-duplicate-prompt class="fp-only-wide" [issues]="similarIssues()" (dismiss)="dismissedSimilar.set(true)" />
        }
        <ui-panel [level]="2" [title]="i18n.t('Where your report goes')">
          @if (!submitted()) {
            @if (selectedCategory()) {
              <p class="rail-line">{{ i18n.t('Public classification') }}: <strong>{{ routedDeptName() || i18n.t('the relevant department') }}</strong></p>
            } @else {
              <p class="rail-line">{{ i18n.t('Pick a category to see how this report will be classified.') }}</p>
            }
          }
          <ui-notice class="routing-disclosure rail-disclosure fp-only-wide" [icon]="'shield-alert'">{{ i18n.t('NammaTN is an independent civic platform, not a government grievance portal. Reports are classified for public tracking and are not sent to or acknowledged by any department, Minister, MLA or their offices.') }}</ui-notice>
        </ui-panel>
        @if (!submitted() && !isWomenSafety) {
          <ui-panel [level]="2" [title]="i18n.t('How community verification works')">
            <p class="rail-line">{{ i18n.t('Neighbours who see the same problem confirm it. Once it is fixed, you mark it fixed and neighbours confirm the fix.') }}</p>
            <ol class="status-timeline rail-timeline">
              <li class="done">{{ i18n.t('Reported') }}</li>
              <li class="now">{{ i18n.t('Community verification') }} — {{ VERIFY_THRESHOLD }} {{ i18n.t('confirmations needed') }}</li>
              <li>{{ i18n.t('Reporter marks it fixed') }}</li>
              <li>{{ i18n.t('Resolved (community-verified)') }}</li>
            </ol>
          </ui-panel>
        }
      </aside>
      </div>
    </ui-form-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      /* Layout: ui-form-page — header · form (main column) · rail (routing, verification, similar issues).
         Fields keep a comfortable measure; the category tiles use the card's full width. */
      .report-card > :not(.fp-wide) { max-width: var(--fp-field-max); }
      .rail-line { margin: 0; font-size: var(--ds-text-body); line-height: var(--ds-text-body-leading); color: var(--text-secondary); }
      .rail-line strong { color: var(--text-primary); }
      .rail-disclosure { margin: 0; }
      .rail-timeline { margin: 0; }
      /* helm card / button / badge hosts keep this form's geometry (unlayered
         rules beat the helm utilities); banners are ui-notice, tuned via --nt-*. */
      .panel { display: block; gap: 0; overflow: visible; font-size: inherit; line-height: inherit; color: inherit; box-shadow: none; }
      .spin { font-size: 1rem; }
      .routing-disclosure { display: block; margin: 0; --nt-pad: 0.72rem 0.82rem; --nt-gap: 0.55rem; --nt-size: var(--ds-text-label); }
      .success-disclosure { margin: 0.85rem 0 0; --nt-bg: var(--surface-card); }
      /* stretch + flex-start: every tile in a row shares the tallest tile's height
         with the icon pinned to the top (helm toggle-group/toggle default to centre). */
      .cat-chips { width: auto; display: grid; grid-template-columns: repeat(auto-fill, minmax(8rem, 1fr)); gap: 0.55rem; align-items: stretch; }
      .cat-chip { height: auto; min-width: 0; white-space: normal; line-height: inherit; display: flex; flex-direction: column; align-items: center; justify-content: flex-start; gap: 0.35rem; padding: 0.8rem 0.5rem; border: 2px solid var(--border-default); border-radius: var(--ds-radius-md); background: var(--surface-card); cursor: pointer; font: inherit; font-size: var(--ds-text-meta); font-weight: 600; color: var(--text-secondary); text-align: center; transition: border-color 0.12s, background 0.12s; }
      .cat-chip:hover { background: var(--surface-hover); }
      .cat-chip[data-state='on'] { background: var(--control-selected); color: var(--brand); }
      .details-toggle { height: auto; white-space: normal; align-self: flex-start; color: var(--brand); font-size: var(--ds-text-body); font-weight: 600; padding: 0.2rem 0; }
      .details-toggle:hover { text-decoration: underline; }
      .visibility-row { display: flex; align-items: flex-start; gap: 0.6rem; padding: 0.75rem 0.9rem; border: 1px solid var(--border-default); border-radius: var(--ds-radius-md); background: var(--surface-muted); cursor: pointer; }
      .visibility-row hlm-checkbox, .check-row hlm-checkbox { margin-top: 0.2rem; }
      .visibility-row strong { display: block; font-size: var(--ds-text-body); color: var(--text-primary); }
      .vis-hint { display: block; font-size: var(--ds-text-meta); color: var(--text-secondary); margin-top: 0.1rem; }

      /* Department routing line + manual override */
      .routed-line { display: flex; align-items: center; justify-content: space-between; gap: 0.6rem; margin-top: 0.4rem; font-size: var(--ds-text-label); color: var(--text-secondary); }
      .routed-line strong { color: var(--text-primary); }
      .routed-manual { font-size: var(--ds-text-micro); font-weight: 700; text-transform: uppercase; letter-spacing: 0.03em; color: var(--status-pending-fg); background: var(--status-pending-bg); padding: 0.05rem 0.35rem; border-radius: calc(var(--ds-radius-sm) * 0.7); }
      .dept-override { margin-top: 0.4rem; }

      /* Category-specific fields */
      .cat-fields { display: flex; flex-direction: column; gap: 0.75rem; padding: 0.85rem 0.9rem; border: 1px solid var(--border-default); border-radius: var(--ds-radius-md); background: var(--surface-muted); }
      .check-row { display: flex; align-items: flex-start; gap: 0.55rem; cursor: pointer; }
            .check-row strong { font-size: var(--ds-text-body); color: var(--text-primary); font-weight: 600; }

      /* Post-submit success panel */
      .success-panel.panel { border: 1px solid var(--status-resolved-border); background: var(--status-resolved-bg); border-radius: var(--ds-radius-lg); padding: 1.1rem 1.2rem; }
      .success-head { display: flex; align-items: flex-start; gap: 0.7rem; color: var(--status-resolved-fg); }
      .routed-wing { display: inline-flex; align-items: center; gap: 0.35rem; margin-top: 0.2rem; font-size: var(--ds-text-body); color: var(--text-secondary); }
      .routed-wing strong { color: var(--text-primary); }
      .routed-wing a { color: var(--brand); text-decoration: none; }
      .routed-wing a:hover { text-decoration: underline; }
      .success-head h2 { font-size: var(--ds-text-page-title); font-weight: 700; margin: 0; color: var(--status-resolved-fg); }
      .success-head p { margin: 0.15rem 0 0; color: var(--text-secondary); font-size: var(--ds-text-body); }
      .status-timeline { list-style: none; margin: 1rem 0 0.4rem; padding: 0; display: flex; flex-direction: column; gap: 0.4rem; }
      .status-timeline li { position: relative; padding-left: 1.4rem; font-size: var(--ds-text-body); color: var(--text-secondary); }
      .status-timeline li::before { content: ''; position: absolute; left: 0.15rem; top: 0.35rem; width: 0.55rem; height: 0.55rem; border-radius: var(--ds-radius-pill); background: var(--stone-300); }
      .status-timeline li.done { color: var(--status-resolved-fg); font-weight: 600; }
      .status-timeline li.done::before { background: var(--status-resolved-fg); }
      .status-timeline li.now { color: var(--status-pending-fg); font-weight: 600; }
      .status-timeline li.now::before { background: var(--status-pending-fg); box-shadow: 0 0 0 3px var(--status-pending-bg); }
      .share-nudge { margin: 0.75rem 0 0.5rem; font-size: var(--ds-text-body); color: var(--text-secondary); }
      .save-link { display: block; margin-top: 0.9rem; --nt-pad: 0.7rem 0.9rem; }
      .save-link-row { display: flex; align-items: center; justify-content: space-between; gap: 0.8rem; flex-wrap: wrap; }
      .save-link p { margin: 0; font-size: var(--ds-text-label); color: var(--status-pending-fg); font-weight: 600; }
      .success-followup.panel {
        margin-top: 0.9rem; padding: 0.75rem 0.9rem; background: var(--surface-card);
        border: 1px solid var(--border-default); border-radius: var(--ds-radius-md);
      }
      .sf-title { margin: 0 0 0.35rem; font-size: var(--ds-text-micro); font-weight: 700; text-transform: uppercase; letter-spacing: 0.04em; color: var(--text-civic); }
      .sf-guidance { margin: 0 0 0.45rem; font-size: var(--ds-text-meta); color: var(--text-secondary); line-height: 1.4; }
      .sf-office { margin: 0; font-size: var(--ds-text-body); font-weight: 600; color: var(--text-primary); }
      .sf-line { margin: 0.15rem 0 0; font-size: var(--ds-text-label); color: var(--text-secondary); }
      .sf-tel {
        display: inline-flex; align-items: center; gap: 0.3rem; margin-top: 0.2rem;
        font-size: var(--ds-text-label); font-weight: 600; color: var(--brand); text-decoration: none;
      }
      .sf-tel:hover { text-decoration: underline; }
      .sf-tel.inline { margin-top: 0; }
      .success-confidential { display: block; margin-top: 0.85rem; --nt-pad: 0.7rem 0.85rem; --nt-gap: 0.5rem; --nt-size: var(--ds-text-body); }
      .success-confidential a { color: var(--status-critical-fg); font-weight: 700; }
      .success-actions { display: flex; align-items: center; gap: 1rem; margin-top: 1rem; flex-wrap: wrap; }
      .success-x.panel { display: flex; gap: 0.8rem; align-items: flex-start; margin-top: 1rem; padding: 0.9rem 1rem; border: 1px solid var(--border-default); border-radius: var(--ds-radius-lg); background: var(--surface-card); }
      .success-x-mark { flex: none; display: grid; place-items: center; width: 2.1rem; height: 2.1rem; border-radius: var(--ds-radius-sm); background: var(--text-primary); color: var(--surface-card); font-weight: 800; }
      .success-x-body { display: grid; gap: 0.4rem; justify-items: start; }
      .success-x-body strong { color: var(--text-primary); }
      .success-x-body p { margin: 0; font-size: var(--ds-text-body); line-height: 1.5; color: var(--text-secondary); }

      /* Anonymous banner (ui-notice warn, boxed) */
      .anon-banner { display: block; margin-bottom: 0.75rem; --nt-pad: 0.85rem 1rem; --nt-gap: 0.75rem; --nt-size: 1rem; --nt-lh: 1.5; }
      .anon-banner strong { display: block; font-weight: 600; margin-bottom: 0.15rem; }
      .anon-banner span { font-size: var(--ds-text-body); }
      .anon-banner a { color: var(--brand); font-weight: 500; }

      .report-card.panel {
        background: var(--surface-card); border: 1px solid var(--border-default); border-radius: var(--ds-radius-lg);
        padding: 1.5rem; display: flex; flex-direction: column; gap: 1.1rem;
        box-shadow: var(--shadow-sm);
      }
      .hospital-banner { display: block; --nt-pad: 0.7rem 0.9rem; --nt-border: var(--border-default); --nt-lh: 1.5; --nt-size: 1rem; }
      .hb { display: flex; align-items: center; gap: 0.6rem; }
      .hb-icon { flex-shrink: 0; color: var(--brand); }
      .hospital-banner .hb-text { display: flex; flex-direction: column; gap: 0.05rem; flex: 1; min-width: 0; }
      .hospital-banner .hb-label { font-size: var(--ds-text-micro); font-weight: 700; letter-spacing: 0.03em; text-transform: uppercase; color: var(--text-muted); }
      .hospital-banner .hb-name { font-size: var(--ds-text-body); font-weight: 700; color: var(--text-primary); }
      .hospital-banner .hb-clear { width: 1.7rem; height: 1.7rem; color: var(--text-secondary); border-radius: var(--ds-radius-sm); flex-shrink: 0; }
      .hospital-banner .hb-clear:hover { background: var(--surface-hover); color: var(--text-primary); }
      .field { display: flex; flex-direction: column; gap: 0.4rem; flex: 1; }
      .field-row { display: flex; gap: 1rem; }
      @media (max-width: 560px) { .field-row { flex-direction: column; } }
      label { font-size: var(--ds-text-body); font-weight: 600; color: var(--text-secondary); }
      .label-hint { font-size: var(--ds-text-meta); font-weight: 400; color: var(--text-muted); margin-left: 0.35rem; }
      .req { color: var(--status-critical-fg); }
      /* Form controls are helm (hlmInput / hlmSelect / hlmTextarea); this form keeps
         its roomier geometry. */
      input[hlmInput]:not([type="file"]), select[hlmSelect], textarea[hlmTextarea] {
        font: inherit; height: auto; min-height: 0; box-shadow: none; padding: 0.6rem 0.7rem; border: 1px solid var(--border-strong);
        border-radius: var(--ds-radius-sm); background-color: var(--surface-card); color: var(--text-primary); width: 100%;
      }
      input[hlmInput]:focus, select[hlmSelect]:focus, textarea[hlmTextarea]:focus {
        outline: none; border-color: var(--border-focus); box-shadow: var(--focus-ring);
      }
      select[hlmSelect] { padding-right: 2rem; }
      select[hlmSelect]:disabled { background-color: var(--surface-muted); color: var(--text-muted); }
      .severity-select { max-width: 220px; }
      .hint { font-size: var(--ds-text-meta); color: var(--text-secondary); margin: 0; display: flex; gap: 0.4rem; align-items: center; }
      .hint.err, .form-error { color: var(--status-critical-fg); }
      .form-error { font-size: var(--ds-text-body); margin: 0; }
      .loc-notice { font-size: var(--ds-text-meta); color: var(--text-secondary); margin: 0 0 0.6rem; }
      .geo-row { display: flex; align-items: center; gap: 0.75rem; flex-wrap: wrap; }
      .geo-coords { height: auto; border: 0; line-height: inherit; font-size: var(--ds-text-body); color: var(--status-resolved-fg); background: var(--status-resolved-bg); padding: 0.25rem 0.6rem; border-radius: var(--ds-radius-pill); font-weight: 500; }
      .rep-banner { display: block; margin: 0.5rem 0 0; --nt-pad: 0.55rem 0.8rem; --nt-gap: 0.45rem; --nt-size: var(--ds-text-label); --nt-lh: 1.5; }
      .ac-locked { display: block; --nt-pad: 0.6rem 0.8rem; --nt-size: var(--ds-text-body); --nt-lh: 1.5; }
      .ac-locked-row { display: flex; align-items: center; gap: 0.5rem; font-weight: 600; color: var(--text-primary); margin: 0; }
      .ac-locked svg { color: var(--brand); flex-shrink: 0; }
      .ac-locked-tag { margin-left: auto; font-size: var(--ds-text-micro); font-weight: 700; text-transform: uppercase; letter-spacing: 0.05em; color: var(--text-secondary); }
      .resolved-jur { display: block; margin-top: 0.6rem; --nt-pad: 0.6rem 0.8rem; --nt-size: var(--ds-text-label); --nt-lh: 1.5; }
      .resolved-jur-row { display: flex; flex-wrap: wrap; gap: 0.5rem 1.1rem; }
      .resolved-jur strong { color: var(--status-resolved-fg); font-weight: 700; margin-right: 0.25rem; }

      /* Corruption panel */
      .corruption-panel.panel {
        background: var(--status-disputed-bg); border: 1px solid var(--status-disputed-border); border-radius: var(--ds-radius-lg);
        padding: 1rem 1.1rem; display: flex; flex-direction: column; gap: 0.85rem;
      }
      .corruption-header {
        display: flex; align-items: center; gap: 0.5rem;
        font-weight: 700; color: var(--status-disputed-fg); font-size: var(--ds-text-body);
      }
      .corruption-note {
        font-size: var(--ds-text-label); color: var(--text-secondary); margin: 0; line-height: 1.5;
      }
      .dvac-link {
        display: inline-block; margin: 0 0.25rem;
        color: var(--brand); font-weight: 600; text-decoration: none;
        background: var(--brand-soft); padding: 0.1rem 0.4rem; border-radius: calc(var(--ds-radius-sm) * 0.6);
      }
      .dvac-link:hover { text-decoration: underline; }

      /* Photo upload */
      .upload-hidden { display: none; }
      .upload-btn {
        justify-content: flex-start; height: auto; line-height: inherit; display: inline-flex; align-items: center; gap: 0.45rem;
        background: var(--surface-muted); border: 1.5px dashed var(--border-strong);
        padding: 0.65rem 1.1rem; border-radius: var(--ds-radius-sm);
        cursor: pointer; color: var(--text-secondary); font-weight: 500; font-size: var(--ds-text-body);
        font: inherit; transition: border-color 0.15s, background 0.15s, color 0.15s;
      }
      .upload-btn:hover { border-color: var(--border-focus); background: var(--surface-hover); color: var(--text-primary); }
      .upload-status {
        display: inline-flex; align-items: center; gap: 0.5rem;
        font-size: var(--ds-text-body); color: var(--text-secondary); padding: 0.4rem 0;
      }
      .photo-preview { display: flex; align-items: flex-start; gap: 0.85rem; }
      .preview-thumb {
        width: 88px; height: 88px; object-fit: cover;
        border-radius: var(--ds-radius-sm); border: 1px solid var(--border-default); flex-shrink: 0;
      }
      .btn-remove-photo {
        height: auto; line-height: inherit; background: none; border: 1px solid var(--border-default);
        padding: 0.3rem 0.65rem; border-radius: var(--ds-radius-sm);
        cursor: pointer; color: var(--text-secondary); font-size: var(--ds-text-meta);
        display: inline-flex; align-items: center; gap: 0.3rem;
        transition: background 0.12s, border-color 0.12s, color 0.12s;
      }
      .btn-remove-photo:hover { background: var(--status-critical-bg); border-color: var(--status-critical-border); color: var(--status-critical-fg); }

      .actions { display: flex; justify-content: space-between; align-items: center; margin-top: 0.25rem; }
      .btn-primary {
        flex-shrink: 1; white-space: normal; height: auto; line-height: inherit; text-decoration: none; font-size: inherit;
        background: var(--brand-fill); color: var(--brand-fg); border: none; padding: 0.65rem 1.4rem;
        border-radius: var(--ds-radius-md); font-weight: 600; cursor: pointer; font: inherit;
        transition: background var(--duration-base) var(--ease-out);
      }
      .btn-primary:hover { background: var(--brand-fill-hover); }
      .btn-primary:disabled { opacity: 0.6; cursor: not-allowed; }
      .btn-ghost {
        height: auto; line-height: inherit; font-size: inherit;
        background: var(--surface-card); border: 1px solid var(--border-strong); padding: 0.5rem 0.9rem;
        border-radius: var(--ds-radius-sm); cursor: pointer; color: var(--text-primary); font-weight: 500;
        display: inline-flex; align-items: center; gap: 0.45rem; font: inherit;
        transition: background var(--duration-base) var(--ease-out);
      }
      .btn-ghost:hover { background: var(--surface-hover); }
      .btn-ghost:disabled { opacity: 0.6; cursor: progress; }
      .btn-link { flex-shrink: 1; white-space: normal; height: auto; padding: 0; background: none; border: none; color: var(--brand); font-weight: 500; text-decoration: none; font-size: inherit; line-height: inherit; }
      .btn-link:hover { text-decoration: underline; }
    `
  ]
})
export class ReportIssueComponent implements OnInit, OnDestroy {
  private readonly issues = inject(IssueService);
  private readonly jurisdiction = inject(JurisdictionService);
  private readonly upload = inject(UploadService);
  private readonly router = inject(Router);
  private readonly route = inject(ActivatedRoute);
  // Zoneless app: async prefills mutate plain ngModel-bound fields (acId,
  // talukId, …) whose surrounding signals may be unread while the details
  // expander is collapsed — mark for check so the selects actually render.
  private readonly cdr = inject(ChangeDetectorRef);

  /** ?acId= deep link awaiting the all-ACs list (no district given). */
  private pendingQueryAc: number | null = null;
  readonly auth = inject(AuthService);
  readonly i18n = injectLayoutI18n();
  private readonly tenant = inject(TenantService);
  /** On a constituency portal the AC is fixed to the tenant — the picker is
   *  replaced by a read-only line and can't be changed. Null on the apex app. */
  readonly portalAc = computed(() => this.tenant.constituency());
  private readonly profileSvc = inject(ProfileService);
  private readonly heritage = inject(HeritageService);
  private readonly hospitalApi = inject(HospitalService);
  private readonly waterAssets = inject(WaterAssetService);
  private readonly mineralAssets = inject(PortalAssetsService);
  private readonly departmentSvc = inject(DepartmentService);
  private readonly http = inject(HttpClient);
  /** On a constituency portal, the seat's own boundary — the map picker frames
   *  it, dims everything outside, and only accepts pins inside it. */
  readonly portalBoundary = signal<GeoJSON.FeatureCollection | null>(null);

  readonly VERIFY_THRESHOLD = VERIFY_THRESHOLD;
  readonly categories = signal<IssueCategory[]>([]);
  readonly departments = signal<Department[]>([]);
  // Post-submit success state — the filed issue, shown with "what's next" + share.
  readonly submitted = signal<IssueDetail | null>(null);
  // Manual department override UI toggle.
  readonly changingDept = signal(false);
  readonly districts = signal<District[]>([]);
  readonly taluks = signal<Taluk[]>([]);
  readonly villages = signal<Village[]>([]);
  readonly acs = signal<AssemblyConstituency[]>([]);
  // All 234 constituencies for the mandatory picker; the resolved jurisdiction
  // (district/AC/taluk/village) is shown next to the location once GPS resolves.
  readonly allAcs = signal<AssemblyConstituency[]>([]);
  readonly resolvedJur = signal<{ district: string; ac: string; taluk: string; village: string; ward: string; localBody: string } | null>(null);

  readonly paymentMethods = BRIBE_PAYMENT_METHODS;
  readonly dvacPhones = DVAC_PHONES;
  readonly catStyle = issueCategoryStyle;
  // Advanced fields (description, jurisdiction dropdowns, severity) are collapsed
  // by default so the common path is category → location → photo → send.
  readonly showDetails = signal(false);
  // Opt-in map picker — hidden until the user wants to fine-tune the spot.
  readonly showMap = signal(false);

  // Form fields
  category = '';
  title = '';
  description = '';
  districtId: number | null = null;
  talukId: number | null = null;
  villageId: number | null = null;
  acId: number | null = null;
  locationText = '';
  severity = '';
  latitude: number | null = null;
  longitude: number | null = null;

  // Corruption-specific fields
  bribeAmountDemanded: number | null = null;
  bribeAmountPaid: number | null = null;
  bribePaymentMethod = '';

  // Category-specific parameters (declared by the selected category's field schema).
  attributes: Record<string, string | number | boolean> = {};

  // Curated heritage catalog — combobox suggestions for the heritage-monuments
  // "site" field (fetched once, on first demand; free text stays allowed).
  readonly heritageSites = signal<HeritagePoint[]>([]);
  private heritageSitesRequested = false;
  /** The catalog as design-system combobox options (name + district hint). */
  readonly heritageSiteOptions = computed<ComboboxOption[]>(() =>
    this.heritageSites().map((s) => ({ value: s.name, hint: s.district }))
  );
  /** Current value of the heritage "site" attribute (signal so the combobox re-renders). */
  readonly siteAttr = signal('');

  // Government-hospital catalog — type-ahead suggestions for the health category's
  // "facility" field (fetched once, on first demand; free text stays allowed).
  readonly hospitalCatalog = signal<Hospital[]>([]);
  private hospitalCatalogRequested = false;
  /** The catalog as design-system combobox options (name + district hint). */
  readonly hospitalOptions = computed<ComboboxOption[]>(() =>
    this.hospitalCatalog().map((h) => ({ value: h.name, hint: h.districtName }))
  );
  /** Current value of the "facility" attribute (signal so the combobox re-renders). */
  readonly facilityAttr = signal('');
  // Manual department-classification override; '' = use the category default.
  departmentSlug = '';

  // The facility this report is about, when launched from a hospital page. Shown
  // as a read-only chip and submitted as hospitalId so the hospital page can list
  // its issues. Clearable if the citizen is actually reporting something else.
  hospitalId: number | null = null;
  hospitalName = '';

  // The police station this report is about, when launched from a station page.
  // Submitted as policeStationId so the station page can list its issues. Crime /
  // safety reports without an explicit station are associated with the nearest
  // station by the backend (by location), so this is only the "reported about" link.
  policeStationId: number | null = null;
  policeStationName = '';

  // The waterbody this report is about, when launched from a waterbody page.
  // Submitted as waterAssetId so the waterbody page can list its issues.
  waterAssetId: number | null = null;
  waterAssetName = '';

  // The quarry / lease this report is about, when launched from a mineral-asset
  // page. Submitted as mineralAssetId (explicit id only — never proximity) so the
  // asset's complaint count becomes real (G1). Clearable if reporting elsewhere.
  mineralAssetId: number | null = null;
  mineralAssetName = '';

  // Visibility — signed-in reporters can keep an issue private to themselves.
  isPublic = true;

  // Upload state
  photoPublicUrl = '';
  readonly previewUrl = signal<string | null>(null);
  readonly uploading = signal(false);
  readonly uploadError = signal('');

  // UI state
  readonly locating = signal(false);
  readonly locationError = signal('');
  readonly submitting = signal(false);
  readonly error = signal('');

  // Duplicate detection — nearby open issues in the same category.
  readonly similarIssues = signal<Issue[]>([]);
  readonly dismissedSimilar = signal(false);
  /** Inputs of the last duplicate lookup sent — so the several async prefill
   *  paths (deep link, profile, draft) that each complete a piece of the
   *  category + location can all call {@link checkSimilar} without re-fetching. */
  private similarKey = '';

  get isCorruption(): boolean { return this.category === 'corruption-bribery'; }
  get isWomenSafety(): boolean { return this.category === 'women-safety'; }
  get isCrime(): boolean { return this.category === 'crime-reporting'; }
  /** Categories that surface the emergency-helpline banner (police/safety matters). */
  get showsSafetyBanner(): boolean { return this.isWomenSafety || this.isCrime; }
  /** Mining reports carry a real retaliation risk — surface the safe-reporting
   *  notice whether the category is picked directly or a quarry is deep-linked. */
  get isMining(): boolean { return this.category === 'mining-quarrying' || this.mineralAssetId !== null; }

  /** Keep public copy accurate while web and API releases roll out independently. */
  publicFieldHelp(help: string): string {
    return help === LEGACY_ROAD_ROUTING_HELP ? ROAD_CLASSIFICATION_HELP : help;
  }

  /** Display name of the category's default public department classification. */
  autoDeptName(): string {
    const slug = this.selectedCategory()?.departmentSlug;
    return this.departments().find((d) => d.id === slug)?.name ?? '';
  }

  /** The public department classification: manual override if chosen, else default. */
  routedDeptName(): string {
    if (this.departmentSlug) {
      return this.departments().find((d) => d.id === this.departmentSlug)?.name ?? this.departmentSlug;
    }
    return this.autoDeptName();
  }

  /** The elected representative whose record this report will appear on. */
  selectedRep(): string | null {
    if (!this.acId) return null;
    const ac = this.allAcs().find((a) => a.id === this.acId);
    if (!ac) return null;
    if (ac.mlaName) {
      return `${this.i18n.t('This appears on the public record for')} ${ac.name} — MLA ${ac.mlaName}${ac.mlaParty ? ' (' + ac.mlaParty + ')' : ''}.`;
    }
    return `${this.i18n.t('This appears on the public record for')} ${ac.name}.`;
  }

  /** Manual constituency pick: record its district and reflect it next to location. */
  onAcChange(): void {
    const ac = this.allAcs().find((a) => a.id === this.acId);
    if (!ac) {
      return;
    }
    if (ac.districtId) {
      this.districtId = ac.districtId;
    }
    // A manual pick gives us district + constituency, but not taluk/village.
    this.resolvedJur.set({ district: ac.districtName ?? '', ac: ac.name, taluk: '', village: '', ward: '', localBody: '' });
    this.checkSimilar();
  }

  /** Re-run duplicate detection when the category changes. */
  onCategoryChange(): void {
    this.dismissedSimilar.set(false);
    this.checkSimilar();
  }

  /**
   * Best-effort search for nearby open issues in this category. Never blocks
   * submission — failures simply yield no prompt.
   *
   * Runs whenever the category or the location changes — typed, picked, or
   * filled in asynchronously by a deep link / profile / draft prefill. A call
   * with the same inputs as the last lookup is a no-op.
   */
  checkSimilar(): void {
    if (this.dismissedSimilar() || !this.category) {
      this.clearSimilar();
      return;
    }
    const hasLoc = (this.latitude != null && this.longitude != null) || this.districtId != null;
    if (!hasLoc) {
      this.clearSimilar();
      return;
    }
    const key = [this.category, this.districtId, this.latitude, this.longitude].join('|');
    if (key === this.similarKey) return;
    this.similarKey = key;
    this.issues
      .similar({
        category: this.category,
        districtId: this.districtId ?? undefined,
        lat: this.latitude ?? undefined,
        lng: this.longitude ?? undefined
      })
      .subscribe({
        next: (items) => { if (this.similarKey === key) this.similarIssues.set(items); },
        error: () => { if (this.similarKey === key) this.similarIssues.set([]); }
      });
  }

  private clearSimilar(): void {
    this.similarKey = '';
    this.similarIssues.set([]);
  }

  selectedCategory(): IssueCategory | undefined {
    return this.categories().find((c) => c.slug === this.category);
  }

  /** Pick a category from the chips (mirrors the old select's change handler). */
  selectCategory(slug: string): void {
    this.category = slug;
    // Reset category-specific state whenever the category changes.
    this.attributes = {};
    this.siteAttr.set('');
    this.departmentSlug = '';
    this.changingDept.set(false);
    // Sensitive reports default to private (only the reporter sees them): women &
    // child safety, and mining/quarrying — reporting a quarry carries real
    // retaliation risk (see the safe-reporting notice), so a signed-in reporter
    // starts private and can still choose to publish. Anonymous sensitive reports
    // are already forced private server-side (resolveIsPublic/anonymousIsPublic).
    this.isPublic = slug !== 'women-safety' && slug !== 'mining-quarrying';
    this.facilityAttr.set('');
    this.maybeLoadHeritageSites();
    this.maybeLoadHospitals();
    this.onCategoryChange();
  }

  /** Fetch the heritage catalog once, when the heritage category is first picked —
   *  it feeds the "site" field's type-ahead suggestions. */
  private maybeLoadHeritageSites(): void {
    if (this.category !== 'heritage-monuments' || this.heritageSitesRequested) return;
    this.heritageSitesRequested = true;
    this.heritage.points().subscribe({
      next: (sites) => {
        this.heritageSites.set(sites);
        this.cdr.markForCheck();
      },
      error: () => {},
    });
  }

  /** Fetch the government-hospital catalog once, when the public-health category
   *  is first picked — it feeds the "facility" field's type-ahead suggestions. */
  private maybeLoadHospitals(): void {
    if (this.category !== 'public-health' || this.hospitalCatalogRequested) return;
    this.hospitalCatalogRequested = true;
    this.hospitalApi.list().subscribe({
      next: (hs) => {
        this.hospitalCatalog.set(hs);
        this.cdr.markForCheck();
      },
      error: () => {},
    });
  }

  /** The heritage "site" combobox value changed (typed or picked). */
  onHeritageSiteInput(value: string): void {
    this.attributes['site'] = value;
    this.siteAttr.set(value);
  }

  /** A catalog site was picked from the suggestion list: drop the map pin on it
   *  and name the place — the citizen can still move the pin or edit the text. */
  onHeritageSitePicked(name: string): void {
    const match = this.heritageSites().find((s) => s.name === name);
    if (!match) return;
    if (this.latitude == null && this.longitude == null) {
      this.latitude = match.latitude;
      this.longitude = match.longitude;
    }
    if (!this.locationText) {
      this.locationText = `${this.i18n.t('Near')} ${match.name}`;
    }
    this.cdr.markForCheck();
  }

  /** The "facility" combobox value changed (typed or picked). Free text is
   *  allowed; if the citizen edits away from a previously-picked hospital, drop
   *  the hospitalId link so it doesn't carry a stale facility reference. */
  onFacilityInput(value: string): void {
    this.attributes['facility'] = value;
    this.facilityAttr.set(value);
    if (this.hospitalId != null && value.trim() !== this.hospitalName.trim()) {
      this.hospitalId = null;
      this.hospitalName = '';
    }
  }

  /** A hospital was picked from the suggestion list: link the report to that
   *  facility (hospitalId) so its hospital page can list the issue and the
   *  health portal scopes it, and drop the map pin on it. */
  onFacilityPicked(name: string): void {
    const match = this.hospitalCatalog().find((h) => h.name === name);
    if (!match) return;
    this.hospitalId = match.id;
    this.hospitalName = match.name;
    this.attributes['facility'] = match.name;
    this.facilityAttr.set(match.name);
    if (this.latitude == null && this.longitude == null && match.latitude != null && match.longitude != null) {
      this.latitude = match.latitude;
      this.longitude = match.longitude;
    }
    if (!this.locationText) {
      this.locationText = match.name;
    }
    this.cdr.markForCheck();
  }

  /** Detach the report from the hospital (citizen is reporting something else). */
  clearHospital(): void {
    this.hospitalId = null;
    this.hospitalName = '';
    this.facilityAttr.set('');
    if (this.attributes['facility']) delete this.attributes['facility'];
  }

  /** Detach the report from the police station (citizen is reporting something else). */
  clearPoliceStation(): void {
    this.policeStationId = null;
    this.policeStationName = '';
  }

  /** Detach the report from the waterbody (citizen is reporting something else). */
  clearWaterAsset(): void {
    this.waterAssetId = null;
    this.waterAssetName = '';
  }

  /** Detach the report from the quarry/lease (citizen is reporting something else). */
  clearMineralAsset(): void {
    this.mineralAssetId = null;
    this.mineralAssetName = '';
  }

  readonly linkCopied = signal(false);

  /** Copy the report's canonical URL — the anonymous reporter's only receipt. */
  copyReportLink(id: number): void {
    const url = `${location.origin}/issues/${id}`;
    void navigator.clipboard?.writeText(url).then(() => {
      this.linkCopied.set(true);
      setTimeout(() => this.linkCopied.set(false), 2500);
    });
  }

  /** Official helpline for the filed issue's category (success panel). */
  readonly helpline = (s: IssueDetail) => escalationFor(s.categorySlug);
  readonly helplinePhone = escalationPhone;

  /** Branded share card for the just-filed report — same card as issue detail. */
  /** Mirrors the server's X eligibility: public and not a confidential category. */
  xShareable(i: IssueDetail): boolean {
    return i.isPublic !== false && !REPORT_X_EXCLUDED.has(i.categorySlug ?? '');
  }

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

  /** Reset the form for another report, keeping the location for convenience. */
  reportAnother(): void {
    this.clearDraft();
    this.submitted.set(null);
    this.category = '';
    this.title = '';
    this.description = '';
    this.attributes = {};
    this.departmentSlug = '';
    this.changingDept.set(false);
    this.bribeAmountDemanded = null;
    this.bribeAmountPaid = null;
    this.bribePaymentMethod = '';
    this.isPublic = true;
    this.clearSimilar();
    this.dismissedSimilar.set(false);
    this.error.set('');
    this.clearPhoto();
    if (typeof window !== 'undefined') window.scrollTo({ top: 0, behavior: 'smooth' });
  }

  ngOnInit(): void {
    // Deep-link prefills (?category= &districtId= &acId=) from district,
    // department and promise pages — explicit intent, so they win over the
    // saved-profile prefill for the overlapping fields.
    const qp = this.route.snapshot.queryParamMap;
    const qCategory = qp.get('category') ?? '';
    const qDistrict = Number(qp.get('districtId')) || null;
    const qAc = Number(qp.get('acId')) || null;
    if (qAc && !qDistrict) this.pendingQueryAc = qAc;

    // Constituency portal: lock the AC to the tenant. Seed it as the pending AC
    // (row id) so it selects + backfills the district once the all-ACs list is
    // in, exactly like an ?acId= deep link — but the picker is read-only (below).
    const lock = this.portalAc();
    if (lock) {
      this.pendingQueryAc = lock.id;
      // Fetch the seat's boundary so the map picker can frame it, dim the
      // surroundings, and refuse pins dropped outside the constituency.
      this.http
        .get<GeoJSON.FeatureCollection>(`${environment.apiUrl}/assembly-constituency-boundaries?acNumber=${lock.acNumber}`)
        .subscribe({
          next: (fc) => { this.portalBoundary.set(fc); this.cdr.markForCheck(); },
          error: () => {},
        });
    }

    // Facility / location deep-link (e.g. "Report an issue at this hospital"):
    // link the issue to the hospital, name the place, drop the map pin and
    // prefill the facility attribute.
    const qFacility = qp.get('facility') ?? '';
    // "Report an issue near this site": name the heritage site in the report.
    const qSite = qp.get('site') ?? '';
    const qLoc = qp.get('locationText') ?? '';
    const qLat = Number(qp.get('lat'));
    const qLng = Number(qp.get('lng'));
    const qHospitalId = Number(qp.get('hospitalId')) || null;
    if (qHospitalId) {
      this.hospitalId = qHospitalId;
      this.hospitalName = qFacility;
    }
    // "Report an issue about this station": link the issue to the police station.
    const qPoliceStationId = Number(qp.get('policeStationId')) || null;
    if (qPoliceStationId) {
      this.policeStationId = qPoliceStationId;
      this.policeStationName = qp.get('station') ?? qFacility;
    }
    // "Report an issue here" from a waterbody page: link the issue to the
    // waterbody and fetch its display name (the link only carries the id).
    const qWaterAssetId = Number(qp.get('waterAssetId')) || null;
    if (qWaterAssetId) {
      this.waterAssetId = qWaterAssetId;
      this.loadWaterAssetName(qWaterAssetId);
    }
    // "Report illegal activity here" from a quarry/lease page: attach the report
    // to that asset (explicit id) and fetch its name for the banner + map pin.
    const qMineralAssetId = Number(qp.get('mineralAssetId')) || null;
    if (qMineralAssetId) {
      this.mineralAssetId = qMineralAssetId;
      this.loadMineralAssetName(qMineralAssetId);
    }
    if (qLoc) this.locationText = qLoc;
    if (Number.isFinite(qLat) && Number.isFinite(qLng) && qLat !== 0 && qLng !== 0) {
      this.latitude = qLat;
      this.longitude = qLng;
    }

    this.issues.categories().subscribe({
      next: (c) => {
        this.categories.set(c);
        // A hospital / heritage-site deep-link ("Report at this hospital",
        // "Report near this site") is explicit intent and must win even over a
        // restored draft that set a category. Plain ?category= links still
        // defer to an existing draft.
        if (qCategory && c.some((x) => x.slug === qCategory) && (qHospitalId || qPoliceStationId || qSite || !this.category)) {
          this.selectCategory(qCategory);
          // selectCategory resets attributes, so apply the facility/site after it.
          if (qFacility) {
            this.attributes['facility'] = qFacility;
            this.facilityAttr.set(qFacility);
          }
          if (qSite) {
            this.attributes['site'] = qSite;
            this.siteAttr.set(qSite);
          }
          this.cdr.markForCheck();
        }
      },
      error: () => {}
    });
    this.departmentSvc.catalog().subscribe({ next: (d) => this.departments.set(d), error: () => {} });
    this.profileSvc.allAssemblyConstituencies().subscribe({
      next: (a) => {
        this.allAcs.set(a);
        // AC-only deep link resolves once the all-ACs list is in: selecting it
        // backfills the district and loads taluks via the normal change path.
        if (this.pendingQueryAc && !this.acId) {
          this.acId = this.pendingQueryAc;
          this.pendingQueryAc = null;
          this.onAcChange();
          this.cdr.markForCheck();
        }
      },
      error: () => {}
    });
    this.jurisdiction.districts().subscribe({
      next: (d) => {
        this.districts.set(d);
        if (qDistrict) {
          this.districtId = qDistrict;
          this.loadAcs(qDistrict, qAc);
          this.jurisdiction.taluks(qDistrict).subscribe({ next: (t) => this.taluks.set(t), error: () => {} });
          this.checkSimilar();
        } else if (!qAc) {
          this.prefillFromProfile();
        }
      },
      error: () => {}
    });
    // Location is fetched only when the user explicitly taps "Use my current
    // location" — we never prompt for geolocation on page load.

    // A returning draft (sign-in round-trip, accidental navigation) overrides
    // the generic prefills — it is what the citizen actually typed.
    this.restoreDraft();

    // ...but a hospital deep-link is explicit intent: re-assert it so a restored
    // draft can't drop the facility link or overwrite the hospital's location.
    if (qHospitalId) {
      this.hospitalId = qHospitalId;
      this.hospitalName = qFacility;
      if (qLoc) this.locationText = qLoc;
    }
    if (qPoliceStationId) {
      this.policeStationId = qPoliceStationId;
      this.policeStationName = qp.get('station') ?? qFacility;
      if (qLoc) this.locationText = qLoc;
    }
    if (qWaterAssetId) {
      this.waterAssetId = qWaterAssetId;
    }
    if (qMineralAssetId) {
      this.mineralAssetId = qMineralAssetId;
      // "Report illegal activity here" from a quarry is explicit intent: a
      // restored draft must not leave the report on the wrong category. Re-assert
      // the deep-linked mining category — the same protection the hospital/police/
      // site guard gives in the categories() handler, which the quarry link lacked.
      // (The link itself is re-asserted above; selectCategory keeps mineralAssetId.)
      if (qCategory && this.category !== qCategory) this.selectCategory(qCategory);
    }
  }

  /** Resolve the deep-linked waterbody's name for the banner (and pin the map
   *  on it when the citizen has not set a location yet). */
  private loadWaterAssetName(id: number): void {
    this.waterAssets.waterAsset(id).subscribe({
      next: (d) => {
        if (this.waterAssetId !== id) return;
        this.waterAssetName = this.i18n.pick(d.name, d.nameLocal);
        if (this.latitude == null && this.longitude == null && d.latitude && d.longitude) {
          this.latitude = d.latitude;
          this.longitude = d.longitude;
          this.checkSimilar();
        }
        if (!this.locationText) this.locationText = `${this.i18n.t('Near')} ${d.name}`;
        this.cdr.markForCheck();
      },
      error: () => {},
    });
  }

  /** Resolve the deep-linked quarry/lease's name for the banner (and pin the map
   *  on it when the citizen has not set a location yet). Mirrors the waterbody
   *  path; the link carries only the id. */
  private loadMineralAssetName(id: number): void {
    this.mineralAssets.mineralAssetDetail(id).subscribe({
      next: (d) => {
        if (this.mineralAssetId !== id) return;
        this.mineralAssetName = this.i18n.pick(d.name, d.nameLocal);
        if (this.latitude == null && this.longitude == null && d.latitude && d.longitude) {
          this.latitude = d.latitude;
          this.longitude = d.longitude;
          this.checkSimilar();
        }
        if (!this.locationText) this.locationText = `${this.i18n.t('Near')} ${d.name}`;
        this.cdr.markForCheck();
      },
      error: () => {},
    });
  }

  private prefillFromProfile(): void {
    const user = this.auth.user();
    if (!user?.districtId) return;
    this.districtId = user.districtId;
    this.checkSimilar();
    this.loadAcs(user.districtId, user.assemblyConstituencyId);
    this.jurisdiction.taluks(user.districtId).subscribe({
      next: (t) => {
        this.taluks.set(t);
        if (user.talukId) {
          this.talukId = user.talukId;
          this.cdr.markForCheck();
          this.jurisdiction.villages(user.talukId).subscribe({
            next: (v) => {
              this.villages.set(v);
              if (user.villageId) {
                this.villageId = user.villageId;
                this.cdr.markForCheck();
              }
            },
            error: () => {}
          });
        }
      },
      error: () => {}
    });
  }

  ngOnDestroy(): void {
    const url = this.previewUrl();
    if (url) URL.revokeObjectURL(url);
    // Leaving mid-form (e.g. the "Sign in to track" nudge) used to destroy a
    // typed draft — persist it per-tab and rehydrate on return.
    this.saveDraft();
  }

  private static readonly DRAFT_KEY = 'nammatn-report-draft';

  private saveDraft(): void {
    if (this.submitted()) return; // submitted = done, nothing to restore
    const draft = {
      category: this.category, title: this.title, description: this.description,
      locationText: this.locationText, severity: this.severity,
      districtId: this.districtId, acId: this.acId, isPublic: this.isPublic,
      attributes: this.attributes,
      bribeAmountDemanded: this.bribeAmountDemanded, bribeAmountPaid: this.bribeAmountPaid,
      bribePaymentMethod: this.bribePaymentMethod,
    };
    const hasContent = draft.category || draft.title || draft.description || draft.locationText;
    try {
      if (hasContent) sessionStorage.setItem(ReportIssueComponent.DRAFT_KEY, JSON.stringify(draft));
      else sessionStorage.removeItem(ReportIssueComponent.DRAFT_KEY);
    } catch { /* storage unavailable — drafts are best-effort */ }
  }

  private clearDraft(): void {
    try { sessionStorage.removeItem(ReportIssueComponent.DRAFT_KEY); } catch {}
  }

  /** Restore a per-tab draft; typed content wins over generic prefills. */
  private restoreDraft(): boolean {
    let raw: string | null = null;
    try { raw = sessionStorage.getItem(ReportIssueComponent.DRAFT_KEY); } catch {}
    if (!raw) return false;
    try {
      const d = JSON.parse(raw);
      if (d.category) {
        this.category = d.category;
        this.maybeLoadHeritageSites();
        this.maybeLoadHospitals();
      }
      this.title = d.title ?? '';
      this.description = d.description ?? '';
      this.locationText = d.locationText ?? '';
      this.severity = d.severity ?? '';
      this.isPublic = d.isPublic ?? true;
      this.attributes = d.attributes ?? {};
      this.siteAttr.set(String(this.attributes['site'] ?? ''));
      this.facilityAttr.set(String(this.attributes['facility'] ?? ''));
      this.bribeAmountDemanded = d.bribeAmountDemanded ?? null;
      this.bribeAmountPaid = d.bribeAmountPaid ?? null;
      this.bribePaymentMethod = d.bribePaymentMethod ?? '';
      if (d.description || d.severity) this.showDetails.set(true);
      if (d.acId && !this.acId) this.pendingQueryAc = d.acId; // applied once allAcs loads
      if (d.districtId && !this.districtId) {
        this.districtId = d.districtId;
        this.loadAcs(d.districtId, d.acId ?? null);
        this.jurisdiction.taluks(d.districtId).subscribe({ next: (t) => this.taluks.set(t), error: () => {} });
      }
      this.checkSimilar();
      this.cdr.markForCheck();
      return true;
    } catch {
      return false;
    }
  }

  onDistrictChange(): void {
    this.talukId = null;
    this.villageId = null;
    this.acId = null;
    this.taluks.set([]);
    this.villages.set([]);
    this.acs.set([]);
    if (this.districtId) {
      this.jurisdiction.taluks(this.districtId).subscribe({ next: (t) => this.taluks.set(t), error: () => {} });
      this.loadAcs(this.districtId);
    }
    this.checkSimilar();
  }

  private loadAcs(districtId: number, preselect?: number | null): void {
    this.profileSvc.assemblyConstituencies(districtId).subscribe({
      next: (a) => {
        this.acs.set(a);
        if (preselect != null) {
          this.acId = preselect;
          this.cdr.markForCheck();
        }
      },
      error: () => {}
    });
  }

  onTalukChange(): void {
    this.villageId = null;
    this.villages.set([]);
    if (this.talukId) {
      this.jurisdiction.villages(this.talukId).subscribe({ next: (v) => this.villages.set(v), error: () => {} });
    }
  }

  useMyLocation(): void {
    if (!navigator.geolocation) {
      this.locationError.set(this.i18n.t('Geolocation is not available in this browser.'));
      return;
    }
    this.locating.set(true);
    this.locationError.set('');
    navigator.geolocation.getCurrentPosition(
      (pos) => this.resolveAndFill(+pos.coords.latitude.toFixed(5), +pos.coords.longitude.toFixed(5)),
      () => {
        this.locating.set(false);
        // No GPS — the citizen must pick their constituency below (it's mandatory).
        this.locationError.set(this.i18n.t('Could not get your location. Please select your assembly constituency below, or pick the spot on the map.'));
      },
      { enableHighAccuracy: true, timeout: 10000 }
    );
  }

  /** A point was picked on the map — resolve + fill, same as GPS. */
  onMapPicked(p: { lat: number; lng: number }): void {
    this.resolveAndFill(p.lat, p.lng);
  }

  /**
   * Resolve a lat/lng into its jurisdiction (district/constituency/taluk/village)
   * and fill the form. Shared by the GPS button and the map picker.
   */
  private resolveAndFill(lat: number, lng: number): void {
    // On a constituency portal, a point outside the locked seat (e.g. GPS drift
    // or a device elsewhere) is refused — the map picker already blocks this, so
    // this guards the "Use my location" path.
    const lock = this.portalAc();
    const fc = this.portalBoundary();
    if (lock && fc && !pointInFeatureCollection(fc, lng, lat)) {
      this.locating.set(false);
      this.locationError.set(this.i18n.t('That spot is outside this constituency — pick a spot inside it.'));
      return;
    }
    this.latitude = lat;
    this.longitude = lng;
    this.checkSimilar();
    this.profileSvc.resolveLocation(lat, lng).subscribe({
      next: (res) => {
        this.locating.set(false);
        // Set whatever resolved — the constituency is the mandatory field; in some
        // urban points only the AC matches (no village/taluk polygon there).
        if (res.assemblyConstituencyId || res.districtId) {
          this.districtId = res.districtId;
          this.talukId = res.talukId;
          this.villageId = res.villageId;
          // On a portal the AC stays locked to the tenant seat — never let a
          // near-edge resolve reassign it to a neighbouring constituency.
          this.acId = lock ? lock.id : res.assemblyConstituencyId;
          this.resolvedJur.set({
            district: res.districtName ?? '',
            ac: lock ? lock.name : (res.assemblyConstituencyName ?? ''),
            taluk: res.talukName ?? '',
            village: res.villageName ?? '',
            // wardName arrives as "Ward 52" — keep just the number so the
            // labelled chip doesn't read "Ward: Ward 52".
            ward: (res.wardName ?? '').replace(/^ward\s+/i, ''),
            localBody: res.localBodyName ?? ''
          });
          this.locationError.set('');
          // Keep the detailed dropdowns in sync for users who open them.
          this.taluks.set([]);
          this.villages.set([]);
          if (res.districtId) {
            this.jurisdiction.taluks(res.districtId).subscribe({
              next: (t) => {
                this.taluks.set(t);
                if (res.talukId) {
                  this.jurisdiction.villages(res.talukId).subscribe({ next: (v) => this.villages.set(v), error: () => {} });
                }
              },
              error: () => {}
            });
          }
        } else {
          this.locationError.set(this.i18n.t('We could not match this point to a Tamil Nadu constituency. Please select your assembly constituency below.'));
        }
      },
      error: () => this.locating.set(false)
    });
  }

  clearLocation(): void {
    this.latitude = null;
    this.longitude = null;
  }

  async onFileSelected(event: Event, input: HTMLInputElement): Promise<void> {
    const file = input.files?.[0];
    if (!file) return;

    this.clearPhoto(input);

    const validationError = this.upload.validate(file);
    if (validationError) {
      this.uploadError.set(validationError);
      input.value = '';
      return;
    }

    this.previewUrl.set(URL.createObjectURL(file));
    this.uploading.set(true);
    this.uploadError.set('');

    try {
      this.photoPublicUrl = await this.upload.uploadPhoto(file);
    } catch {
      this.uploadError.set(this.i18n.t('Upload failed — please try again.'));
      this.clearPhoto(input);
    } finally {
      this.uploading.set(false);
      input.value = '';
    }
  }

  clearPhoto(input?: HTMLInputElement): void {
    const url = this.previewUrl();
    if (url) URL.revokeObjectURL(url);
    this.previewUrl.set(null);
    this.photoPublicUrl = '';
    this.uploadError.set('');
    if (input) input.value = '';
  }

  submit(): void {
    this.error.set('');
    if (!this.category) {
      this.error.set(this.i18n.t('Please choose what the problem is.'));
      return;
    }
    // The assembly constituency is mandatory so every issue is mappable.
    if (!this.acId) {
      this.error.set(this.i18n.t('Please share your location or select your assembly constituency — it is required so your issue appears on the map.'));
      return;
    }
    // A category alone tells nobody what to fix: ask for one line or a photo.
    // Confidential reports ask what happened in their own fields.
    if (!this.selectedCategory()?.confidential && !this.title.trim() && !this.description.trim() && !this.photoPublicUrl) {
      this.error.set(this.i18n.t('Please say in one line what is wrong, or add a photo.'));
      return;
    }
    this.submitting.set(true);

    // With only a photo or a description, the title comes from the category (+ area).
    const cat = this.selectedCategory();
    const where = this.acs().find((a) => a.id === this.acId)?.name;
    const autoTitle = cat ? (where ? `${cat.name} — ${where}` : cat.name) : 'Civic issue';

    const payload = {
      title: (this.title.trim() || autoTitle).slice(0, 160),
      description: this.description.trim() || undefined,
      category: this.category,
      districtId: this.districtId ?? undefined,
      talukId: this.talukId ?? undefined,
      villageId: this.villageId ?? undefined,
      acId: this.acId ?? undefined,
      locationText: this.locationText.trim() || undefined,
      latitude: this.latitude ?? undefined,
      longitude: this.longitude ?? undefined,
      photoUrl: this.photoPublicUrl || undefined,
      severity: (this.severity || undefined) as IssueSeverity | undefined,
      isPublic: this.auth.isAuthenticated() ? this.isPublic : undefined,
      departmentSlug: this.departmentSlug || undefined,
      hospitalId: this.hospitalId ?? undefined,
      policeStationId: this.policeStationId ?? undefined,
      waterAssetId: this.waterAssetId ?? undefined,
      mineralAssetId: this.mineralAssetId ?? undefined,
      attributes: Object.keys(this.attributes).length ? this.attributes : undefined,
      ...(this.isCorruption && {
        bribeAmountDemanded: this.bribeAmountDemanded ?? undefined,
        bribeAmountPaid: this.bribeAmountPaid ?? undefined,
        bribePaymentMethod: this.bribePaymentMethod || undefined,
      }),
    };

    const request$ = this.auth.isAuthenticated()
      ? this.issues.create(payload)
      : this.issues.createAnonymous(payload);

    request$.subscribe({
      next: (issue) => {
        this.submitting.set(false);
        this.clearDraft();
        // Show the "what's next" + share moment instead of jumping straight to the issue.
        this.submitted.set(issue);
        if (typeof window !== 'undefined') window.scrollTo({ top: 0, behavior: 'smooth' });
      },
      error: (err) => {
        this.submitting.set(false);
        this.error.set(err?.error?.error ?? this.i18n.t('Could not submit your report. Please try again.'));
      }
    });
  }
}
