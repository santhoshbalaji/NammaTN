import { HttpClient } from '@angular/common/http';
import { Injectable, inject, signal } from '@angular/core';
import { firstValueFrom } from 'rxjs';
import { environment } from '../../../environments/environment';
import { I18nService } from '../i18n/i18n.service';
import { ACCOUNT_ALERTS, BrowserPushService, type AlertState } from './browser-push.service';

/**
 * A signed-in person's notifications as browser alerts, also when the site is
 * closed. The choice is kept in the browser with the account it was made for,
 * so signing out stops the alerts, the same person gets them back on signing
 * in, and someone else on a shared computer does not.
 *
 * AuthService reports the session; the notifications page and the bell call
 * enable() and disable().
 */
@Injectable({ providedIn: 'root' })
export class WebPushService {
  private readonly http = inject(HttpClient);
  private readonly i18n = inject(I18nService);
  private readonly browser = inject(BrowserPushService);
  private readonly url = `${environment.apiUrl}/web-push`;
  private userId: string | null = null;
  private saved = '';

  readonly state = signal<AlertState>('none');

  /** Someone is signed in: send this browser's present address, if they want alerts here. */
  async sessionStarted(userId: string): Promise<void> {
    this.userId = userId;
    this.show();
    if (this.state() !== 'on') return;
    try {
      // Permission is there already, so a lost subscription comes back quietly.
      const sub = (await this.browser.current()) ?? (await this.browser.subscribe());
      if (sub) await this.save(sub);
    } catch {
      /* offline or slow: tried again on the next visit */
    }
  }

  /** Nobody is signed in any more. `leaving`: they signed out, so alerts must stop even if the server cannot be told. */
  async sessionEnded(leaving: boolean): Promise<void> {
    this.userId = null;
    this.saved = '';
    this.state.set('none');
    if (!this.browser.wanted(ACCOUNT_ALERTS)) return;
    try {
      await this.forget();
    } catch {
      if (leaving) await this.browser.drop();
    }
  }

  /** Ask the browser and turn alerts on. Call from a click. */
  async enable(): Promise<boolean> {
    const user = this.userId;
    if (!user) return false;
    try {
      const sub = await this.browser.subscribe();
      if (!sub || user !== this.userId) return false;
      await this.save(sub);
      this.browser.want(ACCOUNT_ALERTS, user);
      return true;
    } catch {
      return false;
    } finally {
      this.show();
    }
  }

  /** Rejects when the server could not be told. */
  async disable(): Promise<void> {
    await this.forget();
    this.saved = '';
    this.browser.want(ACCOUNT_ALERTS, null);
    this.show();
    await this.browser.release(ACCOUNT_ALERTS);
  }

  private show(): void {
    this.state.set(this.userId ? this.browser.state(this.browser.wanted(ACCOUNT_ALERTS) === this.userId) : 'none');
  }

  private async save(sub: PushSubscription): Promise<void> {
    const body = { subscription: this.browser.body(sub), locale: this.i18n.lang() };
    const key = `${this.userId} ${JSON.stringify(body)}`;
    if (key === this.saved) return; // the session is refreshed often
    await firstValueFrom(this.http.put(this.url, body));
    this.saved = key;
  }

  private async forget(): Promise<void> {
    const sub = await this.browser.current();
    if (sub) await firstValueFrom(this.http.delete(this.url, { body: { subscription: this.browser.body(sub) } }));
  }
}
