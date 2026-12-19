import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';

export interface Proposal {
  id: number;
  title: string;
  body?: string;
  categorySlug?: string;
  departmentSlug?: string;
  departmentName?: string;
  authorName?: string;
  status: 'under_review' | 'accepted' | 'implemented' | 'declined';
  response?: string;
  responderName?: string;
  upvotes: number;
  voted: boolean;
  createdAt: string;
}

export interface Consultation {
  id: number;
  title: string;
  body?: string;
  departmentSlug?: string;
  closesAt?: string | null;
  summary?: string;
  createdAt: string;
  responses: number;
  support: number;
  oppose: number;
  neutral: number;
  closed: boolean;
}

export interface ConsultationComment {
  userName: string;
  stance: string;
  comment: string;
  createdAt: string;
}

export interface ConsultationDetail extends Consultation {
  myStance?: string;
  comments: ConsultationComment[];
}

@Injectable({ providedIn: 'root' })
export class ParticipationService {
  private readonly http = inject(HttpClient);
  private readonly base = environment.apiUrl;

  respondProposal(id: number, body: { status: string; response?: string }): Observable<Proposal> {
    return this.http.post<Proposal>(`${this.base}/proposals/${id}/respond`, body);
  }

  listConsultations(): Observable<Consultation[]> {
    return this.http.get<Consultation[]>(`${this.base}/consultations`);
  }
  getConsultation(id: number): Observable<ConsultationDetail> {
    return this.http.get<ConsultationDetail>(`${this.base}/consultations/${id}`);
  }
  respondConsultation(id: number, body: { stance: string; comment?: string }): Observable<ConsultationDetail> {
    return this.http.post<ConsultationDetail>(`${this.base}/consultations/${id}/respond`, body);
  }
}
