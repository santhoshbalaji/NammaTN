import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { LucideArrowUpRight } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCheckbox } from '@spartan-ng/helm/checkbox';
import { HlmCollapsibleImports } from '@spartan-ng/helm/collapsible';
import { HlmLabel } from '@spartan-ng/helm/label';
import {
  AnnouncementReviewService, type AnnouncementAmount, type AnnouncementCandidate, type AnnouncementCandidateStatus,
} from '../../core/budget/announcement-review.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PromptService } from '../../ui/prompt.service';
import { SelectDirective } from '../../ui/select.directive';
import { ToastService } from '../../ui/toast.service';
import { pdfPageUrl, pdfPages } from '../budget/policy-note-table';
import { AdminNavComponent } from './admin-nav.component';
import { injectAdminI18n } from './admin.i18n';

/**
 * Budget announcement review (`/admin/budget-announcements`): announcements
 * drafted from a budget speech. A staff member opens the speech page, compares
 * the draft, and only then publishes it as a budget announcement for its year.
 * A draft whose content later changes is withdrawn and comes back here.
 */
@Component({
  selector: 'app-admin-budget-announcements-review',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    FormsModule, DashboardPageComponent, PageHeaderComponent, AdminNavComponent, AsyncComponent, FilterChipsComponent, ListCardComponent,
    SelectDirective, HlmBadge, HlmButton, HlmCheckbox, HlmCollapsibleImports, HlmLabel, LucideArrowUpRight,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [bordered]="false" [title]="i18n.t('Budget announcement review')"
        [description]="i18n.t('Announcements drafted from the budget speech. Open the speech page, compare every detail, and publish only an exact match. Published announcements appear on the public budget and announcement pages for their year.')" />
      <app-admin-nav active="budget-announcements" />

      <div class="ba-bar">
        <ui-filter-chips controlled [options]="chips()" [value]="status()" [ariaLabel]="i18n.t('Status')" (picked)="setStatus($event)" />
        @if (years().length > 1) {
          <label class="ba-year"><span hlmLabel class="sr-only">{{ i18n.t('Budget year') }}</span>
            <select hlmSelect [ngModel]="year()" (ngModelChange)="year.set($event)" [attr.aria-label]="i18n.t('Budget year')">
              <option value="">{{ i18n.t('All budget years') }}</option>
              @for (y of years(); track y) { <option [value]="y">{{ y }}</option> }
            </select>
          </label>
        }
      </div>

      <ui-async [state]="state()" [skeletonRows]="3" [errorText]="i18n.t('Could not load the review queue.')" (retry)="load()"
        [emptyText]="i18n.t('Nothing here.')">
        <ul class="ba-list">
          @for (a of shown(); track a.id) {
            <li>
              <ui-list-card [level]="3" [title]="a.title">
                <ng-container badges>
                  <span hlmBadge variant="outline">{{ a.fiscalYear }} · {{ a.registryId }}</span>
                  <span hlmBadge variant="outline">{{ a.departmentSlug }}</span>
                  @if (a.resubmitted) { <span hlmBadge variant="pending">{{ i18n.t('Changed since review') }}</span> }
                </ng-container>
                <dl class="ba-facts">
                  <div><dt>{{ i18n.t('Provided this year') }}</dt><dd>{{ amount(a.currentYearAmount) }}</dd></div>
                  <div><dt>{{ i18n.t('Total project cost') }}</dt><dd>{{ amount(a.totalProjectCost) }}</dd></div>
                  @if (a.demandNo) { <div><dt>{{ i18n.t('Demand') }}</dt><dd>{{ a.demandNo }}</dd></div> }
                  @if (a.announcementType) { <div><dt>{{ i18n.t('Announcement type') }}</dt><dd>{{ a.announcementType }}</dd></div> }
                  @if (a.targetScope) { <div><dt>{{ i18n.t('Target') }}</dt><dd>{{ a.targetScope }}</dd></div> }
                  @if (a.geography) { <div><dt>{{ i18n.t('Geography') }}</dt><dd>{{ a.geography }}</dd></div> }
                  @if (a.districtSlugs.length) { <div><dt>{{ i18n.t('Districts') }}</dt><dd>{{ a.districtSlugs.join(', ') }} ({{ a.districtMappingNote }})</dd></div> }
                  @if (a.speechReference) { <div><dt>{{ i18n.t('Speech reference') }}</dt><dd>{{ a.speechReference }}</dd></div> }
                  @if (a.nonAdditive) { <div><dt>{{ i18n.t('Adding up') }}</dt><dd>{{ i18n.t('Repeats money counted elsewhere; not added to totals') }}</dd></div> }
                  @if (a.reconciliationNote) { <div><dt>{{ i18n.t('Difference from the demand book') }}</dt><dd>{{ a.reconciliationNote }}</dd></div> }
                </dl>
                @if (a.sourceText) {
                  <hlm-collapsible>
                    <button hlmCollapsibleTrigger hlmBtn variant="ghost" size="xs" type="button">{{ i18n.t('Text read from the speech') }}</button>
                    <hlm-collapsible-content><pre class="ba-source">{{ a.sourceText }}</pre></hlm-collapsible-content>
                  </hlm-collapsible>
                }
                @if (a.reviewNote) { <p class="ba-muted">{{ i18n.t('Note') }}: {{ a.reviewNote }}</p> }
                <ng-container meta>
                  <a class="ba-link" [href]="pageUrl(a)" target="_blank" rel="noopener">{{ i18n.t('Open the PDF at') }} {{ pages(a) }} <svg lucideArrowUpRight class="h-3 w-3" aria-hidden="true"></svg></a>
                </ng-container>
                @if (a.status === 'pending') {
                  <div class="ba-actions">
                    <label class="ba-check">
                      <hlm-checkbox [checked]="checked().has(a.id)" (checkedChange)="setChecked(a.id, $event)" />
                      <span>{{ i18n.t('I compared this announcement with the speech page and it matches.') }}</span>
                    </label>
                    <button hlmBtn size="sm" type="button" (click)="approve(a)" [disabled]="busy() || !checked().has(a.id)">{{ i18n.t('Publish') }}</button>
                    <button hlmBtn variant="ghost" size="sm" type="button" (click)="reject(a)" [disabled]="busy()">{{ i18n.t('Reject') }}</button>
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
    .ba-bar { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--ds-space-sm); }
    .ba-year { min-width: 12rem; }
    .ba-list { list-style: none; margin: var(--ds-space-sm) 0 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-sm); }
    .ba-facts { margin: 0; display: grid; grid-template-columns: repeat(auto-fit, minmax(14rem, 1fr)); gap: var(--ds-space-xs) var(--ds-space-sm); font-size: var(--ds-text-meta); }
    .ba-facts dt { color: var(--text-secondary); }
    .ba-facts dd { margin: 0; color: var(--text-primary); overflow-wrap: anywhere; }
    .ba-muted { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .ba-link { display: inline-flex; align-items: center; gap: 0.25rem; color: var(--text-brand); font-weight: 600; overflow-wrap: anywhere; }
    .ba-source { margin: var(--ds-space-2xs) 0 0; padding: var(--ds-space-xs); max-height: 18rem; overflow: auto; font-size: var(--ds-text-micro); line-height: 1.4;
      background: var(--surface-muted); border: 1px solid var(--border-soft); border-radius: var(--ds-radius-sm); white-space: pre-wrap; }
    .ba-actions { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-xs) var(--ds-space-sm); margin-top: var(--ds-space-xs); }
    .ba-check { display: inline-flex; align-items: center; gap: var(--ds-space-xs); font-size: var(--ds-text-meta); color: var(--text-primary); flex: 1 1 16rem; }
  `],
})
export class AdminBudgetAnnouncementsReviewComponent {
  readonly i18n = injectAdminI18n();
  private readonly api = inject(AnnouncementReviewService);
  private readonly toast = inject(ToastService);
  private readonly prompt = inject(PromptService);

  readonly status = signal<AnnouncementCandidateStatus>('pending');
  readonly year = signal('');
  readonly items = signal<AnnouncementCandidate[]>([]);
  readonly counts = signal<Record<string, number>>({});
  readonly checked = signal<ReadonlySet<number>>(new Set());
  readonly loading = signal(true);
  readonly failed = signal(false);
  readonly busy = signal(false);

  readonly years = computed(() => [...new Set(this.items().map((a) => a.fiscalYear))].sort().reverse());
  readonly shown = computed(() => {
    const y = this.year();
    return y ? this.items().filter((a) => a.fiscalYear === y) : this.items();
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

  /** The amount as drafted, in the unit the speech states it in. */
  amount(a: AnnouncementAmount | null | undefined): string {
    if (!a) return this.i18n.t('Not stated');
    const value = a.value.toLocaleString('en-IN', { maximumFractionDigits: 2 });
    return this.i18n.tf(a.unit === 'INR lakh' ? '₹{value} lakh' : '₹{value} crore', { value });
  }

  pages(a: AnnouncementCandidate): string { return pdfPages(a.page, 0); }
  pageUrl(a: AnnouncementCandidate): string { return pdfPageUrl(a.sourceUrl, a.page); }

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
        if (this.year() && !r.items.some((a) => a.fiscalYear === this.year())) this.year.set('');
        this.loading.set(false);
      },
      error: () => { this.failed.set(true); this.loading.set(false); },
    });
  }

  approve(a: AnnouncementCandidate): void {
    if (this.busy() || !this.checked().has(a.id)) return;
    this.busy.set(true);
    this.api.approve(a.id, '', true).subscribe({
      next: () => {
        this.busy.set(false);
        this.setChecked(a.id, false);
        this.toast.success(this.i18n.t('Published as a budget announcement.'));
        this.load();
      },
      error: (e) => {
        this.busy.set(false);
        this.toast.error(e?.error?.error ?? this.i18n.t('Could not update. Please try again.'));
      },
    });
  }

  async reject(a: AnnouncementCandidate): Promise<void> {
    const note = await this.prompt.ask({
      title: this.i18n.t('Reject this announcement'),
      message: a.title,
      label: this.i18n.t('What does not match (kept for the record, not public)'),
      confirmLabel: this.i18n.t('Reject'),
    });
    if (note === null) return;
    this.busy.set(true);
    this.api.reject(a.id, note).subscribe({
      next: () => { this.busy.set(false); this.toast.success(this.i18n.t('Rejected.')); this.load(); },
      error: () => { this.busy.set(false); this.toast.error(this.i18n.t('Could not update. Please try again.')); },
    });
  }
}
