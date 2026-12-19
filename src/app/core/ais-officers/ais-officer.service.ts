import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { AISOfficer, AISOfficerInput } from './ais-officer.models';
import { AssignTargetType, OfficerAssignment } from './officer-assignment.models';

@Injectable({ providedIn: 'root' })
export class AISOfficerService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/ais-officers`;
  private readonly assignBase = `${environment.apiUrl}/officer-assignments`;

  list(): Observable<AISOfficer[]> {
    return this.http.get<AISOfficer[]>(this.base);
  }

  get(id: number): Observable<AISOfficer> {
    return this.http.get<AISOfficer>(`${this.base}/${id}`);
  }

  create(input: AISOfficerInput): Observable<AISOfficer> {
    return this.http.post<AISOfficer>(this.base, input);
  }

  update(id: number, input: AISOfficerInput): Observable<AISOfficer> {
    return this.http.put<AISOfficer>(`${this.base}/${id}`, input);
  }

  delete(id: number): Observable<void> {
    return this.http.delete<void>(`${this.base}/${id}`);
  }

  // ---- Officer ↔ post mappings ----

  /** All post→officer mappings across the app (departments posts, collectors, RDOs). */
  assignments(): Observable<OfficerAssignment[]> {
    return this.http.get<OfficerAssignment[]>(this.assignBase);
  }

  /** Map (or re-map) an officer onto a post. */
  assign(targetType: AssignTargetType, targetId: number, officerId: number): Observable<OfficerAssignment> {
    return this.http.put<OfficerAssignment>(this.assignBase, { targetType, targetId, officerId });
  }

  /** Remove any officer mapped to a post. */
  clearAssignment(targetType: AssignTargetType, targetId: number): Observable<void> {
    return this.http.delete<void>(`${this.assignBase}?targetType=${targetType}&targetId=${targetId}`);
  }

  /** Pull every IAS/IPS/IFS officer shown on Departments/Revenue into the roster and link them. */
  reconcile(): Observable<{ scanned: number; officersAdded: number; linked: number }> {
    return this.http.post<{ scanned: number; officersAdded: number; linked: number }>(`${this.base}/reconcile`, {});
  }
}
