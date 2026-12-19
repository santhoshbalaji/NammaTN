import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import {
  LucideBed, LucidePlus, LucidePencil, LucideTrash2, LucideStar,
  LucideExternalLink, LucideSearch, LucideMapPin, LucideStethoscope, LucideAlertTriangle,
} from '@lucide/angular';
import { Hospital, HospitalType, HospitalWriteInput } from '../../core/hospitals/hospital.models';
import { HospitalService } from '../../core/hospitals/hospital.service';
import { HealthPortalService } from './health-portal.service';
import { PortalContext } from './health-portal.models';
import { JurisdictionService } from '../../core/jurisdiction/jurisdiction.service';
import { District } from '../../core/jurisdiction/jurisdiction.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { InputDirective } from '../../ui/input.directive';
import { SelectDirective } from '../../ui/select.directive';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCheckbox } from '@spartan-ng/helm/checkbox';
import { HlmLabel } from '@spartan-ng/helm/label';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { ConfirmService } from '../../ui/confirm.service';
import { DialogComponent } from '../../ui/dialog.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { FilterTagComponent } from '../../ui/filter-tag.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { matchesQuery, pageSlice, urlListState } from '../../ui/list-query';
import { NoticeComponent } from '../../ui/notice.component';
import { DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent } from '../../ui/directory-page.component';
import { DisplayCasePipe } from '../../ui/display-text';
import { NgTemplateOutlet } from '@angular/common';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PagerComponent } from '../../ui/pager.component';
import { ToastService } from '../../ui/toast.service';

const TYPES: HospitalType[] = ['Medical College', 'District', 'Taluk', 'CHC', 'PHC', 'ESI', 'AYUSH', 'Government Hospital'];

type SortKey = 'name' | 'district' | 'occupancy' | 'updated';

function blankForm(): HospitalWriteInput {
  return {
    name: '', nameLocal: '', hospitalType: 'Government Hospital', districtId: null, talukName: '',
    address: '', phone: '', website: '', bedsTotal: 0, bedsAvailable: null, is24h: false,
    isEmergency: false, specialties: [], accreditation: [], latitude: null, longitude: null,
    isDistrictHead: false,
  };
}

function relativeTime(iso: string | undefined, i18n: I18nService): string {
  if (!iso) return '';
  const ms = Date.now() - new Date(iso).getTime();
  const mins = Math.floor(ms / 60000);
  if (mins < 2) return i18n.t('just now');
  if (mins < 60) return `${mins}${i18n.t('m ago')}`;
  const hrs = Math.floor(mins / 60);
  if (hrs < 24) return `${hrs}${i18n.t('h ago')}`;
  const days = Math.floor(hrs / 24);
  if (days < 30) return `${days}${i18n.t('d ago')}`;
  return `${Math.floor(days / 30)}${i18n.t('mo ago')}`;
}

/** Returns occupancy % of beds in use (0–100), or -1 if no data. */
function occupancyPct(h: Hospital): number {
  if (!h.bedsTotal || h.bedsTotal === 0) return -1;
  // A null beds_available means "not reported", NOT "zero available". Returning
  // -1 lets the template show "—" instead of a misleading 100% occupancy.
  if (h.bedsAvailable == null) return -1;
  const used = Math.max(0, h.bedsTotal - h.bedsAvailable);
  return Math.round((used / h.bedsTotal) * 100);
}

@Component({
  selector: 'app-health-portal-hospitals',
  imports: [
    FormsModule, InputDirective, SelectDirective, HlmBadge, HlmButton, HlmCheckbox, HlmLabel, AsyncComponent,
    DialogComponent, FilterChipsComponent, FilterTagComponent, ListCardComponent, NoticeComponent, DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent, DisplayCasePipe, NgTemplateOutlet,
    PageHeaderComponent, PagerComponent,
    LucidePlus, LucidePencil, LucideTrash2, LucideStar, LucideMapPin,
    LucideStethoscope, LucideAlertTriangle, ],
  template: `
    <!-- The directory pattern (ui-directory-page): header · chips · applied
         filter · toolbar (search left, district, sort last) · count · grid · pager. -->
    <ui-directory-page>
      <ui-page-header class="dp-head" [level]="2"
        [title]="tier() === 'ministry' ? i18n.t('Hospital directory') : i18n.t('My hospitals')"
        [description]="tier() === 'ministry' ? i18n.t('All Tamil Nadu government hospitals.')
          : tier() === 'district' ? i18n.t('Hospitals in your assigned district(s).') : i18n.t('Your assigned hospital(s).')">
        @if (tier() === 'ministry') {
          <button actions hlmBtn size="sm" type="button" (click)="openCreate()">
            <svg lucidePlus class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Add hospital') }}
          </button>
        }
      </ui-page-header>

      @if (tier() === 'ministry') {
        <ui-filter-chips class="dp-chips" [options]="typeOptions()" [value]="list.get('type') || 'all'" controlled
          (picked)="list.setFilters({ type: $event === 'all' ? '' : $event })" [ariaLabel]="i18n.t('Filter by type')" />
      }
      <!-- Active "needs attention" worklist filter (deep-linked from Home) -->
      @if (attentionFilter()) {
        <div class="dp-applied">
          <ui-filter-tag [icon]="icons.alert" (remove)="clearAttention()">{{ i18n.t('Showing') }}: {{ attentionLabel() }}</ui-filter-tag>
        </div>
      }

      @if (tier() === 'ministry') {
        <ui-directory-toolbar class="dp-toolbar" [query]="list.get('q')" (queryChange)="list.setFilters({ q: $event }, { replace: true })"
          [placeholder]="i18n.t('Search name, district, taluk…')" [searchLabel]="i18n.t('Search hospitals')">
          <select hlmSelect [attr.aria-label]="i18n.t('Filter by district')" (change)="list.setFilters({ district: $any($event.target).value })">
            <option value="" [selected]="!list.get('district')">{{ i18n.t('All districts') }}</option>
            @for (d of districts(); track d.id) { <option [value]="'' + d.id" [selected]="list.get('district') === '' + d.id">{{ d.name }}</option> }
          </select>
          <ng-container *ngTemplateOutlet="sortSelect" />
        </ui-directory-toolbar>
      } @else {
        <div class="dp-toolbar hh-sort-only"><ng-container *ngTemplateOutlet="sortSelect" /></div>
      }
      <ng-template #sortSelect>
        <select hlmSelect [attr.aria-label]="i18n.t('Sort by')" (change)="list.setFilters({ sort: $any($event.target).value })">
          <option value="name" [selected]="list.get('sort') === 'name'">{{ i18n.t('Sort') }}: {{ i18n.t('Name') }}</option>
          <option value="district" [selected]="list.get('sort') === 'district'">{{ i18n.t('Sort') }}: {{ i18n.t('District') }}</option>
          <option value="occupancy" [selected]="list.get('sort') === 'occupancy'">{{ i18n.t('Sort') }}: {{ i18n.t('Occupancy') }}</option>
          <option value="updated" [selected]="list.get('sort') === 'updated'">{{ i18n.t('Sort') }}: {{ i18n.t('Last updated') }}</option>
        </select>
      </ng-template>

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="5" [errorText]="error()" (retry)="reload()"
        [emptyText]="hospitals().length === 0
          ? (tier() === 'ministry' ? i18n.t('Use &quot;Add hospital&quot; to register the first facility.') : i18n.t('No hospitals have been assigned to you yet. Contact the health department administrator.'))
          : i18n.t('No results match your filters')">
        @if (hospitals().length > 0) {
          <button emptyActions hlmBtn variant="outline" size="sm" type="button" (click)="clearFilters()">{{ i18n.t('Clear filters') }}</button>
        }
        <ui-result-count class="dp-count" [start]="view().start" [end]="view().end" [total]="view().total" [noun]="i18n.t('hospitals')" />
        <ul class="dp-grid" data-grid="people">
          @for (h of view().items; track h.id) {
            <li>
              <ui-list-card dense [title]="h.name | displayCase" [link]="['/health-portal/hospitals', h.id]"
                [trailing]="h.updatedAt ? i18n.t('Updated') + ' ' + relTime(h.updatedAt) : ''">
                <ng-container badges>
                  @if (h.isDistrictHead) {
                    <span hlmBadge variant="pending" [title]="i18n.t('District HQ hospital')"><svg lucideStar class="h-3 w-3" aria-hidden="true"></svg>{{ i18n.t('HQ') }}</span>
                  }
                  <span hlmBadge variant="outline">{{ i18n.t(h.hospitalType) }}</span>
                  @if (bedOccPct(h) >= 0) {
                    <span hlmBadge [variant]="occVariant(bedOccPct(h))">{{ bedOccPct(h) }}% · {{ h.bedsAvailable ?? '?' }}/{{ h.bedsTotal }} {{ i18n.t('beds free') }}</span>
                  } @else if (tier() === 'ministry') {
                    <span hlmBadge variant="critical"><svg lucideAlertTriangle class="h-3 w-3" aria-hidden="true"></svg>{{ i18n.t('No beds recorded') }}</span>
                  }
                  @if (doctorsTotal(h) > 0) {
                    <span hlmBadge variant="secondary"><svg lucideStethoscope class="h-3 w-3" aria-hidden="true"></svg>{{ doctorsPresent(h) }} / {{ doctorsTotal(h) }} {{ i18n.t('doctors present') }}</span>
                  } @else if (tier() === 'ministry' && doctorsTotal(h) === 0) {
                    <span hlmBadge variant="pending"><svg lucideAlertTriangle class="h-3 w-3" aria-hidden="true"></svg>{{ i18n.t('No staff on roster') }}</span>
                  }
                </ng-container>
                <ng-container meta>
                  @if (h.nameLocal) { <span lang="ta">{{ h.nameLocal }}</span> }
                  <span><svg lucideMapPin aria-hidden="true"></svg>{{ h.districtName }}@if (h.talukName) { · {{ h.talukName }} }</span>
                  @if (h.phone) { <span>{{ h.phone }}</span> }
                  @if (h.updatedByName) { <span>{{ i18n.t('by') }} {{ h.updatedByName }}</span> }
                </ng-container>
                @if (tier() === 'ministry') {
                  <div aside class="hh-acts">
                    <button hlmBtn variant="ghost" size="icon-sm" type="button" (click)="openEdit(h)"
                      [title]="i18n.t('Edit identity details')" [attr.aria-label]="i18n.t('Edit identity details') + ': ' + h.name">
                      <svg lucidePencil class="h-4 w-4" aria-hidden="true"></svg>
                    </button>
                    <button hlmBtn variant="ghost" size="icon-sm" type="button" class="hh-danger" (click)="remove(h)"
                      [title]="i18n.t('Delete hospital')" [attr.aria-label]="i18n.t('Delete hospital') + ': ' + h.name">
                      <svg lucideTrash2 class="h-4 w-4" aria-hidden="true"></svg>
                    </button>
                  </div>
                }
              </ui-list-card>
            </li>
          }
        </ul>
        <ui-pager class="dp-pager" [page]="view().page" [lastPage]="view().pageCount" [hasMore]="view().page < view().pageCount"
          [pageSize]="list.pageSize()" [pageSizes]="list.pageSizes" [sizeLabel]="i18n.t('Hospitals per page')"
          (first)="list.go(1)" (prev)="list.go(view().page - 1)" (next)="list.go(view().page + 1)" (last)="list.go(view().pageCount)"
          (pageSizeChange)="list.setPageSize($event)" />
      </ui-async>
    </ui-directory-page>

    <!-- ── Ministry create / edit dialog ── -->
    <ui-dialog [open]="tier() === 'ministry' && editingId() !== null" (openChange)="$event ? null : cancel()" size="lg"
      [title]="(editingId() ?? 0) > 0 ? i18n.t('Edit hospital details') : i18n.t('New hospital')" [closeLabel]="i18n.t('Close')">
      <form id="hh-form" class="hh-form" (submit)="$event.preventDefault(); save()">
        <fieldset class="hh-group">
          <legend class="hh-legend">{{ i18n.t('Identity') }}</legend>
          <div class="hh-grid">
            <div class="hh-f hh-f--wide">
              <label hlmLabel for="hh-name">{{ i18n.t('Name') }} <span class="hh-req" aria-hidden="true">*</span></label>
              <input hlmInput uiDialogAutofocus id="hh-name" name="name" required [(ngModel)]="form.name" [placeholder]="i18n.t('e.g. Government Headquarters Hospital, Erode')" />
            </div>
            <div class="hh-f hh-f--wide">
              <label hlmLabel for="hh-name-ta">{{ i18n.t('Name (Tamil)') }}</label>
              <input hlmInput id="hh-name-ta" name="nameLocal" lang="ta" [(ngModel)]="form.nameLocal" placeholder="அரசு தலைமை மருத்துவமனை" />
            </div>
            <div class="hh-f">
              <label hlmLabel for="hh-type">{{ i18n.t('Type') }}</label>
              <select hlmSelect id="hh-type" name="type" [(ngModel)]="form.hospitalType">
                @for (t of types; track t) { <option [value]="t">{{ i18n.t(t) }}</option> }
              </select>
            </div>
            <div class="hh-f">
              <label hlmLabel for="hh-district">{{ i18n.t('District') }}</label>
              <select hlmSelect id="hh-district" name="district" [(ngModel)]="form.districtId">
                <option [ngValue]="null">{{ i18n.t('— none —') }}</option>
                @for (d of districts(); track d.id) { <option [ngValue]="d.id">{{ d.name }}</option> }
              </select>
            </div>
            <div class="hh-f">
              <label hlmLabel for="hh-taluk">{{ i18n.t('Taluk') }}</label>
              <input hlmInput id="hh-taluk" name="taluk" [(ngModel)]="form.talukName" [placeholder]="i18n.t('e.g. Erode')" />
            </div>
            <div class="hh-check">
              <hlm-checkbox inputId="hh-hq" name="hq" [(ngModel)]="form.isDistrictHead" />
              <label hlmLabel for="hh-hq">{{ i18n.t('District HQ') }} <em>{{ i18n.t('(apex hospital)') }}</em></label>
            </div>
          </div>
        </fieldset>

        <fieldset class="hh-group">
          <legend class="hh-legend">{{ i18n.t('Contact') }}</legend>
          <div class="hh-grid">
            <div class="hh-f">
              <label hlmLabel for="hh-phone">{{ i18n.t('Phone') }}</label>
              <input hlmInput id="hh-phone" name="phone" type="tel" [(ngModel)]="form.phone" placeholder="+91 424 2222222" />
            </div>
            <div class="hh-f hh-f--wide">
              <label hlmLabel for="hh-web">{{ i18n.t('Website') }}</label>
              <input hlmInput id="hh-web" name="web" type="url" [(ngModel)]="form.website" placeholder="https://" />
            </div>
            <div class="hh-f hh-f--full">
              <label hlmLabel for="hh-addr">{{ i18n.t('Address') }}</label>
              <input hlmInput id="hh-addr" name="addr" [(ngModel)]="form.address" />
            </div>
          </div>
        </fieldset>

        <fieldset class="hh-group">
          <legend class="hh-legend">{{ i18n.t('Capacity & location') }}</legend>
          <div class="hh-grid">
            <div class="hh-f">
              <label hlmLabel for="hh-beds">{{ i18n.t('Total beds') }}</label>
              <input hlmInput id="hh-beds" name="beds" type="number" min="0" [(ngModel)]="form.bedsTotal" />
            </div>
            <div class="hh-f">
              <label hlmLabel for="hh-avail">{{ i18n.t('Available beds') }}</label>
              <input hlmInput id="hh-avail" name="avail" type="number" min="0" [(ngModel)]="form.bedsAvailable" placeholder="—" />
            </div>
            <div class="hh-f">
              <label hlmLabel for="hh-lat">{{ i18n.t('Latitude') }}</label>
              <input hlmInput id="hh-lat" name="lat" type="number" [(ngModel)]="form.latitude" placeholder="11.xxxxx" />
            </div>
            <div class="hh-f">
              <label hlmLabel for="hh-lng">{{ i18n.t('Longitude') }}</label>
              <input hlmInput id="hh-lng" name="lng" type="number" [(ngModel)]="form.longitude" placeholder="77.xxxxx" />
            </div>
          </div>
        </fieldset>

        <fieldset class="hh-group">
          <legend class="hh-legend">{{ i18n.t('Specialties & accreditation') }}</legend>
          <div class="hh-grid">
            <div class="hh-f hh-f--wide">
              <label hlmLabel for="hh-spec">{{ i18n.t('Specialties') }} <em class="hh-hint">{{ i18n.t('(comma-separated)') }}</em></label>
              <input hlmInput id="hh-spec" name="spec" [(ngModel)]="specialtiesText" placeholder="Cardiology, Nephrology, …" />
            </div>
            <div class="hh-f hh-f--wide">
              <label hlmLabel for="hh-acc">{{ i18n.t('Accreditation') }} <em class="hh-hint">{{ i18n.t('(comma-separated)') }}</em></label>
              <input hlmInput id="hh-acc" name="acc" [(ngModel)]="accreditationText" placeholder="NABH, NABL" />
            </div>
            <div class="hh-check">
              <hlm-checkbox inputId="hh-24h" name="h24" [(ngModel)]="form.is24h" />
              <label hlmLabel for="hh-24h">{{ i18n.t('24-hour') }}</label>
            </div>
            <div class="hh-check">
              <hlm-checkbox inputId="hh-er" name="er" [(ngModel)]="form.isEmergency" />
              <label hlmLabel for="hh-er">{{ i18n.t('Emergency services') }}</label>
            </div>
          </div>
        </fieldset>
        @if (saveError()) { <ui-notice tone="critical" live>{{ saveError() }}</ui-notice> }
      </form>
      <div uiDialogFooter>
        <button hlmBtn variant="outline" type="button" (click)="cancel()">{{ i18n.t('Cancel') }}</button>
        <button hlmBtn type="submit" form="hh-form" [disabled]="saving()">{{ saving() ? i18n.t('Saving…') : i18n.t('Save hospital') }}</button>
      </div>
    </ui-dialog>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .page-head { padding: 0 0 var(--ds-space-md); }
    .hh-sort-only { display: flex; justify-content: flex-end; }
    .hh-sort-only select { width: auto; }
    .hh-acts { flex-direction: row; gap: var(--ds-space-2xs); }
    .hh-danger { color: var(--status-critical-fg); }
    .hh-form { display: flex; flex-direction: column; gap: var(--ds-space-md); }
    .hh-group { margin: 0; padding: 0; border: 0; min-width: 0; }
    .hh-legend { margin-bottom: var(--ds-space-xs); font-size: var(--ds-text-label); font-weight: 700; color: var(--text-muted); }
    .hh-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: var(--ds-space-sm); }
    @media (max-width: 640px) { .hh-grid { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); } }
    .hh-f { display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: 0; }
    .hh-f--wide { grid-column: span 2; }
    .hh-f--full { grid-column: 1 / -1; }
    .hh-check { display: flex; align-items: center; gap: var(--ds-space-xs); grid-column: span 2; }
    .hh-req { color: var(--status-critical-fg); }
    .hh-hint { font-weight: 400; color: var(--text-muted); }
  `],
})
export class HealthPortalHospitalsComponent implements OnInit {
  private readonly hospitalService = inject(HospitalService);
  private readonly portalService = inject(HealthPortalService);
  private readonly jurisdictionService = inject(JurisdictionService);
  private readonly confirm = inject(ConfirmService);
  private readonly toast = inject(ToastService);
  readonly i18n = inject(I18nService);

  readonly icons = { alert: LucideAlertTriangle };

  /** Search, type, district, sort, the Home "needs attention" deep link and
   *  the page live in the URL (shareable, Back-able). */
  readonly list = urlListState(
    { q: '', type: '', district: '', sort: 'name', attention: '' },
    { pageSize: 25, pageSizes: [25, 50, 100] },
  );

  readonly types = TYPES;

  // ── state ─────────────────────────────────────────────────────────────
  loading = signal(true);
  error = signal('');
  hospitals = signal<Hospital[]>([]);
  districts = signal<District[]>([]);
  tier = signal<PortalContext['tier'] | null>(null);

  readonly state = computed<AsyncState>(() =>
    this.loading() ? 'loading' : this.error() ? 'error' : this.filtered().length === 0 ? 'empty' : 'ready'
  );
  readonly view = computed(() => pageSlice(this.filtered(), this.list.page(), this.list.pageSize()));
  readonly typeOptions = computed<FilterChipOption[]>(() => {
    const all = this.hospitals();
    return [
      { value: 'all', label: this.i18n.t('All'), count: all.length },
      ...TYPES.map((t) => ({ value: t, label: this.i18n.t(t), count: all.filter((h) => h.hospitalType === t).length })),
    ];
  });

  // ── edit panel ────────────────────────────────────────────────────────
  editingId = signal<number | null>(null); // null=closed, 0=new, >0=edit
  form: HospitalWriteInput = blankForm();
  specialtiesText = '';
  accreditationText = '';
  saving = signal(false);
  saveError = signal('');

  /** "Needs attention" worklist filter, deep-linked from the Home tab (?attention=…). */
  readonly attentionFilter = computed<'no-beds' | 'no-doctors' | 'stale' | null>(() => {
    const a = this.list.filters().attention;
    return a === 'no-beds' || a === 'no-doctors' || a === 'stale' ? a : null;
  });

  /** Human label for the active attention filter (for the clearable chip). */
  attentionLabel(): string {
    switch (this.attentionFilter()) {
      case 'no-beds':    return this.i18n.t('No bed data recorded');
      case 'no-doctors': return this.i18n.t('No doctors marked present');
      case 'stale':      return this.i18n.t('Not updated in 30 days');
      default:           return '';
    }
  }

  clearAttention(): void {
    this.list.setFilters({ attention: '' });
  }

  /** Mirrors the backend dataQuality predicates (hospital_insights.go §7). */
  private matchesAttention(h: Hospital, attn: 'no-beds' | 'no-doctors' | 'stale'): boolean {
    switch (attn) {
      case 'no-beds':    return !h.bedsTotal;
      case 'no-doctors': return (h.doctorsTotal ?? 0) === 0 || (h.doctorsPresent ?? 0) === 0;
      case 'stale':      return !h.updatedAt || (Date.now() - new Date(h.updatedAt).getTime()) > 30 * 86_400_000;
      default:           return true;
    }
  }

  // ── computed list ─────────────────────────────────────────────────────
  filtered = computed(() => {
    const t = this.tier();
    const attn = this.attentionFilter();
    let list = this.hospitals();
    if (attn) list = list.filter((h) => this.matchesAttention(h, attn));

    if (t !== 'ministry') {
      // For district/hospital tiers the list is already scoped; apply sort only
      return this.sorted(list);
    }

    const { q, type, district } = this.list.filters();
    const d = district ? Number(district) : null;

    const base = list.filter((h) => {
      if (type && h.hospitalType !== type) return false;
      if (d != null && h.districtId !== d) return false;
      if (q && !matchesQuery(q, h.name, h.nameLocal, h.districtName, h.talukName)) return false;
      return true;
    });
    return this.sorted(base);
  });

  private sorted(list: Hospital[]): Hospital[] {
    const key = this.list.filters().sort as SortKey;
    return [...list].sort((a, b) => {
      switch (key) {
        case 'name':     return a.name.localeCompare(b.name);
        case 'district': return (a.districtName || '').localeCompare(b.districtName || '');
        case 'occupancy': return occupancyPct(b) - occupancyPct(a); // highest first
        case 'updated': {
          const ta = a.updatedAt ? new Date(a.updatedAt).getTime() : 0;
          const tb = b.updatedAt ? new Date(b.updatedAt).getTime() : 0;
          return tb - ta; // most recent first
        }
        default: return 0;
      }
    });
  }

  // ── helpers exposed to template ───────────────────────────────────────
  bedOccPct(h: Hospital): number { return occupancyPct(h); }

  /**
   * Doctors marked present today, from the roster counts the list endpoint now
   * computes from the staff JSONB (h.doctorsPresent). Returns -1 when the count
   * is unavailable (e.g. an older backend), so the template can distinguish
   * "not reported" from a genuinely empty roster.
   */
  doctorsPresent(h: Hospital): number { return h.doctorsPresent ?? -1; }

  /** Total doctors on the hospital's staff roster (-1 when unavailable). */
  doctorsTotal(h: Hospital): number { return h.doctorsTotal ?? -1; }

  relTime(iso: string): string { return relativeTime(iso, this.i18n); }

  occVariant(pct: number): BadgeVariants['variant'] {
    return pct >= 90 ? 'critical' : pct >= 70 ? 'pending' : 'resolved';
  }

  // ── lifecycle ─────────────────────────────────────────────────────────
  ngOnInit(): void {
    this.reload();
  }

  reload(): void {
    this.error.set('');
    this.loading.set(true);
    this.portalService.me().subscribe({
      next: (ctx) => {
        this.tier.set(ctx.tier);
        if (ctx.tier === 'ministry') {
          this.loadAll();
          this.jurisdictionService.districts().subscribe({
            next: (d) => this.districts.set(d),
            error: () => {},
          });
        } else {
          this.loadMine();
        }
      },
      error: () => {
        this.error.set(this.i18n.t('Could not determine portal scope.'));
        this.loading.set(false);
      },
    });
  }

  private loadAll(): void {
    this.loading.set(true);
    this.hospitalService.list().subscribe({
      next: (hs) => { this.hospitals.set(hs); this.loading.set(false); },
      error: () => { this.error.set(this.i18n.t('Could not load hospitals.')); this.loading.set(false); },
    });
  }

  private loadMine(): void {
    this.loading.set(true);
    this.hospitalService.myHospitals().subscribe({
      next: (res) => { this.hospitals.set(res.hospitals); this.loading.set(false); },
      error: () => { this.error.set(this.i18n.t('Could not load your hospitals.')); this.loading.set(false); },
    });
  }

  // ── filter actions ────────────────────────────────────────────────────
  clearFilters(): void {
    this.list.clear();
  }

  // ── panel actions ─────────────────────────────────────────────────────
  openCreate(): void {
    this.form = blankForm();
    this.specialtiesText = '';
    this.accreditationText = '';
    this.saveError.set('');
    this.editingId.set(0);
  }

  openEdit(h: Hospital): void {
    this.form = {
      name: h.name, nameLocal: h.nameLocal, hospitalType: h.hospitalType,
      districtId: h.districtId ?? null, talukName: h.talukName, address: h.address,
      phone: h.phone, website: h.website, bedsTotal: h.bedsTotal,
      bedsAvailable: h.bedsAvailable ?? null, is24h: h.is24h, isEmergency: h.isEmergency,
      specialties: [...h.specialties], accreditation: [...h.accreditation],
      latitude: h.latitude ?? null, longitude: h.longitude ?? null,
      isDistrictHead: !!h.isDistrictHead,
    };
    this.specialtiesText = h.specialties.join(', ');
    this.accreditationText = h.accreditation.join(', ');
    this.saveError.set('');
    this.editingId.set(h.id);
  }

  cancel(): void { this.editingId.set(null); }

  save(): void {
    const payload: HospitalWriteInput = {
      ...this.form,
      bedsTotal: Number(this.form.bedsTotal) || 0,
      bedsAvailable: this.form.bedsAvailable == null || (this.form.bedsAvailable as unknown as string) === ''
        ? null : Number(this.form.bedsAvailable),
      latitude: this.form.latitude == null || (this.form.latitude as unknown as string) === ''
        ? null : Number(this.form.latitude),
      longitude: this.form.longitude == null || (this.form.longitude as unknown as string) === ''
        ? null : Number(this.form.longitude),
      districtId: this.form.districtId == null ? null : Number(this.form.districtId),
      specialties: this.splitCsv(this.specialtiesText),
      accreditation: this.splitCsv(this.accreditationText),
    };
    if (!payload.name.trim()) { this.saveError.set(this.i18n.t('Name is required')); return; }
    this.saving.set(true);
    this.saveError.set('');
    const id = this.editingId();
    const isNew = !id || id <= 0;
    const obs = isNew
      ? this.hospitalService.createHospital(payload)
      : this.hospitalService.updateHospitalFull(id, payload);
    obs.subscribe({
      next: () => {
        this.saving.set(false);
        this.editingId.set(null);
        this.toast.success(isNew ? this.i18n.t('Hospital added successfully.') : `"${payload.name}" ${this.i18n.t('updated.')}`);
        this.loadAll();
      },
      error: (e) => { this.saving.set(false); this.saveError.set(e?.error?.error || this.i18n.t('Save failed. Please try again.')); },
    });
  }

  /** Ask for confirmation via ConfirmService (the helm alert-dialog). */
  async remove(h: Hospital): Promise<void> {
    const ok = await this.confirm.ask({
      title: this.i18n.t('Delete hospital'),
      message: `${this.i18n.t('Delete')} "${h.name}"? ${this.i18n.t('This cannot be undone.')}`,
      confirmLabel: this.i18n.t('Delete'),
      destructive: true,
    });
    if (!ok) return;
    this.hospitalService.deleteHospital(h.id).subscribe({
      next: () => { this.toast.success(this.i18n.t('Hospital deleted')); this.loadAll(); },
      error: () => this.toast.error(this.i18n.t('Delete failed. The hospital may have linked records.')),
    });
  }

  private splitCsv(s: string): string[] {
    return s.split(',').map((x) => x.trim()).filter(Boolean);
  }
}
