import { HttpClient } from '@angular/common/http';
import { Injectable, PLATFORM_ID, inject } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { Endpoints, apiPath } from '../api/generated/endpoints';

/**
 * DPDP data-rights operations (item D1) — the two rights the Digital Personal
 * Data Protection Act gives a user over their own data:
 *
 *   • Right to access  → `downloadMyData()` pulls `GET /me/data-export` and
 *                        saves it as a JSON file the user can keep.
 *   • Right to erasure → `deleteMyAccount()` calls `DELETE /me`; the caller
 *                        then clears the local session and returns to landing.
 *
 * Endpoints come from the generated client so the paths stay in lockstep with
 * the backend OpenAPI spec. Both routes are authenticated via the httpOnly
 * session cookie, which the browser attaches automatically (the data-export
 * download uses `fetch` with `credentials: 'include'` for the same reason).
 */
@Injectable({ providedIn: 'root' })
export class DataRightsService {
  private readonly http = inject(HttpClient);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  private readonly base = environment.apiUrl;

  /**
   * Fetch the signed-in user's full data export and trigger a browser download
   * of the JSON. Resolves once the file has been handed to the browser; rejects
   * on a network/auth error so the caller can show a message.
   *
   * We use `fetch` (not a plain `<a download>`) because the endpoint requires
   * the session cookie AND returns `application/json` without a forced
   * `Content-Disposition`, so we name the file ourselves from a Blob.
   */
  async downloadMyData(): Promise<void> {
    if (!this.isBrowser) return; // nothing to download under SSR
    const url = `${this.base}${Endpoints.getMeDataExport.path}`;
    const res = await fetch(url, {
      method: Endpoints.getMeDataExport.method,
      credentials: 'include',
      headers: { Accept: 'application/json' },
    });
    if (!res.ok) {
      throw new Error(`data-export failed: ${res.status}`);
    }
    const data = await res.json();
    const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' });
    const objectUrl = URL.createObjectURL(blob);
    try {
      const a = document.createElement('a');
      a.href = objectUrl;
      a.download = `nammatn-data-export-${this.today()}.json`;
      document.body.appendChild(a);
      a.click();
      a.remove();
    } finally {
      // Revoke on the next tick so the click has started the download.
      setTimeout(() => URL.revokeObjectURL(objectUrl), 0);
    }
  }

  /**
   * Permanently erase the signed-in user's account (`DELETE /me`). The HTTP
   * call rides the auth interceptor + session cookie like any other request.
   * The caller is responsible for clearing the client session afterwards.
   */
  deleteMyAccount(): Observable<unknown> {
    return this.http.delete(`${this.base}${apiPath('deleteMe')}`);
  }

  private today(): string {
    return new Date().toISOString().slice(0, 10); // YYYY-MM-DD
  }
}
