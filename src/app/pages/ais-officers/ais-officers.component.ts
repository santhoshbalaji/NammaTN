import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  LucidePlus, LucideFileSearch,
  LucidePencil, LucideTrash2, LucideCheck, LucideBuilding, LucideMapPin, LucideMail, LucidePhone,
  provideLucideIcons
} from '@lucide/angular';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmSpinner } from '@spartan-ng/helm/spinner';
import {
  AIS_LEVELS,
  AIS_SERVICES,
  AIS_SERVICE_NAMES,
  AIS_STATUSES,
  AISOfficer,
  AISOfficerInput,
  AISService
} from '../../core/ais-officers/ais-officer.models';
import { AISOfficerService } from '../../core/ais-officers/ais-officer.service';
import { AuthService } from '../../core/auth/auth.service';
import { OfficialService } from '../../core/official/official.service';
import { AsyncComponent, AsyncState } from '../../ui/async.component';
import { ConfirmService } from '../../ui/confirm.service';
import { DialogComponent } from '../../ui/dialog.component';
import { DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent } from '../../ui/directory-page.component';
import { injectDirectoryI18n } from '../../ui/directory/directory.i18n';
import { DisplayCasePipe } from '../../ui/display-text';
import { FilterChipOption, FilterChipsComponent } from '../../ui/filter-chips.component';
import { FilterTagComponent } from '../../ui/filter-tag.component';
import { InputDirective } from '../../ui/input.directive';
import { ListCardComponent } from '../../ui/list-card.component';
import { matchesQuery, pageSlice, urlListState } from '../../ui/list-query';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PagerComponent } from '../../ui/pager.component';
import { SelectDirective } from '../../ui/select.directive';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { ToastService } from '../../ui/toast.service';

type ServiceFilter = 'All' | AISService;

/**
 * IAS · IPS · IFS officers (Government hub tab), on the directory pattern.
 * 343 records, paged like /issues (24 a page): page, page size, search and service filter live in the
 * URL (?service=IPS&q=…&page=2); search/filter run over every officer first.
 * Admin / HR-management officials also get add / edit (dialog) and delete
 * (ConfirmService).
 */
@Component({
  selector: 'app-ais-officers',
  imports: [FormsModule, HlmBadge, HlmButton, HlmSpinner, InputDirective, SelectDirective, DisplayCasePipe,
    AsyncComponent, DialogComponent, DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent,
    FilterChipsComponent, FilterTagComponent, ListCardComponent, NoticeComponent, PageHeaderComponent, PagerComponent, StatTileComponent,
    LucidePlus, LucidePencil, LucideTrash2, LucideCheck, LucideBuilding, LucideMapPin, LucideMail, LucidePhone],
  providers: [provideLucideIcons(LucideFileSearch)],
  templateUrl: './ais-officers.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './ais-officers.component.css'
})
export class AisOfficersComponent implements OnInit {
  readonly i18n = injectDirectoryI18n();
  private readonly service = inject(AISOfficerService);
  private readonly auth = inject(AuthService);
  private readonly officialApi = inject(OfficialService);
  private readonly confirm = inject(ConfirmService);
  private readonly toast = inject(ToastService);

  readonly isAdmin = computed(() => this.auth.hasRole('admin'));
  /** H2 (docs/nrd-hrm-departmental-portals.md §6.2, G10): the backend write guard
   *  now also admits a live hr-management assignment, so this page's maintenance
   *  controls (add / edit / delete) mirror that — admin OR hr-management official;
   *  everyone else gets a read-only roster. */
  readonly hasHRManagementAssignment = signal(false);
  readonly canManage = computed(() => this.isAdmin() || this.hasHRManagementAssignment());

  loading = signal(true);
  error = signal('');
  officers = signal<AISOfficer[]>([]);

  /** Search, service filter, page and page size — all in the URL. */
  readonly list = urlListState({ q: '', service: '' }, { pageSize: 24, pageSizes: [24, 48, 96] });

  // Add / edit modal state.
  showForm = signal(false);
  editingId = signal<number | null>(null);
  saving = signal(false);
  formError = signal('');
  draft: AISOfficerInput = this.emptyDraft();

  readonly serviceFilters: ServiceFilter[] = ['All', ...AIS_SERVICES];
  readonly services = AIS_SERVICES;
  readonly serviceNames = AIS_SERVICE_NAMES;
  readonly statuses = AIS_STATUSES;
  readonly levels = AIS_LEVELS;

  total = computed(() => this.officers().length);
  iasCount = computed(() => this.countService('IAS'));
  ipsCount = computed(() => this.countService('IPS'));
  ifsCount = computed(() => this.countService('IFS'));

  readonly serviceOptions = computed<FilterChipOption[]>(() => this.serviceFilters.map((svc) => ({
    value: svc,
    label: svc === 'All' ? this.i18n.t('All') : svc,
    count: svc === 'All' ? this.total() : this.countService(svc),
  })));

  /** Every officer matching the search + service filter (the whole roster, not a page). */
  filtered = computed(() => {
    const q = this.list.get('q');
    const svc = this.list.get('service');
    return this.officers().filter((o) =>
      (!svc || o.service === svc) &&
      matchesQuery(q, o.name, o.designation, o.currentPosting, o.nameLocal, o.batchYear ? String(o.batchYear) : ''));
  });
  /** The current page of `filtered`. */
  readonly view = computed(() => pageSlice(this.filtered(), this.list.page(), this.list.pageSize()));
  readonly state = computed<AsyncState>(() =>
    this.loading() ? 'loading' : this.error() ? 'error' : this.filtered().length ? 'ready' : 'empty');

  ngOnInit(): void {
    this.load();
    // Only signed-in officials can hold an hr-management assignment — skip the
    // call entirely for anonymous citizens browsing the public roster.
    if (this.auth.isAuthenticated() && !this.isAdmin()) {
      this.officialApi.myAssignments().subscribe({
        next: (r) => {
          const assignments = r.assignments ?? [];
          this.hasHRManagementAssignment.set(assignments.some((a) => a.departmentSlug === 'hr-management'));
        },
        error: () => {},
      });
    }
  }

  reload(): void {
    this.load();
  }

  private load(): void {
    this.loading.set(true);
    this.service.list().subscribe({
      next: (officers) => {
        this.officers.set(officers);
        this.error.set('');
        this.loading.set(false);
      },
      error: () => {
        this.error.set(this.i18n.t('Could not load AIS officers. Please try again.'));
        this.loading.set(false);
      }
    });
  }

  private countService(svc: AISService): number {
    return this.officers().filter((o) => o.service === svc).length;
  }

  selectService(svc: string): void {
    this.list.setFilters({ service: svc === 'All' ? '' : svc });
  }

  /** Pager → URL (?page=n), then bring the list head back into view. */
  go(page: number): void {
    this.list.go(page);
    if (typeof document !== 'undefined') document.getElementById('officers-list-head')?.scrollIntoView?.({ block: 'start' });
  }

  // ---- Add / edit ----

  private emptyDraft(): AISOfficerInput {
    return {
      name: '',
      nameLocal: '',
      service: 'IAS',
      batchYear: undefined,
      cadre: 'Tamil Nadu',
      designation: '',
      currentPosting: '',
      level: '',
      homeState: '',
      phone: '',
      email: '',
      photoUrl: '',
      status: 'Active',
      sortOrder: 0
    };
  }

  openCreate(): void {
    this.editingId.set(null);
    this.draft = this.emptyDraft();
    this.formError.set('');
    this.showForm.set(true);
  }

  openEdit(o: AISOfficer): void {
    this.editingId.set(o.id);
    this.draft = {
      name: o.name,
      nameLocal: o.nameLocal ?? '',
      service: o.service,
      batchYear: o.batchYear,
      cadre: o.cadre ?? 'Tamil Nadu',
      designation: o.designation ?? '',
      currentPosting: o.currentPosting ?? '',
      level: o.level ?? '',
      homeState: o.homeState ?? '',
      phone: o.phone ?? '',
      email: o.email ?? '',
      photoUrl: o.photoUrl ?? '',
      status: o.status ?? 'Active',
      sortOrder: o.sortOrder ?? 0
    };
    this.formError.set('');
    this.showForm.set(true);
  }

  closeForm(): void {
    if (this.saving()) return;
    this.showForm.set(false);
  }

  save(): void {
    const name = (this.draft.name ?? '').trim();
    if (!name) {
      this.formError.set(this.i18n.t('Name is required.'));
      return;
    }
    if (!this.draft.service) {
      this.formError.set(this.i18n.t('Service is required.'));
      return;
    }
    this.saving.set(true);
    this.formError.set('');

    const id = this.editingId();
    const request$ = id == null ? this.service.create(this.draft) : this.service.update(id, this.draft);

    request$.subscribe({
      next: (saved) => {
        this.saving.set(false);
        this.showForm.set(false);
        this.upsertLocal(saved);
        this.toast.success(`${id == null ? this.i18n.t('Added') : this.i18n.t('Updated')} ${saved.name}.`);
      },
      error: (err) => {
        this.saving.set(false);
        this.formError.set(err?.error?.error || this.i18n.t('Could not save. Please check the details and try again.'));
      }
    });
  }

  /** Merge a saved officer into the local list (re-sorted), avoiding a full reload. */
  private upsertLocal(saved: AISOfficer): void {
    const next = this.officers().filter((o) => o.id !== saved.id);
    next.push(saved);
    next.sort((a, b) => a.sortOrder - b.sortOrder || a.service.localeCompare(b.service) || a.name.localeCompare(b.name));
    this.officers.set(next);
  }

  // ---- Delete ----

  async confirmDelete(o: AISOfficer): Promise<void> {
    const ok = await this.confirm.ask({
      title: this.i18n.t('Remove officer?'),
      message: `${this.i18n.t('This permanently removes')} ${o.name} (${o.service}) ${this.i18n.t('from the roster and clears any post mappings to this officer.')}`,
      confirmLabel: this.i18n.t('Remove'),
      destructive: true,
    });
    if (!ok) return;
    this.service.delete(o.id).subscribe({
      next: () => {
        this.officers.set(this.officers().filter((x) => x.id !== o.id));
        this.toast.success(`${this.i18n.t('Removed')} ${o.name}.`);
      },
      error: () => this.toast.error(this.i18n.t('Could not delete the officer. Please try again.')),
    });
  }

  // ---- Presentation helpers ----

  initials(name: string): string {
    const cleaned = name.replace(/\b(Dr\.?|Thiru\.?|Tmt\.?|Selvi\.?|Mr\.?|Ms\.?)\b/gi, '').trim();
    const parts = cleaned.split(/[\s.]+/).filter(Boolean);
    if (!parts.length) return '?';
    const letters = parts.length > 1 ? parts[0][0] + parts[parts.length - 1][0] : parts[0].slice(0, 2);
    return letters.toUpperCase();
  }

  /** Posting status → helm badge tone (Active green, deputation amber, retired neutral). */
  statusVariant(status: string): BadgeVariants['variant'] {
    switch (status) {
      case 'Active':
        return 'resolved';
      case 'On Deputation':
        return 'pending';
      case 'Retired':
        return 'secondary';
      default:
        return 'outline';
    }
  }
}
