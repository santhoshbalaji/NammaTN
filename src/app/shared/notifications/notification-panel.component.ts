import { Component, EventEmitter, OnInit, Output, inject, ChangeDetectionStrategy } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideBellOff, LucideBell, LucideCheckCheck } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { NotificationService } from '../../core/notifications/notification.service';
import { I18nService } from '../../core/i18n/i18n.service';

/** The bell popover's body (app-notification-bell): the LATEST notifications
 *  (`NotificationService.recent`), never the page /notifications is showing. */
@Component({
  selector: 'app-notification-panel',
  imports: [RouterLink, HlmButton, LucideBellOff, LucideBell, LucideCheckCheck],
  template: `
    <div class="np">
      <header class="np-head">
        <strong>{{ i18n.t('Notifications') }}</strong>
        @if (notifications.unreadCount() > 0) {
          <button hlmBtn variant="link" size="xs" type="button" (click)="notifications.markAllRead()">
            <svg lucideCheckCheck class="h-3.5 w-3.5" aria-hidden="true"></svg> {{ i18n.t('Mark all read') }}
          </button>
        }
      </header>

      @if (notifications.permission() === 'default') {
        <button hlmBtn variant="secondary" size="sm" type="button" class="np-enable" (click)="notifications.requestPermission()">
          <svg lucideBell class="h-3.5 w-3.5" aria-hidden="true"></svg> {{ i18n.t('Turn on desktop alerts') }}
        </button>
      }

      @if (notifications.recentLoading() && !notifications.recent().length) {
        <p class="np-empty">{{ i18n.t('Loading…') }}</p>
      } @else if (notifications.recent().length === 0) {
        <div class="np-empty">
          <svg lucideBellOff class="h-5 w-5"></svg>
          <span>{{ i18n.t("You're all caught up.") }}</span>
        </div>
      } @else {
        <ul class="np-list">
          @for (n of notifications.recent(); track n.id) {
            <li>
              <a
                class="np-item"
                [class.unread]="!n.read"
                [routerLink]="notifications.destination(n)"
                (click)="open(n.id)"
              >
                @if (!n.read) { <span class="np-dot" aria-hidden="true"></span> }
                <span class="np-body">
                  <span class="np-title">{{ i18n.pick(n.title, n.titleTa) }}</span>
                  @if (n.body || n.bodyTa) { <span class="np-text">{{ i18n.pick(n.body ?? '', n.bodyTa) }}</span> }
                </span>
              </a>
            </li>
          }
        </ul>
      }

      <footer class="np-foot">
        <a routerLink="/notifications" (click)="close.emit()">{{ i18n.t('See all') }} →</a>
      </footer>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .np { display: flex; flex-direction: column; width: 20rem; max-width: 90vw; max-height: 70vh; }
      .np-head { display: flex; align-items: center; justify-content: space-between; padding: 0.7rem 0.85rem; border-bottom: 1px solid var(--border-default); }
      .np-head strong { font-size: 0.9rem; color: var(--text-primary); }
      .np-enable { margin: 0.55rem 0.85rem 0; }
      .np-list { list-style: none; margin: 0; padding: 0; overflow-y: auto; }
      .np-item { display: flex; gap: 0.5rem; align-items: flex-start; padding: 0.6rem 0.85rem; text-decoration: none; border-bottom: 1px solid var(--border-soft); }
      .np-item:hover { background: var(--surface-hover); }
      .np-item.unread { background: var(--surface-selected); }
      .np-item.unread:hover { background: var(--surface-hover); }
      .np-dot { width: 0.5rem; height: 0.5rem; border-radius: 50%; background: var(--brand); margin-top: 0.35rem; flex: none; }
      .np-body { display: flex; flex-direction: column; gap: 0.1rem; }
      .np-title { font-size: 0.82rem; color: var(--text-primary); font-weight: 600; }
      .np-text { font-size: 0.76rem; color: var(--text-secondary); }
      .np-empty { display: flex; flex-direction: column; align-items: center; gap: 0.4rem; padding: 1.6rem 1rem; color: var(--text-muted); font-size: 0.82rem; }
      .np-foot { padding: 0.55rem 0.85rem; border-top: 1px solid var(--border-default); text-align: center; }
      .np-foot a { color: var(--brand); font-size: 0.8rem; text-decoration: none; font-weight: 600; }
    `
  ]
})
export class NotificationPanelComponent implements OnInit {
  readonly notifications = inject(NotificationService);
  readonly i18n = inject(I18nService);
  @Output() close = new EventEmitter<void>();

  ngOnInit(): void {
    this.notifications.loadRecent();
  }

  open(id: number): void {
    this.notifications.markRead(id);
    this.close.emit();
  }
}
