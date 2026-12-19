import { DatePipe, DecimalPipe } from '@angular/common';
import { ChangeDetectorRef, Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, RouterLink } from '@angular/router';
import {
  LucideAccessibility,
  LucideArrowRight,
  LucideBug,
  LucideCircleCheck,
  LucideClock,
  LucideDynamicIcon,
  LucideFileText,
  LucideLightbulb,
  LucideLock,
  LucideMessageCircle,
  LucideMessagesSquare,
  LucideShieldCheck,
  type LucideIcon,
} from '@lucide/angular';
import { ProductFeedbackItem, ProductFeedbackReceipt } from '../../core/api/generated/models';
import { AuthService } from '../../core/auth/auth.service';
import { AppConfigService } from '../../core/config/app-config.service';
import { FeedbackCategory } from '../../core/feedback/feedback.models';
import { FeedbackService } from '../../core/feedback/feedback.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmCheckbox } from '@spartan-ng/helm/checkbox';
import { HlmRadio, HlmRadioGroup, HlmRadioIndicator } from '@spartan-ng/helm/radio-group';
import { HlmSpinner } from '@spartan-ng/helm/spinner';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { EmptyStateComponent } from '../../ui/empty-state.component';
import { InputDirective } from '../../ui/input.directive';
import { ListCardComponent } from '../../ui/list-card.component';
import { pageSlice } from '../../ui/list-query';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { FormPageComponent } from '../../ui/layout/form-page.component';
import { PageComponent } from '../../ui/page.component';
import { PagerComponent } from '../../ui/pager.component';

interface FeedbackCategoryOption {
  value: FeedbackCategory;
  label: string;
  hint: string;
  icon: LucideIcon;
}

@Component({
  selector: 'app-feedback',
  imports: [
    FormsModule,
    RouterLink,
    DatePipe,
    DecimalPipe,
    LucideDynamicIcon,
    InputDirective,
    HlmBadge, HlmButton, HlmCard, HlmCheckbox, HlmRadio, HlmRadioGroup, HlmRadioIndicator, HlmSpinner,
    PageComponent, FormPageComponent, PageHeaderComponent, NoticeComponent, EmptyStateComponent, ListCardComponent, AsyncComponent, PagerComponent,
  ],
  templateUrl: './feedback.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './feedback.component.css',
})
export class FeedbackComponent implements OnInit {
  readonly auth = inject(AuthService);
  readonly i18n = inject(I18nService);
  private readonly api = inject(FeedbackService);
  private readonly appConfig = inject(AppConfigService);
  private readonly route = inject(ActivatedRoute);
  private readonly cdr = inject(ChangeDetectorRef);

  readonly enabled = computed(() => {
    this.appConfig.config();
    return this.appConfig.featureFlag('productFeedback', false);
  });

  readonly categories: FeedbackCategoryOption[] = [
    { value: 'bug', label: 'Something is broken', hint: 'A page or action did not work', icon: LucideBug },
    { value: 'suggestion', label: 'An idea', hint: 'A way NammaTN could work better', icon: LucideLightbulb },
    { value: 'content_correction', label: 'Content correction', hint: 'Information looks wrong or outdated', icon: LucideFileText },
    { value: 'accessibility', label: 'Accessibility', hint: 'Something is difficult to see or use', icon: LucideAccessibility },
    { value: 'other', label: 'Something else', hint: 'Anything that does not fit above', icon: LucideMessageCircle },
  ];

  readonly icons = {
    messages: LucideMessagesSquare,
    shield: LucideShieldCheck,
    lock: LucideLock,
    check: LucideCircleCheck,
    arrow: LucideArrowRight,
    clock: LucideClock,
  };

  readonly ratings = [1, 2, 3, 4, 5];
  /** "Feedback you have shared" is paged client-side, 10 per page. */
  readonly historySize = 10;
  readonly historyPage = signal(1);

  category: FeedbackCategory = 'suggestion';
  rating = 0;
  message = '';
  allowContact = false;
  website = '';
  private idempotencyKey = newIdempotencyKey();

  readonly submitting = signal(false);
  readonly error = signal('');
  readonly receipt = signal<ProductFeedbackReceipt | null>(null);
  readonly mine = signal<ProductFeedbackItem[]>([]);
  readonly mineLoading = signal(false);
  readonly mineError = signal('');

  readonly mineState = computed<AsyncState>(() => {
    if (this.mineLoading()) return 'loading';
    if (this.mineError()) return 'error';
    return this.mine().length ? 'ready' : 'empty';
  });

  readonly mineView = computed(() => pageSlice(this.mine(), this.historyPage(), this.historySize));

  ngOnInit(): void {
    if (this.enabled() && this.auth.isAuthenticated()) {
      this.loadMine();
    }
  }

  selectCategory(category: FeedbackCategory): void {
    this.category = category;
  }

  selectRating(rating: number): void {
    this.rating = rating;
  }

  ratingLabel(rating = this.rating): string {
    return this.i18n.t(
      ['Choose a rating', 'Very difficult', 'Difficult', 'Okay', 'Good', 'Excellent'][rating] ?? 'Choose a rating',
    );
  }

  submit(): void {
    const message = this.message.trim();
    if (this.rating < 1) {
      this.error.set(this.i18n.t('Please choose a rating.'));
      return;
    }
    if (Array.from(message).length < 5) {
      this.error.set(this.i18n.t('Please share at least a few words.'));
      return;
    }
    if (Array.from(message).length > 4000) {
      this.error.set(this.i18n.t('Please keep your feedback under 4,000 characters.'));
      return;
    }

    this.submitting.set(true);
    this.error.set('');
    this.api
      .submit({
        category: this.category,
        rating: this.rating,
        message,
        pagePath: feedbackSourcePath(this.route.snapshot.queryParamMap.get('from')),
        locale: this.i18n.lang(),
        allowContact: this.auth.isAuthenticated() && this.allowContact,
        idempotencyKey: this.idempotencyKey,
        website: this.website,
      })
      .subscribe({
        next: (receipt) => {
          this.receipt.set(receipt);
          this.submitting.set(false);
          if (this.auth.isAuthenticated()) this.loadMine();
          this.cdr.markForCheck();
        },
        error: () => {
          this.error.set(this.i18n.t('We could not send your feedback. Please try again.'));
          this.submitting.set(false);
          this.cdr.markForCheck();
        },
      });
  }

  startAnother(): void {
    this.category = 'suggestion';
    this.rating = 0;
    this.message = '';
    this.allowContact = false;
    this.website = '';
    this.idempotencyKey = newIdempotencyKey();
    this.receipt.set(null);
    this.error.set('');
  }

  loadMine(): void {
    this.mineLoading.set(true);
    this.mineError.set('');
    this.api.mine().subscribe({
      next: (items) => {
        this.mine.set(items ?? []);
        this.mineLoading.set(false);
        this.cdr.markForCheck();
      },
      error: () => {
        this.mineError.set(this.i18n.t('Your feedback history could not be loaded.'));
        this.mineLoading.set(false);
        this.cdr.markForCheck();
      },
    });
  }

  statusLabel(status: string): string {
    const labels: Record<string, string> = {
      new: 'Received',
      reviewing: 'In review',
      planned: 'Planned',
      resolved: 'Resolved',
      closed: 'Closed',
    };
    return this.i18n.t(labels[status] ?? status);
  }

  statusBadge(status: string): BadgeVariants['variant'] {
    const tones: Record<string, BadgeVariants['variant']> = {
      new: 'reported', reviewing: 'pending', planned: 'civic', resolved: 'resolved', closed: 'secondary',
    };
    return tones[status] ?? 'secondary';
  }

  categoryLabel(category: string): string {
    return this.i18n.t(this.categories.find((item) => item.value === category)?.label ?? 'Feedback');
  }
}

function newIdempotencyKey(): string {
  if (typeof globalThis.crypto?.randomUUID === 'function') return globalThis.crypto.randomUUID();
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, (char) => {
    const n = Math.floor(Math.random() * 16);
    return (char === 'x' ? n : (n & 0x3) | 0x8).toString(16);
  });
}

function feedbackSourcePath(raw: string | null): string {
  if (!raw || !raw.startsWith('/') || raw.startsWith('//')) return '/feedback';
  return raw.split(/[?#]/, 1)[0].slice(0, 300) || '/feedback';
}
