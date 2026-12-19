import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { LucideRefreshCw } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { ToastService } from '../../ui/toast.service';
import { AdminNavComponent } from './admin-nav.component';
import { injectAdminI18n } from './admin.i18n';
import { OfficerUpdatesService, type OfficerChange, type OfficerRefreshRun, type OfficerUpdates } from './officer-updates.service';

const SOURCE_LABEL: Record<string, string> = {
  police: 'Police',
  collector: 'District Collectors',
  department: 'Departments',
  hod: 'Heads of department',
  constitutional: 'Constitutional heads',
};

/**
 * Officer updates (`/admin/officer-updates`): every week the backend re-reads
 * who holds which post from the official public pages (police.tn.gov.in
 * Contact Us, tn.gov.in) and lists what changed here, so staff can spot
 * transfers and check anything that looks wrong. Phone numbers are not part of
 * this: they are fetched live from the official pages and never stored.
 */
@Component({
  selector: 'app-admin-officer-updates',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    DashboardPageComponent, PageHeaderComponent, AdminNavComponent, AsyncComponent, DataTableComponent, DataTableCellDirective,
    FilterChipsComponent, NoticeComponent, HlmBadge, HlmButton, LucideRefreshCw,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [bordered]="false" [title]="i18n.t('Officer updates')"
        [description]="i18n.t('Every week NammaTN re-reads who holds which post from the official public pages (police.tn.gov.in and tn.gov.in) and lists what changed. Phone numbers are not stored: they are read live from the same pages.')">
        <button actions hlmBtn variant="outline" size="sm" type="button" (click)="runNow()" [disabled]="running()">
          <svg lucideRefreshCw class="h-4 w-4" aria-hidden="true"></svg>{{ running() ? i18n.t('Refreshing…') : i18n.t('Refresh now') }}
        </button>
      </ui-page-header>
      <app-admin-nav active="officer-updates" />

      <ui-async [state]="state()" [skeletonRows]="4" [errorText]="i18n.t('Could not load officer updates.')" (retry)="load()"
        [emptyText]="i18n.t('No refresh has run yet. The first one runs within an hour of deploy, or use Refresh now.')">
        @if (data(); as d) {
          @if (d.nextRefresh) { <p class="ou-muted">{{ i18n.tf('Next weekly refresh: {when}', { when: when(d.nextRefresh) }) }}</p> }

          <ui-filter-chips controlled [options]="runChips()" [value]="'' + d.runId" [ariaLabel]="i18n.t('Refresh runs')" (picked)="pickRun($event)" />

          @if (selected(); as r) {
            <div class="ou-run">
              <span hlmBadge [variant]="statusVariant(r)">{{ i18n.t(statusLabel(r)) }}</span>
              <span class="ou-muted">{{ i18n.t(r.trigger === 'manual' ? 'Run by staff' : 'Weekly') }} · {{ when(r.startedAt) }}</span>
              @if (r.reviewedAt) {
                <span hlmBadge variant="resolved">{{ i18n.t('Checked') }}</span>
              } @else if (r.status !== 'running' && r.changes > 0) {
                <button hlmBtn size="sm" type="button" (click)="markReviewed(r)" [disabled]="busy()">{{ i18n.t('Mark as checked') }}</button>
              }
            </div>
            @if (problems(r).length) {
              <ui-notice tone="warn" [title]="i18n.t('Some pages could not be read; what they had before was kept')">
                <ul class="ou-problems">@for (p of problems(r); track p) { <li>{{ p }}</li> }</ul>
              </ui-notice>
            }
            @if (r.status === 'failed' && r.error) {
              <ui-notice tone="critical" [title]="i18n.t('The refresh failed')">{{ r.error }}</ui-notice>
            }

            @if (d.changes.length) {
              <ui-filter-chips controlled [options]="sourceChips()" [value]="source()" [ariaLabel]="i18n.t('Source')" (picked)="source.set($event)" />
              <ui-data-table [columns]="columns()" [rows]="shown()" [pageSize]="25" [pageSizes]="[25, 50, 100]"
                [caption]="i18n.t('What changed')" [emptyText]="i18n.t('No changes in this group.')">
                <ng-template uiCell="change" let-c>
                  <span hlmBadge [variant]="c.change === 'changed' ? 'pending' : c.change === 'added' ? 'civic' : 'outline'">{{ i18n.t(changeLabel(c)) }}</span>
                </ng-template>
                <ng-template uiCell="who" let-c>
                  @if (c.change === 'changed') { <span class="ou-old">{{ c.oldName }}</span> → <strong>{{ c.newName }}</strong> }
                  @else if (c.change === 'added') { <strong>{{ c.newName }}</strong> }
                  @else { <span class="ou-old">{{ c.oldName }}</span> }
                </ng-template>
              </ui-data-table>
            } @else if (r.status !== 'running') {
              <p class="ou-muted">{{ i18n.t('No one changed post in this refresh.') }}</p>
            }
          }
        }
      </ui-async>
    </ui-dashboard-page>
  `,
  styles: [`
    .ou-muted { margin: 0 0 var(--ds-space-sm); font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .ou-run { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-xs) var(--ds-space-sm); margin: var(--ds-space-sm) 0; }
    .ou-run .ou-muted { margin: 0; }
    .ou-problems { margin: 0; padding-left: 1.1rem; }
    .ou-old { color: var(--text-secondary); text-decoration: line-through; }
  `],
})
export class AdminOfficerUpdatesComponent {
  readonly i18n = injectAdminI18n();
  private readonly api = inject(OfficerUpdatesService);
  private readonly toast = inject(ToastService);

  readonly data = signal<OfficerUpdates | null>(null);
  readonly loading = signal(true);
  readonly failed = signal(false);
  readonly busy = signal(false);
  readonly running = signal(false);
  readonly source = signal('all');

  readonly state = computed<AsyncState>(() =>
    this.loading() ? 'loading' : this.failed() ? 'error' : this.data()?.runs.length ? 'ready' : 'empty');
  readonly selected = computed(() => {
    const d = this.data();
    return d?.runs.find((r) => r.id === d.runId) ?? null;
  });
  readonly runChips = computed<FilterChipOption[]>(() =>
    (this.data()?.runs ?? []).filter((r) => r.status !== 'running').map((r) => ({
      value: '' + r.id,
      label: this.day(r.startedAt),
      count: r.changes,
    })));
  readonly sourceChips = computed<FilterChipOption[]>(() => {
    const counts = new Map<string, number>();
    for (const c of this.data()?.changes ?? []) counts.set(c.source, (counts.get(c.source) ?? 0) + 1);
    return [
      { value: 'all', label: this.i18n.t('All'), count: this.data()?.changes.length ?? 0 },
      ...[...counts].map(([k, n]) => ({ value: k, label: this.i18n.t(SOURCE_LABEL[k] ?? k), count: n })),
    ];
  });
  readonly shown = computed(() => {
    const s = this.source();
    const all = this.data()?.changes ?? [];
    return s === 'all' ? all : all.filter((c) => c.source === s);
  });
  readonly columns = computed<DataTableColumn<OfficerChange>[]>(() => [
    { key: 'scope', header: this.i18n.t('Office / district / department'), sortable: true },
    { key: 'post', header: this.i18n.t('Post'), sortable: true },
    { key: 'change', header: this.i18n.t('Change'), value: (c) => c.change },
    { key: 'who', header: this.i18n.t('Who'), value: (c) => c.newName || c.oldName },
  ]);

  constructor() {
    this.load();
  }

  load(runId?: number): void {
    this.loading.set(!this.data());
    this.failed.set(false);
    this.api.updates(runId).subscribe({
      next: (d) => { this.data.set(d); this.running.set(d.running); this.loading.set(false); },
      error: () => { this.failed.set(true); this.loading.set(false); },
    });
  }

  pickRun(v: string): void {
    this.source.set('all');
    this.load(Number(v));
  }

  when(iso: string): string {
    return new Intl.DateTimeFormat(this.i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' }).format(new Date(iso));
  }

  private day(iso: string): string {
    return new Intl.DateTimeFormat(this.i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN', { day: 'numeric', month: 'short' }).format(new Date(iso));
  }

  statusLabel(r: OfficerRefreshRun): string {
    return { running: 'Running', ok: 'All pages read', partial: 'Some pages not read', failed: 'Failed' }[r.status] ?? r.status;
  }

  statusVariant(r: OfficerRefreshRun): 'resolved' | 'pending' | 'critical' | 'outline' {
    return r.status === 'ok' ? 'resolved' : r.status === 'partial' ? 'pending' : r.status === 'failed' ? 'critical' : 'outline';
  }

  changeLabel(c: OfficerChange): string {
    return c.change === 'changed' ? 'New holder' : c.change === 'added' ? 'Added' : 'No longer listed';
  }

  problems(r: OfficerRefreshRun): string[] {
    const p = r.summary?.['problems'];
    return Array.isArray(p) ? p.map(String) : [];
  }

  markReviewed(r: OfficerRefreshRun): void {
    this.busy.set(true);
    this.api.markReviewed(r.id).subscribe({
      next: () => { this.busy.set(false); this.toast.success(this.i18n.t('Marked as checked.')); this.load(r.id); },
      error: () => { this.busy.set(false); this.toast.error(this.i18n.t('Could not update. Please try again.')); },
    });
  }

  runNow(): void {
    this.running.set(true);
    this.api.runNow().subscribe({
      next: () => {
        this.toast.info(this.i18n.t('Re-reading the official pages now. The changes appear here in a minute or two.'));
        setTimeout(() => this.load(), 90_000);
      },
      error: () => { this.running.set(false); this.toast.error(this.i18n.t('A refresh is already running, or it could not start.')); },
    });
  }
}
