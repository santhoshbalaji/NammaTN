import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { DistrictCard, DistrictProfile } from './district.models';
import { DistrictRepresentatives } from './representatives.models';
import { environment } from '../../../environments/environment';

@Injectable({ providedIn: 'root' })
export class DistrictsService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/districts`;

  /** All 38 districts as dashboard cards. */
  list(): Observable<DistrictCard[]> {
    return this.http.get<DistrictCard[]>(this.base);
  }

  /** Full profile + famous places for one district, by slug. */
  get(slug: string): Observable<DistrictProfile> {
    return this.http.get<DistrictProfile>(`${this.base}/${encodeURIComponent(slug)}`);
  }

  /** Assembly + Lok Sabha constituencies (and their MLAs/MPs) for a district. */
  representatives(slug: string): Observable<DistrictRepresentatives> {
    return this.http.get<DistrictRepresentatives>(`${this.base}/${encodeURIComponent(slug)}/representatives`);
  }
}
