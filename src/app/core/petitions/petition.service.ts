import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';
import { environment } from '../../../environments/environment';
import type {
  Petition, PetitionCheckRequest, PetitionCheckResult, PetitionContext, PetitionContextColumn, PetitionContextLink, PetitionContextPanel,
  PetitionContextReport, PetitionCreateRequest, PetitionDecider, PetitionGoal, PetitionPage, PetitionProblem,
  PetitionSignResult, PetitionTopic, PetitionTopicList, PetitionX, SimilarPetition,
} from '../api/generated/models';

export type {
  Petition, PetitionCheckRequest, PetitionCheckResult, PetitionContext, PetitionContextColumn, PetitionContextLink, PetitionContextPanel,
  PetitionContextReport, PetitionCreateRequest, PetitionDecider, PetitionGoal, PetitionPage, PetitionProblem,
  PetitionSignResult, PetitionTopic, PetitionX, SimilarPetition,
};

export type PetitionSort = 'top' | 'new' | 'near';

/**
 * How far a petition has come: below the first NammaTN community goal, past
 * one, or past the G.O.(Ms) No.31 numbers (10,000 / 5,00,000 signatures on
 * NammaTN — a comparison only). Stages overlap.
 */
export type PetitionStage = 'below_goal' | 'community' | 'official_10k' | 'official_5l';
export const PETITION_STAGES: readonly PetitionStage[] = ['below_goal', 'community', 'official_10k', 'official_5l'];

/** The list filters, as `GET /petitions` takes them. Empty values are not sent. */
export interface PetitionQuery {
  q?: string;
  /** A derived display status ("gathering", "replied" …). */
  status?: string;
  /** A district id, or "statewide". */
  district?: string;
  department?: string;
  /** A topic slug from `topics()`. */
  topic?: string;
  stage?: PetitionStage | '';
  sort?: PetitionSort;
  /** Only the viewer's own petitions (needs sign-in; includes hidden ones). */
  mine?: boolean;
  page?: number;
  pageSize?: number;
}

@Injectable({ providedIn: 'root' })
export class PetitionService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/petitions`;

  list(query: PetitionQuery): Observable<PetitionPage> {
    let params = new HttpParams();
    const set = (key: string, value: string | number | undefined) => {
      if (value !== undefined && value !== '') params = params.set(key, value);
    };
    set('q', query.q?.trim());
    set('status', query.status);
    if (query.district === 'statewide') set('statewide', 'true');
    else if (/^\d+$/.test(query.district ?? '')) set('districtId', query.district);
    set('department', query.department);
    set('topic', query.topic);
    set('stage', query.stage);
    set('sort', query.sort);
    if (query.mine) set('mine', 'true');
    set('page', query.page);
    set('pageSize', query.pageSize);
    return this.http.get<PetitionPage>(this.base, { params });
  }

  /** The fixed topic list, with English and Tamil names. */
  topics(): Observable<PetitionTopic[]> {
    return this.http.get<PetitionTopicList>(`${this.base}/topics`).pipe(map((r) => r?.items ?? []));
  }

  get(id: number): Observable<Petition> {
    return this.http.get<Petition>(`${this.base}/${id}`);
  }

  /**
   * The information page under a petition: who decides, official records
   * about its topic in its place, related petitions and public reports.
   * Computed by the server; 404 when the petition is not visible.
   */
  context(id: number): Observable<PetitionContext> {
    return this.http.get<PetitionContext>(`${this.base}/${id}/context`);
  }

  /** What is wrong with a draft and what it resembles. Saves nothing. */
  check(draft: PetitionCheckRequest): Observable<PetitionCheckResult> {
    return this.http.post<PetitionCheckResult>(`${this.base}/check`, draft);
  }

  /** Publish; 422 `petition_quality` carries the problems. */
  create(draft: PetitionCreateRequest): Observable<Petition> {
    return this.http.post<Petition>(this.base, draft);
  }

  /** The pre-filled X post, once the petition reached a NammaTN community goal. */
  xPost(id: number, lang: 'en' | 'ta'): Observable<PetitionX> {
    return this.http.get<PetitionX>(`${this.base}/${id}/x`, { params: { lang }, headers: { 'ngsw-bypass': 'true' } });
  }

  sign(id: number): Observable<PetitionSignResult> {
    return this.http.post<PetitionSignResult>(`${this.base}/${id}/sign`, {});
  }

  withdraw(id: number): Observable<PetitionSignResult> {
    return this.http.delete<PetitionSignResult>(`${this.base}/${id}/sign`);
  }
}
