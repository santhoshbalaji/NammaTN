import { ChangeDetectionStrategy, ChangeDetectorRef, Component, OnInit, computed, inject, signal } from '@angular/core';
import { NgTemplateOutlet } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { OfficialService } from '../../core/official/official.service';
import {
  MineralAssetCreate,
  MineralAssetPoint,
  MineralAssetUpdate,
  PortalAssetsService,
} from '../../core/portal/portal-assets.service';
import { MineralAssetDetail, MineralAssetKind, MineralAssetStatus, MineralType } from '../../core/mineral-assets/mineral-asset.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { InputDirective } from '../../ui/input.directive';
import { EmptyStateComponent } from '../../ui/empty-state.component';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmLabel } from '@spartan-ng/helm/label';
import { AsyncComponent } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { DialogComponent } from '../../ui/dialog.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { NoticeComponent } from '../../ui/notice.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { SelectDirective } from '../../ui/select.directive';
import { ToastService } from '../../ui/toast.service';

const KINDS: MineralAssetKind[] = ['quarry', 'lease', 'dmf_work'];
const MINERALS: MineralType[] = ['river_sand', 'rough_stone', 'gravel', 'limestone', 'granite', 'other'];
const STATUSES: MineralAssetStatus[] = ['active', 'expired', 'suspended'];

/** Shared shape for the add + edit inline forms. Validity dates are held as
 *  'YYYY-MM-DD' (the native date-input value); '' means "not set". */
interface AssetForm {
  name: string;
  nameLocal: string;
  kind: MineralAssetKind;
  mineral: MineralType | '';
  lesseeMasked: string;
  validFrom: string;
  validTo: string;
  latitude: number | null;
  longitude: number | null;
}

const EMPTY_FORM: AssetForm = {
  name: '', nameLocal: '', kind: 'quarry', mineral: '', lesseeMasked: '',
  validFrom: '', validTo: '',
  latitude: null, longitude: null,
};

/** Convert a native date-input value ('YYYY-MM-DD') to the RFC3339 string Go's
 *  time.Time JSON decoder expects, or undefined when empty. */
function toApiDate(d: string): string | undefined {
  const v = d.trim();
  return v ? `${v}T00:00:00Z` : undefined;
}

/**
 * Natural Resources "Mineral assets" registry tab (N2 extension, mirrors the
 * PWD "Water assets" tab exactly) — the curated quarry/lease/DMF-work
 * registry (docs/nrd-hrm-departmental-portals.md §5, §8). TNGIS has no
 * geology/mining layer, so every row here is either the curated DGM District
 * Survey Report starter seed or an official's own entry — there is no sync.
 *
 * Officials can add assets, curate existing rows and transition lifecycle
 * status in dialogs (POST/PUT /portal/mineral-assets — 403 for others).
 */
@Component({
  selector: 'app-department-portal-mineral-assets',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    NgTemplateOutlet, FormsModule, RouterLink, InputDirective, EmptyStateComponent, HlmBadge, HlmButton, HlmLabel, AsyncComponent,
    DataTableComponent, DataTableCellDirective, DialogComponent, FilterChipsComponent, NoticeComponent, DashboardPageComponent,
    PageHeaderComponent, PanelComponent, SelectDirective,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [level]="2" [title]="i18n.t('Mineral assets')"
        [description]="i18n.t('The curated quarry, lease and DMF-work registry — assets with open citizen issues first.')">
        @if (canManage()) {
          <button actions hlmBtn size="sm" type="button" (click)="toggleAdd()">+ {{ i18n.t('Add mineral asset') }}</button>
        }
      </ui-page-header>

      @if (!scoped() && !loading()) {
        <ui-empty-state
          title="Not a Natural Resources assignment"
          message="This registry is for Natural Resources officials. Nothing to show here for your account.">
        </ui-empty-state>
      } @else {
        <ui-panel plain [title]="i18n.t('Registry')" [count]="filtered().length">
          <input actions hlmInput class="ma-search" type="search"
            [attr.placeholder]="i18n.t('Filter by name…')"
            [attr.aria-label]="i18n.t('Filter mineral assets by name')"
            (input)="query.set($any($event.target).value)" />
          <div class="ma-filters">
            <ui-filter-chips [options]="kindOptions()" [value]="kindFilter() || 'all'" controlled
              (picked)="setKindFilter($event === 'all' ? '' : $any($event))" [ariaLabel]="i18n.t('Kind')" />
            <ui-filter-chips [options]="statusOptions()" [value]="statusFilter() || 'all'" controlled
              (picked)="setStatusFilter($event === 'all' ? '' : $any($event))" [ariaLabel]="i18n.t('Status')" />
          </div>
          <ui-async [state]="loading() ? 'loading' : 'ready'" [skeletonRows]="5">
            <ui-data-table [columns]="columns()" [rows]="filtered()" [rowKey]="assetKey" [pageSize]="25" [pageSizes]="[25, 50, 100]"
              [caption]="i18n.t('Registry')" [emptyText]="i18n.t('No mineral assets found.')">
              <ng-template uiCell="name" let-a>
                <a class="ma-link" [routerLink]="['/natural-resources/assets', a.id]">{{ a.name }}</a>
                @if (a.nameLocal) { <span class="ma-local" lang="ta">{{ a.nameLocal }}</span> }
              </ng-template>
              <ng-template uiCell="status" let-a><span hlmBadge [variant]="statusVariant(a.status)">{{ statusLabel(a.status) }}</span></ng-template>
              <ng-template uiCell="openIssues" let-a><span [class.ma-hot]="a.openIssues > 0">{{ a.openIssues }}</span></ng-template>
              <ng-template uiCell="actions" let-a>
                @if (canManage()) {
                  <div class="ma-acts">
                    <button hlmBtn variant="outline" size="xs" type="button" (click)="startEdit(a)">{{ i18n.t('Edit') }}</button>
                    <button hlmBtn variant="outline" size="xs" type="button" (click)="startStatus(a)">{{ i18n.t('Set status') }}</button>
                  </div>
                }
              </ng-template>
            </ui-data-table>
          </ui-async>
        </ui-panel>
      }
    </ui-dashboard-page>

    <!-- Shared asset fields (add + edit). -->
    <ng-template #assetFields let-f let-withCoords="withCoords" let-pfx="pfx">
      <div class="ma-form-grid">
        <div class="ma-field">
          <label hlmLabel [for]="pfx + '-name'">{{ i18n.t('Name') }} <span class="req" aria-hidden="true">*</span></label>
          <input hlmInput uiDialogAutofocus [id]="pfx + '-name'" [name]="pfx + '-name'" type="text" required [(ngModel)]="f.name" />
        </div>
        <div class="ma-field">
          <label hlmLabel [for]="pfx + '-ta'">{{ i18n.t('Tamil name') }}</label>
          <input hlmInput [id]="pfx + '-ta'" [name]="pfx + '-ta'" type="text" lang="ta" [(ngModel)]="f.nameLocal" />
        </div>
        <div class="ma-field">
          <label hlmLabel [for]="pfx + '-kind'">{{ i18n.t('Kind') }}</label>
          <select hlmSelect [id]="pfx + '-kind'" [name]="pfx + '-kind'" [(ngModel)]="f.kind">
            @for (k of kinds; track k) { <option [value]="k">{{ kindLabel(k) }}</option> }
          </select>
        </div>
        <div class="ma-field">
          <label hlmLabel [for]="pfx + '-min'">{{ i18n.t('Mineral') }}</label>
          <select hlmSelect [id]="pfx + '-min'" [name]="pfx + '-min'" [(ngModel)]="f.mineral">
            <option value="">—</option>
            @for (m of minerals; track m) { <option [value]="m">{{ mineralLabel(m) }}</option> }
          </select>
        </div>
        <div class="ma-field">
          <label hlmLabel [for]="pfx + '-lessee'">{{ i18n.t('Lessee (masked)') }}</label>
          <input hlmInput [id]="pfx + '-lessee'" [name]="pfx + '-lessee'" type="text" [attr.placeholder]="'M/s ***'" [(ngModel)]="f.lesseeMasked" />
        </div>
        <div class="ma-field">
          <label hlmLabel [for]="pfx + '-from'">{{ i18n.t('Valid from') }}</label>
          <input hlmInput [id]="pfx + '-from'" [name]="pfx + '-from'" type="date" [(ngModel)]="f.validFrom" />
        </div>
        <div class="ma-field">
          <label hlmLabel [for]="pfx + '-to'">{{ i18n.t('Valid until') }}</label>
          <input hlmInput [id]="pfx + '-to'" [name]="pfx + '-to'" type="date" [(ngModel)]="f.validTo" />
        </div>
        @if (withCoords) {
          <div class="ma-field">
            <label hlmLabel [for]="pfx + '-lat'">{{ i18n.t('Latitude') }} <span class="req" aria-hidden="true">*</span></label>
            <input hlmInput [id]="pfx + '-lat'" [name]="pfx + '-lat'" type="number" step="any" [(ngModel)]="f.latitude" />
          </div>
          <div class="ma-field">
            <label hlmLabel [for]="pfx + '-lng'">{{ i18n.t('Longitude') }} <span class="req" aria-hidden="true">*</span></label>
            <input hlmInput [id]="pfx + '-lng'" [name]="pfx + '-lng'" type="number" step="any" [(ngModel)]="f.longitude" />
          </div>
        }
      </div>
      @if (withCoords) { <p class="ma-hint">{{ i18n.t('Within Tamil Nadu: latitude 8.0–13.6, longitude 76.2–80.4') }}</p> }
      <p class="ma-hint">{{ i18n.t('Do not enter lessee names or revenue figures — mask identity (e.g. "M/s ***").') }}</p>
    </ng-template>

    <ui-dialog [open]="addOpen()" (openChange)="$event ? null : addOpen.set(false)" size="lg" [title]="i18n.t('Add mineral asset')" [closeLabel]="i18n.t('Close')">
      <form id="ma-add-form" class="ma-form" (submit)="$event.preventDefault(); submitAdd()">
        <ng-container *ngTemplateOutlet="assetFields; context: { $implicit: addForm, withCoords: true, pfx: 'ma-add' }" />
        @if (addError()) { <ui-notice tone="critical" live>{{ addError() }}</ui-notice> }
      </form>
      <div uiDialogFooter>
        <button hlmBtn variant="outline" type="button" (click)="addOpen.set(false)">{{ i18n.t('Cancel') }}</button>
        <button hlmBtn type="submit" form="ma-add-form" [disabled]="addSaving()">{{ addSaving() ? i18n.t('Saving…') : i18n.t('Save') }}</button>
      </div>
    </ui-dialog>

    <ui-dialog [open]="editId() !== null" (openChange)="$event ? null : editId.set(null)" size="lg" [title]="i18n.t('Edit mineral asset')" [closeLabel]="i18n.t('Close')">
      @if (editLoading()) {
        <p class="ma-muted">{{ i18n.t('Loading…') }}</p>
      } @else {
        <form id="ma-edit-form" class="ma-form" (submit)="$event.preventDefault(); submitEdit()">
          <ng-container *ngTemplateOutlet="assetFields; context: { $implicit: editForm, withCoords: false, pfx: 'ma-edit' }" />
          @if (editError()) { <ui-notice tone="critical" live>{{ editError() }}</ui-notice> }
        </form>
      }
      <div uiDialogFooter>
        <button hlmBtn variant="outline" type="button" (click)="editId.set(null)">{{ i18n.t('Cancel') }}</button>
        <button hlmBtn type="submit" form="ma-edit-form" [disabled]="editSaving() || editLoading()">{{ editSaving() ? i18n.t('Saving…') : i18n.t('Save') }}</button>
      </div>
    </ui-dialog>

    <!-- Status transition. The reason is logged to the asset's public status
         history — the enforcement trace (G6). -->
    <ui-dialog [open]="statusId() !== null" (openChange)="$event ? null : statusId.set(null)" size="sm" [title]="i18n.t('Set status')"
      [description]="statusName()" [closeLabel]="i18n.t('Close')">
      <form id="ma-status-form" class="ma-form" (submit)="$event.preventDefault(); submitStatus()">
        <div class="ma-field">
          <label hlmLabel for="ma-st-val">{{ i18n.t('Status') }}</label>
          <select hlmSelect uiDialogAutofocus id="ma-st-val" name="st" [(ngModel)]="statusValue">
            @for (st of statuses; track st) { <option [value]="st">{{ statusLabel(st) }}</option> }
          </select>
        </div>
        <div class="ma-field">
          <label hlmLabel for="ma-st-reason">{{ i18n.t('Reason (shown publicly, logged)') }}</label>
          <input hlmInput id="ma-st-reason" name="reason" type="text" [attr.placeholder]="i18n.t('e.g. lease expired, suspended pending inspection')" [(ngModel)]="statusReason" />
        </div>
        @if (statusError()) { <ui-notice tone="critical" live>{{ statusError() }}</ui-notice> }
      </form>
      <div uiDialogFooter>
        <button hlmBtn variant="outline" type="button" (click)="statusId.set(null)">{{ i18n.t('Cancel') }}</button>
        <button hlmBtn type="submit" form="ma-status-form" [disabled]="statusSaving()">{{ statusSaving() ? i18n.t('Saving…') : i18n.t('Save') }}</button>
      </div>
    </ui-dialog>
  `,
  styles: [
    `
      .page-head { padding: 0 0 var(--ds-space-md); }
      .ma-search { width: min(14rem, 100%); }
      .ma-filters { display: flex; flex-direction: column; gap: var(--ds-space-xs); min-width: 0; }
      .ma-muted { color: var(--text-secondary); font-size: var(--ds-text-body); margin: 0; }
      .ma-link { color: var(--text-primary); font-weight: 600; text-decoration: none; }
      .ma-link:hover { color: var(--text-brand); text-decoration: underline; }
      .ma-local { margin-left: var(--ds-space-2xs); color: var(--text-muted); font-family: var(--font-tamil); }
      .ma-hot { color: var(--status-critical-fg); font-weight: 700; }
      .ma-acts { display: flex; gap: var(--ds-space-2xs); justify-content: flex-end; }
      .ma-form { display: flex; flex-direction: column; gap: var(--ds-space-sm); }
      .ma-form-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(13rem, 100%), 1fr)); gap: var(--ds-space-sm); }
      .ma-field { display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: 0; }
      .ma-hint { margin: 0; color: var(--text-muted); font-size: var(--ds-text-meta); }
      .req { color: var(--status-critical-fg); }
    `
  ]
})
export class DepartmentPortalMineralAssetsComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly official = inject(OfficialService);
  private readonly assetsApi = inject(PortalAssetsService);
  private readonly cdr = inject(ChangeDetectorRef);
  private readonly toast = inject(ToastService);

  readonly assetKey = (a: MineralAssetPoint) => a.id;
  readonly columns = computed<DataTableColumn<MineralAssetPoint>[]>(() => [
    { key: 'name', header: this.i18n.t('Name'), sortable: true },
    { key: 'kind', header: this.i18n.t('Kind'), sortable: true, value: (a) => this.kindLabel(a.kind) },
    { key: 'mineral', header: this.i18n.t('Mineral'), sortable: true, value: (a) => (a.mineral ? this.mineralLabel(a.mineral) : '—') },
    { key: 'status', header: this.i18n.t('Status'), sortable: true, value: (a) => this.statusLabel(a.status) },
    { key: 'openIssues', header: this.i18n.t('Open issues'), sortable: true, align: 'end' },
    { key: 'actions', header: '', align: 'end' },
  ]);
  readonly kindOptions = computed<FilterChipOption[]>(() => [
    { value: 'all', label: this.i18n.t('All kinds') },
    ...KINDS.map((k) => ({ value: k, label: this.kindLabel(k), count: this.assets().filter((a) => a.kind === k).length })),
  ]);
  readonly statusOptions = computed<FilterChipOption[]>(() => [
    { value: 'all', label: this.i18n.t('All statuses') },
    ...STATUSES.map((st) => ({ value: st, label: this.statusLabel(st), count: this.assets().filter((a) => a.status === st).length })),
  ]);
  /** The asset whose status is being set (dialog description). */
  readonly statusName = computed(() => this.assets().find((a) => a.id === this.statusId())?.name ?? '');

  readonly kinds = KINDS;
  readonly minerals = MINERALS;
  readonly statuses = STATUSES;

  readonly assets = signal<MineralAssetPoint[]>([]);
  readonly loading = signal(true);
  /** Whether the signed-in official holds a natural-resources assignment
   *  (or admin) — the nav already hides this tab otherwise, but a direct
   *  link degrades to an explanatory empty state rather than a blank page. */
  readonly scoped = signal(false);
  readonly canManage = signal(false);

  readonly query = signal('');
  readonly kindFilter = signal<MineralAssetKind | ''>('');
  readonly statusFilter = signal<MineralAssetStatus | ''>('');

  readonly filtered = computed(() => {
    const needle = this.query().trim().toLowerCase();
    const kind = this.kindFilter();
    const status = this.statusFilter();
    return this.assets()
      .filter((a) => !kind || a.kind === kind)
      .filter((a) => !status || a.status === status)
      .filter((a) => !needle || a.name.toLowerCase().includes(needle) || (a.nameLocal ?? '').includes(needle))
      .sort((a, b) => b.openIssues - a.openIssues || a.name.localeCompare(b.name));
  });

  // ── Add form ──
  readonly addOpen = signal(false);
  readonly addSaving = signal(false);
  readonly addError = signal('');
  addForm: AssetForm = { ...EMPTY_FORM };

  // ── Edit form (one row at a time) ──
  readonly editId = signal<number | null>(null);
  readonly editLoading = signal(false);
  readonly editSaving = signal(false);
  readonly editError = signal('');
  editForm: AssetForm = { ...EMPTY_FORM };

  // ── Status form (one row at a time) ──
  readonly statusId = signal<number | null>(null);
  readonly statusSaving = signal(false);
  readonly statusError = signal('');
  statusValue: MineralAssetStatus = 'active';
  statusReason = '';

  ngOnInit(): void {
    this.assetsApi.mineralAssetPoints().subscribe({
      next: (pts) => { this.assets.set(pts); this.loading.set(false); },
      error: () => this.loading.set(false)
    });
    this.official.myAssignments().subscribe({
      next: (r) => {
        const assignments = r.assignments ?? [];
        this.scoped.set(assignments.some((a) => a.departmentSlug === 'natural-resources'));
        this.canManage.set(this.scoped());
        this.cdr.markForCheck();
      },
      error: () => {}
    });
  }

  kindLabel(k: MineralAssetKind): string {
    return this.i18n.t(k === 'quarry' ? 'Quarry' : k === 'lease' ? 'Lease' : 'DMF work');
  }

  mineralLabel(m: MineralType): string {
    const labels: Record<MineralType, string> = {
      river_sand: 'River sand', rough_stone: 'Rough stone', gravel: 'Gravel',
      limestone: 'Limestone', granite: 'Granite', other: 'Other',
    };
    return this.i18n.t(labels[m]);
  }

  statusLabel(s: MineralAssetStatus): string {
    return this.i18n.t(s === 'active' ? 'Active' : s === 'expired' ? 'Expired' : 'Suspended');
  }

  statusVariant(s: MineralAssetStatus): BadgeVariants['variant'] {
    return s === 'active' ? 'resolved' : s === 'suspended' ? 'critical' : 'pending';
  }


  setKindFilter(k: MineralAssetKind | ''): void { this.kindFilter.set(k); }
  setStatusFilter(s: MineralAssetStatus | ''): void { this.statusFilter.set(s); }

  // ── Add ──

  toggleAdd(): void {
    this.addError.set('');
    if (!this.addOpen()) this.addForm = { ...EMPTY_FORM };
    this.addOpen.update((v) => !v);
  }

  submitAdd(): void {
    const f = this.addForm;
    if (!f.name.trim()) { this.addError.set(this.i18n.t('Name is required.')); return; }
    if (f.latitude == null || f.longitude == null || !isFinite(f.latitude) || !isFinite(f.longitude)) {
      this.addError.set(this.i18n.t('Valid latitude and longitude are required.'));
      return;
    }
    const body: MineralAssetCreate = {
      name: f.name.trim(),
      nameLocal: f.nameLocal.trim() || undefined,
      kind: f.kind,
      mineral: f.mineral || undefined,
      lesseeMasked: f.lesseeMasked.trim() || undefined,
      validFrom: toApiDate(f.validFrom),
      validTo: toApiDate(f.validTo),
      latitude: f.latitude,
      longitude: f.longitude,
    };
    this.addSaving.set(true);
    this.addError.set('');
    this.assetsApi.createMineralAsset(body).subscribe({
      next: (d) => {
        this.assets.update((rows) => [this.toPoint(d), ...rows.filter((r) => r.id !== d.id)]);
        this.addSaving.set(false);
        this.addOpen.set(false);
        this.addForm = { ...EMPTY_FORM };
        this.toast.success(this.i18n.t('Mineral asset added'));
        this.cdr.markForCheck();
      },
      error: () => {
        this.addSaving.set(false);
        this.addError.set(this.i18n.t('Could not save. Check your access and try again.'));
        this.cdr.markForCheck();
      },
    });
  }

  // ── Edit ──

  startEdit(a: MineralAssetPoint): void {
    this.statusId.set(null);
    this.editError.set('');
    this.editId.set(a.id);
    this.editLoading.set(true);
    this.assetsApi.mineralAssetDetail(a.id).subscribe({
      next: (d) => {
        if (this.editId() !== a.id) return;
        this.editForm = {
          name: d.name,
          nameLocal: d.nameLocal ?? '',
          kind: d.kind,
          mineral: d.mineral ?? '',
          lesseeMasked: d.lesseeMasked ?? '',
          validFrom: (d.validFrom ?? '').slice(0, 10),
          validTo: (d.validTo ?? '').slice(0, 10),
          latitude: d.latitude ?? null,
          longitude: d.longitude ?? null,
        };
        this.editLoading.set(false);
        this.cdr.markForCheck();
      },
      error: () => {
        if (this.editId() !== a.id) return;
        this.editForm = { ...EMPTY_FORM, name: a.name, nameLocal: a.nameLocal ?? '', kind: a.kind };
        this.editLoading.set(false);
        this.editError.set(this.i18n.t('Could not load asset details.'));
        this.cdr.markForCheck();
      },
    });
  }

  submitEdit(): void {
    const id = this.editId();
    if (id == null) return;
    const f = this.editForm;
    if (!f.name.trim()) { this.editError.set(this.i18n.t('Name is required.')); return; }
    this.editSaving.set(true);
    this.editError.set('');
    const body: MineralAssetUpdate = {
      name: f.name.trim(),
      nameLocal: f.nameLocal.trim() || undefined,
      kind: f.kind,
      mineral: f.mineral || undefined,
      lesseeMasked: f.lesseeMasked.trim() || undefined,
      // Send the key explicitly (null when emptied) so a cleared date is applied,
      // not silently dropped as "no change".
      validFrom: toApiDate(f.validFrom) ?? null,
      validTo: toApiDate(f.validTo) ?? null,
    };
    this.assetsApi.updateMineralAsset(id, body).subscribe({
      next: (d) => {
        this.patchRow(d);
        this.editSaving.set(false);
        this.editId.set(null);
        this.toast.success(this.i18n.t('Saved'));
        this.cdr.markForCheck();
      },
      error: () => {
        this.editSaving.set(false);
        this.editError.set(this.i18n.t('Could not save. Check your access and try again.'));
        this.cdr.markForCheck();
      },
    });
  }

  // ── Status ──

  startStatus(a: MineralAssetPoint): void {
    this.editId.set(null);
    this.statusError.set('');
    this.statusValue = a.status;
    this.statusReason = '';
    this.statusId.set(a.id);
  }

  submitStatus(): void {
    const id = this.statusId();
    if (id == null) return;
    this.statusSaving.set(true);
    this.statusError.set('');
    this.assetsApi.setMineralAssetStatus(id, this.statusValue, this.statusReason.trim() || undefined).subscribe({
      next: (d) => {
        this.patchRow(d);
        this.statusSaving.set(false);
        this.statusId.set(null);
        this.toast.success(this.i18n.t('Status updated'));
        this.cdr.markForCheck();
      },
      error: () => {
        this.statusSaving.set(false);
        this.statusError.set(this.i18n.t('Could not save. Check your access and try again.'));
        this.cdr.markForCheck();
      },
    });
  }

  // ── Helpers ──

  private toPoint(d: MineralAssetDetail): MineralAssetPoint {
    return {
      id: d.id,
      name: d.name,
      nameLocal: d.nameLocal,
      kind: d.kind,
      mineral: d.mineral,
      status: d.status,
      latitude: d.latitude ?? 0,
      longitude: d.longitude ?? 0,
      openIssues: d.openIssues,
      leaseExpired: d.leaseExpired,
    };
  }

  /** Update the matching row from a detail response. */
  private patchRow(d: MineralAssetDetail): void {
    this.assets.update((rows) => rows.map((r) => (r.id === d.id ? this.toPoint(d) : r)));
  }
}
