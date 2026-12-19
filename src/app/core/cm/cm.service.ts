import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';

export interface CMDeptVariance {
  departmentSlug: string;
  departmentName: string;
  allocated: number;
  spentToDate: number;
  utilisation: number;
  flag: 'underspend' | 'overspend' | 'on_track';
}

export interface CMFiscal {
  revenueReceipts: number;
  totalOutlay: number;
  stateLoan: number;
  consolidatedSpent: number;
  utilisation: number;
  revenueDeficit: number;
  fiscalDeficit: number;
  outstandingDebt: number;
  debtToGsdpPct: number;
  fiscalDeficitToGsdpPct: number;
}

export interface CMSLA {
  total: number;
  open: number;
  onTime: number;
  dueSoon: number;
  breached: number;
  resolved: number;
  rejected: number;
  avgRating: number;
}

export interface CMOverview {
  fiscalYear: string;
  fiscal: CMFiscal;
  departments: CMDeptVariance[];
  laggards: CMDeptVariance[];
  sla: CMSLA;
}

@Injectable({ providedIn: 'root' })
export class CmService {
  private readonly http = inject(HttpClient);

  /** Restricted CM / ministers governance overview. */
  overview(): Observable<CMOverview> {
    return this.http.get<CMOverview>(`${environment.apiUrl}/admin/cm/overview`);
  }
}
