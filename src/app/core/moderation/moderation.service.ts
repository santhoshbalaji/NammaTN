import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { apiPath } from '../api/generated/endpoints';

/** Content types that can be flagged for review. */
/** `x_post` / `x_response` are third-party X items on an issue's X timeline (by timeline item id). */
export type FlagTargetType = 'issue' | 'proposal' | 'consultation_response' | 'x_post' | 'x_response';

/** Reasons a user can pick when reporting objectionable content. */
export type FlagReason =
  | 'spam'
  | 'harassment'
  | 'hate_or_abuse'
  | 'misinformation'
  | 'personal_info'
  | 'other';

export interface FlagContentBody {
  targetType: FlagTargetType;
  targetId: string;
  reason: FlagReason;
  note?: string;
}

/** Action an admin can take on a flagged item from the moderation queue. */
export type FlagAction = 'hide' | 'remove' | 'dismiss';

/** One flagged item in the admin moderation queue (grouped across its flags). */
export interface FlaggedItem {
  targetType: FlagTargetType;
  targetId: string;
  flagCount: number;
  reasons: FlagReason[];
  lastFlaggedAt: string;
  title: string;
  exists: boolean;
  isPublic?: boolean;
}

/**
 * UGC-moderation operations required for Apple Guideline 1.2 / Google Play UGC
 * policy: users must be able to report objectionable content and block other
 * users, and to review/undo blocks they have made.
 *
 * Endpoints come from the generated OpenAPI client so paths stay in lockstep
 * with the backend. All four routes are authenticated via the httpOnly session
 * cookie, which the auth interceptor attaches automatically (same as every
 * other HttpClient call in the app).
 *
 *   • flagContent    → POST   /flags                 (report content)
 *   • listMyBlocks   → GET    /me/blocks             (my blocked user ids)
 *   • blockUser      → POST   /users/{id}/block      (block a user)
 *   • unblockUser    → DELETE /users/{id}/block      (undo a block)
 */
@Injectable({ providedIn: 'root' })
export class ModerationService {
  private readonly http = inject(HttpClient);
  private readonly base = environment.apiUrl;

  /** Flag a piece of content for review. Resolves with `{ ok: true }`. */
  flagContent(body: FlagContentBody): Observable<{ ok: true }> {
    return this.http.post<{ ok: true }>(`${this.base}${apiPath('flagContent')}`, body);
  }

  /** The signed-in user's blocked-user ids. */
  listMyBlocks(): Observable<{ blockedUserIds: string[] }> {
    return this.http.get<{ blockedUserIds: string[] }>(`${this.base}${apiPath('listMyBlocks')}`);
  }

  /** Block a user by id so their content is hidden from the caller. */
  blockUser(id: string): Observable<{ ok: true }> {
    return this.http.post<{ ok: true }>(`${this.base}${apiPath('blockUser', { id })}`, {});
  }

  /** Remove a previously-created block. */
  unblockUser(id: string): Observable<{ ok: true }> {
    return this.http.delete<{ ok: true }>(`${this.base}${apiPath('unblockUser', { id })}`);
  }

  // ---- Admin moderation queue (admin role only) ----

  /** The moderation queue: content with open flags, grouped per item. */
  adminListFlags(): Observable<{ items: FlaggedItem[] }> {
    return this.http.get<{ items: FlaggedItem[] }>(`${this.base}${apiPath('adminListFlags')}`);
  }

  /** Hide, remove, or dismiss a flagged item and resolve its open flags. */
  adminActOnFlag(body: { targetType: FlagTargetType; targetId: string; action: FlagAction }): Observable<{ ok: true }> {
    return this.http.post<{ ok: true }>(`${this.base}${apiPath('adminActOnFlag')}`, body);
  }
}
