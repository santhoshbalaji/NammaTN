import { ChangeDetectorRef, Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { LucidePlus } from '@lucide/angular';
import { EnergyPortalService } from './energy-portal.service';
import { EnergyPortalContext, ManageSubstationRequest, SubstationPoint } from './energy-portal.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { InputDirective } from '../../ui/input.directive';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmLabel } from '@spartan-ng/helm/label';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { DialogComponent } from '../../ui/dialog.component';
import { NoticeComponent } from '../../ui/notice.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { ToastService } from '../../ui/toast.service';

/** Substations tab — the grid-infrastructure register scoped to the official's
 *  circle (ministry sees the high-voltage backbone statewide). Officials with a
 *  manage grant can add a substation the TNGIS layer missed. */
@Component({
  selector: 'app-energy-portal-substations',
  imports: [
    FormsModule, InputDirective, HlmBadge, HlmButton, HlmLabel, AsyncComponent, DataTableComponent, DataTableCellDirective,
    DialogComponent, NoticeComponent, DashboardPageComponent, PageHeaderComponent, LucidePlus,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [level]="2" [title]="i18n.t('Substations')"
        [description]="loading() ? '' : points().length + ' ' + i18n.t('in scope') + scopeNote()">
        @if (ctx()?.canManage) {
          <button actions hlmBtn size="sm" type="button" (click)="toggleForm()">
            <svg lucidePlus class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Add substation') }}
          </button>
        }
      </ui-page-header>

      <ui-async [state]="state()" [skeletonRows]="6" [errorText]="error()" (retry)="load()"
        [emptyText]="i18n.t('No substations in scope yet. Run the TNGIS sync or add one manually.')">
        <ui-data-table [columns]="columns()" [rows]="points()" [rowKey]="pointKey" [pageSize]="25" [pageSizes]="[25, 50, 100]"
          [caption]="i18n.t('Substations')">
          <ng-template uiCell="name" let-p>
            <span class="ess-name">{{ p.name }}</span>
            @if (p.districtName) { <span class="ess-dist">{{ p.districtName }}</span> }
          </ng-template>
          <ng-template uiCell="voltage" let-p>
            @if (p.voltageKv) { <span hlmBadge variant="outline">{{ p.voltageKv }} kV</span> } @else { — }
          </ng-template>
          <ng-template uiCell="capacity" let-p>{{ fmtMva(p.capacityMva) }}</ng-template>
          <ng-template uiCell="demand" let-p>{{ fmtMva(p.maxDemandMva) }}</ng-template>
          <ng-template uiCell="feeders" let-p>{{ feeders(p) }}</ng-template>
          <ng-template uiCell="issues" let-p>
            @if (p.openIssues > 0) { <span hlmBadge variant="critical">{{ p.openIssues }}</span> } @else { — }
          </ng-template>
        </ui-data-table>
      </ui-async>
    </ui-dashboard-page>

    <ui-dialog [open]="formOpen()" (openChange)="$event ? null : formOpen.set(false)" size="lg" [title]="i18n.t('Add a substation')" [closeLabel]="i18n.t('Close')">
      <form id="ess-form" class="ess-form" (ngSubmit)="save()">
        <div class="ess-field">
          <label hlmLabel for="ess-name">{{ i18n.t('Name') }}</label>
          <input hlmInput uiDialogAutofocus id="ess-name" type="text" [(ngModel)]="form.name" name="name" required />
        </div>
        <div class="ess-grid">
          <div class="ess-field"><label hlmLabel for="ess-kv">{{ i18n.t('Voltage (kV)') }}</label>
            <input hlmInput id="ess-kv" type="number" [(ngModel)]="form.voltageKv" name="kv" /></div>
          <div class="ess-field"><label hlmLabel for="ess-mva">{{ i18n.t('Capacity (MVA)') }}</label>
            <input hlmInput id="ess-mva" type="number" step="0.1" [(ngModel)]="form.capacityMva" name="mva" /></div>
          <div class="ess-field"><label hlmLabel for="ess-util">{{ i18n.t('Utility') }}</label>
            <input hlmInput id="ess-util" type="text" [(ngModel)]="form.utility" name="util" [placeholder]="i18n.t('TANTRANSCO / TANGEDCO')" /></div>
          <div class="ess-field"><label hlmLabel for="ess-circle">{{ i18n.t('Circle') }}</label>
            <input hlmInput id="ess-circle" type="text" [(ngModel)]="form.circleName" name="circle" /></div>
          <div class="ess-field"><label hlmLabel for="ess-lat">{{ i18n.t('Latitude') }}</label>
            <input hlmInput id="ess-lat" type="number" step="0.0001" [(ngModel)]="form.latitude" name="lat" required /></div>
          <div class="ess-field"><label hlmLabel for="ess-lng">{{ i18n.t('Longitude') }}</label>
            <input hlmInput id="ess-lng" type="number" step="0.0001" [(ngModel)]="form.longitude" name="lng" required /></div>
        </div>
        @if (formError()) { <ui-notice tone="critical" live>{{ formError() }}</ui-notice> }
      </form>
      <div uiDialogFooter>
        <button hlmBtn variant="outline" type="button" [disabled]="saving()" (click)="formOpen.set(false)">{{ i18n.t('Cancel') }}</button>
        <button hlmBtn type="submit" form="ess-form" [disabled]="saving()">{{ saving() ? i18n.t('Saving…') : i18n.t('Save substation') }}</button>
      </div>
    </ui-dialog>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .page-head { padding: 0 0 var(--ds-space-md); }
    .ess-name { display: block; color: var(--text-primary); font-weight: 600; white-space: normal; min-width: 11rem; }
    .ess-dist { display: block; font-size: var(--ds-text-meta); color: var(--text-muted); }
    .ess-form { display: flex; flex-direction: column; gap: var(--ds-space-sm); }
    .ess-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(12rem, 100%), 1fr)); gap: var(--ds-space-sm); }
    .ess-field { display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: 0; }
  `],
})
export class EnergyPortalSubstationsComponent implements OnInit {
  private readonly energy = inject(EnergyPortalService);
  private readonly cdr = inject(ChangeDetectorRef);
  readonly i18n = inject(I18nService);
  private readonly toast = inject(ToastService);

  readonly pointKey = (p: SubstationPoint) => p.id;
  readonly state = computed<AsyncState>(() =>
    this.loading() ? 'loading' : this.error() ? 'error' : this.points().length ? 'ready' : 'empty'
  );
  readonly columns = computed<DataTableColumn<SubstationPoint>[]>(() => [
    { key: 'name', header: this.i18n.t('Substation'), sortable: true },
    { key: 'voltage', header: this.i18n.t('Voltage'), sortable: true, value: (p) => p.voltageKv ?? 0 },
    { key: 'capacity', header: this.i18n.t('Capacity'), sortable: true, align: 'end', value: (p) => p.capacityMva ?? -1 },
    { key: 'demand', header: this.i18n.t('Max demand'), sortable: true, align: 'end', value: (p) => p.maxDemandMva ?? -1 },
    { key: 'transformers', header: this.i18n.t('Transformers'), sortable: true, align: 'end', value: (p) => p.transformerCount ?? '—' },
    { key: 'feeders', header: this.i18n.t('Feeders (in/out)'), align: 'end' },
    { key: 'circle', header: this.i18n.t('Circle'), sortable: true, value: (p) => p.circleName || '—' },
    { key: 'utility', header: this.i18n.t('Utility'), sortable: true, value: (p) => p.utility || '—' },
    { key: 'issues', header: this.i18n.t('Issues'), sortable: true, align: 'end', value: (p) => p.openIssues },
  ]);

  readonly ctx = signal<EnergyPortalContext | null>(null);
  readonly points = signal<SubstationPoint[]>([]);
  readonly loading = signal(true);
  readonly error = signal('');

  readonly formOpen = signal(false);
  readonly saving = signal(false);
  readonly formError = signal('');
  form: ManageSubstationRequest = {};

  ngOnInit(): void { this.load(); }

  load(): void {
    this.loading.set(true);
    this.error.set('');
    this.energy.me().subscribe({
      next: (ctx) => {
        this.ctx.set(ctx);
        // Circle/substation officials see their district(s); ministry sees the
        // ≥110 kV backbone statewide (lower tiers stay district-gated).
        const districtId = ctx.districtIds[0];
        const opts = districtId ? { districtId } : { minVoltage: 110 };
        this.energy.substationPoints(opts).subscribe({
          next: (pts) => { this.points.set(pts); this.loading.set(false); this.cdr.markForCheck(); },
          error: () => { this.fail(); },
        });
      },
      error: () => this.fail(),
    });
  }

  private fail(): void {
    this.error.set(this.i18n.t('Could not load substations. Please try again.'));
    this.loading.set(false);
    this.cdr.markForCheck();
  }

  scopeNote(): string {
    const c = this.ctx();
    if (!c) return '';
    if (c.tier === 'ministry') return ` · ${this.i18n.t('≥110 kV backbone')}`;
    return '';
  }

  /** Format an MVA figure (capacity / max demand); '—' when absent. */
  fmtMva(v: number | undefined | null): string {
    return v == null ? '—' : `${+v.toFixed(v < 10 ? 1 : 0)} MVA`;
  }

  /** "in → out" feeder counts, or '—' when neither is known. */
  feeders(p: SubstationPoint): string {
    if (p.inFeederCount == null && p.outFeederCount == null) return '—';
    return `${p.inFeederCount ?? '—'} → ${p.outFeederCount ?? '—'}`;
  }

  toggleForm(): void {
    this.formError.set('');
    if (!this.formOpen()) this.form = {};
    this.formOpen.update((v) => !v);
  }

  save(): void {
    if (!this.form.name || this.form.latitude == null || this.form.longitude == null) {
      this.formError.set(this.i18n.t('Name, latitude and longitude are required.'));
      return;
    }
    this.saving.set(true);
    this.formError.set('');
    this.energy.createSubstation({ ...this.form }).subscribe({
      next: () => { this.saving.set(false); this.formOpen.set(false); this.toast.success(this.i18n.t('Substation added')); this.load(); },
      error: (e) => {
        this.saving.set(false);
        this.formError.set(e?.error?.message || this.i18n.t('Could not save. Check the coordinates are within Tamil Nadu.'));
        this.cdr.markForCheck();
      },
    });
  }
}
