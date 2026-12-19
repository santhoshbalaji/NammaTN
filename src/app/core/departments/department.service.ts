import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { CadreStrengthRow, Department, DepartmentAsset, DepartmentWorkforce, OrgMember } from './department.models';

/** Payload for upserting one cadre-strength row (a whole-service line when
 *  `designation` is blank, else a posting within the service). */
export interface CadreStrengthInput {
  cadreType: string; // 'ais' | 'state' | 'subordinate'
  service: string;
  designation: string;
  sanctioned: number;
  filled: number;
  asOf?: string;
  source?: string;
}

@Injectable({ providedIn: 'root' })
export class DepartmentService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/departments`;

  /** Loads all departments with their org trees from the API (auth required). */
  departments(): Observable<Department[]> {
    return this.http.get<Department[]>(this.base);
  }

  /** Public, PII-safe department metadata (no org tree) for the citizen home hub. */
  catalog(): Observable<Department[]> {
    return this.http.get<Department[]>(`${this.base}/catalog`);
  }

  /** Public metadata for one department by slug. */
  catalogItem(slug: string): Observable<Department> {
    return this.http.get<Department>(`${this.base}/catalog/${slug}`);
  }

  /**
   * X1 interlink layer: the union of assets a department OWNS (its slug is
   * the asset's canonical department_slug) and assets it is LINKED to via
   * `entity_department_links` (e.g. Natural Resources regulating a Water
   * Resources-owned river reach for sand mining). Public.
   */
  assets(slug: string): Observable<DepartmentAsset[]> {
    return this.http.get<DepartmentAsset[]>(`${this.base}/${slug}/assets`);
  }

  /**
   * X2 workforce-ownership interlink: one department's staff strength — AIS
   * (IAS/IPS/IFS) counts derived live from officer postings, plus any
   * curated state/subordinate cadre sanctioned/filled figures (empty when
   * none has been sourced yet — see docs/nrd-hrm-departmental-portals.md §7).
   * Public.
   */
  workforce(slug: string): Observable<DepartmentWorkforce> {
    return this.http.get<DepartmentWorkforce>(`${this.base}/${slug}/workforce`);
  }

  /**
   * Upsert one cadre-strength row for a department (a whole-service line or a
   * posting within a service). Server-gated to a department lead, HR
   * Management, or admin. Returns the department's refreshed workforce.
   */
  upsertCadreStrength(slug: string, input: CadreStrengthInput): Observable<DepartmentWorkforce> {
    return this.http.put<DepartmentWorkforce>(`${this.base}/${slug}/cadre-strength`, input);
  }

  /** Delete one cadre-strength row keyed by cadreType/service/designation. */
  deleteCadreStrength(slug: string, row: CadreStrengthRow): Observable<DepartmentWorkforce> {
    const params = new HttpParams()
      .set('cadreType', row.cadreType)
      .set('service', row.service)
      .set('designation', row.designation);
    return this.http.delete<DepartmentWorkforce>(`${this.base}/${slug}/cadre-strength`, { params });
  }

  /**
   * Triggers a server-side sync of department-wise Secretaries to Government from
   * tn.gov.in/secret_to_govt.php. The backend fetches and parses the page, matches
   * each record to a department, and updates the Secretary post in the database.
   */
  syncSecretaries(): Observable<{ synced: number; parsed: number; unmatched: string[] }> {
    return this.http.post<{ synced: number; parsed: number; unmatched: string[] }>(
      `${this.base}/sync-secretaries`,
      {}
    );
  }

  /** Total number of posts/people across an org tree (counts every node). */
  static countMembers(members?: OrgMember[]): number {
    if (!members?.length) {
      return 0;
    }
    return members.reduce(
      (total, member) => total + 1 + DepartmentService.countMembers(member.reports),
      0
    );
  }

  /**
   * Number of administrative posts (Secretary and below) that have a named
   * incumbent — i.e. the civil-service / IAS officers identified for the tree.
   * Ministers are political appointees and excluded.
   */
  static countOfficers(members?: OrgMember[]): number {
    if (!members?.length) {
      return 0;
    }
    return members.reduce((total, member) => {
      const self = member.name && member.level !== 'Minister' ? 1 : 0;
      return total + self + DepartmentService.countOfficers(member.reports);
    }, 0);
  }
}
