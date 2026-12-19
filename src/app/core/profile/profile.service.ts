import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import {
  AssemblyConstituency,
  LocationResolution,
  UpdateProfileRequest,
  UserProfile
} from './profile.models';

@Injectable({ providedIn: 'root' })
export class ProfileService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/profile`;

  get(): Observable<UserProfile> {
    return this.http.get<UserProfile>(this.base);
  }

  update(req: UpdateProfileRequest): Observable<UserProfile> {
    return this.http.put<UserProfile>(this.base, req);
  }

  resolveLocation(lat: number, lon: number): Observable<LocationResolution> {
    return this.http.post<LocationResolution>(`${this.base}/resolve-location`, { lat, lon });
  }

  assemblyConstituencies(districtId: number): Observable<AssemblyConstituency[]> {
    return this.http.get<AssemblyConstituency[]>(
      `${environment.apiUrl}/jurisdiction/districts/${districtId}/assembly-constituencies`
    );
  }

  /** All 234 assembly constituencies (with district) — for the report AC picker. */
  allAssemblyConstituencies(): Observable<AssemblyConstituency[]> {
    return this.http.get<AssemblyConstituency[]>(`${environment.apiUrl}/assembly-constituencies`);
  }
}
