import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { LucideArrowUpRight } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCheckbox } from '@spartan-ng/helm/checkbox';
import { HlmCollapsibleImports } from '@spartan-ng/helm/collapsible';
import { HlmLabel } from '@spartan-ng/helm/label';
import { PolicyNoteReviewService, type PolicyNoteStatus, type PolicyNoteTable } from '../../core/budget/policy-note-review.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PromptService } from '../../ui/prompt.service';
import { SelectDirective } from '../../ui/select.directive';
import { ToastService } from '../../ui/toast.service';
import { PolicyNoteTableComponent } from '../budget/policy-note-table.component';
import { pdfPages, pdfPageUrl } from '../budget/policy-note-table';
import { AdminNavComponent } from './admin-nav.component';
import { injectAdminI18n } from './admin.i18n';

/**
 * Policy Note review (`/admin/policy-notes`): tables read from departments'
 * annual Policy Notes. Each is shown with its PDF page; a staff member opens
 * the page, compares every value, and only then publishes it on the
 * department's Budget tab. A table whose content later changes comes back
 * here as "changed since review".
 */
@Component({
  selector: 'app-admin-policy-notes-review',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    FormsModule, DashboardPageComponent, PageHeaderComponent, AdminNavComponent, AsyncComponent, FilterChipsComponent, ListCardComponent,
    SelectDirective, PolicyNoteTableComponent, HlmBadge, HlmButton, HlmCheckbox, HlmCollapsibleImports, HlmLabel, LucideArrowUpRight,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [bordered]="false" [title]="i18n.t('Policy Note review')"
        [description]="i18n.t('Tables read from each department’s Policy Note. Open the PDF page, compare every value, and publish only an exact match. Published tables appear on the department’s Budget & spending tab.')" />
      <app-admin-nav active="policy-notes" />

      <div class="pn-bar">
        <ui-filter-chips controlled [options]="chips()" [value]="status()" [ariaLabel]="i18n.t('Status')" (picked)="setStatus($event)" />
        @if (departments().length > 1) {
          <label class="pn-dept"><span hlmLabel class="sr-only">{{ i18n.t('Department') }}</span>
            <select hlmSelect [ngModel]="department()" (ngModelChange)="department.set($event)" [attr.aria-label]="i18n.t('Department')">
              <option value="">{{ i18n.t('All departments') }}</option>
              @for (d of departments(); track d) { <option [value]="d">{{ d }}</option> }
            </select>
          </label>
        }
      </div>

      <ui-async [state]="state()" [skeletonRows]="3" [errorText]="i18n.t('Could not load the review queue.')" (retry)="load()"
        [emptyText]="i18n.t('Nothing here.')">
        <ul class="pn-list">
          @for (t of shown(); track t.id) {
            <li>
              <ui-list-card [level]="3" [title]="t.title">
                <ng-container badges>
                  <span hlmBadge variant="outline">{{ t.departmentSlug }}</span>
                  <span hlmBadge variant="outline">{{ i18n.t('Policy Note') }} {{ t.noteYear }}</span>
                  @if (t.titleIsDescriptive) { <span hlmBadge variant="pending">{{ i18n.t('No printed caption') }}</span> }
                  @if (t.resubmitted) { <span hlmBadge variant="pending">{{ i18n.t('Changed since review') }}</span> }
                </ng-container>
                <p class="pn-muted">
                  @if (t.scope) { <span>{{ t.scope }}</span> }
                  @if (t.unit) { <span>{{ i18n.t('Unit') }}: {{ t.unit }}</span> }
                  @if (t.period) { <span>{{ t.period }}</span> }
                </p>
                @if (t.checks) { <p class="pn-muted">{{ i18n.t('Extraction check') }}: {{ t.checks }}</p> }
                <app-policy-note-table [columns]="t.columns" [cells]="t.rows" [caption]="t.title" />
                @if (t.notes) { <p class="pn-muted">{{ t.notes }}</p> }
                <hlm-collapsible>
                  <button hlmCollapsibleTrigger hlmBtn variant="ghost" size="xs" type="button">{{ i18n.t('Text read from the PDF') }}</button>
                  <hlm-collapsible-content><pre class="pn-source">{{ t.sourceText }}</pre></hlm-collapsible-content>
                </hlm-collapsible>
                @if (t.reviewNote) { <p class="pn-muted">{{ i18n.t('Note') }}: {{ t.reviewNote }}</p> }
                <ng-container meta>
                  <a class="pn-link" [href]="pageUrl(t)" target="_blank" rel="noopener">{{ i18n.t('Open the PDF at') }} {{ pages(t) }} <svg lucideArrowUpRight class="h-3 w-3" aria-hidden="true"></svg></a>
                  @if (t.printedPage) { <span>{{ i18n.t('printed page') }} {{ t.printedPage }}</span> }
                </ng-container>
                @if (t.status === 'pending') {
                  <div class="pn-actions">
                    <label class="pn-check">
                      <hlm-checkbox [checked]="checked().has(t.id)" (checkedChange)="setChecked(t.id, $event)" />
                      <span>{{ i18n.t('I compared every value with the PDF page and they match.') }}</span>
                    </label>
                    <button hlmBtn size="sm" type="button" (click)="approve(t)" [disabled]="busy() || !checked().has(t.id)">{{ i18n.t('Publish') }}</button>
                    <button hlmBtn variant="ghost" size="sm" type="button" (click)="reject(t)" [disabled]="busy()">{{ i18n.t('Reject') }}</button>
                  </div>
                }
              </ui-list-card>
            </li>
          }
        </ul>
      </ui-async>
    </ui-dashboard-page>
  `,
  styles: [`
    .pn-bar { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--ds-space-sm); }
    .pn-dept { min-width: 12rem; }
    .pn-list { list-style: none; margin: var(--ds-space-sm) 0 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-sm); }
    .pn-muted { margin: 0; display: flex; flex-wrap: wrap; gap: var(--ds-space-2xs) var(--ds-space-sm); font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .pn-link { display: inline-flex; align-items: center; gap: 0.25rem; color: var(--text-brand); font-weight: 600; overflow-wrap: anywhere; }
    .pn-source { margin: var(--ds-space-2xs) 0 0; padding: var(--ds-space-xs); max-height: 18rem; overflow: auto; font-size: var(--ds-text-micro); line-height: 1.4;
      background: var(--surface-muted); border: 1px solid var(--border-soft); border-radius: var(--ds-radius-sm); white-space: pre; }
    .pn-actions { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-xs) var(--ds-space-sm); margin-top: var(--ds-space-xs); }
    .pn-check { display: inline-flex; align-items: center; gap: var(--ds-space-xs); font-size: var(--ds-text-meta); color: var(--text-primary); flex: 1 1 16rem; }
  `],
})
export class AdminPolicyNotesReviewComponent {
  readonly i18n = injectAdminI18n();
  private readonly api = inject(PolicyNoteReviewService);
  private readonly toast = inject(ToastService);
  private readonly prompt = inject(PromptService);

  readonly status = signal<PolicyNoteStatus>('pending');
  readonly department = signal('');
  readonly items = signal<PolicyNoteTable[]>([]);
  readonly counts = signal<Record<string, number>>({});
  readonly checked = signal<ReadonlySet<number>>(new Set());
  readonly loading = signal(true);
  readonly failed = signal(false);
  readonly busy = signal(false);

  readonly departments = computed(() => [...new Set(this.items().map((t) => t.departmentSlug))].sort());
  readonly shown = computed(() => {
    const d = this.department();
    return d ? this.items().filter((t) => t.departmentSlug === d) : this.items();
  });
  readonly state = computed<AsyncState>(() =>
    this.loading() ? 'loading' : this.failed() ? 'error' : this.shown().length ? 'ready' : 'empty');
  readonly chips = computed<FilterChipOption[]>(() => {
    const c = this.counts();
    return [
      { value: 'pending', label: this.i18n.t('To review'), count: c['pending'] ?? 0 },
      { value: 'approved', label: this.i18n.t('Published'), count: c['approved'] ?? 0 },
      { value: 'rejected', label: this.i18n.t('Rejected'), count: c['rejected'] ?? 0 },
    ];
  });

  constructor() {
    this.load();
  }

  pages(t: PolicyNoteTable): string { return pdfPages(t.pdfPage, t.pdfPageEnd); }
  pageUrl(t: PolicyNoteTable): string { return pdfPageUrl(t.noteUrl, t.pdfPage); }

  setStatus(v: string): void {
    if (v !== 'pending' && v !== 'approved' && v !== 'rejected') return;
    this.status.set(v);
    this.load();
  }

  setChecked(id: number, on: boolean): void {
    const next = new Set(this.checked());
    if (on) next.add(id); else next.delete(id);
    this.checked.set(next);
  }

  load(): void {
    this.loading.set(true);
    this.failed.set(false);
    this.api.list(this.status()).subscribe({
      next: (r) => {
        this.items.set(r.items);
        this.counts.set(r.counts);
        if (this.department() && !r.items.some((t) => t.departmentSlug === this.department())) this.department.set('');
        this.loading.set(false);
      },
      error: () => { this.failed.set(true); this.loading.set(false); },
    });
  }

  approve(t: PolicyNoteTable): void {
    if (this.busy() || !this.checked().has(t.id)) return;
    this.busy.set(true);
    this.api.approve(t.id, '', true).subscribe({
      next: () => {
        this.busy.set(false);
        this.setChecked(t.id, false);
        this.toast.success(this.i18n.t('Published on the department’s Budget & spending tab.'));
        this.load();
      },
      error: (e) => {
        this.busy.set(false);
        this.toast.error(e?.error?.error ?? this.i18n.t('Could not update. Please try again.'));
      },
    });
  }

  async reject(t: PolicyNoteTable): Promise<void> {
    const note = await this.prompt.ask({
      title: this.i18n.t('Reject this table'),
      message: t.title,
      label: this.i18n.t('What does not match (kept for the record, not public)'),
      confirmLabel: this.i18n.t('Reject'),
    });
    if (note === null) return;
    this.busy.set(true);
    this.api.reject(t.id, note).subscribe({
      next: () => { this.busy.set(false); this.toast.success(this.i18n.t('Rejected.')); this.load(); },
      error: () => { this.busy.set(false); this.toast.error(this.i18n.t('Could not update. Please try again.')); },
    });
  }
}
