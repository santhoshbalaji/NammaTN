import { isPlatformBrowser } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { Injectable, PLATFORM_ID, inject } from '@angular/core';
import { SwPush } from '@angular/service-worker';
import { firstValueFrom, take, timeout } from 'rxjs';
import { environment } from '../../../environments/environment';

/** on, off; blocked: the browser was told no; install: works once the site is on the Home Screen (iPhone); none: not possible here. */
export type AlertState = 'on' | 'off' | 'blocked' | 'install' | 'none';

/** What a browser can get alerts for; the value is where its choice is kept. */
export const AREA_ALERTS = 'tn_area_alerts';
export const ACCOUNT_ALERTS = 'tn_account_alerts';
type Use = typeof AREA_ALERTS | typeof ACCOUNT_ALERTS;

/**
 * The browser's one push subscription (open Web Push, the site's own key).
 * District alerts and account alerts share it, so it is only given up when
 * neither needs it.
 */
@Injectable({ providedIn: 'root' })
export class BrowserPushService {
  private readonly http = inject(HttpClient);
  private readonly push = inject(SwPush, { optional: true });
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));

  get possible(): boolean {
    return this.isBrowser && !!this.push?.isEnabled && 'PushManager' in window && 'Notification' in window;
  }

  /** The state to show for a use that is wanted, or not. */
  state(wanted: boolean): AlertState {
    if (!this.isBrowser) return 'none';
    if (!this.possible) {
      const iphone = /iPhone|iPad|iPod/.test(navigator.userAgent) || (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1);
      return iphone && !('PushManager' in window) ? 'install' : 'none';
    }
    if (Notification.permission === 'denied') return 'blocked';
    return Notification.permission === 'granted' && wanted ? 'on' : 'off';
  }

  /** Subscribe, asking for permission when needed (then call it from a click). Null when refused. */
  async subscribe(): Promise<PushSubscription | null> {
    if (!this.push || !this.possible) return null;
    const { publicKey } = await firstValueFrom(this.http.get<{ publicKey: string }>(`${environment.apiUrl}/area-alerts/key`));
    try {
      return await this.push.requestSubscription({ serverPublicKey: publicKey });
    } catch {
      return null;
    }
  }

  /** The present subscription. Rejects when the service worker does not answer. */
  current(): Promise<PushSubscription | null> {
    return this.push && this.possible ? firstValueFrom(this.push.subscription.pipe(take(1), timeout(5000))) : Promise.resolve(null);
  }

  /** The subscription as the server takes it. */
  body(sub: PushSubscription): { endpoint?: string; p256dh?: string; auth?: string } {
    const { endpoint, keys } = sub.toJSON();
    return { endpoint, p256dh: keys?.['p256dh'], auth: keys?.['auth'] };
  }

  wanted(use: Use): string | null {
    if (!this.isBrowser) return null;
    try {
      return localStorage.getItem(use);
    } catch {
      return null;
    }
  }

  want(use: Use, value: string | null): void {
    try {
      if (value === null) localStorage.removeItem(use);
      else localStorage.setItem(use, value);
    } catch {
      /* storage is full or blocked: kept for this visit only */
    }
  }

  /** Give the subscription up, unless the other kind of alert still uses it. */
  async release(use: Use): Promise<void> {
    if (this.wanted(use === AREA_ALERTS ? ACCOUNT_ALERTS : AREA_ALERTS)) return;
    await this.drop();
  }

  /** Give the subscription up whoever uses it; the uses still wanted subscribe again on a later visit. */
  async drop(): Promise<void> {
    await this.push?.unsubscribe().catch(() => undefined);
  }
}
