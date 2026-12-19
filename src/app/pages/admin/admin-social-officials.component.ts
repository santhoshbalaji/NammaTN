import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { LucidePlus, LucideSearch } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmCheckbox } from '@spartan-ng/helm/checkbox';
import { HlmLabel } from '@spartan-ng/helm/label';
import { HlmSpinner } from '@spartan-ng/helm/spinner';
import { HlmTextarea } from '@spartan-ng/helm/textarea';
import { injectAdminI18n } from './admin.i18n';
import { SocialService, XOfficialHandle } from '../../core/social/social.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { InputDirective } from '../../ui/input.directive';
import { matchesQuery } from '../../ui/list-query';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { SelectDirective } from '../../ui/select.directive';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { ToastService } from '../../ui/toast.service';
import { AdminNavComponent } from './admin-nav.component';

const KINDS: { value: XOfficialHandle['kind']; label: string }[] = [
  { value: 'cm_office', label: "CM's Office" },
  { value: 'chief_minister', label: 'Chief Minister' },
  { value: 'minister', label: 'Minister' },
  { value: 'mla', label: 'MLA' },
];
const blank = (): XOfficialHandle => ({ id: 0, kind: 'mla', name: '', acNumber: 0, party: '', handle: '', status: 'unresolved', sourceUrls: [], evidence: '', notes: '', active: true });

type StatusFilter = '' | 'verified' | 'candidate' | 'unresolved';

/**
 * Office-holder X handles (CM's Office, CM, ministers, MLAs) suggested as tags
 * when citizens post a report on X. Only "verified" records (primary-source
 * evidence) are ever tagged; candidates are recognised as official replies.
 */
@Component({
  selector: 'app-admin-social-officials',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    FormsModule, DashboardPageComponent, PageHeaderComponent, AdminNavComponent, AsyncComponent, DataTableComponent, DataTableCellDirective,
    StatTileComponent, InputDirective, SelectDirective, HlmButton, HlmBadge, HlmCard, HlmCheckbox, HlmLabel, HlmSpinner, HlmTextarea,
    LucidePlus, LucideSearch,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [bordered]="false" [title]="i18n.t('Office-holder X handles')"
        [description]="i18n.t('Accounts suggested as tags when citizens post a report on X: the MLA on the first post, the department minister at 14 days, the CM’s Office at 30 days. Only verified handles are tagged. Never guess a handle.')">
        <button actions hlmBtn size="sm" type="button" (click)="edit(null)">
          <svg lucidePlus class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Add record') }}
        </button>
      </ui-page-header>
      <app-admin-nav active="x-officials" />

      <div class="xo-tiles" role="group" [attr.aria-label]="i18n.t('Filter by status')">
        <ui-stat-tile selectable controlled [value]="items().length" [label]="i18n.t('All')" [loading]="loading()"
          [selected]="statusFilter() === ''" (press)="statusFilter.set('')" />
        <ui-stat-tile selectable controlled [value]="counts().verified" [label]="i18n.t('verified')" tone="resolved" [loading]="loading()"
          [selected]="statusFilter() === 'verified'" (press)="toggleStatus('verified')" />
        <ui-stat-tile selectable controlled [value]="counts().candidate" [label]="i18n.t('candidates')" tone="pending" [loading]="loading()"
          [selected]="statusFilter() === 'candidate'" (press)="toggleStatus('candidate')" />
        <ui-stat-tile selectable controlled [value]="counts().unresolved" [label]="i18n.t('unresolved')" [loading]="loading()"
          [selected]="statusFilter() === 'unresolved'" (press)="toggleStatus('unresolved')" />
      </div>

      <div class="xo-filters">
        <div class="xo-field xo-search">
          <label hlmLabel for="xo-q">{{ i18n.t('Search') }}</label>
          <div class="xo-search-box">
            <svg lucideSearch class="xo-search-ico" aria-hidden="true"></svg>
            <input hlmInput id="xo-q" type="search" class="xo-search-input" [ngModel]="query()" (ngModelChange)="query.set($event)"
              [placeholder]="i18n.t('Name, handle or AC number')" />
          </div>
        </div>
        <div class="xo-field">
          <label hlmLabel for="xo-kind">{{ i18n.t('Office') }}</label>
          <select hlmSelect id="xo-kind" [ngModel]="kindFilter()" (ngModelChange)="kindFilter.set($event)">
            <option value="">{{ i18n.t('All') }}</option>
            @for (k of kinds; track k.value) { <option [value]="k.value">{{ i18n.t(k.label) }}</option> }
          </select>
        </div>
      </div>

      <div class="xo-layout" [class.xo-layout--editing]="!!form()">
        <ui-async [state]="state()" [skeletonRows]="6" [errorText]="i18n.t('Could not load office-holder handles.')" (retry)="load()">
          <ui-data-table [columns]="columns()" [rows]="filtered()" [rowKey]="byId" [pageSizes]="[25, 50, 100]"
            [caption]="i18n.t('Office-holder X handles')" [emptyText]="i18n.t('No records match.')">
            <ng-template uiCell="kind" let-row>
              {{ i18n.t(kindLabel(row.kind)) }}@if (row.acNumber) { <span class="xo-muted"> · AC {{ row.acNumber }}</span> }
            </ng-template>
            <ng-template uiCell="name" let-row>
              <button hlmBtn variant="link" size="xs" type="button" class="xo-name" [attr.aria-pressed]="form()?.id === row.id" (click)="edit(row)">{{ row.name }}</button>
              @if (row.party) { <span class="xo-muted"> · {{ row.party }}</span> }
            </ng-template>
            <ng-template uiCell="handle" let-row>
              @if (row.handle) { <a class="xo-link" [href]="'https://x.com/' + row.handle" target="_blank" rel="noopener noreferrer">{{ '@' + row.handle }}</a> }
              @else { <span class="xo-muted">—</span> }
            </ng-template>
            <ng-template uiCell="status" let-row>
              <span class="xo-badges">
                <span hlmBadge [variant]="badge(row.status)">{{ i18n.t(statusLabel(row.status)) }}</span>
                @if (!row.active) { <span hlmBadge variant="outline">{{ i18n.t('Archived') }}</span> }
              </span>
            </ng-template>
          </ui-data-table>
        </ui-async>

        @if (form(); as f) {
          <form hlmCard class="xo-editor" (ngSubmit)="save()" [attr.aria-label]="f.id ? i18n.t('Edit record') : i18n.t('New record')">
            <h2 class="xo-h2">{{ f.id ? i18n.t('Edit record') : i18n.t('New record') }}</h2>
            <div class="xo-field">
              <label hlmLabel for="xo-f-kind">{{ i18n.t('Office') }}</label>
              <select hlmSelect id="xo-f-kind" name="kind" [(ngModel)]="f.kind">
                @for (k of kinds; track k.value) { <option [value]="k.value">{{ i18n.t(k.label) }}</option> }
              </select>
            </div>
            <div class="xo-field">
              <label hlmLabel for="xo-f-name">{{ i18n.t('Name') }}</label>
              <input hlmInput id="xo-f-name" name="name" [(ngModel)]="f.name" required maxlength="160" />
            </div>
            <div class="xo-pair">
              <div class="xo-field">
                <label hlmLabel for="xo-f-ac">{{ i18n.t('Assembly constituency number') }}</label>
                <input hlmInput id="xo-f-ac" name="ac" type="number" min="0" max="234" [(ngModel)]="f.acNumber" />
              </div>
              <div class="xo-field">
                <label hlmLabel for="xo-f-party">{{ i18n.t('Party') }}</label>
                <input hlmInput id="xo-f-party" name="party" [(ngModel)]="f.party" maxlength="40" />
              </div>
            </div>
            <div class="xo-pair">
              <div class="xo-field">
                <label hlmLabel for="xo-f-handle">{{ i18n.t('X handle') }}</label>
                <input hlmInput id="xo-f-handle" name="handle" [(ngModel)]="f.handle" maxlength="16" [placeholder]="i18n.t('handle (no @)')" autocomplete="off" />
              </div>
              <div class="xo-field">
                <label hlmLabel for="xo-f-status">{{ i18n.t('Status') }}</label>
                <select hlmSelect id="xo-f-status" name="status" [(ngModel)]="f.status">
                  <option value="verified">{{ i18n.t('Verified') }}</option>
                  <option value="candidate">{{ i18n.t('Candidate') }}</option>
                  <option value="unresolved">{{ i18n.t('Unresolved') }}</option>
                </select>
              </div>
            </div>
            <div class="xo-field">
              <label hlmLabel for="xo-f-src">{{ i18n.t('Primary-source evidence links (one per line)') }}</label>
              <textarea hlmTextarea id="xo-f-src" name="sources" rows="3" [(ngModel)]="sources"></textarea>
            </div>
            <div class="xo-field">
              <label hlmLabel for="xo-f-ev">{{ i18n.t('Evidence note') }}</label>
              <textarea hlmTextarea id="xo-f-ev" name="evidence" rows="2" [(ngModel)]="f.evidence"
                [placeholder]="i18n.t('What the source shows, e.g. the official site links this exact handle')"></textarea>
            </div>
            <div class="xo-field">
              <label hlmLabel for="xo-f-notes">{{ i18n.t('Notes') }}</label>
              <textarea hlmTextarea id="xo-f-notes" name="notes" rows="2" [(ngModel)]="f.notes"></textarea>
            </div>
            <label class="xo-check">
              <hlm-checkbox name="active" [(ngModel)]="f.active" />
              <span>{{ i18n.t('Active record') }}</span>
            </label>
            <p class="xo-help">{{ i18n.t('Verified needs an official or party source that names this exact handle. News articles and search results are candidates only.') }}</p>
            <div class="xo-actions">
              <button hlmBtn type="submit" [disabled]="saving()">
                @if (saving()) { <hlm-spinner class="h-4 w-4" aria-hidden="true" /> }{{ i18n.t('Save') }}
              </button>
              <button hlmBtn variant="ghost" type="button" (click)="form.set(null)">{{ i18n.t('Cancel') }}</button>
            </div>
          </form>
        }
      </div>
    </ui-dashboard-page>
  `,
  styles: [`
    .page-head { padding: 0; }
    .xo-tiles { display: flex; gap: var(--ds-space-xs); flex-wrap: wrap; }
    .xo-filters { display: grid; grid-template-columns: minmax(0, 2fr) minmax(0, 1fr); gap: var(--ds-space-sm); align-items: end; }
    .xo-field { display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: 0; }
    .xo-search-box { position: relative; }
    .xo-search-ico {
      position: absolute; left: var(--ds-space-sm); top: 50%; transform: translateY(-50%);
      width: 1rem; height: 1rem; color: var(--text-muted); pointer-events: none;
    }
    .xo-search-input { padding-left: calc(var(--ds-space-sm) * 2 + 1rem); }
    .xo-layout { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--ds-space-md); align-items: start; min-width: 0; }
    .xo-layout--editing { grid-template-columns: minmax(0, 1.3fr) minmax(20rem, 1fr); }
    .xo-name { padding: 0; height: auto; font-weight: 650; color: var(--text-primary); text-align: left; white-space: normal; }
    .xo-name:hover, .xo-name[aria-pressed='true'] { color: var(--text-brand); }
    .xo-link { color: var(--text-brand); text-underline-offset: 3px; }
    .xo-muted { color: var(--text-muted); }
    .xo-badges { display: inline-flex; flex-wrap: wrap; gap: var(--ds-space-2xs); }
    /* Unlayered: beats the helm card recipe. */
    .xo-editor {
      display: flex; flex-direction: column; gap: var(--ds-space-sm); padding: var(--ds-space-md);
      border-radius: var(--ds-radius-lg); box-shadow: var(--ds-shadow-xs); min-width: 0;
    }
    .xo-h2 {
      margin: 0; font-size: var(--ds-text-section-title); font-weight: var(--ds-text-section-title-weight);
      line-height: var(--ds-text-section-title-leading); color: var(--text-primary);
    }
    .xo-pair { display: grid; grid-template-columns: 1fr 1fr; gap: var(--ds-space-sm); }
    .xo-check { display: flex; align-items: center; gap: var(--ds-space-xs); font-size: var(--ds-text-label); color: var(--text-primary); }
    .xo-help { margin: 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-muted); }
    .xo-actions { display: flex; gap: var(--ds-space-xs); flex-wrap: wrap; }
    @media (max-width: 900px) {
      .xo-layout--editing { grid-template-columns: minmax(0, 1fr); }
      .xo-editor { grid-row: 1; }
    }
    @media (max-width: 520px) { .xo-pair, .xo-filters { grid-template-columns: minmax(0, 1fr); } }
  `],
})
export class AdminSocialOfficialsComponent {
  readonly i18n = injectAdminI18n();
  private readonly api = inject(SocialService);
  private readonly toast = inject(ToastService);
  readonly kinds = KINDS;
  readonly items = signal<XOfficialHandle[]>([]);
  readonly loading = signal(true);
  readonly failed = signal(false);
  readonly saving = signal(false);
  readonly form = signal<XOfficialHandle | null>(null);
  readonly query = signal('');
  readonly kindFilter = signal('');
  readonly statusFilter = signal<StatusFilter>('');
  sources = '';

  readonly byId = (h: XOfficialHandle) => h.id;
  readonly columns = computed<DataTableColumn<XOfficialHandle>[]>(() => [
    { key: 'kind', header: this.i18n.t('Office'), sortable: true, value: (h) => this.i18n.t(this.kindLabel(h.kind)) },
    { key: 'name', header: this.i18n.t('Name'), sortable: true },
    { key: 'handle', header: this.i18n.t('X handle'), sortable: true },
    { key: 'status', header: this.i18n.t('Status'), sortable: true },
  ]);

  readonly counts = computed(() => {
    const c = { verified: 0, candidate: 0, unresolved: 0 };
    for (const h of this.items()) c[h.status as keyof typeof c]++;
    return c;
  });
  readonly filtered = computed(() => {
    const q = this.query().trim();
    return this.items().filter((h) =>
      (!this.kindFilter() || h.kind === this.kindFilter()) &&
      (!this.statusFilter() || h.status === this.statusFilter()) &&
      (!q || String(h.acNumber) === q || matchesQuery(q, h.name, h.handle)));
  });
  readonly state = computed<AsyncState>(() => (this.loading() ? 'loading' : this.failed() ? 'error' : 'ready'));

  constructor() { this.load(); }

  kindLabel(kind: string): string { return KINDS.find((k) => k.value === kind)?.label ?? kind; }
  statusLabel(s: string): string { return s === 'verified' ? 'Verified' : s === 'candidate' ? 'Candidate' : 'Unresolved'; }
  badge(s: string): 'resolved' | 'pending' | 'outline' { return s === 'verified' ? 'resolved' : s === 'candidate' ? 'pending' : 'outline'; }
  toggleStatus(s: StatusFilter): void { this.statusFilter.set(this.statusFilter() === s ? '' : s); }

  edit(h: XOfficialHandle | null): void {
    const f = h ? structuredClone(h) : blank();
    this.sources = f.sourceUrls.join('\n');
    this.form.set(f);
  }

  save(): void {
    const f = this.form();
    if (!f || this.saving()) return;
    f.sourceUrls = this.sources.split('\n').map((s) => s.trim()).filter(Boolean);
    f.acNumber = Number(f.acNumber) || 0;
    this.saving.set(true);
    this.api.saveOfficial(f).subscribe({
      next: () => { this.saving.set(false); this.form.set(null); this.toast.success(this.i18n.t('Saved.')); this.load(); },
      error: (e: { error?: { error?: string } }) => { this.saving.set(false); this.toast.error(e.error?.error || this.i18n.t('Could not save this record.')); },
    });
  }

  load(): void {
    this.loading.set(true);
    this.failed.set(false);
    this.api.officials().subscribe({
      next: (r) => { this.items.set(r); this.loading.set(false); },
      error: () => { this.loading.set(false); this.failed.set(true); },
    });
  }
}
