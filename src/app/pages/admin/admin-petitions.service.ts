import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { apiPath } from '../../core/api/generated/endpoints';
import type {
  Petition, PetitionLink, PetitionLinkInput, PetitionLinkList, PetitionMoveRequest, PetitionMoveResult, PetitionPage,
  PetitionPlaceUpdate, PetitionReplyRequest, PetitionVisibilityRequest,
} from '../../core/api/generated/models';

/** The list filters of `/admin/petitions`, as the page names them. */
export type AdminPetitionView = 'all' | 'held' | 'links' | 'needs' | 'flagged' | 'hidden' | 'merged' | 'unplaced';

const VIEW_PARAMS: Record<AdminPetitionView, Record<string, string>> = {
  all: {},
  held: { held: 'true' },
  links: { links: 'true' },
  needs: { status: 'response_requested' },
  flagged: { flagged: 'true' },
  hidden: { status: 'hidden' },
  merged: { status: 'merged' },
  unplaced: { unplaced: 'true' },
};

/** Petition moderation (admin role only). Every write answers with a petition. */
@Injectable({ providedIn: 'root' })
export class AdminPetitionsService {
  private readonly http = inject(HttpClient);
  private readonly base = environment.apiUrl;

  list(view: AdminPetitionView, page: number, pageSize: number): Observable<PetitionPage> {
    const params = new HttpParams({ fromObject: { ...VIEW_PARAMS[view], sort: 'new', page, pageSize } });
    return this.http.get<PetitionPage>(`${this.base}${apiPath('adminListPetitions')}`, { params });
  }

  setVisibility(id: number, body: PetitionVisibilityRequest): Observable<Petition> {
    return this.http.put<Petition>(`${this.base}${apiPath('adminSetPetitionVisibility', { id })}`, body);
  }

  /** Answers with the petition that was merged into. */
  merge(id: number, intoId: number): Observable<Petition> {
    return this.http.post<Petition>(`${this.base}${apiPath('adminMergePetition', { id })}`, { intoId });
  }

  /** Turns a place-problem petition into a report under its author's account
   *  and hides the petition with a link to it. A retry returns the same report. */
  moveToReport(id: number, body: PetitionMoveRequest): Observable<PetitionMoveResult> {
    return this.http.post<PetitionMoveResult>(`${this.base}${apiPath('adminMovePetitionToReport', { id })}`, body);
  }

  updatePlace(id: number, body: PetitionPlaceUpdate): Observable<Petition> {
    return this.http.patch<Petition>(`${this.base}${apiPath('adminUpdatePetition', { id })}`, body);
  }

  reply(id: number, body: PetitionReplyRequest): Observable<Petition> {
    return this.http.post<Petition>(`${this.base}${apiPath('replyPetition', { id })}`, body);
  }

  /** A petition's official links in every status, proposed first. */
  links(id: number): Observable<PetitionLinkList> {
    return this.http.get<PetitionLinkList>(`${this.base}${apiPath('adminListPetitionLinks', { id })}`);
  }

  /** Adds a link; with origin "admin" it is approved at once. */
  addLink(id: number, body: PetitionLinkInput): Observable<PetitionLink> {
    return this.http.post<PetitionLink>(`${this.base}${apiPath('adminAddPetitionLink', { id })}`, body);
  }

  /** Approves or rejects (withdraws) a link. */
  reviewLink(linkId: number, status: 'approved' | 'rejected'): Observable<PetitionLink> {
    return this.http.put<PetitionLink>(`${this.base}${apiPath('adminReviewPetitionLink', { id: linkId })}`, { status });
  }
}
