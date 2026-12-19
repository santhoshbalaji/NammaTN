import { ChangeDetectionStrategy, ChangeDetectorRef, Component, OnInit, computed, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { AuthService } from '../../core/auth/auth.service';
import { OfficialService } from '../../core/official/official.service';
import { OfficialAssignment } from '../../core/official/official.models';
import { DepartmentService, CadreStrengthInput } from '../../core/departments/department.service';
import { Department, DepartmentWorkforce, CadreStrengthRow } from '../../core/departments/department.models';
import { ActingDepartmentService } from '../../core/portal/acting-department.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { ComboboxComponent, ComboboxOption } from '../../ui/combobox.component';
import { EmptyStateComponent } from '../../ui/empty-state.component';
import { SkeletonComponent } from '../../ui/skeleton.component';
import { ButtonComponent } from '../../ui/button.component';
import { InputDirective } from '../../ui/input.directive';
import { SelectDirective } from '../../ui/select.directive';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmLabel } from '@spartan-ng/helm/label';
import { HlmTableImports } from '@spartan-ng/helm/table';
import { ConfirmService } from '../../ui/confirm.service';
import { NoticeComponent } from '../../ui/notice.component';
import { UiActionsCell } from '../../ui/editable-table';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { ToastService } from '../../ui/toast.service';

/** One editable cadre-strength row (amounts as strings for native inputs). */
interface CadreRow {
  cadreType: string;
  service: string;
  designation: string;
  sanctioned: string;
  filled: string;
  source: string;
  editing: boolean;
  saving: boolean;
  error: string;
}

/** A service bucket — its rows are either one whole-service line or a set of
 *  postings. Subtotals are a plain sum (a service is never both). */
interface ServiceGroup {
  cadreType: string;
  service: string;
  rows: CadreRow[];
  sanctioned: number;
  filled: number;
}

const CADRE_TYPES: readonly string[] = ['state', 'subordinate', 'ais'];

/**
 * Workforce tab on the Department Portal — a department records its own staff
 * strength by cadre & service, and drills each service into its individual
 * postings (grades) with sanctioned / in-position (vacant is derived). Writes
 * to `PUT/DELETE /departments/{slug}/cadre-strength`, gated server-side to a
 * department lead / HR Management / admin. Every figure rolls up into the HR
 * Management consolidated matrix (the "Workforce roll-up" tab) — one dataset,
 * owned per-department, consolidated centrally.
 *
 * AIS (IAS/IPS/IFS) head-counts are DERIVED live from officer postings and
 * shown read-only; they are never entered here (§7 honesty guardrail).
 */
@Component({
  selector: 'app-department-portal-my-workforce',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    FormsModule, ComboboxComponent, EmptyStateComponent, SkeletonComponent, ButtonComponent, InputDirective, SelectDirective,
    HlmBadge, HlmButton, HlmLabel, HlmTableImports, NoticeComponent, DashboardPageComponent, UiActionsCell, PageHeaderComponent, PanelComponent, StatTileComponent,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [level]="2" [title]="i18n.t('Workforce & staff strength')"
        [description]="i18n.t('Record sanctioned strength and officers in position by cadre and service, and drill each service into its postings. Vacancies are computed; these figures roll up into HR Management.')">
        @if (deptOptions().length > 1) {
          <div actions class="ctl">
            <label hlmLabel for="wfDept">{{ i18n.t('Department') }}</label>
            <ui-combobox inputId="wfDept" [options]="deptOptions()" [value]="selectedDeptName()" (valueChange)="onDeptChange($event)" [placeholder]="i18n.t('Pick a department')" />
          </div>
        }
      </ui-page-header>

      @if (loading()) {
        <ui-skeleton class="skel" />
      } @else if (!deptSlug()) {
        <ui-empty-state
          title="No department to manage"
          message="Workforce editing is for a department’s own leads, HR Management officials, or an admin acting on a department. Your account has none of these here.">
        </ui-empty-state>
      } @else {
        <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('Workforce & staff strength')">
          <ui-stat-tile role="listitem" wrap [value]="totals().sanctioned" [label]="i18n.t('Sanctioned')" />
          <ui-stat-tile role="listitem" wrap [value]="totals().filled" [label]="i18n.t('In position')" />
          <ui-stat-tile role="listitem" wrap [value]="totals().vacant" [label]="i18n.t('Vacant')" tone="pending" />
          <ui-stat-tile role="listitem" wrap [value]="totals().fillRate + '%'" [label]="i18n.t('Fill rate')" />
        </div>

        <ui-notice>{{ i18n.t('Every department’s strength — down to each posting — rolls up into the HR Management “Workforce roll-up”. AIS counts stay derived from live postings.') }}</ui-notice>

        <!-- Derived AIS head-count (read-only) -->
        @if (workforce(); as wf) {
          <ui-panel [title]="i18n.t('AIS officers in post')">
            <span actions hlmBadge variant="reported">{{ i18n.t('derived') }}</span>
            <div class="ais">
              @for (svc of aisOrder; track svc) {
                <span hlmBadge variant="outline" class="ais-pill"><strong class="ais-n">{{ wf.ais[svc] }}</strong>{{ svc }}</span>
              }
              <span class="ais-total">{{ wf.aisTotal }} {{ i18n.t('total, as mapped from postings') }}</span>
            </div>
          </ui-panel>
        }

        <!-- Editable cadre strength, grouped by service with postings -->
        <ui-panel [title]="i18n.t('Cadre, service & postings')">
          <button actions hlmBtn variant="outline" size="sm" type="button" (click)="toggleAdd()" [attr.aria-expanded]="showAdd()">
            {{ showAdd() ? i18n.t('Close') : ('+ ' + i18n.t('Add line')) }}
          </button>

          @if (showAdd()) {
            <form class="addform" (submit)="$event.preventDefault(); saveAdd()">
              <div class="af-row">
                <div class="af-field">
                  <label hlmLabel for="wf-acadre">{{ i18n.t('Cadre type') }}</label>
                  <select hlmSelect id="wf-acadre" [(ngModel)]="add.cadreType" name="acadre">
                    @for (t of cadreTypes; track t) { <option [value]="t">{{ cadreTypeLabel(t) }}</option> }
                  </select>
                </div>
                <div class="af-field grow">
                  <label hlmLabel for="wf-aservice">{{ i18n.t('Service') }}</label>
                  <input id="wf-aservice" type="text" hlmInput [(ngModel)]="add.service" name="aservice" [placeholder]="i18n.t('e.g. Tamil Nadu Engineering Service')" />
                </div>
                <div class="af-field grow">
                  <label hlmLabel for="wf-adesig">{{ i18n.t('Posting (optional)') }}</label>
                  <input id="wf-adesig" type="text" hlmInput [(ngModel)]="add.designation" name="adesig" [placeholder]="i18n.t('e.g. Executive Engineer — blank for whole service')" />
                </div>
              </div>
              <div class="af-row">
                <div class="af-field num">
                  <label hlmLabel for="wf-asanc">{{ i18n.t('Sanctioned') }}</label>
                  <input id="wf-asanc" type="number" min="0" hlmInput class="text-right" [(ngModel)]="add.sanctioned" name="asanc" />
                </div>
                <div class="af-field num">
                  <label hlmLabel for="wf-afill">{{ i18n.t('In position') }}</label>
                  <input id="wf-afill" type="number" min="0" hlmInput class="text-right" [(ngModel)]="add.filled" name="afill" />
                </div>
                <div class="af-field grow">
                  <label hlmLabel for="wf-asrc">{{ i18n.t('Source') }}</label>
                  <input id="wf-asrc" type="text" hlmInput [(ngModel)]="add.source" name="asrc" [placeholder]="i18n.t('e.g. CAG SS&MIP 2024')" />
                </div>
              </div>
              @if (addError()) { <ui-notice tone="critical" live>{{ addError() }}</ui-notice> }
              <div class="af-actions">
                <ui-button type="submit" [loading]="addSaving()" [disabled]="addSaving()">{{ addSaving() ? i18n.t('Saving…') : i18n.t('Add line') }}</ui-button>
              </div>
            </form>
          }

          @if (groups().length) {
            <div hlmTableContainer class="tbl-wrap">
              <table hlmTable class="grid">
                <caption class="sr-only">{{ i18n.t('Cadre, service & postings') }}</caption>
                <thead hlmTHead>
                  <tr hlmTr>
                    <th hlmTh scope="col">{{ i18n.t('Cadre / service / posting') }}</th>
                    <th hlmTh scope="col" class="r">{{ i18n.t('Sanctioned') }}</th>
                    <th hlmTh scope="col" class="r">{{ i18n.t('In position') }}</th>
                    <th hlmTh scope="col" class="r">{{ i18n.t('Vacant') }}</th>
                    <th hlmTh uiActionsCell scope="col"><span class="sr-only">{{ i18n.t('Actions') }}</span></th>
                  </tr>
                </thead>
                <tbody hlmTBody>
                  @for (g of groups(); track g.cadreType + '|' + g.service) {
                    <tr hlmTr class="svc">
                      <th hlmTh scope="rowgroup" class="svc-name">{{ g.service }} <span hlmBadge variant="outline" class="ctype">{{ cadreTypeLabel(g.cadreType) }}</span></th>
                      <td hlmTd class="r strong">{{ g.sanctioned }}</td>
                      <td hlmTd class="r strong">{{ g.filled }}</td>
                      <td hlmTd class="r strong vac">{{ g.sanctioned - g.filled }}</td>
                      <td hlmTd uiActionsCell></td>
                    </tr>
                    @for (row of g.rows; track row.designation) {
                      <tr hlmTr class="post" [class.editing]="row.editing">
                        <td hlmTd class="desig">{{ row.designation || i18n.t('(whole service)') }}</td>
                        @if (row.editing) {
                          <td hlmTd class="r"><input type="number" min="0" hlmInput class="cell-in" [(ngModel)]="row.sanctioned" name="s{{row.service}}{{row.designation}}" [attr.aria-label]="i18n.t('Sanctioned')" /></td>
                          <td hlmTd class="r"><input type="number" min="0" hlmInput class="cell-in" [(ngModel)]="row.filled" name="f{{row.service}}{{row.designation}}" [attr.aria-label]="i18n.t('In position')" /></td>
                          <td hlmTd class="r vac">{{ num(row.sanctioned) - num(row.filled) }}</td>
                          <td hlmTd uiActionsCell><div class="rowacts">
                            <button hlmBtn size="xs" type="button" (click)="saveRow(row)" [disabled]="row.saving">{{ row.saving ? i18n.t('Saving…') : i18n.t('Save') }}</button>
                            <button hlmBtn variant="ghost" size="xs" type="button" (click)="cancelRow(row)">{{ i18n.t('Cancel') }}</button>
                          </div></td>
                        } @else {
                          <td hlmTd class="r">{{ num(row.sanctioned) }}</td>
                          <td hlmTd class="r">{{ num(row.filled) }}</td>
                          <td hlmTd class="r vac">{{ num(row.sanctioned) - num(row.filled) }}</td>
                          <td hlmTd uiActionsCell><div class="rowacts">
                            <button hlmBtn variant="ghost" size="xs" type="button" (click)="editRow(row)">{{ i18n.t('Edit') }}</button>
                            <button hlmBtn variant="ghost" size="xs" type="button" class="danger" (click)="deleteRow(row)">{{ i18n.t('Delete') }}</button>
                          </div></td>
                        }
                      </tr>
                      @if (row.error) { <tr hlmTr><td hlmTd colspan="5" class="err" role="alert">{{ row.error }}</td></tr> }
                    }
                  }
                </tbody>
                <tfoot hlmTFoot>
                  <tr hlmTr class="total">
                    <th hlmTh scope="row">{{ i18n.t('Total') }}</th>
                    <td hlmTd class="r">{{ totals().sanctioned }}</td>
                    <td hlmTd class="r">{{ totals().filled }}</td>
                    <td hlmTd class="r">{{ totals().vacant }}</td>
                    <td hlmTd uiActionsCell></td>
                  </tr>
                </tfoot>
              </table>
            </div>
          } @else {
            <p class="muted">{{ i18n.t('No cadre-strength figures recorded yet. Add a service line or a posting above — enter only sourced, citable numbers.') }}</p>
          }
          <p class="hint">{{ i18n.t('Enter only sourced figures (CAG strength statements, departmental returns); a service is either a whole-service line or a set of postings — its total is their sum.') }}</p>
        </ui-panel>
      }
    </ui-dashboard-page>
  `,
  styles: [`
    .page-head { padding: 0 0 var(--ds-space-md); }
    .ctl { display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: min(13rem, 100%); }
    .skel { display: block; height: 12rem; }
    .tiles { display: grid; gap: var(--ds-space-xs); grid-template-columns: repeat(auto-fit, minmax(min(8.5rem, 100%), 1fr)); }
    @media (max-width: 30rem) { .tiles { grid-template-columns: 1fr 1fr; } }
    .ais { display: flex; align-items: center; gap: var(--ds-space-xs); flex-wrap: wrap; }
    .ais-pill { gap: var(--ds-space-2xs); }
    .ais-n { color: var(--text-primary); font-weight: 800; }
    .ais-total { font-size: var(--ds-text-meta); color: var(--text-muted); }
    .addform { display: flex; flex-direction: column; gap: var(--ds-space-sm); padding: var(--ds-space-md); background: var(--surface-muted); border: 1px solid var(--border-soft); border-radius: var(--ds-radius-md); }
    .af-row { display: flex; gap: var(--ds-space-sm); flex-wrap: wrap; }
    .af-field { display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: 10rem; }
    .af-field.grow { flex: 1 1 12rem; }
    .af-field.num { flex: 0 1 8rem; min-width: 6rem; }
    .af-actions { display: flex; justify-content: flex-end; }
    .tbl-wrap { border: 1px solid var(--border-default); border-radius: var(--ds-radius-md); }
    .grid { min-width: 35rem; }
    .r { text-align: right; font-variant-numeric: tabular-nums; }
    tr.svc > * { background: var(--surface-muted); color: var(--text-primary); }
    .svc-name { font-weight: 700; text-align: left; }
    .ctype { margin-left: var(--ds-space-2xs); }
    .desig { padding-left: var(--ds-space-xl); color: var(--text-primary); font-weight: 500; }
    .strong { font-weight: 700; }
    .vac { color: var(--status-pending-fg); font-weight: 700; }
    tr.post.editing > td { background: var(--brand-soft); }
    tr.total > * { font-weight: 800; color: var(--text-primary); text-align: left; }
    tr.total > .r { text-align: right; }
    .cell-in { width: 6rem; margin-left: auto; text-align: right; }
    .rowacts { display: flex; gap: var(--ds-space-2xs); justify-content: flex-end; }
    .danger { color: var(--status-critical-fg); }
    .muted { color: var(--text-secondary); font-size: var(--ds-text-body); margin: 0; }
    .hint { font-size: var(--ds-text-meta); color: var(--text-muted); margin: 0; }
    .err { color: var(--status-critical-fg); font-size: var(--ds-text-meta); }
  `],
})
export class DepartmentPortalMyWorkforceComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly auth = inject(AuthService);
  private readonly officialApi = inject(OfficialService);
  private readonly deptService = inject(DepartmentService);
  private readonly acting = inject(ActingDepartmentService);
  private readonly cdr = inject(ChangeDetectorRef);
  private readonly confirm = inject(ConfirmService);
  private readonly toast = inject(ToastService);

  readonly loading = signal(true);
  private readonly assignments = signal<OfficialAssignment[]>([]);
  private readonly catalog = signal<Department[]>([]);
  readonly deptSlug = signal<string>('');
  readonly workforce = signal<DepartmentWorkforce | null>(null);
  readonly rows = signal<CadreRow[]>([]);

  readonly aisOrder: readonly string[] = ['IAS', 'IPS', 'IFS'];
  readonly cadreTypes = CADRE_TYPES;

  readonly showAdd = signal(false);
  readonly addSaving = signal(false);
  readonly addError = signal('');
  add: CadreStrengthInput = this.emptyAdd();

  private readonly isAdmin = computed(() => this.auth.hasRole('admin'));
  private readonly isHRM = computed(() => this.assignments().some((a) => a.departmentSlug === 'hr-management'));
  private readonly ledSlugs = computed(() =>
    Array.from(new Set(
      this.assignments().filter((a) => a.roleLevel === 'lead' && !a.districtId && a.departmentSlug).map((a) => a.departmentSlug as string),
    ))
  );
  private readonly byId = computed(() => new Map(this.catalog().map((d) => [d.id, d.name] as const)));
  private readonly byName = computed(() => new Map(this.catalog().map((d) => [d.name, d.id] as const)));

  readonly deptOptions = computed<ComboboxOption[]>(() => {
    if (this.isAdmin() || this.isHRM()) return this.catalog().map((d) => ({ value: d.name }));
    const byId = this.byId();
    return this.ledSlugs().map((s) => byId.get(s)).filter((n): n is string => !!n).map((n) => ({ value: n }));
  });
  readonly selectedDeptName = computed(() => this.byId().get(this.deptSlug()) ?? '');

  /** Editable rows bucketed into service groups; a service's subtotal is the
   *  plain sum of its rows (postings or the single whole-service line). */
  readonly groups = computed<ServiceGroup[]>(() => {
    const map = new Map<string, ServiceGroup>();
    const order: string[] = [];
    for (const r of this.rows()) {
      const key = r.cadreType + '|' + r.service;
      let g = map.get(key);
      if (!g) {
        g = { cadreType: r.cadreType, service: r.service, rows: [], sanctioned: 0, filled: 0 };
        map.set(key, g);
        order.push(key);
      }
      g.rows.push(r);
      g.sanctioned += this.num(r.sanctioned);
      g.filled += this.num(r.filled);
    }
    return order.map((k) => map.get(k)!);
  });

  readonly totals = computed(() => {
    const sanctioned = this.rows().reduce((a, r) => a + this.num(r.sanctioned), 0);
    const filled = this.rows().reduce((a, r) => a + this.num(r.filled), 0);
    const vacant = Math.max(0, sanctioned - filled);
    return { sanctioned, filled, vacant, fillRate: sanctioned > 0 ? Math.round((filled / sanctioned) * 100) : 0 };
  });

  ngOnInit(): void {
    this.deptService.catalog().subscribe({
      next: (list) => { this.catalog.set(list); this.tryResolve(); this.cdr.markForCheck(); },
      error: () => this.cdr.markForCheck(),
    });
    this.officialApi.myAssignments().subscribe({
      next: (r) => { this.assignments.set(r.assignments ?? []); this.tryResolve(); this.cdr.markForCheck(); },
      error: () => { this.tryResolve(); this.cdr.markForCheck(); },
    });
  }

  private tryResolve(): void {
    if (this.deptSlug()) { return; }
    const actingSlug = this.acting.slug();
    if (actingSlug) { this.deptSlug.set(actingSlug); this.load(); return; }
    const led = this.ledSlugs();
    if (led.length) { this.deptSlug.set(led[0]); this.load(); return; }
    if ((this.isAdmin() || this.isHRM()) && this.catalog().length) { this.deptSlug.set(this.catalog()[0].id); this.load(); return; }
    if (this.catalog().length) this.loading.set(false);
  }

  private load(): void {
    const slug = this.deptSlug();
    if (!slug) return;
    this.loading.set(true);
    this.deptService.workforce(slug).subscribe({
      next: (wf) => { this.apply(wf); this.loading.set(false); this.cdr.markForCheck(); },
      error: () => { this.workforce.set(null); this.rows.set([]); this.loading.set(false); this.cdr.markForCheck(); },
    });
  }

  private apply(wf: DepartmentWorkforce): void {
    this.workforce.set(wf);
    this.rows.set((wf.stateCadre ?? []).map((r) => this.toRow(r)));
  }

  private toRow(r: CadreStrengthRow): CadreRow {
    return {
      cadreType: r.cadreType, service: r.service, designation: r.designation,
      sanctioned: String(r.sanctioned ?? 0), filled: String(r.filled ?? 0), source: r.source ?? '',
      editing: false, saving: false, error: '',
    };
  }

  onDeptChange(name: string): void {
    const slug = this.byName().get(name.trim());
    if (!slug || slug === this.deptSlug()) return;
    this.deptSlug.set(slug);
    this.showAdd.set(false);
    this.load();
  }

  // ---- add ----
  toggleAdd(): void { this.showAdd.update((v) => !v); this.addError.set(''); if (!this.showAdd()) this.add = this.emptyAdd(); }

  saveAdd(): void {
    const slug = this.deptSlug();
    if (!slug || this.addSaving()) return;
    const service = this.add.service.trim();
    if (!service) { this.addError.set(this.i18n.t('Service is required.')); return; }
    const sanctioned = Math.max(0, this.num(this.add.sanctioned));
    const filled = Math.max(0, this.num(this.add.filled));
    this.addSaving.set(true);
    this.addError.set('');
    this.deptService.upsertCadreStrength(slug, {
      cadreType: this.add.cadreType, service, designation: this.add.designation.trim(),
      sanctioned, filled, source: this.add.source?.trim() || undefined,
    }).subscribe({
      next: (wf) => { this.apply(wf); this.addSaving.set(false); this.showAdd.set(false); this.add = this.emptyAdd(); this.cdr.markForCheck(); },
      error: (e) => { this.addError.set(this.errMsg(e)); this.addSaving.set(false); this.cdr.markForCheck(); },
    });
  }

  // ---- per-row edit ----
  editRow(row: CadreRow): void { row.editing = true; row.error = ''; this.rows.update((rs) => [...rs]); }
  cancelRow(row: CadreRow): void { const wf = this.workforce(); if (wf) this.apply(wf); }

  saveRow(row: CadreRow): void {
    const slug = this.deptSlug();
    if (!slug || row.saving) return;
    const sanctioned = Math.max(0, this.num(row.sanctioned));
    const filled = Math.max(0, this.num(row.filled));
    row.saving = true; row.error = '';
    this.rows.update((rs) => [...rs]);
    this.deptService.upsertCadreStrength(slug, {
      cadreType: row.cadreType, service: row.service, designation: row.designation,
      sanctioned, filled, source: row.source || undefined,
    }).subscribe({
      next: (wf) => { this.apply(wf); this.cdr.markForCheck(); },
      error: (e) => { row.saving = false; row.error = this.errMsg(e); this.rows.update((rs) => [...rs]); this.cdr.markForCheck(); },
    });
  }

  async deleteRow(row: CadreRow): Promise<void> {
    const slug = this.deptSlug();
    if (!slug) return;
    const label = row.designation ? `${row.service} — ${row.designation}` : row.service;
    const ok = await this.confirm.ask({
      title: this.i18n.t('Delete this cadre-strength line?'), message: label,
      confirmLabel: this.i18n.t('Delete'), destructive: true,
    });
    if (!ok) return;
    this.deptService.deleteCadreStrength(slug, { cadreType: row.cadreType, service: row.service, designation: row.designation, sanctioned: 0, filled: 0 }).subscribe({
      next: (wf) => { this.apply(wf); this.toast.success(this.i18n.t('Line deleted')); this.cdr.markForCheck(); },
      error: (e) => { row.error = this.errMsg(e); this.rows.update((rs) => [...rs]); this.cdr.markForCheck(); },
    });
  }

  // ---- helpers ----
  cadreTypeLabel(t: string): string {
    switch (t) {
      case 'ais': return this.i18n.t('All-India Service');
      case 'state': return this.i18n.t('State cadre');
      case 'subordinate': return this.i18n.t('Subordinate cadre');
      default: return t;
    }
  }
  num(s: string | number | null | undefined): number {
    if (s == null || s === '') return 0;
    const n = parseInt(String(s), 10);
    return isNaN(n) ? 0 : n;
  }
  private emptyAdd(): CadreStrengthInput { return { cadreType: 'state', service: '', designation: '', sanctioned: 0, filled: 0, source: '' }; }
  private errMsg(e: { error?: { error?: string }; message?: string }): string {
    return e?.error?.error || e?.message || this.i18n.t('Could not save. Try again.');
  }
}
