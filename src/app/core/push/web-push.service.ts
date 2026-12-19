import { Injectable, PLATFORM_ID, inject, signal } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { firstValueFrom } from 'rxjs';
import { environment } from '../../../environments/environment';
import { I18nService } from '../i18n/i18n.service';

/**
 * Web push via Firebase Cloud Messaging. Browser-only and fully inert until a
 * Firebase web config + VAPID key are present in the environment (the same
 * "no creds → no-op" stance as the backend and native push). The Firebase SDK is
 * lazy-imported inside the browser guard so it never enters the SSR/server bundle.
 *
 * Wiring: AuthService.setSession() calls syncIfGranted() on login/restore (a
 * silent re-register when permission was already granted) and unregister() on
 * logout. The notifications page's "Enable" button calls enable(), which prompts
 * for permission on a real user gesture (browsers require one).
 */
@Injectable({ providedIn: 'root' })
export class WebPushService {
  private readonly http = inject(HttpClient);
  private readonly i18n = inject(I18nService);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  private token: string | null = null;

  /** Current notification permission, or 'unsupported' where push is unavailable. */
  readonly permission = signal<NotificationPermission | 'unsupported'>('default');

  /** True only when push can actually run here: browser + push APIs + a config. */
  configured(): boolean {
    return (
      this.isBrowser &&
      !!environment.firebase?.apiKey &&
      !!environment.firebaseVapidKey &&
      'serviceWorker' in navigator &&
      'Notification' in window &&
      'PushManager' in window
    );
  }

  /** Reflect the browser's current permission into the signal (no prompt). */
  refreshPermission(): void {
    if (this.isBrowser && 'Notification' in window) {
      this.permission.set(Notification.permission);
    }
  }

  /** Silent re-register for users who already granted permission (no prompt). */
  async syncIfGranted(): Promise<void> {
    if (!this.configured()) return;
    this.permission.set(Notification.permission);
    if (Notification.permission === 'granted') {
      await this.register();
    }
  }

  /** Prompt for permission (must be a user gesture) then register. Returns granted. */
  async enable(): Promise<boolean> {
    if (!this.configured()) return false;
    const perm = await Notification.requestPermission();
    this.permission.set(perm);
    if (perm !== 'granted') return false;
    return this.register();
  }

  private async register(): Promise<boolean> {
    try {
      const [{ initializeApp, getApps }, messagingMod] = await Promise.all([
        import('firebase/app'),
        import('firebase/messaging'),
      ]);
      const { getMessaging, getToken, onMessage, isSupported } = messagingMod;
      if (!(await isSupported())) {
        this.permission.set('unsupported');
        return false;
      }
      const app = getApps().length ? getApps()[0] : initializeApp(environment.firebase);
      const messaging = getMessaging(app);
      // Dedicated scope so the FCM worker coexists with the Angular PWA worker
      // (ngsw-worker.js at '/'). The config rides along as a query param so the
      // static SW file carries no keys and needs no build-time substitution.
      const swReg = await navigator.serviceWorker.register(
        `/firebase-messaging-sw.js?config=${encodeURIComponent(JSON.stringify(environment.firebase))}`,
        { scope: '/firebase-cloud-messaging-push-scope' },
      );
      const token = await getToken(messaging, {
        vapidKey: environment.firebaseVapidKey,
        serviceWorkerRegistration: swReg,
      });
      if (!token) return false;
      this.token = token;
      // Foreground messages don't trigger the SW — surface them ourselves.
      onMessage(messaging, (payload) => {
        const n = payload.notification;
        if (n?.title && Notification.permission === 'granted') {
          new Notification(n.title, { body: n.body ?? '', icon: '/assets/logo/icon-192.png?v=cs1' });
        }
      });
      await firstValueFrom(
        this.http.post(`${environment.apiUrl}/devices`, { platform: 'web', token, locale: this.i18n.lang() }),
      );
      return true;
    } catch {
      // Permission denied mid-flight, unsupported browser, or a transient network
      // error — leave push off rather than surfacing an error to the user.
      return false;
    }
  }

  /** Remove this browser's token from the backend (logout / disable). */
  async unregister(): Promise<void> {
    if (!this.isBrowser || !this.token) return;
    const token = this.token;
    this.token = null;
    try {
      await firstValueFrom(
        this.http.request('delete', `${environment.apiUrl}/devices`, { body: { token } }),
      );
    } catch {
      /* best-effort; the backend also prunes tokens the provider rejects */
    }
  }
}
