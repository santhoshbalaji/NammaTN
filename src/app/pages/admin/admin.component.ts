import { DatePipe } from '@angular/common';
import { ChangeDetectorRef, Component, computed, inject, OnInit, signal, ChangeDetectionStrategy } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { HttpClient } from '@angular/common/http';
import { map, Observable } from 'rxjs';
import {
  LucideDynamicIcon,
  LucideDatabase, LucideUsers, LucideSearch,
  LucidePlay, LucideTrash2, LucideKey, LucideGlobe, LucideUserCog,
  LucideCrown, LucideNetwork, LucideMap, LucideIdCard, LucideMegaphone, LucideFlag, LucideShield,
  LucideShieldOff, LucidePlus, LucidePencil, LucideX, LucideChevronDown, LucideChevronUp,
  LucideEyeOff, LucideZap, LucideFactory,
  type LucideIcon,
} from '@lucide/angular';
import { HlmAvatar, HlmAvatarFallback, HlmAvatarImage } from '@spartan-ng/helm/avatar';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmCheckbox } from '@spartan-ng/helm/checkbox';
import { HlmDropdownMenuImports } from '@spartan-ng/helm/dropdown-menu';
import { HlmLabel } from '@spartan-ng/helm/label';
import { HlmSpinner } from '@spartan-ng/helm/spinner';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { ComboboxComponent, ComboboxOption } from '../../ui/combobox.component';
import { ConfirmService } from '../../ui/confirm.service';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { EmptyStateComponent } from '../../ui/empty-state.component';
import { InputDirective } from '../../ui/input.directive';
import { ListCardComponent } from '../../ui/list-card.component';
import { matchesQuery, pageSlice, urlListState } from '../../ui/list-query';
import { NoticeComponent, type NoticeTone } from '../../ui/notice.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PagerComponent } from '../../ui/pager.component';
import { SelectDirective } from '../../ui/select.directive';
import { ToastService } from '../../ui/toast.service';
import { environment } from '../../../environments/environment';
import { User } from '../../core/auth/auth.models';
import { IssueService } from '../../core/issues/issue.service';
import { AdminCategoryRequest, CategoryField, IssueCategory, IssueSeverity } from '../../core/issues/issue.models';
import { GovernmentService } from '../../core/government/government.service';
import { DirectoryService } from '../../core/directory/directory.service';
import { TngisService } from '../../core/tngis/tngis.service';
import { AISOfficerService } from '../../core/ais-officers/ais-officer.service';
import { ElectionsService } from '../../core/elections/elections.service';
import { PoliceService } from '../../core/police/police.service';
import { AssignPoliceOfficerRequest, PoliceAssignment, PoliceOfficerScope, PoliceStationRecord, PoliceUnit, PoliceWing } from '../../core/police/police.models';
import { OfficialService } from '../../core/official/official.service';
import { OfficialAssignment } from '../../core/official/official.models';
import { DepartmentService } from '../../core/departments/department.service';
import { Department } from '../../core/departments/department.models';
import { RepresentativeService } from '../../core/representative/representative.service';
import { RepAssignment, PCOption } from '../../core/representative/representative.models';
import { ProfileService } from '../../core/profile/profile.service';
import { AssemblyConstituency } from '../../core/profile/profile.models';
import { JurisdictionService } from '../../core/jurisdiction/jurisdiction.service';
import { District } from '../../core/jurisdiction/jurisdiction.models';
import { ModerationService, FlaggedItem, FlagAction, FlagTargetType } from '../../core/moderation/moderation.service';
import { injectAdminI18n } from './admin.i18n';

import { AdminNavComponent, CONSOLE_TABS, type ConsoleTab } from './admin-nav.component';

/** One maintenance/sync action surfaced in the admin "Data & Sync" panel. */
interface SyncTask {
  key: string;
  label: string;
  description: string;
  icon: LucideIcon;
  run: () => Observable<unknown>;
}

const emptyCategoryForm = (): AdminCategoryRequest => ({
  name: '', nameLocal: '', description: '', departmentSlug: '', icon: '',
  defaultSeverity: 'medium', displayOrder: 0, confidential: false, active: true, fields: []
});

/** An error body's message, if the API sent one. */
const apiError = (e: unknown): string => {
  const body = (e as { error?: { error?: unknown } } | null)?.error;
  return typeof body?.error === 'string' ? body.error : '';
};

const USER_PAGE_SIZES = [15, 30, 60] as const;
const LIST_PAGE_SIZES = [20, 50, 100] as const;

@Component({
  selector: 'app-admin',
  imports: [FormsModule, RouterLink, DatePipe, LucideDynamicIcon,
    DashboardPageComponent, PageHeaderComponent, AdminNavComponent, AsyncComponent, DataTableComponent, DataTableCellDirective,
    ListCardComponent, EmptyStateComponent, NoticeComponent, PagerComponent, ComboboxComponent, InputDirective, SelectDirective,
    HlmButton, HlmBadge, HlmCard, HlmLabel, HlmCheckbox, HlmSpinner, HlmAvatar, HlmAvatarImage, HlmAvatarFallback, HlmDropdownMenuImports,
    LucideSearch, LucidePlay, LucideTrash2, LucideKey, LucideGlobe, LucideUserCog,
    LucideCrown, LucideShield, LucideShieldOff, LucidePlus, LucidePencil, LucideX,
    LucideChevronDown, LucideChevronUp, LucideEyeOff],
  changeDetection: ChangeDetectionStrategy.Eager,
  templateUrl: './admin.component.html',
  styleUrl: './admin.component.css'
})
export class AdminComponent implements OnInit {
  readonly i18n = injectAdminI18n();
  private readonly http = inject(HttpClient);
  private readonly issueService = inject(IssueService);
  private readonly government = inject(GovernmentService);
  private readonly directory = inject(DirectoryService);
  private readonly tngis = inject(TngisService);
  private readonly ais = inject(AISOfficerService);
  private readonly elections = inject(ElectionsService);
  private readonly police = inject(PoliceService);
  private readonly officialApi = inject(OfficialService);
  private readonly departmentApi = inject(DepartmentService);
  private readonly jurisdictionApi = inject(JurisdictionService);
  private readonly cdr = inject(ChangeDetectorRef);
  private readonly repApi = inject(RepresentativeService);
  private readonly profileApi = inject(ProfileService);
  private readonly moderation = inject(ModerationService);
  private readonly confirm = inject(ConfirmService);
  private readonly toast = inject(ToastService);
  private readonly route = inject(ActivatedRoute);

  users = signal<User[]>([]);
  usersLoading = signal(true);
  error = signal('');

  // ── Flagged content (UGC moderation queue) ──
  flags = signal<FlaggedItem[]>([]);
  flagsLoading = signal(false);
  flagError = signal('');
  /** `${targetType}:${targetId}` currently being actioned, to disable its row. */
  flagActioning = signal<string | null>(null);

  /** Which admin sub-page is showing: `?tab=` (default: the Users console). Deep-linkable. */
  readonly activeTab = toSignal(
    this.route.queryParamMap.pipe(map((qp) => this.parseTab(qp.get('tab')))),
    { initialValue: this.parseTab(this.route.snapshot.queryParamMap.get('tab')) }
  );

  private parseTab(t: string | null): ConsoleTab {
    return (CONSOLE_TABS as readonly string[]).includes(t ?? '') ? (t as ConsoleTab) : 'users';
  }

  // URL-backed list state (search + page). Each list has its own page keys.
  readonly userPageSizes = USER_PAGE_SIZES;
  readonly listPageSizes = LIST_PAGE_SIZES;
  readonly userList = urlListState({ q: '' }, { pageSize: USER_PAGE_SIZES[0], pageSizes: USER_PAGE_SIZES });
  readonly flagList = urlListState({}, { pageSize: LIST_PAGE_SIZES[0], pageSizes: LIST_PAGE_SIZES, pageKey: 'fpage', sizeKey: 'fsize' });
  readonly officialList = urlListState({}, { pageSize: LIST_PAGE_SIZES[0], pageSizes: LIST_PAGE_SIZES, pageKey: 'opage', sizeKey: 'osize' });
  readonly repList = urlListState({}, { pageSize: LIST_PAGE_SIZES[0], pageSizes: LIST_PAGE_SIZES, pageKey: 'rpage', sizeKey: 'rsize' });
  readonly policeList = urlListState({}, { pageSize: LIST_PAGE_SIZES[0], pageSizes: LIST_PAGE_SIZES, pageKey: 'ppage', sizeKey: 'psize' });

  // Government-official assignment management.
  officials = signal<OfficialAssignment[]>([]);
  departments = signal<Department[]>([]);
  adminDistricts = signal<District[]>([]);
  promoteError = signal('');
  promoting = signal(false);
  promoteUserId = '';
  promoteDept = '';
  promoteLevel: 'lead' | 'staff' = 'staff';
  promoteDistrict: number | null = null;
  // Optional ward / local-body scope for the assignment ("responsible official"
  // for that ULB or ward). Server-searched options feed the combobox; the id is
  // set only when an option is picked (free text alone never scopes).
  promoteLocalBodyId: number | null = null;
  promoteLocalBodyText = '';
  localBodyOptions = signal<ComboboxOption[]>([]);
  private localBodyIdByLabel = new Map<string, number>();

  onLocalBodyQuery(q: string): void {
    this.promoteLocalBodyText = q;
    if (this.promoteLocalBodyId !== null && !this.localBodyIdByLabel.has(q)) {
      this.promoteLocalBodyId = null; // text edited away from the picked option
    }
    const term = q.trim();
    if (term.length < 2) {
      this.localBodyOptions.set([]);
      return;
    }
    this.jurisdictionApi.localBodies(term).subscribe({
      next: (hits) => {
        this.localBodyIdByLabel = new Map(hits.map((h) => [h.label, h.id]));
        this.localBodyOptions.set(
          hits.map((h) => ({ value: h.label, hint: h.kind === 'ward' ? this.i18n.t('Ward') : this.i18n.t('Local body') }))
        );
        this.cdr.markForCheck();
      },
      error: () => this.localBodyOptions.set([])
    });
  }

  onLocalBodyPicked(o: ComboboxOption): void {
    this.promoteLocalBodyText = o.value;
    this.promoteLocalBodyId = this.localBodyIdByLabel.get(o.value) ?? null;
  }

  // Elected-representative (MLA/MP) assignment management.
  reps = signal<RepAssignment[]>([]);
  allACs = signal<AssemblyConstituency[]>([]);
  allPCs = signal<PCOption[]>([]);
  repError = signal('');
  repAssigning = signal(false);
  repUserId = '';
  repKind: 'mla' | 'mp' = 'mla';
  repAcId: number | null = null;
  repPcId: number | null = null;

  // Police officer role assignment management.
  policeOfficerAssignments = signal<PoliceAssignment[]>([]);
  policeStations = signal<PoliceStationRecord[]>([]);
  policeUnits = signal<PoliceUnit[]>([]);
  policeWings = signal<PoliceWing[]>([]);
  policeError = signal('');
  policeAssigning = signal(false);
  policeUserId = '';
  policeScope: PoliceOfficerScope = 'station';
  policeStationId: number | null = null;
  policeUnitId: number | null = null;
  policeWingSlug = '';
  policeRankLabel = '';
  policeDisplayLabel = '';

  /** Key of the currently-running task (null when idle) — disables the others. */
  runningKey = signal<string | null>(null);
  taskResults = signal<Record<string, { message: string; tone: NoticeTone }>>({});

  /** Whole user list filtered by the search box (`?q=`); the table pages it. */
  filteredUsers = computed(() => {
    const q = this.userList.get('q');
    return this.users().filter((u) => matchesQuery(q, u.email, u.displayName));
  });

  readonly usersState = computed<AsyncState>(() =>
    this.usersLoading() ? 'loading' : this.error() ? 'error' : this.users().length ? 'ready' : 'empty');

  readonly userKey = (u: User) => u.id;
  readonly userColumns = computed<DataTableColumn<User>[]>(() => [
    { key: 'user', header: this.i18n.t('User'), sortable: true, value: (u) => u.displayName || u.email },
    { key: 'provider', header: this.i18n.t('Sign-in'), value: (u) => u.authProvider ?? '' },
    { key: 'roles', header: this.i18n.t('Roles'), value: (u) => this.staffRoles(u).join(', ') },
    { key: 'joined', header: this.i18n.t('Joined'), sortable: true, value: (u) => u.createdAt ?? '' },
    { key: 'actions', header: this.i18n.t('Actions'), align: 'end', value: () => '' },
  ]);

  readonly flagView = computed(() => pageSlice(this.flags(), this.flagList.page(), this.flagList.pageSize()));
  readonly officialView = computed(() => pageSlice(this.officials(), this.officialList.page(), this.officialList.pageSize()));
  readonly repView = computed(() => pageSlice(this.reps(), this.repList.page(), this.repList.pageSize()));
  readonly policeView = computed(() => pageSlice(this.policeOfficerAssignments(), this.policeList.page(), this.policeList.pageSize()));

  readonly flagsState = computed<AsyncState>(() =>
    this.flagsLoading() ? 'loading' : this.flagError() && !this.flags().length ? 'error' : this.flags().length ? 'ready' : 'empty');

  /** A user's roles minus the base `user` role every account has (shown as "Citizen" when alone). */
  staffRoles(u: User): string[] {
    return (u.roles ?? []).filter((r) => r !== 'user');
  }

  /** Translated label for a role code (unknown codes show as-is). */
  roleLabel(role: string): string {
    const m: Record<string, string> = {
      admin: 'Admin', crime_insights: 'Crime Insights', cm_dashboard: 'CM Dashboard', official: 'Official',
      police_officer: 'Police officer', police: 'Police', representative: 'Representative',
      hospital_manager: 'Hospital manager', health_dept: 'Health department', health_district: 'District health officer',
      finance: 'Finance', energy: 'Energy',
    };
    return m[role] ? this.i18n.t(m[role]) : role;
  }

  severityLabel(s: string): string {
    const m: Record<string, string> = { low: 'Low', medium: 'Medium', high: 'High', critical: 'Critical' };
    return m[s] ? this.i18n.t(m[s]) : s;
  }

  // Every external-data sync lives here now, so the citizen-facing reference pages
  // stay read-only. Each calls the same service the pages used to call inline.
  readonly syncTasks: SyncTask[] = [
    {
      key: 'ministers',
      label: this.i18n.t('Sync ministers'),
      description: this.i18n.t('Cabinet ministers & portfolios from Wikipedia.'),
      icon: LucideCrown,
      run: () => this.government.syncFromWikipedia()
    },
    {
      key: 'directory',
      label: this.i18n.t('Sync government directory'),
      description: this.i18n.t('Constitutional heads, secretaries, department heads & district collectors from tn.gov.in.'),
      icon: LucideNetwork,
      run: () => this.directory.syncAll()
    },
    {
      key: 'revenue',
      label: this.i18n.t('Sync revenue officials'),
      description: this.i18n.t('District Collectors and Sub-Collectors / RDOs from official sites.'),
      icon: LucideUsers,
      run: () => this.directory.syncRevenueOfficials()
    },
    {
      key: 'tngis',
      label: this.i18n.t('Sync TNGIS boundaries'),
      description: this.i18n.t('District & taluk boundaries, assembly constituency boundaries, and office coordinates from TNGIS.'),
      icon: LucideMap,
      run: () => this.tngis.sync()
    },
    {
      key: 'tngisVillages',
      label: this.i18n.t('Sync village boundaries'),
      description: this.i18n.t('Revenue-village boundary polygons for all 38 districts from TNGIS. Takes ~10 minutes — needed for GPS village detection.'),
      icon: LucideMap,
      run: () => this.tngis.syncAllVillages()
    },
    {
      key: 'reconcile',
      label: this.i18n.t('Reconcile AIS roster'),
      description: this.i18n.t('Pull officers shown across Departments & Revenue into the AIS roster and link them to posts.'),
      icon: LucideIdCard,
      run: () => this.ais.reconcile()
    },
    {
      key: 'mlas',
      label: this.i18n.t('Sync MLAs'),
      description: this.i18n.t('Assembly-constituency winners (MLAs) from the latest TN election results on Wikipedia.'),
      icon: LucideMegaphone,
      run: () => this.elections.syncMlasFromWikipedia()
    },
    {
      key: 'mps',
      label: this.i18n.t('Sync MPs'),
      description: this.i18n.t('Lok Sabha (parliamentary) winners for Tamil Nadu from the latest general-election results on Wikipedia.'),
      icon: LucideFlag,
      run: () => this.elections.syncMpsFromWikipedia()
    },
    {
      key: 'police',
      label: this.i18n.t('Sync Tamil Nadu Police'),
      description: this.i18n.t('Full police sync: offices + officers from police.tn.gov.in, stations from OpenStreetMap, then reconciles officers to their station and folds IPS into the AIS roster.'),
      icon: LucideShield,
      run: () => this.police.syncAll()
    },
    {
      key: 'substations',
      label: this.i18n.t('Sync power substations'),
      description: this.i18n.t('~1,900 Tamil Nadu power substations from the TNGIS tn_substation layer — name, voltage, capacity, transformers, feeders and circle; district/taluk resolved by spatial join. Idempotent — safe to re-run to refresh. Substations missing upstream are marked inactive (citizen reports are kept).'),
      icon: LucideZap,
      run: () => this.http.post(`${environment.apiUrl}/tngis/sync/substations`, {})
    },
    {
      key: 'substations-offline',
      label: this.i18n.t('Import substations (offline snapshot)'),
      description: this.i18n.t('Import the ~1,900 Tamil Nadu substations from the bundled snapshot — no call to the TNGIS server. Use this when the live “Sync power substations” fails because the server cannot reach TNGIS (e.g. a firewalled host). Same registry as the live sync (idempotent); district/taluk resolved by spatial join. Refresh the snapshot with cmd/gensubsnapshot from a host that can reach TNGIS.'),
      icon: LucideDatabase,
      run: () => this.http.post(`${environment.apiUrl}/admin/import/substations`, {})
    },
    {
      key: 'generation',
      label: this.i18n.t('Import CEA power stations'),
      description: this.i18n.t('Import the CEA (Central Electricity Authority) station-wise list of Tamil Nadu power stations — name, fuel, operator, nameplate capacity and commissioned year — as the authoritative generation register. Uses the bundled CEA dataset, or a live CSV export when CEA_STATIONS_URL is configured; district/taluk resolved by spatial join. Supersedes the curated seed (no duplicates); stations added by officials in the portal are left untouched. Note: CEA reports wind & solar as state aggregates, not per-farm.'),
      icon: LucideFactory,
      run: () => this.http.post(`${environment.apiUrl}/admin/import/cea-generation`, {})
    }
  ];

  deletingId = signal<string | null>(null);
  togglingAdminId = signal<string | null>(null);
  togglingCategoryId = signal<number | null>(null);

  // ── Category management ────────────────────────────────────────────────────
  adminCategories = signal<IssueCategory[]>([]);
  categoryError = signal('');
  categoriesLoading = signal(true);
  categoriesError = signal(false);
  readonly categoriesState = computed<AsyncState>(() =>
    this.categoriesLoading() ? 'loading' : this.categoriesError() ? 'error' : this.adminCategories().length ? 'ready' : 'empty');
  categorySaving = signal(false);
  categoryFormOpen = signal(false);
  editingCategoryId = signal<number | null>(null);
  categoryForm = signal<AdminCategoryRequest>(emptyCategoryForm());
  expandedCategoryId = signal<number | null>(null);

  readonly severityOptions: IssueSeverity[] = ['low', 'medium', 'high', 'critical'];
  readonly fieldTypes = ['text', 'textarea', 'number', 'select', 'tel', 'date', 'checkbox'] as const;

  ngOnInit(): void {
    this.loadUsers();
    this.loadOfficials();
    this.departmentApi.catalog().subscribe({ next: (d) => this.departments.set(d), error: () => {} });
    this.jurisdictionApi.districts().subscribe({ next: (d) => this.adminDistricts.set(d), error: () => {} });
    // Representative assignment data.
    this.loadReps();
    this.profileApi.allAssemblyConstituencies().subscribe({ next: (a) => this.allACs.set(a), error: () => {} });
    this.repApi.allPCs().subscribe({ next: (p) => this.allPCs.set(p), error: () => {} });
    this.loadAdminCategories();
    // Police officer assignment data.
    this.loadPoliceOfficerAssignments();
    this.police.stations({ limit: 500 }).subscribe({ next: (s) => this.policeStations.set(s), error: () => {} });
    this.police.list().subscribe({ next: (u) => this.policeUnits.set(u), error: () => {} });
    this.police.wings().subscribe({ next: (w) => this.policeWings.set(w), error: () => {} });
    this.loadFlags();
  }

  loadUsers(): void {
    this.usersLoading.set(true);
    this.error.set('');
    this.http.get<User[]>(`${environment.apiUrl}/users`).subscribe({
      next: (users) => { this.users.set(users); this.usersLoading.set(false); },
      error: (err) => { this.error.set(apiError(err) || this.i18n.t('Could not load users')); this.usersLoading.set(false); }
    });
  }

  // ── Flagged content (UGC moderation) ──

  loadFlags(): void {
    this.flagsLoading.set(true);
    this.flagError.set('');
    this.moderation.adminListFlags().subscribe({
      next: (r) => { this.flags.set(r?.items ?? []); this.flagsLoading.set(false); },
      error: (e) => { this.flagError.set(apiError(e) || this.i18n.t('Could not load flagged content')); this.flagsLoading.set(false); }
    });
  }

  flagKey(it: FlaggedItem): string { return `${it.targetType}:${it.targetId}`; }

  /** Human label for a flagged content type. */
  flagTypeLabel(t: FlagTargetType): string {
    switch (t) {
      case 'issue': return this.i18n.t('Report');
      case 'proposal': return this.i18n.t('Petition');
      case 'x_post': return this.i18n.t('X post');
      case 'x_response': return this.i18n.t('X reply');
      default: return this.i18n.t('Comment');
    }
  }

  /** Human label for a report reason code. */
  reasonLabel(r: string): string {
    const m: Record<string, string> = {
      spam: 'Spam', harassment: 'Harassment', hate_or_abuse: 'Hate / abuse',
      misinformation: 'Misinformation', personal_info: 'Private info', other: 'Other'
    };
    return m[r] ? this.i18n.t(m[r]) : r;
  }

  async actOnFlag(it: FlaggedItem, action: FlagAction): Promise<void> {
    const what = it.title || `#${it.targetId}`;
    const ask =
      action === 'remove'
        ? { title: this.i18n.t('Remove this content permanently?'), message: `${what} — ${this.i18n.t('This cannot be undone.')}`, confirmLabel: this.i18n.t('Remove'), destructive: true }
        : action === 'hide'
          ? { title: this.i18n.t('Hide this content from public view?'), message: `${what} — ${this.i18n.t(it.targetType === 'proposal' ? 'It stays in the system but citizens won\'t see it. The author will be told.' : "It stays in the system but citizens won't see it.")}`, confirmLabel: this.i18n.t('Hide') }
          : { title: this.i18n.t('Dismiss the flags?'), message: `${what} — ${this.i18n.t('The content stays visible and leaves the queue.')}`, confirmLabel: this.i18n.t('Dismiss') };
    if (!(await this.confirm.ask(ask))) return;
    const key = this.flagKey(it);
    this.flagActioning.set(key);
    this.flagError.set('');
    this.moderation.adminActOnFlag({ targetType: it.targetType, targetId: it.targetId, action }).subscribe({
      next: () => {
        // Item is resolved either way — drop it from the open queue.
        this.flags.update((list) => list.filter((f) => this.flagKey(f) !== key));
        this.flagActioning.set(null);
        this.toast.success(
          action === 'remove' ? this.i18n.t('Content removed') : action === 'hide' ? this.i18n.t('Content hidden') : this.i18n.t('Flags dismissed'));
      },
      error: (e) => {
        this.flagActioning.set(null);
        this.toast.error(this.i18n.t('Action failed — please try again.'), { description: apiError(e) || undefined });
      }
    });
  }

  private loadOfficials(): void {
    this.officialApi.listAll().subscribe({ next: (a) => this.officials.set(a ?? []), error: () => {} });
  }

  private loadReps(): void {
    this.repApi.listAll().subscribe({ next: (a) => this.reps.set(a ?? []), error: () => {} });
  }

  /** Link the selected user to the constituency they represent (MLA or MP). */
  assignRep(): void {
    if (this.repAssigning() || !this.repUserId) {
      this.repError.set(this.i18n.t('Pick a user.'));
      return;
    }
    if (this.repKind === 'mla' && !this.repAcId) {
      this.repError.set(this.i18n.t('Pick an assembly constituency.'));
      return;
    }
    if (this.repKind === 'mp' && !this.repPcId) {
      this.repError.set(this.i18n.t('Pick a parliamentary constituency.'));
      return;
    }
    this.repAssigning.set(true);
    this.repError.set('');
    this.repApi
      .assign({
        userId: this.repUserId,
        kind: this.repKind,
        acId: this.repKind === 'mla' ? this.repAcId ?? undefined : undefined,
        pcId: this.repKind === 'mp' ? this.repPcId ?? undefined : undefined
      })
      .subscribe({
        next: () => {
          this.repAssigning.set(false);
          this.repUserId = '';
          this.repAcId = null;
          this.repPcId = null;
          this.loadReps();
          this.toast.success(this.i18n.t('Representative assigned'));
        },
        error: (e) => {
          this.repError.set(apiError(e) || this.i18n.t('Could not assign representative.'));
          this.repAssigning.set(false);
        }
      });
  }

  async revokeRep(a: RepAssignment): Promise<void> {
    const seat = `${a.kind === 'mla' ? this.i18n.t('MLA') : this.i18n.t('MP')} · ${a.kind === 'mla' ? a.acName : a.pcName}`;
    const ok = await this.confirm.ask({
      title: this.i18n.t('Revoke representative assignment?'),
      message: `${a.userName || a.userEmail} — ${seat}. ${this.i18n.t('They lose the constituency workspace and badged replies.')}`,
      confirmLabel: this.i18n.t('Revoke'), destructive: true,
    });
    if (!ok) return;
    this.repApi.revoke(a.id).subscribe({
      next: () => { this.loadReps(); this.toast.success(this.i18n.t('Assignment revoked')); },
      error: (e) => this.toast.error(this.i18n.t('Could not revoke.'), { description: apiError(e) || undefined })
    });
  }

  // ── Police officer assignment ──────────────────────────────────────────────

  private loadPoliceOfficerAssignments(): void {
    this.police.listOfficerAssignments().subscribe({ next: (a) => this.policeOfficerAssignments.set(a ?? []), error: () => {} });
  }

  /** Enrol the selected user as a police officer with the chosen scope. */
  assignPoliceOfficer(): void {
    if (this.policeAssigning() || !this.policeUserId) {
      this.policeError.set(this.i18n.t('Pick a user.'));
      return;
    }
    if (this.policeScope === 'station' && !this.policeStationId) {
      this.policeError.set(this.i18n.t('Pick a police station.'));
      return;
    }
    if (this.policeScope === 'unit' && !this.policeUnitId) {
      this.policeError.set(this.i18n.t('Pick a police unit.'));
      return;
    }
    if (this.policeScope === 'wing' && !this.policeWingSlug) {
      this.policeError.set(this.i18n.t('Pick a wing.'));
      return;
    }
    this.policeAssigning.set(true);
    this.policeError.set('');
    const req: AssignPoliceOfficerRequest = {
      userId: this.policeUserId,
      scope: this.policeScope,
      stationId: this.policeScope === 'station' ? (this.policeStationId ?? undefined) : undefined,
      unitId: this.policeScope === 'unit' ? (this.policeUnitId ?? undefined) : undefined,
      wingSlug: this.policeScope === 'wing' ? this.policeWingSlug : undefined,
      rankLabel: this.policeRankLabel || undefined,
      displayLabel: this.policeDisplayLabel || undefined,
    };
    this.police.assignOfficer(req).subscribe({
      next: (assignment) => {
        this.policeAssigning.set(false);
        this.policeUserId = '';
        this.policeScope = 'station';
        this.policeStationId = null;
        this.policeUnitId = null;
        this.policeWingSlug = '';
        this.policeRankLabel = '';
        this.policeDisplayLabel = '';
        this.policeOfficerAssignments.update((list) => [...list, assignment]);
        this.toast.success(this.i18n.t('Police officer enrolled'));
      },
      error: (e) => {
        this.policeError.set(apiError(e) || this.i18n.t('Could not assign police officer.'));
        this.policeAssigning.set(false);
      }
    });
  }

  async revokePoliceOfficer(a: PoliceAssignment): Promise<void> {
    const ok = await this.confirm.ask({
      title: this.i18n.t('Revoke police assignment?'),
      message: `${a.userName || a.userEmail} — ${this.policeScopeLabel(a)}. ${this.i18n.t('They can no longer post badged police replies.')}`,
      confirmLabel: this.i18n.t('Revoke'), destructive: true,
    });
    if (!ok) return;
    this.police.revokeOfficer(a.id).subscribe({
      next: () => {
        this.policeOfficerAssignments.update((list) => list.filter((x) => x.id !== a.id));
        this.toast.success(this.i18n.t('Assignment revoked'));
      },
      error: (e) => this.toast.error(this.i18n.t('Could not revoke.'), { description: apiError(e) || undefined })
    });
  }

  /** Human-readable scope + target label for a police assignment row. */
  policeScopeLabel(a: PoliceAssignment): string {
    switch (a.scope) {
      case 'station': return `${this.i18n.t('Station')} · ${a.stationName ?? a.stationId ?? '—'}`;
      case 'unit':    return `${this.i18n.t('Unit')} · ${a.unitName ?? a.unitId ?? '—'}`;
      case 'wing':    return `${this.i18n.t('Wing')} · ${a.wingSlug ?? '—'}`;
      case 'state':   return this.i18n.t('State-wide');
      default:        return a.scope;
    }
  }

  /** Promote the selected user to an official scoped to a department (+ district). */
  promoteOfficial(): void {
    if (this.promoting() || !this.promoteUserId || !this.promoteDept) {
      this.promoteError.set(this.i18n.t('Pick a user and a department.'));
      return;
    }
    this.promoting.set(true);
    this.promoteError.set('');
    this.officialApi
      .promote({
        userId: this.promoteUserId,
        departmentSlug: this.promoteDept,
        districtId: this.promoteDistrict ?? undefined,
        localBodyId: this.promoteLocalBodyId ?? undefined,
        roleLevel: this.promoteLevel
      })
      .subscribe({
        next: () => {
          this.promoting.set(false);
          this.promoteUserId = '';
          this.promoteDept = '';
          this.promoteDistrict = null;
          this.promoteLocalBodyId = null;
          this.promoteLocalBodyText = '';
          this.localBodyOptions.set([]);
          this.loadOfficials();
          this.toast.success(this.i18n.t('Official assigned'));
        },
        error: (e) => {
          this.promoteError.set(apiError(e) || this.i18n.t('Could not assign official.'));
          this.promoting.set(false);
        }
      });
  }

  async revokeOfficial(a: OfficialAssignment): Promise<void> {
    const ok = await this.confirm.ask({
      title: this.i18n.t('Revoke official assignment?'),
      message: `${a.userName || a.userEmail} — ${a.displayLabel}. ${this.i18n.t('They can no longer post badged official replies for this scope.')}`,
      confirmLabel: this.i18n.t('Revoke'), destructive: true,
    });
    if (!ok) return;
    this.officialApi.revoke(a.id).subscribe({
      next: () => { this.loadOfficials(); this.toast.success(this.i18n.t('Assignment revoked')); },
      error: (e) => this.toast.error(this.i18n.t('Could not revoke.'), { description: apiError(e) || undefined })
    });
  }

  /** Swap an updated user into the list. */
  private replaceUser(updated: User): void {
    this.users.update((list) => list.map((u) => (u.id === updated.id ? updated : u)));
  }

  /** Confirm, then call a role endpoint and swap the updated user in. */
  private async changeRole(
    user: User,
    ask: { title: string; message: string; confirmLabel: string; destructive?: boolean },
    req: () => Observable<User>,
    done: string,
    failed: string,
  ): Promise<void> {
    if (!(await this.confirm.ask(ask))) return;
    this.togglingAdminId.set(user.id);
    req().subscribe({
      next: (updated) => {
        this.replaceUser(updated);
        this.togglingAdminId.set(null);
        this.toast.success(done, { description: user.displayName || user.email });
      },
      error: (err) => {
        this.togglingAdminId.set(null);
        this.toast.error(failed, { description: apiError(err) || undefined });
      }
    });
  }

  grantAdmin(user: User): void {
    void this.changeRole(user, {
      title: this.i18n.t('Make this user an admin?'),
      message: `${user.displayName || user.email} — ${this.i18n.t('Admins can manage every account, role and data sync on the platform.')}`,
      confirmLabel: this.i18n.t('Make admin'),
    }, () => this.http.post<User>(`${environment.apiUrl}/users/${user.id}/admin-role`, {}),
    this.i18n.t('Admin role granted'), this.i18n.t('Could not grant admin role.'));
  }

  revokeAdmin(user: User): void {
    void this.changeRole(user, {
      title: this.i18n.t('Revoke admin role?'),
      message: `${user.displayName || user.email} — ${this.i18n.t('They lose access to the admin console.')}`,
      confirmLabel: this.i18n.t('Revoke admin'), destructive: true,
    }, () => this.http.delete<User>(`${environment.apiUrl}/users/${user.id}/admin-role`),
    this.i18n.t('Admin role revoked'), this.i18n.t('Could not revoke admin role.'));
  }

  /** Grant or revoke the `crime_insights` role (Crime & Safety Insights access). */
  toggleCrimeInsights(user: User): void {
    const has = !!user.roles?.includes('crime_insights');
    const url = `${environment.apiUrl}/users/${user.id}/roles/crime_insights`;
    void this.changeRole(user, {
      title: has ? this.i18n.t('Revoke Crime & Safety Insights access?') : this.i18n.t('Grant Crime & Safety Insights access?'),
      message: user.displayName || user.email,
      confirmLabel: has ? this.i18n.t('Revoke') : this.i18n.t('Grant'), destructive: has,
    }, () => (has ? this.http.delete<User>(url) : this.http.post<User>(url, {})),
    has ? this.i18n.t('Crime Insights access revoked') : this.i18n.t('Crime Insights access granted'),
    this.i18n.t('Could not update Crime Insights access.'));
  }

  /** Grant or revoke the `cm_dashboard` role (CM / ministers governance dashboard). */
  toggleCmDashboard(user: User): void {
    const has = !!user.roles?.includes('cm_dashboard');
    const url = `${environment.apiUrl}/users/${user.id}/roles/cm_dashboard`;
    void this.changeRole(user, {
      title: has ? this.i18n.t('Revoke CM Dashboard access?') : this.i18n.t('Grant CM Dashboard access?'),
      message: user.displayName || user.email,
      confirmLabel: has ? this.i18n.t('Revoke') : this.i18n.t('Grant'), destructive: has,
    }, () => (has ? this.http.delete<User>(url) : this.http.post<User>(url, {})),
    has ? this.i18n.t('CM Dashboard access revoked') : this.i18n.t('CM Dashboard access granted'),
    this.i18n.t('Could not update CM Dashboard access.'));
  }

  async deleteUser(user: User): Promise<void> {
    const ok = await this.confirm.ask({
      title: this.i18n.t('Delete this user?'),
      message: `${user.displayName || user.email} — ${this.i18n.t('This cannot be undone.')}`,
      confirmLabel: this.i18n.t('Delete user'), destructive: true,
    });
    if (!ok) return;
    this.deletingId.set(user.id);
    this.http.delete(`${environment.apiUrl}/users/${user.id}`).subscribe({
      next: () => {
        this.users.update((list) => list.filter((u) => u.id !== user.id));
        this.deletingId.set(null);
        this.toast.success(this.i18n.t('User deleted'), { description: user.displayName || user.email });
      },
      error: (err) => {
        this.deletingId.set(null);
        this.toast.error(this.i18n.t('Could not delete user.'), { description: apiError(err) || undefined });
      }
    });
  }

  // ── Category management methods ────────────────────────────────────────────

  loadAdminCategories(): void {
    this.categoriesLoading.set(true);
    this.categoriesError.set(false);
    this.issueService.adminListCategories().subscribe({
      next: (cats) => { this.adminCategories.set(cats); this.categoriesLoading.set(false); },
      error: () => { this.categoriesError.set(true); this.categoriesLoading.set(false); }
    });
  }

  patchCategory(patch: Partial<AdminCategoryRequest>): void {
    this.categoryForm.update((f) => ({ ...f, ...patch }));
  }

  /** Friendly department name for a slug, falling back to the raw slug. */
  departmentName(slug: string | undefined): string {
    if (!slug) return '';
    return this.departments().find(d => d.id === slug)?.name ?? slug;
  }

  /** Whether a department slug matches a known department in the catalog. */
  departmentExists(slug: string | undefined): boolean {
    return !!slug && this.departments().some(d => d.id === slug);
  }

  openNewCategory(): void {
    this.editingCategoryId.set(null);
    this.categoryForm.set(emptyCategoryForm());
    this.categoryError.set('');
    this.categoryFormOpen.set(true);
  }

  openEditCategory(cat: IssueCategory): void {
    this.editingCategoryId.set(cat.id);
    this.categoryForm.set({
      name: cat.name,
      nameLocal: cat.nameLocal ?? '',
      description: cat.description ?? '',
      departmentSlug: cat.departmentSlug ?? '',
      icon: cat.icon ?? '',
      defaultSeverity: cat.defaultSeverity,
      displayOrder: cat.displayOrder,
      confidential: cat.confidential ?? false,
      active: cat.active ?? true,
      fields: cat.fields ? cat.fields.map(f => ({ ...f, options: f.options ? [...f.options] : [] })) : []
    });
    this.categoryError.set('');
    this.categoryFormOpen.set(true);
  }

  closeCategoryForm(): void {
    this.categoryFormOpen.set(false);
    this.editingCategoryId.set(null);
    this.categoryForm.set(emptyCategoryForm());
    this.categoryError.set('');
  }

  saveCategory(): void {
    const form = this.categoryForm();
    if (!form.name.trim()) { this.categoryError.set(this.i18n.t('Name is required.')); return; }
    this.categorySaving.set(true);
    this.categoryError.set('');
    const id = this.editingCategoryId();
    const req = id
      ? this.issueService.adminUpdateCategory(id, form)
      : this.issueService.adminCreateCategory(form);
    req.subscribe({
      next: (cat) => {
        this.categorySaving.set(false);
        this.adminCategories.update(list =>
          id ? list.map(c => c.id === cat.id ? cat : c) : [...list, cat]
        );
        this.closeCategoryForm();
        this.toast.success(id ? this.i18n.t('Category saved') : this.i18n.t('Category created'), { description: cat.name });
      },
      error: (e) => {
        this.categorySaving.set(false);
        this.categoryError.set(apiError(e) || this.i18n.t('Could not save category.'));
      }
    });
  }

  toggleCategoryActive(cat: IssueCategory): void {
    const form: AdminCategoryRequest = {
      name: cat.name, nameLocal: cat.nameLocal ?? '', description: cat.description ?? '',
      departmentSlug: cat.departmentSlug ?? '', icon: cat.icon ?? '',
      defaultSeverity: cat.defaultSeverity, displayOrder: cat.displayOrder,
      confidential: cat.confidential ?? false, active: !cat.active,
      fields: cat.fields ?? []
    };
    this.togglingCategoryId.set(cat.id);
    this.issueService.adminUpdateCategory(cat.id, form).subscribe({
      next: (updated) => {
        this.adminCategories.update(list => list.map(c => c.id === updated.id ? updated : c));
        this.togglingCategoryId.set(null);
        this.toast.success(updated.active ? this.i18n.t('Category activated') : this.i18n.t('Category deactivated'), { description: updated.name });
      },
      error: (e) => {
        this.togglingCategoryId.set(null);
        this.toast.error(this.i18n.t('Could not update category.'), { description: apiError(e) || undefined });
      }
    });
  }

  toggleExpandCategory(id: number): void {
    this.expandedCategoryId.update(cur => cur === id ? null : id);
  }

  // Sub-field management on the form
  addField(): void {
    this.categoryForm.update(f => ({
      ...f,
      fields: [...f.fields, { key: '', label: '', type: 'text', required: false, options: [] }]
    }));
  }

  removeField(index: number): void {
    this.categoryForm.update(f => ({ ...f, fields: f.fields.filter((_, i) => i !== index) }));
  }

  updateField(index: number, patch: Partial<CategoryField>): void {
    this.categoryForm.update(f => ({
      ...f,
      fields: f.fields.map((field, i) => i === index ? { ...field, ...patch } : field)
    }));
  }

  fieldOptionsText(field: CategoryField): string {
    return (field.options ?? []).join('\n');
  }

  setFieldOptions(index: number, text: string): void {
    const options = text.split('\n').map(s => s.trim()).filter(Boolean);
    this.updateField(index, { options });
  }

  runSync(task: SyncTask): void {
    if (this.runningKey()) {
      return;
    }
    this.runningKey.set(task.key);
    this.setResult(task.key, '', 'muted');
    task.run().subscribe({
      next: (res) => {
        const r = this.summarize(res);
        this.setResult(task.key, r.message, r.warning ? 'warn' : 'resolved');
        this.runningKey.set(null);
      },
      error: (err: unknown) => {
        this.setResult(task.key, this.syncError(err), 'critical');
        this.runningKey.set(null);
      }
    });
  }

  resultFor(key: string): { message: string; tone: NoticeTone } | undefined {
    return this.taskResults()[key];
  }

  private setResult(key: string, message: string, tone: NoticeTone): void {
    this.taskResults.update((m) => ({ ...m, [key]: { message, tone } }));
  }

  initials(name: string, email: string): string {
    const src = name?.trim() || email;
    const parts = src.split(/\s+/);
    return parts.length >= 2
      ? (parts[0][0] + parts[1][0]).toUpperCase()
      : src.slice(0, 2).toUpperCase();
  }

  /**
   * Human-readable failure line for a sync. Surfaces the backend's actual error
   * (`{ error }` body) instead of a blanket message, and translates the common
   * connectivity failures — a timeout or an unreachable upstream — into plain
   * language so an operator can tell "the source is slow/blocked from the
   * server" apart from a real fault.
   */
  private syncError(err: unknown): string {
    let detail = '';
    let status = 0;
    if (err && typeof err === 'object') {
      const e = err as { status?: number; error?: unknown; message?: string };
      status = typeof e.status === 'number' ? e.status : 0;
      const body = e.error;
      if (typeof body === 'string') detail = body;
      else if (body && typeof body === 'object' && typeof (body as { error?: string }).error === 'string') {
        detail = (body as { error: string }).error;
      } else if (typeof e.message === 'string') detail = e.message;
    }
    const lower = detail.toLowerCase();
    if (status === 0 || lower.includes('unknown error') || lower.includes('failed to fetch')) {
      return this.i18n.t('Failed — no response from the server (request blocked, offline, or timed out).');
    }
    if (lower.includes('timeout') || lower.includes('deadline exceeded') || lower.includes('i/o timeout') || status === 504) {
      return `${this.i18n.t('Failed — the data source timed out. It may be slow or unreachable from the server.')}${detail ? ` (${detail})` : ''}`;
    }
    if (status === 502 || lower.includes('no such host') || lower.includes('connection refused') || lower.includes('dial tcp')) {
      return `${this.i18n.t('Failed — could not reach the data source from the server.')}${detail ? ` (${detail})` : ''}`;
    }
    return detail ? `${this.i18n.t('Failed')} — ${detail}` : this.i18n.t('Failed — the sync did not complete. Please try again.');
  }

  /** Build a human summary from whatever counts / warnings a sync endpoint returned. */
  private summarize(res: unknown): { message: string; warning: boolean } {
    if (res && typeof res === 'object') {
      const obj = res as Record<string, unknown>;
      // An async job that has only started: its `note` is information, not a warning.
      if (obj['status'] === 'started' && typeof obj['note'] === 'string') {
        return { message: `${this.i18n.t('Started')} — ${obj['note']}`, warning: false };
      }
      const counts = Object.entries(obj)
        .filter(([k, v]) => typeof v === 'number' && k !== 'pagesScanned')
        .map(([k, v]) => `${v} ${k.replace(/([A-Z])/g, ' $1').toLowerCase()}`);
      const scanned = typeof obj['pagesScanned'] === 'number' ? `${obj['pagesScanned']} ${this.i18n.t('pages scanned')}` : '';
      const body = [...(scanned ? [scanned] : []), ...counts].join(', ');
      if (typeof obj['warning'] === 'string' && obj['warning']) {
        return { message: `${this.i18n.t('Warning')}: ${obj['warning']}${body ? ` (${body})` : ''}.`, warning: true };
      }
      // A plain `note` (e.g. "snapshot imported") is context, not a warning.
      const note = typeof obj['note'] === 'string' ? ` ${obj['note']}` : '';
      if (body || note) return { message: `${this.i18n.t('Done')}${body ? ` — ${body}` : ''}.${note}`, warning: false };
    }
    return { message: this.i18n.t('Sync completed.'), warning: false };
  }
}
