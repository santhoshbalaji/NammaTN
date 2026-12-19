import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { DistrictOffices, Office, OfficeSummary } from './office.models';

@Injectable({ providedIn: 'root' })
export class OfficeService {
  private readonly http = inject(HttpClient);
  private readonly base = environment.apiUrl;

  summary(): Observable<OfficeSummary> {
    return this.http.get<OfficeSummary>(`${this.base}/offices/summary`);
  }

  /** Every office that has coordinates (Collectorates + department HQs), for map markers. */
  points(): Observable<Office[]> {
    return this.http.get<Office[]>(`${this.base}/offices/points`);
  }

  byDistrict(districtId: number): Observable<DistrictOffices> {
    return this.http.get<DistrictOffices>(`${this.base}/jurisdiction/districts/${districtId}/offices`);
  }
}
