import {
  Component,
  computed,
  inject,
  OnInit,
  signal,
  ChangeDetectionStrategy
} from '@angular/core';
import { FormsModule } from '@angular/forms';
import { BudgetStateStore } from '../../core/budget/budget-state.store';
import { SchemeService, SchemeInput } from '../../core/schemes/scheme.service';
import { Scheme } from '../../core/schemes/scheme.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { LucideSearch } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmLabel } from '@spartan-ng/helm/label';
import { HlmSpinner } from '@spartan-ng/helm/spinner';
import { AsyncComponent } from '../../ui/async.component';
import { ConfirmService } from '../../ui/confirm.service';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { DialogComponent } from '../../ui/dialog.component';
import { InputDirective } from '../../ui/input.directive';
import { NoticeComponent } from '../../ui/notice.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { SelectDirective } from '../../ui/select.directive';
import { ToastService } from '../../ui/toast.service';

/** Collect distinct sector names from the scheme list. */
function distinctSectors(schemes: Scheme[]): string[] {
  const seen = new Set<string>();
  schemes.forEach((s) => { if (s.sector) seen.add(s.sector); });
  return [...seen].sort();
}

interface SchemeFormState {
  name: string;
  departmentSlug: string;
  sector: string;
  sectorCustom: string;
  allocation: string;
  status: 'on-going' | 'new';
  category: string;
  description: string;
}

const BLANK_FORM: SchemeFormState = {
  name: '',
  departmentSlug: '',
  sector: '',
  sectorCustom: '',
  allocation: '0',
  status: 'on-going',
  category: '',
  description: '',
};

/** One department line from the budget overview (minimal shape we need). */
interface DeptLine {
  departmentSlug: string;
  departmentName: string;
}

@Component({
  selector: 'app-finance-portal-schemes',
  standalone: true,
  imports: [
    FormsModule, LucideSearch, HlmBadge, HlmButton, HlmLabel, HlmSpinner, AsyncComponent, DataTableComponent, DataTableCellDirective,
    DialogComponent, InputDirective, NoticeComponent, DashboardPageComponent, PageHeaderComponent, SelectDirective,
  ],
  templateUrl: './finance-portal-schemes.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrls: ['./finance-portal-shared.css', './finance-portal-schemes.component.css'],
})
export class FinancePortalSchemesComponent implements OnInit {
  private readonly schemeService = inject(SchemeService);
  readonly store = inject(BudgetStateStore);
  readonly i18n = inject(I18nService);
  private readonly confirm = inject(ConfirmService);
  private readonly toast = inject(ToastService);

  readonly schemeKey = (sc: Scheme) => sc.slug;
  readonly columns = computed<DataTableColumn<Scheme>[]>(() => [
    { key: 'name', header: this.i18n.t('Scheme'), sortable: true },
    { key: 'department', header: this.i18n.t('Department'), sortable: true, value: (sc) => sc.departmentName },
    { key: 'sector', header: this.i18n.t('Sector'), sortable: true, value: (sc) => sc.sector },
    { key: 'allocation', header: this.i18n.t('Allocation') + ' (₹ cr)', sortable: true, align: 'end', value: (sc) => sc.allocation ?? 0 },
    { key: 'status', header: this.i18n.t('Status'), sortable: true, value: (sc) => sc.status },
    { key: 'actions', header: '', align: 'end' },
  ]);

  descPlaceholder(): string {
    return this.i18n.t("Brief description of the scheme's purpose and beneficiaries.");
  }

  // ---- State ---------------------------------------------------------------

  /** Raw list from the server for the selected year. */
  readonly schemes = signal<Scheme[]>([]);
  readonly loadingSchemes = signal(false);
  readonly schemeError = signal('');

  /** Search/filter text. */
  readonly filter = signal('');

  /** Sorted dept list from the budget store (for the dropdown). */
  readonly departments = computed<DeptLine[]>(() =>
    (this.store.overview()?.departments ?? [])
      .map((d) => ({ departmentSlug: d.departmentSlug, departmentName: d.departmentName }))
      .slice()
      .sort((a, b) => a.departmentName.localeCompare(b.departmentName)),
  );

  /** Sectors derived from loaded schemes. */
  readonly sectors = computed(() => distinctSectors(this.schemes()));

  /** Schemes filtered by search text. */
  readonly filteredSchemes = computed(() => {
    const q = this.filter().toLowerCase().trim();
    if (!q) return this.schemes();
    return this.schemes().filter(
      (s) =>
        s.name.toLowerCase().includes(q) ||
        s.departmentName.toLowerCase().includes(q) ||
        s.sector.toLowerCase().includes(q),
    );
  });

  /** Annual allocation only; estimated and total project costs are non-additive. */
  readonly totalAllocation = computed(() =>
    this.filteredSchemes()
      .filter((scheme) => !scheme.amountType || scheme.amountType === 'annual_allocation')
      .reduce((a, s) => a + (s.allocation ?? 0), 0),
  );

  // ---- Form state ----------------------------------------------------------

  /** Whether the Add/Edit form is open. */
  readonly formOpen = signal(false);
  /** The slug being edited, or '' for a new scheme. */
  readonly editingSlug = signal('');
  readonly form = signal<SchemeFormState>({ ...BLANK_FORM });
  readonly formSaving = signal(false);
  readonly formError = signal('');
  readonly formSuccess = signal('');

  /** Delete confirmation: slug of scheme awaiting confirmation, '' = none. */

  private lastLoadedKey = '';

  // ---- Lifecycle -----------------------------------------------------------

  ngOnInit(): void {
    this.store.init();
    this.watchYear();
  }

  reload(): void {
    const yr = this.store.selectedYear();
    if (yr) this.loadSchemes(yr);
  }

  private watchYear(): void {
    const tick = () => {
      const yr = this.store.selectedYear();
      if (yr && yr !== this.lastLoadedKey) {
        this.lastLoadedKey = yr;
        this.loadSchemes(yr);
      }
      requestAnimationFrame(tick);
    };
    requestAnimationFrame(tick);
  }

  private loadSchemes(year: string): void {
    this.loadingSchemes.set(true);
    this.schemeError.set('');
    this.schemeService.list(year).subscribe({
      next: (list) => {
        this.schemes.set(list ?? []);
        this.loadingSchemes.set(false);
      },
      error: () => {
        this.schemeError.set(this.i18n.t('Could not load schemes. Try refreshing.'));
        this.loadingSchemes.set(false);
      },
    });
  }

  // ---- Form actions --------------------------------------------------------

  openAdd(): void {
    this.editingSlug.set('');
    this.form.set({ ...BLANK_FORM });
    this.formError.set('');
    this.formSuccess.set('');
    this.formOpen.set(true);
  }

  openEdit(sc: Scheme): void {
    // Determine if sector is in the existing list or custom
    const knownSectors = this.sectors();
    const inList = knownSectors.includes(sc.sector);
    this.editingSlug.set(sc.slug);
    this.form.set({
      name: sc.name,
      departmentSlug: sc.departmentSlug,
      sector: inList ? sc.sector : '__custom__',
      sectorCustom: inList ? '' : sc.sector,
      allocation: String(sc.allocation ?? 0),
      status: (sc.status as 'on-going' | 'new') || 'on-going',
      category: sc.category ?? '',
      description: sc.description ?? '',
    });
    this.formError.set('');
    this.formSuccess.set('');
    this.formOpen.set(true);
  }

  closeForm(): void {
    this.formOpen.set(false);
    this.formError.set('');
    this.formSuccess.set('');
  }

  updateFormField<K extends keyof SchemeFormState>(key: K, value: SchemeFormState[K]): void {
    this.form.update((f) => ({ ...f, [key]: value }));
  }

  saveForm(): void {
    if (this.formSaving()) return;
    this.formError.set('');
    this.formSuccess.set('');

    const f = this.form();
    const name = f.name.trim();
    if (!name) { this.formError.set(this.i18n.t('Name is required.')); return; }
    const allocation = parseFloat(f.allocation);
    if (isNaN(allocation) || allocation < 0) {
      this.formError.set(this.i18n.t('Allocation must be a non-negative number.'));
      return;
    }
    if (!f.departmentSlug) { this.formError.set(this.i18n.t('Department is required.')); return; }

    const sector = f.sector === '__custom__' ? f.sectorCustom.trim() : f.sector;

    const existing = this.schemes().find((scheme) => scheme.slug === this.editingSlug());
    const input: SchemeInput = {
      name,
      departmentSlug: f.departmentSlug,
      sector,
      allocation,
      status: f.status || 'on-going',
      category: f.category.trim(),
      description: f.description.trim(),
      geographyScope: existing?.geographyScope ?? 'statewide',
      districtSlugs: existing?.districtSlugs ?? [],
      amountType: (existing?.amountType as SchemeInput['amountType']) ?? 'annual_allocation',
      amountNote: existing?.amountNote ?? '',
      sourceUrl: existing?.sourceUrl || 'Finance Portal',
    };

    const year = this.store.selectedYear();
    this.formSaving.set(true);

    const editing = this.editingSlug();
    const obs = editing
      ? this.schemeService.update(editing, input, year)
      : this.schemeService.create(input, year);

    obs.subscribe({
      next: (saved) => {
        this.formSaving.set(false);
        this.toast.success(editing ? this.i18n.t('Scheme updated.') : this.i18n.t('Scheme created.'));
        // Update list
        this.schemes.update((list) => {
          if (editing) {
            return list.map((s) => (s.slug === editing ? saved : s));
          } else {
            return [saved, ...list].sort((a, b) => (b.allocation ?? 0) - (a.allocation ?? 0));
          }
        });
        this.closeForm();
      },
      error: (err: unknown) => {
        const e = err as { error?: { error?: string }; message?: string };
        this.formError.set(e?.error?.error || e?.message || this.i18n.t('Could not save. Try again.'));
        this.formSaving.set(false);
      },
    });
  }

  // ---- Delete actions ------------------------------------------------------

  async askDelete(sc: Scheme): Promise<void> {
    const ok = await this.confirm.ask({
      title: this.i18n.t('Delete this scheme?'),
      message: sc.name,
      confirmLabel: this.i18n.t('Yes, delete'),
      destructive: true,
    });
    if (!ok) return;
    const year = this.store.selectedYear();
    this.schemeService.remove(sc.slug, year).subscribe({
      next: () => {
        this.schemes.update((list) => list.filter((s) => s.slug !== sc.slug));
        this.toast.success(this.i18n.t('Scheme deleted'));
      },
      error: (err: unknown) => {
        const e = err as { error?: { error?: string }; message?: string };
        this.toast.error(e?.error?.error || e?.message || this.i18n.t('Could not delete. Try again.'));
      },
    });
  }

  // ---- Helpers -------------------------------------------------------------

  formatCr(v: number | null | undefined): string {
    return this.store.formatCr(v);
  }

  trackBySlug(_: number, sc: Scheme): string {
    return sc.slug;
  }

  departmentName(slug: string): string {
    return this.departments().find((d) => d.departmentSlug === slug)?.departmentName ?? slug;
  }
}
