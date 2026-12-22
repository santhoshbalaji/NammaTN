import { isPlatformBrowser } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { Injectable, PLATFORM_ID, inject, signal } from '@angular/core';
import { Observable, map } from 'rxjs';
import { environment } from '../../../environments/environment';
import type { SavedWard, WardHit, WardOverview, WardPlace } from './ward.models';

const SAVED_KEY = 'tn_my_ward';

/** Who runs each town and village, and the reader's own ward (kept on this device only). */
@Injectable({ providedIn: 'root' })
export class WardService {
  private readonly http = inject(HttpClient);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  private readonly base = `${environment.apiUrl}/wards`;
  private readonly mine = signal<SavedWard | null>(this.read());

  readonly saved = this.mine.asReadonly();

  overview(): Observable<WardOverview> {
    return this.http.get<WardOverview>(this.base);
  }

  search(q: string): Observable<WardHit[]> {
    return this.http.get<{ items: WardHit[] }>(`${this.base}/search`, { params: { q } }).pipe(map((r) => r.items));
  }

  /** The place at a position. Sent in the body so it stays out of logs. */
  locate(lat: number, lon: number): Observable<WardHit | null> {
    return this.http.post<{ place: WardHit | null }>(`${this.base}/locate`, { lat, lon }).pipe(map((r) => r.place));
  }

  place(slug: string): Observable<WardPlace> {
    return this.http.get<WardPlace>(`${this.base}/places/${encodeURIComponent(slug)}`);
  }

  save(ward: SavedWard | null): void {
    this.mine.set(ward);
    if (!this.isBrowser) return;
    try {
      if (ward) localStorage.setItem(SAVED_KEY, JSON.stringify(ward));
      else localStorage.removeItem(SAVED_KEY);
    } catch {
      /* storage is full or blocked: kept for this visit only */
    }
  }

  private read(): SavedWard | null {
    if (!this.isBrowser) return null;
    try {
      const v = JSON.parse(localStorage.getItem(SAVED_KEY) ?? 'null') as SavedWard | null;
      return v && typeof v.slug === 'string' && typeof v.name === 'string' ? v : null;
    } catch {
      return null;
    }
  }
}
