import { isPlatformBrowser } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { Injectable, PLATFORM_ID, computed, inject, signal } from '@angular/core';
import { SwPush } from '@angular/service-worker';
import { Observable, firstValueFrom, take, timeout } from 'rxjs';
import { environment } from '../../../environments/environment';
import { I18nService } from '../i18n/i18n.service';
import type { AreaNews, DamDetail, DamList, FollowedDistrict } from './area.models';

const LIST_KEY = 'tn_my_areas';
const FOLLOWER_KEY = 'tn_area_key';
const ALERTS_KEY = 'tn_area_alerts';

/** Mirrors store.MaxFollows. */
export const MAX_FOLLOWS = 5;

/** on, off; blocked: the browser was told no; install: works once the site is on the Home Screen (iPhone); none: not possible here. */
export type AlertState = 'on' | 'off' | 'blocked' | 'install' | 'none';

/**
 * "My Area": a district's news, the dam levels, and the districts this browser
 * follows. No account is needed: the browser makes up a random key, and the
 * server keeps only a digest of it with the districts.
 */
@Injectable({ providedIn: 'root' })
export class AreaService {
  private readonly http = inject(HttpClient);
  private readonly i18n = inject(I18nService);
  private readonly push = inject(SwPush);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  private readonly api = environment.apiUrl;

  private readonly list = signal<readonly FollowedDistrict[]>(this.readList());
  readonly following = this.list.asReadonly();
  readonly full = computed(() => this.list().length >= MAX_FOLLOWS);
  readonly alerts = signal<AlertState>(this.readAlerts());

  news(district: string): Observable<AreaNews> {
    return this.http.get<AreaNews>(`${this.api}/areas/${encodeURIComponent(district)}`);
  }

  dams(): Observable<DamList> {
    return this.http.get<DamList>(`${this.api}/dams`);
  }

  dam(slug: string): Observable<DamDetail> {
    return this.http.get<DamDetail>(`${this.api}/dams/${encodeURIComponent(slug)}`);
  }

  isFollowing(slug: string): boolean {
    return this.list().some((d) => d.slug === slug);
  }

  /** Follow a district; rejects when the server did not take it. */
  async follow(d: FollowedDistrict): Promise<void> {
    if (this.isFollowing(d.slug)) return;
    await firstValueFrom(this.http.post(`${this.api}/area-follows`, { follower: this.key(), district: d.slug, lang: this.i18n.lang() }));
    this.saveList([...this.list(), { slug: d.slug, name: d.name }]);
  }

  async unfollow(slug: string): Promise<void> {
    await firstValueFrom(this.http.request('delete', `${this.api}/area-follows`, { body: { follower: this.key(), district: slug } }));
    const left = this.list().filter((d) => d.slug !== slug);
    this.saveList(left);
    // The server forgets this browser with its last district.
    if (!left.length) {
      this.setFlag(false);
      this.store(FOLLOWER_KEY, null);
      await this.push.unsubscribe().catch(() => undefined);
    }
  }

  /** Ask the browser and turn alerts on. Call from a click: browsers want one. */
  async alertsOn(): Promise<boolean> {
    if (!this.canPush()) return false;
    const { publicKey } = await firstValueFrom(this.http.get<{ publicKey: string }>(`${this.api}/area-alerts/key`));
    let sub: PushSubscription;
    try {
      sub = await this.push.requestSubscription({ serverPublicKey: publicKey });
    } catch {
      this.alerts.set(this.readAlerts());
      return false;
    }
    await this.send(sub);
    this.setFlag(true);
    return true;
  }

  async alertsOff(): Promise<void> {
    await firstValueFrom(this.http.put(`${this.api}/area-alerts`, { follower: this.key(), lang: this.i18n.lang() }));
    this.setFlag(false);
    await this.push.unsubscribe().catch(() => undefined);
  }

  /** Browsers can replace their push address: send the present one again, with the present language. */
  async refreshAlerts(): Promise<void> {
    if (this.alerts() !== 'on') return;
    try {
      const sub = await firstValueFrom(this.push.subscription.pipe(take(1), timeout(5000)));
      if (sub) await this.send(sub);
      else this.setFlag(false);
    } catch {
      /* offline or slow: tried again on the next visit */
    }
  }

  private async send(sub: PushSubscription): Promise<void> {
    const { endpoint, keys } = sub.toJSON();
    await firstValueFrom(this.http.put(`${this.api}/area-alerts`, {
      follower: this.key(), lang: this.i18n.lang(), subscription: { endpoint, p256dh: keys?.['p256dh'], auth: keys?.['auth'] },
    }));
  }

  private canPush(): boolean {
    return this.isBrowser && this.push.isEnabled && 'PushManager' in window && 'Notification' in window;
  }

  private readAlerts(): AlertState {
    if (!this.isBrowser) return 'none';
    if (!this.canPush()) {
      const iphone = /iPhone|iPad|iPod/.test(navigator.userAgent) || (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1);
      return iphone && !('PushManager' in window) ? 'install' : 'none';
    }
    if (Notification.permission === 'denied') return 'blocked';
    return Notification.permission === 'granted' && this.load(ALERTS_KEY) === '1' ? 'on' : 'off';
  }

  private setFlag(on: boolean): void {
    this.store(ALERTS_KEY, on ? '1' : null);
    this.alerts.set(this.readAlerts());
  }

  private key(): string {
    let k = this.load(FOLLOWER_KEY);
    if (!k) {
      k = crypto.randomUUID();
      this.store(FOLLOWER_KEY, k);
    }
    return k;
  }

  private readList(): FollowedDistrict[] {
    try {
      const v = JSON.parse(this.load(LIST_KEY) ?? '[]') as FollowedDistrict[];
      return Array.isArray(v) ? v.filter((d) => typeof d?.slug === 'string' && typeof d.name === 'string').slice(0, MAX_FOLLOWS) : [];
    } catch {
      return [];
    }
  }

  private saveList(v: FollowedDistrict[]): void {
    this.list.set(v);
    this.store(LIST_KEY, v.length ? JSON.stringify(v) : null);
  }

  private load(key: string): string | null {
    if (!this.isBrowser) return null;
    try {
      return localStorage.getItem(key);
    } catch {
      return null;
    }
  }

  private store(key: string, value: string | null): void {
    try {
      if (value === null) localStorage.removeItem(key);
      else localStorage.setItem(key, value);
    } catch {
      /* storage is full or blocked: kept for this visit only */
    }
  }
}
