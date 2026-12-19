import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { OrgMember } from './department.models';

/** Payload for adding or editing one org-tree post. */
export interface OrgMemberInput {
  designation: string;
  level: string;
  name?: string;
  email?: string;
  phone?: string;
  office?: string;
  position?: number;
  /** Add only: nests the new post under an existing post in the same department; omitted/null creates a top-level root. */
  parentId?: number | null;
}

/**
 * Full org-structure editing on a department's org tree — add / edit /
 * delete / reparent a post (docs/nrd-hrm-departmental-portals.md §6.2).
 * Writes are gated server-side (admin, a department-lead assignment to the
 * post's own department, or an hr-management assignment) — no client-side
 * role check substitutes for that; the UI just hides the affordances for
 * callers who plainly won't have them (see department-detail's
 * canEditStructure).
 */
@Injectable({ providedIn: 'root' })
export class DepartmentOrgService {
  private readonly http = inject(HttpClient);
  private readonly api = environment.apiUrl;

  /** Adds a new post under a department's org tree. */
  add(deptSlug: string, input: OrgMemberInput): Observable<OrgMember> {
    return this.http.post<OrgMember>(`${this.api}/departments/${deptSlug}/org-members`, input);
  }

  /** Edits a post's fields in place (its parent is untouched — see reparent). */
  update(id: number, input: OrgMemberInput): Observable<OrgMember> {
    return this.http.put<OrgMember>(`${this.api}/org-members/${id}`, input);
  }

  /** Removes a post AND its whole subtree — the caller must warn about this first. */
  delete(id: number): Observable<{ deleted: boolean; id: number; removedCount: number }> {
    return this.http.delete<{ deleted: boolean; id: number; removedCount: number }>(`${this.api}/org-members/${id}`);
  }

  /** Moves a post (and its subtree) under a new parent, or to the top level when parentId is null. */
  reparent(id: number, parentId: number | null): Observable<{ moved: boolean; id: number }> {
    return this.http.put<{ moved: boolean; id: number }>(`${this.api}/org-members/${id}/parent`, { parentId });
  }
}
