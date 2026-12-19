import { injectStaffI18n } from '../../ui/staff/staff.i18n';
import { Component, inject, ChangeDetectionStrategy, effect, computed, signal } from '@angular/core';
import { DatePipe } from '@angular/common';
import { LucideBell, LucideCheckCheck } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { NotificationService } from '../../core/notifications/notification.service';
import { WebPushService } from '../../core/push/web-push.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { urlListState } from '../../ui/list-query';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { DirectoryPageComponent } from '../../ui/directory-page.component';
import { PagerComponent } from '../../ui/pager.component';

const PAGE_SIZES = [20, 50, 100] as const;

/**
 * Full notification centre — every notification, newest first, paged on the
 * server (`?page=&size=`; offset/limit with no COUNT, so `hasMore` = a full
 * page came back). Unread rows carry a "New" badge; opening one marks it read.
 */
@Component({
  selector: 'app-notifications',
  imports: [
    DatePipe, DirectoryPageComponent, PageHeaderComponent, ListCardComponent, AsyncComponent, PagerComponent, NoticeComponent,
    HlmButton, HlmBadge, LucideBell, LucideCheckCheck,
  ],
  template: `
    <!-- The directory pattern: header · notice · list · pager. -->
    <ui-directory-page class="nf-page">
      <ui-page-header class="dp-head" [title]="i18n.t('Notifications')" [description]="i18n.t('Updates on issues you reported or follow.')">
        @if (notifications.unreadCount() > 0) {
          <button actions hlmBtn variant="outline" size="sm" type="button" (click)="notifications.markAllRead()">
            <svg lucideCheckCheck class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Mark all read') }}
          </button>
        }
      </ui-page-header>

      <!-- Web push opt-in. Hidden unless a Firebase web config is set (configured())
           and permission hasn't been granted yet — so no broken button ships early. -->
      @if (webPush.configured() && webPush.permission() !== 'granted') {
        <ui-notice class="dp-notice" tone="muted">
          {{ i18n.t('Turn on push notifications in this browser') }}
          <button actions hlmBtn size="sm" type="button" (click)="enablePush()">
            <svg lucideBell class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Turn on') }}
          </button>
        </ui-notice>
      } @else if (webPush.permission() === 'granted') {
        <ui-notice class="dp-notice" tone="resolved">{{ i18n.t('Push notifications are on for this browser.') }}</ui-notice>
      }

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="4"
        [emptyText]="emptyText()"
        [errorText]="i18n.t('Could not load notifications.')" (retry)="load()">
        @if (list.page() > 1) {
          <button emptyActions hlmBtn variant="outline" size="sm" type="button" (click)="list.go(1)">{{ i18n.t('First page') }}</button>
        }
        <ul class="nf-list">
          @for (n of notifications.items(); track n.id) {
            <li>
              <ui-list-card dense [highlight]="!n.read" [title]="i18n.pick(n.title, n.titleTa)"
                [description]="i18n.pick(n.body ?? '', n.bodyTa)" [link]="notifications.destination(n)"
                [trailing]="(n.createdAt | date: 'medium') ?? ''" [fullDescription]="explains(n.type)" (click)="notifications.markRead(n.id)">
                <ng-container badges>
                  @if (!n.read) { <span hlmBadge variant="brand">{{ i18n.t('New') }}</span> }
                </ng-container>
              </ui-list-card>
            </li>
          }
        </ul>
      </ui-async>

      @if (list.page() > 1 || hasMore()) {
        <ui-pager class="dp-pager" [page]="list.page()" [hasMore]="hasMore()" [pageSize]="list.pageSize()" [pageSizes]="pageSizes"
          [busy]="notifications.loading()" [sizeLabel]="i18n.t('Notifications per page')"
          (first)="list.go(1)" (prev)="list.go(list.page() - 1)" (next)="list.go(list.page() + 1)"
          (pageSizeChange)="list.setPageSize($event)" />
      }
    </ui-directory-page>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
  styles: [`
    .nf-page { max-width: 60rem; margin-inline: auto; }
    .nf-list { list-style: none; margin: var(--ds-space-md) 0 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    .nf-list > li { display: flex; min-width: 0; }
    .nf-list ui-list-card { flex: 1; min-width: 0; }
  `],
})
export class NotificationsComponent {
  readonly notifications = inject(NotificationService);
  readonly webPush = inject(WebPushService);
  readonly i18n = injectStaffI18n();

  readonly list = urlListState({}, { pageSize: PAGE_SIZES[0], pageSizes: PAGE_SIZES });
  readonly pageSizes = PAGE_SIZES;
  private readonly failed = signal(false);

  readonly emptyText = computed(() => this.list.page() > 1
    ? this.i18n.t('No more notifications.')
    : this.i18n.t("You're all caught up — updates will appear here."));

  /** A full page came back → there may be another (the API has no COUNT). */
  readonly hasMore = computed(() => this.notifications.items().length >= this.list.pageSize());

  readonly state = computed<AsyncState>(() => {
    if (this.notifications.loading()) return 'loading';
    if (this.failed() && !this.notifications.items().length) return 'error';
    return this.notifications.items().length ? 'ready' : 'empty';
  });

  constructor() {
    // Refetch whenever the URL page / size changes (and on first render).
    effect(() => {
      this.list.page();
      this.list.pageSize();
      this.load();
    });
    this.webPush.refreshPermission();
  }

  /** A petition that was hidden or combined: the body says why, so show all of it. */
  explains(type: string): boolean {
    return /^petition_(hidden|merged|restored|cleanup_)/.test(type);
  }

  load(): void {
    const size = this.list.pageSize();
    this.failed.set(false);
    this.notifications.list(false, size, (this.list.page() - 1) * size).subscribe({
      error: () => { this.failed.set(true); this.notifications.loading.set(false); },
    });
  }

  async enablePush(): Promise<void> {
    await this.webPush.enable();
  }
}
