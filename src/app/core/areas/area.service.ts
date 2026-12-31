import { isPlatformBrowser } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { Injectable, PLATFORM_ID, computed, inject, signal } from '@angular/core';
import { Observable, firstValueFrom, shareReplay } from 'rxjs';
import { environment } from '../../../environments/environment';
import { I18nService } from '../i18n/i18n.service';
import { AREA_ALERTS, BrowserPushService, type AlertState } from '../push/browser-push.service';
import type { AreaNews, DamDetail, DamList, FollowedDistrict } from './area.models';

const LIST_KEY = 'tn_my_areas';
const FOLLOWER_KEY = 'tn_area_key';

/** Mirrors store.MaxFollows. */
export const MAX_FOLLOWS = 5;

/**
 * "My Area": a district's news, the dam levels, and the districts this browser
 * follows. No account is needed: the browser makes up a random key, and the
 * server keeps only a digest of it with the districts.
 */
@Injectable({ providedIn: 'root' })
export class AreaService {
  private readonly http = inject(HttpClient);
  private readonly i18n = inject(I18nService);
  private readonly push = inject(BrowserPushService);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  private readonly api = environment.apiUrl;

  private readonly list = signal<readonly FollowedDistrict[]>(this.readList());
  readonly following = this.list.asReadonly();
  readonly full = computed(() => this.list().length >= MAX_FOLLOWS);
  readonly alerts = signal<AlertState>(this.readAlerts());
  /** Alerts are being turned on: it can take some seconds, and unfollowing meanwhile would undo it. */
  readonly turningOn = signal(false);

  private shared?: { district: string; at: number; news: Observable<AreaNews> };

  news(district: string): Observable<AreaNews> {
    return this.http.get<AreaNews>(`${this.api}/areas/${encodeURIComponent(district)}`);
  }

  /** The same news for several parts of one page: one request, kept for a minute. */
  sharedNews(district: string): Observable<AreaNews> {
    const now = Date.now();
    if (this.shared?.district !== district || now - this.shared.at > 60_000) {
      this.shared = { district, at: now, news: this.news(district).pipe(shareReplay(1)) };
    }
    return this.shared.news;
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
      await this.push.release(AREA_ALERTS);
    }
  }

  /** Ask the browser and turn alerts on. Call from a click: browsers want one. False when refused. */
  async alertsOn(): Promise<boolean> {
    this.turningOn.set(true);
    try {
      const sub = await this.push.subscribe();
      if (sub) await this.send(sub);
      this.setFlag(!!sub);
      return !!sub;
    } catch (e) {
      this.setFlag(false);
      throw e;
    } finally {
      this.turningOn.set(false);
    }
  }

  async alertsOff(): Promise<void> {
    await firstValueFrom(this.http.put(`${this.api}/area-alerts`, { follower: this.key(), lang: this.i18n.lang() }));
    this.setFlag(false);
    await this.push.release(AREA_ALERTS);
  }

  /** Browsers can replace their push address: send the present one again, with the present language. */
  async refreshAlerts(): Promise<void> {
    if (this.alerts() !== 'on') return;
    try {
      const sub = (await this.push.current()) ?? (await this.push.subscribe());
      if (sub) await this.send(sub);
      else this.setFlag(false);
    } catch {
      /* offline or slow: tried again on the next visit */
    }
  }

  private async send(sub: PushSubscription): Promise<void> {
    await firstValueFrom(this.http.put(`${this.api}/area-alerts`, { follower: this.key(), lang: this.i18n.lang(), subscription: this.push.body(sub) }));
  }

  private readAlerts(): AlertState {
    return this.push.state(this.push.wanted(AREA_ALERTS) === '1');
  }

  private setFlag(on: boolean): void {
    this.push.want(AREA_ALERTS, on ? '1' : null);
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
