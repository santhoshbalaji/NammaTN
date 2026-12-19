import { ChangeDetectionStrategy, Component, DestroyRef, computed, inject, signal } from '@angular/core';
import { LucideArrowUpRight, LucideRefreshCw } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import type { BudgetRolloverDataset, BudgetWatchDocument, BudgetWatchSource, BudgetRollover } from '../../core/api/generated/models';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { DialogComponent } from '../../ui/dialog.component';
import { DirectoryPageComponent } from '../../ui/directory-page.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { ToastService } from '../../ui/toast.service';
import { AdminNavComponent } from './admin-nav.component';
import { injectAdminI18n } from './admin.i18n';
import { BudgetRolloverService } from './budget-rollover.service';

const DATASET_LABEL: Record<string, string> = {
  demand_books: 'Demand books',
  speech: 'Budget speech',
  citizen_budget: 'Citizen budget',
  mtfp: 'Medium Term Fiscal Plan',
  works_books: 'Works books (Pub 58, 59, 67)',
  pub60: 'Receipts book (Pub 60)',
  policy_notes: 'Policy Notes',
  cag_appropriation: 'CAG Appropriation Accounts',
  cag_finance: 'CAG Finance Accounts',
  rbi_state_finances: 'RBI State Finances study',
};

const SOURCE_LABEL: Record<string, string> = {
  'budget-finance-publications': 'Finance Department: budget publications',
  'budget-finance-speech': 'Finance Department: budget speech',
  'budget-finance-mtfp': 'Finance Department: fiscal plan',
  'budget-policy-notes': 'Policy Notes on cms.tn.gov.in',
  'budget-cag-appropriation': 'CAG: Appropriation Accounts',
  'budget-cag-finance': 'CAG: Finance Accounts',
  'budget-rbi-state-finances': 'Reserve Bank of India: State Finances',
};

/** Documents shown in the table itself; the rest are in the dialog. */
const INLINE_DOCS = 2;
const POLL_MS = 10_000;

/**
 * Budget rollover (`/admin/budget-rollover`): what the budget watcher has
 * found for the next budget year on the official sites, dataset by dataset,
 * with the checks each file passed and what to do next. The watcher only
 * detects; nothing here ingests or publishes.
 */
@Component({
  selector: 'app-admin-budget-rollover',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    DirectoryPageComponent, PageHeaderComponent, AdminNavComponent, AsyncComponent, DataTableComponent, DataTableCellDirective,
    DialogComponent, NoticeComponent, HlmBadge, HlmButton, LucideArrowUpRight, LucideRefreshCw,
  ],
  template: `
    <ui-directory-page>
      <ui-page-header class="dp-head" [bordered]="false" [title]="i18n.t('Budget rollover')"
        [description]="i18n.t('Next year’s budget documents found on the official sites. A file counts when it is a real PDF over 50 KB and two checks in a row find it. Nothing is ingested or published from this page.')">
        <button actions hlmBtn variant="outline" size="sm" type="button" (click)="runNow()" [disabled]="running()">
          <svg lucideRefreshCw class="h-4 w-4" aria-hidden="true"></svg>{{ running() ? i18n.t('Checking…') : i18n.t('Check now') }}
        </button>
      </ui-page-header>
      <app-admin-nav active="budget-rollover" />

      <ui-async [state]="state()" [skeletonRows]="6" [errorText]="i18n.t('Could not load the budget watch.')" (retry)="load()">
        @if (data(); as d) {
          <p class="br-muted br-year">{{ i18n.tf('Watching for budget {year}.', { year: d.targetYear }) }}</p>
          @if (!d.scheduled) {
            <ui-notice class="dp-notice" tone="muted">
              {{ i18n.t('Automatic checks are off on this server (BUDGET_WATCH_ENABLED). “Check now” still works.') }}
            </ui-notice>
          }
          @if (unreachable().length) {
            <ui-notice class="dp-notice" tone="warn" [title]="i18n.t('Some official sites could not be read')">
              <ul class="br-plain">
                @for (s of unreachable(); track s.key) {
                  <li>{{ sourceName(s) }}: {{ i18n.tf('unreachable since {when}', { when: when(s.failingSince!) }) }}</li>
                }
              </ul>
            </ui-notice>
          }

          <ui-data-table class="br-table" [columns]="columns()" [rows]="d.datasets" [paginate]="false"
            [caption]="i18n.t('Budget documents by dataset')">
            <ng-template uiCell="dataset" let-r>
              <div class="br-name">
                <strong>{{ datasetName(r) }}</strong><span class="br-muted">{{ r.fiscalYear }}</span>
                <span hlmBadge [variant]="stateVariant(r)">{{ stateLabel(r) }}</span>
              </div>
            </ng-template>
            <ng-template uiCell="documents" let-r>
              <div class="br-docs">
                @for (doc of r.documents.slice(0, inline); track doc.url) {
                  <a class="br-link" [href]="doc.url" target="_blank" rel="noopener">{{ doc.title }}
                    <svg lucideArrowUpRight class="h-3 w-3" aria-hidden="true"></svg></a>
                } @empty { <span class="br-muted">—</span> }
                @if (r.documents.length > inline) {
                  <button hlmBtn variant="ghost" size="xs" type="button" (click)="open(r)">
                    {{ i18n.tf('All {n} documents', { n: r.documents.length }) }}</button>
                } @else if (r.documents.length) {
                  <button hlmBtn variant="ghost" size="xs" type="button" (click)="open(r)">{{ i18n.t('Details') }}</button>
                }
              </div>
            </ng-template>
            <ng-template uiCell="first" let-r><span class="br-wrap br-short">{{ r.firstSeenAt ? when(r.firstSeenAt) : '—' }}</span></ng-template>
            <ng-template uiCell="checks" let-r><span class="br-wrap br-short">{{ checks(r) }}</span></ng-template>
            <ng-template uiCell="next" let-r><span class="br-wrap br-next">{{ i18n.t(r.nextAction) }}</span></ng-template>
          </ui-data-table>

          <section class="dp-section">
            <h2 class="br-h2">{{ i18n.t('Watched sources') }}</h2>
            <ui-data-table [columns]="sourceColumns()" [rows]="d.sources" [paginate]="false" [caption]="i18n.t('Watched sources')">
              <ng-template uiCell="source" let-s>
                <a class="br-link br-wrap" [href]="s.url" target="_blank" rel="noopener">{{ sourceName(s) }}</a>
              </ng-template>
              <ng-template uiCell="status" let-s>
                @if (s.failingSince) {
                  <span hlmBadge variant="critical">{{ i18n.tf('unreachable since {when}', { when: when(s.failingSince) }) }}</span>
                  <span class="br-wrap br-muted">{{ s.lastError }}</span>
                } @else if (s.lastSuccessAt) {
                  <span class="br-muted">{{ i18n.tf('Read {when}', { when: when(s.lastSuccessAt) }) }}</span>
                } @else {
                  <span class="br-muted">{{ i18n.t('Not checked yet') }}</span>
                }
              </ng-template>
              <ng-template uiCell="found" let-s>{{ s.lastSuccessAt ? i18n.tf('{n} read · {m} for this year', { n: s.lastItems, m: s.lastMatches }) : '—' }}</ng-template>
            </ui-data-table>
          </section>
        }
      </ui-async>

      <ui-dialog [(open)]="dialogOpen" size="lg" [title]="selected() ? datasetName(selected()!) + ' ' + selected()!.fiscalYear : ''"
        [description]="i18n.t('Each file with the checks it passed. The fingerprint (SHA-256) shows when a file is replaced.')">
        @if (selected(); as r) {
          <ul class="br-plain br-list">
            @for (doc of r.documents; track doc.url) {
              <li>
                <a class="br-link" [href]="doc.url" target="_blank" rel="noopener">{{ doc.title }}
                  <svg lucideArrowUpRight class="h-3 w-3" aria-hidden="true"></svg></a>
                <span class="br-meta">
                  <span hlmBadge [variant]="docVariant(doc)">{{ i18n.t(docStatus(doc)) }}</span>
                  @if (doc.checkError) { <span class="br-error">{{ doc.checkError }}</span> }
                  @if (doc.listingOnly) { <span class="br-muted">{{ i18n.t('Seen in the listing only: the file host blocks automated checks.') }}</span> }
                  @else if (doc.sha256) { <span class="br-muted">{{ size(doc.sizeBytes) }} · {{ doc.sha256.slice(0, 12) }}</span> }
                  <span class="br-muted">{{ i18n.tf('First seen {when}', { when: when(doc.firstSeenAt) }) }}</span>
                  @if (doc.changedAt) { <span class="br-muted">{{ i18n.tf('Replaced {when}', { when: when(doc.changedAt) }) }}</span> }
                </span>
              </li>
            }
          </ul>
        }
      </ui-dialog>
    </ui-directory-page>
  `,
  styles: [`
    .br-year { margin: var(--ds-space-md) 0 0; }
    .br-table { margin-top: var(--ds-space-md); }
    .br-h2 { margin: var(--ds-space-xl) 0 var(--ds-space-sm); font-size: var(--ds-text-section-title); font-weight: 700; color: var(--text-primary); }
    .br-muted { font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .br-error { font-size: var(--ds-text-meta); color: var(--status-critical-fg); overflow-wrap: anywhere; }
    .br-name { display: flex; flex-direction: column; align-items: flex-start; gap: var(--ds-space-2xs); min-width: 9rem; max-width: 12rem; white-space: normal; }
    .br-docs { display: flex; flex-direction: column; align-items: flex-start; gap: var(--ds-space-2xs); min-width: 10rem; max-width: 14rem; white-space: normal; }
    .br-wrap { display: block; white-space: normal; min-width: 8rem; overflow-wrap: anywhere; }
    .br-short { min-width: 5rem; }
    .br-next { min-width: 11rem; }
    .br-link { color: var(--text-brand); font-weight: 600; overflow-wrap: anywhere; }
    .br-link svg { display: inline; }
    .br-plain { margin: 0; padding: 0; list-style: none; }
    .br-list { display: flex; flex-direction: column; gap: var(--ds-space-sm); max-height: 60vh; overflow-y: auto; }
    .br-list li { display: flex; flex-direction: column; gap: var(--ds-space-2xs); padding-bottom: var(--ds-space-sm); border-bottom: 1px solid var(--border-soft); }
    .br-meta { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-2xs) var(--ds-space-xs); }
  `],
})
export class AdminBudgetRolloverComponent {
  readonly i18n = injectAdminI18n();
  private readonly api = inject(BudgetRolloverService);
  private readonly toast = inject(ToastService);

  readonly inline = INLINE_DOCS;
  readonly data = signal<BudgetRollover | null>(null);
  readonly loading = signal(true);
  readonly failed = signal(false);
  readonly running = signal(false);
  readonly dialogOpen = signal(false);
  readonly selected = signal<BudgetRolloverDataset | null>(null);
  private timer: ReturnType<typeof setTimeout> | undefined;

  readonly state = computed<AsyncState>(() => (this.loading() ? 'loading' : this.failed() ? 'error' : 'ready'));
  readonly unreachable = computed(() => (this.data()?.sources ?? []).filter((s) => !!s.failingSince));
  readonly columns = computed<DataTableColumn<BudgetRolloverDataset>[]>(() => [
    { key: 'dataset', header: this.i18n.t('Dataset and state') },
    { key: 'documents', header: this.i18n.t('Documents') },
    { key: 'first', header: this.i18n.t('First seen') },
    { key: 'checks', header: this.i18n.t('Checks passed') },
    { key: 'next', header: this.i18n.t('Next action') },
  ]);
  readonly sourceColumns = computed<DataTableColumn<BudgetWatchSource>[]>(() => [
    { key: 'source', header: this.i18n.t('Source') },
    { key: 'status', header: this.i18n.t('Last check') },
    { key: 'found', header: this.i18n.t('Documents') },
  ]);

  constructor() {
    inject(DestroyRef).onDestroy(() => clearTimeout(this.timer));
    this.load();
  }

  load(): void {
    clearTimeout(this.timer);
    this.loading.set(!this.data());
    this.failed.set(false);
    this.api.status().subscribe({
      next: (d) => {
        this.data.set(d);
        this.running.set(d.running);
        this.loading.set(false);
        if (d.running) this.poll();
      },
      error: () => {
        this.loading.set(false);
        // Keep what is on screen when a background refresh fails.
        if (!this.data()) this.failed.set(true);
        else this.running.set(false);
      },
    });
  }

  private poll(): void {
    clearTimeout(this.timer);
    this.timer = setTimeout(() => this.load(), POLL_MS);
  }

  runNow(): void {
    this.running.set(true);
    this.api.runNow().subscribe({
      next: () => {
        this.toast.info(this.i18n.t('Checking the official sites now. This can take a few minutes.'));
        this.poll();
      },
      error: (e) => {
        this.running.set(false);
        this.toast.error(this.i18n.t(e?.status === 429
          ? 'Too many checks. Please try again later.'
          : 'A check is already running, or it could not start.'));
      },
    });
  }

  open(r: BudgetRolloverDataset): void {
    this.selected.set(r);
    this.dialogOpen.set(true);
  }

  datasetName(r: BudgetRolloverDataset): string {
    return this.i18n.t(DATASET_LABEL[r.key] ?? r.key);
  }

  sourceName(s: BudgetWatchSource): string {
    return this.i18n.t(SOURCE_LABEL[s.key] ?? s.name);
  }

  stateLabel(r: BudgetRolloverDataset): string {
    switch (r.state) {
      case 'detected': return this.i18n.t('Detected');
      case 'arriving': return this.i18n.tf('Arriving ({n}/{total})', { n: r.found, total: r.expected });
      case 'changed': return this.i18n.t('Changed');
      default: return this.i18n.t('Not found yet');
    }
  }

  stateVariant(r: BudgetRolloverDataset): 'resolved' | 'pending' | 'critical' | 'outline' {
    return r.state === 'detected' ? 'resolved' : r.state === 'arriving' ? 'pending' : r.state === 'changed' ? 'critical' : 'outline';
  }

  /** "3 of 4 files · 55 of 57" — files confirmed, and the set covered. */
  checks(r: BudgetRolloverDataset): string {
    if (!r.documents.length) return '—';
    const ok = r.documents.filter((d) => !!d.confirmedAt).length;
    let text = this.i18n.tf('{n} of {total} files', { n: ok, total: r.documents.length });
    if (r.expected) text += ' · ' + this.i18n.tf('{n} of {total} expected', { n: r.found, total: r.expected });
    return text;
  }

  docStatus(doc: BudgetWatchDocument): string {
    if (doc.changedAt) return 'Changed';
    if (doc.confirmedAt) return 'Passed all checks';
    return doc.checkError ? 'Failed the checks' : 'Seen once';
  }

  docVariant(doc: BudgetWatchDocument): 'resolved' | 'pending' | 'critical' {
    if (doc.changedAt) return 'critical';
    if (doc.confirmedAt) return 'resolved';
    return doc.checkError ? 'critical' : 'pending';
  }

  size(bytes: number): string {
    return bytes >= 1 << 20 ? `${(bytes / (1 << 20)).toFixed(1)} MB` : `${Math.round(bytes / 1024)} KB`;
  }

  when(iso: string): string {
    return new Intl.DateTimeFormat(this.i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' }).format(new Date(iso));
  }
}
