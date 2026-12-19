import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { environment } from '../../../environments/environment';

import type { XFeedback, XFeedbackReview, XHandleSuggestion, XOfficialHandle, XPost, XTracker } from '../api/generated/models';
export type { XDraft, XFeedback, XFeedbackReport, XFeedbackReview, XFeedbackTag, XHandleSuggestion, XOfficialHandle, XPost, XRecipient, XStage, XTracker } from '../api/generated/models';

export interface OfficialContactChannel {
  id: string; kind: 'phone' | 'whatsapp' | 'email' | 'portal' | 'postal'; label: string; value: string;
  purpose: 'grievance' | 'enquiry' | 'emergency' | 'information'; instructions: string; sourceUrl: string; evidenceNote: string;
  verificationStatus: 'verified' | 'candidate'; verifiedAt?: string; active: boolean; verifyNow?: boolean;
}
export interface SocialSourceReview { checkedAt: string; outcome: string; note: string; }
export interface SocialAgency {
  id: number; seedKey?: string; name: string; nameTamil: string; kind: string; governmentLevel: string;
  parentName: string; officialWebsite: string; departmentSlugs: string[]; categorySlugs?: string[]; scope: string;
  districtId: number; localBodyId: number; districtName: string; localBodyName: string; handle: string;
  verificationStatus: 'verified' | 'candidate' | 'unresolved'; sourceUrls: string[]; evidenceNote: string;
  researchDate: string; verifiedAt?: string; active: boolean; mentionsAllowed: boolean; notes: string;
  revision: number; updatedAt: string; mappingReady: boolean;
  contacts?: OfficialContactChannel[]; sourceReview?: SocialSourceReview;
}
export interface SocialDirectory { researchDate: string; coverage: string; agencies: SocialAgency[]; }
export interface SocialAgencyChange { revision: number; action: string; changedAt: string; changedBy: string; snapshot: SocialAgency; }
@Injectable({ providedIn: 'root' })
export class SocialService {
  private readonly http = inject(HttpClient);
  private readonly base = environment.apiUrl;
  /** Public X accountability tracker for an issue (personalised when signed in). */
  tracker(id: number, lang: 'en' | 'ta') {
    return this.http.get<XTracker>(`${this.base}/issues/${id}/x`, { params: { lang }, headers: { 'ngsw-bypass': 'true' } });
  }
  recordPost(id: number, url: string, stage: string) { return this.http.post<XPost>(`${this.base}/issues/${id}/x/posts`, { url, stage }); }
  setCard(id: number, url: string, stage: string) { return this.http.post<void>(`${this.base}/issues/${id}/x/card`, { url, stage }); }
  tagEdit(id: number, stage: string, used: string[]) { return this.http.post<void>(`${this.base}/issues/${id}/x/tag-edits`, { stage, used }); }
  suggestHandle(id: number, body: XHandleSuggestion) { return this.http.post<void>(`${this.base}/issues/${id}/x/handle-suggestions`, body); }
  feedbackSummary(status: 'new' | 'accepted' | 'rejected') { return this.http.get<XFeedback>(`${this.base}/admin/social/feedback`, { params: { status } }); }
  reviewFeedback(body: XFeedbackReview) { return this.http.post<{ appliedAsCandidate: boolean }>(`${this.base}/admin/social/feedback/review`, body); }
  recordResponse(id: number, url: string) { return this.http.post<XPost>(`${this.base}/issues/${id}/x/responses`, { url }); }
  remove(id: number, kind: 'posts' | 'responses', itemId: number, reason = '') {
    return this.http.delete<void>(`${this.base}/issues/${id}/x/${kind}/${itemId}`, { params: reason ? { reason } : {} });
  }
  directory() { return this.http.get<SocialDirectory>(`${this.base}/admin/social/directory`); }
  saveAgency(agency: SocialAgency, verifyNow: boolean) { return this.http.post<SocialAgency>(`${this.base}/admin/social/directory`, { ...agency, verifyNow }); }
  agencyHistory(id: number) { return this.http.get<SocialAgencyChange[]>(`${this.base}/admin/social/directory/${id}/history`); }
  officials() { return this.http.get<XOfficialHandle[]>(`${this.base}/admin/social/officials`); }
  saveOfficial(h: XOfficialHandle) { return this.http.post<XOfficialHandle>(`${this.base}/admin/social/officials`, h); }
}
