import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, computed, inject, signal } from '@angular/core';
import { Observable, tap } from 'rxjs';
import { environment } from '../../../environments/environment';
import { WebPushService } from '../push/web-push.service';
import { AppNotification } from './notification.models';

/**
 * In-app notification center. Polls the unread count on a slow interval while the
 * user is signed in; full lists load on demand (bell panel + /notifications page).
 */
@Injectable({ providedIn: 'root' })
export class NotificationService {
  private readonly http = inject(HttpClient);
  private readonly webPush = inject(WebPushService);
  private readonly base = `${environment.apiUrl}/notifications`;

  readonly unreadCount = signal(0);
  /** The page the /notifications list is showing (offset/limit as it asked). */
  readonly items = signal<AppNotification[]>([]);
  readonly loading = signal(false);
  /** The bell's list: always the LATEST notifications, independent of whatever
   *  page /notifications is on (they used to share `items`, so opening the bell
   *  on page 2 showed page 2 — and then flipped the page's list to page 1). */
  readonly recent = signal<AppNotification[]>([]);
  readonly recentLoading = signal(false);

  /** Browser-notification permission: 'default' | 'granted' | 'denied' | 'unsupported'. */
  readonly permission = signal<NotificationPermission | 'unsupported'>(
    typeof Notification === 'undefined' ? 'unsupported' : Notification.permission
  );

  private pollHandle: ReturnType<typeof setInterval> | null = null;
  private prevUnread = 0;
  private lastNotifiedId = 0;

  // Live-connection plumbing. The badge is kept live over SSE, with exactly one
  // stream per user across all their tabs (a Web Lock elects a single "leader"
  // tab that holds the EventSource and broadcasts counts to the others). Tabs
  // that can't stream fall back to visibility-aware polling.
  private started = false;
  private es: EventSource | null = null;
  private channel: BroadcastChannel | null = null;
  private lockAbort: AbortController | null = null;
  private releaseLeadership: (() => void) | null = null;
  private visHandler: (() => void) | null = null;
  private readonly streamUrl = `${environment.apiUrl}/notifications/stream`;

  /** Alerts can be turned on here: as push, or as pop-ups while a tab is open. */
  readonly canTurnOnAlerts = computed(() =>
    this.webPush.state() === 'off' || (this.webPush.state() === 'none' && this.permission() === 'default'));

  /** Turn on push alerts; a browser without them gets pop-ups while a tab is open. */
  requestPermission(): void {
    if (this.webPush.state() !== 'none') {
      void this.webPush.enable();
      return;
    }
    if (typeof Notification === 'undefined') {
      this.permission.set('unsupported');
      return;
    }
    Notification.requestPermission().then((p) => {
      this.permission.set(p);
      if (p === 'granted') this.baselineThenPoll();
    });
  }

  /** Refresh just the unread count (cheap; safe to poll). Pops a desktop
   *  notification for anything new that arrived since the last poll. */
  refreshUnread(): void {
    this.http.get<{ count: number }>(`${this.base}/unread-count`).subscribe({
      next: (r) => {
        const count = r.count ?? 0;
        if (count > this.prevUnread && this.permission() === 'granted') {
          this.notifyNew();
        }
        this.prevUnread = count;
        this.unreadCount.set(count);
      },
      error: () => {}
    });
  }

  /** Fire a native browser notification for each unread item newer than the last
   *  one we alerted on. */
  private notifyNew(): void {
    // Where push works it is the one way to be alerted: on, it already told the
    // reader; off, they do not want to be.
    if (this.webPush.state() !== 'none') return;
    this.http
      .get<AppNotification[]>(this.base, { params: new HttpParams().set('unread', 'true').set('limit', 5) })
      .subscribe({
        next: (rows) => {
          const fresh = (rows ?? []).filter((n) => n.id > this.lastNotifiedId);
          for (const n of fresh) {
            try {
              const browserNotif = new Notification(n.title, {
                body: n.body,
                tag: 'nammatn-' + n.id,
                icon: '/assets/logo/icon-192.png?v=cs1'
              });
              browserNotif.onclick = () => {
                window.focus();
                window.location.href = this.destination(n);
              };
            } catch {
              /* notification construction can throw on some platforms — ignore */
            }
          }
          this.lastNotifiedId = (rows ?? []).reduce((m, n) => Math.max(m, n.id), this.lastNotifiedId);
        },
        error: () => {}
      });
  }

  /** Route each notification to its underlying conversation. Product-feedback
   *  updates have no issue id, so their type carries the destination. */
  destination(notification: AppNotification): string {
    if (notification.type.startsWith('feedback_update_')) return '/feedback';
    if (notification.type.startsWith('budget_watch_')) return '/admin/budget-rollover';
    // The one-time petition clean-up: where each author should go next. Its
    // notices cover several posts, so none names a petition.
    if (notification.type === 'petition_cleanup_vague') return '/makkal-arangam';
    if (notification.type === 'petition_cleanup_report') return '/report';
    if (notification.type === 'petition_cleanup_helpline') return '/departments/mudhalvarin-mugavari';
    if (notification.entityType === 'petition' && notification.entityId) return `/makkal-arangam/${notification.entityId}`;
    if (notification.type === 'petition_merged') return '/makkal-arangam';
    return notification.issueId ? `/issues/${notification.issueId}` : '/notifications';
  }

  /** Baseline the "already seen" marker to the newest notification, then poll —
   *  so we only desktop-notify for items that arrive AFTER enabling/opening. */
  private baselineThenPoll(): void {
    this.http
      .get<AppNotification[]>(this.base, { params: new HttpParams().set('limit', 1) })
      .subscribe({
        next: (rows) => {
          this.lastNotifiedId = (rows ?? []).reduce((m, n) => Math.max(m, n.id), 0);
          this.refreshUnread();
        },
        error: () => this.refreshUnread()
      });
  }

  /** Load a page of notifications into the `items` signal. */
  list(unreadOnly = false, limit = 30, offset = 0): Observable<AppNotification[]> {
    let params = new HttpParams().set('limit', limit).set('offset', offset);
    if (unreadOnly) params = params.set('unread', 'true');
    this.loading.set(true);
    return this.http.get<AppNotification[]>(this.base, { params }).pipe(
      tap({
        next: (rows) => {
          this.items.set(rows ?? []);
          this.loading.set(false);
        },
        error: () => this.loading.set(false)
      })
    );
  }

  /** Load the newest notifications into `recent` (the bell panel). Never
   *  touches `items`, so the /notifications page keeps its own page. */
  loadRecent(limit = 8): void {
    this.recentLoading.set(true);
    this.http.get<AppNotification[]>(this.base, { params: new HttpParams().set('limit', limit).set('offset', 0) }).subscribe({
      next: (rows) => {
        this.recent.set(rows ?? []);
        this.recentLoading.set(false);
      },
      error: () => this.recentLoading.set(false)
    });
  }

  /** Optimistically mark one notification read (in both lists). */
  markRead(id: number): void {
    const unread = (rows: AppNotification[]) => rows.some((n) => n.id === id && !n.read);
    if (unread(this.items()) || unread(this.recent())) {
      const mark = (rows: AppNotification[]) => rows.map((n) => (n.id === id ? { ...n, read: true } : n));
      this.items.update(mark);
      this.recent.update(mark);
      this.unreadCount.update((c) => Math.max(0, c - 1));
    }
    this.http.post(`${this.base}/${id}/read`, {}).subscribe({ error: () => this.refreshUnread() });
  }

  /** Mark every notification read. */
  markAllRead(): void {
    const all = (rows: AppNotification[]) => rows.map((n) => ({ ...n, read: true }));
    this.items.update(all);
    this.recent.update(all);
    this.unreadCount.set(0);
    this.http.post(`${this.base}/read-all`, {}).subscribe({ error: () => this.refreshUnread() });
  }

  /** Begin the live unread-badge connection (call once authenticated). Prefers a
   *  single shared SSE stream per user; degrades to visibility-aware polling. */
  startPolling(): void {
    if (this.started || typeof window === 'undefined') return;
    this.started = true;
    this.baselineThenPoll(); // seed the count + desktop-notify baseline immediately

    if (!this.canStream()) {
      this.startPollingFallback();
      return;
    }
    // Followers receive the leader's counts over the channel; the leader also
    // broadcasts here so every tab stays in sync off one connection.
    this.channel = new BroadcastChannel('nammatn-notifications');
    this.channel.onmessage = (e) => {
      if (e.data?.type === 'count') this.applyCount(e.data.count);
    };
    this.becomeLeaderWhenAvailable();
  }

  /** Tear down every live path and reset state (call on logout). */
  stopPolling(): void {
    this.started = false;
    this.stopPollingFallback();
    this.es?.close();
    this.es = null;
    this.releaseLeadership?.();
    this.releaseLeadership = null;
    this.lockAbort?.abort();
    this.lockAbort = null;
    this.channel?.close();
    this.channel = null;
    this.unreadCount.set(0);
    this.items.set([]);
    this.recent.set([]);
    this.prevUnread = 0;
    this.lastNotifiedId = 0;
  }

  /** SSE + Web Locks + BroadcastChannel are all required for the one-stream-per-
   *  user path; without them we poll. */
  private canStream(): boolean {
    return (
      typeof EventSource !== 'undefined' &&
      typeof BroadcastChannel !== 'undefined' &&
      typeof navigator !== 'undefined' &&
      !!navigator.locks
    );
  }

  /** Hold an exclusive Web Lock for this user's stream. Whichever tab holds it is
   *  the sole EventSource owner; when that tab closes, the lock frees and another
   *  waiting tab takes over automatically. */
  private becomeLeaderWhenAvailable(): void {
    this.lockAbort = new AbortController();
    navigator.locks
      .request('nammatn-notif-stream', { signal: this.lockAbort.signal }, () => {
        if (!this.started) return; // logged out while we waited
        this.openStream();
        // Hold the lock (stay leader) until logout resolves this promise.
        return new Promise<void>((resolve) => {
          this.releaseLeadership = resolve;
        });
      })
      .catch(() => {
        /* AbortError on logout, or lock unavailable — nothing to do */
      });
  }

  private openStream(): void {
    this.es?.close();
    const es = new EventSource(this.streamUrl, { withCredentials: true });
    this.es = es;
    es.addEventListener('unread', (e) => {
      try {
        const count = JSON.parse((e as MessageEvent).data)?.count ?? 0;
        this.applyCount(count);
        this.channel?.postMessage({ type: 'count', count });
      } catch {
        /* ignore malformed frame */
      }
    });
    // EventSource auto-reconnects on transient errors (readyState CONNECTING) —
    // don't tear it down for those, or a brief blip would strand a backgrounded
    // tab on paused-when-hidden polling. Only a permanently CLOSED stream (SSE
    // genuinely unavailable — a proxy that blocks it, or no server support) is
    // worth degrading this tab to polling.
    es.onerror = () => {
      if (es.readyState !== EventSource.CLOSED) return;
      if (this.es === es) this.es = null;
      if (this.started && !this.pollHandle) this.startPollingFallback();
    };
  }

  /** Apply a fresh count: pop desktop notifications for anything new, then set. */
  private applyCount(count: number): void {
    if (count > this.prevUnread && this.permission() === 'granted') {
      this.notifyNew();
    }
    this.prevUnread = count;
    this.unreadCount.set(count);
  }

  /** Poll the count, but only while the tab is visible — a backgrounded tab costs
   *  the server nothing and drains no battery. */
  private startPollingFallback(): void {
    if (this.pollHandle) return;
    const tick = () => {
      if (typeof document === 'undefined' || !document.hidden) this.refreshUnread();
    };
    this.pollHandle = setInterval(tick, 60_000);
    if (typeof document !== 'undefined') {
      this.visHandler = () => {
        if (!document.hidden) this.refreshUnread(); // catch up on re-focus
      };
      document.addEventListener('visibilitychange', this.visHandler);
    }
  }

  private stopPollingFallback(): void {
    if (this.pollHandle) {
      clearInterval(this.pollHandle);
      this.pollHandle = null;
    }
    if (this.visHandler && typeof document !== 'undefined') {
      document.removeEventListener('visibilitychange', this.visHandler);
      this.visHandler = null;
    }
  }
}
