import { DatePipe, DecimalPipe } from '@angular/common';
import { ChangeDetectorRef, Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  LucideCircleUserRound,
  LucideDynamicIcon,
  LucideInbox,
  LucideLockKeyhole,
  LucideMail,
  LucideMessageSquareReply,
  LucideRefreshCw,
  LucideSearch,
  LucideSend,
} from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmLabel } from '@spartan-ng/helm/label';
import { HlmSpinner } from '@spartan-ng/helm/spinner';
import { HlmTextarea } from '@spartan-ng/helm/textarea';
import {
  ProductFeedbackAdminItem,
  ProductFeedbackSummary,
} from '../../core/api/generated/models';
import {
  FeedbackCategory,
  FeedbackIdentity,
  FeedbackPriority,
  FeedbackStatus,
} from '../../core/feedback/feedback.models';
import { FeedbackService } from '../../core/feedback/feedback.service';
import { injectAdminI18n } from './admin.i18n';
import { AppConfigService } from '../../core/config/app-config.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { EmptyStateComponent } from '../../ui/empty-state.component';
import { InputDirective } from '../../ui/input.directive';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PagerComponent } from '../../ui/pager.component';
import { SelectDirective } from '../../ui/select.directive';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { ToastService } from '../../ui/toast.service';
import { AdminNavComponent } from './admin-nav.component';

type BadgeVariant = 'reported' | 'pending' | 'verified' | 'resolved' | 'outline';

@Component({
  selector: 'app-admin-feedback',
  imports: [
    FormsModule,
    DatePipe,
    DecimalPipe,
    LucideDynamicIcon,
    DashboardPageComponent,
    PageHeaderComponent,
    AdminNavComponent,
    AsyncComponent,
    EmptyStateComponent,
    NoticeComponent,
    PagerComponent,
    StatTileComponent,
    InputDirective,
    SelectDirective,
    HlmBadge,
    HlmButton,
    HlmCard,
    HlmLabel,
    HlmSpinner,
    HlmTextarea,
  ],
  templateUrl: './admin-feedback.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './admin-feedback.component.css',
})
export class AdminFeedbackComponent implements OnInit {
  readonly i18n = injectAdminI18n();
  private readonly api = inject(FeedbackService);
  private readonly appConfig = inject(AppConfigService);
  private readonly cdr = inject(ChangeDetectorRef);
  private readonly toast = inject(ToastService);

  readonly featureEnabled = computed(() => {
    this.appConfig.config();
    return this.appConfig.featureFlag('productFeedback', false);
  });

  readonly items = signal<ProductFeedbackAdminItem[]>([]);
  readonly summary = signal<ProductFeedbackSummary | null>(null);
  readonly loading = signal(false);
  readonly summaryLoading = signal(false);
  readonly saving = signal(false);
  /** List-load failure (shown in the queue with Retry); save failures are toasts. */
  readonly error = signal('');
  readonly selectedId = signal<number | null>(null);
  readonly selected = computed(() => this.items().find((item) => item.id === this.selectedId()) ?? null);
  readonly total = signal(0);
  readonly queueState = computed<AsyncState>(() =>
    this.loading() ? 'loading' : this.error() ? 'error' : this.items().length === 0 ? 'empty' : 'ready',
  );

  statusFilter: FeedbackStatus | '' = '';
  categoryFilter: FeedbackCategory | '' = '';
  ratingFilter: number | null = null;
  identityFilter: FeedbackIdentity = '';
  query = '';
  offset = 0;
  readonly limit = 40;

  draftStatus: FeedbackStatus = 'new';
  draftPriority: FeedbackPriority = 'normal';
  draftResponse = '';
  draftNote = '';

  readonly statuses: FeedbackStatus[] = ['new', 'reviewing', 'planned', 'resolved', 'closed'];
  readonly priorities: FeedbackPriority[] = ['low', 'normal', 'high'];
  readonly categories: FeedbackCategory[] = ['bug', 'suggestion', 'content_correction', 'accessibility', 'other'];
  readonly icons = {
    inbox: LucideInbox,
    search: LucideSearch,
    refresh: LucideRefreshCw,
    user: LucideCircleUserRound,
    lock: LucideLockKeyhole,
    reply: LucideMessageSquareReply,
    send: LucideSend,
    mail: LucideMail,
  };

  ngOnInit(): void {
    if (this.featureEnabled()) this.refresh();
  }

  refresh(): void {
    this.loadSummary();
    this.loadList();
  }

  applyFilters(): void {
    this.offset = 0;
    this.loadList();
  }

  clearFilters(): void {
    this.statusFilter = '';
    this.categoryFilter = '';
    this.ratingFilter = null;
    this.identityFilter = '';
    this.query = '';
    this.offset = 0;
    this.loadList();
  }

  loadList(): void {
    this.loading.set(true);
    this.error.set('');
    this.api
      .adminList({
        status: this.statusFilter,
        category: this.categoryFilter,
        rating: this.ratingFilter,
        identity: this.identityFilter,
        q: this.query,
        limit: this.limit,
        offset: this.offset,
      })
      .subscribe({
        next: (page) => {
          const list = page.items ?? [];
          this.items.set(list);
          this.total.set(page.total ?? 0);
          const keepSelection = list.some((item) => item.id === this.selectedId());
          if (!keepSelection) this.select(list[0] ?? null);
          this.loading.set(false);
          this.cdr.markForCheck();
        },
        error: () => {
          this.error.set(this.i18n.t('The feedback queue could not be loaded.'));
          this.loading.set(false);
          this.cdr.markForCheck();
        },
      });
  }

  loadSummary(): void {
    this.summaryLoading.set(true);
    this.api.adminSummary().subscribe({
      next: (summary) => {
        this.summary.set(summary);
        this.summaryLoading.set(false);
        this.cdr.markForCheck();
      },
      // The tiles are a summary only; on failure they hide (as before).
      error: () => this.summaryLoading.set(false),
    });
  }

  select(item: ProductFeedbackAdminItem | null): void {
    this.selectedId.set(item?.id ?? null);
    if (!item) return;
    this.draftStatus = item.status as FeedbackStatus;
    this.draftPriority = item.priority as FeedbackPriority;
    this.draftResponse = item.adminResponse ?? '';
    this.draftNote = item.adminNote ?? '';
  }

  save(): void {
    const item = this.selected();
    if (!item || this.saving()) return;
    this.saving.set(true);
    this.api
      .adminUpdate(item.id, {
        status: this.draftStatus,
        priority: this.draftPriority,
        adminResponse: this.draftResponse.trim(),
        adminNote: this.draftNote.trim(),
      })
      .subscribe({
        next: (updated) => {
          this.items.update((items) => items.map((current) => (current.id === updated.id ? updated : current)));
          this.select(updated);
          this.saving.set(false);
          this.toast.success(this.i18n.t('Saved'));
          this.loadSummary();
          this.cdr.markForCheck();
        },
        error: () => {
          this.toast.error(this.i18n.t('The feedback update could not be saved.'));
          this.saving.set(false);
          this.cdr.markForCheck();
        },
      });
  }

  previousPage(): void {
    this.offset = Math.max(0, this.offset - this.limit);
    this.loadList();
  }

  nextPage(): void {
    if (this.offset + this.limit >= this.total()) return;
    this.offset += this.limit;
    this.loadList();
  }

  /** 1-based page for the pager (the API pages by offset/limit with a total). */
  get page(): number {
    return Math.floor(this.offset / this.limit) + 1;
  }

  get lastPage(): number {
    return Math.max(1, Math.ceil(this.total() / this.limit));
  }

  goPage(page: number): void {
    this.offset = (Math.min(Math.max(1, page), this.lastPage) - 1) * this.limit;
    this.loadList();
  }

  statusBadge(value: string): BadgeVariant {
    const variants: Record<string, BadgeVariant> = {
      new: 'reported',
      reviewing: 'pending',
      planned: 'verified',
      resolved: 'resolved',
      closed: 'outline',
    };
    return variants[value] ?? 'outline';
  }

  categoryLabel(value: string): string {
    const labels: Record<string, string> = {
      bug: 'Something is broken',
      suggestion: 'An idea',
      content_correction: 'Content correction',
      accessibility: 'Accessibility',
      other: 'Something else',
    };
    return this.i18n.t(labels[value] ?? value);
  }

  statusLabel(value: string): string {
    const labels: Record<string, string> = {
      new: 'Received',
      reviewing: 'In review',
      planned: 'Planned',
      resolved: 'Resolved',
      closed: 'Closed',
    };
    return this.i18n.t(labels[value] ?? value);
  }

  priorityLabel(value: string): string {
    const labels: Record<string, string> = { low: 'Low', normal: 'Normal', high: 'High' };
    return this.i18n.t(labels[value] ?? value);
  }

  reporterLabel(item: ProductFeedbackAdminItem): string {
    if (!item.userId) return this.i18n.t('Anonymous visitor');
    return item.userDisplayName || item.userEmail || this.i18n.t('Signed-in user');
  }

  get firstVisible(): number {
    return this.total() === 0 ? 0 : this.offset + 1;
  }

  get lastVisible(): number {
    return Math.min(this.offset + this.items().length, this.total());
  }
}
