import { DatePipe } from '@angular/common';
import { afterNextRender, Component, computed, ElementRef, inject, Injector, signal, viewChild, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { LucideDownload, LucidePlus, LucideRefreshCw, LucideTrash2 } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmCheckbox } from '@spartan-ng/helm/checkbox';
import { HlmLabel } from '@spartan-ng/helm/label';
import { HlmSpinner } from '@spartan-ng/helm/spinner';
import { HlmTextarea } from '@spartan-ng/helm/textarea';
import { forkJoin } from 'rxjs';
import { injectAdminI18n } from './admin.i18n';
import { DepartmentService } from '../../core/departments/department.service';
import { Department } from '../../core/departments/department.models';
import { JurisdictionService, LocalBodyHit } from '../../core/jurisdiction/jurisdiction.service';
import { District } from '../../core/jurisdiction/jurisdiction.models';
import { OfficialContactChannel, SocialAgency, SocialAgencyChange, SocialDirectory, SocialService } from '../../core/social/social.service';
import { CONTACT_KINDS, CONTACT_PURPOSES, contactFresh } from '../../core/social/official-contacts';
import { OfficialContactLinksComponent } from './official-contact-links.component';
import { AdminNavComponent } from './admin-nav.component';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { InputDirective } from '../../ui/input.directive';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { SelectDirective } from '../../ui/select.directive';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { ToastService } from '../../ui/toast.service';

export const AGENCY_KINDS = [
  ['department', 'State department'], ['ministry', 'Union ministry'], ['municipal_corporation', 'Municipal corporation'],
  ['municipality', 'Municipality'], ['town_panchayat', 'Town panchayat'], ['district', 'District administration'],
  ['board', 'Board / authority'], ['agency', 'Government agency'], ['utility', 'Public utility'],
  ['police', 'Police'], ['transport', 'Transport operator'], ['constitutional_body', 'Constitutional office'],
] as const;
const emptyAgency = (): SocialAgency => ({ id: 0, name: '', nameTamil: '', kind: 'agency', governmentLevel: 'state', parentName: '', officialWebsite: '', departmentSlugs: [], scope: 'state', districtId: 0, localBodyId: 0, districtName: '', localBodyName: '', handle: '', verificationStatus: 'unresolved', sourceUrls: [], evidenceNote: '', researchDate: '', active: true, mentionsAllowed: false, notes: '', revision: 0, updatedAt: '', mappingReady: false });

@Component({
  selector: 'app-admin-social-directory',
  imports: [
    FormsModule, DatePipe, OfficialContactLinksComponent, AdminNavComponent, DashboardPageComponent, PageHeaderComponent, AsyncComponent,
    DataTableComponent, DataTableCellDirective, NoticeComponent, StatTileComponent, InputDirective, SelectDirective,
    HlmBadge, HlmButton, HlmCard, HlmCheckbox, HlmLabel, HlmSpinner, HlmTextarea,
    LucideDownload, LucidePlus, LucideRefreshCw, LucideTrash2,
  ],
  templateUrl: './admin-social-directory.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './admin-social-directory.component.css',
})
export class AdminSocialDirectoryComponent {
  readonly i18n = injectAdminI18n();
  private readonly toast = inject(ToastService);
  private readonly api = inject(SocialService);
  private readonly deptApi = inject(DepartmentService);
  private readonly jurisdiction = inject(JurisdictionService);
  private readonly injector = inject(Injector);
  private readonly editor = viewChild<ElementRef<HTMLFormElement>>('agencyEditor');
  readonly directory = signal<SocialDirectory | null>(null);
  readonly departments = signal<Department[]>([]);
  readonly districts = signal<District[]>([]);
  readonly bodies = signal<LocalBodyHit[]>([]);
  readonly history = signal<SocialAgencyChange[]>([]);
  readonly loading = signal(false); readonly saving = signal(false);
  /** Save / local-body search failures, shown in the editor. */
  readonly error = signal('');
  /** Directory load failure (ui-async with Retry). */
  readonly loadError = signal('');
  readonly search = signal(''); readonly kindFilter = signal(''); readonly statusFilter = signal('');
  readonly levelFilter = signal(''); readonly departmentFilter = signal(''); readonly districtFilter = signal(0);
  readonly contactFilter = signal(''); readonly purposeFilter = signal('');
  readonly contactKinds = CONTACT_KINDS; readonly contactPurposes = CONTACT_PURPOSES;
  /** 1-based data-table page; filter changes reset it. */
  readonly page = signal(1);
  readonly kinds = AGENCY_KINDS;
  readonly agencies = computed(() => this.directory()?.agencies || []);
  readonly contactCounts = computed(() => ({ agencies: this.agencies().filter(a => a.contacts?.some(c => contactFresh(c))).length, channels: this.agencies().flatMap(a => a.contacts || []).filter(c => contactFresh(c)).length }));
  readonly counts = computed(() => ({ total: this.agencies().length, verified: this.agencies().filter(a => a.verificationStatus === 'verified').length, unresolved: this.agencies().filter(a => a.verificationStatus !== 'verified').length, due: this.agencies().filter(a => this.stale(a)).length }));
  readonly filtered = computed(() => {
    const q = this.search().trim().toLocaleLowerCase();
    return this.agencies().filter(a => (!q || [a.name, a.nameTamil, a.handle, a.parentName, a.districtName, a.localBodyName, ...a.departmentSlugs, ...(a.contacts || []).map(c => c.label + ' ' + c.value)].join(' ').toLocaleLowerCase().includes(q))
      && (!this.kindFilter() || a.kind === this.kindFilter()) && (!this.levelFilter() || a.governmentLevel === this.levelFilter())
      && (!this.departmentFilter() || a.departmentSlugs.includes(this.departmentFilter())) && (!this.districtFilter() || a.districtId === Number(this.districtFilter()))
      && (!(this.contactFilter() || this.purposeFilter()) || (a.contacts || []).some(c => c.active && (!this.contactFilter() || c.kind === this.contactFilter()) && (!this.purposeFilter() || c.purpose === this.purposeFilter())))
      && (!this.statusFilter() || (this.statusFilter() === 'due' ? this.stale(a) : this.statusFilter() === 'unmapped' ? !a.mappingReady : this.statusFilter() === 'archived' ? !a.active : a.verificationStatus === this.statusFilter())));
  });
  readonly state = computed<AsyncState>(() => this.loadError() ? 'error' : this.loading() && !this.directory() ? 'loading' : 'ready');
  readonly byId = (a: SocialAgency) => a.id;
  readonly columns = computed<DataTableColumn<SocialAgency>[]>(() => [
    { key: 'name', header: this.i18n.t('Agency / jurisdiction'), sortable: true },
    { key: 'handle', header: this.i18n.t('X account / evidence'), sortable: true },
    { key: 'contacts', header: this.i18n.t('Other official channels') },
  ]);
  form: SocialAgency | null = null;
  expandedContactId = '';
  sourcesText = ''; categoriesText = ''; bodySearch = ''; verifyNow = false;
  private selection = 0;

  constructor() { this.load(); }
  load() {
    this.loading.set(true); this.loadError.set('');
    forkJoin({ directory: this.api.directory(), departments: this.deptApi.catalog(), districts: this.jurisdiction.districts() }).subscribe({
      next: r => { this.directory.set(r.directory); this.departments.set(r.departments); this.districts.set(r.districts); this.loading.set(false); },
      error: () => { this.loading.set(false); this.loadError.set(this.i18n.t('Could not load or save the directory. Please try again.')); },
    });
  }
  resetPage() { this.page.set(1); }
  kindLabel(kind: string) { return this.kinds.find(x => x[0] === kind)?.[1] || kind; }
  contactSummary(a: SocialAgency) { return [...new Set((a.contacts || []).filter(c => c.active).map(c => CONTACT_KINDS.find(k => k[0] === c.kind)?.[1]))].join(' · '); }
  contactVerifiedCount(a: SocialAgency) { return (a.contacts || []).filter(c => contactFresh(c)).length; }
  scopeLabel(a: SocialAgency) { const t = (k: string) => this.i18n.t(k); return a.scope === 'national' ? t('India') : a.scope === 'state' ? t('Tamil Nadu') : a.scope === 'local_body' ? a.localBodyName || t('Local body not mapped') : a.districtName || t('District not mapped'); }
  stale(a: SocialAgency) { return a.verificationStatus === 'verified' && (!a.verifiedAt || Date.now() - Date.parse(a.verifiedAt) >= 90 * 86400000); }
  statusBadge(a: SocialAgency): 'resolved' | 'critical' | 'pending' | 'outline' { return a.verificationStatus === 'verified' ? this.stale(a) ? 'critical' : 'resolved' : a.verificationStatus === 'candidate' ? 'pending' : 'outline'; }
  statusLabel(a: SocialAgency) { return a.verificationStatus === 'verified' ? this.stale(a) ? 'Recheck due' : 'Source verified' : a.verificationStatus === 'candidate' ? 'Needs verification' : 'Handle unresolved'; }
  edit(a: SocialAgency, focusEditor = true) {
    if (this.saving()) return;
    this.form = { ...structuredClone(a), contacts: (a.contacts || []).map(c => ({ ...c, verifyNow: false })) }; this.sourcesText = a.sourceUrls.join('\n'); this.categoriesText = (a.categorySlugs || []).join(', '); this.bodySearch = ''; this.verifyNow = false; this.expandedContactId = '';
    this.bodies.set([]); this.history.set([]); this.error.set('');
    const selection = ++this.selection;
    if (focusEditor) afterNextRender(() => {
      if (this.selection !== selection) return;
      const editor = this.editor()?.nativeElement;
      editor?.scrollIntoView?.({ block: 'start' });
      editor?.querySelector<HTMLInputElement>('input[name="name"]')?.focus({ preventScroll: true });
    }, { injector: this.injector });
    if (a.id) this.api.agencyHistory(a.id).subscribe({ next: h => { if (this.selection === selection) this.history.set(h); }, error: () => {} });
  }
  add() { this.edit(emptyAgency()); }
  addContact() {
    if (!this.form || (this.form.contacts?.length || 0) >= 24) return;
    this.expandedContactId = crypto.randomUUID();
    this.form.contacts = [...(this.form.contacts || []), { id: this.expandedContactId, kind: 'phone', label: '', value: '', purpose: 'enquiry', instructions: '', sourceUrl: '', evidenceNote: '', verificationStatus: 'candidate', active: true, verifyNow: false }];
  }
  removeContact(id: string) { if (this.form) this.form.contacts = this.form.contacts?.filter(c => c.id !== id); }
  contactChanged(c: OfficialContactChannel) { c.verifyNow = false; c.verifiedAt = undefined; }
  contactTypeChanged(c: OfficialContactChannel) { c.value = ''; c.verificationStatus = 'candidate'; c.verifiedAt = undefined; c.verifyNow = false; }
  close() { if (!this.saving()) { this.form = null; ++this.selection; } }
  toggleDepartment(slug: string, checked: boolean) { if (this.form) this.form.departmentSlugs = checked ? [...new Set([...this.form.departmentSlugs, slug])] : this.form.departmentSlugs.filter(d => d !== slug); }
  scopeChanged() { if (!this.form) return; this.form.districtId = 0; this.form.localBodyId = 0; this.form.districtName = ''; this.form.localBodyName = ''; this.bodies.set([]); }
  districtChanged() { if (!this.form) return; this.form.localBodyId = 0; this.form.localBodyName = ''; this.form.districtName = this.districts().find(d => d.id === Number(this.form?.districtId))?.name || ''; this.bodies.set([]); }
  verificationChanged() { if (this.form && this.form.verificationStatus !== 'verified') { this.verifyNow = false; } }
  searchBodies() {
    const selection = this.selection; const district = this.form?.districtId;
    const districtName = this.form?.districtName;
    this.jurisdiction.localBodies(this.bodySearch).subscribe({ next: items => { if (selection === this.selection && district === this.form?.districtId) this.bodies.set(items.filter(x => x.kind !== 'ward' && (!districtName || !x.districtName || x.districtName === districtName))); }, error: e => this.fail(e) });
  }
  save() {
    if (!this.form || this.saving()) return;
    const a = { ...this.form, sourceUrls: this.sourcesText.split('\n').map(s => s.trim()).filter(Boolean), categorySlugs: this.categoriesText.split(',').map(s => s.trim().toLowerCase()).filter(Boolean) };
    this.saving.set(true); this.error.set('');
    this.api.saveAgency(a, this.verifyNow).subscribe({
      next: saved => {
        this.saving.set(false);
        this.directory.update(d => d ? { ...d, agencies: [...d.agencies.filter(x => x.id !== saved.id), saved].sort((a,b) => a.name.localeCompare(b.name)) } : d);
        this.edit(saved, false);
        this.toast.success(this.i18n.t(!saved.active ? 'Agency archived. Its publishing mappings are disabled.' : 'Agency and contact channels saved. Only verified, current complaint channels with complete jurisdiction mappings are suggested in the publishing desk.'));
      },
      error: e => { this.saving.set(false); this.fail(e); },
    });
  }
  exportJSON() {
    const data = this.directory(); if (!data) return;
    const url = URL.createObjectURL(new Blob([JSON.stringify({ ...data, exportedAt: new Date().toISOString() }, null, 2)], { type: 'application/json' }));
    const a = document.createElement('a'); a.href = url; a.download = 'nammatn-government-x-directory.json'; a.click(); setTimeout(() => URL.revokeObjectURL(url), 1000);
  }
  private fail(e: { status?: number; error?: { error?: string } }) { this.error.set(e.status === 409 ? this.i18n.t('Another administrator changed this record. Refresh the directory and reopen it before saving.') : e.error?.error || this.i18n.t('Could not load or save the directory. Please try again.')); }
}
