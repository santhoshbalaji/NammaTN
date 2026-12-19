import { ChangeDetectorRef, Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { forkJoin } from 'rxjs';
import { LucidePlus, LucidePencil, LucideTrash2 } from '@lucide/angular';
import { EnergyPortalService } from './energy-portal.service';
import {
  EnergyOverview, EnergyPortalContext, GenerationStation, GENERATION_FUEL_TYPES, ManageGenerationRequest,
} from './energy-portal.models';
import { SvgDonutComponent, DonutSegment } from '../../shared/charts/svg-donut.component';
import { I18nService } from '../../core/i18n/i18n.service';
import { InputDirective } from '../../ui/input.directive';
import { ComboboxComponent, ComboboxOption } from '../../ui/combobox.component';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmLabel } from '@spartan-ng/helm/label';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { ConfirmService } from '../../ui/confirm.service';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { DialogComponent } from '../../ui/dialog.component';
import { NoticeComponent } from '../../ui/notice.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { ToastService } from '../../ui/toast.service';
import { fuelLabel, fuelColorVar } from './energy-fuel';

/** Generation tab — the state's power-source mix: an installed-capacity donut by
 *  fuel type plus the station register. Ministry-tier officials (and admins) can
 *  add, edit and remove stations here (generation is statewide infrastructure,
 *  gated like the grid KPIs). */
@Component({
  selector: 'app-energy-portal-generation',
  imports: [
    FormsModule, SvgDonutComponent, InputDirective, ComboboxComponent, HlmBadge, HlmButton, HlmLabel, AsyncComponent,
    DataTableComponent, DataTableCellDirective, DialogComponent, NoticeComponent, DashboardPageComponent, PageHeaderComponent, PanelComponent,
    LucidePlus, LucidePencil, LucideTrash2,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [level]="2" [title]="i18n.t('Generation')"
        [description]="loading() ? '' : fmtGw(totalMw()) + ' ' + i18n.t('installed across') + ' ' + stations().length + ' ' + i18n.t('stations')">
        @if (canManage()) {
          <button actions hlmBtn size="sm" type="button" (click)="openAdd()">
            <svg lucidePlus class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Add station') }}
          </button>
        }
      </ui-page-header>

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="2" [errorText]="error()" (retry)="reload()"
        [emptyText]="i18n.t('No generation stations recorded yet.')">
        <div class="eng">
          @if (segments().length) {
            <ui-panel [title]="i18n.t('Installed capacity by source')">
              <app-svg-donut [segments]="segments()" />
            </ui-panel>
          }
          <ui-panel plain [title]="i18n.t('Power stations')" [count]="stations().length">
            <ui-data-table [columns]="columns()" [rows]="stations()" [rowKey]="stationKey" [pageSize]="25" [pageSizes]="[25, 50, 100]"
              [caption]="i18n.t('Power stations')" [sort]="{ key: 'installed', dir: 'desc' }">
              <ng-template uiCell="name" let-s>
                <span class="eng-name">{{ s.name }}</span>
                @if (s.districtName) { <span class="eng-dist">{{ s.districtName }}</span> }
              </ng-template>
              <ng-template uiCell="fuel" let-s>
                <span hlmBadge variant="outline" class="eng-fuel"><span class="eng-dot" [style.background]="'var(' + fuelVar(s.fuelType) + ')'" aria-hidden="true"></span>{{ fuelLabelOf(s.fuelType) }}</span>
              </ng-template>
              <ng-template uiCell="utility" let-s><span class="eng-muted">{{ s.utility || '—' }}</span></ng-template>
              <ng-template uiCell="installed" let-s><strong>{{ fmtMw(s.installedMw) }}</strong></ng-template>
              <ng-template uiCell="actions" let-s>
                <span class="eng-acts">
                  <button hlmBtn variant="ghost" size="icon-sm" type="button" (click)="openEdit(s)" [title]="i18n.t('Edit')" [attr.aria-label]="i18n.t('Edit') + ': ' + s.name">
                    <svg lucidePencil class="h-4 w-4" aria-hidden="true"></svg>
                  </button>
                  <button hlmBtn variant="ghost" size="icon-sm" type="button" class="eng-danger" (click)="askDelete(s)" [title]="i18n.t('Remove')" [attr.aria-label]="i18n.t('Remove') + ': ' + s.name">
                    <svg lucideTrash2 class="h-4 w-4" aria-hidden="true"></svg>
                  </button>
                </span>
              </ng-template>
            </ui-data-table>
          </ui-panel>
        </div>
      </ui-async>
    </ui-dashboard-page>

    <ui-dialog [open]="editorOpen()" (openChange)="$event ? null : cancel()" size="lg"
      [title]="editingId() ? i18n.t('Edit station') : i18n.t('Add a generation station')" [closeLabel]="i18n.t('Close')">
      <form id="eng-form" class="eng-form" (ngSubmit)="save()">
        <div class="eng-field">
          <label hlmLabel for="eng-name">{{ i18n.t('Name') }}</label>
          <input hlmInput uiDialogAutofocus id="eng-name" type="text" [(ngModel)]="form.name" name="name" required />
        </div>
        <div class="eng-grid">
          <div class="eng-field">
            <label hlmLabel for="genFuel">{{ i18n.t('Source') }}</label>
            <ui-combobox inputId="genFuel" [options]="fuelOptions()" [value]="fuelDisplay()"
              (valueChange)="onFuelChange($event)" [placeholder]="i18n.t('Pick a fuel type')" />
          </div>
          <div class="eng-field">
            <label hlmLabel for="eng-util">{{ i18n.t('Utility') }}</label>
            <input hlmInput id="eng-util" type="text" [(ngModel)]="form.utility" name="util" [placeholder]="i18n.t('TANGEDCO / NLC / NTPC / private')" />
          </div>
          <div class="eng-field">
            <label hlmLabel for="eng-mw">{{ i18n.t('Installed capacity (MW)') }}</label>
            <input hlmInput id="eng-mw" type="number" step="0.1" [(ngModel)]="form.installedMw" name="mw" />
          </div>
          <div class="eng-field">
            <label hlmLabel for="eng-yr">{{ i18n.t('Commissioned year') }}</label>
            <input hlmInput id="eng-yr" type="number" [(ngModel)]="form.commissionedYear" name="yr" />
          </div>
          <div class="eng-field">
            <label hlmLabel for="eng-lat">{{ i18n.t('Latitude') }}</label>
            <input hlmInput id="eng-lat" type="number" step="0.0001" [(ngModel)]="form.latitude" name="lat" required />
          </div>
          <div class="eng-field">
            <label hlmLabel for="eng-lng">{{ i18n.t('Longitude') }}</label>
            <input hlmInput id="eng-lng" type="number" step="0.0001" [(ngModel)]="form.longitude" name="lng" required />
          </div>
        </div>
        @if (formError()) { <ui-notice tone="critical" live>{{ formError() }}</ui-notice> }
      </form>
      <div uiDialogFooter>
        <button hlmBtn variant="outline" type="button" [disabled]="saving()" (click)="cancel()">{{ i18n.t('Cancel') }}</button>
        <button hlmBtn type="submit" form="eng-form" [disabled]="saving()">
          {{ saving() ? i18n.t('Saving…') : (editingId() ? i18n.t('Save changes') : i18n.t('Save station')) }}
        </button>
      </div>
    </ui-dialog>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .page-head { padding: 0 0 var(--ds-space-md); }
    .eng { display: flex; flex-direction: column; gap: var(--ds-space-lg); }
    .eng-name { display: block; color: var(--text-primary); font-weight: 600; }
    .eng-dist { display: block; font-size: var(--ds-text-meta); color: var(--text-muted); }
    .eng-fuel { gap: var(--ds-space-2xs); }
    .eng-dot { width: 0.55rem; height: 0.55rem; border-radius: var(--ds-radius-pill); flex: none; }
    .eng-muted { color: var(--text-secondary); }
    .eng-acts { display: inline-flex; gap: var(--ds-space-2xs); }
    .eng-danger { color: var(--status-critical-fg); }
    .eng-form { display: flex; flex-direction: column; gap: var(--ds-space-sm); }
    .eng-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(12rem, 100%), 1fr)); gap: var(--ds-space-sm); }
    .eng-field { display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: 0; }
  `],
})
export class EnergyPortalGenerationComponent implements OnInit {
  private readonly energy = inject(EnergyPortalService);
  private readonly cdr = inject(ChangeDetectorRef);
  readonly i18n = inject(I18nService);
  private readonly confirm = inject(ConfirmService);
  private readonly toast = inject(ToastService);

  readonly stationKey = (s: GenerationStation) => s.id;
  readonly state = computed<AsyncState>(() =>
    this.loading() ? 'loading' : this.error() ? 'error' : this.stations().length ? 'ready' : 'empty'
  );
  readonly columns = computed<DataTableColumn<GenerationStation>[]>(() => [
    { key: 'name', header: this.i18n.t('Station'), sortable: true },
    { key: 'fuel', header: this.i18n.t('Source'), sortable: true, value: (s) => this.fuelLabelOf(s.fuelType) },
    { key: 'utility', header: this.i18n.t('Utility'), sortable: true, value: (s) => s.utility ?? '' },
    { key: 'installed', header: this.i18n.t('Installed'), sortable: true, align: 'end', value: (s) => s.installedMw ?? 0 },
    ...(this.canManage() ? [{ key: 'actions', header: '', align: 'end' as const }] : []),
  ]);

  readonly stations = signal<GenerationStation[]>([]);
  private readonly overview = signal<EnergyOverview | null>(null);
  private readonly ctx = signal<EnergyPortalContext | null>(null);
  readonly loading = signal(true);
  readonly error = signal('');

  /** Ministry tier (admin or statewide energy lead) may manage stations. */
  readonly canManage = computed(() => this.ctx()?.canEditKpis ?? false);

  // ── Editor ──
  readonly editorOpen = signal(false);
  readonly editingId = signal<number | null>(null);
  readonly saving = signal(false);
  readonly formError = signal('');
  form: ManageGenerationRequest & { fuelType: string } = { fuelType: '' };

  // ── Delete ──

  ngOnInit(): void {
    forkJoin({ stations: this.energy.generation(), overview: this.energy.overview(), ctx: this.energy.me() }).subscribe({
      next: ({ stations, overview, ctx }) => {
        this.stations.set(stations);
        this.overview.set(overview);
        this.ctx.set(ctx);
        this.loading.set(false);
        this.cdr.markForCheck();
      },
      error: () => {
        this.error.set(this.i18n.t('Could not load generation data. Please try again.'));
        this.loading.set(false);
        this.cdr.markForCheck();
      },
    });
  }

  reload(): void {
    forkJoin({ stations: this.energy.generation(), overview: this.energy.overview() }).subscribe({
      next: ({ stations, overview }) => {
        this.stations.set(stations);
        this.overview.set(overview);
        this.cdr.markForCheck();
      },
      error: () => {},
    });
  }

  readonly totalMw = computed(() => this.overview()?.totalInstalledMw ?? 0);

  readonly segments = computed<DonutSegment[]>(() =>
    (this.overview()?.generationMix ?? [])
      .filter((m) => m.installedMw > 0)
      .map((m) => ({ label: fuelLabel(m.fuelType, this.i18n), value: m.installedMw, colorVar: fuelColorVar(m.fuelType) }))
  );

  // ── Fuel-type combobox (label ↔ slug) ──
  readonly fuelOptions = computed<ComboboxOption[]>(() =>
    GENERATION_FUEL_TYPES.map((ft) => ({ value: fuelLabel(ft, this.i18n) }))
  );
  fuelDisplay(): string {
    return this.form.fuelType ? fuelLabel(this.form.fuelType, this.i18n) : '';
  }
  onFuelChange(label: string): void {
    const match = GENERATION_FUEL_TYPES.find((ft) => fuelLabel(ft, this.i18n) === label.trim());
    this.form.fuelType = match ?? '';
  }

  fuelLabelOf(fuel: string): string { return fuelLabel(fuel, this.i18n); }
  fuelVar(fuel: string): string { return fuelColorVar(fuel); }

  fmtMw(v: number | undefined | null): string {
    if (v == null) return '—';
    if (v >= 1000) return (v / 1000).toFixed(1) + ' GW';
    return Math.round(v) + ' MW';
  }
  fmtGw(v: number): string { return (v / 1000).toFixed(1) + ' GW'; }

  // ── Editor actions ──
  openAdd(): void {
    this.form = { fuelType: '' };
    this.editingId.set(null);
    this.formError.set('');
    this.editorOpen.set(true);
  }

  openEdit(s: GenerationStation): void {
    this.form = {
      name: s.name, nameLocal: s.nameLocal, fuelType: s.fuelType, utility: s.utility,
      installedMw: s.installedMw, commissionedYear: s.commissionedYear,
      latitude: s.latitude, longitude: s.longitude,
    };
    this.editingId.set(s.id);
    this.formError.set('');
    this.editorOpen.set(true);
  }

  cancel(): void { this.editorOpen.set(false); }

  save(): void {
    if (!this.form.name || !this.form.fuelType || this.form.latitude == null || this.form.longitude == null) {
      this.formError.set(this.i18n.t('Name, fuel type, latitude and longitude are required.'));
      return;
    }
    this.saving.set(true);
    this.formError.set('');
    const body: ManageGenerationRequest = { ...this.form };
    const id = this.editingId();
    const req$ = id ? this.energy.updateGeneration(id, body) : this.energy.createGeneration(body);
    req$.subscribe({
      next: () => { this.saving.set(false); this.editorOpen.set(false); this.toast.success(this.i18n.t('Saved')); this.reload(); },
      error: (e) => {
        this.saving.set(false);
        this.formError.set(e?.error?.message || this.i18n.t('Could not save. Check the coordinates are within Tamil Nadu.'));
        this.cdr.markForCheck();
      },
    });
  }

  // ── Delete ──
  async askDelete(s: GenerationStation): Promise<void> {
    const ok = await this.confirm.ask({
      title: this.i18n.t('Remove generation station?'),
      message: s.name,
      confirmLabel: this.i18n.t('Remove'),
      destructive: true,
    });
    if (!ok) return;
    this.energy.deleteGeneration(s.id).subscribe({
      next: () => { this.toast.success(this.i18n.t('Station removed')); this.reload(); },
      error: () => { this.toast.error(this.i18n.t('Could not remove the station.')); this.cdr.markForCheck(); },
    });
  }

}
