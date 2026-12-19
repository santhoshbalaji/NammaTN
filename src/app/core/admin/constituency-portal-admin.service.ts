import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { environment } from '../../../environments/environment';

/** One constituency's portal state in the admin enable/disable grid. */
export interface AdminPortalItem {
  acNumber: number;
  slug: string;
  name: string;
  district?: string;
  mlaName?: string;
  mlaParty?: string;
  enabled: boolean;
  issueTotal: number;
}

/** Admin API for turning per-constituency portals on/off. Admin-gated server-side. */
@Injectable({ providedIn: 'root' })
export class ConstituencyPortalAdminService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/admin/constituency-portals`;

  list(): Observable<AdminPortalItem[]> {
    return this.http.get<AdminPortalItem[]>(this.base);
  }

  setEnabled(acNumber: number, enabled: boolean): Observable<{ acNumber: number; enabled: boolean }> {
    return this.http.put<{ acNumber: number; enabled: boolean }>(`${this.base}/${acNumber}`, { enabled });
  }
}
