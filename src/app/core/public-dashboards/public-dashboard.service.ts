import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import {
  PublicAssemblyDashboard,
  PublicAssemblyRow,
  PublicDepartmentDashboard,
  PublicDepartmentRow,
  PublicMinisterDashboard,
  PublicMinisterRow,
} from './public-dashboard.models';

@Injectable({ providedIn: 'root' })
export class PublicDashboardService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/public`;

  assemblies(): Observable<PublicAssemblyRow[]> {
    return this.http.get<PublicAssemblyRow[]>(`${this.base}/assemblies`);
  }

  assembly(slug: string): Observable<PublicAssemblyDashboard> {
    return this.http.get<PublicAssemblyDashboard>(`${this.base}/assemblies/${encodeURIComponent(slug)}`);
  }

  departments(): Observable<PublicDepartmentRow[]> {
    return this.http.get<PublicDepartmentRow[]>(`${this.base}/departments`);
  }

  department(slug: string): Observable<PublicDepartmentDashboard> {
    return this.http.get<PublicDepartmentDashboard>(`${this.base}/departments/${encodeURIComponent(slug)}`);
  }

  ministers(): Observable<PublicMinisterRow[]> {
    return this.http.get<PublicMinisterRow[]>(`${this.base}/ministers`);
  }

  minister(slug: string): Observable<PublicMinisterDashboard> {
    return this.http.get<PublicMinisterDashboard>(`${this.base}/ministers/${encodeURIComponent(slug)}`);
  }
}
