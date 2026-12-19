import { Component, OnInit, computed, effect, inject, signal, untracked, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { AuthService } from '../../core/auth/auth.service';
import { OfficialService } from '../../core/official/official.service';
import { OfficialAssignment } from '../../core/official/official.models';
import { DepartmentService } from '../../core/departments/department.service';
import { Department, OrgMember, ORG_LEVELS } from '../../core/departments/department.models';
import { DepartmentOrgService, OrgMemberInput } from '../../core/departments/department-org.service';
import { AISOfficerService } from '../../core/ais-officers/ais-officer.service';
import { GovernmentService } from '../../core/government/government.service';
import { ActingDepartmentService } from '../../core/portal/acting-department.service';
import { AISOfficer } from '../../core/ais-officers/ais-officer.models';
import { OfficerAssignment } from '../../core/ais-officers/officer-assignment.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { OrgTreeComponent, MapOfficerRequest, AddPostRequest } from '../../shared/org-tree/org-tree.component';
import { OfficerPickerComponent } from '../../shared/officer-picker/officer-picker.component';
import { ComboboxComponent, ComboboxOption } from '../../ui/combobox.component';
import { InputDirective } from '../../ui/input.directive';
import { EmptyStateComponent } from '../../ui/empty-state.component';
import { SkeletonComponent } from '../../ui/skeleton.component';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmLabel } from '@spartan-ng/helm/label';
import { ConfirmService } from '../../ui/confirm.service';
import { DialogComponent } from '../../ui/dialog.component';
import { NoticeComponent } from '../../ui/notice.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { ToastService } from '../../ui/toast.service';

/** Editable form state for a single org-tree post. */
interface OrgEditorForm {
  designation: string;
  level: string;
  name: string;
  email: string;
  phone: string;
  office: string;
}
const emptyOrgForm = (): OrgEditorForm => ({ designation: '', level: '', name: '', email: '', phone: '', office: '' });

/**
 * Organisation tab on the Department Portal — a per-department org-structure
 * workspace: add / edit / delete / re-home posts on the tree, record the
 * incumbent, and map an AIS officer onto a post. It reuses the exact same
 * building blocks the public department page uses (`<app-org-tree>`,
 * `DepartmentOrgService`, `<app-officer-picker>`), but scoped to the portal's
 * *acting department* instead of a URL slug, and behind the portal chrome.
 *
 * Which department it edits:
 *  • an admin "acting as" a department (`?department=<slug>` → the shell's
 *    ActingDepartmentService) edits that department;
 *  • a state-level department LEAD edits the department(s) they lead (a picker
 *    appears when they lead more than one);
 *  • an HR Management official may edit ANY department, so they get the full
 *    department picker (HRM's mandate spans every department's org structure).
 *
 * The backend (`DepartmentOrgHandler.authorizeStructure`) re-checks every
 * write — admin, hr-management, or a lead assignment to that department — so
 * the affordances here only mirror what the server will actually allow.
 */
import { LiveContactSet, LiveContactsService } from '../../core/live-contacts/live-contacts.service';

@Component({
  selector: 'app-department-portal-organisation',
  standalone: true,
  imports: [
    FormsModule, OrgTreeComponent, OfficerPickerComponent, ComboboxComponent,
    InputDirective, EmptyStateComponent, SkeletonComponent,
    HlmButton, HlmLabel, DialogComponent, NoticeComponent, DashboardPageComponent, PageHeaderComponent,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [level]="2" [title]="i18n.t('Organisation structure')"
        [description]="i18n.t('Add, edit, move or remove posts on your department’s org tree, and record the officer holding each post. This is the same tree citizens see on the public department page.')">
        @if (deptOptions().length > 1) {
          <div actions class="dept-pick">
            <label hlmLabel for="orgDept">{{ i18n.t('Department') }}</label>
            <ui-combobox
              inputId="orgDept"
              [options]="deptOptions()"
              [value]="selectedDeptName()"
              (valueChange)="onDeptChange($event)"
              [placeholder]="i18n.t('Pick a department')" />
          </div>
        }
      </ui-page-header>

      @if (loading()) {
        <ui-skeleton class="skel" />
      } @else if (!deptSlug()) {
        <ui-empty-state
          title="No department to manage"
          message="Organisation editing is for department leads, HR Management officials, or an admin acting on a department. Your account has none of these here.">
        </ui-empty-state>
      } @else {
        <ui-notice>{{ i18n.t('Edits here update the public department page and feed the AIS posting counts on the HR Management portal.') }}</ui-notice>

        @if (org().length) {
          <app-org-tree
            [org]="org()"
            [contacts]="contacts()"
            [assignments]="officerAssignments()"
            [photosByName]="ministerPhotos()"
            [constituenciesByName]="ministerConstituencies()"
            [editable]="true"
            (mapOfficer)="onMapOfficer($event)"
            (addPost)="onAddPost($event)"
            (editPost)="onEditPost($event)"
            (deletePost)="onDeletePost($event)" />
        } @else {
          <ui-empty-state title="No posts yet" message="The organisation structure for this department hasn't been added yet.">
            <button actions hlmBtn size="sm" type="button" (click)="onAddPost({ parentId: null, parentLabel: '' })">
              + {{ i18n.t('Add top-level post') }}
            </button>
          </ui-empty-state>
        }
      }
    </ui-dashboard-page>

    <ui-dialog [open]="orgEditorOpen()" (openChange)="$event ? null : closeOrgEditor()" size="lg"
      [title]="orgEditingId() ? i18n.t('Edit post') : i18n.t('Add post')"
      [description]="orgParentLabel() ? i18n.t('under') + ' ' + orgParentLabel() : ''" [closeLabel]="i18n.t('Close')">
      <form id="org-post-form" class="ed" (submit)="$event.preventDefault(); saveOrgPost()">
        <div class="ed-row">
          <div class="ed-field">
            <label hlmLabel for="orgDesignation">{{ i18n.t('Designation') }} <span class="req" aria-hidden="true">*</span></label>
            <input id="orgDesignation" type="text" hlmInput uiDialogAutofocus name="orgDesignation" required [(ngModel)]="orgForm.designation" [placeholder]="i18n.t('e.g. Chief Engineer, Construction')" />
          </div>
          <div class="ed-field">
            <label hlmLabel for="orgLevel">{{ i18n.t('Level') }} <span class="req" aria-hidden="true">*</span></label>
            <ui-combobox inputId="orgLevel" name="orgLevel" [options]="levelOptions" [value]="orgForm.level" (valueChange)="orgForm.level = $event" [placeholder]="i18n.t('Pick a level')" />
          </div>
        </div>
        <div class="ed-field">
          <label hlmLabel for="orgName">{{ i18n.t('Incumbent name (optional)') }}</label>
          <input id="orgName" type="text" hlmInput name="orgName" [(ngModel)]="orgForm.name" [placeholder]="i18n.t('Leave blank if the post is currently vacant')" />
        </div>
        <!-- Phone / email are not stored: they are fetched live from the official source. -->
        <div class="ed-field">
          <label hlmLabel for="orgOffice">{{ i18n.t('Office') }}</label>
          <input id="orgOffice" type="text" hlmInput name="orgOffice" [(ngModel)]="orgForm.office" />
        </div>
        @if (orgFormError()) { <ui-notice tone="critical" live>{{ orgFormError() }}</ui-notice> }
      </form>
      <div uiDialogFooter>
        <button hlmBtn variant="outline" type="button" (click)="closeOrgEditor()">{{ i18n.t('Cancel') }}</button>
        <button hlmBtn type="submit" form="org-post-form" [disabled]="orgSaving()">{{ orgSaving() ? i18n.t('Saving…') : i18n.t('Save') }}</button>
      </div>
    </ui-dialog>

    <app-officer-picker
      [open]="!!pickerTarget()"
      [officers]="officers()"
      [targetLabel]="pickerTarget()?.label || ''"
      [currentOfficerId]="pickerTarget()?.currentOfficerId ?? null"
      (picked)="onPick($event)"
      (cleared)="onClear()"
      (closed)="closePicker()" />
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .page-head { padding: 0 0 var(--ds-space-md); }
    .dept-pick { display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: min(15rem, 100%); }
    .skel { display: block; height: 12rem; }
    .ed { display: flex; flex-direction: column; gap: var(--ds-space-sm); }
    .ed-row { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(12rem, 100%), 1fr)); gap: var(--ds-space-sm); }
    .ed-field { display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: 0; }
    .req { color: var(--status-critical-fg); }
  `],
})
export class DepartmentPortalOrganisationComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly confirm = inject(ConfirmService);
  private readonly toast = inject(ToastService);
  private readonly auth = inject(AuthService);
  private readonly officialApi = inject(OfficialService);
  private readonly deptService = inject(DepartmentService);
  private readonly orgService = inject(DepartmentOrgService);
  private readonly ais = inject(AISOfficerService);
  private readonly govt = inject(GovernmentService);
  private readonly acting = inject(ActingDepartmentService);

  readonly loading = signal(true);

  private readonly assignments = signal<OfficialAssignment[]>([]);
  private readonly allDepts = signal<Department[]>([]);
  readonly officers = signal<AISOfficer[]>([]);
  readonly officerAssignments = signal<OfficerAssignment[]>([]);
  /** Minister enrichment shared with the public department page, so the tree
   *  renders identically here — a minister's photo and their MLA constituency
   *  keyed by name. */
  readonly ministerPhotos = signal<Record<string, string>>({});
  readonly ministerConstituencies = signal<Record<string, string>>({});

  /** The department slug currently being edited. */
  readonly deptSlug = signal<string>('');
  private readonly liveContacts = inject(LiveContactsService);
  /** Live official contacts for the department being edited (never stored). */
  readonly contacts = signal<LiveContactSet | null>(null);
  private readonly contactsLoader = effect(() => {
    const slug = this.deptSlug();
    untracked(() => this.contacts.set(slug ? this.liveContacts.department(slug) : null));
  });

  private readonly isAdmin = computed(() => this.auth.hasRole('admin'));
  private readonly isHRManagement = computed(() =>
    this.assignments().some((a) => a.departmentSlug === 'hr-management')
  );
  /** Distinct department slugs the caller leads at state level. */
  private readonly ledSlugs = computed(() =>
    Array.from(new Set(
      this.assignments()
        .filter((a) => a.roleLevel === 'lead' && !a.districtId && a.departmentSlug)
        .map((a) => a.departmentSlug as string),
    ))
  );

  /** slug → name and name → slug maps over the loaded department list. The
   *  combobox is a text widget (it stores/shows `option.value`), so the picker
   *  works in department *names* and resolves back to the slug on change. */
  private readonly byId = computed(() => new Map(this.allDepts().map((d) => [d.id, d.name] as const)));
  private readonly byName = computed(() => new Map(this.allDepts().map((d) => [d.name, d.id] as const)));

  /** Departments this user may pick to edit. HRM/admin can edit any; a plain
   *  lead only the department(s) they lead. Values are department names. */
  readonly deptOptions = computed<ComboboxOption[]>(() => {
    const byId = this.byId();
    if (this.isHRManagement() || this.isAdmin()) {
      return this.allDepts().map((d) => ({ value: d.name }));
    }
    return this.ledSlugs()
      .map((slug) => byId.get(slug))
      .filter((name): name is string => !!name)
      .map((name) => ({ value: name }));
  });

  /** The selected department's name, for the combobox's text value. */
  readonly selectedDeptName = computed(() => this.byId().get(this.deptSlug()) ?? '');

  /** The resolved department's org tree (re-derived whenever the pick or the
   *  loaded department list changes). */
  readonly org = computed<OrgMember[]>(() =>
    this.allDepts().find((d) => d.id === this.deptSlug())?.org ?? []
  );

  readonly levelOptions: ComboboxOption[] = ORG_LEVELS.map((l) => ({ value: l }));

  // ---- org editor state ----
  readonly orgEditorOpen = signal(false);
  readonly orgEditingId = signal<number | null>(null);
  readonly orgParentId = signal<number | null>(null);
  readonly orgParentLabel = signal('');
  readonly orgSaving = signal(false);
  readonly orgFormError = signal('');
  orgForm: OrgEditorForm = emptyOrgForm();

  // ---- officer-mapping picker state ----
  readonly pickerTarget = signal<MapOfficerRequest | null>(null);

  ngOnInit(): void {
    // Officer roster + post assignments power the AIS-officer picker / tree.
    this.ais.list().subscribe({ next: (o) => this.officers.set(o), error: () => {} });
    this.ais.assignments().subscribe({ next: (a) => this.officerAssignments.set(a), error: () => {} });

    // Minister photos + MLA constituencies — the same enrichment the public
    // department page applies, so the tree here shows an identical minister row
    // (photo + constituency) rather than bare initials.
    this.govt.officials().subscribe({
      next: (officials) => {
        const photos: Record<string, string> = {};
        const constituencies: Record<string, string> = {};
        for (const o of officials) {
          if (o.photoUrl) photos[o.name] = o.photoUrl;
          if (o.constituency) constituencies[o.name] = o.constituency;
        }
        this.ministerPhotos.set(photos);
        this.ministerConstituencies.set(constituencies);
      },
      error: () => {},
    });

    // Resolve assignments (for the pick list) and the full department list
    // (which carries each department's org tree) together, then pick a default.
    this.officialApi.myAssignments().subscribe({
      next: (r) => { this.assignments.set(r.assignments ?? []); this.resolveDefaultDept(); },
      error: () => this.resolveDefaultDept(),
    });
    this.loadDepartments(() => this.resolveDefaultDept());
  }

  private loadDepartments(after?: () => void): void {
    this.deptService.departments().subscribe({
      next: (list) => { this.allDepts.set(list); after?.(); this.loading.set(false); },
      error: () => { this.loading.set(false); after?.(); },
    });
  }

  /** Choose the initial department (all in slugs): the admin's acting-as
   *  department wins, then a single led department, else the first in the
   *  catalog (HRM picking from all 43). */
  private resolveDefaultDept(): void {
    if (this.deptSlug()) return;
    const actingSlug = this.acting.slug();
    if (actingSlug) { this.deptSlug.set(actingSlug); return; }
    const led = this.ledSlugs();
    if (led.length) { this.deptSlug.set(led[0]); return; }
    const first = this.allDepts()[0]?.id;
    if (first) this.deptSlug.set(first);
  }

  /** The combobox emits a department *name* (free text allowed) — only switch
   *  when it resolves to a real department slug. */
  onDeptChange(name: string): void {
    const slug = this.byName().get(name.trim());
    if (!slug) return;
    this.deptSlug.set(slug);
    this.closeOrgEditor();
  }

  // ---- Officer ↔ post mapping ----
  onMapOfficer(req: MapOfficerRequest): void { this.pickerTarget.set(req); }

  onPick(officer: AISOfficer): void {
    const target = this.pickerTarget();
    if (!target) return;
    this.ais.assign('org_member', target.memberId, officer.id).subscribe({
      next: (assignment) => {
        const next = this.officerAssignments().filter(
          (a) => !(a.targetType === 'org_member' && a.targetId === target.memberId),
        );
        next.push(assignment);
        this.officerAssignments.set(next);
        this.closePicker();
        this.toast.success(this.i18n.t('Officer mapped to the post'));
      },
      error: () => { this.closePicker(); this.toast.error(this.i18n.t('Could not save. Please try again.')); },
    });
  }

  onClear(): void {
    const target = this.pickerTarget();
    if (!target) return;
    this.ais.clearAssignment('org_member', target.memberId).subscribe({
      next: () => {
        this.officerAssignments.set(
          this.officerAssignments().filter((a) => !(a.targetType === 'org_member' && a.targetId === target.memberId)),
        );
        this.closePicker();
      },
      error: () => { this.closePicker(); this.toast.error(this.i18n.t('Could not save. Please try again.')); },
    });
  }

  closePicker(): void { this.pickerTarget.set(null); }

  // ---- Structure editing ----
  onAddPost(req: AddPostRequest): void {
    this.orgEditingId.set(null);
    this.orgParentId.set(req.parentId);
    this.orgParentLabel.set(req.parentLabel);
    this.orgForm = emptyOrgForm();
    this.orgFormError.set('');
    this.orgEditorOpen.set(true);
  }

  onEditPost(node: OrgMember): void {
    this.orgEditingId.set(node.id);
    this.orgParentId.set(null);
    this.orgParentLabel.set('');
    this.orgForm = {
      designation: node.designation,
      level: node.level,
      name: node.name ?? '',
      email: node.email ?? '',
      phone: node.phone ?? '',
      office: node.office ?? '',
    };
    this.orgFormError.set('');
    this.orgEditorOpen.set(true);
  }

  closeOrgEditor(): void { this.orgEditorOpen.set(false); }

  saveOrgPost(): void {
    if (!this.orgForm.designation.trim()) {
      this.orgFormError.set(this.i18n.t('Designation is required.'));
      return;
    }
    if (!this.orgForm.level.trim()) {
      this.orgFormError.set(this.i18n.t('Pick a level.'));
      return;
    }
    const slug = this.deptSlug();
    if (!slug) return;
    this.orgSaving.set(true);
    const input: OrgMemberInput = {
      designation: this.orgForm.designation.trim(),
      level: this.orgForm.level.trim(),
      name: this.orgForm.name.trim(),
      email: this.orgForm.email.trim(),
      phone: this.orgForm.phone.trim(),
      office: this.orgForm.office.trim(),
    };
    const editingId = this.orgEditingId();
    const done = {
      next: () => {
        this.orgSaving.set(false);
        this.closeOrgEditor();
        this.toast.success(this.i18n.t('Saved'));
        this.loadDepartments();
      },
      error: (err: { error?: { error?: string } }) => {
        this.orgSaving.set(false);
        this.orgFormError.set(err?.error?.error ?? this.i18n.t('Could not save. Please try again.'));
      },
    };
    if (editingId) {
      this.orgService.update(editingId, input).subscribe(done);
    } else {
      input.parentId = this.orgParentId();
      this.orgService.add(slug, input).subscribe(done);
    }
  }

  async onDeletePost(node: OrgMember): Promise<void> {
    const warning = (node.reports?.length ?? 0) > 0
      ? this.i18n.t('Delete this post and all of its sub-posts? This cannot be undone.')
      : this.i18n.t('Delete this post? This cannot be undone.');
    const ok = await this.confirm.ask({ title: warning, message: node.designation, confirmLabel: this.i18n.t('Delete'), destructive: true });
    if (!ok) return;
    this.orgService.delete(node.id).subscribe({
      next: () => { this.toast.success(this.i18n.t('Post deleted')); this.loadDepartments(); },
      error: () => this.toast.error(this.i18n.t('Could not delete. Please try again.')),
    });
  }
}
