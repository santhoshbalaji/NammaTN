import { ChangeDetectionStrategy, ChangeDetectorRef, Component, OnInit, computed, inject, signal } from '@angular/core';
import { NgTemplateOutlet } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { OfficialService } from '../../core/official/official.service';
import { PortalAssetsService, WaterAssetCreate, WaterAssetPoint } from '../../core/portal/portal-assets.service';
import { WaterAssetDetail } from '../../core/water-assets/water-asset.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { InputDirective } from '../../ui/input.directive';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmLabel } from '@spartan-ng/helm/label';
import { AsyncComponent } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { DialogComponent } from '../../ui/dialog.component';
import { NoticeComponent } from '../../ui/notice.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { SelectDirective } from '../../ui/select.directive';
import { ToastService } from '../../ui/toast.service';

/** Table row: the lean point plus storage figures learned from detail responses. */
type AssetRow = WaterAssetPoint & { capacityMcft?: number; currentStorageMcft?: number };

/** Shared shape for the add + edit inline forms. */
interface AssetForm {
  name: string;
  nameLocal: string;
  assetType: 'reservoir' | 'tank';
  basinName: string;
  custodian: string;
  capacityMcft: number | null;
  latitude: number | null;
  longitude: number | null;
}

const EMPTY_FORM: AssetForm = {
  name: '', nameLocal: '', assetType: 'reservoir', basinName: '', custodian: '',
  capacityMcft: null, latitude: null, longitude: null,
};

/**
 * PWD "Water assets" registry tab (Phase 3 extension) — the reservoirs
 * statewide plus, for district-scoped officials, the tanks in their district.
 * Assets with open citizen issues float to the top; an asset's name links to
 * the public issue board filtered to that asset.
 *
 * Officials can also register new assets, curate existing rows and log
 * storage levels in dialogs (POST/PUT /portal/water-assets — 403 for others).
 *
 * Each fetch degrades independently to its own empty state.
 */
@Component({
  selector: 'app-department-portal-water-assets',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    NgTemplateOutlet, FormsModule, RouterLink, InputDirective, HlmBadge, HlmButton, HlmLabel, AsyncComponent,
    DataTableComponent, DataTableCellDirective, DialogComponent, NoticeComponent, DashboardPageComponent, PageHeaderComponent, PanelComponent,
    SelectDirective,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [level]="2" [title]="i18n.t('Water assets')"
        [description]="i18n.t('Reservoirs statewide and, for district officials, the tanks in your district — assets with open citizen issues first.')">
        <button actions hlmBtn size="sm" type="button" (click)="toggleAdd()">+ {{ i18n.t('Add water asset') }}</button>
      </ui-page-header>

      <ui-panel plain [title]="i18n.t('Reservoirs')" [count]="filteredReservoirs().length">
        <input actions hlmInput class="wa-search" type="search"
          [attr.placeholder]="i18n.t('Filter by name…')"
          [attr.aria-label]="i18n.t('Filter reservoirs by name')"
          (input)="reservoirQuery.set($any($event.target).value)" />
        <ui-async [state]="loadingReservoirs() ? 'loading' : 'ready'" [skeletonRows]="5">
          <ui-data-table [columns]="reservoirColumns()" [rows]="filteredReservoirs()" [rowKey]="assetKey" [pageSize]="10" [pageSizes]="[10, 25, 50]"
            [caption]="i18n.t('Reservoirs')" [emptyText]="i18n.t('No reservoirs found.')">
            <ng-template uiCell="name" let-a><ng-container *ngTemplateOutlet="nameCell; context: { $implicit: a }" /></ng-template>
            <ng-template uiCell="capacity" let-a>{{ a.capacityMcft != null ? fmt(a.capacityMcft) : '—' }}</ng-template>
            <ng-template uiCell="current" let-a>{{ a.currentStorageMcft != null ? fmt(a.currentStorageMcft) : '—' }}</ng-template>
            <ng-template uiCell="pct" let-a>
              @if (a.storagePercent != null) {
                <span hlmBadge [variant]="pctVariant(a.storagePercent)">{{ round(a.storagePercent) }}%</span>
              } @else { — }
            </ng-template>
            <ng-template uiCell="openIssues" let-a><span [class.wa-hot]="a.openIssues > 0">{{ a.openIssues }}</span></ng-template>
            <ng-template uiCell="actions" let-a><ng-container *ngTemplateOutlet="actionsCell; context: { $implicit: a }" /></ng-template>
          </ui-data-table>
        </ui-async>
      </ui-panel>

      <ui-panel plain [title]="i18n.t('Tanks')" [count]="districtScoped() ? filteredTanks().length : null">
        @if (districtScoped()) {
          <input actions hlmInput class="wa-search" type="search"
            [attr.placeholder]="i18n.t('Filter by name…')"
            [attr.aria-label]="i18n.t('Filter tanks by name')"
            (input)="tankQuery.set($any($event.target).value)" />
        }
        @if (!districtScoped() && !loadingTanks()) {
          <ui-notice tone="muted">{{ i18n.t('Tanks are listed per district — visible for district-scoped officials.') }}</ui-notice>
        } @else {
          <ui-async [state]="loadingTanks() ? 'loading' : 'ready'" [skeletonRows]="5">
            <ui-data-table [columns]="tankColumns()" [rows]="filteredTanks()" [rowKey]="assetKey" [pageSize]="25" [pageSizes]="[25, 50, 100]"
              [caption]="i18n.t('Tanks')" [emptyText]="i18n.t('No tanks found for your district.')">
              <ng-template uiCell="name" let-a><ng-container *ngTemplateOutlet="nameCell; context: { $implicit: a }" /></ng-template>
              <ng-template uiCell="openIssues" let-a><span [class.wa-hot]="a.openIssues > 0">{{ a.openIssues }}</span></ng-template>
              <ng-template uiCell="actions" let-a><ng-container *ngTemplateOutlet="actionsCell; context: { $implicit: a }" /></ng-template>
            </ui-data-table>
          </ui-async>
        }
      </ui-panel>
    </ui-dashboard-page>

    <ng-template #nameCell let-a>
      <a class="wa-link" routerLink="/issues" [queryParams]="{ waterAssetId: a.id, context: a.name }">{{ a.name }}</a>
      @if (a.nameLocal) { <span class="wa-local" lang="ta">{{ a.nameLocal }}</span> }
    </ng-template>
    <ng-template #actionsCell let-a>
      <div class="wa-acts">
        <button hlmBtn variant="outline" size="xs" type="button" (click)="startEdit(a)">{{ i18n.t('Edit') }}</button>
        <button hlmBtn variant="outline" size="xs" type="button" (click)="startStorage(a)">{{ i18n.t('Update storage') }}</button>
      </div>
    </ng-template>

    <!-- Shared asset fields (add + edit). -->
    <ng-template #assetFields let-f let-withCoords="withCoords" let-pfx="pfx">
      <div class="wa-form-grid">
        <div class="wa-field">
          <label hlmLabel [for]="pfx + '-name'">{{ i18n.t('Name') }} <span class="req" aria-hidden="true">*</span></label>
          <input hlmInput uiDialogAutofocus [id]="pfx + '-name'" [name]="pfx + '-name'" type="text" required [(ngModel)]="f.name" />
        </div>
        <div class="wa-field">
          <label hlmLabel [for]="pfx + '-ta'">{{ i18n.t('Tamil name') }}</label>
          <input hlmInput [id]="pfx + '-ta'" [name]="pfx + '-ta'" type="text" lang="ta" [(ngModel)]="f.nameLocal" />
        </div>
        <div class="wa-field">
          <label hlmLabel [for]="pfx + '-type'">{{ i18n.t('Type') }}</label>
          <select hlmSelect [id]="pfx + '-type'" [name]="pfx + '-type'" [(ngModel)]="f.assetType">
            <option value="reservoir">{{ i18n.t('Reservoir') }}</option>
            <option value="tank">{{ i18n.t('Tank') }}</option>
          </select>
        </div>
        <div class="wa-field">
          <label hlmLabel [for]="pfx + '-basin'">{{ i18n.t('Basin') }}</label>
          <input hlmInput [id]="pfx + '-basin'" [name]="pfx + '-basin'" type="text" [(ngModel)]="f.basinName" />
        </div>
        <div class="wa-field">
          <label hlmLabel [for]="pfx + '-cust'">{{ i18n.t('Custodian') }}</label>
          <input hlmInput [id]="pfx + '-cust'" [name]="pfx + '-cust'" type="text" [(ngModel)]="f.custodian" />
        </div>
        <div class="wa-field">
          <label hlmLabel [for]="pfx + '-cap'">{{ i18n.t('Capacity (mcft)') }}</label>
          <input hlmInput [id]="pfx + '-cap'" [name]="pfx + '-cap'" type="number" min="0" step="any" [(ngModel)]="f.capacityMcft" />
        </div>
        @if (withCoords) {
          <div class="wa-field">
            <label hlmLabel [for]="pfx + '-lat'">{{ i18n.t('Latitude') }} <span class="req" aria-hidden="true">*</span></label>
            <input hlmInput [id]="pfx + '-lat'" [name]="pfx + '-lat'" type="number" step="any" [(ngModel)]="f.latitude" />
          </div>
          <div class="wa-field">
            <label hlmLabel [for]="pfx + '-lng'">{{ i18n.t('Longitude') }} <span class="req" aria-hidden="true">*</span></label>
            <input hlmInput [id]="pfx + '-lng'" [name]="pfx + '-lng'" type="number" step="any" [(ngModel)]="f.longitude" />
          </div>
        }
      </div>
      @if (withCoords) { <p class="wa-hint">{{ i18n.t('Within Tamil Nadu: latitude 8.0–13.6, longitude 76.2–80.4') }}</p> }
    </ng-template>

    <ui-dialog [open]="addOpen()" (openChange)="$event ? null : addOpen.set(false)" size="lg" [title]="i18n.t('Add water asset')" [closeLabel]="i18n.t('Close')">
      <form id="wa-add-form" class="wa-form" (submit)="$event.preventDefault(); submitAdd()">
        <ng-container *ngTemplateOutlet="assetFields; context: { $implicit: addForm, withCoords: true, pfx: 'wa-add' }" />
        @if (addError()) { <ui-notice tone="critical" live>{{ addError() }}</ui-notice> }
      </form>
      <div uiDialogFooter>
        <button hlmBtn variant="outline" type="button" (click)="addOpen.set(false)">{{ i18n.t('Cancel') }}</button>
        <button hlmBtn type="submit" form="wa-add-form" [disabled]="addSaving()">{{ addSaving() ? i18n.t('Saving…') : i18n.t('Save') }}</button>
      </div>
    </ui-dialog>

    <ui-dialog [open]="editId() !== null" (openChange)="$event ? null : editId.set(null)" size="lg" [title]="i18n.t('Edit water asset')" [closeLabel]="i18n.t('Close')">
      @if (editLoading()) {
        <p class="wa-muted">{{ i18n.t('Loading…') }}</p>
      } @else {
        <form id="wa-edit-form" class="wa-form" (submit)="$event.preventDefault(); submitEdit()">
          <ng-container *ngTemplateOutlet="assetFields; context: { $implicit: editForm, withCoords: false, pfx: 'wa-edit' }" />
          @if (editError()) { <ui-notice tone="critical" live>{{ editError() }}</ui-notice> }
        </form>
      }
      <div uiDialogFooter>
        <button hlmBtn variant="outline" type="button" (click)="editId.set(null)">{{ i18n.t('Cancel') }}</button>
        <button hlmBtn type="submit" form="wa-edit-form" [disabled]="editSaving() || editLoading()">{{ editSaving() ? i18n.t('Saving…') : i18n.t('Save') }}</button>
      </div>
    </ui-dialog>

    <ui-dialog [open]="storageId() !== null" (openChange)="$event ? null : storageId.set(null)" size="sm" [title]="i18n.t('Update storage')"
      [description]="storageName()" [closeLabel]="i18n.t('Close')">
      <form id="wa-storage-form" class="wa-form" (submit)="$event.preventDefault(); submitStorage()">
        <div class="wa-field">
          <label hlmLabel for="wa-st-cur">{{ i18n.t('Current level (mcft)') }} <span class="req" aria-hidden="true">*</span></label>
          <input hlmInput uiDialogAutofocus id="wa-st-cur" name="cur" type="number" min="0" step="any" [(ngModel)]="storageCurrent" />
        </div>
        <div class="wa-field">
          <label hlmLabel for="wa-st-tot">{{ i18n.t('Total capacity (mcft)') }}</label>
          <input hlmInput id="wa-st-tot" name="tot" type="number" min="0" step="any" [(ngModel)]="storageTotal" />
        </div>
        @if (storageError()) { <ui-notice tone="critical" live>{{ storageError() }}</ui-notice> }
      </form>
      <div uiDialogFooter>
        <button hlmBtn variant="outline" type="button" (click)="storageId.set(null)">{{ i18n.t('Cancel') }}</button>
        <button hlmBtn type="submit" form="wa-storage-form" [disabled]="storageSaving()">{{ storageSaving() ? i18n.t('Saving…') : i18n.t('Save') }}</button>
      </div>
    </ui-dialog>
  `,
  styles: [
    `
      .page-head { padding: 0 0 var(--ds-space-md); }
      .wa-search { width: min(14rem, 100%); }
      .wa-muted { color: var(--text-secondary); font-size: var(--ds-text-body); margin: 0; }
      .wa-link { color: var(--text-primary); font-weight: 600; text-decoration: none; }
      .wa-link:hover { color: var(--text-brand); text-decoration: underline; }
      .wa-local { margin-left: var(--ds-space-2xs); color: var(--text-muted); font-family: var(--font-tamil); }
      .wa-hot { color: var(--status-critical-fg); font-weight: 700; }
      .wa-acts { display: flex; gap: var(--ds-space-2xs); justify-content: flex-end; }
      .wa-form { display: flex; flex-direction: column; gap: var(--ds-space-sm); }
      .wa-form-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(13rem, 100%), 1fr)); gap: var(--ds-space-sm); }
      .wa-field { display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: 0; }
      .wa-hint { margin: 0; color: var(--text-muted); font-size: var(--ds-text-meta); }
      .req { color: var(--status-critical-fg); }
    `
  ]
})
export class DepartmentPortalWaterAssetsComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly official = inject(OfficialService);
  private readonly assetsApi = inject(PortalAssetsService);
  private readonly cdr = inject(ChangeDetectorRef);
  private readonly toast = inject(ToastService);

  readonly assetKey = (a: AssetRow) => a.id;
  readonly reservoirColumns = computed<DataTableColumn<AssetRow>[]>(() => [
    { key: 'name', header: this.i18n.t('Name'), sortable: true },
    { key: 'capacity', header: this.i18n.t('Capacity (mcft)'), sortable: true, align: 'end', value: (a) => a.capacityMcft ?? -1 },
    { key: 'current', header: this.i18n.t('Current'), sortable: true, align: 'end', value: (a) => a.currentStorageMcft ?? -1 },
    { key: 'pct', header: this.i18n.t('% full'), sortable: true, align: 'end', value: (a) => a.storagePercent ?? -1 },
    { key: 'openIssues', header: this.i18n.t('Open issues'), sortable: true, align: 'end' },
    { key: 'actions', header: '', align: 'end' },
  ]);
  readonly tankColumns = computed<DataTableColumn<AssetRow>[]>(() => [
    { key: 'name', header: this.i18n.t('Name'), sortable: true },
    { key: 'openIssues', header: this.i18n.t('Open issues'), sortable: true, align: 'end' },
    { key: 'actions', header: '', align: 'end' },
  ]);
  /** The asset whose storage is being logged (dialog description). */
  readonly storageName = computed(() => {
    const id = this.storageId();
    return [...this.reservoirs(), ...this.tanks()].find((r) => r.id === id)?.name ?? '';
  });

  readonly reservoirs = signal<AssetRow[]>([]);
  readonly tanks = signal<AssetRow[]>([]);
  readonly loadingReservoirs = signal(true);
  readonly loadingTanks = signal(true);
  readonly districtScoped = signal(false);

  readonly reservoirQuery = signal('');
  readonly tankQuery = signal('');

  readonly filteredReservoirs = computed(() => this.filter(this.reservoirs(), this.reservoirQuery()));
  readonly filteredTanks = computed(() => this.filter(this.tanks(), this.tankQuery()));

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

  // ── Storage form (one row at a time) ──
  readonly storageId = signal<number | null>(null);
  readonly storageSaving = signal(false);
  readonly storageError = signal('');
  storageCurrent: number | null = null;
  storageTotal: number | null = null;

  ngOnInit(): void {
    this.assetsApi.waterAssetPoints({ type: 'reservoir' }).subscribe({
      next: (pts) => { this.reservoirs.set(this.sorted(pts)); this.loadingReservoirs.set(false); },
      error: () => this.loadingReservoirs.set(false)
    });
    this.official.myAssignments().subscribe({
      next: (r) => {
        const districtId = (r.assignments ?? []).find((a) => a.districtId)?.districtId;
        if (!districtId) { this.loadingTanks.set(false); return; }
        this.districtScoped.set(true);
        this.assetsApi.waterAssetPoints({ type: 'tank', districtId }).subscribe({
          next: (pts) => { this.tanks.set(this.sorted(pts)); this.loadingTanks.set(false); },
          error: () => this.loadingTanks.set(false)
        });
      },
      error: () => this.loadingTanks.set(false)
    });
  }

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
    const body: WaterAssetCreate = {
      name: f.name.trim(),
      nameLocal: f.nameLocal.trim() || undefined,
      assetType: f.assetType,
      basinName: f.basinName.trim() || undefined,
      custodian: f.custodian.trim() || undefined,
      capacityMcft: f.capacityMcft ?? undefined,
      latitude: f.latitude,
      longitude: f.longitude,
    };
    this.addSaving.set(true);
    this.addError.set('');
    this.assetsApi.createWaterAsset(body).subscribe({
      next: (d) => {
        const row = this.toRow(d);
        const list = d.type === 'tank' ? this.tanks : this.reservoirs;
        list.update((rows) => [row, ...rows.filter((r) => r.id !== row.id)]);
        this.addSaving.set(false);
        this.addOpen.set(false);
        this.addForm = { ...EMPTY_FORM };
        this.toast.success(this.i18n.t('Water asset added'));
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

  startEdit(a: AssetRow): void {
    this.storageId.set(null);
    this.editError.set('');
    this.editId.set(a.id);
    this.editLoading.set(true);
    // Points carry no basin/custodian/capacity — prefill from the public detail.
    this.assetsApi.waterAssetDetail(a.id).subscribe({
      next: (d) => {
        if (this.editId() !== a.id) return;
        this.editForm = {
          name: d.name,
          nameLocal: d.nameLocal ?? '',
          assetType: d.type,
          basinName: d.basinName ?? '',
          custodian: d.custodian ?? '',
          capacityMcft: d.capacityMcft ?? null,
          latitude: d.latitude ?? null,
          longitude: d.longitude ?? null,
        };
        this.editLoading.set(false);
        this.patchRow(d);
        this.cdr.markForCheck();
      },
      error: () => {
        if (this.editId() !== a.id) return;
        this.editForm = {
          ...EMPTY_FORM,
          name: a.name,
          nameLocal: a.nameLocal ?? '',
          assetType: a.type === 'tank' ? 'tank' : 'reservoir',
        };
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
    this.assetsApi.updateWaterAsset(id, {
      name: f.name.trim(),
      nameLocal: f.nameLocal.trim() || undefined,
      assetType: f.assetType,
      basinName: f.basinName.trim() || undefined,
      custodian: f.custodian.trim() || undefined,
      capacityMcft: f.capacityMcft ?? undefined,
    }).subscribe({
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

  // ── Storage ──

  startStorage(a: AssetRow): void {
    this.editId.set(null);
    this.storageError.set('');
    this.storageCurrent = a.currentStorageMcft ?? null;
    this.storageTotal = a.capacityMcft ?? null;
    this.storageId.set(a.id);
  }

  submitStorage(): void {
    const id = this.storageId();
    if (id == null) return;
    if (this.storageCurrent == null || !isFinite(this.storageCurrent) || this.storageCurrent < 0) {
      this.storageError.set(this.i18n.t('Current level is required.'));
      return;
    }
    this.storageSaving.set(true);
    this.storageError.set('');
    this.assetsApi.updateWaterStorage(id, {
      currentStorageMcft: this.storageCurrent,
      totalStorageMcft: this.storageTotal ?? undefined,
    }).subscribe({
      next: (d) => {
        this.patchRow(d);
        this.storageSaving.set(false);
        this.storageId.set(null);
        this.toast.success(this.i18n.t('Storage level updated'));
        this.cdr.markForCheck();
      },
      error: () => {
        this.storageSaving.set(false);
        this.storageError.set(this.i18n.t('Could not save. Check your access and try again.'));
        this.cdr.markForCheck();
      },
    });
  }

  // ── Helpers ──

  pctVariant(p: number): BadgeVariants['variant'] {
    if (p >= 80) return 'verified';
    if (p >= 40) return 'outline';
    if (p >= 20) return 'pending';
    return 'critical';
  }

  round(n: number): number { return Math.round(n); }

  fmt(n: number): string { return n.toLocaleString('en-IN', { maximumFractionDigits: 1 }); }

  /** Fold a WaterAssetDetail response back into a table row. */
  private toRow(d: WaterAssetDetail): AssetRow {
    return {
      id: d.id,
      name: d.name,
      nameLocal: d.nameLocal,
      type: d.type,
      latitude: d.latitude ?? 0,
      longitude: d.longitude ?? 0,
      openIssues: d.openIssues,
      storagePercent: d.storagePercent,
      capacityMcft: d.capacityMcft,
      currentStorageMcft: d.currentStorageMcft,
    };
  }

  /** Update the matching row (either table) from a detail response. */
  private patchRow(d: WaterAssetDetail): void {
    const patch = (rows: AssetRow[]) => rows.map((r) => (r.id === d.id ? { ...r, ...this.toRow(d) } : r));
    this.reservoirs.update(patch);
    this.tanks.update(patch);
  }

  /** Assets under citizen pressure first, then alphabetically. */
  private sorted(pts: AssetRow[]): AssetRow[] {
    return [...pts].sort((a, b) => b.openIssues - a.openIssues || a.name.localeCompare(b.name));
  }

  private filter(pts: AssetRow[], q: string): AssetRow[] {
    const needle = q.trim().toLowerCase();
    if (!needle) return pts;
    return pts.filter((p) => p.name.toLowerCase().includes(needle) || (p.nameLocal ?? '').includes(needle));
  }
}
